// The settings of the installation itself (docs/operations/server-health.md,
// D-168): the heartbeat, sign-up, who is told about problems, the backups and
// when openlog-updater works.
import 'dart:async';

import 'api/client.dart';
import 'api/schema.g.dart';
import 'detail.dart';

/// A backup somebody asked for that openlog-updater has not finished.
bool backupRunning(InstallationBackupRequest? r) =>
    r?.state == InstallationBackupRequestState.pending ||
    r?.state == InstallationBackupRequestState.running;

/// Set in the environment of the server, where it wins over a console.
bool fixedByServer(InstallationSettingSource? source) =>
    source == InstallationSettingSource.environment;

/// The private key in what somebody entered: the key alone, or the whole file.
String privateKeyIn(String text) =>
    RegExp(
      'AGE-SECRET-KEY-1[0-9A-Z]+',
      caseSensitive: false,
    ).firstMatch(text)?[0]?.toUpperCase() ??
    '';

/// Whether the server asks for the secret key again: it was given for one
/// address and one access key.
bool s3SecretNeeded(
  InstallationBackupTarget? stored, {
  required String url,
  required String key,
}) =>
    key.trim().isNotEmpty &&
    !(stored != null &&
        stored.secretSet &&
        stored.url == url.trim() &&
        stored.accessKeyId == key.trim());

class InstallationController extends DetailController<InstallationSettings> {
  InstallationController(this.client, {this.poll = const Duration(seconds: 3)});

  final OpenlogClient client;

  /// How often to look while a backup is being made.
  final Duration poll;
  Timer? _timer;
  bool _disposed = false;

  @override
  String get forbiddenKind => 'installationForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<InstallationSettings> fetch() async {
    final next = await client.installationSettings();
    _follow(next);
    return next;
  }

  @override
  void notifyListeners() {
    if (!_disposed) super.notifyListeners();
  }

  void _follow(InstallationSettings s) {
    _timer?.cancel();
    if (!_disposed && backupRunning(s.backup.lastRequest)) {
      _timer = Timer(poll, refresh);
    }
  }

  /// Changes what is in [patch] and nothing else.
  Future<void> change(Map<String, Object?> patch) async {
    final next = await client.updateInstallation(patch);
    value = next;
    _follow(next);
    notifyListeners();
  }

  Future<void> backup({bool test = false}) async {
    await (test ? client.testBackup() : client.runBackup());
    await refresh();
  }

  @override
  void dispose() {
    _disposed = true;
    _timer?.cancel();
    super.dispose();
  }
}
