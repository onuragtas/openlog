// A signed-in admin on a phone, against a server that answers the security
// setup endpoints, for the tests of those screens.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/auth_browser.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';
import 'package:openlog_mobile/src/ui/step_up_sheet.dart';

const password = 'correct horse battery staple';

Map<String, Object?> meJson({
  bool? stepUp = true,
  String? until,
  bool twoFactor = false,
  String role = 'admin',
}) => {
  'auth': 'device',
  'user': {
    'id': 'u1',
    'email': 'ada@example.com',
    'name': 'Ada',
    'email_verified': true,
    'language': 'auto',
  },
  'api_key': null,
  'organization': {'id': 'o1', 'tenant_id': 't1', 'name': 'Org'},
  'role': role,
  'organizations': <Object?>[],
  'csrf_token': null,
  'two_factor': {
    'enabled': twoFactor,
    'available': true,
    'recovery_codes_left': 10,
  },
  if (stepUp != null) 'step_up': {'available': stepUp, 'elevated_until': until},
};

typedef Handler = (int, Object?)? Function(http.Request r);

/// A server that asks a phone to prove itself before the paths in [guarded],
/// as the real one does, and answers the rest from [handler].
class SetupServer {
  SetupServer(
    this.handler, {
    bool? stepUp = true,
    this.elevated = false,
    this.twoFactor = false,
    AuthBrowser browser = openAuthBrowser,
    this.confirmEach = const [],
    this.role = 'admin',
  }) {
    client = OpenlogClient(
      baseUrl: 'https://apm.example.com',
      httpClient: MockClient(_answer),
    );
    session = SessionController(
      store: MemoryTokenStore(),
      openClient: (_) => client,
      browser: browser,
    );
    session.me = Me.fromJson(
      meJson(
        stepUp: stepUp,
        twoFactor: twoFactor,
        until: elevated ? _later : null,
        role: role,
      ),
    );
  }

  static String get _later =>
      DateTime.now().toUtc().add(const Duration(minutes: 9)).toIso8601String();

  final Handler handler;
  bool twoFactor;
  final String role;

  /// "POST api-keys": what takes a proof of its own each time.
  final List<String> confirmEach;

  /// The confirmations that were given and not used yet, by request.
  final _confirmations = <String, String>{};
  bool elevated;
  late final OpenlogClient client;
  late final SessionController session;
  final requests = <http.Request>[];

  /// What was sent to be changed: "PUT /path {body}", without the elevation.
  List<String> get changes => [
    for (final r in requests)
      if (r.method != 'GET' && !r.url.path.endsWith('/elevation'))
        '${r.method} ${r.url.path.replaceFirst('/api/v1/', '')}',
  ];

  Map<String, Object?> bodyOf(String change) =>
      jsonDecode(
            requests
                .lastWhere(
                  (r) =>
                      '${r.method} ${r.url.path.replaceFirst('/api/v1/', '')}' ==
                      change,
                )
                .body,
          )
          as Map<String, Object?>;

  static http.Response _json(int status, Object? body) => http.Response.bytes(
    body == null ? const [] : utf8.encode(jsonEncode(body)),
    status,
  );

  static Map<String, Object?> error(String code, [String message = 'no']) => {
    'error': {'code': code, 'message': message},
  };

  Future<http.Response> _answer(http.Request r) async {
    if (r.url.path.endsWith('/auth/config')) {
      return _json(200, {
        'mode': 'postgres',
        'signup_enabled': false,
        'password_min_length': 8,
        'email_enabled': false,
        'email_verification_required': false,
        'captcha': null,
        'sso_enabled': false,
      });
    }
    requests.add(r);
    if (r.url.path.endsWith('/auth/device/elevation')) {
      if (r.method == 'DELETE') {
        elevated = false;
        return _json(204, null);
      }
      final body = jsonDecode(r.body) as Map<String, Object?>;
      if (body['password'] != password) {
        return _json(403, error('wrong_password'));
      }
      if (twoFactor && body['code'] == null) {
        return _json(403, error('two_factor_code_required'));
      }
      if (twoFactor && body['code'] != '123456') {
        return _json(403, error('two_factor_code_wrong'));
      }
      elevated = true;
      final request = body['request'] as String?;
      if (request != null) _confirmations['olc_$request'] = request;
      return _json(200, {
        'available': true,
        'elevated_until': _later,
        if (request != null) 'confirmation': 'olc_$request',
      });
    }
    final named = '${r.method} ${r.url.path}';
    if (confirmEach.contains(named.replaceFirst('/api/v1/', ''))) {
      final given = _confirmations.remove(r.headers['x-openlog-confirmation']);
      if (given != named) return _json(403, error('confirmation_required'));
      final (status, body) = handler(r) ?? (404, error('not_found'));
      return _json(status, body);
    }
    final open =
        r.method == 'GET' ||
        r.url.path.endsWith('/two-factor/confirm') ||
        r.url.path.contains('/telegram/links/') ||
        r.url.path.endsWith('/security/addresses') ||
        r.url.path.endsWith('/security/settings') ||
        r.url.path.endsWith('/expected/import') ||
        r.url.path.contains('/dmarc/') ||
        r.url.path.endsWith('/users/me/overview') ||
        r.url.path.endsWith('/unblock');
    if (!open && !elevated) return _json(403, error('step_up_required'));
    final (status, body) =
        handler(r) ?? (404, error('not_found', 'no such endpoint'));
    return _json(status, body);
  }
}

/// Shows [page] on a small phone, with the question for the password wired up
/// as the app shell does it.
Future<void> showSetup(
  WidgetTester tester,
  SetupServer server,
  Widget page, {
  String locale = 'en',
  Brightness brightness = Brightness.light,
  Size size = const Size(375, 2400),
  double textScale = 1,
}) async {
  tester.view.physicalSize = size * 2;
  tester.platformDispatcher.textScaleFactorTestValue = textScale;
  addTearDown(tester.platformDispatcher.clearTextScaleFactorTestValue);
  tester.view.devicePixelRatio = 2;
  addTearDown(tester.view.reset);
  await server.session.useServer('https://apm.example.com');
  await tester.pumpWidget(
    MaterialApp(
      localizationsDelegates: L.localizationsDelegates,
      supportedLocales: L.supportedLocales,
      locale: Locale(locale),
      theme: ThemeData(brightness: brightness),
      home: Builder(
        builder: (context) {
          server.client.onStepUp = () => askStepUp(context, server.session);
          return page;
        },
      ),
    ),
  );
  await tester.pumpAndSettle();
}

Future<void> tapKey(WidgetTester tester, String key) async {
  await tester.ensureVisible(find.byKey(Key(key)));
  await tester.pump(); // where it scrolled to
  await tester.tap(find.byKey(Key(key)));
  await tester.pumpAndSettle();
}

/// Taps something that makes the server ask for the password. The button turns
/// while it waits, so there is nothing to settle.
Future<void> tapAndBeAsked(WidgetTester tester, String key) async {
  await tester.ensureVisible(find.byKey(Key(key)));
  await tester.tap(find.byKey(Key(key)));
  for (var i = 0; i < 10; i++) {
    await tester.pump(const Duration(milliseconds: 100));
  }
  expect(find.byKey(const Key('step-up-password')), findsOneWidget);
}

Future<void> type(WidgetTester tester, String key, String text) async {
  await tester.enterText(
    find.descendant(
      of: find.byKey(Key(key)),
      matching: find.byType(EditableText),
    ),
    text,
  );
  await tester.pump();
}

Future<void> confirmPassword(WidgetTester tester) async {
  await type(tester, 'step-up-password', password);
  await tapKey(tester, 'step-up-confirm');
}
