// The sign-in screen's other ways in: single sign-on, and the links that
// openlog sends by e-mail.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';
import 'package:openlog_mobile/src/ui/mail_link_screen.dart';
import 'package:openlog_mobile/src/ui/sign_in_screen.dart';

import 'phone.dart' show looks, scrollThrough;
import 'setup_harness.dart' show meJson, password, tapKey, type;

final _invite = 'oli_${'a' * 43}';

class _Server {
  _Server({this.exists = false, this.sso, this.old = false});

  final bool exists;
  final Map<String, Object?>? sso;
  final bool old;
  final bases = <String>[];
  final requests = <http.Request>[];
  Uri? back = Uri.parse('openlog://sso?code=c');

  late final session = SessionController(
    store: MemoryTokenStore(),
    browser: (_) async => back,
    openClient: (base) {
      bases.add(base);
      return OpenlogClient(baseUrl: base, httpClient: MockClient(_answer));
    },
  );

  Map<String, Object?> body(String path) =>
      jsonDecode(requests.lastWhere((r) => r.url.path == '/api/v1/$path').body)
          as Map<String, Object?>;

  Map<String, Object?> get _signedIn => {
    'token': 'olm_new',
    'session_id': 's',
    'expires_at': '2027-01-05T10:00:00Z',
    'me': meJson(),
  };

  Future<http.Response> _answer(http.Request r) async {
    requests.add(r);
    http.Response json(int status, Object? body) =>
        http.Response.bytes(utf8.encode(jsonEncode(body)), status);
    http.Response error(int status, String code) => json(status, {
      'error': {'code': code, 'message': code},
    });
    final sent = r.body.isEmpty
        ? const <String, Object?>{}
        : jsonDecode(r.body) as Map<String, Object?>;
    switch (r.url.path.replaceFirst('/api/v1/', '')) {
      case 'auth/config':
        return json(200, {
          'mode': 'postgres',
          'signup_enabled': true,
          'password_min_length': 12,
          'email_enabled': true,
          'email_verification_required': false,
          'captcha': null,
          'sso_enabled': true,
        });
      case 'auth/device' when sent['password'] == password:
        return json(201, _signedIn);
      case 'auth/device':
        return error(403, 'permission_denied');
      case 'auth/sso/discover':
        return json(200, {
          'sso': true,
          'organization_name': 'Acme',
          'connection_name': null,
          'protocol': 'oidc',
          'enforced': true,
        });
      case 'auth/sso/device/start':
        return json(200, {
          'url': 'https://apm.example.com/begin?ticket=t',
          'expires_at': '2027-01-05T10:00:00Z',
        });
      case 'auth/sso/device':
        return json(201, _signedIn);
      case 'invitations/lookup' when sent['token'] == _invite:
        return json(200, {
          'organization_name': 'Acme',
          'email': 'ada@example.com',
          'role': 'member',
          'expires_at': '2027-01-05T10:00:00Z',
          'user_exists': exists,
          'sso': sso,
        });
      case 'invitations/lookup':
        return error(404, 'not_found');
      case 'invitations/accept' when old:
        return json(200, meJson()); // a server that knows only browsers
      case 'invitations/accept' when exists && sent['code'] == null:
        return error(403, 'two_factor_code_required');
      case 'invitations/accept':
        return json(201, _signedIn);
      case 'auth/verify-email' || 'auth/logout':
        return http.Response('', 204);
      case 'sso/domains/verify-email':
        return error(400, 'invalid_argument');
    }
    return error(404, 'not_found');
  }
}

Future<void> _show(
  WidgetTester tester,
  _Server server, {
  String locale = 'en',
  double scale = 1,
}) async {
  tester.view.physicalSize = const Size(390, 844);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await server.session.useServer('https://apm.example.com');
  await tester.pumpWidget(
    MaterialApp(
      localizationsDelegates: L.localizationsDelegates,
      supportedLocales: L.supportedLocales,
      locale: Locale(locale),
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(
          context,
        ).copyWith(textScaler: TextScaler.linear(scale)),
        child: child!,
      ),
      home: ListenableBuilder(
        listenable: server.session,
        builder: (_, _) => server.session.stage == SessionStage.signedIn
            ? const Text('the app')
            : SignInScreen(session: server.session),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

Future<void> _paste(WidgetTester tester, String link) async {
  await tapKey(tester, 'mail-link');
  await type(tester, 'mail-link-text', link);
  await tapKey(tester, 'mail-link-open');
}

void main() {
  for (final (locale, scale) in looks) {
    testWidgets('the screens fit a phone ($locale, $scale)', (tester) async {
      final server = _Server();
      await _show(tester, server, locale: locale, scale: scale);
      await scrollThrough(tester);
      await tapKey(tester, 'sso');
      await scrollThrough(tester);
      await tapKey(tester, 'sso-back');
      await _paste(tester, _invite);
      await scrollThrough(tester);
    });
  }

  testWidgets('single sign-on', (tester) async {
    final server = _Server();
    await _show(tester, server);
    await tapKey(tester, 'sso');
    await type(tester, 'sso-email', 'not an address');
    await tapKey(tester, 'sso-submit');
    expect(find.text('Enter your work e-mail address.'), findsOneWidget);
    await type(tester, 'sso-email', 'ada@example.com');
    await type(tester, 'sso-device-name', 'Work phone');
    await tapKey(tester, 'sso-submit');
    expect(find.text('the app'), findsOneWidget);
    expect(server.body('auth/sso/device/start')['device_name'], 'Work phone');
  });

  testWidgets('a right password where single sign-on is required', (
    tester,
  ) async {
    final server = _Server();
    await _show(tester, server);
    await type(tester, 'email', 'ada@example.com');
    await type(tester, 'password', 'the password of somebody enforced');
    await tapKey(tester, 'submit');
    expect(
      find.text('Your organization requires single sign-on.'),
      findsOneWidget,
    );
    // The address is there already.
    await tapKey(tester, 'sso-submit');
    expect(server.body('auth/sso/discover'), {'email': 'ada@example.com'});
    expect(find.text('the app'), findsOneWidget);
  });

  testWidgets('an invitation to somebody new', (tester) async {
    final server = _Server();
    await _show(tester, server);
    await _paste(tester, 'https://other.example.com/invite#token=$_invite');
    // The link says where it is from, and the page does too.
    expect(server.session.baseUrl, 'https://other.example.com');
    expect(find.text('https://other.example.com'), findsOneWidget);
    expect(find.text('Join Acme'), findsOneWidget);
    await type(tester, 'invite-name', 'Ada');
    await type(tester, 'invite-password', password);
    await type(tester, 'invite-repeat', 'something else');
    await tapKey(tester, 'invite-join');
    expect(find.text('The passwords do not match.'), findsOneWidget);
    await type(tester, 'invite-repeat', password);
    await type(tester, 'invite-device', 'Work phone');
    await tapKey(tester, 'invite-join');
    expect(server.body('invitations/accept'), {
      'token': _invite,
      'password': password,
      'name': 'Ada',
      'device_name': 'Work phone',
    });
    expect(find.text('the app'), findsOneWidget);
  });

  testWidgets('an invitation to an account with a second factor', (
    tester,
  ) async {
    final server = _Server(exists: true);
    await _show(tester, server);
    await _paste(tester, _invite);
    expect(find.byKey(const Key('invite-repeat')), findsNothing);
    await type(tester, 'invite-password', password);
    await tapKey(tester, 'invite-join');
    await type(tester, 'invite-code', '123456');
    await tapKey(tester, 'invite-join');
    expect(server.body('invitations/accept')['code'], '123456');
    expect(find.text('the app'), findsOneWidget);
  });

  testWidgets('an older server joins, and then signs in', (tester) async {
    final server = _Server(old: true);
    await _show(tester, server);
    await _paste(tester, _invite);
    await type(tester, 'invite-password', password);
    await type(tester, 'invite-repeat', password);
    await tapKey(tester, 'invite-join');
    expect(server.body('auth/device')['email'], 'ada@example.com');
    expect(find.text('the app'), findsOneWidget);
  });

  testWidgets('an invitation that single sign-on accepts', (tester) async {
    Map<String, Object?> sso(bool same) => {
      'required': true,
      'organization_name': 'Acme',
      'connection_name': '',
      'protocol': 'oidc',
      'same_organization': same,
    };
    final server = _Server(sso: sso(true));
    await _show(tester, server);
    await _paste(tester, _invite);
    expect(find.byKey(const Key('invite-password')), findsNothing);
    await tapKey(tester, 'invite-sso');
    expect(server.body('auth/sso/discover'), {'email': 'ada@example.com'});
    expect(find.text('the app'), findsOneWidget);
  });

  testWidgets('confirmations, and what is no link of openlog', (tester) async {
    final server = _Server();
    await _show(tester, server);
    await _paste(
      tester,
      'https://apm.example.com/verify-email#token=olv_${'b' * 43}',
    );
    expect(find.byKey(const Key('mail-link-done')), findsOneWidget);
    expect(server.body('auth/verify-email'), {'token': 'olv_${'b' * 43}'});
    Future<void> again(String link, String says) async {
      await type(tester, 'mail-link-text', link);
      await tapKey(tester, 'mail-link-open');
      expect(find.text(says), findsOneWidget, reason: link);
      expect(find.byKey(const Key('mail-link-done')), findsNothing);
    }

    await again(
      'https://example.com/',
      'This is not a link of an openlog invitation or confirmation.',
    );
    await again(
      'oldv_${'c' * 43}',
      'The verification link is invalid or expired.',
    );
    await again(
      'oli_${'d' * 43}',
      'This invitation link is invalid, already used or expired.',
    );
  });

  testWidgets('somebody signed in stays signed in to their server', (
    tester,
  ) async {
    final server = _Server();
    await _show(tester, server);
    await server.session.signIn(
      email: 'ada@example.com',
      password: password,
      deviceName: 'x',
    );
    await tester.pumpAndSettle();
    final context = tester.element(find.text('the app'));
    openMailLink(context, server.session);
    await tester.pumpAndSettle();
    await type(
      tester,
      'mail-link-text',
      'https://evil.example/invite#token=$_invite',
    );
    await tapKey(tester, 'mail-link-open');
    expect(server.bases, isNot(contains('https://evil.example')));
    expect(server.session.stage, SessionStage.signedIn);
    expect(find.textContaining('https://evil.example.'), findsOneWidget);
  });
}
