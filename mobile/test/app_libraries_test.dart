// The libraries of applications: what is wrong is on top, a service that never
// said what it runs with does not read as a clean one, and an older server is
// not a failure.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/app_libraries.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';
import 'package:openlog_mobile/src/ui/app_libraries_screen.dart';

Map<String, Object?> vuln(
  String package, {
  String service = 'checkout',
  List<String> versions = const ['4.17.15', '4.17.20'],
  String fixedIn = '4.17.21',
  String loaded = 'yes',
}) => {
  'service': service,
  'namespace': 'shop',
  'environment': 'prod',
  'ecosystem': 'npm',
  'package': package,
  'versions': versions,
  'fixed_in': fixedIn,
  'hosts': 2,
  'loaded': loaded,
  'vuln_id': 'GHSA-$package',
  'cve': '',
  'severity': 'high',
  'score': 7.2,
  'summary': '<b>bad</b>',
  'first_seen': '2026-12-01T10:00:00Z',
  'last_seen': '2026-12-01T10:00:00Z',
  'exploited': 'no',
  'exploited_since': null,
  'ransomware': false,
  'epss': null,
  'epss_percentile': null,
};

const report = {
  'host_id': 'h1',
  'environment': 'prod',
  'ecosystem': 'npm',
  'service_version': '1',
  'runtime': 'nodejs 22',
  'reported_at': '2026-12-01T10:00:00Z',
  'packages': 2,
  'truncated': true,
  'matched': false,
};

void main() {
  late List<http.Request> requests;
  OpenlogClient answering((int, Object?) Function(http.Request r) answer) {
    requests = [];
    return OpenlogClient(
      baseUrl: 'http://openlog.test',
      httpClient: MockClient((r) async {
        requests.add(r);
        final (status, body) = answer(r);
        return http.Response.bytes(utf8.encode(jsonEncode(body)), status);
      }),
    );
  }

  Object? answer(http.Request r, {bool silent = false}) =>
      r.url.path.endsWith('/packages')
      ? {
          'service_name': 'checkout',
          'has_more': false,
          'reports': silent ? <Object?>[] : [report],
          'packages': silent
              ? <Object?>[]
              : [
                  {
                    'ecosystem': 'npm',
                    'name': 'lodash',
                    'versions': ['4.17.15', '4.17.20'],
                    'loaded': 'yes',
                    'hosts': 2,
                    'vulnerabilities': 1,
                    'severity': 'high',
                  },
                ],
        }
      : {
          'findings': silent
              ? <Object?>[]
              : [vuln('lodash'), vuln('left', fixedIn: '', loaded: 'unknown')],
          'severity_counts': {'high': 2},
          'has_more': false,
        };

  Future<void> show(WidgetTester tester, Widget home) => tester.pumpWidget(
    MaterialApp(
      localizationsDelegates: L.localizationsDelegates,
      supportedLocales: L.supportedLocales,
      home: home,
    ),
  );

  test('what is installed and what fixes it', () {
    expect(
      libraryUpgradeText(ServiceVuln.fromJson(vuln('a'))),
      '4.17.15, 4.17.20 → 4.17.21',
    );
    expect(
      libraryUpgradeText(
        ServiceVuln.fromJson(vuln('a', versions: ['1'], fixedIn: '')),
      ),
      '1',
    );
    expect(
      '${osvLink('GHSA-1/../x')}',
      'https://osv.dev/vulnerability/GHSA-1%2F..%2Fx',
    );
  });

  test('a severity goes to the server, and a 404 is an older server', () async {
    final c = AppVulnerabilitiesController(
      answering((r) => (200, answer(r))),
      service: 'checkout',
    );
    await c.pick('high');
    expect(requests.last.url.queryParameters, {
      'service': 'checkout',
      'severity': 'high',
      'sort': 'priority',
      'dir': 'asc',
      'limit': '50',
    });
    final old = AppVulnerabilitiesController(
      answering(
        (_) => (
          404,
          {
            'error': {'code': 'not_found', 'message': 'no such endpoint'},
          },
        ),
      ),
    );
    await old.refresh();
    expect(old.notOffered, isTrue);
    expect(old.failure, isNull);
  });

  testWidgets('the findings of every application', (tester) async {
    await show(
      tester,
      AppVulnerabilitiesScreen(
        session: SessionController(store: MemoryTokenStore()),
        sections: Sections(client: answering((r) => (200, answer(r)))),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('4.17.15, 4.17.20 → 4.17.21'), findsOneWidget);
    expect(find.text('<b>bad</b>'), findsNWidgets(2));
    expect(find.text('In use'), findsOneWidget);
    expect(find.text('Installed'), findsOneWidget);
    expect(find.text('No fixed version is known.'), findsOneWidget);
    expect(find.text('checkout · shop · prod'), findsNWidgets(2));
  });

  Future<void> tab(WidgetTester tester, {required bool silent}) async {
    final client = answering((r) => (200, answer(r, silent: silent)));
    final packages = ServicePackagesController(client, 'checkout');
    final vulns = AppVulnerabilitiesController(client, service: 'checkout');
    addTearDown(packages.dispose);
    addTearDown(vulns.dispose);
    await show(
      tester,
      Scaffold(
        body: ServiceLibrariesTab(
          session: SessionController(store: MemoryTokenStore()),
          packages: packages,
          vulnerabilities: vulns,
        ),
      ),
    );
    await packages.refresh();
    await vulns.refresh();
    await tester.pumpAndSettle();
  }

  testWidgets('a service: what is wrong, then everything it runs with', (
    tester,
  ) async {
    await tab(tester, silent: false);
    expect(find.textContaining('were not checked'), findsNWidgets(2));
    expect(find.text('No fixed version is known.'), findsOneWidget);
    await tester.tap(find.text('All libraries'));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('library-npm-lodash')), findsOneWidget);
    await tester.enterText(find.byKey(const Key('libraries-search')), 'lod');
    await tester.testTextInput.receiveAction(TextInputAction.search);
    await tester.pumpAndSettle();
    expect(requests.last.url.queryParameters['q'], 'lod');
  });

  testWidgets('a service that never reported is not a clean one', (
    tester,
  ) async {
    await tab(tester, silent: true);
    expect(
      find.textContaining('has not reported its libraries'),
      findsOneWidget,
    );
    expect(find.textContaining('No vulnerable library'), findsNothing);
  });
}
