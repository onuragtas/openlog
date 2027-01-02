// The phone reads an answer as the web does. The values are those of the web's
// own tests (oql-result.test.ts, explorer-oql.test.ts, oql.test.ts).
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/explorer_oql.dart';
import 'package:openlog_mobile/src/fields.dart';
import 'package:openlog_mobile/src/markdown.dart';
import 'package:openlog_mobile/src/oql_complete.dart';
import 'package:openlog_mobile/src/oql_result.dart';

import 'dashboards_test.dart' show result;

void main() {
  group('answers', () {
    test('a gap stays a gap and the compared range is its own series', () {
      final r = OqlResult.fromJson({
        ...result(
          kind: 'timeseries',
          series: [
            {
              'facets': <String>[],
              'column': 0,
              'points': [
                [1000, 5],
                [2000, null],
                [3000, 7],
              ],
            },
          ],
        ),
        'compare': {
          'offset_seconds': 86400,
          'rows': <Object>[],
          'buckets': <Object>[],
          'series': [
            {
              'facets': <String>[],
              'column': 0,
              'points': [
                [1000, 6],
              ],
            },
          ],
        },
      });
      final s = chartSeries(r, 'previous');
      expect([for (final x in s) x.label], ['count(*)', 'count(*) (previous)']);
      expect([for (final p in s.first.points) p.$2], [5, null, 7]);
      expect(s.last.dashed, isTrue);
      // A count adds up; the change is against the same range before.
      final row = summarize(r).single;
      expect(row.values, [12]);
      expect(row.previous, [6]);
      expect(deltaPercent(row.values.first, row.previous!.first), 100);
      expect(deltaPercent(1, 0), isNull);
    });

    test('thresholds, upwards and downwards', () {
      DashboardThreshold t(double v, DashboardThresholdSeverity s) =>
          DashboardThreshold(value: v, severity: s);
      const warning = DashboardThresholdSeverity.warning;
      const critical = DashboardThresholdSeverity.critical;
      final up = [t(100, warning), t(200, critical)];
      expect(thresholdState(50, up), isNull);
      expect(thresholdState(100, up), warning);
      expect(thresholdState(250, up), critical);
      final down = [t(0.5, warning), t(0.2, critical)];
      expect(thresholdState(0.9, down), isNull);
      expect(thresholdState(0.4, down), warning);
      expect(thresholdState(0.2, down), critical);
      expect(thresholdState(null, up), isNull);
    });

    test('bars, slices and the grid of a heatmap', () {
      final facets = OqlResult.fromJson({
        ...result(
          kind: 'facets',
          rows: [
            for (final (n, v) in [('a', 30), ('b', 10), ('c', 0)])
              {
                'facets': [n],
                'values': [v],
              },
            // Text is no bar; dropping it beats drawing 0.
            {
              'facets': ['weird'],
              'values': ['n/a'],
            },
          ],
        ),
        'facets': ['service.name'],
      });
      expect(
        [for (final b in barItems(facets)) (b.label, b.value)],
        [('a', 30), ('b', 10), ('c', 0)],
      );
      expect([for (final s in pieSlices(facets, 'other')) s.label], ['a', 'b']);
      expect(
        [for (final s in pieSlices(facets, 'other', max: 1)) s.label],
        ['a', 'other'],
      );
      expect(heatmapModel(facets), isNull);
      final series = OqlResult.fromJson(
        result(
          kind: 'timeseries',
          series: [
            {
              'facets': ['a'],
              'column': 0,
              'points': [
                [1000, 1],
                [2000, 4],
              ],
            },
            {
              'facets': ['b'],
              'column': 0,
              'points': [
                [2000, 2],
              ],
            },
          ],
        ),
      );
      final m = heatmapModel(series)!;
      expect(m.times, [1000, 2000]);
      expect(
        [for (final r in m.rows) r.cells],
        [
          [1, 4],
          [null, 2],
        ],
      );
      expect(m.max, 4);
    });
  });

  group('charts as queries', () {
    const inventory = "event.name NOT LIKE 'openlog.inventory.%'";
    Filter f(String key, String op, List<String> values, [bool n = false]) =>
        Filter(key: key, op: op, values: values, numeric: n);

    test('logs', () {
      expect(
        logVolumeOql().query,
        'SELECT count(*) FROM Log WHERE $inventory TIMESERIES AUTO',
      );
      expect(
        logVolumeOql(
          q: "it's",
          filters: [
            f('service.name', '=', ['checkout']),
            f('severity_number', '>=', ['13'], true),
          ],
        ).query,
        "SELECT count(*) FROM Log WHERE $inventory AND message CONTAINS 'it''s' "
        "AND service.name = 'checkout' AND severity.number >= 13 TIMESERIES AUTO",
      );
      expect(
        logVolumeOql(
          filters: [
            f('k8s.pod', 'in', ['a', 'b']),
          ],
        ).query,
        contains(
          "((attributes['k8s.pod'] IS NOT NULL AND attributes['k8s.pod'] IN ('a', 'b')) "
          "OR (attributes['k8s.pod'] IS NULL AND resource['k8s.pod'] IN ('a', 'b')))",
        ),
      );
    });

    test('what OQL cannot say has no query', () {
      expect(
        logVolumeOql(
          filters: [
            f('body', 'regex', ['^x']),
          ],
        ).problem,
        OqlUnsupported.regex,
      );
      expect(
        logVolumeOql(
          filters: [
            f('body.user.id', '=', ['1']),
          ],
        ).problem,
        OqlUnsupported.key,
      );
      expect(
        spanVolumeOql(
          filters: [
            f('error', '=', ['yes']),
          ],
        ).problem,
        OqlUnsupported.key,
      );
    });

    test('spans', () {
      expect(
        spanVolumeOql(
          filters: [
            f('is_entry', '=', ['true']),
            f('duration_ns', '>', ['250000000'], true),
            f('status_code', '=', ['error']),
          ],
        ).query,
        'SELECT count(*) FROM Span WHERE parent.id IS NULL AND entry = true '
        "AND duration.ms > 250 AND status.code = 'error' TIMESERIES AUTO",
      );
      expect(
        spanVolumeOql(q: 'shop', latency: true).query,
        'SELECT percentile(duration.ms, 50, 95, 99) FROM Span '
        "WHERE parent.id IS NULL AND service.name CONTAINS 'shop' "
        'TIMESERIES AUTO',
      );
    });

    test('a host chart', () {
      expect(
        hostMetricOql('system.cpu.utilization', 'h-1', groupBy: 'cpu.mode'),
        "SELECT average(value) FROM Metric WHERE metricName = 'system.cpu.utilization' "
        "AND host.id = 'h-1' FACET attributes['cpu.mode'] TIMESERIES AUTO",
      );
    });
  });

  group('completion', () {
    OqlPlace? at(String q) => oqlPlace(q, q.length)?.place;

    test('knows where the cursor is', () {
      expect(oqlPlace('SELECT count(*) FROM Lo', 23), (
        place: OqlPlace.eventType,
        from: 21,
      ));
      expect(at('SELECT perc'), OqlPlace.function);
      expect(at('SELECT average(dur'), OqlPlace.attribute);
      expect(at('SELECT count(*) FROM Log WHERE sev'), OqlPlace.attribute);
      expect(
        at('SELECT count(*) FROM Log FACET service.na'),
        OqlPlace.attribute,
      );
      expect(
        at("SELECT count(*) FROM Log WHERE severity = 'ERROR' "),
        OqlPlace.keyword,
      );
      expect(at('SELECT count(*) FROM Log '), OqlPlace.keyword);
      expect(at("SELECT count(*) FROM Log WHERE message = 'tim"), isNull);
      expect(at('SELECT count(*) FROM Log -- FAC'), isNull);
    });

    test('offers what starts with the word first', () {
      final labels = [
        for (final s in oqlSuggestions(
          'SELECT count(*) FROM Log LI',
          27,
          eventType: 'Log',
        ))
          s.label,
      ];
      expect(labels, ['LIMIT', 'LIKE']);
    });
  });

  test('markdown: what is a link and what stays text', () {
    final blocks = parseMarkdown(
      '# Title\n\nsnake_case and **bold**\n[a](https://x.io) [b](javascript:1)\n\n'
      '- one\n- two\n\n```\ncode\n```',
    );
    expect(
      [for (final b in blocks) b.kind],
      [
        BlockKind.heading,
        BlockKind.paragraph,
        BlockKind.bullets,
        BlockKind.code,
      ],
    );
    final paragraph = blocks[1].lines.single;
    expect((paragraph.first as TextInline).text, 'snake_case and ');
    expect(
      [
        for (final n in paragraph)
          if (n is StyledInline && n.href != null) '${n.href}',
      ],
      ['https://x.io'],
    );
    expect(blocks[2].lines, hasLength(2));
    expect(blocks[3].text, 'code');
  });
}
