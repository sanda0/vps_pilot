---
title: Install the hub
weight: 15
description: Install, upgrade or move the hub with the install script or Docker Compose, on its own port or on a domain over HTTPS.
---

There are two ways to run the hub on a server: the install script, which runs
it as a systemd service, or Docker Compose. Both keep your data across
upgrades. To build it yourself instead, see
[Building from source](/docs/building/).

## With the install script

On a Linux server (amd64 or arm64):

```sh
curl -fsSL https://vpspilot.dev/install-hub.sh | sudo sh
```

The script downloads the latest release, checks it against the release's
`SHA256SUMS`, and installs the hub as the `vps-pilot-hub` systemd service. On
the first install it then asks for:

1. **The first admin's email and password.** You log in with these.
2. **A domain**, such as `vps.example.com`. Leave it blank to use
   `http://<server>:8080` instead.
3. With a domain: **the web server**, Nginx or Apache, and whether to get a
   free **Let's Encrypt certificate**. The domain's DNS must already point at
   the server for the certificate.

With a domain, the dashboard is served at `https://vps.example.com` and the
hub itself listens on `127.0.0.1` only. Agents connect to the same domain on
port `55001`. Open ports `80`, `443` and `55001` in the firewall (or `8080`
and `55001` without a domain).

### Options

To install without questions, pass the answers as options and the admin's
password in `VPS_PILOT_ADMIN_PASSWORD`:

```sh
curl -fsSL https://vpspilot.dev/install-hub.sh | sudo VPS_PILOT_ADMIN_PASSWORD='…' sh -s -- \
  --admin-email ops@example.com --domain vps.example.com --web-server nginx
```

| Option | Description |
| --- | --- |
| `--version vX.Y.Z` | Release to install. Default: the latest. |
| `--admin-email EMAIL` | The first admin's email. |
| `--domain DOMAIN` | Serve the dashboard on this domain through a reverse proxy. |
| `--web-server nginx\|apache` | Default: the one already installed, otherwise Nginx. |
| `--tls-email EMAIL` | Email for Let's Encrypt expiry notices. Default: the admin's. |
| `--no-tls` | Don't get a certificate. |
| `--agent-port PORT` | Port agents connect to. Default: `55001`. |

The web server setup uses `apt-get`, so it works on Debian and Ubuntu. Apache
needs version 2.4.47 or later (Ubuntu 22.04, Debian 12 and newer). On other
systems, install without `--domain` and
[put a proxy in front yourself](#a-reverse-proxy-by-hand).

If Let's Encrypt fails, for example because DNS doesn't point at the server
yet, the dashboard stays on plain HTTP and the script prints the `certbot`
command to run once it does.

### What goes where

| Path | Contents |
| --- | --- |
| `/usr/local/bin/vps_pilot` | The hub. |
| `/etc/vps-pilot-hub/hub.env` | Settings, readable by root only. See [Configuration](/docs/configuration/). |
| `/var/lib/vps-pilot-hub` | Databases and the agent TLS certificate. **Back it up.** |
| `/etc/nginx/sites-available/vps-pilot` or `/etc/apache2/sites-available/vps-pilot.conf` | The web server site, with a domain. |

The service runs as the `vps-pilot` user with systemd's sandboxing.
`journalctl -u vps-pilot-hub -f` shows its log, and
`sudo systemctl restart vps-pilot-hub` applies changes to `hub.env`.

### Upgrade

Stop the hub and copy its data directory first: going back to an older hub isn't supported.
[Versions and compatibility](/docs/compatibility/) says what stays the same
between releases.

Run the same command again. It replaces the hub and keeps `hub.env`, the
data and your logins. Add `--domain` to move an installed hub onto a domain
later. Running with `--domain` again rewrites the web server site and
renews its certificate setup.

## With Docker Compose

From a checkout of the repository:

```sh
git clone https://github.com/sanda0/vps_pilot.git && cd vps_pilot
echo "TOKEN_SECRET=$(openssl rand -hex 32)" > .env
docker compose up -d --build
docker compose exec hub /vps_pilot -create-superuser
```

The dashboard is on port `8080` and agents connect on `55001`. The data lives
in the `vps_pilot_data` volume; back it up. Settings go in `.env` next to
`compose.yaml`:

| Variable | Default | Description |
| --- | --- | --- |
| `TOKEN_SECRET` | required | Signs logins. |
| `HUB_PORT` | `8080` | Published dashboard port. `127.0.0.1:8080` keeps it local, for a proxy on the same machine. |
| `AGENT_PORT` | `55001` | Agent port, published on the same number inside and out. |
| `TOKEN_LIFESPAN`, `COOKIE_SECURE`, `MAIL_*` | | As in [Configuration](/docs/configuration/). |

To upgrade, `git pull` and run `docker compose up -d --build` again.

## A reverse proxy by hand

Whatever proxy you use, it has to pass the original `Host` header, send
`X-Forwarded-Proto`, and allow WebSocket upgrades with a long read timeout:
live command output, followed logs and the metrics charts use WebSockets.
Set `HUB_HOST=127.0.0.1` in `hub.env` so the hub isn't reachable around the
proxy. Caddy does all of this with:

```text
vps.example.com {
	reverse_proxy 127.0.0.1:8080
}
```

For Nginx, the script's site file is a good template:

```nginx
map $http_upgrade $vps_pilot_connection {
	default upgrade;
	'' close;
}

server {
	listen 80;
	server_name vps.example.com;

	location / {
		proxy_pass http://127.0.0.1:8080;
		proxy_http_version 1.1;
		proxy_set_header Host $host;
		proxy_set_header X-Forwarded-Proto $scheme;
		proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
		proxy_set_header Upgrade $http_upgrade;
		proxy_set_header Connection $vps_pilot_connection;
		proxy_read_timeout 1h;
		proxy_send_timeout 1h;
	}
}
```

The agent port is TLS already and doesn't go through the proxy.

## Move an existing hub

If you run the hub from source (`./vps_pilot` with a `.env` and `./data`),
you can move it to either setup and keep your nodes, history and logins. Stop
the old hub first, and copy its data before the new hub ever starts: a new
hub creates fresh database files, and mixing them with the old ones loses
data.

**To the install script:**

```sh
sudo install -d -m 0700 /etc/vps-pilot-hub /var/lib/vps-pilot-hub
grep -v '^DB_PATH=' /path/to/server/.env | sudo tee /etc/vps-pilot-hub/hub.env > /dev/null
sudo chmod 600 /etc/vps-pilot-hub/hub.env
sudo cp -a /path/to/server/data/. /var/lib/vps-pilot-hub/
curl -fsSL https://vpspilot.dev/install-hub.sh | sudo sh
```

The `DB_PATH` line has to go: the service sets it to `/var/lib/vps-pilot-hub`,
and a value in `hub.env` would override that. Because `hub.env` exists, the
script treats this as an upgrade: it doesn't ask for an admin, and systemd
hands the data to the `vps-pilot` user on start. Add `--domain` to put it on
a domain at the same time.

**To Docker Compose:** create the container and its volume without starting
it, then copy the data in and give it to the hub's user (uid `65532`):

```sh
docker compose build && docker compose create
docker run --rm -v vps_pilot_vps_pilot_data:/data -v /path/to/server/data:/old:ro \
  alpine sh -c 'cp -a /old/. /data/ && chown -R 65532:65532 /data'
docker compose start hub
```

The volume's name starts with the Compose project name, by default the
checkout's directory name (`vps_pilot` above); `docker volume ls` shows it.
Copy `TOKEN_SECRET` from the old `.env` too if you want existing logins to
stay signed in.
