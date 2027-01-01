// Custom checks on the phone (docs/contracts/custom-checks.md, D-175): how
// they are, what they found, writing and trying one. What is computed here is
// what `web/src/lib/security-checks.ts` computes, with the same examples in
// the tests.
import 'api/client.dart';
import 'api/schema.g.dart';
import 'detail.dart';
import 'step_up.dart';

class SecurityChecksController extends DetailController<SecurityCheckPage> {
  SecurityChecksController(this._client);

  final OpenlogClient _client;

  /// Which check is being switched off, so only that one is busy.
  String? changing;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<SecurityCheckPage> fetch() => _client.securityChecks();

  /// Switching one on runs its query again, which needs the step-up.
  Future<bool> setEnabled(String id, {required bool enabled}) =>
      _change(id, () => _client.setSecurityCheckEnabled(id, enabled));

  Future<bool> delete(String id) =>
      _change(id, () => _client.deleteSecurityCheck(id));

  Future<bool> _change(String id, Future<void> Function() change) async {
    if (changing != null) return false;
    changing = id;
    notifyListeners();
    var (_, reported) = await attempt(change);
    // Somebody deleted it: the refreshed list says so.
    if (reported?.kind == 'detailGone') reported = null;
    await refresh();
    failure = reported ?? failure;
    changing = null;
    notifyListeners();
    return reported == null;
  }
}

class SecurityCheckController extends DetailController<SecurityCheckDetail> {
  SecurityCheckController(this._client, this.id);

  final OpenlogClient _client;
  final String id;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<SecurityCheckDetail> fetch() => _client.securityCheck(id);

  Future<void> restore(int version) =>
      _client.restoreSecurityCheck(id, version);
}

/// What the server says in both languages, in the one of this screen.
String? localCheckText(SecurityCheckText? text, String locale) =>
    text == null ? null : (locale.startsWith('tr') ? text.tr : text.en);

/// Samples of a result: a list of "column: value" for each row.
List<List<(String, String)>> checkRows(SecurityCheckDetail c) =>
    resultRows(c.state, c.definition.query?.columns ?? const []);

List<List<(String, String)>> resultRows(
  SecurityCheckState state,
  List<SecurityCheckColumn> columns,
) {
  return [
    for (final r in state.rows)
      if (r.values.isNotEmpty)
        [
          for (final (i, v) in r.values.indexed)
            (i < columns.length ? columns[i].name : '', v),
        ],
  ];
}

const checkKinds = ['rows', 'number', 'events'];
const checkOperators = ['>', '>=', '<', '<=', '=', '!='];
const checkMasks = ['', 'partial', 'hash'];
const maxCheckColumns = 8;

const _letters = {
  'ı': 'i', 'ğ': 'g', 'ü': 'u', 'ş': 's', 'ö': 'o', 'ç': 'c', 'â': 'a', //
  'î': 'i', 'û': 'u', 'é': 'e', 'è': 'e', 'ä': 'a', 'ñ': 'n',
};

/// The id of a new check: its name in the letters an id may have.
String checkId(String name) {
  // The dotted capital becomes two characters in lower case.
  var s = name.replaceAll('İ', 'i').toLowerCase();
  _letters.forEach((from, to) => s = s.replaceAll(from, to));
  s = s
      .replaceAll(RegExp('[^a-z0-9]+'), '-')
      .replaceAll(RegExp(r'^-+|-+$'), '');
  if (s.length > 60) s = s.substring(0, 60);
  return s.replaceAll(RegExp(r'-+$'), '');
}

final checkIdPattern = RegExp(r'^[a-z0-9][a-z0-9._-]*$');

List<String> typedLines(String text) => [
  for (final x in text.split('\n'))
    if (x.trim().isNotEmpty) x.trim(),
];

/// A decoy table and who is expected to read it, on one line:
/// "bank_accounts_old backup@local".
String decoyTablesText(List<SecurityCheckWatchDecoyTablesItem>? tables) => [
  for (final t in tables ?? const <SecurityCheckWatchDecoyTablesItem>[])
    [t.name, ...?t.readers].join(' '),
].join('\n');

List<Map<String, Object?>> parseDecoyTables(String text) => [
  for (final line in typedLines(text))
    if (line.split(RegExp(r'[\s,]+')).where((x) => x.isNotEmpty).toList() case [
      final name,
      ...final readers,
    ])
      {'name': name, 'readers': readers},
];

/// One database that a host offers for checks.
class CheckPlace {
  const CheckPlace({
    required this.hostId,
    required this.database,
    required this.label,
    this.engine = '',
    this.allowed = true,
  });

  final String hostId;
  final String database;
  final String label;
  final String engine;

  /// Queries written in openlog may run on it.
  final bool allowed;

  @override
  bool operator ==(Object other) =>
      other is CheckPlace &&
      other.hostId == hostId &&
      other.database == database;

  @override
  int get hashCode => Object.hash(hostId, database);
}

List<CheckPlace> checkPlaces(List<SecurityCheckHost> hosts) => [
  for (final h in hosts)
    for (final d in h.databases)
      CheckPlace(
        hostId: h.hostId,
        database: d.name,
        engine: d.engine,
        allowed: d.remoteSql,
        label: '${h.hostName.isEmpty ? h.hostId : h.hostName} · ${d.name}',
      ),
];

/// Asks a host to run a query once and waits for the answer. The host comes
/// for it within seconds; the server ends the wait when it does not.
Future<SecurityCheckTest> testSecurityCheck(
  OpenlogClient client,
  String hostId,
  Map<String, Object?> query, {
  Duration every = const Duration(milliseconds: 1500),
}) async {
  var test = await client.startSecurityCheckTest(hostId, query);
  while (test.status == 'queued' || test.status == 'running') {
    await Future<void>.delayed(every);
    test = await client.securityCheckTest(test.id);
  }
  return test;
}
