// What an incident page says and where it leads: a port of
// `web/src/lib/incidents.ts`, tested with the same values.
import '../l10n/app_localizations.dart';
import 'anomalies.dart';
import 'api/schema.g.dart';
import 'percent.dart';
import 'time_range.dart';

/// The parts of an incident a title needs: a row of the list and the opened
/// incident are two classes with the same fields.
class IncidentFacts {
  IncidentFacts.of(AlertIncident i)
    : this._(
        i.ruleName,
        i.summary,
        i.subject,
        i.measure,
        i.value,
        i.threshold,
        i.change,
      );
  IncidentFacts.detail(AlertIncidentDetail i)
    : this._(
        i.ruleName,
        i.summary,
        i.subject,
        i.measure,
        i.value,
        i.threshold,
        i.change,
      );
  const IncidentFacts._(
    this.ruleName,
    this.summary,
    this.subject,
    this.measure,
    this.value,
    this.threshold,
    this.change,
  );

  final String ruleName;
  final String summary;

  /// Null from an older server, as is [measure].
  final String? subject;
  final AlertMeasure? measure;
  final double? value;
  final double? threshold;

  /// What changed, for an incident without a rule.
  final AlertChange? change;
}

/// What was measured, by the name people use; null for a rule without a value.
String? incidentMetric(L l, IncidentFacts i) => switch (i.measure?.metric) {
  'system.cpu.utilization' => l.incidentMetricCpu,
  'system.memory.utilization' => l.incidentMetricMemory,
  'system.filesystem.utilization' => l.incidentMetricDisk,
  'error_rate' => l.incidentMetricErrorRate,
  'throughput' => l.incidentMetricThroughput,
  'apdex' => 'Apdex',
  'errors' => l.incidentMetricErrors,
  'avg_ms' => l.incidentMetricAvg,
  'p95_ms' => l.incidentMetricP95,
  'p99_ms' => l.incidentMetricP99,
  final other => other,
};

/// A value of the incident in its unit.
String incidentValue(IncidentFacts i, double v) => switch (i.measure?.unit) {
  AlertMeasureUnit.percent => formatPercent(v, digits: 1),
  AlertMeasureUnit.ms => '${incidentNumber(v)} ms',
  _ => incidentNumber(v),
};

/// Enough digits to be useful and not enough to be noise: a threshold of 0.05
/// and a value of 1234.5 both have to read correctly, and neither should carry
/// zeroes it does not mean -- "0.1400" reads as a precision the rule never had.
String incidentNumber(double v) {
  final abs = v.abs();
  final fixed = abs >= 100
      ? v.toStringAsFixed(0)
      : abs >= 1
      ? v.toStringAsFixed(2)
      : v.toStringAsFixed(4);
  if (!fixed.contains('.')) return fixed;
  return fixed
      .replaceFirst(RegExp(r'0+$'), '')
      .replaceFirst(RegExp(r'\.$'), '');
}

/// "web-1: CPU 94% (limit 90%)", with the value it opened with, as the
/// notification says it. Without a compared value it names the rule, and an
/// older server sends no parts, so its own sentence has to do.
String incidentTitle(L l, IncidentFacts i) {
  final subject = i.subject ?? '';
  final c = i.change;
  if (c != null && i.value != null) {
    final title = l.incidentTitleChange(
      anomalySignal(l, c.signal),
      anomalyValue(l, i.value!, c.unit),
      anomalyNormal(
        l,
        down: c.direction == AlertChangeDirection.down,
        low: c.normalLow,
        high: c.normalHigh,
        unit: c.unit,
      ),
    );
    return subject.isEmpty ? title : '$subject: $title';
  }
  final m = i.measure;
  final value = i.value;
  final limit = i.threshold;
  if (m != null && value != null && limit != null) {
    final below =
        m.operator == AlertMeasureOperator.lt ||
        m.operator == AlertMeasureOperator.lte;
    final title = (below ? l.incidentTitleBelow : l.incidentTitleAbove)(
      incidentMetric(l, i) ?? m.metric,
      incidentValue(i, value),
      incidentValue(i, limit),
    );
    return subject.isEmpty ? title : '$subject: $title';
  }
  if (subject.isNotEmpty) return '$subject: ${i.ruleName}';
  return i.summary.isEmpty ? i.ruleName : i.summary;
}

const _quarter = Duration(minutes: 15);

DateTime _until(DateTime opened, Duration after, DateTime now) {
  final end = opened.add(after);
  if (now.isBefore(opened)) return opened;
  return now.isBefore(end) ? now : end;
}

/// The logs around the moment it opened. Nothing is asked about the future.
TimeRange incidentLogsWindow(DateTime opened, DateTime now) =>
    TimeRange.absolute(
      opened.subtract(_quarter),
      _until(opened, _quarter, now),
    );

/// The changes of the day before it. The inventory is a snapshot now and then,
/// so a change is often recorded some time after it was made.
TimeRange incidentChangesWindow(DateTime opened, DateTime now) =>
    TimeRange.absolute(
      opened.subtract(const Duration(days: 1)),
      _until(opened, const Duration(hours: 1), now),
    );

/// What the chart shows: an hour before it opened until a while after it
/// ended, or until now. The history is kept for 30 days.
({DateTime from, DateTime to}) incidentChartWindow(
  DateTime opened,
  DateTime? resolved,
  DateTime now,
) {
  final to = resolved?.add(_quarter) ?? now;
  final from = opened.subtract(const Duration(hours: 1));
  final kept = to.subtract(const Duration(days: 30));
  return (from: from.isBefore(kept) ? kept : from, to: to);
}
