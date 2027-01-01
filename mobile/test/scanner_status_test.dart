// openlog-scanner on the phone: its state, why a run is not complete, stopping
// one, and that what a host logged stays text.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/security.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';
import 'package:openlog_mobile/src/ui/security_section.dart';

import 'security_data.dart';

(Sections, List<http.Request>) answering(Map<String, (int, Object?)> answers) {
  final requests = <http.Request>[];
  final sections = Sections(
    client: OpenlogClient(
      baseUrl: 'http://openlog.test',
      httpClient: MockClient((r) async {
        requests.add(r);
        final (status, body) =
            answers[r.url.path.replaceFirst('/api/v1/security/', '')] ??
            (
              404,
              {
                'error': {'code': 'not_found', 'message': 'no such endpoint'},
              },
            );
        return http.Response.bytes(utf8.encode(jsonEncode(body)), status);
      }),
    ),
  );
  addTearDown(sections.dispose);
  return (sections, requests);
}

Future<void> showScans(WidgetTester tester, Sections sections) async {
  await tester.binding.setSurfaceSize(const Size(420, 2400));
  addTearDown(() => tester.binding.setSurfaceSize(null));
  await tester.pumpWidget(
    MaterialApp(
      localizationsDelegates: L.localizationsDelegates,
      supportedLocales: L.supportedLocales,
      locale: const Locale('en'),
      home: Scaffold(
        body: SecuritySection(
          session: SessionController(store: MemoryTokenStore()),
          sections: sections,
          active: true,
          onTab: (_) {},
        ),
      ),
    ),
  );
  await tester.pumpAndSettle();
  // On a phone the tab bar has to be pushed aside first.
  await tester.ensureVisible(find.byKey(const Key('security-tab-scans')));
  await tester.pumpAndSettle();
  await tester.ensureVisible(find.byKey(const Key('security-tab-scans')));
  await tester.pumpAndSettle();
  await tester.tap(find.byKey(const Key('security-tab-scans')));
  await tester.pumpAndSettle();
}

Map<String, (int, Object?)> all({Object? status, List<Object?>? jobs}) => {
  'findings': (200, findingPage([])),
  'scans': (200, {'scans': <Object?>[]}),
  'scanner': (200, status ?? scannerStatus()),
  'scanner/targets': (
    200,
    {
      'targets': [scanTarget('t1')],
    },
  ),
  'scanner/jobs': (
    200,
    {
      'jobs': jobs ?? [scanJob('j1', suppressed: 2)],
      'total': 1,
      'has_more': false,
    },
  ),
  'scanner/jobs/j1/cancel': (200, null),
  'scanner/jobs/j1/suppressed': (
    200,
    {
      'events': [
        {
          'rule_id': 'acme.ssh',
          'host_id': 'h1',
          'source_address': '10.0.0.5',
          'at': '2026-12-01T10:00:00Z',
          'text': '[link](https://evil.example) <b>x</b>',
        },
      ],
    },
  ),
};

void main() {
  testWidgets('shows the scanner, its targets and its runs', (tester) async {
    final (sections, _) = answering(
      all(
        jobs: [
          scanJob('j1'),
          scanJob('j2', status: 'partial', error: 'io pressure is 64%'),
        ],
      ),
    );
    await showScans(tester, sections);
    expect(find.text('Silent'), findsOneWidget); // last seen in 2026
    expect(find.text('Not ready: OpenVAS'), findsOneWidget);
    expect(find.text('Domain not proven'), findsOneWidget);
    expect(find.text('Running, 40%'), findsOneWidget);
    expect(find.text('io pressure is 64%'), findsOneWidget);
    expect(find.text('Scans between 01:00 and 06:00 (UTC)'), findsOneWidget);
  });

  testWidgets('says that a scan cannot start without its engine', (
    tester,
  ) async {
    final status = scannerStatus();
    final scanner =
        (status['scanners']! as List).single as Map<String, Object?>;
    scanner['last_seen_at'] = DateTime.now().toUtc().toIso8601String();
    final target = scanTarget('t1')..['verified_at'] = '2026-12-01T10:00:00Z';
    final answers = all(status: status);
    answers['scanner/targets'] = (
      200,
      {
        'targets': [target],
      },
    );
    final (sections, _) = answering(answers);
    await showScans(tester, sections);
    expect(
      find.textContaining('no connected scanner can do this'),
      findsWidgets,
    );
  });

  test('a scan waits for an engine only while a scanner says what it can', () {
    final now = DateTime.utc(2027, 1, 1, 12);
    SecurityScanner with_(List<Map<String, Object?>> engines, String seen) {
      final status = scannerStatus();
      (status['scanners']! as List).single as Map<String, Object?>
        ..['engines'] = engines
        ..['last_seen_at'] = seen;
      return SecurityScanner.fromJson(status);
    }

    Map<String, Object?> engine(String scan, {bool ready = true}) => {
      'scan': scan,
      'name': scan,
      'version': '1',
      'feed': '',
      'ready': ready,
      'error': '',
    };
    const seen = '2027-01-01T11:59:30Z';
    bool none(SecurityScanner s) => scanHasNoEngine('openvas', s, now: now);
    expect(none(with_([engine('nuclei')], seen)), isTrue);
    expect(none(with_([engine('openvas', ready: false)], seen)), isTrue);
    expect(none(with_([engine('openvas')], seen)), isFalse);
    expect(none(with_([], seen)), isFalse);
    expect(none(with_([engine('nuclei')], '2027-01-01T11:00:00Z')), isFalse);
  });

  testWidgets('shows what was set up in the web console', (tester) async {
    final status = scannerStatus();
    final old = (status['scanners']! as List).single as Map<String, Object?>;
    status['options'] = {
      'nuclei_rate': 30,
      'disabled_scans': ['trivy'],
      'ct_url': 'off',
      'secrets_configured': true,
      'github': {
        'api_url': 'https://api.github.com',
        'token_set': true,
        'token_set_at': '2026-12-01T10:00:00Z',
        'token_set_by_email': 'owner@example.com',
        'token_unreadable': false,
      },
    };
    status['pending_code'] = {
      'id': 'c1',
      'created_by_email': 'owner@example.com',
      'expires_at': '2026-12-01T10:30:00Z',
    };
    status['scanners'] = [
      {
        ...old,
        'key_revoked': true,
        'environment': {'nuclei_rate': '10', 'github_token': ''},
      },
      {
        ...old,
        'instance': 'new',
        'engines': <Object?>[],
        'enrolled': true,
        'last_seen_at': DateTime.now().toUtc().toIso8601String(),
      },
    ];
    final (sections, _) = answering(all(status: status));
    await showScans(tester, sections);
    expect(find.text('Key revoked'), findsOneWidget);
    expect(find.text('Starting'), findsOneWidget);
    expect(find.textContaining('nuclei_rate = 10, github_token'), findsOne);
    expect(find.textContaining('Switched off: Image packages'), findsOneWidget);
    expect(
      find.text('GitHub token stored by owner@example.com'),
      findsOneWidget,
    );
    expect(find.textContaining('A code for a new scanner'), findsOneWidget);
  });

  testWidgets('stops a run after asking', (tester) async {
    final (sections, requests) = answering(all());
    await showScans(tester, sections);
    await tester.tap(find.byKey(const Key('scan-stop-j1')));
    await tester.pumpAndSettle();
    expect(requests.where((r) => r.method == 'POST'), isEmpty);
    await tester.tap(find.byKey(const Key('scan-stop-confirm')));
    await tester.pumpAndSettle();
    expect(
      requests.where((r) => r.method == 'POST').single.url.path,
      '/api/v1/security/scanner/jobs/j1/cancel',
    );
  });

  testWidgets('shows what was not reported as it was written', (tester) async {
    final (sections, _) = answering(all());
    await showScans(tester, sections);
    await tester.tap(find.byKey(const Key('scan-suppressed-j1')));
    await tester.pumpAndSettle();
    expect(find.text('[link](https://evil.example) <b>x</b>'), findsOneWidget);
  });

  testWidgets('says nothing on an older server or where it is not offered', (
    tester,
  ) async {
    for (final answers in [
      {
        for (final e in all().entries)
          if (!e.key.startsWith('scanner')) e.key: e.value,
      },
      all(status: scannerStatus(available: false)),
    ]) {
      final (sections, _) = answering(answers);
      await showScans(tester, sections);
      expect(find.byKey(const Key('scanner-status')), findsNothing);
      expect(find.textContaining('Latest run per scanner'), findsOneWidget);
      await tester.pumpWidget(const SizedBox());
    }
  });

  test('a scanner is silent after ten minutes, as on the web', () {
    final now = DateTime.utc(2027, 1, 1, 12);
    expect(scannerIsAway(DateTime.utc(2027, 1, 1, 11, 51), now: now), isFalse);
    expect(scannerIsAway(DateTime.utc(2027, 1, 1, 11, 49), now: now), isTrue);
  });
}
