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

/// The finding settings, of which the phone changes one.
class NotifySeverityController extends SetupController<SecuritySettings> {
  NotifySeverityController(super.client);

  @override
  Future<SecuritySettings> fetch() => client.securitySettings();

  /// Reads the settings again first, so that what somebody changed on the web
  /// meanwhile stays.
  Future<void> save(String from) async {
    final now = await client.securitySettings();
    final channels = await client.alertChannels();
    final known = {for (final c in channels.channels) c.id};
    await client.updateSecuritySettings({
      ...now.toJson(),
      // The server refuses the whole when a channel was deleted.
      'channel_ids': [
        for (final id in now.channelIds)
          if (known.contains(id)) id,
      ],
      'notify_severity': from,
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
