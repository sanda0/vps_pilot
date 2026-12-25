# VPS Pilot

VPS Pilot is a **server monitoring and management platform** designed for private VPS servers.  
It provides real-time monitoring, systemd service monitoring, alerting, and project management (run declared commands, read logs, back up, cron jobs) — all from a single dashboard. Agents dial out to the hub, so your servers need no open ports.

[![A tour of the VPS Pilot dashboard: servers, live metrics, services, running a deploy, logs and backups](docs/tour.webp)](https://vpspilot.dev)

---

## ✨ Features

### 📊 Real-time Monitoring
- A lightweight Rust agent ([agent/](agent/)) on each node (server), enrolled with a one-time join token
- Agents send system metrics to the central server over TLS ([protocol](docs/PROTOCOL.md)):
  - **CPU usage**
  - **Memory usage**
  - **Network statistics**
  - **Disk usage** of the root filesystem
- Metrics are visualized in the dashboard with selectable time ranges:
  - 5 minutes, 15 minutes, 1 hour, 1 day, 2 days, 7 days
- Real-time updates via WebSocket connection
- Interactive charts with historical data

---

### 🧩 Service Monitoring
- Every systemd service on each server, read by the agent over D-Bus without root: state, uptime, restarts, memory and CPU
- Filter by running, failed or starred, and search
- Star the services that matter and get alerted when one fails, goes away, keeps restarting or recovers
- Read-only: restarting a service is a command you declare in `config.vpspilot.json`

---

### 🚨 Smart Alerting
- Configure alerts based on metric thresholds, or on starred services
- Admins set where alerts go once, under **Settings → Notifications**, with a test button:
  - **Discord** ✅
  - **Email** ✅
  - **Slack** ✅
- Alert conditions on CPU, memory, disk, network and services

---

### 🤖 AI Assistants (MCP)
- Connect Claude Code, Claude Desktop or another MCP client to the hub at `/mcp`, with a token from **Settings → API tokens**
- Viewer tokens read what the dashboard shows. Operator tokens can also run declared commands, start backups and rescan projects
- Admins see every call under **Settings → Audit log**
- What the tools return goes to the AI provider: read [AI assistants](https://vpspilot.dev/docs/mcp/) first

---

### 🚀 Projects Management
- Each node can have multiple projects; each needs a `config.vpspilot.json` in its directory
- Agents find these files under their project directories (`--projects-dir`, default `/var/www` and `/home`, 4 levels deep) and report them to the hub
- Per node, in **Projects → Scan settings**: automatic scan on/off, scan interval, **Rescan now**, and the problems from the last scan (broken configs, rejected paths)
- **Projects → Add project** points a node's agent at a directory the search doesn't reach. The agent only accepts it inside its project directories unless started with `--allow-any-project-path`
- **Run** a command declared in the file from the project page, with live output and a history of every run. The agent runs it as the owner of `config.vpspilot.json`
- **Read** the files in the log folders the file declares from the project page, and follow one live. The agent reads them as the owner of `config.vpspilot.json`
- **Back up** the folders, env file and database dump the file declares into a zip on the server, on a schedule set in the file or with **Back up now**, and optionally upload it to S3-compatible storage. The agent backs up as the owner of `config.vpspilot.json`
- **Cron jobs**: the agent runs the commands the file lists under `cron` on their schedules, as the owner of `config.vpspilot.json`, even while the hub is down. The project page shows each job's last run, status and output

**Sample `config.vpspilot.json`:**
```json
{
  "name": "meta ads dashboard",
  "tech": ["laravel", "react", "mysql"],
  "logs": ["storage/logs"],
  "commands": [
    { "name": "node build", "command": "npm run build" },
    { "name": "php build", "command": "composer install" },
    { "name": "scheduler", "command": "php artisan schedule:run" }
  ],
  "cron": [
    { "command": "scheduler", "schedule": "* * * * *" }
  ],
  "backups": {
    "env_file": ".env",
    "zip_file_name": "project_backup",
    "database": {
      "connection": "DB_CONNECTION",
      "host": "DB_HOST",
      "port": "DB_PORT",
      "username": "DB_USERNAME",
      "password": "DB_PASSWORD",
      "database_name": "DB_DATABASE"
    },
    "dir": [
      "storage/app",
      "database/companies"
    ],
    "schedule": "daily",
    "at": "03:00",
    "local_dir": "../backups/meta-ads",
    "retention_days": 7,
    "s3": {
      "access_key": "S3_ACCESS_KEY",
      "secret_key": "S3_SECRET_KEY",
      "bucket": "my-backups",
      "region": "us-east-1",
      "endpoint": "https://us-east-1.linodeobjects.com",
      "prefix": "meta-ads/"
    }
  }
}
```

The `database` and `s3` keys are the *names* of variables in `env_file`, so passwords and keys stay on the server. Every field is described in the [projects docs](https://vpspilot.dev/docs/projects/).

---

### ⏲️ Cron Jobs
- Each `cron` entry names one of the project's `commands` and a five-field schedule (or `@hourly`, `@daily`, `@weekly`, `@monthly`) in the server's time zone
- The agent runs the jobs itself, with the same checks as **Run**, and skips a run that would overlap the same command
- The project's **Cron jobs** card shows each job's schedule, last run, status and output, and its recent runs. The dashboard can't add, change or start a job

---

## 🛠️ Tech Stack

| Component          | Technology        |
|--------------------|-------------------|
| **Agent**          | Rust              |
| **Central Server** | Golang            |
| **Dashboard**      | React + Vite      |
| **Database**       | SQLite (dual DB)  |
| **Deployment**     | Single executable |

### Architecture
- **Operational DB**: Users, nodes, alerts, projects, command runs, backup runs, API tokens, MCP audit log
- **Timeseries DB**: Metrics data (CPU, Memory, Network stats)
- **Embedded UI**: React app bundled into Go binary
- **Agent channel**: TLS server that receives metrics from enrolled agents (default port `55001`)
- **HTTP/WebSocket**: REST API + real-time data streaming (default port `8080`)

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
