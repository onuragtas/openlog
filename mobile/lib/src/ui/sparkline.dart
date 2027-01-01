// A line, drawn by hand.
//
// CustomPainter rather than a charting package: this draws one polyline with
// no axes, legend, tooltip or interaction, and a chart library would be a
// dependency, a licence and an upgrade treadmill for forty lines of code.
import 'package:flutter/material.dart';

class Sparkline extends StatelessWidget {
  const Sparkline({
    super.key,
    required this.values,
    required this.color,
    this.minimum,
    this.maximum,
    this.limit,
    this.limitColor,
  });

  final List<double> values;
  final Color color;

  /// A scale given from outside, for two lines that have to be read
  /// against each other: the idle part of a bill drawn to its own maximum
  /// would look the size of the whole bill.
  final double? minimum;
  final double? maximum;

  /// A horizontal line to read the values against, such as an alert's
  /// threshold. It is always within the scale.
  final double? limit;
  final Color? limitColor;

  @override
  Widget build(BuildContext context) => CustomPaint(
    painter: _SparklinePainter(
      values,
      color,
      minimum,
      maximum,
      limit,
      limitColor ?? color,
    ),
    size: Size.infinite,
  );
}

class _SparklinePainter extends CustomPainter {
  _SparklinePainter(
    this.values,
    this.color,
    this.minimum,
    this.maximum,
    this.limit,
    this.limitColor,
  );

  final List<double> values;
  final Color color;
  final double? minimum;
  final double? maximum;
  final double? limit;
  final Color limitColor;

  @override
  void paint(Canvas canvas, Size size) {
    if (values.length < 2 || size.width <= 0 || size.height <= 0) return;

    var min = minimum ?? values.first;
    var max = maximum ?? values.first;
    if (minimum == null || maximum == null) {
      for (final v in values) {
        if (minimum == null && v < min) min = v;
        if (maximum == null && v > max) max = v;
      }
    }
    final line = limit;
    if (line != null) {
      if (line < min) min = line;
      if (line > max) max = line;
    }
    // A flat line is drawn through the middle rather than at the bottom: a
    // constant series is not the same as a series at zero.
    final span = max - min;
    final path = Path();
    for (var i = 0; i < values.length; i++) {
      final x = size.width * i / (values.length - 1);
      final t = span == 0 ? 0.5 : (values[i] - min) / span;
      final y = size.height * (1 - t);
      i == 0 ? path.moveTo(x, y) : path.lineTo(x, y);
    }

    if (line != null && span > 0) {
      final y = size.height * (1 - (line - min) / span);
      canvas.drawLine(
        Offset(0, y),
        Offset(size.width, y),
        Paint()
          ..strokeWidth = 1.5
          ..color = limitColor,
      );
    }
    canvas.drawPath(
      path,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 2
        ..strokeJoin = StrokeJoin.round
        ..strokeCap = StrokeCap.round
        ..color = color,
    );
  }

  @override
  bool shouldRepaint(_SparklinePainter old) =>
      old.color != color ||
      !identical(old.values, values) ||
      old.minimum != minimum ||
      old.maximum != maximum ||
      old.limit != limit;
}
