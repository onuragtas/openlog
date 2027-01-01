// The Settings tab of the security section, and two of its pages: the lookup
// of addresses and the Telegram accounts. And what the other tabs gained: a
// block by hand, and a DMARC report from a file.
import 'package:file_selector/file_selector.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/security_setup.dart';
import 'package:openlog_mobile/src/ui/address_settings_screen.dart';
import 'package:openlog_mobile/src/ui/block_form_screen.dart';
import 'package:openlog_mobile/src/ui/security_blocks_body.dart';
import 'package:openlog_mobile/src/ui/security_dmarc_body.dart';
import 'package:openlog_mobile/src/ui/security_settings_body.dart';
import 'package:openlog_mobile/src/ui/telegram_links_screen.dart';

import 'setup_harness.dart';

const _at = '2027-01-01T10:00:00Z';

Map<String, Object?> _addresses({bool key = false, bool lookups = true}) => {
  'lookups': lookups,
  'lookups_allowed': true,
  'secrets_configured': true,
  'abuseipdb': {
    'key_set': key,
    'key_set_at': key ? _at : null,
    'key_set_by_email': key ? 'ada@example.com' : '',
    'key_unreadable': false,
    'used_today': 2,
    'error': '',
  },
  'lists': [
    {
      'list': 'tor-exits',
      'name': 'Tor Project',
      'kind': 'tor',
      'enabled': true,
      'home': 'https://www.torproject.org',
      'licence': 'CC0',
      'entries': 1200,
      'synced_at': _at,
      'error': '',
    },
  ],
};

Map<String, Object?> _link(String user, {bool mine = false, String at = _at}) =>
    {
      'user_id': user,
      'email': '$user@example.com',
      'telegram_name': '@$user',
      'linked_at': at,
      'allowed': true,
      'mine': mine,
    };

void main() {
  Sections sections(SetupServer s) {
    final x = Sections(client: s.client);
    addTearDown(x.dispose);
    return x;
  }

  for (final operator in [false, true]) {
    testWidgets('the tab lists the pages, operator: $operator', (tester) async {
      final s = SetupServer(
        (r) => r.url.path.endsWith('/operator/me')
            ? (
                200,
                {
                  'operator': false,
                  'saas_mode': true,
                  'scanner_permission': operator,
                },
              )
            : null,
      );
      await showSetup(
        tester,
        s,
        Scaffold(
          body: SecuritySettingsBody(
            session: s.session,
            sections: sections(s),
            active: true,
          ),
        ),
      );
      for (final page in [
        'firewalls',
        'scanner',
        'review',
        'notes',
        'addresses',
        'telegram',
      ]) {
        expect(find.byKey(Key('security-settings-$page')), findsOneWidget);
      }
      expect(
        find.byKey(const Key('security-settings-scanner-permission')),
        operator ? findsOneWidget : findsNothing,
      );
      // An older server has none of it, and the page says so.
      await tapKey(tester, 'security-settings-firewalls');
      expect(find.byKey(const Key('not-offered')), findsOneWidget);
    });
  }

  testWidgets('the key of AbuseIPDB goes in, and is removed on purpose', (
    tester,
  ) async {
    final s = SetupServer((r) => (200, _addresses(key: true)));
    await showSetup(
      tester,
      s,
      AddressSettingsScreen(
        session: s.session,
        controller: AddressSettingsController(s.client),
      ),
    );
    expect(find.textContaining('1200 entries'), findsOneWidget);
    await type(tester, 'address-key', 'abuse-key');
    await tapKey(tester, 'address-save');
    expect(s.bodyOf('PUT security/addresses'), {
      'lookups': true,
      'abuseipdb_key': 'abuse-key',
    });
    await tapKey(tester, 'address-save');
    expect(s.bodyOf('PUT security/addresses'), {'lookups': true});
    await tapKey(tester, 'address-key-remove');
    await tapKey(tester, 'address-save');
    await tapKey(tester, 'security-confirm');
    expect(s.bodyOf('PUT security/addresses')['abuseipdb_key'], '');
  });

  testWidgets('a Telegram account is linked with a code to copy', (
    tester,
  ) async {
    final calls = <MethodCall>[];
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      const MethodChannel('openlog/secrets'),
      (call) async {
        calls.add(call);
        return null;
      },
    );
    var linked = false;
    final s = SetupServer(elevated: true, (r) {
      if (r.method == 'POST') {
        return (
          201,
          {
            'command': '/link ABCD-EFGH',
            'expires_at': DateTime.now()
                .toUtc()
                .add(const Duration(minutes: 10))
                .toIso8601String(),
          },
        );
      }
      if (r.method == 'DELETE') return (204, null);
      return (
        200,
        {
          'channels': [
            {
              'id': 'c1',
              'name': 'On call',
              'bot': 'acme_bot',
              'listening': true,
              'last_poll_at': _at,
              'error': '',
              'ignored': 1,
            },
          ],
          'links': [_link('grace'), if (linked) _link('ada', mine: true)],
        },
      );
    });
    await showSetup(
      tester,
      s,
      TelegramLinksScreen(
        session: s.session,
        controller: TelegramLinksController(s.client),
      ),
    );
    await tapKey(tester, 'telegram-link');
    expect(find.text('/link ABCD-EFGH'), findsOneWidget);
    expect(find.textContaining('@acme_bot, in a private chat'), findsOneWidget);
    expect(find.byKey(const Key('telegram-open')), findsOneWidget);
    await tapKey(tester, 'once-copy');
    // As a secret, and not through the ordinary clipboard.
    expect(calls.last.method, 'copy');
    expect(calls.last.arguments, '/link ABCD-EFGH');

    linked = true;
    await tester.pump(const Duration(seconds: 3));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('telegram-done')), findsOneWidget);
    expect(find.text('/link ABCD-EFGH'), findsNothing);

    await tapKey(tester, 'telegram-unlink-grace');
    expect(s.changes, hasLength(1));
    await tapKey(tester, 'security-confirm');
    expect(s.changes.last, 'DELETE security/telegram/links/grace');
  });

  for (final (locale, words) in const [
    ('en', 'Another program reads this bot too.'),
    ('tr', 'Bu botu başka bir program da okuyor.'),
  ]) {
    testWidgets('a bot that another program reads, in $locale', (tester) async {
      const raw = 'another program reads the updates of this bot';
      Map<String, Object?> channel(String id, String error) => {
        'id': id,
        'name': 'Channel $id',
        'bot': '',
        'listening': error.isEmpty,
        'last_poll_at': null,
        'error': error,
        'ignored': 0,
      };
      final s = SetupServer(
        elevated: true,
        (r) => (
          200,
          {
            'channels': [
              channel('c1', '$raw: stop it'),
              channel('c2', 'bad token'),
            ],
            'links': <Object?>[],
          },
        ),
      );
      await showSetup(
        tester,
        s,
        locale: locale,
        TelegramLinksScreen(
          session: s.session,
          controller: TelegramLinksController(s.client),
        ),
      );
      expect(find.textContaining(words), findsOneWidget);
      expect(find.textContaining(raw), findsNothing);
      expect(find.textContaining('@BotFather'), findsOneWidget);
      for (final i in [1, 2, 3]) {
        expect(find.byKey(Key('telegram-own-bot-$i')), findsOneWidget);
      }
      // Any other error stays as the server says it.
      expect(find.text('bad token'), findsOneWidget);
      FilledButton link() =>
          tester.widget(find.byKey(const Key('telegram-link')));
      expect(link().onPressed, isNull);

      // Only that channel cannot be linked.
      await tester.tap(find.text('Channel c1').last);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Channel c2').last);
      await tester.pumpAndSettle();
      expect(link().onPressed, isNotNull);
    });
  }

  testWidgets('an address is blocked by hand from the list of blocks', (
    tester,
  ) async {
    final s = SetupServer(
      (r) => r.url.path.endsWith('/blocks')
          ? (200, {'blocks': <Object?>[], 'total': 0, 'has_more': false})
          : null,
    );
    await showSetup(
      tester,
      s,
      Scaffold(
        body: SecurityBlocksBody(
          session: s.session,
          sections: sections(s),
          active: true,
        ),
      ),
    );
    await tapKey(tester, 'security-block-new');
    expect(find.byType(BlockFormScreen), findsOneWidget);
  });

  group('a DMARC report', () {
    Future<SetupServer> open(WidgetTester tester, XFile? file) async {
      final s = SetupServer(
        (r) => r.method == 'POST'
            ? (
                200,
                {
                  'mails': 1,
                  'added': 1,
                  'duplicate': 0,
                  'old': 0,
                  'no_report': 0,
                  'full': 0,
                  'unproven': 0,
                  'unproven_domains': <Object?>[],
                },
              )
            : (
                200,
                {
                  'min_messages': 10,
                  'mailbox': null,
                  'secrets_configured': true,
                  'domains': <Object?>[],
                },
              ),
      );
      await showSetup(
        tester,
        s,
        Scaffold(
          body: SecurityDmarcBody(
            session: s.session,
            sections: sections(s),
            active: true,
            pickFile: () async => file,
          ),
        ),
      );
      await tapKey(tester, 'dmarc-upload');
      return s;
    }

    testWidgets('is sent as it is', (tester) async {
      final bytes = Uint8List.fromList([0x1f, 0x8b, 0, 255]);
      final s = await open(tester, XFile.fromData(bytes, name: 'r.xml.gz'));
      final sent = s.requests.singleWhere((r) => r.method == 'POST');
      expect(sent.url.path, '/api/v1/security/dmarc/reports');
      expect(sent.bodyBytes, bytes);
      expect(sent.headers['content-type'], 'application/octet-stream');
      expect(find.byKey(const Key('dmarc-upload-result')), findsOneWidget);
    });

    testWidgets('that is too large is not sent', (tester) async {
      final s = await open(
        tester,
        XFile.fromData(Uint8List((16 << 20) + 1), name: 'big.xml'),
      );
      expect(s.changes, isEmpty);
      expect(find.text('The file is larger than 16 MB.'), findsOneWidget);
    });

    testWidgets('that was not picked changes nothing', (tester) async {
      final s = await open(tester, null);
      expect(s.changes, isEmpty);
    });
  });

  testWidgets('the pages fit on the smallest phone in Turkish', (tester) async {
    final s = SetupServer((r) => (200, _addresses(key: true)));
    await showSetup(
      tester,
      s,
      locale: 'tr',
      AddressSettingsScreen(
        session: s.session,
        controller: AddressSettingsController(s.client),
      ),
    );
    tester.view.physicalSize = const Size(320 * 2, 568 * 2);
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);
  });
}
