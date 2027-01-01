// Security findings: what the list asks the server for, what a change to one or
// several does, and what is never turned into a link.
import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/security.dart';

import 'fake_server.dart';
import 'security_data.dart';

OpenlogClient client(FakeServer s) =>
    OpenlogClient(baseUrl: s.baseUrl)..token = 'olm_x';

void main() {
  test('the details of a timeline event that say something', () {
    // The web console's timelineDetails is tested with the same values.
    expect(
      timelineDetails(const {
        'user': 'root',
        'during_deployment': 'true',
        'new': 'true',
        'group_id': 'ff',
        'answered': '0',
        'refused': '3',
        'rollback': 'false',
        'tool': '',
        'count': '0',
      }),
      const [('count', '0'), ('refused', '3'), ('user', 'root')],
    );
  });

  test('the list opens on what still needs somebody', () async {
    final server = await FakeServer.start(
      (req, seen) => writeJson(req, 200, findingPage([finding('a')])),
    );
    addTearDown(server.stop);
    final c = SecurityFindingsController(client(server));
    addTearDown(c.dispose);

    await c.refresh();

    expect(server.requests.single.path, '/api/v1/security/findings');
    // Nothing else: a filter nobody picked is not sent.
    expect(Uri.splitQueryString(server.requests.single.query), {
      'status': 'open,acknowledged',
      'sort': 'severity',
      'dir': 'desc',
      'limit': '50',
      'offset': '0',
    });
    expect(c.summary?.overdue, 2);
  });

  test('every filter goes to the server', () async {
    final server = await FakeServer.start(
      (req, seen) => writeJson(req, 200, findingPage([])),
    );
    addTearDown(server.stop);
    final c = SecurityFindingsController(client(server))
      ..statuses = {}
      ..severities = {'high', 'critical'}
      ..kind = 'state'
      ..source = 'trivy'
      ..overdue = true
      ..query = ' ssh ';
    addTearDown(c.dispose);

    await c.refresh();

    final q = Uri.splitQueryString(server.requests.single.query);
    // No status is how the contract says every status.
    expect(q.containsKey('status'), isFalse);
    expect(q['severity'], 'critical,high');
    expect(q['kind'], 'state');
    expect(q['source'], 'trivy');
    expect(q['overdue'], 'true');
    expect(q['q'], 'ssh');
  });

  test('sorting and paging are the server\'s', () async {
    final server = await FakeServer.start((req, seen) {
      final offset = Uri.splitQueryString(seen.query)['offset'];
      writeJson(
        req,
        200,
        offset == '0'
            ? findingPage([finding('a'), finding('b')], more: true)
            : findingPage([finding('c')]),
      );
    });
    addTearDown(server.stop);
    final c = SecurityFindingsController(client(server));
    addTearDown(c.dispose);

    // The contract's default directions: asc for these, desc for the others.
    for (final (sort, dir) in const [
      ('due', 'asc'),
      ('title', 'asc'),
      ('subject', 'asc'),
      ('last_seen', 'desc'),
      ('first_seen', 'desc'),
      ('severity', 'desc'),
    ]) {
      await c.setSort(sort);
      final q = Uri.splitQueryString(server.requests.last.query);
      expect((q['sort'], q['dir']), (sort, dir));
    }

    await c.loadMore();
    expect(Uri.splitQueryString(server.requests.last.query)['offset'], '2');
    expect([for (final f in c.items) f.id], ['a', 'b', 'c']);
    expect(c.hasMore, isFalse);
  });

  test('a bulk change counts the ones the server left out', () async {
    Map<String, Object?>? sent;
    final server = await FakeServer.start((req, seen) {
      if (seen.method == 'POST') {
        expect(seen.path, '/api/v1/security/findings/status');
        sent = jsonDecode(seen.body) as Map<String, Object?>;
        writeJson(req, 200, {
          'changed': ['a'],
        });
        return;
      }
      writeJson(
        req,
        200,
        findingPage([finding('a'), finding('b'), finding('c')]),
      );
    });
    addTearDown(server.stop);
    final c = SecurityFindingsController(client(server));
    addTearDown(c.dispose);
    await c.refresh();

    for (final id in ['a', 'b', 'c']) {
      expect(c.toggle(id), isTrue);
    }
    final r = await c.setStatus('acknowledged');

    expect(sent, {
      'ids': ['a', 'b', 'c'],
      'status': 'acknowledged',
    });
    expect((r?.changed, r?.skipped), (1, 2));
    expect(c.selected, isEmpty);
    expect(server.requests.last.method, 'GET');
  });

  test('a refused bulk change keeps the selection for another try', () async {
    final server = await FakeServer.start((req, seen) {
      if (seen.method == 'POST') {
        writeJson(req, 403, {
          'error': {'code': 'permission_denied', 'message': 'no'},
        });
        return;
      }
      writeJson(req, 200, findingPage([finding('a')]));
    });
    addTearDown(server.stop);
    final c = SecurityFindingsController(client(server));
    addTearDown(c.dispose);
    await c.refresh();
    c.toggle('a');

    expect(await c.setStatus('resolved'), isNull);
    expect(c.selected, {'a'});
    expect(c.failure?.kind, 'sectionForbidden');
  });

  test('no more than the server changes at once can be picked', () {
    final c = SecurityFindingsController(
      OpenlogClient(baseUrl: 'http://127.0.0.1:1'),
    );
    addTearDown(c.dispose);
    for (var i = 0; i < maxBulkFindings; i++) {
      expect(c.toggle('$i'), isTrue);
    }
    expect(c.toggle('one more'), isFalse);
    expect(c.selected, hasLength(200));
    // Unpicking still works at the limit.
    expect(c.toggle('0'), isTrue);
  });

  test('a finding that left the list is not changed unseen', () async {
    var rows = [finding('a'), finding('b')];
    final server = await FakeServer.start(
      (req, seen) => writeJson(req, 200, findingPage(rows)),
    );
    addTearDown(server.stop);
    final c = SecurityFindingsController(client(server));
    addTearDown(c.dispose);
    await c.refresh();
    c
      ..toggle('a')
      ..toggle('b');
    rows = [finding('b')];
    await c.refresh();
    expect(c.selected, {'b'});
  });

  test('a 404 is an older server, and a 403 is a permission', () async {
    var status = 404;
    final server = await FakeServer.start(
      (req, seen) => writeJson(req, status, {
        'error': {
          'code': status == 404 ? 'not_found' : 'permission_denied',
          'message': 'no such endpoint',
        },
      }),
    );
    addTearDown(server.stop);
    final c = SecurityFindingsController(client(server));
    final rules = SecurityRulesController(client(server));
    addTearDown(c.dispose);
    addTearDown(rules.dispose);

    await c.refresh();
    await rules.refresh();
    expect((c.notOffered, c.failure), (true, null));
    expect((rules.notOffered, rules.failure), (true, null));

    status = 403;
    await c.refresh();
    await rules.refresh();
    expect(c.failure?.kind, 'sectionForbidden');
    expect(rules.failure?.kind, 'sectionForbidden');
  });

  group('one finding', () {
    test('is read once: a change does not read it again', () async {
      final server = await FakeServer.start((req, seen) {
        switch ((seen.method, seen.path)) {
          case ('GET', _):
            writeJson(req, 200, detail('a', overdue: true));
          case ('POST', '/api/v1/security/findings/status'):
            writeJson(req, 200, {
              'changed': ['a'],
            });
          case ('PUT', '/api/v1/security/findings/a/assignee'):
            writeJson(req, 200, detail('a', assignee: 'ada@example.com'));
          case ('POST', '/api/v1/security/findings/a/notes'):
            writeJson(req, 200, detail('a', overdue: true));
          default:
            writeJson(req, 500, null);
        }
      });
      addTearDown(server.stop);
      final c = SecurityFindingController(client(server), 'a');
      addTearDown(c.dispose);
      int reads() => server.requests.where((r) => r.method == 'GET').length;

      await c.refresh();
      expect(reads(), 1);

      expect(await c.setStatus('resolved'), isTrue);
      expect(c.value?.status.wire, 'resolved');
      expect(c.value?.overdue, isFalse);
      // The history on screen is from before the change, and says so.
      expect(c.stale, isTrue);
      expect(c.changed, isTrue);

      expect(await c.assign('u2'), isTrue);
      expect(c.value?.assigneeEmail, 'ada@example.com');
      expect(c.stale, isFalse);
      expect(await c.note('bakıyorum'), isTrue);
      expect(jsonDecode(server.requests.last.body), {'note': 'bakıyorum'});
      expect(reads(), 1);
    });

    test('a change the server left out is not shown as done', () async {
      final server = await FakeServer.start((req, seen) {
        seen.method == 'GET'
            ? writeJson(req, 200, detail('a'))
            : writeJson(req, 200, {'changed': <String>[]});
      });
      addTearDown(server.stop);
      final c = SecurityFindingController(client(server), 'a');
      addTearDown(c.dispose);
      await c.refresh();

      expect(await c.setStatus('acknowledged'), isFalse);
      expect(c.value?.status.wire, 'open');
      expect(c.failure?.kind, 'securityNotChanged');
      expect(c.changed, isFalse);
    });

    test('a risk is accepted for 90 days at most', () async {
      Map<String, Object?>? sent;
      final server = await FakeServer.start((req, seen) {
        if (seen.method == 'GET') {
          writeJson(req, 200, detail('a'));
          return;
        }
        sent = jsonDecode(seen.body) as Map<String, Object?>;
        writeJson(req, 201, exception('e1', expires: sent!['expires_at']));
      });
      addTearDown(server.stop);
      final c = SecurityFindingController(client(server), 'a');
      addTearDown(c.dispose);
      await c.refresh();
      final now = DateTime.now();

      for (final at in [
        now.add(const Duration(days: 91)),
        now.subtract(const Duration(minutes: 1)),
      ]) {
        expect(
          await c.accept(reason: 'r', ownerUserId: 'u1', expiresAt: at),
          isFalse,
        );
        expect(c.failure?.kind, 'securityExpiryLimit');
      }
      expect(sent, isNull, reason: 'a refused expiry must not be sent');

      final at = exceptionExpiry(now, 90);
      expect(
        await c.accept(reason: 'r', ownerUserId: 'u1', expiresAt: at),
        isTrue,
      );
      expect(sent, {
        'reason': 'r',
        'owner_user_id': 'u1',
        'expires_at': at.toUtc().toIso8601String(),
      });
      expect(c.value?.status.wire, 'accepted');
      expect(c.value?.exception?.id, 'e1');
    });
  });

  test('no preset and no picked day goes past the limit', () {
    final now = DateTime(2027, 1, 1, 10);
    final limit = now.add(const Duration(days: 90));
    expect(exceptionExpiry(now, 7), now.add(const Duration(days: 7)));
    expect(exceptionExpiry(now, 90).isBefore(limit), isTrue);
    expect(exceptionExpiry(now, 400).isBefore(limit), isTrue);
    // A finding that says openlog does not see something: a week.
    expect(
      exceptionExpiry(
        now,
        30,
        maxDays: 7,
      ).isBefore(now.add(const Duration(days: 7))),
      isTrue,
    );
    expect(
      exceptionExpiryOn(now, DateTime(2027, 1, 8)),
      DateTime(2027, 1, 8, 23, 59, 59),
    );
    // The last day that can be picked ends after the limit does.
    expect(
      exceptionExpiryOn(now, DateTime(limit.year, limit.month, limit.day)),
      exceptionExpiry(now, 90),
    );
  });

  test('exceptions: running ones first, ended on request, revoke', () async {
    final server = await FakeServer.start((req, seen) {
      if (seen.method == 'DELETE') {
        req.response.statusCode = 204;
        return;
      }
      writeJson(req, 200, {
        'exceptions': [exception('e1')],
        'total': 1,
        'has_more': false,
      });
    });
    addTearDown(server.stop);
    final c = SecurityExceptionsController(client(server));
    addTearDown(c.dispose);

    await c.refresh();
    expect(server.requests.last.query, 'state=active&limit=50&offset=0');
    expect(await c.revoke('e1'), isTrue);
    expect(
      [
        for (final r in server.requests)
          if (r.method == 'DELETE') r.path,
      ],
      ['/api/v1/security/exceptions/e1'],
    );
    c.ended = true;
    await c.refresh();
    expect(server.requests.last.query, 'state=ended&limit=50&offset=0');
  });

  test('whether a scan is late is the answer of the server', () async {
    final server = await FakeServer.start(
      (req, seen) => writeJson(req, 200, {
        'scans': [
          scan('trivy', 'hosts/a', overdue: true),
          scan('trivy', 'hosts/b', due: '2020-01-01T00:00:00Z'),
        ],
      }),
    );
    addTearDown(server.stop);
    final c = SecurityScansController(client(server));
    addTearDown(c.dispose);
    await c.refresh();
    expect([for (final s in c.value!) s.overdue], [true, false]);
    expect(server.requests, hasLength(1));
  });

  test('only http and https references are links', () {
    expect(referenceUri('https://example.com/a?b=c')?.host, 'example.com');
    expect(referenceUri('http://example.com'), isNotNull);
    for (final bad in [
      'javascript:alert(1)',
      'JavaScript://example.com/%0aalert(1)',
      'data:text/html,<script>alert(1)</script>',
      'file:///etc/passwd',
      'intent://example.com#Intent;scheme=http;end',
      'tel:112',
      '//example.com',
      'https:///nohost',
      'https://openlog.example@evil.example/',
      'not a link',
      '',
    ]) {
      expect(referenceUri(bad), isNull, reason: bad);
    }
  });
}
