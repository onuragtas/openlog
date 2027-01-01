// Setting a scanner up on a phone: the code is in the command once, the page
// notices that the scanner came, and a stored token stays with its address.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/security.dart';
import 'package:openlog_mobile/src/ui/scanner_permission_screen.dart';
import 'package:openlog_mobile/src/ui/scanner_setup_screen.dart';

import 'setup_harness.dart';

const _at = '2027-01-01T10:00:00Z';
final _code = 'ole_${'0123456789ab' * 4}';

Map<String, Object?> _item(String id, String name) => {
  'id': id,
  'instance': name,
  'version': '0.1.164',
  'state': '',
  'enrolled': true,
  'key_revoked': false,
  'environment': {'nuclei_rate': '50'},
  'last_seen_at': _at,
  'engines': <Object?>[],
};

void main() {
  late bool connected;
  late bool pending;

  SetupServer serve({bool elevated = true}) {
    connected = false;
    pending = false;
    return SetupServer(elevated: elevated, (r) {
      final path = r.url.path.replaceFirst('/api/v1/', '');
      return switch ((r.method, path)) {
        ('GET', 'version') => (
          200,
          {
            'version': '0.1.164',
            'commit': '',
            'date': '',
            'update_check': 'enabled',
          },
        ),
        ('GET', 'security/scanner') => (
          200,
          {
            'available': true,
            'consent_version': 1,
            'max_targets': 100,
            'settings': null,
            'options': {
              'nuclei_rate': 100,
              'disabled_scans': ['openvas'],
              'ct_url': 'https://crt.sh',
              'secrets_configured': true,
              'github': {
                'api_url': 'https://api.github.com',
                'token_set': true,
                'token_set_at': _at,
                'token_set_by_email': 'ada@example.com',
                'token_unreadable': false,
              },
            },
            'pending_code': pending && !connected
                ? {
                    'id': 'c1',
                    'created_by_email': 'ada@example.com',
                    'expires_at': _at,
                  }
                : null,
            'scanners': [
              _item('s1', 'old-box'),
              if (connected) _item('c1', 'new-box'),
            ],
          },
        ),
        ('GET', 'security/scanner/targets') => (200, {'targets': <Object?>[]}),
        ('GET', 'security/scanner/jobs') => (
          200,
          {'jobs': <Object?>[], 'total': 0, 'has_more': false},
        ),
        ('POST', 'security/scanner/codes') => () {
          pending = true;
          return (
            201,
            {
              'id': 'c1',
              'created_by_email': 'ada@example.com',
              'expires_at': _at,
              'code': _code,
            },
          );
        }(),
        ('DELETE', 'security/scanner/codes/c1') => () {
          pending = false;
          return (204, null);
        }(),
        ('DELETE', 'security/scanner/scanners/s1') => (
          200,
          {'key_revoked': true},
        ),
        ('PUT', 'security/scanner/options') => (200, <String, Object?>{}),
        _ => null,
      };
    });
  }

  Future<void> open(
    WidgetTester tester,
    SetupServer s, {
    String locale = 'en',
  }) async {
    final c = SecurityScannerController(s.client);
    addTearDown(c.dispose);
    await showSetup(
      tester,
      s,
      locale: locale,
      ScannerSetupScreen(session: s.session, client: s.client, controller: c),
    );
  }

  /// The page waits with a turning circle, so there is nothing to settle.
  Future<void> frames(WidgetTester tester) async {
    for (var i = 0; i < 10; i++) {
      await tester.pump(const Duration(milliseconds: 100));
    }
  }

  Future<void> tap(WidgetTester tester, String key) async {
    await tester.ensureVisible(find.byKey(Key(key)));
    await tester.tap(find.byKey(Key(key)));
    await frames(tester);
  }

  String command(WidgetTester tester) => tester
      .widget<SelectableText>(find.byKey(const Key('once-text')).first)
      .data!;

  testWidgets('a code becomes a command, and the scanner is noticed', (
    tester,
  ) async {
    final s = serve(elevated: false);
    await open(tester, s);
    await tap(tester, 'scanner-code-create');
    await type(tester, 'step-up-password', password);
    await tap(tester, 'step-up-confirm');
    expect(command(tester), endsWith('--scanner-code $_code'));
    expect(command(tester), contains('/download/v0.1.164/'));
    await tap(tester, 'scanner-elsewhere');
    await tap(tester, 'scanner-openvas');
    expect(
      command(tester),
      endsWith('--api-url https://apm.example.com --openvas'),
    );
    expect(find.byKey(const Key('once-share')), findsWidgets);

    connected = true;
    await tester.pump(scannerWaiting);
    await frames(tester);
    expect(find.byKey(const Key('scanner-connected')), findsOneWidget);
    expect(find.textContaining(_code), findsNothing);
  });

  testWidgets('a code that is not wanted is discarded', (tester) async {
    final s = serve();
    await open(tester, s);
    await tap(tester, 'scanner-code-create');
    await tap(tester, 'scanner-code-discard');
    expect(s.changes.last, 'DELETE security/scanner/codes/c1');
    expect(find.textContaining(_code), findsNothing);
  });

  testWidgets('removing a scanner asks first', (tester) async {
    final s = serve();
    await open(tester, s);
    await tapKey(tester, 'scanner-remove-s1');
    expect(s.changes, isEmpty);
    await tapKey(tester, 'security-confirm');
    expect(s.changes, ['DELETE security/scanner/scanners/s1']);
  });

  testWidgets('a stored token is not sent to another address', (tester) async {
    final s = serve();
    await open(tester, s);
    expect(find.textContaining('from its environment: 50'), findsOneWidget);
    FilledButton save() =>
        tester.widget(find.byKey(const Key('scanner-options-save')));
    await type(tester, 'scanner-github', 'https://ghe.example.com/api/v3');
    expect(save().onPressed, isNull);
    expect(
      find.textContaining('The stored token is for https://api.github.com'),
      findsOneWidget,
    );
    await type(tester, 'scanner-token', 'github_pat_x');
    await tapKey(tester, 'scan-on-openvas');
    await tapKey(tester, 'scanner-options-save');
    expect(s.bodyOf('PUT security/scanner/options'), {
      'disabled_scans': <Object?>[],
      'nuclei_rate': 100,
      'ct_url': 'https://crt.sh',
      'github_api_url': 'https://ghe.example.com/api/v3',
      'github_token': 'github_pat_x',
    });
  });

  testWidgets('it fits on the smallest phone in Turkish', (tester) async {
    final s = serve();
    await open(tester, s, locale: 'tr');
    await tap(tester, 'scanner-code-create');
    tester.view.physicalSize = const Size(320 * 2, 568 * 2);
    await frames(tester);
    expect(tester.takeException(), isNull);
  });

  testWidgets('an operator allows an organization, with a reason', (
    tester,
  ) async {
    var allowed = false;
    bool? reviewer; // null: a server that does not say it
    final s = SetupServer(elevated: true, (r) {
      if (r.method == 'GET') {
        return (
          200,
          {
            'organizations': [
              {
                'id': 'o9',
                'tenant_id': 'acme',
                'name': 'Acme',
                'created_at': _at,
                'plan_id': 'free',
                'plan_assigned': false,
                'state': 'active',
                'suspended_at': null,
                'suspend_reason': '',
                'trial_plan_id': '',
                'trial_ends_at': null,
                'support_access_until': null,
                'members': 1,
                'active_hosts': 0,
                'ingest_bytes': 0,
                'quota_level': 'ok',
                'last_ingest_at': null,
                'open_flags': 0,
                'scanner_allowed': allowed,
                'reviewer_allowed': ?reviewer,
              },
            ],
            'total': 1,
            'saas_mode': true,
          },
        );
      }
      if (r.url.path.endsWith('-reviewer')) {
        reviewer = r.url.path.endsWith('allow-reviewer');
      } else {
        allowed = r.url.path.endsWith('allow-scanner');
      }
      return (200, <String, Object?>{});
    });
    await showSetup(
      tester,
      s,
      ScannerPermissionScreen(session: s.session, client: s.client),
    );
    expect(find.byKey(const Key('reviewer-permission-o9')), findsNothing);
    await tapKey(tester, 'scanner-permission-o9');
    final confirm = find.byKey(const Key('scanner-permission-confirm'));
    expect(tester.widget<FilledButton>(confirm).onPressed, isNull);
    await type(tester, 'scanner-permission-reason', 'asked for it');
    await tapKey(tester, 'scanner-permission-confirm');
    expect(s.changes, ['POST operator/orgs/o9/allow-scanner']);
    expect(find.text('May scan'), findsOneWidget);
    await tapKey(tester, 'scanner-permission-o9');
    await type(tester, 'scanner-permission-reason', 'left us');
    await tapKey(tester, 'scanner-permission-confirm');
    expect(s.changes.last, 'POST operator/orgs/o9/deny-scanner');

    // The reviewer is a permission of its own, asked for in the same way.
    reviewer = false;
    s.elevated = false;
    await tester.fling(
      find.byKey(const Key('scanner-org-o9')),
      const Offset(0, 900),
      1000,
    );
    await tester.pumpAndSettle();
    await tapKey(tester, 'reviewer-permission-o9');
    expect(find.textContaining('with the account that you'), findsOneWidget);
    await type(tester, 'scanner-permission-reason', 'our own');
    await tapAndBeAsked(tester, 'scanner-permission-confirm');
    await confirmPassword(tester);
    expect(s.changes.last, 'POST operator/orgs/o9/allow-reviewer');
    expect(find.text('May use the reviewer'), findsOneWidget);
    expect(find.text('May scan'), findsNothing);
    await tapKey(tester, 'reviewer-permission-o9');
    expect(find.textContaining('with the account that you'), findsNothing);
    await type(tester, 'scanner-permission-reason', 'left us');
    await tapKey(tester, 'scanner-permission-confirm');
    expect(s.changes.last, 'POST operator/orgs/o9/deny-reviewer');
  });
}
