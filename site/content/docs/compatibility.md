---
title: Versions and compatibility
weight: 75
description: What stays the same in every 1.x release, what can change, and how to upgrade the hub and its agents.
---

VPS Pilot follows [Semantic Versioning](https://semver.org). The hub, the
agent and the dashboard share one version and are released together.

The promise on this page starts with **v1.0.0**. Until then, a new minor
version (`0.10` to `0.11`) may still change these things; the
[changelog](https://github.com/sanda0/vps_pilot/blob/main/CHANGELOG.md) then
says so under **Upgrade notes**.

## What stays the same in 1.x

What works with one 1.x release keeps working with every later one:

| | What we keep |
| --- | --- |
| [Agent protocol](/docs/protocol/) | Any 1.x agent works with any 1.x hub, whichever is newer. |
| [`config.vpspilot.json`](/docs/projects/) | Its fields and what they mean. |
| [Hub settings](/docs/configuration/) | The names of the settings and command-line flags. |
| [Agent settings](/docs/agent/) | The names of the flags and `VPS_PILOT_` variables. |
| [MCP tools](/docs/mcp/) | The tools' names and their arguments. |

New releases can add to all of these: a new config field, setting or tool is
always optional. If something gets a better name, the old one keeps working
for all of 1.x. Removing it waits for 2.0.

A feature can need a newer hub *and* a newer agent. With one of them older,
that feature is missing or asks you to upgrade, and everything else works.

**One exception:** if a security problem can't be fixed any other way, a fix
may change what's listed here. The upgrade notes will say so.

## What can change

These can change in any release:

- **The dashboard's HTTP API** (`/api/v1`). It exists for the dashboard. To
  connect other programs, use the [MCP server](/docs/mcp/).
- **The database files.** Each hub upgrades them when it starts. Don't change
  them from outside.
- **Wording and layout**: the dashboard, logs, error messages, alert messages,
  and the text and extra fields in MCP results.

## Upgrade

1. Stop the hub and copy its
   [data directory](/docs/configuration/#the-data-directory).
2. Read the **Upgrade notes** of the releases in between.
3. Upgrade the [hub](/docs/install/#upgrade) first.
4. Upgrade the [agents](/docs/agent/) when it suits you, one at a time if you
   like.

Going back to an older hub isn't supported, because it may not understand the
newer database. To go back, restore the backup you made before the upgrade.

## Which versions get fixes

Bug and security fixes go into the latest release only. Upgrading within 1.x
is meant to be safe, so staying current is the way to get them.
