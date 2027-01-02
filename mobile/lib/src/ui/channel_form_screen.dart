// Writing a notification channel: every type with its fields, as
// web/src/components/alerts/ChannelForm.tsx has them. A secret is only
// entered: a stored one stays when its field is left empty.
import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../durations.dart';
import '../sections.dart';
import '../session.dart';
import '../step_up.dart';
import 'channels_screen.dart' show ChannelTestResult;
import 'edit_page.dart';
import 'failure_text.dart';
import 'form_labels.dart';
import 'form_parts.dart';

const channelTypes = [
  'slack', 'email', 'webhook', 'teams', 'pagerduty', 'opsgenie', 'telegram', //
];

/// Opens the form for a new channel, or for [channel]. The stored channel when
/// something was saved.
Future<AlertChannel?> openChannelForm(
  BuildContext context, {
  required SessionController session,
  required Sections sections,
  AlertChannel? channel,
}) async {
  AlertChannel? saved;
  await Navigator.of(context).push<void>(
    MaterialPageRoute(
      builder: (_) => ChannelFormScreen(
        session: session,
        client: sections.client,
        channel: channel,
        onSaved: (c) => saved = c,
      ),
    ),
  );
  if (saved != null) await sections.channels.refresh();
  return saved;
}

class ChannelFormScreen extends StatefulWidget {
  const ChannelFormScreen({
    super.key,
    required this.session,
    required this.client,
    required this.onSaved,
    this.channel,
  });

  final SessionController session;
  final OpenlogClient client;
  final AlertChannel? channel;

  /// After each save: a test saves first and leaves the form open.
  final ValueChanged<AlertChannel> onSaved;

  @override
  State<ChannelFormScreen> createState() => _ChannelFormScreenState();
}

class _ChannelFormScreenState extends State<ChannelFormScreen>
    with Changes<ChannelFormScreen> {
  // What was created for a test is written over by the next save, and not
  // created twice.
  late AlertChannel? _channel = widget.channel;
  late final AlertChannelConfig? _config = widget.channel?.config;
  late final _smtp = _config?.smtp;
  late final _opsgenie = _config?.opsgenie;
  late final _telegram = _config?.telegram;

  late String _name = _channel?.name ?? '';
  late String _type = _channel?.type.wire ?? 'slack';
  late bool _enabled = _channel?.enabled ?? true;
  late String _to = (_config?.to ?? const []).join(', ');
  late bool _ownSmtp = _smtp != null;
  late String _host = _smtp?.host ?? '';
  late String _port = '${_smtp?.port ?? 587}';
  late String _user = _smtp?.username ?? '';
  late String _from = _smtp?.from ?? '';
  late String _tls = _smtp?.tls?.wire ?? 'starttls';
  late String _region =
      _config?.pagerduty?.region?.wire ?? _opsgenie?.region?.wire ?? 'us';
  late String _priority = _opsgenie?.priority?.wire ?? '';
  late String _responder = _opsgenie?.responders?.firstOrNull?.name ?? '';
  late String _tags = (_opsgenie?.tags ?? const []).join(', ');
  late String _chat = _telegram?.chatId ?? '';
  late String _topic = switch (_telegram?.messageThreadId ?? 0) {
    0 => '',
    final id => '$id',
  };
  late bool _buttons = _telegram?.buttons ?? false;
  late final _storedLanguage = _config?.language?.wire ?? '';
  String? _language;

  final _secrets = <String, TextEditingController>{};

  bool _dirty = false;
  bool _submitted = false;
  String? _signingSecret;
  AlertChannelTestResult? _result;
  SessionFailure? _testFailure;
  bool _testing = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    // Nobody who reads the app in Turkish expects a new channel to write
    // English.
    _language ??=
        widget.channel == null &&
            Localizations.localeOf(context).languageCode == 'tr'
        ? 'tr'
        : _storedLanguage;
  }

  @override
  void dispose() {
    for (final c in _secrets.values) {
      c.dispose();
    }
    super.dispose();
  }

  TextEditingController _secret(String name) =>
      _secrets.putIfAbsent(name, TextEditingController.new);

  String _typed(String name) => _secrets[name]?.text.trim() ?? '';

  void _set(VoidCallback change) => setState(() {
    change();
    _dirty = true;
  });

  Map<String, String> _errors(L l) {
    final e = <String, String>{};
    if (_name.trim().isEmpty) e['name'] = l.ruleCheckRequired;
    // What a channel cannot do without; a signing secret is made when empty.
    final needed = _secretsOf(_type).first;
    if (_type != 'email' && _channel == null && _typed(needed).isEmpty) {
      e[needed] = l.ruleCheckRequired;
    }
    if (_type == 'telegram') {
      if (_chat.trim().isEmpty) e['chat'] = l.ruleCheckRequired;
      if (_topic.trim().isNotEmpty && int.tryParse(_topic.trim()) == null) {
        e['topic'] = l.ruleCheckNumber;
      }
    }
    if (_type == 'email') {
      if (commaList(_to).isEmpty) e['to'] = l.ruleCheckRequired;
      if (_ownSmtp) {
        final port = int.tryParse(_port.trim()) ?? 0;
        if (port < 1 || port > 65535) {
          e['port'] = l.ruleCheckRange('1', '65535');
        }
      }
    }
    return e;
  }

  Map<String, Object?> _input() {
    final config = <String, Object?>{
      ...switch (_type) {
        'email' => {
          'to': commaList(_to),
          if (_ownSmtp)
            'smtp': {
              'host': _host.trim(),
              'port': int.parse(_port.trim()),
              'username': _user.trim(),
              'from': _from.trim(),
              'tls': _tls,
            },
        },
        'pagerduty' => {
          'pagerduty': {'region': _region},
        },
        'opsgenie' => {
          'opsgenie': {
            'region': _region,
            'priority': _priority,
            'responders': [
              if (_responder.trim().isNotEmpty)
                if (_responder.trim() ==
                    _opsgenie?.responders?.firstOrNull?.name)
                  _opsgenie!.responders!.first.toJson()
                else
                  {'type': 'team', 'name': _responder.trim()},
              // The form has room for one; the others stay as they are.
              for (final r in (_opsgenie?.responders ?? const []).skip(1))
                r.toJson(),
            ],
            'tags': commaList(_tags),
          },
        },
        'telegram' => {
          'telegram': {
            'chat_id': _chat.trim(),
            if (_topic.trim().isNotEmpty)
              'message_thread_id': int.parse(_topic.trim()),
            if (_buttons) 'buttons': true,
          },
        },
        _ => const <String, Object?>{},
      },
      // An older server does not know the field and refuses it, so it is sent
      // only when it says something or did.
      if (_language!.isNotEmpty || _storedLanguage.isNotEmpty)
        'language': _language,
    };
    return {
      'name': _name.trim(),
      'type': _type,
      'enabled': _enabled,
      'config': config,
      'secrets': {
        for (final name in _secretsOf(_type))
          if (_typed(name).isNotEmpty) name: _typed(name),
      },
    };
  }

  List<String> _secretsOf(String type) => switch (type) {
    'email' => const ['smtp_password'],
    'pagerduty' => const ['routing_key'],
    'opsgenie' => const ['api_key'],
    'telegram' => const ['bot_token'],
    'webhook' => const ['url', 'hmac_secret'],
    _ => const ['url'],
  };

  Future<void> _save({required bool test}) async {
    setState(() {
      _submitted = true;
      _result = null;
      _testFailure = null;
    });
    if (_errors(L.of(context)).isNotEmpty) {
      showFirstError(context);
      return;
    }
    final id = _channel?.id;
    final input = _input();
    final done = await run(
      () => id == null
          ? widget.client.createAlertChannel(input)
          : widget.client.updateAlertChannel(id, input),
    );
    if (done == null || !mounted) return;
    final saved = done.$1;
    widget.onSaved(saved);
    final secret = saved.generatedSecrets?['hmac_secret'];
    setState(() {
      _channel = saved;
      _dirty = false;
      _signingSecret = secret ?? _signingSecret;
      // Stored now, and never shown again.
      for (final c in _secrets.values) {
        c.clear();
      }
    });
    if (test) {
      setState(() => _testing = true);
      final (result, failed) = await attempt(
        () => widget.client.testAlertChannel(saved.id),
      );
      if (!mounted) return;
      setState(() {
        _testing = false;
        _result = result;
        _testFailure = failed;
      });
    } else if (secret == null) {
      // A secret that is shown only once still has to be copied.
      Navigator.of(context).pop();
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final errors = _submitted ? _errors(l) : const <String, String>{};
    return EditPage(
      title: widget.channel?.name ?? l.channelFormNew,
      dirty: _dirty,
      busy: busy || _testing,
      failure: failure,
      baseUrl: widget.session.baseUrl ?? '',
      action: _channel == null ? l.channelFormCreate : l.channelFormSave,
      onSave: () => _save(test: false),
      problem: errors.isEmpty ? null : l.ruleFormFixErrors,
      more: [
        OutlinedButton(
          key: const Key('channel-save-test'),
          onPressed: busy || _testing ? null : () => _save(test: true),
          child: Text(
            _testing ? l.channelFormTesting : l.channelFormSaveAndTest,
          ),
        ),
      ],
      children: [
        if (_signingSecret case final secret?)
          OnceBox(
            intro: l.channelFormGeneratedSecret,
            text: secret,
            onClose: () {
              setState(() => _signingSecret = null);
              if (!_dirty && _result == null) Navigator.of(context).pop();
            },
          ),
        if (_result case final result?) ChannelTestResult(result: result),
        if (_testFailure != null)
          FailureBanner(
            failure: _testFailure,
            baseUrl: widget.session.baseUrl ?? '',
          ),
        ValueField(
          key: const Key('channel-name'),
          value: _name,
          label: l.channelFormName,
          plain: false,
          maxLength: 200,
          error: errors['name'],
          onChanged: (v) => _set(() => _name = v),
        ),
        ChoiceField<String>(
          key: const Key('channel-type'),
          label: l.channelFormType,
          value: _type,
          options: [for (final t in channelTypes) (t, channelTypeName(l, t))],
          // The stored secrets belong to the type.
          onChanged: _channel == null ? (t) => _set(() => _type = t) : null,
        ),
        SwitchField(
          key: const Key('channel-enabled'),
          label: l.channelFormEnabled,
          value: _enabled,
          onChanged: (v) => _set(() => _enabled = v),
        ),
        ...switch (_type) {
          'email' => _email(l, errors),
          'pagerduty' => [
            _key(
              l,
              'routing_key',
              l.channelFormRoutingKey,
              l.channelFormRoutingKeyHint,
              errors,
            ),
            _regionField(l),
          ],
          'opsgenie' => _opsgenieFields(l, errors),
          'telegram' => _telegramFields(l, errors),
          _ => [
            _key(l, 'url', l.channelFormUrl, null, errors, hint: 'https://'),
            if (_type == 'webhook')
              _key(
                l,
                'hmac_secret',
                l.channelFormHmacSecret,
                l.channelFormHmacHint,
                errors,
              ),
          ],
        },
        ChoiceField<String>(
          key: const Key('channel-language'),
          label: l.channelFormLanguage,
          helper: l.channelFormLanguageHint,
          value: _language,
          options: [
            ('', l.channelFormLanguageDefault),
            ('en', 'English'),
            ('tr', 'Türkçe'),
          ],
          onChanged: (v) => _set(() => _language = v),
        ),
      ],
    );
  }

  Widget _key(
    L l,
    String name,
    String label,
    String? helper,
    Map<String, String> errors, {
    String? hint,
  }) {
    final stored = _channel?.secretHints[name] ?? '';
    return SecretField(
      key: Key('channel-$name'),
      controller: _secret(name),
      label: label,
      // The masked end of what is stored, as the server sends it.
      helper: stored.isEmpty ? helper : l.channelFormUrlKeep(stored),
      hint: hint,
      error: errors[name],
      onChanged: (_) => _set(() {}),
    );
  }

  Widget _regionField(L l) => ChoiceField<String>(
    key: const Key('channel-region'),
    label: l.channelFormRegion,
    value: _region,
    options: const [('us', 'US'), ('eu', 'EU')],
    onChanged: (v) => _set(() => _region = v),
  );

  List<Widget> _email(L l, Map<String, String> errors) => [
    ValueField(
      key: const Key('channel-to'),
      value: _to,
      label: l.channelFormTo,
      helper: l.channelFormToHint,
      hint: 'oncall@example.com',
      error: errors['to'],
      keyboard: TextInputType.emailAddress,
      onChanged: (v) => _set(() => _to = v),
    ),
    SwitchField(
      key: const Key('channel-own-smtp'),
      label: l.channelFormSmtpOverride,
      value: _ownSmtp,
      onChanged: (v) => _set(() => _ownSmtp = v),
    ),
    if (_ownSmtp) ...[
      ValueField(
        key: const Key('channel-smtp-host'),
        value: _host,
        label: l.channelFormSmtpHost,
        keyboard: TextInputType.url,
        onChanged: (v) => _set(() => _host = v),
      ),
      ValueField(
        key: const Key('channel-smtp-port'),
        value: _port,
        label: l.channelFormSmtpPort,
        error: errors['port'],
        keyboard: TextInputType.number,
        onChanged: (v) => _set(() => _port = v),
      ),
      ChoiceField<String>(
        key: const Key('channel-smtp-tls'),
        label: l.channelFormSmtpTls,
        value: _tls,
        options: const [
          ('starttls', 'STARTTLS'),
          ('tls', 'TLS'),
          ('none', 'none'),
        ],
        onChanged: (v) => _set(() => _tls = v),
      ),
      ValueField(
        key: const Key('channel-smtp-user'),
        value: _user,
        label: l.channelFormSmtpUsername,
        onChanged: (v) => _set(() => _user = v),
      ),
      _key(l, 'smtp_password', l.channelFormSmtpPassword, null, errors),
      ValueField(
        key: const Key('channel-smtp-from'),
        value: _from,
        label: l.channelFormSmtpFrom,
        hint: 'alerts@example.com',
        keyboard: TextInputType.emailAddress,
        onChanged: (v) => _set(() => _from = v),
      ),
    ],
  ];

  List<Widget> _opsgenieFields(L l, Map<String, String> errors) => [
    _key(l, 'api_key', l.channelFormApiKey, l.channelFormApiKeyHint, errors),
    _regionField(l),
    ChoiceField<String>(
      key: const Key('channel-priority'),
      label: l.channelFormPriority,
      value: _priority,
      options: [
        ('', l.channelFormPriorityAuto),
        for (final p in const ['P1', 'P2', 'P3', 'P4', 'P5']) (p, p),
      ],
      onChanged: (v) => _set(() => _priority = v),
    ),
    ValueField(
      key: const Key('channel-responder'),
      value: _responder,
      label: l.channelFormResponderTeam,
      hint: 'ops',
      onChanged: (v) => _set(() => _responder = v),
    ),
    ValueField(
      key: const Key('channel-tags'),
      value: _tags,
      label: l.channelFormTags,
      helper: l.channelFormTagsHint,
      hint: 'payments, tier-1',
      onChanged: (v) => _set(() => _tags = v),
    ),
  ];

  List<Widget> _telegramFields(L l, Map<String, String> errors) => [
    _key(
      l,
      'bot_token',
      l.channelFormBotToken,
      l.channelFormBotTokenHint,
      errors,
    ),
    ValueField(
      key: const Key('channel-chat'),
      value: _chat,
      label: l.channelFormChatId,
      helper: l.channelFormChatIdHint,
      hint: '-1001234567890',
      error: errors['chat'],
      onChanged: (v) => _set(() => _chat = v),
    ),
    ExpansionTile(
      key: const Key('channel-chat-help'),
      tilePadding: EdgeInsets.zero,
      childrenPadding: const EdgeInsets.only(bottom: 12),
      expandedCrossAxisAlignment: CrossAxisAlignment.start,
      title: Text(l.channelFormChatIdHelpTitle),
      children: [
        for (final (i, step) in [
          l.channelFormChatIdHelpStart,
          l.channelFormChatIdHelpLink,
          l.channelFormChatIdHelpUpdates,
        ].indexed)
          Padding(
            padding: const EdgeInsets.only(bottom: 6),
            child: Text('${i + 1}. $step', style: mutedText(context)),
          ),
        TextButton.icon(
          onPressed: () => launchUrl(
            Uri.parse(
              'https://github.com/onuragtas/openlog/blob/master/docs/'
              '${l.localeName == 'tr' ? 'tr/' : ''}guide/telegram-alerts.md',
            ),
            mode: LaunchMode.externalApplication,
          ),
          icon: const Icon(Icons.open_in_new, size: 18),
          label: Text(l.channelFormChatIdHelpDocs),
        ),
      ],
    ),
    ValueField(
      key: const Key('channel-topic'),
      value: _topic,
      label: l.channelFormThreadId,
      helper: l.channelFormThreadIdHint,
      error: errors['topic'],
      keyboard: TextInputType.number,
      onChanged: (v) => _set(() => _topic = v),
    ),
    SwitchField(
      key: const Key('channel-buttons'),
      label: l.channelFormButtons,
      helper: l.channelFormButtonsHint,
      value: _buttons,
      onChanged: (v) => _set(() => _buttons = v),
    ),
  ];
}
