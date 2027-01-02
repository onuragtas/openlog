// The web's sidebar, as a phone drawer.
//
// The web collapses the same menu into a left Sheet below `lg`, so this is not
// a mobile-only invention: it is the same nine entries, the same order and the
// same labels.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart' show Role;
import '../roles.dart';
import 'severity.dart';
import 'theme.dart';

/// Every screen the app has, by name: what the shell keeps its lists in step
/// with is the order of [navItems], and nobody should write that as a number.
enum NavId {
  overview,
  addData,
  hosts,
  containers,
  costs,
  kubernetes,
  integrations,
  apm,
  rum,
  profiles,
  databases,
  slos,
  synthetics,
  jobs,
  vulnerabilities,
  security,
  logs,
  traces,
  metrics,
  query,
  dashboards,
  inventory,
  fleet,
  alerts,
  settings,
}

/// One destination.
class NavItem {
  const NavItem(this.id, this.icon, this.label, {this.permission});

  final NavId id;
  final IconData icon;
  final String Function(L) label;

  /// What a role has to be allowed for the entry to be listed. Null is
  /// everybody. The entry keeps its place in [navItems] either way, so the
  /// shell's lists stay in step whoever is signed in.
  final String? permission;
}

/// The shell's screens, in the order it builds them. What the drawer shows,
/// and where, is [navTree].
final navItems = <NavItem>[
  NavItem(NavId.overview, Icons.speed_outlined, (l) => l.navOverview),
  NavItem(NavId.addData, Icons.add_circle_outline, (l) => l.navAddData),
  NavItem(NavId.hosts, Icons.dns_outlined, (l) => l.navHosts),
  NavItem(NavId.containers, Icons.inventory_2_outlined, (l) => l.navContainers),
  NavItem(
    NavId.costs,
    Icons.account_balance_wallet_outlined,
    (l) => l.navCosts,
  ),
  NavItem(NavId.kubernetes, Icons.hub_outlined, (l) => l.navKubernetes),
  NavItem(NavId.integrations, Icons.power_outlined, (l) => l.navIntegrations),
  NavItem(NavId.apm, Icons.monitor_heart_outlined, (l) => l.navApm),
  NavItem(NavId.rum, Icons.devices_outlined, (l) => l.navRum),
  NavItem(
    NavId.profiles,
    Icons.local_fire_department_outlined,
    (l) => l.navProfiles,
  ),
  NavItem(NavId.databases, Icons.storage_outlined, (l) => l.navDatabases),
  NavItem(NavId.slos, Icons.track_changes_outlined, (l) => l.navSlos),
  NavItem(NavId.synthetics, Icons.radar_outlined, (l) => l.navSynthetics),
  NavItem(NavId.jobs, Icons.event_repeat_outlined, (l) => l.navJobs),
  NavItem(
    NavId.vulnerabilities,
    Icons.gpp_maybe_outlined,
    (l) => l.navVulnerabilities,
  ),
  NavItem(
    NavId.security,
    Icons.security_outlined,
    (l) => l.navFindings,
    permission: 'security.read',
  ),
  NavItem(NavId.logs, Icons.article_outlined, (l) => l.navLogs),
  NavItem(NavId.traces, Icons.account_tree_outlined, (l) => l.navTraces),
  NavItem(NavId.metrics, Icons.show_chart_outlined, (l) => l.navMetrics),
  NavItem(NavId.query, Icons.manage_search_outlined, (l) => l.navQuery),
  NavItem(NavId.dashboards, Icons.dashboard_outlined, (l) => l.navDashboards),
  NavItem(NavId.inventory, Icons.inventory_outlined, (l) => l.navInventory),
  NavItem(NavId.fleet, Icons.rocket_launch_outlined, (l) => l.navFleet),
  NavItem(NavId.alerts, Icons.notifications_outlined, (l) => l.navIncidents),
  NavItem(NavId.settings, Icons.settings_outlined, (l) => l.navSettings),
];

int navIndex(NavId id) => navItems.indexWhere((i) => i.id == id);

/// A line of the drawer: a screen of its own, or a group of them.
class NavNode {
  const NavNode.item(NavId this.id) : icon = null, label = null, ids = const [];
  const NavNode.group(
    IconData this.icon,
    String Function(L) this.label,
    this.ids,
  ) : id = null;

  final NavId? id;
  final IconData? icon;
  final String Function(L)? label;
  final List<NavId> ids;
}

/// The web's nine entries (web/src/lib/nav.ts), in its order. Adding data has
/// no button in an app bar here, so it is listed with what is set up once.
final navTree = <NavNode>[
  const NavNode.item(NavId.overview),
  const NavNode.item(NavId.alerts),
  NavNode.group(Icons.dns_outlined, (l) => l.navGroupInfrastructure, const [
    NavId.hosts,
    NavId.containers,
    NavId.kubernetes,
    NavId.databases,
    NavId.integrations,
  ]),
  NavNode.group(
    Icons.monitor_heart_outlined,
    (l) => l.navGroupApplications,
    const [NavId.apm, NavId.rum, NavId.profiles],
  ),
  NavNode.group(Icons.explore_outlined, (l) => l.navGroupExplore, const [
    NavId.logs,
    NavId.traces,
    NavId.metrics,
    NavId.query,
    NavId.inventory,
  ]),
  NavNode.group(Icons.track_changes_outlined, (l) => l.navGroupChecks, const [
    NavId.slos,
    NavId.synthetics,
    NavId.jobs,
  ]),
  NavNode.group(Icons.security_outlined, (l) => l.navGroupSecurity, const [
    NavId.vulnerabilities,
    NavId.security,
  ]),
  const NavNode.item(NavId.dashboards),
  NavNode.group(Icons.tune_outlined, (l) => l.navGroupManage, const [
    NavId.addData,
    NavId.fleet,
    NavId.costs,
    NavId.settings,
  ]),
];

class NavDrawer extends StatefulWidget {
  NavDrawer({
    super.key,
    required this.selected,
    required this.onSelect,
    required this.onSignOut,
    required this.signOutEnabled,
    this.role,
    this.openIncidents = 0,
    this.overview = true,
    this.alertRules = false,
    this.onAlertRules,
    this.onOperator,
    this.onSignOutEverywhere,
    Set<int>? opened,
  }) : opened = opened ?? {};

  /// The groups somebody opened. The shell keeps them, because a drawer is
  /// built anew each time it slides in.
  final Set<int> opened;

  /// Whether this server has the start page; an older one does not.
  final bool overview;

  /// Incidents nobody has taken yet.
  final int openIncidents;

  /// Whether the alerts section is open on one of the tabs that are set up
  /// once, which the drawer lists on their own as the web does.
  final bool alertRules;
  final VoidCallback? onAlertRules;

  /// The operator console, for whoever runs the installation. Null for
  /// everybody else, and inside the view of another organization.
  final VoidCallback? onOperator;

  /// Signing out at the identity provider too. Null when this session did not
  /// come from one, or when that one cannot be told.
  final VoidCallback? onSignOutEverywhere;

  final int selected;
  final ValueChanged<int> onSelect;
  final VoidCallback onSignOut;
  final bool signOutEnabled;

  /// The signed-in person's role, which decides what is listed.
  final Role? role;

  @override
  State<NavDrawer> createState() => _NavDrawerState();
}

class _NavDrawerState extends State<NavDrawer> {
  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = colorsOf(context);
    final text = Theme.of(context).textTheme;

    return Drawer(
      width: 288,
      child: SafeArea(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 20, 20, 12),
              child: Text(
                'openlog',
                style: text.titleLarge?.copyWith(
                  color: c.primary,
                  fontWeight: FontWeight.w700,
                ),
              ),
            ),
            Expanded(
              child: ListView(
                padding: const EdgeInsets.symmetric(horizontal: 10),
                children: [
                  for (var n = 0; n < navTree.length; n++)
                    ..._node(context, l, n),
                  if (widget.onOperator case final open?)
                    _Item(
                      icon: Icons.admin_panel_settings_outlined,
                      label: l.navOperator,
                      active: false,
                      onTap: () {
                        Navigator.of(context).pop();
                        open();
                      },
                    ),
                ],
              ),
            ),
            Divider(color: c.border, height: 1),
            Padding(
              padding: const EdgeInsets.all(10),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (widget.onSignOutEverywhere case final out?)
                    _signOut(
                      c,
                      'sign-out-everywhere',
                      l.navSignOutEverywhere,
                      out,
                    ),
                  _signOut(c, 'sign-out', l.homeSignOut, widget.onSignOut),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _signOut(
    AppColors c,
    String key,
    String label,
    VoidCallback onPressed,
  ) => TextButton.icon(
    key: Key(key),
    onPressed: widget.signOutEnabled ? onPressed : null,
    icon: const Icon(Icons.logout, size: 18),
    label: Align(alignment: Alignment.centerLeft, child: Text(label)),
    style: TextButton.styleFrom(
      foregroundColor: c.foreground,
      alignment: Alignment.centerLeft,
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 12),
    ),
  );

  Widget _screen(L l, NavId id, {bool nested = false}) {
    final index = navIndex(id);
    final item = navItems[index];
    final incidents = id == NavId.alerts;
    return _Item(
      icon: nested ? null : item.icon,
      label: item.label(l),
      nested: nested,
      active: index == widget.selected && !(incidents && widget.alertRules),
      trailing: incidents && widget.openIncidents > 0
          ? Semantics(
              label: l.navOpenIncidents(widget.openIncidents),
              excludeSemantics: true,
              child: Tag(
                key: const Key('open-incidents'),
                label: widget.openIncidents > 99
                    ? '99+'
                    : '${widget.openIncidents}',
                level: SeverityLevel.critical,
              ),
            )
          : null,
      onTap: () {
        Navigator.of(context).pop();
        widget.onSelect(index);
      },
    );
  }

  List<Widget> _node(BuildContext context, L l, int n) {
    final node = navTree[n];
    final own = node.id;
    if (own == NavId.overview && !widget.overview) return const [];
    if (own != null) return [_screen(l, own)];
    final selected = navItems[widget.selected].id;
    final manage = node.ids.contains(NavId.settings);
    // The group of the screen on view is open whatever was closed.
    final current = manage && widget.alertRules || node.ids.contains(selected);
    final open = current || widget.opened.contains(n);
    return [
      _Item(
        icon: node.icon,
        label: node.label!(l),
        active: false,
        trailing: Icon(
          open ? Icons.expand_less : Icons.expand_more,
          size: 18,
          color: colorsOf(context).mutedForeground,
        ),
        onTap: () => setState(
          () => widget.opened.contains(n)
              ? widget.opened.remove(n)
              : widget.opened.add(n),
        ),
      ),
      if (open) ...[
        for (final id in node.ids)
          if (navItems[navIndex(id)].permission == null ||
              can(widget.role, navItems[navIndex(id)].permission!))
            _screen(l, id, nested: true),
        if (manage && widget.onAlertRules != null)
          _Item(
            icon: null,
            label: l.navAlertRules,
            nested: true,
            active: widget.alertRules,
            onTap: () {
              Navigator.of(context).pop();
              widget.onAlertRules!();
            },
          ),
      ],
    ];
  }
}

class _Item extends StatelessWidget {
  const _Item({
    required this.icon,
    required this.label,
    required this.active,
    required this.onTap,
    this.nested = false,
    this.trailing,
  });

  /// Null under a group, whose own icon stands for its entries.
  final IconData? icon;
  final String label;
  final bool active;
  final VoidCallback onTap;
  final bool nested;
  final Widget? trailing;

  @override
  Widget build(BuildContext context) {
    final c = colorsOf(context);
    return Padding(
      padding: EdgeInsets.only(top: 2, bottom: 2, left: nested ? 30 : 0),
      child: Material(
        color: active ? c.accent : Colors.transparent,
        borderRadius: BorderRadius.circular(Radii.md),
        child: InkWell(
          key: Key('nav-$label'),
          borderRadius: BorderRadius.circular(Radii.md),
          onTap: onTap,
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 11),
            child: Row(
              children: [
                if (icon != null) ...[
                  Icon(
                    icon,
                    size: 18,
                    color: active ? c.accentForeground : c.mutedForeground,
                  ),
                  const SizedBox(width: 12),
                ],
                // Expanded, because the label is translated: "Güvenlik
                // açıkları" and "Sentetik izleme" overflow a fixed row where
                // "Vulnerabilities" and "Synthetics" fit, and an overflow
                // stripe is a bug nobody sees until the app is in Turkish.
                Expanded(
                  child: Text(
                    label,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(
                      color: active ? c.accentForeground : c.foreground,
                      fontWeight: active ? FontWeight.w600 : FontWeight.w400,
                    ),
                  ),
                ),
                ?trailing,
              ],
            ),
          ),
        ),
      ),
    );
  }
}
