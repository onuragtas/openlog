// The forms of the things that watch on their own: SLOs, job monitors,
// synthetic checks and cloud connections. What each one sends, and the checks
// of the web (web/src/lib/slo.ts, jobs.ts, synthetics.ts and cloud.ts), which
// mirror the ones of the server.
//
// A check answers the fields that are wrong, each with the word of its
// message.
import 'api/schema.g.dart';
import 'durations.dart';

int? _whole(String text) => int.tryParse(text.trim());

bool _within(String text, int min, int max) {
  final n = _whole(text);
  return n != null && n >= min && n <= max;
}

String? _nullIfEmpty(String text) => text.trim().isEmpty ? null : text.trim();

const sloWindows = [7, 28, 30];

class SloDraft {
  SloDraft([Slo? s])
    : name = s?.name ?? '',
      description = s?.description ?? '',
      service = s?.serviceName ?? '',
      namespace = s?.serviceNamespace ?? '',
      environment = s?.environment ?? '',
      sli = s?.sliType.wire ?? 'availability',
      latencyMs = s?.latencyThresholdMs == null
          ? '300'
          : numberText(s!.latencyThresholdMs),
      objective = s == null ? '99.9' : numberText(s.objective),
      windowDays = s?.windowDays ?? 28;

  String name;
  String description;
  String service;
  String namespace;
  String environment;
  String sli;
  String latencyMs;
  String objective;
  int windowDays;

  Map<String, String> errors() {
    final target = typedNumber(objective) ?? 0;
    return {
      if (name.trim().isEmpty) 'name': 'required',
      if (service.trim().isEmpty) 'service': 'required',
      if (target < 50 || target >= 100) 'objective': 'objective',
      if (sli == 'latency' && !_within(latencyMs, 1, 600000))
        'latency': 'latency',
    };
  }

  /// A `SloInput` of the contract.
  Map<String, Object?> toInput() => {
    'name': name.trim(),
    'description': description.trim(),
    'service_name': service.trim(),
    'service_namespace': _nullIfEmpty(namespace),
    'environment': _nullIfEmpty(environment),
    'sli_type': sli,
    if (sli == 'latency') 'latency_threshold_ms': _whole(latencyMs),
    'objective': wholeOr(typedNumber(objective) ?? 0),
    'window_days': windowDays,
  };
}

/// Common expressions, so that the field is not a blank line of syntax.
const cronExamples = [
  '@hourly', '@daily', '0 3 * * *', '*/15 * * * *', '0 0 * * 0', '0 0 1 * *', //
];

class JobDraft {
  JobDraft([JobMonitor? m])
    : name = m?.name ?? '',
      description = m?.description ?? '',
      kind = m?.kind ?? 'cron',
      cron = (m?.cron ?? '').isEmpty ? '0 3 * * *' : m!.cron,
      timeZone = m?.timeZone ?? 'UTC',
      interval = (m?.intervalSeconds ?? 0) == 0 ? 3600 : m!.intervalSeconds,
      grace = m?.graceSeconds ?? 300,
      tags = (m?.tags ?? const []).join(', '),
      enabled = m?.enabled ?? true;

  String name;
  String description;
  String kind;
  String cron;
  String timeZone;
  int interval;
  int grace;
  String tags;
  bool enabled;

  Map<String, String> errors() => {
    if (name.trim().isEmpty) 'name': 'required',
    if (kind == 'cron') ...{
      if (!cronValid(cron)) 'cron': 'cron',
      if (!zonePlausible(timeZone)) 'timeZone': 'timeZone',
    } else if (interval < 60 || interval > 7776000)
      'interval': 'interval',
    if (grace < 0 || grace > 86400) 'grace': 'grace',
  };

  /// A `JobMonitorInput` of the contract, with the fields of its kind only.
  Map<String, Object?> toInput() => {
    'name': name.trim(),
    'description': description.trim(),
    'kind': kind,
    'enabled': enabled,
    'grace_seconds': grace,
    'tags': commaList(tags),
    'cron': kind == 'cron' ? cron.trim() : '',
    'time_zone': kind == 'cron' ? timeZone.trim() : '',
    'interval_seconds': kind == 'cron' ? 0 : interval,
  };
}

/// Whether [zone] can be a name of the time zone database, which this app does
/// not have. The server looks it up.
bool zonePlausible(String zone) =>
    RegExp(r'^([A-Za-z_]+(/[A-Za-z0-9_+\-]+)*)?$').hasMatch(zone.trim());

const _cronMacros = {
  '@yearly', '@annually', '@monthly', '@weekly', '@daily', '@midnight', //
  '@hourly',
};
const _cronRanges = [(0, 59), (0, 23), (1, 31), (1, 12), (0, 7)];
const _months = [
  'jan', 'feb', 'mar', 'apr', 'may', 'jun', 'jul', 'aug', 'sep', 'oct', //
  'nov', 'dec',
];
const _weekdays = ['sun', 'mon', 'tue', 'wed', 'thu', 'fri', 'sat'];

/// The grammar of internal/jobs/cron.go: five fields or a macro.
bool cronValid(String text) {
  final value = text.trim().toLowerCase();
  if (value.startsWith('@')) return _cronMacros.contains(value);
  final fields = value.split(RegExp(r'\s+'));
  if (fields.length != 5) return false;
  for (final (i, field) in fields.indexed) {
    if (!_cronField(field, i)) return false;
  }
  return true;
}

bool _cronField(String field, int i) {
  if (field == '*' || field == '?') return true;
  final (min, max) = _cronRanges[i];
  int? number(String s) {
    final name = i == 3
        ? _months.indexOf(s) + 1
        : i == 4
        ? _weekdays.indexOf(s)
        : -1;
    return name >= (i == 3 ? 1 : 0) ? name : int.tryParse(s);
  }

  return field.split(',').every((part) {
    var body = part;
    final slash = body.indexOf('/');
    if (slash >= 0) {
      final step = int.tryParse(body.substring(slash + 1)) ?? 0;
      if (step < 1 || step > max - min + 1) return false;
      body = body.substring(0, slash);
      if (body.isEmpty || body == '*') return true;
    }
    final bounds = [for (final b in body.split('-')) number(b)];
    if (bounds.length > 2) return false;
    if (bounds.any((v) => v == null || v < min || v > max)) return false;
    return bounds.length == 1 || bounds.first! <= bounds.last!;
  });
}

/// The crontab line that reports a job: `$?` is the exit status of the command
/// before it, so one line says both that it ran and whether it worked.
String pingCommand(String url) =>
    'curl -fsS -m 10 --retry 3 "$url/\$?" >/dev/null';

/// For a job whose start matters too, so that an overrun can be seen.
String pingCommandWithStart(String url) =>
    'curl -fsS -m 10 "$url/start" >/dev/null\n'
    '/usr/local/bin/job.sh 2>&1 | tail -c 4000 | curl -fsS -m 10 --retry 3 '
    '--data-binary @- "$url/\$?" >/dev/null';

const syntheticKinds = ['http', 'tcp', 'dns', 'tls'];
const httpMethods = [
  'GET', 'HEAD', 'POST', 'PUT', 'PATCH', 'DELETE', 'OPTIONS', //
];
const dnsRecordTypes = ['A', 'AAAA', 'CNAME', 'MX', 'NS', 'TXT'];
const syntheticAssertions = ['none', 'contains', 'not_contains', 'json_path'];

class SyntheticDraft {
  SyntheticDraft([SyntheticCheck? c])
    : name = c?.name ?? '',
      kind = c?.type ?? 'http',
      url = c?.url ?? '',
      method = c?.method ?? 'GET',
      target = c?.target ?? '',
      dnsRecord = (c?.dnsRecordType ?? '').isEmpty ? 'A' : c!.dnsRecordType,
      dnsExpected = (c?.dnsExpected ?? const []).join(', '),
      tlsDays = '${c == null || c.type != 'tls' ? 14 : c.tlsWarningDays}',
      headers = [
        for (final e in (c?.headers ?? const {}).entries)
          '${e.key}: ${e.value}',
      ].join('\n'),
      secretHeaders = [...?c?.secretHeaders],
      body = c?.body ?? '',
      expectedStatus = (c?.expectedStatus ?? const []).isEmpty
          ? '200'
          : c!.expectedStatus.join(', '),
      assertion = c?.assertionType.wire ?? 'none',
      assertionPath = c?.assertionPath ?? '',
      assertionValue = c?.assertionValue ?? '',
      timeoutMs = '${c?.timeoutMs ?? 10000}',
      interval = c?.intervalSeconds ?? 300,
      locations = c?.locations ?? const [],
      enabled = c?.enabled ?? true;

  String name;
  String kind;
  String url;
  String method;

  /// The host and port of a `tcp` or `tls` check, the name of a `dns` one.
  String target;
  String dnsRecord;
  String dnsExpected;
  String tlsDays;

  /// One per line, as `Name: value`.
  String headers;

  /// Stored headers whose value the server does not show, kept as they are.
  List<String> secretHeaders;
  String body;
  String expectedStatus;
  String assertion;
  String assertionPath;
  String assertionValue;
  String timeoutMs;
  int interval;
  final List<String> locations;
  bool enabled;

  bool get sendsBody => method != 'GET' && method != 'HEAD';

  Map<String, String> errors() => {
    if (name.trim().isEmpty) 'name': 'required',
    if (!_within(timeoutMs, 500, 60000) || _whole(timeoutMs)! > interval * 1000)
      'timeout': 'timeout',
    if (interval < 5 || interval > 86400) 'interval': 'interval',
    ...switch (kind) {
      'http' => _httpErrors(),
      'dns' => {
        if (target.trim().isEmpty)
          'target': 'required'
        else if (!_hostValid(target.trim().replaceFirst(RegExp(r'\.$'), '')))
          'target': 'hostname',
      },
      _ => {
        if (target.trim().isEmpty)
          'target': 'required'
        else if (!hostPortValid(target))
          'target': 'hostPort',
        if (kind == 'tls' && !_within(tlsDays, 0, 365))
          'tlsDays': 'warningDays',
      },
    },
  };

  Map<String, String> _httpErrors() {
    final uri = Uri.tryParse(url.trim());
    final valid =
        uri != null &&
        (uri.scheme == 'http' || uri.scheme == 'https') &&
        uri.host.isNotEmpty &&
        uri.userInfo.isEmpty &&
        uri.fragment.isEmpty;
    final path = assertionPath.trim();
    return {
      if (url.trim().isEmpty) 'url': 'required' else if (!valid) 'url': 'url',
      if (parseExpectedStatus(expectedStatus) == null)
        'expectedStatus': 'expectedStatus',
      if (parseHeaders(headers) == null) 'headers': 'headers',
      if ((assertion == 'contains' || assertion == 'not_contains') &&
          assertionValue.isEmpty)
        'assertionValue': 'assertionValue',
      if (assertion == 'json_path' &&
          (path.isEmpty ||
              path.startsWith('.') ||
              path.endsWith('.') ||
              path.contains('..')))
        'assertionPath': 'assertionPath',
    };
  }

  /// A `SyntheticCheckInput` of the contract, with the fields of its kind only.
  Map<String, Object?> toInput() => {
    'name': name.trim(),
    'type': kind,
    'enabled': enabled,
    'timeout_ms': _whole(timeoutMs),
    'interval_seconds': interval,
    if (locations.isNotEmpty) 'locations': locations,
    'url': kind == 'http' ? url.trim() : '',
    'method': kind == 'http' ? method : 'GET',
    'target': kind == 'http' ? '' : target.trim(),
    'tls_warning_days': kind == 'tls' ? _whole(tlsDays) : 0,
    if (kind == 'dns') ...{
      'dns_record_type': dnsRecord,
      'dns_expected': commaList(dnsExpected.replaceAll('\n', ',')),
    },
    if (kind == 'http') ...{
      'headers': parseHeaders(headers) ?? const {},
      'secret_headers': secretHeaders,
      'body': sendsBody ? body : '',
      'expected_status': parseExpectedStatus(expectedStatus) ?? const [],
      'assertion_type': assertion,
      'assertion_path': assertion == 'json_path' ? assertionPath.trim() : '',
      'assertion_value': assertion == 'none' ? '' : assertionValue,
    },
  };
}

/// "Name: value" per line; null when a line is not that.
Map<String, String>? parseHeaders(String text) {
  final out = <String, String>{};
  for (final line in text.split('\n')) {
    if (line.trim().isEmpty) continue;
    final at = line.indexOf(':');
    final name = at < 0 ? '' : line.substring(0, at).trim();
    if (!RegExp(r'^[A-Za-z0-9_-]+$').hasMatch(name)) return null;
    out[name] = line.substring(at + 1).trim();
  }
  return out;
}

/// "200, 204"; null when something in it is no status code.
List<int>? parseExpectedStatus(String text) {
  final codes = <int>{};
  for (final part in commaList(text)) {
    if (!_within(part, 100, 599)) return null;
    codes.add(_whole(part)!);
  }
  return codes.isEmpty || codes.length > 10 ? null : (codes.toList()..sort());
}

bool _hostValid(String host) {
  if (host.isEmpty || host.length > 253) return false;
  if (host.contains(':')) return RegExp(r'^[0-9a-fA-F:.]+$').hasMatch(host);
  return host
      .split('.')
      .every((l) => RegExp(r'^[A-Za-z0-9_*-]{1,63}$').hasMatch(l));
}

/// host:port with the port written out: guessing 443 would make the check mean
/// something nobody wrote.
bool hostPortValid(String target) {
  final v = target.trim();
  final at = v.lastIndexOf(':');
  return at > 0 &&
      _within(v.substring(at + 1), 1, 65535) &&
      _hostValid(v.substring(0, at).replaceAll(RegExp(r'^\[|\]$'), ''));
}

class CloudDraft {
  CloudDraft([CloudConnection? c])
    : name = c?.name ?? '',
      provider = c?.provider.wire ?? 'aws',
      scopes = (c?.scopes ?? const []).join('\n'),
      services = [...?c?.services],
      interval = c?.pollIntervalSeconds ?? 300,
      maxMetrics = '${c?.maxMetricsPerPoll ?? 5000}',
      maxCalls = '${c?.maxApiCallsPerPoll ?? 200}',
      enabled = c?.enabled ?? true;

  String name;
  String provider;

  /// One per line.
  String scopes;
  List<String> services;
  int interval;
  String maxMetrics;
  String maxCalls;
  bool enabled;

  /// The scopes, or null when a line cannot be one: it becomes part of an
  /// address at the provider.
  List<String>? get scopeList {
    final out = <String>{};
    for (final line in scopes.split('\n')) {
      final s = line.trim();
      if (s.isEmpty) continue;
      if (!RegExp(r'^[A-Za-z0-9._-]{1,200}$').hasMatch(s)) return null;
      out.add(s);
    }
    return out.toList();
  }

  Map<String, String> errors() => {
    if (name.trim().isEmpty) 'name': 'required',
    if (scopeList?.isEmpty ?? true) 'scopes': 'scopes',
    if (services.isEmpty) 'services': 'services',
    if (interval < 60 || interval > 86400) 'interval': 'interval',
    if (!_within(maxMetrics, 100, 200000)) 'maxMetrics': 'maxMetrics',
    if (!_within(maxCalls, 1, 5000)) 'maxCalls': 'maxCalls',
  };

  /// A `CloudConnectionInput` of the contract. Null [credentials] keep what is
  /// stored.
  Map<String, Object?> toInput(Map<String, String>? credentials) => {
    'name': name.trim(),
    'provider': provider,
    'ingest_mode': 'poll',
    'enabled': enabled,
    'scopes': scopeList ?? const <String>[],
    'services': services,
    'poll_interval_seconds': interval,
    'max_metrics_per_poll': _whole(maxMetrics),
    'max_api_calls_per_poll': _whole(maxCalls),
    'credentials': credentials,
  };
}
