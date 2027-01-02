// The start page: what its lines say and where they lead, and how somebody
// arranged it. A port of `web/src/lib/overview.ts`, tested with the same
// values.
import 'package:intl/intl.dart';

import '../l10n/app_localizations.dart';
import 'api/client.dart';
import 'api/schema.g.dart';
import 'detail.dart';
import 'incident_title.dart';
import 'percent.dart';
import 'rule_text.dart';
import 'usage.dart' show formatBytes;

const overviewRanges = ['1h', '24h', '7d'];

/// The sections this app knows, in their usual order.
const overviewSections = [
  'first',
  'changes',
  'anomalies',
  'machines',
  'applications',
  'security',
  'checks',
];

class OverviewController extends DetailController<Overview> {
  OverviewController(this.client);

  final OpenlogClient client;

  /// The window of this page. It offers fewer than the app bar does, and a day
  /// is what a start page is about.
  String range = '24h';

  /// Null until it was read, and on a server that keeps none.
  OverviewLayout? layout;

  /// The last change of the layout could not be saved.
  bool layoutFailed = false;

  Future<void> _saving = Future.value();

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<Overview> fetch() async {
    final kept = _layout();
    final answer = await client.overview(range);
    layout = await kept ?? layout;
    return answer;
  }

  Future<OverviewLayout?> _layout() async {
    try {
      return await client.overviewLayout();
    } on ApiException {
      return null; // the usual order will do
    } on ApiUnreachable {
      return null;
    } on ApiShapeError {
      return null;
    }
  }

  Future<void> choose(String next) async {
    if (next == range) return;
    range = next;
    notifyListeners();
    await refresh();
  }

  /// Shows the new arrangement at once and saves it, one change after the
  /// other, so that the last one is the one that stays.
  Future<void> arrange(OverviewLayout next) {
    layout = next;
    layoutFailed = false;
    notifyListeners();
    return _saving = _saving.then((_) async {
      if (!identical(layout, next)) return; // a later one is on its way
      try {
        await client.putOverviewLayout(next);
      } on Exception {
        layoutFailed = true;
        notifyListeners();
      }
    });
  }
}

// ---- layout ----

/// The sections to show, in order. One that the server does not send is left
/// out, and so is a list with nothing in it: the sentence says so.
List<String> shownSections(OverviewLayout? layout, Overview o) => [
  for (final s in layout?.order ?? overviewSections)
    if (overviewSections.contains(s) &&
        !(layout?.hidden.contains(s) ?? false) &&
        switch (s) {
          'security' => o.security != null,
          'anomalies' => o.anomalies != null,
          'first' => o.first.items.isNotEmpty,
          'changes' => o.changes.state.name != 'empty',
          _ => true,
        })
      s,
];

/// Moves one of the sections this app knows from one place to another. Entries
/// of a newer server keep theirs.
OverviewLayout moveSection(OverviewLayout layout, int from, int to) {
  final known = [
    for (final s in layout.order)
      if (overviewSections.contains(s)) s,
  ];
  final moved = known.removeAt(from);
  known.insert(to.clamp(0, known.length), moved);
  final next = known.iterator;
  return OverviewLayout(
    order: [
      for (final s in layout.order)
        if (overviewSections.contains(s)) (next..moveNext()).current else s,
    ],
    hidden: layout.hidden,
  );
}

OverviewLayout toggleSection(OverviewLayout layout, String s) => OverviewLayout(
  order: layout.order,
  hidden: layout.hidden.contains(s)
      ? [
          for (final x in layout.hidden)
            if (x != s) x,
        ]
      : [...layout.hidden, s],
);

const usualLayout = OverviewLayout(order: overviewSections, hidden: []);

String sectionName(L l, String s) => switch (s) {
  'first' => l.overviewEditSectionsFirst,
  'changes' => l.overviewEditSectionsChanges,
  'anomalies' => l.overviewEditSectionsAnomalies,
  'machines' => l.overviewEditSectionsMachines,
  'applications' => l.overviewEditSectionsApplications,
  'security' => l.overviewEditSectionsSecurity,
  'checks' => l.overviewEditSectionsChecks,
  _ => s,
};

/// Colors by id, so that a host has the same one in every chart. There are
/// six; two hosts share one only when no chart shows both.
Map<String, int> assignColors(List<List<String>> charts) {
  final out = <String, int>{};
  for (final chart in charts) {
    for (final id in chart) {
      if (out.containsKey(id)) continue;
      final near = {
        for (final c in charts)
          if (c.contains(id))
            for (final x in c) ?out[x],
      };
      final free = [
        for (var n = 0; n < 6; n++) n,
      ].where((n) => !near.contains(n));
      out[id] = free.firstWhere(
        (n) => !out.containsValue(n),
        orElse: () => free.isEmpty ? 0 : free.first,
      );
    }
  }
  return out;
}

// ---- words ----

/// "18 min", "3 h", "2 days": how long something takes or is ago.
String shortTime(L l, Duration d) {
  final m = d.isNegative ? 0 : d.inMinutes;
  if (m < 1) return l.overviewTimeNow;
  if (m < 60) return l.overviewTimeMinutes(m);
  if (m < 48 * 60) return l.overviewTimeHours((m / 60).round());
  return l.overviewTimeDays((m / 1440).round());
}

/// The time of day, with the date when it was not today.
String clock(L l, DateTime at, DateTime now) {
  final a = at.toLocal();
  final n = now.toLocal();
  final today = a.year == n.year && a.month == n.month && a.day == n.day;
  return DateFormat(today ? 'HH:mm' : 'd MMM HH:mm', l.localeName).format(a);
}

String overviewMs(L l, double v) => v >= 1000
    ? '${_trim(l, v / 1000, 2)} s'
    : '${_trim(l, v, v >= 10 ? 0 : 1)} ms';

/// At most [digits] decimals, without zeros at the end.
String _trim(L l, double v, int digits) =>
    (NumberFormat.decimalPattern(l.localeName)
          ..minimumFractionDigits = 0
          ..maximumFractionDigits = digits)
        .format(v);

String overviewCount(L l, double v) => _trim(l, v, v.abs() < 10 ? 2 : 1);

String _ratio(L l, double v) => _trim(l, v, 1);

String signalName(L l, String signal) => switch (signal) {
  'response_time' => l.overviewAnomaliesSignalsResponseTime,
  'requests' => l.overviewAnomaliesSignalsRequests,
  'error_rate' => l.overviewAnomaliesSignalsErrorRate,
  'visitors' => l.overviewAnomaliesSignalsVisitors,
  'page_views' => l.overviewAnomaliesSignalsPageViews,
  'page_load' => l.overviewAnomaliesSignalsPageLoad,
  'browser_errors' => l.overviewAnomaliesSignalsBrowserErrors,
  'cpu' => l.overviewAnomaliesSignalsCpu,
  'memory' => l.overviewAnomaliesSignalsMemory,
  'disk' => l.overviewAnomaliesSignalsDisk,
  'network_in' => l.overviewAnomaliesSignalsNetworkIn,
  'network_out' => l.overviewAnomaliesSignalsNetworkOut,
  'log_lines' => l.overviewAnomaliesSignalsLogLines,
  'log_errors' => l.overviewAnomaliesSignalsLogErrors,
  _ => signal,
};

String signalValue(L l, double? v, String unit) => v == null
    ? '–'
    : switch (unit) {
        'ms' => overviewMs(l, v),
        'percent' => formatPercent(v / 100, digits: 1),
        'bytes_per_second' => '${formatBytes(v)}/s',
        'per_minute' => l.overviewAnomaliesPerMinute(overviewCount(l, v)),
        _ => overviewCount(l, v),
      };

/// How far from the normal: "2.4 times" upwards, "78% below" downwards.
String anomalyTitle(L l, OverviewAnomaly a) {
  final name = a.subject.name;
  final signal = signalName(l, a.signal);
  final ratio = a.ratio;
  if (ratio == null) return '$name: $signal';
  return a.direction == 'down'
      ? l.overviewFirstAnomalyDown(name, signal, formatPercent(1 - ratio))
      : l.overviewFirstAnomalyUp(name, signal, _ratio(l, ratio));
}

String anomalyBadge(L l, OverviewAnomaly a) {
  final ratio = a.ratio;
  if (a.state == 'ended') return l.overviewAnomaliesOver;
  if (ratio == null) return signalName(l, a.signal);
  return a.direction == 'down'
      ? l.overviewAnomaliesDown(formatPercent(1 - ratio))
      : l.overviewAnomaliesUp(_ratio(l, ratio));
}

String _someOf(L l, List<String> names, int count) {
  final shown = names.take(3).toList();
  if (shown.isEmpty) return '';
  return count > shown.length
      ? l.overviewFirstMore(shown.join(', '), count - shown.length)
      : shown.join(', ');
}

/// A page of the app a line leads to. [id] is empty for the list itself.
enum PlaceKind {
  incidents,
  anomalies,
  attacks,
  findings,
  sensors,
  report,
  hosts,
  hostChanges,
  containers,
  synthetics,
  jobs,
  slos,
  services,
  errors,
  rum,
  fleet,
  server,
  addData,
}

class Place {
  const Place(this.kind, {this.id = '', this.name = '', this.sort = ''});

  final PlaceKind kind;
  final String id;
  final String name;

  /// The order of the list, such as the busiest hosts first.
  final String sort;
}

class PageLine {
  const PageLine(this.title, this.detail, this.place);

  final String title;
  final String detail;
  final Place place;
}

String _due(L l, OverviewItem x, DateTime now) {
  if (x.overdue) return l.overviewFirstDueOverdue;
  final due = x.dueAt?.toLocal();
  if (due == null) return '';
  final n = now.toLocal();
  if (due.year == n.year && due.month == n.month && due.day == n.day) {
    return l.overviewFirstDueToday;
  }
  return due.difference(n) < const Duration(hours: 36)
      ? l.overviewFirstDueTomorrow
      : '';
}

/// A line of "first these".
PageLine itemLine(L l, OverviewItem x, DateTime now) {
  final many = x.count > 1;
  final names = _someOf(l, x.names, x.count);
  final since = x.since;
  final full = x.fullAt == null
      ? ''
      : l.overviewFirstFull(shortTime(l, x.fullAt!.difference(now)));
  final began = since == null ? '' : l.overviewFirstSince(clock(l, since, now));

  PageLine line(String title, List<String> details, Place place) {
    final d = x.deployment;
    return PageLine(
      title,
      [
        ...details,
        if (d != null && since != null)
          l.overviewFirstAfter(
            shortTime(l, since.difference(d.at)),
            d.service,
            d.version,
          ),
        if (x.taken)
          x.takenBy.isEmpty
              ? l.overviewFirstTaken
              : l.overviewFirstTakenBy(x.takenBy),
      ].where((s) => s.isNotEmpty).join(' · '),
      place,
    );
  }

  Place one(PlaceKind kind) => Place(kind, id: many ? '' : x.id, name: x.name);
  switch (x.kind) {
    case 'incident':
      final inc = x.incident;
      if (many) {
        return line(
          l.overviewFirstIncidents(x.count, inc?.ruleName ?? ''),
          [names, began],
          one(PlaceKind.incidents),
        );
      }
      return line(
        inc == null ? x.name : incidentTitle(l, IncidentFacts.of(inc)),
        [began, full],
        Place(PlaceKind.incidents, id: x.id, name: inc?.ruleName ?? x.name),
      );
    case 'anomaly':
      final a = x.anomaly;
      if (many || a == null) {
        return line(l.overviewFirstAnomalies(x.count), [
          names,
        ], const Place(PlaceKind.anomalies));
      }
      // The pages of sudden changes are not in this app yet; the incident of
      // this one is.
      final inc = x.incident;
      return line(
        anomalyTitle(l, a),
        [began],
        inc == null
            ? Place(PlaceKind.anomalies, id: a.id, name: x.name)
            : Place(PlaceKind.incidents, id: inc.id, name: inc.ruleName),
      );
    case 'attack':
      return line(
        many
            ? l.overviewFirstAttacks(x.count)
            : l.overviewFirstAttack(
                x.name,
                findingTitle(x.title, l.localeName, ruleId: x.ruleId),
              ),
        [many ? names : began],
        one(PlaceKind.attacks),
      );
    case 'finding':
      return line(
        many
            ? l.overviewFirstFindings(x.count)
            : findingTitle(x.title, l.localeName, ruleId: x.ruleId),
        many
            ? [names, if (x.overdue) _due(l, x, now)]
            : [x.name, _due(l, x, now)],
        one(PlaceKind.findings),
      );
    case 'host_silent':
      return line(
        many
            ? l.overviewFirstHostsSilent(x.count)
            : l.overviewFirstHostSilent(x.name),
        [many ? names : began],
        one(PlaceKind.hosts),
      );
    case 'disk':
      return line(
        many
            ? l.overviewFirstDisks(x.count)
            : l.overviewFirstDisk(x.name, x.mountpoint, formatPercent(x.value)),
        [if (many) names, full],
        one(PlaceKind.hosts),
      );
    case 'check':
      return line(
        many ? l.overviewFirstChecks(x.count) : l.overviewFirstCheck(x.name),
        [many ? names : x.reason],
        one(PlaceKind.synthetics),
      );
    case 'job':
      return line(
        many
            ? l.overviewFirstJobs(x.count)
            : x.reason == 'failed'
            ? l.overviewFirstJobFailed(x.name)
            : l.overviewFirstJobLate(x.name),
        [many ? names : began],
        one(PlaceKind.jobs),
      );
    case 'backup':
      return line(
        x.reason == 'restore_test'
            ? l.overviewFirstBackupRestoreTest
            : l.overviewFirstBackupLate,
        [began],
        const Place(PlaceKind.server),
      );
    case 'slo':
      return line(
        many
            ? l.overviewFirstSlos(x.count)
            : l.overviewFirstSlo(x.name, formatPercent(x.value)),
        [names],
        one(PlaceKind.slos),
      );
  }
  // A kind of a newer server.
  return line(
    [x.title, x.name, x.kind].firstWhere((s) => s.isNotEmpty),
    const [],
    const Place(PlaceKind.incidents),
  );
}

String _inventory(L l, String category, String kind, int n) {
  final pick = switch (category) {
    'package' => (
      l.overviewChangesInventoryPackageAdded,
      l.overviewChangesInventoryPackageRemoved,
      l.overviewChangesInventoryPackageChanged,
    ),
    'container' => (
      l.overviewChangesInventoryContainerAdded,
      l.overviewChangesInventoryContainerRemoved,
      l.overviewChangesInventoryContainerChanged,
    ),
    'systemd_unit' || 'windows_service' || 'launchd_service' => (
      l.overviewChangesInventoryServiceAdded,
      l.overviewChangesInventoryServiceRemoved,
      l.overviewChangesInventoryServiceChanged,
    ),
    'user' => (
      l.overviewChangesInventoryUserAdded,
      l.overviewChangesInventoryUserRemoved,
      l.overviewChangesInventoryUserChanged,
    ),
    'listening_port' => (
      l.overviewChangesInventoryListeningPortAdded,
      l.overviewChangesInventoryListeningPortRemoved,
      l.overviewChangesInventoryListeningPortChanged,
    ),
    _ => (
      l.overviewChangesInventoryOtherAdded,
      l.overviewChangesInventoryOtherRemoved,
      l.overviewChangesInventoryOtherChanged,
    ),
  };
  return switch (kind) {
    'added' => pick.$1(n),
    'removed' => pick.$2(n),
    _ => pick.$3(n),
  };
}

/// A line of "what changed".
PageLine changeLine(L l, OverviewChange c) {
  final host = Place(PlaceKind.hosts, id: c.hostId, name: c.name);
  final from = c.previousVersion.isEmpty
      ? ''
      : l.overviewChangesFrom(c.previousVersion);
  switch (c.kind) {
    case 'deployment':
      return PageLine(
        c.rollback
            ? l.overviewChangesRollback(c.name, c.version)
            : l.overviewChangesDeployment(c.name, c.version),
        [from, c.environment].where((s) => s.isNotEmpty).join(' · '),
        Place(PlaceKind.services, id: c.name, name: c.name),
      );
    case 'openlog_update':
      return PageLine(
        l.overviewChangesOpenlog(c.version),
        from,
        const Place(PlaceKind.server),
      );
    case 'agent_update':
      return PageLine(
        l.overviewChangesAgents(c.version),
        l.overviewChangesAgentCount(c.count),
        const Place(PlaceKind.fleet),
      );
    case 'host_new':
      return PageLine(l.overviewChangesHostNew(c.name), '', host);
    case 'host_gone':
      return PageLine(
        l.overviewChangesHostGone(c.name),
        l.overviewChangesHostGoneHint,
        host,
      );
    case 'incident_ended':
      final inc = c.incident;
      return PageLine(
        l.overviewChangesIncident(
          inc == null ? c.name : incidentTitle(l, IncidentFacts.of(inc)),
        ),
        l.overviewChangesLasted(
          shortTime(l, Duration(seconds: c.durationSeconds)),
        ),
        Place(
          PlaceKind.incidents,
          id: inc?.id ?? '',
          name: inc?.ruleName ?? c.name,
        ),
      );
    case 'inventory':
      final several = c.hostCount > 1;
      final what = _inventory(l, c.category, c.changeKind, c.count);
      return PageLine(
        '${several ? l.overviewChangesHosts(c.hostCount) : c.name}: $what',
        _someOf(l, c.names, several ? c.hostCount : c.count),
        several
            ? const Place(PlaceKind.hosts)
            : Place(PlaceKind.hostChanges, id: c.hostId, name: c.name),
      );
  }
  return PageLine(c.name, '', const Place(PlaceKind.hosts));
}

String? _countText(L l, OverviewCount c) => switch (c.kind) {
  'incident' => l.overviewStatusCountsIncident(c.count),
  'anomaly' => l.overviewStatusCountsAnomaly(c.count),
  'attack' => l.overviewStatusCountsAttack(c.count),
  'finding' => l.overviewStatusCountsFinding(c.count),
  'host_silent' => l.overviewStatusCountsHostSilent(c.count),
  'disk' => l.overviewStatusCountsDisk(c.count),
  'check' => l.overviewStatusCountsCheck(c.count),
  'job' => l.overviewStatusCountsJob(c.count),
  'backup' => l.overviewStatusCountsBackup(c.count),
  'slo' => l.overviewStatusCountsSlo(c.count),
  _ => null,
};

String _partName(L l, String part) => switch (part) {
  'hosts' => l.overviewStatusPartsHosts,
  'incidents' => l.overviewStatusPartsIncidents,
  'anomalies' => l.overviewStatusPartsAnomalies,
  'disks' => l.overviewStatusPartsDisks,
  'security' => l.overviewStatusPartsSecurity,
  'checks' => l.overviewStatusPartsChecks,
  'jobs' => l.overviewStatusPartsJobs,
  'slos' => l.overviewStatusPartsSlos,
  'backup' => l.overviewStatusPartsBackup,
  _ => part,
};

/// The sentence at the top: a headline, and what it is about.
({String headline, String detail}) statusText(L l, Overview o) {
  final s = o.status;
  final unread = [
    for (final g in s.gaps)
      if (g.kind == OverviewGapKind.unread) _partName(l, g.name),
  ];
  final gaps = [
    for (final g in s.gaps)
      if (g.kind == OverviewGapKind.sensorSilent)
        l.overviewStatusSensor(
          g.name,
          shortTime(l, o.generatedAt.difference(g.since ?? o.generatedAt)),
          g.count,
        ),
    if (unread.isNotEmpty) l.overviewStatusUnread(unread.join(', ')),
  ];
  switch (s.state) {
    case OverviewStatusState.attention:
      final counts = [for (final c in s.counts) ?_countText(l, c)];
      return (
        headline: l.overviewStatusAttention(s.total),
        detail: [
          '${counts.join(', ')}.',
          if (gaps.isEmpty)
            o.first.total > s.total
                ? l.overviewStatusTaken
                : l.overviewStatusRest,
          ...gaps,
        ].join(' '),
      );
    case OverviewStatusState.partial:
      return (headline: l.overviewStatusPartial, detail: gaps.join(' '));
    case OverviewStatusState.newValue:
      return (
        headline: l.overviewStatusNew,
        detail: [l.overviewStatusNewDetail, ...gaps].join(' '),
      );
    default:
      return (
        headline: l.overviewStatusOk,
        detail: o.first.total > 0
            ? l.overviewStatusTaken
            : l.overviewStatusOkDetail,
      );
  }
}
