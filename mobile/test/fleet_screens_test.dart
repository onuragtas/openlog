// The fleet on a phone: the whole policy in a form, one host's exceptions, and
// the decisions about host identity.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/fleet_policy.dart';
import 'package:openlog_mobile/src/host_identity.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/ui/fleet_screen.dart';
import 'package:openlog_mobile/src/ui/host_identity_screen.dart';

import 'fleet_test.dart' show policy, summary;
import 'host_identity_test.dart' as identity;
import 'setup_harness.dart';

const _at = '2027-01-01T10:00:00.000000000Z';
const _phone = Size(390, 844);

Map<String, Object?> _host({String? override}) => {
  'host_id': 'h1',
  'host_name': 'a-host-with-a-rather-long-name.internal.example.com',
  'agent': {
    'name': 'openlog-infra-agent',
    'version': '0.3.9',
    'commit': '',
    'os': 'linux',
    'arch': 'amd64',
    'install_method': 'tarball',
    'update_capable': true,
  },
  'update': {
    'state': 'failed',
    'from_version': '0.3.9',
    'to_version': '0.4.0',
    'error': 'checksum mismatch',
    'changed_at': _at,
  },
  'first_seen_at': _at,
  'last_sync_at': _at,
  'rollout_id': null,
  'override': override == null
      ? null
      : {'action': 'pin', 'version': override, 'updated_at': _at},
  'outdated': true,
  'supported': true,
  'status': 'already_failed',
  'status_target': '0.4.0',
  'php_agent': {
    'reported': true,
    'mode': 'manual',
    'agent_mode': 'manual',
    'source': 'remote',
    'capable': true,
    'reason': '',
    'managed_by': 'none',
    'version': null,
    'runtimes': [
      {
        'bin': '/usr/sbin/php-fpm8.2',
        'version': '8.2.29',
        'api': '20220829',
        'zts': false,
        'debug': false,
        'libc': 'glibc',
        'scan_dir': '/etc/php/8.2/fpm/conf.d',
        'module': '',
        'supported': true,
        'enabled': false,
        'loaded': false,
        'excluded': false,
      },
    ],
    'update': null,
    'override': null,
    'status': 'manual',
    'status_target': null,
  },
  'java_agent': {
    'reported': true,
    'mode': 'auto',
    'agent_mode': 'auto',
    'source': 'remote',
    'capable': true,
    'reason': '',
    'managed': true,
    'version': '0.3.9',
    'state': 'restart_pending',
    'detail': '',
    'link_path': '/opt/openlog/openlog-javaagent.jar',
    'link_state': 'ok',
    'jvms': [
      {
        'pid': 812,
        'name': 'shop.jar',
        'command': 'java -jar /srv/shop/shop.jar --with-a-long-command-line',
        'agent_path': '/opt/openlog/openlog-javaagent.jar',
        'loaded_version': '0.3.8',
        'managed': true,
        'restart_pending': true,
        'started_at': _at,
        'container': false,
      },
    ],
    'update': null,
    'override': {'mode': 'off', 'updated_at': _at},
    'status': 'up_to_date',
    'status_target': null,
  },
};

void main() {
  late String? pinned;

  SetupServer serve({String role = 'admin'}) {
    pinned = null;
    return SetupServer(elevated: true, role: role, (r) {
      final path = r.url.path.replaceFirst('/api/v1/', '');
      if (r.method == 'PUT' && path.endsWith('/override')) pinned = '0.3.9';
      return switch ('${r.method} $path') {
        'GET fleet/summary' => (
          200,
          {
            ...summary(),
            'versions': [
              for (final v in ['0.4.0', '0.3.9', '0.3.8'])
                {
                  'version': v,
                  'hosts': 1,
                  'latest': v == '0.4.0',
                  'outdated': v != '0.4.0',
                  'supported': true,
                },
            ],
          },
        ),
        'GET fleet/hosts' => (
          200,
          {
            'hosts': [_host(override: pinned)],
            'next_cursor': null,
          },
        ),
        'GET fleet/policy' || 'PUT fleet/policy' => (
          200,
          {
            ...policy(),
            'php_agent': {
              'mode': 'auto',
              'version': 'agent',
              'reload': 'graceful',
              'exclude_bins': ['/usr/bin/php7.4'],
              'changed_at': null,
            },
            'java_agent': {
              'mode': 'manual',
              'version': 'agent',
              'changed_at': null,
            },
          },
        ),
        'GET fleet/rollouts' => (200, {'rollouts': <Object>[]}),
        'GET host-identity' ||
        'PUT host-identity' => (200, {...identity.overview, 'mode': 'observe'}),
        'GET host-identity/hosts' => (
          200,
          {
            'hosts': [
              identity.host({
                'other_keys': [identity.key('pending')],
                'passwords_allowed': false,
              }),
            ],
            'next_cursor': null,
          },
        ),
        'POST fleet/rollback' => (
          409,
          SetupServer.error('failed_precondition', 'a rollout is running'),
        ),
        _ => r.method == 'GET' ? null : (200, <String, Object?>{}),
      };
    });
  }

  Future<void> fleet(
    WidgetTester tester,
    SetupServer s, {
    Size size = const Size(375, 2400),
    double scale = 1,
  }) async {
    final sections = Sections(client: s.client);
    await showSetup(
      tester,
      s,
      Scaffold(
        body: FleetBody(session: s.session, sections: sections, active: true),
      ),
      size: size,
      textScale: scale,
    );
  }

  testWidgets('the policy goes back whole, and only when it is right', (
    tester,
  ) async {
    final s = serve();
    await fleet(tester, s);
    await tapKey(tester, 'fleet-policy-edit');
    final save = find.byKey(const Key('policy-save'));
    bool enabled() => tester.widget<FilledButton>(save).onPressed != null;
    expect(enabled(), isFalse, reason: 'nothing was changed');
    await type(tester, 'policy-waves', '10, 50');
    expect(find.text('The last wave must be 100.'), findsOneWidget);
    expect(enabled(), isFalse);
    await type(tester, 'policy-waves', '20, 100');
    await tapKey(tester, 'policy-window-0-sat');
    await tapKey(tester, 'policy-save');
    expect(s.bodyOf('PUT fleet/policy'), {
      'mode': 'notify',
      'channel': 'stable',
      'target': 'latest',
      'pinned_version': null,
      'waves': [20, 100],
      'wave_soak_minutes': 30,
      'halt_failure_rate': 0.1,
      'maintenance_windows': [
        {
          'days': ['sun'],
          'start': '02:00',
          'end': '05:00',
        },
      ],
      'php_agent': {
        'mode': 'auto',
        'version': 'agent',
        'reload': 'graceful',
        'exclude_bins': ['/usr/bin/php7.4'],
      },
      'java_agent': {'mode': 'manual', 'version': 'agent'},
    });
    expect(save, findsNothing);
  });

  testWidgets('one host is pinned, and follows the policy again', (
    tester,
  ) async {
    final s = serve();
    await fleet(tester, s);
    await tapKey(tester, 'fleet-h1');
    await tapKey(tester, 'fleet-host-pin');
    await type(tester, 'fleet-pin-version', 'latest');
    expect(
      tester
          .widget<FilledButton>(find.byKey(const Key('fleet-pin-save')))
          .onPressed,
      isNull,
    );
    await type(tester, 'fleet-pin-version', '0.3.9');
    await tapKey(tester, 'fleet-pin-save');
    expect(s.bodyOf('PUT fleet/hosts/h1/override'), {
      'action': 'pin',
      'version': '0.3.9',
    });
    expect(find.byKey(const Key('fleet-host-pin')), findsNothing);
    await tapKey(tester, 'fleet-host-clear');
    expect(s.changes.last, 'DELETE fleet/hosts/h1/override');

    await tapKey(tester, 'fleet-host-php');
    await tester.tap(find.text('Enable on this host').last);
    await tester.pumpAndSettle();
    expect(s.bodyOf('PUT fleet/hosts/h1/php-agent'), {'mode': 'auto'});
    await tapKey(tester, 'fleet-host-java');
    await tester.tap(find.text('Follow the policy').last);
    await tester.pumpAndSettle();
    expect(s.changes.last, 'DELETE fleet/hosts/h1/java-agent');
  });

  testWidgets(
    'the version to go back to can be chosen, and the list filtered',
    (tester) async {
      final s = serve();
      await fleet(tester, s);
      await tapKey(tester, 'fleet-rollback-version');
      await tester.tap(find.text('0.3.8').last);
      await tester.pumpAndSettle();
      await tapKey(tester, 'fleet-rollback');
      await tapKey(tester, 'fleet-rollback-confirm');
      expect(s.bodyOf('POST fleet/rollback'), {'to_version': '0.3.8'});
      expect(find.text('a rollout is running'), findsOneWidget);

      await tapKey(tester, 'fleet-filter-state');
      await tester.tap(find.text('failed').last);
      await tester.pumpAndSettle();
      expect(
        s.requests
            .lastWhere((r) => r.url.path.endsWith('/fleet/hosts'))
            .url
            .queryParameters['state'],
        'failed',
      );
    },
  );

  testWidgets('a member sees the fleet and changes nothing', (tester) async {
    await fleet(tester, serve(role: 'member'));
    expect(find.byKey(const Key('fleet-policy-edit')), findsNothing);
    await tapKey(tester, 'fleet-h1');
    expect(find.byKey(const Key('fleet-host-hold')), findsNothing);
    expect(find.byKey(const Key('fleet-host-php')), findsNothing);
  });

  Future<void> identities(
    WidgetTester tester,
    SetupServer s, {
    Size size = const Size(375, 2400),
    double scale = 1,
  }) => showSetup(
    tester,
    s,
    HostIdentitiesScreen(
      session: s.session,
      controller: HostIdentitiesController(s.client),
    ),
    size: size,
    textScale: scale,
  );

  testWidgets('a decision names the key, and is asked about first', (
    tester,
  ) async {
    final s = serve();
    await identities(tester, s);
    final other = 'cd' * 32;
    await tapKey(tester, 'identity-approve-$other');
    expect(s.changes, isEmpty);
    await tapKey(tester, 'security-confirm');
    expect(s.bodyOf('POST host-identity/hosts/h1/approve'), {
      'fingerprint': other,
    });
    await tapKey(tester, 'identity-reject-$other');
    await tapKey(tester, 'security-confirm');
    await tapKey(tester, 'identity-approve-host');
    await tapKey(tester, 'security-confirm');
    expect(s.bodyOf('POST host-identity/hosts/h1/approve'), {
      'fingerprint': 'ab' * 32,
    });
    await tapKey(tester, 'identity-revoke');
    await tapKey(tester, 'security-confirm');
    await tapKey(tester, 'identity-forget');
    await tapKey(tester, 'security-confirm');
    expect(s.changes, [
      'POST host-identity/hosts/h1/approve',
      'POST host-identity/hosts/h1/reject',
      'POST host-identity/hosts/h1/approve',
      'POST host-identity/hosts/h1/revoke',
      'DELETE host-identity/hosts/h1',
    ]);
  });

  testWidgets('enforce says first what it would refuse today', (tester) async {
    final s = serve();
    await identities(tester, s);
    await tapKey(tester, 'identity-mode');
    await tester.tap(find.text('Enforce').last);
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('identity-enforce-warning')), findsOneWidget);
    await tapKey(tester, 'identity-mode-save');
    await tapKey(tester, 'security-confirm');
    expect(s.bodyOf('PUT host-identity'), {'mode': 'enforce'});
  });

  for (final scale in [1.0, 1.3]) {
    testWidgets('everything fits a phone with text at $scale', (tester) async {
      await fleet(tester, serve(), size: _phone, scale: scale);
      await tapKey(tester, 'fleet-summary-more');
      await tapKey(tester, 'fleet-policy-edit');
      await tester.ensureVisible(find.byKey(const Key('policy-save')));
      await tester.pumpAndSettle();
      await tester.pageBack();
      await tester.pumpAndSettle();
      await tester.scrollUntilVisible(
        find.byKey(const Key('fleet-h1')),
        300,
        scrollable: find.byType(Scrollable).first,
      );
      await tapKey(tester, 'fleet-h1');
      await tester.drag(find.byType(ListView).last, const Offset(0, -900));
      await tester.pumpAndSettle();
      await identities(tester, serve(), size: _phone, scale: scale);
      await tester.drag(find.byType(Scrollable).first, const Offset(0, -900));
      await tester.pumpAndSettle();
    });
  }

  test('the rules of the policy are those of the web', () {
    expect(parseWaves('10 → 50, 100').$1, [10, 50, 100]);
    expect(parseWaves('10 → 50, 100').$2, isNull);
    expect(parseWaves('').$2, WavesProblem.empty);
    expect(parseWaves('0, 100').$2, WavesProblem.invalid);
    expect(parseWaves('50, 50, 100').$2, WavesProblem.order);
    expect(windowProblem('02:00', '24:00'), isNull);
    expect(windowProblem('24:00', '02:00'), WindowProblem.clock);
    expect(windowProblem('02:00', '02:00'), WindowProblem.equal);
    for (final v in ['0.4.0', 'v1.2.3-beta.1', ' 0.9.1 ']) {
      expect(isFleetVersion(v), isTrue, reason: v);
    }
    for (final v in ['', 'latest', '1.2', '01.2.3']) {
      expect(isFleetVersion(v), isFalse, reason: v);
    }
    final d = FleetPolicyDraft.of(FleetPolicy.fromJson(policy()));
    expect((d..halt = '12,5').toJson()['halt_failure_rate'], 0.125);
  });
}
