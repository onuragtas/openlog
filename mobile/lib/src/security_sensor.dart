// The security sensor: which hosts have one, what it reported, and where
// their programs may connect to (docs/contracts/security-sensor.md).
//
// The rules here are those of `web/src/lib/security-sensor.ts` and are tested
// with the same values. Every text comes from a monitored host, which means it
// can come from an attacker: the screens draw it as plain text.
import 'api/client.dart';
import 'api/schema.g.dart';
import 'databases.dart' show OlderServerList;
import 'detail.dart';
import 'list_controller.dart';
import 'security.dart' show securityFailureOf;
import 'session.dart';

/// The guide of the sensor, in the language of the app.
Uri sensorDocsUri(String language) => Uri.parse(
  'https://github.com/onuragtas/openlog/blob/master/docs/'
  '${language.startsWith('tr') ? 'tr/' : ''}guide/security-sensor.md',
);

/// Why a degraded sensor does not watch everything, in its own words; empty
/// when it is not degraded or does not say.
String sensorProblem(String state, String? reason, String? sheddingReason) {
  if (state != 'degraded') return '';
  return (reason ?? '').isNotEmpty ? reason! : sheddingReason ?? '';
}

/// When the host's outgoing connections have been learned, while that is still
/// ahead.
DateTime? learningUntil(DateTime? until, DateTime now) =>
    until != null && until.isAfter(now) ? until : null;

/// The same for outgoing UDP, which has a period of its own. Null while
/// connections are learned too: they say it already.
DateTime? udpLearningUntil(DateTime? until, DateTime? udp, DateTime now) =>
    learningUntil(until, now) == null ? learningUntil(udp, now) : null;

final _technique = RegExp(
  r'^attack\.(t\d{4}(?:\.\d{3})?)$',
  caseSensitive: false,
);

/// "attack.t1098.004" becomes "T1098.004". Tactics and tags of other kinds are
/// left out.
List<String> attackTechniques(List<String>? tags) => {
  for (final tag in tags ?? const <String>[])
    ?_technique.firstMatch(tag)?.group(1)?.toUpperCase(),
}.toList();

// ---- Outbound allowlist ----

/// The most decisions the server takes at once.
const maxDecisions = 500;

/// Programs such as curl or a shell connect to whatever they are told to, so
/// they are never part of "select all".
({
  List<SecurityOutboundProposalsItem> proposed,
  List<SecurityOutboundProposalsItem> single,
})
splitProposals(List<SecurityOutboundProposalsItem> proposals) => (
  proposed: [
    for (final p in proposals)
      if (p.tool.isEmpty) p,
  ],
  single: [
    for (final p in proposals)
      if (p.tool.isNotEmpty) p,
  ],
);

/// What makes a proposal this one and no other.
typedef ProposalKey = (String, String, String, int, String);

ProposalKey proposalKey(SecurityOutboundProposalsItem p) =>
    (p.hostId, p.program, p.destination, p.port, p.protocol ?? '');

/// The decision about a proposal: what the server proposed, exactly as it sent
/// it.
Map<String, Object?> decisionOn(
  SecurityOutboundProposalsItem p,
  String decision,
) => {
  'host_id': p.hostId,
  'program': p.program,
  'destination': p.destination,
  'port': p.port,
  if (p.protocol?.isNotEmpty ?? false) 'protocol': p.protocol,
  'decision': decision,
};

List<List<T>> batches<T>(List<T> rows, [int size = maxDecisions]) => [
  for (var i = 0; i < rows.length; i += size)
    rows.sublist(i, i + size > rows.length ? rows.length : i + size),
];

/// The host.id a person meant by an id or a name. The server takes any text as
/// a host, and a rule for a host that does not exist covers nothing, so a name
/// nobody has, or several hosts share, is null.
String? hostByText(String text, List<SecuritySensor> sensors) {
  final wanted = text.trim();
  if (sensors.any((s) => s.hostId == wanted)) return wanted;
  final named = [
    for (final s in sensors)
      if (s.hostName.toLowerCase() == wanted.toLowerCase()) s.hostId,
  ];
  return named.length == 1 ? named.single : null;
}

// ---- Events ----

const sensorEventKinds = ['process', 'connection'];

/// The list has no pages: it starts short and can be made as long as the
/// server sends.
const sensorEventLimits = [50, 200];

/// A port as people read it: "443" for TCP, which is the protocol unless
/// another is named, and "443/udp".
String withProtocol(String port, String? protocol) =>
    protocol == null || protocol.isEmpty ? port : '$port/$protocol';

/// "203.0.113.7:443", "[2001:db8::1]:443", "203.0.113.7:443/udp".
String remoteAddress(String ip, int port, [String? protocol]) {
  if (port == 0) return ip;
  final address = ip.contains(':') ? '[$ip]' : ip;
  return '$address:${withProtocol('$port', protocol)}';
}

/// Runs a change and says why it did not go through; null when it did.
Future<SessionFailure?> _attempt(Future<void> Function() call) async {
  try {
    await call();
    return null;
  } on ApiUnreachable {
    return const SessionFailure('unreachable', '');
  } on ApiException catch (e) {
    return securityFailureOf(e);
  } on ApiShapeError catch (e) {
    return SessionFailure('unexpected', e.toString());
  }
}

class SecuritySensorsController extends PagedListController<SecuritySensor>
    with OlderServerList<SecuritySensor> {
  SecuritySensorsController(this._client) : super(sort: 'name', dir: 'asc');

  final OpenlogClient _client;

  String query = '';

  /// Sensors that match the search, over every page.
  int total = 0;

  /// The host a change is running for, so only that row is busy.
  String? acting;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<ListPage<SecuritySensor>> fetchPage(int offset) =>
      readOrNotOffered(() async {
        final page = await _client.securitySensors(
          q: query.trim(),
          limit: limit,
          offset: offset,
        );
        total = page.total;
        return ListPage(page.sensors, hasMore: page.hasMore);
      });

  Future<bool> forget(String hostId) =>
      _act(hostId, () => _client.forgetSecuritySensor(hostId));

  Future<bool> resetBaseline(String hostId) =>
      _act(hostId, () => _client.resetSecuritySensorBaseline(hostId));

  Future<bool> _act(String hostId, Future<void> Function() call) async {
    if (acting != null) return false;
    acting = hostId;
    notifyListeners();
    final refused = await _attempt(call);
    // Reloaded either way: a refusal means the row was already out of date.
    await refresh();
    failure = refused ?? failure;
    acting = null;
    notifyListeners();
    return refused == null;
  }
}

/// The sensor of one host.
class SecuritySensorController extends DetailController<SecuritySensorDetail> {
  SecuritySensorController(this._client, this.hostId);

  final OpenlogClient _client;
  final String hostId;

  bool busy = false;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<SecuritySensorDetail> fetch() => _client.securitySensor(hostId);

  /// The host has no sensor. A server without the endpoint is [notOffered], and
  /// an answer that failed for another reason is a failure.
  bool get missing => failure?.kind == 'detailGone';

  Future<bool> forget() async {
    final done = await _act(() => _client.forgetSecuritySensor(hostId));
    // Asked again, so that the page says that there is none now.
    if (done) {
      value = null;
      await refresh();
    }
    return done;
  }

  Future<bool> resetBaseline() =>
      _act(() => _client.resetSecuritySensorBaseline(hostId));

  Future<bool> _act(Future<void> Function() call) async {
    if (busy) return false;
    busy = true;
    failure = null;
    notifyListeners();
    final refused = await _attempt(call);
    failure = refused;
    busy = false;
    notifyListeners();
    return refused == null;
  }
}

/// Programs one host started and connections it opened, in the chosen window.
class SecurityEventsController extends DetailController<SecurityEventPage> {
  SecurityEventsController(this._client, this.hostId);

  final OpenlogClient _client;
  final String hostId;

  /// Empty is both.
  String kind = '';
  String query = '';
  int limit = sensorEventLimits.first;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<SecurityEventPage> fetch() =>
      _client.securityEvents(hostId, kind: kind, q: query.trim(), limit: limit);
}

class SecurityOutboundController extends DetailController<SecurityOutbound> {
  SecurityOutboundController(this._client);

  final OpenlogClient _client;

  /// Names of the hosts, as far as the first page of sensors has them:
  /// proposals and rules only carry the host.id.
  Map<String, String> names = const {};

  /// The proposals picked for one decision. Only ever ones that are still
  /// proposed: a refresh drops the others.
  final selected = <ProposalKey>{};
  bool busy = false;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  List<SecurityOutboundProposalsItem> get proposed =>
      splitProposals(value?.proposals ?? const []).proposed;
  List<SecurityOutboundProposalsItem> get single =>
      splitProposals(value?.proposals ?? const []).single;

  String hostName(String hostId) {
    final name = names[hostId] ?? '';
    return name.isEmpty ? hostId : name;
  }

  @override
  Future<SecurityOutbound> fetch() async {
    final v = await _client.securityOutbound();
    try {
      final page = await _client.securitySensors(limit: 200);
      names = {for (final s in page.sensors) s.hostId: s.hostName};
    } on ApiUnreachable {
      rethrow;
    } on ApiException {
      // The ids are shown instead.
    } on ApiShapeError {
      // The same.
    }
    _keepSelected(v);
    return v;
  }

  void _keepSelected(SecurityOutbound v) => selected.retainAll({
    for (final p in splitProposals(v.proposals).proposed) proposalKey(p),
  });

  void toggle(SecurityOutboundProposalsItem p) {
    final key = proposalKey(p);
    if (!selected.remove(key)) selected.add(key);
    notifyListeners();
  }

  /// Picks every proposal a person can decide about together, or none.
  void selectAll(bool on) {
    selected.clear();
    if (on) selected.addAll(proposed.map(proposalKey));
    notifyListeners();
  }

  Future<bool> decideSelected(String decision) => _decide([
    for (final p in proposed)
      if (selected.contains(proposalKey(p))) decisionOn(p, decision),
  ]);

  Future<bool> decide(SecurityOutboundProposalsItem p, String decision) =>
      _decide([decisionOn(p, decision)]);

  Future<bool> _decide(List<Map<String, Object?>> rules) => _act(() async {
    for (final batch in batches(rules)) {
      final v = await _client.decideSecurityOutbound(batch);
      // A long selection goes in parts, and each part that went through
      // is shown even when a later one does not.
      value = v;
      _keepSelected(v);
    }
  });

  /// A rule written by hand. [host] is a name or an id, or empty for all.
  Future<bool> add({
    required String host,
    required String program,
    required String destination,
    required int port,
    required String decision,
    String protocol = '',
    required String note,
  }) async {
    var unknown = false;
    final done = await _act(() async {
      String? hostId = '';
      if (host.trim().isNotEmpty) {
        final page = await _client.securitySensors(q: host.trim(), limit: 200);
        hostId = hostByText(host, page.sensors);
      }
      if (hostId == null) {
        unknown = true;
        return;
      }
      final v = await _client.decideSecurityOutbound([
        {
          'host_id': hostId,
          'program': program.trim(),
          'destination': destination.trim(),
          'port': port,
          if (protocol.isNotEmpty) 'protocol': protocol,
          'decision': decision,
          'note': note.trim(),
        },
      ]);
      value = v;
      _keepSelected(v);
    });
    if (unknown) {
      failure = const SessionFailure('securityUnknownHost', '');
      notifyListeners();
    }
    return done && !unknown;
  }

  Future<bool> delete(String id) async {
    final done = await _act(() => _client.deleteSecurityOutboundRule(id));
    // What it covered is proposed again, which only the server knows.
    if (done) await refresh();
    return done;
  }

  Future<bool> setAlerts(bool on) => _setAlerts(on, value?.learnedCounts);

  /// Whether what a host connected to in its first days counts as allowed.
  Future<bool> setLearnedCounts(bool counts) =>
      _setAlerts(value?.alertsEnabled ?? true, counts);

  /// The server takes both together: leaving the second out would reset it.
  Future<bool> _setAlerts(bool on, bool? learnedCounts) => _act(() async {
    await _client.setSecurityOutboundAlerts(on, learnedCounts: learnedCounts);
    final v = value;
    if (v == null) return;
    value = SecurityOutbound.fromJson({
      ...v.toJson(),
      'alerts_enabled': on,
      'learned_counts': ?learnedCounts,
    });
  });

  void clearFailure() {
    failure = null;
    notifyListeners();
  }

  Future<bool> _act(Future<void> Function() call) async {
    if (busy) return false;
    busy = true;
    failure = null;
    notifyListeners();
    final refused = await _attempt(call);
    failure = refused;
    busy = false;
    notifyListeners();
    return refused == null;
  }
}

// ---- Connections from the internet ----

/// The lines of the expected addresses; empty ones say nothing.
List<String> expectedLines(String text) => [
  for (final line in text.split('\n'))
    if (line.trim().isNotEmpty) line.trim(),
];

/// Who may reach hosts from the internet. Older servers answer 404, and then
/// there is nothing to show.
class SecurityInboundController extends DetailController<SecurityInbound> {
  SecurityInboundController(this._client);

  final OpenlogClient _client;
  bool busy = false;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<SecurityInbound> fetch() => _client.securityInbound();

  Future<bool> save({required bool alerts, required String expected}) async {
    if (busy) return false;
    busy = true;
    failure = null;
    notifyListeners();
    failure = await _attempt(() async {
      await _client.setSecurityInbound(
        alerts: alerts,
        expected: expectedLines(expected),
      );
      // Which of the addresses are expected now, only the server says.
      value = await _client.securityInbound();
    });
    busy = false;
    notifyListeners();
    return failure == null;
  }
}

/// What the host looked like around the times of a finding.
class HostEvidenceController
    extends DetailController<List<SecurityHostEvidence>> {
  HostEvidenceController(this._client, this.id);

  final OpenlogClient _client;
  final String id;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<List<SecurityHostEvidence>> fetch() =>
      _client.securityFindingEvidence(id);
}
