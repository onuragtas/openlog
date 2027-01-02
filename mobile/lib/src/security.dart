// Security findings: what the log rules and the scanners found, the risks
// somebody accepted, and whether the scans still run.
//
// Every text here comes from a monitored host or a scanner, which means it can
// come from an attacker. The screens draw it as plain text, and [referenceUri]
// is the only thing that turns any of it into a link.
import 'api/client.dart';
import 'api/schema.g.dart';
import 'databases.dart' show OlderServerList;
import 'detail.dart';
import 'list_controller.dart';
import 'session.dart';

const securityStatuses = <String>[
  'open',
  'acknowledged',
  'accepted',
  'resolved',
];

/// What still needs somebody, which is what the list opens on.
const defaultSecurityStatuses = <String>{'open', 'acknowledged'};

const securitySeverities = <String>[
  'critical',
  'high',
  'medium',
  'low',
  'info',
];

const securityKinds = <String>['event', 'state'];

const securitySorts = <String>[
  'severity',
  'last_seen',
  'first_seen',
  'due',
  'title',
  'subject',
];

/// The most findings one status change may name.
const maxBulkFindings = 200;

/// How long a risk may be accepted for: there are no permanent exceptions.
const maxExceptionDays = 90;
const exceptionPresets = <int>[7, 30, 90];

/// The server compares with its own clock, and a phone whose clock is a little
/// fast would have its 90 days refused as too many.
const _clockMargin = Duration(minutes: 5);

DateTime _latestExpiry(DateTime now, int maxDays) =>
    now.add(Duration(days: maxDays)).subtract(_clockMargin);

/// When an exception made [now] for [days] ends, never past the limit.
DateTime exceptionExpiry(
  DateTime now,
  int days, {
  int maxDays = maxExceptionDays,
}) {
  final at = now.add(Duration(days: days));
  final latest = _latestExpiry(now, maxDays);
  return at.isAfter(latest) ? latest : at;
}

/// The end of the picked [day], never past the limit.
DateTime exceptionExpiryOn(
  DateTime now,
  DateTime day, {
  int maxDays = maxExceptionDays,
}) {
  final at = DateTime(day.year, day.month, day.day, 23, 59, 59);
  final latest = _latestExpiry(now, maxDays);
  return at.isAfter(latest) ? latest : at;
}

/// The address of a reference, or null when it must not be opened. The text
/// comes from a scanner: anything but http and https could start another app
/// or a script, and a user name in front of the host is how an address is made
/// to look like another one.
Uri? referenceUri(String reference) {
  final uri = Uri.tryParse(reference.trim());
  if (uri == null || uri.host.isEmpty || uri.userInfo.isNotEmpty) return null;
  return uri.isScheme('https') || uri.isScheme('http') ? uri : null;
}

/// What a refused change says; the message of the server when it is one this
/// app has no words for.
SessionFailure securityFailureOf(ApiException e) => switch (e.status) {
  403 when e.code == 'step_up_cancelled' => const SessionFailure(
    'stepUpCancelled',
    '',
  ),
  403 => const SessionFailure('sectionForbidden', ''),
  404 => const SessionFailure('detailGone', ''),
  409 => const SessionFailure('securityConflict', ''),
  _ => SessionFailure('unexpected', e.message),
};

/// How a change to several findings went.
class SecurityBulkResult {
  const SecurityBulkResult({
    required this.ids,
    required this.skipped,
    required this.acknowledged,
  });

  /// What changed, and which of it somebody had acknowledged before.
  final List<String> ids;
  final List<String> acknowledged;

  int get changed => ids.length;
  final int skipped;
}

class SecurityFindingsController extends PagedListController<SecurityFinding>
    with OlderServerList<SecurityFinding> {
  SecurityFindingsController(this._client, {this.hostId = ''})
    : super(
        sort: 'severity',
        ascendingSorts: const {'due', 'title', 'subject'},
      );

  final OpenlogClient _client;

  /// Only the findings on this host; empty is all of them.
  final String hostId;

  String query = '';

  /// Empty means every status, and the same goes for the severities.
  Set<String> statuses = {...defaultSecurityStatuses};
  Set<String> severities = {};
  String kind = '';
  String source = '';

  /// Only the findings of this rule; empty is all of them.
  String ruleId = '';
  bool overdue = false;

  /// Findings that match the filters, over every page.
  int total = 0;

  /// Counts over all findings, whatever the filters.
  SecurityFindingListSummary? summary;

  /// The findings picked for a change to several. Only ever ones that are on
  /// screen: a refresh drops those that left the list.
  final selected = <String>{};
  bool busy = false;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<List<SecurityFinding>> fetch() async {
    final rows = await super.fetch();
    selected.retainAll({for (final f in rows) f.id});
    return rows;
  }

  @override
  Future<ListPage<SecurityFinding>> fetchPage(int offset) =>
      readOrNotOffered(() async {
        final page = await _client.securityFindings(
          statuses: [
            for (final s in securityStatuses)
              if (statuses.contains(s)) s,
          ],
          severities: [
            for (final s in securitySeverities)
              if (severities.contains(s)) s,
          ],
          kind: kind,
          source: source,
          ruleId: ruleId,
          subjectType: hostId.isEmpty ? '' : 'host',
          subjectId: hostId,
          overdue: overdue,
          q: query.trim(),
          sort: sort,
          dir: dir,
          limit: limit,
          offset: offset,
        );
        total = page.total;
        summary = page.summary;
        return ListPage(page.findings, hasMore: page.hasMore);
      });

  /// Picks or unpicks one. False when that would be more than the server
  /// changes at once.
  bool toggle(String id) {
    if (!selected.remove(id)) {
      if (selected.length >= maxBulkFindings) return false;
      selected.add(id);
    }
    notifyListeners();
    return true;
  }

  void clearSelection() {
    selected.clear();
    notifyListeners();
  }

  /// Changes the picked findings. Null when it did not go through, with the
  /// reason in [failure] and the selection kept for another try.
  Future<SecurityBulkResult?> setStatus(String status) async {
    if (busy || selected.isEmpty) return null;
    final ids = selected.toList();
    busy = true;
    failure = null;
    notifyListeners();
    try {
      final answer = await _client.setSecurityFindingStatus(ids, status);
      final changed = answer.changed.toSet().intersection(ids.toSet());
      final acknowledged = [
        for (final f in items)
          if (changed.contains(f.id) &&
              f.status == SecurityFindingStatus.acknowledged)
            f.id,
      ];
      selected.clear();
      await refresh();
      return SecurityBulkResult(
        ids: changed.toList(),
        skipped: ids.length - changed.length,
        acknowledged: acknowledged,
      );
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      failure = securityFailureOf(e);
    } on ApiShapeError catch (e) {
      failure = SessionFailure('unexpected', e.toString());
    } finally {
      busy = false;
      notifyListeners();
    }
    return null;
  }

  /// Takes a change to several back: open again, and what somebody had
  /// acknowledged is theirs again. False when it did not go through.
  Future<bool> undo(SecurityBulkResult r) async {
    if (busy || r.ids.isEmpty) return false;
    busy = true;
    failure = null;
    notifyListeners();
    SessionFailure? failed;
    try {
      await _client.setSecurityFindingStatus(r.ids, 'open');
      if (r.acknowledged.isNotEmpty) {
        await _client.setSecurityFindingStatus(r.acknowledged, 'acknowledged');
      }
    } on ApiUnreachable {
      failed = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      failed = securityFailureOf(e);
    } on ApiShapeError catch (e) {
      failed = SessionFailure('unexpected', e.toString());
    }
    // Half of it may have gone through, so what is shown is read again.
    await refresh();
    failure ??= failed;
    busy = false;
    notifyListeners();
    return failed == null;
  }
}

/// One finding, and what a person does with it.
///
/// The server writes an audit event for every read, so [refresh] runs when the
/// screen opens and when the person asks for it. A change is therefore not
/// followed by a read: assigning and noting answer with the finding, and for
/// the others what is known to have changed is put into [value] and [stale]
/// says that the rest is from before.
/// How far a timeline looks to either side, as on the web.
const timelineWindows = ['15m', '1h', '6h', '24h'];

/// Shown as something else (a tag), or a number nobody asked for.
const _timelineShownElsewhere = {'during_deployment', 'new', 'group_id'};

/// The details of a timeline event that are worth a line, in a fixed order:
/// the web's `timelineDetails`, tested with the same values.
List<(String, String)> timelineDetails(Map<String, String> details) => [
  for (final k in details.keys.toList()..sort())
    if (!_timelineShownElsewhere.contains(k) &&
        details[k] != '' &&
        details[k] != 'false' &&
        !(details[k] == '0' && (k == 'answered' || k == 'refused')))
      (k, details[k]!),
];

/// "shop 1.4.0 → 1.5.0"
String deploymentText(SecurityDeployment d) =>
    '${d.service} '
    '${d.previousVersion.isEmpty ? d.version : '${d.previousVersion} → ${d.version}'}';

/// What happened around a finding. Every read is an audit event, so it is read
/// when a person opens it, picks another window or pulls, and never by a timer.
class SecurityTimelineController extends DetailController<SecurityTimeline> {
  SecurityTimelineController(this._client, this.id);

  final OpenlogClient _client;
  final String id;
  String window = '1h';

  /// Sources the person switched off; the events stay loaded.
  final Set<String> hidden = {};

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<SecurityTimeline> fetch() =>
      _client.securityFindingTimeline(id, window: window);

  Future<void> look(String window) {
    this.window = window;
    loaded = false;
    return refresh();
  }

  void toggle(String source) {
    if (!hidden.remove(source)) hidden.add(source);
    notifyListeners();
  }

  List<SecurityTimelineEvent> get events => [
    for (final e in value?.events ?? const <SecurityTimelineEvent>[])
      if (!hidden.contains(e.source)) e,
  ];
}

class SecurityFindingController
    extends DetailController<SecurityFindingDetail> {
  SecurityFindingController(this._client, this.id);

  final OpenlogClient _client;
  final String id;

  bool busy = false;

  /// The history and the fix target are older than the last change.
  bool stale = false;

  /// True once anything was changed here, so the list behind is out of date.
  bool changed = false;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<SecurityFindingDetail> fetch() async {
    final v = await _client.securityFinding(id);
    stale = false;
    return v;
  }

  /// Reads it again after something else changed it.
  Future<bool> reload() => _act(() async {
    value = await _client.securityFinding(id);
    stale = false;
    return true;
  });

  Future<bool> setStatus(String status) => _act(() async {
    final answer = await _client.setSecurityFindingStatus([id], status);
    if (!answer.changed.contains(id)) {
      failure = const SessionFailure('securityNotChanged', '');
      return false;
    }
    _patch(status);
    return true;
  });

  Future<bool> assign(String userId) => _act(() async {
    value = await _client.assignSecurityFinding(id, userId);
    stale = false;
    return true;
  });

  Future<bool> note(String text) => _act(() async {
    value = await _client.addSecurityFindingNote(id, text);
    stale = false;
    return true;
  });

  /// Accepts the risk until [expiresAt], which has to be ahead and within the
  /// limit: the server refuses anything else, so it is not asked.
  Future<bool> accept({
    required String reason,
    required String ownerUserId,
    required DateTime expiresAt,
  }) => _act(() async {
    final now = DateTime.now();
    if (!expiresAt.isAfter(now) ||
        expiresAt.isAfter(
          now.add(Duration(days: value?.maxExceptionDays ?? maxExceptionDays)),
        )) {
      failure = const SessionFailure('securityExpiryLimit', '');
      return false;
    }
    final made = await _client.createSecurityException(
      id,
      reason: reason,
      ownerUserId: ownerUserId,
      expiresAt: expiresAt,
    );
    _patch('accepted', exception: made);
    return true;
  });

  Future<bool> revokeException() => _act(() async {
    final e = value?.exception;
    if (e == null) return false;
    await _client.revokeSecurityException(e.id);
    _patch('open');
    return true;
  });

  void _patch(String status, {SecurityException? exception}) {
    final v = value;
    if (v == null) return;
    value = SecurityFindingDetail.fromJson({
      ...v.toJson(),
      'status': status,
      'exception': exception?.toJson(),
      if (status == 'accepted' || status == 'resolved') 'overdue': false,
    });
    stale = true;
  }

  Future<bool> _act(Future<bool> Function() call) async {
    if (busy) return false;
    busy = true;
    failure = null;
    notifyListeners();
    try {
      final done = await call();
      changed = changed || done;
      return done;
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      failure = securityFailureOf(e);
    } on ApiShapeError catch (e) {
      failure = SessionFailure('unexpected', e.toString());
    } finally {
      busy = false;
      notifyListeners();
    }
    return false;
  }

  /// Whom a finding can be given to. Null when they could not be read, with
  /// the reason in [failure].
  Future<List<Member>?> members() async {
    List<Member>? out;
    await _act(() async {
      out = (await _client.members()).members;
      return false;
    });
    return out;
  }
}

class SecurityExceptionsController
    extends PagedListController<SecurityException>
    with OlderServerList<SecurityException> {
  SecurityExceptionsController(this._client);

  final OpenlogClient _client;

  /// The past ones instead of the running ones.
  bool ended = false;

  /// Which one is being revoked, so only that row is busy.
  String? revoking;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<ListPage<SecurityException>> fetchPage(int offset) =>
      readOrNotOffered(() async {
        final page = await _client.securityExceptions(
          state: ended ? 'ended' : 'active',
          limit: limit,
          offset: offset,
        );
        return ListPage(page.exceptions, hasMore: page.hasMore);
      });

  Future<bool> revoke(String id) async {
    if (revoking != null) return false;
    revoking = id;
    notifyListeners();
    SessionFailure? reported;
    try {
      await _client.revokeSecurityException(id);
    } on ApiUnreachable {
      reported = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      reported = securityFailureOf(e);
    }
    // Reloaded either way: a refusal means the row was already out of date.
    await refresh();
    failure = reported ?? failure;
    revoking = null;
    notifyListeners();
    return reported == null;
  }
}

/// Addresses blocked at the firewalls. A phone shows them and can end a block;
/// approving one needs a browser session.
class SecurityBlocksController extends PagedListController<SecurityBlock>
    with OlderServerList<SecurityBlock> {
  SecurityBlocksController(this._client);

  final OpenlogClient _client;

  /// The past ones instead of the running ones.
  bool ended = false;

  /// Which one is being ended, so only that row is busy.
  String? ending;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<ListPage<SecurityBlock>> fetchPage(int offset) =>
      readOrNotOffered(() async {
        final page = await _client.securityBlocks(
          state: ended ? 'ended' : 'active',
          limit: limit,
          offset: offset,
        );
        return ListPage(page.blocks, hasMore: page.hasMore);
      });

  Future<bool> unblock(String id) async {
    if (ending != null) return false;
    ending = id;
    notifyListeners();
    SessionFailure? reported;
    try {
      await _client.endSecurityBlock(id);
    } on ApiUnreachable {
      reported = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      reported = securityFailureOf(e);
    }
    await refresh();
    failure = reported ?? failure;
    ending = null;
    notifyListeners();
    return reported == null;
  }
}

class SecurityRulesController extends DetailController<SecurityRuleList> {
  SecurityRulesController(this._client);

  final OpenlogClient _client;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<SecurityRuleList> fetch() => _client.securityRules();
}

class SecurityScansController extends DetailController<List<SecurityScan>> {
  SecurityScansController(this._client);

  final OpenlogClient _client;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<List<SecurityScan>> fetch() async =>
      (await _client.securityScans()).scans;
}

/// What the phone shows of openlog-scanner: its state, its targets and its
/// last runs. Choosing what is scanned needs a browser session, because the
/// server refuses it to every other kind (auth.ActManageScanner is UserOnly).
class SecurityScannerView {
  const SecurityScannerView(this.scanner, this.targets, this.jobs, this.more);

  final SecurityScanner scanner;
  final List<SecurityScanTarget> targets;
  final List<SecurityScanJob> jobs;

  /// The server has more runs than these.
  final bool more;
}

/// A scanner asks for work every minute, or reports every half minute while it
/// scans; after ten minutes of silence it is away. The web has the same rule.
const scannerAwayAfter = Duration(minutes: 10);

bool scannerIsAway(DateTime lastSeenAt, {DateTime? now}) =>
    (now ?? DateTime.now()).difference(lastSeenAt) > scannerAwayAfter;

/// Whether a scan waits for an engine that no connected scanner has, such as
/// OpenVAS where it was not installed. The web has the same rule.
bool scanHasNoEngine(String scan, SecurityScanner scanner, {DateTime? now}) {
  final live = (scanner.scanners ?? const []).where(
    (s) =>
        !(s.keyRevoked ?? false) &&
        s.engines.isNotEmpty &&
        !scannerIsAway(s.lastSeenAt, now: now),
  );
  return live.isNotEmpty &&
      !live.any((s) => s.engines.any((e) => e.scan == scan && e.ready));
}

class SecurityScannerController extends DetailController<SecurityScannerView> {
  SecurityScannerController(this._client);

  final OpenlogClient _client;

  static const pageSize = 20;
  static const maxJobs = 100; // what the server sends at most

  int _limit = pageSize;

  /// Which run is being stopped, so only that one is busy.
  String? stopping;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  bool get canShowMore => (value?.more ?? false) && _limit < maxJobs;

  @override
  Future<SecurityScannerView> fetch() async {
    final scanner = await _client.securityScanner();
    if (!scanner.available) {
      return SecurityScannerView(scanner, const [], const [], false);
    }
    final targets = await _client.securityScanTargets();
    final jobs = await _client.securityScanJobs(limit: _limit);
    return SecurityScannerView(
      scanner,
      targets.targets,
      jobs.jobs,
      jobs.hasMore,
    );
  }

  Future<void> showMore() {
    _limit = _limit + pageSize > maxJobs ? maxJobs : _limit + pageSize;
    return refresh();
  }

  Future<List<SecurityScanSuppressedEvent>> suppressed(String id) async =>
      (await _client.securityScanSuppressed(id)).events;

  /// Asks a running scan to stop.
  Future<bool> stop(String id) async {
    if (stopping != null) return false;
    stopping = id;
    notifyListeners();
    SessionFailure? reported;
    try {
      await _client.cancelSecurityScanJob(id);
    } on ApiUnreachable {
      reported = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      // It had already ended: the refreshed list says how.
      if (e.status != 404) reported = securityFailureOf(e);
    }
    await refresh();
    failure = reported ?? failure;
    stopping = null;
    notifyListeners();
    return reported == null;
  }
}

class SecurityComplianceController
    extends DetailController<SecurityCompliance> {
  SecurityComplianceController(this._client);

  final OpenlogClient _client;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<SecurityCompliance> fetch() => _client.securityCompliance();
}

/// What a finding can have in its context, in the order it is shown: the web's
/// `CONTEXT_KEYS`. One of a newer server follows under its own name.
const securityContextKeys = <String>[
  'known_exploited',
  'command_line',
  'process',
  'process_chain',
  'parent',
  'user',
  'target_user',
  'login_user',
  'login_method',
  'login_address',
  'login_at',
  'login_other_addresses',
  'remote_address',
  'remote_port',
  'container',
  'image',
  'systemd_unit',
  'file',
  'file_owner',
  'package',
  'sha256',
  'directory',
  'pid',
  'parent_pid',
];

List<String> contextKeysOf(Map<String, String> context) => [
  for (final k in securityContextKeys)
    if ((context[k] ?? '').isNotEmpty) k,
  ...[
    for (final k in context.keys)
      if (!securityContextKeys.contains(k)) k,
  ]..sort(),
];

/// Who an address belongs to, in one line, as on the web.
String addressOwner(SecurityAddress a) => [
  if (a.hostname.isNotEmpty) a.hostname,
  if (a.asn > 0)
    a.networkName.isEmpty ? 'AS${a.asn}' : 'AS${a.asn} ${a.networkName}',
  if (a.country.isNotEmpty) a.country,
].join(' · ');

/// Findings that belong together: who logged in, what was started and where it
/// connected to. The list opens on what still needs somebody, as the findings
/// do.
class SecurityAttacksController extends PagedListController<SecurityAttack>
    with OlderServerList<SecurityAttack> {
  SecurityAttacksController(this._client);

  final OpenlogClient _client;

  /// The closed ones too.
  bool all = false;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<ListPage<SecurityAttack>> fetchPage(int offset) =>
      readOrNotOffered(() async {
        final page = await _client.securityAttacks(
          statuses: all ? const [] : defaultSecurityStatuses.toList(),
          limit: limit,
          offset: offset,
        );
        return ListPage(page.attacks, hasMore: page.hasMore);
      });
}

/// One attack. The server audits every read, so it is read when the screen
/// opens and when the person asks; a change answers with it as it is then.
class SecurityAttackController extends DetailController<SecurityAttackDetail> {
  SecurityAttackController(this._client, this.id);

  final OpenlogClient _client;
  final String id;
  bool busy = false;

  /// True once anything was changed here, so the lists behind are out of date.
  bool changed = false;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<SecurityAttackDetail> fetch() => _client.securityAttack(id);

  Future<bool> setStatus(String status) async {
    if (busy) return false;
    busy = true;
    failure = null;
    notifyListeners();
    try {
      value = await _client.setSecurityAttackStatus(id, status);
      changed = true;
      return true;
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      failure = securityFailureOf(e);
    } on ApiShapeError catch (e) {
      failure = SessionFailure('unexpected', e.toString());
    } finally {
      busy = false;
      notifyListeners();
    }
    return false;
  }
}
