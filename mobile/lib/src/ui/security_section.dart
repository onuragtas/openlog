// Security, as one section of sixteen pages in five groups: the findings, what is
// watched, the risks somebody
// accepted, the security sensors, the outbound allowlist, where programs come
// from, who sends e-mail, the rules, the scans, the controls of CIS and
// ISO 27001, the addresses blocked at the firewall, the organization's own
// checks, what the rules have learned, the kept log lines about logins, and what
// is set up once.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../detail.dart';
import '../roles.dart';
import '../rule_text.dart';
import '../sections.dart';
import '../security.dart';
import '../security_sensor.dart';
import '../session.dart';
import '../step_up.dart';
import 'app_libraries_screen.dart';
import 'detail_scaffold.dart';
import 'list_paging.dart';
import 'list_scaffold.dart';
import 'security_rule_form_screen.dart';
import 'scanner_status.dart';
import 'exception_patterns_screen.dart';
import 'failure_text.dart';
import 'security_coverage_body.dart';
import 'security_dmarc_body.dart';
import 'security_log_body.dart';
import 'security_exposure_screen.dart';
import 'security_blocks_body.dart';
import 'security_attacks_screen.dart';
import 'security_checks_body.dart';
import 'security_finding_screen.dart';
import 'security_labels.dart';
import 'security_learning_body.dart';
import 'security_origin_body.dart';
import 'security_outbound_body.dart';
import 'security_report_body.dart';
import 'security_review_section.dart';
import 'security_sensors_body.dart';
import 'security_settings_body.dart';
import 'severity.dart';
import 'vuln_work.dart';

/// The pages by what somebody comes for, by the names their keys have. The same
/// groups as in the web console.
const _groups = {
  'findings': ['findings', 'exceptions', 'blocks'],
  'overview': ['coverage', 'compliance', 'report'],
  'watching': ['sensors', 'log', 'outbound', 'origin', 'dmarc'],
  'rules': ['rules', 'checks', 'scans', 'learning'],
  'settings': ['settings'],
};

final _groupNames = _groups.keys.toList();

/// All pages in their order, which is also the order of swiping.
final _pageNames = [for (final pages in _groups.values) ...pages];

String _groupLabel(L l, String group) => switch (group) {
  'overview' => l.securityGroupOverview,
  'watching' => l.securityGroupWatching,
  'rules' => l.securityGroupRules,
  'settings' => l.securityTabSettings,
  _ => l.securityGroupFindings,
};

String _pageLabel(L l, String page) => switch (page) {
  'coverage' => l.securityTabCoverage,
  'exceptions' => l.securityTabExceptions,
  'sensors' => l.securityTabSensors,
  'outbound' => l.securityTabOutbound,
  'origin' => l.securityTabOrigin,
  'dmarc' => l.securityTabDmarc,
  'rules' => l.securityTabRules,
  'scans' => l.securityTabScans,
  'compliance' => l.securityTabCompliance,
  'report' => l.securityTabReport,
  'blocks' => l.securityTabBlocks,
  'checks' => l.securityTabChecks,
  'learning' => l.securityTabLearning,
  'log' => l.securityTabLog,
  'settings' => l.securityTabSettings,
  _ => l.securityTabFindings,
};

class SecuritySection extends StatefulWidget {
  const SecuritySection({
    super.key,
    required this.session,
    required this.sections,
    required this.active,
    required this.onTab,
    this.ask,
  });

  final SessionController session;
  final Sections sections;
  final bool active;

  /// The page another screen asks for, by its name here.
  final ValueNotifier<String?>? ask;

  /// Tells the shell which page is open, so its refresh reloads that one.
  final ValueChanged<String> onTab;

  @override
  State<SecuritySection> createState() => _SecuritySectionState();
}

class _SecuritySectionState extends State<SecuritySection>
    with TickerProviderStateMixin {
  late final TabController _pages;
  late final TabController _groupTabs;
  final _chips = {for (final name in _pageNames) name: GlobalKey()};

  String get _page => _pageNames[_pages.index];
  String get _group =>
      _groupNames.firstWhere((g) => _groups[g]!.contains(_page));

  @override
  void initState() {
    super.initState();
    _groupTabs = TabController(length: _groupNames.length, vsync: this);
    _pages = TabController(length: _pageNames.length, vsync: this)
      ..addListener(() {
        // The marks move with the tap, or with the finger that swiped.
        _groupTabs.animateTo(_groupNames.indexOf(_group));
        // Each page is told whether it is the one on view, and loads then.
        setState(() {});
        if (_pages.indexIsChanging) return;
        WidgetsBinding.instance.addPostFrameCallback((_) => _showChip());
        widget.onTab(_page);
      });
    widget.ask?.addListener(_answer);
    _answer();
  }

  void _answer() {
    final page = widget.ask?.value;
    if (page == null) return;
    // Asked once: the same page can be asked for again after another was read.
    widget.ask!.value = null;
    _open(page);
  }

  /// Brings the mark of the open page into view, also after a swipe.
  void _showChip() {
    final chip = _chips[_page]?.currentContext;
    if (!mounted || chip == null) return;
    Scrollable.ensureVisible(
      chip,
      alignment: 0.5,
      duration: const Duration(milliseconds: 200),
    );
  }

  void _open(String page) => _pages.animateTo(_pageNames.indexOf(page));

  @override
  void dispose() {
    widget.ask?.removeListener(_answer);
    _pages.dispose();
    _groupTabs.dispose();
    super.dispose();
  }

  Widget _body(String page) {
    final active = widget.active && !_pages.indexIsChanging && _page == page;
    final session = widget.session;
    final sections = widget.sections;
    return switch (page) {
      'exceptions' => _ExceptionsBody(
        session: session,
        sections: sections,
        active: active,
      ),
      'blocks' => SecurityBlocksBody(
        session: session,
        sections: sections,
        active: active,
      ),
      'coverage' => SecurityCoverageBody(
        session: session,
        sections: sections,
        active: active,
        onTab: _open,
      ),
      'compliance' => _ComplianceBody(
        session: session,
        sections: sections,
        active: active,
      ),
      'report' => SecurityReportBody(
        session: session,
        sections: sections,
        active: active,
      ),
      'sensors' => SecuritySensorsBody(
        session: session,
        sections: sections,
        active: active,
      ),
      'log' => SecurityLogBody(
        session: session,
        sections: sections,
        active: active,
      ),
      'outbound' => SecurityOutboundBody(
        session: session,
        sections: sections,
        active: active,
      ),
      'origin' => SecurityOriginBody(
        session: session,
        sections: sections,
        active: active,
      ),
      'dmarc' => SecurityDmarcBody(
        session: session,
        sections: sections,
        active: active,
      ),
      'rules' => _RulesBody(
        session: session,
        sections: sections,
        active: active,
      ),
      'checks' => SecurityChecksBody(
        session: session,
        sections: sections,
        active: active,
      ),
      'scans' => _ScansBody(
        session: session,
        sections: sections,
        active: active,
      ),
      'learning' => SecurityLearningBody(
        session: session,
        sections: sections,
        active: active,
      ),
      'settings' => SecuritySettingsBody(
        session: session,
        sections: sections,
        active: active,
      ),
      _ => _FindingsBody(session: session, sections: sections, active: active),
    };
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final pages = _groups[_group]!;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TabBar(
          controller: _groupTabs,
          isScrollable: true,
          tabAlignment: TabAlignment.start,
          // So that all five fit on a phone.
          labelPadding: const EdgeInsets.symmetric(horizontal: 10),
          onTap: (i) => _open(_groups[_groupNames[i]]!.first),
          tabs: [
            for (final g in _groupNames)
              Tab(key: Key('security-group-$g'), text: _groupLabel(l, g)),
          ],
        ),
        if (pages.length > 1)
          SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            padding: const EdgeInsets.fromLTRB(16, 4, 16, 0),
            child: Row(
              spacing: 8,
              children: [
                for (final p in pages)
                  KeyedSubtree(
                    key: _chips[p],
                    child: ChoiceChip(
                      key: Key('security-tab-$p'),
                      label: Text(_pageLabel(l, p)),
                      showCheckmark: false,
                      selected: p == _page,
                      onSelected: (_) => _open(p),
                    ),
                  ),
              ],
            ),
          ),
        Expanded(
          child: TabBarView(
            controller: _pages,
            children: [for (final p in _pageNames) _body(p)],
          ),
        ),
      ],
    );
  }
}

/// Opens one finding, and brings the list behind it up to date when something
/// was changed there.
Future<void> openSecurityFinding(
  BuildContext context,
  SessionController session,
  Sections sections,
  String id, {
  SecurityFindingsController? list,
}) async {
  var changed = false;
  await Navigator.of(context).push(
    MaterialPageRoute<void>(
      builder: (_) => SecurityFindingScreen(
        session: session,
        sections: sections,
        id: id,
        onChanged: () => changed = true,
      ),
    ),
  );
  if (!changed) return;
  final findings = sections.securityFindings;
  final exceptions = sections.securityExceptions;
  if (findings.loaded) await findings.refresh();
  if (exceptions.loaded) await exceptions.refresh();
  if (list != null && list != findings) await list.refresh();
}

/// The findings of one host, which its Security page opens.
class HostFindingsScreen extends StatefulWidget {
  const HostFindingsScreen({
    super.key,
    required this.session,
    required this.sections,
    required this.hostId,
    required this.hostName,
  });

  final SessionController session;
  final Sections sections;
  final String hostId;
  final String hostName;

  @override
  State<HostFindingsScreen> createState() => _HostFindingsScreenState();
}

class _HostFindingsScreenState extends State<HostFindingsScreen> {
  late final _c = SecurityFindingsController(
    widget.sections.client,
    hostId: widget.hostId,
  );

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(l.securityTabFindings)),
      body: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
            child: Text(
              l.securityOnlySubject(widget.hostName),
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ),
          Expanded(
            child: _FindingsBody(
              session: widget.session,
              sections: widget.sections,
              active: true,
              controller: _c,
            ),
          ),
        ],
      ),
    );
  }
}

/// The findings of one rule or one scanner, for a page that counted them.
class FindingsOfScreen extends StatefulWidget {
  const FindingsOfScreen({
    super.key,
    required this.session,
    required this.sections,
    required this.title,
    this.source = '',
    this.query = '',
    this.ruleId = '',
  });

  final SessionController session;
  final Sections sections;
  final String title;
  final String source;

  /// The id of one rule, exactly.
  final String ruleId;
  final String query;

  @override
  State<FindingsOfScreen> createState() => _FindingsOfScreenState();
}

class _FindingsOfScreenState extends State<FindingsOfScreen> {
  late final _c = SecurityFindingsController(widget.sections.client)
    ..source = widget.source
    ..ruleId = widget.ruleId
    ..query = widget.query;

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: Text(widget.title, overflow: TextOverflow.ellipsis)),
    body: _FindingsBody(
      session: widget.session,
      sections: widget.sections,
      active: true,
      controller: _c,
    ),
  );
}

/// One tab of the section. Public for the tabs that have a file of their own.
abstract class SecurityTabBody extends StatefulWidget {
  const SecurityTabBody({
    super.key,
    required this.session,
    required this.sections,
    required this.active,
  });

  final SessionController session;
  final Sections sections;
  final bool active;
}

/// Loads a tab the first time it is looked at, like every section.
abstract class SecurityTabState<W extends SecurityTabBody> extends State<W> {
  void loadIfNeeded();

  @override
  void initState() {
    super.initState();
    if (widget.active) _schedule();
  }

  @override
  void didUpdateWidget(W oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.active) _schedule();
  }

  void _schedule() => WidgetsBinding.instance.addPostFrameCallback((_) {
    if (mounted) loadIfNeeded();
  });
}

class _FindingsBody extends SecurityTabBody {
  const _FindingsBody({
    required super.session,
    required super.sections,
    required super.active,
    this.controller,
  });

  /// A list of its own, for a page about one host. Null is the section's.
  final SecurityFindingsController? controller;

  @override
  State<_FindingsBody> createState() => _FindingsBodyState();
}

class _FindingsBodyState extends SecurityTabState<_FindingsBody> {
  late final SecurityFindingsController _c =
      widget.controller ?? widget.sections.securityFindings;
  late final _search = TextEditingController(text: _c.query);

  @override
  void loadIfNeeded() {
    final c = _c;
    if (!c.loaded && !c.loadingFirst) c.refresh();
  }

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  Future<void> _filter() async {
    final c = _c;
    final picked = await showModalBottomSheet<_Filters>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      builder: (_) => _FilterSheet(
        initial: _Filters.of(c),
        sources: {
          ...?c.summary?.sources,
          if (c.source.isNotEmpty) c.source,
        }.toList(),
      ),
    );
    if (picked == null) return;
    c
      ..statuses = picked.statuses
      ..severities = picked.severities
      ..kind = picked.kind
      ..source = picked.source
      ..overdue = picked.overdue;
    await c.refresh();
  }

  Future<void> _attacks() async {
    var changed = false;
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => SecurityAttacksScreen(
          session: widget.session,
          sections: widget.sections,
          onChanged: () => changed = true,
        ),
      ),
    );
    if (changed) await _c.refresh();
  }

  void _toggle(String id) {
    if (_c.toggle(id)) return;
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: Text(L.of(context).securitySelectLimit(maxBulkFindings)),
      ),
    );
  }

  Future<void> _bulk(String status) async {
    final l = L.of(context);
    final messenger = ScaffoldMessenger.of(context);
    final c = _c;
    if (status == 'resolved' &&
        !await confirmSecurity(
          context,
          title: l.securityBulkResolveTitle(c.selected.length),
          body: l.securityBulkResolveBody,
          action: l.securityResolve,
        )) {
      return;
    }
    final r = await c.setStatus(status);
    if (r == null) return;
    messenger.showSnackBar(
      SnackBar(
        key: const Key('security-bulk-result'),
        duration: const Duration(seconds: 10),
        content: Text(
          r.skipped == 0
              ? l.securityBulkDone(r.changed)
              : l.securityBulkSkipped(r.changed, r.skipped),
        ),
        action: r.changed == 0
            ? null
            : SnackBarAction(
                label: l.securityBulkUndo,
                onPressed: () async {
                  if (!await c.undo(r)) return;
                  messenger.showSnackBar(
                    SnackBar(content: Text(l.securityBulkUndone(r.changed))),
                  );
                },
              ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = _c;

    return ListenableBuilder(
      listenable: c,
      builder: (context, _) => Column(
        children: [
          Expanded(
            child: ListScreen<SecurityFinding>(
              controller: c,
              baseUrl: widget.session.baseUrl ?? '',
              emptyTitle: c.notOffered
                  ? l.serverNotOffered
                  // A list that failed is not an empty one, and "no finding"
                  // is the last thing to say by mistake here.
                  : c.failure != null
                  ? l.securityNotLoaded
                  : l.securityEmpty,
              search: c.notOffered ? null : _controls(l, c),
              header: c.notOffered || c.summary == null
                  ? null
                  : Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        // The list of a host or a rule is a part.
                        if (widget.controller == null)
                          LearningNotice(
                            controller: widget.sections.securityLearning,
                            nothingFound: c.items.isEmpty,
                          ),
                        _Summary(controller: c),
                      ],
                    ),
              itemBuilder: (context, i) {
                final f = c.items[i];
                return _FindingCard(
                  finding: f,
                  selected: c.selected.contains(f.id),
                  onSelect: c.busy ? null : () => _toggle(f.id),
                  onOpen: () => openSecurityFinding(
                    context,
                    widget.session,
                    widget.sections,
                    f.id,
                    list: _c,
                  ),
                );
              },
            ),
          ),
          if (c.selected.isNotEmpty) _bulkBar(l, c),
        ],
      ),
    );
  }

  Widget _controls(L l, SecurityFindingsController c) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      SearchField(
        fieldKey: const Key('security-search'),
        controller: _search,
        hint: l.securitySearch,
        onSubmitted: (v) {
          c.query = v;
          c.refresh();
        },
      ),
      Row(
        children: [
          TextButton.icon(
            key: const Key('security-filters'),
            onPressed: _filter,
            icon: const Icon(Icons.filter_alt_outlined, size: 18),
            label: Text(l.securityFilters),
          ),
          const SizedBox(width: 8),
          Expanded(
            child: ListSortBar(
              controller: c,
              columns: securitySorts,
              label: (s) => securitySortLabel(l, s),
            ),
          ),
        ],
      ),
      // The list of a host or a rule is a part; attacks are about all.
      if (widget.controller == null)
        TextButton.icon(
          key: const Key('security-attacks'),
          onPressed: _attacks,
          icon: const Icon(Icons.hub_outlined, size: 18),
          label: Text(l.attacksTitle),
        ),
      Text(
        _inForce(l, c),
        key: const Key('security-filters-in-force'),
        style: Theme.of(context).textTheme.bodySmall?.copyWith(
          color: Theme.of(context).colorScheme.onSurfaceVariant,
        ),
      ),
    ],
  );

  /// The filters as a sentence: the list opens on a part of the findings, and
  /// that has to be readable without opening the sheet.
  String _inForce(L l, SecurityFindingsController c) => [
    c.statuses.isEmpty
        ? l.securityAllStatuses
        : [
            for (final s in securityStatuses)
              if (c.statuses.contains(s)) securityStatusLabel(l, s),
          ].join(', '),
    if (c.severities.isNotEmpty)
      [
        for (final s in securitySeverities)
          if (c.severities.contains(s)) securitySeverityLabel(l, s).$1,
      ].join(', '),
    if (c.kind.isNotEmpty) securityKindLabel(l, c.kind),
    if (c.source.isNotEmpty) securitySourceLabel(l, c.source),
    if (c.overdue) l.securityOverdue,
  ].join(' · ');

  Widget _bulkBar(L l, SecurityFindingsController c) => Material(
    key: const Key('security-bulk'),
    elevation: 4,
    child: Padding(
      padding: const EdgeInsets.fromLTRB(16, 6, 8, 6),
      child: Row(
        children: [
          Expanded(
            child: Wrap(
              spacing: 8,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                Text(l.securitySelected(c.selected.length)),
                TextButton(
                  key: const Key('security-bulk-acknowledge'),
                  onPressed: c.busy ? null : () => _bulk('acknowledged'),
                  child: Text(l.securityAcknowledge),
                ),
                TextButton(
                  key: const Key('security-bulk-resolve'),
                  onPressed: c.busy ? null : () => _bulk('resolved'),
                  child: Text(l.securityResolve),
                ),
              ],
            ),
          ),
          IconButton(
            key: const Key('security-bulk-clear'),
            tooltip: l.securityClearSelection,
            onPressed: c.busy ? null : c.clearSelection,
            icon: const Icon(Icons.close),
          ),
        ],
      ),
    ),
  );
}

/// Counts over all findings, and how many match the filters.
class _Summary extends StatelessWidget {
  const _Summary({required this.controller});

  final SecurityFindingsController controller;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final s = controller.summary!;
    return Padding(
      key: const Key('security-summary'),
      padding: const EdgeInsets.fromLTRB(4, 4, 4, 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              for (final x in securitySeverities)
                if ((s.bySeverity[x] ?? 0) > 0)
                  Tag(
                    label:
                        '${securitySeverityLabel(l, x).$1} ${s.bySeverity[x]}',
                    level: securitySeverityLabel(l, x).$2,
                  ),
              if (s.overdue > 0)
                Tag(
                  label: l.securityOverdueCount(s.overdue),
                  level: SeverityLevel.critical,
                ),
            ],
          ),
          const SizedBox(height: 6),
          Text(
            [
              for (final x in securityStatuses)
                '${securityStatusLabel(l, x)} ${s.byStatus[x] ?? 0}',
            ].join(' · '),
            style: Theme.of(context).textTheme.bodySmall,
          ),
          Text(
            l.securityMatching(controller.total),
            style: Theme.of(context).textTheme.bodySmall,
          ),
        ],
      ),
    );
  }
}

class _FindingCard extends StatelessWidget {
  const _FindingCard({
    required this.finding,
    required this.selected,
    required this.onSelect,
    required this.onOpen,
  });

  final SecurityFinding finding;
  final bool selected;
  final VoidCallback? onSelect;
  final VoidCallback onOpen;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final f = finding;
    final (severity, level) = securitySeverityLabel(l, f.severity.wire);
    final due = f.dueAt;
    final live =
        f.status == SecurityFindingStatus.open ||
        f.status == SecurityFindingStatus.acknowledged;

    return Card(
      key: Key('finding-${f.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Semantics(
            label: l.securitySelect,
            child: Checkbox(
              key: Key('finding-select-${f.id}'),
              value: selected,
              onChanged: onSelect == null ? null : (_) => onSelect!(),
            ),
          ),
          Expanded(
            child: InkWell(
              onTap: onOpen,
              child: Padding(
                padding: const EdgeInsets.fromLTRB(0, 12, 14, 12),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      findingTitle(f.title, l.localeName, ruleId: f.ruleId),
                      maxLines: 3,
                      overflow: TextOverflow.ellipsis,
                      style: theme.textTheme.titleSmall,
                    ),
                    Text(
                      [
                        subjectName(f.subject),
                        if (f.item.isNotEmpty) f.item,
                      ].join(' · '),
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                      style: muted,
                    ),
                    const SizedBox(height: 6),
                    Wrap(
                      spacing: 6,
                      runSpacing: 4,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: [
                        Tag(label: severity, level: level),
                        Tag(label: securityStatusLabel(l, f.status.wire)),
                        if (f.overdue)
                          Tag(
                            label: l.securityOverdue,
                            level: SeverityLevel.critical,
                          ),
                        if ((f.deployments ?? const []).isNotEmpty)
                          Tag(label: l.changeDuringDeployment),
                        if ((f.attackId ?? '').isNotEmpty)
                          Tag(label: l.attackOne),
                        if (f.assigneeEmail.isNotEmpty)
                          Tag(
                            label: f.assigneeEmail,
                            level: SeverityLevel.info,
                          ),
                      ],
                    ),
                    const SizedBox(height: 4),
                    Text(
                      [
                        '${l.securitySortLastSeen}: '
                            '${relativeTimeOf(l, f.lastSeenAt)}',
                        if (live && due != null)
                          '${l.securitySortDue}: ${relativeTimeOf(l, due)}',
                        if (f.exception != null)
                          l.securityExpiresOn(
                            relativeTimeOf(l, f.exception!.expiresAt),
                          ),
                      ].join(' · '),
                      style: muted,
                    ),
                  ],
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// What the filter sheet edits: a copy, so nothing is asked of the server
/// until the person is done picking.
class _Filters {
  _Filters({
    required this.statuses,
    required this.severities,
    required this.kind,
    required this.source,
    required this.overdue,
  });

  factory _Filters.of(SecurityFindingsController c) => _Filters(
    statuses: {...c.statuses},
    severities: {...c.severities},
    kind: c.kind,
    source: c.source,
    overdue: c.overdue,
  );

  factory _Filters.defaults() => _Filters(
    statuses: {...defaultSecurityStatuses},
    severities: {},
    kind: '',
    source: '',
    overdue: false,
  );

  final Set<String> statuses;
  final Set<String> severities;
  String kind;
  String source;
  bool overdue;
}

class _FilterSheet extends StatefulWidget {
  const _FilterSheet({required this.initial, required this.sources});

  final _Filters initial;
  final List<String> sources;

  @override
  State<_FilterSheet> createState() => _FilterSheetState();
}

class _FilterSheetState extends State<_FilterSheet> {
  late _Filters _f = widget.initial;

  Widget _group(String title, List<Widget> chips) => Padding(
    padding: const EdgeInsets.only(bottom: 12),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(title, style: Theme.of(context).textTheme.titleSmall),
        const SizedBox(height: 6),
        Wrap(spacing: 8, runSpacing: 4, children: chips),
      ],
    ),
  );

  Widget _many(String key, String label, Set<String> set, String value) =>
      FilterChip(
        key: Key(key),
        label: Text(label),
        selected: set.contains(value),
        onSelected: (on) =>
            setState(() => on ? set.add(value) : set.remove(value)),
      );

  Widget _one(String key, String label, bool selected, VoidCallback pick) =>
      ChoiceChip(
        key: Key(key),
        label: Text(label),
        selected: selected,
        onSelected: (_) => setState(pick),
      );

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        Flexible(
          child: SingleChildScrollView(
            padding: const EdgeInsets.fromLTRB(16, 16, 16, 0),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                _group(l.securityFilterStatus, [
                  for (final s in securityStatuses)
                    _many(
                      'security-status-$s',
                      securityStatusLabel(l, s),
                      _f.statuses,
                      s,
                    ),
                ]),
                _group(l.securitySortSeverity, [
                  for (final s in securitySeverities)
                    _many(
                      'security-severity-$s',
                      securitySeverityLabel(l, s).$1,
                      _f.severities,
                      s,
                    ),
                ]),
                _group(l.securityFilterKind, [
                  _one(
                    'security-kind-all',
                    l.securityAll,
                    _f.kind.isEmpty,
                    () => _f.kind = '',
                  ),
                  for (final k in securityKinds)
                    _one(
                      'security-kind-$k',
                      securityKindLabel(l, k),
                      _f.kind == k,
                      () => _f.kind = k,
                    ),
                ]),
                if (widget.sources.isNotEmpty)
                  _group(l.securityFilterSource, [
                    _one(
                      'security-source-all',
                      l.securityAll,
                      _f.source.isEmpty,
                      () => _f.source = '',
                    ),
                    for (final s in widget.sources)
                      _one(
                        'security-source-$s',
                        securitySourceLabel(l, s),
                        _f.source == s,
                        () => _f.source = s,
                      ),
                  ]),
                SwitchListTile(
                  key: const Key('security-overdue'),
                  contentPadding: EdgeInsets.zero,
                  title: Text(l.securityFilterOverdue),
                  value: _f.overdue,
                  onChanged: (v) => setState(() => _f.overdue = v),
                ),
              ],
            ),
          ),
        ),
        Padding(
          padding: const EdgeInsets.all(12),
          child: Row(
            mainAxisAlignment: MainAxisAlignment.end,
            children: [
              TextButton(
                key: const Key('security-filters-reset'),
                onPressed: () => setState(() => _f = _Filters.defaults()),
                child: Text(l.securityFiltersReset),
              ),
              const SizedBox(width: 8),
              FilledButton(
                key: const Key('security-filters-apply'),
                onPressed: () => Navigator.of(context).pop(_f),
                child: Text(l.securityFiltersApply),
              ),
            ],
          ),
        ),
      ],
    );
  }
}

class _ExceptionsBody extends SecurityTabBody {
  const _ExceptionsBody({
    required super.session,
    required super.sections,
    required super.active,
  });

  @override
  State<_ExceptionsBody> createState() => _ExceptionsBodyState();
}

class _ExceptionsBodyState extends SecurityTabState<_ExceptionsBody> {
  @override
  void loadIfNeeded() {
    final c = widget.sections.securityExceptions;
    if (!c.loaded && !c.loadingFirst) c.refresh();
  }

  void _show({required bool ended}) {
    final c = widget.sections.securityExceptions;
    if (c.ended == ended) return;
    c.ended = ended;
    c.refresh();
  }

  Future<void> _patterns() async {
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => ExceptionPatternsScreen(
          session: widget.session,
          sections: widget.sections,
        ),
      ),
    );
    // What a pattern accepts or gives back is in both lists.
    final findings = widget.sections.securityFindings;
    if (mounted) await widget.sections.securityExceptions.refresh();
    if (findings.loaded) await findings.refresh();
  }

  Future<void> _revoke(SecurityException e) async {
    if (!await confirmRevokeException(context)) return;
    final done = await widget.sections.securityExceptions.revoke(e.id);
    final findings = widget.sections.securityFindings;
    if (done && findings.loaded) await findings.refresh();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = widget.sections.securityExceptions;
    return ListenableBuilder(
      listenable: c,
      builder: (context, _) => ListScreen<SecurityException>(
        controller: c,
        baseUrl: widget.session.baseUrl ?? '',
        emptyTitle: c.notOffered
            ? l.serverNotOffered
            : c.failure != null
            ? l.securityNotLoaded
            : l.securityExceptionsEmpty,
        search: c.notOffered
            ? null
            : Align(
                alignment: Alignment.centerLeft,
                child: Wrap(
                  spacing: 8,
                  children: [
                    ChoiceChip(
                      key: const Key('security-exceptions-active'),
                      label: Text(l.securityExceptionsActive),
                      selected: !c.ended,
                      onSelected: (_) => _show(ended: false),
                    ),
                    ChoiceChip(
                      key: const Key('security-exceptions-ended'),
                      label: Text(l.securityExceptionsEnded),
                      selected: c.ended,
                      onSelected: (_) => _show(ended: true),
                    ),
                    ActionChip(
                      key: const Key('security-exception-patterns'),
                      avatar: const Icon(Icons.chevron_right, size: 18),
                      label: Text(l.exceptionPatternsTitle),
                      onPressed: _patterns,
                    ),
                  ],
                ),
              ),
        itemBuilder: (context, i) => _card(context, l, c, c.items[i]),
      ),
    );
  }

  Widget _card(
    BuildContext context,
    L l,
    SecurityExceptionsController c,
    SecurityException e,
  ) {
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final severity = e.findingSeverity ?? '';
    final subject = e.subject;
    // An exception whose time is up is past even before the server has
    // written its end down.
    final over = c.ended || e.endedAt != null;
    final reason = switch (e.endReason.wire) {
      'revoked' => l.securityEndRevoked,
      'replaced' => l.securityEndReplaced,
      _ => l.securityEndExpired,
    };

    return Card(
      key: Key('exception-${e.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 6),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              e.findingTitle == null
                  ? l.securityFinding
                  : findingTitle(e.findingTitle!, l.localeName),
              maxLines: 3,
              overflow: TextOverflow.ellipsis,
              style: theme.textTheme.titleSmall,
            ),
            if (subject != null) Text(subjectName(subject), style: muted),
            const SizedBox(height: 6),
            Wrap(
              spacing: 6,
              runSpacing: 4,
              children: [
                if (severity.isNotEmpty)
                  Tag(
                    label: securitySeverityLabel(l, severity).$1,
                    level: securitySeverityLabel(l, severity).$2,
                  ),
                if (over) Tag(label: reason),
              ],
            ),
            const SizedBox(height: 6),
            Text(e.reason, style: theme.textTheme.bodyMedium),
            const SizedBox(height: 4),
            Text(
              [
                l.securityOwnerIs(
                  e.ownerEmail.isEmpty ? l.securityOwnerGone : e.ownerEmail,
                ),
                over
                    ? l.securityEndedOn(
                        securityMoment(e.endedAt ?? e.expiresAt),
                      )
                    : l.securityExpiresOn(securityMoment(e.expiresAt)),
              ].join(' · '),
              style: muted,
            ),
            Wrap(
              children: [
                TextButton(
                  key: Key('exception-open-${e.id}'),
                  onPressed: () => openSecurityFinding(
                    context,
                    widget.session,
                    widget.sections,
                    e.findingId,
                  ),
                  child: Text(l.securityOpenFinding),
                ),
                if (!over)
                  TextButton(
                    key: Key('exception-revoke-${e.id}'),
                    onPressed: c.revoking != null ? null : () => _revoke(e),
                    child: Text(l.securityRevoke),
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class _RulesBody extends SecurityTabBody {
  const _RulesBody({
    required super.session,
    required super.sections,
    required super.active,
  });

  @override
  State<_RulesBody> createState() => _RulesBodyState();
}

class _RulesBodyState extends SecurityTabState<_RulesBody> {
  /// What a rule of one's own can read, so that a built-in one over it can be
  /// copied.
  static const _copyable = {
    '', 'process_creation', 'network_connection', 'file_event', //
    'database_activity',
  };

  bool get _mayWrite => can(widget.session.me?.role, 'security.write');

  Future<void> _edit({SecurityRule? rule, bool copy = false}) async {
    final c = widget.sections.securityRules;
    final saved = await editSecurityRule(
      context,
      widget.session,
      widget.sections.client,
      rule: rule,
      copy: copy,
      taken: [for (final r in c.value?.rules ?? const <SecurityRule>[]) r.id],
    );
    if (!saved || !mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(content: Text(L.of(context).securityRuleFormSaved)),
    );
    await c.refresh();
  }

  Future<void> _change(Future<void> Function() change) async {
    final (_, failed) = await attempt(change);
    if (!mounted) return;
    final text = failureText(
      context,
      failed,
      baseUrl: widget.session.baseUrl ?? '',
    );
    if (text != null) {
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
    }
    await Future.wait([
      widget.sections.securityRules.refresh(),
      widget.sections.securityLearning.refresh(),
    ]);
  }

  Future<void> _delete(SecurityRule r) async {
    final l = L.of(context);
    final sure = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        content: Text(l.ruleFormDeleteQuestion(r.title)),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: Text(l.cancel),
          ),
          TextButton(
            key: const Key('rule-delete-confirm'),
            onPressed: () => Navigator.of(context).pop(true),
            child: Text(l.ruleFormDelete),
          ),
        ],
      ),
    );
    if (sure == true) {
      await _change(() => widget.sections.client.deleteSecurityRule(r.id));
    }
  }

  void _findings(SecurityRule r, String title) => Navigator.of(context).push(
    MaterialPageRoute<void>(
      builder: (_) => FindingsOfScreen(
        session: widget.session,
        sections: widget.sections,
        title: title,
        ruleId: r.id,
      ),
    ),
  );

  @override
  void loadIfNeeded() {
    for (final c in <DetailController<Object?>>[
      widget.sections.securityRules,
      widget.sections.securityLearning,
    ]) {
      if (!c.loaded && !c.loadingFirst) c.refresh();
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = widget.sections.securityRules;
    final muted = Theme.of(context).textTheme.bodySmall?.copyWith(
      color: Theme.of(context).colorScheme.onSurfaceVariant,
    );
    return ListenableBuilder(
      listenable: Listenable.merge([c, widget.sections.securityLearning]),
      builder: (context, _) => DetailBody<SecurityRuleList>(
        controller: c,
        baseUrl: widget.session.baseUrl ?? '',
        builder: (context, v) => [
          Text(l.securityRulesHint, style: muted),
          if (_mayWrite)
            Padding(
              padding: const EdgeInsets.only(top: 12),
              child: FilledButton.icon(
                key: const Key('rule-new'),
                onPressed: _edit,
                icon: const Icon(Icons.add),
                label: Text(l.ruleFormNew),
              ),
            ),
          DetailSection(
            title: l.securityEvaluation,
            children: [
              for (final e in v.evaluation) ...[
                KeyValue(
                  name: switch (e.stream) {
                    SecurityRuleListEvaluationItemStream.builtin =>
                      l.securityStreamBuiltin,
                    SecurityRuleListEvaluationItemStream.custom =>
                      l.securityStreamCustom,
                    _ => e.stream.wire,
                  },
                  value: e.evaluatedTo == null
                      ? l.securityNotEvaluated
                      : l.securityEvaluatedTo(securityMoment(e.evaluatedTo!)),
                ),
                if (e.lastError.isNotEmpty)
                  Text(
                    e.lastError,
                    style: muted?.copyWith(
                      color: Theme.of(context).colorScheme.error,
                    ),
                  ),
              ],
            ],
          ),
          const SizedBox(height: 12),
          if (v.rules.isEmpty) Text(l.securityRulesEmpty),
          // Own rules first: they are the ones a person comes here to change.
          for (final own in const [true, false])
            for (final r in v.rules)
              if (r.builtin != own) _ruleCard(context, l, r),
        ],
      ),
    );
  }

  Widget _ruleCard(BuildContext context, L l, SecurityRule r) {
    final theme = Theme.of(context);
    final title =
        (r.builtin ? ruleText(r.id, 'title', l.localeName) : null) ?? r.title;
    return Card(
      key: Key('security-rule-${r.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Expanded(child: Text(title, style: theme.textTheme.titleSmall)),
                if (_mayWrite)
                  Semantics(
                    label: l.ruleFormToggle(title),
                    child: Switch(
                      key: Key('rule-enabled-${r.id}'),
                      value: r.enabled,
                      onChanged: (on) => _change(
                        () => widget.sections.client.enableSecurityRule(
                          r.id,
                          enabled: on,
                        ),
                      ),
                    ),
                  ),
              ],
            ),
            const SizedBox(height: 6),
            Wrap(
              spacing: 6,
              runSpacing: 4,
              children: [
                if (r.severity.isNotEmpty)
                  Tag(
                    label: securitySeverityLabel(l, r.severity).$1,
                    level: securitySeverityLabel(l, r.severity).$2,
                  ),
                Tag(
                  label: r.enabled ? l.securityRuleOn : l.securityRuleOff,
                  level: r.enabled ? SeverityLevel.good : SeverityLevel.unknown,
                ),
                if (r.builtin) Tag(label: l.securityRuleBuiltin),
                if (r.error.isNotEmpty)
                  Tag(
                    label: l.securityRuleError,
                    level: SeverityLevel.critical,
                  ),
                if (r.openFindings > 0)
                  ActionChip(
                    key: Key('rule-findings-${r.id}'),
                    label: Text(l.securityRuleOpen(r.openFindings)),
                    avatar: const Icon(Icons.arrow_forward, size: 16),
                    onPressed: () => _findings(r, title),
                  ),
                for (final id in attackTechniques(r.tags)) Tag(label: id),
              ],
            ),
            for (final x
                in widget.sections.securityLearning.value?.rules ??
                    const <SecurityLearningRulesItem>[])
              if (x.ruleId == r.id)
                Padding(
                  padding: const EdgeInsets.only(top: 6),
                  child: RuleLearning(rule: x),
                ),
            if ((r.category ?? '').isNotEmpty)
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: Text(
                  l.securityRuleReads(
                    securityRuleCategoryLabel(l, r.category!),
                  ),
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                ),
              ),
            if (r.error.isNotEmpty)
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: Text(
                  r.error,
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: theme.colorScheme.error,
                  ),
                ),
              ),
            if (_mayWrite)
              Wrap(
                spacing: 4,
                children: [
                  if (!r.builtin) ...[
                    TextButton(
                      key: Key('rule-edit-${r.id}'),
                      onPressed: () => _edit(rule: r),
                      child: Text(l.ruleFormEdit),
                    ),
                    TextButton(
                      key: Key('rule-delete-${r.id}'),
                      onPressed: () => _delete(r),
                      child: Text(l.ruleFormDelete),
                    ),
                  ] else if (_copyable.contains(r.category ?? ''))
                    TextButton(
                      key: Key('rule-copy-${r.id}'),
                      onPressed: () => _edit(rule: r, copy: true),
                      child: Text(l.ruleFormCopy),
                    ),
                ],
              ),
          ],
        ),
      ),
    );
  }
}

class _ScansBody extends SecurityTabBody {
  const _ScansBody({
    required super.session,
    required super.sections,
    required super.active,
  });

  @override
  State<_ScansBody> createState() => _ScansBodyState();
}

class _ScansBodyState extends SecurityTabState<_ScansBody> {
  @override
  void loadIfNeeded() {
    for (final c in <DetailController<Object?>>[
      widget.sections.securityScans,
      widget.sections.securityScanner,
      widget.sections.securityReviewSettings,
    ]) {
      if (!c.loaded && !c.loadingFirst) c.refresh();
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = widget.sections.securityScans;
    return ListenableBuilder(
      listenable: c,
      builder: (context, _) => DetailBody<List<SecurityScan>>(
        controller: c,
        baseUrl: widget.session.baseUrl ?? '',
        onRefresh: widget.sections.refreshSecurityScans,
        builder: (context, rows) => [
          ReviewStatus(
            controller: widget.sections.securityReviewSettings,
            session: widget.session,
            sections: widget.sections,
          ),
          ScannerStatus(
            controller: widget.sections.securityScanner,
            baseUrl: widget.session.baseUrl ?? '',
          ),
          ListTile(
            key: const Key('security-exposure'),
            contentPadding: EdgeInsets.zero,
            title: Text(l.exposureTitle),
            trailing: const Icon(Icons.chevron_right),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute<void>(
                builder: (_) => SecurityExposureScreen(
                  client: widget.session.client!,
                  baseUrl: widget.session.baseUrl ?? '',
                ),
              ),
            ),
          ),
          Text(
            l.securityScannerOthers,
            style: Theme.of(context).textTheme.titleMedium,
          ),
          Text(
            rows.isEmpty ? l.securityScansEmpty : l.securityScansHint,
            style: Theme.of(context).textTheme.bodySmall?.copyWith(
              color: Theme.of(context).colorScheme.onSurfaceVariant,
            ),
          ),
          const SizedBox(height: 8),
          for (final r in rows) _scanCard(context, l, r),
        ],
      ),
    );
  }

  Widget _scanCard(BuildContext context, L l, SecurityScan s) {
    final (status, level) = switch (s.lastStatus) {
      'complete' => (l.securityScanComplete, SeverityLevel.good),
      'partial' => (l.securityScanPartial, SeverityLevel.warning),
      'failed' => (l.securityScanFailed, SeverityLevel.critical),
      '' => (l.securityScanReceiving, SeverityLevel.unknown),
      _ => (s.lastStatus, SeverityLevel.unknown),
    };
    String at(DateTime? t) => t == null ? l.securityNever : securityMoment(t);

    return Card(
      key: Key('scan-${s.scanner}-${s.scope}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(s.scanner, style: Theme.of(context).textTheme.titleSmall),
            Text(s.scope, style: Theme.of(context).textTheme.bodySmall),
            const SizedBox(height: 6),
            Wrap(
              spacing: 6,
              runSpacing: 4,
              children: [
                Tag(label: status, level: level),
                if (s.overdue)
                  Tag(label: l.securityOverdue, level: SeverityLevel.critical),
              ],
            ),
            const SizedBox(height: 8),
            KeyValue(
              name: l.securityScanLastRun,
              value: at(s.lastFinishedAt ?? s.lastStartedAt),
            ),
            KeyValue(
              name: l.securityScanLastComplete,
              value: at(s.lastCompleteAt),
            ),
            if (s.nextDueAt != null)
              KeyValue(
                name: l.securityScanNext,
                value: securityMoment(s.nextDueAt!),
              ),
          ],
        ),
      ),
    );
  }
}

/// What openlog watches of each control. It never says "compliant": a control
/// also asks for things no telemetry shows.
class _ComplianceBody extends SecurityTabBody {
  const _ComplianceBody({
    required super.session,
    required super.sections,
    required super.active,
  });

  @override
  State<_ComplianceBody> createState() => _ComplianceBodyState();
}

class _ComplianceBodyState extends SecurityTabState<_ComplianceBody> {
  @override
  void loadIfNeeded() {
    final c = widget.sections.securityCompliance;
    if (!c.loaded && !c.loadingFirst) c.refresh();
  }

  String _text(BuildContext context, LocalizedText t) =>
      Localizations.localeOf(context).languageCode == 'tr' ? t.tr : t.en;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final c = widget.sections.securityCompliance;
    return ListenableBuilder(
      listenable: c,
      builder: (context, _) => DetailBody<SecurityCompliance>(
        controller: c,
        baseUrl: widget.session.baseUrl ?? '',
        builder: (context, data) => [
          Text(l.securityComplianceHint, style: muted),
          if (data.unmappedOpen > 0)
            Padding(
              padding: const EdgeInsets.only(top: 6),
              child: Text(
                l.securityComplianceUnmapped(data.unmappedOpen),
                style: muted,
              ),
            ),
          for (final f in data.frameworks) ...[
            const SizedBox(height: 16),
            Text(f.name, style: theme.textTheme.titleMedium),
            Text(
              l.securityComplianceListed(f.controls.length, f.total),
              style: muted,
            ),
            const SizedBox(height: 4),
            for (final x in f.controls) _control(context, l, f.id, x),
          ],
        ],
      ),
    );
  }

  /// What is open leads to it, as on the web.
  Widget _check(BuildContext context, ComplianceCheck check, Widget row) {
    if (check.open == 0) return row;
    final title = _text(context, check.title);
    final sources = check.sources ?? const [];
    final screen = switch (check.id) {
      'host_vulnerabilities' => Scaffold(
        appBar: AppBar(title: Text(L.of(context).navVulnerabilities)),
        body: VulnWorkBody(
          session: widget.session,
          sections: widget.sections,
          active: true,
        ),
      ),
      'app_libraries' => AppVulnerabilitiesScreen(
        session: widget.session,
        sections: widget.sections,
      ),
      final id when id.startsWith('rule:') => FindingsOfScreen(
        session: widget.session,
        sections: widget.sections,
        title: title,
        source: 'rules',
        query: id.substring(5),
      ),
      // A scan by its scanner, when it is only one.
      _ => FindingsOfScreen(
        session: widget.session,
        sections: widget.sections,
        title: title,
        source: sources.length == 1 ? sources.first : '',
      ),
    };
    return InkWell(
      key: Key('compliance-open-${check.id}'),
      onTap: () => Navigator.of(
        context,
      ).push(MaterialPageRoute<void>(builder: (_) => screen)),
      child: Row(
        children: [
          Expanded(child: row),
          const Icon(Icons.chevron_right, size: 18),
        ],
      ),
    );
  }

  Widget _control(
    BuildContext context,
    L l,
    String framework,
    ComplianceControl x,
  ) {
    final (status, level) = switch (x.status) {
      'no_open_findings' => (l.securityComplianceCovered, SeverityLevel.good),
      'open_findings' => (
        l.securityComplianceOpen(x.open),
        SeverityLevel.warning,
      ),
      _ => (l.securityComplianceNotMonitored, SeverityLevel.unknown),
    };
    return Card(
      key: Key('control-$framework-${x.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      clipBehavior: Clip.antiAlias,
      child: ExpansionTile(
        title: Text('${x.id}  ${_text(context, x.title)}'),
        subtitle: Padding(
          padding: const EdgeInsets.only(top: 4),
          child: Wrap(
            spacing: 6,
            runSpacing: 4,
            children: [
              Tag(label: status, level: level),
              if (x.accepted > 0)
                Tag(
                  label: l.securityComplianceAccepted(x.accepted),
                  level: SeverityLevel.unknown,
                ),
            ],
          ),
        ),
        childrenPadding: const EdgeInsets.fromLTRB(16, 0, 16, 12),
        children: [
          for (final check in x.checks)
            _check(
              context,
              check,
              KeyValue(
                name: _text(context, check.title),
                value: [
                  if (check.active)
                    l.securityComplianceWatching
                  else
                    switch (check.reason) {
                      'disabled' => l.securityComplianceDisabled,
                      'failing' => l.securityComplianceFailing,
                      'outdated' => l.securityComplianceOutdated,
                      _ => l.securityComplianceNoData,
                    },
                  if (check.open > 0) l.securityComplianceOpen(check.open),
                ].join(' · '),
              ),
            ),
        ],
      ),
    );
  }
}
