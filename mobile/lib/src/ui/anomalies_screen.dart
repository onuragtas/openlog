// Sudden changes that openlog found without a rule: the list, one of them with
// its curve, and the settings. The same three pages as /anomalies on the web.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../anomalies.dart';
import '../api/schema.g.dart';
import '../logs.dart';
import '../percent.dart';
import '../roles.dart';
import '../sections.dart';
import '../session.dart';
import '../time_range.dart';
import 'detail_scaffold.dart';
import 'edit_page.dart';
import 'failure_text.dart';
import 'host_screen.dart';
import 'incident_screen.dart';
import 'list_scaffold.dart';
import 'logs_screen.dart';
import 'normal_range_chart.dart';
import 'rum_screen.dart';
import 'service_screen.dart';
import 'severity.dart';
import 'theme.dart';

AlertSeverity _severity(Anomaly a) =>
    AlertSeverity.fromJson(a.severity.wire, 'severity');

class AnomaliesBody extends StatefulWidget {
  const AnomaliesBody({
    super.key,
    required this.session,
    required this.sections,
    required this.active,
  });

  final SessionController session;
  final Sections sections;
  final bool active;

  @override
  State<AnomaliesBody> createState() => _AnomaliesBodyState();
}

class _AnomaliesBodyState extends State<AnomaliesBody> {
  @override
  void initState() {
    super.initState();
    if (widget.active) _load();
  }

  @override
  void didUpdateWidget(AnomaliesBody old) {
    super.didUpdateWidget(old);
    if (widget.active && !old.active) _load();
  }

  void _load() {
    final c = widget.sections.anomalies;
    if (c.loaded || c.loadingFirst) return;
    WidgetsBinding.instance.addPostFrameCallback((_) => c.refresh());
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = widget.sections.anomalies;
    return ListenableBuilder(
      listenable: c,
      builder: (context, _) => c.notOffered
          ? const NotOfferedNote()
          : ListScreen<Anomaly>(
              controller: c,
              baseUrl: widget.session.baseUrl ?? '',
              emptyTitle: c.state == 'active'
                  ? l.anomaliesEmpty
                  : l.anomaliesEmptyAll,
              header: _header(context, l, c),
              itemBuilder: (context, i) => AnomalyCard(
                anomaly: c.items[i],
                onOpen: () => _open(c.items[i]),
              ),
            ),
    );
  }

  Future<void> _open(Anomaly a) async {
    await openAnomaly(context, widget.session, widget.sections, a.id);
    await widget.sections.anomalies.refresh();
  }

  Widget _header(BuildContext context, L l, AnomaliesController c) {
    final muted = Theme.of(context).textTheme.bodySmall?.copyWith(
      color: Theme.of(context).colorScheme.onSurfaceVariant,
    );
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 0, 4, 6),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(l.anomaliesAbout, style: muted),
          const SizedBox(height: 8),
          Wrap(
            spacing: 8,
            runSpacing: 4,
            children: [
              for (final (state, name) in [
                ('active', l.anomaliesActive),
                ('ended', l.anomaliesEnded),
                ('all', l.anomaliesAll),
              ])
                ChoiceChip(
                  key: Key('anomalies-$state'),
                  label: Text(name),
                  selected: c.state == state,
                  onSelected: (_) => c.show(state: state),
                ),
            ],
          ),
          const SizedBox(height: 4),
          Row(
            children: [
              Expanded(
                child: DropdownButton<AnomalyArea?>(
                  key: const Key('anomalies-area'),
                  isExpanded: true,
                  value: c.area,
                  items: [
                    DropdownMenuItem(child: Text(l.anomaliesAllAreas)),
                    for (final a in AnomalyArea.values)
                      if (a != AnomalyArea.unknown)
                        DropdownMenuItem(
                          value: a,
                          child: Text(anomalyAreaName(l, a)),
                        ),
                  ],
                  onChanged: (a) => c.show(area: a, anyArea: a == null),
                ),
              ),
              IconButton(
                key: const Key('anomalies-settings'),
                tooltip: l.anomaliesSettings,
                onPressed: () => Navigator.of(context).push(
                  MaterialPageRoute<void>(
                    builder: (_) => AnomalySettingsScreen(
                      session: widget.session,
                      sections: widget.sections,
                    ),
                  ),
                ),
                icon: const Icon(Icons.tune),
              ),
            ],
          ),
          if (c.coverage case final coverage?)
            _Coverage(coverage: coverage, style: muted),
        ],
      ),
    );
  }
}

/// Opens one, from the list, from an incident or from what began with it.
Future<void> openAnomaly(
  BuildContext context,
  SessionController session,
  Sections sections,
  String id,
) => Navigator.of(context).push(
  MaterialPageRoute<void>(
    builder: (_) =>
        AnomalyScreen(session: session, sections: sections, anomalyId: id),
  ),
);

class _Coverage extends StatelessWidget {
  const _Coverage({required this.coverage, required this.style});

  final AnomalyCoverage coverage;
  final TextStyle? style;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = coverage;
    return switch (c.state) {
      AnomalyCoverageState.off => Text(l.anomaliesOff, style: style),
      AnomalyCoverageState.starting => Text(l.anomaliesStarting, style: style),
      _ => Column(
        key: const Key('anomalies-coverage'),
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            [
              l.anomaliesWatched(c.watched),
              if (c.learning > 0 && c.learningUntil != null)
                l.anomaliesLearning(
                  c.learning,
                  anomalyMoment(c.learningUntil!),
                ),
              if (c.skipped > 0) l.anomaliesSkipped(c.skipped),
            ].join(' '),
            style: style,
          ),
          if (c.state == AnomalyCoverageState.behind)
            Text(
              l.anomaliesBehind,
              style: style?.copyWith(
                color: severityTextColor(context, SeverityLevel.warning),
              ),
            ),
        ],
      ),
    };
  }
}

/// A moment on this phone's clock, to the minute.
String anomalyMoment(DateTime at) =>
    at.toLocal().toString().substring(0, 'yyyy-mm-dd hh:mm'.length);

class AnomalyCard extends StatelessWidget {
  const AnomalyCard({super.key, required this.anomaly, required this.onOpen});

  final Anomaly anomaly;
  final VoidCallback onOpen;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final text = Theme.of(context).textTheme;
    final muted = text.bodySmall?.copyWith(
      color: Theme.of(context).colorScheme.onSurfaceVariant,
    );
    final a = anomaly;
    final end = anomalyEnd(l, a);
    return Card(
      key: Key('anomaly-${a.id}'),
      margin: const EdgeInsets.symmetric(vertical: 6, horizontal: 4),
      child: InkWell(
        onTap: onOpen,
        borderRadius: BorderRadius.circular(Radii.lg),
        child: Padding(
          padding: const EdgeInsets.all(14),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Wrap(
                spacing: 8,
                runSpacing: 4,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  if (end == null)
                    SeverityChip(severity: _severity(a))
                  else
                    OutlineTag(label: end),
                  Text(
                    [
                      anomalySubjectKind(l, a.subject),
                      if (a.subject.environment.isNotEmpty)
                        a.subject.environment,
                    ].join(' · '),
                    style: muted,
                  ),
                ],
              ),
              const SizedBox(height: 8),
              Text(anomalyTitle(l, a), style: text.titleMedium),
              const SizedBox(height: 2),
              Text(
                '${anomalyValue(l, a.value, a.unit)}, ${anomalyNormalOf(l, a)}',
                style: text.bodyMedium,
              ),
              const SizedBox(height: 6),
              Text(
                [
                  l.anomaliesBegan(relativeTimeOf(l, a.startedAt)),
                  if (a.related.isNotEmpty) l.anomaliesOthers(a.related.length),
                ].join(' · '),
                style: muted,
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class AnomalyScreen extends StatefulWidget {
  const AnomalyScreen({
    super.key,
    required this.session,
    required this.sections,
    required this.anomalyId,
  });

  final SessionController session;
  final Sections sections;
  final String anomalyId;

  @override
  State<AnomalyScreen> createState() => _AnomalyScreenState();
}

class _AnomalyScreenState extends State<AnomalyScreen> {
  late final _c = AnomalyController(widget.sections.client, widget.anomalyId);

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
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailScreen<AnomalyDetail>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      title: L.of(context).anomaliesTab,
      builder: _body,
    ),
  );

  List<Widget> _body(BuildContext context, AnomalyDetail d) {
    final l = L.of(context);
    final text = Theme.of(context).textTheme;
    final muted = text.bodySmall?.copyWith(
      color: Theme.of(context).colorScheme.onSurfaceVariant,
    );
    final a = anomalyRow(d);
    final end = anomalyEnd(l, a);
    final down = a.direction == AnomalyDirection.down;
    return [
      Wrap(
        spacing: 8,
        runSpacing: 4,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          if (end == null)
            SeverityChip(severity: _severity(a))
          else
            OutlineTag(label: end),
          OutlineTag(label: anomalySubjectKind(l, a.subject)),
          if (a.subject.environment.isNotEmpty)
            OutlineTag(label: a.subject.environment),
        ],
      ),
      const SizedBox(height: 12),
      Text(
        anomalyTitle(l, a),
        key: const Key('anomaly-title'),
        style: text.titleLarge?.copyWith(fontWeight: FontWeight.w600),
      ),
      const SizedBox(height: 10),
      Text(anomalyValue(l, a.value, a.unit), style: text.headlineSmall),
      Text(
        [
          anomalyNormalOf(l, a),
          if (a.ratio >= 1.5) l.anomaliesTimesMore(anomalyNumber(a.ratio)),
          if (down && a.ratio > 0) l.anomaliesShare(formatPercent(a.ratio)),
        ].join(' · '),
        style: muted,
      ),
      const SizedBox(height: 14),
      if (d.series.length < 2)
        Text(l.anomaliesNoCurve, style: muted)
      else
        NormalRangeChart(
          key: const Key('anomaly-chart'),
          points: d.series,
          label: l.anomaliesCurve(anomalySignal(l, a.signal)),
          format: (v) => anomalyValue(l, v, a.unit),
          marks: [
            a.deployment?.at ?? a.startedAt,
            if (a.endedAt != null) a.endedAt!,
          ],
        ),
      const SizedBox(height: 12),
      if (a.deployment case final deployment?)
        Padding(
          padding: const EdgeInsets.only(bottom: 8),
          child: Text(
            '${l.anomaliesDeployment(deployment.service, deployment.version, deployment.previousVersion)} (${anomalyMoment(deployment.at)})',
            style: text.bodyMedium,
          ),
        ),
      Text(l.anomaliesBegan(anomalyMoment(a.startedAt)), style: muted),
      if (a.endedAt != null)
        Text(l.anomaliesEndedAt(anomalyMoment(a.endedAt!)), style: muted),
      _links(l, a),
      DetailSection(
        title: l.anomaliesExpectedTitle,
        children: _expected(l, a, muted),
      ),
      if (d.relatedAnomalies.isNotEmpty)
        DetailSection(
          title: l.anomaliesTogether,
          children: [
            Text(l.anomaliesTogetherHint, style: muted),
            for (final r in d.relatedAnomalies)
              AnomalyCard(
                anomaly: r,
                onOpen: () =>
                    openAnomaly(context, widget.session, widget.sections, r.id),
              ),
          ],
        ),
      DetailSection(
        title: l.anomaliesWhy,
        children: [
          for (final w in anomalyWhy(l, d.why))
            Padding(
              padding: const EdgeInsets.only(bottom: 6),
              child: Text('• $w'),
            ),
        ],
      ),
    ];
  }

  Widget _links(L l, Anomaly a) {
    final now = DateTime.now().toUtc();
    final (session, sections) = (widget.session, widget.sections);
    Widget link(String key, String label, Widget Function() screen) =>
        OutlinedButton.icon(
          key: Key(key),
          onPressed: () => Navigator.of(
            context,
          ).push(MaterialPageRoute<void>(builder: (_) => screen())),
          icon: const Icon(Icons.arrow_forward, size: 18),
          label: Text(label),
        );
    final s = a.subject;
    final ns = s.namespace ?? '';
    final end = (a.endedAt ?? now).add(const Duration(minutes: 15));
    return Padding(
      padding: const EdgeInsets.only(top: 12),
      child: Wrap(
        spacing: 8,
        runSpacing: 4,
        children: [
          if (a.incidentId case final incident?)
            link(
              'anomaly-incident',
              l.anomaliesOpenIncident,
              () => IncidentScreen(
                session: session,
                sections: sections,
                incidentId: incident,
                ruleName: l.ruleTypeSuddenChange,
              ),
            ),
          switch (s.type) {
            AnomalySubjectType.host => link(
              'anomaly-host',
              l.anomaliesOpenHost,
              () => HostScreen(
                session: session,
                sections: sections,
                hostId: s.id,
                hostName: s.name,
              ),
            ),
            AnomalySubjectType.service => link(
              'anomaly-service',
              l.anomaliesOpenService,
              () => ServiceScreen(
                session: session,
                sections: sections,
                serviceName: ns.isEmpty ? s.id : s.id.substring(ns.length + 1),
              ),
            ),
            AnomalySubjectType.site => link(
              'anomaly-site',
              l.anomaliesOpenSite,
              () =>
                  RumAppScreen(session: session, sections: sections, app: s.id),
            ),
            AnomalySubjectType.program => link(
              'anomaly-logs',
              l.anomaliesOpenLogs,
              () => LogsScreen(
                session: session,
                sections: sections,
                logs: LogsController(
                  sections.client,
                  program: s.id,
                  window: TimeRange.absolute(
                    a.startedAt.subtract(const Duration(hours: 1)),
                    end.isAfter(now) ? now : end,
                  ),
                ),
                title: l.anomaliesOpenLogs,
                scopeLabel: s.name,
              ),
            ),
            AnomalySubjectType.unknown => const SizedBox.shrink(),
          },
        ],
      ),
    );
  }

  List<Widget> _expected(L l, Anomaly a, TextStyle? muted) {
    if (!can(widget.session.me?.role, 'alerts.write')) {
      return [Text(l.anomaliesExpectedReadOnly, style: muted)];
    }
    final busy = _c.busy != null;
    final signal = anomalySignal(l, a.signal);
    return [
      if (!a.expected)
        FilledButton(
          key: const Key('anomaly-once'),
          onPressed: busy ? null : () => _c.expected('once'),
          child: Text(l.anomaliesExpectedOnce),
        ),
      OutlinedButton(
        key: const Key('anomaly-signal'),
        onPressed: busy ? null : () => _c.expected('signal'),
        child: Text(l.anomaliesExpectedSignal(signal, a.subject.name)),
      ),
      OutlinedButton(
        key: const Key('anomaly-subject'),
        onPressed: busy ? null : () => _c.expected('subject'),
        child: Text(l.anomaliesExpectedSubject(a.subject.name)),
      ),
      const SizedBox(height: 4),
      Text(l.anomaliesExpectedHint, style: muted),
      if (_c.marked || a.expected)
        Text(
          l.anomaliesExpectedDone,
          key: const Key('anomaly-marked'),
          style: TextStyle(
            color: severityTextColor(context, SeverityLevel.good),
          ),
        ),
      FailureBanner(
        failure: _c.markFailure,
        baseUrl: widget.session.baseUrl ?? '',
      ),
    ];
  }
}

class AnomalySettingsScreen extends StatefulWidget {
  const AnomalySettingsScreen({
    super.key,
    required this.session,
    required this.sections,
  });

  final SessionController session;
  final Sections sections;

  @override
  State<AnomalySettingsScreen> createState() => _AnomalySettingsScreenState();
}

class _AnomalySettingsScreenState extends State<AnomalySettingsScreen> {
  late final _c = AnomalySettingsController(widget.sections.client);

  /// Null until the settings are there.
  bool? _enabled;
  var _areas = <AnomalyArea>{};
  var _sensitivity = '';
  var _notify = '';
  var _muted = <AnomalyMuted>[];
  bool _dirty = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) async {
      await _c.refresh();
      if (mounted) _take();
    });
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  void _take() {
    final s = _c.value;
    if (s == null) return;
    setState(() {
      _enabled = s.enabled;
      _areas = s.areas.toSet();
      _sensitivity = s.sensitivity.wire;
      _notify = s.notify.wire;
      _muted = [...s.muted];
      _dirty = false;
    });
  }

  void _change(VoidCallback f) => setState(() {
    f();
    _dirty = true;
  });

  Future<void> _save() async {
    final ok = await _c.save(
      enabled: _enabled!,
      areas: _areas,
      sensitivity: _sensitivity,
      notify: _notify,
      muted: _muted,
    );
    if (ok && mounted) _take();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return ListenableBuilder(
      listenable: _c,
      builder: (context, _) {
        final enabled = _enabled;
        if (enabled == null) {
          return DetailScreen<AnomalySettings>(
            controller: _c,
            baseUrl: widget.session.baseUrl ?? '',
            title: l.anomaliesSettings,
            builder: (_, _) => const [],
          );
        }
        final manages = can(widget.session.me?.role, 'alerts.manage');
        final small = Theme.of(context).textTheme.bodySmall?.copyWith(
          color: Theme.of(context).colorScheme.onSurfaceVariant,
        );
        Widget heading(String s) =>
            Text(s, style: Theme.of(context).textTheme.titleSmall);
        return EditPage(
          title: l.anomaliesSettings,
          dirty: _dirty,
          busy: _c.saving,
          failure: _c.failure,
          baseUrl: widget.session.baseUrl ?? '',
          action: l.anomaliesSave,
          onSave: manages && _dirty ? _save : null,
          children: [
            Text(l.anomaliesAbout, style: small),
            if (!manages) Text(l.anomaliesSettingsReadOnly, style: small),
            SwitchListTile(
              key: const Key('anomalies-enabled'),
              contentPadding: EdgeInsets.zero,
              title: Text(l.anomaliesEnabled),
              value: enabled,
              onChanged: manages ? (v) => _change(() => _enabled = v) : null,
            ),
            if (enabled) ...[
              heading(l.anomaliesWhere),
              Wrap(
                spacing: 8,
                runSpacing: 4,
                children: [
                  for (final a in AnomalyArea.values)
                    if (a != AnomalyArea.unknown)
                      FilterChip(
                        key: Key('anomalies-area-${a.wire}'),
                        label: Text(anomalyAreaName(l, a)),
                        selected: _areas.contains(a),
                        onSelected: manages
                            ? (on) => _change(
                                () => on ? _areas.add(a) : _areas.remove(a),
                              )
                            : null,
                      ),
                ],
              ),
              heading(l.anomaliesNotify),
              _choices(
                'notify',
                _notify,
                [
                  ('all', l.anomaliesNotifyAll),
                  ('big', l.anomaliesNotifyBig),
                  ('none', l.anomaliesNotifyNone),
                ],
                manages,
                (v) => _notify = v,
              ),
              Text(l.anomaliesNotifyHint, style: small),
              heading(l.anomaliesSensitivity),
              _choices(
                'sensitivity',
                _sensitivity,
                [
                  ('low', l.anomaliesSensitivityLow),
                  ('normal', l.anomaliesSensitivityNormal),
                  ('high', l.anomaliesSensitivityHigh),
                ],
                manages,
                (v) => _sensitivity = v,
              ),
            ],
            heading(l.anomaliesMuted),
            if (_muted.isEmpty)
              Text(l.anomaliesMutedEmpty, style: small)
            else
              Column(
                children: [
                  for (final (i, m) in _muted.indexed)
                    ListTile(
                      contentPadding: EdgeInsets.zero,
                      title: Text(m.subject.name),
                      subtitle: Text(
                        [
                          anomalySubjectKind(l, m.subject),
                          if (m.subject.environment.isNotEmpty)
                            m.subject.environment,
                          m.signal == null
                              ? l.anomaliesMutedAll
                              : anomalySignal(l, m.signal!),
                        ].join(' · '),
                      ),
                      trailing: manages
                          ? IconButton(
                              key: Key('anomalies-unmute-$i'),
                              tooltip: l.anomaliesUnmute,
                              onPressed: () => _change(
                                () => _muted = [..._muted]..removeAt(i),
                              ),
                              icon: const Icon(Icons.delete_outline),
                            )
                          : null,
                    ),
                ],
              ),
          ],
        );
      },
    );
  }

  Widget _choices(
    String name,
    String value,
    List<(String, String)> options,
    bool on,
    ValueChanged<String> pick,
  ) => RadioGroup<String>(
    groupValue: value,
    onChanged: (v) {
      if (on && v != null) _change(() => pick(v));
    },
    child: Column(
      children: [
        for (final (v, label) in options)
          RadioListTile<String>(
            key: Key('anomalies-$name-$v'),
            contentPadding: EdgeInsets.zero,
            dense: true,
            enabled: on,
            value: v,
            title: Text(label),
          ),
      ],
    ),
  );
}
