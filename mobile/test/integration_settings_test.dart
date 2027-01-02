// Telling an integration how to reach its service: what a save sends,
// and what "saved" means afterwards.
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/integration_settings.dart';

import 'fake_server.dart';

Map<String, Object?> setting({
  String id = 's1',
  String integration = 'redis',
  String instance = '/usr/bin/redis-server',
  bool passwordSet = true,
  bool enabled = true,
}) => {
  'id': id,
  'host_id': 'h1',
  'integration': integration,
  'match': {
    'port': null,
    'container': '',
    'endpoint': '',
    'instance': instance,
  },
  'enabled': enabled,
  'endpoint': '127.0.0.1:6379',
  'username': 'stats',
  'password_set': passwordSet,
  'database': '',
  'databases': <String>[],
  'created_at': '2026-10-01T09:00:00.000000000Z',
  'updated_at': '2026-10-01T09:00:00.000000000Z',
  'updated_by_email': 'owner@example.com',
};

Map<String, Object?> host({
  String revision = 'sha256:a',
  String applied = 'sha256:a',
  bool remoteOff = false,
  String? withheld,
}) => {
  'host_id': 'h1',
  'passwords_withheld': ?withheld,
  'revision': revision,
  'applied_revision': applied,
  'applied_at': '2026-10-10T09:00:00.000000000Z',
  'remote_config_disabled': remoteOff,
};

void main() {
  group('which fields an integration has', () {
    test('docker has none, redis has three, postgres has four', () {
      expect(isConfigurable('docker'), isFalse);
      expect(isConfigurable('iis'), isFalse);
      expect(configFields['redis'], ['endpoint', 'username', 'password']);
      expect(configFields['postgresql']!.length, 4);
    });
  });

  group('how far a saved change has got', () {
    test('nothing saved and nothing pending is idle', () {
      expect(
        applyPhase(IntegrationSettingsHost.fromJson(host()), false),
        ApplyPhase.idle,
      );
    });

    test('a revision the agent has not reported is on its way', () {
      expect(
        applyPhase(
          IntegrationSettingsHost.fromJson(
            host(revision: 'sha256:b', applied: 'sha256:a'),
          ),
          true,
        ),
        ApplyPhase.sent,
      );
    });

    test('an agent with remote config off will never apply it', () {
      expect(
        applyPhase(
          IntegrationSettingsHost.fromJson(host(remoteOff: true)),
          true,
        ),
        ApplyPhase.disabled,
      );
    });

    test('passwords that are held back are not on their way', () {
      IntegrationSettingsHost h(String applied, String? withheld) =>
          IntegrationSettingsHost.fromJson(
            host(revision: 'sha256:b', applied: applied, withheld: withheld),
          );
      expect(
        applyPhase(h('sha256:a', 'not_approved'), true),
        ApplyPhase.passwordsNotApproved,
      );
      expect(applyPhase(h('sha256:a', 'newer'), true), ApplyPhase.sent);
      // The agent has them already and keeps them.
      expect(applyPhase(h('sha256:b', 'no_key'), false), ApplyPhase.idle);
    });

    test('a saved password does not follow the setting to a new place', () {
      bool needed(void Function(IntegrationDraft) change) {
        final d = IntegrationDraft.of(IntegrationSetting.fromJson(setting()));
        change(d);
        return d.passwordNeeded;
      }

      expect(needed((d) {}), isFalse);
      expect(needed((d) => d.endpoint = '192.0.2.1:6379'), isTrue);
      expect(needed((d) => d.endpoint = ''), isTrue);
      expect(needed((d) => d.hostId = null), isTrue);
      expect(needed((d) => d.port = '6380'), isTrue);
      expect(
        needed(
          (d) => d
            ..endpoint = '192.0.2.1:6379'
            ..password = 'x',
        ),
        isFalse,
      );
      expect(
        needed(
          (d) => d
            ..endpoint = '192.0.2.1:6379'
            ..clearPassword = true,
        ),
        isFalse,
      );
      expect(IntegrationDraft(integration: 'redis').passwordNeeded, isFalse);
    });

    test('an endpoint is a page or a place, by integration', () {
      expect(endpointError('nginx', ''), isNull);
      expect(endpointError('nginx', 'http://127.0.0.1/status'), isNull);
      expect(endpointError('nginx', '127.0.0.1:80'), 'url');
      expect(endpointError('redis', '127.0.0.1:6379'), isNull);
      expect(endpointError('redis', '[::1]:6379'), isNull);
      expect(endpointError('redis', 'http://127.0.0.1:6379'), 'hostPort');
      expect(endpointError('redis', '127.0.0.1:70000'), 'hostPort');
      expect(endpointError('mysql', 'unix:/run/mysqld.sock'), isNull);
      expect(endpointError('mysql', 'unix:run'), 'hostPort');
      expect(endpointError('haproxy', 'unix:/run/haproxy.sock'), isNull);
    });
  });

  test('a setting is sent with what its integration uses', () {
    final created =
        IntegrationDraft(
            hostId: 'h1',
            integration: 'redis',
            instance: '/usr/bin/redis-server',
          )
          ..endpoint = ' 127.0.0.1:6379 '
          ..username = 'stats'
          ..password = 'hunter2';
    expect(created.toInput(), {
      'host_id': 'h1',
      'integration': 'redis',
      'match': {'instance': '/usr/bin/redis-server'},
      'enabled': true,
      'endpoint': '127.0.0.1:6379',
      'username': 'stats',
      'password': 'hunter2',
    });

    final stored = IntegrationDraft.of(IntegrationSetting.fromJson(setting()));
    // An empty password box keeps what is stored; clearing is a choice.
    expect(stored.toInput()['password'], isNull);
    expect((stored..clearPassword = true).toInput()['password'], '');
  });

  test('the switch of a host keeps no setting that says nothing', () async {
    final sent = <String>[];
    var items = <Map<String, Object?>>[];
    final server = await FakeServer.start((req, seen) {
      if (seen.method == 'GET') {
        writeJson(req, 200, {'items': items, 'host': host()});
        return;
      }
      sent.add('${seen.method} ${seen.body}');
      seen.method == 'DELETE'
          ? req.response.statusCode = 204
          : writeJson(req, 200, setting());
    });
    addTearDown(server.stop);
    final c = IntegrationSettingsController(
      OpenlogClient(baseUrl: server.baseUrl)..token = 'olm_x',
      hostId: 'h1',
    );

    await c.load();
    expect(c.enabledOnHost('docker'), isTrue);
    await c.setEnabledOnHost('docker', on: false);
    expect(
      sent.last,
      'POST {"host_id":"h1","integration":"docker","enabled":false}',
    );

    final off = {
      ...setting(
        integration: 'docker',
        instance: '',
        passwordSet: false,
        enabled: false,
      ),
      'endpoint': '',
      'username': '',
    };
    items = [off];
    await c.load();
    expect(c.enabledOnHost('docker'), isFalse);
    await c.setEnabledOnHost('docker', on: true);
    expect(sent.last, 'DELETE ');

    // Off for every host: then "on" here has to be written down.
    items = [
      {...off, 'id': 's2', 'host_id': null},
      off,
    ];
    await c.load();
    await c.setEnabledOnHost('docker', on: true);
    expect(sent.last, startsWith('PUT '));
    expect(sent.last, contains('"enabled":true'));
  });
}
