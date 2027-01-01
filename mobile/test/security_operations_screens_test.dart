// Coverage, changes that weaken the protection, exceptions by pattern, known
// ports, the kept log lines and the import on a phone
// (docs/contracts/security-operations.md, D-185).
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/security_operations.dart';
import 'package:openlog_mobile/src/security_setup.dart';
import 'package:openlog_mobile/src/ui/exception_patterns_screen.dart';
import 'package:openlog_mobile/src/ui/finding_settings_screen.dart';
import 'package:openlog_mobile/src/ui/known_ports_screen.dart';
import 'package:openlog_mobile/src/ui/security_coverage_body.dart';
import 'package:openlog_mobile/src/ui/security_import_screen.dart';
import 'package:openlog_mobile/src/ui/security_log_body.dart';

import 'setup_harness.dart';

const _at = '2027-01-01T10:00:00Z';

Map<String, Object?> _area(
  String id,
  String state, [
  String reason = '',
  int on = 0,
  int total = 0,
  bool optional = false,
]) => {
  'id': id,
  'state': state,
  'reason': reason,
  'on': on,
  'total': total,
  'optional': optional,
};

Map<String, Object?> _host(String id, {required bool seen}) => {
  'host_id': id,
  'host_name': id,
  'sensor': seen ? 'ok' : 'none',
  'system_log': seen,
  'files': seen,
  'processes': seen,
  'connections': seen,
  'learning': false,
  'decoy_files': false,
  'missing': seen ? 0 : 5,
};

Map<String, Object?> _coverage({bool channel = false}) => {
  'areas': [
    _area(
      'channels',
      channel ? 'on' : 'waiting',
      channel ? '' : 'no_channel',
      channel ? 1 : 0,
    ),
    _area('connections', 'off', 'switched_off'),
    _area('decoy_ssh', 'waiting', 'not_set', 0, 0, true),
    _area('newer_area', 'waiting', 'newer_reason', 0, 0, true),
    _area('ports', 'on', '', 2, 2),
  ],
  'hosts': [_host('worker-1', seen: false), _host('web-1', seen: true)],
  'techniques': [
    {
      'id': 'T1110',
      'name': 'Brute Force',
      'tactics': ['credential_access'],
      'state': 'on',
      'rules': ['openlog.x'],
    },
  ],
  'rules': [
    {
      'id': 'openlog.x',
      'title': 'A rule',
      'severity': 'high',
      'state': 'waiting',
      'reason': 'no_data',
      'tags': <Object?>[],
    },
  ],
  'evaluated_at': _at,
};

Map<String, Object?> _change(
  String id,
  String kind,
  String name, {
  bool undo = true,
  String email = 'ada@example.com',
  String key = '',
  int told = 2,
}) => {
  'id': id,
  'at': _at,
  'kind': kind,
  'target': '',
  'name': name,
  'actor_email': email,
  'actor_api_key_name': key,
  'actor_ip': '192.0.2.14',
  'can_undo': undo,
  'told_channels': told,
  'undone_at': null,
  'undone_by_email': '',
};

Map<String, Object?> _port(String id, String host, int port, String state) => {
  'id': id,
  'host_id': host,
  'host_name': host,
  'protocol': 'tcp',
  'port': port,
  'program': '/usr/sbin/nginx',
  'state': state,
  'first_seen_at': _at,
  'last_seen_at': _at,
  'decided_by_email': '',
  'note': '',
};

final _learning = {
  'rules': <Object?>[],
  'hosts': [
    {'host_id': 'h1', 'host_name': 'web-1', 'rules': <Object?>[]},
  ],
  'immediate': <Object?>[],
  'hosts_without_log': <Object?>[],
};

/// Scrolls to [key] first: a list does not build what is far away.
Future<void> _reach(WidgetTester tester, String key) async {
  await tester.scrollUntilVisible(
    find.byKey(Key(key)),
    300,
    scrollable: find.byType(Scrollable).first,
  );
  await tester.pumpAndSettle();
}

void main() {
  Future<(List<String>, List<Uri>)> showCoverage(
    WidgetTester tester, {
    bool channel = false,
    String locale = 'en',
  }) async {
    final tabs = <String>[];
    final links = <Uri>[];
    final s = SetupServer(
      (r) => r.url.path.endsWith('/coverage')
          ? (200, _coverage(channel: channel))
          : null,
    );
    await showSetup(
      tester,
      s,
      locale: locale,
      Scaffold(
        body: SecurityCoverageBody(
          session: s.session,
          sections: Sections(client: s.client),
          active: true,
          onTab: tabs.add,
          openLink: (u) async {
            links.add(u);
            return true;
          },
        ),
      ),
    );
    return (tabs, links);
  }

  for (final (locale, warning, hint) in [
    (
      'en',
      'Nobody is told when something is found',
      '1 host sends no system log. Nobody sees logins, sudo or new accounts there.',
    ),
    (
      'tr',
      'Bir şey bulunursa kimsenin haberi olmuyor',
      "1 host sistem logu göndermiyor. Oradaki girişleri, sudo'yu ve yeni hesapları kimse görmüyor.",
    ),
  ]) {
    testWidgets('coverage warns when nobody is told ($locale)', (tester) async {
      final (tabs, links) = await showCoverage(tester, locale: locale);
      expect(tester.takeException(), isNull);
      expect(find.text(warning), findsOneWidget);
      await tapKey(tester, 'coverage-add-channel');
      expect(links.single.toString(), endsWith('/alerts/channels'));
      await _reach(tester, 'coverage-open-connections');
      await tapKey(tester, 'coverage-open-connections');
      expect(tabs, ['outbound']);
      // One this app does not know is shown by its own word.
      await _reach(tester, 'coverage-area-newer_area');
      expect(find.text('newer_reason'), findsOneWidget);
      await _reach(tester, 'coverage-silent-hosts');
      expect(find.text(hint), findsOneWidget);
      expect(find.text(systemLogCommand), findsOneWidget);
    });
  }

  testWidgets('no warning when a channel gets the messages', (tester) async {
    await showCoverage(tester, channel: true);
    expect(find.byKey(const Key('coverage-no-channel')), findsNothing);
    expect(find.byKey(const Key('coverage-area-connections')), findsOneWidget);
  });

  testWidgets('a change says who made it, and is undone', (tester) async {
    final s = SetupServer(
      (r) => r.method == 'GET'
          ? (
              200,
              {
                'changes': [
                  _change('c1', 'rule_off', 'custom.own'),
                  _change(
                    'c2',
                    'threshold_raised',
                    'critical',
                    undo: false,
                    email: '',
                    key: 'terraform',
                    told: 0,
                  ),
                ],
                'total': 2,
                'has_more': false,
              },
            )
          : (200, _change('c1', 'rule_off', 'custom.own')),
      elevated: true,
    );
    await showSetup(
      tester,
      s,
      ProtectionChangesScreen(
        session: s.session,
        controller: SecurityProtectionController(s.client),
        ruleTitles: const {'custom.own': 'My rule'},
      ),
    );
    expect(find.text('Rule switched off'), findsOneWidget);
    expect(find.text('My rule'), findsOneWidget);
    expect(find.textContaining('ada@example.com · 192.0.2.14'), findsOneWidget);
    expect(find.textContaining('terraform'), findsOneWidget);
    expect(find.text('Nobody was told.'), findsOneWidget);
    expect(find.byKey(const Key('protection-undo-c2')), findsNothing);
    await tapKey(tester, 'protection-undo-c1');
    await tester.tap(find.text('Yes, restore it'));
    await tester.pumpAndSettle();
    expect(s.changes, ['POST security/protection/changes/c1/undo']);
  });

  testWidgets('an exception shows what it would accept first', (tester) async {
    final s = SetupServer(
      (r) => switch (r.url.path.split('/').last) {
        'preview' => (
          200,
          {
            'findings': 2,
            'examples': ['<b>one</b>'],
          },
        ),
        'members' => (
          200,
          {
            'members': [
              {
                'user_id': 'u1',
                'email': 'ada@example.com',
                'name': 'Ada',
                'role': 'admin',
                'joined_at': _at,
                'last_login_at': null,
                'two_factor_enabled': false,
              },
            ],
          },
        ),
        'learning' => (200, _learning),
        'exception-patterns' => (201, {'accepted': 2}),
        _ => null,
      },
      elevated: true,
    );
    await showSetup(
      tester,
      s,
      Builder(
        builder: (context) => TextButton(
          key: const Key('open'),
          onPressed: () =>
              openPatternForm(context, s.session, Sections(client: s.client)),
          child: const Text('open'),
        ),
      ),
    );
    await tapKey(tester, 'open');
    await type(tester, 'pattern-rule', 'openlog.sudo-*');
    await tester.pumpAndSettle(const Duration(milliseconds: 500));
    expect(
      find.text('2 open findings would be accepted.\n• <b>one</b>'),
      findsOneWidget,
    );
    expect(find.byKey(const Key('pattern-wide')), findsOneWidget);
    FilledButton save() => tester.widget(find.byKey(const Key('pattern-save')));
    expect(save().onPressed, isNull);
    await type(tester, 'pattern-reason', 'CI does this');
    await tapKey(tester, 'pattern-days-30');
    await tapKey(tester, 'pattern-save');
    final sent = s.bodyOf('POST security/exception-patterns');
    expect(sent['rule_id'], 'openlog.sudo-*');
    expect(sent['host_id'], '');
    expect(sent['owner_user_id'], 'u1');
    expect(sent['reason'], 'CI does this');
    final days = DateTime.parse(
      sent['expires_at']! as String,
    ).difference(DateTime.now()).inDays;
    expect(days, inInclusiveRange(29, 30));
  });

  testWidgets('a learned port becomes an expected one', (tester) async {
    final s = SetupServer(
      (r) => r.method == 'GET'
          ? (
              200,
              {
                'ports': [
                  _port('p1', '', 9100, 'expected'),
                  _port('p2', 'h1', 0, 'learned'),
                ],
                'total': 2,
                'has_more': false,
              },
            )
          : r.method == 'DELETE'
          ? (204, null)
          : (201, _port('p3', '', 0, 'expected')),
      elevated: true,
    );
    await showSetup(
      tester,
      s,
      KnownPortsScreen(
        session: s.session,
        client: s.client,
        learning: SecurityLearning.fromJson(_learning),
      ),
    );
    expect(find.text('tcp > 32767'), findsOneWidget);
    expect(find.byKey(const Key('port-expect-p1')), findsNothing);
    await tapKey(tester, 'port-expect-p2');
    await tapKey(tester, 'port-save');
    expect(s.bodyOf('POST security/ports'), {
      'host_id': 'h1',
      'protocol': 'tcp',
      'port': 0,
      'program': '/usr/sbin/nginx',
      'note': '',
    });
    await tapKey(tester, 'port-remove-p1');
    expect(find.text('Remove; hosts that learned it keep it'), findsOneWidget);
    await tester.tap(find.widgetWithText(FilledButton, 'Remove'));
    await tester.pumpAndSettle();
    expect(s.changes.last, 'DELETE security/ports/p1');
  });

  testWidgets('a further page of the log keeps the end of the first', (
    tester,
  ) async {
    final s = SetupServer((r) {
      if (r.url.path.endsWith('/learning')) return (200, _learning);
      final offset = int.parse(r.url.queryParameters['offset']!);
      return (
        200,
        {
          'lines': [
            for (var i = 0; i < (offset == 0 ? 50 : 3); i++)
              {
                'at': _at,
                'host_id': 'h1',
                'host_name': 'web-1',
                'program': 'sshd',
                'text': 'Accepted <b>${offset + i}</b>',
              },
          ],
          'has_more': offset == 0,
          'keep_days': 90,
          'to': '2027-01-01T10:00:01Z',
        },
      );
    });
    final sections = Sections(client: s.client);
    await showSetup(
      tester,
      s,
      Scaffold(
        body: SecurityLogBody(
          session: s.session,
          sections: sections,
          active: true,
        ),
      ),
    );
    expect(find.textContaining('Kept for 90 days'), findsOneWidget);
    expect(find.text('Accepted <b>0</b>'), findsOneWidget);
    await sections.securityLog.loadMore();
    await tester.pumpAndSettle();
    final asked = [
      for (final r in s.requests)
        if (r.url.path.endsWith('/log')) r.url.queryParameters,
    ];
    expect(asked.first.containsKey('to'), isFalse);
    expect(asked.last['offset'], '50');
    expect(asked.last['to'], '2027-01-01T10:00:01.000Z');
    expect(sections.securityLog.items, hasLength(53));
  });

  testWidgets('an import is shown before it is saved', (tester) async {
    final s = SetupServer((r) {
      final body = jsonDecode(r.body) as Map<String, Object?>;
      return (
        200,
        {
          'added': {'ports': 1, 'notes': 0},
          'problems': [
            {'list': 'ports', 'index': 1, 'problem': 'no host is called nope'},
          ],
          'accepted_findings': 0,
          'saved': body['dry_run'] == false,
        },
      );
    }, elevated: true);
    await showSetup(
      tester,
      s,
      SecurityImportScreen(session: s.session, client: s.client),
    );
    await type(tester, 'security-import-text', '{');
    expect(find.text('This is not valid JSON.'), findsOneWidget);
    await type(
      tester,
      'security-import-text',
      '{"format":"openlog-security-import","version":1}',
    );
    await tapKey(tester, 'security-import-send');
    expect(s.bodyOf('POST security/import')['dry_run'], true);
    expect(find.textContaining('Nothing is saved yet'), findsOneWidget);
    expect(
      find.textContaining('Expected ports, entry 2: no host is called nope'),
      findsOneWidget,
    );
    await tapKey(tester, 'security-import-send');
    expect(s.bodyOf('POST security/import')['dry_run'], false);
  });

  testWidgets('the new settings are saved, the others stay', (tester) async {
    final stored = {
      'fix_days': {'critical': 1, 'high': 7, 'medium': 30, 'low': 90},
      'channel_ids': <Object?>[],
      'digest_enabled': true,
      'digest_hour': 8,
      'digest_timezone': 'UTC',
      'digest_daily': false,
      'decoy_users': <Object?>[],
      'language': '',
      'log_keep_days': 90,
      'notify_severity': 'high',
    };
    final s = SetupServer(
      (r) => r.url.path.endsWith('/channels')
          ? (200, {'channels': <Object?>[], 'secrets_configured': true})
          : (200, stored),
    );
    await showSetup(
      tester,
      s,
      FindingSettingsScreen(
        session: s.session,
        controller: FindingSettingsController(s.client),
      ),
    );
    await _reach(tester, 'settings-daily');
    await tapKey(tester, 'settings-daily');
    await _reach(tester, 'settings-decoys');
    await type(tester, 'settings-decoys', 'svc-old, svc-archive');
    await _reach(tester, 'settings-keep');
    await type(tester, 'settings-keep', '5');
    await _reach(tester, 'settings-save');
    FilledButton save() =>
        tester.widget(find.byKey(const Key('settings-save')));
    expect(save().onPressed, isNull); // fewer days than the server takes
    await _reach(tester, 'settings-save');
    await type(tester, 'settings-keep', '120');
    await tapKey(tester, 'settings-save');
    expect(s.bodyOf('PUT security/settings'), {
      ...stored,
      'digest_daily': true,
      'decoy_users': ['svc-old', 'svc-archive'],
      'log_keep_days': 120,
    });
  });
}
