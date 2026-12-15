# Security policy

VPS Pilot runs commands, reads logs and takes backups on your servers, so we
take security reports seriously.

## Supported versions

Security fixes go into the latest release. While VPS Pilot is `0.x`, only the
newest minor version gets patches: upgrade the hub and agents to the latest
release before reporting.

| Version          | Supported |
| ---------------- | --------- |
| Latest `0.x`     | Yes       |
| Older versions   | No        |

## Reporting a vulnerability

**Please don't open a public issue, discussion or pull request.**

Report it privately through GitHub:
[**Report a vulnerability**](https://github.com/sanda0/vps_pilot/security/advisories/new)
(Security tab → Advisories → Report a vulnerability).

Include as much as you can:

- What an attacker can do, and from where (the network, a compromised hub, a
  dashboard viewer, another user on the server…)
- The affected part: hub, agent or dashboard, and the version
- Steps to reproduce, or a proof of concept
- Any fix or mitigation you'd suggest

## What happens next

- We acknowledge the report within **3 days**.
- We confirm the problem and tell you how we plan to fix it within **14 days**.
- We release a patch, publish a GitHub security advisory and credit you,
  unless you'd rather stay anonymous.

Please give us time to ship a fix before you disclose the issue publicly.

## Scope

Of particular interest are ways to break the rules in [SCOPE.md](SCOPE.md):

- Making an agent run a command, read a file or back up a folder that its
  project's `config.vpspilot.json` doesn't declare
- Running anything on a server as a user other than the owner of that config
  file
- Talking to an agent or the hub's agent port without a valid enrollment
- Getting past dashboard logins or roles (viewer, operator, admin)
