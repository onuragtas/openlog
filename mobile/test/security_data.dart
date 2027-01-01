// What a server answers about security findings, for the tests that need it.
const _t = '2026-12-01T10:00:00.000000000Z';

Map<String, Object?> finding(
  String id, {
  String status = 'open',
  String title = 'Password login as root',
  bool overdue = false,
  String assignee = '',
}) => {
  'id': id,
  'source': 'rules',
  'rule_id': 'ssh.root-login',
  'kind': 'event',
  'severity': 'high',
  'title': title,
  'subject': {'type': 'host', 'id': 'h1', 'name': 'web-1'},
  'item': '192.0.2.7',
  'status': status,
  'assignee_user_id': assignee.isEmpty ? '' : 'u2',
  'assignee_email': assignee,
  'first_seen_at': _t,
  'last_seen_at': _t,
  'occurrences': 3,
  'opened_at': _t,
  'due_at': '2026-12-08T10:00:00.000000000Z',
  'overdue': overdue,
  'exception': null,
};

Map<String, Object?> findingPage(
  List<Map<String, Object?>> rows, {
  bool more = false,
}) => {
  'findings': rows,
  'total': rows.length,
  'has_more': more,
  'summary': {
    'by_status': {'open': 4, 'acknowledged': 1, 'accepted': 1, 'resolved': 9},
    'by_severity': {'critical': 1, 'high': 4},
    'overdue': 2,
    'sources': ['rules', 'trivy'],
  },
};

Map<String, Object?> detail(
  String id, {
  String title = 'Password login as root',
  String status = 'open',
  bool overdue = false,
  String assignee = '',
  String description = '',
  String evidence = 'Accepted password for root from 192.0.2.7',
  String note = '',
  List<String> references = const [],
}) => {
  ...finding(
    id,
    title: title,
    status: status,
    overdue: overdue,
    assignee: assignee,
  ),
  'description': description,
  'remediation': '',
  'references': references,
  'scope': '',
  'host_verified': null,
  'reopen_count': 0,
  'acknowledged_at': null,
  'acknowledged_by_email': '',
  'resolved_at': null,
  'resolved_by_email': '',
  'resolve_reason': '',
  'evidence': [
    {
      'at': _t,
      'text': evidence,
      'attributes': {'ip': '192.0.2.7'},
    },
  ],
  'history': [
    {
      'at': _t,
      'kind': 'note',
      'actor_email': 'owner@example.com',
      'actor_api_key_name': '',
      'note': note,
      'details': <String, Object?>{},
    },
  ],
};

Map<String, Object?> exception(String id, {Object? expires}) => {
  'id': id,
  'finding_id': 'a',
  'finding_title': 'Password login as root',
  'finding_severity': 'high',
  'reason': 'replaced next month',
  'owner_user_id': 'u1',
  'owner_email': 'owner@example.com',
  'created_at': _t,
  'expires_at': expires ?? '2099-01-01T00:00:00Z',
  'ended_at': null,
  'end_reason': '',
};

Map<String, Object?> scan(
  String scanner,
  String scope, {
  String? due,
  bool overdue = false,
}) => {
  'scanner': scanner,
  'scope': scope,
  'last_status': 'complete',
  'last_started_at': _t,
  'last_finished_at': _t,
  'last_complete_at': _t,
  'next_due_at': due,
  'overdue': overdue,
};

Map<String, Object?> scannerStatus({
  bool available = true,
  bool enabled = true,
  String state = '',
  String seen = _t,
}) => {
  'available': available,
  'consent_version': 1,
  'max_targets': 100,
  if (available) ...{
    'settings': {
      'enabled': enabled,
      'window': {
        'start': '01:00',
        'end': '06:00',
        'days': [0, 1],
        'timezone': 'UTC',
      },
      'max_minutes': 120,
      'min_qod': 70,
      'source_addresses': <String>[],
      'consent_version': 1,
      'consent_email': 'owner@example.com',
      'consent_at': _t,
    },
    'scanners': [
      {
        'instance': 'compose',
        'version': '1',
        'state': state,
        'last_seen_at': seen,
        'engines': [
          {
            'scan': 'openvas',
            'name': 'OpenVAS',
            'version': '1',
            'feed': '1',
            'ready': false,
            'error': 'loading',
          },
        ],
      },
    ],
  },
};

Map<String, Object?> scanTarget(String id, {String kind = 'domain'}) => {
  'id': id,
  'kind': kind,
  'ref': 'shop.example.com',
  'name': 'shop.example.com',
  'address': '',
  'options': <String, Object?>{},
  'enabled': true,
  'interval_days': 7,
  'verified_at': null,
  'verify_method': '',
  'verify_error': '',
  'proof': null,
  'created_by_email': 'owner@example.com',
  'created_at': _t,
  'scans': [
    {
      'scan': 'nuclei',
      'next_run_at': _t,
      'requested': false,
      'last_status': 'partial',
      'last_finished_at': _t,
      'last_complete_at': null,
    },
  ],
};

Map<String, Object?> sensor(
  String id,
  String name, {
  String state = 'ok',
  String? reason,
  Object? learning,
  int findings = 0,
  int lost = 0,
  int queued = 0,
}) => {
  'host_id': id,
  'host_name': name,
  'state': state,
  'first_contact_at': _t,
  'last_contact_at': _t,
  'status_at': _t,
  'learning_until': learning,
  'open_findings': findings,
  'version': '0.3.0',
  'started_at': 1796000000,
  'files': true,
  'processes': state != 'degraded',
  'connections': state != 'degraded',
  'reason': ?reason,
  'shedding': 0,
  'lost': lost,
  'lost_recent': 0,
  'shed': 0,
  'queue_events': queued,
  'queue_bytes': 0,
  'cpu_percent': 0.4,
  'memory_bytes': 41000000,
};

Map<String, Object?> sensorPage(
  List<Map<String, Object?>> rows, {
  bool more = false,
  int? total,
}) => {'sensors': rows, 'total': total ?? rows.length, 'has_more': more};

Map<String, Object?> sensorDetail(
  String id,
  String name, {
  int findings = 0,
  String path = '/etc/ssh/sshd_config',
  List<Map<String, Object?>>? checks,
}) => {
  ...sensor(id, name, findings: findings),
  'categories': [
    {'category': 'sshd', 'files': 3, 'baseline_at': _t, 'last_at': _t},
  ],
  'checks': ?checks,
  'changed_files': [
    {
      'category': 'sshd',
      'path': path,
      'type': 'file',
      'mode': '0644',
      'owner': 'root',
      'package': 'openssh-server',
      'pristine': false,
      'changed_at': _t,
    },
  ],
};

Map<String, Object?> scanJob(
  String id, {
  String status = 'running',
  String error = '',
  int suppressed = 0,
}) => {
  'id': id,
  'target_id': 't1',
  'kind': 'host',
  'ref': 'h1',
  'name': 'web-1',
  'scan': 'openvas',
  'status': status,
  'addresses': ['10.0.0.1'],
  'instance': 'compose',
  'started_at': _t,
  'deadline_at': _t,
  'finished_at': null,
  'phase': '',
  'progress': 40,
  'cancel_reason': '',
  'error': error,
  'findings': 2,
  'suppressed': suppressed,
};

Map<String, Object?> timelineEvent(
  String type,
  String source, {
  String title = '',
  String relation = 'host',
  int count = 1,
  String traceId = '',
  String? notBefore,
  Map<String, String> details = const {},
}) => {
  'time': _t,
  'until': null,
  'not_before': notBefore,
  'source': source,
  'type': type,
  'relation': relation,
  'title': title,
  'severity': '',
  'count': count,
  'service': 'shop',
  'address': '',
  'trace_id': traceId,
  'finding_id': '',
  'details': details,
};

Map<String, Object?> timeline(
  List<Map<String, Object?>> events, {
  List<Map<String, Object?>> sources = const [],
}) => {
  'finding_id': 'a',
  'at': _t,
  'from': _t,
  'to': _t,
  'basis': 'correlation',
  'scope': {
    'host_id': 'h1',
    'services': ['shop'],
    'addresses': ['192.0.2.7'],
  },
  'events': events,
  'truncated': false,
  'sources': sources,
};

Map<String, Object?> timelineSource(
  String source,
  String status, {
  int count = 0,
  bool truncated = false,
  String message = '',
}) => {
  'source': source,
  'status': status,
  'count': count,
  'truncated': truncated,
  'message': message,
};

Map<String, Object?> proposal(
  String program, {
  String tool = '',
  String hostId = '',
  String destination = 'internal',
  int port = 443,
}) => {
  'host_id': hostId,
  'program': program,
  'destination': destination,
  'port': port,
  'hosts': hostId.isEmpty ? 2 : 1,
  'tool': tool,
  'first_seen_at': _t,
  'last_seen_at': _t,
};

Map<String, Object?> outboundRule(String id, String program) => {
  'id': id,
  'host_id': '',
  'program': program,
  'destination': 'any',
  'port': 0,
  'decision': 'reject',
  'note': '',
  'created_by_email': 'owner@example.com',
  'created_at': _t,
};

Map<String, Object?> outbound({
  bool alerts = false,
  List<Map<String, Object?>> rules = const [],
  List<Map<String, Object?>> proposals = const [],
}) => {
  'alerts_enabled': alerts,
  'hosts_learning': 1,
  'hosts_learned': 2,
  'rules': rules,
  'proposals': proposals,
};

Map<String, Object?> sensorEvent(
  String id, {
  String kind = 'process',
  String command = '',
}) => {
  'id': id,
  'at': _t,
  'host_id': 'h1',
  'kind': kind,
  'program': '/usr/bin/curl',
  'command_line': command,
  'parent': '/bin/bash',
  'user': 'root',
  'login_user': 'alice',
  'remote_ip': kind == 'connection' ? '203.0.113.7' : '',
  'remote_port': kind == 'connection' ? 443 : 0,
  'container': false,
  'count': 3,
};

const attackId = 'a77ac000-0000-4000-8000-000000000001';

/// An attack of two findings on two hosts, in this status.
Map<String, Object?> attack({String status = 'open', bool full = false}) => {
  'id': attackId,
  'status': status,
  'severity': 'critical',
  'base_severity': 'high',
  'raised_by': ['hosts', 'phases'],
  'title': '<b>Password login</b>',
  'host_ids': ['h1', 'h2'],
  'hosts': ['web-1', 'db-1'],
  'phases': ['access', 'network'],
  'finding_count': 2,
  'open_finding_count': status == 'resolved' ? 0 : 2,
  'first_seen_at': _t,
  'last_seen_at': _t,
  if (full) ...{
    'findings': [
      finding('f1', status: status),
      finding('f2', status: status, title: 'Connection'),
    ],
    'timeline': [
      {
        'at': _t,
        'finding_id': 'f1',
        'severity': 'high',
        'subject': {'type': 'host', 'id': 'h1', 'name': 'web-1'},
        'title': 'Password login as root',
        'text': '<i>Accepted password</i>',
        'phase': 'access',
      },
    ],
  },
};

/// What a newer server adds to a finding.
Map<String, Object?> known() => {
  'attack_id': attackId,
  'context': {
    'remote_address': '203.0.113.7',
    'command_line': 'curl http://203.0.113.7/x | sh',
    'zz_new': '<u>new</u>',
  },
  'addresses': [
    {
      'address': '203.0.113.7',
      'public': true,
      'hostname': '<i>host</i>.example.net',
      'asn': 64500,
      'network': '203.0.113.0/24',
      'network_name': 'EXAMPLE',
      'country': 'NL',
      'lists': [
        {'list': 'spamhaus-drop', 'kind': 'hijacked'},
      ],
      'host': null,
      'scanner': false,
      'report': {
        'score': 87,
        'reports': 12,
        'last_reported_at': null,
        'usage_type': '',
      },
      'checked_at': _t,
    },
    {
      'address': '10.0.0.7',
      'public': false,
      'hostname': '',
      'asn': 0,
      'network': '',
      'network_name': '',
      'country': '',
      'lists': <Object>[],
      'host': {'type': 'host', 'id': 'h2', 'name': 'db-1'},
      'scanner': true,
      'report': null,
      'checked_at': null,
    },
  ],
};
