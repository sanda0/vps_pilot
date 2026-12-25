# Changelog

User-facing changes to VPS Pilot. The format follows
[Keep a Changelog](https://keepachangelog.com), and versions follow
[Semantic Versioning](https://semver.org). See [RELEASING.md](RELEASING.md).

## Unreleased

## v0.10.0 - 2026-12-25

Cleanup before v1.0.0, which will keep settings, config fields, the agent
protocol and MCP tools stable for all of 1.x. See
[Versions and compatibility](https://vpspilot.dev/docs/compatibility/).

### Upgrade notes
- Email alerts now need an SMTP server with encryption and a valid
  certificate, unless it's on the same machine as the hub. After the upgrade,
  send a test email from **Settings → Notifications**. If your server has a
  self-signed certificate or no encryption, set `MAIL_TLS_SKIP_VERIFY=true`.
- Scripts that pipe a password into `-create-superuser` need one of at least 8
  characters.
- Agents from v0.9.1 work with this hub. Upgrade them to get the check for
  unknown config fields.

### Added
- The agent reports unknown fields in `config.vpspilot.json`, such as
  `command` instead of `commands`, under **Problems in the last scan**. They
  used to be ignored without a word. The project keeps working, and the hub
  doesn't need an upgrade for this.
- `AGENT_TLS_CERT` and `AGENT_TLS_KEY` set your own certificate for the agent
  channel, like the `-agent-tls-cert` and `-agent-tls-key` flags.

### Changed
- `TCP_SERVER_PORT` is now called `AGENT_PORT`, like the `-agent-port` flag.
  The old name keeps working, so you don't have to change anything.
- `-create-superuser` hides the password as you type it and asks for it twice.
  It now has the dashboard's rules for new users (a valid email, a password of
  8 to 72 characters), says what is wrong, and exits with an error if it
  couldn't create the user.

### Removed
- The hub's `-create-makefile` flag, which wrote a makefile for working on the
  hub's code. Use the repository's own `Makefile`.

### Fixed
- An agent told to stop at the moment its connection to the hub ended kept
  running, for example when a server with both the hub and an agent shut down.
  systemd then waited 90 seconds before killing it.

### Security
- The hub checks the SMTP server's TLS certificate, and no longer sends the
  SMTP password or alerts to another machine without encryption.

## v0.9.1 - 2026-12-23

A security fix for hubs that run without their own `TOKEN_SECRET`, in every
release up to v0.9.0. Hubs set up with the install script or Docker Compose
have their own secret and aren't affected.

### Upgrade notes
- If `TOKEN_SECRET` is empty, or still an example value from the docs,
  upgrade the hub now. Everyone has to log in again once.
- If such a hub could be reached by people you don't trust, also check
  **Settings** for users and notification destinations you don't recognize,
  the audit log, and the command history of your projects. API tokens keep
  working after the upgrade: each user should revoke any they didn't create.
- Agents don't need an upgrade.

### Security
- An empty `TOKEN_SECRET` no longer falls back to a default from the source
  code, which let anyone who could reach the dashboard forge a login. The hub
  now generates a random secret on first start and keeps it in
  `$DB_PATH/token-secret`. Example values from the docs are ignored too.

## v0.9.0 - 2026-12-23

### Upgrade notes
- Every user now sees **Settings**, where they can create API tokens with at
  most their own role. Users, Notifications and the audit log stay
  admin-only.

### Added
- An **MCP server** in the hub, at `/mcp`, so AI assistants such as Claude
  Code and Claude Desktop can read what the dashboard shows: servers, metrics,
  alerts, services, projects, runs, backups, cron jobs and logs. With an
  operator's token they can also run declared commands, start backups and
  rescan projects. Agents don't need an upgrade. See
  [AI assistants](https://vpspilot.dev/docs/mcp/) before connecting one: what
  the tools return goes to the AI provider.
- **Settings → API tokens**: create, list and revoke your own tokens, with a
  role and an expiry, and copy the setup for Claude Code, Claude Desktop,
  Claude on the web or another client. Resetting a user's password deletes
  their tokens. The API behind it is `/api/v1/tokens`.
- A **Claude Desktop extension**, `vps-pilot.mcpb`: drag it into the app and
  enter your hub's address and an API token. No config file to edit.
- **Settings → Audit log**, for admins: every tool call an assistant made, with
  its user, token, arguments and result, kept for 90 days. The API behind it
  is `/api/v1/mcp-calls`.

### Changed
- The login page says to ask an admin for a password reset, instead of a
  "Forgot your password?" link that did nothing.

### Fixed
- Wide tables in the dashboard scroll in their own box instead of stretching
  the page on small screens.
- The browser tab shows VPS Pilot and its icon, not the Vite template's.

### Security
- Updated axios, vite and minimatch for published vulnerabilities. Only axios
  is part of the released dashboard; the others are used to build it.

## v0.8.0 - 2026-12-15

### Upgrade notes
- Alerts are now sent to destinations set once for the whole hub, under
  **Settings → Notifications**, instead of the Email, Discord and Slack
  fields on each alert. On start, the hub copies every address and webhook
  your alerts used into that list. A destination only switched-off alerts
  used starts switched off.
- From then on **every alert goes to every enabled destination**. If your
  alerts used different webhooks, for example CPU to one channel and disk to
  another, each alert now reaches all of them. Review the list after
  upgrading and switch off or remove what you don't want.
- If several alerts on a node fire at once, for example two CPU alerts with
  different thresholds, each one sends its own message to every destination.
- Services need agent v0.8.0. Older agents keep working; their Services tab
  says they don't report services.

### Added
- A **Services** tab on each node lists its systemd services: state, how
  long they've been up or down, automatic restarts, memory and CPU, with
  filters and search. The agent reads them over D-Bus, without root, and
  never starts or stops a service.
- Operators can star services. A **Starred services** alert sends a message
  when a starred service fails, is no longer loaded, or restarts a set number
  of times within a window, and again when it recovers.
- **Settings → Notifications**, for admins: add email, Discord and Slack
  destinations, switch them on or off, and send a test message. It warns
  when email destinations can't send because `MAIL_*` settings are missing.
  The admin-only API behind it is `/api/v1/notifications`.

### Changed
- VPS Pilot is now licensed under the MIT License (it was AGPL-3.0-only).
- The alert form no longer has Email, Discord and Slack fields, and alert
  cards no longer show channel icons. The alerts API still accepts `email`,
  `discord` and `slack`, but ignores them.

### Fixed
- Signing in with an unknown email and with a wrong password now get the
  same 401 answer, so the login form no longer tells them apart (#174).
- The alert form shows why saving failed instead of doing nothing, and its
  Submit button is disabled while saving (#169).
- The hub's agent-channel log lines carry a timestamp (#171), and the hub and
  dashboard no longer log every metrics message (#170).

## v0.7.0 - 2026-12-10

### Upgrade notes
- Upgrading the hub adds `role` and `session_version` columns to `users` on
  start. Every existing user becomes an **admin**, so nobody loses access;
  users added later start as viewers unless you pick another role.
- Existing logins stay signed in across the upgrade.
- The hub's release archive changed layout: it now holds `vps_pilot` (it
  was `vps_pilot-linux-<arch>`), `vps-pilot-hub.service` and
  `hub.env.example`. Scripts that unpack the old file name need updating.
- To move a hub you run from source to the new install script or Docker,
  see [Install the hub](https://vpspilot.dev/docs/install/#move-an-existing-hub).

### Added
- Multiple users with roles. **Viewers** see everything; **operators** can
  also run and cancel commands, start backups, rescan projects and manage
  alerts; **admins** can also manage nodes, project search settings and
  users, and remove projects. The hub enforces this on every request.
- A **Users** page under Settings, for admins: add a user, change a role,
  reset a password or remove a user. A password reset signs that user out
  everywhere. Nobody can change their own role or remove themselves, and the
  last admin can't be demoted or removed. The admin-only API behind it is
  `/api/v1/users`.
- The user menu shows your role, and the dashboard hides the buttons your
  role can't use.
- `install-hub.sh`: one command installs or upgrades the hub as a systemd
  service on Linux (amd64, arm64), with a generated `TOKEN_SECRET` and the
  first admin. Given a domain it sets up Nginx or Apache in front of the
  hub on Debian and Ubuntu, and HTTPS with Let's Encrypt:
  `curl -fsSL https://vpspilot.dev/install-hub.sh | sudo sh`.
- A Docker image and `compose.yaml` for the hub, keeping its data in a named
  volume.
- A systemd unit for the hub, `vps-pilot-hub.service`, in the release
  archive. It runs the hub as the `vps-pilot` user, sandboxed.
- `HUB_HOST` and `HUB_PORT` (and a `-host` flag) set the address and port
  the dashboard listens on. `HUB_HOST=127.0.0.1` keeps it off the network
  behind a reverse proxy.

### Changed
- Removing a user or changing their role takes effect on their next
  request, not when their session expires.

### Security
- The hub no longer writes a user's password hash to its log when they sign
  in, and `-create-superuser` no longer prints the new password.

## v0.6.0 - 2026-11-07

### Upgrade notes
- Upgrading the hub adds a `cron` column to `projects` and the `cron_runs`
  table to the operational database on start.
- Cron jobs need agent v0.6.0 or later. Older agents ignore `cron`, so their
  projects show no cron jobs; everything else keeps working.
- A v0.6.0 agent treats a config with an invalid `cron` entry (an unknown or
  repeated command, or a bad schedule) as unusable, like an incomplete
  command.

### Added
- Cron jobs: a project's `config.vpspilot.json` can list `cron` entries, each
  naming one of its `commands` and a five-field schedule (or `@hourly`,
  `@daily`, `@weekly`, `@monthly`) in the server's time zone. The agent runs
  them itself, as the config file's owner with the same checks as **Run**,
  even while the hub is unreachable. A run that would overlap the same
  command is skipped, and runs missed while the agent was stopped don't
  catch up. The **Cron jobs** card on the project page shows each job's
  schedule, last run, status and output, and its recent runs. The hub keeps
  the last 50 runs of each job and can't add, change or start a job.

### Removed
- The sidebar's **Cron Jobs** item, a placeholder that linked nowhere. Cron
  jobs are on each project's page.

### Fixed
- The hub no longer logs a second, misleading error after it fails to store
  a node's CPU stats.

## v0.5.0 - 2026-10-31

### Upgrade notes
- Upgrading the hub adds the `backup_runs` table to the operational database
  on start.
- Backups need agent v0.5.0 or later. Older agents keep working for
  everything else, and the dashboard refuses Back up now on them.
- A `backups` block needs `local_dir` before backups run. Configs without it
  stay valid; their backups fail and say so.
- Dumping a database needs its tool on the server: `mysqldump`, `pg_dump` or
  `sqlite3`.

### Added
- Back up: the agent zips the folders, env file and database dump a
  project's `config.vpspilot.json` declares into `local_dir`, on the
  `schedule` in the file or from **Back up now** on the project page, and can
  upload each zip to S3-compatible storage (Linode, AWS, MinIO). Old zips are
  deleted after `retention_days`. The **Backups** card shows each backup's
  status, size, path and upload result. Backups run as the config file's
  owner, and the S3 keys stay in the env file on the server. See the docs for
  restoring.

### Changed
- The project page has one **Commands** card for the commands and their runs,
  and the run history is paginated.
- The project page's **Project info** card is a compact row across the page,
  with a link to the node and a button to copy the path.

## v0.4.0 - 2026-10-31

### Upgrade notes
- Reading logs needs agent v0.4.0 or later. Older agents keep working for
  everything else, and the dashboard asks you to upgrade them when you open
  a project's logs. The hub's databases don't change.

### Added
- Read logs: the **Logs** card on the project page lists the files in the
  log folders a project's `config.vpspilot.json` declares, and follows the
  one you pick live, with **Load earlier** for older lines. The agent reads
  them as the config file's owner, and only files that stay inside a
  declared folder after symlinks are resolved. Nothing is stored on the hub.

## v0.3.0 - 2026-10-25

### Upgrade notes
- Upgrading the hub adds the `command_runs` and `command_run_output` tables
  to the operational database on start.
- Running commands needs agent v0.3.0 or later. Agents from v0.2.x keep
  working for monitoring and projects, and the dashboard refuses to run
  commands on them.
- The agent refuses to run commands from a `config.vpspilot.json` that is a
  symlink or writable by its group or others. Ubuntu's default umask creates
  files writable by their group, so run `chmod 644 config.vpspilot.json`
  on existing configs.

### Added
- Run project commands: each command declared in a project's
  `config.vpspilot.json` gets a **Run** button on the project page. The hub
  sends only the command's name; the agent reads the file again, runs the
  command as the file's owner in the project directory, and streams its
  output live to the dashboard. Runs can be cancelled.
- Run history: every run is recorded with who started it, the command line,
  the user it ran as, how it ended, its exit code, its duration and its
  output (up to 4 MiB).
- Agent `--command-timeout` (`VPS_PILOT_COMMAND_TIMEOUT`): seconds a command
  may run before it is killed. The default is 600.

### Changed
- The agent shuts down the same way on SIGTERM as on SIGINT, so a plain
  `kill` or `docker stop` also stops the commands it is running.

## v0.2.0 - 2026-10-24

### Upgrade notes
- Upgrading the hub adds a `disk_stat` table to the timeseries database on
  start. Agents from v0.1.x keep working and already send disk usage.
- To move an agent you run by hand to the systemd service, stop it and run
  `curl -fsSL https://vpspilot.dev/install-agent.sh | sudo sh -s -- --hub <hub>:55001`.
  If it used the default state file (`/var/lib/vps-pilot-agent/state.json`),
  it keeps its enrollment and needs no token. Otherwise use the command from
  **Re-enroll agent**.

### Added
- Disk usage: the hub stores the root filesystem's percent used, the
  Metrics tab charts it, and alerts can watch it (**Disk** metric). Agents
  already sent it, so they don't need upgrading.
- Nodes show whether their agent is connected: **Online**, or **Offline**
  with when it was last seen, on the node page and the node list.
- One-line agent install: **Nodes → Add node** shows a command that runs
  `https://vpspilot.dev/install-agent.sh`. It installs the agent release
  matching the hub, checks it against `SHA256SUMS`, sets it up as a systemd
  service, enrolls it, and removes the token from disk. Running it again
  upgrades the agent.
- Agent `.deb` packages for amd64 and arm64, with the systemd unit.
- Agent release archives include the systemd unit,
  `vps-pilot-agent.service`.

### Changed
- The dashboard sidebar shows the VPS Pilot wordmark instead of a
  placeholder icon and "Enterprise".

## v0.1.1 - 2026-10-24

### Fixed
- Network alerts compare sent traffic with the send threshold and received
  traffic with the receive threshold. Before, they compared both with an
  unset field and fired on any traffic. A threshold left empty isn't checked.
- Network alert thresholds can be entered in B/s, KB/s or MB/s, and alert
  cards show them in a readable unit. Before, they had to be typed in bytes
  per second with no unit shown.
- Alert cards show whether an alert is enabled. Before, every alert showed as
  Inactive and the edit form opened with Enabled off, so saving an edit
  turned the alert off.

## v0.1.0 - 2026-10-23

### Added
- Project discovery: the agent finds every `config.vpspilot.json` under its
  project directories and reports it to the hub.
- Per-node scan settings in the dashboard: automatic scan, interval,
  **Rescan now**, and the problems from the last scan.
- Projects added by hand, accepted only inside the agent's project directories
  unless it runs with `--allow-any-project-path`.
- `vps_pilot -version` and `vps-pilot-agent --version` print the release
  tag, and both log it at startup.
- Releases include a `SHA256SUMS` file for checking the downloads.
