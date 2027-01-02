// SLOs, job monitors, synthetic checks, cloud connections and integration
// settings, written on a phone.
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/discovery.dart';
import 'package:openlog_mobile/src/integration_settings.dart';
import 'package:openlog_mobile/src/monitor_forms.dart';
import 'package:openlog_mobile/src/ui/cloud_form_screen.dart';
import 'package:openlog_mobile/src/ui/cloud_screen.dart';
import 'package:openlog_mobile/src/ui/integration_form_screen.dart';
import 'package:openlog_mobile/src/ui/monitor_form_screens.dart';
import 'package:openlog_mobile/src/ui/monitor_screens.dart';

import 'forms_harness.dart';
import 'setup_harness.dart';

const _monitor = {
  'id': 'j1',
  'name': 'Backup',
  'description': '',
  'kind': 'cron',
  'cron': '0 3 * * *',
  'time_zone': 'Europe/Istanbul',
  'interval_seconds': 0,
  'grace_seconds': 300,
  'enabled': true,
  'tags': ['db'],
  'ping_url': 'https://apm.example.com/api/v1/jobs/ping/t0ken',
  'created_by_email': '',
  'updated_by_email': '',
  'created_at': at,
  'updated_at': at,
  'state': {
    'status': 'success',
    'late': false,
    'expected_at': at,
    'last_message': '',
    'last_duration_ms': 10.0,
    'last_exit_code': 0,
    'consecutive_failures': 0,
  },
};

const _summary = {
  'runs': 1,
  'failures': 0,
  'missed': 0,
  'avg_ms': 10.0,
  'max_ms': 10.0,
};

const _check = {
  'id': 'k1',
  'name': 'Health',
  'type': 'http',
  'enabled': true,
  'url': 'https://shop.example.com/health',
  'method': 'POST',
  'headers': {'X-Api-Version': '2'},
  'secret_headers': ['Authorization', 'X-Token'],
  'body': '{}',
  'expected_status': [200],
  'assertion_type': 'json_path',
  'assertion_path': 'data.status',
  'assertion_value': 'ok',
  'timeout_ms': 5000,
  'interval_seconds': 60,
  'locations': ['local'],
  'target': '',
  'dns_record_type': '',
  'dns_expected': <String>[],
  'tls_warning_days': 0,
  'created_by_email': '',
  'updated_by_email': '',
  'created_at': at,
  'updated_at': at,
  'status': <Object?>[],
};

const _connection = {
  'id': 'x1',
  'name': 'Prod',
  'provider': 'aws',
  'ingest_mode': 'poll',
  'enabled': true,
  'scopes': ['eu-central-1', 'us-east-1'],
  'services': ['rds'],
  'poll_interval_seconds': 300,
  'max_metrics_per_poll': 5000,
  'max_api_calls_per_poll': 200,
  'credentials_set': true,
  'credentials_key_id': 'k',
  'created_by_email': '',
  'updated_by_email': '',
  'created_at': at,
  'updated_at': at,
  'status': <Object?>[],
};

Map<String, Object?> _setting({String? host}) => {
  'id': 'i1',
  'host_id': host,
  'integration': 'redis',
  'match': {'port': 6380, 'container': '', 'endpoint': '', 'instance': ''},
  'enabled': true,
  'endpoint': '127.0.0.1:6380',
  'username': 'stats',
  'password_set': true,
  'database': '',
  'databases': <String>[],
  'created_at': at,
  'updated_at': at,
  'updated_by_email': '',
};

SetupServer _server() => formServer((r) {
  final path = r.url.path.replaceFirst('/api/v1/', '');
  return switch ((r.method, path)) {
    ('GET', 'jobs/monitors/j1/runs') => (
      200,
      {'monitor': _monitor, 'runs': <Object?>[], 'summary': _summary},
    ),
    ('GET', 'jobs/monitors') => (200, {'monitors': <Object?>[]}),
    ('POST', 'jobs/monitors') => (201, _monitor),
    ('GET', 'cloud/providers') => (
      200,
      {
        'secrets_configured': true,
        'test_supported': true,
        'providers': [
          {
            'id': 'aws',
            'scope_label': 'region',
            'credentials': [
              {'key': 'access_key_id', 'required': true, 'secret': false},
              {'key': 'secret_access_key', 'required': true, 'secret': true},
            ],
            'services': [
              {'id': 'rds', 'metrics': 9},
              {'id': 's3', 'metrics': 4},
            ],
          },
          {
            'id': 'gcp',
            'scope_label': 'project',
            'credentials': [
              {'key': 'client_email', 'required': true, 'secret': false},
              {'key': 'private_key', 'required': true, 'secret': true},
            ],
            'services': [
              {'id': 'cloud_sql', 'metrics': 5},
            ],
          },
        ],
      },
    ),
    ('POST', 'cloud/connections/test') => (
      200,
      {'ok': false, 'error': 'InvalidClientTokenId'},
    ),
    ('GET', 'cloud/connections') => (
      200,
      {
        'connections': [_connection],
        'secrets_configured': true,
      },
    ),
    ('GET', 'cloud/connections/x1/runs') => (
      200,
      {'connection': _connection, 'runs': <Object?>[]},
    ),
    ('GET', 'integrations/settings') => (
      200,
      {
        'items': [_setting()],
        'host': {
          'host_id': 'h1',
          'revision': 'a',
          'applied_revision': 'a',
          'remote_config_disabled': false,
        },
      },
    ),
    ('POST' || 'PUT', final p) when p.startsWith('integrations/') => (
      200,
      _setting(),
    ),
    ('GET', final p) when p.startsWith('hosts/') => (404, null),
    ('GET', _) => null,
    _ => (204, null),
  };
});

final _nginx = instanceOf(
  hostId: 'h1',
  hostName: 'web-1',
  key: '/usr/sbin/nginx',
  data: {
    'name': 'nginx',
    'instance': '/usr/sbin/nginx',
    'integration': {
      'id': 'nginx',
      'status': 'needs_configuration',
      'error': 'no status page',
      'hint': 'integrations:\n  nginx:\n    endpoint: http://127.0.0.1/status',
    },
  },
)!;

void main() {
  for (final (locale, scale) in const [('en', 1.0), ('tr', 1.3)]) {
    testWidgets('the monitor forms fit a phone ($locale, $scale)', (
      tester,
    ) async {
      final server = _server();
      await showForm(
        tester,
        server,
        (s) => SloFormScreen(session: server.session, client: s.client),
        locale: locale,
        textScale: scale,
      );
      await tapKey(tester, 'edit-save');
      expect(find.byKey(const Key('edit-problem')), findsOneWidget);
      expect(tester.takeException(), isNull);

      await showForm(
        tester,
        server,
        (s) => JobFormScreen(session: server.session, client: s.client),
        locale: locale,
        textScale: scale,
      );
      await tapKey(tester, 'edit-save');
      expect(tester.takeException(), isNull);
    });

    for (final kind in syntheticKinds) {
      testWidgets('the $kind check fits a phone ($locale, $scale)', (
        tester,
      ) async {
        final server = _server();
        await showForm(
          tester,
          server,
          (s) => SyntheticFormScreen(
            session: server.session,
            client: s.client,
            check: SyntheticCheck.fromJson({..._check, 'type': kind}),
          ),
          locale: locale,
          textScale: scale,
        );
        await tapKey(tester, 'edit-save');
        expect(tester.takeException(), isNull);
      });
    }

    testWidgets('the cloud and integration forms fit ($locale, $scale)', (
      tester,
    ) async {
      final server = _server();
      await showForm(
        tester,
        server,
        (s) => CloudFormScreen(session: server.session, client: s.client),
        locale: locale,
        textScale: scale,
      );
      await tapKey(tester, 'edit-save');
      expect(find.byKey(const Key('edit-problem')), findsOneWidget);
      expect(tester.takeException(), isNull);

      await showForm(
        tester,
        server,
        (s) => IntegrationSettingsScreen(
          session: server.session,
          client: s.client,
          manages: true,
        ),
        locale: locale,
        textScale: scale,
      );
      await tapKey(tester, 'integration-setting-i1');
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('an SLO is created', (tester) async {
    final server = _server();
    await showForm(
      tester,
      server,
      (s) => SloFormScreen(session: server.session, client: s.client),
    );
    await type(tester, 'slo-name', 'Checkout');
    await type(tester, 'slo-service', 'checkout');
    await choose(tester, 'slo-sli', 'Latency');
    await type(tester, 'slo-latency', '250');
    await choose(tester, 'slo-window', '7 d');
    await tapKey(tester, 'edit-save');
    final sent = server.bodyOf('POST slos');
    expect(sent['latency_threshold_ms'], 250);
    expect(sent['window_days'], 7);
    expect(find.byType(SloFormScreen), findsNothing);
  });

  testWidgets('a new job takes the zone of the phone', (tester) async {
    final server = _server();
    await showForm(
      tester,
      server,
      (s) => JobFormScreen(session: server.session, client: s.client),
    );
    await type(tester, 'job-name', 'Backup');
    await type(tester, 'job-grace', '10');
    await tapKey(tester, 'edit-save');
    final sent = server.bodyOf('POST jobs/monitors');
    expect(sent['time_zone'], 'Europe/Istanbul');
    expect(sent['grace_seconds'], 600);
  });

  testWidgets('the command of a job is copied, and its address replaced', (
    tester,
  ) async {
    final copied = <String>[];
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      SystemChannels.platform,
      (call) async {
        if (call.method == 'Clipboard.setData') {
          copied.add((call.arguments as Map)['text'] as String);
        }
        return null;
      },
    );
    final server = _server();
    await showForm(
      tester,
      server,
      (s) => JobScreen(
        session: server.session,
        sections: s,
        id: 'j1',
        name: 'Backup',
      ),
    );
    await tapKey(tester, 'job-copy-command');
    expect(copied.single, pingCommand('${_monitor['ping_url']}'));

    await tapKey(tester, 'record-menu');
    await tapKey(tester, 'record-rotate');
    expect(server.changes, isEmpty);
    await tapKey(tester, 'delete-confirm');
    expect(server.changes, ['POST jobs/monitors/j1/rotate']);

    await tapKey(tester, 'record-menu');
    await tapKey(tester, 'record-delete');
    await tapKey(tester, 'delete-confirm');
    expect(server.changes.last, 'DELETE jobs/monitors/j1');
    expect(find.byType(JobScreen), findsNothing);
  });

  testWidgets('a viewer is not offered to change a job', (tester) async {
    final server = _server();
    await showForm(
      tester,
      server,
      (s) => JobScreen(
        session: server.session,
        sections: s,
        id: 'j1',
        name: 'Backup',
      ),
      role: Role.viewer,
    );
    expect(find.text('Backup'), findsOneWidget);
    expect(find.byKey(const Key('record-menu')), findsNothing);
  });

  testWidgets('the hidden headers of a check stay, or are removed by name', (
    tester,
  ) async {
    final server = _server();
    await showForm(
      tester,
      server,
      (s) => SyntheticFormScreen(
        session: server.session,
        client: s.client,
        check: SyntheticCheck.fromJson(_check),
      ),
    );
    await tester.ensureVisible(
      find.byKey(const Key('synthetic-secret-X-Token')),
    );
    await tester.pumpAndSettle();
    await tester.tap(
      find.descendant(
        of: find.byKey(const Key('synthetic-secret-X-Token')),
        matching: find.byType(TextButton),
      ),
    );
    await tester.pumpAndSettle();
    await tapKey(tester, 'edit-save');
    final sent = server.bodyOf('PUT synthetics/checks/k1');
    expect(sent['secret_headers'], ['Authorization']);
    expect(sent['headers'], {'X-Api-Version': '2'});
    expect(sent['assertion_path'], 'data.status');
    expect(sent['locations'], ['local']);
  });

  testWidgets('cloud credentials are tested before they are stored', (
    tester,
  ) async {
    final server = _server();
    await showForm(
      tester,
      server,
      (s) => CloudFormScreen(session: server.session, client: s.client),
    );
    await type(tester, 'cloud-name', 'Prod');
    await choose(tester, 'cloud-provider', 'Google Cloud');
    await type(tester, 'cloud-scopes', 'my-project');
    await tapKey(tester, 'cloud-service-cloud_sql');
    await type(tester, 'cloud-credential-client_email', 'a@example.com');
    const pem = '-----BEGIN PRIVATE KEY-----\nabc\n-----END PRIVATE KEY-----';
    await type(tester, 'cloud-credential-private_key', pem);
    await tapKey(tester, 'cloud-test');
    final tested = server.bodyOf('POST cloud/connections/test');
    expect(tested['scope'], 'my-project');
    expect(tested.containsKey('connection_id'), isFalse);
    expect(find.text('InvalidClientTokenId'), findsOneWidget);

    await tapKey(tester, 'edit-save');
    final sent = server.bodyOf('POST cloud/connections');
    // A key has lines, and they have to arrive.
    expect(sent['credentials'], {
      'client_email': 'a@example.com',
      'private_key': pem,
    });
    expect(sent['services'], ['cloud_sql']);
  });

  testWidgets('a stored connection keeps its credentials', (tester) async {
    final server = _server();
    await showForm(
      tester,
      server,
      (s) => CloudConnectionScreen(
        session: server.session,
        sections: s,
        connection: CloudConnection.fromJson(_connection),
      ),
    );
    await tapKey(tester, 'record-menu');
    await tapKey(tester, 'record-edit');
    await tapKey(tester, 'cloud-test');
    expect(server.bodyOf('POST cloud/connections/test')['connection_id'], 'x1');
    await type(tester, 'cloud-name', 'Production');
    await tapKey(tester, 'edit-save');
    final sent = server.bodyOf('PUT cloud/connections/x1');
    expect(sent['credentials'], isNull);
    expect(sent['name'], 'Production');

    await choose(tester, 'cloud-run-scope', 'us-east-1');
    expect(server.requests.last.url.queryParameters['scope'], 'us-east-1');
    await tapKey(tester, 'record-menu');
    await tapKey(tester, 'record-delete');
    await tapKey(tester, 'delete-confirm');
    expect(server.changes.last, 'DELETE cloud/connections/x1');
  });

  testWidgets('a discovered integration is configured', (tester) async {
    final server = _server();
    final host = IntegrationSettingsController(server.client, hostId: 'h1');
    addTearDown(host.dispose);
    await showForm(
      tester,
      server,
      (s) => Scaffold(
        body: Builder(
          builder: (context) => TextButton(
            onPressed: () => editIntegration(
              context,
              session: server.session,
              controller: host,
              instance: _nginx,
            ),
            child: const Text('configure'),
          ),
        ),
      ),
    );
    await tester.tap(find.text('configure'));
    await tester.pumpAndSettle();
    expect(find.text('no status page'), findsOneWidget);
    await tapKey(tester, 'integration-manual');
    expect(find.textContaining('/etc/openlog-infra-agent'), findsOneWidget);
    expect(tester.takeException(), isNull);

    await tapKey(tester, 'integration-host-toggle');
    expect(server.bodyOf('POST integrations/settings'), {
      'host_id': 'h1',
      'integration': 'nginx',
      'enabled': false,
    });

    await type(tester, 'integration-endpoint', '127.0.0.1:80');
    await tapKey(tester, 'edit-save');
    expect(find.text('Enter an http:// or https:// URL.'), findsOneWidget);
    await type(tester, 'integration-endpoint', 'http://127.0.0.1/status');
    await tapKey(tester, 'edit-save');
    expect(server.bodyOf('POST integrations/settings'), {
      'host_id': 'h1',
      'integration': 'nginx',
      'match': {'instance': '/usr/sbin/nginx'},
      'enabled': true,
      'endpoint': 'http://127.0.0.1/status',
    });
    expect(host.saved, isTrue);
  });

  testWidgets('a default for all hosts is changed and deleted', (tester) async {
    final server = _server();
    await showForm(
      tester,
      server,
      (s) => IntegrationSettingsScreen(
        session: server.session,
        client: s.client,
        manages: true,
      ),
    );
    expect(find.textContaining('All hosts'), findsWidgets);
    await tapKey(tester, 'integration-setting-i1');
    await type(tester, 'integration-endpoint', '127.0.0.1:6381');
    // The stored password does not go to a new place.
    await tapKey(tester, 'edit-save');
    expect(server.changes, isEmpty);
    await type(tester, 'integration-password', 'hunter2');
    await tapKey(tester, 'edit-save');
    final sent = server.bodyOf('PUT integrations/settings/i1');
    expect(sent['host_id'], isNull);
    expect(sent['match'], {'port': 6380});
    expect(sent['password'], 'hunter2');

    await tapKey(tester, 'integration-setting-i1');
    await tapKey(tester, 'record-menu');
    await tapKey(tester, 'record-delete');
    await tapKey(tester, 'delete-confirm');
    expect(server.changes.last, 'DELETE integrations/settings/i1');
  });
}
