// The Changes tab of a host and the priority of its findings: the web's
// defaults and rules, and that text from a host stays text.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/host_changes.dart';
import 'package:openlog_mobile/src/infra_detail.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';
import 'package:openlog_mobile/src/ui/host_changes_screen.dart';
import 'package:openlog_mobile/src/ui/host_tabs.dart';

const _t = '2026-10-28T09:00:00.000000000Z';

Map<String, Object?> _change(
  String category,
  String key,
  String kind, {
  Map<String, Object?>? old,
  Map<String, Object?>? now,
  String by = '',
  List<Object> related = const [],
  List<Object> deployments = const [],
}) => {
  'time': _t,
  'previous_time': '2026-10-28T08:00:00Z',
  'category': category,
  'key': key,
  'kind': kind,
  'old': old,
  'new': now,
  'explained_by': by,
  'related': related,
  'deployments': deployments,
};

/// A client that records what it was asked, and answers with [body] or, for
/// null, as a server that has no such endpoint.
(OpenlogClient, List<Uri>) _client(Object? body) {
  final asked = <Uri>[];
  final client = OpenlogClient(
    baseUrl: 'http://x',
    httpClient: MockClient((request) async {
      asked.add(request.url);
      return http.Response(
        jsonEncode(
          body ??
              {
                'error': {'code': 'not_found', 'message': 'no such endpoint'},
              },
        ),
        body == null ? 404 : 200,
        headers: {'content-type': 'application/json; charset=utf-8'},
      );
    }),
  );
  return (client, asked);
}

Future<void> _pump(WidgetTester tester, Widget home) async {
  tester.view.physicalSize = const Size(390, 844);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      localizationsDelegates: L.localizationsDelegates,
      supportedLocales: L.supportedLocales,
      locale: const Locale('en'),
      home: home,
    ),
  );
  for (var i = 0; i < 6; i++) {
    await tester.pump(const Duration(milliseconds: 50));
  }
}

void main() {
  test('names the fields that differ, and all of an item that is new', () {
    expect(
      fieldChanges(
        {
          'a': 1,
          'b': [1],
          'c': 'x',
        },
        {
          'a': 1,
          'b': [1, 2],
          'd': 'y',
        },
      ),
      [
        (field: 'b', from: '1', to: '1, 2'),
        (field: 'c', from: 'x', to: '–'),
        (field: 'd', from: '–', to: 'y'),
      ],
    );
    expect(fieldChanges(null, {'port': 22, 'owner': ''}), [
      (field: 'port', from: null, to: '22'),
    ]);
  });

  test('writes a score as the probability it is', () {
    expect(formatEpss(0.9711), '97.1%');
    expect(formatEpss(0.0004), '<0.1%');
    expect(formatEpss(0), '0.0%');
    expect(formatEpss(null), '–');
  });

  test('asks with the web defaults and sends its filters', () async {
    final (client, asked) = _client({
      'host_id': 'h',
      'changes': <Object>[],
      'has_more': false,
    });
    final c = HostChangesController(client, 'h');
    await c.refresh();
    var q = asked.last.queryParameters;
    expect(asked.last.path, '/api/v1/hosts/h/changes');
    expect((q['sort'], q['dir'], q['limit']), ('time', 'desc', '50'));
    expect(
      DateTime.now().difference(DateTime.parse(q['from']!)).inHours,
      closeTo(7 * 24, 1),
    );
    expect(q.keys, isNot(contains('explained')));

    await c.filter(
      category: 'user',
      kind: 'added',
      unexplained: true,
      query: ' eve ',
    );
    q = asked.last.queryParameters;
    expect(
      (q['category'], q['kind'], q['explained'], q['q']),
      ('user', 'added', 'false', 'eve'),
    );
  });

  test('a server without the endpoint is not a failure', () async {
    final (client, _) = _client(null);
    final c = HostChangesController(client, 'h');
    await c.refresh();
    expect(c.notOffered, isTrue);
    expect(c.failure, isNull);
  });

  testWidgets('shows an upgrade with its parts and the deployment near it', (
    tester,
  ) async {
    final (client, _) = _client({
      'host_id': 'h',
      'has_more': false,
      'changes': [
        _change(
          'package',
          'dpkg:nginx',
          'changed',
          old: {'version': '1'},
          now: {'version': '2'},
          by: 'dpkg:nginx',
          related: [
            {
              'category': 'systemd_unit',
              'key': 'nginx.service',
              'kind': 'changed',
            },
          ],
          deployments: [
            {
              'service': 'checkout',
              'timestamp': _t,
              't': 1,
              'service_namespace': '',
              'environment': '',
              'version': '1.5.0',
              'previous_version': '1.4.0',
              'initial': false,
              'rollback': false,
            },
          ],
        ),
        _change('user', '<b>eve</b>', 'added', now: {'uid': 0}),
      ],
    });
    await _pump(
      tester,
      HostChangesScreen(
        session: SessionController(store: MemoryTokenStore()),
        sections: Sections(client: client),
        hostId: 'h',
        hostName: 'web-1',
      ),
    );
    expect(find.text('version: 1 → 2'), findsOneWidget);
    expect(find.text('1 more part of this upgrade'), findsOneWidget);
    expect(find.textContaining('checkout 1.4.0 → 1.5.0'), findsOneWidget);
    await tester.scrollUntilVisible(
      find.text('<b>eve</b>'),
      200,
      scrollable: find.byType(Scrollable).last,
    );
    expect(find.text('uid: 0'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('never calls a host clean that nobody could check', (
    tester,
  ) async {
    final (client, _) = _client({
      'host_id': 'h',
      'findings': <Object>[],
      'coverage': {
        'status': 'not_covered',
        'reason': 'unsupported_os',
        'release': '',
        'os_name': 'Linux Mint 21',
        'packages': 5,
        'checked_at': _t,
      },
    });
    await _pump(
      tester,
      HostVulnerabilitiesScreen(
        session: SessionController(store: MemoryTokenStore()),
        sections: Sections(client: client),
        hostId: 'h',
        hostName: 'web-1',
      ),
    );
    expect(find.textContaining('No vulnerable package'), findsNothing);
    expect(
      find.textContaining('no advisories for Linux Mint 21'),
      findsOneWidget,
    );
    expect(tester.takeException(), isNull);
  });

  testWidgets('says yes and unknown in different words', (tester) async {
    final (client, _) = _client({
      'host_id': 'h',
      'findings': [
        {
          'host_id': 'h',
          'host_name': 'web-1',
          'vuln_id': 'DSA-1',
          'cve': 'CVE-2026-1',
          'severity': 'low',
          'score': 2.0,
          'ecosystem': 'Debian:12',
          'package': 'nginx',
          'version': '1',
          'fixed_in': '',
          'packages': ['nginx', 'nginx-common'],
          'fix_state': 'subscription',
          'subscription': 'Ubuntu Pro',
          'subscription_fix': '2+esm1',
          'summary': '',
          'first_seen': _t,
          'last_seen': _t,
          'exploited': 'yes',
          'exploited_since': '2026-10-01',
          'ransomware': false,
          'epss': 0.9711,
          'epss_percentile': 0.99,
          'running': 'yes',
          'exposed': 'unknown',
          'evidence': '/usr/sbin/nginx',
        },
      ],
    });
    await _pump(
      tester,
      HostVulnerabilitiesScreen(
        session: SessionController(store: MemoryTokenStore()),
        sections: Sections(client: client),
        hostId: 'h',
        hostName: 'web-1',
      ),
    );
    expect(find.text('Exploited'), findsOneWidget);
    expect(find.text('Running'), findsOneWidget);
    expect(find.text('Network port: unknown'), findsOneWidget);
    expect(find.text('No network port'), findsNothing);
    expect(find.text('EPSS 97.1%'), findsOneWidget);
    expect(find.text('nginx, nginx-common'), findsOneWidget);
    expect(
      find.text('Fixed in 2+esm1 for Ubuntu Pro subscribers only'),
      findsOneWidget,
    );
    expect(find.textContaining('→ 2+esm1'), findsNothing);
    expect(find.text('/usr/sbin/nginx'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });
}
