// The vulnerabilities as work: what to do is on top with a command to copy,
// what waits is a number, "nothing to do" is only said when somebody looked,
// and an older server still shows its CVEs.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';
import 'package:openlog_mobile/src/ui/vuln_work.dart';

Map<String, Object?> work(String id, String action, String package) => {
  'id': id,
  'action': action,
  'reason': 'critical',
  'package': package,
  'ecosystem': 'Ubuntu:24.04',
  'version_from': '1',
  'version_to': '2',
  'subscription': '',
  'hosts': 3,
  'host_names': ['db-1', 'web-1', 'web-2'],
  'host_id': '',
  'vulnerabilities': 11,
  'critical': 1,
  'high': 0,
  'exploited': 0,
  'running': 'unknown',
  'exposed': 'unknown',
  'first_seen': '2026-12-01T10:00:00Z',
  'commands': ['sudo apt-get install --only-upgrade $package'],
};

Map<String, Object?> page(List<Object?> rows, {int notCovered = 0}) => {
  'work': rows,
  'total': rows.length,
  'has_more': false,
  'waiting': {
    'no_fix': {'work': 2, 'vulnerabilities': 14210},
    'subscription': {'work': 0, 'vulnerabilities': 0},
    'old_kernels': {'work': 1, 'vulnerabilities': 980},
    'low': {'work': 0, 'vulnerabilities': 0},
  },
  'coverage': {
    'covered': 4,
    'partial': 0,
    'not_covered': notCovered,
    'gaps': <Object>[],
  },
};

const catalog = {
  'vulnerabilities': 10,
  'affected_ranges': 10,
  'ecosystems': 1,
  'last_synced_at': '2027-01-01T06:00:00Z',
  'sources': <Object>[],
};

void main() {
  Future<List<Uri>> open(
    WidgetTester tester,
    (int, Object?) Function(Uri u) answer,
  ) async {
    final asked = <Uri>[];
    final client = OpenlogClient(
      baseUrl: 'http://openlog.test',
      httpClient: MockClient((r) async {
        asked.add(r.url);
        final (status, body) = r.url.path.endsWith('/catalog/status')
            ? (200, catalog)
            : answer(r.url);
        return http.Response.bytes(utf8.encode(jsonEncode(body)), status);
      }),
    );
    final session = SessionController(store: MemoryTokenStore());
    await tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: L.localizationsDelegates,
        supportedLocales: L.supportedLocales,
        home: Scaffold(
          body: VulnWorkBody(
            session: session,
            sections: Sections(client: client),
            active: true,
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    return asked;
  }

  testWidgets('a row says what to do and opens its command', (tester) async {
    await open(
      tester,
      (u) => u.path.endsWith('/work')
          ? (
              200,
              u.queryParameters['waiting'] == 'old_kernels'
                  ? page([work('old', 'remove_kernel', 'kernel')])
                  : page([
                      work('a', 'update', 'openssl'),
                      work('b', 'reboot', 'kernel'),
                    ], notCovered: 1),
            )
          : (
              200,
              {
                'work': work('a', 'update', 'openssl'),
                'hosts': [
                  {
                    'host_id': 'h1',
                    'host_name': 'db-1',
                    'version': '1',
                    'fixed_in': '2',
                    'vulnerabilities': 11,
                    'running': 'yes',
                    'exposed': 'yes',
                    'evidence': '/usr/sbin/nginx → 0.0.0.0:443/tcp',
                  },
                ],
                'vulnerabilities': [
                  {
                    'vuln_id': 'UBUNTU-CVE-2026-1',
                    'cve': 'CVE-2026-1',
                    'severity': 'critical',
                    'score': 9.8,
                    'summary': 'overflow',
                    'hosts': 1,
                  },
                ],
              },
            ),
    );
    expect(find.text('2 things to do now'), findsOneWidget);
    expect(find.text('Update openssl'), findsOneWidget);
    expect(find.text('Reboot'), findsOneWidget);
    // Hosts nobody could check stay in view.
    expect(find.byKey(const Key('vuln-coverage-summary')), findsOneWidget);
    expect(find.byKey(const Key('vuln-waiting-no_fix')), findsOneWidget);
    expect(find.byKey(const Key('vuln-waiting-low')), findsNothing);

    await tester.tap(find.text('Update openssl'));
    await tester.pumpAndSettle();
    expect(
      find.text('sudo apt-get install --only-upgrade openssl'),
      findsOneWidget,
    );
    expect(find.textContaining('0.0.0.0:443'), findsOneWidget);
    expect(find.text('CVE-2026-1'), findsOneWidget);
    await tester.pageBack();
    await tester.pumpAndSettle();

    await tester.ensureVisible(
      find.byKey(const Key('vuln-waiting-old_kernels')),
    );
    await tester.tap(find.byKey(const Key('vuln-waiting-old_kernels')));
    await tester.pumpAndSettle();
    expect(find.text('Remove old kernels'), findsOneWidget);
  });

  testWidgets('what is no longer built is removed, and an update that may '
      'change nothing says why', (tester) async {
    final rows = {
      'mesa': {
        ...work('mesa', 'remove', 'mesa'),
        'version_from': '24.2.8-1ubuntu1~24.04.1',
        'version_to': '',
        'dropped_in': '25.2.8-0ubuntu0.24.04.4',
        'packages': ['libglapi-mesa'],
        'notes': <Object>[],
        'commands': [
          'apt-get -s remove libglapi-mesa',
          'sudo apt-get remove libglapi-mesa',
        ],
      },
      'curl': {
        ...work('curl', 'update', 'curl'),
        'packages': ['curl'],
        'notes': [
          {
            'reason': 'held',
            'packages': ['curl'],
            'hosts': 1,
            'version': '',
            'commands': <String>[],
          },
          {
            'reason': 'check',
            'packages': <String>[],
            'hosts': 0,
            'version': '',
            'commands': ['apt-cache policy curl'],
          },
          {
            'reason': 'from_a_newer_server',
            'packages': <String>[],
            'hosts': 2,
            'version': '',
            'commands': ['true'],
          },
        ],
      },
      // An action of a newer server is not called an update.
      'new': work('new', 'replace', 'zlib'),
    };
    await open(
      tester,
      (u) => u.path.endsWith('/work')
          ? (200, page(rows.values.toList()))
          : (
              200,
              {
                'work': rows[u.pathSegments.last],
                'hosts': [
                  {
                    'host_id': 'h1',
                    'host_name': 'db-1',
                    'version': '1',
                    'fixed_in': '',
                    'vulnerabilities': 1,
                    'running': 'unknown',
                    'exposed': 'unknown',
                    'evidence': '',
                    'blocked': 'held',
                  },
                ],
                'vulnerabilities': <Object>[],
              },
            ),
    );
    await tester.tap(find.text('Remove libglapi-mesa'));
    await tester.pumpAndSettle();
    expect(
      find.textContaining('builds mesa 25.2.8-0ubuntu0.24.04.4 without'),
      findsOneWidget,
    );
    expect(find.text('apt-get -s remove libglapi-mesa'), findsOneWidget);
    await tester.pageBack();
    await tester.pumpAndSettle();

    await tester.tap(find.text('Update curl'));
    await tester.pumpAndSettle();
    expect(find.textContaining('On 1 host · curl: on hold'), findsOneWidget);
    expect(find.text('apt-cache policy curl'), findsOneWidget);
    expect(find.text('true'), findsNothing);
    expect(find.textContaining('On hold'), findsOneWidget);
    await tester.pageBack();
    await tester.pumpAndSettle();

    await tester.tap(find.text('zlib: see the commands'));
    await tester.pumpAndSettle();
    expect(find.textContaining('does not know this kind'), findsOneWidget);
  });

  testWidgets('nothing to do is only said of hosts that were checked', (
    tester,
  ) async {
    await open(tester, (_) => (200, page([])));
    expect(find.text('Nothing to do now'), findsOneWidget);
    expect(find.textContaining('waiting for a fix'), findsOneWidget);
    await tester.pumpWidget(const SizedBox());
    await open(tester, (_) => (200, page([], notCovered: 1)));
    expect(
      find.text('Nothing to do on the hosts that were checked'),
      findsOneWidget,
    );
  });

  testWidgets('an older server still lists its CVEs', (tester) async {
    final asked = await open(
      tester,
      // It takes "work" for the id of an advisory it has never heard of.
      (u) => u.path.endsWith('/work')
          ? (
              404,
              {
                'error': {
                  'code': 'not_found',
                  'message': 'no open finding for this advisory',
                },
              },
            )
          : (
              200,
              {
                'vulnerabilities': <Object>[],
                'severity_counts': {'critical': 0},
              },
            ),
    );
    expect(find.byKey(const Key('vuln-severity-all')), findsOneWidget);
    expect(asked.map((u) => u.path), contains('/api/v1/vulnerabilities'));
  });
}
