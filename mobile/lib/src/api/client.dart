// The HTTP client for one openlog installation. Everything the app reads goes
// through here so that address handling, bearer tokens, the organization header
// and error mapping exist once.
import 'dart:async';
import 'dart:convert';
import 'dart:io' show HandshakeException, SocketException;

import 'package:http/http.dart' as http;

import '../time_range.dart';
import 'schema.g.dart';

/// The address the app offers first. openlog is self-hosted, so this is a
/// pre-filled box and never a requirement: anyone running their own server
/// replaces it, and nothing else in the app knows this host is special -- no
/// certificate pinning, no code path of its own.
const defaultBaseUrl = 'https://apm.resoft.org';

/// A request that reached a server and came back as a failure.
///
/// Deliberately tolerant, because this is the one shape the contract cannot
/// promise: a 502 can come from a proxy as an HTML page and a captive portal
/// can answer anything at all. [code] and [message] are filled in when the body
/// is an openlog error and left to a plain description of the status when it is
/// not, so a screen always has something true to show.
class ApiException implements Exception {
  ApiException(
    this.status, {
    this.code = '',
    String? message,
    this.retryable = false,
    this.pendingToken = '',
  }) : message = message ?? 'the server answered $status';

  /// HTTP status, or 0 when the request never got an answer.
  final int status;

  /// openlog's error code (`unauthenticated`, `permission_denied`, …), or empty
  /// when the body was not an openlog error.
  final String code;
  final String message;

  /// The server said the same request is expected to succeed later.
  final bool retryable;

  /// With [code] `two_factor_required`: what a sign-in continues with.
  final String pendingToken;

  bool get isUnauthenticated => status == 401;

  /// This device may do it after the person has proved themselves again.
  bool get needsStepUp => code == 'step_up_required';

  /// The same, but for this one request, however recent the last proof is
  /// (D-198): what it makes outlives the ten minutes of a step-up.
  bool get needsConfirmation => code == 'confirmation_required';
  bool get isForbidden => status == 403;

  /// The server has no such endpoint, as opposed to no such record. The app
  /// talks to servers older than it, and "this is gone" would be a false thing
  /// to say about a feature that server has not got yet.
  ///
  /// The server's catch-all for `/api/` answers exactly this message, where a
  /// missing record names what is missing ("slo not found"); a proxy's 404 has
  /// no openlog code at all.
  bool get noSuchEndpoint =>
      status == 405 ||
      (status == 404 && (code.isEmpty || message == 'no such endpoint'));

  @override
  String toString() => message;
}

/// The findings that are counted and not listed as work (`VulnWaiting` of the
/// contract, which only a parameter uses).
enum VulnWaiting {
  noFix('no_fix'),
  subscription('subscription'),
  oldKernels('old_kernels'),
  low('low');

  const VulnWaiting(this.wire);
  final String wire;
}

/// A template rendered into a rule, before anybody stores it.
///
/// [rule] is the server's own JSON, kept verbatim: it goes back to the server
/// twice, once to be previewed and once to be created, and anything this app
/// does not understand has to survive both trips.
class RenderedRule {
  const RenderedRule({
    required this.rule,
    required this.name,
    required this.type,
    this.severity,
    this.reference,
  });

  final Map<String, Object?> rule;
  final String name;
  final AlertRuleType type;
  final AlertSeverity? severity;

  /// Ratio templates: the metric the threshold was computed from, its latest
  /// value and the ratio. Shown because "80% of what" is the question.
  final AlertTemplateRenderReference? reference;
}

/// The address could not be reached at all: no DNS, no route, TLS refused,
/// or nothing answered in time. Separate from [ApiException] because the thing
/// to tell the person is different -- check the address, not your password.
class ApiUnreachable implements Exception {
  ApiUnreachable(this.baseUrl, this.cause);

  final String baseUrl;
  final Object cause;

  @override
  String toString() => 'cannot reach $baseUrl: $cause';
}

/// Turns what a person types into a base URL, or throws [FormatException].
///
/// People type `apm.resoft.org`, paste `https://apm.resoft.org/` and sometimes
/// paste a whole page URL. Guessing wrong here looks like the server being
/// down, which is the most expensive error on the first screen, so each rule is
/// deliberate rather than convenient.
String normalizeBaseUrl(String input) {
  var s = input.trim();
  if (s.isEmpty) {
    throw const FormatException('type the address of your openlog server');
  }
  // No scheme means https. Plain http stays http: a self-hosted install on a
  // private network is a real case, and silently upgrading it would fail in a
  // way that reads as "wrong address".
  if (!s.contains('://')) s = 'https://$s';
  final u = Uri.tryParse(s);
  if (u == null || u.host.isEmpty) {
    throw const FormatException('that does not look like an address');
  }
  if (u.scheme != 'https' && u.scheme != 'http') {
    throw FormatException(
      'the address must start with https:// or http://, not ${u.scheme}://',
    );
  }
  // A path is kept, because an install can live under one (/openlog), but the
  // query and fragment of a pasted page URL are not part of an address.
  var path = u.path;
  while (path.endsWith('/')) {
    path = path.substring(0, path.length - 1);
  }
  return Uri(
    scheme: u.scheme,
    host: u.host,
    port: u.hasPort ? u.port : null,
    path: path,
  ).toString();
}

/// One openlog installation, at one address, with at most one signed-in device
/// session.
class OpenlogClient {
  OpenlogClient({
    required String baseUrl,
    http.Client? httpClient,
    this.timeout = const Duration(seconds: 20),
  }) : baseUrl = normalizeBaseUrl(baseUrl),
       _http = httpClient ?? http.Client();

  final String baseUrl;
  final Duration timeout;
  final http.Client _http;

  /// The device session token (`olm_…`), or null while signed out.
  String? token;

  /// The organization to act in, for a person who belongs to several.
  String? orgId;

  /// An operator's read-only view of another organization. The server then
  /// takes the organization from it, and records what is looked at.
  String? supportSession;

  /// Called when the server says that the support view has ended.
  void Function()? onSupportEnded;

  /// Asks the person to prove themselves again when the server wants that for
  /// what was just tried (D-181), and answers whether they did. The request is
  /// then sent once more. Null while there is no screen to ask on.
  ///
  /// Here rather than on every screen: what needs it is the server's to say.
  Future<bool> Function()? onStepUp;

  /// The question being asked now, which every request in that time waits for.
  Future<bool>? _steppingUp;

  /// The request that led to the question, as the server wants it named. It is
  /// always sent along, so that one that needs a proof of its own after all is
  /// not asked about twice.
  String? _confirming;

  /// What [stepUp] got for it. It works once.
  String? _confirmation;

  /// Whether the question is about that one request, rather than about the next
  /// ten minutes.
  bool confirmingOnce = false;

  void close() => _http.close();

  /// The window every ranged request carries, or null while nothing has
  /// chosen one (tests, sign-in). Set by the app shell from the range
  /// picker.
  ///
  /// A function, not a value: a relative range has to be resolved when
  /// the request is made, or "the last hour" would freeze at the moment
  /// it was picked.
  TimeRange Function()? window;

  /// The window resolved now, as `from`/`to`. A list paged by cursor reads
  /// it once and sends the same one with every page, as the browser does:
  /// "the last hour" moved on between two pages would be a different list.
  Map<String, String>? windowQuery() => window?.call().query(DateTime.now());

  Uri _uri(String path) {
    final uri = Uri.parse('$baseUrl$path');
    final range = window?.call();
    // Only the paths the contract gives a `from`/`to`, and only when the
    // caller did not set its own window (the correlation screen asks
    // about an incident's window, not the screen's). Nor to product
    // analytics, which reads over days and months: the contract lets it take
    // a window, but a server too old for `days` would answer the picked hour.
    if (range == null ||
        !pathTakesRange(uri.path) ||
        uri.path.startsWith('/api/v1/analytics/') ||
        uri.queryParameters.containsKey('from') ||
        uri.queryParameters.containsKey('to')) {
      return uri;
    }
    return uri.replace(
      queryParameters: {...uri.queryParameters, ...range.query(DateTime.now())},
    );
  }

  Map<String, String> _headers(String path, {bool json = false}) {
    final h = <String, String>{'accept': 'application/json'};
    if (json) h['content-type'] = 'application/json';
    // No CSRF header: a device session is a bearer credential, and no other
    // site can make a request carry an Authorization header.
    final t = token;
    if (t != null) h['authorization'] = 'Bearer $t';
    final o = orgId;
    if (o != null) h['x-openlog-org-id'] = o;
    final support = supportSession;
    if (support != null && !path.startsWith('/api/v1/operator/')) {
      h['x-openlog-support-session'] = support;
    }
    return h;
  }

  /// What this address allows, and whether it is an openlog server at all.
  ///
  /// The first call the app makes against a typed address: it needs no
  /// credentials, so it both proves the address and shapes the sign-in screen
  /// (is sign-up offered, how long must a password be, is there a CAPTCHA, is
  /// single sign-on available).
  Future<AuthConfig> authConfig() async =>
      AuthConfig.fromJson(await _send('GET', '/api/v1/auth/config'));

  /// Signs in and keeps the returned token for the calls that follow.
  ///
  /// [deviceName] is what the person will see in their session list on the web,
  /// and what they will pick out when signing one device out, so it is the
  /// device's own name rather than anything this app invents.
  Future<DeviceSession> signIn({
    required String email,
    required String password,
    required String deviceName,
  }) async {
    final body = await _send(
      'POST',
      '/api/v1/auth/device',
      body: {'email': email, 'password': password, 'device_name': deviceName},
    );
    return _keep(DeviceSession.fromJson(body));
  }

  /// The second step for an account with two-factor sign-in: [pendingToken]
  /// comes from the [ApiException] the first one ended with, [code] from the
  /// authenticator app or the recovery codes.
  Future<DeviceSession> signInCode({
    required String pendingToken,
    required String code,
  }) async => _keep(
    DeviceSession.fromJson(
      await _send(
        'POST',
        '/api/v1/auth/device/code',
        body: {'pending_token': pendingToken, 'code': code},
      ),
    ),
  );

  /// Proves again who holds this device, so that it may make sensitive changes
  /// for a few minutes, and for the request that led to it. Answers until when.
  Future<StepUp> stepUp({required String password, String code = ''}) async {
    final state = StepUp.fromJson(
      await _send(
        'POST',
        '/api/v1/auth/device/elevation',
        body: {
          'password': password,
          if (code.isNotEmpty) 'code': code,
          'request': ?_confirming,
        },
      ),
    );
    _confirmation = state.confirmation;
    return state;
  }

  Future<void> endStepUp() => _send('DELETE', '/api/v1/auth/device/elevation');

  /// Whether an address signs in with single sign-on, and where.
  Future<SSODiscovery> discoverSso(String email) async => SSODiscovery.fromJson(
    await _send('POST', '/api/v1/auth/sso/discover', body: {'email': email}),
  );

  /// Where the phone's browser goes to sign in. [challenge] is the hash of the
  /// secret that [finishSso] shows (sso_sign_in.dart).
  Future<SSODeviceStart> startSso({
    required String email,
    required String challenge,
    required String deviceName,
  }) async => SSODeviceStart.fromJson(
    await _send(
      'POST',
      '/api/v1/auth/sso/device/start',
      body: {
        'email': email,
        'code_challenge': challenge,
        'device_name': deviceName,
      },
    ),
  );

  /// Exchanges the code the browser came back with for a session.
  Future<DeviceSession> finishSso({
    required String code,
    required String verifier,
  }) async => _keep(
    DeviceSession.fromJson(
      await _send(
        'POST',
        '/api/v1/auth/sso/device',
        body: {'code': code, 'code_verifier': verifier},
      ),
    ),
  );

  /// Whether this session came from single sign-on, and whether the identity
  /// provider can be told that it ends.
  Future<SSOSessionInfo> ssoSession() async =>
      SSOSessionInfo.fromJson(await _send('GET', '/api/v1/auth/sso/session'));

  /// Ends this session, the person's others of the same connection, and says
  /// where the one at the identity provider ends.
  Future<SSOLogoutResult> ssoLogout() async => SSOLogoutResult.fromJson(
    await _send('POST', '/api/v1/auth/sso/logout', body: const {}),
  );

  /// What an invitation is for. 404 when it is not good any more.
  Future<InvitationLookup> lookupInvitation(String token) async =>
      InvitationLookup.fromJson(
        await _send(
          'POST',
          '/api/v1/invitations/lookup',
          body: {'token': token},
        ),
      );

  /// Joins the organization and signs this device in. [password] is a new one,
  /// or the one the address already has.
  Future<DeviceSession> acceptInvitation({
    required String token,
    required String password,
    required String deviceName,
    String name = '',
    String code = '',
    required String email,
  }) async {
    final answer = await _send(
      'POST',
      '/api/v1/invitations/accept',
      body: {
        'token': token,
        'password': password,
        if (name.isNotEmpty) 'name': name,
        if (code.isNotEmpty) 'code': code,
        'device_name': deviceName,
      },
    );
    if (answer is Map && answer['token'] is String) {
      return _keep(DeviceSession.fromJson(answer));
    }
    // An older server, which answered a browser: joined, and not signed in here.
    return signIn(email: email, password: password, deviceName: deviceName);
  }

  /// Confirms an e-mail address with the code of the link that went to it.
  Future<void> verifyEmail(String token) =>
      _send('POST', '/api/v1/auth/verify-email', body: {'token': token});

  /// The same for a domain of single sign-on. Answers which one.
  Future<String> verifySsoDomainLink(String token) async {
    final answer = await _send(
      'POST',
      '/api/v1/sso/domains/verify-email',
      body: {'token': token},
    );
    return answer is Map ? '${answer['domain'] ?? ''}' : '';
  }

  DeviceSession _keep(DeviceSession session) {
    token = session.token;
    orgId = session.me.organization?.id;
    return session;
  }

  /// Creates an account and the organization it owns, then signs this device in.
  ///
  /// Two calls, because POST /api/v1/auth/signup answers the way the web needs
  /// it to -- a session cookie -- and a phone needs a bearer token. Signing in
  /// straight afterwards with the same credentials is the whole difference.
  ///
  /// `organization_name` is required by the contract, so this button creates an
  /// installation owner rather than a user: someone invited to an existing
  /// organization has an invitation ([acceptInvitation]).
  Future<DeviceSession> signUp({
    required String email,
    required String password,
    required String name,
    required String organizationName,
    required String deviceName,
  }) async {
    await _send(
      'POST',
      '/api/v1/auth/signup',
      body: {
        'email': email,
        'password': password,
        'name': name,
        'organization_name': organizationName,
      },
    );
    return signIn(email: email, password: password, deviceName: deviceName);
  }

  /// Who the token belongs to, which organizations they are in and their role
  /// in the selected one. Read on every start, because a role change or a
  /// removed membership applies to the next request.
  Future<Me> me() async => Me.fromJson(await _send('GET', '/api/v1/auth/me'));

  /// What is firing, newest first.
  ///
  /// [states] is what the on-call screen asks for: `open` and `acknowledged`,
  /// never `resolved`, because a resolved incident is history and this is a
  /// screen about now. The counts come back for all of them regardless, which
  /// is how the screen can say "and 12 resolved today" without a second page.
  Future<IncidentPage> incidents({
    List<String> states = const ['open', 'acknowledged'],
    int limit = 50,
    String? cursor,
  }) async {
    final query = <String, String>{'limit': '$limit'};
    if (states.isNotEmpty) query['state'] = states.join(',');
    if (cursor != null && cursor.isNotEmpty) query['cursor'] = cursor;
    final path =
        '/api/v1/alerts/incidents?${Uri(queryParameters: query).query}';
    return IncidentPage.fromJson(await _send('GET', path));
  }

  /// Takes an incident, which stops its re-notifications.
  ///
  /// Idempotent on the server, and 409 when the incident has already resolved
  /// -- which is a race the screen should report rather than hide, since the
  /// person pressed a button about something that is no longer true.
  Future<void> acknowledgeIncident(String id) => _send(
    'POST',
    '/api/v1/alerts/incidents/${Uri.encodeComponent(id)}/acknowledge',
  );

  /// The caller's own sessions: this phone, their browsers, their other
  /// devices.
  Future<SessionPage> sessions() async =>
      SessionPage.fromJson(await _send('GET', '/api/v1/sessions'));

  /// Ends one of them. The phone in a taxi is the case this exists for.
  Future<void> revokeSession(String id) =>
      _send('DELETE', '/api/v1/sessions/${Uri.encodeComponent(id)}');

  /// The routing rules, in evaluation order: where a page goes, and why it
  /// went where it did.
  Future<AlertRoutingRulePage> alertRoutingRules() async =>
      AlertRoutingRulePage.fromJson(
        await _send('GET', '/api/v1/alerts/routing-rules'),
      );

  /// Sets the evaluation order. Every rule of the organization has to be in
  /// the list exactly once -- the server checks, and a partial list is a 400
  /// rather than a quiet reshuffle.
  Future<void> reorderAlertRoutingRules(List<String> ids) =>
      _send('POST', '/api/v1/alerts/routing-rules/reorder', body: {'ids': ids});

  /// Turns one on or off.
  ///
  /// There is no enable endpoint, so this is a PUT of the whole rule; the
  /// other fields are sent back as they came to avoid editing them by
  /// omission.
  Future<void> setAlertRoutingRuleEnabled(
    AlertRoutingRule rule, {
    required bool enabled,
  }) => _send(
    'PUT',
    '/api/v1/alerts/routing-rules/${Uri.encodeComponent(rule.id)}',
    body: {
      'name': rule.name,
      'position': rule.position,
      'enabled': enabled,
      'is_default': rule.isDefault,
      'channel_ids': rule.channelIds,
      'match': rule.match.toJson(),
    },
  );

  /// Stores a routing rule, an `AlertRoutingRuleInput` of the contract.
  Future<void> createAlertRoutingRule(Map<String, Object?> input) =>
      _send('POST', '/api/v1/alerts/routing-rules', body: input);

  Future<void> updateAlertRoutingRule(String id, Map<String, Object?> input) =>
      _send(
        'PUT',
        '/api/v1/alerts/routing-rules/${Uri.encodeComponent(id)}',
        body: input,
      );

  Future<void> deleteAlertRoutingRule(String id) => _send(
    'DELETE',
    '/api/v1/alerts/routing-rules/${Uri.encodeComponent(id)}',
  );

  /// The mute windows: what is silenced, and until when. The ones that ended
  /// too, as on the web, which sorts them last.
  Future<AlertMutePage> alertMutes() async => AlertMutePage.fromJson(
    await _send('GET', '/api/v1/alerts/mutes?include_expired=true'),
  );

  /// Stores a mute from the whole form: an [AlertMuteInput] of the contract.
  Future<void> createAlertMuteFrom(Map<String, Object?> input) =>
      _send('POST', '/api/v1/alerts/mutes', body: input);

  /// Writes over one. The whole mute goes back, so what the form does not
  /// touch has to be in [input] as it came.
  Future<AlertMute> updateAlertMute(
    String id,
    Map<String, Object?> input,
  ) async => AlertMute.fromJson(
    await _send(
      'PUT',
      '/api/v1/alerts/mutes/${Uri.encodeComponent(id)}',
      body: input,
    ),
  );

  /// When a schedule nobody saved yet would next silence alerting.
  Future<AlertMuteOccurrencePage> previewAlertMute(
    Map<String, Object?> schedule,
  ) async => AlertMuteOccurrencePage.fromJson(
    await _send(
      'POST',
      '/api/v1/alerts/mutes/preview',
      body: {'schedule': schedule},
    ),
  );

  /// Silences alerting until [endsAt], optionally only for [ruleIds].
  ///
  /// `starts_at` is sent explicitly rather than left out: the server would
  /// reject the body without it, and "now" has to be this device's idea of
  /// now, in UTC, so a phone in another timezone does not open a window in
  /// the past.
  Future<void> createAlertMute({
    required String name,
    required DateTime startsAt,
    required DateTime endsAt,
    List<String> ruleIds = const [],
    String comment = '',
  }) => _send(
    'POST',
    '/api/v1/alerts/mutes',
    body: {
      'name': name,
      'starts_at': startsAt.toUtc().toIso8601String(),
      'ends_at': endsAt.toUtc().toIso8601String(),
      if (comment.isNotEmpty) 'comment': comment,
      if (ruleIds.isNotEmpty) 'rule_ids': ruleIds,
    },
  );

  /// Ends one, by deleting it.
  Future<void> deleteAlertMute(String id) =>
      _send('DELETE', '/api/v1/alerts/mutes/${Uri.encodeComponent(id)}');

  /// Sudden changes that openlog found without a rule, what goes on first.
  Future<AnomalyPage> anomalies({
    String state = 'active',
    String area = '',
    int limit = 50,
    int offset = 0,
  }) async => AnomalyPage.fromJson(
    await _send(
      'GET',
      '/api/v1/anomalies?${Uri(queryParameters: {'state': state, if (area.isNotEmpty) 'area': area, 'limit': '$limit', if (offset > 0) 'offset': '$offset'}).query}',
    ),
  );

  /// One of them, with its curve and the normal range.
  Future<AnomalyDetail> anomaly(String id) async => AnomalyDetail.fromJson(
    await _send('GET', '/api/v1/anomalies/${Uri.encodeComponent(id)}'),
  );

  /// "This is normal": once, for this signal, or for the whole subject.
  Future<void> markAnomalyExpected(String id, String scope) => _send(
    'POST',
    '/api/v1/anomalies/${Uri.encodeComponent(id)}/expected',
    body: {'scope': scope},
  );

  Future<AnomalySettings> anomalySettings() async => AnomalySettings.fromJson(
    await _send('GET', '/api/v1/anomalies/settings'),
  );

  /// Replaces them all: what is not in `muted` any more is reported again.
  Future<AnomalySettings> updateAnomalySettings(
    Map<String, Object?> input,
  ) async => AnomalySettings.fromJson(
    await _send('PUT', '/api/v1/anomalies/settings', body: input),
  );

  /// The named date lists a recurring mute skips, ordered by name.
  Future<AlertHolidayCalendarPage> alertHolidayCalendars() async =>
      AlertHolidayCalendarPage.fromJson(
        await _send('GET', '/api/v1/alerts/holiday-calendars'),
      );

  /// Creates one.
  ///
  /// `description` is sent even when empty: the contract does not require it,
  /// but an edit that clears the description has to reach the server as an
  /// empty string rather than as "leave it alone".
  Future<void> createAlertHolidayCalendar({
    required String name,
    required String description,
    required List<String> dates,
  }) => _send(
    'POST',
    '/api/v1/alerts/holiday-calendars',
    body: {'name': name, 'description': description, 'dates': dates},
  );

  /// Replaces one. Mutes that use it pick up the new dates at their next check.
  Future<void> updateAlertHolidayCalendar(
    String id, {
    required String name,
    required String description,
    required List<String> dates,
  }) => _send(
    'PUT',
    '/api/v1/alerts/holiday-calendars/${Uri.encodeComponent(id)}',
    body: {'name': name, 'description': description, 'dates': dates},
  );

  /// Deletes one. The server answers 409 while a mute still references it.
  Future<void> deleteAlertHolidayCalendar(String id) => _send(
    'DELETE',
    '/api/v1/alerts/holiday-calendars/${Uri.encodeComponent(id)}',
  );

  /// The delivery log: notifications with their attempts, newest first.
  ///
  /// [channelId] and [status] are the server's own filters rather than a
  /// local one, because the limit is applied before any filtering -- asking
  /// for 200 and then keeping the failures would show the failures among the
  /// last 200 notifications, not the last 200 failures.
  Future<AlertDeliveryPage> alertDeliveries({
    String channelId = '',
    String status = '',
    int limit = 200,
  }) async => AlertDeliveryPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/alerts/deliveries',
        '',
        extra: {
          if (channelId.isNotEmpty) 'channel_id': channelId,
          if (status.isNotEmpty) 'status': status,
          'limit': '$limit',
        },
      ),
    ),
  );

  /// The notification channels, with their secrets masked by the server.
  Future<AlertChannelPage> alertChannels() async =>
      AlertChannelPage.fromJson(await _send('GET', '/api/v1/alerts/channels'));

  /// Stores a channel, an `AlertChannelInput` of the contract. The answer
  /// carries a signing secret the server made, and only this once.
  Future<AlertChannel> createAlertChannel(Map<String, Object?> input) async =>
      AlertChannel.fromJson(
        await _send('POST', '/api/v1/alerts/channels', body: input),
      );

  /// Writes over one. A secret that is not in [input] stays as it is.
  Future<AlertChannel> updateAlertChannel(
    String id,
    Map<String, Object?> input,
  ) async => AlertChannel.fromJson(
    await _send(
      'PUT',
      '/api/v1/alerts/channels/${Uri.encodeComponent(id)}',
      body: input,
    ),
  );

  Future<void> deleteAlertChannel(String id) =>
      _send('DELETE', '/api/v1/alerts/channels/${Uri.encodeComponent(id)}');

  /// Sends a test notification through one, synchronously and without
  /// retries.
  ///
  /// A 200 does not mean it worked: the body carries `success`, and a channel
  /// whose receiver refused answers 200 with success false. Treating the
  /// status code as the answer would tell someone their pager works when it
  /// does not.
  Future<AlertChannelTestResult> testAlertChannel(String id) async =>
      AlertChannelTestResult.fromJson(
        await _send(
          'POST',
          '/api/v1/alerts/channels/${Uri.encodeComponent(id)}/test',
        ),
      );

  /// The recommended templates, which is how a rule gets made on a phone.
  ///
  /// Making one from scratch means choosing a metric, an aggregation, a
  /// window and two thresholds; a template is the same rule with the choices
  /// already made by someone who knew the metric.
  Future<AlertTemplatePage> alertTemplates({String category = ''}) async =>
      AlertTemplatePage.fromJson(
        await _send(
          'GET',
          _listPath(
            '/api/v1/alerts/templates',
            '',
            extra: {if (category.isNotEmpty) 'category': category},
          ),
        ),
      );

  /// Which rule types this installation can use, and why not when it cannot.
  Future<AlertRuleTypePage> alertRuleTypes() async =>
      AlertRuleTypePage.fromJson(
        await _send('GET', '/api/v1/alerts/rule-types'),
      );

  /// Turns a template and its values into a rule nobody has stored yet.
  ///
  /// [language] is the language of the generated name and description, so a
  /// rule made from a Turkish phone reads as Turkish on the web too.
  Future<RenderedRule> renderAlertTemplate(
    String id, {
    required Map<String, Object?> params,
    required String language,
    List<String> channelIds = const [],
  }) async {
    final body = await _send(
      'POST',
      '/api/v1/alerts/templates/${Uri.encodeComponent(id)}/render',
      body: {
        'params': params,
        'language': language,
        if (channelIds.isNotEmpty) 'channel_ids': channelIds,
      },
    );
    final parsed = AlertTemplateRender.fromJson(body);
    // The rule is kept exactly as it arrived and sent on untouched. Parsing
    // it into the typed input and writing that back would quietly drop any
    // condition field this app's copy of the contract does not know about --
    // and a rule with a field missing is a different rule.
    final raw = (body as Map<String, Object?>)['rule'];
    return RenderedRule(
      rule: raw is Map<String, Object?> ? raw : const {},
      reference: parsed.reference,
      name: parsed.rule.name,
      severity: parsed.rule.severity,
      type: parsed.rule.type,
    );
  }

  /// What a rule would have done over the last [hours] hours, without storing
  /// it. Viewer is enough: this reads telemetry, it does not change anything.
  Future<AlertRulePreview> previewAlertRule(
    Map<String, Object?> rule, {
    int hours = 6,
  }) async => AlertRulePreview.fromJson(
    await _send(
      'POST',
      '/api/v1/alerts/rules/preview',
      body: {'rule': rule, 'hours': hours},
    ),
  );

  /// Stores it. The body is the rendered rule as the server wrote it.
  Future<void> createAlertRule(Map<String, Object?> rule) =>
      _send('POST', '/api/v1/alerts/rules', body: rule);

  /// Writes over one. `version` in [rule] is the one that was read, and the
  /// server answers 409 when somebody changed the rule since.
  Future<void> updateAlertRule(String id, Map<String, Object?> rule) => _send(
    'PUT',
    '/api/v1/alerts/rules/${Uri.encodeComponent(id)}',
    body: rule,
  );

  Future<void> deleteAlertRule(String id) =>
      _send('DELETE', '/api/v1/alerts/rules/${Uri.encodeComponent(id)}');

  /// The metrics reported in the last day, for picking one in a rule.
  Future<List<MetricMeta>> metricNames() async {
    final now = DateTime.now().millisecondsSinceEpoch;
    return MetricNamePage.fromJson(
      await _send(
        'GET',
        '/api/v1/metrics/names?from=${now - 86400000}&to=$now',
      ),
    ).names;
  }

  /// The rules behind the incidents, ordered by name.
  Future<AlertRulePage> alertRules() async =>
      AlertRulePage.fromJson(await _send('GET', '/api/v1/alerts/rules'));

  /// Turns a rule on, or off.
  ///
  /// Disabling resolves the rule's open incidents with reason `rule_disabled`
  /// -- the server says so, and it is not what "stop paging me" sounds like,
  /// so the screen has to say it before the tap, not after.
  Future<void> setAlertRuleEnabled(String id, {required bool enabled}) => _send(
    'POST',
    // One literal: check-parity.py reads a path to the closing quote, and split
    // in two it saw a POST to the rule itself instead of these two endpoints.
    '/api/v1/alerts/rules/${Uri.encodeComponent(id)}/${enabled ? 'enable' : 'disable'}',
  );

  /// One rule, and the state of each series it is watching.
  Future<AlertRuleDetail> alertRule(String id) async =>
      AlertRuleDetail.fromJson(
        await _send('GET', '/api/v1/alerts/rules/${Uri.encodeComponent(id)}'),
      );

  /// What a rule's evaluations found between [from] and [to].
  Future<AlertRuleEvaluations> alertRuleEvaluations(
    String id, {
    required DateTime from,
    required DateTime to,
  }) async => AlertRuleEvaluations.fromJson(
    await _send(
      'GET',
      '/api/v1/alerts/rules/${Uri.encodeComponent(id)}/evaluations'
          '?from=${from.millisecondsSinceEpoch}&to=${to.millisecondsSinceEpoch}',
    ),
  );

  /// One incident with its timeline and what the server tried to deliver.
  ///
  /// The list row already says what is firing; this is what turns the row into
  /// a story -- when it opened, who took it, which channel failed and why.
  Future<AlertIncidentDetail> incident(String id) async =>
      AlertIncidentDetail.fromJson(
        await _send(
          'GET',
          '/api/v1/alerts/incidents/${Uri.encodeComponent(id)}',
        ),
      );

  /// Closes an incident, with an optional note on the timeline.
  ///
  /// 409 like [acknowledgeIncident]: someone else, or the server itself, got
  /// there first. A still-breaching series opens a new incident, so this is
  /// not a way to silence anything -- which is why the screen says so.
  Future<void> resolveIncident(String id, {String note = ''}) => _send(
    'POST',
    '/api/v1/alerts/incidents/${Uri.encodeComponent(id)}/resolve',
    body: note.isEmpty ? null : {'note': note},
  );

  /// Adds a note to the incident's timeline.
  Future<void> addIncidentNote(String id, String text) => _send(
    'POST',
    '/api/v1/alerts/incidents/${Uri.encodeComponent(id)}/notes',
    body: {'text': text},
  );

  /// Services with spans in the last hour, with their RED metrics.
  ///
  /// The range is left to the server's default (now - 1h), which is the window
  /// an on-call screen wants: what is happening, not what happened.
  Future<ServicePage> services({
    String q = '',
    String sort = 'name',
    String dir = 'asc',
    int limit = 50,
    int offset = 0,
  }) async {
    final query = <String, String>{
      'sort': sort,
      'dir': dir,
      'limit': '$limit',
      if (offset > 0) 'offset': '$offset',
    };
    if (q.isNotEmpty) query['q'] = q;
    final suffix = query.isEmpty ? '' : '?${Uri(queryParameters: query).query}';
    return ServicePage.fromJson(
      await _send('GET', '/api/v1/apm/services$suffix'),
    );
  }

  /// Golden signals of one service: totals plus the timeseries behind them.
  ///
  /// The window is the server's default, the same hour [services] uses, so a
  /// number on the list and a number on the detail screen cannot disagree.
  Future<ApmOverview> serviceOverview(String name) async =>
      ApmOverview.fromJson(
        await _send(
          'GET',
          '/api/v1/apm/services/${Uri.encodeComponent(name)}/overview',
        ),
      );

  /// What is actually breaking in that service: the error inbox, grouped.
  ///
  /// The window is the server's default again, and the workflow filters the
  /// web offers are left out on purpose -- a phone reads the inbox, it does
  /// not triage it.
  Future<ApmErrorInbox> serviceErrors(String name) async =>
      ApmErrorInbox.fromJson(
        await _send(
          'GET',
          '/api/v1/apm/services/${Uri.encodeComponent(name)}/errors',
        ),
      );

  /// Where the service runs: its instances, and the hosts that reported it.
  Future<ApmServiceDetail> apmService(String service) async =>
      ApmServiceDetail.fromJson(
        await _send(
          'GET',
          '/api/v1/apm/services/${Uri.encodeComponent(service)}',
        ),
      );

  /// Its Apdex threshold, and whether it is the organization's default.
  Future<ApmSettings> apmServiceSettings(String service) async =>
      ApmSettings.fromJson(
        await _send(
          'GET',
          '/api/v1/apm/services/${Uri.encodeComponent(service)}/settings',
        ),
      );

  /// Sets it. Admin or owner; 404 where there is nothing to store settings
  /// in (static auth mode).
  Future<ApmSettings> putApmServiceSettings(
    String service, {
    required int apdexTMs,
  }) async => ApmSettings.fromJson(
    await _send(
      'PUT',
      '/api/v1/apm/services/${Uri.encodeComponent(service)}/settings',
      body: {'apdex_t_ms': apdexTMs},
    ),
  );

  /// The containers the service's spans came from.
  Future<ApmServiceContainerPage> apmServiceContainers(String service) async =>
      ApmServiceContainerPage.fromJson(
        await _send(
          'GET',
          '/api/v1/apm/services/${Uri.encodeComponent(service)}/containers',
        ),
      );

  /// And the pods those containers belong to.
  Future<ApmServicePodPage> apmServicePods(String service) async =>
      ApmServicePodPage.fromJson(
        await _send(
          'GET',
          '/api/v1/apm/services/${Uri.encodeComponent(service)}/kubernetes',
        ),
      );

  /// When each version of a service first appeared.
  Future<ApmDeploymentPage> apmDeployments({required String service}) async =>
      ApmDeploymentPage.fromJson(
        await _send(
          'GET',
          '/api/v1/apm/services/${Uri.encodeComponent(service)}/deployments',
        ),
      );

  /// What one deployment did: the half hour before it against the half hour
  /// after, and the error groups first seen since.
  ///
  /// [at] is sent as unix milliseconds, which the server truncates to the
  /// minute -- the same value its own deployment list carries, so the
  /// comparison is of the deployment that was tapped and not of a timestamp
  /// this app re-formatted.
  Future<ApmDeploymentCompare> apmDeploymentCompare({
    required String service,
    required int atMillis,
    String window = '30m',
    String? namespace,
    String? environment,
  }) async => ApmDeploymentCompare.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/apm/services/${Uri.encodeComponent(service)}'
            '/deployments/compare',
        '',
        extra: {
          'at': '$atMillis',
          'window': window,
          // Exact when given, and an empty one is a value of its own: the
          // server reads a blank environment as "the rows that have none",
          // and leaving it out as "all of them".
          'namespace': ?namespace,
          'environment': ?environment,
        },
      ),
    ),
  );

  /// The transactions of one service: what it spends its time on.
  ///
  /// `time` is the server's default sort and means "by time consumed",
  /// which is the one that answers "where does the service's time go".
  Future<ApmTransactionPage> apmTransactions({
    required String service,
    String sort = 'time',
    String dir = 'desc',
    int limit = 50,
    int offset = 0,
  }) async => ApmTransactionPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/apm/services/${Uri.encodeComponent(service)}/transactions',
        '',
        extra: {
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  /// One transaction: its totals, its series, its latency distribution and
  /// the slowest traces of it.
  Future<ApmTransactionDetail> apmTransaction({
    required String service,
    required String name,
  }) async => ApmTransactionDetail.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/apm/services/${Uri.encodeComponent(service)}/transaction',
        '',
        extra: {'name': name},
      ),
    ),
  );

  /// The database statements one service runs, normalized by the server.
  Future<ApmDbQueryPage> apmServiceDatabases({
    required String service,
    String sort = 'time',
    String dir = 'desc',
    int limit = 50,
    int offset = 0,
  }) async => ApmDbQueryPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/apm/services/${Uri.encodeComponent(service)}/databases',
        '',
        extra: {
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  /// The statements of every service, as the applications measured them, so
  /// with no connection to the database server. 404 on a server older than
  /// this list.
  Future<ApmDbQueryPage> apmDbQueries({
    String q = '',
    String sort = 'time',
    String dir = 'desc',
    int limit = 50,
    int offset = 0,
  }) async => ApmDbQueryPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/apm/db-queries',
        q,
        extra: {
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  /// The execution plans agents captured for one statement, newest first.
  /// 404 on a server older than them.
  Future<ApmDbQueryPlanPage> apmDbQueryPlans({
    required String dbSystem,
    required String statement,
  }) async => ApmDbQueryPlanPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/apm/db-queries/plans',
        '',
        extra: {'db_system': dbSystem, 'statement': statement},
      ),
    ),
  );

  /// What calls what.
  ///
  /// With [service], only the edges touching it -- which is the only shape
  /// worth asking for on a phone: a whole map is a picture, and a picture of
  /// forty services does not fit.
  Future<ApmMap> apmMap({String service = ''}) async => ApmMap.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/apm/map',
        '',
        extra: {if (service.isNotEmpty) 'service': service},
      ),
    ),
  );

  /// Which nodes and edges of that map one transaction's traces use.
  Future<ApmMapPath> apmMapPath({
    required String service,
    required String transaction,
  }) async => ApmMapPath.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/apm/map/path',
        '',
        extra: {'service': service, 'transaction': transaction},
      ),
    ),
  );

  /// Entry spans of one service, with the web's filters.
  ///
  /// `attr.<key>=<value>` pairs are passed through as the server names them;
  /// at most ten, which is the server's limit too.
  Future<ApmTracePage> apmTraces({
    required String service,
    String transaction = '',
    String minDurationMs = '',
    String maxDurationMs = '',
    bool errorsOnly = false,
    String sort = 'timestamp',
    String dir = 'desc',
    Map<String, String> attributes = const {},
    int limit = 50,
    int offset = 0,
  }) async => ApmTracePage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/apm/traces',
        '',
        extra: {
          'service': service,
          if (transaction.isNotEmpty) 'transaction': transaction,
          if (minDurationMs.isNotEmpty) 'min_duration_ms': minDurationMs,
          if (maxDurationMs.isNotEmpty) 'max_duration_ms': maxDurationMs,
          // Only when it is on: `error=false` asks for the traces that did
          // not fail, which is not what an unchecked box means.
          if (errorsOnly) 'error': 'true',
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
          for (final e in attributes.entries) 'attr.${e.key}': e.value,
        },
      ),
    ),
  );

  /// Which traces are kept and which are thrown away.
  Future<TailSamplingPolicyState> tailSampling() async =>
      TailSamplingPolicyState.fromJson(
        await _send('GET', '/api/v1/apm/sampling'),
      );

  /// Stores a policy.
  ///
  /// [version] is the version that was edited (0 when nothing is stored);
  /// the server answers 409 when somebody else saved in the meantime, which
  /// is the point of sending it.
  Future<TailSamplingPolicyState> putTailSampling(
    TailSamplingPolicy policy, {
    required int version,
  }) async => TailSamplingPolicyState.fromJson(
    await _send(
      'PUT',
      '/api/v1/apm/sampling',
      body: {'policy': policy.toJson(), 'version': version},
    ),
  );

  /// What a policy nobody saved yet would keep, from the traces already
  /// stored. Rate limits are not simulated, so `max_spans_per_second` does
  /// not show up in the answer.
  Future<TailSamplingPreview> previewTailSampling(
    TailSamplingPolicy policy, {
    int windowMinutes = 60,
  }) async => TailSamplingPreview.fromJson(
    await _send(
      'POST',
      '/api/v1/apm/sampling/preview',
      body: {'policy': policy.toJson(), 'window_minutes': windowMinutes},
    ),
  );

  /// Which language agent each service runs, and how far behind it is.
  ///
  /// `upgrade=false`: the upgrade commands make the server check package
  /// registries, and a phone shows versions rather than running the upgrade.
  Future<ApmAgentsResponse> apmAgents() async => ApmAgentsResponse.fromJson(
    await _send(
      'GET',
      _listPath('/api/v1/apm/agents', '', extra: {'upgrade': 'false'}),
    ),
  );

  /// One error group, with everything the web's panel shows: the stack
  /// trace, the sample requests it happened in, who it hit, the comments and
  /// the history.
  Future<ApmErrorGroupDetail> apmErrorGroup({
    required String service,
    required String groupId,
  }) async => ApmErrorGroupDetail.fromJson(
    await _send(
      'GET',
      '/api/v1/apm/services/${Uri.encodeComponent(service)}'
          '/errors/${Uri.encodeComponent(groupId)}',
    ),
  );

  /// Which services a host runs.
  Future<ApmHostServicePage> apmHostServices(String hostId) async =>
      ApmHostServicePage.fromJson(
        await _send(
          'GET',
          '/api/v1/apm/hosts/${Uri.encodeComponent(hostId)}/services',
        ),
      );

  /// The error inbox of every service.
  ///
  /// The filters the web offers are all here now: a phone that could only
  /// read the inbox left the person with a list they could not act on, which
  /// is the one thing an inbox is for.
  Future<ApmErrorInbox> apmErrors({
    String service = '',
    String status = 'unresolved',
    String assignee = '',
    String q = '',
    String sort = 'count',
    int limit = 50,
  }) async => ApmErrorInbox.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/apm/errors',
        '',
        extra: {
          if (service.isNotEmpty) 'service': service,
          // `all` is this app's word for "no status filter"; the server
          // takes the parameter away, not a fourth value.
          if (status.isNotEmpty && status != 'all') 'status': status,
          if (assignee.isNotEmpty) 'assignee': assignee,
          if (q.isNotEmpty) 'q': q,
          'sort': sort,
          'limit': '$limit',
        },
      ),
    ),
  );

  /// Resolves, ignores, reopens or assigns groups.
  ///
  /// One call for several groups because that is the endpoint: the server
  /// writes one audit event per changed group either way.
  Future<void> patchApmErrorGroups(
    List<String> groupIds, {
    String? status,
    String? assigneeUserId,
    String? resolvedInVersion,
  }) => _send(
    'PATCH',
    '/api/v1/apm/errors/groups',
    body: {
      'group_ids': groupIds,
      // Omitted means unchanged, and an empty assignee means unassign --
      // two different things, so null and '' cannot be merged here.
      'status': ?status,
      'assignee_user_id': ?assigneeUserId,
      'resolved_in_version': ?resolvedInVersion,
    },
  );

  /// What people said about one group, oldest first.
  Future<ApmErrorCommentPage> apmErrorComments(String groupId) async =>
      ApmErrorCommentPage.fromJson(
        await _send(
          'GET',
          '/api/v1/apm/errors/groups/${Uri.encodeComponent(groupId)}/comments',
        ),
      );

  Future<void> addApmErrorComment(String groupId, String body) => _send(
    'POST',
    '/api/v1/apm/errors/groups/${Uri.encodeComponent(groupId)}/comments',
    body: {'body': body},
  );

  /// The author deletes their own; an admin or owner deletes any.
  Future<void> deleteApmErrorComment(String groupId, String commentId) => _send(
    'DELETE',
    '/api/v1/apm/errors/groups/${Uri.encodeComponent(groupId)}'
        '/comments/${Uri.encodeComponent(commentId)}',
  );

  /// One request end to end, every span of it, ordered by start time.
  Future<Trace> trace(String traceId) async => Trace.fromJson(
    await _send('GET', '/api/v1/traces/${Uri.encodeComponent(traceId)}'),
  );

  /// Entry spans, newest first, or the slowest ones.
  ///
  /// `root_only`, because a traces list is a list of requests: without it the
  /// first page would be a hundred database calls belonging to three requests,
  /// which is a span list and not what the person opened.
  /// One host.
  Future<Host> host(String hostId) async => Host.fromJson(
    await _send('GET', '/api/v1/hosts/${Uri.encodeComponent(hostId)}'),
  );

  /// Everything in the host's latest inventory snapshot, every category.
  Future<InventoryResponse> hostInventory(String hostId) async =>
      InventoryResponse.fromJson(
        await _send(
          'GET',
          '/api/v1/hosts/${Uri.encodeComponent(hostId)}/inventory',
        ),
      );

  /// One metric of one host over the window, one series per [groupBy] value.
  Future<MetricSeriesResponse> hostMetric(
    String hostId, {
    required String name,
    required String agg,
    String groupBy = '',
  }) async => MetricSeriesResponse.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/hosts/${Uri.encodeComponent(hostId)}/metrics',
        '',
        extra: {
          'name': name,
          'agg': agg,
          if (groupBy.isNotEmpty) 'group_by': groupBy,
        },
      ),
    ),
  );

  /// What changed on one host. Text in [q] is looked for in the item and in the
  /// parts of a package upgrade.
  Future<HostChangePage> hostChanges(
    String hostId, {
    required DateTime from,
    DateTime? to,
    String category = '',
    String kind = '',
    bool unexplained = false,
    String q = '',
    String sort = 'time',
    String dir = 'desc',
    int limit = 50,
    int offset = 0,
  }) async => HostChangePage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/hosts/${Uri.encodeComponent(hostId)}/changes',
        q,
        extra: {
          'from': from.toUtc().toIso8601String(),
          if (to != null) 'to': to.toUtc().toIso8601String(),
          if (category.isNotEmpty) 'category': category,
          if (kind.isNotEmpty) 'kind': kind,
          if (unexplained) 'explained': 'false',
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  /// The findings' default order, which a server older than it refuses by name.
  /// Not naming it gives that server its own default, most serious first.
  static Map<String, String> _prioritySort(String sort, String dir) =>
      sort == 'priority' && dir == 'asc'
      ? const {}
      : {'sort': sort, 'dir': dir};

  /// The open findings of one host.
  Future<HostVulnPage> hostVulnerabilities(
    String hostId, {
    String sort = 'priority',
    String dir = 'asc',
    int limit = 50,
    int offset = 0,
  }) async => HostVulnPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/hosts/${Uri.encodeComponent(hostId)}/vulnerabilities',
        '',
        extra: {
          ..._prioritySort(sort, dir),
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  /// One advisory: the hosts it was found on and what upgrading each means.
  Future<VulnAdvisoryPage> vulnerability(
    String id, {
    String sort = 'priority',
    String dir = 'asc',
    int limit = 50,
    int offset = 0,
  }) async => VulnAdvisoryPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/vulnerabilities/${Uri.encodeComponent(id)}',
        '',
        extra: {
          ..._prioritySort(sort, dir),
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  /// Stores an SLO, a `SloInput` of the contract.
  Future<void> createSlo(Map<String, Object?> input) =>
      _send('POST', '/api/v1/slos', body: input);

  Future<void> updateSlo(String id, Map<String, Object?> input) =>
      _send('PUT', '/api/v1/slos/${Uri.encodeComponent(id)}', body: input);

  Future<void> deleteSlo(String id) =>
      _send('DELETE', '/api/v1/slos/${Uri.encodeComponent(id)}');

  /// Stores a job monitor, a `JobMonitorInput` of the contract.
  Future<JobMonitor> createJobMonitor(Map<String, Object?> input) async =>
      JobMonitor.fromJson(
        await _send('POST', '/api/v1/jobs/monitors', body: input),
      );

  Future<void> updateJobMonitor(String id, Map<String, Object?> input) => _send(
    'PUT',
    '/api/v1/jobs/monitors/${Uri.encodeComponent(id)}',
    body: input,
  );

  Future<void> deleteJobMonitor(String id) =>
      _send('DELETE', '/api/v1/jobs/monitors/${Uri.encodeComponent(id)}');

  /// Gives the monitor a new ping URL. The old one stops working at once.
  Future<void> rotateJobMonitor(String id) =>
      _send('POST', '/api/v1/jobs/monitors/${Uri.encodeComponent(id)}/rotate');

  /// Stores a synthetic check, a `SyntheticCheckInput` of the contract.
  Future<void> createSyntheticCheck(Map<String, Object?> input) =>
      _send('POST', '/api/v1/synthetics/checks', body: input);

  Future<void> updateSyntheticCheck(String id, Map<String, Object?> input) =>
      _send(
        'PUT',
        '/api/v1/synthetics/checks/${Uri.encodeComponent(id)}',
        body: input,
      );

  Future<void> deleteSyntheticCheck(String id) =>
      _send('DELETE', '/api/v1/synthetics/checks/${Uri.encodeComponent(id)}');

  /// One SLO: its budget, its burn windows and its burndown. The SLO itself
  /// is in the answer, which is why nothing asks `/slos/{id}` on its own.
  Future<SloResults> sloResults(String id) async => SloResults.fromJson(
    await _send('GET', '/api/v1/slos/${Uri.encodeComponent(id)}/results'),
  );

  /// One job monitor's concluded runs, with the monitor and their summary.
  Future<JobRunPage> jobRuns(String id) async => JobRunPage.fromJson(
    await _send('GET', '/api/v1/jobs/monitors/${Uri.encodeComponent(id)}/runs'),
  );

  /// One workload: its pods, its autoscaler and its attributes.
  Future<KubernetesWorkloadDetail> k8sWorkload({
    required String clusterUid,
    required String namespace,
    required String kind,
    required String name,
  }) async => KubernetesWorkloadDetail.fromJson(
    await _send(
      'GET',
      '/api/v1/kubernetes/workloads/${Uri.encodeComponent(clusterUid)}/${Uri.encodeComponent(namespace)}/${Uri.encodeComponent(kind)}/${Uri.encodeComponent(name)}',
    ),
  );

  /// What that workload has been doing over the window.
  Future<KubernetesWorkloadTimeseries> k8sWorkloadTimeseries({
    required String clusterUid,
    required String namespace,
    required String kind,
    required String name,
  }) async => KubernetesWorkloadTimeseries.fromJson(
    await _send(
      'GET',
      '/api/v1/kubernetes/workloads/${Uri.encodeComponent(clusterUid)}/${Uri.encodeComponent(namespace)}/${Uri.encodeComponent(kind)}/${Uri.encodeComponent(name)}/timeseries',
    ),
  );

  /// The APM services whose spans carried this container.
  Future<ContainerServicePage> containerServices(String id) async =>
      ContainerServicePage.fromJson(
        await _send(
          'GET',
          '/api/v1/containers/${Uri.encodeComponent(id)}/services',
        ),
      );

  /// What one host costs, and who on it the bill goes to.
  Future<CostHostDetail> costHost(String hostId) async =>
      CostHostDetail.fromJson(
        await _send(
          'GET',
          '/api/v1/costs/hosts/${Uri.encodeComponent(hostId)}',
        ),
      );

  /// The fleet's bill over the window, with where its prices came from.
  Future<CostSummaryAnswer> costSummary() async =>
      CostSummaryAnswer.fromJson(await _send('GET', '/api/v1/costs/summary'));

  /// What the agent found running on it: the `discovered_service` items of the
  /// host's latest snapshot, integration status and all.
  Future<InventoryResponse> hostServices(String hostId) async =>
      InventoryResponse.fromJson(
        await _send(
          'GET',
          '/api/v1/hosts/${Uri.encodeComponent(hostId)}/services',
        ),
      );

  /// One container, with the attributes the list leaves out.
  Future<ContainerDetail> container(String id) async =>
      ContainerDetail.fromJson(
        await _send('GET', '/api/v1/containers/${Uri.encodeComponent(id)}'),
      );

  /// And what it has been doing.
  Future<ContainerTimeseries> containerTimeseries(String id) async =>
      ContainerTimeseries.fromJson(
        await _send(
          'GET',
          '/api/v1/containers/${Uri.encodeComponent(id)}/timeseries',
        ),
      );

  /// One pod, with its containers, labels and the services running in it.
  Future<KubernetesPodDetail> pod(String podUid) async =>
      KubernetesPodDetail.fromJson(
        await _send(
          'GET',
          '/api/v1/kubernetes/pods/${Uri.encodeComponent(podUid)}',
        ),
      );

  Future<KubernetesPodTimeseries> podTimeseries(String podUid) async =>
      KubernetesPodTimeseries.fromJson(
        await _send(
          'GET',
          '/api/v1/kubernetes/pods/${Uri.encodeComponent(podUid)}/timeseries',
        ),
      );

  /// The events about it, newest first. On a pod that will not start this is
  /// the answer -- BackOff, FailedScheduling, OOMKilled -- and nothing else
  /// on the screen says it.
  Future<KubernetesEventList> podEvents(
    String podUid, {
    int limit = 50,
  }) async => KubernetesEventList.fromJson(
    await _send(
      'GET',
      '/api/v1/kubernetes/pods/${Uri.encodeComponent(podUid)}/events?limit=$limit',
    ),
  );

  /// What an SDK or an agent has to be pointed at: the OTLP endpoints, the
  /// release the install commands pin, and what this installation supports.
  ///
  /// Returns no secrets -- the contract says so -- so there is no license key
  /// on this screen and none to keep off it.
  Future<Onboarding> onboarding() async =>
      Onboarding.fromJson(await _send('GET', '/api/v1/onboarding'));

  /// What has been profiled: one entry per service, environment and profile
  /// type. The type is never guessed -- nanoseconds and bytes do not add up,
  /// so the other endpoints take the type this list reports.
  Future<ProfileServicePage> profileServices({
    String sort = 'samples',
    String dir = 'desc',
    int limit = 50,
    int offset = 0,
  }) async => ProfileServicePage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/profiles/services',
        '',
        extra: {
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  /// Functions ranked by self time. `total` is the sum of the rows returned,
  /// not of the window, so a share is of something the person can see.
  Future<ProfileFunctionPage> profileFunctions({
    required String service,
    required String type,
    String environment = '',
    int limit = 50,
  }) async {
    final query = <String, String>{
      'service': service,
      'type': type,
      'limit': '$limit',
    };
    if (environment.isNotEmpty) query['environment'] = environment;
    return ProfileFunctionPage.fromJson(
      await _send(
        'GET',
        '/api/v1/profiles/functions?${Uri(queryParameters: query).query}',
      ),
    );
  }

  /// The flame graph of one profile: a tree of frames, each with the total
  /// below it.
  ///
  /// Identical stacks are folded by the server, which is why this is one
  /// request and not a page of them.
  Future<ProfileFlame> profileFlame({
    required String service,
    required String type,
    String environment = '',
  }) async {
    final query = <String, String>{'service': service, 'type': type};
    if (environment.isNotEmpty) query['environment'] = environment;
    return ProfileFlame.fromJson(
      await _send(
        'GET',
        '/api/v1/profiles/flame?${Uri(queryParameters: query).query}',
      ),
    );
  }

  /// How far behind the agents are, fleet-wide.
  Future<FleetSummary> fleetSummary() async =>
      FleetSummary.fromJson(await _send('GET', '/api/v1/fleet/summary'));

  /// The integration settings that apply to one host, in the order they
  /// are applied, with the revisions the host has and has applied.
  ///
  /// Without [hostId]: every setting of the organization, the ones for all
  /// hosts first.
  Future<IntegrationSettingsList> integrationSettings({
    String hostId = '',
  }) async => IntegrationSettingsList.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/integrations/settings',
        '',
        extra: {if (hostId.isNotEmpty) 'host_id': hostId},
      ),
    ),
  );

  Future<void> deleteIntegrationSetting(String id) => _send(
    'DELETE',
    '/api/v1/integrations/settings/${Uri.encodeComponent(id)}',
  );

  /// Stores a new setting.
  Future<IntegrationSetting> createIntegrationSetting(
    Map<String, Object?> body,
  ) async => IntegrationSetting.fromJson(
    await _send('POST', '/api/v1/integrations/settings', body: body),
  );

  /// Replaces one. Every non-secret field is replaced, so the whole
  /// setting goes back; a password left out keeps the stored one and an
  /// empty one clears it, as the contract says.
  Future<IntegrationSetting> updateIntegrationSetting(
    String id,
    Map<String, Object?> body,
  ) async => IntegrationSetting.fromJson(
    await _send(
      'PUT',
      '/api/v1/integrations/settings/${Uri.encodeComponent(id)}',
      body: body,
    ),
  );

  /// How the fleet updates itself: the mode, the channel, the waves and
  /// the windows.
  Future<FleetPolicy> fleetPolicy() async =>
      FleetPolicy.fromJson(await _send('GET', '/api/v1/fleet/policy'));

  /// Stores the policy. The whole policy goes back, as the contract takes
  /// it, so a screen that changes one field sends the rest unchanged
  /// rather than emptying it.
  Future<FleetPolicy> putFleetPolicy(Map<String, Object?> policy) async =>
      FleetPolicy.fromJson(
        await _send('PUT', '/api/v1/fleet/policy', body: policy),
      );

  /// The rollouts, newest first.
  Future<FleetRolloutPage> fleetRollouts({int limit = 20}) async =>
      FleetRolloutPage.fromJson(
        await _send('GET', '/api/v1/fleet/rollouts?limit=$limit'),
      );

  /// Stops a rollout where it is. The agents already updated stay as they
  /// are; the waves that have not started do not.
  Future<FleetRollout> pauseRollout(String id) async => FleetRollout.fromJson(
    await _send(
      'POST',
      '/api/v1/fleet/rollouts/${Uri.encodeComponent(id)}/pause',
    ),
  );

  /// Starts a paused or halted rollout again, which restarts its soak.
  Future<FleetRollout> resumeRollout(String id) async => FleetRollout.fromJson(
    await _send(
      'POST',
      '/api/v1/fleet/rollouts/${Uri.encodeComponent(id)}/resume',
    ),
  );

  /// Jumps a rollout to its last wave: the rest of the fleet, now.
  Future<FleetRollout> deployRolloutNow(String id) async =>
      FleetRollout.fromJson(
        await _send(
          'POST',
          '/api/v1/fleet/rollouts/${Uri.encodeComponent(id)}/deploy-now',
        ),
      );

  /// Rolls the fleet back to a version it was running.
  Future<FleetRollout> rollbackFleet(String toVersion) async =>
      FleetRollout.fromJson(
        await _send(
          'POST',
          '/api/v1/fleet/rollback',
          body: {'to_version': toVersion},
        ),
      );

  /// The agents themselves, ordered by host name.
  Future<FleetHostPage> fleetHosts({
    String q = '',
    String version = '',
    String state = '',
    int limit = 100,
    String? cursor,
  }) async {
    final query = <String, String>{'limit': '$limit'};
    if (version.isNotEmpty) query['version'] = version;
    if (state.isNotEmpty) query['state'] = state;
    if (cursor != null && cursor.isNotEmpty) query['cursor'] = cursor;
    if (q.trim().isNotEmpty) query['q'] = q.trim();
    return FleetHostPage.fromJson(
      await _send(
        'GET',
        '/api/v1/fleet/hosts?${Uri(queryParameters: query).query}',
      ),
    );
  }

  /// Keeps one agent at its version ([version] null) or at another, whatever
  /// the policy says.
  Future<void> setFleetOverride(String hostId, {String? version}) => _send(
    'PUT',
    '/api/v1/fleet/hosts/${Uri.encodeComponent(hostId)}/override',
    body: {'action': version == null ? 'hold' : 'pin', 'version': ?version},
  );

  Future<void> clearFleetOverride(String hostId) => _send(
    'DELETE',
    '/api/v1/fleet/hosts/${Uri.encodeComponent(hostId)}/override',
  );

  /// What one host does about the PHP agent, whatever the policy says.
  Future<void> setFleetPhpMode(String hostId, String mode) => _send(
    'PUT',
    '/api/v1/fleet/hosts/${Uri.encodeComponent(hostId)}/php-agent',
    body: {'mode': mode},
  );

  Future<void> clearFleetPhpMode(String hostId) => _send(
    'DELETE',
    '/api/v1/fleet/hosts/${Uri.encodeComponent(hostId)}/php-agent',
  );

  /// The same for the Java agent.
  Future<void> setFleetJavaMode(String hostId, String mode) => _send(
    'PUT',
    '/api/v1/fleet/hosts/${Uri.encodeComponent(hostId)}/java-agent',
    body: {'mode': mode},
  );

  Future<void> clearFleetJavaMode(String hostId) => _send(
    'DELETE',
    '/api/v1/fleet/hosts/${Uri.encodeComponent(hostId)}/java-agent',
  );

  Future<void> setHostIdentityMode(String mode) =>
      _send('PUT', '/api/v1/host-identity', body: {'mode': mode});

  /// Each of these names the key it is about: one that appeared meanwhile is
  /// never approved by accident.
  Future<void> approveHostKey(String hostId, String fingerprint) => _send(
    'POST',
    '/api/v1/host-identity/hosts/${Uri.encodeComponent(hostId)}/approve',
    body: {'fingerprint': fingerprint},
  );

  Future<void> rejectHostKey(String hostId, String fingerprint) => _send(
    'POST',
    '/api/v1/host-identity/hosts/${Uri.encodeComponent(hostId)}/reject',
    body: {'fingerprint': fingerprint},
  );

  Future<void> revokeHostKey(String hostId, String fingerprint) => _send(
    'POST',
    '/api/v1/host-identity/hosts/${Uri.encodeComponent(hostId)}/revoke',
    body: {'fingerprint': fingerprint},
  );

  /// Forgets a host: the next key that signs for it is bound to it.
  Future<void> forgetHostIdentity(String hostId) => _send(
    'DELETE',
    '/api/v1/host-identity/hosts/${Uri.encodeComponent(hostId)}',
  );

  /// Whether the organization checks host signatures, and how many hosts are
  /// in which state. An older server answers 404.
  Future<HostIdentityOverview> hostIdentity() async =>
      HostIdentityOverview.fromJson(
        await _send('GET', '/api/v1/host-identity'),
      );

  /// Hosts with a key, by host id. [state] is pending, failing, revoked or
  /// empty for all of them.
  Future<HostIdentityPage> hostIdentities({
    String state = '',
    String q = '',
    int limit = 50,
    String? cursor,
  }) async {
    final query = <String, String>{'limit': '$limit'};
    if (state.isNotEmpty) query['state'] = state;
    if (cursor != null && cursor.isNotEmpty) query['cursor'] = cursor;
    if (q.trim().isNotEmpty) query['q'] = q.trim();
    return HostIdentityPage.fromJson(
      await _send(
        'GET',
        '/api/v1/host-identity/hosts?${Uri(queryParameters: query).query}',
      ),
    );
  }

  /// One host's key; its `host` is null when no key is bound to it.
  Future<HostIdentityAnswer> hostIdentityOf(String hostId) async =>
      HostIdentityAnswer.fromJson(
        await _send(
          'GET',
          '/api/v1/host-identity/hosts/${Uri.encodeComponent(hostId)}',
        ),
      );

  /// Inventory items of one category whose key contains [q], across every
  /// host's latest snapshot.
  ///
  /// The category is required by the server and there is no "all": the
  /// categories hold different things and a mixed list would be unreadable.
  Future<InventoryPage> inventory({
    required String category,
    String q = '',
    int limit = 100,
  }) async {
    final query = <String, String>{'category': category, 'limit': '$limit'};
    if (q.trim().isNotEmpty) query['q'] = q.trim();
    return InventoryPage.fromJson(
      await _send(
        'GET',
        '/api/v1/inventory/search?${Uri(queryParameters: query).query}',
      ),
    );
  }

  /// Hosts by cost, most expensive first, with the fleet summary and the
  /// provenance of the prices in the same answer.
  Future<CostHostPage> costHosts({
    String sort = 'cost',
    String dir = 'desc',
    int limit = 50,
    int offset = 0,
  }) async => CostHostPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/costs/hosts',
        '',
        extra: {
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  /// What each service costs: the containers linked to it, on the hosts
  /// that ran them.
  Future<CostServicePage> costServices({
    String sort = 'cost',
    String dir = 'desc',
    int limit = 50,
    int offset = 0,
  }) async => CostServicePage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/costs/services',
        '',
        extra: {
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  /// The fleet's cost over time, with the idle part of it.
  Future<CostTrend> costTrend() async =>
      CostTrend.fromJson(await _send('GET', '/api/v1/costs/trend'));

  /// Browser applications that reported in the range.
  Future<RumAppPage> rumApps({
    String sort = 'views',
    String dir = '',
    int limit = 50,
    int offset = 0,
  }) async => RumAppPage.fromJson(
    await _send(
      'GET',
      '/api/v1/rum/apps?${Uri(queryParameters: {'sort': sort, if (dir.isNotEmpty) 'dir': dir, 'limit': '$limit', if (offset > 0) 'offset': '$offset'}).query}',
    ),
  );

  /// One application's Core Web Vitals, page views and totals.
  Future<RumOverview> rumOverview(String app) async => RumOverview.fromJson(
    await _send(
      'GET',
      '/api/v1/rum/overview?${Uri(queryParameters: {'app': app}).query}',
    ),
  );

  /// What is running, what release is available, and what the updater is
  /// doing. Any signed-in principal may read it.
  Future<VersionInfo> version() async =>
      VersionInfo.fromJson(await _send('GET', '/api/v1/version'));

  /// Runs the release check now and queues a `check` for the updater. Admins
  /// and owners only; 429 within 30s of the previous one.
  Future<VersionInfo> checkForUpdate() async =>
      VersionInfo.fromJson(await _send('POST', '/api/v1/version/check'));

  /// Asks the updater to install a release now.
  ///
  /// [ignoreMaintenanceWindow] is what the operator confirms when the window
  /// is closed: without it the updater waits for the next opening, which is
  /// the right default and the wrong one at three in the morning.
  Future<UpdateRequest> applyUpdate(
    String targetVersion, {
    bool ignoreMaintenanceWindow = false,
  }) async => UpdateRequest.fromJson(
    await _send(
      'POST',
      '/api/v1/version/update',
      body: {
        'target_version': targetVersion,
        if (ignoreMaintenanceWindow) 'ignore_maintenance_window': true,
      },
    ),
  );

  /// The routes of one application, with their load times.
  /// [deviceType] and [browser] narrow it to one kind of visitor: "is the
  /// site slow" and "is it slow on phones" are different questions.
  Future<RumPageList> rumPages(
    String app, {
    String sort = 'views',
    String dir = '',
    int limit = 50,
    int offset = 0,
    String deviceType = '',
    String browser = '',
  }) async => RumPageList.fromJson(
    await _send(
      'GET',
      '/api/v1/rum/pages?${Uri(queryParameters: {'app': app, 'sort': sort, if (dir.isNotEmpty) 'dir': dir, 'limit': '$limit', if (offset > 0) 'offset': '$offset', if (deviceType.isNotEmpty) 'device_type': deviceType, if (browser.isNotEmpty) 'browser': browser}).query}',
    ),
  );

  /// The five vitals of an application, or of one of its routes.
  ///
  /// A route's p75 is not derivable from the application's, which is why
  /// this takes a route at all rather than the screen slicing what it has.
  /// No browser here, by the contract: the vitals rollup is keyed by route
  /// and device, and the server answers 400 rather than quietly showing
  /// every browser's numbers under one browser's name.
  Future<RumVitalList> rumVitals(
    String app, {
    String route = '',
    String deviceType = '',
  }) async => RumVitalList.fromJson(
    await _send(
      'GET',
      '/api/v1/rum/vitals?${Uri(queryParameters: {'app': app, if (route.isNotEmpty) 'route': route, if (deviceType.isNotEmpty) 'device_type': deviceType}).query}',
    ),
  );

  /// Visits of one application, newest first.
  /// [userId] is one identity's visits, as the application declared it
  /// through `identify()`; reached from a session rather than typed,
  /// because an id is something somebody arrives at.
  Future<RumSessionPage> rumSessions(
    String app, {
    String sort = 'started',
    String dir = '',
    int limit = 50,
    int offset = 0,
    String deviceType = '',
    String browser = '',
    String userId = '',
  }) async => RumSessionPage.fromJson(
    await _send(
      'GET',
      '/api/v1/rum/sessions?${Uri(queryParameters: {'app': app, 'sort': sort, if (dir.isNotEmpty) 'dir': dir, 'limit': '$limit', if (offset > 0) 'offset': '$offset', if (deviceType.isNotEmpty) 'device_type': deviceType, if (browser.isNotEmpty) 'browser': browser, if (userId.isNotEmpty) 'user_id': userId}).query}',
    ),
  );

  /// One visit and what it did. The timeline comes from the stored spans, so
  /// an older session still has its summary but no events.
  Future<RumSessionDetail> rumSession(String sessionId) async =>
      RumSessionDetail.fromJson(
        await _send('GET', '/api/v1/rum/sessions/$sessionId'),
      );

  /// How each version behaved, and the deployments that introduced them.
  Future<RumReleaseList> rumReleases(
    String app, {
    String sort = 'last_seen',
    String dir = '',
    int limit = 50,
    int offset = 0,
  }) async => RumReleaseList.fromJson(
    await _send(
      'GET',
      '/api/v1/rum/releases?${Uri(queryParameters: {'app': app, 'sort': sort, if (dir.isNotEmpty) 'dir': dir, 'limit': '$limit', if (offset > 0) 'offset': '$offset'}).query}',
    ),
  );

  /// What crashed a mobile application, most frequent first. Stacks are
  /// symbolicated as they are read. A 404 is a server older than this list.
  Future<RumCrashList> rumCrashes(String app) async => RumCrashList.fromJson(
    await _send(
      'GET',
      '/api/v1/rum/crashes?${Uri(queryParameters: {'app': app}).query}',
    ),
  );

  /// A period against the one before it. A 404 is a server older than this
  /// comparison.
  Future<AnalyticsCompareResponse> analyticsCompare(
    String app, {
    int days = 28,
  }) async => AnalyticsCompareResponse.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/analytics/compare',
        '',
        extra: {'app': app, 'days': '$days'},
      ),
    ),
  );

  /// DAU, WAU and MAU per day. Over days and not the picked window: an hour
  /// of DAU means nothing.
  Future<AnalyticsActivityResponse> analyticsActivity(
    String app, {
    int days = 28,
  }) async => AnalyticsActivityResponse.fromJson(
    await _send(
      'GET',
      '/api/v1/analytics/activity?${Uri(queryParameters: {'app': app, 'days': '$days'}).query}',
    ),
  );

  /// Of the people first seen in a period, how many came back in each later
  /// one. [from] is in epoch milliseconds, as the web sends it.
  Future<AnalyticsRetentionResponse> analyticsRetention(
    String app, {
    required String grain,
    required int from,
  }) async => AnalyticsRetentionResponse.fromJson(
    await _send(
      'GET',
      '/api/v1/analytics/retention?${Uri(queryParameters: {'app': app, 'grain': grain, 'from': '$from'}).query}',
    ),
  );

  /// The application's custom events, most frequent first.
  Future<AnalyticsEventList> analyticsEvents(
    String app, {
    int days = 28,
  }) async => AnalyticsEventList.fromJson(
    await _send(
      'GET',
      '/api/v1/analytics/events?${Uri(queryParameters: {'app': app, 'days': '$days'}).query}',
    ),
  );

  /// Sessions and people by how the session started.
  Future<AnalyticsAcquisitionResponse> analyticsAcquisition(
    String app, {
    required String by,
    int days = 28,
  }) async => AnalyticsAcquisitionResponse.fromJson(
    await _send(
      'GET',
      '/api/v1/analytics/acquisition?${Uri(queryParameters: {'app': app, 'by': by, 'days': '$days'}).query}',
    ),
  );

  /// Sessions and people by what they ran on and where.
  Future<AnalyticsAudienceResponse> analyticsAudience(
    String app, {
    required String by,
    int days = 28,
  }) async => AnalyticsAudienceResponse.fromJson(
    await _send(
      'GET',
      '/api/v1/analytics/audience?${Uri(queryParameters: {'app': app, 'by': by, 'days': '$days'}).query}',
    ),
  );

  /// Of the sessions that did the first step, how many reached each of the
  /// next ones in order. The endpoint takes between two and six steps.
  Future<RumFunnelResponse> rumFunnel(
    String app, {
    required List<String> steps,
    String funnelWindow = '30m',
  }) async {
    final query = Uri(
      queryParameters: {'app': app, 'step': steps, 'window': funnelWindow},
    ).query;
    return RumFunnelResponse.fromJson(
      await _send('GET', '/api/v1/rum/funnel?$query'),
    );
  }

  /// Metric names with data points in the range.
  ///
  /// `q` matches the name or any service that sent it, so typing a service
  /// lists its metrics -- which is how a person who knows the service but not
  /// the metric name finds anything here.
  Future<MetricListResponse> metrics({String q = '', int limit = 200}) async {
    final query = <String, String>{'limit': '$limit'};
    if (q.trim().isNotEmpty) query['q'] = q.trim();
    return MetricListResponse.fromJson(
      await _send(
        'GET',
        '/api/v1/metrics?${Uri(queryParameters: query).query}',
      ),
    );
  }

  /// One metric: what it is, and which aggregations it allows.
  Future<MetricDetail> metric(String name) async => MetricDetail.fromJson(
    await _send('GET', '/api/v1/metrics/${Uri.encodeComponent(name)}'),
  );

  /// Its series under [aggregation].
  ///
  /// The aggregation is not this app's choice: which ones are even meaningful
  /// depends on the metric's type, so the detail is read first and its
  /// `default_aggregation` is what gets asked for.
  Future<MetricQueryResponse> metricSeries(
    String name, {
    required MetricAggregation aggregation,
  }) async => MetricQueryResponse.fromJson(
    await _send(
      'POST',
      '/api/v1/metrics/query',
      body: {'metric': name, 'aggregation': aggregation.wire},
    ),
  );

  Future<TracesQueryResponse> traces({
    String q = '',
    bool slowest = false,
    List<Map<String, Object?>> filters = const [],
    int limit = 50,
    String? cursor,
  }) async {
    final body = <String, Object?>{
      'root_only': true,
      'limit': limit,
      if (cursor != null && cursor.isNotEmpty) 'cursor': cursor,
      if (slowest) 'sort': 'duration',
    };
    // The search box is still a contains over the service name -- it is
    // what somebody types when looking for a request -- and the builder's
    // conditions are AND-ed with it.
    final all = <Map<String, Object?>>[
      if (q.trim().isNotEmpty)
        {'key': 'service_name', 'op': 'contains', 'value': q.trim()},
      ...filters,
    ];
    if (all.isNotEmpty) body['filters'] = all;
    return TracesQueryResponse.fromJson(
      await _send('POST', '/api/v1/traces/query', body: body),
    );
  }

  /// Log records, newest first: the explorer's own endpoint.
  ///
  /// `POST /logs/query`, not `GET /logs`, and this is the whole reason the
  /// filter chips and the saved views did nothing for a while. `GET /logs`
  /// takes a fixed set of named parameters (`service`, `severity_min`,
  /// `trace_id`…) and **no** `filters`; the one this app sent was not in
  /// the contract, so the server dropped it without a word and answered
  /// with the unfiltered list. Everything a condition can say goes through
  /// here, as it does in the browser.
  ///
  /// The window is part of the body here rather than the query string,
  /// which is why [window] is read by hand: `pathTakesRange` is about
  /// parameters and this endpoint has none.
  Future<LogsQueryResponse> logs({
    String q = '',
    List<Map<String, Object?>> filters = const [],

    /// Groups of conditions of which one has to hold.
    List<List<Map<String, Object?>>> groups = const [],
    List<String> columns = const [],
    bool oldestFirst = false,
    int limit = 50,
    String transaction = '',
    String transactionService = '',
    String? cursor,
    Map<String, String>? range,
  }) async {
    final body = <String, Object?>{
      'limit': limit,
      if (cursor != null && cursor.isNotEmpty) 'cursor': cursor,
      if (transaction.isNotEmpty) 'transaction': transaction,
      if (transactionService.isNotEmpty)
        'transaction_service': transactionService,
      // The extra keys to return in `fields`. The row's own fields come
      // back whether they are asked for or not.
      if (columns.isNotEmpty) 'columns': columns,
      if (oldestFirst) 'order': 'asc',
      // The attribute maps, as the browser asks for them. They are what
      // the detail screen is made of: without them a record opens with
      // its ten row fields and nothing the agent actually attached.
      //
      // Left out while the list had no detail screen, on the grounds that
      // nothing read them -- and not put back when the detail screen
      // arrived, so it showed half a record.
      'include_record': true,
      if (q.isNotEmpty) 'q': q,
      if (filters.isNotEmpty) 'filters': filters,
      if (groups.isNotEmpty) 'groups': groups,
    };
    body.addAll(range ?? windowQuery() ?? const {});
    return LogsQueryResponse.fromJson(
      await _send('POST', '/api/v1/logs/query', body: body),
    );
  }

  /// Dashboards the signed-in person can see.
  Future<DashboardPageList> dashboards({String q = ''}) async {
    final query = <String, String>{};
    if (q.isNotEmpty) query['q'] = q;
    final suffix = query.isEmpty ? '' : '?${Uri(queryParameters: query).query}';
    return DashboardPageList.fromJson(
      await _send('GET', '/api/v1/dashboards$suffix'),
    );
  }

  /// One dashboard with its pages and widgets. The widgets carry queries, not
  /// data: each one is run separately with [runQuery].
  ///
  /// The JSON as it came, and so are the answers of every change: a dashboard
  /// is saved as a whole, and what this build does not know has to go back.
  Future<Map<String, Object?>> dashboard(String id) =>
      _document('GET', '/api/v1/dashboards/${Uri.encodeComponent(id)}');

  Future<Map<String, Object?>> createDashboard(Map<String, Object?> input) =>
      _document('POST', '/api/v1/dashboards', input);

  /// Replaces the document. 409 when `version` is not the stored one any more.
  Future<Map<String, Object?>> updateDashboard(
    String id,
    Map<String, Object?> input,
  ) => _document('PUT', '/api/v1/dashboards/${Uri.encodeComponent(id)}', input);

  Future<void> deleteDashboard(String id) =>
      _send('DELETE', '/api/v1/dashboards/${Uri.encodeComponent(id)}');

  Future<Map<String, Object?>> duplicateDashboard(String id) => _document(
    'POST',
    '/api/v1/dashboards/${Uri.encodeComponent(id)}/duplicate',
    const {},
  );

  Future<Map<String, Object?>> exportDashboard(String id) =>
      _document('GET', '/api/v1/dashboards/${Uri.encodeComponent(id)}/export');

  Future<Map<String, Object?>> importDashboard(Map<String, Object?> file) =>
      _document('POST', '/api/v1/dashboards/import', file);

  /// Puts a widget under the others of a page, the first one without [pageId].
  Future<Map<String, Object?>> addDashboardWidget(
    String id,
    Map<String, Object?> widget, {
    String pageId = '',
  }) => _document(
    'POST',
    '/api/v1/dashboards/${Uri.encodeComponent(id)}/widgets',
    {if (pageId.isNotEmpty) 'page_id': pageId, 'widget': widget},
  );

  Future<DashboardVersionList> dashboardVersions(String id) async =>
      DashboardVersionList.fromJson(
        await _send(
          'GET',
          '/api/v1/dashboards/${Uri.encodeComponent(id)}/versions',
        ),
      );

  Future<DashboardVersionDetail> dashboardVersion(
    String id,
    int version,
  ) async => DashboardVersionDetail.fromJson(
    await _send(
      'GET',
      '/api/v1/dashboards/${Uri.encodeComponent(id)}/versions/$version',
    ),
  );

  /// Saves an old version as the new one. 409 when [current] is not the stored
  /// version any more.
  Future<Map<String, Object?>> restoreDashboardVersion(
    String id,
    int version, {
    required int current,
  }) => _document(
    'POST',
    '/api/v1/dashboards/${Uri.encodeComponent(id)}/versions/$version/restore',
    {'version': current},
  );

  Future<DashboardSharePage> dashboardShares(String id) async =>
      DashboardSharePage.fromJson(
        await _send(
          'GET',
          '/api/v1/dashboards/${Uri.encodeComponent(id)}/shares',
        ),
      );

  Future<DashboardShareCreated> createDashboardShare(
    String id,
    Map<String, Object?> input,
  ) async => DashboardShareCreated.fromJson(
    await _send(
      'POST',
      '/api/v1/dashboards/${Uri.encodeComponent(id)}/shares',
      body: input,
    ),
  );

  Future<void> revokeDashboardShare(String id, String shareId) => _send(
    'DELETE',
    '/api/v1/dashboards/${Uri.encodeComponent(id)}/shares/${Uri.encodeComponent(shareId)}',
  );

  Future<DashboardReportPage> dashboardReports(String id) async =>
      DashboardReportPage.fromJson(
        await _send(
          'GET',
          '/api/v1/dashboards/${Uri.encodeComponent(id)}/reports',
        ),
      );

  Future<void> createDashboardReport(String id, Map<String, Object?> input) =>
      _send(
        'POST',
        '/api/v1/dashboards/${Uri.encodeComponent(id)}/reports',
        body: input,
      );

  Future<void> updateDashboardReport(
    String id,
    String reportId,
    Map<String, Object?> input,
  ) => _send(
    'PUT',
    '/api/v1/dashboards/${Uri.encodeComponent(id)}/reports/${Uri.encodeComponent(reportId)}',
    body: input,
  );

  Future<void> deleteDashboardReport(String id, String reportId) => _send(
    'DELETE',
    '/api/v1/dashboards/${Uri.encodeComponent(id)}/reports/${Uri.encodeComponent(reportId)}',
  );

  Future<Map<String, Object?>> _document(
    String method,
    String path, [
    Map<String, Object?>? body,
  ]) async {
    final answer = await _send(method, path, body: body);
    if (answer is Map<String, Object?>) return answer;
    throw ApiShapeError(path, 'not an object');
  }

  /// Runs one OQL query, which is what a dashboard widget holds. [range] is
  /// `from` and `to`, [variables] and [filters] are those of a dashboard.
  Future<OqlResult> runQuery(
    String query, {
    Map<String, String>? range,
    Map<String, Object?> variables = const {},
    List<Map<String, Object?>> filters = const [],
  }) async => OqlResult.fromJson(
    await _send(
      'POST',
      '/api/v1/query',
      body: {
        'query': query,
        ...?range,
        if (variables.isNotEmpty) 'variables': variables,
        if (filters.isNotEmpty) 'filters': filters,
      },
    ),
  );

  /// Parses and plans a query without reading any telemetry.
  ///
  /// A query the server will not run answers 200 here with the reasons in
  /// it: this is how the console can say what is wrong before somebody
  /// spends a minute of ClickHouse on it.
  Future<OqlValidation> validateQuery(
    String query, {
    Map<String, Object?> variables = const {},
  }) async => OqlValidation.fromJson(
    await _send(
      'POST',
      '/api/v1/query/validate',
      body: {'query': query, if (variables.isNotEmpty) 'variables': variables},
    ),
  );

  /// The language itself: event types with their attributes, the functions
  /// and the keywords. With [eventType] also that type's frequent map keys
  /// and, for Metric, the metric names.
  Future<OqlSchema> oqlSchema({String eventType = ''}) async =>
      OqlSchema.fromJson(
        await _send(
          'GET',
          _listPath(
            '/api/v1/query/schema',
            '',
            extra: {if (eventType.isNotEmpty) 'event_type': eventType},
          ),
        ),
      );

  // ---- the sections that are a list and nothing more ----
  //
  // Each is one GET with an optional search. They are grouped here rather than
  // spread out because that is all they are; anything that needs more than a
  // page and a query gets its own method above.

  Future<HostPage> hosts({
    String q = '',
    String sort = 'name',
    String dir = 'asc',
    int limit = 50,
    int offset = 0,
  }) async => HostPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/hosts',
        q,
        extra: {
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  /// The containers of the window, with the web's filters: one host, one
  /// compose project, one state.
  Future<ContainerPage> containers({
    String q = '',
    String hostId = '',
    String? composeProject,
    String state = '',
    String sort = 'name',
    String dir = 'asc',
    int limit = 50,
    int offset = 0,
  }) async => ContainerPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/containers',
        q,
        extra: {
          'sort': sort,
          'dir': dir,
          // None at all for the grouped view, which takes what one request
          // gives by the server's own default, as the web's does.
          if (limit > 0) 'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
          if (hostId.isNotEmpty) 'host_id': hostId,
          // An empty project is a filter of its own -- the containers that
          // belong to no compose project -- so null means "every one" and
          // "" means "those without".
          'compose_project': ?composeProject,
          if (state.isNotEmpty) 'state': state,
        },
      ),
    ),
  );

  /// The same containers grouped by compose project, which is where the
  /// project filter's list of projects comes from.
  Future<ComposeProjectPage> containerGroups({String hostId = ''}) async =>
      ComposeProjectPage.fromJson(
        await _send(
          'GET',
          _listPath(
            '/api/v1/containers/groups',
            '',
            extra: {if (hostId.isNotEmpty) 'host_id': hostId},
          ),
        ),
      );

  /// The pods of the window, with the web's own filters: a cluster, a
  /// namespace, a phase, one node or one workload's pods.
  Future<PodPage> pods({
    String q = '',
    String clusterUid = '',
    String namespace = '',
    String node = '',
    String phase = '',
    String workloadKind = '',
    String workloadName = '',
    String sort = 'name',
    String dir = 'asc',
    int limit = 50,
    int offset = 0,
  }) async => PodPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/kubernetes/pods',
        q,
        extra: {
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
          if (clusterUid.isNotEmpty) 'cluster_uid': clusterUid,
          if (namespace.isNotEmpty) 'namespace': namespace,
          if (node.isNotEmpty) 'node': node,
          if (phase.isNotEmpty) 'phase': phase,
          if (workloadKind.isNotEmpty) 'workload_kind': workloadKind,
          if (workloadName.isNotEmpty) 'workload_name': workloadName,
        },
      ),
    ),
  );

  /// The organization's cloud connections, each with the last poll per
  /// scope, and whether this server can keep credentials at all.
  Future<CloudConnectionList> cloudConnections() async =>
      CloudConnectionList.fromJson(
        await _send('GET', '/api/v1/cloud/connections'),
      );

  /// One connection's recent polls, newest first: what each one collected,
  /// what it cost in provider requests and what failed.
  Future<CloudRunList> cloudRuns(
    String id, {
    String scope = '',
    int limit = 50,
  }) async => CloudRunList.fromJson(
    await _send(
      'GET',
      '/api/v1/cloud/connections/${Uri.encodeComponent(id)}/runs'
          '?limit=$limit${scope.isEmpty ? '' : '&scope=${Uri.encodeQueryComponent(scope)}'}',
    ),
  );

  /// What each cloud provider asks for and which services it can be read
  /// from: the form is built from this.
  Future<CloudProviderCatalog> cloudProviders() async =>
      CloudProviderCatalog.fromJson(
        await _send('GET', '/api/v1/cloud/providers'),
      );

  /// Stores a connection, a `CloudConnectionInput` of the contract.
  Future<void> createCloudConnection(Map<String, Object?> input) =>
      _send('POST', '/api/v1/cloud/connections', body: input);

  /// Writes over one. Null `credentials` in [input] keep the stored ones.
  Future<void> updateCloudConnection(String id, Map<String, Object?> input) =>
      _send(
        'PUT',
        '/api/v1/cloud/connections/${Uri.encodeComponent(id)}',
        body: input,
      );

  Future<void> deleteCloudConnection(String id) =>
      _send('DELETE', '/api/v1/cloud/connections/${Uri.encodeComponent(id)}');

  /// Makes one real call to the provider, with credentials that were typed or
  /// with the stored ones of a connection. A 200 can say that it failed.
  Future<CloudTestResult> testCloudConnection(
    Map<String, Object?> input,
  ) async => CloudTestResult.fromJson(
    await _send('POST', '/api/v1/cloud/connections/test', body: input),
  );

  /// The clusters with data in the window, by name.
  Future<KubernetesClusterPage> k8sClusters() async =>
      KubernetesClusterPage.fromJson(
        await _send('GET', '/api/v1/kubernetes/clusters'),
      );

  /// One cluster: its totals, its workload health by kind and the latest
  /// Warning events.
  Future<KubernetesClusterDetail> k8sCluster(String uid) async =>
      KubernetesClusterDetail.fromJson(
        await _send(
          'GET',
          '/api/v1/kubernetes/clusters/${Uri.encodeComponent(uid)}',
        ),
      );

  Future<KubernetesNodePage> k8sNodes({
    String clusterUid = '',
    String q = '',
    String sort = 'name',
    String dir = 'asc',
    int limit = 50,
    int offset = 0,
  }) async => KubernetesNodePage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/kubernetes/nodes',
        q,
        extra: {
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
          if (clusterUid.isNotEmpty) 'cluster_uid': clusterUid,
        },
      ),
    ),
  );

  Future<KubernetesWorkloadPage> k8sWorkloads({
    String clusterUid = '',
    String namespace = '',
    String kind = '',
    String health = '',
    String q = '',
    String sort = 'name',
    String dir = 'asc',
    int limit = 50,
    int offset = 0,
  }) async => KubernetesWorkloadPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/kubernetes/workloads',
        q,
        extra: {
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
          if (clusterUid.isNotEmpty) 'cluster_uid': clusterUid,
          if (namespace.isNotEmpty) 'namespace': namespace,
          if (kind.isNotEmpty) 'kind': kind,
          if (health.isNotEmpty) 'health': health,
        },
      ),
    ),
  );

  /// The cluster's events, newest first. Warnings are what anybody opens
  /// this for, so the type is a filter rather than a thing to scroll past.
  Future<KubernetesEventList> k8sEvents({
    String clusterUid = '',
    String namespace = '',
    String type = '',
    String objectKind = '',
    String objectName = '',
    int limit = 100,
  }) async => KubernetesEventList.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/kubernetes/events',
        '',
        extra: {
          'limit': '$limit',
          if (objectKind.isNotEmpty) 'object_kind': objectKind,
          if (objectName.isNotEmpty) 'object_name': objectName,
          if (clusterUid.isNotEmpty) 'cluster_uid': clusterUid,
          if (namespace.isNotEmpty) 'namespace': namespace,
          if (type.isNotEmpty) 'type': type,
        },
      ),
    ),
  );

  /// `status=true` asks the server to compute each SLO's budget, which is the
  /// only reason to look at this list on a phone.
  /// Computing the budgets is the slow part, so a form that only needs the
  /// names asks without [status].
  Future<SloPage> slos({String q = '', bool status = true}) async =>
      SloPage.fromJson(
        await _send(
          'GET',
          _listPath('/api/v1/slos', q, extra: {if (status) 'status': 'true'}),
        ),
      );

  Future<SyntheticPage> synthetics({String q = ''}) async =>
      SyntheticPage.fromJson(
        await _send('GET', _listPath('/api/v1/synthetics/checks', q)),
      );

  /// One check: its schedule per location, the period's summary and the runs
  /// that failed. The list already carries the rest.
  Future<SyntheticResults> syntheticResults(String id) async =>
      SyntheticResults.fromJson(
        await _send(
          'GET',
          '/api/v1/synthetics/checks/${Uri.encodeComponent(id)}/results',
        ),
      );

  Future<JobMonitorPage> jobMonitors({String q = ''}) async =>
      JobMonitorPage.fromJson(
        await _send('GET', _listPath('/api/v1/jobs/monitors', q)),
      );

  /// The advisories, grouped. The counters in the answer are of the whole
  /// list, not of the page. An older server ignores [q].
  Future<VulnPage> vulnerabilities({
    String q = '',
    String severity = '',
    String sort = 'priority',
    String dir = 'asc',
    int limit = 50,
    int offset = 0,
  }) async => VulnPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/vulnerabilities',
        q,
        extra: {
          if (severity.isNotEmpty) 'severity': severity,
          ..._prioritySort(sort, dir),
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  /// The findings as work to do, or one of the groups it only counts. An older
  /// server takes "work" for the id of an advisory, and answers 404.
  Future<VulnWorkPage> vulnerabilityWork({
    VulnWaiting? waiting,
    int limit = 50,
    int offset = 0,
  }) async => VulnWorkPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/vulnerabilities/work',
        '',
        extra: {
          if (waiting != null) 'waiting': waiting.wire,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  Future<VulnWorkDetail> vulnerabilityWorkItem(String id) async =>
      VulnWorkDetail.fromJson(
        await _send(
          'GET',
          '/api/v1/vulnerabilities/work/${Uri.encodeComponent(id)}',
        ),
      );

  /// Known vulnerabilities in the libraries of applications, of one [service] or
  /// of all.
  Future<ServiceVulnList> serviceVulnerabilities({
    String service = '',
    String severity = '',
    String sort = 'priority',
    String dir = 'asc',
    int limit = 50,
    int offset = 0,
  }) async => ServiceVulnList.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/service-vulnerabilities',
        '',
        extra: {
          if (service.isNotEmpty) 'service': service,
          if (severity.isNotEmpty) 'severity': severity,
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  /// The libraries a service runs with, and the reports they come from.
  Future<ServicePackageList> servicePackages(
    String service, {
    String q = '',
    String sort = 'name',
    String dir = 'asc',
    int limit = 50,
    int offset = 0,
  }) async => ServicePackageList.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/apm/services/${Uri.encodeComponent(service)}/packages',
        q,
        extra: {
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  Future<DbInstancePage> dbInstances({
    String sort = 'time',
    String dir = 'desc',
    int limit = 50,
    int offset = 0,
  }) async => DbInstancePage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/db/instances',
        '',
        extra: {
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  /// Every wait event of an instance in the range, where [dbActivity] holds
  /// the top ones. 404 on a server older than this list.
  Future<DbWaitPage> dbActivityWaits({
    required String instance,
    String sort = 'samples',
    String dir = 'desc',
    int limit = 50,
    int offset = 0,
  }) async => DbWaitPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/db/activity/waits',
        '',
        extra: {
          'instance': instance,
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  /// Every statement the session samples caught, where [dbActivity] holds
  /// the top ones. 404 on a server older than this list.
  Future<DbActivityQueryPage> dbActivityQueries({
    required String instance,
    String sort = 'samples',
    String dir = 'desc',
    int limit = 50,
    int offset = 0,
  }) async => DbActivityQueryPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/db/activity/queries',
        '',
        extra: {
          'instance': instance,
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  /// The instances whose statistics hold a normalized statement, heaviest
  /// first: the way from an application's call to the server's view of it.
  Future<DbLookupPage> dbLookup({
    required String dbSystem,
    required String statement,
  }) async => DbLookupPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/db/lookup',
        '',
        extra: {'db_system': dbSystem, 'statement': statement},
      ),
    ),
  );

  /// What one instance is busy with: average active sessions per wait type,
  /// the top wait events and the statements the samples were running.
  Future<DbActivity> dbActivity(String instance) async => DbActivity.fromJson(
    await _send(
      'GET',
      _listPath('/api/v1/db/activity', '', extra: {'instance': instance}),
    ),
  );

  /// The statements of an instance, heaviest first by [sort].
  Future<DbQueryPage> dbQueries({
    required String instance,
    String sort = 'time',
    String dir = 'desc',
    String q = '',
    int limit = 50,
    int offset = 0,
  }) async => DbQueryPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/db/queries',
        q,
        extra: {
          'instance': instance,
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  /// One statement: its series, its plans, its waits and the services that
  /// run it.
  Future<DbQueryDetail> dbQuery({
    required String instance,
    required String fingerprint,
  }) async => DbQueryDetail.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/db/queries/${Uri.encodeComponent(fingerprint)}',
        '',
        extra: {'instance': instance},
      ),
    ),
  );

  /// The latest session sample: who is connected, what they are waiting on
  /// and who is blocking whom.
  Future<DbSessionPage> dbSessions(String instance) async =>
      DbSessionPage.fromJson(
        await _send(
          'GET',
          _listPath('/api/v1/db/sessions', '', extra: {'instance': instance}),
        ),
      );

  /// A path with `q` only when there is one: an empty `q=` is a filter that
  /// matches the empty string on some endpoints and everything on others, and
  /// neither is what an empty search box means.
  String _listPath(
    String path,
    String q, {
    Map<String, String> extra = const {},
  }) {
    final query = <String, String>{...extra};
    if (q.trim().isNotEmpty) query['q'] = q.trim();
    return query.isEmpty ? path : '$path?${Uri(queryParameters: query).query}';
  }

  /// The explorer views somebody kept: their own private ones and the
  /// organization's.
  ///
  /// PostgreSQL only; a 404 means this installation cannot keep views,
  /// which is a different thing from having none.
  Future<SavedViewPage> savedViews(String signal) async =>
      SavedViewPage.fromJson(
        await _send(
          'GET',
          _listPath('/api/v1/saved-views', '', extra: {'signal': signal}),
        ),
      );

  /// Keeps one. `state` is the web's own shape, so a view saved here opens
  /// there and the other way round.
  Future<SavedView> createSavedView({
    required String signal,
    required String name,
    required String visibility,
    required Map<String, Object?> state,
    String description = '',
  }) async => SavedView.fromJson(
    await _send(
      'POST',
      '/api/v1/saved-views',
      body: _savedViewBody(
        signal: signal,
        name: name,
        visibility: visibility,
        state: state,
        description: description,
      ),
    ),
  );

  /// Writes over one. The whole view goes back, so the name, the visibility
  /// and the description are sent as they were unless the caller changed
  /// them -- a PUT that left them out would quietly empty them.
  Future<SavedView> updateSavedView(
    String id, {
    required String signal,
    required String name,
    required String visibility,
    required Map<String, Object?> state,
    String description = '',
  }) async => SavedView.fromJson(
    await _send(
      'PUT',
      '/api/v1/saved-views/${Uri.encodeComponent(id)}',
      body: _savedViewBody(
        signal: signal,
        name: name,
        visibility: visibility,
        state: state,
        description: description,
      ),
    ),
  );

  Future<void> deleteSavedView(String id) =>
      _send('DELETE', '/api/v1/saved-views/${Uri.encodeComponent(id)}');

  Map<String, Object?> _savedViewBody({
    required String signal,
    required String name,
    required String visibility,
    required Map<String, Object?> state,
    required String description,
  }) => {
    'signal': signal,
    'name': name,
    'visibility': visibility,
    'state': state,
    if (description.isNotEmpty) 'description': description,
  };

  /// Which series behaved differently in a window than before it.
  ///
  /// The window is required and at most six hours; the baseline defaults to
  /// four window-lengths before it, which is the server's own choice and
  /// not something this app should second-guess.
  Future<MetricCorrelations> correlateMetrics({
    required DateTime from,
    required DateTime to,
    String metric = '',
    String hostId = '',
  }) async => MetricCorrelations.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/metrics/correlate',
        '',
        extra: {
          'from': from.toUtc().toIso8601String(),
          'to': to.toUtc().toIso8601String(),
          if (metric.isNotEmpty) 'metric': metric,
          if (hostId.isNotEmpty) 'host_id': hostId,
        },
      ),
    ),
  );

  /// The traces behind one metric's data points, so a spike can be opened
  /// as a request.
  Future<MetricExemplarsResponse> metricExemplars({
    required String metric,
    List<Map<String, Object?>> filters = const [],
    int limit = 20,
  }) async => MetricExemplarsResponse.fromJson(
    await _send(
      'POST',
      '/api/v1/metrics/exemplars',
      body: {
        'metric': metric,
        if (filters.isNotEmpty) 'filters': filters,
        'limit': limit,
      },
    ),
  );

  /// Spans per bucket for the traces list's conditions, with the p50, p95
  /// and p99 of their duration.
  Future<TracesAggregateResponse> traceVolume({
    String q = '',
    List<Map<String, Object?>> filters = const [],
  }) async => TracesAggregateResponse.fromJson(
    await _send(
      'POST',
      '/api/v1/traces/aggregate',
      body: {
        // The same shape the list is asked with, so the chart is of the
        // rows underneath it rather than of everything.
        'root_only': true,
        if (filters.isNotEmpty || q.isNotEmpty)
          'filters': [
            if (q.trim().isNotEmpty)
              {'key': 'service_name', 'op': 'contains', 'value': q.trim()},
            ...filters,
          ],
      },
    ),
  );

  /// The distinct messages behind the matching logs.
  ///
  /// The processor masks the variable parts of a body into a template, so
  /// this answers "what is being said" rather than "what was said at
  /// 10:04" -- the question a thousand lines a minute makes unanswerable
  /// any other way.
  Future<LogsPatternsResponse> logPatterns({
    String q = '',
    List<Map<String, Object?>> filters = const [],
    int limit = 50,
  }) async => LogsPatternsResponse.fromJson(
    await _send(
      'POST',
      '/api/v1/logs/patterns',
      body: {
        if (q.isNotEmpty) 'q': q,
        if (filters.isNotEmpty) 'filters': filters,
        'limit': limit,
      },
    ),
  );

  /// How many logs arrived when, for the same filters.
  Future<LogsAggregateResponse> logVolume({
    String q = '',
    List<Map<String, Object?>> filters = const [],
    String groupBy = '',
  }) async => LogsAggregateResponse.fromJson(
    await _send(
      'POST',
      '/api/v1/logs/aggregate',
      body: {
        if (q.isNotEmpty) 'q': q,
        if (filters.isNotEmpty) 'filters': filters,
        if (groupBy.isNotEmpty) 'group_by': groupBy,
      },
    ),
  );

  /// The attribute keys one signal has, most frequent first.
  ///
  /// The dictionary behind every filter builder: a key somebody can filter
  /// on is one the data actually has, not one they remembered.
  Future<FieldKeysResponse> fieldKeys({
    required String signal,
    String q = '',
    String metric = '',
  }) async => FieldKeysResponse.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/fields/keys',
        '',
        extra: {
          'signal': signal,
          if (q.isNotEmpty) 'q': q,
          if (metric.isNotEmpty) 'metric': metric,
        },
      ),
    ),
  );

  /// The values of one key, with how often each one occurs.
  Future<FieldValuesResponse> fieldValues({
    required String signal,
    required String key,
    String q = '',
    String metric = '',
  }) async => FieldValuesResponse.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/fields/values',
        '',
        extra: {
          'signal': signal,
          'key': key,
          if (q.isNotEmpty) 'q': q,
          if (metric.isNotEmpty) 'metric': metric,
        },
      ),
    ),
  );

  /// What this account may ask for: an export of its data, a deletion, and
  /// whether either needs a password or a recent SSO sign-in.
  Future<AccountPrivacy> accountPrivacy() async =>
      AccountPrivacy.fromJson(await _send('GET', '/api/v1/account/privacy'));

  /// The exports this account asked for, newest first.
  Future<DataExportList> personalExports() async => DataExportList.fromJson(
    await _send('GET', '/api/v1/account/data-exports'),
  );

  /// Queues one. The file is produced in the background and downloaded
  /// from the web, which is where a file is useful.
  Future<void> requestPersonalExport() =>
      _send('POST', '/api/v1/account/data-exports');

  /// Sends the verification link again, to the address being verified.
  Future<void> resendVerificationEmail() =>
      _send('POST', '/api/v1/auth/verify-email/resend');

  /// Deletes this account. The e-mail is typed again because the server
  /// asks for it, and because this cannot be undone.
  Future<void> deleteAccount({
    required String confirmEmail,
    String password = '',
  }) => _send(
    'POST',
    '/api/v1/account/delete',
    body: {
      'confirm_email': confirmEmail,
      if (password.isNotEmpty) 'password': password,
    },
  );

  /// Schedules the organization's deletion. It runs after a grace period,
  /// and can be cancelled until then.
  Future<void> scheduleOrgDeletion({
    required String confirmName,
    String password = '',
  }) => _send(
    'POST',
    '/api/v1/orgs/current/deletion',
    body: {
      'confirm_name': confirmName,
      if (password.isNotEmpty) 'password': password,
    },
  );

  Future<void> cancelOrgDeletion(String id) =>
      _send('POST', '/api/v1/org-deletions/${Uri.encodeComponent(id)}/cancel');

  /// Every single sign-on connection, and what the identity provider has
  /// to be told about this installation.
  Future<SSOState> ssoConnections() async =>
      SSOState.fromJson(await _send('GET', '/api/v1/sso/connections'));

  /// One of them. The URLs that the identity provider needs are its own.
  Future<SSOState> ssoConnection(String id) async => SSOState.fromJson(
    await _send('GET', '/api/v1/sso/connections/${Uri.encodeComponent(id)}'),
  );

  /// [input] is the whole connection (SSOConnectionInput of the contract):
  /// what is left out is reset, except a secret, which then stays.
  Future<SSOState> createSsoConnection(Map<String, Object?> input) async =>
      SSOState.fromJson(
        await _send('POST', '/api/v1/sso/connections', body: input),
      );

  Future<SSOState> updateSsoConnection(
    String id,
    Map<String, Object?> input,
  ) async => SSOState.fromJson(
    await _send(
      'PUT',
      '/api/v1/sso/connections/${Uri.encodeComponent(id)}',
      body: input,
    ),
  );

  Future<void> deleteSsoConnection(String id) =>
      _send('DELETE', '/api/v1/sso/connections/${Uri.encodeComponent(id)}');

  /// Where the browser goes for a test sign-in, which signs nobody in.
  Future<String> startSsoTest(String id) async {
    final answer = await _send(
      'POST',
      '/api/v1/sso/connections/${Uri.encodeComponent(id)}/test/start',
    );
    return answer is Map ? '${answer['redirect_url'] ?? ''}' : '';
  }

  /// Reads the documents of the identity provider again.
  Future<SSOState> refreshSsoConnection(String id) async => SSOState.fromJson(
    await _send(
      'POST',
      '/api/v1/sso/connections/${Uri.encodeComponent(id)}/refresh',
    ),
  );

  /// Confirms a change of the metadata that waits, named by its [digest].
  Future<SSOState> acceptSsoMetadata(String id, String digest) async =>
      SSOState.fromJson(
        await _send(
          'POST',
          '/api/v1/sso/connections/${Uri.encodeComponent(id)}/metadata/accept',
          body: {'digest': digest},
        ),
      );

  /// What the server can check about a connection without anybody signing
  /// in: the discovery document, the certificates, the clock.
  Future<SSOTestResult> testSsoConnection(String id) async =>
      SSOTestResult.fromJson(
        await _send(
          'POST',
          '/api/v1/sso/connections/${Uri.encodeComponent(id)}/test',
        ),
      );

  /// Which e-mail domains sign in through SSO.
  Future<SSODomainPage> ssoDomains() async =>
      SSODomainPage.fromJson(await _send('GET', '/api/v1/sso/domains'));

  Future<void> addSsoDomain(String domain) =>
      _send('POST', '/api/v1/sso/domains', body: {'domain': domain});

  /// Asks the server to check a domain, by DNS or by e-mail.
  Future<SSODomain> verifySsoDomain(
    String id, {
    required String method,
    String emailLocalPart = '',
  }) async => SSODomain.fromJson(
    await _send(
      'POST',
      '/api/v1/sso/domains/${Uri.encodeComponent(id)}/verify',
      body: {
        'method': method,
        if (emailLocalPart.isNotEmpty) 'email_local_part': emailLocalPart,
      },
    ),
  );

  /// Which connection a domain signs in through; null is the default one.
  Future<SSODomain> assignSsoDomain(String id, String? connectionId) async =>
      SSODomain.fromJson(
        await _send(
          'PUT',
          '/api/v1/sso/domains/${Uri.encodeComponent(id)}',
          body: {'connection_id': connectionId},
        ),
      );

  Future<void> deleteSsoDomain(String id) =>
      _send('DELETE', '/api/v1/sso/domains/${Uri.encodeComponent(id)}');

  /// Whether everyone has to sign in through SSO, and who may not.
  Future<SSOState> setSsoEnforcement(
    String id, {
    required bool enforce,
    required List<String> breakGlassUserIds,
  }) async => SSOState.fromJson(
    await _send(
      'PUT',
      '/api/v1/sso/connections/${Uri.encodeComponent(id)}/enforcement',
      body: {
        'enforce': enforce,
        // Sent whole, because the endpoint replaces the list: leaving it
        // out would empty it and lock everybody into the IdP.
        'break_glass_user_ids': breakGlassUserIds,
      },
    ),
  );

  /// Which IdP group becomes which role: of one connection, or with null of the
  /// organization, which is what a connection without its own uses.
  Future<List<SSORoleMapping>> ssoRoleMappings([String? connectionId]) async {
    final answer = connectionId == null
        ? await _send('GET', '/api/v1/sso/role-mappings')
        : await _send(
            'GET',
            '/api/v1/sso/connections/${Uri.encodeComponent(connectionId)}/role-mappings',
          );
    return SSORoleMappingPage.fromJson(answer).mappings;
  }

  /// Replaces the whole set, as the endpoint does.
  Future<List<SSORoleMapping>> putSsoRoleMappings(
    String? connectionId,
    List<SSORoleMapping> mappings,
  ) async {
    final body = {
      'mappings': [for (final m in mappings) m.toJson()],
    };
    final answer = connectionId == null
        ? await _send('PUT', '/api/v1/sso/role-mappings', body: body)
        : await _send(
            'PUT',
            '/api/v1/sso/connections/${Uri.encodeComponent(connectionId)}/role-mappings',
            body: body,
          );
    return SSORoleMappingPage.fromJson(answer).mappings;
  }

  /// The tokens an identity provider provisions users with.
  Future<ScimTokenPage> scimTokens() async =>
      ScimTokenPage.fromJson(await _send('GET', '/api/v1/scim/tokens'));

  /// Its secret is in this answer and nowhere else.
  Future<ScimTokenCreated> createScimToken(String name) async =>
      ScimTokenCreated.fromJson(
        await _send('POST', '/api/v1/scim/tokens', body: {'name': name}),
      );

  Future<void> revokeScimToken(String id) =>
      _send('DELETE', '/api/v1/scim/tokens/${Uri.encodeComponent(id)}');

  /// How full the ClickHouse disks are, and the levels they are reported
  /// at. Admin and above; the disks belong to the operator.
  Future<DiskSpace> diskSpace() async =>
      DiskSpace.fromJson(await _send('GET', '/api/v1/storage/disk'));

  /// The server itself: heartbeat, backups and who hears of its problems.
  /// Older servers answer 404, and who may not update the server gets 403.
  Future<InstallationSettings> installationSettings() async =>
      InstallationSettings.fromJson(
        await _send('GET', '/api/v1/installation/settings'),
      );

  /// Changes what [patch] has in it: an InstallationSettingsPatch of the
  /// contract.
  Future<InstallationSettings> updateInstallation(
    Map<String, Object?> patch,
  ) async => InstallationSettings.fromJson(
    await _send('PATCH', '/api/v1/installation/settings', body: patch),
  );

  /// Has the server request the heartbeat address now.
  Future<InstallationHeartbeatTest> testHeartbeat() async =>
      InstallationHeartbeatTest.fromJson(
        await _send('POST', '/api/v1/installation/heartbeat/test'),
      );

  /// Queues a backup, which openlog-updater makes.
  Future<void> runBackup() => _send('POST', '/api/v1/installation/backup/run');

  /// A backup that is restored into a throw-away database.
  Future<void> testBackup() =>
      _send('POST', '/api/v1/installation/backup/test');

  /// Makes a key pair. The server keeps neither of them; the private key is in
  /// this answer only.
  Future<InstallationBackupKey> createBackupKey() async =>
      InstallationBackupKey.fromJson(
        await _send('POST', '/api/v1/installation/backup/key'),
      );

  /// Sets the levels: a DiskSpaceSettingsInput, where null is the built-in one.
  Future<DiskSpace> updateDiskSpace(Map<String, Object?> levels) async =>
      DiskSpace.fromJson(
        await _send('PUT', '/api/v1/storage/disk/settings', body: levels),
      );

  Future<DiskSpace> resetDiskSpace() async => DiskSpace.fromJson(
    await _send('DELETE', '/api/v1/storage/disk/settings'),
  );

  /// The plans an operator can assign.
  Future<PlanCatalog> plans() async =>
      PlanCatalog.fromJson(await _send('GET', '/api/v1/plans'));

  /// The plan of any organization, by its id or tenant id. Operators only.
  Future<OrgPlan> orgPlan(String org) async => OrgPlan.fromJson(
    await _send('GET', '/api/v1/admin/orgs/${Uri.encodeComponent(org)}/plan'),
  );

  Future<OrgPlan> updateOrgPlan(String org, Map<String, Object?> plan) async =>
      OrgPlan.fromJson(
        await _send(
          'PUT',
          '/api/v1/admin/orgs/${Uri.encodeComponent(org)}/plan',
          body: plan,
        ),
      );

  /// Scheduled and finished deletions of organizations. Operators only.
  Future<List<OrgDeletion>> orgDeletions() async => _objects(
    await _send('GET', '/api/v1/admin/org-deletions?limit=500'),
    'deletions',
    OrgDeletion.fromJson,
  );

  /// [immediate] leaves the grace period out.
  Future<void> adminScheduleOrgDeletion(
    String org, {
    required String reason,
    required bool immediate,
  }) => _send(
    'POST',
    '/api/v1/admin/orgs/${Uri.encodeComponent(org)}/deletion',
    body: {'reason': reason, 'immediate': immediate},
  );

  Future<void> adminCancelOrgDeletion(String id) => _send(
    'POST',
    '/api/v1/admin/org-deletions/${Uri.encodeComponent(id)}/cancel',
  );

  /// The certificates of one subject, found by the hash of its id.
  Future<List<DeletionCertificate>> deletionCertificates(
    String subjectHash,
  ) async => _objects(
    await _send(
      'GET',
      '/api/v1/admin/deletion-certificates?subject_hash=$subjectHash&limit=100',
    ),
    'certificates',
    DeletionCertificate.fromJson,
  );

  /// What the public status page announces, for the operators who write it.
  Future<List<StatusIncident>> statusIncidents() async => _objects(
    await _send('GET', '/api/v1/admin/status/incidents'),
    'incidents',
    StatusIncident.fromJson,
  );

  /// Publishes a StatusIncidentInput of the contract.
  Future<void> createStatusIncident(Map<String, Object?> incident) =>
      _send('POST', '/api/v1/admin/status/incidents', body: incident);

  Future<void> addStatusIncidentUpdate(
    String id, {
    required String status,
    required String message,
  }) => _send(
    'POST',
    '/api/v1/admin/status/incidents/${Uri.encodeComponent(id)}/updates',
    body: {'status': status, 'message': message},
  );

  Future<void> deleteStatusIncident(String id) => _send(
    'DELETE',
    '/api/v1/admin/status/incidents/${Uri.encodeComponent(id)}',
  );

  /// Suspension, trial and support access of this organization. 404 where the
  /// server has no accounts.
  Future<OrgSaaSState> orgSaaSState() async =>
      OrgSaaSState.fromJson(await _send('GET', '/api/v1/orgs/current/saas'));

  /// Lets openlog support look at this organization for [duration], `24h` or
  /// `7d`.
  Future<OrgSaaSState> allowSupport(String duration) async =>
      OrgSaaSState.fromJson(
        await _send(
          'PUT',
          '/api/v1/orgs/current/support-access',
          body: {'duration': duration},
        ),
      );

  Future<OrgSaaSState> endSupport() async => OrgSaaSState.fromJson(
    await _send('DELETE', '/api/v1/orgs/current/support-access'),
  );

  /// The exports of the organization, newest first. Owners only.
  Future<DataExportList> orgExports() async =>
      DataExportList.fromJson(await _send('GET', '/api/v1/data-exports'));

  /// Queues one. [from] and [to] belong to [signals]; without any, only the
  /// settings and records are exported.
  Future<void> requestOrgExport({
    List<String> signals = const [],
    DateTime? from,
    DateTime? to,
  }) => _send(
    'POST',
    '/api/v1/data-exports',
    body: {
      'signals': signals,
      if (signals.isNotEmpty) ...{
        'from': from?.toUtc().toIso8601String(),
        'to': to?.toUtc().toIso8601String(),
      },
    },
  );

  /// The archive of an export, of the organization or of this person.
  Future<void> downloadExport(String id, Sink<List<int>> out) => _download(
    '/api/v1/data-exports/${Uri.encodeComponent(id)}/download',
    out,
  );

  /// The usage of a period as `csv` or `json`. Admins and owners.
  Future<void> downloadUsage({
    required String period,
    required String format,
    required Sink<List<int>> out,
  }) => _download(
    _listPath(
      '/api/v1/usage/export',
      '',
      extra: {'period': period, 'format': format},
    ),
    out,
  );

  /// What the organization used this billing period, against its plan.
  ///
  /// [period] is `current`, `previous` or a `YYYY-MM` month, as the server
  /// names them.
  /// The public status page: component health, uptime, incidents and
  /// maintenance. No authentication, and 404 where the page is turned off
  /// (OPENLOG_STATUS_PAGE_ENABLED).
  Future<StatusPage> statusPage() async =>
      StatusPage.fromJson(await _send('GET', '/api/v1/status'));

  /// Whether dashboards of this organization may be shared by link.
  Future<DashboardSettings> dashboardSettings() async =>
      DashboardSettings.fromJson(
        await _send('GET', '/api/v1/dashboards/settings'),
      );

  /// Both settings go in every time: one that is left out is taken away.
  Future<DashboardSettings> updateDashboardSettings({
    required bool shareLinks,
    required List<String> reportDomains,
  }) async => DashboardSettings.fromJson(
    await _send(
      'PUT',
      '/api/v1/dashboards/settings',
      body: {
        'share_links_enabled': shareLinks,
        'report_domains': reportDomains,
      },
    ),
  );

  /// What the vulnerability catalog holds and when each feed last synced.
  ///
  /// 404 where the catalog is not enabled at all, which the screen reads as
  /// "this installation does not scan" rather than as an outage.
  Future<VulnCatalogStatus> vulnCatalogStatus() async =>
      VulnCatalogStatus.fromJson(
        await _send('GET', '/api/v1/vulnerabilities/catalog/status'),
      );

  /// One row per day of the period, so the overview's total has a shape.
  Future<UsageDaily> usageDaily({String period = ''}) async =>
      UsageDaily.fromJson(
        await _send(
          'GET',
          _listPath(
            '/api/v1/usage/daily',
            '',
            extra: {if (period.isNotEmpty) 'period': period},
          ),
        ),
      );

  /// The services or hosts storing the most. `by` is `service` or `host`.
  Future<UsageTop> usageTop({
    String period = '',
    String by = 'service',
    int limit = 10,
  }) async => UsageTop.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/usage/top',
        '',
        extra: {
          if (period.isNotEmpty) 'period': period,
          'by': by,
          'limit': '$limit',
        },
      ),
    ),
  );

  /// Where the organization stands against its quota right now.
  Future<UsageStatus> usageStatus() async =>
      UsageStatus.fromJson(await _send('GET', '/api/v1/usage/status'));

  /// The ClickHouse limits a query of this organization runs under, and
  /// which layer each one comes from.
  Future<OrgQueryLimits> queryLimits() async =>
      OrgQueryLimits.fromJson(await _send('GET', '/api/v1/usage/query-limits'));

  /// Sets the organization's own limits; null inherits.
  Future<OrgQueryLimits> updateQueryLimits(Map<String, Object?> limits) async =>
      OrgQueryLimits.fromJson(
        await _send('PUT', '/api/v1/usage/query-limits', body: limits),
      );

  Future<OrgQueryLimits> resetQueryLimits() async => OrgQueryLimits.fromJson(
    await _send('DELETE', '/api/v1/usage/query-limits'),
  );

  Future<UsageOverview> usage({String period = ''}) async =>
      UsageOverview.fromJson(
        await _send(
          'GET',
          _listPath(
            '/api/v1/usage',
            '',
            extra: {if (period.isNotEmpty) 'period': period},
          ),
        ),
      );

  /// The organization itself: its name, its ids and the language the
  /// server writes in for everyone in it.
  Future<Organization> currentOrg() async =>
      Organization.fromJson(await _send('GET', '/api/v1/orgs/current'));

  /// Renames it, or changes that language. Both go in one PATCH because
  /// the endpoint takes both; sending only what changed keeps the other
  /// one as it is.
  Future<Organization> updateCurrentOrg({
    String? name,
    String? language,
  }) async => Organization.fromJson(
    await _send(
      'PATCH',
      '/api/v1/orgs/current',
      body: {'name': ?name, 'language': ?language},
    ),
  );

  /// The stored source maps, newest first. The documents themselves are
  /// never served back -- they are read only to un-minify a stack.
  Future<SourceMapPage> sourceMaps() async =>
      SourceMapPage.fromJson(await _send('GET', '/api/v1/source-maps'));

  /// Stores the map of [script] for [app], in place of the one held for it.
  Future<void> uploadSourceMap({
    required String app,
    required String script,
    required List<int> file,
  }) => _send(
    'POST',
    _listPath('/api/v1/source-maps', '', extra: {'app': app, 'script': script}),
    bytes: file,
    // The time is for the whole upload, which a phone network makes long.
    within: const Duration(minutes: 5),
  );

  Future<void> deleteSourceMap(String id) =>
      _send('DELETE', '/api/v1/source-maps/${Uri.encodeComponent(id)}');

  /// What changed in the organization, newest first.
  ///
  /// [cursor] continues the previous page and must be used with the same
  /// filters: the server builds it from them.
  Future<AuditLogPage> auditLog({
    String actor = '',
    String action = '',
    String cursor = '',
    int limit = 50,
  }) async => AuditLogPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/audit-log',
        '',
        extra: {
          if (actor.isNotEmpty) 'actor': actor,
          if (action.isNotEmpty) 'action': action,
          if (cursor.isNotEmpty) 'cursor': cursor,
          'limit': '$limit',
        },
      ),
    ),
  );

  /// The ingest license keys, including revoked ones.
  Future<LicenseKeyPage> licenseKeys() async =>
      LicenseKeyPage.fromJson(await _send('GET', '/api/v1/license-keys'));

  /// Makes one. The generated value comes back once and never again.
  /// With [value] the key has that value, which is stored as a hash only.
  Future<LicenseKeyCreated> createLicenseKey(
    String name, {
    String? value,
  }) async => LicenseKeyCreated.fromJson(
    await _send(
      'POST',
      '/api/v1/license-keys',
      body: {'name': name, 'key': ?value},
    ),
  );

  /// Revokes one. Ingest keeps accepting it for up to the auth cache TTL,
  /// which is the server's own behaviour and worth saying on screen.
  Future<void> revokeLicenseKey(String id) =>
      _send('DELETE', '/api/v1/license-keys/${Uri.encodeComponent(id)}');

  Future<ApiKeyPage> apiKeys() async =>
      ApiKeyPage.fromJson(await _send('GET', '/api/v1/api-keys'));

  Future<ApiKeyCreated> createApiKey({
    required String name,
    required String role,
    DateTime? expiresAt,
  }) async => ApiKeyCreated.fromJson(
    await _send(
      'POST',
      '/api/v1/api-keys',
      body: {
        'name': name,
        'role': role,
        'expires_at': ?expiresAt?.toUtc().toIso8601String(),
      },
    ),
  );

  /// Revokes one, effective immediately.
  Future<void> revokeApiKey(String id) =>
      _send('DELETE', '/api/v1/api-keys/${Uri.encodeComponent(id)}');

  Future<BrowserKeyPage> browserKeys() async =>
      BrowserKeyPage.fromJson(await _send('GET', '/api/v1/browser-keys'));

  /// Makes one.
  ///
  /// Exactly one allowlist goes with the kind -- `origins` for a browser
  /// key, `app_ids` for a mobile one -- and sending the other, or neither,
  /// is a 400. The screen asks for the one that belongs to the choice.
  Future<BrowserKeyCreated> createBrowserKey(Map<String, Object?> key) async =>
      BrowserKeyCreated.fromJson(
        await _send('POST', '/api/v1/browser-keys', body: key),
      );

  /// Replaces what a key may do. Its value stays, so the page does not change.
  Future<void> updateBrowserKey(String id, Map<String, Object?> key) => _send(
    'PUT',
    '/api/v1/browser-keys/${Uri.encodeComponent(id)}',
    body: key,
  );

  Future<void> revokeBrowserKey(String id) =>
      _send('DELETE', '/api/v1/browser-keys/${Uri.encodeComponent(id)}');

  /// One page of security findings, with counts over all of them whatever the
  /// filters. No status at all means every status, as the contract has it.
  Future<SecurityFindingList> securityFindings({
    List<String> statuses = const [],
    List<String> severities = const [],
    String kind = '',
    String source = '',
    String ruleId = '',
    String subjectType = '',
    String subjectId = '',
    bool overdue = false,
    String q = '',
    String sort = 'severity',
    String dir = 'desc',
    int limit = 50,
    int offset = 0,
  }) async {
    final query = <String, String>{
      if (statuses.isNotEmpty) 'status': statuses.join(','),
      if (severities.isNotEmpty) 'severity': severities.join(','),
      if (kind.isNotEmpty) 'kind': kind,
      if (source.isNotEmpty) 'source': source,
      if (ruleId.isNotEmpty) 'rule_id': ruleId,
      if (subjectType.isNotEmpty) 'subject_type': subjectType,
      if (subjectId.isNotEmpty) 'subject_id': subjectId,
      if (overdue) 'overdue': 'true',
      if (q.isNotEmpty) 'q': q,
      'sort': sort,
      'dir': dir,
      'limit': '$limit',
      'offset': '$offset',
    };
    return SecurityFindingList.fromJson(
      await _send(
        'GET',
        '/api/v1/security/findings?${Uri(queryParameters: query).query}',
      ),
    );
  }

  /// One finding. The server writes every call to the audit log, so this is
  /// for a person opening or refreshing it and never for a timer.
  Future<SecurityFindingDetail> securityFinding(String id) async =>
      SecurityFindingDetail.fromJson(
        await _send(
          'GET',
          '/api/v1/security/findings/${Uri.encodeComponent(id)}',
        ),
      );

  /// What openlog knows about the same host, service or address around a
  /// finding, [window] to either side (`15m`, `1h`...). Audited like the
  /// finding itself.
  Future<SecurityTimeline> securityFindingTimeline(
    String id, {
    String window = '1h',
  }) async => SecurityTimeline.fromJson(
    await _send(
      'GET',
      '/api/v1/security/findings/${Uri.encodeComponent(id)}/timeline'
          '?before=$window&after=$window',
    ),
  );

  /// What the sensor of the host wrote down around the times of a finding.
  /// Empty for most. Audited like the finding itself.
  Future<List<SecurityHostEvidence>> securityFindingEvidence(String id) async {
    final answer = await _send(
      'GET',
      '/api/v1/security/findings/${Uri.encodeComponent(id)}/evidence',
    );
    return [
      if (answer case {'packages': final List<Object?> packages})
        for (final p in packages) SecurityHostEvidence.fromJson(p),
    ];
  }

  /// Acknowledges, reopens or resolves findings. The answer names only the
  /// ones that changed.
  Future<SecurityStatusChange> setSecurityFindingStatus(
    List<String> ids,
    String status,
  ) async => SecurityStatusChange.fromJson(
    await _send(
      'POST',
      '/api/v1/security/findings/status',
      body: {'ids': ids, 'status': status},
    ),
  );

  /// Findings that belong to one attack, the newest first. Older servers
  /// answer 404.
  Future<SecurityAttackList> securityAttacks({
    List<String> statuses = const [],
    int limit = 50,
    int offset = 0,
  }) async {
    final query = <String, String>{
      if (statuses.isNotEmpty) 'status': statuses.join(','),
      'limit': '$limit',
      'offset': '$offset',
    };
    return SecurityAttackList.fromJson(
      await _send(
        'GET',
        '/api/v1/security/attacks?${Uri(queryParameters: query).query}',
      ),
    );
  }

  /// One attack. Audited like a finding, so never for a timer.
  Future<SecurityAttackDetail> securityAttack(String id) async =>
      SecurityAttackDetail.fromJson(
        await _send(
          'GET',
          '/api/v1/security/attacks/${Uri.encodeComponent(id)}',
        ),
      );

  /// Acknowledges, reopens or resolves every finding of an attack, and
  /// answers with the attack as it is then.
  Future<SecurityAttackDetail> setSecurityAttackStatus(
    String id,
    String status,
  ) async => SecurityAttackDetail.fromJson(
    await _send(
      'POST',
      '/api/v1/security/attacks/${Uri.encodeComponent(id)}/status',
      body: {'status': status},
    ),
  );

  /// Makes a member responsible; an empty [userId] makes nobody.
  Future<SecurityFindingDetail> assignSecurityFinding(
    String id,
    String userId,
  ) async => SecurityFindingDetail.fromJson(
    await _send(
      'PUT',
      '/api/v1/security/findings/${Uri.encodeComponent(id)}/assignee',
      body: {'user_id': userId},
    ),
  );

  Future<SecurityFindingDetail> addSecurityFindingNote(
    String id,
    String note,
  ) async => SecurityFindingDetail.fromJson(
    await _send(
      'POST',
      '/api/v1/security/findings/${Uri.encodeComponent(id)}/notes',
      body: {'note': note},
    ),
  );

  /// Accepts the risk of a finding until [expiresAt].
  Future<SecurityException> createSecurityException(
    String id, {
    required String reason,
    required String ownerUserId,
    required DateTime expiresAt,
  }) async => SecurityException.fromJson(
    await _send(
      'POST',
      '/api/v1/security/findings/${Uri.encodeComponent(id)}/exception',
      body: {
        'reason': reason,
        'owner_user_id': ownerUserId,
        'expires_at': expiresAt.toUtc().toIso8601String(),
      },
    ),
  );

  /// The accepted risks: the running ones, or the ones that ended.
  Future<SecurityExceptionPage> securityExceptions({
    String state = 'active',
    int limit = 50,
    int offset = 0,
  }) async => SecurityExceptionPage.fromJson(
    await _send(
      'GET',
      '/api/v1/security/exceptions?state=$state&limit=$limit&offset=$offset',
    ),
  );

  /// Ends a running exception; its finding is open again.
  Future<void> revokeSecurityException(String id) =>
      _send('DELETE', '/api/v1/security/exceptions/${Uri.encodeComponent(id)}');

  /// The reviews of a finding with AI, newest first. Unlike the finding this
  /// may be polled: it is not an audit event.
  Future<SecurityReviewList> securityReviews(String id) async =>
      SecurityReviewList.fromJson(
        await _send(
          'GET',
          '/api/v1/security/findings/${Uri.encodeComponent(id)}/reviews',
        ),
      );

  /// Asks for a review. The organization pays for it.
  Future<SecurityReviewList> requestSecurityReview(String id) async =>
      SecurityReviewList.fromJson(
        await _send(
          'POST',
          '/api/v1/security/findings/${Uri.encodeComponent(id)}/reviews',
        ),
      );

  /// One review with what was sent for it. Every read is an audit event.
  Future<SecurityReview> securityReview(String findingId, String id) async =>
      SecurityReview.fromJson(
        await _send(
          'GET',
          '/api/v1/security/findings/${Uri.encodeComponent(findingId)}'
              '/reviews/${Uri.encodeComponent(id)}',
        ),
      );

  /// Whether reviews with AI run, and how. They are set up on the web.
  Future<SecurityReviewSettings> securityReviewSettings() async =>
      SecurityReviewSettings.fromJson(
        await _send('GET', '/api/v1/security/review-settings'),
      );

  Future<SecurityReviewSettings> updateSecurityReviewSettings(
    Map<String, Object?> input,
  ) async => SecurityReviewSettings.fromJson(
    await _send('PUT', '/api/v1/security/review-settings', body: input),
  );

  /// One small request with the stored key. That it failed is in the answer.
  Future<SecurityReviewTest> testSecurityReviewSettings() async =>
      SecurityReviewTest.fromJson(
        await _send('POST', '/api/v1/security/review-settings/test'),
      );

  /// Facts that people wrote down for reviews.
  Future<List<SecurityReviewNote>> securityReviewNotes() async => _objects(
    await _send('GET', '/api/v1/security/review-notes'),
    'notes',
    SecurityReviewNote.fromJson,
  );

  Future<void> updateSecurityReviewNote(
    String id,
    Map<String, Object?> input,
  ) => _send(
    'PUT',
    '/api/v1/security/review-notes/${Uri.encodeComponent(id)}',
    body: input,
  );

  Future<void> deleteSecurityReviewNote(String id) => _send(
    'DELETE',
    '/api/v1/security/review-notes/${Uri.encodeComponent(id)}',
  );

  /// What people asked in Telegram chats, newest first.
  Future<SecurityQuestionList> securityQuestions({
    int limit = 25,
    int offset = 0,
  }) async => SecurityQuestionList.fromJson(
    await _send(
      'GET',
      '/api/v1/security/questions?limit=$limit&offset=$offset',
    ),
  );

  /// One question with what was sent for it. Every read is an audit event.
  Future<SecurityQuestion> securityQuestion(String id) async =>
      SecurityQuestion.fromJson(
        await _send(
          'GET',
          '/api/v1/security/questions/${Uri.encodeComponent(id)}',
        ),
      );

  /// Adds a fact that later reviews are given.
  Future<SecurityReviewNote> addSecurityReviewNote({
    required String scope,
    required String scopeValue,
    required String text,
    bool suggested = false,
  }) async => SecurityReviewNote.fromJson(
    await _send(
      'POST',
      '/api/v1/security/review-notes',
      body: {
        'scope': scope,
        'scope_value': scopeValue,
        'text': text,
        'suggested': suggested,
      },
    ),
  );

  /// Addresses blocked at the firewalls: the ones there now, or past ones.
  Future<SecurityBlockList> securityBlocks({
    String state = 'active',
    int limit = 50,
    int offset = 0,
  }) async => SecurityBlockList.fromJson(
    await _send(
      'GET',
      '/api/v1/security/blocks?state=$state&limit=$limit&offset=$offset',
    ),
  );

  /// Ends a block now. Blocking needs a browser: the server refuses it to a
  /// device session.
  Future<void> endSecurityBlock(String id) => _send(
    'POST',
    '/api/v1/security/blocks/${Uri.encodeComponent(id)}/unblock',
  );

  /// Whether an address may be blocked, and why not. Changes nothing.
  Future<SecurityBlockCheck> checkSecurityBlock(String address) async =>
      SecurityBlockCheck.fromJson(
        await _send(
          'POST',
          '/api/v1/security/blocks/check',
          body: {'address': address},
        ),
      );

  /// Approves a block. The step-up stands for the password that a browser
  /// sends with it.
  Future<void> createSecurityBlock({
    required String address,
    required String reason,
    required int hours,
    required List<String> firewallIds,
    String findingId = '',
    bool renew = false,
  }) => _send(
    'POST',
    '/api/v1/security/blocks',
    body: {
      'address': address,
      'reason': reason,
      'duration_hours': hours,
      'firewall_ids': firewallIds,
      if (findingId.isNotEmpty) 'finding_id': findingId,
      if (renew) 'renew': true,
    },
  );

  Future<SecurityFirewallList> securityFirewalls() async =>
      SecurityFirewallList.fromJson(
        await _send('GET', '/api/v1/security/firewalls'),
      );

  /// Adds a firewall. The answer for a list holds its address, once.
  Future<SecurityFirewall> createSecurityFirewall(
    Map<String, Object?> input,
  ) async => SecurityFirewall.fromJson(
    await _send('POST', '/api/v1/security/firewalls', body: input),
  );

  Future<SecurityFirewall> updateSecurityFirewall(
    String id,
    Map<String, Object?> input,
  ) async => SecurityFirewall.fromJson(
    await _send(
      'PUT',
      '/api/v1/security/firewalls/${Uri.encodeComponent(id)}',
      body: input,
    ),
  );

  /// Forgets a firewall. With addresses blocked there it needs [force], and the
  /// answer lists what a person has to take out.
  Future<List<String>> deleteSecurityFirewall(
    String id, {
    required bool force,
  }) async {
    final body = await _send(
      'DELETE',
      '/api/v1/security/firewalls/${Uri.encodeComponent(id)}?force=$force',
    );
    final left = body is Map ? body['left_behind'] : null;
    return [if (left is List) ...left.whereType<String>()];
  }

  /// Connects to a firewall without changing anything. Empty when it works.
  Future<String> checkSecurityFirewall(String id) async {
    final body = await _send(
      'POST',
      '/api/v1/security/firewalls/${Uri.encodeComponent(id)}/check',
    );
    if (body is Map && body['ok'] == true) return '';
    final error = body is Map ? body['error'] : null;
    return error is String && error.isNotEmpty ? error : '?';
  }

  /// A new address for a list; the old one stops working.
  Future<SecurityFirewall> createSecurityFirewallToken(String id) async =>
      SecurityFirewall.fromJson(
        await _send(
          'POST',
          '/api/v1/security/firewalls/${Uri.encodeComponent(id)}/token',
        ),
      );

  Future<void> revokeSecurityFirewallToken(String id) => _send(
    'DELETE',
    '/api/v1/security/firewalls/${Uri.encodeComponent(id)}/token',
  );

  /// The addresses and ranges that are never blocked.
  Future<void> setSecurityProtected(List<String> list) => _send(
    'PUT',
    '/api/v1/security/firewalls/protected',
    body: {'protected': list},
  );

  /// The log rules, and how far the logs have been evaluated.
  Future<SecurityRuleList> securityRules() async =>
      SecurityRuleList.fromJson(await _send('GET', '/api/v1/security/rules'));

  /// A rule as YAML, as a form, or a line of the log to start one from: exactly
  /// one of [source], [form] and [line]. [copy] makes a rule of one's own out
  /// of a built-in one.
  Future<SecurityRuleConversion> convertSecurityRule({
    String? source,
    bool copy = false,
    SecurityRuleForm? form,
    SecurityRuleRecentLine? line,
  }) async => SecurityRuleConversion.fromJson(
    await _send(
      'POST',
      '/api/v1/security/rules/form',
      body: {
        if (source != null) ...{'source': source, 'copy': copy},
        if (form != null) 'form': form.toJson(),
        if (line != null)
          'line': {'program': line.program, 'message': line.message},
      },
    ),
  );

  /// What a rule that nobody stored yet would have done. [input] has the rule as
  /// source or form, lines to try it with, and hours of stored logs.
  Future<SecurityRulePreview> previewSecurityRule(
    Map<String, Object?> input,
  ) async => SecurityRulePreview.fromJson(
    await _send('POST', '/api/v1/security/rules/preview', body: input),
  );

  Future<List<SecurityRuleTemplate>> securityRuleTemplates(String lang) async {
    final body = await _send(
      'GET',
      '/api/v1/security/rules/templates?lang=$lang',
    );
    return [
      for (final t in (body as Map)['templates'] as List)
        SecurityRuleTemplate.fromJson(t),
    ];
  }

  /// The newest lines of the system log, one of each shape.
  Future<List<SecurityRuleRecentLine>> securityRuleLines({
    String q = '',
    String program = '',
    int hours = 24,
  }) async {
    final query = <String, String>{
      if (q.isNotEmpty) 'q': q,
      if (program.isNotEmpty) 'program': program,
      'hours': '$hours',
    };
    final body = await _send(
      'GET',
      '/api/v1/security/rules/lines?${Uri(queryParameters: query).query}',
    );
    return [
      for (final l in (body as Map)['lines'] as List)
        SecurityRuleRecentLine.fromJson(l),
    ];
  }

  Future<void> createSecurityRule(String source) =>
      _send('POST', '/api/v1/security/rules', body: {'source': source});

  Future<void> updateSecurityRule(String id, String source) => _send(
    'PUT',
    '/api/v1/security/rules/${Uri.encodeComponent(id)}',
    body: {'source': source},
  );

  Future<void> deleteSecurityRule(String id) =>
      _send('DELETE', '/api/v1/security/rules/${Uri.encodeComponent(id)}');

  Future<void> enableSecurityRule(String id, {required bool enabled}) => _send(
    'PUT',
    '/api/v1/security/rules/${Uri.encodeComponent(id)}/enabled',
    body: {'enabled': enabled},
  );

  /// The latest run of every external scanner and scope.
  Future<SecurityScanPage> securityScans() async =>
      SecurityScanPage.fromJson(await _send('GET', '/api/v1/security/scans'));

  /// openlog-scanner: whether the installation offers it, its settings and the
  /// scanners that asked for work.
  Future<SecurityScanner> securityScanner() async =>
      SecurityScanner.fromJson(await _send('GET', '/api/v1/security/scanner'));

  Future<SecurityScanTargetPage> securityScanTargets() async =>
      SecurityScanTargetPage.fromJson(
        await _send('GET', '/api/v1/security/scanner/targets'),
      );

  /// Whether and when scans run, and the consent to them.
  Future<void> updateSecurityScanner(Map<String, Object?> settings) =>
      _send('PUT', '/api/v1/security/scanner/settings', body: settings);

  /// What can become a target.
  Future<SecurityScanCandidates> securityScanCandidates() async =>
      SecurityScanCandidates.fromJson(
        await _send('GET', '/api/v1/security/scanner/candidates'),
      );

  Future<void> createSecurityScanTarget(Map<String, Object?> target) =>
      _send('POST', '/api/v1/security/scanner/targets', body: target);

  Future<void> updateSecurityScanTarget(
    String id,
    Map<String, Object?> target,
  ) => _send(
    'PUT',
    '/api/v1/security/scanner/targets/${Uri.encodeComponent(id)}',
    body: target,
  );

  Future<void> deleteSecurityScanTarget(String id) => _send(
    'DELETE',
    '/api/v1/security/scanner/targets/${Uri.encodeComponent(id)}',
  );

  /// Looks for the proof that a domain is the organization's.
  Future<void> verifySecurityScanTarget(String id) => _send(
    'POST',
    '/api/v1/security/scanner/targets/${Uri.encodeComponent(id)}/verify',
  );

  /// Scans it at the next moment inside the time window.
  Future<void> runSecurityScanTarget(String id) => _send(
    'POST',
    '/api/v1/security/scanner/targets/${Uri.encodeComponent(id)}/run',
  );

  /// The last runs, newest first.
  Future<SecurityScanJobList> securityScanJobs({
    int limit = 20,
    int offset = 0,
  }) async => SecurityScanJobList.fromJson(
    await _send(
      'GET',
      '/api/v1/security/scanner/jobs?limit=$limit&offset=$offset',
    ),
  );

  /// Log lines a run caused, which are therefore not findings.
  Future<SecurityScanSuppressedPage> securityScanSuppressed(String id) async =>
      SecurityScanSuppressedPage.fromJson(
        await _send(
          'GET',
          '/api/v1/security/scanner/jobs/${Uri.encodeComponent(id)}/suppressed',
        ),
      );

  Future<void> cancelSecurityScanJob(String id) => _send(
    'POST',
    '/api/v1/security/scanner/jobs/${Uri.encodeComponent(id)}/cancel',
  );

  /// A one-time code for a new scanner. It is in this answer and never again.
  Future<SecurityScannerCode> createSecurityScannerCode() async =>
      SecurityScannerCode.fromJson(
        await _send(
          'POST',
          '/api/v1/security/scanner/codes',
          body: const <String, Object?>{},
        ),
      );

  Future<void> deleteSecurityScannerCode(String id) => _send(
    'DELETE',
    '/api/v1/security/scanner/codes/${Uri.encodeComponent(id)}',
  );

  /// Removes a scanner and revokes its key.
  Future<void> removeSecurityScanner(String id) => _send(
    'DELETE',
    '/api/v1/security/scanner/scanners/${Uri.encodeComponent(id)}',
  );

  Future<void> updateSecurityScannerOptions(Map<String, Object?> input) =>
      _send('PUT', '/api/v1/security/scanner/options', body: input);

  /// Whose the addresses in findings are: what is looked up, and the lists.
  Future<SecurityAddressSettings> securityAddressSettings() async =>
      SecurityAddressSettings.fromJson(
        await _send('GET', '/api/v1/security/addresses'),
      );

  /// A null [key] leaves the stored one, an empty one removes it.
  Future<SecurityAddressSettings> updateSecurityAddressSettings({
    required bool lookups,
    String? key,
  }) async => SecurityAddressSettings.fromJson(
    await _send(
      'PUT',
      '/api/v1/security/addresses',
      body: {'lookups': lookups, 'abuseipdb_key': ?key},
    ),
  );

  /// Who may press the buttons in Telegram, and whether the bots are read.
  Future<SecurityTelegram> securityTelegram() async =>
      SecurityTelegram.fromJson(
        await _send('GET', '/api/v1/security/telegram'),
      );

  /// What to send to the bot, which links the account it comes from.
  Future<SecurityTelegramCode> createSecurityTelegramCode(
    String channelId,
  ) async => SecurityTelegramCode.fromJson(
    await _send(
      'POST',
      '/api/v1/security/telegram/code',
      body: {'channel_id': channelId},
    ),
  );

  Future<void> deleteSecurityTelegramLink(String userId) => _send(
    'DELETE',
    '/api/v1/security/telegram/links/${Uri.encodeComponent(userId)}',
  );

  /// Whether this person operates the installation. An older server says no to
  /// a phone; then only the scanner may be allowed from here, if it says so.
  Future<OperatorMe> operatorMe() async =>
      OperatorMe.fromJson(await _send('GET', '/api/v1/operator/me'));

  Future<OperatorOrgList> operatorOrgs({
    String q = '',
    String plan = '',
    String state = '',
    String sort = 'name',
    String dir = 'asc',
    int limit = 50,
    int offset = 0,
  }) async => OperatorOrgList.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/operator/orgs',
        q,
        extra: {
          'sort': sort,
          'dir': dir,
          'limit': '$limit',
          if (plan.isNotEmpty) 'plan': plan,
          if (state.isNotEmpty) 'state': state,
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  Future<OperatorOrgDetail> operatorOrg(String orgId) async =>
      OperatorOrgDetail.fromJson(
        await _send(
          'GET',
          '/api/v1/operator/orgs/${Uri.encodeComponent(orgId)}',
        ),
      );

  /// The [reason] of every one of these goes into the audit log of the
  /// organization.
  Future<void> suspendOrg(String orgId, String reason) => _send(
    'POST',
    '/api/v1/operator/orgs/${Uri.encodeComponent(orgId)}/suspend',
    body: {'reason': reason},
  );

  Future<void> unsuspendOrg(String orgId, String reason) => _send(
    'POST',
    '/api/v1/operator/orgs/${Uri.encodeComponent(orgId)}/unsuspend',
    body: {'reason': reason},
  );

  /// Starts a trial of [planId], or with null extends the one that runs. Without
  /// [days] it lasts as long as the plan says.
  Future<void> setOrgTrial(
    String orgId, {
    required String reason,
    String? planId,
    int? days,
  }) => _send(
    'POST',
    '/api/v1/operator/orgs/${Uri.encodeComponent(orgId)}/trial',
    body: {'reason': reason, 'plan_id': ?planId, 'days': ?days},
  );

  Future<void> resetOrgQuotaNotifications(String orgId, String reason) => _send(
    'POST',
    '/api/v1/operator/orgs/${Uri.encodeComponent(orgId)}/reset-quota-notifications',
    body: {'reason': reason},
  );

  /// Signs every member out, on every device.
  Future<void> forceOrgLogout(String orgId, String reason) => _send(
    'POST',
    '/api/v1/operator/orgs/${Uri.encodeComponent(orgId)}/force-logout',
    body: {'reason': reason},
  );

  Future<void> resendOrgVerification(String orgId, String reason) => _send(
    'POST',
    '/api/v1/operator/orgs/${Uri.encodeComponent(orgId)}/resend-verification',
    body: {'reason': reason},
  );

  /// What looks like abuse: `open`, `dismissed`, `actioned` or `all`.
  Future<List<AbuseFlag>> operatorFlags({String status = 'open'}) async =>
      AbuseFlagPage.fromJson(
        await _send('GET', '/api/v1/operator/flags?status=$status'),
      ).flags;

  Future<void> resolveOperatorFlag(
    int id, {
    required String status,
    required String note,
  }) => _send(
    'POST',
    '/api/v1/operator/flags/$id/resolve',
    body: {'status': status, 'note': note},
  );

  /// Opens a read-only view of an organization that lets support in.
  Future<SupportSession> startSupportSession(
    String orgId,
    String reason,
  ) async => SupportSession.fromJson(
    await _send(
      'POST',
      '/api/v1/operator/orgs/${Uri.encodeComponent(orgId)}/support-sessions',
      body: {'reason': reason},
    ),
  );

  Future<void> endSupportSession(String id) => _send(
    'DELETE',
    '/api/v1/operator/support-sessions/${Uri.encodeComponent(id)}',
  );

  /// Tells the organization which page was looked at, by the web's path.
  Future<void> recordSupportView(String id, String path) => _send(
    'POST',
    '/api/v1/operator/support-sessions/${Uri.encodeComponent(id)}/views',
    body: {'path': path},
  );

  /// Lets an organization use the scanner, or ends it. [reason] goes into the
  /// audit log of that organization.
  Future<void> setOrgScannerAllowed(
    String orgId, {
    required bool allowed,
    required String reason,
  }) => _send(
    'POST',
    '/api/v1/operator/orgs/${Uri.encodeComponent(orgId)}/${allowed ? 'allow-scanner' : 'deny-scanner'}',
    body: {'reason': reason},
  );

  /// Lets an organization use the reviewer of the installation, or no longer.
  Future<void> setOrgReviewerAllowed(
    String orgId, {
    required bool allowed,
    required String reason,
  }) => _send(
    'POST',
    '/api/v1/operator/orgs/${Uri.encodeComponent(orgId)}/${allowed ? 'allow-reviewer' : 'deny-reviewer'}',
    body: {'reason': reason},
  );

  /// Which ports of the own public addresses the internet reaches, and the
  /// settings of that.
  Future<SecurityExposure> securityExposure() async =>
      SecurityExposure.fromJson(
        await _send('GET', '/api/v1/security/exposure'),
      );

  Future<SecurityExposure> updateSecurityExposure({
    required bool enabled,
    required List<String> addresses,
    required List<int> allowedPorts,
  }) async => SecurityExposure.fromJson(
    await _send(
      'PUT',
      '/api/v1/security/exposure',
      body: {
        'enabled': enabled,
        'addresses': addresses,
        'allowed_ports': allowedPorts,
      },
    ),
  );

  /// Which controls of CIS and ISO 27001 something watches.
  Future<SecurityCompliance> securityCompliance() async =>
      SecurityCompliance.fromJson(
        await _send('GET', '/api/v1/security/compliance'),
      );

  /// One page of the hosts that run the security sensor, by name.
  Future<SecuritySensorPage> securitySensors({
    String q = '',
    int limit = 50,
    int offset = 0,
  }) async {
    final query = <String, String>{
      if (q.isNotEmpty) 'q': q,
      'limit': '$limit',
      'offset': '$offset',
    };
    return SecuritySensorPage.fromJson(
      await _send(
        'GET',
        '/api/v1/security/sensors?${Uri(queryParameters: query).query}',
      ),
    );
  }

  /// The sensor of one host and its files. A 404 is a host without one.
  Future<SecuritySensorDetail> securitySensor(String hostId) async =>
      SecuritySensorDetail.fromJson(
        await _send(
          'GET',
          '/api/v1/security/sensors/${Uri.encodeComponent(hostId)}',
        ),
      );

  /// Forgets a sensor that was uninstalled on purpose; its findings stay.
  Future<void> forgetSecuritySensor(String hostId) => _send(
    'DELETE',
    '/api/v1/security/sensors/${Uri.encodeComponent(hostId)}',
  );

  /// Takes the host's next complete report as its new state.
  Future<void> resetSecuritySensorBaseline(String hostId) => _send(
    'POST',
    '/api/v1/security/sensors/${Uri.encodeComponent(hostId)}/baseline',
  );

  /// Programs a host started and connections it opened in the chosen window,
  /// newest first. An empty [kind] is both.
  Future<SecurityEventPage> securityEvents(
    String hostId, {
    String kind = '',
    String q = '',
    int limit = 50,
  }) async {
    final query = <String, String>{
      'host_id': hostId,
      if (kind.isNotEmpty) 'kind': kind,
      if (q.isNotEmpty) 'q': q,
      'limit': '$limit',
      // Named here: the contract spells this window out for the endpoint, which
      // [pathTakesRange] does not see.
      ...?windowQuery(),
    };
    return SecurityEventPage.fromJson(
      await _send(
        'GET',
        '/api/v1/security/events?${Uri(queryParameters: query).query}',
      ),
    );
  }

  /// Who is expected to connect to hosts from the internet, and what
  /// connected in the last day.
  Future<SecurityInbound> securityInbound() async =>
      SecurityInbound.fromJson(await _send('GET', '/api/v1/security/inbound'));

  Future<SecurityInboundSettings> setSecurityInbound({
    required bool alerts,
    required List<String> expected,
  }) async => SecurityInboundSettings.fromJson(
    await _send(
      'PUT',
      '/api/v1/security/inbound',
      body: {'alerts_enabled': alerts, 'expected': expected},
    ),
  );

  /// The outbound allowlist and what is proposed for it.
  Future<SecurityOutbound> securityOutbound() async =>
      SecurityOutbound.fromJson(
        await _send('GET', '/api/v1/security/outbound'),
      );

  /// Allows or rejects connections, up to 500 at once. Answers with the
  /// allowlist as it is then.
  Future<SecurityOutbound> decideSecurityOutbound(
    List<Map<String, Object?>> rules,
  ) async => SecurityOutbound.fromJson(
    await _send(
      'POST',
      '/api/v1/security/outbound/rules',
      body: {'rules': rules},
    ),
  );

  /// Removes a decision; what it covered is proposed again.
  Future<void> deleteSecurityOutboundRule(String id) => _send(
    'DELETE',
    '/api/v1/security/outbound/rules/${Uri.encodeComponent(id)}',
  );

  /// Whether a connection outside the allowlist is a finding, and whether what
  /// a host did in its first days is on it. An older server does not know the
  /// second, and takes no field it does not know.
  Future<void> setSecurityOutboundAlerts(bool enabled, {bool? learnedCounts}) =>
      _send(
        'PUT',
        '/api/v1/security/outbound/alerts',
        body: {'enabled': enabled, 'learned_counts': ?learnedCounts},
      );

  /// Which rules learn and until when; for one host with [hostId].
  Future<SecurityLearning> securityLearning({
    String hostId = '',
  }) async => SecurityLearning.fromJson(
    await _send(
      'GET',
      '/api/v1/security/learning'
          '${hostId.isEmpty ? '' : '?host_id=${Uri.encodeQueryComponent(hostId)}'}',
    ),
  );

  /// Ends the learning now; empty is every rule, or every host.
  Future<void> endSecurityLearning({String ruleId = '', String hostId = ''}) =>
      _send(
        'POST',
        '/api/v1/security/learning/end',
        body: {'rule_id': ruleId, 'host_id': hostId},
      );

  /// In strict mode a rule reports everything that is not expected.
  Future<void> setSecurityRuleMode(
    String ruleId, {
    required bool strict,
    String severity = '',
  }) => _send(
    'PUT',
    '/api/v1/security/rules/${Uri.encodeComponent(ruleId)}/mode',
    body: {'strict': strict, 'severity': severity},
  );

  /// What a rule has learned, last seen first.
  Future<SecurityLearnedPage> securityLearned(
    String ruleId, {
    String hostId = '',
    String q = '',
    int limit = 50,
    int offset = 0,
  }) async {
    final query = <String, String>{
      'rule_id': ruleId,
      if (hostId.isNotEmpty) 'host_id': hostId,
      if (q.isNotEmpty) 'q': q,
      'limit': '$limit',
      'offset': '$offset',
    };
    return SecurityLearnedPage.fromJson(
      await _send(
        'GET',
        '/api/v1/security/learned?${Uri(queryParameters: query).query}',
      ),
    );
  }

  /// Removes learned entries; the next time one is seen it is reported.
  Future<void> removeSecurityLearned(List<String> ids) =>
      _send('POST', '/api/v1/security/learned/remove', body: {'ids': ids});

  /// What the organization expects: what counts, or what has ended.
  Future<SecurityExpectedPage> securityExpected({
    String state = 'active',
    int limit = 50,
    int offset = 0,
  }) async => SecurityExpectedPage.fromJson(
    await _send(
      'GET',
      '/api/v1/security/expected?state=$state&limit=$limit&offset=$offset',
    ),
  );

  /// Adds an expected login or use of sudo. Open findings it covers are closed.
  Future<void> addSecurityExpected(Map<String, Object?> entry) =>
      _send('POST', '/api/v1/security/expected', body: entry);

  /// Adds expected logins from lines of user, network and host. With [dryRun]
  /// the server only says what the lines mean; with an error in any of them it
  /// stores nothing.
  Future<SecurityExpectedImport> importSecurityExpected({
    required String text,
    required String reason,
    required bool dryRun,
    DateTime? expiresAt,
  }) async => SecurityExpectedImport.fromJson(
    await _send(
      'POST',
      '/api/v1/security/expected/import',
      body: {
        'text': text,
        'reason': reason,
        'dry_run': dryRun,
        'expires_at': ?expiresAt?.toUtc().toIso8601String(),
      },
    ),
  );

  /// How soon findings are to be fixed, and where and when they are sent.
  Future<SecuritySettings> securitySettings() async =>
      SecuritySettings.fromJson(
        await _send('GET', '/api/v1/security/settings'),
      );

  Future<void> updateSecuritySettings(Map<String, Object?> settings) =>
      _send('PUT', '/api/v1/security/settings', body: settings);

  /// What is watched, what waits for a setting and what is off.
  Future<SecurityCoverage> securityCoverage() async =>
      SecurityCoverage.fromJson(
        await _send('GET', '/api/v1/security/coverage'),
      );

  /// The start page in one answer: [range] is 1h, 24h or 7d.
  Future<Overview> overview(String range) async =>
      readOverview(await _send('GET', '/api/v1/overview?range=$range'));

  /// How the signed-in person arranged it in this organization.
  Future<OverviewLayout> overviewLayout() async =>
      OverviewLayout.fromJson(await _send('GET', '/api/v1/users/me/overview'));

  Future<OverviewLayout> putOverviewLayout(OverviewLayout layout) async =>
      OverviewLayout.fromJson(
        await _send(
          'PUT',
          '/api/v1/users/me/overview',
          body: {'order': layout.order, 'hidden': layout.hidden},
        ),
      );

  /// The report about the last [days] days: 30, 90 or 365.
  Future<SecurityReport> securityReport(int days) async =>
      SecurityReport.fromJson(
        await _send('GET', '/api/v1/security/report?days=$days'),
      );

  /// Changes that weakened the protection, newest first.
  Future<SecurityProtectionPage> securityProtectionChanges({
    int limit = 20,
    int offset = 0,
  }) async => SecurityProtectionPage.fromJson(
    await _send(
      'GET',
      '/api/v1/security/protection/changes?limit=$limit&offset=$offset',
    ),
  );

  Future<void> undoSecurityProtectionChange(String id) => _send(
    'POST',
    '/api/v1/security/protection/changes/${Uri.encodeComponent(id)}/undo',
  );

  /// Exceptions by pattern: those that run, or those that have ended.
  Future<SecurityPatternPage> securityPatterns({
    String state = 'active',
    int limit = 50,
    int offset = 0,
  }) async => SecurityPatternPage.fromJson(
    await _send(
      'GET',
      '/api/v1/security/exception-patterns'
          '?state=$state&limit=$limit&offset=$offset',
    ),
  );

  /// How many open findings a pattern would accept; nothing is stored.
  Future<SecurityPatternPreview> previewSecurityPattern(
    Map<String, Object?> pattern,
  ) async => SecurityPatternPreview.fromJson(
    await _send(
      'POST',
      '/api/v1/security/exception-patterns/preview',
      body: pattern,
    ),
  );

  Future<void> createSecurityPattern(Map<String, Object?> pattern) =>
      _send('POST', '/api/v1/security/exception-patterns', body: pattern);

  /// Ends a pattern; what it covered is open again.
  Future<void> endSecurityPattern(String id) => _send(
    'DELETE',
    '/api/v1/security/exception-patterns/${Uri.encodeComponent(id)}',
  );

  /// "This is expected" for a port or a connection.
  Future<void> allowSecurityFinding(
    String id, {
    required bool everyHost,
    String note = '',
  }) => _send(
    'POST',
    '/api/v1/security/findings/${Uri.encodeComponent(id)}/allow',
    body: {'every_host': everyHost, 'note': note},
  );

  /// Listening ports that raise nothing. An empty [state] is every state.
  Future<SecurityPortPage> securityPorts({
    String state = '',
    String hostId = '',
    String q = '',
    int limit = 50,
    int offset = 0,
  }) async {
    final query = <String, String>{
      if (state.isNotEmpty) 'state': state,
      if (hostId.isNotEmpty) 'host_id': hostId,
      if (q.isNotEmpty) 'q': q,
      'limit': '$limit',
      'offset': '$offset',
    };
    return SecurityPortPage.fromJson(
      await _send(
        'GET',
        '/api/v1/security/ports?${Uri(queryParameters: query).query}',
      ),
    );
  }

  Future<void> expectSecurityPort(Map<String, Object?> port) =>
      _send('POST', '/api/v1/security/ports', body: port);

  Future<void> removeSecurityPort(String id) =>
      _send('DELETE', '/api/v1/security/ports/${Uri.encodeComponent(id)}');

  /// The kept lines about logins, sudo and accounts, newest first. A further
  /// page is asked with the `to` of the first answer.
  Future<SecurityLog> securityLog({
    required DateTime from,
    String hostId = '',
    String q = '',
    String? to,
    int limit = 100,
    int offset = 0,
  }) async {
    final query = <String, String>{
      if (hostId.isNotEmpty) 'host_id': hostId,
      if (q.isNotEmpty) 'q': q,
      'from': from.toUtc().toIso8601String(),
      'to': ?to,
      'limit': '$limit',
      'offset': '$offset',
    };
    return SecurityLog.fromJson(
      await _send(
        'GET',
        '/api/v1/security/log?${Uri(queryParameters: query).query}',
      ),
    );
  }

  /// Takes over what another tool knew. With [dryRun] nothing is stored.
  Future<SecurityImportReport> importSecurity(
    Map<String, Object?> file, {
    required bool dryRun,
  }) async => SecurityImportReport.fromJson(
    await _send(
      'POST',
      '/api/v1/security/import',
      body: {'file': file, 'dry_run': dryRun},
    ),
  );

  /// Ends an entry; what it covered is reported the next time.
  Future<void> endSecurityExpected(String id) =>
      _send('DELETE', '/api/v1/security/expected/${Uri.encodeComponent(id)}');

  /// Custom checks with their last result.
  Future<SecurityCheckPage> securityChecks() async =>
      SecurityCheckPage.fromJson(await _send('GET', '/api/v1/security/checks'));

  Future<SecurityCheckDetail> securityCheck(String id) async =>
      SecurityCheckDetail.fromJson(
        await _send(
          'GET',
          '/api/v1/security/checks/${Uri.encodeComponent(id)}',
        ),
      );

  /// Switches a check off. Switching it on again takes the step-up: it sends
  /// the query to the host.
  Future<void> setSecurityCheckEnabled(String id, bool enabled) => _send(
    'PUT',
    '/api/v1/security/checks/${Uri.encodeComponent(id)}/enabled',
    body: {'enabled': enabled},
  );

  /// The databases that hosts offer for checks.
  Future<List<SecurityCheckHost>> securityCheckHosts() async => _objects(
    await _send('GET', '/api/v1/security/checks/hosts'),
    'hosts',
    SecurityCheckHost.fromJson,
  );

  Future<List<SecurityCheckTemplate>> securityCheckTemplates() async =>
      _objects(
        await _send('GET', '/api/v1/security/checks/templates'),
        'templates',
        SecurityCheckTemplate.fromJson,
      );

  Future<void> createSecurityCheck(
    String id,
    Map<String, Object?> definition,
  ) => _send(
    'POST',
    '/api/v1/security/checks',
    body: {'id': id, 'definition': definition},
  );

  /// [version] is the one that was edited: the server refuses to write over a
  /// newer one.
  Future<void> updateSecurityCheck(
    String id,
    int version,
    Map<String, Object?> definition,
  ) => _send(
    'PUT',
    '/api/v1/security/checks/${Uri.encodeComponent(id)}',
    body: {'version': version, 'definition': definition},
  );

  Future<void> deleteSecurityCheck(String id) =>
      _send('DELETE', '/api/v1/security/checks/${Uri.encodeComponent(id)}');

  /// Makes an old version the newest one.
  Future<void> restoreSecurityCheck(String id, int version) => _send(
    'POST',
    '/api/v1/security/checks/${Uri.encodeComponent(id)}/restore',
    body: {'version': version},
  );

  /// Asks a host to run a query once. The result is read with
  /// [securityCheckTest].
  Future<SecurityCheckTest> startSecurityCheckTest(
    String hostId,
    Map<String, Object?> query,
  ) async => SecurityCheckTest.fromJson(
    await _send(
      'POST',
      '/api/v1/security/checks/tests',
      body: {'host_id': hostId, 'query': query},
    ),
  );

  Future<SecurityCheckTest> securityCheckTest(String id) async =>
      SecurityCheckTest.fromJson(
        await _send(
          'GET',
          '/api/v1/security/checks/tests/${Uri.encodeComponent(id)}',
        ),
      );

  /// One page of the machines without an agent. An empty [state] is all of
  /// them, `closed` those that got one.
  Future<MachineList> machines({
    String state = '',
    String q = '',
    String sort = 'last_seen',
    String dir = 'desc',
    int limit = 50,
    int offset = 0,
  }) async {
    final query = <String, String>{
      if (state.isNotEmpty) 'state': state,
      if (q.isNotEmpty) 'q': q,
      'sort': sort,
      'dir': dir,
      'limit': '$limit',
      'offset': '$offset',
    };
    return MachineList.fromJson(
      await _send(
        'GET',
        '/api/v1/machines?${Uri(queryParameters: query).query}',
      ),
    );
  }

  /// What happens with machines. `cannot_install` needs a [reason], `ignored`
  /// a date; `new` takes a decision back.
  Future<void> decideMachines(
    List<String> ids,
    String state, {
    String reason = '',
    DateTime? until,
  }) => _send(
    'PUT',
    '/api/v1/machines/state',
    body: {
      'ids': ids,
      'state': state,
      if (reason.isNotEmpty) 'reason': reason,
      if (until != null) 'until': until.toUtc().toIso8601String(),
    },
  );

  /// Whether a new machine is a finding.
  Future<void> setDiscoveryAlerts(bool on) =>
      _send('PUT', '/api/v1/machines/settings', body: {'alert_new': on});

  /// Linux hosts that never had the security sensor.
  Future<HostsWithoutSensor> hostsWithoutSensor() async =>
      HostsWithoutSensor.fromJson(
        await _send('GET', '/api/v1/machines/without-sensor'),
      );

  /// The mailbox with the DMARC reports, and what they say about each domain.
  Future<SecurityDmarc> securityDmarc() async =>
      SecurityDmarc.fromJson(await _send('GET', '/api/v1/security/dmarc'));

  /// Replaces the settings. A null [mailbox] removes the mailbox; a password
  /// that is left out keeps the stored one.
  Future<SecurityDmarc> updateSecurityDmarc({
    required int minMessages,
    required Map<String, Object?>? mailbox,
  }) async => SecurityDmarc.fromJson(
    await _send(
      'PUT',
      '/api/v1/security/dmarc/settings',
      body: {'min_messages': minMessages, 'mailbox': mailbox},
    ),
  );

  /// Reads the mailbox within a minute, from its first e-mail when asked to.
  Future<void> readSecurityDmarc({required bool fromStart}) => _send(
    'POST',
    '/api/v1/security/dmarc/read',
    body: {'from_start': fromStart},
  );

  /// Sends a report as it is: the server tells XML, gzip, zip and a saved
  /// e-mail apart.
  Future<SecurityDmarcResult> uploadSecurityDmarcReport(List<int> file) async =>
      SecurityDmarcResult.fromJson(
        await _send('POST', '/api/v1/security/dmarc/reports', bytes: file),
      );

  Future<SecurityDmarcDomainDetail> securityDmarcDomain(String domain) async =>
      SecurityDmarcDomainDetail.fromJson(
        await _send(
          'GET',
          '/api/v1/security/dmarc/domains/${Uri.encodeComponent(domain)}',
        ),
      );

  /// Lets a forwarder or a mailing list fail for a domain.
  Future<SecurityDmarcDomainDetail> allowSecurityDmarcSource(
    String domain,
    String network,
    String note,
  ) async => SecurityDmarcDomainDetail.fromJson(
    await _send(
      'POST',
      '/api/v1/security/dmarc/domains/${Uri.encodeComponent(domain)}/allowed',
      body: {'network': network, 'note': note},
    ),
  );

  Future<void> deleteSecurityDmarcSource(String id) => _send(
    'DELETE',
    '/api/v1/security/dmarc/allowed/${Uri.encodeComponent(id)}',
  );

  /// What has to come from the CI, and how the comparison stands.
  Future<SecurityOrigin> securityOrigin() async =>
      SecurityOrigin.fromJson(await _send('GET', '/api/v1/security/origin'));

  Future<SecurityOrigin> updateSecurityOrigin({
    required String state,
    required List<String> paths,
    required List<String> imagePrefixes,
  }) async => SecurityOrigin.fromJson(
    await _send(
      'PUT',
      '/api/v1/security/origin/settings',
      body: {'state': state, 'paths': paths, 'image_prefixes': imagePrefixes},
    ),
  );

  /// Says that what runs now is right; only in the preview. Answers with how
  /// many programs that were.
  Future<int> acceptSecurityOrigin(String reason) async {
    final body = await _send(
      'POST',
      '/api/v1/security/origin/accept',
      body: {'reason': reason},
    );
    return body is Map && body['accepted'] is int ? body['accepted'] as int : 0;
  }

  /// What runs, with the build each is from; what is wrong first.
  Future<SecurityOriginProgramPage> securityOriginPrograms({
    String hostId = '',
    String verdict = '',
    String q = '',
    int limit = 50,
    int offset = 0,
  }) async => SecurityOriginProgramPage.fromJson(
    await _send(
      'GET',
      _listPath(
        '/api/v1/security/origin/programs',
        q,
        extra: {
          if (hostId.isNotEmpty) 'host_id': hostId,
          if (verdict.isNotEmpty) 'verdict': verdict,
          'limit': '$limit',
          if (offset > 0) 'offset': '$offset',
        },
      ),
    ),
  );

  /// The last builds the CI sent.
  Future<SecurityBuildPage> securityBuilds() async =>
      SecurityBuildPage.fromJson(
        await _send('GET', '/api/v1/security/builds?limit=10'),
      );

  /// Who is in the organization.
  Future<MemberPage> members() async =>
      MemberPage.fromJson(await _send('GET', '/api/v1/members'));

  /// Changes somebody's role. The server refuses to leave an organization
  /// without an owner, which is the 409 this can answer with.
  ///
  /// Answers with the names of the API keys revoked because the new role may
  /// not hold them. An older server answers 204 and revokes nothing.
  Future<List<String>> setMemberRole(String userId, String role) async {
    final body = await _send(
      'PATCH',
      '/api/v1/members/${Uri.encodeComponent(userId)}',
      body: {'role': role},
    );
    final keys = body is Map ? body['revoked_api_keys'] : null;
    return [
      if (keys is List)
        for (final k in keys)
          if (k is Map<String, Object?>)
            if (APIKey.fromJson(k) case final key)
              '${key.name} (${key.prefix}…)',
    ];
  }

  /// Removes a member. Any member may remove themselves, which is leaving.
  Future<void> removeMember(String userId) =>
      _send('DELETE', '/api/v1/members/${Uri.encodeComponent(userId)}');

  /// Removes the second factor of a member who lost it.
  Future<void> resetMemberTwoFactor(String userId) => _send(
    'DELETE',
    '/api/v1/members/${Uri.encodeComponent(userId)}/two-factor',
  );

  /// The invitations nobody has accepted yet.
  Future<InvitationPage> invitations({bool includeExpired = false}) async =>
      InvitationPage.fromJson(
        await _send(
          'GET',
          _listPath(
            '/api/v1/invitations',
            '',
            extra: {if (includeExpired) 'include_expired': 'true'},
          ),
        ),
      );

  /// Invites somebody. The token comes back once and never again, so what
  /// the screen does with it is the only chance to pass it on.
  Future<InvitationCreated> createInvitation({
    required String email,
    required String role,
  }) async => InvitationCreated.fromJson(
    await _send(
      'POST',
      '/api/v1/invitations',
      body: {'email': email, 'role': role},
    ),
  );

  /// A new token and a new expiry; the previous link stops working.
  Future<InvitationCreated> resendInvitation(String id) async =>
      InvitationCreated.fromJson(
        await _send(
          'POST',
          '/api/v1/invitations/${Uri.encodeComponent(id)}/resend',
        ),
      );

  Future<void> revokeInvitation(String id) =>
      _send('DELETE', '/api/v1/invitations/${Uri.encodeComponent(id)}');

  /// Changes the password. The server revokes the person's other sessions,
  /// which is why this screen says so before asking.
  ///
  /// The current one is not sent along: the server asks for it, and for a
  /// code, as the proof for this request (D-198).
  Future<void> changePassword(String newPassword) => _send(
    'POST',
    '/api/v1/auth/password',
    body: {'new_password': newPassword},
  );

  /// Begins the setup of a second factor: its key, and the address that an
  /// authenticator app takes it from. Both are in this answer only.
  Future<TwoFactorSetup> startTwoFactor() async => TwoFactorSetup.fromJson(
    await _send('POST', '/api/v1/auth/two-factor', body: const {}),
  );

  /// Turns it on with the first code of the app. Answers the recovery codes,
  /// once.
  Future<List<String>> confirmTwoFactor(String code) async =>
      RecoveryCodes.fromJson(
        await _send(
          'POST',
          '/api/v1/auth/two-factor/confirm',
          body: {'code': code},
        ),
      ).recoveryCodes;

  Future<void> disableTwoFactor() =>
      _send('POST', '/api/v1/auth/two-factor/disable', body: const {});

  /// New recovery codes; the old ones stop working.
  Future<List<String>> renewRecoveryCodes() async => RecoveryCodes.fromJson(
    await _send(
      'POST',
      '/api/v1/auth/two-factor/recovery-codes',
      body: const {},
    ),
  ).recoveryCodes;

  /// Sets the language the server writes in: alert e-mails, generated rule
  /// names. Not the app's own language, which follows the phone.
  Future<Me> setMyLanguage(String language) async => Me.fromJson(
    await _send('PATCH', '/api/v1/auth/me', body: {'language': language}),
  );

  /// Ends this device's session on the server and forgets the token here.
  ///
  /// The token is dropped even when the request fails: the person asked to be
  /// signed out, and leaving it in storage because the network was down would
  /// be the opposite of what they asked for. The session then expires on its
  /// own, and can be signed out from the web in the meantime.
  Future<void> signOut() async {
    try {
      await _send('POST', '/api/v1/auth/logout');
    } finally {
      token = null;
      orgId = null;
    }
  }

  Future<Object?> _send(
    String method,
    String path, {
    Map<String, Object?>? body,
    List<int>? bytes,
    Duration? within,
  }) => _proving(
    '$method ${path.split('?').first}',
    (confirmation) => _sendOnce(
      method,
      path,
      body: body,
      bytes: bytes,
      within: within,
      confirmation: confirmation,
    ),
  );

  /// Runs [send], and once more after the person has proved themselves when the
  /// server asks for that. [request] is what they prove it for.
  Future<T> _proving<T>(
    String request,
    Future<T> Function(String? confirmation) send,
  ) async {
    String? confirmation;
    String? asked;
    while (true) {
      try {
        return await send(confirmation);
      } on ApiException catch (e) {
        if (onStepUp == null || !(e.needsStepUp || e.needsConfirmation)) {
          rethrow;
        }
        // Once, unless the answer went to another request that waited for the
        // same question, and this one needs its own.
        if (confirmation != null || asked == e.code) rethrow;
        asked = e.code;
        final (given, mine) = await _steppingUpFor(
          request,
          once: e.needsConfirmation,
        );
        if (!given) {
          throw ApiException(
            403,
            code: 'step_up_cancelled',
            message: e.message,
          );
        }
        confirmation = mine;
      }
    }
  }

  /// Asks the person to prove themselves, and answers whether they did and what
  /// [request] carries to show it. Several requests can run into it at once:
  /// they share one question, unless one needs a proof of its own ([once]).
  Future<(bool, String?)> _steppingUpFor(
    String request, {
    required bool once,
  }) async {
    while (_steppingUp != null) {
      final given = await _steppingUp!;
      if (!once || !given) return (given, null);
    }
    final ask = onStepUp;
    if (ask == null) return (false, null);
    _confirming = request;
    confirmingOnce = once;
    _confirmation = null;
    final given = await (_steppingUp = ask().whenComplete(() {
      _steppingUp = null;
      _confirming = null;
      confirmingOnce = false;
    }));
    final mine = _confirmation;
    _confirmation = null;
    return (given, mine);
  }

  /// Writes the answer to [out] as it arrives: an archive can be larger than
  /// what the phone has in memory.
  Future<void> _download(String path, Sink<List<int>> out) => _proving(
    'GET ${path.split('?').first}',
    (confirmation) async {
      final request = http.Request('GET', _uri(path))
        ..headers.addAll(_headers(path))
        ..headers['accept'] = '*/*';
      if (confirmation != null) {
        request.headers['x-openlog-confirmation'] = confirmation;
      }
      final http.StreamedResponse answer;
      try {
        // The server may have to fetch it first.
        answer = await _http.send(request).timeout(const Duration(minutes: 1));
        if (answer.statusCode == 200) {
          await _copy(answer.stream, out);
          return;
        }
      } on TimeoutException catch (e) {
        throw ApiUnreachable(baseUrl, e);
      } on http.ClientException catch (e) {
        throw ApiUnreachable(baseUrl, e);
      } on SocketException catch (e) {
        throw ApiUnreachable(baseUrl, e);
      } on HandshakeException catch (e) {
        throw ApiUnreachable(baseUrl, e);
      }
      throw _error(await http.Response.fromStream(answer));
    },
  );

  /// Passes [from] on to [out], and gives up after a minute without a byte.
  Future<void> _copy(Stream<List<int>> from, Sink<List<int>> out) {
    final done = Completer<void>();
    late final StreamSubscription<List<int>> bytes;
    Timer? quiet;
    void end([Object? error, StackTrace? trace]) {
      if (done.isCompleted) return;
      quiet?.cancel();
      unawaited(bytes.cancel());
      error == null ? done.complete() : done.completeError(error, trace);
    }

    void wait() {
      quiet?.cancel();
      quiet = Timer(
        const Duration(minutes: 1),
        () => end(TimeoutException('nothing came for a minute')),
      );
    }

    bytes = from.listen(
      (b) {
        if (done.isCompleted) return;
        wait();
        try {
          out.add(b);
        } catch (e, trace) {
          end(e, trace); // the phone is full
        }
      },
      onDone: end,
      onError: end,
    );
    wait();
    return done.future;
  }

  Future<Object?> _sendOnce(
    String method,
    String path, {
    Map<String, Object?>? body,
    List<int>? bytes,
    String? confirmation,
    Duration? within,
  }) async {
    final request = http.Request(method, _uri(path))
      ..headers.addAll(_headers(path, json: body != null));
    if (confirmation != null) {
      request.headers['x-openlog-confirmation'] = confirmation;
    }
    if (body != null) request.body = jsonEncode(body);
    if (bytes != null) {
      request.headers['content-type'] = 'application/octet-stream';
      request.bodyBytes = bytes;
    }

    http.Response response;
    try {
      response = await http.Response.fromStream(
        await _http.send(request).timeout(within ?? timeout),
      );
    } on TimeoutException catch (e) {
      throw ApiUnreachable(
        baseUrl,
        'no answer in ${(within ?? timeout).inSeconds}s ($e)',
      );
    } catch (e) {
      // SocketException, HandshakeException, ClientException: all of them mean
      // the same thing to the person reading the screen.
      throw ApiUnreachable(baseUrl, e);
    }

    if (response.statusCode >= 200 && response.statusCode < 300) {
      if (response.body.isEmpty) return null;
      try {
        return jsonDecode(response.body);
      } on FormatException catch (e) {
        // A 200 that is not JSON is almost always a captive portal or a proxy
        // answering for the server, so say that rather than "unexpected token".
        throw ApiException(
          response.statusCode,
          message:
              'that address answered with something other than JSON, '
              'so it is probably not an openlog server ($e)',
        );
      }
    }
    throw _error(response);
  }

  ApiException _error(http.Response response) {
    final error = _read(response);
    if (error.code == 'support_session_ended') onSupportEnded?.call();
    return error;
  }

  ApiException _read(http.Response response) {
    try {
      final body = jsonDecode(response.body);
      if (body is Map) {
        final err = body['error'];
        if (err is Map) {
          final message = err['message'];
          return ApiException(
            response.statusCode,
            code: err['code'] is String ? err['code'] as String : '',
            message: message is String && message.isNotEmpty ? message : null,
            retryable: err['retryable'] == true,
            pendingToken: err['pending_token'] is String
                ? err['pending_token'] as String
                : '',
          );
        }
      }
    } catch (_) {
      // Not an openlog error body. The status alone is still worth reporting.
    }
    return ApiException(response.statusCode);
  }
}

/// The objects of a list answer.
List<T> _objects<T>(
  Object? body,
  String key,
  T Function(Object? json) fromJson,
) {
  final list = body is Map ? body[key] : null;
  return [
    if (list is List)
      for (final x in list) fromJson(x),
  ];
}

/// The start page. A section this version cannot read says so, and the rest of
/// the page stays.
Overview readOverview(Object? json) {
  if (json is! Map<String, Object?>) return Overview.fromJson(json);
  const items = {'total': 0, 'items': <Object?>[]};
  const none = <Object?>[];
  final sections = <String, (Object Function(Object?), Map<String, Object?>)>{
    'first': (OverviewFirst.fromJson, items),
    'changes': (OverviewChanges.fromJson, items),
    'anomalies': (OverviewAnomalies.fromJson, {...items, 'coverage': null}),
    'machines': (
      OverviewMachines.fromJson,
      {'running': 0, 'silent': 0, 'disks': none},
    ),
    'applications': (
      OverviewApplications.fromJson,
      {
        'services': 0,
        'slowest': none,
        'failing': none,
        'new_errors': 0,
        'new_error_groups': none,
      },
    ),
    'security': (
      OverviewSecurity.fromJson,
      {
        for (final n in const [
          'critical',
          'high',
          'overdue',
          'due_soon',
          'attacks',
          'hosts',
          'without_sensor',
          'silent_sensors',
        ])
          n: 0,
        for (final l in const ['silent_names', 'days', 'opened', 'fixed'])
          l: none,
      },
    ),
    'checks': (
      OverviewChecks.fromJson,
      {
        for (final n in const [
          'synthetics_total',
          'synthetics_failing',
          'jobs_total',
          'jobs_failing',
          'slos_total',
        ])
          n: 0,
        for (final l in const ['synthetics', 'jobs', 'slos']) l: none,
      },
    ),
  };
  final page = {...json};
  for (final MapEntry(:key, value: (read, empty)) in sections.entries) {
    if (page[key] == null) continue;
    try {
      read(page[key]);
    } on ApiShapeError {
      page[key] = {...empty, 'state': 'failed'};
    }
  }
  return Overview.fromJson(page);
}
