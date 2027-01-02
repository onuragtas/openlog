// Writing alert rules, channels and routing rules on a phone.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/alert_rules.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/ui/channel_form_screen.dart';
import 'package:openlog_mobile/src/ui/channels_screen.dart';
import 'package:openlog_mobile/src/ui/route_form_screen.dart';
import 'package:openlog_mobile/src/ui/routes_screen.dart';
import 'package:openlog_mobile/src/ui/rule_form_screen.dart';
import 'package:openlog_mobile/src/ui/rule_screen.dart';
import 'package:openlog_mobile/src/ui/rules_screen.dart';

import 'forms_harness.dart';
import 'setup_harness.dart';

Map<String, Object?> _preview({List<Object?>? series}) => {
  'from': '2027-01-01T04:00:00Z',
  'to': '2027-01-01T10:00:00Z',
  'step_seconds': 60,
  'operator': 'gt',
  'threshold': 0.9,
  'recovery_threshold': 0.8,
  'unit': '1',
  'truncated': true,
  'approximate': false,
  'series':
      series ??
      [
        {
          'key': 'h1',
          'labels': {'host.name': 'web-1'},
          'points': [
            for (var i = 0; i < 6; i++) [1798776000000 + i * 3600000, 0.2 * i],
          ],
          'transitions': <Object?>[],
          'incidents': [
            {
              'opened_at': '2027-01-01T08:00:00Z',
              'resolved_at': '2027-01-01T09:00:00Z',
            },
          ],
        },
      ],
};

Map<String, Object?> _rule({String by = 'u1'}) => {
  'id': 'r1',
  'name': 'High CPU',
  'description': '',
  'type': 'metric_threshold',
  'severity': 'warning',
  'enabled': true,
  'interval_seconds': 60,
  'for_seconds': 0,
  'recovery_for_seconds': 0,
  'renotify_interval_seconds': 0,
  'channel_ids': ['c1'],
  'flapping': {
    'enabled': true,
    'transitions': 4,
    'window_seconds': 3600,
    'hold_seconds': 600,
  },
  'runbook_url': '',
  'labels': <String, Object?>{},
  'version': 3,
  'condition': {
    'metric': 'system.cpu.utilization',
    'aggregation': 'avg',
    'window_seconds': 300,
    'group_by': ['host'],
    'operator': 'gt',
    'threshold': 0.9,
    'missing_data': 'keep',
  },
  'status': {
    'state': 'ok',
    'last_evaluated_at': at,
    'next_evaluation_at': at,
    'last_error': '',
    'last_result': 'ok',
    'last_duration_ms': 3,
    'series_pending': 0,
    'series_firing': 0,
    'open_incidents': 0,
  },
  'created_by_user_id': by,
  'created_by_email': 'ada@example.com',
  'created_at': at,
  'updated_at': at,
  'series': <Object?>[],
};

SetupServer _server({Map<String, Object?>? rule}) => formServer((r) {
  final path = r.url.path.replaceFirst('/api/v1/', '');
  return switch ((r.method, path)) {
    ('POST', 'alerts/rules/preview') => (200, _preview()),
    ('POST', 'alerts/rules') => (201, _rule()),
    ('GET', 'alerts/rules') => (
      200,
      {
        'rules': [rule ?? _rule()],
      },
    ),
    ('GET', 'alerts/rules/r1') => (200, rule ?? _rule()),
    ('GET', 'alerts/rules/r1/evaluations') => (404, null),
    ('PUT', 'alerts/rules/r1') => (200, _rule()),
    ('DELETE', 'alerts/rules/r1') => (204, null),
    ('POST' || 'PUT', final p) when p.startsWith('alerts/channels') =>
      p.endsWith('/test')
          ? (
              200,
              {
                'success': false,
                'status_code': 404,
                'error': 'no_team',
                'duration_ms': 12,
                'notification_id': 'n1',
              },
            )
          : (200, slackChannel),
    ('DELETE', 'alerts/channels/c1') => (204, null),
    ('POST', 'alerts/routing-rules') => (201, null),
    _ => null,
  };
});

void main() {
  for (final (locale, scale) in const [('en', 1.0), ('tr', 1.3)]) {
    for (final type in alertRuleTypes) {
      testWidgets('the form of $type fits a phone ($locale, $scale)', (
        tester,
      ) async {
        final server = _server();
        await showForm(
          tester,
          server,
          (s) => RuleFormScreen(
            session: server.session,
            sections: s,
            initial: RuleDraft(type)
              ..filters = [FilterDraft(field: 'resource.env', op: 'in')]
              ..labels = [LabelDraft('team', 'infra')],
          ),
          locale: locale,
          textScale: scale,
        );
        // Every mistake at once is the tallest the form gets.
        await tapKey(tester, 'edit-save');
        expect(tester.takeException(), isNull);
        expect(find.byKey(const Key('edit-problem')), findsOneWidget);
        expect(server.changes.where((c) => !c.endsWith('/preview')), isEmpty);
      });
    }

    for (final type in channelTypes) {
      testWidgets('the $type channel fits a phone ($locale, $scale)', (
        tester,
      ) async {
        final server = _server();
        await showForm(
          tester,
          server,
          (s) => ChannelFormScreen(
            session: server.session,
            client: s.client,
            onSaved: (_) {},
            channel: AlertChannel.fromJson({...slackChannel, 'type': type}),
          ),
          locale: locale,
          textScale: scale,
        );
        if (type == 'email') await tapKey(tester, 'channel-own-smtp');
        if (type == 'telegram') await tapKey(tester, 'channel-chat-help');
        expect(tester.takeException(), isNull);
      });
    }

    testWidgets('the routing form fits a phone ($locale, $scale)', (
      tester,
    ) async {
      final server = _server();
      await showForm(
        tester,
        server,
        (s) => RouteFormScreen(
          session: server.session,
          client: s.client,
          position: 0,
        ),
        locale: locale,
        textScale: scale,
      );
      await tapKey(tester, 'route-timed');
      await tapKey(tester, 'route-add-label');
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('a rule is previewed while it is written, and then stored', (
    tester,
  ) async {
    final server = _server();
    await showForm(
      tester,
      server,
      (s) => RuleFormScreen(
        session: server.session,
        sections: s,
        initial: RuleDraft('metric_threshold'),
      ),
    );
    expect(find.byKey(const Key('preview-invalid')), findsOneWidget);

    await type(tester, 'rule-name', 'High CPU');
    // The metric is picked from the ones that were reported.
    await tester.tap(
      find.descendant(
        of: find.byKey(const Key('rule-metric')),
        matching: find.byType(IconButton),
      ),
    );
    await tester.pumpAndSettle();
    await tapKey(tester, 'pick-system.cpu.utilization');
    await type(tester, 'rule-threshold', '0,9');
    await tester.pump(const Duration(milliseconds: 700));
    await tester.pumpAndSettle();
    expect(server.changes, ['POST alerts/rules/preview']);
    expect(server.bodyOf('POST alerts/rules/preview')['hours'], 6);
    expect(find.textContaining('opened 1 incident'), findsOneWidget);
    expect(find.textContaining('web-1'), findsOneWidget);
    expect(find.byKey(const Key('preview-chart')), findsOneWidget);

    await tapKey(tester, 'rule-add-filter');
    await choose(tester, 'rule-filter-field-0', 'attribute');
    await type(tester, 'rule-filter-key-0', 'cpu.mode');
    await choose(tester, 'rule-filter-op-0', 'not in');
    await type(tester, 'rule-filter-values-0-attr', 'idle, iowait');
    await type(tester, 'rule-for', '5');
    await tapKey(tester, 'rule-channel-c1');
    await tapKey(tester, 'edit-save');

    final sent = server.bodyOf('POST alerts/rules');
    expect(sent['name'], 'High CPU');
    expect(sent['for_seconds'], 300);
    expect(sent['channel_ids'], ['c1']);
    final condition = sent['condition']! as Map<String, Object?>;
    expect(condition['threshold'], 0.9);
    expect(condition['filters'], [
      {
        'field': 'attr.cpu.mode',
        'op': 'not_in',
        'values': ['idle', 'iowait'],
      },
    ]);
    expect(find.byType(RuleFormScreen), findsNothing);
  });

  testWidgets('leaving with changes asks first', (tester) async {
    final server = _server();
    await showForm(
      tester,
      server,
      (s) => RuleFormScreen(
        session: server.session,
        sections: s,
        initial: RuleDraft('log_match'),
      ),
    );
    await type(tester, 'rule-name', 'x');
    expect(find.byKey(const Key('edit-unsaved')), findsOneWidget);
    await tester.tap(find.byType(BackButton));
    await tester.pumpAndSettle();
    await tapKey(tester, 'unsaved-stay');
    expect(find.byType(RuleFormScreen), findsOneWidget);
    await tester.tap(find.byType(BackButton));
    await tester.pumpAndSettle();
    await tapKey(tester, 'unsaved-leave');
    expect(find.byType(RuleFormScreen), findsNothing);
  });

  testWidgets('a stored rule is edited, copied and deleted', (tester) async {
    final server = _server();
    await showForm(
      tester,
      server,
      (s) => RuleScreen(
        session: server.session,
        sections: s,
        id: 'r1',
        name: 'High CPU',
      ),
    );
    await tapKey(tester, 'record-menu');
    await tapKey(tester, 'record-edit');
    await choose(tester, 'rule-severity', 'Critical');
    await tapKey(tester, 'edit-save');
    final put = server.bodyOf('PUT alerts/rules/r1');
    expect(put['severity'], 'critical');
    // So that the server can refuse it when somebody else was faster.
    expect(put['version'], 3);

    await tapKey(tester, 'record-menu');
    await tapKey(tester, 'record-duplicate');
    expect(find.text('High CPU (copy)'), findsOneWidget);
    await tester.tap(find.byType(BackButton).last);
    await tester.pumpAndSettle();
    await tapKey(tester, 'unsaved-leave');

    await tapKey(tester, 'record-menu');
    await tapKey(tester, 'record-delete');
    expect(server.changes, isNot(contains('DELETE alerts/rules/r1')));
    await tapKey(tester, 'delete-confirm');
    expect(server.changes, contains('DELETE alerts/rules/r1'));
    expect(find.byType(RuleScreen), findsNothing);
  });

  testWidgets('a member changes only the rules they made', (tester) async {
    final server = _server(rule: _rule(by: 'somebody'));
    await showForm(
      tester,
      server,
      (s) => Scaffold(
        body: RulesBody(session: server.session, sections: s, active: true),
      ),
      role: Role.member,
    );
    expect(find.byKey(const Key('rules-new')), findsOneWidget);
    expect(
      tester.widget<Switch>(find.byKey(const Key('rule-switch-r1'))).onChanged,
      isNull,
    );
    await tapKey(tester, 'rule-open-r1');
    await tapKey(tester, 'record-menu');
    expect(find.byKey(const Key('record-edit')), findsNothing);
    expect(find.byKey(const Key('record-duplicate')), findsOneWidget);
  });

  testWidgets('a channel is saved, tested and keeps its secret', (
    tester,
  ) async {
    final server = _server();
    await showForm(
      tester,
      server,
      (s) => ChannelFormScreen(
        session: server.session,
        client: s.client,
        onSaved: (_) {},
      ),
    );
    await type(tester, 'channel-name', 'Ops');
    await tapKey(tester, 'channel-save-test');
    // No address, so nothing was sent.
    expect(server.changes, isEmpty);

    await type(tester, 'channel-url', 'https://hooks.example.com/abc');
    await tapKey(tester, 'channel-save-test');
    expect(server.changes, [
      'POST alerts/channels',
      'POST alerts/channels/c1/test',
    ]);
    expect(server.bodyOf('POST alerts/channels'), {
      'name': 'Ops',
      'type': 'slack',
      'enabled': true,
      'config': <String, Object?>{},
      'secrets': {'url': 'https://hooks.example.com/abc'},
    });
    // The server answered 200 with a receiver that refused.
    expect(find.textContaining('no_team'), findsOneWidget);
    expect(find.textContaining('hooks.example.com'), findsNothing);

    // The channel exists now: the next save writes over it, without the secret.
    await type(tester, 'channel-name', 'Ops 2');
    await tapKey(tester, 'edit-save');
    expect(server.bodyOf('PUT alerts/channels/c1')['secrets'], isEmpty);
    expect(find.byType(ChannelFormScreen), findsNothing);
  });

  testWidgets('a signing secret is shown once before the form closes', (
    tester,
  ) async {
    final server = formServer(
      (r) => r.method == 'POST' && r.url.path.endsWith('/channels')
          ? (
              201,
              {
                ...slackChannel,
                'type': 'webhook',
                'generated_secrets': {'hmac_secret': 's3cret'},
              },
            )
          : null,
    );
    await showForm(
      tester,
      server,
      (s) => ChannelFormScreen(
        session: server.session,
        client: s.client,
        onSaved: (_) {},
      ),
    );
    await type(tester, 'channel-name', 'Hook');
    await choose(tester, 'channel-type', 'Webhook');
    await type(tester, 'channel-url', 'https://example.com/hook');
    await tapKey(tester, 'edit-save');
    expect(find.text('s3cret'), findsOneWidget);
    await tapKey(tester, 'once-close');
    expect(find.byType(ChannelFormScreen), findsNothing);
  });

  testWidgets('what the form has no room for stays in the channel', (
    tester,
  ) async {
    final server = _server();
    await showForm(
      tester,
      server,
      (s) => ChannelFormScreen(
        session: server.session,
        client: s.client,
        onSaved: (_) {},
        channel: AlertChannel.fromJson({
          ...slackChannel,
          'type': 'opsgenie',
          'config': {
            'language': 'tr',
            'opsgenie': {
              'region': 'eu',
              'priority': 'P2',
              'responders': [
                {'type': 'schedule', 'name': 'night'},
                {'type': 'user', 'id': 'x1'},
              ],
              'tags': ['tier-1'],
            },
          },
        }),
      ),
    );
    await choose(tester, 'channel-language', 'As set for the organization');
    await tapKey(tester, 'edit-save');
    expect(server.bodyOf('PUT alerts/channels/c1')['config'], {
      'opsgenie': {
        'region': 'eu',
        'priority': 'P2',
        'responders': [
          {'type': 'schedule', 'name': 'night'},
          {'type': 'user', 'id': 'x1'},
        ],
        'tags': ['tier-1'],
      },
      'language': '',
    });
  });

  testWidgets('channels are deleted after a question', (tester) async {
    final server = _server();
    await showForm(
      tester,
      server,
      (s) => Scaffold(
        body: ChannelsBody(session: server.session, sections: s, active: true),
      ),
    );
    await tapKey(tester, 'channel-menu-c1');
    await tapKey(tester, 'record-delete');
    await tapKey(tester, 'delete-confirm');
    expect(server.changes, ['DELETE alerts/channels/c1']);
  });

  testWidgets('a routing rule sends its conditions', (tester) async {
    final server = _server();
    await showForm(
      tester,
      server,
      (s) => Scaffold(
        body: RoutesBody(session: server.session, sections: s, active: true),
      ),
    );
    await tapKey(tester, 'routes-new');
    await type(tester, 'route-name', 'Night');
    await tapKey(tester, 'route-channel-c1');
    await tapKey(tester, 'route-severity-critical');
    await tapKey(tester, 'route-type-security_finding');
    await type(tester, 'route-services', 'checkout, cart');
    await tapKey(tester, 'route-add-label');
    await type(tester, 'route-label-0', 'env');
    await type(tester, 'route-label-value-0', 'prod');
    await tapKey(tester, 'route-timed');
    await tapKey(tester, 'route-day-sat');
    await tapKey(tester, 'edit-save');
    expect(server.bodyOf('POST alerts/routing-rules'), {
      'name': 'Night',
      'enabled': true,
      'is_default': false,
      'position': 0,
      'channel_ids': ['c1'],
      'match': {
        'severities': ['critical'],
        'rule_types': ['security_finding'],
        'services': ['checkout', 'cart'],
        'labels': [
          {'label': 'env', 'op': 'eq', 'value': 'prod'},
        ],
        'time_window': {
          'timezone': 'Europe/Istanbul',
          'days': ['mon', 'tue', 'wed', 'thu', 'fri', 'sat'],
          'start_time': '09:00',
          'end_time': '18:00',
        },
      },
    });
    expect(find.byType(RouteFormScreen), findsNothing);
  });
}
