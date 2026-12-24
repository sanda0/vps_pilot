---
title: Configuration
weight: 50
description: The hub's settings, its command-line flags, and what lives in the data directory.
---

The hub is configured with environment settings and a few command-line
flags. Where the settings live depends on how you [installed it](/docs/install/):

- **Install script:** `/etc/vps-pilot-hub/hub.env`. Restart with
  `sudo systemctl restart vps-pilot-hub` after a change.
- **Docker Compose:** `.env` next to `compose.yaml`.
- **From source:** a `.env` file, described below.

The agent has its own options, listed on the [Agent](/docs/agent/#options) page.

## The .env file

Start from the example:

```sh
cd server
cp .env.example .env
```

The hub reads `.env` from the directory it's started in. If the file is
missing it logs a warning and uses the environment only. Real environment
variables always win over values in the file.

| Variable | Default | Description |
| --- | --- | --- |
| `TOKEN_SECRET` | generated | Signs login sessions (JWT). Unset: a random one, created on first start and kept in `$DB_PATH/token-secret`. To set your own: `openssl rand -hex 32`. |
| `TOKEN_LIFESPAN` | `60` | Session lifetime in minutes. The example file sets `10080` (7 days). |
| `COOKIE_SECURE` | automatic | The session cookie's `Secure` flag. Unset: on when the request came over HTTPS, directly or through a proxy that sets `X-Forwarded-Proto`. Set `true` or `false` to force it. |
| `HUB_HOST` | all interfaces | Address the dashboard and API listen on. Set `127.0.0.1` when a reverse proxy on the same machine serves them. The `-host` flag overrides it. |
| `HUB_PORT` | `8080` | Dashboard and API port. The `-port` flag overrides it. |
| `DB_PATH` | `./data` | Directory for the databases and the agent TLS certificate. A leading `~` means your home directory. The install script's service sets `/var/lib/vps-pilot-hub`, and the Docker image `/data`. |
| `AGENT_PORT` | `55001` | Agent channel port. The `-agent-port` flag overrides it. Before v0.10.0 it was called `TCP_SERVER_PORT`, which still works. |
| `AGENT_TLS_CERT`, `AGENT_TLS_KEY` | self-signed in `$DB_PATH/tls` | Paths to your own certificate and key for the agent channel, from v0.10.0. Set both or neither. The `-agent-tls-cert` and `-agent-tls-key` flags override them. |
| `MAIL_HOST` | none | SMTP server for email alerts. |
| `MAIL_PORT` | none | SMTP port. The example file sets `587`. |
| `MAIL_USERNAME` | none | SMTP user. |
| `MAIL_PASSWORD` | none | SMTP password. |
| `MAIL_FROM_ADDRESS` | none | Sender address, for example `noreply@example.com`. |
| `MAIL_TLS_SKIP_VERIFY` | `false` | From v0.10.0. `true` sends email even if the SMTP server has no valid TLS certificate or no encryption. See [Alerts](/docs/alerts/#email). |

Email alerts need the first five `MAIL_` settings. If one is missing, the hub skips
email and logs why. See [Alerts](/docs/alerts/#email).

## Command-line flags

| Flag | Default | Description |
| --- | --- | --- |
| `-port` | `8080` | Dashboard and API port. Falls back to `HUB_PORT`. |
| `-host` | all interfaces | Dashboard and API address. Falls back to `HUB_HOST`. |
| `-agent-port` | `55001` | Agent channel (TLS) port. Falls back to `AGENT_PORT`. |
| `-agent-tls-cert`, `-agent-tls-key` | self-signed in `$DB_PATH/tls` | Your own certificate and key for the agent channel. Set both or neither. Fall back to `AGENT_TLS_CERT` and `AGENT_TLS_KEY`. |
| `-migrate` | | Apply database migrations and exit. |
| `-create-superuser` | | Create an admin login (email and password) and exit. |
| `-version` | | Print the hub's version and exit. |

```sh
./vps_pilot -port 3000            # dashboard on :3000
./vps_pilot -agent-port 6000      # agent channel on :6000
./vps_pilot -migrate              # migrate and exit
./vps_pilot -host 127.0.0.1       # only reachable from this machine
./vps_pilot -create-superuser     # add an admin
```

Migrations also run automatically every time the hub starts.

## The data directory

Everything the hub keeps lives in `DB_PATH`:

| Path | Contents |
| --- | --- |
| `operational.db` | Users and their roles, nodes, join tokens, alerts, projects, scan settings, and the history of command runs, backups and cron jobs. |
| `timeseries.db` | CPU, memory, disk and network history. |
| `tls/agent-hub.crt`, `tls/agent-hub.key` | The agent channel certificate, created on first start. |
| `token-secret` | Signs login sessions when `TOKEN_SECRET` is unset. Deleting it signs everyone out. |

Back up the whole directory. Losing `tls/` changes the certificate
fingerprint, and then every agent refuses to connect until you re-enroll it.

Metrics are kept for **7 days**. Once an hour the hub deletes anything older.

## Run the hub in production

Use the [install script](/docs/install/) or [Docker Compose](/docs/install/#with-docker-compose).
The script can put the dashboard on a domain behind Nginx or Apache with
HTTPS, and [Install the hub](/docs/install/#a-reverse-proxy-by-hand) shows
what any other proxy needs. The agent channel on `55001` is TLS already and
doesn't go through the proxy. Open it to your servers only, if your firewall
allows that. The [Security](/docs/security/#checklist) page has the full
checklist.
