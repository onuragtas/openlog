// A dashboard is a layout plus one query per widget, so what matters here is
// that the queries actually run, that one failing does not take the dashboard
// down with it, and that a result is read by what it is rather than by what
// the widget asked to be called.
import 'dart:async';
import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/dashboards.dart';

import 'fake_server.dart';

Map<String, Object?> widget(
  String id,
  String query, {
  String vis = 'billboard',
  String title = 'w',
}) => {
  'id': id,
  'title': title,
  'visualization': vis,
  'layout': {'x': 0, 'y': 0, 'w': 4, 'h': 3},
  'query': query,
  'markdown': '',
  'unit': 'number',
  'thresholds': <Object>[],
  'options': <String, Object?>{},
};

Map<String, Object?> dashboard(List<Map<String, Object?>> widgets) => {
  'id': 'd1',
  'name': 'Checkout health',
  'description': '',
  'visibility': 'organization',
  'version': 3,
  'variables': <Object>[],
  'pages': [
    {'id': 'p1', 'name': 'Overview', 'widgets': widgets},
  ],
  'created_by_user_id': null,
  'created_by_email': 'ada@example.com',
  'created_at': '2026-01-01T00:00:00.000000000Z',
  'updated_at': '2026-10-08T00:00:00.000000000Z',
  'can_edit': false,
};

Map<String, Object?> result({
  required String kind,
  List<Map<String, Object?>> rows = const [],
  List<Map<String, Object?>> series = const [],
}) => {
  'kind': kind,
  'event_type': 'Span',
  'columns': [
    {'name': 'count(*)', 'function': 'count', 'type': 'number'},
  ],
  'facets': <String>[],
  'rows': rows,
  'series': series,
  'buckets': <Object>[],
  'compare': null,
  'metadata': {
    'from': '2026-10-08T08:00:00.000000000Z',
    'to': '2026-10-08T09:00:00.000000000Z',
    'bucket_seconds': 60,
    'rollup': false,
    'table': 'spans',
    'rows_read': 10,
    'bytes_read': 100,
    'elapsed_ms': 3,
    'queries': 1,
    'facet_limit': 10,
    'truncated': false,
    'warnings': <String>[],
  },
};

void main() {
  test(
    'opening a dashboard runs one query per widget and fills them in',
    () async {
      final queries = <String>[];
      final server = await FakeServer.start((req, seen) {
        if (seen.path == '/api/v1/dashboards/d1') {
          writeJson(
            req,
            200,
            dashboard([
              widget('w1', 'SELECT count(*) FROM Span'),
              widget('w2', 'SELECT count(*) FROM Log'),
            ]),
          );
          return;
        }
        queries.add((jsonDecode(seen.body) as Map)['query'] as String);
        writeJson(
          req,
          200,
          result(
            kind: 'single',
            rows: [
              {
                'facets': <String>[],
                'values': [queries.length * 10],
              },
            ],
          ),
        );
      });
      addTearDown(server.stop);
      final client = OpenlogClient(baseUrl: server.baseUrl);
      addTearDown(client.close);
      final c = DashboardViewController(client, 'd1');

      await c.load();

      expect(c.dashboard!.name, 'Checkout health');
      expect(c.widgets.map((w) => w.id), ['w1', 'w2']);
      expect(queries, [
        'SELECT count(*) FROM Span',
        'SELECT count(*) FROM Log',
      ]);
      expect(c.results['w1']!.rows.first.values.first, 10);
      expect(c.results['w2']!.rows.first.values.first, 20);
      expect(c.loading, isFalse);
    },
  );

  test('one widget failing does not take the other nineteen with it', () async {
    final server = await FakeServer.start((req, seen) {
      if (seen.path == '/api/v1/dashboards/d1') {
        writeJson(
          req,
          200,
          dashboard([
            widget('w1', 'BAD'),
            widget('w2', 'SELECT count(*) FROM Span'),
          ]),
        );
        return;
      }
      if ((jsonDecode(seen.body) as Map)['query'] == 'BAD') {
        writeJson(req, 400, {
          'error': {
            'code': 'invalid_argument',
            'message': 'syntax error at 1:1',
          },
        });
        return;
      }
      writeJson(
        req,
        200,
        result(
          kind: 'single',
          rows: [
            {
              'facets': <String>[],
              'values': [42],
            },
          ],
        ),
      );
    });
    addTearDown(server.stop);
    final client = OpenlogClient(baseUrl: server.baseUrl);
    addTearDown(client.close);
    final c = DashboardViewController(client, 'd1');

    await c.load();

    expect(c.widgetErrors['w1'], contains('syntax error'));
    expect(c.results.containsKey('w1'), isFalse);
    // The dashboard itself is fine, and the widget that answered still shows.
    expect(c.failure, isNull);
    expect(c.results['w2']!.rows.first.values.first, 42);
  });

  test('a widget with no query is not asked about', () async {
    var queries = 0;
    final server = await FakeServer.start((req, seen) {
      if (seen.path == '/api/v1/dashboards/d1') {
        writeJson(req, 200, dashboard([widget('w1', '   ', vis: 'markdown')]));
        return;
      }
      queries++;
      writeJson(req, 200, result(kind: 'single'));
    });
    addTearDown(server.stop);
    final client = OpenlogClient(baseUrl: server.baseUrl);
    addTearDown(client.close);
    final c = DashboardViewController(client, 'd1');

    await c.load();

    expect(queries, 0);
  });

  test(
    'a dashboard nobody may read says so rather than showing nothing',
    () async {
      final server = await FakeServer.start(
        (req, _) => writeJson(req, 403, {
          'error': {'code': 'permission_denied', 'message': 'no'},
        }),
      );
      addTearDown(server.stop);
      final client = OpenlogClient(baseUrl: server.baseUrl);
      addTearDown(client.close);
      final c = DashboardViewController(client, 'd1');

      await c.load();

      expect(c.failure!.kind, 'dashboardsForbidden');
      expect(c.dashboard, isNull);
    },
  );

  test('what two changes do in a row is one save with both', () async {
    final puts = <Map<String, Object?>>[];
    final server = await FakeServer.start((req, seen) {
      if (seen.method == 'PUT') {
        puts.add(jsonDecode(seen.body) as Map<String, Object?>);
        writeJson(req, 200, {
          ...dashboard([widget('w2', 'B'), widget('w1', 'A')]),
          'version': 4,
        });
        return;
      }
      if (seen.path == '/api/v1/dashboards/d1') {
        writeJson(req, 200, dashboard([widget('w1', 'A'), widget('w2', 'B')]));
        return;
      }
      writeJson(req, 200, result(kind: 'single'));
    });
    addTearDown(server.stop);
    final client = OpenlogClient(baseUrl: server.baseUrl);
    addTearDown(client.close);
    final c = DashboardViewController(client, 'd1');
    await c.load();
    const wait = Duration(milliseconds: 30);
    c.change((d) => d.moveWidget('p1', 'w1', 1), wait: wait);
    c.change((d) => d.removeWidget('p1', 'w2'), wait: wait);
    expect(c.unsaved, isTrue);
    await Future<void>.delayed(const Duration(milliseconds: 60));
    await c.save();

    expect(puts, hasLength(1));
    // The version that was read, without which the server could not tell that
    // somebody else has been there.
    expect(puts.single['version'], 3);
    expect(c.dashboard!.version, 4);
    expect(c.unsaved, isFalse);
  });

  test('a change made while a save is on its way comes after it', () async {
    final puts = <Map<String, Object?>>[];
    final first = Completer<void>();
    var version = 3;
    final server = await FakeServer.start((req, seen) {});
    addTearDown(server.stop);
    final client = OpenlogClient(
      baseUrl: server.baseUrl,
      httpClient: MockClient((r) async {
        if (r.method == 'PUT') {
          final sent = jsonDecode(r.body) as Map<String, Object?>;
          puts.add(sent);
          if (puts.length == 1) await first.future;
          return http.Response(
            jsonEncode({...dashboard(const []), ...sent, 'version': ++version}),
            200,
          );
        }
        return http.Response(
          jsonEncode(
            r.url.path.endsWith('/d1')
                ? dashboard([widget('w1', 'A'), widget('w2', 'B')])
                : result(kind: 'single'),
          ),
          200,
        );
      }),
    );
    final c = DashboardViewController(client, 'd1');
    await c.load();
    c.change((d) => d.removeWidget('p1', 'w1'));
    c.change((d) => d.resizeWidget('p1', 'w2', w: 12, h: 3));
    first.complete();
    await c.save();

    expect([for (final p in puts) p['version']], [3, 4]);
    expect(c.widgets.single.layout.w, 12);
    expect(c.conflict, isFalse);
  });

  test('somebody else was there first: nothing is written over', () async {
    var puts = 0;
    final server = await FakeServer.start((req, seen) {
      if (seen.method == 'PUT') {
        puts++;
        writeJson(req, 409, {
          'error': {'code': 'failed_precondition', 'message': 'changed'},
        });
        return;
      }
      if (seen.path == '/api/v1/dashboards/d1') {
        writeJson(req, 200, dashboard([widget('w1', 'A'), widget('w2', 'B')]));
        return;
      }
      writeJson(req, 200, result(kind: 'single'));
    });
    addTearDown(server.stop);
    final client = OpenlogClient(baseUrl: server.baseUrl);
    addTearDown(client.close);
    final c = DashboardViewController(client, 'd1');
    await c.load();
    c.change((d) => d.removeWidget('p1', 'w1'));
    await c.save();
    expect(c.conflict, isTrue);
    // No way to go on writing before it has been read again.
    c.change((d) => d.removeWidget('p1', 'w2'));
    await c.save();
    expect(
      (await c.commit((d) => d.removeWidget('p1', 'w2')))!.kind,
      'dashboardConflict',
    );
    expect(puts, 1);

    await c.load();
    expect(c.conflict, isFalse);
    expect(c.widgets, hasLength(2));
  });
}
