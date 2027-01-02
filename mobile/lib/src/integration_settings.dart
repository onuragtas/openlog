// What one discovered integration needs to be told: an endpoint, a user,
// a password, a database.
//
// A port of `web/src/lib/integration-settings.ts`: which fields an
// integration uses, what a sensible endpoint looks like, and the body a
// save sends. The two have to agree, because the same setting is edited
// from both and the server replaces every non-secret field.
import 'package:flutter/foundation.dart';

import 'api/client.dart';
import 'api/schema.g.dart';
import 'session.dart';

/// The fields each integration actually uses. An integration that uses
/// none (docker, iis) is configured by the agent itself.
const configFields = <String, List<String>>{
  'nginx': ['endpoint'],
  'apache': ['endpoint'],
  'redis': ['endpoint', 'username', 'password'],
  'memcached': ['endpoint'],
  'mysql': ['endpoint', 'username', 'password'],
  'postgresql': ['endpoint', 'username', 'password', 'database'],
  'mongodb': ['endpoint', 'username', 'password', 'database'],
  'docker': <String>[],
  'mssql': ['endpoint', 'username', 'password'],
  'iis': <String>[],
  'haproxy': ['endpoint'],
  'rabbitmq': ['endpoint', 'username', 'password'],
  'elasticsearch': ['endpoint', 'username', 'password'],
  'jvm': ['endpoint', 'username', 'password'],
  'kafka': ['endpoint', 'username', 'password'],
  'php-fpm': ['endpoint'],
};

/// What an endpoint looks like for each one, as the web hints it.
const endpointPlaceholders = <String, String>{
  'nginx': 'http://127.0.0.1:8080/nginx_status',
  'apache': 'http://127.0.0.1/server-status?auto',
  'redis': '127.0.0.1:6379',
  'memcached': '127.0.0.1:11211',
  'mysql': '127.0.0.1:3306',
  'postgresql': '127.0.0.1:5432',
  'mongodb': '127.0.0.1:27017',
  'mssql': '127.0.0.1:1433',
  'haproxy': 'http://127.0.0.1:8404/;csv',
  'rabbitmq': 'http://127.0.0.1:15672',
  'elasticsearch': 'http://127.0.0.1:9200',
  'jvm': 'http://127.0.0.1:8778/jolokia',
  'kafka': 'http://127.0.0.1:8778/jolokia',
  'php-fpm': 'unix:/run/php/php8.3-fpm.sock',
};

/// Whether this integration can be configured at all from here.
bool isConfigurable(String integration) =>
    (configFields[integration] ?? const []).isNotEmpty;

/// Whether the agent takes settings for it at all: `docker` and `iis` have
/// nothing to fill in and can still be switched off.
bool isKnownIntegration(String id) => configFields.containsKey(id);

/// How far a saved change has got: the agent has to fetch it and report
/// back, which takes a sync.
enum ApplyPhase {
  /// Nothing was saved in this session, or the agent already applied it.
  idle,

  /// Saved; the host has a newer revision than the one it reported.
  sent,

  /// The agent has the revision and has not reported its status yet.
  awaitingStatus,

  /// The agent says remote configuration is off, so nothing will be
  /// applied however many times it is saved.
  disabled,

  /// Settings with a password do not reach the host, and why: waiting does
  /// not help, somebody has to do something (host-identity.md §8).
  passwordsIdentityOff,
  passwordsNoKey,
  passwordsNotApproved,
}

ApplyPhase applyPhase(IntegrationSettingsHost? host, bool saved) {
  if (host == null) return ApplyPhase.idle;
  if (host.remoteConfigDisabled) return ApplyPhase.disabled;
  if (host.appliedRevision != host.revision) {
    return switch (host.passwordsWithheld) {
      'identity_off' => ApplyPhase.passwordsIdentityOff,
      'no_key' => ApplyPhase.passwordsNoKey,
      'not_approved' => ApplyPhase.passwordsNotApproved,
      _ => ApplyPhase.sent,
    };
  }
  if (saved) return ApplyPhase.awaitingStatus;
  return ApplyPhase.idle;
}

/// The settings of one host, and the saving of one of them.
class IntegrationSettingsController extends ChangeNotifier {
  IntegrationSettingsController(this.client, {required this.hostId});

  final OpenlogClient client;
  final String hostId;

  List<IntegrationSetting> items = const [];
  IntegrationSettingsHost? host;

  bool loading = false;

  /// True once something was saved here, so the screen can say the change
  /// is on its way rather than looking like nothing happened.
  bool saved = false;

  SessionFailure? failure;

  ApplyPhase get phase => applyPhase(host, saved);

  Future<void> load() async {
    loading = true;
    failure = null;
    notifyListeners();
    try {
      final page = await client.integrationSettings(hostId: hostId);
      items = page.items;
      host = page.host;
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      failure = e.status == 403
          ? const SessionFailure('sectionForbidden', '')
          : SessionFailure('unexpected', e.message);
    } finally {
      loading = false;
      notifyListeners();
    }
  }

  /// The setting of one discovered instance on this host: the web matches
  /// it the same way -- the instance, and no port, container or endpoint
  /// match, because those are the rules somebody wrote by hand.
  IntegrationSetting? settingFor(String integration, String instance) {
    for (final s in items) {
      if (s.hostId == hostId &&
          s.integration.wire == integration &&
          s.match.instance == instance &&
          s.match.port == null &&
          s.match.container.isEmpty &&
          s.match.endpoint.isEmpty) {
        return s;
      }
    }
    return null;
  }

  /// The setting of this host for the whole integration: no match at all.
  IntegrationSetting? wholeHost(String integration) => items
      .where(
        (s) =>
            s.hostId == hostId &&
            s.integration.wire == integration &&
            !hasMatch(s.match),
      )
      .firstOrNull;

  IntegrationSetting? _allHosts(String integration) => items
      .where(
        (s) =>
            s.hostId == null &&
            s.integration.wire == integration &&
            !hasMatch(s.match),
      )
      .firstOrNull;

  /// Whether the integration is collected on this host at all: what the host's
  /// own setting says, and else the one for all hosts.
  bool enabledOnHost(String integration) =>
      (wholeHost(integration) ?? _allHosts(integration))?.enabled ?? true;

  /// Turns the integration on or off for the whole host, as the switch of the
  /// web does: a setting that only said "off" is deleted rather than kept.
  Future<void> setEnabledOnHost(String integration, {required bool on}) {
    final s = wholeHost(integration);
    if (s == null) {
      return client.createIntegrationSetting({
        'host_id': hostId,
        'integration': integration,
        'enabled': on,
      });
    }
    final plain =
        s.endpoint.isEmpty &&
        s.username.isEmpty &&
        !s.passwordSet &&
        s.database.isEmpty &&
        s.databases.isEmpty;
    if (on && plain && (_allHosts(integration)?.enabled ?? true)) {
      return client.deleteIntegrationSetting(s.id);
    }
    return client.updateIntegrationSetting(
      s.id,
      (IntegrationDraft.of(s)..enabled = on).toInput(),
    );
  }

  /// Something was saved: the host gets it at its next sync.
  Future<void> reload() {
    saved = true;
    return load();
  }
}

bool hasMatch(IntegrationMatch m) =>
    m.port != null ||
    m.container.isNotEmpty ||
    m.endpoint.isNotEmpty ||
    m.instance.isNotEmpty;

const _urlEndpoints = {
  'nginx', 'apache', 'haproxy', 'rabbitmq', 'elasticsearch', 'jvm', 'kafka', //
};

/// Why an endpoint is refused: `url` or `hostPort`, or null. Empty is fine: the
/// agent uses the one it discovered.
String? endpointError(String integration, String endpoint) {
  final v = endpoint.trim();
  if (v.isEmpty) return null;
  final socket = v.startsWith('unix:');
  // HAProxy answers on a page or on its runtime socket.
  if (_urlEndpoints.contains(integration) &&
      !(integration == 'haproxy' && socket)) {
    final uri = Uri.tryParse(v);
    final ok =
        uri != null &&
        (uri.scheme == 'http' || uri.scheme == 'https') &&
        uri.host.isNotEmpty;
    return ok ? null : 'url';
  }
  if (socket) return v.length > 6 && v[5] == '/' ? null : 'hostPort';
  final m = RegExp(
    r'^(\[[0-9a-fA-F:.]+\]|[^\s:[\]/]+):(\d{1,5})$',
  ).firstMatch(v);
  final port = int.tryParse(m?.group(2) ?? '') ?? 0;
  return port >= 1 && port <= 65535 ? null : 'hostPort';
}

/// One setting as the form has it.
class IntegrationDraft {
  IntegrationDraft({
    this.hostId,
    this.integration = 'nginx',
    this.instance = '',
  }) : stored = null;

  IntegrationDraft.of(IntegrationSetting s)
    : stored = s,
      hostId = s.hostId,
      integration = s.integration.wire,
      instance = s.match.instance,
      port = s.match.port == null ? '' : '${s.match.port}',
      container = s.match.container,
      matchEndpoint = s.match.endpoint,
      enabled = s.enabled,
      endpoint = s.endpoint,
      username = s.username,
      database = s.database;

  final IntegrationSetting? stored;

  /// Null for every host of the organization.
  String? hostId;
  String integration;

  /// What the setting is about; all of it empty is every instance.
  String instance;
  String port = '';
  String container = '';
  String matchEndpoint = '';

  bool enabled = true;
  String endpoint = '';
  String username = '';
  String password = '';
  bool clearPassword = false;
  String database = '';

  List<String> get fields => configFields[integration] ?? const [];

  /// A stored password is not sent to a new place, and the server refuses a
  /// change that would do that: it is entered again, or removed.
  bool get passwordNeeded {
    final s = stored;
    return s != null &&
        s.passwordSet &&
        fields.contains('password') &&
        !clearPassword &&
        password.isEmpty &&
        (endpoint.trim() != s.endpoint ||
            hostId != s.hostId ||
            integration != s.integration.wire ||
            instance.trim() != s.match.instance ||
            port.trim() != (s.match.port == null ? '' : '${s.match.port}') ||
            container.trim() != s.match.container ||
            matchEndpoint.trim() != s.match.endpoint);
  }

  bool get portValid {
    if (port.trim().isEmpty) return true;
    final n = int.tryParse(port.trim()) ?? 0;
    return n >= 1 && n <= 65535;
  }

  bool get valid =>
      portValid &&
      !passwordNeeded &&
      endpointError(integration, endpoint) == null;

  /// An `IntegrationSettingInput` of the contract. What the integration does
  /// not use is left out: the server refuses it.
  Map<String, Object?> toInput() => {
    'host_id': hostId,
    'integration': integration,
    'match': {
      if (port.trim().isNotEmpty) 'port': int.parse(port.trim()),
      if (container.trim().isNotEmpty) 'container': container.trim(),
      if (matchEndpoint.trim().isNotEmpty) 'endpoint': matchEndpoint.trim(),
      if (instance.trim().isNotEmpty) 'instance': instance.trim(),
    },
    'enabled': enabled,
    if (fields.contains('endpoint')) 'endpoint': endpoint.trim(),
    if (fields.contains('username')) 'username': username.trim(),
    if (fields.contains('database')) ...{
      'database': database.trim(),
      // Neither console edits the list, so it goes back as it was.
      'databases': stored?.integration.wire == integration
          ? stored!.databases
          : const <String>[],
    },
    // Write-only: "" clears, null keeps and a value replaces.
    if (fields.contains('password'))
      'password': clearPassword
          ? ''
          : password.isEmpty
          ? null
          : password,
  };
}
