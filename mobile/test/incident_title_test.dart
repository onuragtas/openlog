// The same values as web/src/lib/incidents.test.ts: the two consoles say the
// same thing about the same incident.
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/incident_title.dart';
import 'package:openlog_mobile/src/percent.dart';

AlertIncident inc([Map<String, Object?> change = const {}]) =>
    AlertIncident.fromJson({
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
      ...change,
    });

void main() {
  tearDown(() => percentLanguage = 'en');

  String title(AlertIncident i, [String lang = 'en']) {
    percentLanguage = lang;
    return incidentTitle(lookupL(Locale(lang)), IncidentFacts.of(i));
  }

  test('a sudden change has a normal range instead of a limit', () {
    final i = inc({
      'rule_id': null,
      'rule_type': 'sudden_change',
      'subject': 'checkout',
      'value': 820,
      'threshold': null,
      'measure': null,
      'change': {
        'anomaly_id': 'a1',
        'area': 'service',
        'signal': 'response_time',
        'direction': 'up',
        'unit': 'ms',
        'normal_low': 100,
        'normal_high': 320,
        'others': 0,
      },
    });
    expect(
      title(i, 'tr'),
      'checkout: cevap süresi 820 ms (normalde en çok 320 ms)',
    );
  });

  test('says in the reader\'s language what happened where', () {
    expect(title(inc()), 'web-1: CPU 94% (limit 90%)');
    expect(title(inc(), 'tr'), 'web-1: CPU %94 (sınır %90)');
    expect(
      title(
        inc({
          'subject': '',
          'value': 1,
          'threshold': 5,
          'measure': {
            'metric': 'queue.workers',
            'aggregation': 'min',
            'operator': 'lt',
            'unit': '',
          },
        }),
      ),
      'queue.workers 1 (at least 5)',
    );
    expect(
      title(
        inc({
          'subject': 'api',
          'value': 812,
          'threshold': 500,
          'measure': {
            'metric': 'p95_ms',
            'aggregation': '',
            'operator': 'gt',
            'unit': 'ms',
          },
        }),
      ),
      'api: p95 duration 812 ms (limit 500 ms)',
    );
    // No value to compare: the host and the rule.
    expect(
      title(inc({'measure': null, 'rule_name': 'Host stopped reporting'})),
      'web-1: Host stopped reporting',
    );
    // An older server sends neither.
    final old = inc({'measure': null, 'subject': null});
    expect(title(old), old.summary);
  });

  test('fills in the time of the links and of the chart', () {
    final opened = DateTime.utc(2026, 12, 31, 3);
    Duration at(DateTime? t) => t!.difference(opened);
    final late = opened.add(const Duration(hours: 5));
    final logs = incidentLogsWindow(opened, late);
    expect(at(logs.from), const Duration(minutes: -15));
    expect(at(logs.to), const Duration(minutes: 15));
    final changes = incidentChangesWindow(opened, late);
    expect(at(changes.from), const Duration(hours: -24));
    expect(at(changes.to), const Duration(hours: 1));
    // Nothing is asked about the future.
    final soon = opened.add(const Duration(minutes: 2));
    expect(at(incidentLogsWindow(opened, soon).to), const Duration(minutes: 2));
    expect(incidentChartWindow(opened, null, late), (
      from: opened.subtract(const Duration(hours: 1)),
      to: late,
    ));
    final resolved = opened.add(const Duration(hours: 1));
    expect(
      at(incidentChartWindow(opened, resolved, late).to),
      const Duration(minutes: 75),
    );
  });

  test('a percentage is written the way the language writes it', () {
    expect(formatPercent(0.971, digits: 1), '97.1%');
    percentLanguage = 'tr';
    expect(formatPercent(0.971, digits: 1), '%97,1');
    expect(formatPercent(0.5, digits: 1), '%50');
    expect(formatPercent(null), '–');
  });
}
