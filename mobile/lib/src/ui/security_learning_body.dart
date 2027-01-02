// The Learning tab, and what it puts on other screens: the note above the
// findings, a host's part, and the form behind "this is expected". Users,
// addresses, commands and programs come from the hosts, so they are only shown
// as text. A list of logins is imported in expected_import_screen.dart.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../roles.dart';
import '../rule_text.dart';
import '../security.dart';
import '../security_learning.dart';
import '../security_sensor.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'expected_import_screen.dart';
import 'failure_text.dart';
import 'list_scaffold.dart';
import 'security_labels.dart';
import 'security_section.dart';
import 'severity.dart';
import 'known_ports_screen.dart';
import 'system_log_hint.dart';
import 'theme.dart';

/// More hosts than this are a wall; the web shows the rest.
const _hostsShown = 50;

String _ruleTitle(L l, String id, String title) =>
    ruleText(id, 'title', l.localeName) ?? title;

(String, SeverityLevel, String) _stateLabel(L l, SecurityLearningRulesItem r) =>
    switch (learningState(r)) {
      LearningState.strict => (
        l.learningStateStrict,
        SeverityLevel.good,
        l.learningStrictHint,
      ),
      LearningState.silent => (
        l.learningStateSilent,
        SeverityLevel.unknown,
        l.learningSilentHint,
      ),
      LearningState.learning => (
        l.learningStateLearning,
        SeverityLevel.warning,
        [
          l.learningOnHosts(r.hostsLearning),
          if (r.lastUntil != null)
            l.learningUntil(securityMoment(r.lastUntil!)),
        ].join(' · '),
      ),
      LearningState.learned => (
        l.learningStateLearned,
        SeverityLevel.good,
        l.learningLearnedHint,
      ),
      LearningState.waiting => (
        l.learningStateWaiting,
        SeverityLevel.unknown,
        l.learningWaitingHint,
      ),
    };

/// What a rule does now, as a tag and a sentence.
class RuleLearning extends StatelessWidget {
  const RuleLearning({super.key, required this.rule});

  final SecurityLearningRulesItem rule;

  @override
  Widget build(BuildContext context) {
    final (label, level, text) = _stateLabel(L.of(context), rule);
    return Wrap(
      key: Key('rule-learning-${rule.ruleId}'),
      spacing: 6,
      runSpacing: 4,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        Tag(label: label, level: level),
        Text(text, style: Theme.of(context).textTheme.bodySmall),
      ],
    );
  }
}

Future<bool> confirmEndLearning(BuildContext context) {
  final l = L.of(context);
  return confirmSecurity(
    context,
    title: l.learningEndTitle,
    body: l.learningEndBody,
    action: l.learningEndConfirm,
  );
}

/// Above the findings: an empty list in the first week is not a quiet week.
class LearningNotice extends StatefulWidget {
  const LearningNotice({
    super.key,
    required this.controller,
    required this.nothingFound,
  });

  final SecurityLearningController controller;
  final bool nothingFound;

  @override
  State<LearningNotice> createState() => _LearningNoticeState();
}

class _LearningNoticeState extends State<LearningNotice> {
  @override
  void initState() {
    super.initState();
    final c = widget.controller;
    if (c.loaded || c.loadingFirst) return;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) c.refresh();
    });
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: widget.controller,
    builder: (context, _) {
      final v = widget.controller.value;
      if (v == null) return const SizedBox.shrink();
      final l = L.of(context);
      final rules = stillLearning(v);
      final until = learningDone([for (final r in rules) r.lastUntil]);
      final silent = v.hostsWithoutLog.length;
      // Many hosts send no log on purpose. That matters while there is nothing
      // else to see, and not on every day after.
      if (rules.isEmpty && (silent == 0 || !widget.nothingFound)) {
        return const SizedBox.shrink();
      }
      return Card(
        key: const Key('learning-notice'),
        margin: const EdgeInsets.only(bottom: 8),
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const Icon(Icons.school_outlined, size: 18),
              const SizedBox(width: 10),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    if (until != null)
                      Text(
                        '${l.learningNotice(rules.length, securityMoment(until), [for (final r in rules) _ruleTitle(l, r.ruleId, r.title)].join(', '))} '
                        '${l.learningImmediate(v.immediate.length)}.',
                      ),
                    if (silent > 0) Text(l.learningWithoutLog(silent)),
                  ],
                ),
              ),
            ],
          ),
        ),
      );
    },
  );
}

class SecurityLearningBody extends SecurityTabBody {
  const SecurityLearningBody({
    super.key,
    required super.session,
    required super.sections,
    required super.active,
  });

  @override
  State<SecurityLearningBody> createState() => _SecurityLearningBodyState();
}

class _SecurityLearningBodyState
    extends SecurityTabState<SecurityLearningBody> {
  SecurityLearningController get _c => widget.sections.securityLearning;
  bool get _mayWrite => can(widget.session.me?.role, 'security.write');

  @override
  void loadIfNeeded() {
    if (!_c.loaded && !_c.loadingFirst) _c.refresh();
  }

  Future<void> _end({String ruleId = '', String host = ''}) async {
    if (await confirmEndLearning(context)) {
      await _c.end(ruleId: ruleId, host: host);
    }
  }

  Future<void> _push(Widget screen) => Navigator.of(
    context,
  ).push(MaterialPageRoute<void>(builder: (_) => screen));

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailBody<SecurityLearning>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      builder: _content,
    ),
  );

  List<Widget> _content(BuildContext context, SecurityLearning v) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final idle = _mayWrite && !_c.busy;
    final learning = {for (final r in stillLearning(v)) r.ruleId};
    final hosts = [
      for (final h in v.hosts)
        if (h.rules.any((r) => r.learning && learning.contains(r.ruleId))) h,
    ];
    return [
      Text(l.learningIntro, style: muted),
      const SizedBox(height: 8),
      for (final r in v.rules) _rule(l, theme, r, idle),
      if (learning.length > 1 && _mayWrite)
        OutlinedButton(
          key: const Key('learning-end-all'),
          onPressed: idle ? _end : null,
          child: Text(l.learningEndAll),
        ),
      const SizedBox(height: 8),
      ListTile(
        key: const Key('learning-learned'),
        contentPadding: EdgeInsets.zero,
        leading: const Icon(Icons.list_alt),
        title: Text(l.learningLearned),
        subtitle: Text(l.learningLearnedIntro),
        trailing: const Icon(Icons.chevron_right),
        onTap: () => _push(
          LearnedScreen(
            session: widget.session,
            client: widget.sections.client,
            learning: v,
          ),
        ),
      ),
      ListTile(
        key: const Key('learning-expected'),
        contentPadding: EdgeInsets.zero,
        leading: const Icon(Icons.verified_user_outlined),
        title: Text(l.expectedTitle),
        subtitle: Text(l.expectedIntro),
        trailing: const Icon(Icons.chevron_right),
        onTap: () => _push(
          ExpectedScreen(
            session: widget.session,
            client: widget.sections.client,
            learning: v,
          ),
        ),
      ),
      ListTile(
        key: const Key('learning-ports'),
        contentPadding: EdgeInsets.zero,
        leading: const Icon(Icons.settings_ethernet),
        title: Text(l.portsTitle),
        subtitle: Text(l.portsHint),
        trailing: const Icon(Icons.chevron_right),
        onTap: () => _push(
          KnownPortsScreen(
            session: widget.session,
            client: widget.sections.client,
            learning: v,
          ),
        ),
      ),
      if (v.hostsWithoutLog.isNotEmpty) ...[
        Padding(
          key: const Key('learning-without-log'),
          padding: const EdgeInsets.symmetric(vertical: 8),
          child: Text(
            '${l.learningWithoutLog(v.hostsWithoutLog.length)}\n'
            '${[for (final h in v.hostsWithoutLog.take(_hostsShown)) _hostName(h.hostId, h.hostName)].join(', ')}',
            style: theme.textTheme.bodySmall,
          ),
        ),
        ExpansionTile(
          key: const Key('learning-system-log'),
          tilePadding: EdgeInsets.zero,
          title: Text(l.systemLogTitle),
          children: const [SystemLogHint()],
        ),
      ],
      if (hosts.isNotEmpty)
        DetailSection(
          title: l.learningHosts(hosts.length),
          children: [
            for (final h in hosts.take(_hostsShown))
              ListTile(
                key: Key('learning-host-${h.hostId}'),
                contentPadding: EdgeInsets.zero,
                dense: true,
                title: Text(_hostName(h.hostId, h.hostName)),
                subtitle: Text(
                  l.learningUntil(
                    securityMoment(
                      learningDone([
                        for (final r in h.rules)
                          if (r.learning) r.until,
                      ])!,
                    ),
                  ),
                ),
                trailing: !_mayWrite
                    ? null
                    : TextButton(
                        key: Key('learning-end-host-${h.hostId}'),
                        onPressed: idle ? () => _end(host: h.hostId) : null,
                        child: Text(l.learningEndHost),
                      ),
              ),
          ],
        ),
      DetailSection(
        title: l.learningImmediate(v.immediate.length),
        children: [
          for (final r in v.immediate)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 3),
              child: Row(
                children: [
                  Tag(
                    label: securitySeverityLabel(l, r.severity).$1,
                    level: securitySeverityLabel(l, r.severity).$2,
                  ),
                  const SizedBox(width: 8),
                  Expanded(child: Text(_ruleTitle(l, r.ruleId, r.title))),
                ],
              ),
            ),
        ],
      ),
    ];
  }

  Widget _rule(L l, ThemeData theme, SecurityLearningRulesItem r, bool idle) {
    final (severity, level) = securitySeverityLabel(l, r.severity);
    return Card(
      key: Key('learning-rule-${r.ruleId}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              _ruleTitle(l, r.ruleId, r.title),
              style: theme.textTheme.titleSmall,
            ),
            const SizedBox(height: 6),
            Align(
              alignment: Alignment.centerLeft,
              child: Tag(label: severity, level: level),
            ),
            const SizedBox(height: 6),
            RuleLearning(rule: r),
            if (r.expectedKind.isNotEmpty)
              SwitchListTile(
                key: Key('learning-strict-${r.ruleId}'),
                contentPadding: EdgeInsets.zero,
                dense: true,
                title: Text(l.learningStrict),
                subtitle: Text(l.learningStrictHint),
                value: r.strict,
                onChanged: idle
                    ? (on) => _c.setStrict(r.ruleId, on, on ? r.severity : '')
                    : null,
              ),
            if (r.strict && _mayWrite)
              DropdownButtonFormField<String>(
                key: Key('learning-severity-${r.ruleId}'),
                initialValue: r.severity,
                isDense: true,
                decoration: InputDecoration(
                  labelText: l.securitySortSeverity,
                  border: const OutlineInputBorder(),
                ),
                items: [
                  for (final s in securitySeverities)
                    DropdownMenuItem(
                      value: s,
                      child: Text(securitySeverityLabel(l, s).$1),
                    ),
                ],
                onChanged: idle
                    ? (s) => _c.setStrict(r.ruleId, true, s ?? '')
                    : null,
              ),
            if (learningState(r) == LearningState.learning && _mayWrite)
              Align(
                alignment: Alignment.centerLeft,
                child: TextButton(
                  key: Key('learning-end-${r.ruleId}'),
                  onPressed: idle ? () => _end(ruleId: r.ruleId) : null,
                  child: Text(l.learningEndRule),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

String _hostName(String id, String name) => name.isEmpty ? id : name;

/// On the page of a host.
class HostLearning extends StatelessWidget {
  const HostLearning({
    super.key,
    required this.controller,
    required this.session,
  });

  final SecurityLearningController controller;
  final SessionController session;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final v = controller.value;
    final id = controller.hostId;
    final host = v?.hosts.where((h) => h.hostId == id).firstOrNull;
    final noLog = v?.hostsWithoutLog.any((h) => h.hostId == id) ?? false;
    if (v == null || host == null && !noLog) return const SizedBox.shrink();
    final rules = {for (final r in v.rules) r.ruleId: r};
    final may = can(session.me?.role, 'security.write');
    return DetailSection(
      key: const Key('host-learning'),
      title: l.securityTabLearning,
      children: [
        if (noLog) ...[
          Text(l.learningHostWithoutLog),
          const SizedBox(height: 8),
          const SystemLogHint(),
        ],
        for (final r in host?.rules ?? const <SecurityLearningHostRulesItem>[])
          if (rules[r.ruleId] case final rule?)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 4),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(_ruleTitle(l, rule.ruleId, rule.title)),
                  const SizedBox(height: 4),
                  if (rule.strict || !rule.reports)
                    RuleLearning(rule: rule)
                  else
                    Wrap(
                      spacing: 6,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: [
                        Tag(
                          label: r.learning
                              ? l.learningStateLearning
                              : l.learningStateLearned,
                          level: r.learning
                              ? SeverityLevel.warning
                              : SeverityLevel.good,
                        ),
                        Text(
                          r.learning
                              ? l.learningUntil(securityMoment(r.until))
                              : r.endedEarly
                              ? l.learningEndedAt(securityMoment(r.until))
                              : l.learningSince(securityMoment(r.until)),
                          style: Theme.of(context).textTheme.bodySmall,
                        ),
                      ],
                    ),
                ],
              ),
            ),
        FailureBanner(
          failure: controller.failure,
          baseUrl: session.baseUrl ?? '',
        ),
        if (may &&
            (host?.rules ?? const []).any(
              (r) => r.learning && !(rules[r.ruleId]?.strict ?? true),
            ))
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton(
              key: const Key('host-learning-end'),
              onPressed: controller.busy
                  ? null
                  : () async {
                      if (await confirmEndLearning(context)) {
                        await controller.end(host: id);
                      }
                    },
              child: Text(l.learningEndHost),
            ),
          ),
      ],
    );
  }
}

/// What a rule has learned.
class LearnedScreen extends StatefulWidget {
  const LearnedScreen({
    super.key,
    required this.session,
    required this.client,
    required this.learning,
  });

  final SessionController session;
  final OpenlogClient client;
  final SecurityLearning learning;

  @override
  State<LearnedScreen> createState() => _LearnedScreenState();
}

class _LearnedScreenState extends State<LearnedScreen> {
  late final _c = SecurityLearnedController(
    widget.client,
    ruleId: widget.learning.rules.any((r) => r.ruleId == sshRule)
        ? sshRule
        : widget.learning.rules.firstOrNull?.ruleId ?? sshRule,
  );
  final _search = TextEditingController();

  bool get _mayWrite => can(widget.session.me?.role, 'security.write');

  String get _kind =>
      widget.learning.rules
          .where((r) => r.ruleId == _c.ruleId)
          .firstOrNull
          ?.expectedKind ??
      '';

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _c.refresh());
  }

  @override
  void dispose() {
    _c.dispose();
    _search.dispose();
    super.dispose();
  }

  Future<void> _remove(SecurityLearnedEntry e) async {
    final l = L.of(context);
    if (await confirmSecurity(
      context,
      title: l.learningRemoveTitle,
      body: l.learningRemoveBody,
      action: l.learningRemove,
    )) {
      await _c.remove(e.id);
    }
  }

  Future<void> _expect(SecurityLearnedEntry e) async {
    final saved = await openExpectedForm(
      context,
      widget.session,
      widget.client,
      expectableOf(e, _kind),
      learning: widget.learning,
    );
    if (saved) await _c.refresh();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(l.learningLearned)),
      body: ListenableBuilder(
        listenable: _c,
        builder: (context, _) => ListScreen<SecurityLearnedEntry>(
          controller: _c,
          baseUrl: widget.session.baseUrl ?? '',
          emptyTitle: _c.notOffered ? l.serverNotOffered : l.learningNoLearned,
          search: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(
                l.learningLearnedIntro,
                style: Theme.of(context).textTheme.bodySmall,
              ),
              const SizedBox(height: 8),
              Wrap(
                spacing: 8,
                children: [
                  for (final r in widget.learning.rules)
                    ChoiceChip(
                      key: Key('learned-rule-${r.ruleId}'),
                      label: Text(_ruleTitle(l, r.ruleId, r.title)),
                      selected: _c.ruleId == r.ruleId,
                      onSelected: (_) {
                        _c.ruleId = r.ruleId;
                        _c.refresh();
                      },
                    ),
                ],
              ),
              const SizedBox(height: 8),
              SearchField(
                fieldKey: const Key('learned-search'),
                controller: _search,
                hint: l.learningSearch,
                onSubmitted: (v) {
                  _c.query = v;
                  _c.refresh();
                },
              ),
            ],
          ),
          itemBuilder: (context, i) => _card(context, l, _c.items[i]),
        ),
      ),
    );
  }

  String _text(L l, SecurityLearnedEntry e) {
    if (e.ruleId == outboundRuleId) {
      return '${e.program} → ${e.destination}:'
          '${withProtocol('${e.port}', e.protocol)}';
    }
    if (e.source.isNotEmpty) {
      return e.user.isEmpty
          ? '${e.source} (${l.learningUnknownUser})'
          : '${e.user} @ ${e.source}';
    }
    return e.targetUser.isEmpty ? e.value : '${e.user} → ${e.targetUser}';
  }

  Widget _card(BuildContext context, L l, SecurityLearnedEntry e) {
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    return Card(
      key: Key('learned-${e.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 4),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(_text(l, e), style: mono(theme.textTheme.bodyMedium)),
            const SizedBox(height: 4),
            Text(_hostName(e.hostId, e.hostName)),
            Text(
              [
                l.learningSeen(
                  securityMoment(e.firstSeenAt),
                  securityMoment(e.lastSeenAt),
                ),
                if (e.occurrences > 0) l.learningTimes(e.occurrences),
              ].join(' · '),
              style: muted,
            ),
            if (e.reported || e.expected)
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: Wrap(
                  spacing: 6,
                  children: [
                    if (e.reported) Tag(label: l.learningWasReported),
                    if (e.expected)
                      Tag(
                        label: l.learningIsExpected,
                        level: SeverityLevel.good,
                      ),
                  ],
                ),
              ),
            if (_mayWrite)
              Wrap(
                children: [
                  if (_kind.isNotEmpty && !e.expected)
                    TextButton(
                      key: Key('learned-expect-${e.id}'),
                      onPressed: _c.acting != null ? null : () => _expect(e),
                      child: Text(l.expectedMark),
                    ),
                  TextButton(
                    key: Key('learned-remove-${e.id}'),
                    onPressed: _c.acting != null ? null : () => _remove(e),
                    child: Text(l.learningRemove),
                  ),
                ],
              ),
          ],
        ),
      ),
    );
  }
}

/// What the organization expects.
class ExpectedScreen extends StatefulWidget {
  const ExpectedScreen({
    super.key,
    required this.session,
    required this.client,
    required this.learning,
  });

  final SessionController session;
  final OpenlogClient client;
  final SecurityLearning learning;

  @override
  State<ExpectedScreen> createState() => _ExpectedScreenState();
}

class _ExpectedScreenState extends State<ExpectedScreen> {
  late final _c = SecurityExpectedController(widget.client);

  bool get _mayWrite => can(widget.session.me?.role, 'security.write');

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

  Future<void> _add(String kind) async {
    final saved = await openExpectedForm(
      context,
      widget.session,
      widget.client,
      SecurityExpectable.fromJson({'kind': kind}),
      learning: widget.learning,
    );
    if (saved) await _c.refresh();
  }

  Future<void> _import() async {
    final saved = await Navigator.of(context).push<bool>(
      MaterialPageRoute(
        builder: (_) => ExpectedImportScreen(
          session: widget.session,
          client: widget.client,
        ),
      ),
    );
    if ((saved ?? false) && mounted) await _c.refresh();
  }

  Future<void> _end(SecurityExpectedEntry e) async {
    final l = L.of(context);
    if (await confirmSecurity(
      context,
      title: l.learningRemoveTitle,
      body: l.learningRemoveBody,
      action: l.learningRemove,
    )) {
      await _c.end(e.id);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(l.expectedTitle)),
      body: ListenableBuilder(
        listenable: _c,
        builder: (context, _) => ListScreen<SecurityExpectedEntry>(
          controller: _c,
          baseUrl: widget.session.baseUrl ?? '',
          emptyTitle: _c.notOffered ? l.serverNotOffered : l.expectedEmpty,
          search: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                l.expectedIntro,
                style: Theme.of(context).textTheme.bodySmall,
              ),
              if (_mayWrite)
                Wrap(
                  spacing: 8,
                  children: [
                    for (final (kind, label) in [
                      ('ssh_login', l.expectedAddLogin),
                      ('sudo', l.expectedAddSudo),
                    ])
                      TextButton.icon(
                        key: Key('expected-add-$kind'),
                        onPressed: () => _add(kind),
                        icon: const Icon(Icons.add, size: 18),
                        label: Text(label),
                      ),
                    TextButton.icon(
                      key: const Key('expected-import'),
                      onPressed: _import,
                      icon: const Icon(Icons.playlist_add, size: 18),
                      label: Text(l.expectedImport),
                    ),
                  ],
                ),
              Wrap(
                spacing: 8,
                children: [
                  for (final (ended, label) in [
                    (false, l.expectedActive),
                    (true, l.expectedEnded),
                  ])
                    ChoiceChip(
                      key: Key('expected-${ended ? 'ended' : 'active'}'),
                      label: Text(label),
                      selected: _c.ended == ended,
                      onSelected: (_) {
                        _c.ended = ended;
                        _c.refresh();
                      },
                    ),
                ],
              ),
            ],
          ),
          itemBuilder: (context, i) => _card(context, l, _c.items[i]),
        ),
      ),
    );
  }

  Widget _card(BuildContext context, L l, SecurityExpectedEntry e) {
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final until = e.endedAt ?? e.expiresAt;
    return Card(
      key: Key('expected-entry-${e.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 4),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              expectedText(
                kind: e.kind.wire,
                user: e.user,
                network: e.network,
                targetUser: e.targetUser,
                command: e.command,
              ),
              style: mono(theme.textTheme.bodyMedium),
            ),
            const SizedBox(height: 4),
            Text(
              e.hostId.isEmpty
                  ? l.expectedAllHosts
                  : _hostName(e.hostId, e.hostName),
            ),
            Text(e.reason),
            Text(
              [
                if (e.createdByEmail.isNotEmpty) e.createdByEmail,
                until == null
                    ? l.expectedNoEnd
                    : l.learningUntil(securityMoment(until)),
              ].join(' · '),
              style: muted,
            ),
            if (_mayWrite && !_c.ended)
              Align(
                alignment: Alignment.centerLeft,
                child: TextButton(
                  key: Key('expected-end-${e.id}'),
                  onPressed: _c.acting != null ? null : () => _end(e),
                  child: Text(l.learningRemove),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

/// Opens the form and says whether an entry was stored.
Future<bool> openExpectedForm(
  BuildContext context,
  SessionController session,
  OpenlogClient client,
  SecurityExpectable start, {
  String findingId = '',
  SecurityLearning? learning,
}) async =>
    await Navigator.of(context).push(
      MaterialPageRoute<bool>(
        builder: (_) => ExpectedFormScreen(
          session: session,
          client: client,
          start: start,
          findingId: findingId,
          learning: learning,
        ),
      ),
    ) ??
    false;

/// Who, from where or what, on which host, why and until when.
class ExpectedFormScreen extends StatefulWidget {
  const ExpectedFormScreen({
    super.key,
    required this.session,
    required this.client,
    required this.start,
    this.findingId = '',
    this.learning,
  });

  final SessionController session;
  final OpenlogClient client;
  final SecurityExpectable start;
  final String findingId;

  /// Names the hosts to choose from; without it only the entry's own one.
  final SecurityLearning? learning;

  @override
  State<ExpectedFormScreen> createState() => _ExpectedFormScreenState();
}

class _ExpectedFormScreenState extends State<ExpectedFormScreen> {
  late final _user = TextEditingController(text: widget.start.user);
  late final _network = TextEditingController(text: widget.start.network);
  late final _target = TextEditingController(text: widget.start.targetUser);
  late final _command = TextEditingController(text: widget.start.command);
  final _reason = TextEditingController();
  late String _host = widget.start.hostId ?? '';
  DateTime? _date;
  bool _busy = false;
  SessionFailure? _failure;

  bool get _sudo => widget.start.kind == SecurityExpectableKind.sudo;

  late final _all = [_user, _network, _target, _command, _reason];

  @override
  void dispose() {
    for (final c in _all) {
      c.dispose();
    }
    super.dispose();
  }

  Map<String, String> get _hosts => {
    if ((widget.start.hostId ?? '').isNotEmpty)
      widget.start.hostId!: _hostName(
        widget.start.hostId!,
        widget.start.hostName ?? '',
      ),
    for (final h in [
      ...?widget.learning?.hosts,
      ...?widget.learning?.hostsWithoutLog,
    ])
      h.hostId: _hostName(h.hostId, h.hostName),
  };

  bool get _complete =>
      _reason.text.trim().isNotEmpty &&
      (_user.text.trim().isNotEmpty ||
          !_sudo && _network.text.trim().isNotEmpty);

  Future<void> _pickDate() async {
    final now = DateTime.now();
    final date = await showDatePicker(
      context: context,
      initialDate: _date ?? now.add(const Duration(days: 30)),
      firstDate: now,
      lastDate: now.add(const Duration(days: 3650)),
    );
    if (date != null && mounted) setState(() => _date = date);
  }

  Future<void> _save() async {
    setState(() {
      _busy = true;
      _failure = null;
    });
    final date = _date;
    final refused = await addExpected(widget.client, {
      'kind': _sudo ? 'sudo' : 'ssh_login',
      'user': _user.text.trim(),
      'host_id': _host,
      if (_sudo) ...{
        'target_user': _target.text.trim(),
        'command': _command.text.trim(),
      } else
        'network': _network.text.trim(),
      'reason': _reason.text.trim(),
      // Through the whole of that day, as on the web.
      if (date != null)
        'expires_at': DateTime(
          date.year,
          date.month,
          date.day,
          23,
          59,
          59,
        ).toUtc().toIso8601String(),
      if (widget.findingId.isNotEmpty) 'finding_id': widget.findingId,
    });
    if (!mounted) return;
    if (refused == null) {
      Navigator.of(context).pop(true);
      return;
    }
    setState(() {
      _busy = false;
      _failure = refused;
    });
  }

  Widget _field(
    String key,
    TextEditingController controller,
    String label, {
    String? hint,
    int max = 256,
  }) => Padding(
    padding: const EdgeInsets.only(bottom: 14),
    child: TextField(
      key: Key(key),
      controller: controller,
      autocorrect: false,
      maxLength: max,
      onChanged: (_) => setState(() {}),
      decoration: InputDecoration(
        labelText: label,
        helperText: hint,
        helperMaxLines: 3,
        counterText: '',
        border: const OutlineInputBorder(),
      ),
    ),
  );

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final wider = widerNetwork(_network.text.trim());
    return Scaffold(
      appBar: AppBar(title: Text(l.expectedMark)),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Text(
            l.expectedFormIntro,
            style: Theme.of(context).textTheme.bodySmall,
          ),
          const SizedBox(height: 14),
          _field(
            'expected-user',
            _user,
            l.expectedUser,
            hint: _sudo ? null : l.expectedAnyHint,
          ),
          if (_sudo) ...[
            _field(
              'expected-target',
              _target,
              l.expectedTarget,
              hint: l.expectedAnyHint,
            ),
            _field(
              'expected-command',
              _command,
              l.expectedCommand,
              hint: l.expectedCommandHint,
              max: 1024,
            ),
            if (_command.text.isNotEmpty)
              Align(
                alignment: Alignment.centerLeft,
                child: ActionChip(
                  key: const Key('expected-every-command'),
                  label: Text(l.expectedEveryCommand),
                  onPressed: () => setState(_command.clear),
                ),
              ),
          ] else ...[
            _field(
              'expected-network',
              _network,
              l.expectedNetwork,
              hint: l.expectedNetworkHint,
              max: 64,
            ),
            if (wider != null)
              Align(
                alignment: Alignment.centerLeft,
                child: ActionChip(
                  key: const Key('expected-wider'),
                  label: Text(l.expectedWider(wider)),
                  onPressed: () => setState(() => _network.text = wider),
                ),
              ),
          ],
          const SizedBox(height: 8),
          DropdownButtonFormField<String>(
            key: const Key('expected-host'),
            initialValue: _host,
            isExpanded: true,
            decoration: InputDecoration(
              labelText: l.expectedHost,
              border: const OutlineInputBorder(),
            ),
            items: [
              DropdownMenuItem(value: '', child: Text(l.expectedAllHosts)),
              for (final e in _hosts.entries)
                DropdownMenuItem(
                  value: e.key,
                  child: Text(e.value, overflow: TextOverflow.ellipsis),
                ),
            ],
            onChanged: (v) => setState(() => _host = v ?? ''),
          ),
          const SizedBox(height: 14),
          Wrap(
            spacing: 8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text('${l.expectedUntil}:'),
              ChoiceChip(
                key: const Key('expected-no-end'),
                label: Text(l.expectedNoEnd),
                selected: _date == null,
                onSelected: (_) => setState(() => _date = null),
              ),
              ChoiceChip(
                key: const Key('expected-date'),
                label: Text(
                  _date == null
                      ? l.securityPickDate
                      : MaterialLocalizations.of(
                          context,
                        ).formatMediumDate(_date!),
                ),
                selected: _date != null,
                onSelected: (_) => _pickDate(),
              ),
            ],
          ),
          const SizedBox(height: 14),
          _field('expected-reason', _reason, l.securityReason, max: 1000),
          FilledButton(
            key: const Key('expected-save'),
            onPressed: _complete && !_busy ? _save : null,
            child: Text(l.expectedMark),
          ),
          FailureBanner(
            failure: _failure,
            baseUrl: widget.session.baseUrl ?? '',
          ),
        ],
      ),
    );
  }
}
