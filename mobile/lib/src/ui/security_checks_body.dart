// The Checks tab: what the organization defined about its own data, with the
// last result. Writing a check and trying its query stay on the web, which the
// server asks a browser session for. What a check found comes from somebody's
// database and is only shown as text.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../roles.dart';
import '../security_checks.dart';
import 'detail_scaffold.dart';
import 'security_labels.dart';
import 'security_section.dart';
import 'severity.dart';

(String, SeverityLevel) checkStatusLabel(L l, String status) =>
    switch (status) {
      'ok' => (l.securityCheckOk, SeverityLevel.good),
      'violated' => (l.securityCheckViolated, SeverityLevel.critical),
      'error' => (l.securityCheckError, SeverityLevel.warning),
      'silent' => (l.securityCheckSilent, SeverityLevel.warning),
      'waiting' => (l.securityCheckWaiting, SeverityLevel.unknown),
      _ => (status, SeverityLevel.unknown),
    };

/// "3 rows", the number that was compared, or the code of what went wrong.
String _outcome(L l, String error, num? value, int rows, bool truncated) =>
    switch ((error, value)) {
      (final e, _) when e.isNotEmpty => e,
      (_, final num v) => '$v',
      _ =>
        truncated ? l.securityCheckMoreRows(rows) : l.securityCheckRows(rows),
    };

class SecurityChecksBody extends SecurityTabBody {
  const SecurityChecksBody({
    super.key,
    required super.session,
    required super.sections,
    required super.active,
  });

  @override
  State<SecurityChecksBody> createState() => _SecurityChecksBodyState();
}

class _SecurityChecksBodyState extends SecurityTabState<SecurityChecksBody> {
  SecurityChecksController get _c => widget.sections.securityChecks;

  @override
  void loadIfNeeded() {
    if (!_c.loaded && !_c.loadingFirst) _c.refresh();
  }

  Future<void> _switchOff(SecurityCheck c) async {
    final l = L.of(context);
    final sure = await confirmSecurity(
      context,
      title: l.securityCheckOffTitle,
      body: '${c.definition.name}\n\n${l.securityCheckOffBody}',
      action: l.securityCheckOffConfirm,
    );
    if (sure) await _c.switchOff(c.id);
  }

  void _open(SecurityCheck c) => Navigator.of(context).push(
    MaterialPageRoute<void>(
      builder: (_) => SecurityCheckScreen(
        controller: SecurityCheckController(widget.sections.client, c.id),
        name: c.definition.name,
        baseUrl: widget.session.baseUrl ?? '',
      ),
    ),
  );

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final muted = Theme.of(context).textTheme.bodySmall?.copyWith(
      color: Theme.of(context).colorScheme.onSurfaceVariant,
    );
    return ListenableBuilder(
      listenable: _c,
      builder: (context, _) => DetailBody<SecurityCheckPage>(
        controller: _c,
        baseUrl: widget.session.baseUrl ?? '',
        builder: (context, v) => [
          Text(l.securityChecksHint, style: muted),
          const SizedBox(height: 12),
          if (v.checks.isEmpty) Text(l.securityChecksEmpty),
          for (final c in v.checks) _card(context, l, c),
        ],
      ),
    );
  }

  Widget _card(BuildContext context, L l, SecurityCheck c) {
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final (status, level) = checkStatusLabel(l, c.state.status);
    final severity = c.definition.severity ?? '';
    final database =
        c.definition.query?.database ?? c.definition.watch?.database ?? '';
    final host = c.hostName.isEmpty ? c.definition.hostId : c.hostName;
    final mayWrite = can(widget.session.me?.role, 'security.write');
    return Card(
      key: Key('security-check-${c.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: () => _open(c),
        child: Padding(
          padding: const EdgeInsets.all(14),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(c.definition.name, style: theme.textTheme.titleSmall),
              const SizedBox(height: 2),
              Text('$host · $database', style: muted),
              const SizedBox(height: 6),
              Wrap(
                spacing: 6,
                runSpacing: 4,
                children: [
                  if (c.enabled)
                    Tag(label: status, level: level)
                  else
                    Tag(label: l.securityRuleOff),
                  if (severity.isNotEmpty)
                    Tag(
                      label: securitySeverityLabel(l, severity).$1,
                      level: securitySeverityLabel(l, severity).$2,
                    ),
                  if (c.type == 'database_watch')
                    Tag(label: l.securityCheckWatch),
                  if (c.origin == 'host') Tag(label: l.securityCheckOnHost),
                  if (c.openFindings > 0)
                    Tag(label: l.securityRuleOpen(c.openFindings)),
                ],
              ),
              if (c.enabled && c.state.error.isNotEmpty)
                Padding(
                  padding: const EdgeInsets.only(top: 6),
                  child: _CheckError(state: c.state),
                ),
              if (c.state.lastRunAt != null)
                Padding(
                  padding: const EdgeInsets.only(top: 6),
                  child: Text(
                    l.securityCheckLastRun(securityMoment(c.state.lastRunAt!)),
                    style: muted,
                  ),
                ),
              if (c.enabled && mayWrite)
                Align(
                  alignment: AlignmentDirectional.centerEnd,
                  child: TextButton(
                    key: Key('security-check-off-${c.id}'),
                    onPressed: _c.changing == null ? () => _switchOff(c) : null,
                    child: Text(l.securityCheckOffConfirm),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

/// Why a run failed: in words when the server knows the code, and the code.
class _CheckError extends StatelessWidget {
  const _CheckError({required this.state});

  final SecurityCheckState state;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final text = localCheckText(state.errorText, L.of(context).localeName);
    return Text(
      [?text, state.error].join(' '),
      style: theme.textTheme.bodySmall?.copyWith(
        color: theme.colorScheme.error,
      ),
    );
  }
}

/// One check: what the last run said, and the runs before it.
class SecurityCheckScreen extends StatefulWidget {
  const SecurityCheckScreen({
    super.key,
    required this.controller,
    required this.name,
    required this.baseUrl,
  });

  final SecurityCheckController controller;
  final String name;
  final String baseUrl;

  @override
  State<SecurityCheckScreen> createState() => _SecurityCheckScreenState();
}

class _SecurityCheckScreenState extends State<SecurityCheckScreen> {
  @override
  void initState() {
    super.initState();
    widget.controller.refresh();
  }

  @override
  void dispose() {
    widget.controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: Text(widget.name, overflow: TextOverflow.ellipsis)),
    body: ListenableBuilder(
      listenable: widget.controller,
      builder: (context, _) => DetailBody<SecurityCheckDetail>(
        controller: widget.controller,
        baseUrl: widget.baseUrl,
        builder: _content,
      ),
    ),
  );

  List<Widget> _content(BuildContext context, SecurityCheckDetail c) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final state = c.state;
    final (status, level) = checkStatusLabel(l, state.status);
    final d = c.definition;
    final ran = state.status != 'waiting' && state.error.isEmpty;
    return [
      if ((d.description ?? '').isNotEmpty) Text(d.description!),
      const SizedBox(height: 8),
      Wrap(
        spacing: 8,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          Tag(label: status, level: level),
          if (ran && c.type == 'query')
            Text(_outcome(l, '', state.value, state.rowCount, state.truncated)),
        ],
      ),
      if (state.error.isNotEmpty) _CheckError(state: state),
      for (final p in state.problems)
        Padding(
          padding: const EdgeInsets.only(top: 6),
          child: Text(
            [
              if ((p.subject ?? '').isNotEmpty) '${p.subject}:',
              localCheckText(p.text, l.localeName) ?? p.code,
            ].join(' '),
          ),
        ),
      for (final (i, row) in checkRows(c).indexed)
        Card(
          key: Key('check-row-$i'),
          margin: const EdgeInsets.symmetric(vertical: 4),
          child: Padding(
            padding: const EdgeInsets.all(12),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                for (final (name, value) in row)
                  KeyValue(name: name, value: value),
              ],
            ),
          ),
        ),
      if (state.lastLineAt != null)
        Padding(
          padding: const EdgeInsets.only(top: 8),
          child: Text(
            l.securityCheckLastLine(securityMoment(state.lastLineAt!)),
            style: theme.textTheme.bodySmall,
          ),
        ),
      if ((d.remediation ?? '').isNotEmpty)
        DetailSection(
          title: l.securityRemediation,
          children: [Text(d.remediation!)],
        ),
      DetailSection(
        title: l.securityCheckHistory,
        children: [
          if (c.runs.isEmpty) Text(l.securityCheckNoHistory),
          for (final r in c.runs)
            Padding(
              padding: const EdgeInsets.only(bottom: 8),
              child: Wrap(
                spacing: 8,
                runSpacing: 2,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  Tag(
                    label: checkStatusLabel(l, r.status).$1,
                    level: checkStatusLabel(l, r.status).$2,
                  ),
                  Text(_outcome(l, r.error, r.value, r.rowCount, false)),
                  Text(
                    l.securityCheckRuns(
                      r.runs,
                      securityMoment(r.firstAt),
                      securityMoment(r.lastAt),
                    ),
                    style: theme.textTheme.bodySmall,
                  ),
                ],
              ),
            ),
        ],
      ),
    ];
  }
}
