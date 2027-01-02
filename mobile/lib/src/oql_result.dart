// From the answer of a query to what a chart draws: a port of
// web/src/lib/oql-result.ts, so that the same widget says the same thing in
// both consoles.
import 'dart:math' as math;

import 'api/schema.g.dart';

/// One line, area or set of bars.
class ChartSeries {
  const ChartSeries(
    this.label,
    this.points, {
    this.dashed = false,
    this.facets,
  });

  final String label;

  /// Time in milliseconds and value; null where there was no measurement.
  final List<(double, double?)> points;

  /// The same query over the range it is compared with.
  final bool dashed;

  /// What a tap filters by. Null for the compared range.
  final List<String>? facets;
}

String seriesLabel(List<OqlColumn> columns, List<String> facets, int column) {
  final f = facets.join(' · ');
  final name = column < columns.length ? columns[column].name : '';
  if (f.isEmpty) return name;
  return columns.length > 1 ? '$f · $name' : f;
}

List<ChartSeries> chartSeries(OqlResult r, String previousLabel) {
  final used = <String, int>{};
  ChartSeries one(OqlSeries s, {bool previous = false}) {
    var label = seriesLabel(r.columns, s.facets, s.column);
    if (previous) label = '$label ($previousLabel)';
    final n = used[label] = (used[label] ?? 0) + 1;
    return ChartSeries(
      n > 1 ? '$label ($n)' : label,
      [
        for (final p in s.points)
          if (p.isNotEmpty && p[0] != null)
            (p[0]!, p.length > 1 && (p[1]?.isFinite ?? false) ? p[1] : null),
      ],
      dashed: previous,
      facets: previous || s.facets.isEmpty ? null : s.facets,
    );
  }

  return [
    for (final s in r.series) one(s),
    for (final s in r.compare?.series ?? const <OqlSeries>[])
      one(s, previous: true),
  ];
}

/// One group with its values, and those of the compared range if there is one.
class SummaryRow {
  const SummaryRow(this.facets, this.values, this.previous);

  final List<String> facets;
  final List<Object?> values;
  final List<Object?>? previous;
}

const _summable = {'count', 'sum', 'rate', 'uniquecount'};

/// One value of a series: the total of what can be added up, else the last.
double? _collapsed(OqlSeries s, String function) {
  final known = [
    for (final p in s.points)
      if (p.length > 1 && (p[1]?.isFinite ?? false)) p[1]!,
  ];
  if (known.isEmpty) return null;
  return _summable.contains(function.toLowerCase())
      ? known.reduce((a, b) => a + b)
      : known.last;
}

Map<String, SummaryRow> _groups(OqlResult r, List<OqlSeries> series) {
  final out = <String, SummaryRow>{};
  for (final s in series) {
    final row = out.putIfAbsent(
      _key(s.facets),
      () => SummaryRow(s.facets, List.filled(r.columns.length, null), null),
    );
    if (s.column < r.columns.length) {
      row.values[s.column] = _collapsed(s, r.columns[s.column].function);
    }
  }
  return out;
}

String _key(List<String> facets) => facets.join('\u0000');

String bucketLabel(double from, double to) {
  String n(double v) {
    final rounded = (v * 1000).round() / 1000;
    return rounded == rounded.roundToDouble()
        ? '${rounded.round()}'
        : '$rounded';
  }

  return '${n(from)}–${n(to)}';
}

/// Column names of [summarize]; a histogram has one, its count.
List<String> summaryColumns(OqlResult r) => r.kind == OqlResultKind.histogram
    ? const ['count']
    : [for (final c in r.columns) c.name];

/// One row per group, per group of series, or per bucket.
List<SummaryRow> summarize(OqlResult r) {
  final compare = r.compare;
  List<Object?> none() => List.filled(r.columns.length, null);
  switch (r.kind) {
    case OqlResultKind.histogram:
      return [
        for (final (i, b) in r.buckets.indexed)
          SummaryRow(
            [bucketLabel(b.from, b.to)],
            [b.count.toDouble()],
            compare == null
                ? null
                : [
                    i < compare.buckets.length
                        ? compare.buckets[i].count.toDouble()
                        : null,
                  ],
          ),
      ];
    case OqlResultKind.timeseries:
      final now = _groups(r, r.series);
      final before = compare == null ? null : _groups(r, compare.series);
      return [
        for (final e in now.entries)
          SummaryRow(
            e.value.facets,
            e.value.values,
            before == null ? null : before[e.key]?.values ?? none(),
          ),
      ];
    default:
      final before = compare == null
          ? null
          : {for (final row in compare.rows) _key(row.facets): row.values};
      return [
        for (final row in r.rows)
          SummaryRow(
            row.facets,
            row.values,
            before == null ? null : before[_key(row.facets)] ?? none(),
          ),
      ];
  }
}

double? numberOf(Object? v) =>
    v is num && v.toDouble().isFinite ? v.toDouble() : null;

/// Change in percent, null where it cannot be worked out.
double? deltaPercent(Object? now, Object? before) {
  final (a, b) = (numberOf(now), numberOf(before));
  if (a == null || b == null || b == 0) return null;
  return (a - b) / b.abs() * 100;
}

/// `critical`, `warning` or null. A value at or above a threshold is over it;
/// with critical below warning, lower is worse.
DashboardThresholdSeverity? thresholdState(
  Object? value,
  List<DashboardThreshold> thresholds,
) {
  final v = numberOf(value);
  if (v == null) return null;
  List<double> of(DashboardThresholdSeverity s) => [
    for (final t in thresholds)
      if (t.severity == s) t.value,
  ];
  final critical = of(DashboardThresholdSeverity.critical);
  final warning = of(DashboardThresholdSeverity.warning);
  final down =
      critical.isNotEmpty &&
      warning.isNotEmpty &&
      critical.reduce(math.min) < warning.reduce(math.min);
  bool over(List<double> limits) => limits.any((t) => down ? v <= t : v >= t);
  if (over(critical)) return DashboardThresholdSeverity.critical;
  if (over(warning)) return DashboardThresholdSeverity.warning;
  return null;
}

int _firstNumber(OqlResult r) {
  final i = r.columns.indexWhere((c) => c.type == OqlColumnType.number);
  return i < 0 ? 0 : i;
}

class BarItem {
  const BarItem(this.label, this.value, this.previous, {this.facets});

  final String label;
  final double value;
  final double? previous;
  final List<String>? facets;
}

/// One bar per group, per column of a single row, or per bucket.
List<BarItem> barItems(OqlResult r) {
  final rows = summarize(r);
  Object? at(List<Object?>? l, int i) =>
      l != null && i < l.length ? l[i] : null;
  if (r.kind == OqlResultKind.single) {
    if (rows.isEmpty) return const [];
    return [
      for (final (i, c) in r.columns.indexed)
        if (numberOf(at(rows.first.values, i)) case final v?)
          BarItem(c.name, v, numberOf(at(rows.first.previous, i))),
    ];
  }
  final histogram = r.kind == OqlResultKind.histogram;
  final column = histogram ? 0 : _firstNumber(r);
  return [
    for (final row in rows)
      if (numberOf(at(row.values, column)) case final v?)
        BarItem(
          row.facets.join(' · '),
          v,
          numberOf(at(row.previous, column)),
          facets: histogram ? null : row.facets,
        ),
  ];
}

/// The positive bars, largest first, with the small ones put together.
List<BarItem> pieSlices(OqlResult r, String other, {int max = 8}) {
  final items = [
    for (final b in barItems(r))
      if (b.value > 0) b,
  ]..sort((a, b) => b.value.compareTo(a.value));
  if (items.length <= max) return items;
  final rest = items.skip(max).fold(0.0, (sum, b) => sum + b.value);
  return [...items.take(max), BarItem(other, rest, null)];
}

class HeatmapRow {
  const HeatmapRow(this.label, this.cells, {this.facets});

  final String label;
  final List<double?> cells;
  final List<String>? facets;
}

/// Groups by buckets. The columns are times in milliseconds, or the names of
/// the buckets of a histogram.
class HeatmapModel {
  const HeatmapModel(this.rows, this.times, this.buckets, this.max);

  final List<HeatmapRow> rows;
  final List<double> times;
  final List<String> buckets;
  final double max;

  int get length => times.isEmpty ? buckets.length : times.length;
}

/// Null when the answer has no second dimension to draw.
HeatmapModel? heatmapModel(OqlResult r) {
  double most(Iterable<double?> cells) =>
      cells.fold(0.0, (m, v) => v != null && v > m ? v : m);
  if (r.kind == OqlResultKind.histogram) {
    final cells = [for (final b in r.buckets) b.count.toDouble()];
    return HeatmapModel(
      [HeatmapRow('count', cells)],
      const [],
      [for (final b in r.buckets) bucketLabel(b.from, b.to)],
      most(cells),
    );
  }
  if (r.kind != OqlResultKind.timeseries) return null;
  final column = _firstNumber(r);
  final series = [
    for (final s in chartSeries(r, ''))
      if (!s.dashed) s,
  ];
  // chartSeries keeps the order of the answer, compared series come after it.
  final wanted = [
    for (final (i, s) in r.series.indexed)
      if (s.column == column) (s, series[i].points),
  ];
  final times = {
    for (final (_, points) in wanted)
      for (final (t, _) in points) t,
  }.toList()..sort();
  final index = {for (final (i, t) in times.indexed) t: i};
  final rows = [
    for (final (s, points) in wanted)
      () {
        final cells = List<double?>.filled(times.length, null);
        for (final (t, v) in points) {
          cells[index[t]!] = v;
        }
        final name = s.facets.join(' · ');
        return HeatmapRow(
          name.isNotEmpty || column >= r.columns.length
              ? name
              : r.columns[column].name,
          cells,
          facets: s.facets.isEmpty ? null : s.facets,
        );
      }(),
  ];
  return HeatmapModel(
    rows,
    times,
    const [],
    most(rows.expand((row) => row.cells)),
  );
}

bool isEmptyResult(OqlResult r) => switch (r.kind) {
  OqlResultKind.timeseries => r.series.isEmpty,
  OqlResultKind.histogram => r.buckets.isEmpty,
  _ => r.rows.isEmpty,
};

/// How an answer looks when nobody chose: the web console's rule.
DashboardVisualization visualizationFor(OqlResultKind kind) => switch (kind) {
  OqlResultKind.timeseries => DashboardVisualization.line,
  OqlResultKind.single => DashboardVisualization.billboard,
  _ => DashboardVisualization.bar,
};
