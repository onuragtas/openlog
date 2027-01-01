// Machines on the organization's networks that have no agent
// (docs/contracts/discovery.md, D-179).
//
// The rules here are those of `web/src/lib/machines.ts` and are tested with
// the same values. Names, banners and titles were written by the machines
// themselves, so the screens draw them as plain text.
import 'api/client.dart';
import 'api/schema.g.dart';
import 'databases.dart' show OlderServerList;
import 'list_controller.dart';
import 'session.dart';

/// The filter, in the web's order. Empty = all without an agent.
const machineFilters = <String>[
  '',
  'new',
  'install',
  'cannot_install',
  'not_ours',
  'ignored',
  'closed',
];

/// What somebody can decide, in the web's order. `new` takes it back.
const machineDecisions = <String>[
  'install',
  'cannot_install',
  'not_ours',
  'ignored',
  'new',
];

/// Which installation fits: the guess decides, and without one Linux. Null =
/// there is no agent for it.
String? installTarget(MachineGuessSystem? system) => switch (system) {
  MachineGuessSystem.windows => 'windows',
  MachineGuessSystem.freebsd ||
  MachineGuessSystem.networkDevice ||
  MachineGuessSystem.printer => null,
  _ => 'linux',
};

/// The name of the DNS without its domain, which is what a host usually calls
/// itself.
String installName(String name) => name.split('.').first;

/// Where the web console shows the install command, prefilled.
Uri installUri(String baseUrl, String target, String name) {
  final host = installName(name);
  return Uri.parse(
    '$baseUrl/add-data/$target',
  ).replace(queryParameters: host.isEmpty ? null : {'hostName': host});
}

/// The end of the day that somebody chose; null when that is over.
DateTime? ignoreUntil(DateTime day, DateTime now) {
  final at = DateTime(day.year, day.month, day.day, 23, 59, 59);
  return at.isAfter(now) ? at : null;
}

class MachinesController extends PagedListController<Machine>
    with OlderServerList<Machine> {
  MachinesController(this._client)
    : super(sort: 'last_seen', ascendingSorts: const {'address', 'name'});

  static const sorts = ['last_seen', 'first_seen', 'address', 'name'];

  final OpenlogClient _client;

  String query = '';
  String filter = '';

  Map<String, int> byState = const {};
  int closed = 0;
  DiscoveryStatus? discovery;

  /// Null: not read, because this role may not or the server is older.
  HostsWithoutSensor? withoutSensor;

  /// What is chosen to decide about together.
  final Set<String> picked = {};
  bool busy = false;

  @override
  String get forbiddenKind => 'sectionForbidden';

  int count(String filter) => switch (filter) {
    '' => byState.values.fold(0, (a, b) => a + b),
    'closed' => closed,
    _ => byState[filter] ?? 0,
  };

  @override
  Future<ListPage<Machine>> fetchPage(int offset) => readOrNotOffered(() async {
    final page = await _client.machines(
      state: filter,
      q: query.trim(),
      sort: sort,
      dir: dir,
      limit: limit,
      offset: offset,
    );
    byState = page.byState;
    closed = page.closed;
    discovery = page.discovery;
    if (offset == 0) {
      picked.retainAll({for (final m in page.machines) m.id});
    }
    return ListPage(page.machines, hasMore: page.hasMore);
  });

  void pick(String id, bool on) {
    on ? picked.add(id) : picked.remove(id);
    notifyListeners();
  }

  void show(String value) {
    filter = value;
    picked.clear();
    refresh();
  }

  /// Hosts without the sensor. A refusal leaves them out: the list of machines
  /// is what the screen is for.
  Future<void> loadWithoutSensor() async {
    try {
      withoutSensor = await _client.hostsWithoutSensor();
    } on ApiUnreachable {
      withoutSensor = null;
    } on ApiException {
      withoutSensor = null;
    } on ApiShapeError {
      withoutSensor = null;
    }
    notifyListeners();
  }

  Future<bool> decide(String state, {String reason = '', DateTime? until}) =>
      _act(() async {
        await _client.decideMachines(
          picked.toList(),
          state,
          reason: reason,
          until: until,
        );
        picked.clear();
      });

  Future<bool> alertNew(bool on) => _act(() => _client.setDiscoveryAlerts(on));

  Future<bool> _act(Future<void> Function() call) async {
    if (busy) return false;
    busy = true;
    notifyListeners();
    SessionFailure? refused;
    try {
      await call();
    } on ApiUnreachable {
      refused = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      refused = e.status == 403
          ? const SessionFailure('sectionForbidden', '')
          : SessionFailure('unexpected', e.message);
    } on ApiShapeError catch (e) {
      refused = SessionFailure('unexpected', e.toString());
    }
    await refresh();
    failure = refused ?? failure;
    busy = false;
    notifyListeners();
    return refused == null;
  }
}
