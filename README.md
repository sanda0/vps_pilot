# VPS Pilot

VPS Pilot is a **server monitoring and management platform** designed for private VPS servers.  
It provides real-time monitoring, systemd service monitoring, alerting, and project management (run declared commands, read logs, back up, cron jobs) — all from a single dashboard. Agents dial out to the hub, so your servers need no open ports.

[![A tour of the VPS Pilot dashboard: servers, live metrics, services, running a deploy, logs and backups](docs/tour.webp)](https://vpspilot.dev)

---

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

## 🔐 Security Notes

- If you set your own `TOKEN_SECRET`, make it long and random (`openssl rand -hex 32`); if not, the hub generates one in `data/`
- Keep the `data/` directory in a secure, backed-up location
- Use HTTPS in production (put a reverse proxy like nginx or Caddy in front)
- Agents authenticate with a per-node key issued at enrollment; join tokens are single-use and expire after 1 hour
- Keep `data/tls/` with the database: agents pin the hub certificate's fingerprint, so losing it means re-enrolling every agent
- Optionally restrict TCP port `55001` to your servers' IPs via firewall rules
- Agents dial out to the hub; servers need no open ports
- The hub sends command *names*, never command strings: an agent only runs, reads or backs up what its project's `config.vpspilot.json` declares, as the owner of that file
- Backup zips stay on the server and in the project's bucket; database passwords and S3 keys are read from the env file on the server, never sent to the hub

---

## 🐛 Troubleshooting

**Build fails:**
```sh
# Check the frontend builds cleanly
cd client && bun run build

# Check the Go code compiles
cd server && go build .
```

**Server won't start:**
```sh
# Check if port 8080 is already in use
lsof -i :8080

# Check database directory permissions
ls -la server/data/

# Verify .env exists
ls -la server/.env
```

**UI doesn't load after build:**
```sh
# Check that dist was copied into the server
ls server/cmd/app/dist/

# If missing, rebuild
./build.sh
```

**Metrics not showing up:**
- Ensure the agent is installed, enrolled (**Nodes → Add node**) and running on the target node
- If the agent exits with code `3`, its credentials were rejected; re-enroll it from the node page
- Check that TCP port `55001` is open and reachable from the node
- Verify the node is registered in the dashboard

---

## 📅 Roadmap

- [x] Real-time metrics collection (CPU, Memory, Network, Disk)
- [x] WebSocket-based live updates
- [x] Discord alert integration
- [x] Email alert integration
- [x] Slack alert integration
- [x] SQLite dual-database architecture
- [x] Embedded UI in single binary
- [x] User authentication with JWT
- [x] Authenticated agent enrollment + TLS on the agent channel
- [x] Rust agent in this repo (`agent/`)
- [x] Project discovery via `config.vpspilot.json` (per-node scan settings, manual paths)
- [x] Run named project commands (declared in the config file only) with audit log
- [x] Log tailing for declared log folders
- [x] Project backups (database + directories)
- [x] Cron jobs declared per project
- [x] Install script + systemd unit for the agent
- [x] Docker Compose deployment
- [x] Multi-user support with roles
- [x] Hub install script (Nginx or Apache, Let's Encrypt, systemd)
- [x] Service monitoring (systemd units, alerts on failure)
- [x] MCP server for Claude Code and Claude Desktop
- [ ] API documentation (Swagger)
- [ ] Mobile app

---

## 🤝 Contributing

Contributions are welcome! [CONTRIBUTING.md](CONTRIBUTING.md) has the full guide, and everyone follows the [Code of Conduct](CODE_OF_CONDUCT.md). Report security problems privately as described in [SECURITY.md](SECURITY.md). Before you start:

- Read [SCOPE.md](SCOPE.md): it lists what VPS Pilot does and what belongs in other tools.
- Keep pull requests under 1000 changed lines and each commit under 200, with one concern per pull request.
- Run `make lint test` before pushing.
- If your change affects users, add a line to [CHANGELOG.md](CHANGELOG.md). [RELEASING.md](RELEASING.md) explains versions and releases.

---

## 🧑‍💻 Author

Made with ❤️ by [Sandakelum](https://github.com/sanda0)

---

## 📜 License

This project is licensed under the [MIT License](LICENSE).

---

## 🔗 Links

- **Website**: https://vpspilot.dev
- **Agent**: [agent/](agent/) · [protocol](docs/PROTOCOL.md)
- **MCP server**: [design](docs/MCP.md)
- **Issues**: https://github.com/sanda0/vps_pilot/issues
- **Documentation**: [docs/](docs/)

---

**⭐ Star this repo if you find it useful!**
