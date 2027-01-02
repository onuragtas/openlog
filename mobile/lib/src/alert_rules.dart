// The alert rule form without its widgets: what a rule of each type is made
// of, what the server takes, and what a preview found.
//
// A port of `web/src/lib/alerts.ts`, which mirrors the validation in
// internal/alert. Both consoles edit the same rules, so a field one of them
// does not know would be emptied by the next save from it.
import 'api/schema.g.dart';
import 'durations.dart';
import 'infra_detail.dart' show labelsText;
import 'oql_alert.dart';

const alertRuleTypes = [
  'metric_threshold', 'log_match', 'no_data', 'discovery', 'apm', //
  'apm_no_data', 'apm_error', 'oql', 'slo_burn', 'anomaly', 'inventory_change',
];
const aggregations = [
  'avg', 'min', 'max', 'sum', 'last', 'count', 'rate', 'p50', 'p95', 'p99', //
];

/// A baseline reads the 1-minute rollup, which keeps no raw points for a rate
/// or percentiles (alerting.md §2.12).
const rollupAggregations = ['avg', 'min', 'max', 'sum', 'count', 'last'];
const seriesAggregations = ['avg', 'sum', 'min', 'max'];
const alertOperators = ['gt', 'gte', 'lt', 'lte'];
const alertSeverities = ['critical', 'warning', 'info'];
const apmMetrics = [
  'throughput', 'error_rate', 'errors', 'avg_ms', 'p50_ms', 'p95_ms', //
  'p99_ms', 'apdex',
];
const logSeverities = ['', 'TRACE', 'DEBUG', 'INFO', 'WARN', 'ERROR', 'FATAL'];
const filterOps = ['eq', 'neq', 'in', 'not_in', 'contains'];
const watchedCategories = [
  'package', 'listening_port', 'user', 'systemd_unit', 'discovered_service', //
  'container', 'kernel_module', 'mount', 'network_interface', 'os', 'hardware',
  'launchd_service', 'windows_service',
];
const watchedKinds = ['added', 'removed', 'changed'];

/// The seasons of a baseline and their length in minutes.
const anomalySeasons = {
  'none': 0,
  'hourly': 60,
  'daily': 1440,
  'weekly': 10080,
};

/// Rules about an event, which ignore "for at least".
bool isEventRule(String type) =>
    type == 'discovery' || type == 'apm_error' || type == 'inventory_change';

/// What a rule can be split by with a tap; anything else is a dimension.
const _groups = {'host', 'service', 'environment', 'transaction', 'namespace'};

class FilterDraft {
  FilterDraft({this.field = 'host.id', this.op = 'eq', this.values = ''});

  String field;
  String op;

  /// Separated by commas for `in` and `not_in`.
  String values;
}

class LabelDraft {
  LabelDraft([this.key = '', this.value = '']);

  String key;
  String value;
}

/// What is in the form. Typed numbers stay text until they are sent.
class RuleDraft {
  RuleDraft(this.type) {
    switch (type) {
      case 'log_match':
        operator = 'gte';
        threshold = '1';
      case 'discovery':
        windowSeconds = 900;
        groupBy = [];
        intervalSeconds = 300;
      case 'apm':
        metric = 'p95_ms';
        groupBy = [];
      case 'apm_no_data':
        windowSeconds = 600;
        groupBy = [];
      case 'apm_error':
        event = 'new_group';
        groupBy = [];
      case 'slo_burn':
        windowSeconds = 3600;
        groupBy = [];
      case 'oql':
        groupBy = [];
      case 'anomaly':
        signal = 'metric';
      case 'inventory_change':
        windowSeconds = 900;
        groupBy = [];
    }
  }

  /// A stored rule, or the definition a template was rendered into.
  factory RuleDraft.fromJson(Map<String, Object?> rule) {
    final d = RuleDraft('${rule['type']}');
    T of<T>(Map<String, Object?> m, String key, T fallback) =>
        m[key] is T ? m[key] as T : fallback;
    int seconds(Map<String, Object?> m, String key, int fallback) =>
        m[key] is num ? (m[key] as num).round() : fallback;
    String number(Map<String, Object?> m, String key, [String fallback = '']) =>
        m[key] is num ? numberText(m[key] as num) : fallback;
    // Zero is how "not set" is stored for these.
    String positive(Map<String, Object?> m, String key) =>
        m[key] is num && m[key] != 0 ? numberText(m[key] as num) : '';

    d
      ..name = of(rule, 'name', '')
      ..description = of(rule, 'description', '')
      ..severity = of(rule, 'severity', d.severity)
      ..enabled = of(rule, 'enabled', true)
      ..intervalSeconds = seconds(rule, 'interval_seconds', d.intervalSeconds)
      ..forSeconds = seconds(rule, 'for_seconds', 0)
      ..recoveryForSeconds = seconds(rule, 'recovery_for_seconds', 0)
      ..renotifySeconds = seconds(rule, 'renotify_interval_seconds', 0)
      ..channelIds = [...of<List>(rule, 'channel_ids', const []).cast<String>()]
      ..runbookUrl = of(rule, 'runbook_url', '')
      ..labels = [
        for (final e in of<Map>(rule, 'labels', const {}).entries)
          LabelDraft('${e.key}', '${e.value}'),
      ]
      ..version = rule['version'] is num
          ? (rule['version'] as num).round()
          : null;
    if (d.intervalSeconds == 0) {
      d.intervalSeconds = RuleDraft(d.type).intervalSeconds;
    }
    if (rule['flapping'] case final Map<String, Object?> f) {
      d
        ..flapping = of(f, 'enabled', true)
        ..flappingTransitions = number(f, 'transitions', '4')
        ..flappingWindow = seconds(f, 'window_seconds', 3600)
        ..flappingHold = seconds(f, 'hold_seconds', 600);
    }

    final c = of<Map<String, Object?>>(rule, 'condition', const {});
    final groups = of<List>(c, 'group_by', const []).cast<String>();
    d
      ..metric = of(c, 'metric', d.metric)
      ..aggregation = of(c, 'aggregation', d.aggregation)
      ..seriesAggregation = of(c, 'series_aggregation', '')
      ..windowSeconds = seconds(c, 'window_seconds', d.windowSeconds)
      ..lookbackSeconds = seconds(c, 'lookback_seconds', d.lookbackSeconds)
      ..filters = [
        for (final f in of<List>(c, 'filters', const []).cast<Map>())
          FilterDraft(
            field: '${f['field']}',
            op: '${f['op']}',
            values: (f['values'] as List? ?? const []).join(', '),
          ),
      ]
      ..groupBy = [...groups.where(_groups.contains)]
      ..dimensions = groups.where((g) => !_groups.contains(g)).join(', ')
      ..operator = of(c, 'operator', d.operator)
      ..threshold = number(c, 'threshold')
      ..recoveryThreshold = number(c, 'recovery_threshold')
      ..missingData = of(c, 'missing_data', 'keep')
      ..query = of(c, 'query', '')
      ..severityMin = of(c, 'severity_min', '')
      ..signal = of(c, 'signal', d.signal)
      ..event = of(c, 'event', d.event)
      ..match = of(c, 'match', '')
      ..serviceName = of(c, 'service_name', '')
      ..environment = of(c, 'environment', '')
      ..transactionName = of(c, 'transaction_name', '')
      ..minRequests = positive(c, 'min_requests')
      ..minCount = positive(c, 'min_count')
      ..sloId = of(c, 'slo_id', '')
      ..seasonality = of(c, 'seasonality', d.seasonality)
      ..lookbackDays = number(c, 'lookback_days', d.lookbackDays)
      ..direction = of(c, 'direction', d.direction)
      ..sensitivity = number(c, 'sensitivity', d.sensitivity)
      ..minSamples = number(c, 'min_samples', d.minSamples)
      ..minDeviation = positive(c, 'min_deviation')
      ..category = of(c, 'category', d.category)
      ..keyPattern = of(c, 'key_pattern', '')
      ..unexplainedOnly = of(c, 'unexplained_only', false);
    if (c['kinds'] case final List kinds) d.kinds = kinds.cast<String>();
    final windows = of<List>(c, 'windows', const []);
    for (final (i, w) in [d.fast, d.slow].indexed) {
      if (i >= windows.length) break;
      final stored = windows[i] as Map<String, Object?>;
      w
        ..factor = number(stored, 'factor', w.factor)
        ..longSeconds = seconds(stored, 'long_seconds', w.longSeconds)
        ..shortSeconds = seconds(stored, 'short_seconds', w.shortSeconds);
    }
    // No form asks for these two, and a save must not drop them.
    for (final key in const ['service_namespace', 'transaction_type']) {
      if (c[key] != null) d.kept[key] = c[key];
    }
    return d;
  }

  String type;
  String name = '';
  String description = '';
  String severity = 'warning';
  bool enabled = true;
  int intervalSeconds = 60;
  int forSeconds = 0;
  int recoveryForSeconds = 0;
  int renotifySeconds = 0;
  List<String> channelIds = [];
  String runbookUrl = '';
  List<LabelDraft> labels = [];
  bool flapping = true;
  String flappingTransitions = '4';
  int flappingWindow = 3600;
  int flappingHold = 600;

  /// The version that was read, or null for a new rule.
  int? version;

  String metric = '';
  String aggregation = 'avg';
  String seriesAggregation = '';
  int windowSeconds = 300;
  int lookbackSeconds = 86400;
  List<FilterDraft> filters = [];
  List<String> groupBy = ['host'];

  /// Attributes to split by, separated by commas.
  String dimensions = '';
  String operator = 'gt';
  String threshold = '';
  String recoveryThreshold = '';
  String missingData = 'keep';
  String query = '';
  String severityMin = '';
  String signal = 'host';
  String event = 'service_disappeared';
  String match = '';
  String serviceName = '';
  String environment = '';
  String transactionName = '';
  String minRequests = '';
  String minCount = '';
  String sloId = '';
  final fast = BurnDraft('fast', '14.4', 3600, 300);
  final slow = BurnDraft('slow', '6', 21600, 1800);
  String seasonality = 'daily';
  String lookbackDays = '7';
  String direction = 'upper';
  String sensitivity = '3';
  String minSamples = '3';
  String minDeviation = '';
  String category = 'listening_port';
  String keyPattern = '';
  List<String> kinds = ['added'];
  bool unexplainedOnly = false;
  final Map<String, Object?> kept = {};

  /// Another type: what the types share stays, the condition starts over.
  RuleDraft changeType(String to) => RuleDraft(to)
    ..name = name
    ..description = description
    ..severity = severity
    ..enabled = enabled
    ..forSeconds = isEventRule(to) ? 0 : forSeconds
    ..recoveryForSeconds = recoveryForSeconds
    ..renotifySeconds = renotifySeconds
    ..channelIds = channelIds
    ..runbookUrl = runbookUrl
    ..labels = labels
    ..flapping = flapping
    ..flappingTransitions = flappingTransitions
    ..flappingWindow = flappingWindow
    ..flappingHold = flappingHold
    ..version = version
    ..filters = [
      for (final f in filters)
        if (_filterFits(f.field, to)) f,
    ];

  /// The signal of a "no data" rule: a host reports no attributes.
  void changeNoDataSignal(String to) {
    signal = to;
    groupBy = ['host'];
    if (to != 'host') return;
    filters = [
      for (final f in filters)
        if (!f.field.startsWith('attr.') && f.field != 'service.name') f,
    ];
  }

  void changeAnomalySignal(String to) {
    signal = to;
    metric = to == 'apm' ? 'p95_ms' : '';
    groupBy = to == 'apm' ? [] : ['host'];
    dimensions = '';
    filters = [];
  }

  /// Which kinds of field a filter of this rule can be about.
  List<String> get filterFields =>
      type == 'discovery' ||
          type == 'inventory_change' ||
          (type == 'no_data' && signal == 'host')
      ? const ['host.id', 'host.name', 'resource']
      : const ['host.id', 'host.name', 'service.name', 'attr', 'resource'];

  List<Map<String, Object?>> _filters() => [
    for (final f in filters)
      if (f.field.trim().isNotEmpty)
        {
          'field': f.field.trim(),
          'op': f.op,
          'values': f.op == 'in' || f.op == 'not_in'
              ? commaList(f.values)
              : commaList(f.values).take(1).toList(),
        },
  ];

  Map<String, Object?> _condition() {
    final groups = [...groupBy, ...commaList(dimensions)];
    final compare = <String, Object?>{
      'operator': operator,
      if (typedNumber(threshold) case final v?) 'threshold': wholeOr(v),
      'recovery_threshold': switch (typedNumber(recoveryThreshold)) {
        final v? => wholeOr(v),
        null => null,
      },
    };
    num number(String text, num fallback) => switch (typedNumber(text)) {
      final v? => wholeOr(v),
      null => fallback,
    };
    final service = <String, Object?>{
      ...kept,
      'service_name': serviceName.trim(),
      'environment': environment.trim().isEmpty ? null : environment.trim(),
    };
    final measure = <String, Object?>{
      'metric': metric.trim(),
      'aggregation': aggregation,
      if (seriesAggregation.isNotEmpty) 'series_aggregation': seriesAggregation,
      'filters': _filters(),
    };
    return switch (type) {
      'metric_threshold' => {
        ...measure,
        'group_by': groups,
        'window_seconds': windowSeconds,
        ...compare,
        'missing_data': missingData,
      },
      'log_match' => {
        'query': query,
        'severity_min': severityMin,
        'filters': _filters(),
        'group_by': groups,
        'window_seconds': windowSeconds,
        ...compare,
      },
      'no_data' => {
        'signal': signal,
        if (signal == 'metric') 'metric': metric.trim(),
        'filters': _filters(),
        'group_by': groups.isEmpty ? ['host'] : groups,
        'window_seconds': windowSeconds,
        'lookback_seconds': lookbackSeconds,
      },
      'discovery' => {
        'event': event,
        'filters': _filters(),
        'match': match,
        'window_seconds': windowSeconds,
        'lookback_seconds': lookbackSeconds,
      },
      'inventory_change' => {
        'category': category,
        'key_pattern': keyPattern.trim(),
        'kinds': kinds,
        'unexplained_only': unexplainedOnly,
        'filters': _filters(),
        'window_seconds': windowSeconds,
      },
      'apm' => {
        ...service,
        'transaction_name': transactionName.trim(),
        'metric': metric,
        'group_by': groupBy,
        'window_seconds': windowSeconds,
        'min_requests': number(minRequests, 0),
        ...compare,
        'missing_data': missingData,
      },
      'apm_no_data' => {
        ...service,
        'group_by': groupBy,
        'window_seconds': windowSeconds,
        'lookback_seconds': lookbackSeconds,
      },
      // The attributes after FACET are the series.
      'oql' => {
        'query': query.trim(),
        'window_seconds': windowSeconds,
        ...compare,
        'missing_data': missingData,
      },
      'apm_error' => {
        'event': event,
        ...service,
        'match': match,
        'window_seconds': windowSeconds,
        if (event == 'new_group') 'min_count': number(minCount, 0),
      },
      // The factors are the thresholds (alerting.md §2.11).
      'slo_burn' => {
        'slo_id': sloId,
        'windows': [
          for (final w in [fast, slow])
            {
              'name': w.name,
              'factor': number(w.factor, 0),
              'long_seconds': w.longSeconds,
              'short_seconds': w.shortSeconds,
            },
        ],
      },
      _ => {
        'signal': signal == 'apm' ? 'apm' : 'metric',
        if (signal == 'apm') ...{
          ...service,
          'transaction_name': transactionName.trim(),
          'metric': metric,
          'min_requests': number(minRequests, 0),
        } else
          ...measure,
        'group_by': signal == 'apm' ? groupBy : groups,
        'window_seconds': windowSeconds,
        'seasonality': seasonality,
        'lookback_days': number(lookbackDays, 7),
        'direction': direction,
        'sensitivity': number(sensitivity, 3),
        'min_samples': number(minSamples, 3),
        'min_deviation': number(minDeviation, 0),
      },
    };
  }

  /// An `AlertRuleInput` of the contract.
  Map<String, Object?> toInput() => {
    'name': name.trim(),
    'description': description,
    'type': type,
    'severity': severity,
    'enabled': enabled,
    'interval_seconds': intervalSeconds,
    'for_seconds': isEventRule(type) ? 0 : forSeconds,
    'recovery_for_seconds': recoveryForSeconds,
    'condition': _condition(),
    'channel_ids': channelIds,
    'renotify_interval_seconds': renotifySeconds,
    'flapping': {
      'enabled': flapping,
      'transitions': int.tryParse(flappingTransitions.trim()) ?? 4,
      'window_seconds': flappingWindow,
      'hold_seconds': flappingHold,
    },
    'runbook_url': runbookUrl.trim(),
    'labels': {
      for (final l in labels)
        if (l.key.trim().isNotEmpty) l.key.trim(): l.value,
    },
    if (version != null) 'version': version,
  };

  /// What a preview is asked with, or null while the condition has a mistake.
  Map<String, Object?>? toPreview() {
    final errors = validateRule(this).keys;
    if (errors.any((e) => !_notInPreview(e))) return null;
    return {
      ...toInput(),
      'name': name.trim().isEmpty ? 'preview' : name.trim(),
      'labels': <String, Object?>{},
      'runbook_url': '',
      'renotify_interval_seconds': 0,
    };
  }
}

/// One of the two burn windows of an SLO rule.
class BurnDraft {
  BurnDraft(this.name, this.factor, this.longSeconds, this.shortSeconds);

  final String name;
  String factor;
  int longSeconds;
  int shortSeconds;
}

bool _notInPreview(String field) =>
    field.startsWith('labels.') ||
    const {
      'name',
      'runbook_url',
      'renotify',
      'recovery_for',
      'flapping',
      'flapping_window',
      'flapping_hold',
    }.contains(field);

/// Whether a rule of [type] can still evaluate a filter after the type changed.
bool _filterFits(String field, String type) => switch (type) {
  'apm' || 'apm_no_data' || 'apm_error' || 'slo_burn' || 'oql' => false,
  // The 1-minute rollup has no host name and no resource attributes.
  'anomaly' =>
    field == 'host.id' || field == 'service.name' || field.startsWith('attr.'),
  'discovery' || 'no_data' || 'inventory_change' => !field.startsWith('attr.'),
  _ => true,
};

/// What is wrong with a field.
class RuleIssue {
  const RuleIssue(this.kind, {this.min, this.max, this.count});

  /// `required`, `number`, `range`, `recoverySide`, `labelKey`, `dimensions`,
  /// `filterValues`, `renotify`, `url`, `oqlQuery`, `anomalySeason` or
  /// `anomalySamples`.
  final String kind;
  final num? min;
  final num? max;
  final int? count;
}

final _labelKey = RegExp(r'^[a-zA-Z0-9_.-]{1,64}$');
final _attributeKey = RegExp(r'^[A-Za-z0-9_.\-/]{1,128}$');
final _webUrl = RegExp(r'^https?://[^\s/]+');

/// The checks of the web, by field. The server has the last word.
Map<String, RuleIssue> validateRule(RuleDraft d) {
  final e = <String, RuleIssue>{};
  void within(String field, num v, num min, num max) {
    if (v < min || v > max) e[field] = RuleIssue('range', min: min, max: max);
  }

  void needed(String field, String v) {
    if (v.trim().isEmpty) e[field] = const RuleIssue('required');
  }

  void notNegative(String field, String v) {
    if (v.trim().isNotEmpty && (typedNumber(v) ?? -1) < 0) {
      e[field] = const RuleIssue('number');
    }
  }

  needed('name', d.name);
  within('interval', d.intervalSeconds, 10, 3600);
  if (!isEventRule(d.type)) within('for', d.forSeconds, 0, 86400);
  within('recovery_for', d.recoveryForSeconds, 0, 86400);
  if (d.renotifySeconds != 0 &&
      (d.renotifySeconds < 300 || d.renotifySeconds > 604800)) {
    e['renotify'] = const RuleIssue('renotify');
  }
  if (d.flapping) {
    within('flapping', int.tryParse(d.flappingTransitions.trim()) ?? 0, 2, 20);
    within('flapping_window', d.flappingWindow, 300, 86400);
    within('flapping_hold', d.flappingHold, 60, 86400);
  }
  final runbook = d.runbookUrl.trim();
  if (runbook.isNotEmpty && !_webUrl.hasMatch(runbook)) {
    e['runbook_url'] = const RuleIssue('url');
  }
  for (final (i, l) in d.labels.indexed) {
    if (l.key.trim().isNotEmpty && !_labelKey.hasMatch(l.key.trim())) {
      e['labels.$i'] = const RuleIssue('labelKey');
    }
  }
  if (const {'metric_threshold', 'log_match', 'apm', 'oql'}.contains(d.type)) {
    final limit = typedNumber(d.threshold);
    if (d.threshold.trim().isEmpty) {
      e['threshold'] = const RuleIssue('required');
    } else if (limit == null) {
      e['threshold'] = const RuleIssue('number');
    }
    final recovery = typedNumber(d.recoveryThreshold);
    if (d.recoveryThreshold.trim().isNotEmpty && recovery == null) {
      e['recovery_threshold'] = const RuleIssue('number');
    }
    if (limit != null && recovery != null) {
      final up = d.operator == 'gt' || d.operator == 'gte';
      if (up ? recovery > limit : recovery < limit) {
        e['recovery_threshold'] = const RuleIssue('recoverySide');
      }
    }
  }
  void lookback(int least) => within(
    'lookback',
    d.lookbackSeconds,
    d.windowSeconds + 1 > least ? d.windowSeconds + 1 : least,
    604800,
  );
  switch (d.type) {
    case 'metric_threshold':
      needed('metric', d.metric);
      within('window', d.windowSeconds, 10, 21600);
    case 'log_match':
      within('window', d.windowSeconds, 10, 21600);
    case 'no_data':
      if (d.signal == 'metric') needed('metric', d.metric);
      within('window', d.windowSeconds, 60, 86400);
      lookback(600);
    case 'discovery':
      within('window', d.windowSeconds, 300, 86400);
      lookback(0);
    case 'inventory_change':
      // To the server no kind at all is every kind, which is not what an empty
      // selection says.
      if (d.kinds.isEmpty) e['kinds'] = const RuleIssue('required');
      within('window', d.windowSeconds, 300, 86400);
    case 'apm':
      needed('service_name', d.serviceName);
      within('window', d.windowSeconds, 60, 21600);
      notNegative('min_requests', d.minRequests);
    case 'apm_no_data':
      within('window', d.windowSeconds, 60, 86400);
      lookback(600);
    case 'apm_error':
      within('window', d.windowSeconds, 60, 86400);
      if (d.event == 'new_group') notNegative('min_count', d.minCount);
    case 'slo_burn':
      needed('slo_id', d.sloId);
      for (final w in [d.fast, d.slow]) {
        final factor = typedNumber(w.factor);
        if (factor == null || factor <= 0 || factor > 1000) {
          e['${w.name}_factor'] = const RuleIssue('number');
        }
        within('${w.name}_long', w.longSeconds, 300, 86400);
        within('${w.name}_short', w.shortSeconds, 60, w.longSeconds);
      }
    case 'anomaly':
      if (d.signal == 'apm') {
        needed('service_name', d.serviceName);
        notNegative('min_requests', d.minRequests);
      } else {
        needed('metric', d.metric);
      }
      within('window', d.windowSeconds, 60, 21600);
      final days = int.tryParse(d.lookbackDays.trim()) ?? 0;
      within('lookback_days', days, 1, 28);
      within('sensitivity', typedNumber(d.sensitivity) ?? -1, 0.5, 20);
      final samples = int.tryParse(d.minSamples.trim()) ?? -1;
      within('min_samples', samples, 2, 50);
      notNegative('min_deviation', d.minDeviation);
      // Every sample has to cover the same part of the season.
      final season = anomalySeasons[d.seasonality] ?? 0;
      final minutes = (d.windowSeconds / 60).round();
      if (season > 0 && minutes > 0 && season % minutes != 0) {
        e['window'] = const RuleIssue('anomalySeason');
      }
      final step = season > 0
          ? season
          : minutes < 1
          ? 1
          : minutes;
      final lags = days * 1440 ~/ step;
      if (!e.containsKey('lookback_days') && lags < samples) {
        e['lookback_days'] = RuleIssue('anomalySamples', count: lags);
      }
    case 'oql':
      needed('query', d.query);
      if (d.query.trim().isNotEmpty && alertQueryIssues(d.query).isNotEmpty) {
        e['query'] = const RuleIssue('oqlQuery');
      }
      within('window', d.windowSeconds, 60, 21600);
  }
  if (commaList(
    d.dimensions,
  ).any((g) => !g.startsWith('attr.') && !g.startsWith('resource.'))) {
    e['dimensions'] = const RuleIssue('dimensions');
  }
  for (final (i, f) in d.filters.indexed) {
    final key = attributeKey(f.field);
    if (key != null && !_attributeKey.hasMatch(key)) {
      e['filters.$i'] = const RuleIssue('labelKey');
    } else if (commaList(f.values).isEmpty) {
      e['filters.$i'] = const RuleIssue('filterValues');
    }
  }
  return e;
}

/// The key of `attr.x` and `resource.x`, or null for a field with a name of
/// its own.
String? attributeKey(String field) {
  for (final prefix in const ['attr.', 'resource.']) {
    if (field.startsWith(prefix)) return field.substring(prefix.length);
  }
  return null;
}

/// A preview as a chart draws it: the series with incidents first.
class PreviewChartData {
  const PreviewChartData({
    required this.series,
    required this.bands,
    required this.hiddenSeries,
    required this.incidents,
  });

  final List<({String label, List<(int, double)> points})> series;

  /// When the rule would have been firing, in milliseconds.
  final List<(int, int)> bands;
  final int hiddenSeries;
  final int incidents;
}

PreviewChartData previewChart(AlertRulePreview p, {int maxSeries = 10}) {
  final sorted = [...p.series]
    ..sort((a, b) {
      final byIncidents = b.incidents.length - a.incidents.length;
      return byIncidents != 0 ? byIncidents : a.key.compareTo(b.key);
    });
  final shown = sorted.take(maxSeries).toList();
  final end = p.to.millisecondsSinceEpoch;
  return PreviewChartData(
    series: [
      for (final s in shown)
        (
          label: labelsText(s.labels),
          points: [
            for (final (t, v) in s.points)
              if (v != null) (t, v),
          ],
        ),
    ],
    bands: [
      for (final s in shown)
        for (final i in s.incidents)
          (
            i.openedAt.millisecondsSinceEpoch,
            i.resolvedAt?.millisecondsSinceEpoch ?? end,
          ),
    ],
    hiddenSeries: sorted.length - shown.length,
    incidents: p.series.fold(0, (n, s) => n + s.incidents.length),
  );
}

/// How a preview's numbers are written: `ms`, `bytes`, `bytesPerSec`,
/// `percent` or `number`. The unit "1" is a ratio, except for Apdex and for
/// how far a signal is from its baseline.
String previewUnit(String unit, String type, String metric) => switch (unit) {
  'ms' => 'ms',
  'By' => 'bytes',
  'By/s' => 'bytesPerSec',
  '1' =>
    type == 'anomaly' || (type == 'apm' && metric == 'apdex')
        ? 'number'
        : 'percent',
  _ => 'number',
};
