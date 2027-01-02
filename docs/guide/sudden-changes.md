# Sudden changes

A response time that triples after a deployment, visitors that drop at noon, a log that fills with errors: openlog tells you without an alert rule. It learns what is normal for
each of your services, web sites, hosts and logs, and reports what suddenly differs. It is on from the start, in new installations and after an upgrade.

## What you get

One message for one story. When a deployment makes a service slow, its errors rise and the CPU of its host goes up, that is one incident. What began first is at the top, and the deployment is named:

```text
📈 [openlog] SUDDEN CHANGE: checkout (production): response time went up
Now 1240 ms, normally at most 410 ms. Since 14:05 UTC.
Shortly before, at 14:02 UTC, checkout was deployed: 1.4.2, before that 1.4.1.

This began first. Together with it:
- checkout (production): error rate went up, now 23.4%
- web-1: CPU went up, now 94%
```

The link opens the curve with its normal range. You find every change under **Alerts > Sudden changes**, in the web console and in the mobile app.

It goes to all your channels; only a critical one also pages through PagerDuty or Opsgenie. With [routing rules](/contracts/alerting#_5-6-routing-rules) you decide: they have the type **Sudden change (automatic)**. It ends by itself when the value is back to normal.

## The first days

openlog compares with the same hour of earlier days, so it has to know some.

| Known | What happens |
|---|---|
| Less than a day | Nothing is reported. The page says until when it learns |
| The first days | Compared with the last hours and days; only large differences |
| Three working days, or three weekend days | Compared with the same hour of such days |
| Three weeks | Compared with the same hour of the same weekday |

After an upgrade it reads the last four weeks from what openlog has stored, which takes a few minutes, and then it knows.

## Too many messages

1. **Say that it is normal.** On the page of the change: **Yes, this time** ends it, and the same is not reported for a week. **Never report …** switches off that value of that service, or everything of it. In a Telegram chat with [buttons](/guide/telegram-alerts#buttons-under-security-findings) you can do it under the message.
2. **Only big ones.** **Alerts > Sudden changes > Settings > What is notified**: *Only big ones* sends what is critical or changed by a factor of three. *Nothing* keeps the list and sends no message.
3. **Less sensitive**, or fewer areas, on the same page.

For planned work, create a [mute](/contracts/alerting#_5-2-mute-windows): during it nothing is reported. Enter public holidays in a holiday calendar (**Alerts > Mutes**), and fewer visitors on such a day are not news.

What repeats becomes normal by itself. A nightly backup is known after two or three nights, and a level that stays is the normal one after about three days.

## What it does not replace

It looks for what is *sudden* and *unusual*. Write a rule when a limit must hold, whatever is usual:

- a disk that fills slowly, a response time that creeps up over weeks;
- a small service that must never stop: with fewer than 10 requests a minute, silence is not unusual. Use **APM service silent** or a [synthetic check](/features);
- "never more than 1% errors": a rule or an [SLO](/contracts/slo).

It takes 10 to 20 minutes until a change is reported, because it has to last. A rule can be faster.

## Switching it off

**Alerts > Sudden changes > Settings > Look for sudden changes**, for your organization (admin or owner). `OPENLOG_ANOMALIES_ENABLED=false` switches it off for the whole installation.

How it decides, what it costs and how often it was wrong in tests is in the [contract](/contracts/alerting#_8-sudden-changes-d-204).
