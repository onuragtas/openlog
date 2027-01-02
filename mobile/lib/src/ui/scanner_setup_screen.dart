// Setting a scanner up, removing one, what scanners take from here, and what
// they look at and when (docs/contracts/scanner.md §2, §3 and §9, D-170,
// D-198). The code is shown once, in the command that uses it; the key the
// scanner gets for it is never here, and the GitHub token goes in and never
// comes out.
import 'dart:async';

import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../security.dart';
import '../security_setup.dart';
import '../session.dart';
import '../step_up.dart';
import 'detail_scaffold.dart';
import 'form_parts.dart';
import 'scanner_status.dart' show scanLabel;
import 'scanner_targets.dart';
import 'security_labels.dart';
import 'severity.dart';
import 'step_up_sheet.dart';

/// How often the page asks whether the scanner has come.
const scannerWaiting = Duration(seconds: 3);

const _scans = [
  SecurityScanName.openvas,
  SecurityScanName.nuclei,
  SecurityScanName.trivy,
  SecurityScanName.domain,
  SecurityScanName.github,
  SecurityScanName.discovery,
];

class ScannerSetupScreen extends StatefulWidget {
  const ScannerSetupScreen({
    super.key,
    required this.session,
    required this.client,
    required this.controller,
  });

  final SessionController session;
  final OpenlogClient client;
  final SecurityScannerController controller;

  @override
  State<ScannerSetupScreen> createState() => _ScannerSetupScreenState();
}

class _ScannerSetupScreenState extends State<ScannerSetupScreen>
    with Changes<ScannerSetupScreen> {
  SecurityScannerController get _c => widget.controller;
  late final _can = canStepUp(widget.session);
  String _version = '';

  SecurityScannerCode? _code;
  bool _elsewhere = false;
  bool _openvas = false;
  Timer? _poll;

  @override
  void initState() {
    super.initState();
    _c.refresh();
    _readVersion();
  }

  @override
  void dispose() {
    _poll?.cancel();
    super.dispose();
  }

  Future<void> _readVersion() async {
    final (v, _) = await attempt(widget.client.version);
    if (v != null && mounted) setState(() => _version = v.version);
  }

  Future<void> _create() async {
    final r = await run(widget.client.createSecurityScannerCode);
    if (r == null) return;
    setState(() => _code = r.$1);
    await _c.refresh();
    _poll?.cancel();
    _poll = Timer.periodic(scannerWaiting, (_) => _look());
  }

  Future<void> _look() async {
    await _c.refresh();
    if (mounted && _connected != null) _poll?.cancel();
  }

  Future<void> _drop(String id) async {
    await run(() => widget.client.deleteSecurityScannerCode(id));
    if (!mounted) return;
    _close();
    await _c.refresh();
  }

  void _close() {
    _poll?.cancel();
    setState(() => _code = null);
  }

  Future<void> _remove(SecurityScannerScannersItem s) async {
    final l = L.of(context);
    if (!await confirmSecurity(
      context,
      title: l.scannerStatusRemoveTitle(s.instance),
      body: l.scannerStatusRemoveBody,
      action: l.scannerStatusRemove,
    )) {
      return;
    }
    await run(() => widget.client.removeSecurityScanner(s.id ?? ''));
    if (mounted) await _c.refresh();
  }

  SecurityScannerScannersItem? get _connected {
    final id = _code?.id;
    if (id == null) return null;
    for (final s
        in _c.value?.scanner.scanners ??
            const <SecurityScannerScannersItem>[]) {
      if (s.id == id) return s;
    }
    return null;
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailScreen<SecurityScannerView>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      title: L.of(context).scannerStatusTitle,
      builder: _content,
    ),
  );

  List<Widget> _content(BuildContext context, SecurityScannerView v) {
    final l = L.of(context);
    final s = v.scanner;
    if (!s.available) return [Text(l.scannerUnavailable)];
    final scanners = s.scanners ?? const [];
    final options = s.options;
    return [
      Text(l.scannerStatusDescription, style: mutedText(context)),
      const SizedBox(height: 12),
      StepUpNote(session: widget.session),
      ChangeFailure(failure: failure, session: widget.session),
      if (scanners.isEmpty) Text(l.scannerStatusNone),
      for (final x in scanners) _scanner(context, l, x),
      const SizedBox(height: 12),
      ..._install(context, l, s, scanners),
      if (s.settings case final settings?)
        DetailSection(
          title: l.scannerSettingsTitle,
          children: [
            ScannerSettingsForm(
              key: ValueKey('${settings.enabled} ${settings.consentVersion}'),
              session: widget.session,
              client: widget.client,
              settings: settings,
              consentVersion: s.consentVersion,
              onSaved: _c.refresh,
            ),
          ],
        ),
      if (options != null)
        DetailSection(
          title: l.scannerOptionsTitle,
          children: [
            ScannerOptionsForm(
              key: ValueKey(options.github.tokenSet),
              session: widget.session,
              client: widget.client,
              options: options,
              scanners: scanners,
              onSaved: _c.refresh,
            ),
          ],
        ),
      if (s.settings != null)
        DetailSection(
          title: l.scannerTargetsTitle,
          children: [
            ScannerTargets(
              session: widget.session,
              client: widget.client,
              view: v,
              onChanged: _c.refresh,
            ),
          ],
        ),
    ];
  }

  Widget _scanner(BuildContext context, L l, SecurityScannerScannersItem x) =>
      Card(
        key: Key('setup-scanner-${x.instance}'),
        margin: const EdgeInsets.symmetric(vertical: 5),
        child: Padding(
          padding: const EdgeInsets.fromLTRB(14, 12, 14, 6),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                '${x.instance} ${x.version}'.trim(),
                style: Theme.of(context).textTheme.titleSmall,
              ),
              const SizedBox(height: 4),
              Wrap(
                spacing: 6,
                runSpacing: 4,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  if (x.keyRevoked ?? false)
                    Tag(
                      label: l.scannerStatusRevoked,
                      level: SeverityLevel.critical,
                    ),
                  Text(securityMoment(x.lastSeenAt), style: mutedText(context)),
                ],
              ),
              if (x.keyRevoked ?? false)
                Text(l.scannerStatusRevokedHint, style: mutedText(context))
              else if (x.enrolled == false)
                Text(l.scannerStatusOwnKey, style: mutedText(context)),
              if (_can && (x.id ?? '').isNotEmpty)
                TextButton(
                  key: Key('scanner-remove-${x.id}'),
                  onPressed: busy ? null : () => _remove(x),
                  child: Text(l.scannerStatusRemove),
                ),
            ],
          ),
        ),
      );

  List<Widget> _install(
    BuildContext context,
    L l,
    SecurityScanner s,
    List<SecurityScannerScannersItem> scanners,
  ) {
    final code = _code;
    final connected = _connected;
    if (connected != null) {
      return [
        NoteBox(
          key: const Key('scanner-connected'),
          text: l.scannerConnected(connected.instance),
        ),
      ];
    }
    if (!_can) return const [];
    final pending = s.pendingCode;
    if (code == null) {
      return [
        Align(
          alignment: Alignment.centerLeft,
          child: FilledButton(
            key: const Key('scanner-code-create'),
            onPressed: busy ? null : _create,
            child: Text(
              scanners.isEmpty
                  ? l.scannerInstallStart
                  : l.scannerInstallAnother,
            ),
          ),
        ),
        if (pending != null) ...[
          const SizedBox(height: 8),
          Text(
            '${l.scannerInstallPending(pending.createdByEmail)} '
            '${securityMoment(pending.expiresAt)}',
            style: mutedText(context),
          ),
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton(
              key: const Key('scanner-code-drop'),
              onPressed: busy ? null : () => _drop(pending.id),
              child: Text(l.scannerInstallDrop),
            ),
          ),
        ],
        if (scanners.isNotEmpty)
          ExpansionTile(
            key: const Key('scanner-maintain'),
            tilePadding: EdgeInsets.zero,
            title: Text(l.scannerInstallMaintain),
            children: [
              Text(l.scannerInstallUpdate, style: mutedText(context)),
              OnceBox(text: scannerCommand(version: _version)!, share: true),
              Text(l.scannerInstallAddOpenvas, style: mutedText(context)),
              OnceBox(
                text: scannerCommand(version: _version, openvas: true)!,
                share: true,
              ),
            ],
          ),
      ];
    }
    final origin = originOf(widget.client.baseUrl);
    final command = scannerCommand(
      version: _version,
      code: code.code ?? '',
      apiUrl: _elsewhere ? origin : null,
      openvas: _openvas,
    );
    final gone = pending?.id != code.id && !busy && !_c.loadingFirst;
    return [
      Text(
        l.scannerInstallWhere,
        style: Theme.of(context).textTheme.titleSmall,
      ),
      RadioGroup<bool>(
        groupValue: _elsewhere,
        onChanged: (v) => setState(() => _elsewhere = v ?? false),
        child: Column(
          children: [
            RadioListTile<bool>(
              key: const Key('scanner-here'),
              contentPadding: EdgeInsets.zero,
              value: false,
              title: Text(l.scannerInstallHere),
              subtitle: Text(l.scannerInstallHereHint),
            ),
            RadioListTile<bool>(
              key: const Key('scanner-elsewhere'),
              contentPadding: EdgeInsets.zero,
              value: true,
              title: Text(l.scannerInstallElsewhere),
              subtitle: Text(l.scannerInstallElsewhereHint),
            ),
          ],
        ),
      ),
      CheckboxListTile(
        key: const Key('scanner-openvas'),
        contentPadding: EdgeInsets.zero,
        controlAffinity: ListTileControlAffinity.leading,
        title: Text(l.scannerInstallOpenvas),
        subtitle: Text(l.scannerInstallOpenvasHint),
        value: _openvas,
        onChanged: (v) => setState(() => _openvas = v ?? false),
      ),
      if (_openvas)
        NoteBox(
          warning: true,
          text: _elsewhere
              ? l.scannerInstallMemoryElsewhere
              : l.scannerInstallMemoryHere,
        ),
      if (_elsewhere && (isLoopback(origin) || origin.startsWith('http://')))
        Padding(
          padding: const EdgeInsets.only(top: 8),
          child: NoteBox(
            warning: true,
            text: isLoopback(origin)
                ? l.scannerLoopback(origin)
                : l.scannerInstallPlainHttp(origin),
          ),
        ),
      if (gone)
        Padding(
          padding: const EdgeInsets.only(top: 8),
          child: NoteBox(
            key: const Key('scanner-code-gone'),
            warning: true,
            text: l.scannerInstallGone,
          ),
        )
      else if (command != null) ...[
        OnceBox(
          key: const Key('scanner-command'),
          intro: l.scannerInstallRun,
          text: command,
          after: [
            '${l.scannerInstallOnce} ${securityMoment(code.expiresAt)}.',
            if (!_elsewhere) l.scannerInstallDir,
          ].join(' '),
          share: true,
        ),
        Row(
          children: [
            const SizedBox(
              width: 14,
              height: 14,
              child: CircularProgressIndicator(strokeWidth: 2),
            ),
            const SizedBox(width: 8),
            Expanded(child: Text(l.scannerInstallWaiting)),
          ],
        ),
      ] else
        NoteBox(warning: true, text: l.scannerInstallNoCommand(origin)),
      Wrap(
        spacing: 8,
        children: [
          if (gone)
            TextButton(
              key: const Key('scanner-code-again'),
              onPressed: busy ? null : _create,
              child: Text(l.scannerInstallAgain),
            ),
          TextButton(
            key: const Key('scanner-code-discard'),
            onPressed: busy
                ? null
                : gone
                ? _close
                : () => _drop(code.id),
            child: Text(gone ? l.close : l.scannerInstallDrop),
          ),
        ],
      ),
    ];
  }
}

/// What scanners take from here instead of from their environment. The
/// environment wins, and the form says where it does.
class ScannerOptionsForm extends StatefulWidget {
  const ScannerOptionsForm({
    super.key,
    required this.session,
    required this.client,
    required this.options,
    required this.scanners,
    required this.onSaved,
  });

  final SessionController session;
  final OpenlogClient client;
  final SecurityScannerOptions options;
  final List<SecurityScannerScannersItem> scanners;
  final Future<void> Function() onSaved;

  @override
  State<ScannerOptionsForm> createState() => _ScannerOptionsFormState();
}

class _ScannerOptionsFormState extends State<ScannerOptionsForm>
    with Changes<ScannerOptionsForm>, AutomaticKeepAliveClientMixin {
  /// What was typed stays while the page is scrolled.
  @override
  bool get wantKeepAlive => true;

  SecurityScannerOptions get _o => widget.options;
  late final _off = {..._o.disabledScans};
  late final _rate = TextEditingController(text: '${_o.nucleiRate}');
  late bool _certificates = _o.ctUrl != 'off';
  late final _ct = TextEditingController(
    text: _o.ctUrl == 'off' ? '' : _o.ctUrl,
  );
  late final _github = TextEditingController(text: _o.github.apiUrl);
  final _token = TextEditingController();
  bool _remove = false;
  bool _saved = false;

  @override
  void dispose() {
    for (final c in [_rate, _ct, _github, _token]) {
      c.dispose();
    }
    super.dispose();
  }

  void _change(VoidCallback what) => setState(() {
    what();
    _saved = false;
  });

  /// The stored token is for one address: it is not sent to another.
  bool get _moved =>
      _o.github.tokenSet &&
      _github.text.trim().replaceAll(RegExp(r'/+$'), '') != _o.github.apiUrl &&
      _token.text.isEmpty &&
      !_remove;

  bool get _ready {
    final rate = int.tryParse(_rate.text.trim()) ?? 0;
    return canStepUp(widget.session) && rate >= 1 && rate <= 500 && !_moved;
  }

  Future<void> _save() async {
    final l = L.of(context);
    if (_remove &&
        !await confirmSecurity(
          context,
          title: l.scannerOptionsTokenRemove,
          body: l.scannerOptionsTokenRemoveBody,
          action: l.scannerOptionsSave,
        )) {
      return;
    }
    final token = _token.text.trim();
    final r = await run<void>(
      () => widget.client.updateSecurityScannerOptions({
        'disabled_scans': [
          for (final s in _scans)
            if (_off.contains(s)) s.wire,
        ],
        'nuclei_rate': int.parse(_rate.text.trim()),
        'ct_url': _certificates ? _ct.text.trim() : 'off',
        'github_api_url': _github.text.trim(),
        if (_remove)
          'github_token': ''
        else if (token.isNotEmpty)
          'github_token': token,
      }),
    );
    if (r == null) return;
    setState(() {
      _token.clear();
      _remove = false;
      _saved = true;
    });
    await widget.onSaved();
  }

  /// Which scanners have [name] from their environment: changing it here does
  /// nothing for them.
  List<Widget> _environment(L l, String name) => [
    for (final s in widget.scanners)
      if (s.environment?[name] case final value?)
        Text(
          value.isEmpty
              ? l.scannerOptionsEnvironment(s.instance)
              : l.scannerOptionsEnvironmentValue(s.instance, value),
          style: TextStyle(color: Theme.of(context).colorScheme.error),
        ),
  ];

  @override
  Widget build(BuildContext context) {
    super.build(context);
    final l = L.of(context);
    final muted = mutedText(context);
    final red = TextStyle(color: Theme.of(context).colorScheme.error);
    final github = _o.github;
    final setAt = github.tokenSetAt;
    final hasOpenvas = widget.scanners.any(
      (s) => s.engines.any((e) => e.scan == SecurityScanName.openvas.wire),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(l.scannerOptionsDescription, style: muted),
        for (final s in _scans)
          CheckboxListTile(
            key: Key('scan-on-${s.wire}'),
            contentPadding: EdgeInsets.zero,
            controlAffinity: ListTileControlAffinity.leading,
            title: Text(scanLabel(l, s)),
            subtitle:
                s == SecurityScanName.openvas &&
                    widget.scanners.isNotEmpty &&
                    !hasOpenvas
                ? Text(l.scannerOptionsNoEngine)
                : null,
            value: !_off.contains(s),
            onChanged: (on) =>
                _change(() => on ?? false ? _off.remove(s) : _off.add(s)),
          ),
        ..._environment(l, 'scans'),
        const SizedBox(height: 14),
        LabelledField(
          key: const Key('scanner-rate'),
          controller: _rate,
          label: l.scannerOptionsRate,
          helper: l.scannerOptionsRateHint,
          keyboard: TextInputType.number,
          onChanged: (_) => _change(() {}),
        ),
        ..._environment(l, 'nuclei_rate'),
        SwitchListTile(
          key: const Key('scanner-certificates'),
          contentPadding: EdgeInsets.zero,
          title: Text(l.scannerOptionsCertificates),
          value: _certificates,
          onChanged: (v) => _change(() => _certificates = v),
        ),
        LabelledField(
          key: const Key('scanner-ct'),
          controller: _ct,
          label: l.scannerOptionsCt,
          helper: l.scannerOptionsCtHint,
          hint: 'https://crt.sh',
          plain: true,
          enabled: _certificates,
          keyboard: TextInputType.url,
          onChanged: (_) => _change(() {}),
        ),
        ..._environment(l, 'ct_url'),
        const SizedBox(height: 14),
        LabelledField(
          key: const Key('scanner-github'),
          controller: _github,
          label: l.scannerOptionsGithubUrl,
          helper: l.scannerOptionsGithubUrlHint,
          hint: 'https://api.github.com',
          error: _moved ? l.scannerOptionsTokenMoved(github.apiUrl) : null,
          plain: true,
          keyboard: TextInputType.url,
          onChanged: (_) => _change(() {}),
        ),
        ..._environment(l, 'github_api_url'),
        const SizedBox(height: 14),
        SecretField(
          key: const Key('scanner-token'),
          controller: _token,
          label: l.scannerOptionsToken,
          helper: l.scannerOptionsTokenHint,
          hint: github.tokenSet ? l.scannerOptionsTokenStored : 'github_pat_…',
          enabled: !_remove && _o.secretsConfigured,
          onChanged: (_) => _change(() {}),
        ),
        if (!_o.secretsConfigured)
          Text(l.scannerOptionsNoSecretsKey, style: red),
        if (github.tokenUnreadable)
          Text(l.scannerOptionsTokenUnreadable, style: red),
        if (github.tokenSet) ...[
          Text(
            [
              l.scannerOptionsTokenSetBy(github.tokenSetByEmail),
              if (setAt != null) securityMoment(setAt),
            ].join(' '),
            style: muted,
          ),
          CheckboxListTile(
            key: const Key('scanner-token-remove'),
            contentPadding: EdgeInsets.zero,
            controlAffinity: ListTileControlAffinity.leading,
            title: Text(l.scannerOptionsTokenRemove),
            value: _remove,
            onChanged: (v) => _change(() {
              _remove = v ?? false;
              if (_remove) _token.clear();
            }),
          ),
        ],
        ..._environment(l, 'github_token'),
        ChangeFailure(failure: failure, session: widget.session),
        const SizedBox(height: 16),
        FormButtons(
          actionKey: const Key('scanner-options-save'),
          action: l.scannerOptionsSave,
          busy: busy,
          onAction: _ready ? _save : null,
        ),
        if (_saved) Text(l.scannerOptionsSaved),
      ],
    );
  }
}
