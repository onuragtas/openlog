// Machines without an agent: the rules (with the values of
// web/src/components/machines/machines.test.tsx), and the screen: what a role
// may do, what a decision asks for, and that what a machine wrote is text.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/machines.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';
import 'package:openlog_mobile/src/ui/machines_screen.dart';

Map<String, Object?> machine(
  String id,
  String address, [
  Map<String, Object?> more = const {},
]) => {
  'id': id,
  'address': address,
  'addresses': [address],
  'mac': '',
  'vendor': '',
  'name': '',
  'gateway': false,
  'ports': <Object?>[],
  'seen_by': [
    {
      'host_id': 'h1',
      'host_name': 'web-1',
      'network': '',
      'via': 'neighbor',
      'interface': 'eth0',
      'last_seen_at': '2027-01-01T10:00:00Z',
    },
  ],
  'evidence': <String, Object?>{},
  'guess': null,
  'first_seen_at': '2026-12-20T10:00:00Z',
  'last_seen_at': '2027-01-01T10:00:00Z',
  'probed_at': null,
  'state': 'new',
  'reason': '',
  'until': null,
  'decided_by_email': '',
  'decided_at': null,
  'host_id': '',
  'closed_at': null,
  ...more,
};

Map<String, Object?> page(List<Object?> machines) => {
  'machines': machines,
  'total': machines.length,
  'has_more': false,
  'by_state': {'new': 2, 'install': 0, 'not_ours': 1},
  'closed': 4,
  'discovery': {
    'alert_new': false,
    'last_run_at': '2027-01-01T10:00:00Z',
    'last_error': '',
    'reporting_hosts': 2,
    'learning_until': null,
  },
};

final _machines = [
  machine('m1', '10.0.0.50', {
    'name': 'build-7.example.com',
    'evidence': {'http_title': '<b>Build</b>'},
    'guess': {
      'system': 'linux',
      'certainty': 'likely',
      'reason': 'ssh_banner',
      'detail': 'SSH-2.0-OpenSSH_9.2p1 Debian-2',
    },
  }),
  machine('m2', '10.0.0.1', {
    'gateway': true,
    'guess': {
      'system': 'network_device',
      'certainty': 'possible',
      'reason': 'gateway',
      'detail': '',
    },
  }),
];

Future<(List<http.Request>, List<Uri>)> show(
  WidgetTester tester, {
  Role role = Role.admin,
  int status = 200,
}) async {
  final requests = <http.Request>[];
  final opened = <Uri>[];
  final sections = Sections(
    client: OpenlogClient(
      baseUrl: 'http://openlog.test',
      httpClient: MockClient((r) async {
        requests.add(r);
        final body = switch (r.url.path) {
          _ when status != 200 => {
            'error': {'code': 'not_found', 'message': 'no such endpoint'},
          },
          '/api/v1/machines' => page(_machines),
          '/api/v1/machines/without-sensor' => {
            'hosts': [
              {
                'host_id': 'h3',
                'host_name': 'worker-1',
                'last_seen_at': '2027-01-01T10:00:00Z',
              },
            ],
            'linux_hosts': 4,
          },
          _ => {'changed': 2},
        };
        return http.Response.bytes(utf8.encode(jsonEncode(body)), status);
      }),
    ),
  );
  addTearDown(sections.dispose);
  final session = SessionController(store: MemoryTokenStore())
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
  await tester.binding.setSurfaceSize(const Size(420, 2600));
  addTearDown(() => tester.binding.setSurfaceSize(null));
  await tester.pumpWidget(
    MaterialApp(
      localizationsDelegates: L.localizationsDelegates,
      supportedLocales: L.supportedLocales,
      locale: const Locale('en'),
      home: MachinesScreen(
        session: session,
        sections: sections,
        openLink: (uri) async {
          opened.add(uri);
          return true;
        },
      ),
    ),
  );
  await tester.pumpAndSettle();
  return (requests, opened);
}

void main() {
  test('the guess chooses the installation', () {
    expect(
      [
        null,
        MachineGuessSystem.linux,
        MachineGuessSystem.windows,
        MachineGuessSystem.freebsd,
        MachineGuessSystem.networkDevice,
        MachineGuessSystem.printer,
      ].map(installTarget),
      ['linux', 'linux', 'windows', null, null, null],
    );
    expect(['', 'db-1', 'db-1.example.com'].map(installName), [
      '',
      'db-1',
      'db-1',
    ]);
    expect(
      '${installUri('https://apm.resoft.org', 'linux', 'db-1.example.com')}',
      'https://apm.resoft.org/add-data/linux?hostName=db-1',
    );
    expect(
      '${installUri('https://apm.resoft.org', 'security/sensor', '')}',
      'https://apm.resoft.org/add-data/security/sensor',
    );
  });

  test('ignored until the end of a day to come', () {
    final now = DateTime(2027, 1, 10, 12);
    expect(ignoreUntil(DateTime(2027, 1, 9), now), isNull);
    expect(
      ignoreUntil(DateTime(2027, 1, 10), now),
      DateTime(2027, 1, 10, 23, 59, 59),
    );
  });

  testWidgets('shows what was seen and how sure a guess is', (tester) async {
    final (_, opened) = await show(tester);
    expect(find.text('10.0.0.50'), findsOneWidget);
    expect(find.text('Page title: <b>Build</b>'), findsOneWidget);
    expect(
      find.text('SSH says: SSH-2.0-OpenSSH_9.2p1 Debian-2'),
      findsOneWidget,
    );
    expect(find.text('Possibly Network device'), findsOneWidget);
    expect(
      find.text('There is no openlog agent for this kind of system.'),
      findsOneWidget,
    );
    expect(find.text('All 3'), findsOneWidget);
    expect(find.text('Has an agent now 4'), findsOneWidget);
    expect(
      find.text('1 of 4 Linux hosts have no security sensor'),
      findsOneWidget,
    );
    await tester.tap(find.byKey(const Key('machine-install-m1')));
    await tester.pumpAndSettle();
    expect(opened.single.path, '/add-data/linux');
    expect(opened.single.query, 'hostName=build-7');
  });

  testWidgets('asks why a machine cannot have an agent', (tester) async {
    final (requests, _) = await show(tester);
    await tester.tap(find.byKey(const Key('machine-pick-m1')));
    await tester.tap(find.byKey(const Key('machine-pick-m2')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('machine-decide')));
    await tester.pumpAndSettle();
    expect(find.text('What happens with 2 machines?'), findsWidgets);
    FilledButton apply() =>
        tester.widget<FilledButton>(find.byKey(const Key('machine-apply')));
    await tester.tap(find.byKey(const Key('machine-state-ignored')));
    await tester.pumpAndSettle();
    expect(apply().onPressed, isNull);
    await tester.tap(find.byKey(const Key('machine-state-cannot_install')));
    await tester.pumpAndSettle();
    expect(apply().onPressed, isNull);
    await tester.enterText(
      find.byKey(const Key('machine-reason')),
      'closed system',
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('machine-apply')));
    await tester.pumpAndSettle();
    final sent = requests.singleWhere((r) => r.method == 'PUT');
    expect(sent.url.path, '/api/v1/machines/state');
    expect(jsonDecode(sent.body), {
      'ids': ['m1', 'm2'],
      'state': 'cannot_install',
      'reason': 'closed system',
    });
    expect(find.byKey(const Key('machine-decide')), findsNothing);
  });

  testWidgets('switches the finding on', (tester) async {
    final (requests, _) = await show(tester);
    await tester.tap(find.byKey(const Key('machine-alerts')));
    await tester.pumpAndSettle();
    final sent = requests.singleWhere((r) => r.method == 'PUT');
    expect(sent.url.path, '/api/v1/machines/settings');
    expect(jsonDecode(sent.body), {'alert_new': true});
  });

  testWidgets('a viewer reads and does not decide', (tester) async {
    final (requests, _) = await show(tester, role: Role.viewer);
    expect(find.text('10.0.0.50'), findsOneWidget);
    expect(find.byType(Checkbox), findsNothing);
    expect(find.byKey(const Key('machine-alerts')), findsNothing);
    expect(
      requests.where((r) => r.url.path.endsWith('without-sensor')),
      isEmpty,
    );
  });

  testWidgets('an older server does not offer it', (tester) async {
    await show(tester, status: 404);
    expect(
      find.text(
        'This server does not offer this yet. It comes with a newer openlog on the server.',
      ),
      findsOneWidget,
    );
  });
}
