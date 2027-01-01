// Signing in with a second factor, as a phone does it: two requests, and a
// screen in between.
import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';

import 'fake_server.dart';

Map<String, Object?> _me() => {
  'auth': 'device',
  'user': {
    'id': 'u1',
    'email': 'owner@example.com',
    'name': '',
    'email_verified': true,
    'language': 'auto',
  },
  'api_key': null,
  'organization': {
    'id': 'o1',
    'tenant_id': 't1',
    'name': 'Org',
    'role': 'owner',
  },
  'role': 'owner',
  'organizations': [
    {'id': 'o1', 'tenant_id': 't1', 'name': 'Org', 'role': 'owner'},
  ],
  'csrf_token': null,
};

/// A server whose only account has a second factor; 123456 is the right code.
Future<FakeServer> _server({int tries = 5}) {
  var left = tries;
  return FakeServer.start((req, seen) {
    void refuse(String code, [Map<String, Object?> more = const {}]) =>
        writeJson(req, 401, {
          'error': {'code': code, 'message': code, ...more},
        });
    switch (seen.path) {
      case '/api/v1/auth/config':
        writeJson(req, 200, {
          'mode': 'postgres',
          'signup_enabled': false,
          'password_min_length': 8,
          'email_enabled': false,
          'email_verification_required': false,
          'captcha': null,
        });
      case '/api/v1/auth/device':
        refuse('two_factor_required', {'pending_token': 'olq_1'});
      case '/api/v1/auth/device/code':
        final body = jsonDecode(seen.body) as Map<String, Object?>;
        if (left-- <= 0 || body['pending_token'] != 'olq_1') {
          refuse('unauthenticated');
        } else if (body['code'] != '123456') {
          refuse('two_factor_code_wrong');
        } else {
          writeJson(req, 201, {
            'token': 'olm_x',
            'session_id': 's1',
            'expires_at': '2027-04-05T10:00:00.000000000Z',
            'me': _me(),
          });
        }
      default:
        req.response.statusCode = HttpStatus.notFound;
    }
  });
}

SessionController _controller(TokenStore store) => SessionController(
  store: store,
  openClient: (baseUrl) =>
      OpenlogClient(baseUrl: baseUrl, timeout: const Duration(seconds: 5)),
);

void main() {
  test('a code follows the password, and only then is there a token', () async {
    final server = await _server();
    addTearDown(server.stop);
    final store = MemoryTokenStore();
    final c = _controller(store);
    addTearDown(c.dispose);
    await c.useServer(server.baseUrl);

    await c.signIn(
      email: 'owner@example.com',
      password: 'pw',
      deviceName: 'phone',
    );
    expect(c.pendingToken, 'olq_1');
    expect(c.failure, isNull);
    expect(c.stage, SessionStage.needsSignIn);
    expect(await store.read(), isNull);

    await c.signInCode('000000');
    expect(c.failure!.kind, 'wrongCode');
    expect(c.pendingToken, 'olq_1');

    await c.signInCode('123456');
    expect(c.failure, isNull);
    expect(c.stage, SessionStage.signedIn);
    expect(c.pendingToken, isNull);
    expect((await store.read())!.token, 'olm_x');
  });

  test('a sign-in that is over asks for the password again', () async {
    final server = await _server(tries: 0);
    addTearDown(server.stop);
    final c = _controller(MemoryTokenStore());
    addTearDown(c.dispose);
    await c.useServer(server.baseUrl);
    await c.signIn(email: 'a@example.com', password: 'pw', deviceName: 'phone');
    await c.signInCode('123456');
    expect(c.pendingToken, isNull);
    expect(c.failure!.kind, 'codeExpired');
  });
}
