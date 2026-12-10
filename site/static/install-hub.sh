#!/bin/sh
# Installs or upgrades the VPS Pilot hub as a systemd service.
#
#   curl -fsSL https://vpspilot.dev/install-hub.sh | sudo sh
#
# Options:
#   --version vX.Y.Z     Release to install. Default: the latest release.
#   --agent-port PORT    Port agents connect to (TLS). Default: 55001.
#   --admin-email EMAIL  Email of the first admin. Asked for if left out.
#
# The first install asks for the admin's email and password on the terminal.
# Without a terminal, pass --admin-email and the password in
# VPS_PILOT_ADMIN_PASSWORD. Running it again upgrades the hub and keeps its
# settings and data; --agent-port replaces the saved port, and --admin-email
# creates the admin if the first install couldn't.
set -eu

RELEASES="${VPS_PILOT_RELEASES:-https://github.com/sanda0/vps_pilot/releases}"
BIN=/usr/local/bin/vps_pilot
UNIT=/etc/systemd/system/vps-pilot-hub.service
CONF_DIR=/etc/vps-pilot-hub
ENV_FILE=$CONF_DIR/hub.env
DATA_DIR=/var/lib/vps-pilot-hub
SVC_USER=vps-pilot
HUB_URL=http://127.0.0.1:8080

say() { printf '%s\n' "$*"; }
die() { printf 'install-hub: %s\n' "$*" >&2; exit 1; }

# set_env KEY VALUE replaces KEY's line in the env file.
set_env() {
	grep -v "^$1=" "$ENV_FILE" > "$ENV_FILE.new" || true
	printf '%s=%s\n' "$1" "$2" >> "$ENV_FILE.new"
	mv "$ENV_FILE.new" "$ENV_FILE"
}

# ask PROMPT reads a line from the terminal, even when the script is piped
# into sh. ask_secret does the same without echoing it.
ask() {
	printf '%s' "$1" > /dev/tty
	IFS= read -r REPLY < /dev/tty
}
ask_secret() {
	echo_off=true # the EXIT trap turns echo back on if this is interrupted
	stty -echo < /dev/tty
	printf '%s' "$1" > /dev/tty
	IFS= read -r REPLY < /dev/tty || true
	stty echo < /dev/tty
	echo_off=""
	printf '\n' > /dev/tty
}
has_tty() { (: < /dev/tty) 2> /dev/null; }

# create_admin makes the first dashboard admin with the hub's own command.
create_admin() {
	email=$1
	password=${VPS_PILOT_ADMIN_PASSWORD:-}
	if [ -n "$password" ] && [ ${#password} -lt 8 ]; then
		die "VPS_PILOT_ADMIN_PASSWORD needs at least 8 characters"
	fi
	if [ -z "$email" ] || [ -z "$password" ]; then
		has_tty || die "no terminal to ask for the admin: pass --admin-email and VPS_PILOT_ADMIN_PASSWORD"
	fi
	while [ -z "$email" ]; do
		ask "Admin email: "
		email=$REPLY
	done
	while [ ${#password} -lt 8 ]; do
		ask_secret "Admin password (8+ characters): "
		password=$REPLY
		if [ ${#password} -lt 8 ]; then
			say "The password needs at least 8 characters."
		else
			ask_secret "Repeat the password: "
			if [ "$REPLY" != "$password" ]; then
				say "The passwords don't match."
				password=""
			fi
		fi
	done
	case "$email$password" in
		*"
"*) die "the email and password can't contain line breaks" ;;
	esac
	# The command prints the password it read; keep that out of the terminal.
	out=$(cd "$DATA_DIR" && printf '%s\n%s\n' "$email" "$password" |
		runuser -u "$SVC_USER" -- env DB_PATH="$DATA_DIR" "$BIN" -create-superuser 2>&1) || true
	case "$out" in
		*"User created with id"*) say "Admin $email created." ;;
		*) die "couldn't create the admin. Try: cd $DATA_DIR && sudo -u $SVC_USER DB_PATH=$DATA_DIR $BIN -create-superuser" ;;
	esac
}

main() {
	version=""
	agent_port=""
	admin_email=""
	while [ $# -gt 0 ]; do
		case "$1" in
			--version | --agent-port | --admin-email)
				[ $# -gt 1 ] || die "$1 needs a value"
				case "$1" in
					--version) version=$2 ;;
					--agent-port) agent_port=$2 ;;
					--admin-email) admin_email=$2 ;;
				esac
				shift 2
				;;
			-h | --help)
				sed -n '2,15s/^# \{0,1\}//p' "$0" 2>/dev/null || true
				exit 0
				;;
			*) die "unknown option: $1" ;;
		esac
	done

	[ "$(id -u)" = 0 ] || die "run it as root, for example with sudo"
	[ "$(uname -s)" = Linux ] || die "the hub runs on Linux only"
	for cmd in curl tar sha256sum systemctl runuser useradd od; do
		command -v "$cmd" > /dev/null || die "$cmd is required"
	done
	case "$(uname -m)" in
		x86_64 | amd64) arch=amd64 ;;
		aarch64 | arm64) arch=arm64 ;;
		*) die "no hub build for $(uname -m); builds exist for amd64 and arm64" ;;
	esac
	case "$agent_port" in
		"" | [1-9] | [1-9][0-9] | [1-9][0-9][0-9] | [1-9][0-9][0-9][0-9] | [1-6][0-9][0-9][0-9][0-9]) ;;
		*) die "--agent-port must be a port number" ;;
	esac

	first_install=true
	[ -f "$ENV_FILE" ] && first_install=false

	if [ -z "$version" ]; then
		latest=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$RELEASES/latest") ||
			die "couldn't reach $RELEASES"
		version=${latest##*/}
	fi
	case "$version" in
		v*) ;;
		*) die "couldn't find the latest release at $RELEASES" ;;
	esac

	tmp=$(mktemp -d)
	echo_off=""
	trap 'rm -rf "$tmp"; [ -z "$echo_off" ] || stty echo < /dev/tty' EXIT
	archive="vps_pilot-$version-linux-$arch.tar.gz"
	say "Downloading $archive"
	curl -fsSL -o "$tmp/$archive" "$RELEASES/download/$version/$archive" ||
		die "couldn't download $version for $arch"
	curl -fsSL -o "$tmp/SHA256SUMS" "$RELEASES/download/$version/SHA256SUMS" ||
		die "couldn't download SHA256SUMS for $version"
	(cd "$tmp" && grep " $archive\$" SHA256SUMS | sha256sum -c - > /dev/null 2>&1) ||
		die "$archive doesn't match SHA256SUMS"
	tar -xzf "$tmp/$archive" -C "$tmp"
	[ -f "$tmp/vps-pilot-hub.service" ] ||
		die "$version has no systemd unit; this script installs v0.7.0 or later"

	if ! id "$SVC_USER" > /dev/null 2>&1; then
		useradd --system --home-dir "$DATA_DIR" --shell /usr/sbin/nologin "$SVC_USER"
	fi
	install -m 0755 "$tmp/vps_pilot" "$BIN"
	install -m 0644 "$tmp/vps-pilot-hub.service" "$UNIT"
	install -d -m 0700 "$CONF_DIR"
	umask 077
	if [ "$first_install" = true ]; then
		secret=$(od -An -tx1 -N32 /dev/urandom | tr -d ' \n')
		sed "s/^TOKEN_SECRET=.*/TOKEN_SECRET=$secret/" "$tmp/hub.env.example" > "$ENV_FILE"
	fi
	[ -z "$agent_port" ] || set_env TCP_SERVER_PORT "$agent_port"
	chmod 600 "$ENV_FILE"

	systemctl daemon-reload
	systemctl enable vps-pilot-hub > /dev/null 2>&1
	systemctl restart vps-pilot-hub

	say "Waiting for the hub to start"
	i=0
	until curl -fs -o /dev/null "$HUB_URL/"; do
		[ $i -lt 30 ] || die "the hub didn't start within 30 s. See: journalctl -u vps-pilot-hub"
		sleep 1
		i=$((i + 1))
	done

	# Again with --admin-email if the first install couldn't create the admin.
	if [ "$first_install" = true ] || [ -n "$admin_email" ]; then
		create_admin "$admin_email"
	fi

	port=$(sed -n 's/^TCP_SERVER_PORT=//p' "$ENV_FILE")
	say "VPS Pilot hub $version is running."
	say "Dashboard: http://<this server>:8080. Agents connect on port ${port:-55001}; allow both through the firewall."
	say "Settings: $ENV_FILE. Data (back it up): $DATA_DIR"
	say "Logs: journalctl -u vps-pilot-hub -f"
}

# Everything is in main, so a download cut short can't run half a script.
main "$@"
