// Libraries of applications and their known vulnerabilities. Names and versions
// are what an agent sent, so they are only ever shown as text.
import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart' as launcher;

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../app_libraries.dart';
import '../infra_detail.dart';
import '../sections.dart';
import '../session.dart';
import 'infra_sort.dart';
import 'list_paging.dart';
import 'list_scaffold.dart';
import 'monitor_screens.dart' show vulnSeverityLabel;
import 'service_screen.dart';
import 'severity.dart';
import 'theme.dart';
import 'vuln_priority.dart';

/// Every application's vulnerable libraries.
class AppVulnerabilitiesScreen extends StatefulWidget {
  const AppVulnerabilitiesScreen({
    super.key,
    required this.session,
    required this.sections,
  });

  final SessionController session;
  final Sections sections;

  @override
  State<AppVulnerabilitiesScreen> createState() =>
      _AppVulnerabilitiesScreenState();
}

class _AppVulnerabilitiesScreenState extends State<AppVulnerabilitiesScreen> {
  late final _c = widget.sections.appVulnerabilities();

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
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(
      title: Text(L.of(context).appVulnsTitle, overflow: TextOverflow.ellipsis),
    ),
    body: AppVulnerabilityList(
      session: widget.session,
      controller: _c,
      onOpenService: (v) => Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (_) => ServiceScreen(
            session: widget.session,
            sections: widget.sections,
            serviceName: v.service,
          ),
        ),
      ),
    ),
  );
}

class AppVulnerabilityList extends StatelessWidget {
  const AppVulnerabilityList({
    super.key,
    required this.session,
    required this.controller,
    this.onOpenService,
    this.header,
  });

  final SessionController session;
  final AppVulnerabilitiesController controller;
  final void Function(ServiceVuln)? onOpenService;
  final Widget? header;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) => ListScreen<ServiceVuln>(
        controller: controller,
        baseUrl: session.baseUrl ?? '',
        emptyTitle: controller.notOffered
            ? l.serverNotOffered
            : '${l.appVulnsEmpty}\n${l.appVulnsEmptyHint}',
        header: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            ?header,
            _severities(l),
            ListSortBar(
              controller: controller,
              columns: [...appVulnSorts, if (onOpenService != null) 'service'],
              label: (s) => infraSortLabel(l, s),
            ),
            Text(
              l.appVulnsHint,
              style: Theme.of(context).textTheme.bodySmall?.copyWith(
                color: Theme.of(context).colorScheme.onSurfaceVariant,
              ),
            ),
          ],
        ),
        footer: LoadMoreTile(controller: controller),
        itemBuilder: (context, i) => AppVulnerabilityCard(
          vuln: controller.items[i],
          onOpenService: onOpenService,
        ),
      ),
    );
  }

  Widget _severities(L l) {
    final counts = controller.severityCounts;
    return Wrap(
      spacing: 6,
      runSpacing: 4,
      children: [
        ChoiceChip(
          key: const Key('app-vuln-severity-all'),
          label: Text(l.vulnFilterAll(counts.values.fold(0, (a, b) => a + b))),
          selected: controller.severity.isEmpty,
          onSelected: (_) => controller.pick(''),
        ),
        for (final s in vulnSeverities)
          ChoiceChip(
            key: Key('app-vuln-severity-$s'),
            label: Text(
              '${vulnSeverityLabel(l, VulnSeverity.fromJson(s, 'severity')).$1} '
              '${counts[s] ?? 0}',
            ),
            selected: controller.severity == s,
            onSelected: (_) => controller.pick(s),
          ),
      ],
    );
  }
}

class AppVulnerabilityCard extends StatelessWidget {
  const AppVulnerabilityCard({
    super.key,
    required this.vuln,
    this.onOpenService,
  });

  final ServiceVuln vuln;
  final void Function(ServiceVuln)? onOpenService;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final v = vuln;
    final (severity, level) = vulnSeverityLabel(l, v.severity);
    final where = [
      v.service,
      v.namespace,
      v.environment,
    ].where((s) => s.isNotEmpty).join(' · ');
    return Card(
      key: Key('app-vuln-${v.service}-${v.package}-${v.vulnId}'),
      margin: const EdgeInsets.symmetric(vertical: 6, horizontal: 4),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(v.package, style: theme.textTheme.titleSmall),
            Text(libraryUpgradeText(v), style: mono(theme.textTheme.bodySmall)),
            if (v.fixedIn.isEmpty) Text(l.appVulnsNoFix, style: muted),
            const SizedBox(height: 6),
            Wrap(
              spacing: 6,
              runSpacing: 4,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                Tag(label: severity, level: level),
                exploitedTag(l, v.exploited),
                if (v.ransomware)
                  Tag(label: l.vulnRansomware, level: SeverityLevel.critical),
                v.loaded == 'yes'
                    ? Tag(label: l.appVulnsLoaded, level: SeverityLevel.warning)
                    : Tag(label: l.appVulnsInstalled),
                Text('CVSS ${formatScore(v.score)}', style: muted),
                if (v.epss != null)
                  Text('EPSS ${formatEpss(v.epss)}', style: muted),
              ],
            ),
            if (v.summary.isNotEmpty)
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: Text(v.summary, style: muted),
              ),
            Wrap(
              spacing: 8,
              children: [
                TextButton(
                  onPressed: () => launcher.launchUrl(
                    osvLink(v.vulnId),
                    mode: launcher.LaunchMode.externalApplication,
                  ),
                  child: Text(advisoryLabel(v.vulnId, v.cve)),
                ),
                if (onOpenService != null)
                  TextButton(
                    onPressed: () => onOpenService!(v),
                    child: Text(where),
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

/// The Libraries tab of a service: what is wrong, or everything it runs with.
class ServiceLibrariesTab extends StatefulWidget {
  const ServiceLibrariesTab({
    super.key,
    required this.session,
    required this.packages,
    required this.vulnerabilities,
  });

  final SessionController session;
  final ServicePackagesController packages;
  final AppVulnerabilitiesController vulnerabilities;

  @override
  State<ServiceLibrariesTab> createState() => _ServiceLibrariesTabState();
}

class _ServiceLibrariesTabState extends State<ServiceLibrariesTab> {
  final _search = TextEditingController();
  bool _all = false;

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: widget.packages,
    builder: (context, _) {
      final l = L.of(context);
      final c = widget.packages;
      final header = Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SegmentedButton<bool>(
            key: const Key('libraries-view'),
            segments: [
              ButtonSegment(value: false, label: Text(l.librariesVulnerable)),
              ButtonSegment(value: true, label: Text(l.librariesAll)),
            ],
            selected: {_all},
            onSelectionChanged: (s) => setState(() => _all = s.first),
          ),
          const SizedBox(height: 8),
          ..._notes(context, l, c),
        ],
      );
      // A service that never said what it runs with has nothing to show in
      // either view, and "no vulnerable library" would be a false comfort.
      final silent =
          c.loaded && c.failure == null && !c.notOffered && c.reports.isEmpty;
      if (!_all && !silent) {
        return AppVulnerabilityList(
          session: widget.session,
          controller: widget.vulnerabilities,
          header: header,
        );
      }
      return ListScreen<ServicePackage>(
        controller: c,
        baseUrl: widget.session.baseUrl ?? '',
        emptyTitle: c.notOffered
            ? l.serverNotOffered
            : silent
            ? '${l.librariesNone}\n${l.librariesNoneHint}'
            : l.librariesNoMatch,
        header: silent || c.notOffered
            ? null
            : Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  header,
                  TextField(
                    key: const Key('libraries-search'),
                    controller: _search,
                    textInputAction: TextInputAction.search,
                    onSubmitted: c.search,
                    decoration: InputDecoration(
                      hintText: l.librariesSearch,
                      prefixIcon: const Icon(Icons.search),
                      border: const OutlineInputBorder(),
                      isDense: true,
                    ),
                  ),
                  ListSortBar(
                    controller: c,
                    columns: servicePackageSorts,
                    label: (s) => infraSortLabel(l, s),
                  ),
                ],
              ),
        footer: LoadMoreTile(controller: c),
        itemBuilder: (context, i) => _package(context, l, c.items[i]),
      );
    },
  );

  List<Widget> _notes(BuildContext context, L l, ServicePackagesController c) {
    final muted = Theme.of(context).textTheme.bodySmall?.copyWith(
      color: Theme.of(context).colorScheme.onSurfaceVariant,
    );
    final unmatched = {
      for (final r in c.reports)
        if (!r.matched) r.ecosystem,
    };
    return [
      if (c.reports.isNotEmpty)
        Text(
          l.librariesReported(
            c.reports.length,
            relativeTimeOf(l, c.reports.first.reportedAt),
          ),
          style: muted,
        ),
      if (c.reports.any((r) => r.truncated))
        Text(l.librariesTruncated, style: muted),
      if (unmatched.isNotEmpty)
        Text(l.librariesUnmatched(unmatched.join(', ')), style: muted),
    ];
  }

  Widget _package(BuildContext context, L l, ServicePackage p) {
    final theme = Theme.of(context);
    return ListTile(
      key: Key('library-${p.ecosystem}-${p.name}'),
      dense: true,
      title: Text(p.name),
      subtitle: Text(
        '${p.versions.join(', ')} · ${p.ecosystem} · ${l.librariesHosts(p.hosts)}',
        style: mono(theme.textTheme.bodySmall),
      ),
      trailing: p.vulnerabilities == 0
          ? null
          : Tag(
              label: '${p.vulnerabilities}',
              level: vulnSeverityLabel(
                l,
                VulnSeverity.fromJson(p.severity, 'severity'),
              ).$2,
            ),
    );
  }
}
