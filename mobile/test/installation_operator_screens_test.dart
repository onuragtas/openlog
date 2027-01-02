// What owners and operators do about an installation from a phone: disk
// levels, query limits, plans, deletions, exports, support access, the status
// page and source maps.
import 'dart:convert';
import 'dart:io';

import 'package:file_selector/file_selector.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/files.dart';
import 'package:openlog_mobile/src/keys.dart';
import 'package:openlog_mobile/src/ui/data_exports_screen.dart';
import 'package:openlog_mobile/src/ui/org_admin_screen.dart';
import 'package:openlog_mobile/src/ui/source_maps_tab.dart';
import 'package:openlog_mobile/src/ui/status_incidents_screen.dart';
import 'package:openlog_mobile/src/ui/storage_tab.dart';
import 'package:openlog_mobile/src/ui/support_access_card.dart';
import 'package:openlog_mobile/src/ui/usage_tab.dart';
import 'package:openlog_mobile/src/usage.dart';

import 'installation_data.dart';
import 'setup_harness.dart';
import 'usage_test.dart' show overview;

const _at = '2027-01-01T09:00:00Z';

const _levels = {
  'warn_percent': 80,
  'high_percent': 90,
  'hysteresis': 5,
  'shed_enabled': false,
  'shed_start_percent': 90,
  'shed_stop_percent': 85,
  'shed_min_partitions': 3,
  'shed_max_drops_per_run': 20,
};

Map<String, Object?> _disk({bool may = true, bool configured = false}) => {
  'checked_at': _at,
  'disks': [
    {
      'host': 'ch-1',
      'disk': 'default',
      'free_bytes': 10,
      'total_bytes': 100,
      'used_percent': 90.0,
      'broken': false,
      'level': 90,
    },
  ],
  'worst': null,
  'defaults': _levels,
  'configured': !configured
      ? null
      : {
          for (final k in _levels.keys) k: null,
          'warn_percent': 70,
          'updated_at': _at,
          'updated_by': 'ada@example.com',
        },
  'effective': {..._levels, if (configured) 'warn_percent': 70},
  'can_manage': may,
  'interval_seconds': 300,
};

const _values = {
  'max_memory_usage': 1073741824,
  'max_rows_to_read': 0,
  'max_bytes_to_read': 0,
};

Map<String, Object?> _limits({bool may = true, int? memory}) => {
  'defaults': _values,
  'plan': {for (final k in _values.keys) k: 0},
  'organization': memory == null
      ? null
      : {
          'max_memory_usage': memory,
          'max_rows_to_read': null,
          'max_bytes_to_read': null,
          'updated_at': _at,
          'updated_by': 'ada@example.com',
        },
  'environment': null,
  'effective': _values,
  'sources': {for (final k in _values.keys) k: 'default'},
  'can_manage': may,
  'refresh_seconds': 30,
};

Map<String, Object?> _saas({String? until, bool may = true}) => {
  'saas_mode': true,
  'suspended': false,
  'trial': {
    'plan_id': 'pro',
    'plan_name': 'Pro',
    'ends_at': _at,
    'fallback_plan_id': 'free',
  },
  'support_access': until == null ? null : {'until': until, 'granted_at': _at},
  'support_session': null,
  'can_manage_support_access': may,
};

Map<String, Object?> _export(String id, {String status = 'completed'}) => {
  'id': id,
  'kind': 'organization',
  'status': status,
  'signals': ['logs'],
  'from': _at,
  'to': _at,
  'requested_by': 'ada@example.com',
  'size_bytes': 2048,
  'telemetry_rows': 3,
  'truncated': true,
  'error': status == 'failed' ? 'no space' : '',
  'created_at': _at,
  'started_at': _at,
  'completed_at': _at,
  'expires_at': '2099-01-01T00:00:00Z',
  'download_available': status == 'completed',
};

Map<String, Object?> _incident(String id, {String status = 'identified'}) => {
  'id': id,
  'kind': 'incident',
  'title': 'Delayed logs in the processing of some organizations',
  'status': status,
  'impact': 'major',
  'components': ['processing', 'query_api'],
  'starts_at': _at,
  'ends_at': null,
  'created_at': _at,
  'updated_at': _at,
  'updates': [
    {
      'id': 1,
      'status': 'identified',
      'message': 'A queue is full.',
      'created_at': _at,
    },
  ],
};

Map<String, Object?> _plan() => {
  'organization': {'id': 'o9', 'name': 'Shop', 'tenant_id': 'shop'},
  'plan_id': 'free',
  'assigned': true,
  'overrides': {'hosts': 50},
  'billing': {'provider': '', 'customer_id': '', 'subscription_id': ''},
  'note': 'asked by mail',
  'updated_at': _at,
  'updated_by': 'ada@example.com',
  'effective': overview()['plan'],
};

Map<String, Object?> _deletion({String status = 'scheduled'}) => {
  'id': 'd1',
  'organization_id': 'o9',
  'organization_name': 'Shop',
  'tenant_id': 'shop',
  'status': status,
  'initiator': 'operator',
  'reason': 'phishing',
  'requested_by_email': 'ada@example.com',
  'requested_at': _at,
  'purge_after': _at,
  'cancelled_at': null,
  'started_at': null,
  'completed_at': null,
  'cancellable': status == 'scheduled',
  'certificate_id': null,
};

(int, Object?) _gone(String message) =>
    (404, SetupServer.error('not_found', message));

void main() {
  Widget body(Widget child) => Scaffold(body: child);

  group('storage', () {
    Future<(SetupServer, StorageController)> open(
      WidgetTester tester, {
      bool may = true,
      bool configured = false,
    }) async {
      final s = SetupServer(
        (r) => r.url.path.contains('/storage/disk')
            ? (200, _disk(may: may, configured: configured))
            : null,
        elevated: true,
      );
      final c = StorageController(s.client);
      addTearDown(c.dispose);
      await c.load();
      await showSetup(
        tester,
        s,
        body(StorageTab(session: s.session, controller: c)),
      );
      return (s, c);
    }

    testWidgets('who may not change the levels is told where', (tester) async {
      await open(tester, may: false);
      expect(find.byKey(const Key('disk-change')), findsNothing);
      await fitsOnAPhone(tester);
    });

    testWidgets('checks the order of the levels and sends null for empty', (
      tester,
    ) async {
      final (s, _) = await open(tester);
      await tapKey(tester, 'disk-change');
      await fitsOnAPhone(tester);
      await type(tester, 'disk-warn_percent', '95');
      expect(find.textContaining('has to stay below'), findsOneWidget);
      await tapKey(tester, 'edit-save');
      expect(s.changes, isEmpty);
      await type(tester, 'disk-warn_percent', '75');
      await type(tester, 'disk-shed_start_percent', '85');
      expect(
        find.textContaining('cannot start below the critical level (90%)'),
        findsOneWidget,
      );
      await type(tester, 'disk-shed_start_percent', '');
      await tapKey(tester, 'edit-save');
      expect(s.bodyOf('PUT storage/disk/settings'), {
        for (final k in _levels.keys) k: null,
        'warn_percent': 75,
      });
    });

    testWidgets('deleting telemetry is switched on only when confirmed', (
      tester,
    ) async {
      final (s, _) = await open(tester);
      await tapKey(tester, 'disk-change');
      await tapKey(tester, 'disk-shed');
      await tapKey(tester, 'edit-save');
      expect(s.changes, isEmpty);
      await tapKey(tester, 'confirm-action');
      expect(s.bodyOf('PUT storage/disk/settings')['shed_enabled'], isTrue);
    });

    testWidgets('goes back to the built-in levels', (tester) async {
      final (s, _) = await open(tester, configured: true);
      await tapKey(tester, 'disk-change');
      await tapKey(tester, 'disk-reset');
      await tapKey(tester, 'confirm-action');
      expect(s.changes, ['DELETE storage/disk/settings']);
      expect(find.byKey(const Key('disk-change')), findsOneWidget);
    });
  });

  group('usage', () {
    Future<(SetupServer, SavedFiles)> open(
      WidgetTester tester, {
      Map<String, Object?>? limits,
    }) async {
      final period = overview()['period'];
      final s = SetupServer((r) {
        final path = r.url.path.replaceFirst('/api/v1/', '');
        return switch (path) {
          'usage' => (200, {...overview(), 'can_manage_plan': true}),
          'usage/daily' => (200, {'period': period, 'days': <Object>[]}),
          'usage/top' => (
            200,
            {'period': period, 'by': 'service', 'entries': <Object>[]},
          ),
          'usage/status' => (
            200,
            {
              'level': 'ok',
              'ingest_blocked': false,
              'saas_mode': false,
              'metrics': <Object>[],
            },
          ),
          'usage/query-limits' => (
            200,
            r.method == 'GET' ? limits ?? _limits() : _limits(),
          ),
          'usage/export' => (200, {'format': r.url.queryParameters['format']}),
          'orgs/current/saas' => (200, _saas()),
          _ => null,
        };
      }, elevated: true);
      final saved = SavedFiles();
      final c = UsageController(s.client);
      final d = UsageDetailController(s.client);
      addTearDown(c.dispose);
      addTearDown(d.dispose);
      await c.load();
      await d.load();
      await showSetup(
        tester,
        s,
        body(
          UsageTab(
            session: s.session,
            controller: c,
            detail: d,
            save: saved.save,
          ),
        ),
      );
      return (s, saved);
    }

    testWidgets('is saved as a file, and a trial is announced', (tester) async {
      final (s, saved) = await open(tester);
      expect(find.textContaining('Your Pro trial ends'), findsOneWidget);
      expect(find.byKey(const Key('usage-plan')), findsOneWidget);
      await tapKey(tester, 'usage-export-csv');
      expect(saved.files, {
        'openlog-usage-resoft-current.csv': '{"format":"csv"}',
      });
      expect(s.requests.last.url.queryParameters, {
        'period': 'current',
        'format': 'csv',
      });
      await fitsOnAPhone(tester);
    });

    testWidgets('limits: a number of 0 or more, or inherited', (tester) async {
      final (s, _) = await open(tester, limits: _limits(memory: 5));
      await tapKey(tester, 'limits-change');
      await fitsOnAPhone(tester);
      await type(tester, 'limits-rows', '-1');
      await tapKey(tester, 'edit-save');
      expect(s.changes, isEmpty);
      await type(tester, 'limits-rows', '1000');
      await type(tester, 'limits-memory', '');
      await tapKey(tester, 'edit-save');
      expect(s.bodyOf('PUT usage/query-limits'), {
        'max_memory_usage': null,
        'max_rows_to_read': 1000,
        'max_bytes_to_read': null,
      });
      await tapKey(tester, 'limits-change');
      expect(find.byKey(const Key('limits-reset')), findsNothing);
    });

    testWidgets('limits that others set are only shown', (tester) async {
      await open(tester, limits: _limits(may: false));
      expect(find.byKey(const Key('limits-change')), findsNothing);
      expect(find.textContaining('Only organization owners'), findsOneWidget);
    });

    test('offers this month, the last and the four before', () {
      expect(usagePeriodOptions(DateTime.utc(2027, 1, 2)), [
        'current',
        'previous',
        '2026-11',
        '2026-10',
        '2026-09',
        '2026-08',
      ]);
    });
  });

  group('exports', () {
    testWidgets('are asked for and saved on the phone', (tester) async {
      final s = SetupServer(
        (r) => switch ('${r.method} ${r.url.path}') {
          'GET /api/v1/data-exports' => (
            200,
            {
              'exports': [_export('e1'), _export('e2', status: 'failed')],
            },
          ),
          'POST /api/v1/data-exports' => (202, <String, Object?>{}),
          'GET /api/v1/data-exports/e1/download' => (200, {'zip': true}),
          _ => null,
        },
        elevated: true,
      );
      beOwner(s);
      final saved = SavedFiles();
      await showSetup(
        tester,
        s,
        DataExportsScreen(
          session: s.session,
          client: s.client,
          save: saved.save,
        ),
      );
      expect(find.text('no space'), findsOneWidget);
      expect(find.byKey(const Key('export-download-e2')), findsNothing);
      await tapKey(tester, 'export-request');
      expect(s.bodyOf('POST data-exports'), {'signals': <Object>[]});
      await tapKey(tester, 'export-metrics');
      await tapKey(tester, 'export-logs');
      await fitsOnAPhone(tester);
      await tapKey(tester, 'export-request');
      final sent = s.bodyOf('POST data-exports');
      expect(sent['signals'], ['logs', 'metrics']);
      expect(
        DateTime.parse(
          sent['to']! as String,
        ).difference(DateTime.parse(sent['from']! as String)).inHours,
        24,
      );
      await tapKey(tester, 'export-download-e1');
      expect(saved.files, {'openlog-export-e1.zip': '{"zip":true}'});
    });

    testWidgets('that are switched off say so', (tester) async {
      final s = SetupServer((_) => null);
      await showSetup(
        tester,
        s,
        DataExportsScreen(session: s.session, client: s.client),
      );
      expect(find.textContaining('switched off'), findsOneWidget);
    });
  });

  testWidgets('support may look for a time, until it is ended', (tester) async {
    String? until;
    final s = SetupServer(
      (r) => r.url.path.contains('/orgs/current/s')
          ? (200, _saas(until: until))
          : null,
      elevated: true,
    );
    await showSetup(
      tester,
      s,
      body(
        ListView(
          children: [SupportAccessCard(session: s.session, client: s.client)],
        ),
      ),
    );
    until = '2099-01-01T00:00:00Z';
    await tapKey(tester, 'support-24h');
    expect(s.bodyOf('PUT orgs/current/support-access'), {'duration': '24h'});
    await fitsOnAPhone(tester);
    until = null;
    await tapKey(tester, 'support-end');
    await tapKey(tester, 'confirm-action');
    expect(s.changes.last, 'DELETE orgs/current/support-access');
    expect(find.byKey(const Key('support-end')), findsNothing);
  });

  group('an organization', () {
    Future<SetupServer> open(
      WidgetTester tester, {
      List<Object> deletions = const [],
    }) async {
      final s = SetupServer(
        (r) => switch ('${r.method} ${r.url.path}') {
          'GET /api/v1/admin/orgs/o9/plan' ||
          'PUT /api/v1/admin/orgs/o9/plan' => (200, _plan()),
          'GET /api/v1/plans' => (
            200,
            {
              'default': 'free',
              'plans': [
                overview()['plan'],
                {...overview()['plan']! as Map, 'id': 'pro', 'name': 'Pro'},
              ],
            },
          ),
          'GET /api/v1/admin/org-deletions' => (200, {'deletions': deletions}),
          'GET /api/v1/admin/deletion-certificates' => (
            200,
            {
              'certificates': [
                {
                  'id': 'cert-1',
                  'subject_type': 'organization',
                  'subject_hash': 'x',
                  'initiator': 'owner',
                  'requested_at': _at,
                  'grace_ended_at': null,
                  'started_at': _at,
                  'completed_at': _at,
                  'postgres_rows': {'users': 2, 'keys': 3},
                  'clickhouse_rows': {'logs': 7},
                  'verified': true,
                },
              ],
            },
          ),
          'POST /api/v1/admin/orgs/o9/deletion' ||
          'POST /api/v1/admin/org-deletions/d1/cancel' => (
            200,
            <String, Object?>{},
          ),
          _ => null,
        },
        elevated: true,
      );
      await showSetup(
        tester,
        s,
        body(
          ListView(
            children: [
              OrgAdminSections(
                session: s.session,
                client: s.client,
                orgId: 'o9',
                tenantId: 'shop',
                name: 'Shop',
              ),
            ],
          ),
        ),
      );
      return s;
    }

    testWidgets('gets a plan; what is no JSON is not sent', (tester) async {
      final s = await open(tester);
      await fitsOnAPhone(tester);
      await tapKey(tester, 'org-plan-change');
      await fitsOnAPhone(tester);
      await type(tester, 'plan-overrides', '[1]');
      await tapKey(tester, 'edit-save');
      expect(s.changes, isEmpty);
      await type(tester, 'plan-overrides', '{"hosts": 60}');
      await tapKey(tester, 'edit-save');
      expect(s.bodyOf('PUT admin/orgs/o9/plan'), {
        'plan_id': 'free',
        'overrides': {'hosts': 60},
        'note': 'asked by mail',
      });
    });

    testWidgets('is deleted with a reason, at once only by its tenant id', (
      tester,
    ) async {
      final s = await open(tester);
      expect(find.textContaining('5 PostgreSQL rows'), findsOneWidget);
      expect(
        s.requests
            .firstWhere((r) => r.url.path.endsWith('certificates'))
            .url
            .queryParameters['subject_hash'],
        // printf shop | sha256sum
        subjectHash('shop'),
      );
      await tapKey(tester, 'org-delete');
      await type(tester, 'org-delete-reason', 'no');
      await tapKey(tester, 'edit-save');
      expect(find.byKey(const Key('confirm-action')), findsNothing);
      await type(tester, 'org-delete-reason', 'phishing');
      await tapKey(tester, 'org-delete-immediate');
      await fitsOnAPhone(tester);
      await type(tester, 'org-delete-confirm', 'sho');
      await tapKey(tester, 'edit-save');
      expect(find.byKey(const Key('confirm-action')), findsNothing);
      await type(tester, 'org-delete-confirm', 'shop');
      await tapKey(tester, 'edit-save');
      await tapKey(tester, 'confirm-action');
      expect(s.bodyOf('POST admin/orgs/o9/deletion'), {
        'reason': 'phishing',
        'immediate': true,
      });
    });

    testWidgets('keeps, when its deletion is cancelled', (tester) async {
      final s = await open(tester, deletions: [_deletion()]);
      expect(find.byKey(const Key('org-delete')), findsNothing);
      await fitsOnAPhone(tester);
      await tapKey(tester, 'org-deletion-cancel');
      await tapKey(tester, 'confirm-action');
      expect(s.changes, ['POST admin/org-deletions/d1/cancel']);
    });

    test('is found by the SHA-256 of its tenant id', () {
      expect(
        subjectHash('abc'),
        'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad',
      );
    });
  });

  group('the status page', () {
    Future<SetupServer> open(WidgetTester tester) async {
      final s = SetupServer(
        (r) => r.url.path.contains('/admin/status/incidents')
            ? (
                200,
                {
                  'incidents': [
                    _incident('i1'),
                    _incident('i2', status: 'resolved'),
                  ],
                  'components': <Object>[],
                },
              )
            : null,
        elevated: true,
      );
      await showSetup(
        tester,
        s,
        StatusIncidentsScreen(session: s.session, client: s.client),
      );
      return s;
    }

    testWidgets('announces maintenance', (tester) async {
      final s = await open(tester);
      await fitsOnAPhone(tester);
      await tapKey(tester, 'incident-new');
      await fitsOnAPhone(tester);
      await tester.tap(find.byKey(const Key('incident-kind')));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Maintenance').last);
      await tester.pumpAndSettle();
      await tapKey(tester, 'edit-save');
      expect(s.changes, isEmpty, reason: 'a title is needed');
      await type(tester, 'incident-title', 'New disks');
      await tapKey(tester, 'incident-component-query_api');
      await tapKey(tester, 'incident-component-ingest');
      await tapKey(tester, 'edit-save');
      expect(s.bodyOf('POST admin/status/incidents'), {
        'kind': 'maintenance',
        'title': 'New disks',
        'status': 'scheduled',
        'impact': 'minor',
        'components': ['ingest', 'query_api'],
      });
    });

    testWidgets('follows an incident up, and takes one away', (tester) async {
      final s = await open(tester);
      expect(find.byKey(const Key('incident-update-i2')), findsNothing);
      await tapKey(tester, 'incident-update-i1');
      await fitsOnAPhone(tester);
      await type(tester, 'update-message', 'It is over.');
      await tapKey(tester, 'edit-save');
      expect(s.bodyOf('POST admin/status/incidents/i1/updates'), {
        'status': 'identified',
        'message': 'It is over.',
      });
      await tapKey(tester, 'incident-delete-i2');
      await tapKey(tester, 'confirm-action');
      expect(s.changes.last, 'DELETE admin/status/incidents/i2');
    });
  });

  testWidgets('a source map is stored for the script it belongs to', (
    tester,
  ) async {
    final s = SetupServer(
      (r) => r.method == 'GET'
          ? (200, {'source_maps': <Object>[]})
          : (201, <String, Object?>{}),
      elevated: true,
    );
    final c = SourceMapsController(s.client);
    addTearDown(c.dispose);
    await showSetup(
      tester,
      s,
      body(
        SourceMapsTab(
          session: s.session,
          controller: c,
          pickFile: () async => XFile.fromData(
            utf8.encode('{"version":3}'),
            path: '/tmp/main.3f2a.js.map',
          ),
        ),
      ),
    );
    await fitsOnAPhone(tester);
    await type(tester, 'source-map-app', 'shop-web');
    await tapKey(tester, 'source-map-pick');
    expect(find.text('Stored for main.3f2a.js'), findsOneWidget);
    await tapKey(tester, 'source-map-upload');
    final sent = s.requests.firstWhere((r) => r.method == 'POST');
    expect(sent.url.queryParameters, {
      'app': 'shop-web',
      'script': 'main.3f2a.js',
    });
    expect(sent.body, '{"version":3}');
    expect(find.text('No file picked'), findsOneWidget);
    expect(scriptOfMap(r'C:\x\a.js?v=1'), 'a.js');
  });

  group('saving a file', () {
    const channel = MethodChannel('openlog/files');
    final messenger =
        TestWidgetsFlutterBinding.ensureInitialized().defaultBinaryMessenger;
    tearDown(() => messenger.setMockMethodCallHandler(channel, null));

    test('hands it to the system and keeps no copy', () async {
      late String path;
      messenger.setMockMethodCallHandler(channel, (call) async {
        final a = call.arguments as Map;
        path = a['path'] as String;
        expect(path, endsWith('/a.txt'));
        expect(File(path).readAsStringSync(), 'hush');
        return true;
      });
      final r = await saveFile(
        'a.txt',
        'text/plain',
        (out) async => out.add(utf8.encode('hush')),
      );
      expect(r, SaveResult.saved);
      expect(File(path).existsSync(), isFalse);
    });

    test('says when it was not saved, and never asks without one', () async {
      messenger.setMockMethodCallHandler(channel, (_) async => false);
      expect(await saveFile('a', 'x/y', (_) async {}), SaveResult.cancelled);
      var asked = false;
      messenger.setMockMethodCallHandler(channel, (_) async => asked = true);
      final s = SetupServer((_) => _gone('not found'));
      await expectLater(
        saveFile('a', 'x/y', (out) => s.client.downloadExport('e', out)),
        throwsA(isA<ApiException>()),
      );
      expect(asked, isFalse);
    });

    test('a phone without room is not a crash', () async {
      final s = SetupServer((_) => (200, {'a': 1}));
      final r = await saveFile(
        'a',
        'x/y',
        (_) => s.client.downloadExport('e', _FullPhone()),
      );
      expect(r, SaveResult.failed);
    });
  });
}

class _FullPhone implements Sink<List<int>> {
  @override
  void add(List<int> data) => throw const FileSystemException('no space');

  @override
  void close() {}
}
