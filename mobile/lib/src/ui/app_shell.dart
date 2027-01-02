// The signed-in app: the web's sections, the web's order, behind the web's
// drawer.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../auto_refresh.dart';
import '../list_controller.dart';
import '../overview.dart';
import '../roles.dart';
import '../sections.dart';
import '../session.dart';
import '../storage/prefs.dart';
import '../time_range.dart';
import 'alerts_section.dart';
import 'anomalies_screen.dart';
import 'dashboards_screen.dart';
import 'databases_section.dart';
import 'edit_page.dart';
import 'logs_screen.dart';
import 'nav_drawer.dart';
import 'profiles_screen.dart';
import 'query_screen.dart';
import 'range_picker.dart';
import 'refresh_control.dart';
import 'add_data_screen.dart';
import 'containers_screen.dart';
import 'costs_screen.dart';
import 'fleet_screen.dart';
import 'host_screen.dart';
import 'host_changes_screen.dart';
import 'incident_screen.dart';
import 'infra_sort.dart';
import 'integrations_screen.dart';
import 'kubernetes_screen.dart';
import 'inventory_screen.dart';
import 'list_paging.dart';
import 'metrics_screen.dart';
import 'monitor_form_screens.dart';
import 'monitor_screens.dart';
import 'operator_screen.dart';
import 'overview_screen.dart';
import 'rum_screen.dart';
import 'security_attacks_screen.dart';
import 'security_finding_screen.dart';
import 'security_section.dart';
import 'service_screen.dart';
import 'step_up_sheet.dart';
import 'traces_screen.dart';
import 'vuln_work.dart';
import 'sections_screen.dart';
import 'services_screen.dart';
import 'support_banner.dart';
import 'synthetic_screen.dart';
import 'settings_screen.dart';

class AppShell extends StatefulWidget {
  const AppShell({
    super.key,
    required this.session,
    required this.sections,
    this.autoRefresh,
  });

  final SessionController session;
  final Sections sections;

  /// Injectable so a test does not need a platform channel to decide how
  /// often the shell asks again.
  final AutoRefreshController? autoRefresh;

  @override
  State<AppShell> createState() => _AppShellState();
}

class _AppShellState extends State<AppShell> with WidgetsBindingObserver {
  /// The app opens on the overview, as the web does. Asked by name rather
  /// than written as a number, which was wrong twice as sections were added.
  int _tab = navIndex(NavId.overview);

  /// Which tab of the alerts section is open, so the app bar's refresh
  /// button reloads that one rather than all six.
  int _alertsTab = 0;

  final _openGroups = <int>{};

  /// The tab the drawer asks the alerts section for.
  final _askAlertsTab = ValueNotifier<int?>(null);

  /// The page the overview asks the security section for.
  final _askSecurityPage = ValueNotifier<String?>(null);

  /// The same for the security section.
  String _securityTab = 'findings';

  late final AutoRefreshController _auto;
  late final AutoRefreshTimer _timer;

  /// True while a refresh this shell started is still running, so a tick
  /// does not pile a second request on the first. On a phone network the
  /// 5s interval is shorter than a slow answer often enough to matter.
  bool _refreshing = false;

  OperatorMe? _operator;
  bool _idpLogout = false;

  @override
  void initState() {
    super.initState();
    _whatElse();
    _auto = widget.autoRefresh ?? AutoRefreshController(prefs: SharedPrefs());
    _timer = AutoRefreshTimer(
      refresh: _refreshVisible,
      // A reload starts the list again from its first page, which would drop
      // findings somebody is still picking from the pages after it.
      busy: () =>
          _refreshing ||
          (navItems[_tab].permission == 'security.read' &&
              (widget.sections.securityFindings.selected.isNotEmpty ||
                  widget.sections.securityOutbound.selected.isNotEmpty)),
    );
    WidgetsBinding.instance.addObserver(this);
    // What needs the person to prove themselves again asks here, whatever page
    // is open above this one.
    widget.sections.client.onStepUp = () async =>
        mounted && await askStepUp(context, widget.session);
    widget.sections.overview.addListener(_withoutOverview);
    _auto.addListener(_retime);
    widget.sections.range.addListener(_retime);
    // What this device chose last time. The window is deliberately not
    // remembered; the interval is, as the web remembers it too.
    _auto.load();
  }

  @override
  void dispose() {
    _timer.stop();
    widget.sections.client.onStepUp = null;
    widget.sections.overview.removeListener(_withoutOverview);
    _askAlertsTab.dispose();
    _askSecurityPage.dispose();
    WidgetsBinding.instance.removeObserver(this);
    _auto.removeListener(_retime);
    widget.sections.range.removeListener(_retime);
    if (widget.autoRefresh == null) _auto.dispose();
    super.dispose();
  }

  /// An older server has no start page: the app opens on the incidents there,
  /// as it did before.
  void _withoutOverview() {
    if (widget.sections.overview.notOffered &&
        navItems[_tab].id == NavId.overview) {
      setState(() => _tab = navIndex(NavId.alerts));
    }
  }

  /// Opens what a line of the start page is about. The window of that page is
  /// what the next one shows, as the web's links do.
  void _openPlace(Place p) {
    final s = widget.sections;
    final session = widget.session;
    if (s.range.choose(TimeRange.preset(s.overview.range))) s.markRangeStale();
    void page(Widget screen) => Navigator.of(
      context,
    ).push(MaterialPageRoute<void>(builder: (_) => screen));
    void tab(NavId id) => setState(() => _tab = navIndex(id));
    void sorted<T>(PagedListController<T> list, NavId id) {
      if (p.sort.isNotEmpty && list.sort != p.sort) list.setSort(p.sort);
      tab(id);
    }

    void security(String name) {
      _askSecurityPage.value = name;
      tab(NavId.security);
    }

    final id = p.id;
    switch (p.kind) {
      case PlaceKind.incidents:
        if (id.isNotEmpty) {
          return page(
            IncidentScreen(
              session: session,
              sections: s,
              incidentId: id,
              ruleName: p.name,
            ),
          );
        }
        _askAlertsTab.value = 0;
        tab(NavId.alerts);
      case PlaceKind.anomalies:
        if (id.isNotEmpty) {
          return page(
            AnomalyScreen(session: session, sections: s, anomalyId: id),
          );
        }
        _askAlertsTab.value = alertsAnomaliesTab;
        tab(NavId.alerts);
      case PlaceKind.attacks:
        page(
          id.isEmpty
              ? SecurityAttacksScreen(session: session, sections: s)
              : SecurityAttackScreen(session: session, sections: s, id: id),
        );
      case PlaceKind.findings:
        if (id.isEmpty) return security('findings');
        page(SecurityFindingScreen(session: session, sections: s, id: id));
      case PlaceKind.sensors:
        security('sensors');
      case PlaceKind.report:
        security('report');
      case PlaceKind.hosts:
        if (id.isEmpty) return sorted(s.hosts, NavId.hosts);
        page(
          HostScreen(
            session: session,
            sections: s,
            hostId: id,
            hostName: p.name,
          ),
        );
      case PlaceKind.hostChanges:
        page(
          HostChangesScreen(
            session: session,
            sections: s,
            hostId: id,
            hostName: p.name,
          ),
        );
      case PlaceKind.containers:
        tab(NavId.containers);
      case PlaceKind.synthetics:
        if (id.isEmpty) return tab(NavId.synthetics);
        page(
          SyntheticScreen(session: session, sections: s, id: id, name: p.name),
        );
      case PlaceKind.jobs:
        if (id.isEmpty) return tab(NavId.jobs);
        page(JobScreen(session: session, sections: s, id: id, name: p.name));
      case PlaceKind.slos:
        if (id.isEmpty) return tab(NavId.slos);
        page(SloScreen(session: session, sections: s, id: id, name: p.name));
      case PlaceKind.services:
        if (id.isEmpty) return sorted(s.services, NavId.apm);
        page(ServiceScreen(session: session, sections: s, serviceName: id));
      case PlaceKind.errors:
        tab(NavId.apm);
      case PlaceKind.rum:
        tab(NavId.rum);
      case PlaceKind.fleet:
        tab(NavId.fleet);
      case PlaceKind.server:
        tab(NavId.settings);
      case PlaceKind.addData:
        tab(NavId.addData);
    }
  }

  /// What the drawer offers only to some: the operator console, and signing out
  /// at the identity provider. Without an answer neither is offered.
  Future<void> _whatElse() async {
    final client = widget.sections.client;
    if (widget.session.support != null) return;
    Future<T?> ask<T>(Future<T> Function() question) async {
      try {
        return await question();
      } on ApiException {
        return null; // an older server, or not for this person
      } on ApiUnreachable {
        return null;
      } on ApiShapeError {
        return null;
      }
    }

    final me = await ask(client.operatorMe);
    final sso = await ask(client.ssoSession);
    if (!mounted) return;
    setState(() {
      _operator = me;
      _idpLogout = (sso?.sso ?? false) && (sso?.idpLogout ?? false);
    });
  }

  Future<void> _signOutEverywhere() async {
    final messenger = ScaffoldMessenger.of(context);
    final l = L.of(context);
    final ended = await widget.session.signOutEverywhere();
    messenger.showSnackBar(
      SnackBar(
        content: Text(ended ? l.ssoLoginLogoutOk : l.ssoLoginLogoutPartial),
      ),
    );
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    _timer.setForeground(state == AppLifecycleState.resumed);
  }

  /// The interval or the window changed: start, stop or re-space the timer.
  void _retime() {
    final every = widget.sections.range.value.absolute ? null : _auto.everyMs;
    if (every == null) {
      _timer.stop();
    } else {
      _timer.start(every);
    }
  }

  /// Reloads the section on view, which is what the web's refresh does: the
  /// other twenty-two are marked stale when the window changes and ask
  /// again when they are looked at.
  Future<void> _refreshVisible() async {
    final refresh = _refreshers(widget.sections)[_tab];
    if (refresh == null || _refreshing) return;
    _refreshing = true;
    try {
      await refresh();
    } finally {
      _refreshing = false;
    }
  }

  Future<void> Function() _alertsRefresher(Sections s) => switch (_alertsTab) {
    1 => s.anomalies.refresh,
    alertsRulesTab => s.rules.refresh,
    3 => s.templates.refresh,
    4 => s.channels.refresh,
    5 => s.routes.refresh,
    6 => s.mutes.refresh,
    _ => s.alerts.refresh,
  };

  /// Lists only: a finding's own page is audited on every read, so no timer
  /// and no shared button may reload it.
  Future<void> Function() _securityRefresher(Sections s) =>
      switch (_securityTab) {
        'coverage' => s.securityCoverage.refresh,
        'exceptions' => s.securityExceptions.refresh,
        'sensors' => s.securitySensors.refresh,
        'outbound' => s.securityOutbound.refresh,
        'origin' => s.securityOrigin.refresh,
        'dmarc' => s.securityDmarc.refresh,
        'rules' => s.securityRules.refresh,
        'scans' => s.refreshSecurityScans,
        'compliance' => s.securityCompliance.refresh,
        'report' => s.securityReport.refresh,
        'blocks' => s.securityBlocks.refresh,
        'checks' => s.securityChecks.refresh,
        'learning' => s.securityLearning.refresh,
        'log' => s.securityLog.refresh,
        // Pages of their own, and no list to reload.
        'settings' => () async {},
        _ => s.securityFindings.refresh,
      };

  /// What the app bar's refresh reloads, in the drawer's order.
  List<Future<void> Function()?> _refreshers(Sections s) => [
    s.overview.refresh,
    s.onboarding.refresh,
    s.hosts.refresh,
    s.containers.refresh,
    s.costs.refresh,
    () => refreshKubernetes(s),
    s.integrations.refresh,
    s.services.refresh,
    s.rum.refresh,
    s.profiles.refresh,
    () => refreshDatabases(s),
    s.slos.refresh,
    s.synthetics.refresh,
    s.jobs.refresh,
    () => refreshVulnWork(s),
    _securityRefresher(s),
    s.logs.refresh,
    s.traces.refresh,
    s.metrics.refresh,
    null, // The console has nothing to refresh until a query is run.
    s.dashboards.refresh,
    s.inventory.refresh,
    s.fleet.refresh,
    _alertsRefresher(s),
    null, // Settings reads what the session already knows.
  ];

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final s = widget.sections;
    final session = widget.session;
    final refreshers = _refreshers(s);

    final titles = [
      l.overviewTitle,
      l.navAddData,
      l.navHosts,
      l.navContainers,
      l.navCosts,
      l.navKubernetes,
      l.navIntegrations,
      l.navApm,
      l.navRum,
      l.navProfiles,
      l.navDatabases,
      l.navSlos,
      l.navSynthetics,
      l.navJobs,
      l.navVulnerabilities,
      l.navSecurity,
      l.navLogs,
      l.navTraces,
      l.navMetrics,
      l.navQuery,
      l.navDashboards,
      l.navInventory,
      l.navFleet,
      l.alertsTitle,
      l.navSettings,
    ];

    return Scaffold(
      appBar: AppBar(
        title: Text(titles[_tab]),
        actions: [
          // The window every screen is about, as the web keeps it in the
          // top bar. Changing it is a different question, so what was
          // loaded for the old one is marked stale and the section on
          // view asks again.
          // The start page offers windows of its own.
          if (navItems[_tab].id != NavId.overview)
            RangeChip(
              controller: s.range,
              onPick: () {
                s.markRangeStale();
                _refreshVisible();
              },
            ),
          if (refreshers[_tab] != null)
            RefreshControl(
              auto: _auto,
              range: s.range,
              onRefreshNow: _refreshVisible,
              onInterval: _auto.choose,
            ),
        ],
      ),
      // The count in the drawer is of the alerts list, which is only as fresh
      // as its last load. Not on the section itself: a reload would take the
      // pages away that somebody is reading.
      onDrawerChanged: (open) {
        if (open && navItems[_tab].id != NavId.alerts) s.alerts.refresh();
      },
      drawer: ListenableBuilder(
        listenable: Listenable.merge([s.alerts, s.overview]),
        builder: (context, _) => NavDrawer(
          selected: _tab,
          overview: !s.overview.notOffered,
          opened: _openGroups,
          openIncidents: s.alerts.counts?.open ?? 0,
          alertRules: navItems[_tab].id == NavId.alerts && _alertsTab > 0,
          onAlertRules: () => setState(() {
            _tab = navIndex(NavId.alerts);
            _askAlertsTab.value = alertsRulesTab;
          }),
          onSelect: (i) => setState(() {
            _tab = i;
            if (navItems[i].id == NavId.alerts) _askAlertsTab.value = 0;
          }),
          onOperator: !(_operator?.operator ?? false)
              ? null
              : () => Navigator.of(context).push(
                  MaterialPageRoute<void>(
                    builder: (_) => OperatorScreen(
                      session: session,
                      client: s.client,
                      saasMode: _operator!.saasMode,
                    ),
                  ),
                ),
          onSignOutEverywhere: _idpLogout ? _signOutEverywhere : null,
          onSignOut: session.signOut,
          signOutEnabled: !session.busy,
          role: session.me?.role,
        ),
      ),
      // IndexedStack, not a switch: moving between sections must not reload
      // the list or lose where the person had scrolled to, which on an on-call
      // screen is the difference between checking two things and losing one.
      //
      // Every child is built, but each section loads the first time it is
      // looked at rather than when the app opens: building thirteen screens is
      // cheap, asking the server thirteen questions nobody has yet is not.
      body: Column(
        children: [
          SupportBanner(session: session, page: navItems[_tab].id),
          Expanded(
            child: IndexedStack(index: _tab, children: _bodies(session, s)),
          ),
        ],
      ),
    );
  }

  /// The bodies, in the drawer's order.
  ///
  /// Each one is told whether it is the visible tab by its own position in
  /// this list rather than by a number written next to it. Those numbers were
  /// here, and inserting Browser in the middle silently moved every section
  /// after it off its own index -- which does not crash, it just makes a
  /// section load when a different one is looked at.
  List<Widget> _bodies(SessionController session, Sections s) {
    final out = <Widget>[];
    void add(Widget Function(bool active) build) {
      final active = _tab == out.length;
      // A spinner nobody sees does not have to turn.
      out.add(TickerMode(enabled: active, child: build(active)));
    }

    add(
      (active) => OverviewBody(
        key: const Key('overview-body'),
        session: session,
        sections: s,
        active: active,
        onOpen: _openPlace,
      ),
    );
    add(
      (active) => AddDataBody(
        key: const Key('add-data-body'),
        session: session,
        onboarding: s.onboarding,
        active: active,
      ),
    );
    add(
      (active) => SectionBody(
        session: session,
        controller: s.hosts,
        searchKey: 'hosts-search',
        active: active,
        emptyTitle: (l) => l.hostsEmpty,
        sort: ListenableBuilder(
          listenable: s.hosts,
          builder: (context, _) => ListSortBar(
            controller: s.hosts,
            columns: hostSorts,
            label: (c) => infraSortLabel(L.of(context), c),
          ),
        ),
        footer: LoadMoreTile(controller: s.hosts),
        card: (context, h) => hostCard(
          context,
          h,
          onOpen: () => Navigator.of(context).push(
            MaterialPageRoute<void>(
              builder: (_) => HostScreen(
                session: session,
                sections: s,
                hostId: h.hostId,
                hostName: h.hostName.isEmpty ? h.hostId : h.hostName,
              ),
            ),
          ),
        ),
      ),
    );
    add(
      (active) => ContainersBody(
        key: const Key('containers-body'),
        session: session,
        sections: s,
        active: active,
      ),
    );
    add(
      (active) => CostsBody(
        key: const Key('costs-body'),
        session: session,
        costs: s.costs,
        sections: s,
        active: active,
      ),
    );
    add(
      (active) => KubernetesBody(
        key: const Key('k8s-body'),
        session: session,
        sections: s,
        active: active,
      ),
    );
    add(
      (active) =>
          IntegrationsBody(session: session, sections: s, active: active),
    );
    add(
      (_) => ServicesBody(session: session, sections: s, services: s.services),
    );
    add(
      (active) => RumBody(
        key: const Key('rum-body'),
        session: session,
        sections: s,
        active: active,
      ),
    );
    add(
      (active) => ProfilesBody(session: session, sections: s, active: active),
    );
    add(
      (active) => DatabasesBody(session: session, sections: s, active: active),
    );
    add(
      (active) => SectionBody(
        session: session,
        controller: s.slos,
        searchKey: 'slos-search',
        active: active,
        header: !atLeast(session.me?.role, Role.member)
            ? null
            : NewButton(
                key: const Key('slos-new'),
                label: L.of(context).sloNew,
                onPressed: () async {
                  final saved = await openMonitorForm(
                    context,
                    SloFormScreen(session: session, client: s.client),
                  );
                  if (saved) await s.slos.refresh();
                },
              ),
        emptyTitle: (l) => l.slosEmpty,
        card: (context, x) => sloCard(
          context,
          x,
          onOpen: () => Navigator.of(context).push(
            MaterialPageRoute<void>(
              builder: (_) => SloScreen(
                session: session,
                sections: s,
                id: x.id,
                name: x.name,
              ),
            ),
          ),
        ),
      ),
    );
    add(
      (active) => SectionBody(
        session: session,
        controller: s.synthetics,
        searchKey: 'synthetics-search',
        active: active,
        header: !atLeast(session.me?.role, Role.member)
            ? null
            : NewButton(
                key: const Key('synthetics-new'),
                label: L.of(context).syntheticNew,
                onPressed: () async {
                  final saved = await openMonitorForm(
                    context,
                    SyntheticFormScreen(session: session, client: s.client),
                  );
                  if (saved) await s.synthetics.refresh();
                },
              ),
        emptyTitle: (l) => l.syntheticsEmpty,
        card: (context, c) => syntheticCard(
          context,
          c,
          onOpen: () => Navigator.of(context).push(
            MaterialPageRoute<void>(
              builder: (_) => SyntheticScreen(
                session: session,
                sections: s,
                id: c.id,
                name: c.name,
              ),
            ),
          ),
        ),
      ),
    );
    add(
      (active) => SectionBody(
        session: session,
        controller: s.jobs,
        searchKey: 'jobs-search',
        active: active,
        header: !atLeast(session.me?.role, Role.member)
            ? null
            : NewButton(
                key: const Key('jobs-new'),
                label: L.of(context).jobNew,
                onPressed: () async {
                  final saved = await openMonitorForm(
                    context,
                    JobFormScreen(session: session, client: s.client),
                  );
                  if (saved) await s.jobs.refresh();
                },
              ),
        emptyTitle: (l) => l.jobsEmpty,
        card: (context, x) => jobCard(
          context,
          x,
          onOpen: () => Navigator.of(context).push(
            MaterialPageRoute<void>(
              builder: (_) => JobScreen(
                session: session,
                sections: s,
                id: x.id,
                name: x.name,
              ),
            ),
          ),
        ),
      ),
    );
    add(
      (active) => VulnWorkBody(session: session, sections: s, active: active),
    );
    add(
      (active) => SecuritySection(
        key: const Key('security-body'),
        session: session,
        sections: s,
        active: active,
        ask: _askSecurityPage,
        onTab: (i) => setState(() => _securityTab = i),
      ),
    );
    add(
      (_) => LogsBody(
        session: session,
        sections: s,
        logs: s.logs,
        patterns: s.logPatterns,
        volume: s.logVolume,
      ),
    );
    add((active) => TracesBody(session: session, sections: s, active: active));
    add((active) => MetricsBody(session: session, sections: s, active: active));
    add((_) => QueryBody(session: session, sections: s, query: s.query));
    add((_) => DashboardsBody(session: session, sections: s));
    add(
      (active) => InventoryBody(session: session, sections: s, active: active),
    );
    add((active) => FleetBody(session: session, sections: s, active: active));
    add(
      (active) => AlertsSection(
        session: session,
        sections: s,
        active: active,
        ask: _askAlertsTab,
        onTab: (i) => setState(() => _alertsTab = i),
      ),
    );
    add(
      (active) => SettingsBody(
        session: session,
        sessions: s.sessions,
        account: s.account,
        org: s.org,
        privacy: s.privacy,
        members: s.members,
        licenseKeys: s.licenseKeys,
        apiKeys: s.apiKeys,
        browserKeys: s.browserKeys,
        sourceMaps: s.sourceMaps,
        audit: s.audit,
        sampling: s.sampling,
        usage: s.usage,
        usageDetail: s.usageDetail,
        storage: s.storage,
        versionInfo: s.versionInfo,
        statusPage: s.statusPage,
        sso: s.sso,
        active: active,
      ),
    );
    return out;
  }
}
