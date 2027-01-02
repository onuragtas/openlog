// A duration as a form takes it: a number and its unit. The web's
// splitDuration and joinDuration (web/src/lib/alerts.ts).
const durationUnits = {'s': 1, 'm': 60, 'h': 3600, 'd': 86400};

/// The largest unit that divides [seconds] evenly; zero is in minutes.
(int, String) splitDuration(int seconds) {
  if (seconds == 0) return (0, 'm');
  for (final unit in const ['d', 'h', 'm']) {
    final size = durationUnits[unit]!;
    if (seconds % size == 0) return (seconds ~/ size, unit);
  }
  return (seconds, 's');
}

/// Null when [text] is not a number.
int? joinDuration(String text, String unit) {
  final n = typedNumber(text);
  return n == null ? null : (n * durationUnits[unit]!).round();
}

/// What was typed as a number, with either decimal separator. Null when it is
/// empty or not a number.
double? typedNumber(String text) {
  final n = double.tryParse(text.trim().replaceAll(',', '.'));
  return n != null && n.isFinite ? n : null;
}

/// A whole number without a decimal point, because the server reads some
/// fields as integers.
num wholeOr(double v) => v == v.roundToDouble() ? v.round() : v;

/// A stored number as a field shows it.
String numberText(num? v) => v == null ? '' : '${wholeOr(v.toDouble())}';

/// "a, b" as its parts.
List<String> commaList(String text) => [
  for (final part in text.split(','))
    if (part.trim().isNotEmpty) part.trim(),
];
