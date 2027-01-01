// The security screens: who is offered them, that an attacker's text is drawn
// as text, and that leaving the page alone never reads a finding again.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';
import 'package:openlog_mobile/src/ui/nav_drawer.dart';
import 'package:openlog_mobile/src/ui/routes_screen.dart';
import 'package:openlog_mobile/src/ui/security_finding_screen.dart';
import 'package:openlog_mobile/src/ui/security_section.dart';

import 'security_data.dart';

typedef Answer = (int, Object?) Function(http.Request request);

(Sections, List<http.Request>) sectionsAnswering(Answer answer) {
  final requests = <http.Request>[];
  final sections = Sections(
    client: OpenlogClient(
      baseUrl: 'http://openlog.test',
      httpClient: MockClient((r) async {
        // The note above the findings asks how far the rules are. It is tested in
        // security_learning_test.dart, and is no read of the list here.
        if (!r.url.path.endsWith('/security/learning')) requests.add(r);
        final (status, body) = answer(r);
        return http.Response.bytes(utf8.encode(jsonEncode(body)), status);
      }),
    ),
  );
  addTearDown(sections.dispose);
  return (sections, requests);
}

Future<void> show(WidgetTester tester, Widget home, {String locale = 'en'}) =>
    tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: L.localizationsDelegates,
        supportedLocales: L.supportedLocales,
        locale: Locale(locale),
        home: home,
      ),
    );

Widget section(Sections sections) => Scaffold(
  body: SecuritySection(
    session: SessionController(store: MemoryTokenStore()),
    sections: sections,
    active: true,
    onTab: (_) {},
  ),
);

Widget drawer(Role role) => Scaffold(
  body: NavDrawer(
    selected: 0,
    onSelect: (_) {},
    onSignOut: () {},
    signOutEnabled: true,
    role: role,
  ),
);

void main() {
  for (final (role, offered) in const [
    (Role.owner, true),
    (Role.admin, true),
    (Role.member, false),
    (Role.viewer, false),
  ]) {
    testWidgets('${role.wire}: the entry is offered: $offered', (tester) async {
      await tester.binding.setSurfaceSize(const Size(420, 1600));
      addTearDown(() => tester.binding.setSurfaceSize(null));
      await show(tester, drawer(role), locale: 'tr');
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('nav-Güvenlik')));
      await tester.pumpAndSettle();
      expect(
        find.byKey(const Key('nav-Bulgular')),
        offered ? findsOneWidget : findsNothing,
      );
      expect(find.byKey(const Key('nav-Güvenlik açıkları')), findsOneWidget);
      await tester.tap(find.byKey(const Key('nav-Güvenlik')));
    });
  }

  testWidgets('an older server says it has no findings yet', (tester) async {
    final (sections, _) = sectionsAnswering(
      (_) => (
        404,
        {
          'error': {'code': 'not_found', 'message': 'no such endpoint'},
        },
      ),
    );
    await show(tester, section(sections));
    await tester.pumpAndSettle();
    expect(find.textContaining('does not offer this yet'), findsOneWidget);
    expect(find.byKey(const Key('security-search')), findsNothing);
  });

  testWidgets('a refused list does not read as "nothing found"', (
    tester,
  ) async {
    final (sections, _) = sectionsAnswering(
      (_) => (
        403,
        {
          'error': {'code': 'permission_denied', 'message': 'no'},
        },
      ),
    );
    await show(tester, section(sections));
    await tester.pumpAndSettle();
    expect(
      find.text('Your role does not allow reading this section.'),
      findsOneWidget,
    );
    expect(find.text('No finding matches these filters.'), findsNothing);
  });

  testWidgets('several are acknowledged, and the skipped ones are said', (
    tester,
  ) async {
    final (sections, _) = sectionsAnswering(
      (r) => r.method == 'POST'
          ? (
              200,
              {
                'changed': ['a'],
              },
            )
          : (200, findingPage([finding('a'), finding('b')])),
    );
    await show(tester, section(sections));
    await tester.pumpAndSettle();
    expect(find.text('Open, Acknowledged'), findsOneWidget);

    await tester.ensureVisible(find.byKey(const Key('finding-select-a')));
    await tester.tap(find.byKey(const Key('finding-select-a')));
    await tester.pumpAndSettle();
    await tester.ensureVisible(find.byKey(const Key('finding-select-b')));
    await tester.tap(find.byKey(const Key('finding-select-b')));
    await tester.pumpAndSettle();
    expect(find.text('2 selected'), findsOneWidget);
    await tester.tap(find.byKey(const Key('security-bulk-acknowledge')));
    await tester.pumpAndSettle();

    expect(find.textContaining('1 changed, 1 skipped'), findsOneWidget);
    expect(find.byKey(const Key('security-bulk')), findsNothing);
  });

  testWidgets('resolving several can be taken back', (tester) async {
    final sent = <Object?>[];
    final (sections, _) = sectionsAnswering((r) {
      if (r.method != 'POST') {
        return (
          200,
          findingPage([
            finding('a'),
            {...finding('b'), 'status': 'acknowledged'},
          ]),
        );
      }
      final body = jsonDecode(r.body) as Map<String, Object?>;
      sent.add('${body['status']} ${body['ids']}');
      return (200, {'changed': body['ids']});
    });
    await show(tester, section(sections));
    await tester.pumpAndSettle();
    for (final id in ['a', 'b']) {
      await tester.ensureVisible(find.byKey(Key('finding-select-$id')));
      await tester.tap(find.byKey(Key('finding-select-$id')));
      await tester.pumpAndSettle();
    }
    await tester.tap(find.byKey(const Key('security-bulk-resolve')));
    await tester.pumpAndSettle();
    expect(sent, isEmpty); // it asks first
    await tester.tap(find.widgetWithText(FilledButton, 'Resolve').last);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Undo'));
    await tester.pumpAndSettle();
    // The one somebody had acknowledged is theirs again.
    expect(sent, ['resolved [a, b]', 'open [a, b]', 'acknowledged [b]']);
  });

  testWidgets('the list is read again after a change, and only then', (
    tester,
  ) async {
    final (sections, requests) = sectionsAnswering(
      (r) => r.method == 'POST'
          ? (
              200,
              {
                'changed': ['a'],
              },
            )
          : r.url.path.endsWith('/a')
          ? (200, detail('a'))
          : (200, findingPage([finding('a')])),
    );
    int lists() => requests
        .where((r) => r.method == 'GET' && r.url.path.endsWith('/findings'))
        .length;
    await show(tester, section(sections));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Password login as root'));
    await tester.pumpAndSettle();
    await tester.pageBack();
    await tester.pumpAndSettle();
    expect(lists(), 1);

    await tester.tap(find.text('Password login as root'));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('finding-acknowledge')));
    await tester.pumpAndSettle();
    await tester.pageBack();
    await tester.pumpAndSettle();
    expect(lists(), 2);
  });

  testWidgets('the filter sheet asks once, when it is applied', (tester) async {
    final (sections, requests) = sectionsAnswering(
      (_) => (200, findingPage([finding('a')])),
    );
    await show(tester, section(sections));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('security-filters')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('security-status-acknowledged')));
    await tester.tap(find.byKey(const Key('security-severity-critical')));
    await tester.pumpAndSettle();
    expect(requests, hasLength(1));
    await tester.tap(find.byKey(const Key('security-filters-apply')));
    await tester.pumpAndSettle();

    expect(requests, hasLength(2));
    expect(requests.last.url.queryParameters['status'], 'open');
    expect(requests.last.url.queryParameters['severity'], 'critical');
    expect(find.text('Open · Critical'), findsOneWidget);
  });

  testWidgets('the other tabs load when looked at', (tester) async {
    final (sections, requests) = sectionsAnswering(
      (r) => switch (r.url.path.split('/').last) {
        'exceptions' => (
          200,
          {
            'exceptions': [exception('e1')],
            'total': 1,
            'has_more': false,
          },
        ),
        'rules' => (
          200,
          {
            'rules': [
              {
                'id': 'ssh.root-login',
                'title': 'Root signed in',
                'description': '',
                'severity': 'high',
                'builtin': true,
                'enabled': false,
                'learn_days': 0,
                'references': <String>[],
                'false_positives': <String>[],
                'source': '',
                'open_findings': 2,
                'error': '',
                'updated_by_email': '',
                'updated_at': null,
              },
            ],
            'evaluation': [
              {
                'stream': 'builtin',
                'evaluated_to': null,
                'last_run_at': null,
                'last_error': '',
              },
            ],
          },
        ),
        'scans' => (
          200,
          {
            'scans': [scan('trivy', 'hosts/a')],
          },
        ),
        _ => (200, findingPage([])),
      },
    );
    await show(tester, section(sections));
    await tester.pumpAndSettle();
    expect(requests, hasLength(1));

    await tester.ensureVisible(
      find.byKey(const Key('security-tab-exceptions')),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('security-tab-exceptions')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('exception-e1')), findsOneWidget);
    await tester.tap(find.byKey(const Key('exception-revoke-e1')));
    await tester.pumpAndSettle();
    // Asked first: nothing has been sent yet.
    expect(requests.where((r) => r.method == 'DELETE'), isEmpty);
    await tester.tap(find.byKey(const Key('security-confirm')));
    await tester.pumpAndSettle();
    expect(requests.where((r) => r.method == 'DELETE'), hasLength(1));

    await tester.ensureVisible(find.byKey(const Key('security-tab-rules')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('security-tab-rules')));
    await tester.pumpAndSettle();
    expect(find.text('Root signed in'), findsOneWidget);
    expect(find.text('Off'), findsOneWidget);
    expect(find.text('not evaluated yet'), findsOneWidget);

    await tester.ensureVisible(find.byKey(const Key('security-tab-scans')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('security-tab-scans')));
    await tester.pumpAndSettle();
    expect(find.text('hosts/a'), findsOneWidget);
    expect(find.text('Overdue'), findsNothing);
  });

  testWidgets('a control nobody watches says so', (tester) async {
    await tester.binding.setSurfaceSize(const Size(420, 2000));
    addTearDown(() => tester.binding.setSurfaceSize(null));
    Map<String, Object> text(String s) => {'en': s, 'tr': 'TR $s'};
    Map<String, Object> control(
      String id,
      String status, {
      int open = 0,
      bool active = true,
      String reason = '',
    }) => {
      'id': id,
      'title': text('Control $id'),
      'status': status,
      'open': open,
      'accepted': 0,
      'checks': [
        {
          'id': 'c$id',
          'title': text('Check $id'),
          'active': active,
          'reason': reason,
          'open': open,
          'accepted': 0,
          if (open > 0) 'sources': ['trivy'],
        },
      ],
    };
    final (sections, requests) = sectionsAnswering(
      (r) => r.url.path.endsWith('/compliance')
          ? (
              200,
              {
                'frameworks': [
                  {
                    'id': 'cis-v8',
                    'name': 'CIS Controls v8',
                    'total': 153,
                    'controls': [
                      control('1.1', 'no_open_findings'),
                      control('7.5', 'open_findings', open: 3),
                      control(
                        '7.6',
                        'not_monitored',
                        active: false,
                        reason: 'outdated',
                      ),
                    ],
                  },
                ],
                'unmapped_open': 2,
                'evaluated_at': '2027-01-01T00:00:00Z',
              },
            )
          : (200, findingPage([])),
    );
    await show(tester, section(sections));
    await tester.pumpAndSettle();
    expect(requests.where((r) => r.url.path.endsWith('/compliance')), isEmpty);
    final tab = find.byKey(const Key('security-tab-compliance'));
    await tester.ensureVisible(tab);
    await tester.tap(tab);
    await tester.pumpAndSettle();
    expect(find.text('Watched, nothing open'), findsOneWidget);
    expect(find.text('3 open'), findsOneWidget);
    expect(find.text('Not monitored'), findsOneWidget);
    expect(find.textContaining('3 of 153 controls'), findsOneWidget);
    expect(find.textContaining('no certification'), findsOneWidget);
    expect(
      find.textContaining('2 open findings belong to none'),
      findsOneWidget,
    );
    await tester.tap(find.byKey(const Key('control-cis-v8-7.6')));
    await tester.pumpAndSettle();
    expect(find.text('Last result is too old'), findsOneWidget);

    // What is open leads to it.
    await tester.tap(find.byKey(const Key('control-cis-v8-7.5')));
    await tester.pumpAndSettle();
    await tester.tap(find.textContaining('· 3 open'));
    await tester.pumpAndSettle();
    expect(requests.last.url.queryParameters['source'], 'trivy');
  });

  testWidgets('markup from an attacker is drawn as text, not as a link', (
    tester,
  ) async {
    await tester.binding.setSurfaceSize(const Size(420, 2400));
    addTearDown(() => tester.binding.setSurfaceSize(null));
    const title = '<b>root</b> [click](https://evil.example)';
    const text = '**bold** https://evil.example <img src=x onerror=alert(1)>';
    const script = 'javascript:alert(1)';
    const good = 'https://example.com/advisory';
    final opened = <Uri>[];
    final (sections, requests) = sectionsAnswering(
      (_) => (
        200,
        detail(
          'a',
          title: title,
          description: text,
          evidence: 'line $text',
          note: 'note $text',
          references: const [script, good],
        ),
      ),
    );
    await show(
      tester,
      SecurityFindingScreen(
        session: SessionController(store: MemoryTokenStore()),
        sections: sections,
        id: 'a',
        openLink: (uri) async {
          opened.add(uri);
          return true;
        },
      ),
    );
    await tester.pumpAndSettle();

    for (final s in [title, text, 'line $text', 'note $text', script]) {
      expect(find.text(s), findsOneWidget, reason: s);
      await tester.tap(find.text(s));
      await tester.pumpAndSettle();
    }
    expect(opened, isEmpty);
    expect(find.text('not checked'), findsOneWidget);
    expect(find.byKey(const Key('finding-open-host')), findsOneWidget);

    await tester.tap(find.text(good));
    await tester.pumpAndSettle();
    expect(opened, [Uri.parse(good)]);

    // Each read is an audit event, so time passing must not make one.
    Iterable<http.Request> reads() =>
        requests.where((r) => r.url.path.endsWith('/findings/a'));
    await tester.pump(const Duration(minutes: 10));
    expect(reads(), hasLength(1));
    await tester.tap(find.byKey(const Key('finding-refresh')));
    await tester.pumpAndSettle();
    expect(reads(), hasLength(2));
  });

  testWidgets('accepting a risk needs a reason, an owner and an end', (
    tester,
  ) async {
    await tester.binding.setSurfaceSize(const Size(420, 1200));
    addTearDown(() => tester.binding.setSurfaceSize(null));
    final (sections, requests) = sectionsAnswering(
      (r) => switch (r.url.path) {
        '/api/v1/members' => (
          200,
          {
            'members': [
              {
                'user_id': 'u1',
                'email': 'ada@example.com',
                'name': 'Ada',
                'role': 'admin',
                'joined_at': '2026-10-01T09:00:00Z',
              },
            ],
          },
        ),
        '/api/v1/security/findings/a/exception' => (201, exception('e1')),
        _ => (200, detail('a')),
      },
    );
    await show(
      tester,
      SecurityFindingScreen(
        session: SessionController(store: MemoryTokenStore()),
        sections: sections,
        id: 'a',
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('finding-accept')));
    await tester.pumpAndSettle();

    bool ready() =>
        tester
            .widget<FilledButton>(find.byKey(const Key('accept-save')))
            .onPressed !=
        null;
    expect(ready(), isFalse);
    await tester.enterText(
      find.byKey(const Key('accept-reason')),
      'replaced next month',
    );
    await tester.tap(find.byKey(const Key('accept-days-30')));
    await tester.pumpAndSettle();
    expect(ready(), isFalse, reason: 'nobody owns it yet');
    await tester.tap(find.byKey(const Key('accept-owner')));
    await tester.pumpAndSettle();
    await tester.tap(find.text('ada@example.com').last);
    await tester.pumpAndSettle();
    expect(ready(), isTrue);
    await tester.tap(find.byKey(const Key('accept-save')));
    await tester.pumpAndSettle();

    final sent = jsonDecode(requests.last.body) as Map<String, Object?>;
    expect(sent['reason'], 'replaced next month');
    expect(sent['owner_user_id'], 'u1');
    expect(find.byKey(const Key('finding-stale')), findsOneWidget);
    expect(find.byKey(const Key('finding-revoke')), findsOneWidget);
  });

  testWidgets('the timeline says it is correlation and what is missing', (
    tester,
  ) async {
    await tester.binding.setSurfaceSize(const Size(420, 2400));
    addTearDown(() => tester.binding.setSurfaceSize(null));
    final (sections, requests) = sectionsAnswering(
      (r) => r.url.path.endsWith('/timeline')
          ? (
              200,
              timeline(
                [
                  timelineEvent(
                    'request_probe',
                    'requests',
                    title: '/.env',
                    count: 31,
                    traceId: 't1',
                    details: {'answered': '1'},
                  ),
                  timelineEvent(
                    'finding_event',
                    'findings',
                    title: '<b>x</b>',
                    relation: 'this',
                  ),
                  timelineEvent('something_new', 'later'),
                ],
                sources: [
                  timelineSource('findings', 'ok', count: 1),
                  timelineSource('requests', 'ok', count: 1, truncated: true),
                  timelineSource('logins', 'failed', message: 'timed out'),
                  timelineSource('host_events', 'unavailable'),
                ],
              ),
            )
          : (200, detail('a')),
    );
    await show(
      tester,
      SecurityFindingScreen(
        session: SessionController(store: MemoryTokenStore()),
        sections: sections,
        id: 'a',
      ),
    );
    await tester.pumpAndSettle();
    expect(requests.where((r) => r.url.path.endsWith('/timeline')), isEmpty);
    await tester.tap(find.byKey(const Key('finding-timeline')));
    await tester.pumpAndSettle();

    expect(requests.last.url.queryParameters, {'before': '1h', 'after': '1h'});
    expect(
      find.textContaining('nothing here says that one caused another'),
      findsOneWidget,
    );
    expect(find.text('/.env'), findsOneWidget);
    expect(find.text('31 times'), findsOneWidget);
    expect(find.textContaining('Answered with success: 1'), findsOneWidget);
    expect(find.text('<b>x</b>'), findsOneWidget);
    expect(find.text('something_new'), findsOneWidget);
    expect(find.textContaining('Logins could not be read'), findsOneWidget);
    expect(
      find.text('Not recorded here: Processes and connections'),
      findsOneWidget,
    );
    expect(find.textContaining('too much: Requests'), findsOneWidget);

    await tester.tap(find.byKey(const Key('timeline-source-requests')));
    await tester.pumpAndSettle();
    expect(find.text('/.env'), findsNothing);

    final reads = requests.length;
    await tester.tap(find.byKey(const Key('timeline-window')));
    await tester.pumpAndSettle();
    await tester.tap(find.text('6 hours').last);
    await tester.pumpAndSettle();
    expect(requests.length, reads + 1);
    expect(requests.last.url.queryParameters['before'], '6h');
  });

  testWidgets('a finding next to a deployment says so and keeps its severity', (
    tester,
  ) async {
    final (sections, _) = sectionsAnswering(
      (_) => (
        200,
        {
          ...detail('a'),
          'deployments': [
            {
              'service': 'shop',
              'namespace': '',
              'environment': 'prod',
              'version': '1.5.0',
              'previous_version': '1.4.0',
              'at': '2026-12-01T10:00:00Z',
            },
          ],
        },
      ),
    );
    await show(
      tester,
      SecurityFindingScreen(
        session: SessionController(store: MemoryTokenStore()),
        sections: sections,
        id: 'a',
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('During a deployment'), findsOneWidget);
    expect(find.text('High'), findsOneWidget);
    expect(find.textContaining('shop 1.4.0 → 1.5.0'), findsOneWidget);
  });

  testWidgets('a route names the security messages it matches', (tester) async {
    late L l;
    await show(
      tester,
      Builder(
        builder: (context) {
          l = L.of(context);
          return const SizedBox();
        },
      ),
      locale: 'tr',
    );
    await tester.pumpAndSettle();
    final match = AlertRouteMatch.fromJson(const {
      'rule_types': ['security_finding', 'security_digest', 'metric_threshold'],
    });
    expect(
      describeMatch(l, match),
      contains('Güvenlik bulgusu, Güvenlik özeti, Metrik eşiği'),
    );
  });

  Map<String, Object?> block(
    String id, {
    String? endedAt,
    String kind = 'pfsense',
    String state = 'applied',
    String error = '',
  }) => {
    'id': id,
    'address': '203.0.113.77',
    'reason': 'Tries passwords',
    'finding_id': '',
    'finding_title': '',
    'created_by_email': 'ada@example.com',
    'created_at': '2027-01-01T10:00:00Z',
    'expires_at': '2027-01-02T10:00:00Z',
    'ended_at': endedAt,
    'end_reason': endedAt == null ? '' : 'expired',
    'ended_by_email': '',
    'firewalls': [
      {
        'firewall_id': 'f1',
        'name': 'Edge',
        'kind': kind,
        'state': state,
        'changed_at': '2027-01-01T10:00:00Z',
        'error': error,
      },
    ],
  };

  testWidgets('a block is shown with its state and ended from the phone', (
    tester,
  ) async {
    var blocks = [
      block('b1'),
      block(
        'b2',
        endedAt: '2027-01-01T11:00:00Z',
        kind: 'feed',
        state: 'removing',
        error: 'not fetched',
      ),
    ];
    final (sections, requests) = sectionsAnswering((r) {
      if (r.method == 'POST') {
        blocks = [];
        return (200, block('b1', endedAt: '2027-01-01T12:00:00Z'));
      }
      if (r.url.path.endsWith('/blocks')) {
        return (
          200,
          {'blocks': blocks, 'total': blocks.length, 'has_more': false},
        );
      }
      return (
        404,
        {
          'error': {'code': 'not_found', 'message': ''},
        },
      );
    });
    await show(tester, section(sections));
    await tester.pumpAndSettle();
    await tester.ensureVisible(find.byKey(const Key('security-tab-blocks')));
    await tester.tap(find.byKey(const Key('security-tab-blocks')));
    await tester.pumpAndSettle();
    expect(find.text('Blocked'), findsOneWidget);
    expect(find.textContaining('Blocked by ada@example.com'), findsNWidgets(2));
    await tester.scrollUntilVisible(
      find.text('not fetched'),
      100,
      scrollable: find.byType(Scrollable).last,
    );
    expect(find.text('Until the next fetch'), findsOneWidget);
    expect(find.byKey(const Key('block-end-b2')), findsNothing);

    await tester.ensureVisible(find.byKey(const Key('block-end-b1')));
    await tester.tap(find.byKey(const Key('block-end-b1')));
    await tester.pumpAndSettle();
    expect([
      for (final r in requests)
        if (r.method == 'POST') r.url.path,
    ], isEmpty);
    await tester.tap(find.text('Unblock').last);
    await tester.pumpAndSettle();
    expect(
      [
        for (final r in requests)
          if (r.method == 'POST') r.url.path,
      ],
      ['/api/v1/security/blocks/b1/unblock'],
    );
    expect(find.text('No address is blocked.'), findsOneWidget);
  });
}
