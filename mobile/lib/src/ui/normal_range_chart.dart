// A curve with its normal range shaded, drawn by hand like the sparkline, and
// with what a curve needs to be read: the scale, the hours, and a finger that
// asks for one moment.
import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import 'theme.dart';

class NormalRangeChart extends StatefulWidget {
  const NormalRangeChart({
    super.key,
    required this.points,
    required this.format,
    required this.label,
    this.marks = const [],
  });

  final List<AnomalyPoint> points;

  /// A value in its unit.
  final String Function(double) format;

  /// What a screen reader says of it.
  final String label;

  /// Moments to draw a line at, such as the beginning.
  final List<DateTime> marks;

  @override
  State<NormalRangeChart> createState() => _NormalRangeChartState();
}

class _NormalRangeChartState extends State<NormalRangeChart> {
  int? _at;

  void _touch(Offset p, double width) {
    final n = widget.points.length;
    if (n < 2) return;
    final i = (p.dx / width * (n - 1)).round().clamp(0, n - 1);
    if (i != _at) setState(() => _at = i);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final colors = colorsOf(context);
    final small = Theme.of(
      context,
    ).textTheme.bodySmall?.copyWith(color: colors.mutedForeground);
    final points = widget.points;
    final shown = points[_at ?? points.length - 1];
    final low = shown.normalLow;
    final high = shown.normalHigh;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        // The moment under the finger, or the last one.
        Wrap(
          key: const Key('range-chart-moment'),
          spacing: 12,
          runSpacing: 2,
          children: [
            Text(_moment(shown.t), style: small),
            Text(
              '${l.anomaliesValue}: '
              '${shown.value == null ? '–' : widget.format(shown.value!)}',
              style: small?.copyWith(color: colors.primary),
            ),
            if (low != null && high != null)
              Text(
                '${l.anomaliesNormalRange}: '
                '${widget.format(low)} – ${widget.format(high)}',
                style: small,
              ),
          ],
        ),
        const SizedBox(height: 8),
        LayoutBuilder(
          builder: (context, box) => GestureDetector(
            onTapDown: (d) => _touch(d.localPosition, box.maxWidth),
            onHorizontalDragUpdate: (d) =>
                _touch(d.localPosition, box.maxWidth),
            child: Semantics(
              label: widget.label,
              image: true,
              child: SizedBox(
                height: 190,
                width: box.maxWidth,
                child: CustomPaint(
                  painter: _RangePainter(
                    points: points,
                    marks: widget.marks,
                    at: _at,
                    line: colors.primary,
                    band: colors.chartAxis.withValues(alpha: 0.22),
                    grid: colors.chartGrid,
                    mark: colors.chartAxis,
                    format: widget.format,
                    text: small ?? const TextStyle(fontSize: 12),
                    scaler: MediaQuery.textScalerOf(context),
                  ),
                ),
              ),
            ),
          ),
        ),
        const SizedBox(height: 4),
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            Text(_moment(points.first.t), style: small),
            Text(_moment(points.last.t), style: small),
          ],
        ),
      ],
    );
  }
}

String _moment(DateTime t) {
  String two(int v) => v.toString().padLeft(2, '0');
  final l = t.toLocal();
  return '${two(l.day)}.${two(l.month)} ${two(l.hour)}:${two(l.minute)}';
}

class _RangePainter extends CustomPainter {
  _RangePainter({
    required this.points,
    required this.marks,
    required this.at,
    required this.line,
    required this.band,
    required this.grid,
    required this.mark,
    required this.format,
    required this.text,
    required this.scaler,
  });

  final List<AnomalyPoint> points;
  final List<DateTime> marks;
  final int? at;
  final Color line;
  final Color band;
  final Color grid;
  final Color mark;
  final String Function(double) format;
  final TextStyle text;
  final TextScaler scaler;

  @override
  void paint(Canvas canvas, Size size) {
    if (points.length < 2 || size.width <= 0) return;
    var top = 0.0;
    for (final p in points) {
      top = math.max(top, math.max(p.value ?? 0, p.normalHigh ?? 0));
    }
    if (top <= 0) top = 1;
    top *= 1.08;
    double x(int i) => size.width * i / (points.length - 1);
    double y(double v) => size.height * (1 - (v / top).clamp(0.0, 1.0));

    // Three lines of the scale, named on the curve's own ground.
    final gridPaint = Paint()
      ..color = grid
      ..strokeWidth = 1;
    for (final part in const [0.0, 0.5, 1.0]) {
      final h = size.height * (1 - part / 1.08);
      canvas.drawLine(Offset(0, h), Offset(size.width, h), gridPaint);
    }

    // The range, in pieces where it is known.
    var start = -1;
    for (var i = 0; i <= points.length; i++) {
      final known =
          i < points.length &&
          points[i].normalLow != null &&
          points[i].normalHigh != null;
      if (known && start < 0) start = i;
      if (known || start < 0) continue;
      if (i - start > 1) {
        final area = Path()..moveTo(x(start), y(points[start].normalHigh!));
        for (var j = start + 1; j < i; j++) {
          area.lineTo(x(j), y(points[j].normalHigh!));
        }
        for (var j = i - 1; j >= start; j--) {
          area.lineTo(x(j), y(points[j].normalLow!));
        }
        canvas.drawPath(area..close(), Paint()..color = band);
      }
      start = -1;
    }

    final from = points.first.t.millisecondsSinceEpoch;
    final span = points.last.t.millisecondsSinceEpoch - from;
    final markPaint = Paint()
      ..color = mark
      ..strokeWidth = 1;
    for (final m in marks) {
      final share = span == 0 ? 0.0 : (m.millisecondsSinceEpoch - from) / span;
      if (share < 0 || share > 1) continue;
      final dx = size.width * share;
      for (var h = 0.0; h < size.height; h += 7) {
        canvas.drawLine(Offset(dx, h), Offset(dx, h + 4), markPaint);
      }
    }

    final curve = Path();
    var gap = true;
    for (var i = 0; i < points.length; i++) {
      final v = points[i].value;
      if (v == null) {
        gap = true;
        continue;
      }
      gap ? curve.moveTo(x(i), y(v)) : curve.lineTo(x(i), y(v));
      gap = false;
    }
    canvas.drawPath(
      curve,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 2
        ..strokeJoin = StrokeJoin.round
        ..color = line,
    );

    final chosen = at;
    if (chosen != null && chosen < points.length) {
      canvas.drawLine(
        Offset(x(chosen), 0),
        Offset(x(chosen), size.height),
        markPaint,
      );
      if (points[chosen].value case final v?) {
        canvas.drawCircle(Offset(x(chosen), y(v)), 4, Paint()..color = line);
      }
    }

    for (final part in const [0.5, 1.0]) {
      final label = TextPainter(
        text: TextSpan(text: format(top / 1.08 * part), style: text),
        textDirection: TextDirection.ltr,
        textScaler: scaler,
        maxLines: 1,
      )..layout(maxWidth: size.width);
      label.paint(canvas, Offset(0, size.height * (1 - part / 1.08) + 1));
      label.dispose();
    }
  }

  @override
  bool shouldRepaint(_RangePainter old) =>
      !identical(old.points, points) || old.at != at || old.line != line;
}
