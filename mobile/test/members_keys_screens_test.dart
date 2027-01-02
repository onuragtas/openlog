// Members, invitations and keys on a phone: what is offered to whom, what is
// sent, and that a link or key that is shown once is a whole one.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/keys.dart';
import 'package:openlog_mobile/src/members.dart';
import 'package:openlog_mobile/src/ui/keys_tabs.dart';
import 'package:openlog_mobile/src/ui/members_tab.dart';

import 'setup_harness.dart';

const _at = '2027-01-01T10:00:00.000000000Z';
const _phone = Size(390, 844);

Map<String, Object?> _member(String id, String role, {bool? factor}) => {
  'user_id': id,
  'email': '$id-with-a-rather-long-name@example.com',
  'name': '',
  'role': role,
  'joined_at': _at,
  'two_factor': ?factor,
};

Map<String, Object?> _invitation() => {
  'id': 'i1',
  'email': 'new@example.com',
  'role': 'member',
  'invited_by_email': 'ada@example.com',
  'created_at': _at,
  'expires_at': '2027-02-01T10:00:00.000000000Z',
  'expired': false,
  'last_sent_at': null,
  'send_count': 0,
};

Map<String, Object?> _browserKey() => {
  'id': 'b1',
  'name': 'Shop web',
  'prefix': 'olb_12345678',
  'key': 'olb_${'12345678' * 6}',
  'service_name': 'shop-web',
  'environment': 'production',
  'kind': 'browser',
  'origins': ['https://shop.example.com'],
  'app_ids': <String>[],
  'rate_limit_per_minute': 6000,
  'sample_rate': 0.25,
  'analytics_mode': 'sessions',
  'created_by_email': 'ada@example.com',
  'created_at': _at,
  'updated_at': _at,
  'last_used_at': null,
  'revoked_at': null,
};

Map<String, Object?> _apiKey(String id, String by) => {
  'id': id,
  'name': 'key $id',
  'prefix': 'ola_$id',
  'role': 'viewer',
  'scope': 'read',
  'created_by_user_id': by,
  'created_by_email': '$by@example.com',
  'created_at': _at,
  'last_used_at': null,
  'expires_at': null,
  'revoked_at': null,
};

Map<String, Object?> _licenseKey() => {
  'id': 'l1',
  'name': 'hosts',
  'prefix': 'oll_12345678',
  'custom': true,
  'created_by_email': 'ada@example.com',
  'created_at': _at,
  'last_used_at': null,
  'revoked_at': null,
};

SetupServer _server({String role = 'admin', bool? stepUp = true}) =>
    SetupServer(
      role: role,
      stepUp: stepUp,
      confirmEach: const [
        'DELETE members/u2/two-factor',
        'POST invitations',
        'POST api-keys',
        'POST license-keys',
      ],
      (r) {
        final path = r.url.path.replaceFirst('/api/v1/', '');
        return switch ('${r.method} $path') {
          'GET members' => (
            200,
            {
              'members': [
                _member('u1', role, factor: true),
                _member('u2', 'member', factor: true),
                _member('u3', 'owner', factor: true),
              ],
            },
          ),
          'GET invitations' => (
            200,
            {
              'invitations': [_invitation()],
            },
          ),
          'POST invitations' => (
            201,
            {
              'invitation': _invitation(),
              'token': 'oli_secret',
              'email_sent': false,
            },
          ),
          'GET browser-keys' => (
            200,
            {
              'browser_keys': [_browserKey()],
            },
          ),
          'PUT browser-keys/b1' => (200, {'browser_key': _browserKey()}),
          'GET api-keys' => (
            200,
            {
              'api_keys': [_apiKey('k1', 'u1'), _apiKey('k2', 'u9')],
            },
          ),
          'POST api-keys' => (
            201,
            {'api_key': _apiKey('k3', 'u1'), 'key': 'ola_secret'},
          ),
          'GET license-keys' => (
            200,
            {
              'license_keys': [_licenseKey()],
            },
          ),
          'POST license-keys' => (201, {'license_key': _licenseKey()}),
          _ => (204, null),
        };
      },
    );

void main() {
  Future<MembersController> members(
    WidgetTester tester,
    SetupServer s, {
    Size size = const Size(375, 2400),
    double scale = 1,
  }) async {
    final c = MembersController(s.client);
    addTearDown(c.dispose);
    await showSetup(
      tester,
      s,
      Scaffold(
        body: MembersTab(session: s.session, members: c),
      ),
      size: size,
      textScale: scale,
    );
    await c.load();
    await tester.pumpAndSettle();
    return c;
  }

  testWidgets('the second factor of a member is reset, not of an owner', (
    tester,
  ) async {
    final s = _server();
    await members(tester, s);
    expect(find.byKey(const Key('member-two-factor-reset-u1')), findsNothing);
    expect(find.byKey(const Key('member-two-factor-reset-u3')), findsNothing);
    expect(find.byKey(const Key('member-remove-u3')), findsNothing);
    await tapKey(tester, 'member-two-factor-reset-u2');
    await tapAndBeAsked(tester, 'security-confirm');
    await confirmPassword(tester);
    expect(s.changes.last, 'DELETE members/u2/two-factor');
  });

  testWidgets('an invitation gives a link that a browser opens', (
    tester,
  ) async {
    final s = _server();
    await members(tester, s);
    await type(tester, 'invite-email', 'new@example.com');
    await tapAndBeAsked(tester, 'invite-send');
    await confirmPassword(tester);
    expect(
      find.text('https://apm.example.com/invite#token=oli_secret'),
      findsOneWidget,
    );
    expect(s.bodyOf('POST invitations'), {
      'email': 'new@example.com',
      'role': 'member',
    });
    await tapKey(tester, 'once-close');
    expect(find.textContaining('oli_secret'), findsNothing);

    await tapKey(tester, 'invitation-revoke-i1');
    await tapKey(tester, 'security-confirm');
    expect(s.changes.last, 'DELETE invitations/i1');
  });

  testWidgets('without a password nothing is offered, and it says why', (
    tester,
  ) async {
    await members(tester, _server(stepUp: false));
    expect(find.byKey(const Key('step-up-note')), findsOneWidget);
    expect(find.byKey(const Key('invite-send')), findsNothing);
    expect(find.byKey(const Key('member-role-u2')), findsNothing);
  });

  Future<void> keys(
    WidgetTester tester,
    SetupServer s,
    Widget Function() page,
    KeysController<Object?> c, {
    Size size = const Size(375, 2400),
    double scale = 1,
  }) async {
    addTearDown(c.dispose);
    await showSetup(
      tester,
      s,
      Scaffold(body: page()),
      size: size,
      textScale: scale,
    );
    await c.load();
    await tester.pumpAndSettle();
  }

  testWidgets('a browser key is edited as a whole', (tester) async {
    final s = _server(stepUp: true)..elevated = true;
    final c = BrowserKeysController(s.client);
    await keys(
      tester,
      s,
      () => BrowserKeysTab(session: s.session, controller: c),
      c,
    );
    expect(find.text('olb_${'12345678' * 6}'), findsOneWidget);
    await tapKey(tester, 'key-edit-olb_12345678');
    final save = find.byKey(const Key('browser-key-save'));
    expect(tester.widget<FilledButton>(save).onPressed, isNull);
    await type(tester, 'browser-key-rate', '5');
    expect(tester.widget<FilledButton>(save).onPressed, isNull);
    await type(tester, 'browser-key-rate', '120');

    // Leaving loses it, and says so.
    await tester.binding.handlePopRoute();
    await tester.pumpAndSettle();
    expect(find.text('Leave without saving?'), findsOneWidget);
    await tester.tap(find.byKey(const Key('unsaved-stay')));
    await tester.pumpAndSettle();

    await tapKey(tester, 'browser-key-save');
    expect(s.bodyOf('PUT browser-keys/b1'), {
      'name': 'Shop web',
      'service_name': 'shop-web',
      'environment': 'production',
      'kind': 'browser',
      'origins': ['https://shop.example.com'],
      'rate_limit_per_minute': 120,
      'sample_rate': 0.25,
      'analytics_mode': 'sessions',
    });
    expect(find.byKey(const Key('browser-key-save')), findsNothing);
  });

  testWidgets('an API key ends in 90 days unless somebody says otherwise', (
    tester,
  ) async {
    final s = _server(role: 'member');
    final c = ApiKeysController(s.client);
    await keys(
      tester,
      s,
      () => ApiKeysTab(session: s.session, controller: c),
      c,
    );
    // A member revokes their own keys only.
    expect(find.byKey(const Key('key-revoke-ola_k1')), findsOneWidget);
    expect(find.byKey(const Key('key-revoke-ola_k2')), findsNothing);
    await type(tester, 'api-key-name', 'script');
    await tapAndBeAsked(tester, 'api-key-create');
    await confirmPassword(tester);
    final body = s.bodyOf('POST api-keys');
    final ends = DateTime.parse(body['expires_at']! as String);
    expect(ends.difference(DateTime.now()).inDays, inInclusiveRange(89, 90));
    expect(find.text('ola_secret'), findsOneWidget);
  });

  testWidgets('a license key can have a value of one\'s own', (tester) async {
    final s = _server();
    final c = LicenseKeysController(s.client);
    await keys(
      tester,
      s,
      () => LicenseKeysTab(session: s.session, controller: c),
      c,
    );
    await type(tester, 'license-key-name', 'imported');
    await tapKey(tester, 'license-key-own');
    await type(tester, 'license-key-value', 'too short');
    final create = find.byKey(const Key('license-key-create'));
    expect(tester.widget<FilledButton>(create).onPressed, isNull);
    await type(tester, 'license-key-value', 'my-own-key-0123456789');
    await tapAndBeAsked(tester, 'license-key-create');
    await confirmPassword(tester);
    expect(s.bodyOf('POST license-keys'), {
      'name': 'imported',
      'key': 'my-own-key-0123456789',
    });
    expect(find.byKey(const Key('once-text')), findsNothing);
  });

  for (final scale in [1.0, 1.3]) {
    testWidgets('everything fits a phone with text at $scale', (tester) async {
      final s = _server(role: 'owner')..elevated = true;
      await members(tester, s, size: _phone, scale: scale);
      for (final (c, page) in <(KeysController<Object?>, Widget Function())>[
        () {
          final c = BrowserKeysController(s.client);
          return (c, () => BrowserKeysTab(session: s.session, controller: c));
        }(),
        () {
          final c = ApiKeysController(s.client);
          return (c, () => ApiKeysTab(session: s.session, controller: c));
        }(),
        () {
          final c = LicenseKeysController(s.client);
          return (c, () => LicenseKeysTab(session: s.session, controller: c));
        }(),
      ]) {
        await keys(tester, s, page, c, size: _phone, scale: scale);
        await tester.drag(find.byType(ListView).first, const Offset(0, -900));
        await tester.pumpAndSettle();
      }
      final c = BrowserKeysController(s.client);
      addTearDown(c.dispose);
      await showSetup(
        tester,
        s,
        BrowserKeyFormScreen(session: s.session, controller: c),
        size: _phone,
        textScale: scale,
      );
      await tester.ensureVisible(find.byKey(const Key('browser-key-save')));
      await tester.pumpAndSettle();
    });
  }
}
