// The setup forms on a phone: small, in both languages and with larger text,
// against a server that answers what they load.
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/sections.dart';

import 'setup_harness.dart';

const at = '2027-01-01T10:00:00Z';

const slackChannel = {
  'id': 'c1',
  'name': 'Ops',
  'type': 'slack',
  'enabled': true,
  'config': <String, Object?>{},
  'secret_hints': {'url': '…/abc'},
  'created_by_email': '',
  'created_at': at,
  'updated_at': at,
  'last_delivery': null,
};

/// A server on which everything may be changed, and what every form loads.
SetupServer formServer([Handler? handler]) => SetupServer(elevated: true, (r) {
  final own = handler?.call(r);
  if (own != null) return own;
  final path = r.url.path.replaceFirst('/api/v1/', '');
  return switch ((r.method, path)) {
    ('GET', 'alerts/channels') => (
      200,
      {
        'channels': [slackChannel],
        'secrets_configured': true,
      },
    ),
    ('GET', 'alerts/rules') => (200, {'rules': <Object?>[]}),
    ('GET', 'alerts/routing-rules') => (200, {'routing_rules': <Object?>[]}),
    ('GET', 'alerts/rule-types') => (
      200,
      {
        'types': [
          {'type': 'metric_threshold', 'available': true, 'reason': ''},
          {'type': 'apm', 'available': false, 'reason': 'no spans yet'},
        ],
      },
    ),
    ('GET', 'metrics/names') => (
      200,
      {
        'names': [
          {'name': 'system.cpu.utilization', 'type': 'gauge', 'unit': '1'},
          {'name': 'system.memory.usage', 'type': 'gauge', 'unit': 'By'},
        ],
      },
    ),
    ('GET', 'slos') => (200, {'slos': <Object?>[], 'status_truncated': false}),
    ('GET', 'hosts') => (200, {'hosts': <Object?>[], 'total': 0}),
    _ => null,
  };
});

/// Shows [page] the way a phone does, and fails when anything overflows.
Future<Sections> showForm(
  WidgetTester tester,
  SetupServer server,
  Widget Function(Sections) page, {
  String locale = 'en',
  double textScale = 1,
  Role role = Role.admin,
}) async {
  tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
    const MethodChannel('openlog/secrets'),
    (call) async => call.method == 'timeZone' ? 'Europe/Istanbul' : null,
  );
  tester.view.physicalSize = const Size(390 * 2, 844 * 2);
  tester.view.devicePixelRatio = 2;
  addTearDown(tester.view.reset);
  await server.session.useServer('https://apm.example.com');
  server.session.me = Me.fromJson({...meJson(), 'role': role.wire});
  final sections = Sections(client: server.client);
  await tester.pumpWidget(
    MaterialApp(
      key: UniqueKey(), // a second form in one test starts over
      localizationsDelegates: L.localizationsDelegates,
      supportedLocales: L.supportedLocales,
      locale: Locale(locale),
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(
          context,
        ).copyWith(textScaler: TextScaler.linear(textScale)),
        child: child!,
      ),
      home: Builder(
        builder: (context) => Scaffold(
          body: TextButton(
            onPressed: () => Navigator.of(
              context,
            ).push(MaterialPageRoute<void>(builder: (_) => page(sections))),
            child: const Text('open'),
          ),
        ),
      ),
    ),
  );
  await tester.tap(find.text('open'));
  await tester.pumpAndSettle();
  return sections;
}

/// Picks [text] in the dropdown [key].
Future<void> choose(WidgetTester tester, String key, String text) async {
  await tapKey(tester, key);
  await tester.tap(find.text(text).last);
  await tester.pumpAndSettle();
}
