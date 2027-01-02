// The Sensors tab: which hosts run the security sensor and how it is doing.
// Reasons and versions come from the hosts, so they are only shown as text.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../roles.dart';
import '../security_sensor.dart';
import 'host_screen.dart';
import 'list_scaffold.dart';
import 'security_labels.dart';
import 'security_section.dart';
import 'severity.dart';

/// The state, for a degraded sensor what it does not do, and what is worth
/// knowing now: still learning, events that were lost or wait on the host.
class SensorStatus extends StatelessWidget {
  const SensorStatus({
    super.key,
    required this.state,
    required this.reason,
    required this.sheddingReason,
    required this.learning,
    this.udpLearning,
    this.udpGap,
    required this.lost,
    required this.queued,
  });

  SensorStatus.of(SecuritySensor s, {Key? key})
    : this(
        key: key,
        state: s.state,
        reason: s.reason,
        sheddingReason: s.sheddingReason,
        learning: s.learningUntil,
        udpLearning: s.udpLearningUntil,
        udpGap: s.connections ? s.udpReason : null,
        lost: s.lost,
        queued: s.queueEvents,
      );

  SensorStatus.ofDetail(SecuritySensorDetail s, {Key? key})
    : this(
        key: key,
        state: s.state,
        reason: s.reason,
        sheddingReason: s.sheddingReason,
        learning: s.learningUntil,
        udpLearning: s.udpLearningUntil,
        udpGap: s.connections ? s.udpReason : null,
        lost: s.lost,
        queued: s.queueEvents,
      );

  final String state;
  final String? reason;
  final String? sheddingReason;
  final DateTime? learning;
  final DateTime? udpLearning;

  /// What of outgoing UDP the sensor does not see, in its own words.
  final String? udpGap;
  final int lost;
  final int queued;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final small = Theme.of(context).textTheme.bodySmall;
    final (label, level) = sensorStateLabel(l, state);
    final problem = sensorProblem(state, reason, sheddingReason);
    final now = DateTime.now();
    final until = learningUntil(learning, now);
    final udp = udpLearningUntil(learning, udpLearning, now);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Tag(label: label, level: level),
        const SizedBox(height: 4),
        if (problem.isNotEmpty) Text(problem, style: small),
        if (until != null)
          Text(l.sensorLearning(securityMoment(until)), style: small),
        if (udp != null)
          Text(l.sensorLearningUdp(securityMoment(udp)), style: small),
        if (udpGap?.isNotEmpty ?? false)
          Text(l.sensorUdpGap(udpGap!), style: small),
        if (lost > 0)
          Text(
            l.sensorLost(lost),
            style: small?.copyWith(
              color: severityTextColor(context, SeverityLevel.critical),
            ),
          ),
        if (queued > 0) Text(l.sensorQueue(queued), style: small),
      ],
    );
  }
}

/// The two changes to a sensor. Both are about the whole host, so each says
/// what it does before it is confirmed.
class SensorActions extends StatelessWidget {
  const SensorActions({
    super.key,
    required this.hostId,
    required this.onBaseline,
    required this.onRemove,
  });

  final String hostId;

  /// Null while a change is running.
  final Future<bool> Function()? onBaseline;
  final Future<bool> Function()? onRemove;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Wrap(
      children: [
        TextButton(
          key: Key('sensor-baseline-$hostId'),
          onPressed: onBaseline == null
              ? null
              : () async {
                  final messenger = ScaffoldMessenger.of(context);
                  final sure = await confirmSecurity(
                    context,
                    title: l.sensorBaseline,
                    body: l.sensorBaselineHint,
                    action: l.sensorBaselineConfirm,
                  );
                  if (!sure || !await onBaseline!()) return;
                  messenger.showSnackBar(
                    SnackBar(content: Text(l.sensorBaselineDone)),
                  );
                },
          child: Text(l.sensorBaseline),
        ),
        TextButton(
          key: Key('sensor-remove-$hostId'),
          onPressed: onRemove == null
              ? null
              : () async {
                  final sure = await confirmSecurity(
                    context,
                    title: l.sensorRemove,
                    body: l.sensorRemoveHint,
                    action: l.sensorRemoveConfirm,
                  );
                  if (sure) await onRemove!();
                },
          child: Text(l.sensorRemove),
        ),
      ],
    );
  }
}

class SecuritySensorsBody extends SecurityTabBody {
  const SecuritySensorsBody({
    super.key,
    required super.session,
    required super.sections,
    required super.active,
    this.openLink = openInBrowser,
  });

  /// Injectable, because a test has no browser to open.
  final Future<bool> Function(Uri uri) openLink;

  @override
  State<SecuritySensorsBody> createState() => _SecuritySensorsBodyState();
}

class _SecuritySensorsBodyState extends SecurityTabState<SecuritySensorsBody> {
  late final _search = TextEditingController(
    text: widget.sections.securitySensors.query,
  );

  @override
  void loadIfNeeded() {
    final c = widget.sections.securitySensors;
    if (!c.loaded && !c.loadingFirst) c.refresh();
  }

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  Future<void> _openDocs() async {
    final l = L.of(context);
    final messenger = ScaffoldMessenger.of(context);
    final opened = await widget.openLink(
      sensorDocsUri(Localizations.localeOf(context).languageCode),
    );
    if (!opened) {
      messenger.showSnackBar(SnackBar(content: Text(l.securityLinkFailed)));
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = widget.sections.securitySensors;
    return ListenableBuilder(
      listenable: c,
      builder: (context, _) {
        final searching = c.query.trim().isNotEmpty;
        final none = c.loaded && c.items.isEmpty && c.failure == null;
        return ListScreen<SecuritySensor>(
          controller: c,
          baseUrl: widget.session.baseUrl ?? '',
          emptyTitle: c.notOffered
              ? l.serverNotOffered
              : c.failure != null
              ? l.securityNotLoaded
              : searching
              ? l.sensorEmptyFiltered
              : l.sensorEmpty,
          search: c.notOffered
              ? null
              : SearchField(
                  fieldKey: const Key('sensor-search'),
                  controller: _search,
                  hint: l.sensorSearch,
                  onSubmitted: (v) {
                    c.query = v;
                    c.refresh();
                  },
                ),
          header: c.notOffered || !c.loaded
              ? null
              : _header(l, c, explain: none && !searching),
          itemBuilder: (context, i) => _card(context, l, c, c.items[i]),
        );
      },
    );
  }

  /// What the tab is about, and for who has no sensor yet what one is.
  Widget _header(L l, SecuritySensorsController c, {required bool explain}) {
    final muted = Theme.of(context).textTheme.bodySmall?.copyWith(
      color: Theme.of(context).colorScheme.onSurfaceVariant,
    );
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 4, 4, 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(explain ? l.sensorEmptyHint : l.sensorIntro, style: muted),
          if (explain)
            TextButton.icon(
              key: const Key('sensor-docs'),
              onPressed: _openDocs,
              icon: const Icon(Icons.open_in_new, size: 16),
              label: Text(l.sensorDocs),
            )
          else if (c.items.isNotEmpty)
            Text(l.sensorTotal(c.total), style: muted),
        ],
      ),
    );
  }

  Widget _card(
    BuildContext context,
    L l,
    SecuritySensorsController c,
    SecuritySensor s,
  ) {
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final name = s.hostName.isEmpty ? s.hostId : s.hostName;
    final busy = c.acting != null;
    return Card(
      key: Key('sensor-${s.hostId}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 6),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            InkWell(
              key: Key('sensor-open-${s.hostId}'),
              onTap: () => Navigator.of(context).push(
                MaterialPageRoute<void>(
                  builder: (_) => HostScreen(
                    session: widget.session,
                    sections: widget.sections,
                    hostId: s.hostId,
                    hostName: name,
                  ),
                ),
              ),
              child: Row(
                children: [
                  Expanded(
                    child: Text(name, style: theme.textTheme.titleSmall),
                  ),
                  const Icon(Icons.chevron_right, size: 18),
                ],
              ),
            ),
            const SizedBox(height: 6),
            SensorStatus.of(s),
            const SizedBox(height: 4),
            Text(
              [
                '${l.sensorLastContact}: '
                    '${relativeTimeOf(l, s.lastContactAt)}',
                if (s.version.isNotEmpty) '${l.sensorVersion}: ${s.version}',
              ].join(' · '),
              style: muted,
            ),
            Wrap(
              children: [
                if (s.openFindings > 0)
                  TextButton(
                    key: Key('sensor-findings-${s.hostId}'),
                    onPressed: () => Navigator.of(context).push(
                      MaterialPageRoute<void>(
                        builder: (_) => HostFindingsScreen(
                          session: widget.session,
                          sections: widget.sections,
                          hostId: s.hostId,
                          hostName: name,
                        ),
                      ),
                    ),
                    child: Text(l.securityRuleOpen(s.openFindings)),
                  ),
                if (can(widget.session.me?.role, 'security.write'))
                  SensorActions(
                    hostId: s.hostId,
                    onBaseline: busy ? null : () => c.resetBaseline(s.hostId),
                    onRemove: busy ? null : () => c.forget(s.hostId),
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
