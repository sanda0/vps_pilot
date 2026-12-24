---
title: Alerts
weight: 40
description: Get a Discord, Slack or email message when a server's CPU, memory, disk or network traffic crosses a threshold, or a starred service fails.
---

An alert watches one metric on one node. The hub checks it against every
stat report from the agent (every five seconds by default). When it fires,
the message goes to every enabled destination in
[Settings → Notifications](#where-alerts-go).

## Create an alert

1. Open the node and switch to the **Alerts** tab.
2. Choose **Create Alert**.
3. Fill in the form:
   - **Metric**: CPU, Memory, Disk, Network or Starred services. For
     starred services, see [Services](/docs/services/#alert-on-starred-services).
   - **Threshold (%)**: for CPU, memory and disk, the alert fires when the
     value goes *above* it. For CPU, the value is the average across all
     cores. For disk, it's the percent used of the root filesystem (`/`).
   - **Network Send Threshold** and **Network Receive Threshold**: for
     network, the alert fires when traffic sent goes above the send
     threshold, or traffic received goes above the receive threshold. Pick
     B/s, KB/s or MB/s next to each (1 KB/s = 1000 B/s). Traffic is counted
     across all interfaces except loopback. Leave one empty to watch only
     the other direction.
   - **Duration (in minutes)**: how long to wait before notifying again
     while the value stays above the threshold. With `10`, you get at most
     one message every ten minutes.
   - **Enabled**: alerts can be switched off without deleting them.

Each message carries the node's name and IP, the metric, the current value,
the threshold and the time.

{{< callout warning >}}
Set a duration of at least 1. With `0`, a node that stays over the threshold
sends a message on every stat report, every five seconds. The wait between
messages is kept in memory, so it also starts over when the hub restarts.
{{< /callout >}}

{{< callout warning >}}
Before v0.1.1, network alerts ignored the send and receive thresholds and
fired on any traffic. Upgrade the hub before relying on them.
{{< /callout >}}

{{< callout soon >}}
A history of past alerts is planned.
{{< /callout >}}

## Where alerts go

Admins choose where alerts are sent, once for the whole hub, under
**Settings → Notifications**. Every alert, on every node, goes to every
destination that is switched on there.

- **Add** a destination: pick Email, Discord or Slack, paste the address or
  webhook URL, and choose **Add**. Webhook URLs must start with `https://`.
- **Send test** sends a message marked **TEST**, so you can check a
  destination before an alert needs it. If it isn't delivered, the dashboard
  shows why.
- **Switch a destination off** to pause it without losing it, or **Remove**
  it.

Only admins can see this page: webhook URLs work like passwords, since anyone
who has one can post to your channel. Operators create and change alerts,
but not where they go. With no destination switched on, alerts aren't sent
anywhere, and the hub logs that.

{{< callout note >}}
Before v0.8.0, each alert had its own Email, Discord and Slack fields.
Upgrading copies every address and webhook those alerts used into
Settings → Notifications, so nothing stops arriving. A destination that only
switched-off alerts used starts switched off. From then on, each alert goes
to all of them: review the list after upgrading.
{{< /callout >}}

### Discord

1. In Discord, open **Server Settings → Integrations → Webhooks**.
2. Choose **New Webhook**, pick the channel, and copy the webhook URL.
3. Add it as a **Discord** destination.

### Slack

1. Create a Slack app (or use an existing one) and turn on **Incoming
   Webhooks**.
2. Choose **Add New Webhook to Workspace** and pick the channel.
3. Add the webhook URL as a **Slack** destination.

### Email

Email goes through your own SMTP server, set in the hub's `.env`:

```sh
MAIL_HOST=smtp.example.com
MAIL_PORT=587
MAIL_USERNAME=alerts@example.com
MAIL_PASSWORD=your-smtp-password
MAIL_FROM_ADDRESS=noreply@example.com
```

All five are required. If one is missing, the hub skips email and logs
`email configuration is incomplete`, and Settings → Notifications shows a
warning while an email destination is switched on. Restart the hub after
editing `.env`, then add the recipient's address as an **Email**
destination. Gmail and most other providers need an app password rather than
your login password.

From v0.10.0, the hub only sends email over an encrypted connection (port 465,
or STARTTLS on other ports) to a server with a valid certificate for
`MAIL_HOST`. Otherwise the email fails, and **Send test** shows why. A server
on the same machine (`localhost`) isn't checked. For a server you trust on
your own network, with a self-signed certificate or no encryption, set
`MAIL_TLS_SKIP_VERIFY=true`; anyone between the hub and that server could then
read the SMTP password.

See [Configuration](/docs/configuration/#the-env-file) for the other hub
settings.
