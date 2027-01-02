// The rules and controllers of the security sensor. The rules are tested with
// the same example values as web/src/lib/security-sensor.test.ts.
import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/security.dart';
import 'package:openlog_mobile/src/security_sensor.dart';
import 'package:openlog_mobile/src/time_range.dart';

import 'fake_server.dart';
import 'security_data.dart';

OpenlogClient client(FakeServer s) =>
    OpenlogClient(baseUrl: s.baseUrl)..token = 'olm_x';

SecurityOutboundProposalsItem item(String program, [String tool = '']) =>
    SecurityOutboundProposalsItem.fromJson(proposal(program, tool: tool));

SecuritySensor named(String id, String name) =>
    SecuritySensor.fromJson(sensor(id, name));

void main() {
  test('the techniques are found among the tags', () {
    expect(
      attackTechniques([
        'attack.persistence',
        'attack.t1098.004',
        'attack.T1059',
        'attack.t1059',
        'cve.2026.0001',
        'attack.t10',
      ]),
      ['T1098.004', 'T1059'],
    );
    expect(attackTechniques(null), isEmpty);
  });

  test('a degraded sensor says why, and only then', () {
    expect(sensorProblem('degraded', 'no BTF', 'cpu'), 'no BTF');
    expect(sensorProblem('degraded', '', 'cpu'), 'cpu');
    expect(sensorProblem('degraded', null, null), '');
    expect(sensorProblem('ok', 'no BTF', null), '');
  });

  test('a host learns only while the end is ahead', () {
    final now = DateTime.utc(2026, 12, 1, 12);
    final ahead = DateTime.utc(2026, 12, 2, 10);
    expect(learningUntil(ahead, now), ahead);
    expect(learningUntil(DateTime.utc(2026, 12, 1, 10), now), isNull);
    expect(learningUntil(null, now), isNull);
    // UDP is said only when it is the one that is still learned.
    final past = DateTime.utc(2026, 12, 1, 10);
    expect(udpLearningUntil(past, ahead, now), ahead);
    expect(udpLearningUntil(ahead, ahead, now), isNull);
    expect(udpLearningUntil(past, null, now), isNull);
  });

  test('programs that do what they are told are kept apart', () {
    final (:proposed, :single) = splitProposals([
      item('/usr/bin/app'),
      item('/usr/bin/curl', 'download'),
      item('/bin/sh', 'shell'),
      item('/usr/sbin/ntpd'),
    ]);
    expect(
      [for (final p in proposed) p.program],
      ['/usr/bin/app', '/usr/sbin/ntpd'],
    );
    expect([for (final p in single) p.program], ['/usr/bin/curl', '/bin/sh']);
  });

  test('a proposal is decided exactly as it was received', () {
    final p = SecurityOutboundProposalsItem.fromJson(
      proposal(
        '/usr/bin/app',
        hostId: 'h1',
        destination: '203.0.113.0/24',
        port: 0,
      ),
    );
    expect(decisionOn(p, 'reject'), {
      'host_id': 'h1',
      'program': '/usr/bin/app',
      'destination': '203.0.113.0/24',
      'port': 0,
      'decision': 'reject',
    });
    final udp = SecurityOutboundProposalsItem.fromJson({
      ...proposal('/usr/bin/app', port: 53),
      'protocol': 'udp',
    });
    expect(decisionOn(udp, 'allow')['protocol'], 'udp');
    final tcp = SecurityOutboundProposalsItem.fromJson(
      proposal('/usr/bin/app', port: 53),
    );
    expect(proposalKey(udp), isNot(proposalKey(tcp)));
  });

  test('decisions are sent at most 500 at a time', () {
    expect(
      [for (final b in batches(List.generate(1001, (i) => i))) b.length],
      [500, 500, 1],
    );
    expect(batches(<int>[]), isEmpty);
  });

  test('a host is found by its id or by a name only it has', () {
    final sensors = [
      named('h1', 'web-1'),
      named('h2', 'db-1'),
      named('h3', 'db-1'),
    ];
    expect(hostByText(' h2 ', sensors), 'h2');
    expect(hostByText('WEB-1', sensors), 'h1');
    expect(hostByText('db-1', sensors), isNull);
    expect(hostByText('web', sensors), isNull);
  });

  test('an address is written with its port', () {
    expect(remoteAddress('203.0.113.7', 443), '203.0.113.7:443');
    expect(remoteAddress('2001:db8::1', 443), '[2001:db8::1]:443');
    expect(remoteAddress('203.0.113.7', 0), '203.0.113.7');
    expect(remoteAddress('203.0.113.7', 443, ''), '203.0.113.7:443');
    expect(remoteAddress('2001:db8::1', 443, 'udp'), '[2001:db8::1]:443/udp');
  });

  test('the guide is linked in the language of the app', () {
    expect(
      '${sensorDocsUri('en')}',
      'https://github.com/onuragtas/openlog/blob/master/docs/guide/security-sensor.md',
    );
    expect(
      '${sensorDocsUri('tr')}',
      'https://github.com/onuragtas/openlog/blob/master/docs/tr/guide/security-sensor.md',
    );
  });

  test('the sensors are searched and paged by the server', () async {
    final server = await FakeServer.start((req, seen) {
      final offset = Uri.splitQueryString(seen.query)['offset'];
      writeJson(
        req,
        200,
        offset == '0'
            ? sensorPage([sensor('h1', 'web-1')], more: true, total: 2)
            : sensorPage([sensor('h2', 'web-2')], total: 2),
      );
    });
    addTearDown(server.stop);
    final c = SecuritySensorsController(client(server))..query = ' web ';
    addTearDown(c.dispose);

    await c.refresh();
    expect(server.requests.single.path, '/api/v1/security/sensors');
    expect(Uri.splitQueryString(server.requests.single.query), {
      'q': 'web',
      'limit': '50',
      'offset': '0',
    });
    expect(c.total, 2);
    await c.loadMore();
    expect([for (final s in c.items) s.hostId], ['h1', 'h2']);
  });

  test('a host without a sensor is not a failure of any other kind', () async {
    Object? answer = {
      'error': {'code': 'not_found', 'message': 'not found'},
    };
    var status = 404;
    final server = await FakeServer.start(
      (req, seen) => writeJson(req, status, answer),
    );
    addTearDown(server.stop);
    final c = SecuritySensorController(client(server), 'h1');
    addTearDown(c.dispose);
    expect(c.missing, isFalse, reason: 'nothing is known yet');

    await c.refresh();
    expect(c.missing, isTrue);

    // A server that is older than the sensor.
    answer = {
      'error': {'code': 'not_found', 'message': 'no such endpoint'},
    };
    await c.refresh();
    expect((c.missing, c.notOffered), (false, true));

    status = 500;
    answer = {
      'error': {'code': 'internal', 'message': 'broken'},
    };
    final failing = SecuritySensorController(client(server), 'h1');
    addTearDown(failing.dispose);
    await failing.refresh();
    expect(failing.missing, isFalse, reason: 'a failure is no absent sensor');
    expect(failing.failure, isNotNull);

    status = 200;
    answer = sensorDetail('h1', 'web-1');
    await c.refresh();
    expect(c.missing, isFalse);
    expect(c.value, isNotNull);
  });

  test('the events of a host are about the chosen window', () async {
    final server = await FakeServer.start(
      (req, seen) => writeJson(req, 200, {'events': [], 'has_more': false}),
    );
    addTearDown(server.stop);
    final api = client(server)..window = () => const TimeRange.preset('6h');
    final c = SecurityEventsController(api, 'h1')
      ..kind = 'connection'
      ..query = ' 203.0.113.7 ';
    addTearDown(c.dispose);
    await c.refresh();
    final q = Uri.splitQueryString(server.requests.single.query);
    expect(q['host_id'], 'h1');
    expect(q['kind'], 'connection');
    expect(q['q'], '203.0.113.7');
    expect(q['limit'], '50');
    expect(
      DateTime.parse(q['to']!).difference(DateTime.parse(q['from']!)),
      const Duration(hours: 6),
    );
  });

  test('everything is picked but the programs to decide one by one', () async {
    final sent = <Object?>[];
    final server = await FakeServer.start((req, seen) {
      if (seen.path.endsWith('/sensors')) {
        writeJson(req, 200, sensorPage([sensor('h1', 'web-1')]));
      } else if (seen.method == 'POST') {
        sent.add(jsonDecode(seen.body));
        writeJson(
          req,
          200,
          outbound(proposals: [proposal('/bin/sh', tool: 'shell')]),
        );
      } else {
        writeJson(
          req,
          200,
          outbound(
            proposals: [
              proposal('/usr/bin/app', hostId: 'h1'),
              proposal('/bin/sh', tool: 'shell'),
            ],
          ),
        );
      }
    });
    addTearDown(server.stop);
    final c = SecurityOutboundController(client(server));
    addTearDown(c.dispose);
    await c.refresh();
    expect(c.hostName('h1'), 'web-1');
    expect(c.hostName('h9'), 'h9');

    c.selectAll(true);
    expect(c.selected, hasLength(1));
    expect(await c.decideSelected('allow'), isTrue);
    expect(sent, [
      {
        'rules': [
          {
            'host_id': 'h1',
            'program': '/usr/bin/app',
            'destination': 'internal',
            'port': 443,
            'decision': 'allow',
          },
        ],
      },
    ]);
    expect(c.selected, isEmpty);
    expect(c.proposed, isEmpty);
    expect(c.single, hasLength(1));
  });

  test('a rule for a host nobody knows is not sent', () async {
    final server = await FakeServer.start((req, seen) {
      if (seen.path.endsWith('/sensors')) {
        writeJson(req, 200, sensorPage([]));
      } else {
        writeJson(req, 400, {
          'error': {
            'code': 'invalid_argument',
            'message': 'destination: must be an address',
          },
        });
      }
    });
    addTearDown(server.stop);
    final c = SecurityOutboundController(client(server));
    addTearDown(c.dispose);
    Future<bool> add(String host) => c.add(
      host: host,
      program: '/usr/bin/app',
      destination: 'example.com',
      port: 443,
      decision: 'allow',
      note: '',
    );
    expect(await add('nobody'), isFalse);
    expect(c.failure?.kind, 'securityUnknownHost');
    expect(server.requests.where((r) => r.method == 'POST'), isEmpty);

    // The server's own words when it refuses one.
    expect(await add(''), isFalse);
    expect(c.failure?.detail, 'destination: must be an address');
  });

  test('the findings of one host are asked for as the web does', () async {
    final server = await FakeServer.start(
      (req, seen) => writeJson(req, 200, findingPage([])),
    );
    addTearDown(server.stop);
    final c = SecurityFindingsController(client(server), hostId: 'h1');
    addTearDown(c.dispose);
    await c.refresh();
    final q = Uri.splitQueryString(server.requests.single.query);
    expect(q['subject_type'], 'host');
    expect(q['subject_id'], 'h1');
    expect(q['status'], 'open,acknowledged');
  });
}
