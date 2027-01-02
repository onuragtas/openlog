// What is scanned and when, on a phone: nothing without the consent, whose
// whole text is on the screen, and a domain with what proves it.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/security.dart';
import 'package:openlog_mobile/src/ui/scanner_setup_screen.dart';

import 'setup_harness.dart';

const _at = '2027-01-01T10:00:00Z';

Map<String, Object?> _target(String id, String kind, {Object? proof}) => {
  'id': id,
  'kind': kind,
  'ref': kind == 'domain' ? 'example.com' : 'h1',
  'name': kind == 'domain' ? 'example.com' : 'web-1',
  'address': kind == 'domain' ? '' : '10.0.0.7',
  'options': kind == 'domain'
      ? {
          'expected_issuers': ["Let's Encrypt"],
          'dkim_selectors': <String>[],
        }
      : <String, Object?>{},
  'enabled': true,
  'interval_days': 7,
  'verified_at': proof == null ? _at : null,
  'verify_method': '',
  'verify_error': proof == null ? '' : 'no TXT record at _openlog.example.com',
  'proof': proof,
  'created_by_email': 'ada@example.com',
  'created_at': _at,
  'scans': [
    {
      'scan': kind == 'domain' ? 'domain' : 'openvas',
      'next_run_at': _at,
      'requested': false,
      'last_finished_at': null,
      'last_complete_at': null,
      'last_status': '',
      'last_error': '',
    },
  ],
};

void main() {
  SetupServer serve({
    int agreed = 0,
    bool elevated = true,
  }) => SetupServer(elevated: elevated, (r) {
    final path = r.url.path.replaceFirst('/api/v1/', '');
    return switch ('${r.method} $path') {
      'GET version' => (
        200,
        {
          'version': '0.1.164',
          'commit': '',
          'date': '',
          'update_check': 'enabled',
        },
      ),
      'GET security/scanner' => (
        200,
        {
          'available': true,
          'consent_version': 2,
          'max_targets': 100,
          'settings': {
            'enabled': agreed > 0,
            'window': {
              'start': '22:00',
              'end': '06:00',
              'days': [1, 2, 3, 4, 5],
              'timezone': 'Europe/Istanbul',
            },
            'max_minutes': 120,
            'min_qod': 70,
            'source_addresses': <String>[],
            'consent_version': agreed,
            'consent_email': agreed > 0 ? 'ada@example.com' : '',
            'consent_at': agreed > 0 ? _at : null,
          },
          'options': null,
          'pending_code': null,
          'scanners': <Object?>[],
        },
      ),
      'GET security/scanner/targets' => (
        200,
        {
          'targets': [
            _target('t1', 'host'),
            _target(
              't2',
              'domain',
              proof: {
                'record_name': '_openlog.example.com',
                'url':
                    'https://example.com/.well-known/openlog-scan-with-a-long-name.txt',
                'value': 'openlog-scan=0123456789abcdef0123456789abcdef',
              },
            ),
          ],
        },
      ),
      'GET security/scanner/candidates' => (
        200,
        {
          'hosts': [
            {
              'host_id': 'h2',
              'host_name': 'db-1',
              'addresses': ['10.0.0.8'],
            },
          ],
          'images': ['ghcr.io/acme/shop:1.4'],
          'networks': [
            {'network': '10.0.4.0/24', 'hosts': 3},
          ],
        },
      ),
      'GET security/scanner/jobs' => (
        200,
        {'jobs': <Object?>[], 'total': 0, 'has_more': false},
      ),
      'POST security/scanner/targets/t2/verify' => (
        409,
        SetupServer.error('failed_precondition', 'the proof was not found'),
      ),
      _ => r.method == 'GET' ? null : (200, <String, Object?>{}),
    };
  });

  Future<void> open(
    WidgetTester tester,
    SetupServer s, {
    Size size = const Size(375, 5000),
    double scale = 1,
    String locale = 'en',
  }) async {
    final c = SecurityScannerController(s.client);
    addTearDown(c.dispose);
    await showSetup(
      tester,
      s,
      ScannerSetupScreen(session: s.session, client: s.client, controller: c),
      size: size,
      textScale: scale,
      locale: locale,
    );
  }

  testWidgets('scanning is switched on with the consent only', (tester) async {
    final s = serve();
    await open(tester, s);
    expect(find.byKey(const Key('scanner-consent')), findsNothing);
    await tapKey(tester, 'scanner-enabled');
    for (final words in [
      'can run commands on the target',
      'thousands of requests',
      'can become slow, or stop',
      'will show the scan',
    ]) {
      expect(find.textContaining(words), findsOneWidget);
    }
    final save = find.byKey(const Key('scanner-settings-save'));
    bool enabled() => tester.widget<FilledButton>(save).onPressed != null;
    expect(enabled(), isFalse);
    await tapKey(tester, 'scanner-agree');
    expect(enabled(), isTrue);
    await type(tester, 'scanner-minutes', '3');
    expect(enabled(), isFalse);
    await type(tester, 'scanner-minutes', '90');
    await tapKey(tester, 'scanner-day-0');
    await type(tester, 'scanner-sources', '10.0.0.5, 10.0.0.6');
    await tapKey(tester, 'scanner-settings-save');
    expect(s.bodyOf('PUT security/scanner/settings'), {
      'enabled': true,
      'window': {
        'start': '22:00',
        'end': '06:00',
        'days': [0, 1, 2, 3, 4, 5],
        'timezone': 'Europe/Istanbul',
      },
      'max_minutes': 90,
      'min_qod': 70,
      'source_addresses': ['10.0.0.5', '10.0.0.6'],
      'consent_version': 2,
    });
  });

  testWidgets('a newer text asks again', (tester) async {
    await open(tester, serve(agreed: 1));
    expect(
      tester
          .widget<SwitchListTile>(find.byKey(const Key('scanner-enabled')))
          .value,
      isFalse,
    );
    await tapKey(tester, 'scanner-enabled');
    expect(find.byKey(const Key('scanner-consent')), findsOneWidget);
  });

  testWidgets('targets are added, edited, switched off, scanned and removed', (
    tester,
  ) async {
    final s = serve(agreed: 2);
    await open(tester, s);
    await tapKey(tester, 'target-add');
    await tapKey(tester, 'target-host');
    await tester.tap(find.text('db-1 · 10.0.0.8').last);
    await tester.pumpAndSettle();
    await tapKey(tester, 'target-save');
    expect(s.bodyOf('POST security/scanner/targets'), {
      'kind': 'host',
      'ref': 'h2',
      'interval_days': 7,
      'address': '10.0.0.8',
    });

    await tapKey(tester, 'target-add');
    await tapKey(tester, 'target-kind');
    await tester.tap(find.text('Private network').last);
    await tester.pumpAndSettle();
    await tapKey(tester, 'target-known-10.0.4.0/24');
    await tapKey(tester, 'target-save');
    expect(s.bodyOf('POST security/scanner/targets')['ref'], '10.0.4.0/24');

    await tapKey(tester, 'target-run-t1');
    expect(s.changes.last, 'POST security/scanner/targets/t1/run');
    await tapKey(tester, 'target-toggle-t1');
    expect(s.bodyOf('PUT security/scanner/targets/t1')['enabled'], isFalse);

    // Editing keeps what the form does not show.
    await tapKey(tester, 'target-edit-t2');
    await type(tester, 'target-days', '14');
    await type(tester, 'target-dkim', 'mail, k1');
    await tapKey(tester, 'target-save');
    expect(s.bodyOf('PUT security/scanner/targets/t2'), {
      'enabled': true,
      'interval_days': 14,
      'options': {
        'expected_issuers': ["Let's Encrypt"],
        'dkim_selectors': ['mail', 'k1'],
      },
    });

    // The proof that is not there is told where it belongs.
    expect(find.textContaining('_openlog.example.com'), findsWidgets);
    await tapKey(tester, 'target-verify-t2');
    expect(
      find.descendant(
        of: find.byKey(const Key('target-t2')),
        matching: find.text('the proof was not found'),
      ),
      findsOneWidget,
    );

    await tapKey(tester, 'target-remove-t1');
    expect(s.changes.last, isNot(startsWith('DELETE')));
    await tapKey(tester, 'security-confirm');
    expect(s.changes.last, 'DELETE security/scanner/targets/t1');
  });

  for (final (scale, locale) in [(1.0, 'en'), (1.3, 'tr')]) {
    testWidgets('it fits a phone in $locale with text at $scale', (
      tester,
    ) async {
      final s = serve();
      await open(
        tester,
        s,
        size: const Size(390, 844),
        scale: scale,
        locale: locale,
      );
      final list = find.byType(Scrollable).first;
      for (final key in [
        'scanner-enabled',
        'scanner-settings-save',
        'target-t2',
      ]) {
        await tester.scrollUntilVisible(
          find.byKey(Key(key)),
          200,
          scrollable: list,
        );
      }
      await tester.scrollUntilVisible(
        find.byKey(const Key('target-add')),
        -200,
        scrollable: list,
      );
      await tapKey(tester, 'target-add');
      expect(jsonEncode(s.changes), '[]');
    });
  }
}
