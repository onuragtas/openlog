// The small charts of the start page, drawn by hand like the sparkline: a few
// lines over a band, with an axis, and the values under a finger.
import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:intl/intl.dart' show DateFormat;

import '../../l10n/app_localizations.dart';
import '../chart_scale.dart';
import 'theme.dart';

/// Lines that are told apart, in this order: neighbours stay distinct with a
/// color vision deficiency (web/src/index.css `--series-*`).
Color seriesColor(BuildContext context, int slot) =>
    (Theme.of(context).brightness == Brightness.dark
    ? const [
        Color(0xFF3B82F6),
        Color(0xFFEA580C),
        Color(0xFF0891B2),
        Color(0xFFDB2777),
        Color(0xFF65A30D),
        Color(0xFF8B5CF6),
      ]
    : const [
        Color(0xFF2563EB),
        Color(0xFFEA580C),
        Color(0xFF0891B2),
        Color(0xFFDB2777),
        Color(0xFF65A30D),
        Color(0xFF7C3AED),
      ])[slot % 6];

class ChartLine {
  const ChartLine(this.name, this.color, this.values, {this.dashed = false});

  final String name;
  final Color color;
  final List<double?> values;
  final bool dashed;
}

class ChartBand {
  const ChartBand(this.name, this.low, this.high);

  final String name;
  final List<double?> low;
  final List<double?> high;
}

class OverviewChart extends StatefulWidget {
  const OverviewChart({
    super.key,
    required this.times,
    required this.lines,
    required this.format,
    required this.label,
    this.band,
    this.cap,
    this.bytes = false,
    this.zero = true,
    this.height = 112,
  });

  /// Unix milliseconds of each value.
  final List<int> times;
  final List<ChartLine> lines;
  final ChartBand? band;
  final String Function(double) format;

  /// What the chart says, for who does not see it.
  final String label;

  /// The most the axis can show, such as 1 for a share.
  final double? cap;
  final bool bytes;

  /// Starts the axis at zero. Without it the chart shows the shape of a small
  /// change.
  final bool zero;
  final double height;

  @override
  State<OverviewChart> createState() => _OverviewChartState();
}

class _OverviewChartState extends State<OverviewChart> {
  int? _at;

  @override
  void didUpdateWidget(OverviewChart old) {
    super.didUpdateWidget(old);
    if (old.times.length != widget.times.length) _at = null;
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = colorsOf(context);
    final w = widget;
    final range = extentOf([
      for (final line in w.lines) line.values,
      if (w.band case final b?) ...[b.low, b.high],
    ]);
    if (range == null) {
      return Semantics(
        label: w.label,
        child: SizedBox(
          height: w.height,
          child: Center(
            child: Text(
              l.overviewChartEmpty,
              style: TextStyle(fontSize: 12, color: c.mutedForeground),
            ),
          ),
        ),
      );
    }
    var lo = 0.0;
    var hi = 1.0;
    if (w.zero) {
      hi = math.min(
        w.cap ?? double.infinity,
        niceMax(range.$2, bytes: w.bytes),
      );
    } else {
      var pad = (range.$2 - range.$1) * 0.12;
      if (pad == 0) pad = range.$2 == 0 ? 1 : range.$2.abs() * 0.1;
      lo = math.max(0, range.$1 - pad);
      hi = range.$2 + pad;
    }
    final size = math.min(13.0, MediaQuery.textScalerOf(context).scale(10));
    final axis = DefaultTextStyle.of(context).style.copyWith(
      fontSize: size,
      color: c.chartAxis,
      height: 1,
      fontWeight: FontWeight.w400,
    );
    final ticks = w.zero ? [0.0, hi / 2, hi] : const <double>[];
    final labels = [for (final v in ticks) _text(w.format(v), axis)];
    final left = labels.isEmpty
        ? 0.0
        : labels.map((t) => t.width).reduce(math.max) + 6;

    return Semantics(
      image: true,
      label: w.label,
      excludeSemantics: true,
      child: SizedBox(
        height: w.height,
        child: LayoutBuilder(
          builder: (context, box) {
            final plot = math.max(1.0, box.maxWidth - left);
            final n = w.times.length;
            void move(Offset p) {
              final i = ((p.dx - left) / plot * (n - 1)).round();
              setState(() => _at = i >= 0 && i < n ? i : null);
            }

            final at = _at;
            final x = at == null || n < 2 ? 0.0 : left + at / (n - 1) * plot;
            return GestureDetector(
              behavior: HitTestBehavior.opaque,
              onTapDown: (d) => move(d.localPosition),
              onLongPressStart: (d) => move(d.localPosition),
              onLongPressMoveUpdate: (d) => move(d.localPosition),
              child: Stack(
                clipBehavior: Clip.none,
                children: [
                  Positioned.fill(
                    child: CustomPaint(
                      painter: _ChartPainter(
                        lines: w.lines,
                        band: w.band,
                        lo: lo,
                        hi: hi,
                        left: left,
                        labels: labels,
                        ticks: ticks,
                        times: [
                          for (final t in _marks(l, w.times)) _text(t, axis),
                        ],
                        at: at,
                        colors: c,
                        axisHeight: size + 6,
                      ),
                    ),
                  ),
                  if (at != null)
                    Positioned(
                      top: 0,
                      left: x > box.maxWidth / 2 ? null : x + 10,
                      right: x > box.maxWidth / 2
                          ? box.maxWidth - x + 10
                          : null,
                      child: _values(l, c, at, box.maxWidth),
                    ),
                ],
              ),
            );
          },
        ),
      ),
    );
  }

  Widget _values(L l, AppColors c, int at, double width) {
    final style = TextStyle(fontSize: 12, color: c.cardForeground);
    Widget row(Widget mark, String name, String value) => Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        mark,
        const SizedBox(width: 6),
        Flexible(
          child: Text(name, style: style, overflow: TextOverflow.ellipsis),
        ),
        const SizedBox(width: 8),
        Text(value, style: style.copyWith(fontWeight: FontWeight.w600)),
      ],
    );
    final b = widget.band;
    final low = b == null ? null : b.low[at];
    final high = b == null ? null : b.high[at];
    return IgnorePointer(
      child: Container(
        constraints: BoxConstraints(maxWidth: width * 0.6),
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
        decoration: BoxDecoration(
          color: c.card,
          border: Border.all(color: c.border),
          borderRadius: BorderRadius.circular(Radii.md),
          boxShadow: const [BoxShadow(blurRadius: 6, color: Color(0x22000000))],
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              DateFormat(
                'd MMM HH:mm',
                l.localeName,
              ).format(DateTime.fromMillisecondsSinceEpoch(widget.times[at])),
              style: style.copyWith(color: c.mutedForeground),
            ),
            for (final line in widget.lines)
              if (line.values[at] case final v?)
                row(
                  ChartMark(color: line.color, dashed: line.dashed),
                  line.name,
                  widget.format(v),
                ),
            if (b != null && low != null && high != null)
              row(
                const ChartMark.band(),
                b.name,
                '${widget.format(low)} – ${widget.format(high)}',
              ),
          ],
        ),
      ),
    );
  }

  static TextPainter _text(String s, TextStyle style) => TextPainter(
    text: TextSpan(text: s, style: style),
    textDirection: TextDirection.ltr,
  )..layout();

  static List<String> _marks(L l, List<int> times) {
    if (times.length < 2) return const [];
    final long = times.last - times.first > 2 * 86400000;
    final f = DateFormat(long ? 'E d' : 'HH:mm', l.localeName);
    return [
      for (final i in [0, (times.length - 1) ~/ 2, times.length - 1])
        f.format(DateTime.fromMillisecondsSinceEpoch(times[i])),
    ];
  }
}

/// The mark of a line or the band, for a legend.
class ChartMark extends StatelessWidget {
  const ChartMark({super.key, required this.color, this.dashed = false})
    : band = false;
  const ChartMark.band({super.key}) : color = null, dashed = false, band = true;

  final Color? color;
  final bool dashed;
  final bool band;

  @override
  Widget build(BuildContext context) {
    if (band) {
      return Container(
        width: 12,
        height: 10,
        decoration: BoxDecoration(
          color: colorsOf(context).chartAxis.withValues(alpha: 0.25),
          borderRadius: BorderRadius.circular(2),
        ),
      );
    }
    if (dashed) {
      return Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Container(width: 5, height: 2, color: color),
          const SizedBox(width: 2),
          Container(width: 5, height: 2, color: color),
        ],
      );
    }
    return Container(width: 12, height: 2, color: color);
  }
}

class _ChartPainter extends CustomPainter {
  _ChartPainter({
    required this.lines,
    required this.band,
    required this.lo,
    required this.hi,
    required this.left,
    required this.labels,
    required this.ticks,
    required this.times,
    required this.at,
    required this.colors,
    required this.axisHeight,
  });

  final List<ChartLine> lines;
  final ChartBand? band;
  final double lo;
  final double hi;
  final double left;
  final List<TextPainter> labels;
  final List<double> ticks;
  final List<TextPainter> times;
  final int? at;
  final AppColors colors;
  final double axisHeight;

  @override
  void paint(Canvas canvas, Size size) {
    const top = 6.0;
    final bottom = size.height - axisHeight;
    final plot = size.width - left;
    final n = lines.isEmpty ? band?.low.length ?? 0 : lines.first.values.length;
    double x(int i) => n < 2 ? left + plot / 2 : left + i / (n - 1) * plot;
    double y(double v) =>
        bottom -
        (v.clamp(lo, hi) - lo) / (hi == lo ? 1 : hi - lo) * (bottom - top);

    final grid = Paint()
      ..color = colors.chartGrid
      ..strokeWidth = 1;
    for (var i = 0; i < ticks.length; i++) {
      final at = y(ticks[i]);
      canvas.drawLine(Offset(left, at), Offset(size.width, at), grid);
      labels[i].paint(
        canvas,
        Offset(left - 6 - labels[i].width, at - labels[i].height / 2),
      );
    }
    for (var i = 0; i < times.length; i++) {
      final t = times[i];
      final dx = switch (i) {
        0 => left,
        1 => x((n - 1) ~/ 2) - t.width / 2,
        _ => size.width - t.width,
      };
      t.paint(canvas, Offset(dx, size.height - t.height));
    }

    if (band case final b?) {
      final path = Path();
      for (final (from, to) in stretches(b.low, b.high)) {
        path.moveTo(x(from), y(b.high[from]!));
        for (var i = from + 1; i <= to; i++) {
          path.lineTo(x(i), y(b.high[i]!));
        }
        for (var i = to; i >= from; i--) {
          path.lineTo(x(i), y(b.low[i]!));
        }
        path.close();
      }
      canvas.drawPath(
        path,
        Paint()..color = colors.chartAxis.withValues(alpha: 0.18),
      );
    }

    for (final line in lines) {
      final paint = Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = line.dashed ? 1.5 : 2
        ..strokeJoin = StrokeJoin.round
        ..strokeCap = StrokeCap.round
        ..color = line.color;
      final v = line.values;
      for (final (from, to) in stretches(v, v)) {
        if (from == to) {
          // Alone between two gaps: a dot, or it would not be seen.
          canvas.drawCircle(
            Offset(x(from), y(v[from]!)),
            1.5,
            Paint()..color = line.color,
          );
          continue;
        }
        final path = Path()..moveTo(x(from), y(v[from]!));
        for (var i = from + 1; i <= to; i++) {
          path.lineTo(x(i), y(v[i]!));
        }
        if (!line.dashed) {
          canvas.drawPath(path, paint);
          continue;
        }
        for (final m in path.computeMetrics()) {
          for (var d = 0.0; d < m.length; d += 7) {
            canvas.drawPath(m.extractPath(d, math.min(d + 4, m.length)), paint);
          }
        }
      }
    }

    if (at case final i?) {
      canvas.drawLine(
        Offset(x(i), top),
        Offset(x(i), bottom),
        Paint()..color = colors.chartAxis.withValues(alpha: 0.6),
      );
      for (final line in lines) {
        final v = line.values[i];
        if (v == null) continue;
        final p = Offset(x(i), y(v));
        canvas.drawCircle(p, 6, Paint()..color = colors.card);
        canvas.drawCircle(p, 4, Paint()..color = line.color);
      }
    }
  }

  @override
  bool shouldRepaint(_ChartPainter old) => true;
}

/// Findings by day: opened ones upwards, fixed ones downwards, so that the
/// direction says the same as the color.
class DayBars extends StatelessWidget {
  const DayBars({
    super.key,
    required this.opened,
    required this.fixed,
    required this.label,
  });

  final List<int> opened;
  final List<int> fixed;
  final String label;

  @override
  Widget build(BuildContext context) => Semantics(
    image: true,
    label: label,
    child: SizedBox(
      height: 84,
      width: double.infinity,
      child: CustomPaint(
        painter: _DayBarsPainter(
          opened,
          fixed,
          seriesColor(context, 1),
          colorsOf(context).primary,
          colorsOf(context).chartAxis.withValues(alpha: 0.5),
        ),
      ),
    ),
  );
}

class _DayBarsPainter extends CustomPainter {
  _DayBarsPainter(this.opened, this.fixed, this.up, this.down, this.line);

  final List<int> opened;
  final List<int> fixed;
  final Color up;
  final Color down;
  final Color line;

  @override
  void paint(Canvas canvas, Size size) {
    final n = math.max(opened.length, fixed.length);
    if (n == 0) return;
    final most = [...opened, ...fixed].reduce(math.max);
    final max = niceMax(most.toDouble());
    final slot = size.width / n;
    final bar = (slot - 2).clamp(2.0, 12.0);
    final mid = size.height / 2;
    double h(int v) => v == 0 ? 0 : math.max(2, v / max * (mid - 2));
    for (var i = 0; i < n; i++) {
      final x = i * slot + (slot - bar) / 2;
      canvas.drawRect(
        Rect.fromLTWH(x, mid - h(opened[i]), bar, h(opened[i])),
        Paint()..color = up,
      );
      canvas.drawRect(
        Rect.fromLTWH(x, mid + 1, bar, h(fixed[i])),
        Paint()..color = down,
      );
    }
    canvas.drawLine(
      Offset(0, mid + 0.5),
      Offset(size.width, mid + 0.5),
      Paint()..color = line,
    );
  }

  @override
  bool shouldRepaint(_DayBarsPainter old) =>
      old.opened != opened || old.fixed != fixed || old.up != up;
}
