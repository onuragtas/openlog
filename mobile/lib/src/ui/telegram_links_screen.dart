// Who may press the buttons under findings in Telegram, and whether openlog
// can read the bots (docs/contracts/alerting.md §5.3, D-174).
import 'dart:async';

import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../security_setup.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'form_parts.dart';
import 'list_scaffold.dart' show relativeTimeOf;
import 'security_labels.dart';
import 'severity.dart';
import 'step_up_sheet.dart';

class TelegramLinksScreen extends StatefulWidget {
  const TelegramLinksScreen({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final TelegramLinksController controller;

  @override
  State<TelegramLinksScreen> createState() => _TelegramLinksScreenState();
}

class _TelegramLinksScreenState extends State<TelegramLinksScreen>
    with Changes<TelegramLinksScreen>, WidgetsBindingObserver {
  TelegramLinksController get _c => widget.controller;
  String _channel = '';
  SecurityTelegramCode? _code;

  /// The link this person had when the code was made. Another one, or a newer
  /// one, means that the code was used.
  DateTime? _before;
  Timer? _poll;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _c.refresh();
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _poll?.cancel();
    _c.dispose();
    super.dispose();
  }

  /// Back from Telegram, where the code was sent.
  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed && _waiting) _c.refresh();
  }

  DateTime? get _linkedAt {
    for (final x in _c.value?.links ?? const <SecurityTelegramLinksItem>[]) {
      if (x.mine) return x.linkedAt;
    }
    return null;
  }

  bool get _done => _code != null && _linkedAt != null && _linkedAt != _before;
  bool get _waiting => _code != null && !_done;

  Future<void> _link(String channelId) async {
    _before = _linkedAt;
    final r = await run(() => _c.client.createSecurityTelegramCode(channelId));
    if (r == null) return;
    setState(() => _code = r.$1);
    _poll?.cancel();
    _poll = Timer.periodic(const Duration(seconds: 3), (t) async {
      await _c.refresh();
      if (!_waiting || !DateTime.now().isBefore(r.$1.expiresAt)) t.cancel();
    });
  }

  Future<void> _unlink(SecurityTelegramLinksItem x) async {
    final l = L.of(context);
    if (!await confirmSecurity(
      context,
      title: l.telegramConfirmUnlink,
      body: '${x.email}\n${x.telegramName}',
      action: l.telegramUnlink,
    )) {
      return;
    }
    await run(() => _c.client.deleteSecurityTelegramLink(x.userId));
    if (mounted) await _c.refresh();
  }

  Future<void> _open(String bot) async {
    final messenger = ScaffoldMessenger.of(context);
    final failed = L.of(context).securityLinkFailed;
    var ok = false;
    try {
      // The chat only: the code is in no address, it is pasted by the person.
      ok = await launchUrl(
        Uri.https('t.me', '/$bot'),
        mode: LaunchMode.externalApplication,
      );
    } catch (_) {
      // No Telegram and no browser.
    }
    if (!ok) messenger.showSnackBar(SnackBar(content: Text(failed)));
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailScreen<SecurityTelegram>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      title: L.of(context).telegramTitle,
      builder: _content,
    ),
  );

  List<Widget> _content(BuildContext context, SecurityTelegram v) {
    final l = L.of(context);
    final muted = mutedText(context);
    final red = TextStyle(color: Theme.of(context).colorScheme.error);
    final chosen = v.channels.isEmpty
        ? null
        : v.channels.firstWhere(
            (c) => c.id == _channel,
            orElse: () => v.channels.first,
          );
    final code = _code;
    return [
      Text(l.telegramHint, style: muted),
      const SizedBox(height: 12),
      StepUpNote(session: widget.session),
      if (v.channels.isEmpty) Text(l.telegramNoChannels),
      for (final c in v.channels)
        Padding(
          key: Key('telegram-channel-${c.id}'),
          padding: const EdgeInsets.only(bottom: 8),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Wrap(
                spacing: 8,
                runSpacing: 4,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  Text(c.name),
                  if (c.bot.isNotEmpty) Text('@${c.bot}', style: muted),
                  if (c.listening && c.error.isEmpty)
                    Tag(label: l.telegramListening, level: SeverityLevel.good)
                  else
                    Tag(
                      label: l.telegramNotListening,
                      level: SeverityLevel.warning,
                    ),
                ],
              ),
              if (telegramBotIsShared(c.error)) ...[
                Text(l.telegramSharedBot, style: red),
                for (final (i, step) in [
                  l.telegramOwnBotCreate,
                  l.telegramOwnBotAdd,
                  '${l.telegramOwnBotToken} ${l.detailEditOnWeb}',
                ].indexed)
                  Padding(
                    key: Key('telegram-own-bot-${i + 1}'),
                    padding: const EdgeInsets.only(top: 4),
                    child: Text('${i + 1}. $step', style: muted),
                  ),
              ] else if (c.error.isNotEmpty)
                Text(c.error, style: red),
              if (c.ignored > 0)
                Text(l.telegramIgnored(c.ignored), style: muted),
            ],
          ),
        ),
      for (final x in v.links)
        Card(
          key: Key('telegram-link-${x.userId}'),
          margin: const EdgeInsets.symmetric(vertical: 5),
          child: Padding(
            padding: const EdgeInsets.fromLTRB(14, 12, 14, 6),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(x.email),
                Text(
                  '${x.telegramName} · ${relativeTimeOf(l, x.linkedAt)}',
                  style: muted,
                ),
                Wrap(
                  spacing: 6,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    if (x.mine) Tag(label: l.telegramYou),
                    if (!x.allowed)
                      Tag(
                        label: l.telegramNotAllowed,
                        level: SeverityLevel.warning,
                      ),
                    TextButton(
                      key: Key('telegram-unlink-${x.userId}'),
                      onPressed: busy ? null : () => _unlink(x),
                      child: Text(l.telegramUnlink),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ),
      ChangeFailure(failure: failure, session: widget.session),
      if (chosen != null && canStepUp(widget.session)) ...[
        const SizedBox(height: 12),
        if (v.channels.length > 1) ...[
          ChoiceField<String>(
            label: l.telegramChannel,
            value: chosen.id,
            options: [for (final c in v.channels) (c.id, c.name)],
            onChanged: (id) => setState(() => _channel = id),
          ),
          const SizedBox(height: 12),
        ],
        Align(
          alignment: Alignment.centerLeft,
          child: FilledButton(
            key: const Key('telegram-link'),
            onPressed: busy || telegramBotIsShared(chosen.error)
                ? null
                : () => _link(chosen.id),
            child: Text(
              _linkedAt == null ? l.telegramLink : l.telegramLinkAgain,
            ),
          ),
        ),
      ],
      if (code != null && _waiting) ...[
        OnceBox(
          key: const Key('telegram-code'),
          intro: l.telegramSend(
            (chosen?.bot ?? '').isEmpty ? l.telegramTheBot : '@${chosen!.bot}',
          ),
          text: code.command,
          after: '${l.telegramUntil} ${securityMoment(code.expiresAt)}',
        ),
        if ((chosen?.bot ?? '').isNotEmpty)
          Align(
            alignment: Alignment.centerLeft,
            child: OutlinedButton.icon(
              key: const Key('telegram-open'),
              onPressed: () => _open(chosen!.bot),
              icon: const Icon(Icons.send_outlined, size: 18),
              label: Text(l.telegramOpen),
            ),
          ),
      ],
      if (_done)
        Padding(
          key: const Key('telegram-done'),
          padding: const EdgeInsets.only(top: 12),
          child: Text(l.telegramLinked),
        ),
    ];
  }
}
