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
