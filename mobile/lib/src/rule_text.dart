// The built-in security rules in the reader's language: a port of
// `web/src/lib/rule-text.ts`, tested with the same values. Rules and findings
// come from the server in English; what openlog wrote itself is translated by
// the id of the rule, and everything else stays as it came.
import 'rule_texts.g.dart';

const _texts = {'tr': ruleTextsTr};

/// Values that are words of openlog's own, and not of the host.
const _words = {
  'tr': {
    'added': 'eklendi',
    'modified': 'değişti',
    'removed': 'silindi',
    'many at once': 'bir seferde çok sayıda',
    'a service': 'bir servis',
  },
};

final _placeholder = RegExp(r'\{(\w+)\}');

/// One text of a rule (`title`, `description`, `remediation`), or null without
/// a translation.
String? ruleText(String ruleId, String key, String lang) =>
    _texts[lang]?[ruleId]?[key];

/// The English sentences of a rule, each with its translation: in strict mode a
/// finding can have another one.
List<(String, String)> _sentencesOf(Map<String, String> text) => [
  (text['finding_en']!, text['finding']!),
  if (text['strict_en'] case final en?) (en, text['strict'] ?? en),
];

RegExp _patternOf(String sentence) {
  final out = StringBuffer('^');
  var at = 0;
  for (final m in _placeholder.allMatches(sentence)) {
    out
      ..write(RegExp.escape(sentence.substring(at, m.start)))
      ..write(r'([\s\S]*)');
    at = m.end;
  }
  out
    ..write(RegExp.escape(sentence.substring(at)))
    ..write(r'$');
  return RegExp(out.toString());
}

/// Where only the title is known, as in the list of exceptions, the rule is
/// the one whose sentence has the most in common with it.
String? _ruleOfTitle(String title, String lang) {
  String? best;
  var most = -1;
  for (final e in (_texts[lang] ?? const {}).entries) {
    for (final (sentence, _) in _sentencesOf(e.value)) {
      final literal = sentence.replaceAll(_placeholder, '').length;
      if (literal > most && _patternOf(sentence).hasMatch(title)) {
        best = e.key;
        most = literal;
      }
    }
  }
  return best;
}

/// The title of a finding: what the rule filled in is taken out of the English
/// sentence and put into the translated one.
String findingTitle(String title, String lang, {String? ruleId}) {
  final id = ruleId ?? _ruleOfTitle(title, lang);
  final text = id == null ? null : _texts[lang]?[id];
  if (text == null) return title;
  for (final (sentence, translated) in _sentencesOf(text)) {
    final match = _patternOf(sentence).firstMatch(title);
    if (match == null) continue;
    final values = <String, String>{};
    var i = 1;
    for (final m in _placeholder.allMatches(sentence)) {
      values[m.group(1)!] = match.group(i++)!;
    }
    return translated.replaceAllMapped(_placeholder, (m) {
      final name = m.group(1)!;
      final value = values[name] ?? '';
      final word = name == 'Change' ? _words[lang] : null;
      return word?[value] ?? value;
    });
  }
  return title; // reworded since, or cut because it was too long
}
