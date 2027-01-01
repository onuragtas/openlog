// The Checks tab: what the organization defined about its own data, with the
// last result. A check is written in check_form_screen.dart. What a check found
// comes from somebody's database and is only shown as text.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../roles.dart';
import '../security_checks.dart';
import 'check_form_screen.dart';
import 'detail_scaffold.dart';
import 'firewalls_screen.dart' show openGuide;
import 'form_parts.dart' show Changes;
import 'failure_text.dart';
import 'security_labels.dart';
import 'security_section.dart';
import 'severity.dart';
import 'step_up_sheet.dart';
import 'theme.dart';

(String, SeverityLevel) checkStatusLabel(L l, String status) =>
    switch (status) {
      'ok' => (l.securityCheckOk, SeverityLevel.good),
      'violated' => (l.securityCheckViolated, SeverityLevel.critical),
      'error' => (l.securityCheckError, SeverityLevel.warning),
      'silent' => (l.securityCheckSilent, SeverityLevel.warning),
      'no_log' => (l.securityCheckNoLog, SeverityLevel.warning),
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

  /// The step-up is what the server asks of a phone for the rest.
  bool get _may => (_c.value?.canManage ?? false) && canStepUp(widget.session);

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
    if (sure) await _c.setEnabled(c.id, enabled: false);
  }

  Future<void> _delete(SecurityCheck c) async {
    final l = L.of(context);
    final sure = await confirmSecurity(
      context,
      title: l.checksDeleteTitle,
      body: '${c.definition.name}\n\n${l.checksDeleteBody}',
      action: l.reviewNotesDelete,
    );
    if (sure) await _c.delete(c.id);
  }

  Future<void> _edit({required bool watch, SecurityCheck? check}) async {
    final saved = await editSecurityCheck(
      context,
      widget.session,
      widget.sections.client,
      watch: watch,
      check: check,
    );
    if (saved && mounted) await _c.refresh();
  }

  void _open(SecurityCheck c) => Navigator.of(context).push(
    MaterialPageRoute<void>(
      builder: (_) => SecurityCheckScreen(
        controller: SecurityCheckController(widget.sections.client, c.id),
        name: c.definition.name,
        baseUrl: widget.session.baseUrl ?? '',
        mayRestore: canStepUp(widget.session),
        onChanged: _c.refresh,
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
          Text(l.checksIntro, style: muted),
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton(
              onPressed: () => openGuide(context, 'guide/custom-checks'),
              child: Text(l.checksGuide),
            ),
          ),
          StepUpNote(session: widget.session),
          if (_may)
            Wrap(
              spacing: 8,
              children: [
                OutlinedButton(
                  key: const Key('check-new-query'),
                  onPressed: () => _edit(watch: false),
                  child: Text(l.checksNewQuery),
                ),
                OutlinedButton(
                  key: const Key('check-new-watch'),
                  onPressed: () => _edit(watch: true),
                  child: Text(l.checksNewWatch),
                ),
              ],
            ),
          const SizedBox(height: 8),
          if (v.checks.isEmpty) ...[
            Text(l.securityChecksEmpty),
            const SizedBox(height: 4),
            Text(l.checksEmptyHint, style: muted),
          ],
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
              Wrap(
                alignment: WrapAlignment.end,
                children: [
                  if (_may && c.origin == 'console')
                    TextButton(
                      key: Key('security-check-edit-${c.id}'),
                      onPressed: _c.changing == null
                          ? () => _edit(
                              watch: c.type == 'database_watch',
                              check: c,
                            )
                          : null,
                      child: Text(l.reviewNotesEdit),
                    ),
                  if (_may)
                    TextButton(
                      key: Key('security-check-delete-${c.id}'),
                      onPressed: _c.changing == null ? () => _delete(c) : null,
                      child: Text(l.reviewNotesDelete),
                    ),
                  if (c.enabled && mayWrite)
                    TextButton(
                      key: Key('security-check-off-${c.id}'),
                      onPressed: _c.changing == null
                          ? () => _switchOff(c)
                          : null,
                      child: Text(l.securityCheckOffConfirm),
                    ),
                  if (!c.enabled && _may)
                    TextButton(
                      key: Key('security-check-on-${c.id}'),
                      onPressed: _c.changing == null
                          ? () => _c.setEnabled(c.id, enabled: true)
                          : null,
                      child: Text(l.checksSwitchOn),
                    ),
                ],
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
    this.mayRestore = false,
    this.onChanged,
  });

  final SecurityCheckController controller;
  final String name;
  final String baseUrl;

  /// An old version can be made the newest one.
  final bool mayRestore;
  final VoidCallback? onChanged;

  @override
  State<SecurityCheckScreen> createState() => _SecurityCheckScreenState();
}

class _SecurityCheckScreenState extends State<SecurityCheckScreen>
    with Changes<SecurityCheckScreen> {
  Future<void> _restore(int version) async {
    final l = L.of(context);
    if (!await confirmSecurity(
      context,
      title: l.checksVersion('$version'),
      body: l.checksConfirmRestore,
      action: l.checksRestore,
    )) {
      return;
    }
    final r = await run(() => widget.controller.restore(version));
    if (r == null) return;
    widget.onChanged?.call();
    await widget.controller.refresh();
  }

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
    final d = c.definition;
    return [
      if ((d.description ?? '').isNotEmpty) Text(d.description!),
      const SizedBox(height: 8),
      CheckResultView(
        state: state,
        columns: d.query?.columns ?? const [],
        counts: c.type == 'query',
      ),
      if (state.lastLineAt != null)
        Padding(
          padding: const EdgeInsets.only(top: 8),
          child: Text(
            l.securityCheckLastLine(securityMoment(state.lastLineAt!)),
            style: theme.textTheme.bodySmall,
          ),
        ),
      _Definition(d),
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
      DetailSection(
        title: l.checksVersions,
        children: [
          FailureBanner(failure: failure, baseUrl: widget.baseUrl),
          for (final v in c.versions)
            ExpansionTile(
              key: Key('check-version-${v.version}'),
              tilePadding: EdgeInsets.zero,
              title: Text(l.checksVersion('${v.version}')),
              subtitle: Text(
                [
                  securityMoment(v.createdAt),
                  if (v.createdByEmail.isNotEmpty) v.createdByEmail,
                  if (v.restoredFrom case final from?)
                    l.checksRestoredFrom('$from'),
                ].join(' · '),
              ),
              expandedCrossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _Definition(v.definition),
                if (widget.mayRestore &&
                    c.origin == 'console' &&
                    v.version != c.version)
                  TextButton(
                    key: Key('check-restore-${v.version}'),
                    onPressed: busy ? null : () => _restore(v.version),
                    child: Text(l.checksRestore),
                  ),
              ],
            ),
        ],
      ),
    ];
  }
}

/// What a run said: how many rows, which of them, or why it did not run.
class CheckResultView extends StatelessWidget {
  const CheckResultView({
    super.key,
    required this.state,
    required this.columns,
    this.counts = true,
  });

  final SecurityCheckState state;
  final List<SecurityCheckColumn> columns;

  /// A watch has no rows to count.
  final bool counts;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final (status, level) = checkStatusLabel(l, state.status);
    final ran = state.status != 'waiting' && state.error.isEmpty;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Wrap(
          spacing: 8,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            Tag(label: status, level: level),
            if (ran && counts)
              Text(
                _outcome(l, '', state.value, state.rowCount, state.truncated),
              ),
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
        for (final (i, row) in resultRows(state, columns).indexed)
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
      ],
    );
  }
}

/// The text of a definition, to read one version next to another.
class _Definition extends StatelessWidget {
  const _Definition(this.d);

  final SecurityCheckDefinition d;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final w = d.watch;
    final q = d.query;
    final facts = [
      if (w != null) ...[
        (l.checksWatchTables, (w.tables ?? const []).join('\n')),
        (l.checksWatchWriters, (w.writers ?? const []).join('\n')),
        (l.checksWatchClients, (w.clients ?? const []).join('\n')),
        (l.checksWatchDecoyRoles, (w.decoyRoles ?? const []).join('\n')),
        (l.checksWatchDecoyTables, decoyTablesText(w.decoyTables)),
      ],
      if (q != null) ...[
        (l.checksFormSql, q.sql.isEmpty ? l.checksSqlOnHost : q.sql),
        (
          l.checksFormColumns,
          [
            for (final c in q.columns)
              (c.mask ?? '').isEmpty ? c.name : '${c.name} (${c.mask})',
          ].join(', '),
        ),
      ],
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (final (label, value) in facts)
          if (value.isNotEmpty) ...[
            const SizedBox(height: 8),
            Text(label, style: Theme.of(context).textTheme.labelMedium),
            SelectableText(
              value,
              style: mono(Theme.of(context).textTheme.bodySmall),
            ),
          ],
      ],
    );
  }
}
