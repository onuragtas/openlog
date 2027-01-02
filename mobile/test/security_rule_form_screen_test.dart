// Writing a security rule on a phone: from a line of the log to what is sent, and
// what happens when something is missing. The server of these tests answers as the
// real one does, with fewer words.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/rule_form.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/ui/security_rule_form_screen.dart';
import 'package:openlog_mobile/src/ui/security_section.dart';

import 'security_pages.dart';
import 'setup_harness.dart';

const _at = '2027-01-01T10:00:00Z';
const _message = 'payment refused: order 1200 by bob';

Map<String, Object?> _line(String text, {required bool match}) => {
  'program': 'shop',
  'text': text,
  'match': match,
  'reports': match,
  'parts': [
    if (match) ...[
      {'kind': 'condition', 'name': 'message', 'start': 0, 'end': 15},
      {'kind': 'field', 'name': 'user', 'start': 31, 'end': 34},
    ],
  ],
  'rows': [
    {'group': 0, 'set': 0, 'row': 0, 'holds': match},
  ],
  'reasons': [
    if (!match)
      {
        'code': 'condition',
        'field': 'message',
        'comparison': 'contains',
        'values': ['payment refused'],
        'got': text,
      },
  ],
  'fields': {if (match) 'user': 'bob'},
  'recognised': [
    if (match) {'name': 'number', 'kind': 'number', 'start': 23, 'end': 27},
  ],
  'title': match ? 'Refused: bob' : '',
  'item': '',
  'test': {
    'expect': match ? 'match' : 'clean',
    'program': 'shop',
    'message': text,
  },
};

Map<String, Object?> _form() => emptyRuleForm().change({
  'title': 'shop: payment refused',
  'service': 'shop',
  'conditions': [
    ruleGroup('all', [
      [
        ruleRow('message', 'contains', ['payment refused']),
      ],
    ]).toJson(),
  ],
  'extract': [
    {
      'pattern': r'by (?P<user>\S+)$',
      'names': ['user'],
    },
  ],
  'finding_title': 'Refused: {user}',
  'item': '{user}',
}).toJson();

Map<String, Object?> _run({bool quiet = false}) => {
  'from': _at,
  'to': _at,
  'covered_from': _at,
  'covered_to': _at,
  'limit': '',
  'read': 9,
  'matched': quiet ? 0 : 5,
  'reported': quiet ? 0 : 5,
  'findings': quiet ? 0 : 3,
  'hosts': quiet ? 0 : 1,
  'findings_per_day': quiet ? 0 : 3,
  'verdict': quiet ? 'nothing' : 'fine',
  'notes': <Object?>[],
  'buckets': [
    {'at': _at, 'count': quiet ? 0 : 5},
  ],
  'examples': [
    if (!quiet)
      {
        ..._line(_message, match: true),
        'at': _at,
        'host_id': 'h1',
        'host_name': 'web-1',
      },
  ],
  'groups': [
    if (!quiet)
      {
        'title': 'Refused: bob',
        'item': 'bob',
        'severity': 'medium',
        'host_id': 'h1',
        'host_name': 'web-1',
        'count': 2,
        'first_at': _at,
        'last_at': _at,
        'message': 'Medium on web-1',
      },
  ],
  'missed': <Object?>[],
  'suggested_tests': [
    {'expect': 'match', 'program': 'shop', 'message': _message},
    {'expect': 'clean', 'program': 'shop', 'message': 'an ordinary line'},
  ],
};

SecurityRule _rule({bool builtin = false}) => SecurityRule.fromJson({
  'id': builtin ? 'openlog.x' : 'custom.mine',
  'title': 'Mine',
  'description': '',
  'severity': 'medium',
  'builtin': builtin,
  'category': '',
  'tags': <Object?>[],
  'enabled': true,
  'learn_days': 0,
  'references': <Object?>[],
  'false_positives': <Object?>[],
  'source': '# a comment\ntitle: Mine\n',
  'open_findings': 0,
  'error': '',
  'updated_by_email': '',
  'updated_at': null,
});

void main() {
  /// What the form endpoint says about the YAML of a stored rule.
  var reason = '';
  var quiet = false;

  setUp(() {
    reason = '';
    quiet = false;
  });

  (int, Object?)? answer(http.Request r) {
    final path = r.url.path.replaceFirst('/api/v1/security/', '');
    final body = r.body.isEmpty
        ? const <String, Object?>{}
        : jsonDecode(r.body) as Map<String, Object?>;
    switch ((r.method, path)) {
      case ('GET', 'rules/templates'):
        return (
          200,
          {
            'templates': [
              {
                'id': 't1',
                'name': 'A template',
                'description': 'x',
                'form': _form(),
              },
            ],
          },
        );
      case ('GET', 'rules/lines'):
        return (
          200,
          {
            'lines': [
              {
                'at': _at,
                'host_id': 'h1',
                'host_name': 'web-1',
                'program': 'shop',
                'message': _message,
                'similar': 4,
              },
            ],
          },
        );
      case ('POST', 'rules/form'):
        final form =
            body['form'] ??
            (reason.isEmpty
                ? {..._form(), if (body['copy'] == false) 'id': 'custom.mine'}
                : null);
        return (
          200,
          {
            'source': body['source'] ?? 'title: written by the server\n',
            'form': form,
            'form_reason': reason,
            'problems': <Object?>[],
          },
        );
      case ('POST', 'rules/preview'):
        final form = body['form'] as Map<String, Object?>?;
        final tests = (form?['tests'] as List? ?? const []);
        final empty = jsonEncode(form?['conditions']).contains('"values":[""]');
        final wrong = tests.any(
          (t) =>
              '${(t as Map)['message']}'.contains('accepted') &&
              t['expect'] == 'match',
        );
        return (
          200,
          {
            'source': body['source'] ?? 'title: written by the server\n',
            'form': form,
            'form_reason': '',
            'problems': [
              if (empty)
                {
                  'code': 'value',
                  'field': 'detection',
                  'message': 'values must be 1-1024 bytes',
                  'place': {'group': 0, 'set': 0, 'row': 0},
                },
              if (wrong)
                {
                  'code': 'tests',
                  'field': 'openlog.tests',
                  'message': 'sample 1',
                  'place': null,
                },
            ],
            'valid': !empty && !wrong,
            'lines': [
              for (final l in body['lines']! as List)
                _line(
                  '${(l as Map)['message']}',
                  match: '${l['message']}'.contains('refused'),
                ),
            ],
            'tests': [
              for (final t in tests)
                {
                  ..._line(
                    '${(t as Map)['message']}',
                    match: '${t['message']}'.contains('refused'),
                  ),
                  'expect': t['expect'],
                  'ok': !wrong,
                },
            ],
            'run': empty || body['hours'] == 0 ? null : _run(quiet: quiet),
          },
        );
      case ('POST', 'rules') || ('PUT', 'rules/custom.mine'):
        return (201, _rule().toJson());
    }
    return null;
  }

  Future<SetupServer> open(
    WidgetTester tester, {
    SecurityRule? rule,
    bool copy = false,
    Handler? handler,
  }) async {
    final s = SetupServer(handler ?? answer, elevated: true);
    await showSetup(
      tester,
      s,
      SecurityRuleFormScreen(
        session: s.session,
        client: s.client,
        rule: rule,
        copy: copy,
      ),
    );
    return s;
  }

  /// Lets the delay before a preview pass.
  Future<void> settle(WidgetTester tester) async {
    await tester.pump(const Duration(seconds: 1));
    await tester.pumpAndSettle();
  }

  bool maySave(WidgetTester tester) =>
      tester
          .widget<FilledButton>(find.byKey(const Key('rule-save')))
          .onPressed !=
      null;

  testWidgets('from a line of the log to a stored rule', (tester) async {
    final s = await open(tester);
    await tapKey(tester, 'rule-start-line');
    expect(find.textContaining('4 lines like this'), findsOneWidget);
    await tapKey(tester, 'rule-line-0');
    await settle(tester);

    expect(
      tester
          .widget<Text>(
            find.descendant(
              of: find.byKey(const Key('rule-verdict')),
              matching: find.byType(Text),
            ),
          )
          .data,
      'In the last 24 hours this would have made 3 findings from 5 log lines.',
    );
    expect(find.text('Medium on web-1'), findsOneWidget);

    // A part of the line that is selected gets a name.
    final line = tester.widget<SelectableText>(
      find.byKey(const Key('rule-line')),
    );
    line.onSelectionChanged!(
      const TextSelection(baseOffset: 23, extentOffset: 27),
      SelectionChangedCause.longPress,
    );
    await tester.pump();
    await type(tester, 'rule-mark-name', 'Order No');
    await tapKey(tester, 'rule-mark-add');
    expect(find.byKey(const Key('rule-taken-order_no')), findsOneWidget);
    await type(tester, 'rule-name', 'Ödeme reddedildi');
    await settle(tester);
    expect(maySave(tester), isTrue);
    await tapKey(tester, 'rule-save');

    final sent = s.requests.lastWhere(
      (r) => r.url.path.endsWith('/rules/form'),
    );
    final form = (jsonDecode(sent.body) as Map)['form'] as Map;
    expect(form['id'], 'custom.odeme-reddedildi');
    final marked = (form['extract'] as List).single as Map;
    expect(marked['line'], _message);
    expect(
      [for (final m in marked['marks'] as List) (m as Map)['name']],
      ['user', 'order_no'],
    );
    // Nobody chose samples, so those of the preview are kept.
    expect(
      [for (final t in form['tests'] as List) (t as Map)['expect']],
      ['match', 'clean'],
    );
    expect(
      s.bodyOf('POST security/rules')['source'],
      'title: written by the server\n',
    );
  });

  testWidgets('says why a pasted line does not match, and what is missing', (
    tester,
  ) async {
    await open(tester);
    await tapKey(tester, 'rule-template-t1');
    await settle(tester);
    await type(tester, 'rule-own-line', 'payment accepted: order 7');
    await settle(tester);
    final result = find.byKey(const Key('rule-line-result'));
    expect(
      find.descendant(
        of: result,
        matching: find.textContaining(
          'The line contains "payment refused": not true',
        ),
      ),
      findsOneWidget,
    );
    final should = find.descendant(
      of: result,
      matching: find.byKey(const Key('rule-expect-match')),
    );
    await tester.ensureVisible(should);
    await tester.pump();
    await tester.tap(should);
    await settle(tester);
    expect(find.textContaining('An example comes out wrong'), findsWidgets);
    expect(maySave(tester), isFalse);
    await tapKey(tester, 'rule-sample-remove-0');
    await settle(tester);
    expect(maySave(tester), isTrue);

    await type(tester, 'rule-value-0-0-0-0', '');
    await settle(tester);
    expect(find.byKey(const Key('rule-missing')), findsOneWidget);
    expect(maySave(tester), isFalse);
  });

  testWidgets('asks once more when nothing matched', (tester) async {
    quiet = true;
    final s = await open(tester);
    await tapKey(tester, 'rule-template-t1');
    await settle(tester);
    await tapKey(tester, 'rule-save');
    expect(s.changes, isNot(contains('POST security/rules')));
    await tapKey(tester, 'rule-save-anyway');
    expect(s.changes, contains('POST security/rules'));
  });

  testWidgets('the YAML of a rule counts until the form is changed', (
    tester,
  ) async {
    final s = await open(tester, rule: _rule());
    await settle(tester);
    expect(s.bodyOf('POST security/rules/preview')['source'], _rule().source);
    expect(maySave(tester), isFalse);
    await type(tester, 'rule-name', 'Other');
    await settle(tester);
    final form = s.bodyOf('POST security/rules/preview')['form']! as Map;
    // Findings are kept by the id, so another name does not change it.
    expect((form['title'], form['id']), ('Other', 'custom.mine'));
    await tapKey(tester, 'rule-save');
    expect(s.changes.last, 'PUT security/rules/custom.mine');
  });

  testWidgets('what the form cannot show opens as YAML, with the reason', (
    tester,
  ) async {
    reason = 'nested';
    await open(tester, rule: _rule());
    await settle(tester);
    expect(find.byKey(const Key('rule-yaml-reason')), findsOneWidget);
    expect(find.textContaining('# a comment'), findsOneWidget);
    expect(find.byKey(const Key('rule-name')), findsNothing);
  });

  testWidgets('a copy of a built-in rule is a new one', (tester) async {
    final s = await open(tester, rule: _rule(builtin: true), copy: true);
    await settle(tester);
    expect(s.bodyOf('POST security/rules/form')['copy'], isTrue);
    await tapKey(tester, 'rule-save');
    expect(s.changes.last, 'POST security/rules');
  });

  testWidgets('an older server is named as the reason', (tester) async {
    await open(tester, rule: _rule(), handler: (_) => null);
    expect(
      find.textContaining('This server cannot write rules with a form yet'),
      findsOneWidget,
    );
  });

  testWidgets('the list switches, deletes and leads to the findings', (
    tester,
  ) async {
    final own = {..._rule().toJson(), 'open_findings': 3};
    final s = SetupServer(elevated: true, (r) {
      final path = r.url.path.replaceFirst('/api/v1/security/', '');
      return switch ((r.method, path)) {
        ('GET', 'rules') => (
          200,
          {
            'rules': [_rule(builtin: true).toJson(), own],
            'evaluation': <Object?>[],
          },
        ),
        ('GET', 'findings') => (
          200,
          {
            'findings': <Object?>[],
            'total': 0,
            'has_more': false,
            'summary': {
              'by_status': <String, Object?>{},
              'by_severity': <String, Object?>{},
              'overdue': 0,
              'sources': <Object?>[],
            },
          },
        ),
        ('PUT', _) || ('DELETE', _) => (204, null),
        _ => null,
      };
    });
    final sections = Sections(client: s.client);
    addTearDown(sections.dispose);
    await showSetup(
      tester,
      s,
      Scaffold(
        body: SecuritySection(
          session: s.session,
          sections: sections,
          active: true,
          onTab: (_) {},
        ),
      ),
    );
    await openSecurityPage(tester, 'rules');
    await tapKey(tester, 'rule-enabled-custom.mine');
    expect(s.bodyOf('PUT security/rules/custom.mine/enabled'), {
      'enabled': false,
    });
    expect(find.byKey(const Key('rule-edit-openlog.x')), findsNothing);
    expect(find.byKey(const Key('rule-copy-openlog.x')), findsOneWidget);
    await tapKey(tester, 'rule-delete-custom.mine');
    expect(s.changes.where((c) => c.startsWith('DELETE')), isEmpty);
    await tapKey(tester, 'rule-delete-confirm');
    expect(s.changes.last, 'DELETE security/rules/custom.mine');
    await tapKey(tester, 'rule-findings-custom.mine');
    final asked = s.requests.last.url.queryParameters;
    expect(asked['rule_id'], 'custom.mine');
    expect(asked['status'], 'open,acknowledged');
  });
}
