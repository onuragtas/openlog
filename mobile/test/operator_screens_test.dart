// The operator console on a phone: nothing before the password, a reason with
// every change, and looking at an organization without touching it.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/ui/nav_drawer.dart';
import 'package:openlog_mobile/src/ui/operator_org_screen.dart';
import 'package:openlog_mobile/src/ui/operator_screen.dart';
import 'package:openlog_mobile/src/ui/support_banner.dart';

import 'phone.dart';
import 'setup_harness.dart';

const _at = '2026-09-01T00:00:00Z';

Map<String, Object?> _org({String state = 'active'}) => {
  'id': 'o2',
  'tenant_id': 'acme-with-a-rather-long-tenant-name',
  'name': 'Acme',
  'created_at': _at,
  'plan_id': 'team',
  'plan_assigned': false,
  'state': state,
  'suspended_at': state == 'suspended' ? _at : null,
  'suspend_reason': '',
  'trial_plan_id': '',
  'trial_ends_at': null,
  'support_access_until': null,
  'members': 3,
  'active_hosts': 12,
  'ingest_bytes': 5 * 1024 * 1024 * 1024,
  'quota_level': 'ok',
  'last_ingest_at': _at,
  'open_flags': 1,
  'scanner_allowed': false,
  'reviewer_allowed': true,
};

const _flag = {
  'id': 7,
  'org_id': 'o2',
  'org_name': 'Acme',
  'tenant_id': 'acme',
  'kind': 'ingest_source_ips',
  'status': 'open',
  'details': {'addresses': 412, 'limit': 50},
  'occurrences': 3,
  'first_seen_at': _at,
  'last_seen_at': _at,
  'auto_suspended': true,
  'resolved_by_email': '',
  'resolved_at': null,
  'resolution_note': '',
  'org_suspended': false,
};

Map<String, Object?> _detail({
  String state = 'active',
  bool support = true,
  bool trial = false,
}) => {
  'organization': {
    ..._org(state: state),
    'support_access_until': support
        ? DateTime.now().toUtc().add(const Duration(days: 1)).toIso8601String()
        : null,
    'member_list': [
      {
        'user_id': 'u5',
        'email': 'somebody-with-a-long-address@subsidiary.example.com',
        'name': '',
        'role': 'owner',
        'joined_at': _at,
        'last_login_at': null,
        'email_verified': false,
        'disabled': true,
      },
    ],
    'pending_invitations': 1,
    'keys': {
      'license_keys_active': 2,
      'license_keys_revoked': 1,
      'api_keys_active': 4,
      'scim_tokens_active': 0,
      'last_ingest_at': _at,
    },
    'sso_connections': [
      {
        'id': 'c1',
        'protocol': 'oidc',
        'name': '',
        'enabled': true,
        'enforce': true,
        'jit_enabled': true,
        'last_test_ok': true,
      },
    ],
    'verified_domains': 1,
    'flags': [_flag],
    'support_sessions': <Object>[],
    'support_access_granted_by': 'owner@example.com',
  },
  'quota': {
    'level': 'exceeded',
    'ingest_blocked': false,
    'metrics': [
      {
        'metric': 'ingest_bytes',
        'used': 120,
        'limit': 100,
        'percent': 120,
        'level': 'exceeded',
      },
      {'metric': 'hosts', 'used': 3, 'limit': 0, 'percent': 0, 'level': 'ok'},
    ],
    'evaluated_at': _at,
    'period_start': '2026-09-01',
  },
  'lifecycle': {
    'org_id': 'o2',
    'tenant_id': 'acme',
    'suspended': state == 'suspended',
    'suspended_at': null,
    'suspend_reason': '',
    'trial_plan_id': trial ? 'pro' : '',
    'trial_started_at': null,
    'trial_ends_at': trial ? _at : null,
    'trial_ended_at': null,
    'support_access_until': null,
    'support_access_granted_at': null,
    'scanner_allowed': false,
    'reviewer_allowed': true,
  },
  'audit': [
    {
      'id': 1,
      'actor_email': 'owner@example.com',
      'action': 'member.role_change',
      'target_type': 'user',
      'target_id': 'u5',
      'details': <String, Object?>{},
      'created_at': _at,
    },
  ],
  'usage': {
    'period': {'id': '2026-09', 'start': _at, 'end': _at, 'data_until': _at},
    'days': <Object>[],
    'available': true,
  },
  'saas_mode': true,
};

final _orgPlan = {
  'organization': {'id': 'o2', 'name': 'Acme', 'tenant_id': 'acme'},
  'billing': {'provider': '', 'customer_id': '', 'subscription_id': ''},
  'plan_id': 'team',
  'assigned': true,
  'effective': {..._plan('team', 0), 'name': 'Team'},
  'overrides': <String, Object?>{},
  'note': '',
  'updated_at': null,
  'updated_by': '',
};

Map<String, Object?> _plan(String id, int trial) => {
  'id': id,
  'name': id.toUpperCase(),
  'description': '',
  'limits': {
    'retention_days': <String, Object?>{},
    'query': <String, Object?>{},
  },
  'enforcement': <String, Object?>{},
  'trial_days': trial,
  'trial_fallback_plan': '',
};

class OperatorServer extends SetupServer {
  OperatorServer({
    super.elevated = true,
    Map<String, Object?> Function()? detail,
  }) : super((r) {
         final path = r.url.path.replaceFirst('/api/v1/', '');
         if (path == 'plans') {
           return (
             200,
             {
               'default': 'team',
               'plans': [_plan('team', 0), _plan('pro', 30)],
             },
           );
         }
         return switch ((r.method, path)) {
           ('GET', 'operator/orgs') => (
             200,
             {
               'organizations': [_org()],
               'total': 1,
               'saas_mode': true,
             },
           ),
           ('GET', 'operator/orgs/o2') => (200, (detail ?? _detail)()),
           ('GET', 'admin/orgs/o2/plan') ||
           ('PUT', 'admin/orgs/o2/plan') => (200, _orgPlan),
           ('GET', 'admin/org-deletions') => (200, {'deletions': <Object>[]}),
           ('GET', 'admin/deletion-certificates') => (
             200,
             {'certificates': <Object>[]},
           ),
           ('GET', 'operator/flags') => (
             200,
             {
               'flags': [_flag],
             },
           ),
           ('GET', 'auth/me') => (200, {...meJson(), 'role': 'viewer'}),
           ('POST', 'operator/orgs/o2/support-sessions') => (
             201,
             {
               'id': 'v1',
               'org_id': 'o2',
               'org_name': 'Acme',
               'tenant_id': 'acme',
               'operator_email': 'ada@example.com',
               'reason': 'x',
               'started_at': _at,
               'expires_at': '2027-09-01T00:00:00Z',
               'ended_at': null,
             },
           ),
           ('POST' || 'DELETE', _) => (200, <String, Object?>{}),
           _ => null,
         };
       });

  Widget get console =>
      OperatorScreen(session: session, client: client, saasMode: true);

  Widget org({List<Plan> plans = const []}) => OperatorOrgScreen(
    session: session,
    client: client,
    orgId: 'o2',
    name: 'Acme',
    plans: plans,
  );
}

Future<void> _reason(WidgetTester tester, String text) async {
  await type(tester, 'operator-reason', text);
  await tapKey(tester, 'operator-confirm');
}

void main() {
  test('the sample is what the contract says', () {
    OperatorOrgDetail.fromJson(_detail());
    Plan.fromJson(_plan('pro', 30));
  });

  for (final (locale, scale) in looks) {
    testWidgets('the console fits a phone ($locale, $scale)', (tester) async {
      final server = OperatorServer(detail: () => _detail(support: false));
      await showOnPhone(
        tester,
        server,
        server.console,
        locale: locale,
        scale: scale,
      );
      expect(find.text('Acme'), findsOneWidget);
      await scrollThrough(tester);
      await tapKey(tester, 'operator-tab-flags');
      expect(find.byKey(const Key('flag-7')), findsOneWidget);
      await tapKey(tester, 'flag-org-7');
      await scrollThrough(tester);
      await tapKey(tester, 'operator-suspend');
    });
  }

  testWidgets('what is asked for, and how', (tester) async {
    final server = OperatorServer();
    await showSetup(tester, server, server.console);
    Map<String, String> query() => server.requests
        .lastWhere((r) => r.url.path.endsWith('/operator/orgs'))
        .url
        .queryParameters;
    expect(query(), {'sort': 'created', 'dir': 'desc', 'limit': '50'});
    await tapKey(tester, 'operator-state');
    await tester.tap(find.text('Suspended').last);
    await tester.pumpAndSettle();
    await type(tester, 'operator-search', 'acme');
    await tester.testTextInput.receiveAction(TextInputAction.search);
    await tester.pumpAndSettle();
    await tapKey(tester, 'list-sort');
    await tester.tap(find.text('Name').last);
    await tester.pumpAndSettle();
    expect(query(), {
      'q': 'acme',
      'state': 'suspended',
      'sort': 'name',
      'dir': 'asc',
      'limit': '50',
    });
  });

  testWidgets('each action sends its reason', (tester) async {
    final server = OperatorServer();
    await showSetup(tester, server, server.org());
    for (final (button, path) in [
      ('suspend', 'suspend'),
      ('reset-notifications', 'reset-quota-notifications'),
      ('force-logout', 'force-logout'),
      ('resend-verification', 'resend-verification'),
      ('scanner', 'allow-scanner'),
      ('reviewer', 'deny-reviewer'),
    ]) {
      await tapKey(tester, 'operator-$button');
      await type(tester, 'operator-reason', 'xy');
      final confirm = find.byKey(const Key('operator-confirm'));
      expect(tester.widget<FilledButton>(confirm).onPressed, isNull);
      await _reason(tester, ' asked for it ');
      expect(server.bodyOf('POST operator/orgs/o2/$path'), {
        'reason': 'asked for it',
      });
    }
    await tapKey(tester, 'flag-dismiss-7');
    await _reason(tester, 'a load test');
    expect(server.bodyOf('POST operator/flags/7/resolve'), {
      'status': 'dismissed',
      'note': 'a load test',
    });
  });

  testWidgets('its plan and its deletion are on the same page', (tester) async {
    final server = OperatorServer();
    await showSetup(tester, server, server.org());
    expect(find.text('Team'), findsOneWidget);
    expect(find.byKey(const Key('org-delete')), findsOneWidget);
    int reads() => server.requests
        .where((r) => r.method == 'GET' && r.url.path.endsWith('/orgs/o2'))
        .length;
    final before = reads();
    await tapKey(tester, 'org-plan-change');
    await type(tester, 'plan-note', 'asked by mail');
    await tapKey(tester, 'edit-save');
    expect(server.bodyOf('PUT admin/orgs/o2/plan')['note'], 'asked by mail');
    // The overview names the plan too.
    expect(reads(), before + 1);
  });

  testWidgets('a suspended organization is let go again', (tester) async {
    final server = OperatorServer(detail: () => _detail(state: 'suspended'));
    await showSetup(tester, server, server.org());
    expect(find.byKey(const Key('operator-suspend')), findsNothing);
    await tapKey(tester, 'operator-unsuspend');
    await _reason(tester, 'paid');
    expect(server.changes, ['POST operator/orgs/o2/unsuspend']);
  });

  testWidgets('a trial is started with a plan, and extended by days', (
    tester,
  ) async {
    final plans = [
      Plan.fromJson(_plan('free', 0)),
      Plan.fromJson(_plan('pro', 30)),
    ];
    var server = OperatorServer();
    await showSetup(tester, server, server.org(plans: plans));
    await tapKey(tester, 'operator-trial');
    await tapKey(tester, 'trial-plan');
    expect(find.textContaining('FREE'), findsNothing);
    await tester.tap(find.text('PRO (30 days)').last);
    await tester.pumpAndSettle();
    await type(tester, 'trial-days', '14');
    await _reason(tester, 'wants to try');
    expect(server.bodyOf('POST operator/orgs/o2/trial'), {
      'reason': 'wants to try',
      'plan_id': 'pro',
      'days': 14,
    });
    server = OperatorServer(detail: () => _detail(trial: true));
    await showSetup(
      tester,
      server,
      KeyedSubtree(
        key: UniqueKey(),
        child: server.org(plans: plans),
      ),
    );
    await tapKey(tester, 'operator-trial');
    expect(find.byKey(const Key('trial-plan')), findsNothing);
    await _reason(tester, 'more time');
    expect(server.bodyOf('POST operator/orgs/o2/trial'), {
      'reason': 'more time',
      'days': 14,
    });
  });

  testWidgets('a change asks for the password', (tester) async {
    final server = OperatorServer(elevated: false);
    await showSetup(tester, server, server.org());
    await tapKey(tester, 'operator-suspend');
    await type(tester, 'operator-reason', 'fraud');
    await tapAndBeAsked(tester, 'operator-confirm');
    await confirmPassword(tester);
    expect(
      server.changes.where((c) => c.endsWith('/suspend')),
      hasLength(2),
      reason: 'refused once, and sent again after the password',
    );
  });

  testWidgets('the support view needs the owner, and can be left', (
    tester,
  ) async {
    final closed = OperatorServer(detail: () => _detail(support: false));
    await showSetup(tester, closed, closed.org());
    final button = find.byKey(const Key('operator-support'));
    expect(tester.widget<OutlinedButton>(button).onPressed, isNull);

    final server = OperatorServer();
    await showSetup(
      tester,
      server,
      KeyedSubtree(
        key: UniqueKey(),
        child: ListenableBuilder(
          listenable: server.session,
          builder: (_, _) => server.session.support == null
              ? server.org()
              : Scaffold(
                  body: SupportBanner(
                    session: server.session,
                    page: NavId.addData,
                  ),
                ),
        ),
      ),
    );
    await tapKey(tester, 'operator-support');
    await _reason(tester, 'ticket 12');
    expect(server.session.support!.orgName, 'Acme');
    expect(find.byKey(const Key('support-banner')), findsOneWidget);
    expect(server.bodyOf('POST operator/support-sessions/v1/views'), {
      'path': '/add-data',
    });
    await tapKey(tester, 'support-exit');
    expect(server.session.support, isNull);
    expect(server.changes.last, 'DELETE operator/support-sessions/v1');
  });

  testWidgets('the drawer offers it to operators only', (tester) async {
    final server = OperatorServer();
    Future<void> drawer({VoidCallback? operator, VoidCallback? out}) =>
        showOnPhone(
          tester,
          server,
          NavDrawer(
            selected: 0,
            onSelect: (_) {},
            onSignOut: () {},
            signOutEnabled: true,
            onOperator: operator,
            onSignOutEverywhere: out,
          ),
        );
    await drawer();
    expect(find.byKey(const Key('nav-Operator')), findsNothing);
    expect(find.byKey(const Key('sign-out-everywhere')), findsNothing);
    await drawer(operator: () {}, out: () {});
    expect(find.byKey(const Key('nav-Operator')), findsOneWidget);
    expect(find.byKey(const Key('sign-out-everywhere')), findsOneWidget);
  });
}
