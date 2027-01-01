// The Sensors and Outbound tabs and the Security page of a host: what a role
// may do, that a change is explained before it is made, and that what a host
// sent is drawn as text.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/security_sensor.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';
import 'package:openlog_mobile/src/ui/host_screen.dart';
import 'package:openlog_mobile/src/ui/security_evidence_section.dart';
import 'package:openlog_mobile/src/ui/security_inbound_section.dart';
import 'package:openlog_mobile/src/ui/security_section.dart';
import 'package:openlog_mobile/src/ui/security_sensors_body.dart';

import 'security_data.dart';

typedef Answer = (int, Object?) Function(http.Request request);

const _missing = (
  404,
  {
    'error': {'code': 'not_found', 'message': 'no such endpoint'},
  },
);

(Sections, List<http.Request>) sectionsAnswering(Answer answer) {
  final requests = <http.Request>[];
  final sections = Sections(
    client: OpenlogClient(
      baseUrl: 'http://openlog.test',
      httpClient: MockClient((r) async {
        requests.add(r);
        final (status, body) = answer(r);
        return status == 204
            ? http.Response('', 204)
            : http.Response.bytes(utf8.encode(jsonEncode(body)), status);
      }),
    ),
  );
  addTearDown(sections.dispose);
  return (sections, requests);
}

SessionController sessionOf(Role role) =>
    SessionController(store: MemoryTokenStore())
      ..me = Me(
        auth: MeAuth.device,
        user: const User(
          id: 'u1',
          email: 'ada@example.com',
          name: 'Ada',
          emailVerified: true,
          language: UserLanguage.en,
        ),
        role: role,
        organizations: const [],
      );

Future<void> show(
  WidgetTester tester,
  Widget home, {
  String locale = 'en',
}) async {
  await tester.binding.setSurfaceSize(const Size(420, 2600));
  addTearDown(() => tester.binding.setSurfaceSize(null));
  await tester.pumpWidget(
    MaterialApp(
      localizationsDelegates: L.localizationsDelegates,
      supportedLocales: L.supportedLocales,
      locale: Locale(locale),
      home: home,
    ),
  );
  await tester.pumpAndSettle();
}

Future<void> openTab(
  WidgetTester tester,
  Sections sections,
  String tab, {
  Role role = Role.admin,
}) async {
  await show(
    tester,
    Scaffold(
      body: SecuritySection(
        session: sessionOf(role),
        sections: sections,
        active: true,
        onTab: (_) {},
      ),
    ),
  );
  await tester.ensureVisible(find.byKey(Key('security-tab-$tab')));
  await tester.tap(find.byKey(Key('security-tab-$tab')));
  await tester.pumpAndSettle();
}

Future<void> tap(WidgetTester tester, String key) async {
  await tester.ensureVisible(find.byKey(Key(key)));
  await tester.tap(find.byKey(Key(key)));
  await tester.pumpAndSettle();
}

void main() {
  group('sensors', () {
    testWidgets('say how they are, and only what is worth knowing', (
      tester,
    ) async {
      const reason = 'the kernel has no BTF <b>6.1</b>';
      final (sections, _) = sectionsAnswering(
        (r) => r.url.path.endsWith('/sensors')
            ? (
                200,
                sensorPage([
                  sensor(
                    'h2',
                    'db-1',
                    state: 'degraded',
                    reason: reason,
                    lost: 12,
                    queued: 340,
                  ),
                  sensor('h1', 'web-1', findings: 2),
                  sensor(
                    'h3',
                    'worker-1',
                    state: 'silent',
                    learning: '2099-01-01T00:00:00Z',
                  ),
                ]),
              )
            : (200, findingPage([])),
      );
      await openTab(tester, sections, 'sensors');
      expect(find.text('3 hosts'), findsOneWidget);
      expect(find.text('Degraded'), findsOneWidget);
      expect(find.text(reason), findsOneWidget);
      expect(find.text('12 events lost'), findsOneWidget);
      expect(find.text('340 events waiting on the host'), findsOneWidget);
      expect(find.text('Working'), findsOneWidget);
      expect(find.text('Silent'), findsOneWidget);
      expect(
        find.textContaining('Learning outgoing connections until'),
        findsOneWidget,
      );
      expect(find.text('2 open findings'), findsOneWidget);
    });

    testWidgets('a change is explained, then sent', (tester) async {
      final (sections, requests) = sectionsAnswering(
        (r) => r.method != 'GET'
            ? (204, null)
            : r.url.path.endsWith('/sensors')
            ? (200, sensorPage([sensor('h1', 'web-1')]))
            : (200, findingPage([])),
      );
      List<String> sent() => [
        for (final r in requests)
          if (r.method != 'GET') '${r.method} ${r.url.path}',
      ];
      await openTab(tester, sections, 'sensors');
      await tap(tester, 'sensor-baseline-h1');
      expect(find.textContaining('It comes within 6 hours'), findsOneWidget);
      expect(sent(), isEmpty);
      await tap(tester, 'security-confirm');
      expect(sent(), ['POST /api/v1/security/sensors/h1/baseline']);
      expect(
        find.text('The next complete report becomes the baseline.'),
        findsOneWidget,
      );

      await tap(tester, 'sensor-remove-h1');
      expect(find.textContaining('its findings stay'), findsOneWidget);
      await tap(tester, 'security-confirm');
      expect(sent().last, 'DELETE /api/v1/security/sensors/h1');
    });

    testWidgets('somebody without one is told what it is', (tester) async {
      final opened = <Uri>[];
      final (sections, _) = sectionsAnswering((_) => (200, sensorPage([])));
      await show(
        tester,
        Scaffold(
          body: SecuritySensorsBody(
            session: sessionOf(Role.admin),
            sections: sections,
            active: true,
            openLink: (uri) async {
              opened.add(uri);
              return true;
            },
          ),
        ),
        locale: 'tr',
      );
      expect(
        find.text("Henüz hiçbir sunucuda güvenlik sensörü çalışmıyor."),
        findsOneWidget,
      );
      await tap(tester, 'sensor-docs');
      expect(opened.single.path, endsWith('/docs/tr/guide/security-sensor.md'));
    });

    testWidgets('an older server has neither tab', (tester) async {
      final (sections, _) = sectionsAnswering(
        (r) => r.url.path.endsWith('/findings')
            ? (200, findingPage([]))
            : _missing,
      );
      await openTab(tester, sections, 'sensors');
      expect(find.textContaining('does not offer this yet'), findsOneWidget);
      await tap(tester, 'security-tab-outbound');
      expect(find.byKey(const Key('not-offered')), findsOneWidget);
    });
  });

  group('outbound', () {
    (Sections, List<http.Request>) allowlist() => sectionsAnswering(
      (r) => switch ((r.method, r.url.path.split('/').last)) {
        ('GET', 'sensors') => (200, sensorPage([sensor('h1', 'web-1')])),
        ('GET', 'outbound') => (
          200,
          outbound(
            rules: [outboundRule('r1', '/opt/old/agent')],
            proposals: [
              proposal('/usr/bin/app'),
              proposal('/usr/sbin/rsyslogd', hostId: 'h1', port: 0),
              proposal('/usr/bin/curl', tool: 'download', destination: 'any'),
            ],
          ),
        ),
        ('POST', _) =>
          (jsonDecode(r.body) as Map)['rules'][0]['destination'] == 'bad'
              ? (
                  400,
                  {
                    'error': {
                      'code': 'invalid_argument',
                      'message': 'destination: must be an address',
                    },
                  },
                )
              : (200, outbound()),
        ('GET', _) => (200, findingPage([])),
        _ => (204, null),
      },
    );

    List<Object?> decided(List<http.Request> requests) =>
        (jsonDecode(requests.lastWhere((r) => r.method == 'POST').body)
                as Map<String, Object?>)['rules']!
            as List<Object?>;

    testWidgets('"select all" leaves out what is decided one by one', (
      tester,
    ) async {
      final (sections, requests) = allowlist();
      await openTab(tester, sections, 'outbound');
      expect(
        find.textContaining('Own network · Port: 443\nAll hosts · seen on 2'),
        findsOneWidget,
      );
      expect(
        find.textContaining('Own network · Port: Any port\nweb-1'),
        findsOneWidget,
      );
      expect(
        find.text('Download tool: connects to whatever it is told to'),
        findsOneWidget,
      );
      expect(find.text('Select all (2)'), findsOneWidget);
      await tap(tester, 'outbound-select-all');
      expect(find.text('2 selected'), findsOneWidget);
      await tap(tester, 'outbound-allow-selected');
      expect(
        [for (final r in decided(requests)) (r! as Map)['program']],
        ['/usr/bin/app', '/usr/sbin/rsyslogd'],
      );
      expect(find.text('Nothing is waiting for a decision.'), findsOneWidget);
    });

    testWidgets('a program to decide on its own is sent alone', (tester) async {
      final (sections, requests) = allowlist();
      await openTab(tester, sections, 'outbound');
      await tap(tester, 'outbound-reject-/usr/bin/curl-443');
      expect(decided(requests), [
        {
          'host_id': '',
          'program': '/usr/bin/curl',
          'destination': 'any',
          'port': 443,
          'decision': 'reject',
        },
      ]);
    });

    testWidgets('the alerts are switched and a rule goes after a question', (
      tester,
    ) async {
      final (sections, requests) = allowlist();
      await openTab(tester, sections, 'outbound');
      await tap(tester, 'outbound-alerts');
      expect(requests.last.url.path, '/api/v1/security/outbound/alerts');
      expect(jsonDecode(requests.last.body), {'enabled': true});
      expect(
        tester
            .widget<SwitchListTile>(find.byKey(const Key('outbound-alerts')))
            .value,
        isTrue,
      );
      await tap(tester, 'outbound-delete-r1');
      expect(requests.where((r) => r.method == 'DELETE'), isEmpty);
      await tap(tester, 'security-confirm');
      expect(
        requests.singleWhere((r) => r.method == 'DELETE').url.path,
        '/api/v1/security/outbound/rules/r1',
      );
    });

    testWidgets('a rule by hand says why the server refuses it', (
      tester,
    ) async {
      final (sections, requests) = allowlist();
      await openTab(tester, sections, 'outbound');
      await tap(tester, 'outbound-add');
      Future<void> fill(String field, String text) =>
          tester.enterText(find.byKey(Key('outbound-form-$field')), text);
      await fill('program', '/opt/new/app');
      await fill('destination', 'bad');
      await tester.pump();
      FilledButton save() => tester.widget<FilledButton>(
        find.byKey(const Key('outbound-form-save')),
      );
      expect(save().onPressed, isNull, reason: 'there is no port yet');
      await fill('port', '0');
      await tester.pump();
      await tap(tester, 'outbound-form-save');
      expect(
        find.textContaining('destination: must be an address'),
        findsOneWidget,
      );

      await fill('destination', '203.0.113.0/24');
      await fill('host', 'web-1');
      await tester.pump();
      await tap(tester, 'outbound-form-save');
      expect(decided(requests).single, {
        'host_id': 'h1',
        'program': '/opt/new/app',
        'destination': '203.0.113.0/24',
        'port': 0,
        'decision': 'allow',
        'note': '',
      });
      expect(find.byKey(const Key('outbound-form-save')), findsNothing);
    });
  });

  group('the page of a host', () {
    const path = '/home/<i>bob</i>/.ssh/authorized_keys';
    const command = 'curl https://example.com/<script>alert(1)</script>';
    Answer answering({
      bool sensor = true,
      List<Map<String, Object?>>? checks,
    }) =>
        (r) => switch (r.url.path) {
          '/api/v1/hosts/h1' => (
            200,
            {
              'host_id': 'h1',
              'host_name': 'web-1',
              'os_type': 'linux',
              'os_description': 'Ubuntu 24.04',
              'arch': 'amd64',
              'agent_version': '0.3.0',
              'first_seen': '2026-12-01T10:00:00Z',
              'last_seen': '2026-12-01T10:00:00Z',
              'resource_attributes': <String, String>{},
            },
          ),
          '/api/v1/security/sensors/h1' when sensor => (
            200,
            sensorDetail(
              'h1',
              'web-1',
              findings: 2,
              path: path,
              checks: checks,
            ),
          ),
          '/api/v1/security/events' => (
            200,
            {
              'events': [
                sensorEvent('e1', command: command),
                sensorEvent('e2', kind: 'connection'),
              ],
              'has_more': true,
            },
          ),
          '/api/v1/security/findings' => (200, findingPage([finding('a')])),
          _ => (
            404,
            {
              'error': {'code': 'not_found', 'message': 'not found'},
            },
          ),
        };

    Future<void> openHost(WidgetTester tester, Sections s, Role role) => show(
      tester,
      HostScreen(
        session: sessionOf(role),
        sections: s,
        hostId: 'h1',
        hostName: 'web-1',
      ),
    );

    testWidgets('shows files and events as text', (tester) async {
      final (sections, requests) = sectionsAnswering(answering());
      await openHost(tester, sections, Role.admin);
      await tap(tester, 'host-open-security');
      expect(find.text('Working'), findsOneWidget);
      expect(find.text('SSH server'), findsOneWidget);
      expect(find.text(path), findsOneWidget);
      expect(
        find.textContaining('openssh-server · differs from the package'),
        findsOneWidget,
      );
      expect(find.text(command), findsOneWidget);
      expect(find.text('/usr/bin/curl → 203.0.113.7:443'), findsOneWidget);
      expect(find.text('signed in as alice'), findsNWidgets(2));

      Map<String, String> asked() => requests
          .lastWhere((r) => r.url.path.endsWith('/events'))
          .url
          .queryParameters;
      expect(asked().keys, containsAll(['from', 'to', 'host_id']));
      await tap(tester, 'event-kind-connection');
      expect(asked()['kind'], 'connection');
      await tap(tester, 'event-more');
      expect(asked()['limit'], '200');
      expect(find.textContaining('Only the newest 200'), findsOneWidget);

      await tap(tester, 'host-security-findings');
      expect(find.text('Only findings on web-1'), findsOneWidget);
      expect(requests.last.url.queryParameters['subject_id'], 'h1');
    });

    testWidgets('says which checks of its setup ran', (tester) async {
      Map<String, Object?> check(String name, {String error = '', int n = 0}) =>
          {
            'check': name,
            'reported_at': '2027-01-01T10:00:00Z',
            'completed_at': error.isEmpty ? '2027-01-01T10:00:00Z' : null,
            'error': error,
            'notes': ['seen <b>$name</b>'],
            'open_findings': n,
          };
      final (sections, _) = sectionsAnswering(
        answering(
          checks: [
            check('databases', n: 2),
            check('ssh'),
            check('packages', error: 'there is no dpkg or rpm'),
          ],
        ),
      );
      await openHost(tester, sections, Role.admin);
      await tap(tester, 'host-open-security');
      Finder inCheck(String name, String text) => find.descendant(
        of: find.byKey(Key('host-check-$name')),
        matching: find.text(text),
      );
      expect(
        inCheck('databases', 'Databases without a password'),
        findsOneWidget,
      );
      expect(inCheck('databases', '2 open findings'), findsOneWidget);
      expect(inCheck('databases', 'Nothing found'), findsNothing);
      expect(inCheck('ssh', 'Nothing found'), findsOneWidget);
      expect(inCheck('ssh', 'seen <b>ssh</b>'), findsOneWidget);
      expect(inCheck('packages', 'Did not run'), findsOneWidget);
      expect(inCheck('packages', 'there is no dpkg or rpm'), findsOneWidget);
      expect(inCheck('packages', 'Nothing found'), findsNothing);
    });

    testWidgets('sums up the hardening, with what is missing', (tester) async {
      Map<String, Object?> control(String id, bool ok, String title) => {
        'id': id,
        'ok': ok,
        'value': 'found <b>$id</b>',
        'title': {'en': title, 'tr': '$title (tr)'},
        'fix': 'fix $id',
      };
      final (sections, _) = sectionsAnswering(
        answering(
          checks: [
            {
              'check': 'hardening',
              'reported_at': '2027-01-01T10:00:00Z',
              'completed_at': '2027-01-01T10:00:00Z',
              'error': '',
              'notes': <String>[],
              'open_findings': 0,
              'controls': [
                control('firewall', false, 'A firewall'),
                control('aslr', true, 'Random addresses'),
                control('time', true, 'The clock'),
                control('bpf', true, 'eBPF'),
              ],
            },
          ],
        ),
      );
      await openHost(tester, sections, Role.admin);
      await tap(tester, 'host-open-security');
      expect(find.text('75% · 3 of 4 settings are right'), findsOneWidget);
      expect(find.text('A firewall'), findsNothing);
      await tap(tester, 'hardening-missing');
      expect(find.text('A firewall'), findsOneWidget);
      expect(find.text('found <b>firewall</b>'), findsOneWidget);
      expect(find.text('fix firewall'), findsOneWidget);
      await tap(tester, 'hardening-right');
      expect(find.text('The clock'), findsOneWidget);
      expect(find.text('fix time'), findsNothing);
    });

    testWidgets('leaves the checks out on an older server', (tester) async {
      final (sections, _) = sectionsAnswering(answering());
      await openHost(tester, sections, Role.admin);
      await tap(tester, 'host-open-security');
      expect(find.byKey(const Key('host-checks')), findsNothing);
      expect(find.byKey(const Key('host-hardening')), findsNothing);
    });

    testWidgets('shows the findings of a host without a sensor', (
      tester,
    ) async {
      final (sections, requests) = sectionsAnswering(answering(sensor: false));
      await openHost(tester, sections, Role.admin);
      await tap(tester, 'host-open-security');
      expect(find.byKey(const Key('host-finding-a')), findsOneWidget);
      expect(find.byKey(const Key('host-no-sensor')), findsOneWidget);
      // There is nobody to have sent events.
      expect(requests.where((r) => r.url.path.endsWith('/events')), isEmpty);
    });

    testWidgets('a member is not offered it, and nothing is asked', (
      tester,
    ) async {
      final (sections, requests) = sectionsAnswering(answering());
      await openHost(tester, sections, Role.member);
      expect(find.byKey(const Key('host-open-changes')), findsOneWidget);
      expect(find.byKey(const Key('host-open-security')), findsNothing);
      expect(requests.where((r) => r.url.path.contains('/security/')), isEmpty);
    });
  });

  testWidgets('a rule says what it reads and which technique it is about', (
    tester,
  ) async {
    Map<String, Object?> rule(
      String id, [
      Map<String, Object?> more = const {},
    ]) => {
      'id': id,
      'title': id,
      'description': '',
      'severity': 'high',
      'builtin': true,
      'enabled': true,
      'learn_days': 0,
      'references': <String>[],
      'false_positives': <String>[],
      'source': '',
      'open_findings': 0,
      'error': '',
      'updated_by_email': '',
      'updated_at': null,
      ...more,
    };
    final (sections, _) = sectionsAnswering(
      (r) => r.url.path.endsWith('/rules')
          ? (
              200,
              {
                'rules': [
                  // As an older server sends it.
                  rule('old'),
                  rule('new', {
                    'category': 'file_event',
                    'tags': ['attack.persistence', 'attack.t1098.004'],
                  }),
                ],
                'evaluation': <Object?>[],
              },
            )
          : (200, findingPage([])),
    );
    await openTab(tester, sections, 'rules');
    expect(find.text('Reads: sensor, files'), findsOneWidget);
    expect(find.text('T1098.004'), findsOneWidget);
  });

  testWidgets('who may connect from the internet', (tester) async {
    var refuse = true;
    var alerts = false;
    var expected = <Object?>['198.51.100.0/24'];
    final (sections, requests) = sectionsAnswering((r) {
      if (!r.url.path.endsWith('/inbound')) return _missing;
      if (r.method == 'PUT') {
        if (refuse) {
          refuse = false;
          return (
            400,
            {
              'error': {'code': 'invalid_argument', 'message': 'not a network'},
            },
          );
        }
        final body = jsonDecode(r.body) as Map<String, Object?>;
        alerts = body['alerts_enabled']! as bool;
        expected = body['expected']! as List<Object?>;
        return (200, body);
      }
      return (
        200,
        {
          'alerts_enabled': alerts,
          'expected': expected,
          'seen': [
            {
              'host_id': 'h1',
              'host_name': 'web-1',
              'program': '/usr/sbin/nginx',
              'port': 443,
              'connections': 9,
              'unexpected': ['203.0.113.9', '203.0.113.10'],
              'unexpected_count': 12,
              'last_at': '2027-01-01T10:00:00Z',
            },
          ],
        },
      );
    });
    await show(
      tester,
      Scaffold(
        body: ListView(
          children: [
            SecurityInboundSection(
              controller: sections.securityInbound,
              baseUrl: '',
              mayWrite: true,
            ),
          ],
        ),
      ),
    );
    expect(find.textContaining('web-1 · /usr/sbin/nginx:443'), findsOneWidget);
    expect(
      find.textContaining(
        '12 not expected, among them 203.0.113.9, 203.0.113.10',
      ),
      findsOneWidget,
    );
    await tap(tester, 'inbound-alerts');
    await tester.enterText(
      find.byKey(const Key('inbound-expected')),
      ' 203.0.113.0/24 443 \n\nany 25',
    );
    await tap(tester, 'inbound-save');
    expect(find.textContaining('not a network'), findsOneWidget);
    await tap(tester, 'inbound-save');
    final sent = requests.lastWhere((r) => r.method == 'PUT');
    expect(jsonDecode(sent.body), {
      'alerts_enabled': true,
      'expected': ['203.0.113.0/24 443', 'any 25'],
    });
    expect(find.textContaining('not a network'), findsNothing);
  });

  testWidgets('no connections from the internet on an older server', (
    tester,
  ) async {
    final (sections, _) = sectionsAnswering((r) => _missing);
    await show(
      tester,
      Scaffold(
        body: SecurityInboundSection(
          controller: sections.securityInbound,
          baseUrl: '',
          mayWrite: true,
        ),
      ),
    );
    expect(find.byKey(const Key('inbound')), findsNothing);
  });

  testWidgets('the evidence of a host is shown as text', (tester) async {
    Answer evidence(List<Object?> packages) =>
        (r) => r.url.path == '/api/v1/security/findings/f1/evidence'
        ? (200, {'packages': packages})
        : _missing;
    Future<void> open(Answer answer) async {
      final (sections, _) = sectionsAnswering(answer);
      await show(
        tester,
        Scaffold(
          body: SingleChildScrollView(
            child: HostEvidenceSection(
              key: UniqueKey(),
              controller: HostEvidenceController(sections.client, 'f1'),
            ),
          ),
        ),
      );
    }

    await open(
      evidence([
        {
          'at': '2027-01-01T10:00:00Z',
          'trigger': 'socket',
          'program': '/usr/bin/bash',
          'pid': 51,
          'truncated': true,
          'sections': [
            {
              'name': 'connections',
              'lines': ['tcp connected <b>bash</b>'],
            },
          ],
        },
      ]),
    );
    expect(
      find.textContaining('A shell on a network connection · /usr/bin/bash'),
      findsOneWidget,
    );
    await tap(tester, 'evidence-connections');
    expect(find.text('tcp connected <b>bash</b>'), findsOneWidget);
    expect(
      find.text('Something was left out to keep it small.'),
      findsOneWidget,
    );

    for (final nothing in [evidence(const []), (r) => _missing]) {
      await open(nothing);
      expect(find.byKey(const Key('finding-host-evidence')), findsNothing);
    }
  });
}
