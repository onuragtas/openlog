// The Security tab of a host: its sensor, the files it watches, and what the
// host started and connected to. Paths, command lines, users and programs are
// chosen on the host, where an attacker may be, so they are only shown as text.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../roles.dart';
import '../rule_text.dart';
import '../sections.dart';
import '../security.dart';
import '../security_learning.dart';
import '../security_origin.dart';
import '../security_sensor.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'failure_text.dart';
import 'list_scaffold.dart';
import 'range_picker.dart';
import 'security_labels.dart';
import 'security_learning_body.dart';
import 'security_origin_body.dart';
import 'security_section.dart';
import 'security_sensors_body.dart';
import 'severity.dart';
import 'theme.dart';

class HostSecurityScreen extends StatefulWidget {
  const HostSecurityScreen({
    super.key,
    required this.session,
    required this.sections,
    required this.sensor,
    required this.hostName,
  });

  final SessionController session;
  final Sections sections;

  /// The host page's own, so that it hears when the sensor was removed.
  final SecuritySensorController sensor;
  final String hostName;

  @override
  State<HostSecurityScreen> createState() => _HostSecurityScreenState();
}

class _HostSecurityScreenState extends State<HostSecurityScreen> {
  late final _events = SecurityEventsController(
    widget.sections.client,
    widget.sensor.hostId,
  );
  late final _findings = SecurityFindingsController(
    widget.sections.client,
    hostId: widget.sensor.hostId,
  );
  late final _programs = OriginProgramsController(
    widget.sections.client,
    hostId: widget.sensor.hostId,
    limit: 200,
  );
  late final _learning = SecurityLearningController(
    widget.sections.client,
    hostId: widget.sensor.hostId,
  );
  final _search = TextEditingController();

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _refresh());
  }

  Future<void> _refresh() async {
    final findings = _findings.refresh();
    final programs = _programs.refresh();
    final learning = _learning.refresh();
    await widget.sensor.refresh();
    // A host without a sensor has no events to ask for.
    await Future.wait([
      findings,
      programs,
      learning,
      if (!widget.sensor.missing) _events.refresh(),
    ]);
  }

  @override
  void dispose() {
    _events.dispose();
    _findings.dispose();
    _programs.dispose();
    _learning.dispose();
    _search.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Scaffold(
      appBar: AppBar(
        title: Text(
          '${l.hostTabSecurity} · ${widget.hostName}',
          overflow: TextOverflow.ellipsis,
        ),
        actions: [
          RangeChip(
            controller: widget.sections.range,
            onPick: () {
              widget.sections.markRangeStale();
              _events.refresh();
            },
          ),
        ],
      ),
      body: ListenableBuilder(
        listenable: Listenable.merge([
          widget.sensor,
          _events,
          _findings,
          _programs,
          _learning,
        ]),
        builder: (context, _) => RefreshIndicator(
          onRefresh: _refresh,
          child: ListView(
            padding: const EdgeInsets.fromLTRB(16, 4, 16, 32),
            children: [
              _openFindings(context, l),
              HostLearning(controller: _learning, session: widget.session),
              if (widget.sensor.missing)
                _noSensor(context, l)
              else if (widget.sensor.notOffered)
                const NotOfferedNote()
              else ...[
                FailureBanner(
                  failure: widget.sensor.failure,
                  baseUrl: widget.session.baseUrl ?? '',
                ),
                if (widget.sensor.loadingFirst)
                  const Center(child: CircularProgressIndicator()),
                if (widget.sensor.value case final s?) ...[
                  ..._sensor(context, l, s),
                  if (s.checks case final checks?) _checks(context, l, checks),
                  ..._hardening(context, l, s.checks ?? const []),
                  _changed(context, l, s),
                  _eventList(context, l),
                ],
              ],
              // Containers are known without a sensor as well. A server that is
              // older than this is nothing to tell on every host.
              if (!_programs.notOffered) _runs(context, l),
            ],
          ),
        ),
      ),
    );
  }

  /// They come from the system log and from scans as well, so a host without a
  /// sensor has them too, and its page must not look clean.
  Widget _openFindings(BuildContext context, L l) {
    final c = _findings;
    return DetailSection(
      key: const Key('host-findings'),
      title: l.hostFindings,
      children: [
        FailureBanner(
          failure: c.failure,
          baseUrl: widget.session.baseUrl ?? '',
        ),
        if (c.loadingFirst)
          const LinearProgressIndicator()
        else if (c.notOffered)
          const NotOfferedNote(padding: EdgeInsets.zero)
        else if (c.loaded && c.items.isEmpty)
          Text(l.hostNoFindings),
        for (final f in c.items.take(5))
          ListTile(
            key: Key('host-finding-${f.id}'),
            contentPadding: EdgeInsets.zero,
            dense: true,
            title: Text(findingTitle(f.title, l.localeName, ruleId: f.ruleId)),
            subtitle: Wrap(
              spacing: 8,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                () {
                  final (label, level) = securitySeverityLabel(
                    l,
                    f.severity.wire,
                  );
                  return Tag(label: label, level: level);
                }(),
                Text(relativeTimeOf(l, f.lastSeenAt), style: _muted(context)),
              ],
            ),
            trailing: const Icon(Icons.chevron_right, size: 18),
            onTap: () => openSecurityFinding(
              context,
              widget.session,
              widget.sections,
              f.id,
              list: c,
            ),
          ),
        if (c.items.isNotEmpty)
          TextButton(
            key: const Key('host-security-findings'),
            onPressed: () => Navigator.of(context).push(
              MaterialPageRoute<void>(
                builder: (_) => HostFindingsScreen(
                  session: widget.session,
                  sections: widget.sections,
                  hostId: widget.sensor.hostId,
                  hostName: widget.hostName,
                ),
              ),
            ),
            child: Text(l.hostAllFindings(c.total)),
          ),
      ],
    );
  }

  Widget _runs(BuildContext context, L l) => DetailSection(
    key: const Key('host-programs'),
    title: l.originHostTitle,
    children: [
      FailureBanner(
        failure: _programs.failure,
        baseUrl: widget.session.baseUrl ?? '',
      ),
      if (_programs.loadingFirst)
        const LinearProgressIndicator()
      else if (_programs.loaded && _programs.items.isEmpty)
        Text(l.originHostNone),
      for (final p in _programs.items) OriginProgramCard(program: p),
      Text(l.originScope, style: _muted(context)),
    ],
  );

  Widget _noSensor(BuildContext context, L l) => DetailSection(
    key: const Key('host-no-sensor'),
    title: l.sensorTitle,
    children: [
      Text(l.hostNoSensor),
      const SizedBox(height: 6),
      Text(l.hostNoSensorHint, style: _muted(context)),
      TextButton(
        onPressed: () => openInBrowser(sensorDocsUri(l.localeName)),
        child: Text(l.sensorDocs),
      ),
    ],
  );

  TextStyle? _muted(BuildContext context) => Theme.of(context)
      .textTheme
      .bodySmall
      ?.copyWith(color: Theme.of(context).colorScheme.onSurfaceVariant);

  List<Widget> _sensor(BuildContext context, L l, SecuritySensorDetail s) {
    final off = [
      if (!s.files) l.sensorWatchFiles,
      if (!s.processes) l.sensorWatchProcesses,
      if (!s.connections) l.sensorWatchConnections,
    ];
    return [
      DetailSection(
        title: l.sensorTitle,
        children: [
          SensorStatus.ofDetail(s),
          if (off.isNotEmpty) Text(l.sensorNotWatched(off.join(', '))),
          const SizedBox(height: 8),
          KeyValue(
            name: l.sensorLastContact,
            value: relativeTimeOf(l, s.lastContactAt),
          ),
          KeyValue(
            name: l.sensorVersion,
            value: s.version.isEmpty ? '–' : s.version,
          ),
          if (can(widget.session.me?.role, 'security.write'))
            SensorActions(
              hostId: s.hostId,
              onBaseline: widget.sensor.busy
                  ? null
                  : widget.sensor.resetBaseline,
              onRemove: widget.sensor.busy ? null : widget.sensor.forget,
            ),
        ],
      ),
      DetailSection(
        title: l.sensorFiles,
        children: [
          if (s.categories.isEmpty)
            Text(l.sensorNoFiles, style: _muted(context)),
          for (final c in s.categories)
            KeyValue(
              name: sensorCategoryLabel(l, c.category),
              value: [
                l.sensorFileCount(c.files),
                l.sensorBaselineAt(securityMoment(c.baselineAt)),
              ].join(' · '),
            ),
        ],
      ),
    ];
  }

  /// Which checks of the host's setup ran: one that did not finds nothing
  /// either. An older server sends none.
  Widget _checks(
    BuildContext context,
    L l,
    List<SecuritySensorDetailChecksItem> checks,
  ) {
    final muted = _muted(context);
    return DetailSection(
      key: const Key('host-checks'),
      title: l.sensorChecks,
      children: [
        Text(
          checks.isEmpty ? l.sensorChecksNone : l.sensorChecksHint,
          style: muted,
        ),
        for (final c in checks)
          Padding(
            key: Key('host-check-${c.check}'),
            padding: const EdgeInsets.only(top: 10),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  sensorCheckLabel(l, c.check),
                  style: Theme.of(context).textTheme.bodyMedium,
                ),
                const SizedBox(height: 2),
                Wrap(
                  spacing: 8,
                  runSpacing: 2,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    if (c.openFindings > 0)
                      Tag(
                        label: l.sensorCheckFindings(c.openFindings),
                        level: SeverityLevel.critical,
                      ),
                    if (c.error.isNotEmpty)
                      Tag(
                        label: l.sensorCheckNotRun,
                        level: SeverityLevel.warning,
                      )
                    else if (c.openFindings == 0)
                      Tag(label: l.sensorCheckFine, level: SeverityLevel.good),
                    if (c.completedAt case final at?)
                      Text(relativeTimeOf(l, at), style: muted),
                  ],
                ),
                for (final n in [if (c.error.isNotEmpty) c.error, ...c.notes])
                  Text(n, style: muted),
              ],
            ),
          ),
      ],
    );
  }

  /// How hard the host is to break: one number, and what is missing. The words
  /// come from the server, so that a new setting needs no new app.
  List<Widget> _hardening(
    BuildContext context,
    L l,
    List<SecuritySensorDetailChecksItem> checks,
  ) {
    final controls = [
      for (final c in checks)
        if (c.check == 'hardening') ...?c.controls,
    ];
    if (controls.isEmpty) return const [];
    final missing = [
      for (final c in controls)
        if (!c.ok) c,
    ];
    final right = [
      for (final c in controls)
        if (c.ok) c,
    ];
    final muted = _muted(context);
    final turkish = l.localeName.startsWith('tr');
    Widget group(String key, String title, List<SecurityHardeningControl> of) =>
        ExpansionTile(
          key: Key(key),
          tilePadding: EdgeInsets.zero,
          childrenPadding: const EdgeInsets.only(bottom: 8),
          expandedCrossAxisAlignment: CrossAxisAlignment.start,
          title: Text(title),
          children: [
            for (final c in of)
              Padding(
                padding: const EdgeInsets.only(bottom: 10),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(turkish ? c.title.tr : c.title.en),
                    if (c.value.isNotEmpty) Text(c.value, style: muted),
                    if (!c.ok && c.fix.isNotEmpty)
                      SelectableText(
                        c.fix,
                        style: mono(Theme.of(context).textTheme.bodySmall),
                      ),
                  ],
                ),
              ),
          ],
        );
    return [
      DetailSection(
        key: const Key('host-hardening'),
        title: l.hardeningTitle,
        children: [
          Text(l.hardeningHint, style: muted),
          const SizedBox(height: 6),
          Text(
            '${(100 * right.length / controls.length).round()}% · '
            '${l.hardeningScore(right.length, controls.length)}',
          ),
          if (missing.isNotEmpty)
            group(
              'hardening-missing',
              l.hardeningMissing(missing.length),
              missing,
            ),
          if (right.isNotEmpty)
            group('hardening-right', l.hardeningRight(right.length), right),
        ],
      ),
    ];
  }

  Widget _changed(BuildContext context, L l, SecuritySensorDetail s) {
    final muted = _muted(context);
    return DetailSection(
      title: l.sensorChanged,
      children: [
        Text(
          s.changedFiles.isEmpty ? l.sensorNoChanged : l.sensorChangedHint,
          style: muted,
        ),
        for (final f in s.changedFiles)
          Padding(
            padding: const EdgeInsets.only(top: 10),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(f.path, style: Theme.of(context).textTheme.bodyMedium),
                Text(
                  [
                    relativeTimeOf(l, f.changedAt),
                    sensorCategoryLabel(l, f.category),
                    if (f.owner.isNotEmpty || f.mode.isNotEmpty)
                      '${f.owner} ${f.mode}'.trim(),
                    f.package.isEmpty
                        ? l.sensorNoPackage
                        : '${f.package} · '
                              '${f.pristine ? l.sensorPristine : l.sensorNotPristine}',
                  ].join(' · '),
                  style: muted,
                ),
              ],
            ),
          ),
      ],
    );
  }

  Widget _eventList(BuildContext context, L l) {
    final muted = _muted(context);
    final page = _events.value;
    return DetailSection(
      title: l.sensorEvents,
      children: [
        Text(l.sensorEventsHint, style: muted),
        const SizedBox(height: 8),
        SearchField(
          fieldKey: const Key('event-search'),
          controller: _search,
          hint: l.sensorEventSearch,
          onSubmitted: (v) {
            _events.query = v;
            _events.refresh();
          },
        ),
        const SizedBox(height: 6),
        Wrap(
          spacing: 8,
          children: [
            for (final k in ['', ...sensorEventKinds])
              ChoiceChip(
                key: Key('event-kind-${k.isEmpty ? 'all' : k}'),
                label: Text(
                  k.isEmpty ? l.securityAll : sensorEventKindLabel(l, k),
                ),
                selected: _events.kind == k,
                onSelected: (_) {
                  _events.kind = k;
                  _events.refresh();
                },
              ),
          ],
        ),
        FailureBanner(
          failure: _events.failure,
          baseUrl: widget.session.baseUrl ?? '',
        ),
        if (_events.loadingFirst)
          const Center(child: CircularProgressIndicator())
        else if (_events.notOffered)
          const NotOfferedNote()
        else if (page != null) ...[
          if (page.events.isEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 12),
              child: Text(l.sensorNoEvents),
            ),
          for (final e in page.events) _EventRow(event: e),
          if (page.hasMore && _events.limit < sensorEventLimits.last)
            TextButton(
              key: const Key('event-more'),
              onPressed: () {
                _events.limit = sensorEventLimits.last;
                _events.refresh();
              },
              child: Text(l.sensorShowMore(sensorEventLimits.last)),
            )
          else if (page.hasMore)
            Text(l.sensorMoreExist(sensorEventLimits.last), style: muted),
        ],
      ],
    );
  }
}

class _EventRow extends StatelessWidget {
  const _EventRow({required this.event});

  final SecurityEvent event;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final e = event;
    final connection = e.kind == 'connection';
    final main = connection
        ? [
            if (e.program.isNotEmpty) e.program,
            if (e.remoteIp.isNotEmpty)
              remoteAddress(e.remoteIp, e.remotePort, e.protocol),
          ].join(' → ')
        : e.commandLine.isEmpty
        ? e.program
        : e.commandLine;
    return Padding(
      key: Key('event-${e.id}'),
      padding: const EdgeInsets.only(top: 12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(main, style: theme.textTheme.bodyMedium),
          if (!connection && e.commandLine.isNotEmpty && e.program.isNotEmpty)
            Text(e.program, style: muted),
          const SizedBox(height: 2),
          Wrap(
            spacing: 8,
            runSpacing: 2,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Tag(
                label: sensorEventKindLabel(l, e.kind),
                level: connection ? SeverityLevel.info : SeverityLevel.unknown,
              ),
              for (final x in [
                securityMoment(e.at),
                if (e.user.isNotEmpty) e.user,
                if (e.loginUser.isNotEmpty && e.loginUser != e.user)
                  l.sensorLoginUser(e.loginUser),
                if (e.parent.isNotEmpty) l.sensorStartedBy(e.parent),
                if (e.container) l.sensorInContainer,
                if (e.count > 1) l.sensorTimes(e.count),
              ])
                Text(x, style: muted),
            ],
          ),
        ],
      ),
    );
  }
}
