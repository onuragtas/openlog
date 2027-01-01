// Firewalls and blocking on a phone: a secret goes in and never comes out, the
// address of a list is shown once, and what hurts asks first.

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/security_setup.dart';
import 'package:openlog_mobile/src/ui/block_form_screen.dart';
import 'package:openlog_mobile/src/ui/firewalls_screen.dart';

import 'setup_harness.dart';

const _feedUrl =
    'https://apm.example.com/api/v1/public/blocklists/olb_0123456789';

Map<String, Object?> firewall(
  String id,
  String kind, {
  int active = 0,
  bool token = true,
  String? feedUrl,
}) => {
  'id': id,
  'kind': kind,
  'name': kind == 'feed' ? 'Edge list' : 'Office pfSense',
  'enabled': true,
  'url': kind == 'pfsense' ? 'https://fw.example.com' : '',
  'alias': kind == 'pfsense' ? 'openlog_block' : '',
  'ca_certificate': '',
  'account_id': '',
  'list': '',
  'fetch_minutes': 60,
  'key_set': kind != 'feed',
  'key_set_at': null,
  'key_set_by_email': 'ada@example.com',
  'key_unreadable': false,
  'token_set': token,
  'token_set_at': null,
  'last_fetch_at': null,
  'last_fetch_address': '',
  'last_ok_at': null,
  'last_error': '',
  'failing_since': null,
  'active': active,
  'removing': 0,
  'feed_url': ?feedUrl,
};

Map<String, Object?> firewallList(
  List<Map<String, Object?>> firewalls, {
  List<String> protected = const ['192.0.2.0/28'],
}) => {
  'firewalls': firewalls,
  'protected': protected,
  'secrets_configured': true,
  'max_firewalls': 10,
  'max_active_blocks': 500,
  'max_duration_hours': 168,
  'default_duration_hours': 24,
  'has_password': true,
};

void main() {
  SetupServer serve({
    int active = 0,
    bool elevated = true,
    Map<String, Object?>? check,
    bool none = false,
  }) => SetupServer(elevated: elevated, (r) {
    final path = r.url.path.replaceFirst('/api/v1/security/', '');
    return switch ((r.method, path)) {
      ('GET', 'firewalls') => (
        200,
        firewallList(
          none
              ? const []
              : [
                  firewall('f1', 'feed'),
                  firewall('f2', 'pfsense', active: active),
                ],
        ),
      ),
      ('POST', 'firewalls') => (201, firewall('f3', 'feed', feedUrl: _feedUrl)),
      ('PUT', 'firewalls/protected') => (200, {'protected': <Object?>[]}),
      ('PUT', _) => (200, firewall('f2', 'pfsense')),
      ('POST', 'firewalls/f1/token') => (
        201,
        firewall('f1', 'feed', feedUrl: _feedUrl),
      ),
      ('POST', 'firewalls/f2/check') => (
        200,
        {'ok': false, 'error': 'the alias does not exist'},
      ),
      ('DELETE', 'firewalls/f2') => (
        200,
        {
          'left_behind': active > 0 ? ['203.0.113.9'] : <Object?>[],
        },
      ),
      ('POST', 'blocks/check') => (
        200,
        check ??
            {
              'address': '203.0.113.9',
              'allowed': true,
              'code': '',
              'detail': '',
              'message': '',
            },
      ),
      ('POST', 'blocks') => (201, <String, Object?>{}),
      _ => null,
    };
  });

  FirewallsScreen page(SetupServer s) => FirewallsScreen(
    session: s.session,
    controller: FirewallsController(s.client),
  );

  testWidgets('a list is added, and its address is shown once', (tester) async {
    final s = serve(elevated: false);
    await showSetup(tester, s, page(s));
    tester.view.physicalSize = const Size(375 * 2, 667 * 2);
    await tester.pumpAndSettle();
    await tester.scrollUntilVisible(
      find.byKey(const Key('firewall-add-feed')),
      200,
    );
    await tapKey(tester, 'firewall-add-feed');
    await type(tester, 'firewall-name', 'Edge');
    await tapAndBeAsked(tester, 'firewall-save');
    await confirmPassword(tester);
    expect(find.text(_feedUrl).hitTestable(), findsOneWidget);
    final sent = s.bodyOf('POST security/firewalls');
    expect(sent, {
      'kind': 'feed',
      'name': 'Edge',
      'enabled': true,
      'fetch_minutes': 60,
    });
    await tapKey(tester, 'once-close');
    expect(find.text(_feedUrl), findsNothing);
  });

  testWidgets('a stored key is not shown, and an empty field keeps it', (
    tester,
  ) async {
    final s = serve();
    await showSetup(tester, s, page(s));
    await tapKey(tester, 'firewall-edit-f2');
    final key = tester.widget<EditableText>(
      find.descendant(
        of: find.byKey(const Key('firewall-key')),
        matching: find.byType(EditableText),
      ),
    );
    expect(key.obscureText, isTrue);
    expect(key.controller.text, isEmpty);
    expect(key.enableSuggestions, isFalse);
    expect(find.text('Stored. Leave empty to keep it.'), findsOneWidget);
    await tapKey(tester, 'firewall-save');
    expect(s.bodyOf('PUT security/firewalls/f2'), {
      'kind': 'pfsense',
      'name': 'Office pfSense',
      'enabled': true,
      'fetch_minutes': 60,
      'api_key': '',
      'url': 'https://fw.example.com',
      'alias': 'openlog_block',
      'ca_certificate': '',
    });
  });

  testWidgets('a new pfSense cannot be saved without its key', (tester) async {
    final s = serve();
    await showSetup(tester, s, page(s));
    await tapKey(tester, 'firewall-add-pfsense');
    await type(tester, 'firewall-name', 'Office');
    await type(tester, 'firewall-url', 'https://fw.example.com');
    FilledButton save() =>
        tester.widget(find.byKey(const Key('firewall-save')));
    expect(save().onPressed, isNull);
    await type(tester, 'firewall-key', 'a-key-of-pfsense');
    expect(save().onPressed, isNotNull);
  });

  testWidgets('the connection is tried, and the answer is the server\'s', (
    tester,
  ) async {
    final s = serve();
    await showSetup(tester, s, page(s));
    await tapKey(tester, 'firewall-check-f2');
    expect(find.text('the alias does not exist'), findsOneWidget);
  });

  testWidgets('removing asks, and says what stays blocked there', (
    tester,
  ) async {
    final s = serve(active: 1);
    await showSetup(tester, s, page(s));
    await tapKey(tester, 'firewall-remove-f2');
    expect(s.changes, isEmpty);
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();
    expect(s.changes, isEmpty);
    await tapKey(tester, 'firewall-remove-f2');
    await tapKey(tester, 'security-confirm');
    expect(s.changes, ['DELETE security/firewalls/f2']);
    expect(
      s.requests.lastWhere((r) => r.method == 'DELETE').url.query,
      'force=true',
    );
    expect(find.textContaining('203.0.113.9'), findsOneWidget);
  });

  testWidgets('a new address and the end of one ask first', (tester) async {
    final s = serve();
    await showSetup(tester, s, page(s));
    await tapKey(tester, 'firewall-token-f1');
    expect(s.changes, isEmpty);
    await tapKey(tester, 'security-confirm');
    expect(find.text(_feedUrl), findsOneWidget);
    await tapKey(tester, 'firewall-revoke-f1');
    expect(s.changes, ['POST security/firewalls/f1/token']);
  });

  testWidgets('taking an address off the protected list asks', (tester) async {
    final s = serve();
    await showSetup(tester, s, page(s));
    await tapKey(tester, 'firewalls-protected');
    await type(tester, 'protected-list', '198.51.100.7, 198.51.100.8');
    await tapKey(tester, 'protected-save');
    expect(s.changes, isEmpty);
    await tapKey(tester, 'security-confirm');
    expect(s.bodyOf('PUT security/firewalls/protected'), {
      'protected': ['198.51.100.7', '198.51.100.8'],
    });
  });

  for (final stepUp in [null, false]) {
    testWidgets('step_up $stepUp: to read, not to change', (tester) async {
      final s = SetupServer(
        stepUp: stepUp,
        (r) => (200, firewallList([firewall('f1', 'feed')])),
      );
      await showSetup(tester, s, page(s));
      expect(find.text('Edge list'), findsOneWidget);
      expect(find.byKey(const Key('step-up-note')), findsOneWidget);
      expect(find.byKey(const Key('firewall-add-feed')), findsNothing);
      expect(find.byKey(const Key('firewall-edit-f1')), findsNothing);
    });
  }

  group('blocking', () {
    BlockFormScreen form(SetupServer s, {List<String> addresses = const []}) =>
        BlockFormScreen(
          session: s.session,
          client: s.client,
          addresses: addresses,
          reason: addresses.isEmpty ? '' : 'Password login as root',
          findingId: addresses.isEmpty ? '' : 'x1',
        );

    testWidgets('an address of a finding is blocked after the password', (
      tester,
    ) async {
      final s = serve(elevated: false);
      await showSetup(tester, s, form(s, addresses: ['203.0.113.9']));
      // A question about an address is not worth a password.
      expect(s.changes, isEmpty);
      await tapKey(tester, 'block-at-f2');
      await tapAndBeAsked(tester, 'block-submit');
      await confirmPassword(tester);
      final sent = s.bodyOf('POST security/blocks');
      expect(sent, {
        'address': '203.0.113.9',
        'reason': 'Password login as root',
        'duration_hours': 24,
        'firewall_ids': ['f1'],
        'finding_id': 'x1',
      });
      // The password went to the step-up and nowhere else.
      expect(
        s.requests
            .where((r) => r.body.contains(password))
            .map((r) => r.url.path),
        ['/api/v1/auth/device/elevation'],
      );
    });

    testWidgets('a refused address says why before the rest is filled in', (
      tester,
    ) async {
      final s = serve(
        check: {
          'address': '192.0.2.7',
          'allowed': false,
          'code': 'own_host',
          'detail': 'web-1',
          'message': 'server words',
        },
      );
      await showSetup(tester, s, form(s));
      await type(tester, 'block-address', '192.0.2.7');
      await tester.tap(
        find.descendant(
          of: find.byKey(const Key('block-reason')),
          matching: find.byType(EditableText),
        ),
      );
      await tester.pumpAndSettle();
      expect(
        find.text('This address belongs to one of your hosts. (web-1)'),
        findsOneWidget,
      );
      expect(
        tester
            .widget<FilledButton>(find.byKey(const Key('block-submit')))
            .onPressed,
        isNull,
      );
    });

    testWidgets('address, reason and firewall are needed', (tester) async {
      final s = serve();
      await showSetup(tester, s, form(s));
      await tapKey(tester, 'block-at-f1');
      await tapKey(tester, 'block-at-f2');
      await tapKey(tester, 'block-submit');
      expect(find.text('Required.'), findsNWidgets(3));
      expect(s.changes, isEmpty);
    });

    testWidgets('without a firewall it leads to setting one up', (
      tester,
    ) async {
      final s = serve(none: true);
      await showSetup(tester, s, form(s));
      expect(find.byKey(const Key('no-firewall')), findsOneWidget);
      await tapKey(tester, 'block-set-up');
      expect(find.byType(FirewallsScreen), findsOneWidget);
    });
  });

  testWidgets('both languages fit on the smallest phone', (tester) async {
    for (final locale in ['en', 'tr']) {
      final s = serve(active: 2);
      await showSetup(tester, s, page(s), locale: locale);
      tester.view.physicalSize = const Size(320 * 2, 568 * 2);
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      await tester.pumpWidget(const SizedBox());
    }
  });
}
