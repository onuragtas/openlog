// Single sign-on from the app: what binds the browser's part to it, what it
// sends, and what it makes of every way this can end.
import 'dart:async';
import 'dart:convert';

import 'package:crypto/crypto.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/auth_browser.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/sso_sign_in.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';

import 'fake_server.dart';
import 'setup_harness.dart' show meJson;

const _config = {
  'mode': 'postgres',
  'signup_enabled': false,
  'password_min_length': 8,
  'email_enabled': true,
  'email_verification_required': false,
  'captcha': null,
  'sso_enabled': true,
};

Map<String, Object?> _error(String code, [String message = 'no']) => {
  'error': {'code': code, 'message': message},
};

/// A server that does what the real one does with the verifier.
class _Sso {
  late FakeServer server;
  bool known = true;
  bool old = false;
  String? challenge;
  String code = 'the-code';

  Future<SessionController> session(AuthBrowser browser) async {
    server = await FakeServer.start((req, seen) {
      final body = seen.body.isEmpty
          ? const <String, Object?>{}
          : jsonDecode(seen.body) as Map<String, Object?>;
      switch (seen.path) {
        case '/api/v1/auth/config':
          writeJson(req, 200, _config);
        case '/api/v1/auth/sso/discover':
          writeJson(req, 200, {
            'sso': known,
            'organization_name': known ? 'Acme' : null,
            'connection_name': null,
            'protocol': known ? 'oidc' : null,
            'enforced': false,
          });
        case '/api/v1/auth/sso/device/start' when !old:
          challenge = body['code_challenge'] as String;
          writeJson(req, 200, {
            'url': 'https://sso.example.com/begin?ticket=t',
            'expires_at': '2027-01-05T10:00:00Z',
          });
        case '/api/v1/auth/sso/device' when !old:
          final sum = sha256.convert(ascii.encode('${body['code_verifier']}'));
          final right =
              base64Url.encode(sum.bytes).replaceAll('=', '') == challenge;
          if (body['code'] != code || !right) {
            writeJson(req, 401, _error('unauthenticated'));
          } else {
            writeJson(req, 201, {
              'token': 'olm_${'a' * 48}',
              'session_id': 's1',
              'expires_at': '2027-01-05T10:00:00Z',
              'me': meJson(),
            });
          }
        default:
          writeJson(req, 404, _error('not_found', 'no such endpoint'));
      }
    });
    addTearDown(server.stop);
    final session = SessionController(
      store: MemoryTokenStore(),
      browser: browser,
    );
    addTearDown(session.dispose);
    await session.useServer(server.baseUrl);
    return session;
  }

  Seen sent(String path) =>
      server.requests.singleWhere((r) => r.path == '/api/v1/$path');
}

Future<void> _signIn(SessionController s) =>
    s.signInWithSso(email: 'ada@example.com', deviceName: 'Work phone');

void main() {
  test('the secret is long, new every time, and only its hash goes first', () {
    final a = SsoSecret(), b = SsoSecret();
    expect(a.verifier, hasLength(43));
    expect(a.verifier, isNot(b.verifier));
    expect(a.verifier, matches(RegExp(r'^[A-Za-z0-9_-]+$')));
    expect(
      a.challenge,
      base64Url
          .encode(sha256.convert(ascii.encode(a.verifier)).bytes)
          .replaceAll('=', ''),
    );
  });

  test('signs in through the browser', () async {
    final sso = _Sso();
    Uri? opened;
    final s = await sso.session((address) async {
      opened = address;
      return Uri.parse('openlog://sso?code=the-code');
    });
    await _signIn(s);

    expect(s.failure, isNull);
    expect(s.stage, SessionStage.signedIn);
    expect(s.client!.token, startsWith('olm_'));
    expect('$opened', 'https://sso.example.com/begin?ticket=t');
    final start = sso.sent('auth/sso/device/start');
    final exchange =
        jsonDecode(sso.sent('auth/sso/device').body) as Map<String, Object?>;
    expect(jsonDecode(start.body), {
      'email': 'ada@example.com',
      'code_challenge': sso.challenge,
      'device_name': 'Work phone',
    });
    // The secret is shown once, at the end, and never in an address.
    expect(start.body, isNot(contains('${exchange['code_verifier']}')));
    expect(sso.server.requests.where((r) => r.query.isNotEmpty), isEmpty);
  });

  test('a code that is not of this sign-in does not sign in', () async {
    final sso = _Sso();
    final s = await sso.session(
      (_) async => Uri.parse('openlog://sso?code=somebody-elses'),
    );
    await _signIn(s);
    expect(s.stage, SessionStage.needsSignIn);
    expect((s.failure!.kind, s.failure!.detail), ('sso', 'expired'));
    expect(s.client!.token, isNull);
  });

  test('closing the browser, or saying no there, is no failure', () async {
    for (final back in [null, Uri.parse('openlog://sso?error=cancelled')]) {
      final s = await _Sso().session((_) async => back);
      await _signIn(s);
      expect(s.failure, isNull);
      expect(s.busy, isFalse);
      expect(s.stage, SessionStage.needsSignIn);
    }
  });

  test('what went wrong there is said', () async {
    final s = await _Sso().session(
      (_) async => Uri.parse('openlog://sso?error=not_member'),
    );
    await _signIn(s);
    expect((s.failure!.kind, s.failure!.detail), ('sso', 'not_member'));
  });

  test(
    'a domain without it, an older server, a phone without a browser',
    () async {
      var opened = 0;
      Future<Uri?> count(Uri _) async {
        opened++;
        return null;
      }

      final none = await (_Sso()..known = false).session(count);
      await _signIn(none);
      expect(none.failure!.kind, 'ssoNotConfigured');
      final old = await (_Sso()..old = true).session(count);
      await _signIn(old);
      expect(old.failure!.kind, 'ssoOlderServer');
      expect(opened, 0);
      final bare = await _Sso().session(
        (_) async => throw const AuthBrowserUnavailable(),
      );
      await _signIn(bare);
      expect(bare.failure!.kind, 'ssoNoBrowser');
    },
  );

  test('an abandoned sign-in that comes back later is ignored', () async {
    final sso = _Sso();
    final later = Completer<Uri?>();
    final s = await sso.session((_) => later.future);
    final running = _signIn(s);
    while (!s.signingInElsewhere) {
      await Future<void>.delayed(const Duration(milliseconds: 5));
    }
    s.cancelSso();
    expect(s.busy, isFalse);
    later.complete(Uri.parse('openlog://sso?code=the-code'));
    await running;
    expect(s.stage, SessionStage.needsSignIn);
    expect(
      sso.server.requests.where((r) => r.path.endsWith('/auth/sso/device')),
      isEmpty,
    );
  });

  test('links of e-mails', () {
    final token = 'oli_${'a' * 43}';
    void read(String text, MailLinkKind kind, String code, String? server) {
      final link = MailLink.parse(text)!;
      expect((link.kind, link.token, link.server), (kind, code, server));
    }

    read(
      '  https://apm.example.com/invite#token=$token\n',
      MailLinkKind.invitation,
      token,
      'https://apm.example.com',
    );
    read(
      'http://10.0.0.5:8080/openlog/invite#token=$token',
      MailLinkKind.invitation,
      token,
      'http://10.0.0.5:8080/openlog',
    );
    read(token, MailLinkKind.invitation, token, null);
    final email = 'olv_${'b' * 43}', domain = 'oldv_${'c' * 43}';
    read(
      'https://apm.example.com/verify-email#token=$email',
      MailLinkKind.verifyEmail,
      email,
      'https://apm.example.com',
    );
    read(
      'https://apm.example.com/sso/verify-domain#token=$domain',
      MailLinkKind.verifyDomain,
      domain,
      'https://apm.example.com',
    );
    for (final bad in [
      '',
      'hello',
      'https://apm.example.com/',
      'https://apm.example.com/invite',
      'https://apm.example.com/invite#token=olm_${'a' * 43}',
      'https://apm.example.com/verify-email#token=$token',
      'https://apm.example.com/invite#token=%zz',
      'openlog://invite#token=$token',
    ]) {
      expect(MailLink.parse(bad), isNull, reason: bad);
    }
  });

  test('signing out everywhere ends here whatever the provider does', () async {
    Object? answer;
    var status = 200;
    final server = await FakeServer.start((req, seen) {
      if (seen.path.endsWith('/auth/sso/logout')) {
        writeJson(req, status, answer);
      } else if (seen.path.endsWith('/auth/config')) {
        writeJson(req, 200, _config);
      } else {
        req.response.statusCode = 204;
      }
    });
    addTearDown(server.stop);
    Future<(SessionController, bool, Uri?)> out(Uri? back) async {
      Uri? opened;
      final s = SessionController(
        store: MemoryTokenStore(),
        browser: (a) async {
          opened = a;
          return back;
        },
      );
      addTearDown(s.dispose);
      await s.useServer(server.baseUrl);
      s.client!.token = 'olm_x';
      s.me = Me.fromJson(meJson());
      final ended = await s.signOutEverywhere();
      expect(s.client!.token, isNull);
      expect(s.me, isNull);
      expect(s.stage, SessionStage.needsSignIn);
      return (s, ended, opened);
    }

    answer = {
      'protocol': 'oidc',
      'redirect_url': 'https://idp.example.com/logout',
      'post': null,
      'revoked_sessions': 2,
    };
    final (_, ended, opened) = await out(
      Uri.parse('openlog://sso?signed_out=1'),
    );
    expect(ended, isTrue);
    expect('$opened', 'https://idp.example.com/logout');
    expect((await out(null)).$2, isFalse); // closed before it was done

    // A form to post is nothing an app can open.
    answer = {
      'protocol': 'saml',
      'redirect_url': null,
      'post': {
        'url': 'https://idp.example.com/slo',
        'fields': <String, String>{},
      },
      'revoked_sessions': 1,
    };
    final (_, posted, none) = await out(null);
    expect((posted, none), (false, null));

    status = 500;
    answer = _error('internal');
    expect((await out(null)).$2, isFalse);
  });

  test('an operator looks at another organization and comes back', () async {
    final seen = <String>[];
    var over = false;
    final server = await FakeServer.start((req, r) {
      final support = r.headers['x-openlog-support-session'];
      seen.add('${r.method} ${r.path} ${support ?? '-'}');
      if (r.path.endsWith('/auth/config')) {
        writeJson(req, 200, _config);
      } else if (support != null && over) {
        writeJson(req, 403, _error('support_session_ended'));
      } else if (r.path.endsWith('/auth/me')) {
        final me = meJson();
        if (support != null) {
          me['organization'] = {'id': 'o2', 'tenant_id': 't2', 'name': 'Other'};
          me['role'] = 'viewer';
        }
        writeJson(req, 200, me);
      } else {
        writeJson(req, 200, {'plans': <Object>[], 'default': 'x'});
      }
    });
    addTearDown(server.stop);
    final s = SessionController(store: MemoryTokenStore());
    addTearDown(s.dispose);
    await s.useServer(server.baseUrl);
    final home = s.client!..token = 'olm_x';
    await s.reloadMe();
    final view = SupportSession(
      id: 'v1',
      orgId: 'o2',
      orgName: 'Other',
      tenantId: 't2',
      operatorEmail: 'ada@example.com',
      reason: 'asked',
      startedAt: DateTime.now(),
      expiresAt: DateTime.now().add(const Duration(hours: 1)),
    );
    await s.enterSupport(view);
    expect(s.client, isNot(same(home)));
    expect((s.organization!.name, s.me!.role), ('Other', Role.viewer));
    expect(seen.last, 'GET /api/v1/auth/me v1');
    // The endpoints of the console are asked as oneself.
    await s.client!.recordSupportView('v1', '/hosts');
    expect(seen.last, 'POST /api/v1/operator/support-sessions/v1/views -');

    await s.leaveSupport();
    expect(s.client, same(home));
    expect(s.organization!.name, 'Org');
    expect(seen.last, 'DELETE /api/v1/operator/support-sessions/v1 -');

    // The owner takes the access back while it is open.
    await s.enterSupport(view);
    over = true;
    await expectLater(s.client!.plans(), throwsA(isA<ApiException>()));
    while (s.failure == null) {
      await Future<void>.delayed(const Duration(milliseconds: 5));
    }
    expect(s.failure!.kind, 'supportEnded');
    expect(s.support, isNull);
    expect(s.client, same(home));
    expect(s.organization!.name, 'Org');
  });
}
