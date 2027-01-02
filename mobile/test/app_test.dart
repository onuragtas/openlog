// The screens, against a controller that only records what it was asked to do.
// The controller's own behaviour is tested in session_test.dart against a real
// server; what these check is the wiring in between -- that the button calls
// the right thing with what was typed, and that a screen only offers what the
// server allows.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/main.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/alerts.dart';
import 'package:openlog_mobile/src/dashboards.dart';
import 'package:openlog_mobile/src/detail.dart';
import 'package:openlog_mobile/src/overview.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/logs.dart';
import 'package:openlog_mobile/src/query.dart';
import 'package:openlog_mobile/src/services.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';
import 'package:openlog_mobile/src/ui/alerts_section.dart';
import 'package:openlog_mobile/src/ui/list_scaffold.dart';
import 'package:openlog_mobile/src/ui/nav_drawer.dart';

AuthConfig config({
  bool signup = true,
  AuthConfigCaptcha? captcha,
  AuthConfigMode mode = AuthConfigMode.postgres,
}) => AuthConfig(
  mode: mode,
  signupEnabled: signup,
  passwordMinLength: 12,
  emailEnabled: true,
  emailVerificationRequired: false,
  captcha: captcha,
);

OrgRef org(String id, String name) =>
    OrgRef(id: id, tenantId: 't$id', name: name, role: Role.owner);

Me me({
  List<OrgRef> orgs = const [],
  UserLanguage language = UserLanguage.auto,
}) => Me(
  auth: MeAuth.device,
  user: User(
    id: 'u1',
    email: 'owner@example.com',
    name: 'Onur',
    emailVerified: true,
    language: language,
  ),
  organization: orgs.isEmpty ? org('o1', 'Org A') : orgs.first,
  role: Role.owner,
  organizations: orgs.isEmpty ? [org('o1', 'Org A')] : orgs,
);

/// An alerts controller that makes no requests. The controller's own behaviour
/// is covered in alerts_test.dart against a real server; here it only has to
/// hold a state for the screen to draw.
class ScriptedAlerts extends AlertsController {
  ScriptedAlerts({
    List<AlertIncident> incidents = const [],
    IncidentPageCounts? counts,
  }) : super(OpenlogClient(baseUrl: 'http://127.0.0.1:1')) {
    items = incidents;
    this.counts =
        counts ??
        const IncidentPageCounts(open: 0, acknowledged: 0, resolved: 0);
    loaded = true;
  }

  final calls = <String>[];

  @override
  Future<void> refresh() async => calls.add('refresh');

  @override
  Future<void> acknowledge(String id) async => calls.add('acknowledge:$id');
}

AlertIncident firing(
  String id, {
  String state = 'open',
  AlertSeverity severity = AlertSeverity.critical,
  String? ackBy,
}) => AlertIncident(
  id: id,
  ruleName: 'API error rate',
  ruleType: AlertIncidentType.unknown,
  severity: severity,
  state: state == 'open'
      ? AlertIncidentState.open
      : AlertIncidentState.acknowledged,
  seriesKey: 'service.name=checkout',
  labels: const {'service.name': 'checkout'},
  summary: 'error rate 12% over 5m',
  flapping: false,
  muted: false,
  openedAt: DateTime.now().toUtc().subtract(const Duration(minutes: 7)),
  acknowledgedByEmail: ackBy,
  channelIds: const [],
);

/// Services and logs that make no requests, for the same reason as above.
class ScriptedServices extends ServicesController {
  ScriptedServices({List<ApmService> services = const []})
    : super(OpenlogClient(baseUrl: 'http://127.0.0.1:1')) {
    items = services;
    loaded = true;
  }

  final calls = <String>[];

  @override
  Future<void> refresh() async => calls.add('refresh:$query');
}

class ScriptedLogs extends LogsController {
  ScriptedLogs({List<LogQueryRow> logs = const []})
    : super(OpenlogClient(baseUrl: 'http://127.0.0.1:1')) {
    items = logs;
    loaded = true;
  }

  final calls = <String>[];

  @override
  Future<void> refresh() async => calls.add('refresh:$query:$severityMin');
}

ApmService service(
  String name, {
  double errorRate = 0,
  double throughput = 120,
  double? p95 = 180,
}) => ApmService(
  requests: 1200,
  throughput: throughput,
  errors: 3,
  errorRate: errorRate,
  p95Ms: p95,
  apdex: 0.97,
  serviceName: name,
  serviceNamespace: '',
  environment: 'prod',
  language: 'go',
  version: '1.2.3',
  lastSeen: DateTime.now().toUtc(),
  apdexTMs: 500,
  sparkline: const [],
);

LogQueryRow logLine(
  String body, {
  int severity = 17,
  String service = 'checkout',
  Map<String, String> fields = const {},
}) {
  final at = DateTime.now().toUtc().subtract(const Duration(minutes: 2));
  return LogQueryRow(
    id: '$at:$body',
    timestamp: at,
    observedTimestamp: at,
    severityText: severity >= 17 ? 'ERROR' : 'WARN',
    severityNumber: severity,
    body: body,
    hostId: 'h1',
    hostName: 'web-1',
    serviceName: service,
    traceId: '',
    spanId: '',
    fields: fields,
  );
}

class ScriptedDashboards extends DashboardsController {
  ScriptedDashboards({List<DashboardSummary> dashboards = const []})
    : super(OpenlogClient(baseUrl: 'http://127.0.0.1:1')) {
    items = dashboards;
    loaded = true;
  }

  final calls = <String>[];

  @override
  Future<void> refresh() async => calls.add('refresh:$query');
}

DashboardSummary board(
  String id,
  String name, {
  int widgets = 4,
  int pages = 1,
}) => DashboardSummary(
  id: id,
  name: name,
  description: '',
  visibility: DashboardVisibility.unknown,
  pageCount: pages,
  widgetCount: widgets,
  createdByEmail: 'ada@example.com',
  updatedAt: DateTime.now().toUtc(),
  canEdit: false,
);

class ScriptedHosts extends HostsController {
  ScriptedHosts() : super(OpenlogClient(baseUrl: 'http://127.0.0.1:1'));

  final calls = <String>[];

  @override
  Future<void> refresh() async {
    calls.add('refresh');
    loaded = true;
  }
}

/// The start page of a server that does not have one: the app opens on the
/// incidents there, which is where the tests of the other screens begin.
class NoOverview extends OverviewController {
  NoOverview() : super(OpenlogClient(baseUrl: 'http://127.0.0.1:1'));

  @override
  Future<void> refresh() async {
    loaded = notOffered = true;
    notifyListeners();
  }
}

/// The signed-in app with every section scripted, which is what the shell
/// needs: it builds all of them at once so moving between them keeps state.
Widget signedInApp(
  SessionController session, {
  OverviewController? overview,
  AlertsController? alerts,
  ServicesController? services,
  LogsController? logs,
  DashboardsController? dashboards,
  HostsController? hosts,
  QueryController? query,
  TracesController? traces,
  AlertRulesController? rules,
  SessionsController? sessions,
  IncidentController Function(String id)? incident,
  ServiceOverviewController Function(String name)? serviceOverview,
  ServiceErrorsController Function(String name)? serviceErrors,
  TraceController Function(String traceId)? trace,
}) => OpenlogApp(
  store: MemoryTokenStore(),
  session: session,
  sections: Sections(
    // Never reached: every controller below is either scripted or one of the
    // plain ones, which this test never refreshes.
    client: OpenlogClient(baseUrl: 'http://127.0.0.1:1'),
    overview: overview ?? NoOverview(),
    alerts: alerts ?? ScriptedAlerts(),
    services: services ?? ScriptedServices(),
    logs: logs ?? ScriptedLogs(),
    dashboards: dashboards ?? ScriptedDashboards(),
    query: query,
    traces: traces,
    rules: rules,
    sessions: sessions,
    hosts: hosts,
    incident: incident,
    serviceOverview: serviceOverview,
    serviceErrors: serviceErrors,
    trace: trace,
  ),
);

/// Unlike the other scripted controllers this one starts empty and fills on
/// refresh, because what the errors tab is tested for is *when* it asks: a
/// fake that pretends to be loaded already would make the question unaskable.
class ScriptedSessions extends SessionsController {
  ScriptedSessions(List<Session> list)
    : super(OpenlogClient(baseUrl: 'http://127.0.0.1:1')) {
    value = SessionPage(sessions: list);
    loaded = true;
  }

  final calls = <String>[];

  @override
  Future<void> refresh() async {}

  @override
  Future<void> revoke(String id) async => calls.add(id);
}

Session deviceSession(
  String id, {
  bool current = false,
  String name = 'Onur iPhone',
  SessionKind kind = SessionKind.device,
}) => Session(
  id: id,
  createdAt: DateTime.now().toUtc().subtract(const Duration(days: 2)),
  lastSeenAt: DateTime.now().toUtc().subtract(const Duration(minutes: 3)),
  expiresAt: DateTime.now().toUtc().add(const Duration(days: 88)),
  ip: '203.0.113.7',
  userAgent: kind == SessionKind.browser ? 'Firefox on macOS' : '',
  current: current,
  kind: kind,
  deviceName: kind == SessionKind.browser ? '' : name,
);

class ScriptedRules extends AlertRulesController {
  ScriptedRules(List<AlertRule> rules)
    : super(OpenlogClient(baseUrl: 'http://127.0.0.1:1')) {
    items = rules;
    loaded = true;
  }

  final calls = <String>[];

  @override
  Future<void> setEnabled(String id, {required bool enabled}) async =>
      calls.add('$id:$enabled');
}

AlertRule rule(
  String id, {
  bool enabled = true,
  int openIncidents = 0,
  AlertRuleStatusState state = AlertRuleStatusState.ok,
}) => AlertRule(
  id: id,
  name: 'API error rate',
  description: '',
  type: AlertRuleType.unknown,
  severity: AlertSeverity.critical,
  enabled: enabled,
  intervalSeconds: 60,
  forSeconds: 300,
  recoveryForSeconds: 300,
  condition: const AlertCondition(),
  channelIds: const [],
  renotifyIntervalSeconds: 0,
  flapping: const AlertFlapping(
    enabled: false,
    windowSeconds: 0,
    transitions: 0,
    holdSeconds: 0,
  ),
  runbookUrl: '',
  labels: const {},
  version: 1,
  createdByEmail: 'owner@example.com',
  createdAt: DateTime.utc(2026, 10, 1),
  updatedAt: DateTime.utc(2026, 10, 1),
  status: AlertRuleStatus(
    state: state,
    seriesPending: 0,
    seriesFiring: openIncidents,
    openIncidents: openIncidents,
    lastResult: '',
    lastError: '',
    lastDurationMs: 12,
  ),
);

class ScriptedTraces extends TracesController {
  ScriptedTraces(List<SpanQueryRow> rows)
    : super(OpenlogClient(baseUrl: 'http://127.0.0.1:1')) {
    items = rows;
    loaded = true;
  }

  final calls = <String>[];

  @override
  Future<void> refresh() async => calls.add('refresh:$query:$slowest');
}

SpanQueryRow spanRow(String traceId, {bool error = false}) => SpanQueryRow(
  id: traceId,
  timestamp: DateTime.now().toUtc().subtract(const Duration(minutes: 1)),
  traceId: traceId,
  spanId: 's1',
  parentSpanId: '',
  name: 'POST /checkout',
  kind: SpanKind.server,
  statusCode: error ? SpanStatusCode.error : SpanStatusCode.ok,
  statusMessage: '',
  serviceName: 'checkout',
  hostId: 'h1',
  durationNs: 42000000,
  durationMs: 42,
  isEntry: true,
  isError: error,
  httpStatusCode: error ? 500 : 200,
  transactionName: 'POST /checkout',
  fields: const {},
);

class ScriptedQuery extends QueryController {
  ScriptedQuery({this.answer, this.rejectWith})
    : super(OpenlogClient(baseUrl: 'http://127.0.0.1:1'));

  final OqlResult? answer;
  final String? rejectWith;
  final calls = <String>[];

  @override
  Future<void> run(String query) async {
    final q = query.trim();
    if (q.isEmpty) return;
    calls.add(q);
    if (rejectWith != null) {
      failure = SessionFailure('queryRejected', rejectWith!);
      result = null;
    } else {
      result = answer;
      ran = q;
      history
        ..remove(q)
        ..insert(0, q);
    }
    notifyListeners();
  }
}

OqlResult singleAnswer(double v) => OqlResult(
  kind: OqlResultKind.single,
  eventType: 'logs',
  columns: const [
    OqlColumn(name: 'count', function: 'count', type: OqlColumnType.number),
  ],
  facets: const [],
  rows: [
    OqlRow(facets: const [], values: [v]),
  ],
  series: const [],
  buckets: const [],
  metadata: OqlMetadata(
    from: DateTime.utc(2026, 10, 7, 19),
    to: DateTime.utc(2026, 10, 7, 20),
    rollup: false,
    table: 'logs',
    rowsRead: 1200,
    bytesRead: 99000,
    elapsedMs: 34,
    queries: 1,
    facetLimit: 20,
    truncated: false,
    warnings: const [],
  ),
);

class ScriptedErrors extends ServiceErrorsController {
  ScriptedErrors(String name, this._inbox)
    : super(OpenlogClient(baseUrl: 'http://127.0.0.1:1'), name);

  final ApmErrorInbox? _inbox;
  final calls = <String>[];

  @override
  Future<void> refresh() async {
    calls.add('refresh');
    value = _inbox;
    loaded = true;
    notifyListeners();
  }
}

class ScriptedTrace extends TraceController {
  ScriptedTrace(String id, Trace? t)
    : super(OpenlogClient(baseUrl: 'http://127.0.0.1:1'), id) {
    value = t;
    loaded = true;
  }

  @override
  Future<void> refresh() async {}
}

ApmErrorGroup errorGroup(
  String id, {
  String traceId = 'abcdef',
  ApmErrorStatus status = ApmErrorStatus.unresolved,
}) => ApmErrorGroup(
  groupId: id,
  serviceName: 'checkout',
  serviceNamespace: '',
  environment: 'production',
  errorType: 'TimeoutError',
  message: 'upstream timed out',
  count: 12,
  totalCount: 40,
  lastSeen: DateTime.now().toUtc().subtract(const Duration(minutes: 2)),
  lastTraceId: traceId,
  lastSpanName: 'POST /checkout',
  sparkline: const [],
  status: status,
  resolvedInVersion: '',
  resolvedByEmail: '',
  regressionCount: 0,
  commentCount: 0,
  updatedByEmail: '',
);

ApmErrorInbox inboxOf(List<ApmErrorGroup> groups) => ApmErrorInbox(
  step: '1m',
  groups: groups,
  counts: const ApmErrorInboxCounts(unresolved: 1, resolved: 0, ignored: 0),
  truncated: false,
  workflow: true,
);

Trace traceOf() => Trace(
  traceId: 'abcdef',
  spans: [
    Span(
      spanId: 'root',
      parentSpanId: '',
      name: 'POST /checkout',
      kind: SpanKind.server,
      serviceName: 'checkout',
      start: DateTime.utc(2026, 10, 7, 20),
      durationNs: 100000000,
      statusCode: SpanStatusCode.error,
      statusMessage: 'upstream timed out',
      attributes: const {},
      resourceAttributes: const {},
      events: const [],
    ),
  ],
);

/// An incident detail that answers from memory, so a test can check the screen
/// without a server and still see which actions the screen asked for.
class ScriptedIncident extends IncidentController {
  ScriptedIncident(this.detail, {this.failOnResolve = false})
    : super(OpenlogClient(baseUrl: 'http://127.0.0.1:1'), detail.id) {
    value = detail;
    loaded = true;
  }

  final AlertIncidentDetail detail;
  final bool failOnResolve;
  final calls = <String>[];

  @override
  Future<void> refresh() async => calls.add('refresh');

  @override
  Future<void> acknowledge() async => calls.add('acknowledge');

  @override
  Future<void> resolve({String note = ''}) async {
    calls.add('resolve:$note');
    if (failOnResolve) {
      failure = const SessionFailure('alreadyResolved', '');
      notifyListeners();
    }
  }

  @override
  Future<void> addNote(String text) async => calls.add('note:$text');
}

class ScriptedOverview extends ServiceOverviewController {
  ScriptedOverview(String name, ApmOverview? overview)
    : super(OpenlogClient(baseUrl: 'http://127.0.0.1:1'), name) {
    value = overview;
    loaded = true;
  }

  final calls = <String>[];

  @override
  Future<void> refresh() async => calls.add('refresh');
}

/// The incident the list row points at, with a timeline and one failed
/// notification -- the two things the detail screen exists to show.
AlertIncidentDetail detailOf(
  String id, {
  AlertIncidentState state = AlertIncidentState.open,
  Map<String, String> labels = const {
    'service.name': 'checkout',
    'alert.rule': 'r1',
  },
}) => AlertIncidentDetail(
  id: id,
  ruleName: 'API error rate',
  ruleType: AlertIncidentType.unknown,
  severity: AlertSeverity.critical,
  state: state,
  seriesKey: 'service.name=checkout',
  labels: labels,
  summary: 'error rate 12% over 5m',
  value: 0.12,
  lastValue: 0.14,
  threshold: 0.05,
  flapping: false,
  muted: false,
  openedAt: DateTime.now().toUtc().subtract(const Duration(minutes: 7)),
  channelIds: const [],
  events: [
    AlertIncidentEvent(
      id: 1,
      at: DateTime.now().toUtc().subtract(const Duration(minutes: 7)),
      kind: AlertIncidentEventKind.opened,
      message: 'error rate 12% over 5m',
      details: const {},
    ),
  ],
  deliveries: [
    AlertDelivery(
      id: 'd1',
      ruleName: 'API error rate',
      channelName: 'oncall-email',
      channelType: AlertChannelType.email,
      kind: AlertNotificationKind.unknown,
      status: AlertNotificationStatus.failed,
      attempts: 3,
      idempotencyKey: 'k1',
      createdAt: DateTime.now().toUtc(),
      lastError: 'smtp: connection refused',
      attemptLog: const [],
    ),
  ],
);

ApmOverview overviewOf({double requests = 1200, double errorRate = 0.12}) =>
    ApmOverview(
      step: '1m',
      apdexTMs: 500,
      totals: ApmRed(
        requests: requests,
        throughput: requests / 60,
        errors: requests * errorRate,
        errorRate: errorRate,
        p50Ms: 42,
        p95Ms: 310,
        p99Ms: 980,
        apdex: 0.91,
      ),
      series: [
        for (var i = 0; i < 4; i++)
          ApmPoint(
            requests: requests / 4,
            throughput: requests / 240,
            errors: 1,
            errorRate: errorRate,
            t: i,
          ),
      ],
    );

/// Opens the navigation drawer, which is how the web moves between sections
/// below `lg` and now how this app does too.
Future<void> openDrawer(WidgetTester tester) async {
  tester.state<ScaffoldState>(find.byType(Scaffold).last).openDrawer();
  await tester.pumpAndSettle();
}

/// Goes to a section by its drawer entry, which is keyed by its label.
///
/// Scrolls first when it has to: the drawer holds seventeen entries and the
/// default test surface is 600 points tall, so the last few are not built
/// until the list is scrolled -- which looked exactly like "Settings is
/// missing from the drawer".
/// The drawer's groups, closed unless the screen on view is in one.
const drawerGroups = [
  'Infrastructure',
  'Applications',
  'Explore',
  'Checks',
  'Security',
  'Administration',
];

Future<void> goTo(WidgetTester tester, String label) async {
  await openDrawer(tester);
  final item = find.byKey(Key('nav-$label'));
  Future<void> show(Finder f) => tester.scrollUntilVisible(
    f,
    120,
    scrollable: find
        .descendant(of: find.byType(Drawer), matching: find.byType(Scrollable))
        .first,
  );
  for (final g in drawerGroups) {
    if (item.evaluate().isNotEmpty) break;
    final group = find.byKey(Key('nav-$g'));
    if (group.evaluate().isEmpty) await show(group);
    await tester.ensureVisible(group);
    await tester.pumpAndSettle();
    await tester.tap(group);
    await tester.pumpAndSettle();
    if (item.evaluate().isEmpty) {
      // Not in this one: closed again, so the next is where it was.
      await tester.tap(group);
      await tester.pumpAndSettle();
    }
  }
  if (item.evaluate().isEmpty) await show(item);
  // scrollUntilVisible stops as soon as the entry exists in the tree, which
  // can leave it half off the bottom edge -- and a tap there lands on
  // whatever is above it. This puts it fully on screen first.
  await tester.ensureVisible(item);
  await tester.pumpAndSettle();
  await tester.tap(item);
  await tester.pumpAndSettle();
}

/// Taps a tab of the service screen, scrolling the tab bar to it first.
///
/// Six tabs do not fit on a phone, so the bar scrolls -- as the web's does.
/// A tap on a tab that is off to the right lands on nothing.
Future<void> openTab(WidgetTester tester, String key) async {
  final finder = find.byKey(Key(key));
  await tester.scrollUntilVisible(
    finder,
    120,
    scrollable: find.descendant(
      of: find.byType(TabBar),
      matching: find.byType(Scrollable),
    ),
  );
  await tester.tap(finder);
  await tester.pumpAndSettle();
}

/// Records calls instead of making them.
class ScriptedSession extends SessionController {
  ScriptedSession({
    required SessionStage stage,
    this.address = 'https://openlog.example.com',
  }) : super(store: MemoryTokenStore()) {
    this.stage = stage;
  }

  final String address;
  final calls = <String>[];

  @override
  String? get baseUrl => stage == SessionStage.needsServer ? null : address;

  @override
  Future<void> restore() async {}

  @override
  Future<void> useServer(String input) async => calls.add('useServer:$input');

  @override
  Future<void> signIn({
    required String email,
    required String password,
    required String deviceName,
  }) async => calls.add('signIn:$email:$password:$deviceName');

  @override
  Future<void> signUp({
    required String email,
    required String password,
    required String name,
    required String organizationName,
    required String deviceName,
  }) async => calls.add('signUp:$email:$organizationName:$name');

  @override
  Future<void> signOut() async => calls.add('signOut');

  @override
  Future<void> switchOrganization(String orgId) async =>
      calls.add('switchOrganization:$orgId');

  @override
  Future<void> forgetServer() async => calls.add('forgetServer');
}

Future<void> pumpApp(
  WidgetTester tester,
  ScriptedSession session, {
  Locale? locale,
}) async {
  await tester.pumpWidget(
    Localizations.override(
      context: tester.binding.rootElement!,
      locale: locale,
      child: OpenlogApp(store: MemoryTokenStore(), session: session),
    ),
  );
  await tester.pump();
}

void main() {
  // A phone, not the 800x600 desktop window flutter_test defaults to. The
  // screens are built for this width, and a layout that only fits on a desktop
  // surface is a layout that overflows on the device it ships to.
  setUp(() {
    final view = TestWidgetsFlutterBinding.ensureInitialized()
        .platformDispatcher
        .views
        .first;
    view.physicalSize = const Size(390 * 3, 844 * 3);
    view.devicePixelRatio = 3;
  });

  tearDown(() {
    final view = TestWidgetsFlutterBinding.ensureInitialized()
        .platformDispatcher
        .views
        .first;
    view.resetPhysicalSize();
    view.resetDevicePixelRatio();
  });

  /// Taps something that may be below the fold on a phone.
  Future<void> tapScrolled(WidgetTester tester, Key key) async {
    await tester.ensureVisible(find.byKey(key));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(key));
    await tester.pump();
  }

  testWidgets(
    'while the stored session is being checked, nothing is decided yet',
    (tester) async {
      final s = ScriptedSession(stage: SessionStage.restoring);
      await tester.pumpWidget(
        OpenlogApp(store: MemoryTokenStore(), session: s),
      );
      await tester.pump();

      expect(find.byType(CircularProgressIndicator), findsOneWidget);
      // No sign-in form flashes before the check comes back.
      expect(find.byKey(const Key('email')), findsNothing);
    },
  );

  testWidgets(
    'the app is in the language of the person, then of the organization',
    (tester) async {
      OrgRef speaking(String id, OrgLanguage language) =>
          OrgRef(id: id, tenantId: 't$id', name: id, language: language);
      final s = ScriptedSession(stage: SessionStage.signedIn);
      String shown() => Localizations.localeOf(
        tester.element(find.byType(Scaffold).first),
      ).languageCode;

      final turkish = [
        speaking('o1', OrgLanguage.tr),
        speaking('o2', OrgLanguage.en),
      ];
      s.me = me(orgs: turkish, language: UserLanguage.en);
      await tester.pumpWidget(signedInApp(s));
      await tester.pump();
      expect(shown(), 'en');

      s.updateMe(me(orgs: turkish));
      await tester.pumpAndSettle();
      expect(shown(), 'tr');

      s.updateMe(me(orgs: [speaking('o1', OrgLanguage.empty)]));
      await tester.pumpAndSettle();
      expect(shown(), 'en'); // the phone's

      s.updateMe(me(language: UserLanguage.tr));
      await tester.pumpAndSettle();
      expect(shown(), 'tr');
    },
  );

  testWidgets(
    'the first screen offers the hosted address and sends what was typed',
    (tester) async {
      final s = ScriptedSession(stage: SessionStage.needsServer);
      await tester.pumpWidget(
        OpenlogApp(store: MemoryTokenStore(), session: s),
      );
      await tester.pump();

      final field = find.byKey(const Key('server-address'));
      expect(tester.widget<TextField>(field).controller!.text, defaultBaseUrl);

      await tester.enterText(field, 'openlog.lan:8080');
      await tester.tap(find.byKey(const Key('server-continue')));
      await tester.pump();

      expect(s.calls, ['useServer:openlog.lan:8080']);
    },
  );

  testWidgets('sign-in sends the e-mail, password and device name', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.needsSignIn)
      ..authConfig = config();
    await tester.pumpWidget(OpenlogApp(store: MemoryTokenStore(), session: s));
    await tester.pump();

    await tester.enterText(find.byKey(const Key('email')), 'owner@example.com');
    await tester.enterText(find.byKey(const Key('password')), 'a password');
    await tester.enterText(
      find.byKey(const Key('device-name')),
      "Onur's iPhone",
    );
    await tapScrolled(tester, const Key('submit'));

    expect(s.calls, ["signIn:owner@example.com:a password:Onur's iPhone"]);
  });

  testWidgets('an empty form is answered on the spot, not by a round trip', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.needsSignIn)
      ..authConfig = config();
    await tester.pumpWidget(OpenlogApp(store: MemoryTokenStore(), session: s));
    await tester.pump();

    await tapScrolled(tester, const Key('submit'));

    expect(s.calls, isEmpty);
    expect(
      find.text('E-mail address and password are required.'),
      findsOneWidget,
    );
  });

  // Two tests rather than two pumpWidget calls in one: OpenlogApp takes its
  // controller in initState, so pumping it again with another one keeps the
  // first -- which is right for the app and wrong for a test that wants two.
  testWidgets('sign-up is not offered on a server that has closed it', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.needsSignIn)
      ..authConfig = config(signup: false);
    await tester.pumpWidget(OpenlogApp(store: MemoryTokenStore(), session: s));
    await tester.pump();

    // Showing the link on a server with sign-up closed turns its own rule into
    // an error the person only finds after filling the form in.
    expect(find.byKey(const Key('toggle-signup')), findsNothing);
  });

  testWidgets('sign-up is offered on a server that allows it', (tester) async {
    final s = ScriptedSession(stage: SessionStage.needsSignIn)
      ..authConfig = config();
    await tester.pumpWidget(OpenlogApp(store: MemoryTokenStore(), session: s));
    await tester.pump();

    expect(find.byKey(const Key('toggle-signup')), findsOneWidget);
  });

  testWidgets('creating an account asks for the organization it will own', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.needsSignIn)
      ..authConfig = config();
    await tester.pumpWidget(OpenlogApp(store: MemoryTokenStore(), session: s));
    await tester.pump();

    await tapScrolled(tester, const Key('toggle-signup'));

    // The contract requires organization_name, so this button creates an
    // installation owner and the screen has to say so.
    expect(find.byKey(const Key('signup-org')), findsOneWidget);
    expect(find.byKey(const Key('signup-name')), findsOneWidget);

    await tester.enterText(find.byKey(const Key('email')), 'new@example.com');
    await tester.enterText(
      find.byKey(const Key('password')),
      'a long password',
    );
    await tester.enterText(find.byKey(const Key('signup-org')), 'Acme');
    await tester.enterText(find.byKey(const Key('signup-name')), 'Onur');
    await tapScrolled(tester, const Key('submit'));

    expect(s.calls, ['signUp:new@example.com:Acme:Onur']);
  });

  testWidgets(
    'a server with no user accounts says so instead of offering a form',
    (tester) async {
      final s = ScriptedSession(stage: SessionStage.needsSignIn)
        ..authConfig = config(mode: AuthConfigMode.static);
      await tester.pumpWidget(
        OpenlogApp(store: MemoryTokenStore(), session: s),
      );
      await tester.pump();

      expect(find.byKey(const Key('email')), findsNothing);
      expect(find.textContaining('OPENLOG_AUTH_MODE=static'), findsOneWidget);
      // Changing server is still possible: it is the way out of this screen.
      expect(find.byKey(const Key('change-server')), findsOneWidget);
    },
  );

  testWidgets(
    'signed in, the screen names the person, the organization and the role',
    (tester) async {
      final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
      await tester.pumpWidget(signedInApp(s));
      await tester.pump();
      await goTo(tester, 'Settings');

      expect(find.text('Signed in as owner@example.com'), findsOneWidget);
      expect(find.text('Org A'), findsOneWidget);
      expect(find.text('Owner'), findsOneWidget);
      // One organization is not a choice, so no picker.
      expect(find.byKey(const Key('org-picker')), findsNothing);
    },
  );

  testWidgets('a person in several organizations gets a picker that switches', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)
      ..me = me(orgs: [org('o1', 'Org A'), org('o2', 'Org B')]);
    await tester.pumpWidget(signedInApp(s));
    await tester.pump();
    await goTo(tester, 'Settings');

    await tester.tap(find.byKey(const Key('org-picker')));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Org B').last);
    await tester.pumpAndSettle();

    expect(s.calls, ['switchOrganization:o2']);
  });

  testWidgets('signing out is one tap from the signed-in screen', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    await tester.pumpWidget(signedInApp(s));
    await tester.pump();
    await openDrawer(tester);

    await tester.tap(find.byKey(const Key('sign-out')));
    await tester.pump();
    expect(s.calls, ['signOut']);
  });

  testWidgets('a failure is shown in words, not as a silent no-op', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.needsSignIn)
      ..authConfig = config()
      ..failure = const SessionFailure('badCredentials', '');
    await tester.pumpWidget(OpenlogApp(store: MemoryTokenStore(), session: s));
    await tester.pump();

    expect(find.text('Wrong e-mail address or password.'), findsOneWidget);
  });

  // The app builds its own MaterialApp, so an outer one's `locale` is ignored:
  // the locale has to come from the platform, the way it does on a phone. An
  // earlier version of this test wrapped the app instead and passed without
  // ever rendering a Turkish word.
  testWidgets('Turkish comes from the device locale, not from a wrapper', (
    tester,
  ) async {
    tester.platformDispatcher.localesTestValue = const [Locale('tr')];
    addTearDown(tester.platformDispatcher.clearLocalesTestValue);

    final s = ScriptedSession(stage: SessionStage.needsServer);
    await tester.pumpWidget(OpenlogApp(store: MemoryTokenStore(), session: s));
    await tester.pump();

    expect(find.text("openlog'a bağlan"), findsOneWidget);
    expect(find.text('Sunucu adresi'), findsOneWidget);
    expect(find.text('Devam et'), findsOneWidget);
    expect(find.text('Connect to openlog'), findsNothing);
  });

  testWidgets('English is what a device in any other language gets', (
    tester,
  ) async {
    tester.platformDispatcher.localesTestValue = const [Locale('de')];
    addTearDown(tester.platformDispatcher.clearLocalesTestValue);

    final s = ScriptedSession(stage: SessionStage.needsServer);
    await tester.pumpWidget(OpenlogApp(store: MemoryTokenStore(), session: s));
    await tester.pump();

    expect(find.text('Connect to openlog'), findsOneWidget);
  });

  testWidgets('the alerts screen lists what is firing and offers to take it', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final a = ScriptedAlerts(
      incidents: [
        firing('i1'),
        firing('i2', state: 'acknowledged', ackBy: 'ada@example.com'),
      ],
      counts: const IncidentPageCounts(open: 1, acknowledged: 1, resolved: 0),
    );
    await tester.pumpWidget(signedInApp(s, alerts: a));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('incident-i1')), findsOneWidget);
    expect(find.byKey(const Key('incident-i2')), findsOneWidget);
    // Only an open incident offers the button; an acknowledged one says who took it.
    expect(find.byKey(const Key('ack-i1')), findsOneWidget);
    expect(find.byKey(const Key('ack-i2')), findsNothing);
    expect(find.text('Acknowledged by ada@example.com'), findsOneWidget);

    await tester.tap(find.byKey(const Key('ack-i1')));
    await tester.pump();
    expect(a.calls, contains('acknowledge:i1'));
  });

  testWidgets('an incident row opens the incident, which asks the server', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final a = ScriptedAlerts(
      incidents: [firing('i1')],
      counts: const IncidentPageCounts(open: 1, acknowledged: 0, resolved: 0),
    );
    late ScriptedIncident detail;
    await tester.pumpWidget(
      signedInApp(
        s,
        alerts: a,
        incident: (id) => detail = ScriptedIncident(detailOf(id)),
      ),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.byKey(const Key('incident-i1')));
    await tester.pumpAndSettle();

    // The screen asked for its own copy rather than drawing the row again: the
    // timeline and the deliveries are only on the detail.
    expect(detail.calls, contains('refresh'));
    expect(detail.id, 'i1');
    expect(find.byKey(const Key('event-1')), findsOneWidget);
    // Who was told is the last thing on the page.
    await tester.scrollUntilVisible(
      find.byKey(const Key('delivery-d1')),
      200,
      scrollable: find.byType(Scrollable).last,
    );
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('delivery-d1')), findsOneWidget);
    // A notification that failed is the difference between "nobody was told"
    // and "nobody looked", so the error has to be on screen.
    expect(find.text('smtp: connection refused'), findsOneWidget);
    expect(find.text('Failed'), findsOneWidget);
  });

  testWidgets('the incident leads to the service the rule was about', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final a = ScriptedAlerts(
      incidents: [firing('i1')],
      counts: const IncidentPageCounts(open: 1, acknowledged: 0, resolved: 0),
    );
    final names = <String>[];
    await tester.pumpWidget(
      signedInApp(
        s,
        alerts: a,
        incident: (id) => ScriptedIncident(detailOf(id)),
        serviceOverview: (name) {
          names.add(name);
          return ScriptedOverview(name, overviewOf());
        },
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('incident-i1')));
    await tester.pumpAndSettle();

    await tester.tap(find.byKey(const Key('incident-open-service')));
    await tester.pumpAndSettle();

    // The whole point of the chain: the label on the incident chose the service.
    expect(names, ['checkout']);
    expect(find.text('Golden signals'), findsNothing); // no section heading
    expect(find.text('42.0 ms'), findsOneWidget); // p50 from the overview
    expect(find.text('12%'), findsOneWidget); // error rate, in red
  });

  testWidgets('an incident with no service label offers no way through', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final a = ScriptedAlerts(
      incidents: [firing('i1')],
      counts: const IncidentPageCounts(open: 1, acknowledged: 0, resolved: 0),
    );
    await tester.pumpWidget(
      signedInApp(
        s,
        alerts: a,
        // A host or an OQL rule has no service.name, and a dead button that
        // opens a screen about nothing would be worse than no button.
        incident: (id) =>
            ScriptedIncident(detailOf(id, labels: const {'host.id': 'h1'})),
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('incident-i1')));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('incident-open-service')), findsNothing);
    // The labels are still shown, because they are what the person filtered on.
    expect(find.text('host.id'), findsOneWidget);
  });

  testWidgets('resolving sends what was typed, and a 409 is said out loud', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final a = ScriptedAlerts(
      incidents: [firing('i1')],
      counts: const IncidentPageCounts(open: 1, acknowledged: 0, resolved: 0),
    );
    late ScriptedIncident detail;
    await tester.pumpWidget(
      signedInApp(
        s,
        alerts: a,
        incident: (id) =>
            detail = ScriptedIncident(detailOf(id), failOnResolve: true),
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('incident-i1')));
    await tester.pumpAndSettle();

    await tester.enterText(
      find.byKey(const Key('incident-note')),
      'restarted the pool',
    );
    await tester.tap(find.byKey(const Key('incident-resolve')));
    await tester.pumpAndSettle();

    expect(detail.calls, contains('resolve:restarted the pool'));
    expect(
      find.text('That alert resolved before it could be acknowledged.'),
      findsOneWidget,
    );
  });

  testWidgets('a resolved incident is history, so it offers no buttons', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final a = ScriptedAlerts(
      incidents: [firing('i1')],
      counts: const IncidentPageCounts(open: 1, acknowledged: 0, resolved: 0),
    );
    await tester.pumpWidget(
      signedInApp(
        s,
        alerts: a,
        incident: (id) =>
            ScriptedIncident(detailOf(id, state: AlertIncidentState.resolved)),
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('incident-i1')));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('incident-resolve')), findsNothing);
    expect(find.byKey(const Key('incident-ack')), findsNothing);
    expect(find.byKey(const Key('incident-note')), findsNothing);
  });

  testWidgets(
    'a service that stopped serving says so rather than four zeroes',
    (tester) async {
      final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
      await tester.pumpWidget(
        signedInApp(
          s,
          services: ScriptedServices(services: [service('checkout')]),
          serviceOverview: (name) =>
              ScriptedOverview(name, overviewOf(requests: 0)),
        ),
      );
      await tester.pumpAndSettle();
      await goTo(tester, 'APM');
      await tester.tap(find.byKey(const Key('service-checkout')));
      await tester.pumpAndSettle();

      expect(
        find.text('This service has not reported in the window.'),
        findsOneWidget,
      );
    },
  );

  testWidgets('the error inbox is not asked for until the tab is opened', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    late ScriptedErrors errors;
    await tester.pumpWidget(
      signedInApp(
        s,
        services: ScriptedServices(services: [service('checkout')]),
        serviceOverview: (name) => ScriptedOverview(name, overviewOf()),
        serviceErrors: (name) =>
            errors = ScriptedErrors(name, inboxOf([errorGroup('g1')])),
      ),
    );
    await tester.pumpAndSettle();
    await goTo(tester, 'APM');
    await tester.tap(find.byKey(const Key('service-checkout')));
    await tester.pumpAndSettle();

    // TabBarView builds both pages; building is not looking.
    expect(errors.calls, isEmpty);

    await openTab(tester, 'tab-errors');
    expect(errors.calls, ['refresh']);
    expect(find.byKey(const Key('error-g1')), findsOneWidget);
  });

  testWidgets('an error leads to the request it happened in', (tester) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final asked = <String>[];
    await tester.pumpWidget(
      signedInApp(
        s,
        services: ScriptedServices(services: [service('checkout')]),
        serviceOverview: (name) => ScriptedOverview(name, overviewOf()),
        serviceErrors: (name) =>
            ScriptedErrors(name, inboxOf([errorGroup('g1')])),
        trace: (id) {
          asked.add(id);
          return ScriptedTrace(id, traceOf());
        },
      ),
    );
    await tester.pumpAndSettle();
    await goTo(tester, 'APM');
    await tester.tap(find.byKey(const Key('service-checkout')));
    await tester.pumpAndSettle();
    await openTab(tester, 'tab-errors');

    await tester.tap(find.byKey(const Key('error-g1')));
    await tester.pumpAndSettle();

    // The last link: the group carried the trace id, so the chain that began
    // with an alert ends at the request itself.
    expect(asked, ['abcdef']);
    expect(find.byKey(const Key('span-root')), findsOneWidget);
    expect(find.text('upstream timed out'), findsWidgets);
  });

  testWidgets(
    'an error whose sample aged out says so instead of going nowhere',
    (tester) async {
      final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
      await tester.pumpWidget(
        signedInApp(
          s,
          services: ScriptedServices(services: [service('checkout')]),
          serviceOverview: (name) => ScriptedOverview(name, overviewOf()),
          serviceErrors: (name) =>
              ScriptedErrors(name, inboxOf([errorGroup('g1', traceId: '')])),
        ),
      );
      await tester.pumpAndSettle();
      await goTo(tester, 'APM');
      await tester.tap(find.byKey(const Key('service-checkout')));
      await tester.pumpAndSettle();
      await openTab(tester, 'tab-errors');

      expect(find.text('No trace was kept for this error.'), findsOneWidget);
      await tester.tap(find.byKey(const Key('error-g1')));
      await tester.pumpAndSettle();
      // Still on the service: a dead tap must not look like a failed navigation.
      expect(find.byKey(const Key('tab-errors')), findsOneWidget);
    },
  );

  testWidgets('nothing firing reads as good news, not as an empty page', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final a = ScriptedAlerts(
      counts: const IncidentPageCounts(open: 0, acknowledged: 0, resolved: 11),
    );
    await tester.pumpWidget(signedInApp(s, alerts: a));
    await tester.pumpAndSettle();

    expect(find.text('Nothing is firing.'), findsOneWidget);
    // "Nothing is firing" reads differently when eleven things fired and recovered today.
    expect(find.text('11 resolved in the last 7 days'), findsOneWidget);
  });

  testWidgets(
    'a role that may not read alerts is told so, not shown an empty list',
    (tester) async {
      final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
      final a = ScriptedAlerts()
        ..failure = const SessionFailure('alertsForbidden', '');
      await tester.pumpWidget(signedInApp(s, alerts: a));
      await tester.pumpAndSettle();

      expect(
        find.text('Your role does not allow reading alerts.'),
        findsOneWidget,
      );
    },
  );

  testWidgets('the alerts screen asks the server as soon as it is shown', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final a = ScriptedAlerts();
    await tester.pumpWidget(signedInApp(s, alerts: a));
    await tester.pumpAndSettle();

    expect(a.calls, contains('refresh'));
  });

  testWidgets(
    'the sections are reached from the drawer, and each keeps its state',
    (tester) async {
      final session = ScriptedSession(stage: SessionStage.signedIn)..me = me();
      final services = ScriptedServices(services: [service('checkout')]);
      final logs = ScriptedLogs(logs: [logLine('connection refused')]);
      await tester.pumpWidget(
        signedInApp(
          session,
          alerts: ScriptedAlerts(incidents: [firing('i1')]),
          services: services,
          logs: logs,
        ),
      );
      await tester.pumpAndSettle();

      expect(find.byKey(const Key('incident-i1')), findsOneWidget);

      await goTo(tester, 'APM');
      expect(find.byKey(const Key('service-checkout')), findsOneWidget);

      await goTo(tester, 'Logs');
      expect(find.text('connection refused'), findsOneWidget);

      // Back to the first tab: an IndexedStack keeps it built, so the list is
      // still there and was not reloaded, which on an on-call screen is the
      // difference between checking two things and losing one.
      await goTo(tester, 'Incidents');
      expect(find.byKey(const Key('incident-i1')), findsOneWidget);
      expect(services.calls.where((c) => c.startsWith('refresh')).length, 1);
    },
  );

  testWidgets(
    'a service search asks the server rather than filtering locally',
    (tester) async {
      final session = ScriptedSession(stage: SessionStage.signedIn)..me = me();
      final services = ScriptedServices(services: [service('checkout')]);
      await tester.pumpWidget(signedInApp(session, services: services));
      await tester.pumpAndSettle();
      await goTo(tester, 'APM');

      await tester.enterText(find.byKey(const Key('services-search')), 'pay');
      await tester.testTextInput.receiveAction(TextInputAction.search);
      await tester.pumpAndSettle();

      // Searching the rows already loaded would hide every service that did not
      // fit in the first page.
      expect(services.calls, contains('refresh:pay'));
    },
  );

  testWidgets('scrolling the list gets the search area out of the way', (
    tester,
  ) async {
    final session = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final logs = ScriptedLogs(
      logs: [for (var i = 0; i < 20; i++) logLine('line $i')],
    );
    await tester.pumpWidget(signedInApp(session, logs: logs));
    await tester.pumpAndSettle();
    await goTo(tester, 'Logs');

    expect(find.byKey(const Key('logs-search')), findsOneWidget);

    // A phone screen is about ten log lines tall and the search area is a
    // third of it; it floats away when the list is read, and the smallest
    // pull back down returns it.
    await tester.drag(find.text('line 2'), const Offset(0, -300));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('logs-search')), findsNothing);

    await tester.drag(find.text('line 8'), const Offset(0, 120));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('logs-search')), findsOneWidget);
  });

  testWidgets('a log row opens the record, with its attributes', (
    tester,
  ) async {
    final session = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final logs = ScriptedLogs(logs: [logLine('connection refused')]);
    await tester.pumpWidget(signedInApp(session, logs: logs));
    await tester.pumpAndSettle();
    await goTo(tester, 'Logs');

    await tester.tap(find.text('connection refused'));
    await tester.pumpAndSettle();

    // The web opens a side panel on the row; a phone has no side, so the
    // record is a screen -- with the same fields on it.
    expect(find.text('Log details'), findsOneWidget);
    expect(find.text('service.name'), findsOneWidget);
    expect(find.text('checkout'), findsWidgets);
  });

  testWidgets('a chosen column is shown under the body of every row', (
    tester,
  ) async {
    final session = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final logs = ScriptedLogs(
      logs: [
        logLine(
          'connection refused',
          fields: const {'resource.container.name': 'api-green'},
        ),
      ],
    );
    await tester.pumpWidget(signedInApp(session, logs: logs));
    await tester.pumpAndSettle();
    await goTo(tester, 'Logs');

    expect(find.textContaining('resource.container.name='), findsNothing);
    logs.columns = [...logs.columns, 'resource.container.name'];
    await tester.pumpWidget(signedInApp(session, logs: logs));
    await tester.pumpAndSettle();
    await goTo(tester, 'Logs');

    // What the web puts under its card: the chosen columns the card does
    // not already show, as `key=value`.
    expect(find.text('resource.container.name=api-green'), findsOneWidget);
  });

  testWidgets('the log severity filter is a query, not a client-side sieve', (
    tester,
  ) async {
    final session = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final logs = ScriptedLogs(logs: [logLine('boom')]);
    await tester.pumpWidget(signedInApp(session, logs: logs));
    await tester.pumpAndSettle();
    await goTo(tester, 'Logs');

    // Scoped to the filter: a log row shows its own severity as "ERROR" too,
    // so a bare text finder taps the list instead of the button.
    await tester.tap(
      find.descendant(
        of: find.byKey(const Key('logs-severity')),
        matching: find.text('ERROR'),
      ),
    );
    await tester.pumpAndSettle();

    expect(logs.calls, contains('refresh::ERROR'));
  });

  testWidgets('a service with no errors is not coloured as if it had some', (
    tester,
  ) async {
    final session = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    await tester.pumpWidget(
      signedInApp(
        session,
        services: ScriptedServices(
          services: [service('quiet'), service('broken', errorRate: 0.12)],
        ),
      ),
    );
    await tester.pumpAndSettle();
    await goTo(tester, 'APM');

    expect(find.text('0.0%'), findsOneWidget);
    expect(find.text('12%'), findsOneWidget);
  });

  testWidgets('dashboards are a section that lists what can be opened', (
    tester,
  ) async {
    final session = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final boards = ScriptedDashboards(
      dashboards: [board('d1', 'Checkout health')],
    );
    await tester.pumpWidget(signedInApp(session, dashboards: boards));
    await tester.pumpAndSettle();

    await goTo(tester, 'Dashboards');

    expect(find.byKey(const Key('dashboard-d1')), findsOneWidget);
    expect(find.text('Checkout health'), findsOneWidget);
    expect(find.textContaining('4 widgets on 1 pages'), findsOneWidget);
    expect(boards.calls, contains('refresh:'));
  });

  testWidgets('a section is not asked about until it is looked at', (
    tester,
  ) async {
    final session = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final hosts = ScriptedHosts();
    await tester.pumpWidget(signedInApp(session, hosts: hosts));
    await tester.pumpAndSettle();

    // Thirteen sections are built by the IndexedStack; asking the server
    // thirteen questions for screens nobody has opened is the part that costs.
    expect(hosts.calls, isEmpty);

    await goTo(tester, 'Hosts');
    expect(hosts.calls, ['refresh']);

    // And not again on the way back.
    await goTo(tester, 'Incidents');
    await goTo(tester, 'Hosts');
    expect(hosts.calls, ['refresh']);
  });

  testWidgets('the console runs what was typed and shows what came back', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final q = ScriptedQuery(answer: singleAnswer(42));
    await tester.pumpWidget(signedInApp(s, query: q));
    await tester.pumpAndSettle();
    await goTo(tester, 'Query');
    // The console opens in the guided builder, as the web's does; this test
    // is about writing OQL by hand, so it puts the builder away first.
    await tester.tap(find.byKey(const Key('query-wizard-toggle')));
    await tester.pumpAndSettle();

    // Nothing is asked until the person asks: a console with no query has no
    // question to put to the server.
    expect(q.calls, isEmpty);
    expect(find.text('Write a query and press Run.'), findsOneWidget);

    await tester.enterText(
      find.byKey(const Key('query-text')),
      'SELECT count(*) FROM logs',
    );
    await tester.tap(find.byKey(const Key('query-run')));
    await tester.pumpAndSettle();

    expect(q.calls, ['SELECT count(*) FROM logs']);
    expect(find.byKey(const Key('query-result')), findsOneWidget);
    expect(find.text('42'), findsOneWidget);
    expect(find.text('1200 rows read in 34 ms'), findsOneWidget);
  });

  testWidgets('a rejected query shows the server reason, not a shrug', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final q = ScriptedQuery(rejectWith: 'unexpected token at position 4');
    await tester.pumpWidget(signedInApp(s, query: q));
    await tester.pumpAndSettle();
    await goTo(tester, 'Query');
    // The builder is open first, as on the web; this test writes OQL by
    // hand, so it puts the builder away.
    await tester.tap(find.byKey(const Key('query-wizard-toggle')));
    await tester.pumpAndSettle();

    await tester.enterText(find.byKey(const Key('query-text')), 'bad');
    await tester.tap(find.byKey(const Key('query-run')));
    await tester.pumpAndSettle();

    expect(
      find.text(
        'The server would not run that: unexpected token at position 4',
      ),
      findsOneWidget,
    );
  });

  testWidgets('a recent query goes back in the box, it does not re-run', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final q = ScriptedQuery(answer: singleAnswer(42));
    await tester.pumpWidget(signedInApp(s, query: q));
    await tester.pumpAndSettle();
    await goTo(tester, 'Query');
    // The builder is open first, as on the web; this test writes OQL by
    // hand, so it puts the builder away.
    await tester.tap(find.byKey(const Key('query-wizard-toggle')));
    await tester.pumpAndSettle();

    await tester.enterText(find.byKey(const Key('query-text')), 'SELECT 1');
    await tester.tap(find.byKey(const Key('query-run')));
    await tester.pumpAndSettle();
    await tester.enterText(find.byKey(const Key('query-text')), '');
    await tester.pumpAndSettle();

    await tester.tap(find.byKey(const Key('history-0')));
    await tester.pumpAndSettle();

    // Back in the box and not run again: a query that was expensive once
    // should not run because a thumb brushed the list.
    expect(q.calls, ['SELECT 1']);
    expect(
      tester
          .widget<TextField>(find.byKey(const Key('query-text')))
          .controller!
          .text,
      'SELECT 1',
    );
  });

  testWidgets('a trace row opens the request it stands for', (tester) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final asked = <String>[];
    await tester.pumpWidget(
      signedInApp(
        s,
        traces: ScriptedTraces([spanRow('t1'), spanRow('t2', error: true)]),
        trace: (id) {
          asked.add(id);
          return ScriptedTrace(id, traceOf());
        },
      ),
    );
    await tester.pumpAndSettle();
    await goTo(tester, 'Traces');

    expect(find.byKey(const Key('trace-t1')), findsOneWidget);
    await tester.tap(find.byKey(const Key('trace-t2')));
    await tester.pumpAndSettle();

    expect(asked, ['t2']);
    expect(find.byKey(const Key('span-root')), findsOneWidget);
  });

  testWidgets('the slowest switch is a new question, not a local sort', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final t = ScriptedTraces([spanRow('t1')]);
    await tester.pumpWidget(signedInApp(s, traces: t));
    await tester.pumpAndSettle();
    await goTo(tester, 'Traces');

    await tester.tap(find.text('Slowest'));
    await tester.pumpAndSettle();

    // The server decides which are slowest: this page holds fifty rows out of
    // however many there were, so sorting them here would rank the wrong set.
    expect(t.calls, ['refresh::true']);
    expect(t.slowest, isTrue);
  });

  testWidgets('each drawer entry opens the section it names', (tester) async {
    final session = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    await tester.pumpWidget(signedInApp(session));
    await tester.pumpAndSettle();

    // The drawer, the titles and the bodies are three lists that have to stay
    // in step. They did not: inserting a section in the middle used to move
    // every body after it off its own index, which does not crash -- it just
    // shows one section under another's name. Each entry below is checked by
    // something only that section has.
    const markers = <String, Key>{
      'Add data': Key('add-data-body'),
      'Hosts': Key('hosts-search'),
      'Containers': Key('containers-search'),
      'Costs': Key('costs-body'),
      // The section is four tabs now, as the web's is; the pod list is
      // the third of them and is not built until it is looked at.
      'Kubernetes': Key('k8s-tab-overview'),
      'Integrations': Key('integrations-search'),
      'APM': Key('services-search'),
      'Web (RUM)': Key('rum-body'),
      'Profiling': Key('profiles-search'),
      'Databases': Key('databases-source'),
      'SLOs': Key('slos-search'),
      'Synthetics': Key('synthetics-search'),
      'Job monitoring': Key('jobs-search'),
      'Vulnerabilities': Key('vuln-work-body'),
      'Findings': Key('security-body'),
      'Logs': Key('logs-search'),
      'Traces': Key('traces-search'),
      'Metrics': Key('metrics-search'),
      // The toggle rather than the box: the console opens in the guided
      // builder and the box is below it, off a phone screen.
      'Query': Key('query-wizard-toggle'),
      'Dashboards': Key('dashboards-search'),
      'Inventory search': Key('inventory-category'),
      'Fleet': Key('fleet-search'),
      'Incidents': Key('alerts-body'),
      'Settings': Key('signed-in-as'),
    };

    for (final entry in markers.entries) {
      await goTo(tester, entry.key);
      expect(
        find.descendant(
          of: find.byType(AppBar),
          // Two screens hold more than the entry that opens them.
          matching: find.text(
            const {'Findings': 'Security', 'Incidents': 'Alerts'}[entry.key] ??
                entry.key,
          ),
        ),
        findsOneWidget,
        reason: 'the app bar does not say ${entry.key}',
      );
      expect(
        find.byKey(entry.value),
        findsOneWidget,
        reason: '${entry.key} does not show its own body',
      );
    }
  });

  testWidgets('with an older server the app opens on what is firing', (
    tester,
  ) async {
    final session = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    await tester.pumpWidget(
      signedInApp(
        session,
        alerts: ScriptedAlerts(
          incidents: [firing('i1')],
          counts: const IncidentPageCounts(
            open: 1,
            acknowledged: 0,
            resolved: 0,
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    // Not a number written next to the tab list: that number was wrong twice.
    expect(find.byKey(const Key('incident-i1')), findsOneWidget);
    await openDrawer(tester);
    expect(find.byKey(const Key('nav-Overview')), findsNothing);
  });

  testWidgets('the alerts section has the web\'s tabs, in the web\'s order', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    await tester.pumpWidget(signedInApp(s));
    await tester.pumpAndSettle();
    await goTo(tester, 'Incidents');

    // The web keeps all of this on one /alerts page. Four of these were
    // drawer sections of their own here, which made the same product read
    // as a different one.
    final tabs = [
      for (final w in tester.widgetList<Tab>(find.byType(Tab))) (w.text ?? ''),
    ];
    expect(tabs, [
      'Incidents',
      'Sudden changes',
      'Rules',
      'Templates',
      'Channels',
      'Routing',
      'Mutes',
    ]);
  });

  testWidgets('turning a rule off asks first, and says what else happens', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final r = ScriptedRules([rule('r1', openIncidents: 3)]);
    await tester.pumpWidget(signedInApp(s, rules: r));
    await tester.pumpAndSettle();
    await goTo(tester, 'Incidents');
    // Rules are a tab of the alerts section, as on the web.
    await openTab(tester, 'alerts-tab-rules');

    await tester.tap(find.byKey(const Key('rule-switch-r1')));
    await tester.pumpAndSettle();

    // Nothing has happened yet, and the dialog says the part that is not
    // obvious: the open incidents go too.
    expect(r.calls, isEmpty);
    expect(
      find.textContaining('3 open incidents are resolved as well'),
      findsOneWidget,
    );

    await tester.tap(find.byKey(const Key('rule-confirm')));
    await tester.pumpAndSettle();
    expect(r.calls, ['r1:false']);
  });

  testWidgets('cancelling leaves the rule alone', (tester) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final r = ScriptedRules([rule('r1')]);
    await tester.pumpWidget(signedInApp(s, rules: r));
    await tester.pumpAndSettle();
    await goTo(tester, 'Incidents');
    // Rules are a tab of the alerts section, as on the web.
    await openTab(tester, 'alerts-tab-rules');

    await tester.tap(find.byKey(const Key('rule-switch-r1')));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();

    expect(r.calls, isEmpty);
  });

  testWidgets('this device is marked and cannot be ended from the list', (
    tester,
  ) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final sessions = ScriptedSessions([
      deviceSession('s1', current: true),
      deviceSession('s2', name: 'Onur iPad'),
      deviceSession('s3', kind: SessionKind.browser),
    ]);
    await tester.pumpWidget(signedInApp(s, sessions: sessions));
    await tester.pumpAndSettle();
    await goTo(tester, 'Settings');
    // The sessions are on the Güvenlik tab, as on the web: the password
    // change above them is what ends the others. The tab bar scrolls, so
    // the tab has to be brought into view first.
    await openTab(tester, 'settings-tab-security');

    expect(find.text('this device'), findsOneWidget);
    // Ending the current session is signing out, which has its own button;
    // offering it here would leave the app somewhere it does not know how
    // to be.
    expect(find.byKey(const Key('session-end-s1')), findsNothing);
    expect(find.byKey(const Key('session-end-s2')), findsOneWidget);
    expect(find.byKey(const Key('session-end-s3')), findsOneWidget);
  });

  testWidgets('ending another session asks first', (tester) async {
    final s = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    final sessions = ScriptedSessions([
      deviceSession('s1', current: true),
      deviceSession('s2', name: 'Onur iPad'),
    ]);
    await tester.pumpWidget(signedInApp(s, sessions: sessions));
    await tester.pumpAndSettle();
    await goTo(tester, 'Settings');
    await openTab(tester, 'settings-tab-security');

    await tester.tap(find.byKey(const Key('session-end-s2')));
    await tester.pumpAndSettle();
    expect(sessions.calls, isEmpty);

    await tester.tap(find.byKey(const Key('session-confirm')));
    await tester.pumpAndSettle();
    expect(sessions.calls, ['s2']);
  });

  testWidgets('a time in the future does not read as the past', (tester) async {
    late L l;
    await tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: L.localizationsDelegates,
        supportedLocales: L.supportedLocales,
        home: Builder(
          builder: (context) {
            l = L.of(context);
            return const SizedBox.shrink();
          },
        ),
      ),
    );

    final now = DateTime.now().toUtc();
    // Off the unit boundaries on purpose: the clock moves between building
    // these and reading them, and a value sitting exactly on a boundary makes
    // the test flaky rather than strict.
    //
    // Every future timestamp read as "just now" until a mute window made it
    // obvious: the difference is negative and every branch compared it as if
    // it were not.
    expect(relativeTimeOf(l, now.add(const Duration(minutes: 95))), 'in 1 h');
    expect(
      relativeTimeOf(l, now.add(const Duration(minutes: 5, seconds: 30))),
      'in 6 min',
    );
    expect(
      relativeTimeOf(l, now.add(const Duration(days: 3, hours: 5))),
      'in 3 days',
    );
    expect(
      relativeTimeOf(l, now.add(const Duration(seconds: 20))),
      'any moment',
    );
    // The past still reads as the past.
    expect(
      relativeTimeOf(l, now.subtract(const Duration(minutes: 5, seconds: 30))),
      '5m ago',
    );
    expect(
      relativeTimeOf(l, now.subtract(const Duration(seconds: 20))),
      'just now',
    );
  });

  testWidgets('the drawer has the web\'s eight entries, in the web order', (
    tester,
  ) async {
    // Tall enough for every entry to be built at once: this reads the drawn
    // order, so an entry that is merely off-screen would look like one that is
    // in the wrong place.
    await tester.binding.setSurfaceSize(const Size(420, 1800));
    addTearDown(() => tester.binding.setSurfaceSize(null));

    final session = ScriptedSession(stage: SessionStage.signedIn)..me = me();
    await tester.pumpWidget(
      signedInApp(
        session,
        alerts: ScriptedAlerts(
          counts: const IncidentPageCounts(
            open: 2,
            acknowledged: 3,
            resolved: 0,
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    await openDrawer(tester);

    // The order as it is drawn, not "is each of these somewhere": the list
    // mirrors web/src/lib/nav.ts.
    List<String> drawn() => <String>[
      for (final e in find.byType(InkWell).evaluate())
        if ((e.widget.key as ValueKey<String>?)?.value case final String k
            when k.startsWith('nav-'))
          k.substring(4),
    ];

    expect(drawn(), const [
      'Incidents',
      'Infrastructure',
      'Applications',
      'Explore',
      'Checks',
      'Security',
      'Dashboards',
      'Administration',
    ]);
    // Only what nobody has taken counts.
    expect(
      find.descendant(
        of: find.byKey(const Key('open-incidents')),
        matching: find.text('2'),
      ),
      findsOneWidget,
    );

    for (final g in drawerGroups) {
      await tester.tap(find.byKey(Key('nav-$g')));
      await tester.pumpAndSettle();
    }
    expect(drawn(), const [
      'Incidents',
      'Infrastructure',
      'Hosts',
      'Containers',
      'Kubernetes',
      'Databases',
      'Integrations',
      'Applications',
      'APM',
      'Web (RUM)',
      'Profiling',
      'Explore',
      'Logs',
      'Traces',
      'Metrics',
      'Query',
      'Inventory search',
      'Checks',
      'SLOs',
      'Synthetics',
      'Job monitoring',
      'Security',
      'Vulnerabilities',
      'Findings',
      'Dashboards',
      'Administration',
      'Add data',
      'Fleet',
      'Costs',
      'Settings',
      'Alert settings',
    ]);
    // Every screen the shell builds can be reached.
    expect({
      for (final n in navTree) ...[?n.id, ...n.ids],
    }, NavId.values.toSet());

    // The tabs that are set up once are an entry of their own.
    await tester.tap(find.byKey(const Key('nav-Alert settings')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('alerts-tab-rules')), findsOneWidget);
    expect(
      tester.widget<TabBar>(find.byType(TabBar).first).controller!.index,
      alertsRulesTab,
    );
  });
}
