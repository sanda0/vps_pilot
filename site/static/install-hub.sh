#!/bin/sh
# Installs or upgrades the VPS Pilot hub as a systemd service.
#
#   curl -fsSL https://vpspilot.dev/install-hub.sh | sudo sh
#
# Options:
#   --version vX.Y.Z     Release to install. Default: the latest release.
#   --agent-port PORT    Port agents connect to (TLS). Default: 55001.
#   --admin-email EMAIL  Email of the first admin. Asked for if left out.
#   --domain DOMAIN      Serve the dashboard on DOMAIN through a reverse proxy
#                        (Debian and Ubuntu). Asked for on the first install.
#   --web-server NAME    nginx or apache. Default: the one installed, or nginx.
#   --tls-email EMAIL    Email for Let's Encrypt expiry notices. Default: the
#                        admin's email.
#   --no-tls             Don't get a Let's Encrypt certificate for the domain.
#
# The first install asks for the admin's email and password on the terminal.
# Without a terminal, pass --admin-email and the password in
# VPS_PILOT_ADMIN_PASSWORD. Running it again upgrades the hub and keeps its
# settings and data; --agent-port replaces the saved port, and --admin-email
# creates the admin if the first install couldn't. With a domain, the hub
# listens on 127.0.0.1 only and the web server forwards the domain to it,
# over HTTPS with a Let's Encrypt certificate once the domain points here.
set -eu

RELEASES="${VPS_PILOT_RELEASES:-https://github.com/sanda0/vps_pilot/releases}"
BIN=/usr/local/bin/vps_pilot
UNIT=/etc/systemd/system/vps-pilot-hub.service
CONF_DIR=/etc/vps-pilot-hub
ENV_FILE=$CONF_DIR/hub.env
DATA_DIR=/var/lib/vps-pilot-hub
SVC_USER=vps-pilot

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

# env_value KEY prints KEY's value from the env file.
env_value() { sed -n "s/^$1=//p" "$ENV_FILE"; }
hub_port() { p=$(env_value HUB_PORT); printf '%s' "${p:-8080}"; }

wait_hub() {
	say "Waiting for the hub to start"
	i=0
	until curl -fs -o /dev/null "http://127.0.0.1:$(hub_port)/"; do
		[ $i -lt 30 ] || die "the hub didn't start within 30 s. See: journalctl -u vps-pilot-hub"
		sleep 1
		i=$((i + 1))
	done
}

valid_domain() {
	case "$1" in
		*[!A-Za-z0-9.-]* | .* | *. | *..* | -* | *-) return 1 ;;
		*.*) return 0 ;;
		*) return 1 ;;
	esac
}

pkg_install() {
	command -v apt-get > /dev/null ||
		die "the web server setup supports Debian and Ubuntu (apt-get); set up $1 by hand"
	say "Installing $*"
	{ apt-get update -qq && DEBIAN_FRONTEND=noninteractive apt-get install -y -qq "$@"; } > /dev/null 2>&1 ||
		die "couldn't install $*"
}

setup_nginx() {
	[ -d /etc/nginx/sites-available ] || pkg_install nginx
	conf=/etc/nginx/sites-available/vps-pilot
	cat > "$conf" <<EOF
# VPS Pilot dashboard, written by install-hub.sh (re-running it with
# --domain rewrites this file).
map \$http_upgrade \$vps_pilot_connection {
	default upgrade;
	'' close;
}

server {
	listen 80;
	listen [::]:80;
	server_name $1;

	location / {
		proxy_pass http://127.0.0.1:$2;
		proxy_http_version 1.1;
		# The hub checks WebSocket origins against Host, puts it in join
		# tokens, and marks cookies Secure when the proto is https.
		proxy_set_header Host \$host;
		proxy_set_header X-Forwarded-Proto \$scheme;
		proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
		proxy_set_header Upgrade \$http_upgrade;
		proxy_set_header Connection \$vps_pilot_connection;
		# Live command output and followed logs stay open.
		proxy_read_timeout 1h;
		proxy_send_timeout 1h;
	}
}
EOF
	chmod 644 "$conf"
	ln -sf "$conf" /etc/nginx/sites-enabled/vps-pilot
	nginx -t > /dev/null 2>&1 || die "nginx rejected $conf; see: nginx -t"
	systemctl enable nginx > /dev/null 2>&1
	systemctl reload-or-restart nginx
}

setup_apache() {
	[ -d /etc/apache2/sites-available ] || pkg_install apache2
	conf=/etc/apache2/sites-available/vps-pilot.conf
	cat > "$conf" <<EOF
# VPS Pilot dashboard, written by install-hub.sh (re-running it with
# --domain rewrites this file).
<VirtualHost *:80>
	ServerName $1
	# The hub checks WebSocket origins against Host, puts it in join tokens,
	# and marks cookies Secure when the proto is https.
	ProxyPreserveHost On
	ProxyRequests Off
	RequestHeader set X-Forwarded-Proto expr=%{REQUEST_SCHEME}
	# upgrade=websocket needs Apache 2.4.47 or later. Live command output and
	# followed logs stay open, hence the hour-long timeout.
	ProxyPass / http://127.0.0.1:$2/ upgrade=websocket timeout=3600
	ProxyPassReverse / http://127.0.0.1:$2/
</VirtualHost>
EOF
	chmod 644 "$conf"
	a2enmod -q proxy proxy_http headers > /dev/null
	a2ensite -q vps-pilot > /dev/null
	apache2ctl configtest > /dev/null 2>&1 ||
		die "Apache rejected $conf (it needs 2.4.47 or later); see: apache2ctl configtest"
	systemctl enable apache2 > /dev/null 2>&1
	systemctl reload-or-restart apache2
}

# setup_tls DOMAIN SERVER EMAIL gets a Let's Encrypt certificate with certbot,
# which also redirects HTTP to HTTPS and renews it on a timer. A failure
# leaves the dashboard on HTTP and says how to try again.
setup_tls() {
	pkg_install certbot "python3-certbot-$2"
	args="--$2 -d $1 --non-interactive --agree-tos --redirect --keep-until-expiring"
	if [ -n "$3" ]; then
		args="$args -m $3"
	else
		args="$args --register-unsafely-without-email"
	fi
	say "Getting a Let's Encrypt certificate for $1"
	# shellcheck disable=SC2086 # args holds several words
	if certbot $args > "$tmp/certbot.log" 2>&1; then
		scheme=https
		return
	fi
	tail -n 5 "$tmp/certbot.log" >&2
	say "Couldn't get a certificate, so the dashboard stays on http://$1."
	say "Once $1 points at this server and port 80 is open, run: certbot $args"
}

# setup_proxy DOMAIN SERVER points the web server at the hub, then makes the
# hub listen on 127.0.0.1 only, so plain HTTP isn't reachable from outside.
setup_proxy() {
	other=nginx
	[ "$2" = nginx ] && other=apache2
	if systemctl is-active --quiet "$other" 2> /dev/null; then
		die "$other is running and holds port 80: use it (--web-server) or stop it first"
	fi
	"setup_$2" "$1" "$(hub_port)"
	if [ "$(env_value HUB_HOST)" != 127.0.0.1 ]; then
		set_env HUB_HOST 127.0.0.1
		systemctl restart vps-pilot-hub
		wait_hub
	fi
	say "$2 serves the dashboard at http://$1"
}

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
	# Keep the command's prompts out of the terminal; its last line says if it worked.
	out=$(cd "$DATA_DIR" && printf '%s\n%s\n' "$email" "$password" |
		runuser -u "$SVC_USER" -- env DB_PATH="$DATA_DIR" "$BIN" -create-superuser 2>&1) || true
	case "$out" in
		*"User created with id"*)
			say "Admin $email created."
			admin_email=$email
			;;
		*) die "couldn't create the admin. Try: cd $DATA_DIR && sudo -u $SVC_USER DB_PATH=$DATA_DIR $BIN -create-superuser" ;;
	esac
}

main() {
	version=""
	agent_port=""
	admin_email=""
	domain=""
	web_server=""
	tls_email=""
	tls=true
	while [ $# -gt 0 ]; do
		case "$1" in
			--no-tls)
				tls=false
				shift
				;;
			--version | --agent-port | --admin-email | --domain | --web-server | --tls-email)
				[ $# -gt 1 ] || die "$1 needs a value"
				case "$1" in
					--version) version=$2 ;;
					--agent-port) agent_port=$2 ;;
					--admin-email) admin_email=$2 ;;
					--domain) domain=$2 ;;
					--web-server) web_server=$2 ;;
					--tls-email) tls_email=$2 ;;
				esac
				shift 2
				;;
			-h | --help)
				sed -n '2,/^set -eu$/{/^set -eu$/d;s/^# \{0,1\}//p;}' "$0" 2>/dev/null || true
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
	[ -z "$domain" ] || valid_domain "$domain" || die "--domain must be a domain name, e.g. vps.example.com"
	case "$web_server" in
		"" | nginx | apache) ;;
		*) die "--web-server must be nginx or apache" ;;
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
	# AGENT_PORT is the setting's name since v0.10.0; older hubs only know
	# TCP_SERVER_PORT, which newer ones still read if AGENT_PORT isn't set.
	port_key=TCP_SERVER_PORT
	if grep -q '^AGENT_PORT=' "$tmp/hub.env.example"; then
		port_key=AGENT_PORT
	fi
	if [ -n "$agent_port" ]; then
		set_env "$port_key" "$agent_port"
		[ "$port_key" = TCP_SERVER_PORT ] || sed -i '/^TCP_SERVER_PORT=/d' "$ENV_FILE"
	fi
	chmod 600 "$ENV_FILE"

	systemctl daemon-reload
	systemctl enable vps-pilot-hub > /dev/null 2>&1
	systemctl restart vps-pilot-hub
	wait_hub

	# Again with --admin-email if the first install couldn't create the admin.
	if [ "$first_install" = true ] || [ -n "$admin_email" ]; then
		create_admin "$admin_email"
	fi

	if [ -z "$domain" ] && [ "$first_install" = true ] && has_tty; then
		ask "Domain for the dashboard, e.g. vps.example.com (blank: use port $(hub_port)): "
		domain=$REPLY
		while [ -n "$domain" ] && ! valid_domain "$domain"; do
			ask "That isn't a domain name. Domain (blank to skip): "
			domain=$REPLY
		done
	fi
	if [ -n "$domain" ]; then
		if [ -z "$web_server" ]; then
			default=nginx
			[ -d /etc/apache2 ] && [ ! -d /etc/nginx ] && default=apache
			web_server=$default
			if has_tty; then
				ask "Web server, nginx or apache [$default]: "
				case "$REPLY" in nginx | apache) web_server=$REPLY ;; esac
			fi
		fi
		setup_proxy "$domain" "$web_server"
		scheme=http
		if [ "$tls" = true ] && [ "$first_install" = true ] && has_tty; then
			ask "Get a free Let's Encrypt certificate for $domain? It must point at this server already [Y/n]: "
			case "$REPLY" in [Nn]*) tls=false ;; esac
		fi
		if [ "$tls" = true ]; then
			[ -n "$tls_email" ] || tls_email=$admin_email
			setup_tls "$domain" "$web_server" "$tls_email"
		fi
	fi

	port=$(env_value "$port_key")
	[ -n "$port" ] || port=$(env_value TCP_SERVER_PORT)
	say "VPS Pilot hub $version is running."
	if [ -n "$domain" ]; then
		web_ports=80
		[ "$scheme" = http ] || web_ports="80, 443"
		say "Dashboard: $scheme://$domain. Agents connect to $domain:${port:-55001}; allow ports $web_ports and ${port:-55001} through the firewall."
	else
		say "Dashboard: http://<this server>:$(hub_port). Agents connect on port ${port:-55001}; allow both through the firewall."
	fi
	say "Settings: $ENV_FILE. Data (back it up): $DATA_DIR"
	say "Logs: journalctl -u vps-pilot-hub -f"
}

# Everything is in main, so a download cut short can't run half a script.
main "$@"
