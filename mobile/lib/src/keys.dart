// The three kinds of key the settings tabs manage.
//
// They are three endpoints with three shapes, but one story: a list where
// every row is a credential, a form that makes one, and a value the server
// shows exactly once. The one-time value is why these controllers hold a
// `created` -- losing it means issuing another key.
import 'package:flutter/foundation.dart';

import 'api/client.dart';
import 'api/schema.g.dart';
import 'session.dart';
import 'step_up.dart';

/// What the three have in common, so the screens can be one widget.
abstract class KeysController<T> extends ChangeNotifier {
  KeysController(this.client);

  final OpenlogClient client;

  List<T> items = const [];
  bool loading = false;

  /// Which row is being revoked, or 'new' while one is being made.
  String? busy;
  SessionFailure? failure;

  /// The value the server showed once, until somebody says they have it.
  String? createdValue;
  String? createdName;

  Future<List<T>> fetch();

  Future<void> load() async {
    loading = true;
    failure = null;
    notifyListeners();
    try {
      items = await fetch();
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      failure = failureOf(e);
    } finally {
      loading = false;
      notifyListeners();
    }
  }

  void dismissCreated() {
    createdValue = null;
    createdName = null;
    notifyListeners();
  }

  /// Runs a write, then reloads the list without a spinner.
  Future<void> act(String id, Future<void> Function() call) async {
    busy = id;
    failure = null;
    notifyListeners();
    try {
      await call();
      items = await fetch();
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      failure = failureOf(e);
    } finally {
      busy = null;
      notifyListeners();
    }
  }

  /// Keeps the value the server handed over once, and reloads the list.
  Future<void> create(String name, Future<String?> Function() call) async {
    busy = 'new';
    failure = null;
    createdValue = null;
    createdName = null;
    notifyListeners();
    try {
      final value = await call();
      // Null is a real answer for an imported license key: the operator
      // chose the value, so there is nothing for the server to reveal.
      createdValue = value;
      createdName = name;
      items = await fetch();
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      failure = failureOf(e);
    } finally {
      busy = null;
      notifyListeners();
    }
  }

  SessionFailure failureOf(ApiException e) =>
      changeFailureOf(e).kind == 'sectionForbidden'
      ? const SessionFailure('keysForbidden', '')
      : changeFailureOf(e);
}

/// What the server takes as the value of a license key of one's own
/// (docs/contracts/api.md), as `web/src/api/licenseKeyValue.ts` has it.
const customKeyMin = 16, customKeyMax = 256;

enum CustomKeyProblem { length, chars }

CustomKeyProblem? customKeyProblem(String value) =>
    !RegExp(r'^[\x21\x23-\x26\x28-\x5b\x5d-\x7e]*$').hasMatch(value)
    ? CustomKeyProblem.chars
    : value.length < customKeyMin || value.length > customKeyMax
    ? CustomKeyProblem.length
    : null;

class LicenseKeysController extends KeysController<LicenseKey> {
  LicenseKeysController(super.client);

  @override
  Future<List<LicenseKey>> fetch() async =>
      (await client.licenseKeys()).licenseKeys;

  /// With [value] the key has that value, and nothing is shown afterwards.
  Future<void> add(String name, {String? value}) => create(name, () async {
    final made = await client.createLicenseKey(name, value: value);
    return made.key;
  });

  Future<void> revoke(String id) => act(id, () => client.revokeLicenseKey(id));
}

class ApiKeysController extends KeysController<APIKey> {
  ApiKeysController(super.client);

  @override
  Future<List<APIKey>> fetch() async => (await client.apiKeys()).apiKeys;

  Future<void> add(String name, String role, {DateTime? expiresAt}) =>
      create(name, () async {
        final made = await client.createApiKey(
          name: name,
          role: role,
          expiresAt: expiresAt,
        );
        return made.key;
      });

  Future<void> revoke(String id) => act(id, () => client.revokeApiKey(id));
}

class BrowserKeysController extends KeysController<BrowserKey> {
  BrowserKeysController(super.client);

  @override
  Future<List<BrowserKey>> fetch() async =>
      (await client.browserKeys()).browserKeys;

  Future<void> add(BrowserKeyDraft d) => create(
    d.name.trim(),
    () async => (await client.createBrowserKey(d.toJson())).key,
  );

  Future<void> change(String id, BrowserKeyDraft d) =>
      act(id, () => client.updateBrowserKey(id, d.toJson()));

  Future<void> revoke(String id) => act(id, () => client.revokeBrowserKey(id));
}

/// The form of a browser key, with the limits that the server has
/// (internal/auth/browserkeys.go).
class BrowserKeyDraft {
  BrowserKeyDraft();

  BrowserKeyDraft.of(BrowserKey k)
    : name = k.name,
      serviceName = k.serviceName,
      environment = k.environment,
      mobile = k.kind == BrowserKeyKind.mobile,
      origins = k.origins.join('\n'),
      appIds = k.appIds.join('\n'),
      rateLimit = '${k.rateLimitPerMinute}',
      sampleRate = _plain(k.sampleRate),
      analyticsMode = k.analyticsMode?.wire ?? 'off';

  static const minRate = 60, maxRate = 10000000;

  static String _plain(double v) =>
      v == v.roundToDouble() ? '${v.round()}' : '$v';

  String name = '';
  String serviceName = '';
  String environment = '';
  bool mobile = false;
  String origins = '';
  String appIds = '';
  String rateLimit = '6000';
  String sampleRate = '1';
  String analyticsMode = 'visitors';

  List<String> get allowlist => parseAllowlist(mobile ? appIds : origins);

  bool get rateWrong {
    final v = int.tryParse(rateLimit.trim());
    return v == null || v < minRate || v > maxRate;
  }

  double? get _sample =>
      double.tryParse(sampleRate.trim().replaceAll(',', '.'));

  bool get sampleWrong {
    final v = _sample;
    return v == null || !v.isFinite || v <= 0 || v > 1;
  }

  bool get complete =>
      name.trim().isNotEmpty &&
      serviceName.trim().isNotEmpty &&
      allowlist.isNotEmpty &&
      !rateWrong &&
      !sampleWrong;

  /// Exactly the list that belongs to the kind: the server takes no other.
  Map<String, Object?> toJson() => {
    'name': name.trim(),
    'service_name': serviceName.trim(),
    if (environment.trim().isNotEmpty) 'environment': environment.trim(),
    'kind': mobile ? 'mobile' : 'browser',
    mobile ? 'app_ids' : 'origins': allowlist,
    'rate_limit_per_minute': int.parse(rateLimit.trim()),
    'sample_rate': _sample,
    'analytics_mode': analyticsMode,
  };
}

/// The origins or app ids as typed: one per line, or separated by commas or spaces.
List<String> parseAllowlist(String text) => [
  for (final part in text.split(RegExp(r'[\s,]+')))
    if (part.trim().isNotEmpty) part.trim(),
];

/// The source maps the server keeps to un-minify browser stacks.
///
/// The same shape as the key tabs minus the form: a phone has no build
/// output to upload, so this lists what is stored and removes one.
class SourceMapsController extends KeysController<SourceMap> {
  SourceMapsController(super.client);

  @override
  Future<List<SourceMap>> fetch() async =>
      (await client.sourceMaps()).sourceMaps;

  Future<void> remove(String id) => act(id, () => client.deleteSourceMap(id));
}
