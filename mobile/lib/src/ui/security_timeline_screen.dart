// What openlog knows around a finding, ordered by time (security.md §9).
//
// The titles and details are text from the monitored systems, drawn as text.
// The one thing the screen must not leave to be guessed is that the events are
// close in time and nothing more, so it says that above the list.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../sections.dart';
import '../security.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'security_finding_screen.dart';
import 'security_labels.dart';
import 'severity.dart';
import 'theme.dart';
import 'trace_screen.dart';

String timelineWindowLabel(L l, String window) => switch (window) {
  '15m' => l.timelineWindow15m,
  '6h' => l.timelineWindow6h,
  '24h' => l.timelineWindow24h,
  _ => l.timelineWindow1h,
};

String timelineSourceLabel(L l, String source) => switch (source) {
  'findings' => l.timelineSourceFindings,
  'requests' => l.timelineSourceRequests,
  'errors' => l.timelineSourceErrors,
  'logins' => l.timelineSourceLogins,
  'changes' => l.timelineSourceChanges,
  'deployments' => l.timelineSourceDeployments,
  'host_events' => l.timelineSourceHostEvents,
  _ => source,
};

/// A type this build has never heard of reads as the server spells it.
String timelineTypeLabel(L l, String type) => switch (type) {
  'finding_event' => l.timelineTypeFinding,
  'finding_opened' => l.timelineTypeFindingOpened,
  'finding_resolved' => l.timelineTypeFindingResolved,
  'request_probe' => l.timelineTypeProbe,
  'status_burst' => l.timelineTypeStatusBurst,
  'new_route' => l.timelineTypeNewRoute,
  'address_requests' => l.timelineTypeAddressRequests,
  'error_group' => l.timelineTypeError,
  'login_ok' => l.timelineTypeLoginOk,
  'login_failed' => l.timelineTypeLoginFailed,
  'inventory_change' => l.timelineTypeInventoryChange,
  'deployment' => l.timelineTypeDeployment,
  'host_process' => l.timelineTypeProcess,
  'host_connection' => l.timelineTypeConnection,
  'host_file' => l.timelineTypeFile,
  _ => type,
};

String _relationLabel(L l, String relation) => switch (relation) {
  'this' => l.timelineRelationThis,
  'subject' => l.timelineRelationSubject,
  'host' => l.timelineRelationHost,
  'service' => l.timelineRelationService,
  'address' => l.timelineRelationAddress,
  _ => relation,
};

String _detailLabel(L l, String key) => switch (key) {
  'rule_id' => l.timelineDetailRule,
  'source' => l.timelineDetailSource,
  'status' => l.timelineDetailStatus,
  'answered' => l.timelineDetailAnswered,
  'tool' => l.timelineDetailTool,
  'refused' => l.timelineDetailRefused,
  'error_type' => l.timelineDetailErrorType,
  'user' => l.timelineDetailUser,
  'category' => l.timelineDetailCategory,
  'kind' => l.timelineDetailKind,
  'explained_by' => l.timelineDetailPackage,
  'previous_version' => l.timelineDetailPrevious,
  'environment' => l.timelineDetailEnvironment,
  _ => key,
};

class SecurityTimelineScreen extends StatefulWidget {
  const SecurityTimelineScreen({
    super.key,
    required this.session,
    required this.sections,
    required this.id,
  });

  final SessionController session;
  final Sections sections;
  final String id;

  @override
  State<SecurityTimelineScreen> createState() => _SecurityTimelineScreenState();
}

class _SecurityTimelineScreenState extends State<SecurityTimelineScreen> {
  late final _c = widget.sections.securityTimeline(widget.id);

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _c.refresh());
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return ListenableBuilder(
      listenable: _c,
      builder: (context, _) => DetailScreen<SecurityTimeline>(
        controller: _c,
        baseUrl: widget.session.baseUrl ?? '',
        title: l.timelineTitle,
        builder: _body,
      ),
    );
  }

  List<Widget> _body(BuildContext context, SecurityTimeline t) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    String names(Iterable<SecurityTimelineSource> sources) =>
        sources.map((s) => timelineSourceLabel(l, s.source)).join(', ');
    final cut = t.sources.where((s) => s.truncated);
    final missing = t.sources.where((s) => s.status == 'unavailable');
    final events = _c.events;
    return [
      Card(
        key: const Key('timeline-correlation'),
        margin: EdgeInsets.zero,
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Text(l.timelineCorrelation),
        ),
      ),
      Wrap(
        spacing: 12,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          Text(l.timelineWindow, style: muted),
          DropdownButton<String>(
            key: const Key('timeline-window'),
            value: _c.window,
            underline: const SizedBox.shrink(),
            items: [
              for (final w in timelineWindows)
                DropdownMenuItem(
                  value: w,
                  child: Text(timelineWindowLabel(l, w)),
                ),
            ],
            onChanged: (w) {
              if (w != null && w != _c.window) _c.look(w);
            },
          ),
        ],
      ),
      if (t.scope.addresses.isNotEmpty)
        Text(l.timelineAddresses(t.scope.addresses.join(', ')), style: muted),
      Wrap(
        spacing: 8,
        children: [
          for (final s in t.sources)
            if (s.count > 0)
              FilterChip(
                key: Key('timeline-source-${s.source}'),
                label: Text('${timelineSourceLabel(l, s.source)} (${s.count})'),
                selected: !_c.hidden.contains(s.source),
                onSelected: (_) => _c.toggle(s.source),
              ),
        ],
      ),
      for (final s in t.sources)
        if (s.status == 'failed')
          Text(
            l.timelineFailed(timelineSourceLabel(l, s.source), s.message),
            style: theme.textTheme.bodySmall?.copyWith(
              color: theme.colorScheme.error,
            ),
          ),
      if (cut.isNotEmpty) Text(l.timelineCut(names(cut)), style: muted),
      if (missing.isNotEmpty)
        Text(l.timelineMissing(names(missing)), style: muted),
      if (t.truncated) Text(l.timelineTruncated, style: muted),
      const SizedBox(height: 12),
      if (events.isEmpty) Text(l.timelineEmpty, style: muted),
      for (final e in events) _event(context, l, theme, muted, e),
    ];
  }

  Widget _event(
    BuildContext context,
    L l,
    ThemeData theme,
    TextStyle? muted,
    SecurityTimelineEvent e,
  ) {
    final own = e.relation == 'this';
    final when = e.notBefore != null
        ? l.timelineBetween(
            securityMoment(e.notBefore!),
            securityMoment(e.time),
          )
        : e.until != null
        ? '${securityMoment(e.time)} – ${securityMoment(e.until!)}'
        : securityMoment(e.time);
    final facts = [
      if (e.service.isNotEmpty) l.timelineService(e.service),
      if (e.address.isNotEmpty) l.timelineAddress(e.address),
      for (final (k, v) in timelineDetails(e.details))
        '${_detailLabel(l, k)}: $v',
    ].join(' · ');
    return Container(
      key: ValueKey(
        'timeline-${e.type}-${e.time.toIso8601String()}-${e.title}',
      ),
      margin: const EdgeInsets.only(bottom: 14),
      padding: const EdgeInsets.only(left: 12),
      decoration: BoxDecoration(
        border: Border(
          left: BorderSide(
            width: 3,
            color: own
                ? theme.colorScheme.primary
                : theme.colorScheme.outlineVariant,
          ),
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(when, style: muted),
          Text(timelineTypeLabel(l, e.type), style: theme.textTheme.titleSmall),
          Wrap(
            spacing: 6,
            runSpacing: 4,
            children: [
              if (e.severity.isNotEmpty)
                Tag(
                  label: securitySeverityLabel(l, e.severity).$1,
                  level: securitySeverityLabel(l, e.severity).$2,
                ),
              Tag(label: _relationLabel(l, e.relation)),
              if (e.count > 1) Tag(label: l.timelineTimes(e.count)),
              if (e.details['new'] == 'true')
                Tag(label: l.timelineNewError, level: SeverityLevel.warning),
              if (e.details['during_deployment'] == 'true')
                Tag(label: l.changeDuringDeployment),
            ],
          ),
          if (e.title.isNotEmpty)
            SelectableText(e.title, style: mono(theme.textTheme.bodySmall)),
          if (facts.isNotEmpty) Text(facts, style: muted),
          if (e.traceId.isNotEmpty)
            TextButton(
              onPressed: () => Navigator.of(context).push(
                MaterialPageRoute<void>(
                  builder: (_) => TraceScreen(
                    session: widget.session,
                    sections: widget.sections,
                    traceId: e.traceId,
                  ),
                ),
              ),
              child: Text(l.timelineOpenTrace),
            ),
          if (e.findingId.isNotEmpty && !own)
            TextButton(
              onPressed: () => Navigator.of(context).push(
                MaterialPageRoute<void>(
                  builder: (_) => SecurityFindingScreen(
                    session: widget.session,
                    sections: widget.sections,
                    id: e.findingId,
                  ),
                ),
              ),
              child: Text(l.timelineOpenFinding),
            ),
        ],
      ),
    );
  }
}
