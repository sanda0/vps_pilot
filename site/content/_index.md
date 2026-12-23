---
title: VPS Pilot
description: One self-hosted dashboard for the handful of Linux VPSs you run. A single Go binary with SQLite and the UI built in, plus a small Rust agent on each server. Free and open source.
pitch: One self-hosted dashboard for the handful of Linux servers you run. A single Go binary with the UI built in, plus a tiny Rust agent on each server. You stay in control of what it can do.

# Under the pitch: the first things people check before installing an agent.
promises:
  - title: Outbound only, no inbound ports.
    text: The agent dials out to the hub over TLS 1.3, so it works behind NAT and strict firewalls.
  - title: Commands by name, never a shell.
    text: The hub can only run commands written by name in config.vpspilot.json on the server itself.

# Every "available" item is implemented end to end in the code today. Check
# the code before moving anything from "soon" to "available".
available:
  - title: Live metrics
    text: CPU per core, memory, disk and network traffic for every server, charted from the last 5 minutes to the last 7 days, and whether its agent is online right now. Charts refresh every 10 seconds.
  - title: Threshold alerts
    text: Get a Discord, Slack or email message when CPU, memory, disk or network traffic goes over your limit, with a wait you choose between repeats. Set where alerts go once, for every server.
  - title: Service monitoring
    text: See every systemd service on a server, with its state, uptime, restarts, memory and CPU. Star the ones that matter and get an alert when one fails, keeps restarting or recovers. Read-only, and no root needed.
  - title: Project discovery
    text: The agent finds every config.vpspilot.json on the server. Scan settings per server, rescan on demand, and manual paths the agent checks itself.
  - title: Run commands
    text: Run a command a project declares, by name, and watch its output live. It runs as the owner of the config file, and every run is recorded with who started it.
  - title: Read logs
    text: Pick a file in the log folders a project declares and follow it live, or load earlier lines. The agent reads it as the owner of the config file, and the hub stores nothing.
  - title: Backups
    text: Zip the folders, env file and database a project declares on a schedule or with one click, keep them on the server and upload them to S3-compatible storage. Keys stay in the env file on the server.
  - title: Cron jobs
    text: Run a project's commands on the schedules its config declares, as the owner of the config file, even while the hub is down. See each job's last run, status and output.
  - title: Safe enrollment
    text: One-time join tokens, TLS 1.3 with a pinned certificate, and a key per server that you can revoke. Re-enroll a server without losing its history.
  - title: Users and roles
    text: Add your team as viewers, operators or admins. Viewers see everything, operators can also run commands and backups, and only admins manage nodes and users.
  - title: AI assistants
    text: Connect Claude Code, Claude Desktop or another MCP client with a token you can revoke. It reads what the dashboard shows and, only if you allow it, runs declared commands and backups. Admins see every call in an audit log.
  - title: Install in one command
    text: One command installs the hub as a systemd service, puts Nginx or Apache in front of your domain and gets an HTTPS certificate from Let's Encrypt. Or run it with Docker Compose.
  - title: One binary hub
    text: Go, SQLite and the dashboard in a single executable. Seven days of metrics, no external database or service.
  - title: Tiny agent
    text: One Rust binary per server, installed as a systemd service with one command or a .deb. It dials out to the hub, so the server needs no open ports.

soon:
  - A history of past alerts

notList:
  - Deploying from Git, push-to-deploy, GitHub or GitLab integration
  - Provisioning servers
  - Orchestrating containers or Kubernetes
  - Editing files on the server
  - An open shell, or running arbitrary commands
---
