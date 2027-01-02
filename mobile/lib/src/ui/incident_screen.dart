// One incident, end to end: what fired, what the server did about it, what was
// sent where, and the two things an on-call person can do from a phone.
//
// This is the screen that makes the app worth opening at three in the morning:
// the list says something is wrong, and this says enough to decide whether to
// get out of bed -- including a tap through to the service, which is where the
// answer usually is.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../anomalies.dart';
import '../detail.dart';
import '../incident_title.dart';
import '../logs.dart';
import '../percent.dart';
import '../sections.dart';
import '../session.dart';
import 'anomalies_screen.dart';
import 'delivery.dart';
import 'detail_scaffold.dart';
import 'host_changes_screen.dart';
import 'host_screen.dart';
import 'list_scaffold.dart';
import 'logs_screen.dart';
import 'service_screen.dart';
import 'severity.dart';
import 'sparkline.dart';
import 'theme.dart';

class IncidentScreen extends StatefulWidget {
  const IncidentScreen({
    super.key,
    required this.session,
    required this.sections,
    required this.incidentId,
    required this.ruleName,
  });

  final SessionController session;
  final Sections sections;
  final String incidentId;

  /// Shown in the app bar while the detail is still loading, so the screen
  /// opens with the name of the thing the person tapped rather than blank.
  final String ruleName;

  @override
  State<IncidentScreen> createState() => _IncidentScreenState();
}

class _IncidentScreenState extends State<IncidentScreen> {
  late final IncidentController _c;
  final _note = TextEditingController();

  @override
  void initState() {
    super.initState();
    _c = widget.sections.incident(widget.incidentId);
    WidgetsBinding.instance.addPostFrameCallback((_) => _c.refresh());
  }

  @override
  void dispose() {
    _note.dispose();
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);

    return ListenableBuilder(
      listenable: _c,
      builder: (context, _) => DetailScreen<AlertIncidentDetail>(
        controller: _c,
        baseUrl: widget.session.baseUrl ?? '',
        title: _c.value?.change != null
            ? l.ruleTypeSuddenChange
            : _c.value?.ruleName ?? widget.ruleName,
        subtitle:
            _c.value?.change == null && _c.value?.seriesKey.isNotEmpty == true
            ? _c.value!.seriesKey
            : null,
        builder: (context, incident) => _body(context, l, incident),
      ),
    );
  }

  List<Widget> _body(BuildContext context, L l, AlertIncidentDetail i) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    final labels = _c.labels;
    final facts = IncidentFacts.detail(i);
    final title = incidentTitle(l, facts);

    return [
      const SizedBox(height: 4),
      Wrap(
        spacing: 8,
        runSpacing: 4,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          SeverityChip(severity: i.severity),
          if (i.muted) OutlineTag(label: l.alertsMuted),
          if (i.flapping) OutlineTag(label: l.alertsFlapping),
        ],
      ),
      const SizedBox(height: 12),
      Text(
        title,
        key: const Key('incident-title'),
        style: text.titleLarge?.copyWith(fontWeight: FontWeight.w600),
      ),
      // The stored sentence of a sudden change is English; its own page says
      // the same in the reader's language.
      if (i.summary.isNotEmpty && i.summary != title && i.change == null) ...[
        const SizedBox(height: 4),
        Text(
          i.summary,
          style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
        ),
      ],

      // The numbers first, because "is it still true" is the first question.
      if (i.value != null || i.threshold != null) ...[
        const SizedBox(height: 18),
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (i.value != null)
              Expanded(
                child: Stat(
                  label: l.incidentValue,
                  value: switch (i.change) {
                    final c? => anomalyValue(
                      l,
                      i.lastValue ?? i.value!,
                      c.unit,
                    ),
                    null => incidentValue(facts, i.lastValue ?? i.value!),
                  },
                  color: severityTextColor(context, _levelOf(i.severity)),
                ),
              ),
            if (i.threshold != null)
              Expanded(
                child: Stat(
                  label: l.incidentThreshold,
                  value: incidentValue(facts, i.threshold!),
                ),
              ),
          ],
        ),
      ],

      const SizedBox(height: 18),
      Text(
        l.alertsOpened(relativeTimeOf(l, i.openedAt)),
        style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
      ),
      if (i.acknowledgedAt != null)
        Text(
          i.acknowledgedByEmail == null
              ? l.alertsAcknowledgedUnknown
              : l.alertsAcknowledgedBy(i.acknowledgedByEmail!),
          style: text.bodySmall?.copyWith(color: scheme.primary),
        ),
      if (i.resolvedAt != null) ...[
        Text(
          l.incidentResolved(relativeTimeOf(l, i.resolvedAt!)),
          style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
        ),
        if (i.resolvedByEmail != null)
          Text(
            l.incidentResolvedBy(i.resolvedByEmail!),
            style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
          ),
      ],

      if (i.state != AlertIncidentState.resolved) _actions(context, l, i),

      // The taps that make this an investigation rather than a notification.
      _links(context, l, i),
      if (i.ruleId != null) _chart(context, l, i),

      if (labels.isNotEmpty)
        DetailSection(
          title: l.incidentLabels,
          children: [
            for (final e in labels.entries)
              KeyValue(name: e.key, value: e.value),
          ],
        ),

      DetailSection(
        title: l.incidentTimeline,
        children: i.events.isEmpty
            ? [
                Text(
                  l.incidentNoEvents,
                  style: text.bodyMedium?.copyWith(
                    color: scheme.onSurfaceVariant,
                  ),
                ),
              ]
            // Newest first: the last thing that happened is the thing being
            // asked about.
            : [
                for (final e in i.events.reversed)
                  _Event(event: e, key: Key('event-${e.id}')),
              ],
      ),

      // What else changed while this was firing. Asked for on demand: it
      // is a question somebody has after reading the rest, and the server
      // reads a lot of series to answer it.
      DetailSection(
        title: l.correlationsTitle,
        children: [
          Text(
            l.correlationsAbout,
            style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
          ),
          if (_c.correlationsError != null)
            Text(
              l.correlationsFailed(_c.correlationsError!),
              style: text.bodySmall?.copyWith(color: scheme.error),
            )
          else if (_c.correlationsLoading)
            const Padding(
              padding: EdgeInsets.symmetric(vertical: 12),
              child: Center(
                child: SizedBox(
                  width: 18,
                  height: 18,
                  child: CircularProgressIndicator(strokeWidth: 2),
                ),
              ),
            )
          else if (_c.correlations.isEmpty)
            Align(
              alignment: Alignment.centerLeft,
              child: TextButton(
                key: const Key('incident-correlations'),
                onPressed: _c.loadCorrelations,
                child: Text(l.correlationsLoad),
              ),
            )
          else
            for (final c in _c.correlations.take(10))
              _Correlation(correlation: c),
        ],
      ),

      // Who was told matters after everything else.
      DetailSection(
        title: l.incidentDeliveries,
        children: i.deliveries.isEmpty
            ? [
                Text(
                  l.incidentNoDeliveries,
                  style: text.bodyMedium?.copyWith(
                    color: scheme.onSurfaceVariant,
                  ),
                ),
              ]
            : [
                for (final d in i.deliveries)
                  DeliveryTile(delivery: d, key: Key('delivery-${d.id}')),
              ],
      ),
    ];
  }

  Widget _links(BuildContext context, L l, AlertIncidentDetail i) {
    final host = _c.hostId;
    final service = _c.serviceName;
    final change = i.change;
    if (host == null && service == null && change == null) {
      return const SizedBox.shrink();
    }
    final now = DateTime.now().toUtc();
    final hostName = i.labels['host.name'] ?? host ?? '';
    void push(Widget screen) => Navigator.of(
      context,
    ).push(MaterialPageRoute<void>(builder: (_) => screen));
    Widget link(String key, String label, Widget Function() screen) =>
        OutlinedButton.icon(
          key: Key(key),
          onPressed: () => push(screen()),
          icon: const Icon(Icons.arrow_forward, size: 18),
          label: Text(label),
        );
    return Padding(
      padding: const EdgeInsets.only(top: 16),
      child: Wrap(
        spacing: 8,
        runSpacing: 4,
        children: [
          if (change != null)
            FilledButton.icon(
              key: const Key('incident-open-change'),
              onPressed: () => openAnomaly(
                context,
                widget.session,
                widget.sections,
                change.anomalyId,
              ),
              icon: const Icon(Icons.show_chart, size: 18),
              label: Text(l.incidentWhatChanged),
            ),
          if (host != null)
            link(
              'incident-open-host',
              l.incidentOpenHost,
              () => HostScreen(
                session: widget.session,
                sections: widget.sections,
                hostId: host,
                hostName: hostName,
              ),
            ),
          if (service != null)
            link(
              'incident-open-service',
              l.incidentOpenService(service),
              () => ServiceScreen(
                session: widget.session,
                sections: widget.sections,
                serviceName: service,
              ),
            ),
          if (host != null || service != null)
            link(
              'incident-logs',
              l.incidentLogsThen,
              () => LogsScreen(
                session: widget.session,
                sections: widget.sections,
                logs: LogsController(
                  widget.sections.client,
                  hostId: host ?? '',
                  window: incidentLogsWindow(i.openedAt, now),
                )..service = host == null ? service! : '',
                title: l.incidentLogsThen,
                scopeLabel: host == null ? service! : hostName,
              ),
            ),
          if (host != null)
            link(
              'incident-changes',
              l.incidentChangesThen,
              () => HostChangesScreen(
                session: widget.session,
                sections: widget.sections,
                hostId: host,
                hostName: hostName,
                window: incidentChangesWindow(i.openedAt, now),
              ),
            ),
        ],
      ),
    );
  }

  /// Is it rising, did it pass, is it over: the values the rule compared, with
  /// its limit.
  Widget _chart(BuildContext context, L l, AlertIncidentDetail i) {
    final values = _c.history;
    if (values == null && !_c.historyLoading) return const SizedBox.shrink();
    return DetailSection(
      key: const Key('incident-chart'),
      title: l.incidentChart(
        incidentMetric(l, IncidentFacts.detail(i)) ?? i.ruleName,
      ),
      children: [
        if (values == null)
          const LinearProgressIndicator()
        else if (values.length < 2)
          Text(l.incidentChartNone)
        else
          SizedBox(
            height: 96,
            child: Sparkline(
              values: values,
              color: colorsOf(context).primary,
              limit: i.threshold,
              limitColor: severityTextColor(context, SeverityLevel.critical),
            ),
          ),
      ],
    );
  }

  Widget _actions(BuildContext context, L l, AlertIncidentDetail i) {
    final busy = _c.busy;
    return Padding(
      padding: const EdgeInsets.only(top: 18),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: 10,
            runSpacing: 8,
            children: [
              // Taking it is the common, reversible action, so it is the one
              // that looks like the button; resolving is final and sits beside
              // it rather than under the thumb.
              if (i.state == AlertIncidentState.open)
                FilledButton(
                  key: const Key('incident-ack'),
                  onPressed: busy != null ? null : _c.acknowledge,
                  child: _label(busy == 'acknowledge', l.alertsAcknowledge),
                ),
              OutlinedButton(
                key: const Key('incident-resolve'),
                onPressed: busy != null
                    ? null
                    : () => _c.resolve(note: _note.text.trim()),
                child: _label(busy == 'resolve', l.incidentResolve),
              ),
            ],
          ),
          const SizedBox(height: 8),
          Text(
            l.incidentResolveHint,
            style: Theme.of(context).textTheme.bodySmall?.copyWith(
              color: Theme.of(context).colorScheme.onSurfaceVariant,
            ),
          ),
          const SizedBox(height: 14),
          TextField(
            key: const Key('incident-note'),
            controller: _note,
            minLines: 1,
            maxLines: 4,
            maxLength: 4000,
            decoration: InputDecoration(
              labelText: l.incidentNote,
              hintText: l.incidentNoteHint,
              border: const OutlineInputBorder(),
              isDense: true,
            ),
          ),
          Align(
            alignment: Alignment.centerRight,
            child: TextButton(
              key: const Key('incident-note-send'),
              onPressed: busy != null
                  ? null
                  : () async {
                      final t = _note.text.trim();
                      if (t.isEmpty) return;
                      await _c.addNote(t);
                      // Only clear once the server has it, so a failed note is
                      // still in the box to retry rather than lost.
                      if (_c.failure == null) _note.clear();
                    },
              child: _label(busy == 'note', l.incidentNoteSend),
            ),
          ),
        ],
      ),
    );
  }

  Widget _label(bool busy, String text) => busy
      ? const SizedBox(
          width: 16,
          height: 16,
          child: CircularProgressIndicator(strokeWidth: 2),
        )
      : Text(text);
}

/// A timeline entry. The server writes the sentence; this app only says what
/// kind of thing it was and when, because inventing wording for an event the
/// server already described would only let the two disagree.
class _Event extends StatelessWidget {
  const _Event({super.key, required this.event});

  final AlertIncidentEvent event;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final kind = switch (event.kind) {
      AlertIncidentEventKind.opened => l.incidentEventOpened,
      AlertIncidentEventKind.flapping => l.incidentEventFlapping,
      AlertIncidentEventKind.changed => l.incidentEventChanged,
      AlertIncidentEventKind.acknowledged => l.incidentEventAcknowledged,
      AlertIncidentEventKind.note => l.incidentEventNote,
      AlertIncidentEventKind.renotified => l.incidentEventRenotified,
      AlertIncidentEventKind.resolved => l.incidentEventResolved,
      AlertIncidentEventKind.notificationDelivered => l.incidentEventDelivered,
      AlertIncidentEventKind.notificationFailed => l.incidentEventFailed,
      AlertIncidentEventKind.notificationSuppressed =>
        l.incidentEventSuppressed,
      AlertIncidentEventKind.notificationMuted => l.incidentEventMuted,
      AlertIncidentEventKind.unknown => l.incidentEventUnknown,
    };

    return Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: 8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(
                kind,
                style: theme.textTheme.bodyMedium?.copyWith(
                  fontWeight: FontWeight.w600,
                ),
              ),
              Text(
                relativeTimeOf(l, event.at),
                style: theme.textTheme.bodySmall?.copyWith(
                  color: theme.colorScheme.onSurfaceVariant,
                ),
              ),
              if (event.actorEmail != null)
                Text(
                  event.actorEmail!,
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: theme.colorScheme.primary,
                  ),
                ),
            ],
          ),
          if (event.message.isNotEmpty)
            Text(event.message, style: theme.textTheme.bodyMedium),
        ],
      ),
    );
  }
}

SeverityLevel _levelOf(AlertSeverity s) => switch (s) {
  AlertSeverity.critical => SeverityLevel.critical,
  AlertSeverity.warning => SeverityLevel.warning,
  AlertSeverity.info => SeverityLevel.info,
  AlertSeverity.unknown => SeverityLevel.unknown,
};

/// One series that behaved differently, with both means so the score can
/// be checked rather than taken on faith.
class _Correlation extends StatelessWidget {
  const _Correlation({required this.correlation});

  final MetricCorrelation correlation;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final up = correlation.direction == MetricCorrelationDirection.up;

    return Padding(
      key: Key('correlation-${correlation.seriesId}'),
      padding: const EdgeInsets.symmetric(vertical: 5),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  correlation.metricName,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: theme.textTheme.bodyMedium,
                ),
              ),
              Text(
                // The change as a ratio, or nothing when the baseline was
                // zero: a ratio against zero is not a number.
                correlation.changeRatio == null
                    ? l.correlationsNoRatio
                    : _signed(correlation.changeRatio!),
                style: theme.textTheme.bodySmall?.copyWith(
                  color: severityTextColor(
                    context,
                    up ? SeverityLevel.critical : SeverityLevel.info,
                  ),
                ),
              ),
            ],
          ),
          Text(
            // Both means, because the score is a claim and these are the
            // evidence for it.
            l.correlationsMeans(
              incidentNumber(correlation.baselineMean),
              incidentNumber(correlation.windowMean),
              incidentNumber(correlation.score),
            ),
            style: theme.textTheme.bodySmall?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
          if (correlation.attributes.isNotEmpty)
            Text(
              [
                for (final e in correlation.attributes.entries.take(3))
                  '${e.key}=${e.value}',
              ].join(' · '),
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: theme.textTheme.bodySmall?.copyWith(
                color: theme.colorScheme.onSurfaceVariant,
              ),
            ),
        ],
      ),
    );
  }
}

String _signed(double ratio) {
  final percent = ratio * 100;
  final shown = percent.abs() >= 10
      ? percent.toStringAsFixed(0)
      : percent.toStringAsFixed(1);
  return percent > 0 ? '+${percentText(shown)}' : percentText(shown);
}
