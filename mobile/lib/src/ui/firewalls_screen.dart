// Where addresses can be blocked, and which never are
// (docs/contracts/blocking.md, D-178). An API key goes in and never comes out;
// the address of a list is shown once.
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

String firewallKindLabel(L l, SecurityFirewallKind kind) => switch (kind) {
  SecurityFirewallKind.feed => l.blockingKindsFeed,
  SecurityFirewallKind.pfsense => l.blockingKindsPfsense,
  SecurityFirewallKind.cloudflare => l.blockingKindsCloudflare,
  SecurityFirewallKind.unknown => '?',
};

const _kinds = [
  SecurityFirewallKind.feed,
  SecurityFirewallKind.pfsense,
  SecurityFirewallKind.cloudflare,
];

/// A page of the documentation, in the language of the app.
void openGuide(BuildContext context, String page) {
  final tr = L.of(context).localeName.startsWith('tr') ? 'tr/' : '';
  launchUrl(
    Uri.parse(
      'https://github.com/onuragtas/openlog/blob/master/docs/$tr$page.md',
    ),
    mode: LaunchMode.externalApplication,
  );
}

class FirewallsScreen extends StatefulWidget {
  const FirewallsScreen({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final FirewallsController controller;

  @override
  State<FirewallsScreen> createState() => _FirewallsScreenState();
}

class _FirewallsScreenState extends State<FirewallsScreen>
    with Changes<FirewallsScreen> {
  FirewallsController get _c => widget.controller;
  late final _can = canStepUp(widget.session);
  final _scroll = ScrollController();

  /// Shown once, until it is closed.
  String _feedUrl = '';

  /// Which firewall the last answer is about, and what it was.
  String _checked = '';
  String _answer = '';

  /// What a removed firewall still holds.
  String _leftAt = '';
  List<String> _left = const [];

  @override
  void initState() {
    super.initState();
    _c.refresh();
  }

  @override
  void dispose() {
    _c.dispose();
    _scroll.dispose();
    super.dispose();
  }

  /// What is shown once stands at the top, and the button that brought it is
  /// often at the bottom.
  void _toTop() {
    if (_scroll.hasClients) _scroll.jumpTo(0);
  }

  Future<void> _edit(
    SecurityFirewallList options,
    SecurityFirewallKind kind, [
    SecurityFirewall? f,
  ]) async {
    final saved = await Navigator.of(context).push<SecurityFirewall>(
      MaterialPageRoute(
        builder: (_) => FirewallFormScreen(
          session: widget.session,
          controller: _c,
          options: options,
          kind: kind,
          firewall: f,
        ),
      ),
    );
    if (saved == null || !mounted) return;
    setState(() => _feedUrl = saved.feedUrl ?? '');
    if (_feedUrl.isNotEmpty) _toTop();
    await _c.refresh();
  }

  Future<void> _protected(SecurityFirewallList options) async {
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => ProtectedAddressesScreen(
          session: widget.session,
          controller: _c,
          list: options.protected,
        ),
      ),
    );
    if (mounted) await _c.refresh();
  }

  Future<void> _check(SecurityFirewall f) async {
    setState(() => _checked = '');
    final r = await run(() => _c.client.checkSecurityFirewall(f.id));
    if (r == null) return;
    setState(() {
      _checked = f.id;
      _answer = r.$1;
    });
  }

  Future<void> _newAddress(SecurityFirewall f) async {
    final l = L.of(context);
    if (!await confirmSecurity(
      context,
      title: l.firewallsNewAddress,
      body: l.firewallsConfirmNewAddress,
      action: l.firewallsNewAddress,
    )) {
      return;
    }
    final r = await run(() => _c.client.createSecurityFirewallToken(f.id));
    if (r == null) return;
    setState(() => _feedUrl = r.$1.feedUrl ?? '');
    _toTop();
    await _c.refresh();
  }

  Future<void> _revoke(SecurityFirewall f) async {
    final l = L.of(context);
    if (!await confirmSecurity(
      context,
      title: l.firewallsRevoke,
      body: l.firewallsConfirmRevoke,
      action: l.firewallsRevoke,
    )) {
      return;
    }
    await run(() => _c.client.revokeSecurityFirewallToken(f.id));
    if (mounted) await _c.refresh();
  }

  Future<void> _remove(SecurityFirewall f) async {
    final l = L.of(context);
    final inUse = f.active + f.removing > 0;
    if (!await confirmSecurity(
      context,
      title: l.firewallsRemoveTitle(f.name),
      body: inUse ? l.firewallsConfirmRemoveInUse : l.firewallsRemoveBody,
      action: l.firewallsRemove,
    )) {
      return;
    }
    final r = await run(
      () => _c.client.deleteSecurityFirewall(f.id, force: inUse),
    );
    if (r == null) return;
    setState(() {
      _leftAt = f.name;
      _left = r.$1;
    });
    if (_left.isNotEmpty) _toTop();
    await _c.refresh();
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailScreen<SecurityFirewallList>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      title: L.of(context).firewallsTitle,
      scroll: _scroll,
      builder: _content,
    ),
  );

  List<Widget> _content(BuildContext context, SecurityFirewallList v) {
    final l = L.of(context);
    return [
      Text(l.firewallsDescription, style: mutedText(context)),
      const SizedBox(height: 12),
      StepUpNote(session: widget.session),
      ChangeFailure(failure: failure, session: widget.session),
      if (_feedUrl.isNotEmpty)
        OnceBox(
          key: const Key('feed-address'),
          intro: l.firewallsFeedOnce,
          text: _feedUrl,
          after: l.firewallsFeedOptions,
          onClose: () => setState(() => _feedUrl = ''),
        ),
      if (_left.isNotEmpty)
        Padding(
          key: const Key('left-behind'),
          padding: const EdgeInsets.symmetric(vertical: 8),
          child: NoteBox(
            warning: true,
            text: '${l.firewallsLeftBehind(_leftAt)}\n${_left.join(', ')}',
          ),
        ),
      if (v.firewalls.isEmpty) Text(l.firewallsNone),
      for (final f in v.firewalls) _card(context, l, v, f),
      if (_can && v.firewalls.length < v.maxFirewalls) ...[
        const SizedBox(height: 12),
        Wrap(
          spacing: 8,
          runSpacing: 4,
          children: [
            for (final k in _kinds)
              OutlinedButton(
                key: Key('firewall-add-${k.wire}'),
                onPressed: busy ? null : () => _edit(v, k),
                child: Text(switch (k) {
                  SecurityFirewallKind.pfsense => l.firewallsAddKindPfsense,
                  SecurityFirewallKind.cloudflare =>
                    l.firewallsAddKindCloudflare,
                  _ => l.firewallsAddKindFeed,
                }),
              ),
          ],
        ),
      ],
      DetailSection(
        title: l.firewallsProtected,
        children: [
          Text(l.firewallsProtectedHint, style: mutedText(context)),
          const SizedBox(height: 8),
          for (final a in v.protected) SelectableText(a),
          if (_can)
            TextButton(
              key: const Key('firewalls-protected'),
              onPressed: () => _protected(v),
              child: Text(l.firewallsEdit),
            ),
        ],
      ),
    ];
  }

  Widget _card(
    BuildContext context,
    L l,
    SecurityFirewallList options,
    SecurityFirewall f,
  ) {
    final theme = Theme.of(context);
    final muted = mutedText(context);
    final feed = f.kind == SecurityFirewallKind.feed;
    final fetched = f.lastFetchAt;
    final okAt = f.lastOkAt;
    return Card(
      key: Key('firewall-${f.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 6),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(f.name, style: theme.textTheme.titleSmall),
            const SizedBox(height: 4),
            Wrap(
              spacing: 6,
              runSpacing: 4,
              children: [
                Tag(label: firewallKindLabel(l, f.kind)),
                if (!f.enabled) Tag(label: l.firewallsOff),
                if (f.failingSince != null)
                  Tag(label: l.firewallsFailing, level: SeverityLevel.warning),
              ],
            ),
            const SizedBox(height: 6),
            if (f.kind == SecurityFirewallKind.pfsense)
              Text('${f.url} · ${f.alias}', style: muted),
            if (f.kind == SecurityFirewallKind.cloudflare)
              Text('\$${f.list} · ${f.accountId}', style: muted),
            if (feed) ...[
              Text(
                fetched == null
                    ? l.firewallsNeverFetched
                    : '${l.firewallsLastFetch(f.lastFetchAddress)} · '
                          '${relativeTimeOf(l, fetched)}',
                style: muted,
              ),
              Text(l.firewallsNextFetch, style: muted),
              if (!f.tokenSet)
                Text(
                  l.firewallsNoAddress,
                  style: TextStyle(color: theme.colorScheme.error),
                ),
            ] else if (okAt != null)
              Text(
                '${l.firewallsLastOk}: ${relativeTimeOf(l, okAt)}',
                style: muted,
              ),
            Text(
              l.firewallsCounts('${f.active}', '${f.removing}'),
              style: muted,
            ),
            if (f.lastError.isNotEmpty)
              Text(
                f.lastError,
                style: TextStyle(color: theme.colorScheme.error),
              ),
            if (f.keyUnreadable)
              Text(
                l.firewallsKeyUnreadable,
                style: TextStyle(color: theme.colorScheme.error),
              ),
            if (_checked == f.id)
              Padding(
                key: Key('firewall-answer-${f.id}'),
                padding: const EdgeInsets.only(top: 6),
                child: Text(
                  _answer.isEmpty ? l.firewallsCheckOk : _answer,
                  style: _answer.isEmpty
                      ? null
                      : TextStyle(color: theme.colorScheme.error),
                ),
              ),
            if (_can)
              Wrap(
                spacing: 4,
                children: [
                  TextButton(
                    key: Key('firewall-edit-${f.id}'),
                    onPressed: busy ? null : () => _edit(options, f.kind, f),
                    child: Text(l.firewallsEdit),
                  ),
                  if (feed) ...[
                    TextButton(
                      key: Key('firewall-token-${f.id}'),
                      onPressed: busy ? null : () => _newAddress(f),
                      child: Text(l.firewallsNewAddress),
                    ),
                    if (f.tokenSet)
                      TextButton(
                        key: Key('firewall-revoke-${f.id}'),
                        onPressed: busy ? null : () => _revoke(f),
                        child: Text(l.firewallsRevoke),
                      ),
                  ] else
                    TextButton(
                      key: Key('firewall-check-${f.id}'),
                      onPressed: busy ? null : () => _check(f),
                      child: Text(l.firewallsCheck),
                    ),
                  TextButton(
                    key: Key('firewall-remove-${f.id}'),
                    onPressed: busy ? null : () => _remove(f),
                    child: Text(l.firewallsRemove),
                  ),
                ],
              ),
          ],
        ),
      ),
    );
  }
}

/// Adding a firewall, or changing one. Its kind cannot change.
class FirewallFormScreen extends StatefulWidget {
  const FirewallFormScreen({
    super.key,
    required this.session,
    required this.controller,
    required this.options,
    required this.kind,
    this.firewall,
  });

  final SessionController session;
  final FirewallsController controller;
  final SecurityFirewallList options;
  final SecurityFirewallKind kind;
  final SecurityFirewall? firewall;

  @override
  State<FirewallFormScreen> createState() => _FirewallFormScreenState();
}

class _FirewallFormScreenState extends State<FirewallFormScreen>
    with Changes<FirewallFormScreen> {
  late final _f = widget.firewall;
  late final _name = TextEditingController(text: _f?.name);
  late final _url = TextEditingController(text: _f?.url);
  late final _alias = TextEditingController(text: _f?.alias ?? 'openlog_block');
  late final _ca = TextEditingController(text: _f?.caCertificate);
  late final _account = TextEditingController(text: _f?.accountId);
  late final _list = TextEditingController(text: _f?.list ?? 'openlog_block');
  late final _minutes = TextEditingController(
    text: '${(_f?.fetchMinutes ?? 0) == 0 ? 60 : _f!.fetchMinutes}',
  );
  final _key = TextEditingController();
  late bool _enabled = _f?.enabled ?? true;

  bool get _feed => widget.kind == SecurityFirewallKind.feed;
  bool get _pfsense => widget.kind == SecurityFirewallKind.pfsense;

  @override
  void dispose() {
    for (final c in [
      _name, _url, _alias, _ca, _account, _list, _minutes, _key, //
    ]) {
      c.dispose();
    }
    super.dispose();
  }

  bool get _ready {
    bool has(TextEditingController c) => c.text.trim().isNotEmpty;
    if (!has(_name)) return false;
    if (_feed) {
      final n = int.tryParse(_minutes.text.trim()) ?? 0;
      return n >= 1 && n <= 1440;
    }
    // A new one needs its key, and the server a key to encrypt it with.
    if (_f == null && (!has(_key) || !widget.options.secretsConfigured)) {
      return false;
    }
    return _pfsense ? has(_url) && has(_alias) : has(_account) && has(_list);
  }

  Future<void> _save() async {
    final client = widget.controller.client;
    final input = <String, Object?>{
      'kind': widget.kind.wire,
      'name': _name.text.trim(),
      'enabled': _enabled,
      'fetch_minutes': int.tryParse(_minutes.text.trim()) ?? 60,
      if (!_feed) 'api_key': _key.text.trim(),
      if (_pfsense) ...{
        'url': _url.text.trim(),
        'alias': _alias.text.trim(),
        'ca_certificate': _ca.text.trim(),
      },
      if (widget.kind == SecurityFirewallKind.cloudflare) ...{
        'account_id': _account.text.trim(),
        'list': _list.text.trim(),
      },
    };
    final f = _f;
    final r = await run(
      () => f == null
          ? client.createSecurityFirewall(input)
          : client.updateSecurityFirewall(f.id, input),
    );
    if (r == null) return;
    _key.clear();
    if (mounted) Navigator.of(context).pop(r.$1);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    void typed(String _) => setState(() {});
    final keyField = [
      SecretField(
        key: const Key('firewall-key'),
        controller: _key,
        label: _pfsense ? l.firewallsKey : l.firewallsToken,
        helper: _pfsense
            ? l.firewallsKeyHintPfsense
            : l.firewallsKeyHintCloudflare,
        hint: _f == null ? null : l.firewallsKeyStored,
        enabled: widget.options.secretsConfigured,
        onChanged: typed,
      ),
      if (!widget.options.secretsConfigured)
        NoteBox(text: l.scannerOptionsNoSecretsKey, warning: true),
    ];
    return FormPage(
      title: _f?.name ?? firewallKindLabel(l, widget.kind),
      failure: failure,
      baseUrl: widget.session.baseUrl ?? '',
      children: [
        Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(switch (widget.kind) {
              SecurityFirewallKind.pfsense => l.firewallsAboutPfsense,
              SecurityFirewallKind.cloudflare => l.firewallsAboutCloudflare,
              _ => l.firewallsAboutFeed,
            }, style: mutedText(context)),
            TextButton(
              onPressed: () => openGuide(context, 'operations/blocking'),
              child: Text(l.firewallsGuide),
            ),
          ],
        ),
        LabelledField(
          key: const Key('firewall-name'),
          controller: _name,
          label: l.firewallsName,
          maxLength: 100,
          onChanged: typed,
        ),
        if (_feed)
          LabelledField(
            key: const Key('firewall-minutes'),
            controller: _minutes,
            label: l.firewallsFetchMinutes,
            helper: l.firewallsFetchMinutesHint,
            keyboard: TextInputType.number,
            onChanged: typed,
          ),
        if (_pfsense) ...[
          LabelledField(
            key: const Key('firewall-url'),
            controller: _url,
            label: l.firewallsUrl,
            hint: 'https://fw.example.com',
            plain: true,
            keyboard: TextInputType.url,
            onChanged: typed,
          ),
          LabelledField(
            key: const Key('firewall-alias'),
            controller: _alias,
            label: l.firewallsAlias,
            helper: l.firewallsAliasHint,
            plain: true,
            maxLength: 31,
            onChanged: typed,
          ),
          ...keyField,
          LabelledField(
            key: const Key('firewall-ca'),
            controller: _ca,
            label: l.firewallsCa,
            helper: l.firewallsCaHint,
            hint: '-----BEGIN CERTIFICATE-----',
            plain: true,
            code: true,
            lines: 4,
          ),
        ],
        if (widget.kind == SecurityFirewallKind.cloudflare) ...[
          LabelledField(
            key: const Key('firewall-account'),
            controller: _account,
            label: l.firewallsAccount,
            plain: true,
            onChanged: typed,
          ),
          LabelledField(
            key: const Key('firewall-list'),
            controller: _list,
            label: l.firewallsList,
            helper: l.firewallsListHint,
            plain: true,
            onChanged: typed,
          ),
          ...keyField,
        ],
        if (_f != null)
          SwitchListTile(
            key: const Key('firewall-enabled'),
            contentPadding: EdgeInsets.zero,
            title: Text(l.firewallsEnabled),
            subtitle: Text(l.firewallsEnabledHint),
            value: _enabled,
            onChanged: (v) => setState(() => _enabled = v),
          ),
        FormButtons(
          actionKey: const Key('firewall-save'),
          action: l.firewallsSave,
          busy: busy,
          onAction: _ready ? _save : null,
          onCancel: () => Navigator.of(context).pop(),
        ),
      ],
    );
  }
}

/// The addresses and ranges that are never blocked.
class ProtectedAddressesScreen extends StatefulWidget {
  const ProtectedAddressesScreen({
    super.key,
    required this.session,
    required this.controller,
    required this.list,
  });

  final SessionController session;
  final FirewallsController controller;
  final List<String> list;

  @override
  State<ProtectedAddressesScreen> createState() =>
      _ProtectedAddressesScreenState();
}

class _ProtectedAddressesScreenState extends State<ProtectedAddressesScreen>
    with Changes<ProtectedAddressesScreen> {
  late final _text = TextEditingController(text: widget.list.join('\n'));

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final l = L.of(context);
    final next = typedList(_text.text);
    final gone = widget.list.where((a) => !next.contains(a)).toList();
    // Taking one off the list is what somebody regrets later.
    if (gone.isNotEmpty &&
        !await confirmSecurity(
          context,
          title: l.firewallsUnprotectTitle,
          body: gone.join('\n'),
          action: l.firewallsSave,
        )) {
      return;
    }
    final r = await run(
      () => widget.controller.client.setSecurityProtected(next),
    );
    if (r != null && mounted) Navigator.of(context).pop();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return FormPage(
      title: l.firewallsProtected,
      failure: failure,
      baseUrl: widget.session.baseUrl ?? '',
      children: [
        Text(l.firewallsProtectedHint, style: mutedText(context)),
        LabelledField(
          key: const Key('protected-list'),
          controller: _text,
          label: l.firewallsProtectedLabel,
          plain: true,
          code: true,
          lines: 6,
        ),
        FormButtons(
          actionKey: const Key('protected-save'),
          action: l.firewallsSave,
          busy: busy,
          onAction: _save,
          onCancel: () => Navigator.of(context).pop(),
        ),
      ],
    );
  }
}
