// The vulnerabilities as work to do: a row is "update this package on these
// hosts", and what nobody can do anything about now is a number to open. The
// order and the commands are the server's, so both consoles say the same.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart' show VulnWaiting;
import '../api/schema.g.dart';
import '../infra_detail.dart';
import '../sections.dart';
import '../session.dart';
import 'app_libraries_screen.dart';
import 'detail_scaffold.dart';
import 'host_screen.dart';
import 'infra_sort.dart';
import 'list_paging.dart';
import 'list_scaffold.dart';
import 'log_detail_screen.dart' show copyToClipboard;
import 'monitor_screens.dart';
import 'oql_view.dart' show formatNumber;
import 'sections_screen.dart';
import 'severity.dart';
import 'theme.dart';
import 'vuln_catalog.dart';
import 'vuln_coverage.dart';

/// What a refresh of the section reloads: the CVEs, on a server that has no
/// list of work.
Future<void> refreshVulnWork(Sections s) =>
    s.vulnWork.notOffered ? s.vulnerabilities.refresh() : s.vulnWork.refresh();

String vulnWorkTitle(L l, VulnWork w) => switch (w.action) {
  VulnWorkAction.reboot => l.vulnActionReboot,
  VulnWorkAction.updateReboot => l.vulnActionUpdateReboot,
  VulnWorkAction.removeKernel => l.vulnActionRemoveKernel,
  VulnWorkAction.subscription => l.vulnActionSubscription(
    w.package,
    w.subscription,
  ),
  VulnWorkAction.noFix => l.vulnActionNoFix(w.package),
  VulnWorkAction.update => l.vulnActionUpdate(w.package),
  VulnWorkAction.remove => l.vulnActionRemove(_packages(w)),
  // An action of a newer server. Calling it an update could be the opposite
  // of what its commands do.
  VulnWorkAction.unknown => l.vulnActionOther(w.package),
};

/// The packages a row is about; an older server does not name them.
String _packages(VulnWork w) => shortList(
  w.packages == null || w.packages!.isEmpty ? [w.package] : w.packages!,
);

/// The first three of [names] and how many more there are.
String shortList(List<String> names) =>
    names.take(3).join(', ') +
    (names.length > 3 ? ' +${names.length - 3}' : '');

String _explain(L l, VulnWork w) {
  final from = w.versionFrom.isEmpty ? '–' : w.versionFrom;
  final to = w.versionTo.isEmpty ? '–' : w.versionTo;
  return switch (w.action) {
    VulnWorkAction.reboot => l.vulnExplainReboot(to, from),
    VulnWorkAction.updateReboot => l.vulnExplainUpdateReboot(from),
    VulnWorkAction.removeKernel => l.vulnExplainRemoveKernel,
    VulnWorkAction.subscription => l.vulnExplainSubscription(
      to,
      w.subscription,
      w.package,
    ),
    VulnWorkAction.noFix => l.vulnExplainNoFix(w.package),
    VulnWorkAction.update => l.vulnExplainUpdate(to),
    VulnWorkAction.remove => l.vulnExplainRemove(
      w.package,
      (w.droppedIn ?? '').isEmpty ? '–' : w.droppedIn!,
      _packages(w),
      from,
    ),
    VulnWorkAction.unknown => l.vulnExplainOther,
  };
}

/// Why the commands may change nothing, null for a reason this build has never
/// heard of.
String? _note(L l, VulnWorkNote n, String package) {
  final packages = shortList(n.packages);
  return switch (n.reason) {
    VulnBlocked.held => l.vulnNoteHeld(packages),
    VulnBlocked.notOffered =>
      n.version.isEmpty
          ? l.vulnNoteNotOffered(packages)
          : l.vulnNoteNotOfferedVersion(packages, n.version),
    VulnBlocked.othersFixed => l.vulnNoteOthersFixed(packages, package),
    VulnBlocked.dropped => l.vulnNoteDropped(packages),
    VulnBlocked.check => l.vulnNoteCheck,
    VulnBlocked.keptBack => l.vulnNoteKeptBack,
    VulnBlocked.empty || VulnBlocked.unknown => null,
  };
}

/// A command with a button to copy it.
class CommandBox extends StatelessWidget {
  const CommandBox(this.command, {super.key, this.label});

  final String command;

  /// What the command is for, for a screen that says it in other words.
  final String? label;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Padding(
      padding: const EdgeInsets.only(top: 10),
      child: Container(
        padding: const EdgeInsets.fromLTRB(12, 4, 4, 4),
        decoration: BoxDecoration(
          color: theme.colorScheme.surfaceContainerHighest,
          borderRadius: BorderRadius.circular(Radii.md),
        ),
        child: Row(
          children: [
            Expanded(
              child: SelectableText(
                command,
                style: mono(theme.textTheme.bodySmall),
              ),
            ),
            IconButton(
              tooltip: label ?? L.of(context).vulnWorkCopy,
              icon: const Icon(Icons.copy, size: 18),
              onPressed: () => copyToClipboard(context, command),
            ),
          ],
        ),
      ),
    );
  }
}

/// A note beside the commands. What was seen on a host stands out from general
/// advice.
class _WorkNote extends StatelessWidget {
  const _WorkNote({required this.note, required this.package});

  final VulnWorkNote note;
  final String package;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final text = _note(l, note, package);
    if (text == null) return const SizedBox.shrink();
    final seen = note.hosts > 0;
    return Padding(
      key: Key('vuln-note-${note.reason.wire}'),
      padding: const EdgeInsets.only(top: 14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            seen ? '${l.vulnNoteHosts(note.hosts)} · $text' : text,
            style: theme.textTheme.bodySmall?.copyWith(
              color: seen
                  ? severityTextColor(context, SeverityLevel.warning)
                  : theme.colorScheme.onSurfaceVariant,
            ),
          ),
          for (final command in note.commands) CommandBox(command),
        ],
      ),
    );
  }
}

(String, SeverityLevel) _reason(L l, VulnWorkReason r) => switch (r) {
  VulnWorkReason.exploited => (l.vulnExploitedYes, SeverityLevel.critical),
  VulnWorkReason.exposed => (l.vulnExposedYes, SeverityLevel.warning),
  _ => vulnSeverityLabel(l, VulnSeverity.fromJson(r.wire, 'reason')),
};

/// The three names of the list, as the web has them above it.
class _Links extends StatelessWidget {
  const _Links({required this.session, required this.sections});

  final SessionController session;
  final Sections sections;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    void push(Widget screen) => Navigator.of(
      context,
    ).push(MaterialPageRoute<void>(builder: (_) => screen));
    return Wrap(
      children: [
        TextButton.icon(
          key: const Key('open-vuln-cves'),
          onPressed: () =>
              push(VulnListScreen(session: session, sections: sections)),
          icon: const Icon(Icons.list, size: 16),
          label: Text(l.vulnAllCves),
        ),
        TextButton.icon(
          key: const Key('open-app-vulnerabilities'),
          onPressed: () => push(
            AppVulnerabilitiesScreen(session: session, sections: sections),
          ),
          icon: const Icon(Icons.widgets_outlined, size: 16),
          label: Text(l.appVulnsTitle),
        ),
      ],
    );
  }
}

class VulnWorkBody extends StatefulWidget {
  const VulnWorkBody({
    super.key,
    required this.session,
    required this.sections,
    required this.active,
  });

  final SessionController session;
  final Sections sections;
  final bool active;

  @override
  State<VulnWorkBody> createState() => _VulnWorkBodyState();
}

class _VulnWorkBodyState extends State<VulnWorkBody> {
  VulnWorkController get _c => widget.sections.vulnWork;

  @override
  void initState() {
    super.initState();
    _loadIfVisible();
  }

  @override
  void didUpdateWidget(VulnWorkBody old) {
    super.didUpdateWidget(old);
    _loadIfVisible();
  }

  void _loadIfVisible() {
    if (!widget.active || _c.loaded || _c.loadingFirst) return;
    WidgetsBinding.instance.addPostFrameCallback((_) => _c.refresh());
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    key: const Key('vuln-work-body'),
    listenable: _c,
    builder: (context, _) {
      if (_c.notOffered) {
        return VulnListBody(
          session: widget.session,
          sections: widget.sections,
          active: widget.active,
        );
      }
      return ListScreen<VulnWork>(
        controller: _c,
        baseUrl: widget.session.baseUrl ?? '',
        // The header says what an empty list means here.
        emptyTitle: '',
        header: _header(context),
        itemBuilder: (context, i) => Column(
          children: [
            VulnWorkCard(
              work: _c.items[i],
              session: widget.session,
              sections: widget.sections,
            ),
            if (i == _c.items.length - 1 && !_c.hasMore) _waiting(context),
          ],
        ),
      );
    },
  );

  Widget _header(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final coverage = _c.coverage;
    if (coverage == null) return const SizedBox.shrink();
    final synced = _c.catalog?.lastSyncedAt;
    final gaps = coverage.partial + coverage.notCovered > 0;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        _Links(session: widget.session, sections: widget.sections),
        Text(
          _c.total > 0
              ? l.vulnWorkCount(_c.total)
              : _c.nobodyLooked
              ? l.vulnWorkUnknown
              : gaps
              ? l.vulnWorkNoneChecked
              : l.vulnWorkNone,
          key: const Key('vuln-work-count'),
          style: theme.textTheme.titleMedium,
        ),
        Text(
          [
            l.vulnWorkChecked(coverage.covered + coverage.partial),
            if (synced != null)
              l.vulnCatalogSynced(
                formatNumber(_c.catalog!.vulnerabilities.toDouble()),
                _c.catalog!.ecosystems,
                relativeTimeOf(l, synced),
              ),
          ].join(' · '),
          style: muted,
        ),
        if (_c.catalog != null && synced == null)
          Text(
            l.vulnCatalogNever,
            style: theme.textTheme.bodySmall?.copyWith(
              color: severityTextColor(context, SeverityLevel.warning),
            ),
          ),
        CoverageSummaryNote(coverage: coverage),
        if (_c.total == 0) ...[
          if (!_c.nobodyLooked && _c.counts != null)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 8),
              child: Text(
                l.vulnWorkNoneHint(
                  formatNumber(_c.counts!.noFix.vulnerabilities.toDouble()),
                ),
              ),
            ),
          _waiting(context),
        ],
      ],
    );
  }

  Widget _waiting(BuildContext context) {
    final l = L.of(context);
    final counts = _c.counts;
    if (counts == null) return const SizedBox.shrink();
    return DetailSection(
      title: l.vulnWorkWaiting,
      children: [
        for (final (kind, count) in [
          (VulnWaiting.noFix, counts.noFix),
          (VulnWaiting.subscription, counts.subscription),
          (VulnWaiting.oldKernels, counts.oldKernels),
          (VulnWaiting.low, counts.low),
        ])
          if (count.work > 0)
            ListTile(
              key: Key('vuln-waiting-${kind.wire}'),
              contentPadding: const EdgeInsets.symmetric(horizontal: 4),
              title: Text(_waitingTitle(l, kind)),
              subtitle: Text(
                l.vulnWorkVulns(formatNumber(count.vulnerabilities.toDouble())),
              ),
              trailing: const Icon(Icons.chevron_right),
              onTap: () => Navigator.of(context).push(
                MaterialPageRoute<void>(
                  builder: (_) => VulnWaitingScreen(
                    session: widget.session,
                    sections: widget.sections,
                    kind: kind,
                  ),
                ),
              ),
            ),
      ],
    );
  }
}

String _waitingTitle(L l, VulnWaiting kind) => switch (kind) {
  VulnWaiting.subscription => l.vulnWaitingSubscription,
  VulnWaiting.oldKernels => l.vulnWaitingOldKernels,
  VulnWaiting.low => l.vulnWaitingLow,
  VulnWaiting.noFix => l.vulnWaitingNoFix,
};

/// One of the groups that are only counted on the section.
class VulnWaitingScreen extends StatefulWidget {
  const VulnWaitingScreen({
    super.key,
    required this.session,
    required this.sections,
    required this.kind,
  });

  final SessionController session;
  final Sections sections;
  final VulnWaiting kind;

  @override
  State<VulnWaitingScreen> createState() => _VulnWaitingScreenState();
}

class _VulnWaitingScreenState extends State<VulnWaitingScreen> {
  late final _c = VulnWorkController(
    widget.sections.client,
    waiting: widget.kind,
  );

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
    return Scaffold(
      appBar: AppBar(title: Text(_waitingTitle(l, widget.kind))),
      body: ListenableBuilder(
        listenable: _c,
        builder: (context, _) => ListScreen<VulnWork>(
          controller: _c,
          baseUrl: widget.session.baseUrl ?? '',
          emptyTitle: l.vulnWorkGone,
          header: Padding(
            padding: const EdgeInsets.only(bottom: 8),
            child: Text(switch (widget.kind) {
              VulnWaiting.subscription => l.vulnWaitingSubscriptionHint,
              VulnWaiting.oldKernels => l.vulnWaitingOldKernelsHint,
              VulnWaiting.low => l.vulnWaitingLowHint,
              VulnWaiting.noFix => l.vulnWaitingNoFixHint,
            }, style: Theme.of(context).textTheme.bodySmall),
          ),
          itemBuilder: (context, i) => VulnWorkCard(
            work: _c.items[i],
            session: widget.session,
            sections: widget.sections,
          ),
        ),
      ),
    );
  }
}

class VulnWorkCard extends StatelessWidget {
  const VulnWorkCard({
    super.key,
    required this.work,
    required this.session,
    required this.sections,
  });

  final VulnWork work;
  final SessionController session;
  final Sections sections;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final w = work;
    final (reason, level) = _reason(l, w.reason);
    final more = w.hosts - w.hostNames.take(2).length;
    return Card(
      key: Key('vuln-work-${w.id}'),
      margin: const EdgeInsets.symmetric(vertical: 4, horizontal: 4),
      child: InkWell(
        borderRadius: BorderRadius.circular(Radii.lg),
        onTap: () => Navigator.of(context).push(
          MaterialPageRoute<void>(
            builder: (_) =>
                VulnWorkScreen(session: session, sections: sections, work: w),
          ),
        ),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
          child: Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Wrap(
                      spacing: 8,
                      runSpacing: 4,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: [
                        Tag(label: reason, level: level),
                        Text(
                          l.vulnWorkVulns(
                            formatNumber(w.vulnerabilities.toDouble()),
                          ),
                          style: muted,
                        ),
                      ],
                    ),
                    const SizedBox(height: 4),
                    Text(
                      vulnWorkTitle(l, w),
                      style: theme.textTheme.titleSmall,
                    ),
                    Text(
                      '${w.hostNames.take(2).join(', ')}'
                      '${more > 0 ? ' +$more' : ''}',
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: muted,
                    ),
                  ],
                ),
              ),
              const Icon(Icons.chevron_right, size: 18),
            ],
          ),
        ),
      ),
    );
  }
}

/// The row opened: what to run, where, and which vulnerabilities it closes.
class VulnWorkScreen extends StatefulWidget {
  const VulnWorkScreen({
    super.key,
    required this.session,
    required this.sections,
    required this.work,
  });

  final SessionController session;
  final Sections sections;
  final VulnWork work;

  @override
  State<VulnWorkScreen> createState() => _VulnWorkScreenState();
}

class _VulnWorkScreenState extends State<VulnWorkScreen> {
  late final _c = VulnWorkItemController(
    widget.sections.client,
    widget.work.id,
  );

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

  void _push(Widget screen) => Navigator.of(
    context,
  ).push(MaterialPageRoute<void>(builder: (_) => screen));

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    return ListenableBuilder(
      listenable: _c,
      builder: (context, _) => DetailScreen<VulnWorkDetail>(
        controller: _c,
        baseUrl: widget.session.baseUrl ?? '',
        title: vulnWorkTitle(l, widget.work),
        builder: (context, d) => [
          Text(_explain(l, d.work)),
          for (final command in d.work.commands) CommandBox(command),
          if (d.work.commands.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 6),
              child: Text(l.vulnWorkNeverRuns, style: muted),
            ),
          for (final n in d.work.notes ?? const <VulnWorkNote>[])
            _WorkNote(note: n, package: d.work.package),
          DetailSection(
            title: l.vulnCoverageHosts(d.work.hosts),
            children: [
              for (final h in d.hosts)
                ListTile(
                  contentPadding: EdgeInsets.zero,
                  dense: true,
                  title: Text(h.hostName.isEmpty ? h.hostId : h.hostName),
                  subtitle: Text(
                    [
                      h.fixedIn.isEmpty
                          ? h.version
                          : '${h.version} → ${h.fixedIn}',
                      if (d.work.action != VulnWorkAction.remove)
                        ?blockedNote(l, h.blocked, null),
                      if (h.evidence.isNotEmpty) h.evidence,
                    ].join('\n'),
                  ),
                  trailing: const Icon(Icons.chevron_right, size: 18),
                  onTap: () => _push(
                    HostScreen(
                      session: widget.session,
                      sections: widget.sections,
                      hostId: h.hostId,
                      hostName: h.hostName.isEmpty ? h.hostId : h.hostName,
                    ),
                  ),
                ),
            ],
          ),
          DetailSection(
            title: l.vulnWorkVulns(
              formatNumber(d.work.vulnerabilities.toDouble()),
            ),
            children: [
              for (final v in d.vulnerabilities)
                ListTile(
                  contentPadding: EdgeInsets.zero,
                  dense: true,
                  title: Wrap(
                    spacing: 6,
                    runSpacing: 4,
                    crossAxisAlignment: WrapCrossAlignment.center,
                    children: [
                      Text(v.cve.isEmpty ? v.vulnId : v.cve),
                      () {
                        final (label, level) = vulnSeverityLabel(l, v.severity);
                        return Tag(
                          label: v.score > 0
                              ? '$label ${formatScore(v.score)}'
                              : label,
                          level: level,
                        );
                      }(),
                      if (v.exploited == VulnAnswer.yes)
                        Tag(
                          label: l.vulnExploitedYes,
                          level: SeverityLevel.critical,
                        ),
                    ],
                  ),
                  subtitle: v.summary.isEmpty
                      ? null
                      : Text(
                          v.summary,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                        ),
                  onTap: () => _push(
                    VulnerabilityScreen(
                      session: widget.session,
                      sections: widget.sections,
                      id: v.vulnId,
                    ),
                  ),
                ),
              if (d.work.vulnerabilities > d.vulnerabilities.length)
                TextButton(
                  onPressed: () => _push(
                    VulnListScreen(
                      session: widget.session,
                      sections: widget.sections,
                      query: d.work.package == 'kernel'
                          ? 'linux'
                          : d.work.package,
                    ),
                  ),
                  child: Text(l.vulnAllCves),
                ),
            ],
          ),
        ],
      ),
    );
  }
}

/// Every open CVE, one row each.
class VulnListScreen extends StatefulWidget {
  const VulnListScreen({
    super.key,
    required this.session,
    required this.sections,
    this.query,
  });

  final SessionController session;
  final Sections sections;

  /// What to search for when it opens; null keeps what was searched last.
  final String? query;

  @override
  State<VulnListScreen> createState() => _VulnListScreenState();
}

class _VulnListScreenState extends State<VulnListScreen> {
  @override
  void initState() {
    super.initState();
    final c = widget.sections.vulnerabilities;
    final query = widget.query;
    if (query == null || query == c.query) return;
    c.query = query;
    if (c.loaded) {
      WidgetsBinding.instance.addPostFrameCallback((_) => c.refresh());
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: Text(L.of(context).vulnAllCves)),
    body: VulnListBody(
      session: widget.session,
      sections: widget.sections,
      active: true,
      links: false,
    ),
  );
}

class VulnListBody extends StatelessWidget {
  const VulnListBody({
    super.key,
    required this.session,
    required this.sections,
    required this.active,
    this.links = true,
  });

  final SessionController session;
  final Sections sections;
  final bool active;

  /// Whether the libraries are offered here, for want of a list of work.
  final bool links;

  @override
  Widget build(BuildContext context) {
    final c = sections.vulnerabilities;
    return SectionBody<VulnGroup>(
      session: session,
      controller: c,
      searchKey: 'vulnerabilities-search',
      searchHint: (l) => l.vulnSearch,
      active: active,
      emptyTitle: (l) => l.vulnerabilitiesEmpty,
      sort: ListenableBuilder(
        listenable: c,
        builder: (context, _) => ListSortBar(
          controller: c,
          columns: vulnerabilitySorts,
          label: (s) => infraSortLabel(L.of(context), s),
        ),
      ),
      footer: LoadMoreTile(controller: c),
      // Above the findings: an empty list here means three different things
      // and only the catalog says which.
      header: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (links)
            TextButton.icon(
              key: const Key('open-app-vulnerabilities'),
              onPressed: () => Navigator.of(context).push(
                MaterialPageRoute<void>(
                  builder: (_) => AppVulnerabilitiesScreen(
                    session: session,
                    sections: sections,
                  ),
                ),
              ),
              icon: const Icon(Icons.widgets_outlined, size: 16),
              label: Text(L.of(context).appVulnsTitle),
            ),
          VulnSeverityFilter(controller: c),
          VulnCatalogNote(controller: c),
        ],
      ),
      card: (context, x) => vulnCard(
        context,
        x,
        onOpen: () => Navigator.of(context).push(
          MaterialPageRoute<void>(
            builder: (_) => VulnerabilityScreen(
              session: session,
              sections: sections,
              id: x.vulnId,
            ),
          ),
        ),
      ),
    );
  }
}
