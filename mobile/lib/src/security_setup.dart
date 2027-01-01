// What the security setup screens read and compute: firewalls, addresses,
// Telegram accounts, notes for reviews, and the command that sets a scanner
// up. The computed parts are those of the web console
// (`web/src/lib/scanner-setup.ts`), with the same examples in their tests.
import 'api/client.dart';
import 'api/schema.g.dart';
import 'detail.dart';

/// A page of settings that an older server does not have.
abstract class SetupController<T> extends DetailController<T> {
  SetupController(this.client);

  final OpenlogClient client;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;
}

class FirewallsController extends SetupController<SecurityFirewallList> {
  FirewallsController(super.client);

  @override
  Future<SecurityFirewallList> fetch() => client.securityFirewalls();
}

class AddressSettingsController
    extends SetupController<SecurityAddressSettings> {
  AddressSettingsController(super.client);

  @override
  Future<SecurityAddressSettings> fetch() => client.securityAddressSettings();
}

class TelegramLinksController extends SetupController<SecurityTelegram> {
  TelegramLinksController(super.client);

  @override
  Future<SecurityTelegram> fetch() => client.securityTelegram();
}

class ReviewNotesController extends SetupController<List<SecurityReviewNote>> {
  ReviewNotesController(super.client);

  @override
  Future<List<SecurityReviewNote>> fetch() => client.securityReviewNotes();
}

/// How soon findings are to be fixed, and where, when and in which language they
/// are sent.
class FindingSettingsController extends SetupController<SecuritySettings> {
  FindingSettingsController(super.client);

  /// The channels to choose from. Without them a save could drop the chosen
  /// ones unseen, so the page does not open without them either.
  List<AlertChannel> channels = const [];

  @override
  Future<SecuritySettings> fetch() async {
    final settings = await client.securitySettings();
    channels = (await client.alertChannels()).channels;
    return settings;
  }

  /// Sends what a person changed. The settings are read again first, so that
  /// what somebody else changed meanwhile stays.
  Future<void> save(Map<String, Object?> changed) async {
    final now = await client.securitySettings();
    final known = {
      for (final c in (await client.alertChannels()).channels) c.id,
    };
    final next = {...now.toJson(), ...changed};
    await client.updateSecuritySettings({
      ...next,
      // The server refuses the whole when a channel was deleted.
      'channel_ids': [
        for (final id in next['channel_ids']! as List)
          if (known.contains(id)) id,
      ],
    });
  }
}

/// Somebody else reads the bot of a channel, in the words of the server
/// (internal/alert/notify/telegram_bot.go). An account linked there would lose
/// its commands to the other program.
bool telegramBotIsShared(String error) =>
    error.startsWith('another program reads the updates of this bot');

/// Items of a list that is typed with spaces, commas or new lines between.
List<String> typedList(String text) => [
  for (final x in text.split(RegExp(r'[\s,]+')))
    if (x.isNotEmpty) x,
];

const _releases = 'https://github.com/onuragtas/openlog/releases';
final _release = RegExp(r'^\d+\.\d+\.\d+(-(alpha|beta|rc)[0-9A-Za-z.]*)?$');

/// The installer of the running version, which knows what this server can do;
/// the newest one for a build that is no release.
String installerUrl(String version) => _release.hasMatch(version)
    ? '$_releases/download/v$version/install-server.sh'
    : '$_releases/latest/download/install-server.sh';

/// The command that sets a scanner up, or updates it without a [code]. It is
/// pasted into a root shell, so it holds nothing that a shell could read
/// differently. Null when a part is not what it has to be: then there is
/// nothing safe to paste.
String? scannerCommand({
  String version = '',
  String? code,
  String? apiUrl,
  bool openvas = false,
}) {
  if (code != null && !RegExp(r'^ole_[0-9a-f]{48}$').hasMatch(code)) {
    return null;
  }
  if (apiUrl != null &&
      !RegExp(r'^https?://[A-Za-z0-9.-]+(:\d+)?$').hasMatch(apiUrl)) {
    return null;
  }
  final args = [
    code == null ? '--scanner' : '--scanner-code $code',
    if (apiUrl != null) '--api-url $apiUrl',
    if (openvas) '--openvas',
  ];
  return 'curl -fsSL ${installerUrl(version)} | sudo sh -s -- ${args.join(' ')}';
}

/// An address that means another machine when it is used from there.
bool isLoopback(String url) {
  final host = Uri.tryParse(url)?.host ?? '';
  return host == 'localhost' ||
      host.endsWith('.localhost') ||
      host == '::1' ||
      host.startsWith('127.');
}

/// The address of a server without a path, as a browser would name it.
String originOf(String url) {
  final u = Uri.tryParse(url);
  return u == null || u.host.isEmpty ? url : u.origin;
}
