// The ways an answer to an OQL query can be drawn, the same eight as on the
// web. Painted by hand like the sparkline: these are lines, boxes and arcs, and
// a chart library would be a dependency for them.
import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../oql_result.dart';
import '../percent.dart';
import 'form_parts.dart' show mutedText;
import 'theme.dart';

/// Called with the values of a group somebody tapped.
typedef SelectFacets = void Function(List<String> values);

const _light = [
  0xFF2563EB, 0xFF16A34A, 0xFFD97706, 0xFFDC2626, 0xFF7C3AED, //
  0xFF0891B2, 0xFFDB2777, 0xFF65A30D, 0xFFEA580C, 0xFF4F46E5,
];
const _dark = [
  0xFF60A5FA, 0xFF4ADE80, 0xFFFBBF24, 0xFFF87171, 0xFFA78BFA, //
  0xFF22D3EE, 0xFFF472B6, 0xFFA3E635, 0xFFFB923C, 0xFF818CF8,
];

/// The color of the series at [i], the web's palette.
Color chartColor(BuildContext context, int i) {
  final p = Theme.of(context).brightness == Brightness.dark ? _dark : _light;
  return Color(p[i % p.length]);
}

/// A value in the unit of its widget, as the web writes it.
String formatOql(Object? value, DashboardUnit unit, String locale) {
  if (value is String) return value;
  final v = numberOf(value);
  if (v == null) return '–';
  String number(double n) => (NumberFormat.decimalPattern(
    locale,
  )..maximumFractionDigits = n.abs() < 10 ? 2 : 1).format(n);
  String bytes(double n) {
    const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB', 'PiB'];
    var (left, i) = (n.abs(), 0);
    while (left >= 1024 && i < units.length - 1) {
      left /= 1024;
      i++;
    }
    return '${n < 0 ? '-' : ''}${left.toStringAsFixed(i == 0 ? 0 : 1)} ${units[i]}';
  }

  return switch (unit) {
    DashboardUnit.percent => formatPercent(v, digits: v.abs() < 0.1 ? 2 : 1),
    DashboardUnit.bytes => bytes(v),
    DashboardUnit.bytesPerSec => '${bytes(v)}/s',
    DashboardUnit.ms =>
      v.abs() >= 1000 ? '${number(v / 1000)} s' : '${number(v)} ms',
    DashboardUnit.s =>
      v != 0 && v.abs() < 1 ? '${number(v * 1000)} ms' : '${number(v)} s',
    _ => number(v),
  };
}

String _two(int v) => '$v'.padLeft(2, '0');

/// A moment on the time axis; the day only when the range is longer than one.
String _clock(double ms, {required bool day}) {
  final t = DateTime.fromMillisecondsSinceEpoch(ms.round());
  final clock = '${_two(t.hour)}:${_two(t.minute)}';
  return day ? '${_two(t.day)}.${_two(t.month)} $clock' : clock;
}

/// Draws [result] as [visualization]. Without one, as fits the answer.
class OqlChart extends StatelessWidget {
  const OqlChart({
    super.key,
    required this.result,
    this.visualization,
    this.unit = DashboardUnit.empty,
    this.thresholds = const [],
    this.options = const DashboardWidgetOptions(),
    this.height = 160,
    this.rows = 10,
    this.onSelect,
  });

  final OqlResult result;
  final DashboardVisualization? visualization;
  final DashboardUnit unit;
  final List<DashboardThreshold> thresholds;
  final DashboardWidgetOptions options;

  /// Of the plot, where there is one.
  final double height;

  /// How many rows a list shows before it is asked for the rest.
  final int rows;

  /// Makes the groups tappable.
  final SelectFacets? onSelect;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    if (isEmptyResult(result)) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: 12),
        child: Text(l.oqlResultEmpty, style: mutedText(context)),
      );
    }
    final select = result.facets.isEmpty ? null : onSelect;
    final legend = options.legend != false;
    final bars = _Bars(result, unit, rows, select);
    return switch (visualization ?? visualizationFor(result.kind)) {
      DashboardVisualization.line ||
      DashboardVisualization.area ||
      DashboardVisualization.bar when result.kind != OqlResultKind.timeseries =>
        bars,
      DashboardVisualization.line => _series(l, _Style.line, legend, select),
      DashboardVisualization.area => _series(l, _Style.area, legend, select),
      DashboardVisualization.bar => _series(l, _Style.bars, legend, select),
      DashboardVisualization.billboard => _Billboard(
        result,
        unit,
        thresholds,
        select,
      ),
      DashboardVisualization.pie => _Pie(result, unit, legend, select),
      DashboardVisualization.heatmap => switch (heatmapModel(result)) {
        final m? => _Heatmap(m, unit, select),
        null => bars,
      },
      _ => _ResultTable(result, unit, rows, select),
    };
  }

  Widget _series(L l, _Style style, bool legend, SelectFacets? select) =>
      TimeChart(
        series: chartSeries(result, l.oqlResultPrevious),
        unit: unit,
        bars: style == _Style.bars,
        fill: style == _Style.area,
        stacked: style == _Style.area
            ? options.stacked != false
            : options.stacked ?? false,
        legend: legend,
        from: result.metadata.from,
        to: result.metadata.to,
        height: height,
        onSelect: select,
      );
}

enum _Style { line, area, bars }

/// Lines, areas or bars over time, with what each one is under it. Touching
/// the plot reads the values at that moment.
class TimeChart extends StatefulWidget {
  const TimeChart({
    super.key,
    required this.series,
    required this.from,
    required this.to,
    this.unit = DashboardUnit.empty,
    this.bars = false,
    this.fill = false,
    this.stacked = false,
    this.legend = true,
    this.height = 160,
    this.onSelect,
  });

  final List<ChartSeries> series;
  final DateTime from;
  final DateTime to;
  final DashboardUnit unit;
  final bool bars;
  final bool fill;
  final bool stacked;
  final bool legend;
  final double height;
  final SelectFacets? onSelect;

  @override
  State<TimeChart> createState() => _TimeChartState();
}

class _TimeChartState extends State<TimeChart> {
  static const _collapsed = 4;

  late _Plot _plot = _Plot.of(widget);
  int? _at;
  bool _all = false;

  @override
  void didUpdateWidget(TimeChart old) {
    super.didUpdateWidget(old);
    _plot = _Plot.of(widget);
    if ((_at ?? 0) >= _plot.times.length) _at = null;
  }

  void _touch(double x, double width) {
    final i = _plot.nearest(x / width);
    if (i != _at) setState(() => _at = i);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final colors = colorsOf(context);
    final small = theme.textTheme.labelSmall?.copyWith(color: colors.chartAxis);
    final plot = _plot;
    final locale = l.localeName;
    final day = widget.to.difference(widget.from).inHours >= 24;
    final at = _at;
    final shown = _all || plot.series.length <= _collapsed + 1
        ? plot.series.length
        : _collapsed;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(
              child: Text(
                formatOql(plot.top, widget.unit, locale),
                style: small,
              ),
            ),
            if (at != null)
              Text(
                _clock(plot.times[at], day: day),
                key: const Key('chart-time'),
                style: small?.copyWith(fontWeight: FontWeight.w600),
              ),
          ],
        ),
        LayoutBuilder(
          builder: (context, box) => GestureDetector(
            behavior: HitTestBehavior.opaque,
            onTapUp: (d) =>
                at != null &&
                    plot.nearest(d.localPosition.dx / box.maxWidth) == at
                ? setState(() => _at = null)
                : _touch(d.localPosition.dx, box.maxWidth),
            onHorizontalDragUpdate: (d) =>
                _touch(d.localPosition.dx, box.maxWidth),
            child: CustomPaint(
              size: Size(box.maxWidth, widget.height),
              painter: _ChartPainter(
                plot,
                colors: [
                  for (var i = 0; i < plot.series.length; i++)
                    chartColor(context, i),
                ],
                grid: colors.chartGrid,
                axis: colors.chartAxis,
                bars: widget.bars,
                fill: widget.fill,
                stacked: widget.stacked,
                at: at,
              ),
            ),
          ),
        ),
        const SizedBox(height: 2),
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            Flexible(
              child: Text(
                _clock(plot.from, day: day),
                style: small,
                overflow: TextOverflow.ellipsis,
              ),
            ),
            Flexible(
              child: Text(
                _clock(plot.to, day: day),
                style: small,
                overflow: TextOverflow.ellipsis,
              ),
            ),
          ],
        ),
        // While somebody reads a moment, its values are what the legend is for.
        if (widget.legend || at != null) ...[
          const SizedBox(height: 4),
          for (final (i, s) in plot.series.take(shown).indexed)
            _LegendRow(
              color: chartColor(context, i),
              label: s.label,
              value: formatOql(
                at == null ? plot.latest(i) : plot.values[i][at],
                widget.unit,
                locale,
              ),
              onTap: switch ((widget.onSelect, s.facets)) {
                (final select?, final facets?) => () => select(facets),
                _ => null,
              },
            ),
          if (shown < plot.series.length)
            _ShowAll(plot.series.length, () => setState(() => _all = true)),
        ],
      ],
    );
  }
}

class _LegendRow extends StatelessWidget {
  const _LegendRow({
    required this.color,
    required this.label,
    required this.value,
    this.extra,
    this.onTap,
  });

  final Color color;
  final String label;
  final String value;
  final String? extra;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme.bodySmall;
    final name = label.isEmpty ? L.of(context).oqlResultEmptyValue : label;
    return _Selectable(
      label: name,
      onTap: onTap,
      child: Padding(
        padding: EdgeInsets.symmetric(vertical: onTap == null ? 2 : 6),
        child: Row(
          children: [
            Container(
              width: 10,
              height: 10,
              decoration: BoxDecoration(
                color: color,
                borderRadius: BorderRadius.circular(3),
              ),
            ),
            const SizedBox(width: 8),
            Expanded(
              child: Text(name, style: text, overflow: TextOverflow.ellipsis),
            ),
            const SizedBox(width: 8),
            Text(value, style: text),
            if (extra != null) ...[
              const SizedBox(width: 8),
              Text(extra!, style: mutedText(context)),
            ],
          ],
        ),
      ),
    );
  }
}

/// A group that filters the dashboard when it is tapped.
class _Selectable extends StatelessWidget {
  const _Selectable({
    required this.label,
    required this.onTap,
    required this.child,
  });

  final String label;
  final VoidCallback? onTap;
  final Widget child;

  @override
  Widget build(BuildContext context) => onTap == null
      ? child
      : InkWell(
          key: Key('facet-$label'),
          onTap: onTap,
          child: Semantics(
            button: true,
            hint: L.of(context).dashboardsFiltersAdd(label),
            child: child,
          ),
        );
}

class _ShowAll extends StatelessWidget {
  const _ShowAll(this.count, this.onTap);

  final int count;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Align(
    alignment: Alignment.centerLeft,
    child: TextButton(
      key: const Key('chart-show-all'),
      onPressed: onTap,
      child: Text(L.of(context).oqlResultShowAll(count)),
    ),
  );
}

/// Every series on the same moments, and the scale they are drawn on.
class _Plot {
  _Plot(this.series, this.times, this.values, this.drawn, this.from, this.to)
    : bottom = drawn.expand((r) => r).fold(0.0, (m, v) => math.min(m, v ?? m)),
      _max = drawn.expand((r) => r).fold(0.0, (m, v) => math.max(m, v ?? m));

  factory _Plot.of(TimeChart w) {
    final times = {
      for (final s in w.series)
        for (final (t, _) in s.points) t,
    }.toList()..sort();
    final index = {for (final (i, t) in times.indexed) t: i};
    final values = [
      for (final s in w.series)
        () {
          final row = List<double?>.filled(times.length, null);
          for (final (t, v) in s.points) {
            row[index[t]!] = v;
          }
          return row;
        }(),
    ];
    var drawn = values;
    if (w.stacked) {
      final sum = List.filled(times.length, 0.0);
      drawn = [
        for (final row in values)
          [
            for (final (i, v) in row.indexed)
              if (v == null) null else sum[i] += v,
          ],
      ];
    }
    // The chosen range, so that an empty start or end is seen as one.
    final ends = [
      w.from.millisecondsSinceEpoch.toDouble(),
      w.to.millisecondsSinceEpoch.toDouble(),
      ...times,
    ];
    return _Plot(
      w.series,
      times,
      values,
      drawn,
      ends.reduce(math.min),
      ends.reduce(math.max),
    );
  }

  final List<ChartSeries> series;
  final List<double> times;
  final List<List<double?>> values;

  /// [values], added up where they are stacked.
  final List<List<double?>> drawn;
  final double from;
  final double to;
  final double bottom;
  final double _max;

  double get top => _max <= 0 ? 1 : _max * 1.1;

  double x(int i) => to == from ? 0.5 : (times[i] - from) / (to - from);
  double y(double v) => 1 - (v - bottom) / (top - bottom);

  int? nearest(double x) {
    if (times.isEmpty) return null;
    var best = 0;
    for (var i = 1; i < times.length; i++) {
      if ((this.x(i) - x).abs() < (this.x(best) - x).abs()) best = i;
    }
    return best;
  }

  double? latest(int i) =>
      values[i].lastWhere((v) => v != null, orElse: () => null);

  /// The distance between two moments, which is as wide as bars can be.
  double get step {
    var least = 1.0;
    for (var i = 1; i < times.length; i++) {
      least = math.min(least, x(i) - x(i - 1));
    }
    return times.length < 2 ? 0.1 : least;
  }
}

class _ChartPainter extends CustomPainter {
  _ChartPainter(
    this.plot, {
    required this.colors,
    required this.grid,
    required this.axis,
    required this.bars,
    required this.fill,
    required this.stacked,
    required this.at,
  });

  final _Plot plot;
  final List<Color> colors;
  final Color grid;
  final Color axis;
  final bool bars;
  final bool fill;
  final bool stacked;
  final int? at;

  @override
  void paint(Canvas canvas, Size size) {
    final lines = Paint()
      ..color = grid
      ..strokeWidth = 1;
    for (final f in const [0.0, 0.5, 1.0]) {
      final y = size.height * f;
      canvas.drawLine(Offset(0, y), Offset(size.width, y), lines);
    }
    canvas.save();
    canvas.clipRect(Offset.zero & size);
    bars ? _bars(canvas, size) : _lines(canvas, size);
    canvas.restore();
    if (at case final i?) {
      final x = plot.x(i) * size.width;
      canvas.drawLine(
        Offset(x, 0),
        Offset(x, size.height),
        Paint()
          ..color = axis
          ..strokeWidth = 1,
      );
    }
  }

  void _bars(Canvas canvas, Size size) {
    final n = plot.series.length;
    final slot = math.max(plot.step * size.width * 0.8, 1.0);
    final width = stacked ? slot : slot / n;
    final zero = plot.y(0) * size.height;
    for (var s = 0; s < n; s++) {
      final paint = Paint()
        ..color = plot.series[s].dashed
            ? colors[s].withValues(alpha: 0.4)
            : colors[s];
      for (var i = 0; i < plot.times.length; i++) {
        final v = plot.drawn[s][i];
        if (v == null) continue;
        final base = stacked
            ? plot.y(v - plot.values[s][i]!) * size.height
            : zero;
        final left =
            plot.x(i) * size.width - slot / 2 + (stacked ? 0 : s * width);
        canvas.drawRect(
          Rect.fromPoints(
            Offset(left, plot.y(v) * size.height),
            Offset(left + math.max(width, 1), base),
          ),
          paint,
        );
      }
    }
  }

  void _lines(Canvas canvas, Size size) {
    Offset point(int s, int i) =>
        Offset(plot.x(i) * size.width, plot.y(plot.drawn[s][i]!) * size.height);
    for (var s = 0; s < plot.series.length; s++) {
      final stroke = Paint()
        ..color = colors[s]
        ..style = PaintingStyle.stroke
        ..strokeWidth = 1.8
        ..strokeJoin = StrokeJoin.round;
      // A gap in the measurements is a gap in the line.
      for (final run in _runs(plot.drawn[s])) {
        final points = [for (final i in run) point(s, i)];
        if (points.length == 1) {
          canvas.drawCircle(points.first, 2, Paint()..color = colors[s]);
          continue;
        }
        if (fill && !plot.series[s].dashed) {
          final area = Path()
            ..addPolygon([
              ...points,
              for (final i in run.reversed)
                Offset(
                  plot.x(i) * size.width,
                  plot.y(stacked ? plot.drawn[s][i]! - plot.values[s][i]! : 0) *
                      size.height,
                ),
            ], true);
          canvas.drawPath(
            area,
            Paint()..color = colors[s].withValues(alpha: 0.25),
          );
        }
        final path = Path()..addPolygon(points, false);
        if (!plot.series[s].dashed) {
          canvas.drawPath(path, stroke);
          continue;
        }
        for (final metric in path.computeMetrics()) {
          for (var d = 0.0; d < metric.length; d += 9) {
            canvas.drawPath(metric.extractPath(d, d + 5), stroke);
          }
        }
      }
    }
  }

  static List<List<int>> _runs(List<double?> row) {
    final out = <List<int>>[];
    for (final (i, v) in row.indexed) {
      if (v == null) continue;
      if (i > 0 && row[i - 1] != null) {
        out.last.add(i);
      } else {
        out.add([i]);
      }
    }
    return out;
  }

  @override
  bool shouldRepaint(_ChartPainter old) =>
      !identical(old.plot, plot) ||
      old.at != at ||
      old.grid != grid ||
      old.bars != bars ||
      old.fill != fill;
}

/// "▲ 12%" against the compared range.
String _delta(Object? now, Object? before, String locale) {
  final d = deltaPercent(now, before);
  if (d == null) return '–';
  final sign = d > 0 ? '▲ ' : (d < 0 ? '▼ ' : '');
  return '$sign${formatPercent(d.abs() / 100, digits: 1)}';
}

class _Billboard extends StatelessWidget {
  const _Billboard(this.result, this.unit, this.thresholds, this.onSelect);

  final OqlResult result;
  final DashboardUnit unit;
  final List<DashboardThreshold> thresholds;
  final SelectFacets? onSelect;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final rows = summarize(result);
    final tiles = <(String, Object?, Object?, bool, List<String>?)>[];
    if (result.kind == OqlResultKind.single) {
      final row = rows.first;
      for (final (i, name) in summaryColumns(result).indexed) {
        tiles.add((
          name,
          row.values.elementAtOrNull(i),
          row.previous?.elementAtOrNull(i),
          row.previous != null,
          null,
        ));
      }
    } else {
      for (final row in rows.take(12)) {
        tiles.add((
          row.facets.join(' · '),
          row.values.firstOrNull,
          row.previous?.firstOrNull,
          row.previous != null,
          result.kind == OqlResultKind.histogram ? null : row.facets,
        ));
      }
    }
    return LayoutBuilder(
      builder: (context, box) {
        final two = tiles.length > 1 && box.maxWidth >= 260;
        final width = two ? (box.maxWidth - 8) / 2 : box.maxWidth;
        return Wrap(
          spacing: 8,
          runSpacing: 8,
          children: [
            for (final t in tiles)
              SizedBox(width: width, child: _tile(context, l, t)),
          ],
        );
      },
    );
  }

  Widget _tile(
    BuildContext context,
    L l,
    (String, Object?, Object?, bool, List<String>?) tile,
  ) {
    final (label, value, previous, compared, facets) = tile;
    final theme = Theme.of(context);
    final colors = colorsOf(context);
    final state = thresholdState(value, thresholds);
    final badge = switch (state) {
      DashboardThresholdSeverity.critical => colors.destructiveBadge,
      DashboardThresholdSeverity.warning => colors.warningBadge,
      _ => null,
    };
    final select = onSelect;
    return _Selectable(
      label: label,
      onTap: select == null || facets == null ? null : () => select(facets),
      child: Container(
        padding: badge == null
            ? const EdgeInsets.symmetric(vertical: 2)
            : const EdgeInsets.all(10),
        decoration: badge == null
            ? null
            : BoxDecoration(
                color: badge.background,
                borderRadius: BorderRadius.circular(Radii.lg),
              ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              label.isEmpty ? l.oqlResultEmptyValue : label,
              style: mutedText(context),
              overflow: TextOverflow.ellipsis,
            ),
            FittedBox(
              fit: BoxFit.scaleDown,
              alignment: Alignment.centerLeft,
              child: Text(
                formatOql(value, unit, l.localeName),
                key: const Key('billboard-value'),
                style: theme.textTheme.headlineMedium?.copyWith(
                  fontWeight: FontWeight.w600,
                  color: badge?.foreground,
                ),
              ),
            ),
            if (state != null)
              Text(
                thresholdName(l, state),
                style: theme.textTheme.labelMedium?.copyWith(
                  color: badge?.foreground,
                ),
              ),
            if (compared)
              Text(
                '${l.oqlResultPreviousValue(formatOql(previous, unit, l.localeName))}'
                '  ${_delta(value, previous, l.localeName)}',
                style: mutedText(context),
              ),
          ],
        ),
      ),
    );
  }
}

String thresholdName(L l, DashboardThresholdSeverity s) =>
    s == DashboardThresholdSeverity.critical
    ? l.oqlResultThresholdCritical
    : l.oqlResultThresholdWarning;

/// Groups as bars, which is what lines and bars without time become.
class _Bars extends StatefulWidget {
  const _Bars(this.result, this.unit, this.rows, this.onSelect);

  final OqlResult result;
  final DashboardUnit unit;
  final int rows;
  final SelectFacets? onSelect;

  @override
  State<_Bars> createState() => _BarsState();
}

class _BarsState extends State<_Bars> {
  bool _all = false;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final items = barItems(widget.result);
    final colors = colorsOf(context);
    final text = Theme.of(context).textTheme.bodySmall;
    final max = items.fold(
      0.0,
      (m, b) => math.max(m, math.max(b.value, b.previous ?? 0)),
    );
    double share(double v) => max <= 0 ? 0 : (v / max).clamp(0.0, 1.0);
    final select = widget.onSelect;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final b in _all ? items : items.take(widget.rows))
          _Selectable(
            label: b.label,
            onTap: switch (b.facets) {
              final f? when select != null => () => select(f),
              _ => null,
            },
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: 4),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Row(
                    children: [
                      Expanded(
                        child: Text(
                          b.label.isEmpty ? l.oqlResultEmptyValue : b.label,
                          style: text,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                      const SizedBox(width: 8),
                      Text(
                        formatOql(b.value, widget.unit, l.localeName),
                        style: text,
                      ),
                    ],
                  ),
                  const SizedBox(height: 3),
                  LinearProgressIndicator(
                    value: share(b.value),
                    minHeight: 7,
                    borderRadius: BorderRadius.circular(4),
                  ),
                  if (b.previous case final p?) ...[
                    const SizedBox(height: 2),
                    LinearProgressIndicator(
                      value: share(p),
                      minHeight: 3,
                      color: colors.mutedForeground.withValues(alpha: 0.5),
                      borderRadius: BorderRadius.circular(2),
                    ),
                  ],
                ],
              ),
            ),
          ),
        if (!_all && items.length > widget.rows)
          _ShowAll(items.length, () => setState(() => _all = true)),
      ],
    );
  }
}

/// A table that scrolls sideways when its columns do not fit.
class _ResultTable extends StatefulWidget {
  const _ResultTable(this.result, this.unit, this.rows, this.onSelect);

  final OqlResult result;
  final DashboardUnit unit;
  final int rows;
  final SelectFacets? onSelect;

  @override
  State<_ResultTable> createState() => _ResultTableState();
}

class _ResultTableState extends State<_ResultTable> {
  bool _all = false;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final r = widget.result;
    final rows = summarize(r);
    final histogram = r.kind == OqlResultKind.histogram;
    final groups = histogram ? [l.oqlResultBucket] : r.facets;
    final names = summaryColumns(r);
    final compare = rows.any((row) => row.previous != null);
    final text = Theme.of(context).textTheme.bodySmall;
    final select = histogram ? null : widget.onSelect;
    Widget cell(Widget child, {bool end = true}) => Padding(
      padding: const EdgeInsets.symmetric(vertical: 7, horizontal: 8),
      child: Align(
        alignment: end ? Alignment.centerRight : Alignment.centerLeft,
        child: child,
      ),
    );
    Widget head(String s, {bool end = true}) => cell(
      Text(s, style: mutedText(context)?.copyWith(fontWeight: FontWeight.w600)),
      end: end,
    );
    String value(Object? v) => formatOql(v, widget.unit, l.localeName);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SingleChildScrollView(
          key: const Key('result-table'),
          scrollDirection: Axis.horizontal,
          child: Table(
            defaultColumnWidth: const IntrinsicColumnWidth(),
            border: TableBorder(
              horizontalInside: BorderSide(
                color: Theme.of(context).colorScheme.outlineVariant,
              ),
            ),
            children: [
              TableRow(
                children: [
                  for (final g in groups) head(g, end: false),
                  for (final n in names) ...[
                    head(n),
                    if (compare) head(l.oqlResultPreviousColumn(n)),
                    if (compare) head(l.oqlResultDelta),
                  ],
                ],
              ),
              for (final row in _all ? rows : rows.take(widget.rows))
                TableRow(
                  children: [
                    for (var i = 0; i < groups.length; i++)
                      _Selectable(
                        label: row.facets.elementAtOrNull(i) ?? '',
                        onTap: select == null ? null : () => select(row.facets),
                        child: cell(
                          ConstrainedBox(
                            constraints: const BoxConstraints(maxWidth: 220),
                            child: Text(
                              switch (row.facets.elementAtOrNull(i)) {
                                null || '' => l.oqlResultEmptyValue,
                                final v => v,
                              },
                              style: text,
                              overflow: TextOverflow.ellipsis,
                            ),
                          ),
                          end: false,
                        ),
                      ),
                    for (var i = 0; i < names.length; i++) ...[
                      cell(
                        Text(value(row.values.elementAtOrNull(i)), style: text),
                      ),
                      if (compare)
                        cell(
                          Text(
                            value(row.previous?.elementAtOrNull(i)),
                            style: mutedText(context),
                          ),
                        ),
                      if (compare)
                        cell(
                          Text(
                            _delta(
                              row.values.elementAtOrNull(i),
                              row.previous?.elementAtOrNull(i),
                              l.localeName,
                            ),
                            style: mutedText(context),
                          ),
                        ),
                    ],
                  ],
                ),
            ],
          ),
        ),
        if (!_all && rows.length > widget.rows)
          _ShowAll(rows.length, () => setState(() => _all = true)),
      ],
    );
  }
}

class _Pie extends StatelessWidget {
  const _Pie(this.result, this.unit, this.legend, this.onSelect);

  final OqlResult result;
  final DashboardUnit unit;
  final bool legend;
  final SelectFacets? onSelect;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final slices = pieSlices(result, l.oqlResultOther);
    final total = slices.fold(0.0, (sum, s) => sum + s.value);
    final select = onSelect;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Center(
          child: CustomPaint(
            key: const Key('pie'),
            size: const Size.square(140),
            painter: _PiePainter(
              [for (final s in slices) s.value / total],
              [for (var i = 0; i < slices.length; i++) chartColor(context, i)],
              colorsOf(context).muted,
            ),
          ),
        ),
        const SizedBox(height: 8),
        if (legend)
          for (final (i, s) in slices.indexed)
            _LegendRow(
              color: chartColor(context, i),
              label: s.label,
              value: formatOql(s.value, unit, l.localeName),
              extra: formatPercent(s.value / total),
              onTap: switch (s.facets) {
                final f? when select != null => () => select(f),
                _ => null,
              },
            ),
      ],
    );
  }
}

class _PiePainter extends CustomPainter {
  _PiePainter(this.shares, this.colors, this.empty);

  final List<double> shares;
  final List<Color> colors;
  final Color empty;

  @override
  void paint(Canvas canvas, Size size) {
    const width = 22.0;
    final ring = (Offset.zero & size).deflate(width / 2);
    final paint = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = width
      ..color = empty;
    canvas.drawArc(ring, 0, math.pi * 2, false, paint);
    var start = -math.pi / 2;
    for (final (i, s) in shares.indexed) {
      canvas.drawArc(
        ring,
        start,
        s * math.pi * 2,
        false,
        paint..color = colors[i],
      );
      start += s * math.pi * 2;
    }
  }

  @override
  bool shouldRepaint(_PiePainter old) => true;
}

class _Heatmap extends StatefulWidget {
  const _Heatmap(this.model, this.unit, this.onSelect);

  final HeatmapModel model;
  final DashboardUnit unit;
  final SelectFacets? onSelect;

  @override
  State<_Heatmap> createState() => _HeatmapState();
}

class _HeatmapState extends State<_Heatmap> {
  (int, int)? _at;

  String _column(int i) {
    final m = widget.model;
    if (m.times.isEmpty) return m.buckets[i];
    final day = m.times.last - m.times.first >= 86400000;
    return _clock(m.times[i], day: day);
  }

  @override
  void didUpdateWidget(_Heatmap old) {
    super.didUpdateWidget(old);
    _at = null;
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final m = widget.model;
    final scheme = Theme.of(context).colorScheme;
    final small = Theme.of(context).textTheme.labelSmall;
    final at = _at;
    final select = widget.onSelect;
    return Column(
      key: const Key('heatmap'),
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (r, row) in m.rows.indexed)
          Row(
            children: [
              Expanded(
                flex: 2,
                child: _Selectable(
                  label: row.label,
                  onTap: switch (row.facets) {
                    final f? when select != null => () => select(f),
                    _ => null,
                  },
                  child: Padding(
                    padding: const EdgeInsets.only(right: 8, top: 4, bottom: 4),
                    child: Text(
                      row.label.isEmpty ? l.oqlResultEmptyValue : row.label,
                      style: small,
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                ),
              ),
              Expanded(
                flex: 5,
                child: LayoutBuilder(
                  builder: (context, box) => GestureDetector(
                    onTapDown: (d) => setState(
                      () => _at = (
                        r,
                        (d.localPosition.dx / box.maxWidth * m.length)
                            .floor()
                            .clamp(0, m.length - 1),
                      ),
                    ),
                    child: CustomPaint(
                      size: Size(box.maxWidth, 22),
                      painter: _HeatRowPainter(
                        row.cells,
                        m.max,
                        scheme.primary,
                        colorsOf(context).muted,
                      ),
                    ),
                  ),
                ),
              ),
            ],
          ),
        if (m.length > 0)
          Row(
            children: [
              const Spacer(flex: 2),
              Expanded(
                flex: 5,
                child: Row(
                  mainAxisAlignment: MainAxisAlignment.spaceBetween,
                  children: [
                    Flexible(
                      child: Text(
                        _column(0),
                        style: small,
                        overflow: TextOverflow.ellipsis,
                      ),
                    ),
                    Flexible(
                      child: Text(
                        _column(m.length - 1),
                        style: small,
                        overflow: TextOverflow.ellipsis,
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
        if (at != null)
          Padding(
            padding: const EdgeInsets.only(top: 6),
            child: Text(
              '${m.rows[at.$1].label} · ${_column(at.$2)}: '
              '${formatOql(m.rows[at.$1].cells[at.$2], widget.unit, l.localeName)}',
              key: const Key('heatmap-value'),
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ),
      ],
    );
  }
}

class _HeatRowPainter extends CustomPainter {
  _HeatRowPainter(this.cells, this.max, this.color, this.empty);

  final List<double?> cells;
  final double max;
  final Color color;
  final Color empty;

  @override
  void paint(Canvas canvas, Size size) {
    if (cells.isEmpty) return;
    final w = size.width / cells.length;
    for (final (i, v) in cells.indexed) {
      final share = v == null || max <= 0 ? 0.0 : (v / max).clamp(0.0, 1.0);
      canvas.drawRect(
        Rect.fromLTWH(i * w, 1, w > 3 ? w - 1 : w, size.height - 2),
        Paint()
          ..color = v == null
              ? empty
              : color.withValues(alpha: 0.08 + share * 0.9),
      );
    }
  }

  @override
  bool shouldRepaint(_HeatRowPainter old) => old.cells != cells;
}

/// Compact numbers: a value in a list is read at a glance, and 1234567 is not.
String formatNumber(double v) {
  // Zero is zero. The branches below would render it "0.00", which reads as a
  // measurement that came out very small rather than as nothing at all.
  if (v == 0) return '0';
  final abs = v.abs();
  if (abs >= 1e9) return '${(v / 1e9).toStringAsFixed(1)}B';
  if (abs >= 1e6) return '${(v / 1e6).toStringAsFixed(1)}M';
  if (abs >= 1e3) return '${(v / 1e3).toStringAsFixed(1)}k';
  // A count is a count: four page views are "4", not "4.0". The decimals
  // below are for the measurements that have them.
  if (v == v.roundToDouble()) return v.toStringAsFixed(0);
  if (abs >= 10) return v.toStringAsFixed(0);
  if (abs >= 1) return v.toStringAsFixed(1);
  return v.toStringAsFixed(2);
}
