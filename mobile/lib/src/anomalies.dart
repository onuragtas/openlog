// Sudden changes that openlog finds without a rule (docs/contracts/alerting.md
// §8): the list, one of them, its settings, and how they are said. The words
// are those of `web/src/lib/anomalies.ts`.
import '../l10n/app_localizations.dart';
import 'api/client.dart';
import 'api/schema.g.dart';
import 'detail.dart';
import 'list_controller.dart';
import 'percent.dart';
import 'session.dart';
import 'usage.dart' show formatBytes;

class AnomaliesController extends PagedListController<Anomaly> {
  AnomaliesController(this.client);

  final OpenlogClient client;

  /// What is going on, what is over, or all.
  String state = 'active';
  AnomalyArea? area;

  /// What is watched, and why something may be missing. Null before the first
  /// answer.
  AnomalyCoverage? coverage;

  /// The server is older than this: it has no such list.
  bool notOffered = false;

  @override
  String get forbiddenKind => 'alertsForbidden';

  @override
  Future<ListPage<Anomaly>> fetchPage(int offset) async {
    try {
      final page = await client.anomalies(
        state: state,
        area: area?.wire ?? '',
        limit: limit,
        offset: offset,
      );
      coverage = page.coverage;
      notOffered = false;
      return ListPage(page.anomalies, hasMore: page.hasMore);
    } on ApiException catch (e) {
      if (e.status != 404) rethrow;
      notOffered = true;
      return const ListPage([]);
    }
  }

  Future<void> show({String? state, AnomalyArea? area, bool anyArea = false}) {
    this.state = state ?? this.state;
    this.area = anyArea ? null : area ?? this.area;
    return refresh();
  }
}

class AnomalyController extends DetailController<AnomalyDetail> {
  AnomalyController(this.client, this.id);

  final OpenlogClient client;
  final String id;

  /// What is being sent: once, signal or subject.
  String? busy;
  SessionFailure? markFailure;
  bool marked = false;

  @override
  String get forbiddenKind => 'alertsForbidden';

  @override
  Future<AnomalyDetail> fetch() => client.anomaly(id);

  Future<void> expected(String scope) async {
    busy = scope;
    markFailure = null;
    notifyListeners();
    try {
      await client.markAnomalyExpected(id, scope);
      marked = true;
      await refresh();
    } on ApiUnreachable {
      markFailure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      markFailure = e.status == 403
          ? const SessionFailure('alertsForbidden', '')
          : SessionFailure('unexpected', e.message);
    } finally {
      busy = null;
      notifyListeners();
    }
  }
}

class AnomalySettingsController extends DetailController<AnomalySettings> {
  AnomalySettingsController(this.client);

  final OpenlogClient client;
  bool saving = false;

  @override
  String get forbiddenKind => 'alertsForbidden';

  @override
  Future<AnomalySettings> fetch() => client.anomalySettings();

  Future<bool> save({
    required bool enabled,
    required Set<AnomalyArea> areas,
    required String sensitivity,
    required String notify,
    required List<AnomalyMuted> muted,
  }) async {
    saving = true;
    failure = null;
    notifyListeners();
    try {
      value = await client.updateAnomalySettings({
        'enabled': enabled,
        'areas': [for (final a in areas) a.wire],
        'sensitivity': sensitivity,
        'notify': notify,
        'muted': [
          for (final m in muted)
            {'subject': m.subject.toJson(), 'signal': m.signal?.wire},
        ],
      });
      return true;
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      failure = e.status == 403
          ? const SessionFailure('alertsForbidden', '')
          : SessionFailure('unexpected', e.message);
    } finally {
      saving = false;
      notifyListeners();
    }
    return false;
  }
}

/// The row of an opened one: the two are generated as classes of their own
/// with the same fields.
Anomaly anomalyRow(AnomalyDetail a) => Anomaly.fromJson(a.toJson());

String anomalySignal(L l, AnomalySignal s) => switch (s) {
  AnomalySignal.responseTime => l.anomaliesSignalResponseTime,
  AnomalySignal.requests => l.anomaliesSignalRequests,
  AnomalySignal.errorRate => l.anomaliesSignalErrorRate,
  AnomalySignal.visitors => l.anomaliesSignalVisitors,
  AnomalySignal.pageViews => l.anomaliesSignalPageViews,
  AnomalySignal.pageLoad => l.anomaliesSignalPageLoad,
  AnomalySignal.browserErrors => l.anomaliesSignalBrowserErrors,
  AnomalySignal.cpu => l.anomaliesSignalCpu,
  AnomalySignal.memory => l.anomaliesSignalMemory,
  AnomalySignal.disk => l.anomaliesSignalDisk,
  AnomalySignal.networkIn => l.anomaliesSignalNetworkIn,
  AnomalySignal.networkOut => l.anomaliesSignalNetworkOut,
  AnomalySignal.logLines => l.anomaliesSignalLogLines,
  AnomalySignal.logErrors => l.anomaliesSignalLogErrors,
  AnomalySignal.unknown => '?',
};

String anomalyAreaName(L l, AnomalyArea a) => switch (a) {
  AnomalyArea.service => l.anomaliesAreaService,
  AnomalyArea.web => l.anomaliesAreaWeb,
  AnomalyArea.host => l.anomaliesAreaHost,
  AnomalyArea.log => l.anomaliesAreaLog,
  AnomalyArea.unknown => '?',
};

String anomalySubjectKind(L l, AnomalySubject s) => switch (s.type) {
  AnomalySubjectType.service => l.anomaliesSubjectService,
  AnomalySubjectType.site => l.anomaliesSubjectSite,
  AnomalySubjectType.host => l.anomaliesSubjectHost,
  AnomalySubjectType.program => l.anomaliesSubjectProgram,
  AnomalySubjectType.unknown => '?',
};

/// "checkout: response time went up".
String anomalyTitle(L l, Anomaly a) => (a.direction == AnomalyDirection.down
    ? l.anomaliesDown
    : l.anomaliesUp)(a.subject.name, anomalySignal(l, a.signal));

/// A number with one decimal at most, none from a hundred up.
String anomalyNumber(double v) {
  final s = v.abs() >= 100 ? v.toStringAsFixed(0) : v.toStringAsFixed(1);
  final short = s.endsWith('.0') ? s.substring(0, s.length - 2) : s;
  return percentLanguage == 'tr' ? short.replaceAll('.', ',') : short;
}

String anomalyValue(L l, double v, AnomalyUnit unit) => switch (unit) {
  AnomalyUnit.ms =>
    v >= 1000 ? '${anomalyNumber(v / 1000)} s' : '${anomalyNumber(v)} ms',
  AnomalyUnit.percent => formatPercent(v / 100, digits: 1),
  AnomalyUnit.perMinute => l.anomaliesPerMinute(anomalyNumber(v)),
  AnomalyUnit.bytesPerSecond => '${formatBytes(v)}/s',
  _ => anomalyNumber(v),
};

/// "normally at most 320 ms": the edge that was crossed.
String anomalyNormal(
  L l, {
  required bool down,
  required double low,
  required double high,
  required AnomalyUnit unit,
}) => down
    ? l.anomaliesNormalLow(anomalyValue(l, low, unit))
    : l.anomaliesNormalHigh(anomalyValue(l, high, unit));

String anomalyNormalOf(L l, Anomaly a) => anomalyNormal(
  l,
  down: a.direction == AnomalyDirection.down,
  low: a.normalLow,
  high: a.normalHigh,
  unit: a.unit,
);

/// How it ended; null while it goes on.
String? anomalyEnd(L l, Anomaly a) => a.state != AnomalyState.ended
    ? null
    : switch (a.endReason) {
        AnomalyEndReason.recovered => l.anomaliesRecovered,
        AnomalyEndReason.newLevel => l.anomaliesNewLevel,
        AnomalyEndReason.expected => l.anomaliesMarked,
        AnomalyEndReason.noData => l.anomaliesNoData,
        AnomalyEndReason.off => l.anomaliesSwitchedOff,
        _ => l.anomaliesOver,
      };

/// Why it was reported, in the order it is told. What this build does not
/// know is left out.
List<String> anomalyWhy(L l, List<String> codes) => [
  for (final (code, text) in [
    ('season_weekly', l.anomaliesWhyWeekly),
    ('season_daily', l.anomaliesWhyDaily),
    ('season_recent', l.anomaliesWhyRecent),
    ('sudden', l.anomaliesWhySudden),
    ('stopped', l.anomaliesWhyStopped),
    ('began_first', l.anomaliesWhyFirst),
    ('after_deployment', l.anomaliesWhyDeployment),
    ('busy', l.anomaliesWhyBusy),
  ])
    if (codes.contains(code)) text,
];
