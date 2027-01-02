// The one piece of mutable state above the widgets: which installation, which
// person, which organization.
import 'package:flutter/foundation.dart';

import 'api/client.dart';
import 'api/schema.g.dart';
import 'auth_browser.dart';
import 'sso_sign_in.dart';
import 'storage/token_store.dart';

/// Where the app is in getting to a usable screen.
enum SessionStage {
  /// Reading what was stored, before the first frame decides anything.
  restoring,

  /// No address yet, or the person asked to change it.
  needsServer,

  /// The address answered and is an openlog server; nobody is signed in.
  needsSignIn,

  /// Signed in, with [SessionController.me] filled in.
  signedIn,
}

/// Why the last action did not work, in a form a screen can show.
class SessionFailure {
  const SessionFailure(this.kind, this.detail);

  /// `unreachable`, `notOpenlog`, `badAddress`, `badCredentials`,
  /// `rateLimited`, `wrongCode`, `codeExpired`, `signUpClosed`,
  /// `signUpNeedsCaptcha`, `sso` or `unexpected`.
  final String kind;

  /// The server's own message when there was one, for `unexpected`. For `sso`
  /// what went wrong there (`SSO_ERROR_CODES` of the web).
  final String detail;
}

/// Holds the address, the token and the person, and is the only thing that
/// writes to storage.
///
/// A [ChangeNotifier] rather than a state-management package: there is one
/// object and three screens listen to it, and a dependency whose job is to pass
/// that object around would be more machinery than the problem.
class SessionController extends ChangeNotifier {
  SessionController({
    required TokenStore store,
    OpenlogClient Function(String baseUrl)? openClient,
    this.browser = openAuthBrowser,
  }) : _store = store,
       _open = openClient ?? ((baseUrl) => OpenlogClient(baseUrl: baseUrl));

  /// Where single sign-on happens; injected by tests.
  final AuthBrowser browser;

  final TokenStore _store;
  final OpenlogClient Function(String baseUrl) _open;

  SessionStage stage = SessionStage.restoring;
  SessionFailure? failure;
  bool busy = false;

  OpenlogClient? _client;

  /// The address being used, normalized. Null before one is chosen.
  String? get baseUrl => _client?.baseUrl;

  /// The signed-in client, for the screens that read telemetry. Null until
  /// there is one, which is why every screen that uses it is only reachable
  /// from [SessionStage.signedIn].
  OpenlogClient? get client => _client;

  /// What that server allows: whether sign-up is offered, how long a password
  /// must be, whether a CAPTCHA stands in the way, whether SSO exists.
  AuthConfig? authConfig;

  /// The signed-in person, their organizations and their role in the selected
  /// one. Null until [stage] is [SessionStage.signedIn].
  Me? me;

  /// Replaces it after the account changed something about itself -- the
  /// language, for one. Here rather than written from outside so the
  /// screens listening to the session hear about it.
  void updateMe(Me next) {
    me = next;
    notifyListeners();
  }

  /// The language the app is shown in: the person's own choice, without one
  /// the organization's, and without that none, which leaves it to the phone.
  String? get language {
    final own = me?.user?.language;
    if (own == UserLanguage.en || own == UserLanguage.tr) return own!.wire;
    final id = organization?.id;
    for (final o in me?.organizations ?? const <OrgRef>[]) {
      if (o.id == id) {
        final wire = o.language?.wire ?? '';
        return wire.isEmpty ? null : wire;
      }
    }
    return null;
  }

  /// The selected organization, for a person who belongs to several.
  OrgRef? get organization => me?.organization;

  @override
  void dispose() {
    _home?.close();
    _client?.close();
    super.dispose();
  }

  void _settle({
    SessionStage? stage,
    SessionFailure? failure,
    bool busy = false,
  }) {
    if (stage != null) this.stage = stage;
    this.failure = failure;
    this.busy = busy;
    notifyListeners();
  }

  /// Forgets what went wrong, when a screen turns to something else.
  void clearFailure() => _settle(busy: busy);

  /// Reads what was stored and, if there is a token, checks it still works.
  ///
  /// The check matters: a session can have been revoked from the web, the
  /// person removed from the organization or their role changed, and all three
  /// should land on the sign-in screen rather than on a screen that 401s.
  Future<void> restore() async {
    final stored = await _store.read();
    if (stored == null) {
      _settle(stage: SessionStage.needsServer);
      return;
    }
    try {
      final client = _open(stored.baseUrl);
      _client?.close();
      _client = client;
      authConfig = await client.authConfig();
      client.token = stored.token;
      client.orgId = stored.orgId;
      me = await client.me();
      _settle(stage: SessionStage.signedIn);
    } on ApiException catch (e) {
      // 401 and 403 mean the token is gone or no longer allowed; keeping it
      // would make every later screen fail the same way.
      if (e.isUnauthenticated || e.isForbidden) {
        await _store.clear();
        _client?.token = null;
        _settle(stage: SessionStage.needsSignIn);
        return;
      }
      _settle(stage: SessionStage.needsSignIn, failure: _failureOf(e));
    } on ApiUnreachable {
      // The token is probably fine and the network is not. Do not sign the
      // person out for being on a train.
      _settle(
        stage: SessionStage.needsSignIn,
        failure: const SessionFailure('unreachable', ''),
      );
    }
  }

  /// Points the app at an address and reads what it allows.
  Future<void> useServer(String input) async {
    _settle(busy: true);
    try {
      final client = _open(input);
      authConfig = await client.authConfig();
      _client?.close();
      _client = client;
      _settle(stage: SessionStage.needsSignIn);
    } on FormatException {
      _settle(
        stage: SessionStage.needsServer,
        failure: const SessionFailure('badAddress', ''),
      );
    } on ApiUnreachable {
      _settle(
        stage: SessionStage.needsServer,
        failure: const SessionFailure('unreachable', ''),
      );
    } on ApiException catch (e) {
      // A 404 or a body that is not JSON means something answered but it was
      // not openlog -- a different product, a parked domain, a captive portal.
      //
      // The stage is named rather than left alone: an address that did not work
      // has to leave the person on the screen that can correct it, whatever
      // screen they came from.
      _settle(
        stage: SessionStage.needsServer,
        failure: e.code.isEmpty
            ? const SessionFailure('notOpenlog', '')
            : _failureOf(e),
      );
    }
  }

  /// Forgets the address so the first screen is shown again. The token goes
  /// too: it belongs to the address being left.
  Future<void> forgetServer() async {
    await _store.clear();
    _dropSupport();
    _client?.close();
    _client = null;
    authConfig = null;
    me = null;
    pendingToken = null;
    _settle(stage: SessionStage.needsServer);
  }

  Future<void> signIn({
    required String email,
    required String password,
    required String deviceName,
  }) async {
    final client = _client;
    if (client == null) {
      _settle(stage: SessionStage.needsServer);
      return;
    }
    await _signInWith(
      client,
      () => client.signIn(
        email: email,
        password: password,
        deviceName: deviceName,
      ),
    );
  }

  /// Set while the password was right and the code of the second factor is
  /// missing. The sign-in screen asks for it then.
  String? pendingToken;

  /// The second step of a sign-in with two-factor sign-in on.
  Future<void> signInCode(String code) async {
    final client = _client;
    final token = pendingToken;
    if (client == null || token == null) return;
    await _signInWith(
      client,
      () => client.signInCode(pendingToken: token, code: code),
    );
  }

  /// Back to the password.
  void cancelCode() {
    pendingToken = null;
    _settle();
  }

  Future<void> _signInWith(
    OpenlogClient client,
    Future<DeviceSession> Function() step,
  ) async {
    _settle(busy: true);
    try {
      await _signedIn(client, await step());
    } on ApiUnreachable {
      _settle(failure: const SessionFailure('unreachable', ''));
    } on ApiException catch (e) {
      if (e.code == 'two_factor_required' && e.pendingToken.isNotEmpty) {
        pendingToken = e.pendingToken;
        _settle();
      } else if (e.code == 'two_factor_code_wrong') {
        _settle(failure: const SessionFailure('wrongCode', ''));
      } else if (pendingToken != null && e.isUnauthenticated) {
        // It took too long, or had too many tries: the password again.
        pendingToken = null;
        _settle(failure: const SessionFailure('codeExpired', ''));
      } else if (e.code == 'permission_denied' &&
          (authConfig?.ssoEnabled ?? false)) {
        // The password was right, and every organization of the person wants
        // single sign-on instead.
        _settle(failure: const SessionFailure('ssoRequired', ''));
      } else {
        _settle(failure: _failureOf(e));
      }
    }
  }

  /// True while the phone's browser is open for a sign-in.
  bool signingInElsewhere = false;

  /// Which sign-in the browser is open for. What an abandoned one brings back
  /// later belongs to nobody.
  int _ssoRun = 0;

  /// Signs in at the identity provider of the organization that [email] belongs
  /// to, in the phone's own browser (sso_sign_in.dart). Closing the browser is
  /// no failure.
  Future<void> signInWithSso({
    required String email,
    required String deviceName,
  }) async {
    final client = _client;
    if (client == null) {
      _settle(stage: SessionStage.needsServer);
      return;
    }
    final run = ++_ssoRun;
    final secret = SsoSecret();
    _settle(busy: true);
    try {
      final found = await client.discoverSso(email);
      if (run != _ssoRun) return;
      if (!found.sso) {
        _settle(failure: const SessionFailure('ssoNotConfigured', ''));
        return;
      }
      final start = await client.startSso(
        email: email,
        challenge: secret.challenge,
        deviceName: deviceName,
      );
      if (run != _ssoRun) return;
      signingInElsewhere = true;
      notifyListeners();
      final back = await browser(Uri.parse(start.url));
      if (run != _ssoRun) return;
      signingInElsewhere = false;
      final code = back?.queryParameters['code'];
      if (code == null) {
        final error = back?.queryParameters['error'] ?? 'cancelled';
        _settle(
          failure: error == 'cancelled' ? null : SessionFailure('sso', error),
        );
        return;
      }
      await _signedIn(
        client,
        await client.finishSso(code: code, verifier: secret.verifier),
      );
    } on AuthBrowserUnavailable {
      if (run != _ssoRun) return;
      signingInElsewhere = false;
      _settle(failure: const SessionFailure('ssoNoBrowser', ''));
    } on ApiUnreachable {
      if (run != _ssoRun) return;
      _settle(failure: const SessionFailure('unreachable', ''));
    } on ApiException catch (e) {
      if (run != _ssoRun) return;
      _settle(
        failure: switch (e) {
          _ when e.noSuchEndpoint => const SessionFailure('ssoOlderServer', ''),
          _ when e.isUnauthenticated => const SessionFailure('sso', 'expired'),
          ApiException(status: 404) => const SessionFailure(
            'ssoNotConfigured',
            '',
          ),
          ApiException(status: 503) => const SessionFailure(
            'sso',
            'unavailable',
          ),
          _ => _failureOf(e),
        },
      );
    }
  }

  /// Gives up on the browser that is still open somewhere.
  void cancelSso() {
    _ssoRun++;
    signingInElsewhere = false;
    _settle();
  }

  /// Joins the organization of an invitation and signs this device in. Answers
  /// what went wrong, for the form.
  Future<SessionFailure?> acceptInvitation({
    required String token,
    required InvitationLookup invitation,
    required String password,
    required String deviceName,
    String name = '',
    String code = '',
  }) async {
    final client = _client;
    if (client == null) return const SessionFailure('unexpected', '');
    final before = client.token;
    try {
      final session = await client.acceptInvitation(
        token: token,
        email: invitation.email,
        password: password,
        name: name,
        code: code,
        deviceName: deviceName,
      );
      if (before != null) {
        // Whoever was signed in here is not any more.
        final old = _open(client.baseUrl)..token = before;
        try {
          await old.signOut();
        } on ApiException {
          // It was over already.
        } on ApiUnreachable {
          // It ends by itself.
        } finally {
          old.close();
        }
      }
      await _signedIn(client, session);
      return null;
    } on ApiUnreachable {
      return const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      return switch (e.code) {
        'two_factor_code_required' => const SessionFailure('inviteCode', ''),
        'two_factor_code_wrong' => const SessionFailure('wrongCode', ''),
        _ when e.status == 401 => const SessionFailure(
          'inviteWrongPassword',
          '',
        ),
        _ when e.status == 404 => const SessionFailure('inviteInvalid', ''),
        'already_exists' => const SessionFailure('inviteAlreadyMember', ''),
        _ when e.status == 429 => const SessionFailure('rateLimited', ''),
        _ => SessionFailure('refused', e.message),
      };
    }
  }

  Future<void> _signedIn(OpenlogClient client, DeviceSession session) async {
    pendingToken = null;
    me = session.me;
    await _store.write(
      StoredSession(
        baseUrl: client.baseUrl,
        token: session.token,
        orgId: session.me.organization?.id,
      ),
    );
    _settle(stage: SessionStage.signedIn);
  }

  /// The read-only view of another organization that an operator has open. It is
  /// not stored: an app that starts again is back in its own organization.
  SupportSession? support;

  /// The client of the person's own organization while [support] is set.
  OpenlogClient? _home;

  /// Looks at another organization from now on. A client of its own, so that
  /// nothing read before is shown under the other name.
  Future<void> enterSupport(SupportSession view) async {
    final home = _home ?? _client;
    if (home == null) return;
    final client = _open(home.baseUrl)
      ..token = home.token
      ..orgId = home.orgId
      ..onStepUp = home.onStepUp
      ..supportSession = view.id;
    try {
      final seen = await client.me();
      client.onSupportEnded = () {
        if (identical(_client, client)) leaveSupport(ended: true);
      };
      _home = home;
      _client = client;
      support = view;
      me = seen;
      _settle(stage: SessionStage.signedIn);
    } on Object {
      client.close();
      rethrow;
    }
  }

  /// Back to the person's own organization. [ended]: the server has closed the
  /// view already.
  Future<void> leaveSupport({bool ended = false}) async {
    final home = _home, view = support, client = _client;
    if (home == null || view == null) return;
    _home = null;
    support = null;
    _client = home;
    SessionFailure? failure;
    try {
      me = await home.me();
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      failure = _failureOf(e);
    }
    _settle(
      stage: SessionStage.signedIn,
      failure: ended ? const SessionFailure('supportEnded', '') : failure,
    );
    client?.close();
    if (ended) return;
    try {
      await home.endSupportSession(view.id);
    } on ApiException {
      // It ends by itself after two hours at most.
    } on ApiUnreachable {
      // The same.
    }
  }

  /// Ends every session of this single sign-on, and the one at the identity
  /// provider in the phone's browser. False when that one may still be open.
  Future<bool> signOutEverywhere() async {
    final client = _client;
    if (client == null) return false;
    _settle(busy: true);
    SSOLogoutResult? result;
    try {
      result = await client.ssoLogout();
    } on ApiException {
      // As with signOut: whatever it said, the person wants to be out.
    } on ApiUnreachable {
      // The same.
    }
    if (result == null) {
      await signOut();
      return false;
    }
    client.token = null;
    client.orgId = null;
    await _forget();
    final url = result.redirectUrl;
    if (url == null) return result.post == null;
    try {
      return (await browser(Uri.parse(url)))?.queryParameters['signed_out'] ==
          '1';
    } on AuthBrowserUnavailable {
      return false;
    }
  }

  Future<void> _forget() async {
    await _store.clear();
    _dropSupport();
    me = null;
    _settle(stage: SessionStage.needsSignIn);
  }

  /// Nobody is signed in any more, so nothing is being looked at either.
  void _dropSupport() {
    final home = _home;
    if (home == null) return;
    _client?.close();
    _client = home
      ..token = null
      ..orgId = null;
    _home = null;
    support = null;
  }

  /// Asks again who this is, after something about the account was changed
  /// elsewhere.
  Future<void> reloadMe() async {
    final client = _client;
    if (client == null || support != null) return;
    _settle(busy: true);
    try {
      me = await client.me();
      final token = client.token;
      client.orgId = me?.organization?.id ?? client.orgId;
      if (token != null) {
        await _store.write(
          StoredSession(
            baseUrl: client.baseUrl,
            token: token,
            orgId: client.orgId,
          ),
        );
      }
      _settle();
    } on ApiUnreachable {
      _settle(failure: const SessionFailure('unreachable', ''));
    } on ApiException catch (e) {
      _settle(failure: _failureOf(e));
    }
  }

  /// Creates an account, its organization, and signs this device in.
  ///
  /// Refused before it is attempted when the server has closed sign-up or asks
  /// for a CAPTCHA, because both are answers the screen can give without a
  /// round trip -- and the CAPTCHA one has to send the person to a browser.
  Future<void> signUp({
    required String email,
    required String password,
    required String name,
    required String organizationName,
    required String deviceName,
  }) async {
    final client = _client;
    final config = authConfig;
    if (client == null || config == null) {
      _settle(stage: SessionStage.needsServer);
      return;
    }
    if (!config.signupEnabled) {
      _settle(failure: const SessionFailure('signUpClosed', ''));
      return;
    }
    if (config.captcha != null) {
      _settle(failure: const SessionFailure('signUpNeedsCaptcha', ''));
      return;
    }
    _settle(busy: true);
    try {
      final session = await client.signUp(
        email: email,
        password: password,
        name: name,
        organizationName: organizationName,
        deviceName: deviceName,
      );
      me = session.me;
      await _store.write(
        StoredSession(
          baseUrl: client.baseUrl,
          token: session.token,
          orgId: session.me.organization?.id,
        ),
      );
      _settle(stage: SessionStage.signedIn);
    } on ApiUnreachable {
      _settle(failure: const SessionFailure('unreachable', ''));
    } on ApiException catch (e) {
      _settle(
        failure: e.status == 409
            ? const SessionFailure('emailTaken', '')
            : _failureOf(e),
      );
    }
  }

  /// Acts in another of the person's organizations from now on.
  Future<void> switchOrganization(String orgId) async {
    if (support != null) await leaveSupport();
    final client = _client;
    if (client == null) return;
    final previous = client.orgId;
    _settle(busy: true);
    client.orgId = orgId;
    try {
      me = await client.me();
      final token = client.token;
      if (token != null) {
        await _store.write(
          StoredSession(baseUrl: client.baseUrl, token: token, orgId: orgId),
        );
      }
      _settle(stage: SessionStage.signedIn);
    } on ApiException catch (e) {
      // Put it back rather than leaving the app acting in an organization the
      // screen does not say it is in.
      client.orgId = previous;
      _settle(failure: _failureOf(e));
    } on ApiUnreachable {
      client.orgId = previous;
      _settle(failure: const SessionFailure('unreachable', ''));
    }
  }

  /// Ends the session on the server and forgets it here.
  ///
  /// The local state is cleared whatever the server said: the person asked to
  /// be signed out, and staying signed in because the network was down is the
  /// opposite of that. The session expires on its own, and can be signed out
  /// from the web in the meantime.
  Future<void> signOut() async {
    _settle(busy: true);
    try {
      await _client?.signOut();
    } on ApiException {
      // Reported by the server; nothing to do about it here.
    } on ApiUnreachable {
      // Offline; the server-side session outlives this, by design.
    } finally {
      await _forget();
    }
  }

  SessionFailure _failureOf(ApiException e) {
    if (e.status == 401) return const SessionFailure('badCredentials', '');
    if (e.status == 429) return const SessionFailure('rateLimited', '');
    return SessionFailure('unexpected', e.message);
  }
}
