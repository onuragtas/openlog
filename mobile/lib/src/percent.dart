// Percentages the way the reader's language writes them: "94%" in English and
// "%94" in Turkish. A sign glued on by hand is right in one of them only.

/// The app's language, set where the app is built: most of what formats a
/// number has no context to ask.
String percentLanguage = 'en';

/// [number] is the percentage already written out, such as `97.1`.
String percentText(String number) =>
    percentLanguage == 'tr' ? '%${number.replaceAll('.', ',')}' : '$number%';

/// A 0..1 share with at most [digits] decimals and no trailing zeros; "–"
/// without one.
String formatPercent(double? share, {int digits = 0}) {
  if (share == null || !share.isFinite) return '–';
  var s = (share * 100).toStringAsFixed(digits);
  if (s.contains('.')) {
    s = s.replaceFirst(RegExp(r'0+$'), '').replaceFirst(RegExp(r'\.$'), '');
  }
  return percentText(s);
}
