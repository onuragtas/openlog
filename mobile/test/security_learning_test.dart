// Rules that learn and what is expected: the rules with the same values as
// web/src/lib/security-learning.test.ts, and what each screen sends.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/security_learning.dart';
import 'package:openlog_mobile/src/security_sensor.dart';
import 'package:openlog_mobile/src/ui/host_security_screen.dart';
import 'package:openlog_mobile/src/ui/security_finding_screen.dart';

import 'security_data.dart';
import 'security_sensor_screen_test.dart'
    show openTab, sectionsAnswering, sessionOf, show, tap;

const _until = '2027-01-08T10:00:00.000000000Z';

Map<String, Object?> rule(
  String id,
  String title, {
  String kind = '',
  String severity = 'high',
  bool strict = false,
  bool reports = true,
  int learning = 1,
}) => {
  'rule_id': id,
  'title': title,
  'severity': severity,
  'days': 7,
  'expected_kind': kind,
  'strict': strict,
  'reports': reports,
  'hosts_learning': learning,
  'hosts_learned': 0,
  'next_until': learning > 0 ? _until : null,
  'last_until': learning > 0 ? _until : null,
};

Map<String, Object?> learningOf({
  bool done = false,
  bool strict = false,
  List<String> withoutLog = const ['worker-1'],
}) => {
  'rules': [
    rule(
      sshRule,
      'SSH login from a new source',
      kind: 'ssh_login',
      learning: done ? 0 : 1,
    ),
    rule(
      sudoRule,
      'Unexpected use of sudo',
      kind: 'sudo',
      severity: 'medium',
      strict: strict,
      learning: done ? 0 : 1,
    ),
    rule(outboundRuleId, 'Connection', reports: false, learning: 0),
  ],
  'hosts': [
    {
      'host_id': 'h1',
      'host_name': 'web-1',
      'rules': [
        {
          'rule_id': sshRule,
          'since': '2027-01-01T10:00:00Z',
          'until': _until,
          'learning': !done,
          'ended_early': done,
        },
      ],
    },
  ],
  'immediate': [
    {
      'rule_id': 'openlog.sudo-refused',
      'title': 'sudo was refused',
      'severity': 'high',
      'category': '',
    },
  ],
  'hosts_without_log': [
    for (final h in withoutLog)
      {'host_id': h, 'host_name': h, 'rules': <Object>[]},
  ],
};

Map<String, Object?> learnedEntry(String id, {String user = 'ada'}) => {
  'id': id,
  'rule_id': sshRule,
  'host_id': 'h1',
  'host_name': 'web-1',
  'value': '192.0.2.10',
  'user': user,
  'source': '192.0.2.10',
  'target_user': '',
  'program': '',
  'destination': '',
  'port': 0,
  'tool': '',
  'first_seen_at': '2027-01-01T10:00:00Z',
  'last_seen_at': '2027-01-02T10:00:00Z',
  'occurrences': 4,
  'reported': false,
  'expected': false,
};

Map<String, Object?> page(List<Object?> entries) => {
  'entries': entries,
  'total': entries.length,
  'has_more': false,
};

Object? bodyOf(http.Request r) => jsonDecode(r.body);

void main() {
  test('what a rule does now', () {
    LearningState of({
      bool strict = false,
      bool reports = true,
      int learning = 0,
      int learned = 0,
    }) => learningStateOf(
      strict: strict,
      reports: reports,
      hostsLearning: learning,
      hostsLearned: learned,
    );
    expect(of(), LearningState.waiting);
    expect(of(learned: 3), LearningState.learned);
    expect(of(learned: 3, learning: 1), LearningState.learning);
    expect(of(learning: 1, reports: false), LearningState.silent);
    expect(of(learning: 1, strict: true), LearningState.strict);
    expect(
      learningDone([
        DateTime.parse('2027-01-08T10:00:00Z'),
        null,
        DateTime.parse('2027-01-09T09:00:00.5Z'),
      ]),
      DateTime.parse('2027-01-09T09:00:00.5Z'),
    );
    expect(learningDone([]), isNull);
  });

  test('an entry is written down', () {
    expect(
      expectedText(kind: 'ssh_login', user: 'ada', network: '192.0.2.0/24'),
      'ada @ 192.0.2.0/24',
    );
    expect(
      expectedText(kind: 'ssh_login', network: '192.0.2.1'),
      '* @ 192.0.2.1',
    );
    expect(
      expectedText(
        kind: 'sudo',
        user: 'ci',
        targetUser: 'root',
        command: '/usr/bin/apt-get *',
      ),
      'ci → root: /usr/bin/apt-get *',
    );
    expect(expectedText(kind: 'sudo', user: 'ci'), 'ci → *: *');
    expect(widerNetwork('192.0.2.77'), '192.0.2.0/24');
    expect(widerNetwork('192.0.2.0/24'), isNull);
    expect(widerNetwork('2001:db8:1:2::/64'), isNull);
  });

  testWidgets('the findings say which rules are still silent', (tester) async {
    final (sections, _) = sectionsAnswering(
      (r) => r.url.path.endsWith('/learning')
          ? (200, learningOf())
          : (200, findingPage([])),
    );
    await openTab(tester, sections, 'findings');
    final notice = find.byKey(const Key('learning-notice'));
    expect(notice, findsOneWidget);
    expect(
      find.descendant(
        of: notice,
        matching: find.textContaining('2 rules are still learning'),
      ),
      findsOneWidget,
    );
    expect(find.textContaining('1 host with an agent'), findsOneWidget);
  });

  testWidgets('hosts without a log are not news every day', (tester) async {
    final (sections, _) = sectionsAnswering(
      (r) => r.url.path.endsWith('/learning')
          ? (200, learningOf(done: true))
          : (200, findingPage([finding('a')])),
    );
    await openTab(tester, sections, 'findings');
    expect(find.byKey(const Key('learning-notice')), findsNothing);
  });

  testWidgets('the learning is ended after a question', (tester) async {
    var done = false;
    final (sections, requests) = sectionsAnswering((r) {
      if (r.url.path.endsWith('/learning/end')) {
        done = true;
        return (204, null);
      }
      return r.url.path.endsWith('/learning')
          ? (200, learningOf(done: done))
          : (200, findingPage([]));
    });
    await openTab(tester, sections, 'learning');
    await tap(tester, 'learning-end-$sudoRule');
    expect(requests.where((r) => r.method == 'POST'), isEmpty);
    await tap(tester, 'security-confirm');
    final sent = requests.singleWhere((r) => r.method == 'POST');
    expect(bodyOf(sent), {'rule_id': sudoRule, 'host_id': ''});
    expect(find.byKey(const Key('learning-end-$sudoRule')), findsNothing);
  });

  testWidgets('strict mode keeps the severity until another is chosen', (
    tester,
  ) async {
    var strict = false;
    final (sections, requests) = sectionsAnswering((r) {
      if (r.method == 'PUT') {
        strict = true;
        return (204, null);
      }
      return r.url.path.endsWith('/learning')
          ? (200, learningOf(strict: strict))
          : (200, findingPage([]));
    });
    await openTab(tester, sections, 'learning');
    await tap(tester, 'learning-strict-$sudoRule');
    final sent = requests.singleWhere((r) => r.method == 'PUT');
    expect(sent.url.path, '/api/v1/security/rules/$sudoRule/mode');
    expect(bodyOf(sent), {'strict': true, 'severity': 'medium'});
    expect(
      find.byKey(const Key('learning-severity-$sudoRule')),
      findsOneWidget,
    );
  });

  testWidgets('a learned login is text, can be removed and made expected', (
    tester,
  ) async {
    final (sections, requests) = sectionsAnswering((r) {
      if (r.method == 'POST') {
        return r.url.path.endsWith('/remove')
            ? (200, {'removed': 1})
            : (201, {'entries': <Object>[], 'closed_findings': 0});
      }
      if (r.url.path.endsWith('/learned')) {
        return (
          200,
          page([learnedEntry('l1'), learnedEntry('l2', user: '<b>eve</b>')]),
        );
      }
      return r.url.path.endsWith('/learning')
          ? (200, learningOf())
          : (200, findingPage([]));
    });
    await openTab(tester, sections, 'learning');
    await tap(tester, 'learning-learned');
    expect(find.text('<b>eve</b> @ 192.0.2.10'), findsOneWidget);
    await tap(tester, 'learned-remove-l2');
    await tap(tester, 'security-confirm');
    expect(bodyOf(requests.firstWhere((r) => r.method == 'POST')), {
      'ids': ['l2'],
    });

    await tap(tester, 'learned-expect-l1');
    final save = find.byKey(const Key('expected-save'));
    expect(tester.widget<FilledButton>(save).onPressed, isNull);
    await tap(tester, 'expected-wider');
    await tester.enterText(find.byKey(const Key('expected-reason')), 'office');
    await tester.pumpAndSettle();
    await tap(tester, 'expected-save');
    expect(bodyOf(requests.lastWhere((r) => r.method == 'POST')), {
      'kind': 'ssh_login',
      'user': 'ada',
      'host_id': 'h1',
      'network': '192.0.2.0/24',
      'reason': 'office',
    });
    expect(save, findsNothing);
  });

  testWidgets('a finding is marked as expected and read again', (tester) async {
    var marked = false;
    final (sections, requests) = sectionsAnswering((r) {
      if (r.url.path.endsWith('/expected')) {
        marked = true;
        return (201, {'entries': <Object>[], 'closed_findings': 1});
      }
      if (r.url.path.endsWith('/learning')) return (200, learningOf());
      if (r.url.path.endsWith('/reviews')) {
        return (
          404,
          {
            'error': {'code': 'not_found', 'message': 'no such endpoint'},
          },
        );
      }
      return (
        200,
        {
          ...detail('f1', status: marked ? 'resolved' : 'open'),
          'expectable': {
            'kind': 'sudo',
            'host_id': 'h1',
            'host_name': 'web-1',
            'user': 'ci',
            'network': '',
            'target_user': 'root',
            'command': '/usr/bin/apt-get update',
          },
        },
      );
    });
    await show(
      tester,
      SecurityFindingScreen(
        session: sessionOf(Role.admin),
        sections: sections,
        id: 'f1',
      ),
    );
    await tap(tester, 'finding-expected');
    await tap(tester, 'expected-every-command');
    await tester.enterText(find.byKey(const Key('expected-reason')), 'nightly');
    await tester.pumpAndSettle();
    await tap(tester, 'expected-save');
    expect(bodyOf(requests.lastWhere((r) => r.method == 'POST')), {
      'kind': 'sudo',
      'user': 'ci',
      'host_id': 'h1',
      'target_user': 'root',
      'command': '',
      'reason': 'nightly',
      'finding_id': 'f1',
    });
    // It is closed now, so there is nothing left to mark.
    expect(find.byKey(const Key('finding-expected')), findsNothing);
  });

  testWidgets('a host says until when it learns', (tester) async {
    final (sections, requests) = sectionsAnswering((r) {
      if (r.method == 'POST') return (204, null);
      return r.url.path.endsWith('/learning')
          ? (200, learningOf(withoutLog: const []))
          : (
              404,
              {
                'error': {'code': 'not_found', 'message': 'not found'},
              },
            );
    });
    await show(
      tester,
      HostSecurityScreen(
        session: sessionOf(Role.admin),
        sections: sections,
        sensor: SecuritySensorController(sections.client, 'h1'),
        hostName: 'web-1',
      ),
    );
    expect(find.byKey(const Key('host-learning')), findsOneWidget);
    await tap(tester, 'host-learning-end');
    await tap(tester, 'security-confirm');
    expect(bodyOf(requests.singleWhere((r) => r.method == 'POST')), {
      'rule_id': '',
      'host_id': 'h1',
    });
  });
}
