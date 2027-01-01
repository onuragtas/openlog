// Importing expected logins, and how severe an event has to be to be sent at
// once: nothing is stored before the lines were shown, and the settings that
// are not on the phone stay as they are.
import 'dart:convert';

import 'package:file_selector/file_selector.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/security_setup.dart';
import 'package:openlog_mobile/src/ui/expected_import_screen.dart';
import 'package:openlog_mobile/src/ui/finding_settings_screen.dart';

import 'setup_harness.dart';

const _line = 'ada, 192.0.2.0/24, web-1';

void main() {
  SetupServer serve() => SetupServer((r) {
    final body = jsonDecode(r.body) as Map<String, Object?>;
    final text = body['text']! as String;
    final bad = text.contains('nonsense');
    final saved = body['dry_run'] == false && !bad;
    return (
      200,
      {
        'entries': [
          if (!bad && !text.startsWith('#'))
            {
              'kind': 'ssh_login',
              'host_id': 'h1',
              'host_name': 'web-1',
              'user': 'ada',
              'network': '192.0.2.0/24',
              'target_user': '',
              'command': '',
            },
        ],
        'errors': [
          if (bad) {'line': 2, 'message': '<b>not a network</b>'},
        ],
        'saved': saved,
        'closed_findings': 0,
      },
    );
  });

  Future<void> open(
    WidgetTester tester,
    SetupServer s, {
    XFile? file,
    String locale = 'en',
  }) => showSetup(
    tester,
    s,
    locale: locale,
    ExpectedImportScreen(
      session: s.session,
      client: s.client,
      pickFile: () async => file,
    ),
  );

  testWidgets('the lines are shown before they are saved', (tester) async {
    final s = serve();
    await open(tester, s);
    await type(tester, 'import-text', _line);
    FilledButton send() => tester.widget(find.byKey(const Key('import-send')));
    expect(send().onPressed, isNull); // the reason is missing
    await type(tester, 'import-reason', 'office');
    await tapKey(tester, 'import-send');
    expect(s.bodyOf('POST security/expected/import'), {
      'text': _line,
      'reason': 'office',
      'dry_run': true,
    });
    expect(find.text('1 entry will be saved:'), findsOneWidget);
    expect(find.text('ada @ 192.0.2.0/24 · web-1'), findsOneWidget);

    // Other lines are looked at again first.
    await type(tester, 'import-text', '$_line\n');
    expect(find.byKey(const Key('import-preview')), findsNothing);
    await tapKey(tester, 'import-send');
    expect(s.bodyOf('POST security/expected/import')['dry_run'], true);

    await tapKey(tester, 'import-send');
    expect(s.bodyOf('POST security/expected/import')['dry_run'], false);
    expect(s.changes, hasLength(3));
  });

  testWidgets('a line that cannot be used is named, and nothing saved', (
    tester,
  ) async {
    final s = serve();
    await open(tester, s);
    await type(tester, 'import-text', '$_line\nnonsense');
    await type(tester, 'import-reason', 'office');
    await tapKey(tester, 'import-send');
    expect(find.textContaining('1 line cannot be used.'), findsOneWidget);
    expect(find.textContaining('Line 2: <b>not a network</b>'), findsOneWidget);
    await tapKey(tester, 'import-send'); // still only asks
    expect(s.bodyOf('POST security/expected/import')['dry_run'], true);
  });

  testWidgets('the lines can come from a file', (tester) async {
    final s = serve();
    await open(
      tester,
      s,
      file: XFile.fromData(utf8.encode('# nobody'), name: 'logins.csv'),
    );
    await tapKey(tester, 'import-file');
    await type(tester, 'import-reason', 'office');
    await tapKey(tester, 'import-send');
    expect(s.bodyOf('POST security/expected/import')['text'], '# nobody');
    expect(find.text('There is no line to import.'), findsOneWidget);
  });

  testWidgets('the import fits on the smallest phone in Turkish', (
    tester,
  ) async {
    final s = serve();
    await open(tester, s, locale: 'tr');
    await type(tester, 'import-text', _line);
    await type(tester, 'import-reason', 'ofis');
    await tapKey(tester, 'import-send');
    expect(find.text('1 kayıt kaydedilecek:'), findsOneWidget);
    tester.view.physicalSize = const Size(320 * 2, 568 * 2);
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);
  });

  Map<String, Object?> settings({String? from = 'high', int hour = 8}) => {
    'fix_days': {'critical': 2, 'high': 7, 'medium': 30, 'low': 90},
    'channel_ids': ['c1', 'deleted'],
    'digest_enabled': true,
    'digest_hour': hour,
    'digest_timezone': 'Europe/Istanbul',
    'notify_severity': ?from,
  };

  for (final (locale, title, medium) in const [
    ('en', 'Sent at once', 'Critical, high and medium'),
    ('tr', 'Hemen gönderilenler', 'Kritik, yüksek ve orta'),
  ]) {
    testWidgets('only the severity is changed, in $locale', (tester) async {
      var reads = 0;
      final s = SetupServer((r) {
        if (r.url.path.endsWith('/channels')) {
          return (
            200,
            {
              'channels': [
                {
                  'id': 'c1',
                  'name': 'On call',
                  'type': 'email',
                  'enabled': true,
                  'config': <String, Object?>{},
                  'secret_hints': <String, Object?>{},
                  'created_by_email': '',
                  'created_at': '2027-01-01T10:00:00Z',
                  'updated_at': '2027-01-01T10:00:00Z',
                },
              ],
              'secrets_configured': true,
            },
          );
        }
        // Somebody moves the digest on the web while the page is open.
        return (200, settings(hour: r.method == 'GET' && reads++ == 0 ? 8 : 9));
      });
      await showSetup(
        tester,
        s,
        locale: locale,
        FindingSettingsScreen(
          session: s.session,
          controller: FindingSettingsController(s.client),
        ),
      );
      expect(find.text(title), findsWidgets);
      await tester.tap(find.byKey(const Key('settings-notify')));
      await tester.pumpAndSettle();
      await tester.tap(find.text(medium).last);
      await tester.pumpAndSettle();
      await tapKey(tester, 'settings-save');
      expect(s.bodyOf('PUT security/settings'), {
        ...settings(from: 'medium', hour: 9),
        'channel_ids': ['c1'],
      });
    });
  }

  testWidgets('what an older server does not know is not shown and not sent', (
    tester,
  ) async {
    final s = SetupServer(
      (r) => r.url.path.endsWith('/channels')
          ? (200, {'channels': <Object?>[], 'secrets_configured': true})
          : (200, settings(from: null)),
    );
    await showSetup(
      tester,
      s,
      FindingSettingsScreen(
        session: s.session,
        controller: FindingSettingsController(s.client),
      ),
    );
    for (final key in ['notify', 'daily', 'language', 'decoys', 'keep']) {
      expect(find.byKey(Key('settings-$key')), findsNothing);
    }
    await type(tester, 'settings-fix-high', '5');
    await tapKey(tester, 'settings-save');
    expect(s.bodyOf('PUT security/settings'), {
      ...settings(from: null),
      'channel_ids': <Object?>[],
      'fix_days': {
        ...settings()['fix_days']! as Map<String, Object?>,
        'high': 5,
      },
    });
  });
}
