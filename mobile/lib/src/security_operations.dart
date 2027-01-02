// Watching the watcher (docs/contracts/security-operations.md, D-185): what is
// watched, what weakened it, exceptions by pattern, known ports, the kept log
// lines and the import. The computed parts are those of the web console
// (`web/src/lib/security-operations.ts`), with the same examples in their tests.
import 'dart:convert';

import 'api/client.dart';
import 'api/schema.g.dart';
import 'databases.dart';
import 'list_controller.dart';
import 'security_setup.dart';
import 'session.dart';
import 'step_up.dart';

/// An area that still wants something from a person: first what protects, then
/// what is a bonus, and last what is there.
enum AreaGroup { todo, optional, on }

AreaGroup areaGroupOf(SecurityCoverageArea a) =>
    a.state == SecurityCoverageState.on && a.reason.isEmpty
    ? AreaGroup.on
    : a.optional
    ? AreaGroup.optional
    : AreaGroup.todo;

List<(AreaGroup, List<SecurityCoverageArea>)> areaGroups(
  List<SecurityCoverageArea> areas,
) => [
  for (final g in AreaGroup.values)
    if (areas.any((a) => areaGroupOf(a) == g))
      (
        g,
        [
          for (final a in areas)
            if (areaGroupOf(a) == g) a,
        ],
      ),
];

/// Nobody is told about anything: the one gap that makes every other worse.
bool nobodyIsTold(SecurityCoverage c) => c.areas.any(
  (a) => a.id == 'channels' && a.state != SecurityCoverageState.on,
);

/// Comes close to switching a rule off: everything it finds on every host, or
/// several rules at once. The same as in the server (exception_patterns.go).
bool wideScope({
  required String ruleId,
  required String hostId,
  required String item,
}) =>
    ruleId.contains('*') ||
    hostId.isEmpty && item.trim().replaceAll(RegExp(r'^\*+|\*+$'), '').isEmpty;

/// Whether the server would take the name of the rule.
bool ruleNamed(String rule) => rule.trim().replaceAll('*', '').length >= 3;

/// The port of an entry as a person reads it: 0 stands for the high ports,
/// which a program takes anew at every start.
String portText(String protocol, int port) =>
    '$protocol ${port == 0 ? '> 32767' : port}';

/// What listens: the image of a container without its mark, or a path.
String portProgram(String program) =>
    program.startsWith('image:') ? program.substring(6) : program;

const importFormat = 'openlog-security-import';

enum ImportProblem { empty, notJson, otherFormat }

/// Reads the text of a file far enough to send it. What is in it is judged by
/// the server.
(Map<String, Object?>?, ImportProblem?) parseImport(String text) {
  if (text.trim().isEmpty) return (null, ImportProblem.empty);
  final Object? v;
  try {
    v = jsonDecode(text);
  } on FormatException {
    return (null, ImportProblem.notJson);
  }
  return v is Map<String, Object?> && v['format'] == importFormat
      ? (v, null)
      : (null, ImportProblem.otherFormat);
}

const _importLists = [
  'exceptions',
  'expected',
  'outbound',
  'ports',
  'decoy_users',
  'notes',
];

/// The lists of a report that hold something, in the order of the contract,
/// and lists a newer server knows after them.
List<(String, int)> importCounts(Map<String, int> added) => [
  for (final k in {..._importLists, ...added.keys})
    if ((added[k] ?? 0) > 0) (k, added[k]!),
];

/// The names a person typed, one per line or separated by commas.
List<String> decoyNames(String text) => {
  for (final x in text.split(RegExp(r'[\s,;]+')))
    if (x.isNotEmpty) x,
}.toList();

/// The commands that switch the system log of a host on.
const systemLogCommand =
    'sudo openlog-infra-agent -configure -system-log on\n'
    'sudo systemctl restart openlog-infra-agent';

class SecurityCoverageController extends SetupController<SecurityCoverage> {
  SecurityCoverageController(super.client);

  @override
  Future<SecurityCoverage> fetch() => client.securityCoverage();
}

/// The periods a report can cover (internal/security/report.go).
const reportDays = [30, 90, 365];

/// The report (docs/contracts/security.md §17, D-195).
class SecurityReportController extends SetupController<SecurityReport> {
  SecurityReportController(super.client);

  int days = reportDays.first;

  /// Loads the report of another period. What is on screen goes first, so that
  /// no number stands under the wrong period.
  Future<void> show(int next) {
    days = next;
    value = null;
    loaded = false;
    return refresh();
  }

  @override
  Future<SecurityReport> fetch() async {
    SecurityReport report;
    int asked;
    do {
      asked = days;
      report = await client.securityReport(asked);
    } while (asked != days); // another period was chosen meanwhile
    return report;
  }
}

/// The share of the fixed findings that were fixed before they were due; null
/// when none had a target.
double? onTimeShare(SecurityFixTimes x) =>
    x.fixedWithTarget == 0 ? null : x.fixedInTime / x.fixedWithTarget;

/// A list with one change per row, which an older server does not have.
abstract class OperationsList<T> extends PagedListController<T>
    with OlderServerList<T> {
  OperationsList(this.client);

  final OpenlogClient client;

  /// The row that is being changed, so that no other is meanwhile.
  String? acting;

  @override
  String get forbiddenKind => 'sectionForbidden';

  Future<bool> act(String id, Future<void> Function() change) async {
    if (acting != null) return false;
    acting = id;
    notifyListeners();
    final (_, SessionFailure? refused) = await attempt(change);
    // Reloaded either way: a refusal often means the row was out of date.
    await refresh();
    failure = refused ?? failure;
    acting = null;
    notifyListeners();
    return refused == null;
  }
}

class SecurityProtectionController
    extends OperationsList<SecurityProtectionChange> {
  SecurityProtectionController(super.client);

  @override
  Future<ListPage<SecurityProtectionChange>> fetchPage(int offset) =>
      readOrNotOffered(() async {
        final page = await client.securityProtectionChanges(
          limit: limit,
          offset: offset,
        );
        return ListPage(page.changes, hasMore: page.hasMore);
      });

  Future<bool> undo(String id) =>
      act(id, () => client.undoSecurityProtectionChange(id));
}

class SecurityPatternsController
    extends OperationsList<SecurityExceptionPattern> {
  SecurityPatternsController(super.client);

  /// The past ones instead of those that run.
  bool ended = false;

  @override
  Future<ListPage<SecurityExceptionPattern>> fetchPage(int offset) =>
      readOrNotOffered(() async {
        final page = await client.securityPatterns(
          state: ended ? 'ended' : 'active',
          limit: limit,
          offset: offset,
        );
        return ListPage(page.patterns, hasMore: page.hasMore);
      });

  Future<bool> end(String id) => act(id, () => client.endSecurityPattern(id));
}

class SecurityPortsController extends OperationsList<SecurityPort> {
  SecurityPortsController(super.client);

  /// Empty is every state, and every host.
  String state = '';
  String hostId = '';
  String query = '';

  @override
  Future<ListPage<SecurityPort>> fetchPage(int offset) =>
      readOrNotOffered(() async {
        final page = await client.securityPorts(
          state: state,
          hostId: hostId,
          q: query,
          limit: limit,
          offset: offset,
        );
        return ListPage(page.ports, hasMore: page.hasMore);
      });

  Future<bool> remove(String id) =>
      act(id, () => client.removeSecurityPort(id));
}

/// The kept lines about logins, sudo and accounts.
class SecurityLogController extends PagedListController<SecurityLogLinesItem>
    with OlderServerList<SecurityLogLinesItem> {
  SecurityLogController(this._client);

  final OpenlogClient _client;
  String hostId = '';
  String query = '';
  int days = 7;

  /// How long lines are kept; null until the server said so.
  int? keepDays;

  late DateTime _from;

  /// The end of the first page, so that lines that arrive meanwhile move
  /// nothing.
  String? _to;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<ListPage<SecurityLogLinesItem>> fetchPage(int offset) =>
      readOrNotOffered(() async {
        if (offset == 0) {
          _from = DateTime.now().subtract(Duration(days: days));
          _to = null;
        }
        final page = await _client.securityLog(
          from: _from,
          to: _to,
          hostId: hostId,
          q: query,
          limit: limit,
          offset: offset,
        );
        _to ??= page.to.toUtc().toIso8601String();
        keepDays = page.keepDays;
        return ListPage(page.lines, hasMore: page.hasMore);
      });
}

/// The hosts to choose from: every one that learns, sends a log or should, and
/// the one that is chosen already even when it is none of them.
Map<String, String> hostNames(
  SecurityLearning? learning, {
  String ownId = '',
  String ownName = '',
}) => {
  if (ownId.isNotEmpty) ownId: ownName.isEmpty ? ownId : ownName,
  for (final h in [...?learning?.hosts, ...?learning?.hostsWithoutLog])
    h.hostId: h.hostName.isEmpty ? h.hostId : h.hostName,
};
