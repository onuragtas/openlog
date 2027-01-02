// The arithmetic of a small chart: web/src/lib/mini-chart.ts, tested with the
// same values.
import 'dart:math' as math;

/// The next round number at or above [v]: 1, 2, 2.5 or 5 times a power of ten,
/// or of 1024 for bytes.
double niceMax(double v, {bool bytes = false}) {
  if (!(v > 0) || !v.isFinite) return 1;
  final unit = bytes
      ? math.pow(1024, (math.log(math.max(1, v)) / math.log(1024)).floor())
      : 1;
  final x = v / unit;
  final pow = math.pow(10, (math.log(x) / math.ln10 + 1e-9).floor());
  for (final s in const [1, 2, 2.5, 5]) {
    if (s * pow >= x * 0.999) return (s * pow * unit).toDouble();
  }
  return (10 * pow * unit).toDouble();
}

/// The lowest and highest of all lists; null without a value.
(double, double)? extentOf(Iterable<List<double?>> all) {
  double? lo;
  double? hi;
  for (final v in all.expand((list) => list)) {
    if (v == null || !v.isFinite) continue;
    lo = lo == null ? v : math.min(lo, v);
    hi = hi == null ? v : math.max(hi, v);
  }
  return lo == null ? null : (lo, hi!);
}

/// The stretches in which both lists have a value, as first and last index. A
/// missing value is a gap and not zero.
List<(int, int)> stretches(List<double?> a, List<double?> b) {
  final out = <(int, int)>[];
  int? from;
  for (var i = 0; i < a.length; i++) {
    final has = a[i] != null && b[i] != null;
    if (has) from ??= i;
    if (from != null && (!has || i == a.length - 1)) {
      out.add((from, has ? i : i - 1));
      from = null;
    }
  }
  return out;
}

double? lastValue(List<double?> values) =>
    values.lastWhere((v) => v != null, orElse: () => null);
