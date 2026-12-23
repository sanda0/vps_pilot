---
title: AI assistants (MCP)
linkTitle: AI assistants
weight: 47
description: Connect Claude Code, Claude Desktop or another MCP client to the hub, choose what it may do, and see every call it made.
---

{{< callout soon >}}
The MCP server is part of the next release, v0.9.0. No released hub has it yet.
{{< /callout >}}

The hub speaks the [Model Context Protocol](https://modelcontextprotocol.io)
(MCP), so an AI assistant can read what the dashboard shows. You can ask
"which of my servers is short on disk?" or "why did last night's backup
fail?", and with an operator's token it can also run a project's declared
commands. It's built into the hub: agents don't change, and there is nothing
else to install.

{{< callout warning >}}
Whatever a tool returns, including log lines, command output and full command
lines, goes to the assistant and its AI provider. Don't connect one if your
projects hold data you can't share. Read [Stay safe](#stay-safe) first.
{{< /callout >}}

## Connect

You need a hub the machine running the assistant can reach. It doesn't have
to be public: a VPN or an SSH tunnel works too. Use HTTPS, because anyone who
can read plain HTTP traffic can copy the token. Nginx and Apache as the
[install script](/docs/install/) sets them up need no extra configuration.

In the dashboard, open **Settings → API tokens** and choose **Create token**:

- **Name**: the machine or client it's for. Use a separate token for each, so
  you can revoke one alone.
- **Role**: viewer unless the assistant should also start things. It can't be
  higher than your own role.
- **Expires after**: 30 days, 90 days, 1 year or never.

The dashboard then shows the token **once**, inside ready-made setup for each
client.

### Claude Code

```sh
claude mcp add --scope user --transport http vps-pilot https://vps.example.com/mcp \
  --header "Authorization: Bearer vpspat_…"
```

This connects Claude Code in every folder. Without `--scope user`, it connects
only in the one where you run the command. `claude mcp list` shows whether it's
connected.

### Claude Desktop

Claude Desktop connects through the
[`mcp-remote`](https://www.npmjs.com/package/mcp-remote) bridge, which needs
Node.js. Open **Settings → Developer → Edit Config**, add the server, and
restart the app:

```json
{
  "mcpServers": {
    "vps-pilot": {
      "command": "npx",
      "args": [
        "-y",
        "mcp-remote",
        "https://vps.example.com/mcp",
        "--header",
        "Authorization:${AUTH_HEADER}"
      ],
      "env": { "AUTH_HEADER": "Bearer vpspat_…" }
    }
  }
}
```

If the hub is on plain HTTP and not on the same machine, `mcp-remote` also
needs `"--allow-http"` at the end of `args`.

### Other clients

Any client that supports MCP over streamable HTTP works. The address is
`/mcp` on the dashboard's domain, and every request needs the header
`Authorization: Bearer <token>`. OAuth isn't supported.

## What it can do

Every token can use the read tools:

| Tool | Returns |
| --- | --- |
| `list_nodes`, `get_node` | Servers, whether they're online, and their system information |
| `get_metrics` | Minimum, average, maximum and latest CPU, memory, disk and network over 5 minutes to 7 days |
| `list_alerts` | A server's alert rules, but not where alerts are sent |
| `list_services` | A server's systemd services |
| `list_projects`, `get_project` | Projects, with their commands, log folders, backups and cron jobs |
| `list_command_runs`, `get_command_run` | A project's command runs and their output |
| `list_backups`, `list_cron_runs` | A project's backups, and its cron runs with their output |
| `list_log_files`, `tail_log` | Files in a project's declared log folders, and the end of one |

Operator and admin tokens can also use the action tools:

| Tool | Does |
| --- | --- |
| `run_command` | Runs a command a project declares, by name. It waits up to 20 seconds, then returns the output so far; `get_command_run` returns the rest |
| `start_backup` | The same as **Back up now** |
| `rescan_projects` | Asks a server's agent to look for projects again |

The assistant can't do more than you can in the dashboard. It can't run a
command that isn't in `config.vpspilot.json`, read a file outside the declared
log folders, or manage users, tokens, servers or alerts. Logs and output are
cut to their last 64 KiB per answer.

## Tokens

- The hub checks the role on every call. A token gets the lower of its own
  role and yours, so lowering a user's role limits their tokens at once.
- Revoke a token under **Settings → API tokens**. It stops working right away.
- Resetting a user's password or removing the user deletes their tokens.
- The hub stores only a hash of each token. If you lose one, revoke it and
  create another.
- API tokens work only on `/mcp`, not on the dashboard's own API.

## See what it did

Admins find every tool call under **Settings → Audit log**: who, with which
token, which tool and arguments, and whether it worked, failed or was refused
because of the role. Entries are kept for 90 days, also after the user or token
is gone. Tool output isn't stored there. Requests without a valid token appear
in the hub's own log instead.

Commands and backups an assistant starts also appear in the project's history,
under the token's user.

## Stay safe

- **Start with a viewer token.** Use an operator token only where you want
  the assistant to start things.
- **Keep confirmations on.** The hub marks the action tools so that clients
  can ask before each call, but asking is up to the client.
- **Expect prompt injection.** Anyone who can write to a log, for example by
  sending a crafted request to your website, can put text there that tries to
  steer the assistant. The hub marks logs and output as untrusted, but an
  assistant may still follow them.
- **Keep secrets out of command lines.** `get_project` and the run history
  include the full command as written in `config.vpspilot.json`. Read
  passwords from an env file instead.
- **Protect the token.** Claude Code and Claude Desktop keep it in a
  configuration file on your machine. Revoke it if the machine is lost.

## Troubleshooting

| You see | Cause |
| --- | --- |
| `401` | The token is wrong, expired or revoked, or the header is missing. |
| "needs the operator role" | The token is a viewer's, or its user is one now. |
| "node is offline" | The agent isn't connected. Logs and actions need it; the other read tools return what the hub has stored. |
| `mcp-remote` refuses the address | The hub is on plain HTTP: see [Claude Desktop](#claude-desktop). |
