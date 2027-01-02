// What could come next in an OQL query: the rules of the web's editor
// (web/src/lib/oql.ts and components/oql/codemirror.ts). The server stays the
// one that parses; this only has to be right about where the cursor is.
import 'api/schema.g.dart';
import 'oql_builder.dart';

const oqlKeywords = [
  'SELECT', 'FROM', 'WHERE', 'FACET', 'SINCE', 'UNTIL', 'TIMESERIES', //
  'LIMIT', 'COMPARE', 'WITH', 'AGO', 'AS', 'AND', 'OR', 'NOT', 'IN', 'LIKE',
  'CONTAINS', 'IS', 'NULL', 'TRUE', 'FALSE', 'NOW', 'AUTO',
];

const _clauses = {
  'SELECT', 'FROM', 'WHERE', 'FACET', 'SINCE', 'UNTIL', 'TIMESERIES', //
  'LIMIT', 'COMPARE',
};

enum OqlToken { keyword, word, quoted, open, number, variable, comment, other }

final _space = RegExp(r'\s+');
final _wordToken = RegExp(r'[A-Za-z_](?:[A-Za-z0-9_.]*[A-Za-z0-9_])?');
final _numberToken = RegExp(r'(?:\d+\.?\d*|\.\d+)(?:[eE][+-]?\d+)?');
final _comment = RegExp(r'(?:--|//)[^\n]*');
final _string = RegExp(
  r"'(?:\\.|''|[^'\\\n])*'|"
  r'"(?:\\.|[^"\\\n])*"|`[^`\n]*`',
);
final _variable = RegExp(r'\{\{[^}\n]*\}\}');

/// The tokens of [text] with where they end, without white space. A string
/// that is not closed yet is [OqlToken.open].
List<(OqlToken, String, int)> lexOql(String text) {
  final out = <(OqlToken, String, int)>[];
  var at = 0;
  while (at < text.length) {
    if (_space.matchAsPrefix(text, at) case final m?) {
      at = m.end;
      continue;
    }
    var (kind, end) = (OqlToken.other, at + 1);
    for (final (pattern, k) in [
      (_comment, OqlToken.comment),
      (_string, OqlToken.quoted),
      (_variable, OqlToken.variable),
      (_numberToken, OqlToken.number),
      (_wordToken, OqlToken.word),
    ]) {
      if (pattern.matchAsPrefix(text, at) case final m?) {
        (kind, end) = (k, m.end);
        break;
      }
    }
    if (kind == OqlToken.other && '\'"`'.contains(text[at])) {
      final line = text.indexOf('\n', at);
      (kind, end) = (OqlToken.open, line < 0 ? text.length : line);
    }
    final word = text.substring(at, end);
    if (kind == OqlToken.word && oqlKeywords.contains(word.toUpperCase())) {
      kind = OqlToken.keyword;
    }
    out.add((kind, word, end));
    at = end;
  }
  return out;
}

enum OqlPlace { eventType, function, attribute, keyword }

final _prefix = RegExp(r'[A-Za-z_][A-Za-z0-9_.]*$');

/// What belongs at [at] and where the word being typed starts. Null inside a
/// string or a comment.
({OqlPlace place, int from})? oqlPlace(String text, int at) {
  final before = text.substring(0, at);
  final all = lexOql(before);
  if (all.lastOrNull case (
    OqlToken.open || OqlToken.comment,
    _,
    final end,
  ) when end == at) {
    return null;
  }
  final from = _prefix.firstMatch(before)?.start ?? at;
  final tokens = [
    for (final t in all)
      if (t.$3 <= from && t.$1 != OqlToken.comment) t,
  ];
  ({OqlPlace place, int from}) here(OqlPlace p) => (place: p, from: from);
  final last = tokens.lastOrNull;
  if (last != null && last.$2.toUpperCase() == 'FROM') {
    return here(OqlPlace.eventType);
  }
  var clause = '';
  var depth = 0;
  for (final (kind, word, _) in tokens.reversed) {
    if (word == ')') depth++;
    if (word == '(') depth--;
    if (kind == OqlToken.keyword && _clauses.contains(word.toUpperCase())) {
      clause = word.toUpperCase();
      break;
    }
  }
  final inside = depth < 0;
  switch (clause) {
    case 'SELECT':
      return here(inside ? OqlPlace.attribute : OqlPlace.function);
    case 'WHERE' || 'FACET':
      final complete =
          !inside &&
          last != null &&
          (last.$2 == ')' ||
              const {
                OqlToken.quoted,
                OqlToken.number,
                OqlToken.variable,
              }.contains(last.$1));
      final operatorNext = clause == 'WHERE' && last?.$1 == OqlToken.word;
      return here(
        complete || operatorNext ? OqlPlace.keyword : OqlPlace.attribute,
      );
    default:
      return here(OqlPlace.keyword);
  }
}

class OqlSuggestion {
  const OqlSuggestion(this.label, this.insert, [this.detail = '']);

  final String label;
  final String insert;
  final String detail;
}

final _plain = RegExp(r'^[A-Za-z_][A-Za-z0-9_.]*$');
final _metricValue = RegExp(
  r'metricName\s*(=|!=|<>|IN\s*\()\s*$',
  caseSensitive: false,
);
String _escape(String s) => s.replaceAll("'", "''");

/// The suggestions for the word at [at], best first. [detail] is the schema of
/// the event type the query reads.
List<OqlSuggestion> oqlSuggestions(
  String text,
  int at, {
  required String eventType,
  OqlSchema? base,
  OqlSchema? detail,
  int limit = 30,
}) {
  final place = oqlPlace(text, at);
  if (place == null) return const [];
  final typed = text.substring(place.from, at).toLowerCase();
  final options = switch (place.place) {
    OqlPlace.eventType => [
      for (final e in base?.eventTypes ?? const <OqlSchemaEventTypesItem>[])
        OqlSuggestion(e.name, e.name),
      if (base == null)
        for (final e in oqlEventTypes) OqlSuggestion(e, e),
    ],
    OqlPlace.function => [
      for (final f in base?.functions ?? const <OqlSchemaFunctionsItem>[])
        OqlSuggestion(f.name, '${f.name}(', f.signature),
      const OqlSuggestion('FROM', 'FROM '),
    ],
    OqlPlace.attribute
        when eventType == 'Metric' &&
            _metricValue.hasMatch(text.substring(0, place.from)) =>
      [
        for (final m in detail?.metricNames ?? const <String>[])
          OqlSuggestion(m, "'${_escape(m)}' "),
      ],
    OqlPlace.attribute => [
      for (final e in base?.eventTypes ?? const <OqlSchemaEventTypesItem>[])
        if (e.name == eventType)
          for (final a in e.attributes) OqlSuggestion(a.name, a.name),
      for (final k in detail?.attributeKeys ?? const <String>[])
        OqlSuggestion(
          k,
          _plain.hasMatch(k) ? k : "attributes['${_escape(k)}']",
          'attributes',
        ),
      for (final k in detail?.resourceKeys ?? const <String>[])
        OqlSuggestion(
          'resource.$k',
          _plain.hasMatch(k) ? 'resource.$k' : "resource['${_escape(k)}']",
          'resource',
        ),
    ],
    OqlPlace.keyword => [
      for (final k in oqlKeywords)
        if (k == 'COMPARE')
          const OqlSuggestion('COMPARE WITH', 'COMPARE WITH ')
        else if (k != 'WITH')
          OqlSuggestion(k, '$k '),
    ],
  };
  bool starts(OqlSuggestion s) => s.label.toLowerCase().startsWith(typed);
  // A word that is there already needs no suggestion.
  final wanted = [
    for (final o in options)
      if (o.label.toLowerCase() != typed) o,
  ];
  return [
    for (final o in wanted)
      if (starts(o)) o,
    if (typed.isNotEmpty)
      for (final o in wanted)
        if (!starts(o) && o.label.toLowerCase().contains(typed)) o,
  ].take(limit).toList();
}
