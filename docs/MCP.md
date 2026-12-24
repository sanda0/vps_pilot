# MCP server

> Available since v0.9.0. To connect a client, see [AI assistants](https://vpspilot.dev/docs/mcp/) in the docs. This page is the reference for contributors.

The hub serves the [Model Context Protocol](https://modelcontextprotocol.io) so that AI assistants such as Claude Code and Claude Desktop can read what the dashboard shows and, if allowed, start the same actions. It is part of the hub binary. Agents and the [agent protocol](PROTOCOL.md) don't change.

From v1.0.0, a tool's name and arguments don't change within 1.x: new arguments are optional, and new tools can be added. The wording of results can change, and results can gain fields.

## Transport

- Streamable HTTP at `/mcp`, on the same port and domain as the dashboard.
- Stateless: there are no MCP sessions, and every request carries its token.
- Responses are plain JSON, not event streams, so reverse proxies need no extra configuration. `GET` and `DELETE` return 405.
- Use HTTPS, a VPN or an SSH tunnel. Over plain HTTP, the token can be read on the way.
- The machine running the assistant must be able to reach the hub. The hub doesn't have to be public.

## API tokens

Every request needs `Authorization: Bearer vpspat_…`. Session cookies are not accepted on `/mcp`, and API tokens are not accepted on `/api/v1`.

- Users create and revoke their own tokens, each with a name, a role and an expiry.
- The hub shows a token once and stores only its SHA-256 hash.
- The role defaults to `viewer` and can't be higher than the user's own.
- The role is checked on every request: a token gets the lower of its own role and the user's current one. Lowering a user's role limits their tokens at once.
- Removing a user or resetting their password deletes their tokens.
- A missing, unknown, expired or revoked token gets a 401.

OAuth is not supported.

## Tools

Read tools need the `viewer` role:

| Tool | Returns |
| --- | --- |
| `list_nodes` | Nodes with online status and last seen time |
| `get_node` | One node's status and system information |
| `get_metrics` | Minimum, average, maximum and latest CPU, memory, disk and network over 5 minutes to 7 days |
| `list_alerts` | A node's alert rules, without webhook URLs or email addresses |
| `list_services` | A node's systemd services, as in the Services tab |
| `list_projects` | Projects, optionally for one node |
| `get_project` | One project's commands, log folders, backups and cron jobs |
| `list_command_runs` | A project's command runs |
| `get_command_run` | One run's status and output |
| `list_backups` | A project's backups |
| `list_cron_runs` | A project's cron runs and their output |
| `list_log_files` | Files in the project's declared log folders |
| `tail_log` | The end of one of those files |

Action tools need the `operator` role:

| Tool | Does |
| --- | --- |
| `run_command` | Runs a command *named* in the project's `config.vpspilot.json`. It waits briefly, then returns the run's ID and the output so far; `get_command_run` returns the rest |
| `start_backup` | Same as **Back up now** |
| `rescan_projects` | Asks a node's agent to look for projects again |

- Action tools are annotated as not read-only, and `run_command` also as destructive, so clients can ask before calling them. The annotations are hints: the role check is what the hub enforces.
- A call above the token's role is refused with a tool error.
- Log, command and cron output is cut to its last 64 KiB, and the result says when it was cut.
- There are no tools for managing users, tokens, nodes, alerts or notification destinations.

The rules in [SCOPE.md](../SCOPE.md) still apply: the hub sends command names, never command strings, and the agent only reads declared log folders.

## Audit log

Every tool call made with a valid token is recorded, including refused and failed ones:

| Field | Notes |
| --- | --- |
| User and token name | Kept if the user or token is deleted |
| Tool and arguments | Arguments are shortened if long |
| Result | `ok`, `refused` or `error`, with the error message |
| Time and duration | |

Tool output is not stored in the audit log. Requests without a valid token go to the hub's own log instead, so that nobody can fill the database without signing in. Entries are kept for 90 days. Admins read the audit log in the dashboard.

Command runs and backups started through MCP also appear in the project's history, under the token's user.

## Connecting

Claude Code:

```bash
claude mcp add --scope user --transport http vps-pilot https://hub.example.com/mcp \
  --header "Authorization: Bearer vpspat_…"
```

Claude Desktop: the extension in [`extension/`](../extension), released as `vps-pilot.mcpb`, asks for the hub address and a token and passes messages between the app and `/mcp`. Without it, through the [`mcp-remote`](https://www.npmjs.com/package/mcp-remote) bridge (needs Node.js):

```json
{
  "mcpServers": {
    "vps-pilot": {
      "command": "npx",
      "args": ["-y", "mcp-remote", "https://hub.example.com/mcp", "--header", "Authorization:${AUTH_HEADER}"],
      "env": { "AUTH_HEADER": "Bearer vpspat_…" }
    }
  }
}
```

On plain HTTP to another machine, `mcp-remote` also needs `--allow-http`.

Claude on the web, on phones and in the desktop app: a custom connector for `https://hub.example.com/mcp`, with the token as its API key, sent as `Authorization: Bearer`. Anthropic's servers make the requests, so the hub must be public, with HTTPS on port 443.

Claude Code and Claude Desktop keep the token in a file on that machine; a connector keeps it in the Claude account. Use a separate token for each machine, so one can be revoked alone.

## Risks

- **Data leaves your servers.** Whatever a tool returns, including log lines and command output, goes to the assistant and its AI provider. Don't connect one if your logs hold data you can't share.
- **Prompt injection.** Anyone who can write to a log, for example with a crafted request to your web server, can put text there that tries to steer the assistant. Tool results that carry logs or output are marked as untrusted, but that doesn't guarantee the assistant ignores them.
- **Limit the damage.** Use a `viewer` token unless you need actions, keep your client's confirmation prompts on, and declare only commands you would let any operator run.
