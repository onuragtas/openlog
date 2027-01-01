// Writing a custom check on a phone: a template fills the form in, the query
// is tried without a finding, and what is sent is what the web sends.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/security_checks.dart';
import 'package:openlog_mobile/src/ui/check_form_screen.dart';
import 'package:openlog_mobile/src/ui/form_parts.dart';
import 'package:openlog_mobile/src/ui/security_checks_body.dart';

import 'setup_harness.dart';

const _at = '2027-01-01T10:00:00Z';
const _pg =
    "SELECT count(*) AS n FROM app_user WHERE t > now() - interval '1 hour'";
const _mysql =
    'SELECT count(*) AS n FROM app_user WHERE t > now() - interval 1 hour';

Map<String, Object?> _state(String status) => {
  'status': status,
  'error': '',
  'error_text': null,
  'last_run_at': _at,
  'last_success_at': _at,
  'duration_ms': 12,
  'row_count': 1,
  'truncated': false,
  'value': 17,
  'rows': [
    {
      'values': ['<b>17</b>'],
    },
  ],
  'problems': <Object?>[],
  'last_line_at': null,
};

Map<String, Object?> _check({int version = 2, bool watch = false}) => {
  'id': 'balance',
  'type': watch ? 'database_watch' : 'query',
  'origin': 'console',
  'enabled': true,
  'version': version,
  'definition': {
    'name': 'Balance',
    'description': 'Kept as it is',
    'severity': 'critical',
    'remediation': 'Stop the payouts.',
    'host_id': 'h1',
    if (watch)
      'watch': {
        'engine': 'mariadb',
        'database': 'shop',
        'tables': ['public.wallet'],
        'decoy_tables': [
          {
            'name': 'old',
            'readers': ['backup@local'],
          },
        ],
        'quiet_minutes': 30,
      }
    else
      'query': {
        'kind': 'rows',
        'database': 'shop',
        'sql': 'SELECT id\nFROM wallet',
        'columns': [
          {'name': 'id', 'mask': 'partial'},
        ],
        'allowed_rows': 2,
        'interval_seconds': 600,
        'timeout_seconds': 9,
      },
  },
  'host_name': 'db-1',
  'state': _state('ok'),
  'open_findings': 0,
  'created_by_email': '',
  'updated_by_email': '',
  'created_at': _at,
  'updated_at': _at,
};

void main() {
  late int polls;

  SetupServer serve({bool elevated = true}) {
    polls = 0;
    return SetupServer(elevated: elevated, (r) {
      final path = r.url.path.replaceFirst('/api/v1/', '');
      return switch ((r.method, path)) {
        ('GET', 'security/checks/hosts') => (
          200,
          {
            'hosts': [
              {
                'host_id': 'h1',
                'host_name': 'db-1',
                'agent_version': '',
                'last_seen_at': _at,
                'online': true,
                'databases': [
                  for (final (name, engine, sql) in const [
                    ('shop', 'postgresql', true),
                    ('legacy', 'mysql', true),
                    ('closed', 'postgresql', false),
                  ])
                    {
                      'name': name,
                      'engine': engine,
                      'remote_sql': sql,
                      'values': 'shown',
                    },
                ],
              },
            ],
          },
        ),
        ('GET', 'security/checks/templates') => (
          200,
          {
            'templates': [
              {
                'id': 'burst',
                'name': {'en': 'Burst of sign-ups', 'tr': 'Kayıt patlaması'},
                'description': {'en': 'Many more', 'tr': 'Çok daha fazla'},
                'severity': 'medium',
                'kind': 'number',
                'columns': [
                  {'name': 'n'},
                ],
                'operator': '>=',
                'threshold': 200,
                'interval_seconds': 600,
                'sql': {'postgresql': _pg, 'mysql': _mysql},
              },
            ],
          },
        ),
        ('GET', 'hosts') => (200, {'hosts': <Object?>[], 'total': 0}),
        ('POST', 'security/checks/tests') => (
          202,
          {
            'id': 't1',
            'status': 'queued',
            'created_at': _at,
            'columns': <Object?>[],
          },
        ),
        ('GET', 'security/checks/tests/t1') => (
          200,
          {
            'id': 't1',
            'status': polls++ == 0 ? 'running' : 'done',
            'created_at': _at,
            'columns': [
              {'name': 'n'},
            ],
            if (polls > 1) 'result': _state('violated'),
          },
        ),
        ('GET', 'security/checks/balance') => (
          200,
          {
            ..._check(),
            'versions': [
              for (final v in [2, 1])
                {
                  'version': v,
                  'definition': _check()['definition'],
                  'restored_from': null,
                  'created_by_email': 'ada@example.com',
                  'created_at': _at,
                },
            ],
            'runs': <Object?>[],
          },
        ),
        ('POST' || 'PUT', _) => (200, <String, Object?>{}),
        _ => null,
      };
    });
  }

  QueryFormScreen form(SetupServer s, {SecurityCheck? check}) =>
      QueryFormScreen(session: s.session, client: s.client, check: check);

  Future<void> choose(WidgetTester tester, String label, String option) async {
    final field = find.ancestor(
      of: find.text(label),
      matching: find.byWidgetPredicate((w) => w is ChoiceField),
    );
    await tester.ensureVisible(field);
    await tester.tap(field);
    await tester.pumpAndSettle();
    await tester.tap(find.text(option).last);
    await tester.pumpAndSettle();
  }

  String sql(WidgetTester tester) => tester
      .widget<EditableText>(
        find.descendant(
          of: find.byKey(const Key('check-sql')),
          matching: find.byType(EditableText),
        ),
      )
      .controller
      .text;

  testWidgets('a template fills in, and follows the database', (tester) async {
    final s = serve(elevated: false);
    await showSetup(tester, s, form(s));
    await choose(tester, 'Start from a template', 'Burst of sign-ups');
    expect(sql(tester), _pg);
    await choose(tester, 'Database', 'db-1 · legacy');
    expect(sql(tester), _mysql);
    await tapAndBeAsked(tester, 'check-save');
    await confirmPassword(tester);
    final sent = s.bodyOf('POST security/checks');
    expect(sent['id'], 'burst-of-sign-ups');
    expect(sent['definition'], {
      'name': 'Burst of sign-ups',
      'description': 'Many more',
      'severity': 'medium',
      'remediation': '',
      'host_id': 'h1',
      'query': {
        'kind': 'number',
        'database': 'legacy',
        'sql': _mysql,
        'columns': [
          {'name': 'n', 'mask': ''},
        ],
        'interval_seconds': 600,
        'timeout_seconds': 5,
        'operator': '>=',
        'threshold': 200,
      },
    });
  });

  testWidgets('a query of their own is not written over', (tester) async {
    final s = serve();
    await showSetup(tester, s, form(s));
    await choose(tester, 'Start from a template', 'Burst of sign-ups');
    await type(tester, 'check-sql', 'SELECT 1 AS n');
    await choose(tester, 'Database', 'db-1 · legacy');
    expect(sql(tester), 'SELECT 1 AS n');
  });

  testWidgets('the query field has several lines and corrects nothing', (
    tester,
  ) async {
    final s = serve();
    await showSetup(tester, s, form(s));
    final field = tester.widget<EditableText>(
      find.descendant(
        of: find.byKey(const Key('check-sql')),
        matching: find.byType(EditableText),
      ),
    );
    expect(field.keyboardType, TextInputType.multiline);
    expect(field.autocorrect, isFalse);
    expect(field.enableSuggestions, isFalse);
    expect(field.smartQuotesType, SmartQuotesType.disabled);
    expect(field.smartDashesType, SmartDashesType.disabled);
    expect(field.textCapitalization, TextCapitalization.none);
  });

  testWidgets('a test shows its rows as text and saves nothing', (
    tester,
  ) async {
    final s = serve();
    await showSetup(
      tester,
      s,
      form(s, check: SecurityCheck.fromJson(_check())),
    );
    await tapKey(tester, 'check-test');
    await tester.pump(const Duration(seconds: 2));
    await tester.pumpAndSettle(const Duration(seconds: 1));
    expect(find.byKey(const Key('check-test-result')), findsOneWidget);
    expect(find.text('<b>17</b>'), findsOneWidget);
    expect(s.changes, ['POST security/checks/tests']);
    // A change of the query takes the result away: it is of another query.
    await type(tester, 'check-sql', 'SELECT 2');
    expect(find.byKey(const Key('check-test-result')), findsNothing);
  });

  testWidgets('changing one keeps what the form does not show', (tester) async {
    final s = serve();
    await showSetup(
      tester,
      s,
      form(s, check: SecurityCheck.fromJson(_check())),
    );
    expect(find.byKey(const Key('check-id')), findsNothing);
    await tapKey(tester, 'check-column-add');
    await type(tester, 'check-column-1', 'owner');
    await tapKey(tester, 'check-column-remove-0');
    await tapKey(tester, 'check-save');
    expect(s.bodyOf('PUT security/checks/balance'), {
      'version': 2,
      'definition': {
        'name': 'Balance',
        'description': 'Kept as it is',
        'severity': 'critical',
        'remediation': 'Stop the payouts.',
        'host_id': 'h1',
        'query': {
          'kind': 'rows',
          'database': 'shop',
          'sql': 'SELECT id\nFROM wallet',
          'columns': [
            {'name': 'owner', 'mask': ''},
          ],
          'interval_seconds': 600,
          'timeout_seconds': 9,
          'allowed_rows': 2,
        },
      },
    });
  });

  testWidgets('a watch is read into the form and sent back', (tester) async {
    final s = serve();
    await showSetup(
      tester,
      s,
      WatchFormScreen(
        session: s.session,
        client: s.client,
        check: SecurityCheck.fromJson(_check(watch: true)),
      ),
    );
    await type(tester, 'watch-writers', 'shop_app@192.0.2.10\n\n ops@local ');
    await tapKey(tester, 'check-save');
    final definition =
        s.bodyOf('PUT security/checks/balance')['definition']!
            as Map<String, Object?>;
    expect(definition['watch'], {
      'engine': 'mariadb',
      'database': 'shop',
      'container': '',
      'inspect': '',
      'quiet_minutes': 30,
      'tables': ['public.wallet'],
      'writers': ['shop_app@192.0.2.10', 'ops@local'],
      'clients': <Object?>[],
      'decoy_roles': <Object?>[],
      'decoy_tables': [
        {
          'name': 'old',
          'readers': ['backup@local'],
        },
      ],
    });
  });

  testWidgets('an old version is restored after a question', (tester) async {
    final s = serve();
    await showSetup(
      tester,
      s,
      SecurityCheckScreen(
        controller: SecurityCheckController(s.client, 'balance'),
        name: 'Balance',
        baseUrl: '',
        mayRestore: true,
      ),
    );
    await tapKey(tester, 'check-version-2');
    expect(find.byKey(const Key('check-restore-2')), findsNothing);
    await tapKey(tester, 'check-version-1');
    await tapKey(tester, 'check-restore-1');
    expect(s.changes, isEmpty);
    await tapKey(tester, 'security-confirm');
    expect(s.bodyOf('POST security/checks/balance/restore'), {'version': 1});
  });

  testWidgets('the forms fit on the smallest phone in Turkish', (tester) async {
    for (final watch in [false, true]) {
      final s = serve();
      await showSetup(
        tester,
        s,
        locale: 'tr',
        watch
            ? WatchFormScreen(session: s.session, client: s.client)
            : form(s, check: SecurityCheck.fromJson(_check())),
      );
      tester.view.physicalSize = const Size(320 * 2, 568 * 2);
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      await tester.pumpWidget(const SizedBox());
    }
  });
}
