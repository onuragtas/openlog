// Findings that belong to one attack: the list, and one of them with its
// findings on one timeline. Every text comes from a monitored host and is drawn
// as plain text.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../rule_text.dart';
import '../sections.dart';
import '../security.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'list_scaffold.dart';
import 'security_labels.dart';
import 'security_section.dart' show openSecurityFinding;
import 'severity.dart';
import 'theme.dart';

/// Opens one attack; [onChanged] is told when something was changed there.
Future<void> openSecurityAttack(
  BuildContext context,
  SessionController session,
  Sections sections,
  String id, {
  VoidCallback? onChanged,
}) => Navigator.of(context).push(
  MaterialPageRoute<void>(
    builder: (_) => SecurityAttackScreen(
      session: session,
      sections: sections,
      id: id,
      onChanged: onChanged,
    ),
  ),
);

class SecurityAttacksScreen extends StatefulWidget {
  const SecurityAttacksScreen({
    super.key,
    required this.session,
    required this.sections,
    this.onChanged,
  });

  final SessionController session;
  final Sections sections;
  final VoidCallback? onChanged;

  @override
  State<SecurityAttacksScreen> createState() => _SecurityAttacksScreenState();
}

class _SecurityAttacksScreenState extends State<SecurityAttacksScreen> {
  late final _c = SecurityAttacksController(widget.sections.client);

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

  Future<void> _open(String id) async {
    var changed = false;
    await openSecurityAttack(
      context,
      widget.session,
      widget.sections,
      id,
      onChanged: () => changed = true,
    );
    if (!changed) return;
    widget.onChanged?.call();
    if (mounted) await _c.refresh();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(l.attacksTitle)),
      body: ListenableBuilder(
        listenable: _c,
        builder: (context, _) => ListScreen<SecurityAttack>(
          controller: _c,
          baseUrl: widget.session.baseUrl ?? '',
          emptyTitle: _c.notOffered
              ? l.serverNotOffered
              : _c.failure != null
              ? l.attacksNotLoaded
              : l.attacksEmpty,
          search: _c.notOffered
              ? null
              : Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      l.attacksIntro,
                      style: theme.textTheme.bodySmall?.copyWith(
                        color: theme.colorScheme.onSurfaceVariant,
                      ),
                    ),
                    Material(
                      type: MaterialType.transparency,
                      child: SwitchListTile(
                        key: const Key('attacks-all'),
                        contentPadding: EdgeInsets.zero,
                        title: Text(l.attacksAll),
                        value: _c.all,
                        onChanged: (v) {
                          _c.all = v;
                          _c.refresh();
                        },
                      ),
                    ),
                  ],
                ),
          itemBuilder: (context, i) {
            final a = _c.items[i];
            return _AttackCard(attack: a, onOpen: () => _open(a.id));
          },
        ),
      ),
    );
  }
}

/// How bad it is, where it stands and what it consists of.
List<Widget> _tags(
  L l,
  String severity,
  String status,
  List<String> phases, {
  required int open,
  required int total,
}) {
  final (name, level) = securitySeverityLabel(l, severity);
  return [
    Tag(label: name, level: level),
    Tag(label: securityStatusLabel(l, status)),
    Tag(label: l.attackOpenOf(open, total)),
    for (final p in phases) Tag(label: attackPhaseLabel(l, p)),
  ];
}

class _AttackCard extends StatelessWidget {
  const _AttackCard({required this.attack, required this.onOpen});

  final SecurityAttack attack;
  final VoidCallback onOpen;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final a = attack;
    return Card(
      key: Key('attack-${a.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: InkWell(
        onTap: onOpen,
        child: Padding(
          padding: const EdgeInsets.all(14),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                a.title,
                maxLines: 3,
                overflow: TextOverflow.ellipsis,
                style: theme.textTheme.titleSmall,
              ),
              Text(a.hosts.join(', '), style: muted),
              const SizedBox(height: 6),
              Wrap(
                spacing: 6,
                runSpacing: 4,
                children: _tags(
                  l,
                  a.severity.wire,
                  a.status.wire,
                  a.phases,
                  open: a.openFindingCount,
                  total: a.findingCount,
                ),
              ),
              const SizedBox(height: 4),
              Text(
                '${l.securitySortLastSeen}: ${relativeTimeOf(l, a.lastSeenAt)}',
                style: muted,
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class SecurityAttackScreen extends StatefulWidget {
  const SecurityAttackScreen({
    super.key,
    required this.session,
    required this.sections,
    required this.id,
    this.onChanged,
  });

  final SessionController session;
  final Sections sections;
  final String id;
  final VoidCallback? onChanged;

  @override
  State<SecurityAttackScreen> createState() => _SecurityAttackScreenState();
}

class _SecurityAttackScreenState extends State<SecurityAttackScreen> {
  late final _c = SecurityAttackController(widget.sections.client, widget.id);

  @override
  void initState() {
    super.initState();
    _c.addListener(_report);
    WidgetsBinding.instance.addPostFrameCallback((_) => _c.refresh());
  }

  void _report() {
    if (_c.changed) widget.onChanged?.call();
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  Future<void> _resolve() async {
    final l = L.of(context);
    if (await confirmSecurity(
      context,
      title: l.attackResolveTitle,
      body: l.securityBulkResolveBody,
      action: l.securityResolve,
    )) {
      await _c.setStatus('resolved');
    }
  }

  void _finding(String id) =>
      openSecurityFinding(context, widget.session, widget.sections, id);

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return ListenableBuilder(
      listenable: _c,
      builder: (context, _) => Scaffold(
        appBar: AppBar(
          title: Text(l.attackOne),
          actions: [
            IconButton(
              key: const Key('attack-refresh'),
              tooltip: l.refresh,
              onPressed: _c.busy ? null : _c.refresh,
              icon: const Icon(Icons.refresh),
            ),
          ],
        ),
        body: DetailBody<SecurityAttackDetail>(
          controller: _c,
          baseUrl: widget.session.baseUrl ?? '',
          builder: (context, a) => _body(context, l, a),
        ),
      ),
    );
  }

  List<Widget> _body(BuildContext context, L l, SecurityAttackDetail a) {
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final titles = {
      for (final f in a.findings)
        f.id: findingTitle(f.title, l.localeName, ruleId: f.ruleId),
    };
    final status = a.status.wire;
    Widget button(String key, String label, VoidCallback run) => OutlinedButton(
      key: Key(key),
      onPressed: _c.busy ? null : run,
      child: Text(label),
    );
    return [
      Text(a.hosts.join(', '), style: theme.textTheme.titleLarge),
      const SizedBox(height: 8),
      Wrap(
        spacing: 6,
        runSpacing: 4,
        children: _tags(
          l,
          a.severity.wire,
          status,
          a.phases,
          open: a.openFindingCount,
          total: a.findingCount,
        ),
      ),
      if (a.severity != a.baseSeverity)
        Padding(
          key: const Key('attack-raised'),
          padding: const EdgeInsets.only(top: 8),
          child: Text(
            l.attackRaised(
              [
                for (final r in a.raisedBy)
                  switch (r) {
                    'hosts' => l.attackRaisedHosts,
                    'phases' => l.attackRaisedPhases,
                    _ => r,
                  },
              ].join(', '),
            ),
            style: muted,
          ),
        ),
      const SizedBox(height: 12),
      Wrap(
        spacing: 8,
        runSpacing: 4,
        children: [
          if (status == 'open')
            button(
              'attack-acknowledge',
              l.attackAcknowledge,
              () => _c.setStatus('acknowledged'),
            ),
          if (status != 'resolved')
            button('attack-resolve', l.attackResolve, _resolve)
          else
            button('attack-reopen', l.attackReopen, () => _c.setStatus('open')),
        ],
      ),
      DetailSection(
        key: const Key('attack-timeline'),
        title: l.attackTimeline,
        children: [
          Text(l.attackTimelineHint, style: muted),
          const SizedBox(height: 8),
          for (final e in a.timeline)
            InkWell(
              onTap: () => _finding(e.findingId),
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: 6),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Text(
                      [
                        securityMoment(e.at),
                        subjectName(e.subject),
                        if (e.phase.isNotEmpty) attackPhaseLabel(l, e.phase),
                      ].join(' · '),
                      style: muted,
                    ),
                    Text(titles[e.findingId] ?? e.title),
                    if (e.text.isNotEmpty)
                      Text(
                        e.text,
                        maxLines: 6,
                        overflow: TextOverflow.ellipsis,
                        style: mono(theme.textTheme.bodySmall),
                      ),
                  ],
                ),
              ),
            ),
        ],
      ),
      DetailSection(
        title: l.securityTabFindings,
        children: [
          for (final f in a.findings)
            Material(
              type: MaterialType.transparency,
              child: ListTile(
                key: Key('attack-finding-${f.id}'),
                contentPadding: EdgeInsets.zero,
                title: Text(titles[f.id]!),
                subtitle: Text(
                  [
                    securitySeverityLabel(l, f.severity.wire).$1,
                    securityStatusLabel(l, f.status.wire),
                    subjectName(f.subject),
                  ].join(' · '),
                ),
                onTap: () => _finding(f.id),
              ),
            ),
        ],
      ),
    ];
  }
}
