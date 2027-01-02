// The charts of the explorers as OQL, for "Add to dashboard": a port of
// web/src/lib/explorer-oql.ts and of metricOql in lib/metrics-explorer.ts.
//
// The same conditions have to become the same query in both consoles. What OQL
// cannot say has no query at all rather than a wider one.
import 'api/schema.g.dart';
import 'fields.dart';

/// Why a chart cannot be written as a query.
enum OqlUnsupported { regex, key, aggregation }

typedef ExplorerOql = ({String query, OqlUnsupported? problem});

ExplorerOql _no(OqlUnsupported problem) => (query: '', problem: problem);
ExplorerOql _yes(String query) => (query: query, problem: null);

String _text(String s) =>
    "'${s.replaceAll(r'\', r'\\').replaceAll("'", "''")}'";
String _literal(Object? v) => switch (v) {
  String() => _text(v),
  // 250 and not 250.0, as the web writes it.
  final double d when d == d.roundToDouble() && d.abs() < 1e15 =>
    '${d.round()}',
  _ => '$v',
};

/// An attribute, where its value is when it is not there, and how a value is
/// written for it (null when it cannot be).
typedef _Key = ({
  String attr,
  String? fallback,
  Object? Function(Object? v)? value,
});

Object? _lower(Object? v) => v is String ? v.toLowerCase() : v;
Object? _bool(Object? v) => switch (v) {
  bool() => v,
  'true' => true,
  'false' => false,
  _ => null,
};
Object? _nanos(Object? v) {
  final n = v is num ? v : num.tryParse('$v');
  return n == null ? null : n / 1e6;
}

const _logFields = {
  'severity_text': 'severity',
  'severity': 'severity',
  'severity_number': 'severity.number',
  'body': 'message',
  'service.name': 'service.name',
  'host.id': 'host.id',
  'host.name': 'host.name',
  'trace_id': 'trace.id',
  'span_id': 'span.id',
  'event.name': 'event.name',
  'scope.name': 'scope.name',
};
const _logUnsupported = {'timestamp', 'observed_timestamp', 'trace_flags'};

const _spanFields = {
  'name': 'name',
  'kind': 'kind',
  'status_code': 'status.code',
  'status_message': 'status.message',
  'service.name': 'service.name',
  'service.namespace': 'service.namespace',
  'deployment.environment': 'deployment.environment',
  'host.id': 'host.id',
  'trace_id': 'trace.id',
  'span_id': 'span.id',
  'parent_span_id': 'parent.id',
  'duration_ms': 'duration.ms',
  'duration_ns': 'duration.ms',
  'http.status_code': 'http.status_code',
  'is_entry': 'entry',
  'error': 'error',
  'transaction.name': 'transaction.name',
  'transaction.type': 'transaction.type',
  'db.system': 'db.system',
  'peer.name': 'peer.name',
  'scope.name': 'scope.name',
};

const _metricFields = {
  'metric.name': 'metricName',
  'service.name': 'service.name',
  'host.id': 'host.id',
  'host.name': 'host.name',
  'metric.type': 'metric.type',
  'unit': 'unit',
  'scope.name': 'scope.name',
  'value': 'value',
};

_Key _field(String key, String attr) => (
  attr: attr,
  fallback: null,
  value: switch (key) {
    'trace_id' || 'span_id' => _lower,
    'is_entry' || 'error' => _bool,
    'duration_ns' => _nanos,
    _ => null,
  },
);

/// `attributes.k` and `resource.k`. A key without either is read from the
/// attributes, and from the resource where they do not have it.
_Key? _mapKey(String key) {
  for (final (prefix, map) in const [
    ('attributes.', 'attributes'),
    ('attr.', 'attributes'),
    ('resource.', 'resource'),
  ]) {
    if (!key.startsWith(prefix)) continue;
    final name = key.substring(prefix.length);
    return name.isEmpty
        ? null
        : (attr: '$map[${_text(name)}]', fallback: null, value: null);
  }
  return (
    attr: 'attributes[${_text(key)}]',
    fallback: 'resource[${_text(key)}]',
    value: null,
  );
}

_Key? _logKey(String key) => switch (_logFields[key]) {
  final attr? => _field(key, attr),
  null when _logUnsupported.contains(key) || key.startsWith('body.') => null,
  null => _mapKey(key),
};

_Key? _spanKey(String key) => switch (_spanFields[key]) {
  final attr? => _field(key, attr),
  null => key == 'timestamp' ? null : _mapKey(key),
};

_Key? _metricKey(String key) => switch (_metricFields[key]) {
  final attr? => (attr: attr, fallback: null, value: null),
  null => _mapKey(key),
};

String? _predicate(String attr, String op, List<Object?> values) {
  final v = values.firstOrNull ?? '';
  return switch (op) {
    '=' || '!=' || '>' || '>=' || '<' || '<=' => '$attr $op ${_literal(v)}',
    'in' => '$attr IN (${values.map(_literal).join(', ')})',
    'not_in' => '$attr NOT IN (${values.map(_literal).join(', ')})',
    'like' => '$attr LIKE ${_text('$v')}',
    'not_like' => '$attr NOT LIKE ${_text('$v')}',
    'contains' => '$attr CONTAINS ${_text('$v')}',
    'not_contains' => '$attr NOT CONTAINS ${_text('$v')}',
    'exists' => '$attr IS NOT NULL',
    'not_exists' => '$attr IS NULL',
    _ => null,
  };
}

(List<String>, OqlUnsupported?) _conditions(
  List<Filter> filters,
  _Key? Function(String) resolve,
) {
  final out = <String>[];
  for (final f in filters) {
    if (f.op == 'regex' || f.op == 'not_regex') {
      return (const [], OqlUnsupported.regex);
    }
    final key = resolve(f.key);
    if (key == null) return (const [], OqlUnsupported.key);
    final sent = f.toJson();
    final raw = switch (sent['values']) {
      final List<Object?> list => list,
      _ => [if (sent.containsKey('value')) sent['value']],
    };
    final write = key.value;
    final values = write == null ? raw : raw.map(write).toList();
    if (values.contains(null)) return (const [], OqlUnsupported.key);
    final here = _predicate(key.attr, f.op, values);
    if (here == null) return (const [], OqlUnsupported.key);
    final elsewhere = key.fallback;
    if (elsewhere == null) {
      out.add(here);
      continue;
    }
    final a = key.attr;
    out.add(switch (f.op) {
      'exists' => '($a IS NOT NULL OR $elsewhere IS NOT NULL)',
      'not_exists' => '($a IS NULL AND $elsewhere IS NULL)',
      _ =>
        '(($a IS NOT NULL AND $here) OR '
            '($a IS NULL AND ${_predicate(elsewhere, f.op, values)}))',
    });
  }
  return (out, null);
}

String _where(List<String> conditions) =>
    conditions.isEmpty ? '' : ' WHERE ${conditions.join(' AND ')}';

/// The chart above the logs.
ExplorerOql logVolumeOql({String q = '', List<Filter> filters = const []}) {
  final (conditions, problem) = _conditions(filters, _logKey);
  if (problem != null) return _no(problem);
  final all = [
    // The records of the inventory are not in the explorer either.
    "event.name NOT LIKE 'openlog.inventory.%'",
    if (q.trim().isNotEmpty) 'message CONTAINS ${_text(q.trim())}',
    ...conditions,
  ];
  return _yes('SELECT count(*) FROM Log${_where(all)} TIMESERIES AUTO');
}

/// The two charts above the traces: how many, and with [latency] how long.
/// They are of root spans, and the search box is a part of the service name.
ExplorerOql spanVolumeOql({
  String q = '',
  List<Filter> filters = const [],
  bool latency = false,
}) {
  final (conditions, problem) = _conditions(filters, _spanKey);
  if (problem != null) return _no(problem);
  final all = [
    'parent.id IS NULL',
    if (q.trim().isNotEmpty) 'service.name CONTAINS ${_text(q.trim())}',
    ...conditions,
  ];
  final what = latency ? 'percentile(duration.ms, 50, 95, 99)' : 'count(*)';
  return _yes('SELECT $what FROM Span${_where(all)} TIMESERIES AUTO');
}

/// A metric the way its page draws it.
ExplorerOql metricOql(MetricDetail m, {List<Filter> filters = const []}) {
  final spread = const {
    MetricType.histogram,
    MetricType.exponentialHistogram,
    MetricType.summary,
  }.contains(m.type);
  // The increments of a delta sum add up to its rate. A counter that only
  // grows would need differences within each series, which OQL cannot say.
  final delta = m.monotonic && m.temporality == MetricTemporality.delta;
  final what = switch (m.defaultAggregation) {
    MetricAggregation.count => spread ? 'sum(count)' : 'count(*)',
    MetricAggregation.sum => spread ? 'sum(sum)' : 'sum(value)',
    _ when spread => null,
    MetricAggregation.avg => 'average(value)',
    MetricAggregation.min => 'min(value)',
    MetricAggregation.max => 'max(value)',
    MetricAggregation.last => 'latest(value)',
    MetricAggregation.rate when delta => 'rate(sum(value), 1 second)',
    MetricAggregation.increase when delta => 'sum(value)',
    _ => null,
  };
  if (what == null) return _no(OqlUnsupported.aggregation);
  final (conditions, problem) = _conditions(filters, _metricKey);
  if (problem != null) return _no(problem);
  final all = ['metricName = ${_text(m.name)}', ...conditions];
  return _yes('SELECT $what FROM Metric${_where(all)} TIMESERIES AUTO');
}

/// The chart of one metric of a host.
String hostMetricOql(String metric, String hostId, {String groupBy = ''}) =>
    'SELECT average(value) FROM Metric '
    'WHERE metricName = ${_text(metric)} AND host.id = ${_text(hostId)}'
    '${groupBy.isEmpty ? '' : ' FACET attributes[${_text(groupBy)}]'}'
    ' TIMESERIES AUTO';
