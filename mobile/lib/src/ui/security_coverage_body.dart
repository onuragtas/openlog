// What is watched, what waits for a setting and what is off, and the changes
// that weakened the protection (docs/contracts/security-operations.md §5 and
// §13, D-185). Silence looks the same whether nothing happens or nobody looks;
// this page tells the two apart.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../host_identity.dart';
import '../roles.dart';
import '../rule_text.dart';
import '../security_operations.dart';
import '../security_setup.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'finding_settings_screen.dart';
import 'form_parts.dart';
import 'host_identity_screen.dart';
import 'list_scaffold.dart';
import 'machines_screen.dart';
import 'security_labels.dart';
import 'security_operations_labels.dart';
import 'security_section.dart';
import 'severity.dart';
import 'system_log_hint.dart';

const _hostsShown = 20;

/// The tab of this section where an area is set up.
const _areaTabs = {
  'sensors': 'sensors',
  'processes': 'sensors',
  'connections': 'outbound',
  'ports': 'learning',
  'setup': 'sensors',
  'backups': 'sensors',
  'decoy_files': 'sensors',
  'databases': 'checks',
  'custom_checks': 'checks',
  'scan_network': 'settings',
  'scan_web': 'settings',
  'scan_github': 'settings',
  'scan_image': 'settings',
  'code_scans': 'scans',
  'outside': 'settings',
  'inbound': 'settings',
  'dmarc': 'dmarc',
  'program_origin': 'origin',
  'review': 'settings',
  'blocking': 'settings',
};

/// What is a page of another section, which the browser opens.
const _areaPages = {
  'channels': '/alerts/channels',
  'vulnerabilities': '/vulnerabilities',
};

class SecurityCoverageBody extends SecurityTabBody {
  const SecurityCoverageBody({
    super.key,
    required super.session,
    required super.sections,
    required super.active,
    required this.onTab,
    this.openLink = openInBrowser,
  });

  /// Opens another tab of the section by its name.
  final ValueChanged<String> onTab;
  final Future<bool> Function(Uri) openLink;

  @override
  State<SecurityCoverageBody> createState() => _SecurityCoverageBodyState();
}

class _SecurityCoverageBodyState
    extends SecurityTabState<SecurityCoverageBody> {
  SecurityCoverageController get _c => widget.sections.securityCoverage;

  @override
  void loadIfNeeded() {
    if (!_c.loaded && !_c.loadingFirst) _c.refresh();
  }

  void _push(Widget page) =>
      Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => page));

  void _settings() => _push(
    FindingSettingsScreen(
      session: widget.session,
      controller: FindingSettingsController(widget.sections.client),
    ),
  );

  /// What opens the place where an area is set up; null when the hosts below
  /// already say what is missing.
  VoidCallback? _open(String area) {
    final tab = _areaTabs[area];
    if (tab != null) return () => widget.onTab(tab);
    final page = _areaPages[area];
    if (page != null) return () => _web(page);
    return switch (area) {
      'decoy_ssh' => _settings,
      'machines' => () => _push(
        MachinesScreen(session: widget.session, sections: widget.sections),
      ),
      'host_identity' => () => _push(
        HostIdentitiesScreen(
          session: widget.session,
          controller: HostIdentitiesController(widget.sections.client),
        ),
      ),
      _ => null,
    };
  }

  void _web(String path) =>
      widget.openLink(Uri.parse('${widget.session.baseUrl ?? ''}$path'));

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailBody<SecurityCoverage>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      builder: _content,
    ),
  );

  List<Widget> _content(BuildContext context, SecurityCoverage c) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = mutedText(context);
    return [
      if (nobodyIsTold(c))
        Card(
          key: const Key('coverage-no-channel'),
          color: theme.colorScheme.errorContainer,
          child: Padding(
            padding: const EdgeInsets.all(14),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text(
                  l.coverageNoChannel,
                  style: theme.textTheme.titleSmall?.copyWith(
                    color: theme.colorScheme.onErrorContainer,
                  ),
                ),
                const SizedBox(height: 6),
                Text(
                  l.coverageNoChannelHint,
                  style: TextStyle(color: theme.colorScheme.onErrorContainer),
                ),
                const SizedBox(height: 8),
                Wrap(
                  spacing: 8,
                  children: [
                    FilledButton(
                      key: const Key('coverage-choose-channel'),
                      onPressed: _settings,
                      child: Text(l.coverageChooseChannel),
                    ),
                    // Channels are written on the web.
                    OutlinedButton(
                      key: const Key('coverage-add-channel'),
                      onPressed: () => _web('/alerts/channels'),
                      child: Text(l.coverageAddChannel),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ),
      ListTile(
        key: const Key('coverage-protection'),
        contentPadding: EdgeInsets.zero,
        leading: const Icon(Icons.gpp_maybe_outlined),
        title: Text(l.protectionTitle),
        subtitle: Text(
          l.protectionHint,
          maxLines: 3,
          overflow: TextOverflow.ellipsis,
        ),
        trailing: const Icon(Icons.chevron_right),
        onTap: () => _push(
          ProtectionChangesScreen(
            session: widget.session,
            controller: SecurityProtectionController(widget.sections.client),
            ruleTitles: {for (final r in c.rules) r.id: r.title},
          ),
        ),
      ),
      Text(l.coverageHint, style: muted),
      for (final (group, areas) in areaGroups(c.areas))
        DetailSection(
          title: switch (group) {
            AreaGroup.todo => l.coverageGroupsTodo(areas.length),
            AreaGroup.optional => l.coverageGroupsOptional(areas.length),
            AreaGroup.on => l.coverageGroupsOn(areas.length),
          },
          children: [for (final a in areas) _area(l, theme, a)],
        ),
      if (c.hosts.isNotEmpty) _hosts(l, theme, c.hosts),
      _techniques(l, theme, c),
      const SizedBox(height: 8),
      Text(
        '${l.coverageEvaluatedAt} ${securityMoment(c.evaluatedAt)}',
        style: muted,
      ),
    ];
  }

  Widget _state(L l, SecurityCoverageState state) {
    final (label, level) = coverageState(l, state.wire);
    return Tag(label: label, level: level);
  }

  Widget _area(L l, ThemeData theme, SecurityCoverageAreasItem a) {
    final about = coverageAreaAbout(l, a.id);
    final open = a.state == SecurityCoverageState.on && a.reason.isEmpty
        ? null
        : _open(a.id);
    return Padding(
      key: Key('coverage-area-${a.id}'),
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: 8,
            runSpacing: 4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(
                coverageAreaName(l, a.id),
                style: theme.textTheme.titleSmall,
              ),
              _state(l, a.state),
              if (a.total > 0)
                Text(
                  l.coverageOfHosts(a.on, a.total),
                  style: mutedText(context),
                ),
            ],
          ),
          if (about.isNotEmpty) Text(about, style: mutedText(context)),
          if (a.reason.isNotEmpty) Text(coverageReason(l, a.reason)),
          if (open != null)
            TextButton(
              key: Key('coverage-open-${a.id}'),
              style: TextButton.styleFrom(padding: EdgeInsets.zero),
              onPressed: open,
              child: Text(l.coverageSetUp),
            ),
        ],
      ),
    );
  }

  Widget _hosts(L l, ThemeData theme, List<SecurityCoverageHostsItem> hosts) {
    final silent = hosts.where((h) => !h.systemLog).length;
    Widget host(SecurityCoverageHostsItem h) {
      final missing = [
        if (!h.systemLog) l.coveragePartsSystemLog,
        if (!h.files) l.coveragePartsFiles,
        if (!h.processes) l.coveragePartsProcesses,
        if (!h.connections) l.coveragePartsConnections,
      ];
      return ListTile(
        key: Key('coverage-host-${h.hostId}'),
        contentPadding: EdgeInsets.zero,
        dense: true,
        leading: Icon(
          h.missing == 0 ? Icons.check_circle_outline : Icons.error_outline,
          color: severityChipColors(
            context,
            h.missing == 0 ? SeverityLevel.good : SeverityLevel.warning,
          ).foreground,
        ),
        title: Text(h.hostName.isEmpty ? h.hostId : h.hostName),
        subtitle: Text(
          [
            '${l.coveragePartsSensor}: ${coverageSensorState(l, h.sensor)}',
            if (missing.isNotEmpty)
              '${l.coverageMissing}: ${missing.join(', ')}',
            if (h.decoyFiles) l.coveragePartsDecoyFiles,
            if (h.learning) l.learningStateLearning,
          ].join(' · '),
        ),
      );
    }

    return DetailSection(
      title: l.coverageHosts,
      children: [
        Text(l.coverageHostsHint, style: mutedText(context)),
        for (final h in hosts.take(_hostsShown)) host(h),
        if (hosts.length > _hostsShown)
          ExpansionTile(
            key: const Key('coverage-all-hosts'),
            tilePadding: EdgeInsets.zero,
            title: Text(l.coverageAllHosts(hosts.length)),
            children: [for (final h in hosts.skip(_hostsShown)) host(h)],
          ),
        if (silent > 0)
          Column(
            key: const Key('coverage-silent-hosts'),
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const SizedBox(height: 8),
              NoteBox(warning: true, text: l.systemLogMissing(silent)),
              const SizedBox(height: 8),
              const SystemLogHint(),
            ],
          ),
      ],
    );
  }

  /// ATT&CK names what attackers do. Most people need only the count, so the
  /// lists are closed.
  Widget _techniques(L l, ThemeData theme, SecurityCoverage c) {
    final titles = {for (final r in c.rules) r.id: r.title};
    String title(String id) =>
        ruleText(id, 'title', l.localeName) ?? titles[id] ?? id;
    final on = c.techniques
        .where((t) => t.state == SecurityCoverageState.on)
        .length;
    final quiet = [
      for (final r in c.rules)
        if (r.state != SecurityCoverageState.on) r,
    ];
    return DetailSection(
      title: l.coverageAttack,
      children: [
        Text(l.coverageAttackHint, style: mutedText(context)),
        const SizedBox(height: 6),
        Text(l.coverageAttackCount(on, c.techniques.length)),
        ExpansionTile(
          key: const Key('coverage-techniques'),
          tilePadding: EdgeInsets.zero,
          title: Text(l.coverageTechniques(c.techniques.length)),
          children: [
            for (final t in c.techniques)
              ListTile(
                contentPadding: EdgeInsets.zero,
                dense: true,
                title: Text([t.id, if (t.name.isNotEmpty) t.name].join(' · ')),
                subtitle: Text(t.rules.map(title).join(', ')),
                trailing: _state(l, t.state),
                onTap: () => widget.openLink(
                  Uri.parse(
                    'https://attack.mitre.org/techniques/${t.id.replaceFirst('.', '/')}/',
                  ),
                ),
              ),
          ],
        ),
        if (quiet.isNotEmpty)
          ExpansionTile(
            key: const Key('coverage-quiet-rules'),
            tilePadding: EdgeInsets.zero,
            title: Text(l.coverageQuietRules(quiet.length)),
            children: [
              for (final r in quiet)
                ListTile(
                  contentPadding: EdgeInsets.zero,
                  dense: true,
                  title: Text(title(r.id)),
                  subtitle: Text(coverageRuleReason(l, r.reason)),
                  trailing: r.severity.isEmpty
                      ? null
                      : Tag(
                          label: securitySeverityLabel(l, r.severity).$1,
                          level: securitySeverityLabel(l, r.severity).$2,
                        ),
                ),
            ],
          ),
      ],
    );
  }
}

const _ruleKinds = {
  'rule_off',
  'rule_deleted',
  'rule_lowered',
  'strict_off',
  'learning_ended',
  'exception_wide',
};

/// Who made the protection weaker, from where, and a way to take it back.
class ProtectionChangesScreen extends StatefulWidget {
  const ProtectionChangesScreen({
    super.key,
    required this.session,
    required this.controller,
    this.ruleTitles = const {},
  });

  final SessionController session;
  final SecurityProtectionController controller;

  /// The titles of the rules by their id, for an own rule.
  final Map<String, String> ruleTitles;

  @override
  State<ProtectionChangesScreen> createState() =>
      _ProtectionChangesScreenState();
}

class _ProtectionChangesScreenState extends State<ProtectionChangesScreen> {
  SecurityProtectionController get _c => widget.controller;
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

  /// What the change was about, in words where openlog knows some.
  String _name(L l, SecurityProtectionChange c) {
    final name = c.name.isEmpty ? c.target : c.name;
    return switch (c.kind) {
      'learning_ended' when name == '*' => l.protectionEveryRule,
      'threshold_raised' => securitySeverityLabel(l, name).$1,
      'identity_mode' => identityModeLabel(l, name),
      _ when _ruleKinds.contains(c.kind) =>
        ruleText(name, 'title', l.localeName) ??
            widget.ruleTitles[name] ??
            name,
      _ => name,
    };
  }

  Future<void> _undo(SecurityProtectionChange c) async {
    final l = L.of(context);
    if (await confirmSecurity(
      context,
      title: l.protectionUndo,
      body: [protectionKind(l, c.kind), _name(l, c)].join(': '),
      action: l.protectionConfirmUndo,
    )) {
      await _c.undo(c.id);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(l.protectionTitle)),
      body: ListenableBuilder(
        listenable: _c,
        builder: (context, _) => ListScreen<SecurityProtectionChange>(
          controller: _c,
          baseUrl: widget.session.baseUrl ?? '',
          emptyTitle: _c.notOffered ? l.serverNotOffered : l.protectionEmpty,
          search: Text(l.protectionHint, style: mutedText(context)),
          itemBuilder: (context, i) => _card(l, _c.items[i]),
        ),
      ),
    );
  }

  Widget _card(L l, SecurityProtectionChange c) {
    final theme = Theme.of(context);
    final muted = mutedText(context);
    final name = _name(l, c);
    final actor = c.actorEmail.isNotEmpty
        ? c.actorEmail
        : c.actorApiKeyName.isNotEmpty
        ? c.actorApiKeyName
        : l.securityByOpenlog;
    return Card(
      key: Key('protection-${c.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(protectionKind(l, c.kind), style: theme.textTheme.titleSmall),
            if (name.isNotEmpty) Text(name),
            const SizedBox(height: 4),
            Text(
              [
                securityMoment(c.at),
                actor,
                if (c.actorIp.isNotEmpty) c.actorIp,
              ].join(' · '),
              style: muted,
            ),
            Text(
              c.toldChannels == 0
                  ? l.protectionToldNobody
                  : l.protectionTold(c.toldChannels),
              style: muted,
            ),
            if (c.undoneAt != null)
              Text(
                [
                  l.protectionUndone,
                  if (c.undoneByEmail.isNotEmpty) c.undoneByEmail,
                ].join(' · '),
              )
            else if (!c.canUndo)
              Text(l.protectionByHand, style: muted)
            else if (_mayWrite)
              Align(
                alignment: Alignment.centerLeft,
                child: TextButton(
                  key: Key('protection-undo-${c.id}'),
                  onPressed: _c.acting != null ? null : () => _undo(c),
                  child: Text(l.protectionUndo),
                ),
              ),
          ],
        ),
      ),
    );
  }
}
