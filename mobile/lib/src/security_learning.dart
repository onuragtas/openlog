// Rules that learn what is normal, what they have learned, and what an
// administrator expects (docs/contracts/security.md §4.1).
//
// The rules here are those of `web/src/lib/security-learning.ts` and are tested
// with the same values. Users, addresses and commands come from the hosts: the
// screens draw them as plain text.
import 'api/client.dart';
import 'api/schema.g.dart';
import 'databases.dart' show OlderServerList;
import 'detail.dart';
import 'list_controller.dart';
import 'security.dart' show securityFailureOf;
import 'session.dart';

const sshRule = 'openlog.ssh-login-new-source';
const sudoRule = 'openlog.sudo-new-user';
const outboundRuleId = 'openlog.sensor-outbound';

/// strict: reports everything that is not expected. silent: reports nothing
/// whatever it sees. waiting: no host sends what it reads.
enum LearningState { strict, silent, learning, learned, waiting }

LearningState learningStateOf({
  required bool strict,
  required bool reports,
  required int hostsLearning,
  required int hostsLearned,
}) {
  if (strict) return LearningState.strict;
  if (!reports) return LearningState.silent;
  if (hostsLearning > 0) return LearningState.learning;
  return hostsLearned > 0 ? LearningState.learned : LearningState.waiting;
}

LearningState learningState(SecurityLearningRulesItem r) => learningStateOf(
  strict: r.strict,
  reports: r.reports,
  hostsLearning: r.hostsLearning,
  hostsLearned: r.hostsLearned,
);

/// The rules a person has to know about, because they stay silent about what
/// is new.
List<SecurityLearningRulesItem> stillLearning(SecurityLearning l) => [
  for (final r in l.rules)
    if (learningState(r) == LearningState.learning) r,
];

/// When the last of them is done.
DateTime? learningDone(Iterable<DateTime?> until) {
  DateTime? last;
  for (final t in until) {
    if (t != null && (last == null || t.isAfter(last))) last = t;
  }
  return last;
}

/// What an entry covers, in a few words that are the same in every language:
/// "ada @ 192.0.2.0/24", "ci → root: /usr/bin/apt-get *".
String expectedText({
  required String kind,
  String user = '',
  String network = '',
  String targetUser = '',
  String command = '',
}) {
  String any(String v) => v.isEmpty ? '*' : v;
  return kind == 'sudo'
      ? '${any(user)} → ${any(targetUser)}: ${any(command)}'
      : '${any(user)} @ ${any(network)}';
}

final _ipv4 = RegExp(r'^(\d{1,3}\.\d{1,3}\.\d{1,3})\.\d{1,3}$');

/// The /24 around an IPv4 address, which is what a person most often means. An
/// IPv6 source is a /64 already.
String? widerNetwork(String address) {
  final m = _ipv4.firstMatch(address);
  return m == null ? null : '${m.group(1)}.0/24';
}

/// What a learned entry would be as an expected one.
SecurityExpectable expectableOf(SecurityLearnedEntry e, String kind) =>
    SecurityExpectable.fromJson({
      'kind': kind,
      'host_id': e.hostId,
      'host_name': e.hostName,
      'user': e.user,
      if (kind == 'sudo')
        'target_user': e.targetUser
      else
        'network': e.source.isEmpty ? e.value : e.source,
    });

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

/// How far the rules are, for the organization or for one host.
class SecurityLearningController extends DetailController<SecurityLearning> {
  SecurityLearningController(this._client, {this.hostId = ''});

  final OpenlogClient _client;
  final String hostId;

  bool busy = false;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<SecurityLearning> fetch() => _client.securityLearning(hostId: hostId);

  /// Empty is every rule, or every host.
  Future<bool> end({String ruleId = '', String host = ''}) =>
      _act(() => _client.endSecurityLearning(ruleId: ruleId, hostId: host));

  Future<bool> setStrict(String ruleId, bool strict, [String severity = '']) =>
      _act(
        () => _client.setSecurityRuleMode(
          ruleId,
          strict: strict,
          severity: severity,
        ),
      );

  Future<bool> _act(Future<void> Function() call) async {
    if (busy) return false;
    busy = true;
    failure = null;
    notifyListeners();
    final refused = await _attempt(call);
    // What it means for each host only the server knows.
    await refresh();
    failure = refused ?? failure;
    busy = false;
    notifyListeners();
    return refused == null;
  }
}

/// What one rule has learned.
class SecurityLearnedController
    extends PagedListController<SecurityLearnedEntry>
    with OlderServerList<SecurityLearnedEntry> {
  SecurityLearnedController(
    this._client, {
    this.ruleId = sshRule,
    this.hostId = '',
  });

  final OpenlogClient _client;
  final String hostId;
  String ruleId;
  String query = '';

  /// The entry a change is running for, so only that row is busy.
  String? acting;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<ListPage<SecurityLearnedEntry>> fetchPage(int offset) =>
      readOrNotOffered(() async {
        final page = await _client.securityLearned(
          ruleId,
          hostId: hostId,
          q: query.trim(),
          limit: limit,
          offset: offset,
        );
        return ListPage(page.entries, hasMore: page.hasMore);
      });

  Future<bool> remove(String id) async {
    if (acting != null) return false;
    acting = id;
    notifyListeners();
    final refused = await _attempt(() => _client.removeSecurityLearned([id]));
    await refresh();
    failure = refused ?? failure;
    acting = null;
    notifyListeners();
    return refused == null;
  }
}

/// What the organization expects.
class SecurityExpectedController
    extends PagedListController<SecurityExpectedEntry>
    with OlderServerList<SecurityExpectedEntry> {
  SecurityExpectedController(this._client);

  final OpenlogClient _client;

  /// The past ones instead of those that count.
  bool ended = false;
  String? acting;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<ListPage<SecurityExpectedEntry>> fetchPage(int offset) =>
      readOrNotOffered(() async {
        final page = await _client.securityExpected(
          state: ended ? 'ended' : 'active',
          limit: limit,
          offset: offset,
        );
        return ListPage(page.entries, hasMore: page.hasMore);
      });

  Future<bool> end(String id) async {
    if (acting != null) return false;
    acting = id;
    notifyListeners();
    final refused = await _attempt(() => _client.endSecurityExpected(id));
    await refresh();
    failure = refused ?? failure;
    acting = null;
    notifyListeners();
    return refused == null;
  }
}

/// Stores one entry: null when it went through, else why not.
Future<SessionFailure?> addExpected(
  OpenlogClient client,
  Map<String, Object?> entry,
) => _attempt(() => client.addSecurityExpected(entry));
