// What the rule form sends and refuses, for each type: the cases of the web's
// alerts.test.ts, because both consoles edit the same rules.
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/alert_rules.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/durations.dart';
import 'package:openlog_mobile/src/oql_alert.dart';

Map<String, Object?> _condition(RuleDraft d) =>
    d.toInput()['condition']! as Map<String, Object?>;

/// A draft of [type] with nothing wrong in it.
RuleDraft _valid(String type) {
  final d = RuleDraft(type)..name = 'r';
  switch (type) {
    case 'metric_threshold':
      d
        ..metric = 'system.cpu.utilization'
        ..threshold = '0,9';
    case 'apm':
      d
        ..serviceName = 'checkout'
        ..threshold = '500';
    case 'oql':
      d
        ..query = 'SELECT count(*) FROM Log'
        ..threshold = '1';
    case 'slo_burn':
      d.sloId = 's1';
    case 'anomaly':
      d.metric = 'system.load';
  }
  return d;
}

void main() {
  test('durations are split into the largest unit and joined again', () {
    expect(splitDuration(0), (0, 'm'));
    expect(splitDuration(90), (90, 's'));
    expect(splitDuration(5400), (90, 'm'));
    expect(splitDuration(172800), (2, 'd'));
    expect(joinDuration('1,5', 'h'), 5400);
    expect(joinDuration('x', 'h'), isNull);
  });

  test('each type is valid with its defaults and what it needs', () {
    for (final type in alertRuleTypes) {
      expect(validateRule(_valid(type)), isEmpty, reason: type);
      expect(_valid(type).toPreview(), isNotNull, reason: type);
    }
  });

  test('a metric rule sends its filters, groups and dimensions', () {
    final d = _valid('metric_threshold')
      ..filters = [
        FilterDraft(field: 'attr.cpu.mode', op: 'not_in', values: 'idle, io'),
        FilterDraft(field: 'host.id', values: 'h1, h2'),
      ]
      ..dimensions = 'attr.cpu.mode, resource.env'
      ..recoveryThreshold = '0.8'
      ..labels = [LabelDraft('team', 'infra'), LabelDraft()];
    final input = d.toInput();
    expect(input['labels'], {'team': 'infra'});
    expect(input.containsKey('version'), isFalse);
    expect(_condition(d), {
      'metric': 'system.cpu.utilization',
      'aggregation': 'avg',
      'filters': [
        {
          'field': 'attr.cpu.mode',
          'op': 'not_in',
          'values': ['idle', 'io'],
        },
        // One value for an operator that takes one.
        {
          'field': 'host.id',
          'op': 'eq',
          'values': ['h1'],
        },
      ],
      'group_by': ['host', 'attr.cpu.mode', 'resource.env'],
      'window_seconds': 300,
      'operator': 'gt',
      'threshold': 0.9,
      'recovery_threshold': 0.8,
      'missing_data': 'keep',
    });
  });

  test('the other types send their own condition', () {
    expect(_condition(_valid('log_match')), {
      'query': '',
      'severity_min': '',
      'filters': <Object?>[],
      'group_by': ['host'],
      'window_seconds': 300,
      'operator': 'gte',
      'threshold': 1,
      'recovery_threshold': null,
    });
    expect(_condition(_valid('no_data')), {
      'signal': 'host',
      'filters': <Object?>[],
      'group_by': ['host'],
      'window_seconds': 300,
      'lookback_seconds': 86400,
    });
    expect(_condition(_valid('inventory_change')), {
      'category': 'listening_port',
      'key_pattern': '',
      'kinds': ['added'],
      'unexplained_only': false,
      'filters': <Object?>[],
      'window_seconds': 900,
    });
    expect(_condition(_valid('apm_error')), {
      'event': 'new_group',
      'service_name': '',
      'environment': null,
      'match': '',
      'window_seconds': 300,
      'min_count': 0,
    });
    expect(_condition(_valid('slo_burn')), {
      'slo_id': 's1',
      'windows': [
        {
          'name': 'fast',
          'factor': 14.4,
          'long_seconds': 3600,
          'short_seconds': 300,
        },
        {
          'name': 'slow',
          'factor': 6,
          'long_seconds': 21600,
          'short_seconds': 1800,
        },
      ],
    });
    // Whole numbers without a point: the server reads some as integers.
    final anomaly = _condition(_valid('anomaly'));
    expect(anomaly['min_samples'], isA<int>());
    expect(anomaly['lookback_days'], isA<int>());
    expect(anomaly['signal'], 'metric');
    expect(anomaly.containsKey('service_name'), isFalse);
    final apm = _condition(
      _valid('anomaly')
        ..changeAnomalySignal('apm')
        ..serviceName = 'checkout',
    );
    expect(apm['metric'], 'p95_ms');
    expect(apm['group_by'], isEmpty);
    expect(apm.containsKey('aggregation'), isFalse);
  });

  test('a stored rule goes back as it came', () {
    final stored = {
      'name': 'p95',
      'description': 'd',
      'type': 'apm',
      'severity': 'critical',
      'enabled': false,
      'interval_seconds': 120,
      'for_seconds': 60,
      'recovery_for_seconds': 30,
      'renotify_interval_seconds': 3600,
      'channel_ids': ['c1'],
      'flapping': {
        'enabled': false,
        'transitions': 5,
        'window_seconds': 7200,
        'hold_seconds': 900,
      },
      'runbook_url': 'https://example.com/r',
      'labels': {'team': 'shop'},
      'version': 7,
      'condition': {
        // No form asks for these two.
        'service_namespace': 'shop',
        'transaction_type': 'web',
        'service_name': 'checkout',
        'environment': null,
        'transaction_name': '',
        'metric': 'p95_ms',
        'group_by': ['transaction'],
        'window_seconds': 600,
        'min_requests': 10,
        'operator': 'gte',
        'threshold': 500,
        'recovery_threshold': 400,
        'missing_data': 'ok',
      },
    };
    expect(RuleDraft.fromJson(stored).toInput(), stored);
  });

  test('another type keeps what the types share', () {
    final d = _valid('metric_threshold')
      ..severity = 'critical'
      ..forSeconds = 120
      ..channelIds = ['c1']
      ..filters = [
        FilterDraft(field: 'attr.x', values: '1'),
        FilterDraft(field: 'resource.env', values: 'prod'),
      ];
    final event = d.changeType('discovery');
    expect(event.severity, 'critical');
    expect(event.channelIds, ['c1']);
    expect(event.forSeconds, 0);
    expect([for (final f in event.filters) f.field], ['resource.env']);
    expect(event.windowSeconds, 900);
    expect(
      [for (final f in d.changeType('anomaly').filters) f.field],
      ['attr.x'],
    );
  });

  test('mistakes are found where the server would find them', () {
    String? kind(RuleDraft d, String field) => validateRule(d)[field]?.kind;

    expect(kind(RuleDraft('metric_threshold'), 'name'), 'required');
    expect(kind(RuleDraft('metric_threshold'), 'metric'), 'required');
    expect(kind(RuleDraft('metric_threshold'), 'threshold'), 'required');
    expect(
      kind(_valid('metric_threshold')..threshold = 'x', 'threshold'),
      'number',
    );
    expect(
      kind(
        _valid('metric_threshold')..recoveryThreshold = '2',
        'recovery_threshold',
      ),
      'recoverySide',
    );
    expect(
      kind(_valid('metric_threshold')..intervalSeconds = 5, 'interval'),
      'range',
    );
    expect(
      kind(_valid('metric_threshold')..renotifySeconds = 60, 'renotify'),
      'renotify',
    );
    expect(
      kind(_valid('metric_threshold')..runbookUrl = 'ftp://x', 'runbook_url'),
      'url',
    );
    expect(
      kind(_valid('metric_threshold')..dimensions = 'env', 'dimensions'),
      'dimensions',
    );
    expect(
      kind(_valid('metric_threshold')..filters = [FilterDraft()], 'filters.0'),
      'filterValues',
    );
    expect(kind(_valid('inventory_change')..kinds = [], 'kinds'), 'required');
    expect(kind(_valid('no_data')..lookbackSeconds = 300, 'lookback'), 'range');
    expect(
      kind(_valid('anomaly')..windowSeconds = 420, 'window'),
      'anomalySeason',
    );
    expect(
      kind(_valid('anomaly')..lookbackDays = '2', 'lookback_days'),
      'anomalySamples',
    );
    // What is not about the condition does not stop a preview.
    expect(
      (_valid('metric_threshold')
            ..name = ''
            ..runbookUrl = 'x')
          .toPreview()?['name'],
      'preview',
    );
    expect(RuleDraft('metric_threshold').toPreview(), isNull);
  });

  test('a query is told what a rule cannot have', () {
    expect(alertQueryIssues('SELECT count(*) FROM Log'), isEmpty);
    expect(
      alertQueryIssues(
        "SELECT count(*) FROM Log WHERE message = 'SINCE, UNTIL' -- COMPARE",
      ),
      isEmpty,
    );
    expect(
      alertQueryIssues(
        'SELECT histogram(a), max(b) FROM Log WHERE x = {{v}} '
        'SINCE 1 hour ago TIMESERIES',
      ),
      {'histogram', 'columns', 'variables', 'since', 'timeseries'},
    );
    expect(
      alertQueryIssues('SELECT percentile(duration.ms, 95) FROM Span'),
      isEmpty,
    );
    expect(
      alertQueryIssues('SELECT percentile(duration.ms, 50, 95) FROM Span'),
      {'columns'},
    );
    expect(
      alertQueryIssues('SELECT filter(count(*), a = 1, b) FROM Span'),
      isEmpty,
    );
  });

  test('a preview counts every incident and draws the worst series', () {
    Map<String, Object?> series(String key, List<Object?> incidents) => {
      'key': key,
      'labels': {'host.name': key},
      'points': [
        [0, 1],
        [60000, null],
        [120000, 2.5],
      ],
      'transitions': <Object?>[],
      'incidents': incidents,
    };
    final p = previewChart(
      AlertRulePreview.fromJson({
        'from': '1970-01-01T00:00:00Z',
        'to': '1970-01-01T00:10:00Z',
        'step_seconds': 60,
        'operator': 'gt',
        'threshold': 2,
        'recovery_threshold': null,
        'unit': '1',
        'truncated': false,
        'approximate': false,
        'series': [
          series('a', []),
          series('b', [
            {'opened_at': '1970-01-01T00:02:00Z', 'resolved_at': null},
          ]),
        ],
      }),
      maxSeries: 1,
    );
    expect(p.incidents, 1);
    expect(p.hiddenSeries, 1);
    expect(p.series.single.label, 'b');
    expect(p.series.single.points, [(0, 1.0), (120000, 2.5)]);
    // Still open at the end.
    expect(p.bands, [(120000, 600000)]);
    expect(previewUnit('1', 'metric_threshold', 'x'), 'percent');
    expect(previewUnit('1', 'apm', 'apdex'), 'number');
  });
}
