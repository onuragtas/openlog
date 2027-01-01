// The E-mail senders tab: who sends e-mail in the name of the organization's
// domains, from the DMARC reports of the receivers. Names and addresses come
// from reports that strangers write, so they are only shown as text.
import 'package:file_selector/file_selector.dart';
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../roles.dart';
import '../security_origin.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'failure_text.dart';
import 'list_scaffold.dart';
import 'security_labels.dart';
import 'security_section.dart';
import 'severity.dart';

TextStyle? _muted(BuildContext context) => Theme.of(context).textTheme.bodySmall
    ?.copyWith(color: Theme.of(context).colorScheme.onSurfaceVariant);

/// "99.5%" in English and "%99,5" in Turkish.
String _share(L l, int passed, int messages) {
  final share = passShare(passed, messages);
  if (share == null) return '–';
  var digits = share.toStringAsFixed(1);
  if (digits.endsWith('.0')) digits = digits.substring(0, digits.length - 2);
  return l.localeName.startsWith('tr')
      ? '%${digits.replaceAll('.', ',')}'
      : '$digits%';
}

/// What reading the mailbox found, without the parts that are zero.
String dmarcResultText(L l, SecurityDmarcResult r) => [
  l.dmarcResultAdded(r.added),
  if (r.duplicate > 0) l.dmarcResultDuplicate(r.duplicate),
  if (r.old > 0) l.dmarcResultOld(r.old),
  if (r.noReport > 0) l.dmarcResultNoReport(r.noReport),
  if (r.full > 0) l.dmarcResultFull(r.full),
  if (r.unproven > 0) l.dmarcResultUnproven(r.unproven),
].join(' · ');

List<Widget> _domainTags(L l, SecurityDmarcDomain d) => [
  if (d.policy.isNotEmpty)
    Tag(
      label: 'p=${d.policy}',
      level: switch (d.policy) {
        'reject' => SeverityLevel.good,
        'quarantine' => SeverityLevel.warning,
        _ => SeverityLevel.unknown,
      },
    ),
  if (d.policy.isNotEmpty && d.percent < 100)
    Text(l.dmarcPercent(_share(l, d.percent, 100))),
  if (d.unauthorized > 0)
    Tag(
      label: l.dmarcUnauthorizedCount(d.unauthorized),
      level: SeverityLevel.critical,
    ),
  if (d.readyForReject) Tag(label: l.dmarcReady, level: SeverityLevel.good),
];

class SecurityDmarcBody extends SecurityTabBody {
  const SecurityDmarcBody({
    super.key,
    required super.session,
    required super.sections,
    required super.active,
    this.pickFile = openFile,
  });

  /// The system's own file dialog; a test hands its own file.
  final Future<XFile?> Function() pickFile;

  @override
  State<SecurityDmarcBody> createState() => _SecurityDmarcBodyState();
}

class _SecurityDmarcBodyState extends SecurityTabState<SecurityDmarcBody> {
  SecurityDmarcController get _c => widget.sections.securityDmarc;
  bool get _mayWrite => can(widget.session.me?.role, 'security.write');

  @override
  void loadIfNeeded() {
    if (!_c.loaded && !_c.loadingFirst) _c.refresh();
  }

  Future<void> _push(Widget screen) => Navigator.of(
    context,
  ).push(MaterialPageRoute<void>(builder: (_) => screen));

  /// The file is read only when the person picked it, and its name tells
  /// nothing: the server looks at what is in it. Every file can be picked,
  /// because phones have no type for a saved e-mail.
  Future<void> _upload() async {
    final l = L.of(context);
    final messenger = ScaffoldMessenger.of(context);
    final file = await widget.pickFile();
    if (file == null) return;
    if (await file.length() > maxDmarcFile) {
      messenger.showSnackBar(SnackBar(content: Text(l.dmarcFileTooLarge)));
      return;
    }
    final result = await _c.upload(await file.readAsBytes());
    if (result == null) return;
    messenger.showSnackBar(
      SnackBar(
        key: const Key('dmarc-upload-result'),
        content: Text(dmarcResultText(l, result)),
      ),
    );
  }

  Future<void> _readAgain() async {
    final l = L.of(context);
    final sure = await confirmSecurity(
      context,
      title: l.dmarcReadAgain,
      body: l.dmarcReadAgainConfirm,
      action: l.dmarcReadAgain,
    );
    if (sure) await _c.read(fromStart: true);
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailBody<SecurityDmarc>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      builder: _content,
    ),
  );

  List<Widget> _content(BuildContext context, SecurityDmarc v) {
    final l = L.of(context);
    final muted = _muted(context);
    return [
      Text(l.dmarcIntro, style: muted),
      DetailSection(
        title: l.dmarcDomains,
        children: [
          Text(
            v.domains.isEmpty ? l.dmarcNoDomains : l.dmarcDomainsHint,
            style: muted,
          ),
          if (v.domains.isEmpty) Text(l.dmarcProveHint, style: muted),
          for (final d in v.domains)
            Card(
              key: Key('dmarc-domain-${d.domain}'),
              margin: const EdgeInsets.symmetric(vertical: 5),
              child: ListTile(
                title: Text(d.domain),
                subtitle: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Wrap(
                      spacing: 6,
                      runSpacing: 4,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: _domainTags(l, d),
                    ),
                    if (d.to case final to?) ...[
                      Text(
                        '${l.dmarcMessages}: ${d.messages} · '
                        '${l.dmarcPassed}: ${_share(l, d.passed, d.messages)} · '
                        '${l.dmarcSources}: ${d.sources}',
                      ),
                      Text(
                        [
                          '${l.dmarcLastReport}: ${relativeTimeOf(l, to)}',
                          if (!d.current) l.dmarcNotCurrent,
                        ].join(' · '),
                        style: muted,
                      ),
                    ] else
                      Text(l.dmarcNoReports, style: muted),
                  ],
                ),
                trailing: const Icon(Icons.chevron_right, size: 18),
                onTap: () async {
                  await _push(
                    DmarcDomainScreen(
                      session: widget.session,
                      controller: _c.domain(d.domain),
                    ),
                  );
                  if (mounted) await _c.refresh();
                },
              ),
            ),
        ],
      ),
      DetailSection(
        title: l.dmarcMailbox,
        children: [
          Text(l.dmarcMailboxHint, style: muted),
          if (!v.secretsConfigured) Text(l.dmarcNoSecretsKey),
          if (v.mailbox case final m?) ..._mailbox(context, l, m),
          if (_mayWrite)
            OutlinedButton(
              key: const Key('dmarc-settings'),
              onPressed: _c.busy
                  ? null
                  : () {
                      _c.clearFailure();
                      _push(
                        DmarcSettingsScreen(
                          session: widget.session,
                          controller: _c,
                        ),
                      );
                    },
              child: Text(l.dmarcSettings),
            ),
          if (_mayWrite) ...[
            const SizedBox(height: 8),
            Align(
              alignment: Alignment.centerLeft,
              child: OutlinedButton.icon(
                key: const Key('dmarc-upload'),
                onPressed: _c.busy ? null : _upload,
                icon: const Icon(Icons.upload_file_outlined, size: 18),
                label: Text(l.dmarcUpload),
              ),
            ),
            Text(l.dmarcUploadHint, style: muted),
          ],
        ],
      ),
    ];
  }

  List<Widget> _mailbox(BuildContext context, L l, SecurityDmarcMailbox m) {
    final muted = _muted(context);
    final (state, level) = m.lastError.isNotEmpty
        ? (l.dmarcStateFailed, SeverityLevel.critical)
        : m.lastOkAt != null
        ? (l.dmarcStateOk, SeverityLevel.good)
        : (l.dmarcStateWaiting, SeverityLevel.unknown);
    final unproven = m.lastResult.unprovenDomains;
    return [
      const SizedBox(height: 8),
      Tag(label: state, level: level),
      Text('${m.username} @ ${m.host} / ${m.folder}'),
      if (m.lastReadAt case final at?)
        Text('${l.dmarcLastRead}: ${relativeTimeOf(l, at)}', style: muted),
      if (m.lastError.isNotEmpty) Text(m.lastError),
      if (m.lastResult.mails > 0) Text(dmarcResultText(l, m.lastResult)),
      if (unproven.isNotEmpty) ...[
        Text(l.dmarcUnproven(unproven.join(', '))),
        Text(l.dmarcProveHint, style: muted),
      ],
      if (_mayWrite)
        Wrap(
          spacing: 8,
          children: [
            TextButton(
              key: const Key('dmarc-read'),
              onPressed: _c.busy ? null : () => _c.read(fromStart: false),
              child: Text(l.dmarcReadNow),
            ),
            TextButton(
              key: const Key('dmarc-read-again'),
              onPressed: _c.busy ? null : _readAgain,
              child: Text(l.dmarcReadAgain),
            ),
          ],
        ),
      if (_c.requested) Text(l.dmarcReadRequested, style: muted),
    ];
  }
}

/// The mailbox the reports come to. The stored password is never here.
class DmarcSettingsScreen extends StatefulWidget {
  const DmarcSettingsScreen({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final SecurityDmarcController controller;

  @override
  State<DmarcSettingsScreen> createState() => _DmarcSettingsScreenState();
}

class _DmarcSettingsScreenState extends State<DmarcSettingsScreen> {
  late final _box = widget.controller.value?.mailbox;
  late final _host = TextEditingController(text: _box?.host);
  late final _user = TextEditingController(text: _box?.username);
  late final _folder = TextEditingController(text: _box?.folder ?? 'INBOX');
  late final _min = TextEditingController(
    text: '${widget.controller.value?.minMessages ?? 10}',
  );
  final _password = TextEditingController();

  @override
  void dispose() {
    for (final c in [_host, _user, _folder, _min, _password]) {
      c.dispose();
    }
    super.dispose();
  }

  /// The stored password is for one user on one server.
  bool get _kept {
    final b = _box;
    return b != null &&
        b.passwordSet &&
        !b.passwordUnreadable &&
        b.host == _host.text.trim().toLowerCase() &&
        b.username == _user.text.trim();
  }

  bool get _complete =>
      (int.tryParse(_min.text.trim()) ?? 0) > 0 &&
      (_host.text.trim().isEmpty ||
          (_user.text.trim().isNotEmpty &&
              (_kept || _password.text.isNotEmpty)));

  Future<void> _save({bool remove = false}) async {
    final l = L.of(context);
    final navigator = Navigator.of(context);
    if (remove &&
        !await confirmSecurity(
          context,
          title: l.dmarcFormRemove,
          body: '${_box?.username} @ ${_box?.host}',
          action: l.dmarcFormRemoveConfirm,
        )) {
      return;
    }
    final done = await widget.controller.save(
      host: remove ? '' : _host.text,
      username: _user.text,
      folder: _folder.text,
      password: _password.text,
      minMessages: int.parse(_min.text.trim()),
    );
    if (done && mounted) navigator.pop();
  }

  Widget _field(
    String key,
    TextEditingController controller,
    String label, {
    String? hint,
    String? example,
    bool secret = false,
    TextInputType? keyboard,
  }) => Padding(
    padding: const EdgeInsets.only(bottom: 14),
    child: TextField(
      key: Key(key),
      controller: controller,
      obscureText: secret,
      autocorrect: false,
      enableSuggestions: !secret,
      keyboardType: keyboard,
      onChanged: (_) => setState(() {}),
      decoration: InputDecoration(
        labelText: label,
        helperText: hint,
        helperMaxLines: 4,
        hintText: example,
        border: const OutlineInputBorder(),
      ),
    ),
  );

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = widget.controller;
    return Scaffold(
      appBar: AppBar(title: Text(l.dmarcSettings)),
      body: ListenableBuilder(
        listenable: c,
        builder: (context, _) => ListView(
          padding: const EdgeInsets.all(16),
          children: [
            _field(
              'dmarc-host',
              _host,
              l.dmarcFormHost,
              hint: l.dmarcFormHostHint,
              example: 'imap.example.com',
              keyboard: TextInputType.url,
            ),
            _field(
              'dmarc-user',
              _user,
              l.dmarcFormUsername,
              example: 'dmarc@example.com',
              keyboard: TextInputType.emailAddress,
            ),
            _field(
              'dmarc-password',
              _password,
              l.dmarcFormPassword,
              hint: _kept ? l.dmarcFormPasswordKept : l.dmarcFormPasswordHint,
              secret: true,
            ),
            _field('dmarc-folder', _folder, l.dmarcFormFolder),
            _field(
              'dmarc-min',
              _min,
              l.dmarcFormMin,
              hint: l.dmarcFormMinHint,
              keyboard: TextInputType.number,
            ),
            FailureBanner(
              failure: c.failure,
              baseUrl: widget.session.baseUrl ?? '',
            ),
            FilledButton(
              key: const Key('dmarc-save'),
              onPressed: _complete && !c.busy ? _save : null,
              child: Text(l.securitySave),
            ),
            if (_box != null)
              TextButton(
                key: const Key('dmarc-remove'),
                onPressed: c.busy ? null : () => _save(remove: true),
                child: Text(l.dmarcFormRemove),
              ),
          ],
        ),
      ),
    );
  }
}

/// One domain and who sends in its name.
class DmarcDomainScreen extends StatefulWidget {
  const DmarcDomainScreen({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final SecurityDmarcDomainController controller;

  @override
  State<DmarcDomainScreen> createState() => _DmarcDomainScreenState();
}

class _DmarcDomainScreenState extends State<DmarcDomainScreen> {
  final _network = TextEditingController();
  final _note = TextEditingController();

  SecurityDmarcDomainController get _c => widget.controller;
  bool get _mayWrite => can(widget.session.me?.role, 'security.write');

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _c.refresh());
  }

  @override
  void dispose() {
    _network.dispose();
    _note.dispose();
    _c.dispose();
    super.dispose();
  }

  Future<void> _allow(String network, String note) async {
    if (await _c.allow(network, note) && mounted) {
      _network.clear();
      _note.clear();
    }
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailScreen<SecurityDmarcDomainDetail>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      title: _c.domain,
      builder: _content,
    ),
  );

  List<Widget> _content(BuildContext context, SecurityDmarcDomainDetail v) {
    final l = L.of(context);
    final muted = _muted(context);
    final d = v.domain;
    return [
      Wrap(
        spacing: 6,
        runSpacing: 4,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: _domainTags(l, d),
      ),
      if (d.reports > 0) Text(l.dmarcSummary(d.reports, d.reporters)),
      if (d.reports > 0 && !d.current) Text(l.dmarcNotCurrent, style: muted),
      DetailSection(
        title: l.dmarcSources,
        children: [
          Text(
            v.sources.isEmpty ? l.dmarcNoReports : l.dmarcSourcesHint,
            style: muted,
          ),
          for (final s in v.sources) _source(context, l, s),
        ],
      ),
      DetailSection(
        title: l.dmarcAllowed,
        children: [
          Text(l.dmarcAllowedHint, style: muted),
          if (v.allowed.isEmpty) Text(l.dmarcNoAllowed),
          for (final a in v.allowed)
            ListTile(
              key: Key('dmarc-allowed-${a.id}'),
              contentPadding: EdgeInsets.zero,
              title: Text(a.network),
              subtitle: Text(
                [
                  if (a.note.isNotEmpty) a.note,
                  a.createdByEmail.isEmpty
                      ? l.securityOwnerGone
                      : a.createdByEmail,
                  relativeTimeOf(l, a.createdAt),
                ].join(' · '),
              ),
              trailing: !_mayWrite
                  ? null
                  : IconButton(
                      key: Key('dmarc-delete-${a.id}'),
                      icon: const Icon(Icons.delete_outline),
                      tooltip: l.dmarcConfirmDelete,
                      onPressed: _c.busy
                          ? null
                          : () async {
                              if (await confirmSecurity(
                                context,
                                title: l.dmarcConfirmDelete,
                                body: a.network,
                                action: l.outboundDelete,
                              )) {
                                await _c.delete(a.id);
                              }
                            },
                    ),
            ),
          if (_mayWrite) ...[
            const SizedBox(height: 10),
            TextField(
              key: const Key('dmarc-network'),
              controller: _network,
              autocorrect: false,
              onChanged: (_) => setState(() {}),
              decoration: InputDecoration(
                labelText: l.dmarcNetwork,
                helperText: l.dmarcNetworkHint,
                hintText: '192.0.2.0/24',
                border: const OutlineInputBorder(),
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              key: const Key('dmarc-note'),
              controller: _note,
              maxLength: 500,
              decoration: InputDecoration(
                labelText: l.securityNote,
                counterText: '',
                border: const OutlineInputBorder(),
              ),
            ),
            const SizedBox(height: 10),
            FilledButton(
              key: const Key('dmarc-allow'),
              onPressed: _network.text.trim().isEmpty || _c.busy
                  ? null
                  : () => _allow(_network.text, _note.text),
              child: Text(l.dmarcAllow),
            ),
          ],
        ],
      ),
    ];
  }

  Widget _source(
    BuildContext context,
    L l,
    SecurityDmarcDomainDetailSourcesItem s,
  ) {
    final muted = _muted(context);
    final (label, level) = s.unauthorized
        ? (l.dmarcSourceUnauthorized, SeverityLevel.critical)
        : s.allowed
        ? (l.dmarcSourceAllowed, SeverityLevel.unknown)
        : s.passed == s.messages
        ? (l.dmarcSourcePasses, SeverityLevel.good)
        : s.passed > 0
        ? (l.dmarcSourcePartly, SeverityLevel.warning)
        : (l.dmarcSourceFails, SeverityLevel.unknown);
    final who = [s.name, s.owner].where((x) => x.isNotEmpty).join(' · ');
    return Card(
      key: Key('dmarc-source-${s.address}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(s.address, style: Theme.of(context).textTheme.titleSmall),
            if (who.isNotEmpty) Text(who, style: muted),
            const SizedBox(height: 4),
            Align(
              alignment: Alignment.centerLeft,
              child: Tag(label: label, level: level),
            ),
            const SizedBox(height: 4),
            Text(
              '${l.dmarcMessages}: ${s.messages} · '
              'SPF ${_share(l, s.spfPassed, s.messages)} · '
              'DKIM ${_share(l, s.dkimPassed, s.messages)} · '
              '${l.dmarcPassed}: ${_share(l, s.passed, s.messages)}',
            ),
            Text(
              '${l.dmarcLastSeen}: ${relativeTimeOf(l, s.lastSeenAt)}',
              style: muted,
            ),
            if (_mayWrite && !s.allowed && s.passed < s.messages)
              Align(
                alignment: Alignment.centerLeft,
                child: TextButton(
                  key: Key('dmarc-allow-${s.address}'),
                  onPressed: _c.busy
                      ? null
                      : () => setState(() => _network.text = s.address),
                  child: Text(l.dmarcAllow),
                ),
              ),
          ],
        ),
      ),
    );
  }
}
