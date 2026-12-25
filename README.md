# VPS Pilot

[![Release](https://img.shields.io/github/v/release/sanda0/vps_pilot)](https://github.com/sanda0/vps_pilot/releases/latest)
[![CI](https://github.com/sanda0/vps_pilot/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/sanda0/vps_pilot/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/github/license/sanda0/vps_pilot)](LICENSE)

**One self-hosted dashboard for the handful of Linux servers you run.** See metrics, services and logs, get alerts, run deploys and back up to S3.

The hub is a single Go binary with the dashboard built in. A small Rust agent on each server dials out to it, so the servers you monitor need no open ports. The dashboard can only run commands you've already written into a file on the server.

[![A tour of the VPS Pilot dashboard: servers, live metrics, services, running a deploy, logs and backups](docs/tour.webp)](https://vpspilot.dev)

[Website](https://vpspilot.dev) · [Quick start](https://vpspilot.dev/docs/quick-start/) · [Docs](https://vpspilot.dev/docs/) · [Changelog](CHANGELOG.md)

## Install

### 1. Install the hub

On a Linux server (amd64 or arm64):

```sh
curl -fsSL https://vpspilot.dev/install-hub.sh | sudo sh
```

This installs the latest release as a systemd service and creates your admin login. On Debian and Ubuntu, give it a domain and it also sets up Nginx or Apache with a Let's Encrypt certificate.

Open port `55001` for the agents, plus `80` and `443` with a domain or `8080` without one.

<details>
<summary>Use Docker Compose instead</summary>

```sh
git clone https://github.com/sanda0/vps_pilot.git && cd vps_pilot
echo "TOKEN_SECRET=$(openssl rand -hex 32)" > .env
docker compose up -d --build
docker compose exec hub /vps_pilot -create-superuser
```

</details>

### 2. Connect a server

Log in, open **Nodes → Add node**, and run the command it shows on the server you want to watch. The agent installs as a systemd service, and the server appears in the dashboard.

See [Install the hub](https://vpspilot.dev/docs/install/) for unattended installs, upgrades and reverse proxies, or [build from source](https://vpspilot.dev/docs/building/).

## Features

- **[Metrics](https://vpspilot.dev/docs/):** live CPU, memory, disk and network charts, with up to 7 days of history.
- **[Services](https://vpspilot.dev/docs/services/):** the state, uptime, restarts, memory and CPU of every systemd service.
- **[Alerts](https://vpspilot.dev/docs/alerts/):** Discord, Slack or email when a metric crosses a threshold or a starred service fails.
- **[Commands](https://vpspilot.dev/docs/projects/#run-a-command):** run a deploy or build from the dashboard, with live output and a history of every run.
- **[Logs](https://vpspilot.dev/docs/projects/#read-logs):** read your projects' log files and follow them live.
- **[Backups](https://vpspilot.dev/docs/projects/#back-up):** folders, env file and database dump, on a schedule, with optional upload to S3-compatible storage.
- **[Cron jobs](https://vpspilot.dev/docs/projects/#cron-jobs):** scheduled by the agent, so they run even while the hub is down.
- **[AI assistants](https://vpspilot.dev/docs/mcp/):** a built-in MCP server for Claude Code, Claude Desktop and other clients, with role-limited tokens and an audit log.
- **[Users and roles](https://vpspilot.dev/docs/users/):** viewer, operator and admin accounts.

## You decide what it can do

Metrics and services work as soon as the agent is connected. For commands, logs, backups and cron jobs, add a `config.vpspilot.json` to the project's folder on the server:

```json
{
  "name": "shop",
  "commands": [
    { "name": "deploy", "command": "./deploy.sh" },
    { "name": "scheduler", "command": "php artisan schedule:run" }
  ],
  "cron": [{ "command": "scheduler", "schedule": "* * * * *" }],
  "logs": ["storage/logs"]
}
```

- **The hub sends command names, never command strings.** The agent looks the name up in this file, so even a compromised hub can't run anything you didn't write there.
- **Commands run as the owner of the file**, not automatically as root.
- **Secrets stay on the server.** Backups read database passwords and S3 keys from the project's env file and never send them to the hub.
- **The agent connection uses TLS.** Join tokens work once and expire after an hour.

By default, the agent looks for projects in `/var/www` and `/home`. See [every config field](https://vpspilot.dev/docs/projects/) and the [security docs](https://vpspilot.dev/docs/security/).

VPS Pilot doesn't deploy from Git, provision servers, orchestrate containers or give you a remote shell. [SCOPE.md](SCOPE.md) explains where the line is.

## Development

You need Go 1.25+, Bun, stable Rust and `make`:

```sh
cp server/.env.example server/.env
make install migrate superuser   # one-time setup
make dev                         # hub on :8080, dashboard on http://localhost:5173
```

[CONTRIBUTING.md](CONTRIBUTING.md) covers running a local agent, the repository layout and how to send a pull request. The hub and agent talk over a [documented protocol](docs/PROTOCOL.md).

## Contributing

Bug reports, ideas and pull requests are welcome. Start with [CONTRIBUTING.md](CONTRIBUTING.md) or a [good first issue](https://github.com/sanda0/vps_pilot/labels/good%20first%20issue). Report security problems privately, as described in [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE). Made by [Sandakelum](https://github.com/sanda0).
