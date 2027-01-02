// The channels screen: how a person recognises a channel without its secret.
//
// Scripted controller rather than a server, like the other widget tests.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';
import 'package:openlog_mobile/src/ui/channels_screen.dart';

AlertChannel channel(
  String id,
  AlertChannelType type, {
  AlertChannelConfig config = const AlertChannelConfig(),
  Map<String, String> hints = const {},
}) => AlertChannel(
  id: id,
  name: id,
  type: type,
  enabled: true,
  config: config,
  secretHints: hints,
  createdByEmail: 'owner@example.com',
  createdAt: DateTime.utc(2027, 1, 1, 9),
  updatedAt: DateTime.utc(2027, 1, 1, 9),
);

class ScriptedChannels extends AlertChannelsController {
  ScriptedChannels(List<AlertChannel> channels)
    : super(OpenlogClient(baseUrl: 'http://127.0.0.1:1')) {
    items = channels;
    loaded = true;
  }

  @override
  Future<void> refresh() async {}
}

void main() {
  testWidgets('a Telegram channel shows its chat, not that a token is set', (
    tester,
  ) async {
    const token = {'bot_token': '•••••••• (set)'};
    final client = OpenlogClient(baseUrl: 'http://127.0.0.1:1');
    final sections = Sections(
      client: client,
      channels: ScriptedChannels([
        channel(
          'topic',
          AlertChannelType.telegram,
          config: const AlertChannelConfig(
            telegram: AlertChannelConfigTelegram(
              chatId: '-1001234567890',
              messageThreadId: 42,
            ),
          ),
          hints: token,
        ),
        channel(
          'public',
          AlertChannelType.telegram,
          config: const AlertChannelConfig(
            telegram: AlertChannelConfigTelegram(chatId: '@ops_alerts'),
          ),
          hints: token,
        ),
        channel(
          'hook',
          AlertChannelType.slack,
          hints: const {'url': 'https://hooks.slack.com/…/•••Xk2p'},
        ),
      ]),
    );
    addTearDown(sections.dispose);
    await tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: L.localizationsDelegates,
        supportedLocales: L.supportedLocales,
        locale: const Locale('tr'),
        home: Scaffold(
          body: ChannelsBody(
            session: SessionController(store: MemoryTokenStore()),
            sections: sections,
            active: true,
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('-1001234567890 · konu 42'), findsOneWidget);
    expect(find.text('@ops_alerts'), findsOneWidget);
    expect(find.text('Telegram'), findsNWidgets(2));
    expect(find.text('•••••••• (set)'), findsNothing);
    // The other types are recognised by their masked hint, as before.
    expect(find.text('https://hooks.slack.com/…/•••Xk2p'), findsOneWidget);
  });
}
