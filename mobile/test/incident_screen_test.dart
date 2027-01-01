// The incident page at night: what to do is on top, the line shows whether it
// is still true, and the links carry the moment it opened.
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
import 'package:openlog_mobile/src/ui/incident_screen.dart';

const incident = {
  'id': 'i1',
  'rule_id': 'r1',
  'rule_name': 'High CPU',
  'rule_type': 'metric_threshold',
  'severity': 'critical',
  'state': 'open',
  'series_key': 'host.id=h1',
  'labels': {'host.id': 'h1', 'host.name': 'web-1'},
  'summary': 'system.cpu.utilization avg over 5m is 0.94 (> 0.9) on web-1',
  'value': 0.94,
  'last_value': 0.96,
  'threshold': 0.9,
  'flapping': false,
  'muted': false,
  'opened_at': '2026-12-31T03:00:00Z',
  'acknowledged_at': null,
  'acknowledged_by_email': null,
  'resolved_at': null,
  'resolved_by_email': null,
  'resolve_reason': null,
  'channel_ids': <String>[],
  'subject': 'web-1',
  'measure': {
    'metric': 'system.cpu.utilization',
    'aggregation': 'avg',
    'operator': 'gt',
    'unit': 'percent',
  },
  'events': <Object>[],
  'deliveries': <Object>[],
};

void main() {
  late List<Uri> asked;
  Future<void> open(WidgetTester tester, {bool history = true}) async {
    await tester.binding.setSurfaceSize(const Size(420, 2000));
    addTearDown(() => tester.binding.setSurfaceSize(null));
    asked = [];
    final client = OpenlogClient(
      baseUrl: 'http://openlog.test',
      httpClient: MockClient((r) async {
        asked.add(r.url);
        final (int, Object?) answer = switch (r.url.path) {
          '/api/v1/alerts/incidents/i1' => (200, incident),
          '/api/v1/alerts/rules/r1/evaluations' when history => (
            200,
            {
              'from': '2026-12-31T02:00:00Z',
              'to': '2026-12-31T04:00:00Z',
              'step_seconds': 60,
              'evaluations': <Object>[],
              'series': [
                {
                  'series_key': 'host.id=h1',
                  'labels': {'host.name': 'web-1'},
                  'points': [
                    [1, 0.3, 'ok'],
                    [2, 0.94, 'firing'],
                  ],
                },
              ],
              'truncated': false,
            },
          ),
          _ => (
            404,
            {
              'error': {'code': 'not_found', 'message': 'no such endpoint'},
            },
          ),
        };
        return http.Response.bytes(
          utf8.encode(jsonEncode(answer.$2)),
          answer.$1,
        );
      }),
    );
    await tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: L.localizationsDelegates,
        supportedLocales: L.supportedLocales,
        home: IncidentScreen(
          session: SessionController(store: MemoryTokenStore()),
          sections: Sections(client: client),
          incidentId: 'i1',
          ruleName: 'High CPU',
        ),
      ),
    );
    await tester.pumpAndSettle();
  }

  testWidgets('the title, the line and then who was told', (tester) async {
    await open(tester);
    expect(find.text('web-1: CPU 94% (limit 90%)'), findsOneWidget);
    expect(find.byKey(const Key('incident-chart')), findsOneWidget);
    double top(Finder f) => tester.getTopLeft(f).dy;
    final ack = top(find.byKey(const Key('incident-ack')));
    final chart = top(find.byKey(const Key('incident-chart')));
    final told = top(find.text('Notifications'));
    expect(ack, lessThan(chart));
    expect(chart, lessThan(told));
  });

  testWidgets('the links carry the host and the moment', (tester) async {
    await open(tester);
    await tester.tap(find.byKey(const Key('incident-changes')));
    await tester.pump();
    await tester.pump(const Duration(seconds: 1));
    final changes = asked.lastWhere((u) => u.path.endsWith('/changes'));
    expect(changes.path, '/api/v1/hosts/h1/changes');
    expect(changes.queryParameters['from'], startsWith('2026-12-30T03:00:00'));
    expect(changes.queryParameters['to'], startsWith('2026-12-31T04:00:00'));
  });

  testWidgets('a server without the history still has the page', (
    tester,
  ) async {
    await open(tester, history: false);
    expect(find.text('web-1: CPU 94% (limit 90%)'), findsOneWidget);
    expect(find.byKey(const Key('incident-chart')), findsNothing);
  });
}
