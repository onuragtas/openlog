// What an OQL query may not have in an alert rule (docs/contracts/alerting.md
// §2.9): one result column, and no clause that says which time it is about.
// A port of `alertQueryIssues` in web/src/lib/oql.ts; the server decides.

const _functions = {
  'count', 'sum', 'average', 'avg', 'min', 'max', 'uniquecount', 'median', //
  'latest', 'earliest', 'percentile', 'rate', 'filter', 'histogram',
};

/// Strings, comments and quoted names first: a word inside them is no clause.
final _token = RegExp(
  r"""(--[^\n]*|//[^\n]*)|('(?:[^'\\\n]|\\.|'')*'?|"(?:[^"\\\n]|\\.)*"?|`[^`\n]*`?)|(\{\{[^}\n]*\}\})|([A-Za-z_][A-Za-z0-9_.]*)|(\S)""",
);

/// The parts of a query, each with what kind of thing it is.
List<({String kind, String text})> _tokens(String query) => [
  for (final m in _token.allMatches(query))
    if (m[1] == null)
      (
        kind: m[2] != null
            ? 'quoted'
            : m[3] != null
            ? 'variable'
            : m[4] != null
            ? 'word'
            : 'sign',
        text: m[0]!,
      ),
];

/// `columns`, `timeseries`, `since`, `until`, `compare`, `histogram` and
/// `variables`, as far as [query] has them.
Set<String> alertQueryIssues(String query) {
  final tokens = _tokens(query);
  final issues = <String>{};
  bool word(int i, String w) =>
      tokens[i].kind == 'word' && tokens[i].text.toUpperCase() == w;
  bool call(int i, String name) =>
      i + 1 < tokens.length &&
      tokens[i + 1].text == '(' &&
      tokens[i].kind == 'word' &&
      tokens[i].text.toLowerCase() == name;

  var select = -1, from = -1;
  for (var i = 0; i < tokens.length; i++) {
    for (final clause in const ['TIMESERIES', 'SINCE', 'UNTIL', 'COMPARE']) {
      if (word(i, clause)) issues.add(clause.toLowerCase());
    }
    if (call(i, 'histogram')) issues.add('histogram');
    if (tokens[i].kind == 'variable') issues.add('variables');
    if (select < 0 && word(i, 'SELECT')) select = i;
    if (from < 0 && word(i, 'FROM')) from = i;
  }
  if (select < 0 || from < select) return issues;

  var columns = 1;
  // The calls that are open, each with the commas seen in it.
  final open = <({String name, List<int> commas})>[];
  for (var i = select + 1; i < from; i++) {
    switch (tokens[i].text) {
      case '(':
        final name = tokens[i - 1].text.toLowerCase();
        open.add((name: _functions.contains(name) ? name : '', commas: [0]));
      case ')':
        if (open.isNotEmpty) open.removeLast();
      case ',' when open.isEmpty:
        columns++;
      case ',' when open.length == 1:
        // percentile(x, 50, 95): each level after the first is a column.
        open.first.commas[0]++;
        if (open.first.name == 'percentile' && open.first.commas[0] >= 2) {
          columns++;
        }
    }
  }
  if (columns != 1) issues.add('columns');
  return issues;
}
