---
title: Quick start
weight: 10
description: Install the hub, log in and connect your first server in about ten minutes.
---

You need a Linux server for the hub (amd64 or arm64) with `sudo`, and the
servers you want to watch. The hub can run on one of them. For the dashboard
on its own domain over HTTPS, point the domain's DNS at the hub's server
first.

## 1. Install the hub

On the hub's server:

```sh
curl -fsSL https://vpspilot.dev/install-hub.sh | sudo sh
```

It installs the hub as a systemd service and asks for:

- the first admin's email and password, which you log in with;
- a domain, such as `vps.example.com`, or nothing to use port `8080`;
- with a domain, Nginx or Apache, and whether to get a Let's Encrypt
  certificate.

Open ports `80`, `443` and `55001` in the firewall, or `8080` and `55001`
without a domain. [Install the hub](/docs/install/) has the options for an
unattended install, Docker Compose, and how to move a hub you already run.
To build from source instead, see [Building from source](/docs/building/).

## 2. Log in

Open `https://vps.example.com` (or `http://<server>:8080`) and log in with
the admin's email and password.

## 3. Connect a server

1. In the dashboard, open **Nodes → Add node**. It shows a command with a
   join token. The token works once and expires after an hour.
2. Run the command on the server you want to watch:

```sh
curl -fsSL https://vpspilot.dev/install-agent.sh \
  | sudo VPS_PILOT_TOKEN=vpsp1.… sh -s -- --hub vps.example.com:55001
```

The script installs the agent as a systemd service. The agent enrolls, saves
its credentials in `/var/lib/vps-pilot-agent/state.json` and starts sending
stats every five seconds; it doesn't need the token again. The server must
be able to reach the hub on port `55001`.

The new node appears under **Nodes**, named after the server's hostname.

## 4. Invite your team

Under **Settings → Users**, add an account for each person, as a viewer,
an operator or an admin. See [Users and roles](/docs/users/).

## Next steps

- Add a `config.vpspilot.json` to your projects to run commands, read logs,
  back up and schedule cron jobs: see [Projects](/docs/projects/).
- Get a message when a server runs hot: see [Alerts](/docs/alerts/).
- Agent options and exit codes: see [Agent](/docs/agent/).
- Every hub setting: see [Configuration](/docs/configuration/).
