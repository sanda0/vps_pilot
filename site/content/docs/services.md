---
title: Services
weight: 35
description: See every systemd service on a server, star the ones that matter, and get an alert when one fails or keeps restarting.
---

The agent reads the systemd services on its server and the dashboard lists
them on the node's **Services** tab: whether each one is running, since when,
how often systemd restarted it, and its memory and CPU. Star the services you
care about and add a **Starred services** alert to hear when one fails, goes
away or gets stuck in a restart loop.

VPS Pilot only watches services. It can't start, stop or restart them. To
restart a service from the dashboard, declare the command in a project's
[`commands`](/docs/projects/#run-a-command), for example
`{ "name": "restart-worker", "command": "sudo systemctl restart shop-worker" }`.

## What you need

- **Agent v0.8.0 or later** on the server. Older agents keep working; their
  Services tab says they don't report services.
- **systemd.** The agent asks systemd over D-Bus when it starts. Inside a
  container, or on a distribution without systemd, it reports no services and
  the tab says so.
- **No root.** Reading services needs no privileges. An agent that runs as an
  ordinary user still sees every system service.

## The Services tab

Open a node and switch to **Services**. The list refreshes every 15 seconds;
the agent sends a full update every 30 seconds, and within about 5 seconds when
a service starts, stops or fails.

| Column | Shows |
| --- | --- |
| Service | The unit name, such as `nginx.service`, and its description |
| State | systemd's sub-state, such as `running`, `exited`, `dead` or `failed` |
| Since | `up 3 days` while running, `failed 2 min ago` or `stopped 1 h ago` otherwise |
| Restarts | How many times systemd restarted it automatically (`NRestarts`) |
| Memory | Memory in use now |
| CPU | CPU used over the last 30 seconds, as a percentage of one core, so a busy service on several cores can pass 100% |

Use **All**, **Running**, **Failed** and **Starred** to filter, and the search
box to match names and descriptions. Only services systemd has loaded are
listed: running, failed and stopped ones it knows about, but not every unit
file installed on disk.

When the node is offline, the tab shows the services as the agent last
reported them.

### Memory and CPU show "—"

systemd measures a service's memory and CPU only when accounting is on for
it. Most current distributions turn it on for every service. If yours
doesn't, turn it on for one service without restarting it:

```sh
sudo systemctl set-property nginx.service MemoryAccounting=yes CPUAccounting=yes
```

Or for every service, set `DefaultMemoryAccounting=yes` and
`DefaultCPUAccounting=yes` in `/etc/systemd/system.conf` and reboot. A service
that isn't running has no memory or CPU, and CPU is empty until the agent's
second update.

## Star a service

Operators and admins can click the star next to a service. Stars are kept by
the hub, per node, and everyone sees them. A starred service that disappears
from the server, for example because its unit file was removed, stays in the
list as **Not found** until you unstar it.

## Alert on starred services

1. Star the services to watch.
2. On the node's **Alerts** tab, choose **Create Alert** and pick
   **Starred services**.
3. Set **Restarts that count as a loop**, for example `3`, or `0` to only
   hear about failures.
4. Set **Window, and wait before repeating (minutes)**, for example `10`.

With those values you get a message when a starred service:

- **fails**: its state becomes `failed`;
- **goes away**: systemd no longer has it loaded;
- **keeps restarting**: systemd restarted it 3 times within 10 minutes;
- **recovers**: it is running again after a failure or disappearance the hub
  saw. This message is marked **RECOVERED**.

The same message about the same service isn't repeated within the window. The
messages go to every destination in
[Settings → Notifications](/docs/alerts/#where-alerts-go), like every other
alert.

{{< callout note >}}
Alerts fire on changes. Starring a service that has already failed doesn't
send a message; its next failure does. The hub keeps restart counts and
"waiting to recover" in memory, so after a hub restart a recovery that
follows a failure from before the restart isn't announced, and the restart
window starts over.
{{< /callout >}}
