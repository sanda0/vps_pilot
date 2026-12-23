---
title: Users and roles
weight: 45
description: The admin, operator and viewer roles, what each can do, and how admins add, change and remove users.
---

Each dashboard user has one of three roles. The roles build on each other:
an operator can do everything a viewer can, and an admin everything an
operator can. The hub checks the role on every request and answers `403`
otherwise; the dashboard also hides the buttons a role can't use.

| Role | Can |
| --- | --- |
| **Viewer** | See everything except where alerts are sent: nodes, their metrics and services, alerts, projects, command runs and their output, logs, backups, cron jobs and scan settings. |
| **Operator** | Also run and cancel commands, start backups, rescan projects, star services, and create, edit, switch on or off and delete alerts. |
| **Admin** | Also add nodes, rename them, re-enroll them or revoke their keys, change project search settings and paths, remove projects, manage users, and choose where alerts are sent. |

{{< callout warning >}}
Viewers can read every project's logs and command output, which may contain
secrets. Give accounts only to people you'd trust with that.
{{< /callout >}}

Every user can create API tokens for AI assistants, with at most their own
role. Only admins can read the audit log of what assistants did. See
[AI assistants](/docs/mcp/).

## The first admin

The [install script](/docs/install/) creates the first admin, and so does
`docker compose exec hub /vps_pilot -create-superuser` or `./vps_pilot
-create-superuser` for a hub run from source. When you upgrade from a version
without roles, every existing user becomes an admin.

## Manage users

Admins manage users under **Settings → Users**:

- **Add user**: a username (1 to 64 letters, digits, `.`, `_` or `-`), an
  email address to log in with, a password of 8 to 72 characters, and a role
  (viewer unless you pick another). There are no email invitations: share
  the password yourself.
- **Change a role** with the picker on the user's row. It applies to their
  next request; they don't have to log in again.
- **Reset password** sets a new password and signs the user out everywhere,
  which also locks out anyone holding a stolen session. It deletes their API
  tokens too.
- **Remove** signs the user out and deletes the account and its API tokens.
  Their past command runs, backups and audit log entries keep their name.

Nobody can change their own role or remove themselves, and the last admin
can't be demoted or removed, so the hub always keeps an admin. Users can't
change their own password yet; an admin resets it for them.

## The API

The Users page uses an admin-only API, with the same rules:

| Request | Body | Does |
| --- | --- | --- |
| `GET /api/v1/users` | | List users (never their password hashes). |
| `POST /api/v1/users` | `username`, `email`, `password`, `role` | Add a user. |
| `PUT /api/v1/users/:id/role` | `role` | Change a role. |
| `PUT /api/v1/users/:id/password` | `password` | Reset a password, end the user's sessions and delete their API tokens. |
| `DELETE /api/v1/users/:id` | | Remove a user. |

Invalid input is `400`, an unknown user `404`, and a taken username or
email, the last admin, or a change to yourself `409`.
