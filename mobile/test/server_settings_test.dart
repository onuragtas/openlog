// The settings of the server from a phone: what is shown, what is sent, and
// that a backup key is not used before the person has it.
import 'dart:convert';

import 'package:file_selector/file_selector.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/account.dart';
import 'package:openlog_mobile/src/audit.dart';
import 'package:openlog_mobile/src/detail.dart';
import 'package:openlog_mobile/src/installation.dart';
import 'package:openlog_mobile/src/keys.dart';
import 'package:openlog_mobile/src/members.dart';
import 'package:openlog_mobile/src/sampling.dart';
import 'package:openlog_mobile/src/sso.dart';
import 'package:openlog_mobile/src/status.dart';
import 'package:openlog_mobile/src/usage.dart';
import 'package:openlog_mobile/src/version.dart';
import 'package:openlog_mobile/src/ui/backup_encryption_screen.dart';
import 'package:openlog_mobile/src/ui/server_forms.dart';
import 'package:openlog_mobile/src/ui/server_tab.dart';
import 'package:openlog_mobile/src/ui/settings_screen.dart';

import 'installation_data.dart';
import 'setup_harness.dart';

const _patch = 'PATCH installation/settings';
const _private = 'AGE-SECRET-KEY-1QQPRIVATE';
const _keyFile = '# public key: age1new\n$_private\n';

void main() {
  SetupServer serve(
    Map<String, Object?> Function() now, {
    bool operator = false,
    bool? stepUp = true,
    bool elevated = true,
  }) => SetupServer(
    (r) => switch ('${r.method} ${r.url.path}') {
      'GET /api/v1/installation/settings' ||
      'PATCH /api/v1/installation/settings' => (200, now()),
      'POST /api/v1/installation/heartbeat/test' => (
        200,
        {'ok': true, 'error': '', 'problem': 'disk full'},
      ),
      'POST /api/v1/installation/backup/key' => (
        200,
        {
          'public_key': 'age1new',
          'private_key': _private,
          'key_file': _keyFile,
        },
      ),
      'POST /api/v1/installation/backup/run' ||
      'POST /api/v1/installation/backup/test' => (202, <String, Object?>{}),
      'GET /api/v1/operator/me' => (
        200,
        {'operator': operator, 'saas_mode': false},
      ),
      _ => null,
    },
    elevated: elevated,
    stepUp: stepUp,
  );

  Future<InstallationController> open(
    WidgetTester tester,
    SetupServer s, {
    Widget Function(InstallationController)? page,
    String locale = 'en',
  }) async {
    final c = InstallationController(s.client, poll: const Duration(days: 1));
    addTearDown(c.dispose);
    await c.refresh();
    await tester.pumpWidget(const SizedBox()); // nothing of the one before
    await showSetup(
      tester,
      s,
      page?.call(c) ??
          Scaffold(
            body: ServerTab(session: s.session, controller: c),
          ),
      locale: locale,
    );
    return c;
  }

  testWidgets('says what is wrong and fits on a phone in both languages', (
    tester,
  ) async {
    for (final locale in ['en', 'tr']) {
      await open(
        tester,
        serve(
          () => installation(
            heartbeat: {'problem': 'storage_writes: disk full'},
            backup: {
              'warning': 'never',
              'recipients': ['age1x'],
              'encryption_warning': 'The private key is on the server.',
            },
          ),
          operator: true,
        ),
        locale: locale,
      );
      expect(find.textContaining('storage_writes: disk full'), findsOneWidget);
      expect(find.text('The private key is on the server.'), findsOneWidget);
      expect(find.byKey(const Key('server-orgs')), findsOneWidget);
      await fitsOnAPhone(tester);
    }
  });

  testWidgets('who may not change it sees it without buttons', (tester) async {
    await open(tester, serve(() => installation(canManage: false)));
    expect(find.text('hc.example.com'), findsOneWidget);
    expect(find.byType(OutlinedButton), findsNothing);
  });

  testWidgets('an account without a password is told why', (tester) async {
    await open(tester, serve(installation, stepUp: false));
    expect(find.byKey(const Key('step-up-note')), findsOneWidget);
    expect(find.byType(OutlinedButton), findsNothing);
  });

  testWidgets('an older server says nothing about encryption', (tester) async {
    await open(
      tester,
      serve(
        () => installation(
          backup: {
            'recipients': null,
            'restore_test': null,
            'security_logs': null,
            'can_encrypt': null,
          },
        ),
      ),
    );
    expect(find.byKey(const Key('server-backup')), findsOneWidget);
    expect(find.byKey(const Key('server-encryption')), findsNothing);
    expect(find.byKey(const Key('backup-test')), findsNothing);
  });

  testWidgets('tests the heartbeat and asks for a backup', (tester) async {
    final s = serve(installation);
    await open(tester, s);
    await tapKey(tester, 'heartbeat-test');
    expect(find.byKey(const Key('heartbeat-answer')), findsOneWidget);
    await tapKey(tester, 'backup-run');
    await tapKey(tester, 'backup-test');
    expect(s.changes, [
      'POST installation/heartbeat/test',
      'POST installation/backup/run',
      'POST installation/backup/test',
    ]);
  });

  testWidgets('sign-up closes at once and opens only when confirmed', (
    tester,
  ) async {
    var isOpen = true;
    final s = serve(() => installation(signup: {'open': isOpen}));
    await open(tester, s);
    isOpen = false;
    await tapKey(tester, 'signup-toggle');
    expect(s.bodyOf(_patch), {'signup_open': false});
    await tapKey(tester, 'signup-toggle');
    expect(s.changes, hasLength(1));
    await tapKey(tester, 'confirm-action');
    expect(s.bodyOf(_patch), {'signup_open': true});
  });

  testWidgets('stores a heartbeat address after the password', (tester) async {
    final s = serve(installation, elevated: false);
    await open(
      tester,
      s,
      page: (c) => HeartbeatScreen(session: s.session, controller: c),
    );
    await fitsOnAPhone(tester);
    expect(find.byKey(const Key('edit-save')), findsNothing);
    await type(tester, 'heartbeat-url', ' https://hc.example.com/1 ');
    expect(find.byKey(const Key('edit-unsaved')), findsOneWidget);
    await tapAndBeAsked(tester, 'edit-save');
    await confirmPassword(tester);
    expect(s.bodyOf(_patch), {'heartbeat_url': 'https://hc.example.com/1'});
  });

  testWidgets('a value of the environment cannot be changed', (tester) async {
    final s = serve(() => installation(heartbeat: {'source': 'environment'}));
    await open(
      tester,
      s,
      page: (c) => HeartbeatScreen(session: s.session, controller: c),
    );
    expect(find.textContaining('OPENLOG_HEARTBEAT_URL'), findsOneWidget);
    expect(find.byKey(const Key('heartbeat-url')), findsNothing);
  });

  testWidgets('chooses the channels, or takes the notices over', (
    tester,
  ) async {
    final s = serve(installation);
    await open(
      tester,
      s,
      page: (c) => NoticesScreen(session: s.session, controller: c),
    );
    await fitsOnAPhone(tester);
    await tapKey(tester, 'notices-c2');
    await tapKey(tester, 'edit-save');
    expect(s.bodyOf(_patch), {
      'notices': {
        'channel_ids': ['c1', 'c2'],
      },
    });

    final other = serve(
      () => installation(
        notices: {
          'here': false,
          'organization_name': 'Other',
          'channel_ids': <String>[],
        },
      ),
    );
    await open(
      tester,
      other,
      page: (c) => NoticesScreen(
        key: const Key('other'),
        session: other.session,
        controller: c,
      ),
    );
    expect(find.text('Tell this organization instead'), findsOneWidget);
    await tapKey(tester, 'edit-save');
    expect(other.bodyOf(_patch), {
      'notices': {'channel_ids': <Object>[]},
    });
  });

  group('the backups', () {
    Widget form(SetupServer s, InstallationController c) =>
        BackupScreen(session: s.session, controller: c);

    testWidgets('leave the target out when it was not changed', (tester) async {
      final s = serve(installation);
      await open(tester, s, page: (c) => form(s, c));
      await type(tester, 'backup-keep', '0');
      expect(find.textContaining('from 1 to 365'), findsOneWidget);
      await tapKey(tester, 'edit-save');
      expect(s.changes, isEmpty);
      await type(tester, 'backup-keep', '30');
      await tapKey(tester, 'edit-save');
      expect(s.bodyOf(_patch), {
        'backup': {
          'enabled': true,
          'at': '02:30',
          'keep_days': 30,
          'restore_test': true,
          'security_logs': false,
        },
      });
    });

    testWidgets('need the secret for a new target', (tester) async {
      final s = serve(installation);
      await open(tester, s, page: (c) => form(s, c));
      await tapKey(tester, 'backup-copy');
      await type(tester, 'backup-s3-url', 'https://s3.example.com/b/');
      await type(tester, 'backup-s3-key', 'AK');
      await fitsOnAPhone(tester);
      await tapKey(tester, 'edit-save');
      expect(s.changes, isEmpty);
      await type(tester, 'backup-s3-secret', 'hush');
      await tapKey(tester, 'backup-logs');
      await tapKey(tester, 'edit-save');
      final sent = s.bodyOf(_patch)['backup']! as Map;
      expect(sent['s3'], {
        'url': 'https://s3.example.com/b/',
        'region': '',
        'access_key_id': 'AK',
        'secret_access_key': 'hush',
      });
      expect(sent['security_logs'], isTrue);
    });

    testWidgets('do not send what the environment decides', (tester) async {
      final s = serve(
        () => installation(
          backup: {
            'sources': {
              'enabled': 'environment',
              'at': 'environment',
              'keep_days': 'default',
              's3': 'environment',
              'restore_test': 'environment',
              'security_logs': 'environment',
            },
          },
        ),
      );
      await open(tester, s, page: (c) => form(s, c));
      await type(tester, 'backup-keep', '8');
      await tapKey(tester, 'edit-save');
      expect(s.bodyOf(_patch), {
        'backup': {'keep_days': 8},
      });
    });
  });

  testWidgets('the schedule of the updater; leaving with a change asks', (
    tester,
  ) async {
    final s = serve(installation);
    await open(
      tester,
      s,
      page: (c) => Builder(
        builder: (context) => TextButton(
          key: const Key('go'),
          onPressed: () => Navigator.of(context).push(
            MaterialPageRoute<void>(
              builder: (_) => UpdaterScreen(session: s.session, controller: c),
            ),
          ),
          child: const Text('go'),
        ),
      ),
    );
    await tapKey(tester, 'go');
    await fitsOnAPhone(tester);
    await type(tester, 'updater-window', 'sun 02:00-03:00');
    await tester.pageBack();
    await tester.pumpAndSettle();
    expect(find.text('Leave without saving?'), findsOneWidget);
    await tester.tap(find.text('Keep editing'));
    await tester.pumpAndSettle();
    await tapKey(tester, 'edit-save');
    expect(s.bodyOf(_patch), {
      'updater': {'interval': '', 'maintenance_window': 'sun 02:00-03:00'},
    });
    expect(find.byKey(const Key('go')), findsOneWidget);
  });

  group('encryption', () {
    Future<(SetupServer, SavedFiles)> begin(
      WidgetTester tester, {
      List<String> keys = const [],
      String? picked,
    }) async {
      final s = serve(() => installation(backup: {'recipients': keys}));
      final saved = SavedFiles();
      await open(
        tester,
        s,
        page: (c) => BackupEncryptionScreen(
          session: s.session,
          controller: c,
          save: saved.save,
          pickFile: () async => picked == null
              ? null
              : XFile.fromData(utf8.encode(picked), name: 'key.txt'),
        ),
      );
      return (s, saved);
    }

    bool usable(WidgetTester tester) =>
        tester
            .widget<FilledButton>(find.byKey(const Key('key-use')))
            .onPressed !=
        null;

    testWidgets('goes on only after the key was entered again', (tester) async {
      final (s, saved) = await begin(tester, keys: ['age1old']);
      await tapKey(tester, 'key-make');
      await fitsOnAPhone(tester);
      expect(usable(tester), isFalse);
      await tapKey(tester, 'key-save');
      expect(saved.files, {'openlog-backup-key.txt': _keyFile});
      expect(usable(tester), isFalse, reason: 'saving is not having it');
      await type(tester, 'key-entered', 'AGE-SECRET-KEY-1OTHER');
      expect(usable(tester), isFalse);
      await type(tester, 'key-entered', _private.toLowerCase());
      expect(usable(tester), isTrue);
      await tapKey(tester, 'key-use');
      expect(s.bodyOf(_patch), {
        'backup': {
          'recipients': ['age1old', 'age1new'],
        },
      });
      expect(s.requests.any((r) => r.body.contains('AGE-SECRET-KEY')), isFalse);
      expect(find.textContaining(_private), findsNothing);
    });

    testWidgets('or after the saved file was picked', (tester) async {
      await begin(tester, picked: _keyFile);
      await tapKey(tester, 'key-make');
      await tapKey(tester, 'key-pick');
      expect(usable(tester), isTrue);
    });

    testWidgets('but not with another file', (tester) async {
      await begin(tester, picked: 'a letter');
      await tapKey(tester, 'key-make');
      await tapKey(tester, 'key-pick');
      expect(usable(tester), isFalse);
      expect(find.text('This is not the private key above.'), findsOneWidget);
    });

    testWidgets('takes a key of their own, and removes one when confirmed', (
      tester,
    ) async {
      final (s, _) = await begin(tester, keys: ['age1old']);
      await tapKey(tester, 'key-own');
      await type(tester, 'key-own-value', ' age1mine ');
      await tapKey(tester, 'key-own-use');
      expect((s.bodyOf(_patch)['backup']! as Map)['recipients'], [
        'age1old',
        'age1mine',
      ]);
      await tapKey(tester, 'remove-age1old');
      expect(find.textContaining('This is the last key'), findsOneWidget);
      await tapKey(tester, 'confirm-action');
      expect((s.bodyOf(_patch)['backup']! as Map)['recipients'], isEmpty);
    });
  });

  testWidgets('the settings have the tab only where the server answers', (
    tester,
  ) async {
    Future<void> settings(SetupServer s) async {
      final c = s.client;
      await tester.pumpWidget(const SizedBox());
      await showSetup(
        tester,
        s,
        Scaffold(
          body: SettingsBody(
            session: s.session,
            sessions: SessionsController(c),
            account: AccountController(c),
            org: OrgController(c),
            privacy: PrivacyController(c),
            members: MembersController(c),
            licenseKeys: LicenseKeysController(c),
            apiKeys: ApiKeysController(c),
            browserKeys: BrowserKeysController(c),
            sourceMaps: SourceMapsController(c),
            audit: AuditController(c),
            sampling: () => SamplingController(c),
            usage: UsageController(c),
            usageDetail: UsageDetailController(c),
            storage: StorageController(c),
            versionInfo: VersionController(c),
            statusPage: StatusPageController(c),
            sso: SsoController(c),
            active: true,
          ),
        ),
      );
    }

    final tab = find.byKey(const Key('settings-tab-server'));
    await settings(SetupServer((_) => null)); // an older server
    expect(tab, findsNothing);
    await settings(serve(installation));
    await tester.ensureVisible(tab);
    await tester.tap(tab);
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('server-heartbeat')), findsOneWidget);
    await tester.pumpWidget(const SizedBox());
    expect(tester.takeException(), isNull);
  });

  test('looks again while a backup is being made', () async {
    var state = 'running';
    final s = serve(
      () => installation(
        backup: {
          'last_request': {
            'state': state,
            'message': '',
            'requested_at': '2027-01-01T09:00:00Z',
            'finished_at': null,
          },
        },
      ),
    );
    final c = InstallationController(
      s.client,
      poll: const Duration(milliseconds: 5),
    );
    await c.refresh();
    state = 'done';
    await Future<void>.delayed(const Duration(milliseconds: 60));
    expect(backupRunning(c.value!.backup.lastRequest), isFalse);
    final asked = s.requests.length;
    await Future<void>.delayed(const Duration(milliseconds: 30));
    expect(s.requests, hasLength(asked));
    c.dispose();
  });
}
