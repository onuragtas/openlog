// The server's own state on the storage tab: what it shows, that it is
// silent where there is nothing to show, and that it never costs the disks.
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';
import 'package:openlog_mobile/src/ui/storage_tab.dart';
import 'package:openlog_mobile/src/usage.dart';

import 'fake_server.dart';

const levels = {
  'warn_percent': 80,
  'high_percent': 90,
  'hysteresis': 5,
  'shed_enabled': false,
  'shed_start_percent': 90,
  'shed_stop_percent': 85,
  'shed_min_partitions': 3,
  'shed_max_drops_per_run': 20,
};

const disks = {
  'checked_at': '',
  'disks': <Object>[],
  'worst': null,
  'defaults': levels,
  'configured': null,
  'effective': levels,
  'can_manage': false,
  'interval_seconds': 300,
};

Map<String, Object?> server({
  String warning = '',
  Map<String, Object?> backup = const {},
}) => {
  'can_manage': false,
  'secrets_available': true,
  'signup': {'open': true, 'allowed': true},
  'heartbeat': {
    'set': true,
    'host': 'hc.example.com',
    'source': 'console',
    'checked_at': '2026-10-08T09:00:00.000000000Z',
    'last_success_at': '2026-10-08T09:00:00.000000000Z',
    'problem': 'storage_writes: disk full',
    'error': '',
  },
  'notices': {
    'organization_name': 'Resoft',
    'here': true,
    'channel_ids': <Object>[],
    'channels': <Object>[],
  },
  'backup': {
    'available': true,
    'enabled': true,
    'at': '02:30',
    'keep_days': 7,
    's3': null,
    'sources': {
      'enabled': 'default',
      'at': 'default',
      'keep_days': 'default',
      's3': 'default',
    },
    'last_success_at': null,
    'last_file': '',
    'size_bytes': 0,
    'error': '',
    'copy_last_success_at': null,
    'copy_error': '',
    'warning': warning,
    'last_request': null,
    ...backup,
  },
  'updater': null,
};

Future<StorageController> load(int status, Object? body) async {
  final fake = await FakeServer.start((req, seen) {
    if (seen.path == '/api/v1/storage/disk') {
      writeJson(req, 200, disks);
    } else {
      writeJson(req, status, body);
    }
  });
  addTearDown(fake.stop);
  final c = StorageController(
    OpenlogClient(baseUrl: fake.baseUrl)..token = 'olm_x',
  );
  addTearDown(c.dispose);
  await c.load();
  return c;
}

Future<void> show(WidgetTester tester, Map<String, Object?> body) async {
  final c = (await tester.runAsync(() => load(200, body)))!;
  await tester.pumpWidget(
    MaterialApp(
      localizationsDelegates: L.localizationsDelegates,
      supportedLocales: L.supportedLocales,
      locale: const Locale('en'),
      home: Scaffold(
        body: StorageTab(
          session: SessionController(store: MemoryTokenStore()),
          controller: c,
        ),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  // The widget binding answers every request with 400; these tests have a
  // server of their own.
  setUp(() => HttpOverrides.global = null);

  test('an older server and a refused person still see the disks', () async {
    for (final status in [404, 403]) {
      final c = await load(status, {
        'error': {'code': 'x', 'message': 'y'},
      });
      expect(c.space, isNotNull);
      expect(c.server, isNull);
      expect(c.failure, isNull, reason: 'HTTP $status is not a failure here');
    }
  });

  testWidgets('says what is wrong, and offers nothing to change', (
    tester,
  ) async {
    final c = (await tester.runAsync(
      () => load(200, server(warning: 'Last good backup: never.')),
    ))!;
    await tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: L.localizationsDelegates,
        supportedLocales: L.supportedLocales,
        locale: const Locale('en'),
        home: Scaffold(
          body: StorageTab(
            session: SessionController(store: MemoryTokenStore()),
            controller: c,
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    final card = find.byKey(const Key('server-status'));
    expect(card, findsOneWidget);
    expect(find.textContaining('hc.example.com'), findsOneWidget);
    expect(find.text('storage_writes: disk full'), findsOneWidget);
    expect(find.text('Sign-up is open to everybody.'), findsOneWidget);
    expect(find.text('Last good backup: never.'), findsOneWidget);
    expect(find.text('Told about problems of openlog: Resoft'), findsOneWidget);
    expect(
      find.descendant(of: card, matching: find.byType(ButtonStyleButton)),
      findsNothing,
    );
  });

  testWidgets('says whether the backups are encrypted and can be restored', (
    tester,
  ) async {
    await show(
      tester,
      server(
        backup: {
          'recipients': ['age1x'],
          'encryption_warning': 'The private key is on the server.',
          'restore_test': {
            'enabled': true,
            'last_success_at': null,
            'last_attempt_at': null,
            'file': 'daily-x.dump.age',
            'tables': 0,
            'rows': 0,
            'seconds': 0,
            'error': 'pg_restore exited 1',
            'warning': 'The backup could not be restored: pg_restore exited 1',
          },
          'security_logs': {
            'enabled': true,
            'last_success_at': null,
            'error': 's3 put: HTTP 403',
          },
        },
      ),
    );
    expect(find.text('The backups are encrypted.'), findsOneWidget);
    expect(find.text('The private key is on the server.'), findsOneWidget);
    expect(find.text('Last restore test: never'), findsOneWidget);
    expect(
      find.text('The backup could not be restored: pg_restore exited 1'),
      findsOneWidget,
    );
    expect(find.text('pg_restore exited 1'), findsNothing);
    expect(find.text('s3 put: HTTP 403'), findsOneWidget);
  });

  testWidgets('an older server says nothing about encryption', (tester) async {
    await show(tester, server());
    expect(find.textContaining('encrypted'), findsNothing);
    expect(find.textContaining('restore test'), findsNothing);
  });
}
