// When scans run and what they look at (docs/contracts/scanner.md §2 and §3).
// Nothing is scanned before a person has agreed to the text about what a scan
// does, which is here in full; a newer text asks again. The server checks every
// target when it is added and before each scan.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../security.dart';
import '../session.dart';
import '../step_up.dart';
import 'form_parts.dart';
import 'scanner_status.dart' show scanLabel, scanOutcome;
import 'security_labels.dart';
import 'severity.dart';
import 'step_up_sheet.dart';
import 'theme.dart';

List<String> _list(String text) => [
  for (final part in text.split(','))
    if (part.trim().isNotEmpty) part.trim(),
];

class ScannerSettingsForm extends StatefulWidget {
  const ScannerSettingsForm({
    super.key,
    required this.session,
    required this.client,
    required this.settings,
    required this.consentVersion,
    required this.onSaved,
  });

  final SessionController session;
  final OpenlogClient client;
  final SecurityScanSettings settings;

  /// The version of the text that is agreed to here.
  final int consentVersion;
  final Future<void> Function() onSaved;

  @override
  State<ScannerSettingsForm> createState() => _ScannerSettingsFormState();
}

class _ScannerSettingsFormState extends State<ScannerSettingsForm>
    with
        Changes<ScannerSettingsForm>,
        AutomaticKeepAliveClientMixin<ScannerSettingsForm> {
  /// What was typed stays while the page is scrolled.
  @override
  bool get wantKeepAlive => true;

  SecurityScanSettings get _s => widget.settings;
  bool get _agreedBefore => _s.consentVersion >= widget.consentVersion;

  late bool _enabled = _s.enabled && _agreedBefore;
  bool _agree = false;
  late String _start = _s.window.start;
  late String _end = _s.window.end;
  late final _days = {..._s.window.days};
  late final _zone = TextEditingController(text: _s.window.timezone);
  late final _minutes = TextEditingController(text: '${_s.maxMinutes}');
  late final _qod = TextEditingController(text: '${_s.minQod}');
  late final _sources = TextEditingController(
    text: _s.sourceAddresses.join(', '),
  );
  bool _saved = false;
  bool _touched = false;

  @override
  void dispose() {
    for (final c in [_zone, _minutes, _qod, _sources]) {
      c.dispose();
    }
    super.dispose();
  }

  void _change(VoidCallback what) => setState(() {
    what();
    _saved = false;
    _touched = true;
  });

  bool get _needsConsent => _enabled && !_agreedBefore;
  bool get _minutesOk {
    final v = int.tryParse(_minutes.text.trim());
    return v != null && v >= 5 && v <= 720;
  }

  bool get _qodOk {
    final v = int.tryParse(_qod.text.trim());
    return v != null && v >= 0 && v <= 100;
  }

  bool get _ready =>
      canStepUp(widget.session) &&
      _touched &&
      _days.isNotEmpty &&
      _minutesOk &&
      _qodOk &&
      (!_needsConsent || _agree);

  Future<void> _save() async {
    final r = await run<void>(
      () => widget.client.updateSecurityScanner({
        'enabled': _enabled,
        'window': {
          'start': _start,
          'end': _end,
          'days': [..._days]..sort(),
          'timezone': _zone.text.trim(),
        },
        'max_minutes': int.parse(_minutes.text.trim()),
        'min_qod': int.parse(_qod.text.trim()),
        'source_addresses': _list(_sources.text),
        if (_needsConsent && _agree) 'consent_version': widget.consentVersion,
      }),
    );
    if (r == null) return;
    setState(() {
      _saved = true;
      _touched = false;
    });
    await widget.onSaved();
  }

  String _day(L l, int d) => switch (d) {
    1 => l.fleetPolicyWeekdaysMon,
    2 => l.fleetPolicyWeekdaysTue,
    3 => l.fleetPolicyWeekdaysWed,
    4 => l.fleetPolicyWeekdaysThu,
    5 => l.fleetPolicyWeekdaysFri,
    6 => l.fleetPolicyWeekdaysSat,
    _ => l.fleetPolicyWeekdaysSun,
  };

  @override
  Widget build(BuildContext context) {
    super.build(context);
    final l = L.of(context);
    final at = _s.consentAt;
    const gap = SizedBox(height: 14);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(l.scannerSettingsDescription, style: mutedText(context)),
        SwitchListTile(
          key: const Key('scanner-enabled'),
          contentPadding: EdgeInsets.zero,
          title: Text(l.scannerSettingsEnabled),
          value: _enabled,
          onChanged: (v) => _change(() => _enabled = v),
        ),
        if (_needsConsent) ...[
          NoteBox(
            key: const Key('scanner-consent'),
            warning: true,
            text: [
              l.scannerConsentTitle,
              for (final p in [
                l.scannerConsentCommands,
                l.scannerConsentTraffic,
                l.scannerConsentLoad,
                l.scannerConsentLogs,
              ])
                '• $p',
            ].join('\n\n'),
          ),
          CheckboxListTile(
            key: const Key('scanner-agree'),
            contentPadding: EdgeInsets.zero,
            controlAffinity: ListTileControlAffinity.leading,
            title: Text(l.scannerConsentAgree),
            value: _agree,
            onChanged: (v) => _change(() => _agree = v ?? false),
          ),
        ],
        if (_agreedBefore && at != null)
          Text(
            '${l.scannerConsentGiven(_s.consentEmail)} ${securityMoment(at)}',
            style: mutedText(context),
          ),
        gap,
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(
              child: ClockField(
                key: const Key('scanner-start'),
                label: l.scannerSettingsStart,
                value: _start,
                onChanged: (v) => _change(() => _start = v),
              ),
            ),
            const SizedBox(width: 10),
            Expanded(
              child: ClockField(
                key: const Key('scanner-end'),
                label: l.scannerSettingsEnd,
                value: _end,
                helper: _end.compareTo(_start) <= 0
                    ? l.scannerSettingsNextDay
                    : null,
                onChanged: (v) => _change(() => _end = v),
              ),
            ),
          ],
        ),
        gap,
        Text(l.scannerSettingsDays, style: mutedText(context)),
        Wrap(
          spacing: 6,
          children: [
            for (final d in const [1, 2, 3, 4, 5, 6, 0])
              FilterChip(
                key: Key('scanner-day-$d'),
                label: Text(_day(l, d)),
                selected: _days.contains(d),
                onSelected: (on) =>
                    _change(() => on ? _days.add(d) : _days.remove(d)),
              ),
          ],
        ),
        gap,
        LabelledField(
          key: const Key('scanner-timezone'),
          controller: _zone,
          label: l.scannerSettingsTimezone,
          hint: 'Europe/Istanbul',
          plain: true,
          onChanged: (_) => _change(() {}),
        ),
        gap,
        LabelledField(
          key: const Key('scanner-minutes'),
          controller: _minutes,
          label: l.scannerSettingsMaxMinutes,
          error: _minutesOk ? null : '5 – 720',
          keyboard: TextInputType.number,
          onChanged: (_) => _change(() {}),
        ),
        gap,
        LabelledField(
          key: const Key('scanner-qod'),
          controller: _qod,
          label: l.scannerSettingsMinQod,
          helper: l.scannerSettingsMinQodHint,
          error: _qodOk ? null : '0 – 100',
          keyboard: TextInputType.number,
          onChanged: (_) => _change(() {}),
        ),
        gap,
        LabelledField(
          key: const Key('scanner-sources'),
          controller: _sources,
          label: l.scannerSettingsSources,
          helper: l.scannerSettingsSourcesHint,
          hint: '10.0.0.5',
          plain: true,
          onChanged: (_) => _change(() {}),
        ),
        ChangeFailure(failure: failure, session: widget.session),
        if (_touched)
          Padding(
            padding: const EdgeInsets.only(top: 12),
            child: Text(l.settingsUnsaved, style: mutedText(context)),
          ),
        gap,
        FormButtons(
          actionKey: const Key('scanner-settings-save'),
          action: l.scannerOptionsSave,
          busy: busy,
          onAction: _ready ? _save : null,
        ),
        if (_saved) Text(l.scannerSettingsSaved),
      ],
    );
  }
}

String _kind(L l, SecurityScanKind k) => switch (k) {
  SecurityScanKind.host => l.scannerKindsHost,
  SecurityScanKind.domain => l.scannerKindsDomain,
  SecurityScanKind.image => l.scannerKindsImage,
  SecurityScanKind.github => l.scannerKindsGithub,
  SecurityScanKind.network => l.scannerKindsNetwork,
  _ => k.wire,
};

class ScannerTargets extends StatefulWidget {
  const ScannerTargets({
    super.key,
    required this.session,
    required this.client,
    required this.view,
    required this.onChanged,
  });

  final SessionController session;
  final OpenlogClient client;
  final SecurityScannerView view;
  final Future<void> Function() onChanged;

  @override
  State<ScannerTargets> createState() => _ScannerTargetsState();
}

class _ScannerTargetsState extends State<ScannerTargets>
    with Changes<ScannerTargets> {
  /// The target whose change failed, so that it says so and no other.
  String _on = '';

  Future<void> _act(String id, Future<void> Function() change) async {
    _on = id;
    await run<void>(change);
    // Also after a refusal: a proof that was not found is told by the target.
    if (mounted) await widget.onChanged();
  }

  Future<void> _form([SecurityScanTarget? target]) async {
    final saved = await Navigator.of(context).push(
      MaterialPageRoute<bool>(
        builder: (_) => ScanTargetForm(
          session: widget.session,
          client: widget.client,
          original: target,
        ),
      ),
    );
    if (saved ?? false) await widget.onChanged();
  }

  Future<void> _remove(SecurityScanTarget t) async {
    final l = L.of(context);
    if (await confirmSecurity(
      context,
      title: l.scannerTargetsRemoveTitle(t.name.isEmpty ? t.ref : t.name),
      body: l.scannerTargetsRemoveBody,
      action: l.scannerTargetsRemove,
    )) {
      await _act(t.id, () => widget.client.deleteSecurityScanTarget(t.id));
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final v = widget.view;
    final can = canStepUp(widget.session);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          l.scannerTargetsDescription('${v.scanner.maxTargets}'),
          style: mutedText(context),
        ),
        const SizedBox(height: 8),
        if (can)
          Align(
            alignment: Alignment.centerLeft,
            child: FilledButton(
              key: const Key('target-add'),
              onPressed: busy ? null : _form,
              child: Text(l.scannerTargetsAdd),
            ),
          ),
        if (v.targets.isEmpty)
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: Text(l.scannerTargetsEmpty),
          ),
        for (final t in v.targets) _card(l, t, can),
      ],
    );
  }

  Widget _card(L l, SecurityScanTarget t, bool can) {
    final theme = Theme.of(context);
    final muted = mutedText(context);
    final red = TextStyle(color: theme.colorScheme.error);
    final unproven = t.kind == SecurityScanKind.domain && t.verifiedAt == null;
    final proof = t.proof;
    final c = widget.client;
    return Card(
      key: Key('target-${t.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 6),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              t.name.isEmpty ? t.ref : t.name,
              style: theme.textTheme.titleSmall,
            ),
            if (t.address.isNotEmpty || (t.name.isNotEmpty && t.name != t.ref))
              Text(t.address.isEmpty ? t.ref : t.address, style: muted),
            const SizedBox(height: 6),
            Wrap(
              spacing: 6,
              runSpacing: 4,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                Tag(label: _kind(l, t.kind)),
                if (!t.enabled) Tag(label: l.scannerTargetsOff),
                Text(
                  '${l.scannerTargetsEvery} '
                  '${t.kind == SecurityScanKind.github ? l.scannerTargetsSixHours : l.scannerTargetsDays(t.intervalDays)}',
                  style: muted,
                ),
              ],
            ),
            if (t.kind == SecurityScanKind.domain)
              Text(l.scannerTargetsSixHoursDomain, style: muted),
            for (final s in t.scans)
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: Wrap(
                  spacing: 6,
                  runSpacing: 4,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    Text(scanLabel(l, s.scan)),
                    Tag(
                      label: scanOutcome(l, s.lastStatus.wire).$1,
                      level: scanOutcome(l, s.lastStatus.wire).$2,
                    ),
                    if (!unproven && t.enabled)
                      if (scanHasNoEngine(s.scan.wire, widget.view.scanner))
                        Text(l.scannerTargetsNoEngine, style: red)
                      else if (s.requested)
                        Text(l.scannerTargetsRequested, style: muted)
                      else
                        Text(
                          '${l.scannerTargetsNext} ${securityMoment(s.nextRunAt)}',
                          style: muted,
                        ),
                  ],
                ),
              ),
            if (unproven && proof != null) ...[
              const SizedBox(height: 8),
              Text(l.scannerProofIntro),
              const SizedBox(height: 4),
              Text(l.scannerProofDns, style: muted),
              SelectableText(
                proof.recordName,
                style: mono(theme.textTheme.bodySmall),
              ),
              Text(l.scannerProofWeb, style: muted),
              SelectableText(proof.url, style: mono(theme.textTheme.bodySmall)),
              Text(l.scannerProofValue, style: muted),
              OnceBox(
                key: Key('target-proof-${t.id}'),
                text: proof.value,
                share: true,
              ),
              if (t.verifyError.isNotEmpty) Text(t.verifyError, style: red),
            ],
            if (_on == t.id)
              ChangeFailure(failure: failure, session: widget.session),
            if (can)
              Wrap(
                spacing: 4,
                children: [
                  if (unproven)
                    TextButton(
                      key: Key('target-verify-${t.id}'),
                      onPressed: busy
                          ? null
                          : () => _act(
                              t.id,
                              () => c.verifySecurityScanTarget(t.id),
                            ),
                      child: Text(l.scannerProofCheck),
                    )
                  else
                    TextButton(
                      key: Key('target-run-${t.id}'),
                      onPressed: busy || !t.enabled
                          ? null
                          : () =>
                                _act(t.id, () => c.runSecurityScanTarget(t.id)),
                      child: Text(l.scannerTargetsRun),
                    ),
                  TextButton(
                    key: Key('target-toggle-${t.id}'),
                    onPressed: busy
                        ? null
                        : () => _act(
                            t.id,
                            () => c.updateSecurityScanTarget(t.id, {
                              'enabled': !t.enabled,
                              'interval_days': t.intervalDays,
                              'options': t.options.toJson(),
                            }),
                          ),
                    child: Text(
                      t.enabled
                          ? l.scannerTargetsDisable
                          : l.scannerTargetsEnable,
                    ),
                  ),
                  TextButton(
                    key: Key('target-edit-${t.id}'),
                    onPressed: busy ? null : () => _form(t),
                    child: Text(l.scannerTargetsEdit),
                  ),
                  TextButton(
                    key: Key('target-remove-${t.id}'),
                    onPressed: busy ? null : () => _remove(t),
                    child: Text(l.scannerTargetsRemove),
                  ),
                ],
              ),
          ],
        ),
      ),
    );
  }
}

/// A new target, or how often one is scanned and what is expected of a domain.
/// What it is cannot be changed: another host or name is another target.
class ScanTargetForm extends StatefulWidget {
  const ScanTargetForm({
    super.key,
    required this.session,
    required this.client,
    this.original,
  });

  final SessionController session;
  final OpenlogClient client;
  final SecurityScanTarget? original;

  @override
  State<ScanTargetForm> createState() => _ScanTargetFormState();
}

class _ScanTargetFormState extends State<ScanTargetForm>
    with Changes<ScanTargetForm> {
  late SecurityScanKind _what = widget.original?.kind ?? SecurityScanKind.host;
  final _ref = TextEditingController();

  /// Host id and address.
  (String, String)? _host;
  late final _days = TextEditingController(
    text: '${widget.original?.intervalDays ?? 7}',
  );
  late final _issuers = TextEditingController(
    text: widget.original?.options.expectedIssuers?.join(', ') ?? '',
  );
  late final _selectors = TextEditingController(
    text: widget.original?.options.dkimSelectors?.join(', ') ?? '',
  );
  SecurityScanCandidates? _candidates;
  SessionFailure? _notRead;
  bool _touched = false;

  @override
  void initState() {
    super.initState();
    if (widget.original == null) _read();
  }

  @override
  void dispose() {
    for (final c in [_ref, _days, _issuers, _selectors]) {
      c.dispose();
    }
    super.dispose();
  }

  /// The server asks for the proof here already, so that the change at the end
  /// of the form is not the place where somebody finds out.
  Future<void> _read() async {
    final (v, failed) = await attempt(widget.client.securityScanCandidates);
    if (!mounted) return;
    setState(() {
      _candidates = v;
      _notRead = failed;
    });
  }

  bool get _daysOk {
    final v = int.tryParse(_days.text.trim());
    return v != null && v >= 1 && v <= 90;
  }

  bool get _ready =>
      _daysOk &&
      (widget.original != null ||
          (_what == SecurityScanKind.host
              ? _host != null
              : _ref.text.trim().isNotEmpty));

  Future<void> _save() async {
    final options = {
      if (_what == SecurityScanKind.domain)
        'options': {
          'expected_issuers': _list(_issuers.text),
          'dkim_selectors': _list(_selectors.text),
        },
    };
    final days = int.parse(_days.text.trim());
    final original = widget.original;
    final r = await run<void>(
      () => original != null
          ? widget.client.updateSecurityScanTarget(original.id, {
              'enabled': original.enabled,
              'interval_days': days,
              'options': original.options.toJson(),
              ...options,
            })
          : widget.client.createSecurityScanTarget({
              'kind': _what.wire,
              'ref': _what == SecurityScanKind.host
                  ? _host!.$1
                  : _ref.text.trim(),
              'interval_days': days,
              if (_what == SecurityScanKind.host) 'address': _host!.$2,
              ...options,
            }),
    );
    if (r == null || !mounted) return;
    setState(() => _touched = false);
    Navigator.of(context).pop(true);
  }

  void _change([VoidCallback? what]) => setState(() {
    what?.call();
    _touched = true;
  });

  /// What is typed, with what openlog knows of to pick from.
  List<Widget> _typed(
    String label,
    String helper,
    String hint,
    List<(String, String)> known,
  ) => [
    LabelledField(
      key: const Key('target-ref'),
      controller: _ref,
      label: label,
      helper: helper,
      hint: hint,
      plain: true,
      onChanged: (_) => _change(),
    ),
    if (known.isNotEmpty)
      Wrap(
        spacing: 6,
        children: [
          for (final (value, name) in known.take(20))
            ActionChip(
              key: Key('target-known-$value'),
              label: Text(name),
              onPressed: () => _change(() => _ref.text = value),
            ),
        ],
      ),
  ];

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final original = widget.original;
    final known = _candidates;
    final hosts = [
      for (final h in known?.hosts ?? const <SecurityScanCandidatesHostsItem>[])
        for (final a in h.addresses) ((h.hostId, a), '${h.hostName} · $a'),
    ];
    return UnsavedGuard(
      changed: _touched,
      child: FormPage(
        title: original == null
            ? l.scannerTargetsAdd
            : l.scannerTargetsEditTitle,
        failure: failure ?? (_what == SecurityScanKind.host ? _notRead : null),
        baseUrl: widget.session.baseUrl ?? '',
        children: [
          if (original != null)
            Text(
              '${_kind(l, _what)} · '
              '${original.name.isEmpty ? original.ref : original.name}',
            )
          else ...[
            ChoiceField<SecurityScanKind>(
              key: const Key('target-kind'),
              label: l.scannerTargetsKind,
              value: _what,
              options: [
                for (final k in const [
                  SecurityScanKind.host,
                  SecurityScanKind.domain,
                  SecurityScanKind.image,
                  SecurityScanKind.github,
                  SecurityScanKind.network,
                ])
                  (k, _kind(l, k)),
              ],
              onChanged: (k) => _change(() {
                _what = k;
                _ref.clear();
              }),
            ),
            ...switch (_what) {
              SecurityScanKind.host => [
                if (known == null && _notRead == null)
                  const LinearProgressIndicator()
                else
                  ChoiceField<(String, String)>(
                    key: const Key('target-host'),
                    label: l.scannerAddHost,
                    helper: known != null && hosts.isEmpty
                        ? l.scannerAddNoHosts
                        : l.scannerAddHostHint,
                    value: _host,
                    options: hosts,
                    onChanged: hosts.isEmpty
                        ? null
                        : (h) => _change(() => _host = h),
                  ),
              ],
              SecurityScanKind.domain => _typed(
                l.scannerAddDomain,
                l.scannerAddDomainHint,
                l.scannerAddDomainExample,
                const [],
              ),
              SecurityScanKind.image => _typed(
                l.scannerAddImage,
                l.scannerAddImageHint,
                l.scannerAddImageExample,
                [for (final i in known?.images ?? const <String>[]) (i, i)],
              ),
              SecurityScanKind.github => _typed(
                l.scannerAddGithub,
                l.scannerAddGithubHint,
                l.scannerAddGithubExample,
                const [],
              ),
              _ => _typed(
                l.scannerAddNetwork,
                l.scannerAddNetworkHint,
                l.scannerAddNetworkExample,
                [
                  for (final n
                      in known?.networks ??
                          const <SecurityScanCandidatesNetworksItem>[])
                    (
                      n.network,
                      '${n.network} · ${l.scannerAddNetworkHosts(n.hosts)}',
                    ),
                ],
              ),
            },
          ],
          LabelledField(
            key: const Key('target-days'),
            controller: _days,
            label: l.scannerAddDays,
            error: _daysOk ? null : '1 – 90',
            keyboard: TextInputType.number,
            onChanged: (_) => _change(),
          ),
          if (_what == SecurityScanKind.domain) ...[
            LabelledField(
              key: const Key('target-issuers'),
              controller: _issuers,
              label: l.scannerAddIssuers,
              helper: l.scannerAddIssuersHint,
              hint: "Let's Encrypt",
              plain: true,
              onChanged: (_) => _change(),
            ),
            LabelledField(
              key: const Key('target-dkim'),
              controller: _selectors,
              label: l.scannerAddDkim,
              helper: l.scannerAddDkimHint,
              plain: true,
              onChanged: (_) => _change(),
            ),
          ],
          FormButtons(
            actionKey: const Key('target-save'),
            action: original == null ? l.scannerTargetsAdd : l.keysSave,
            busy: busy,
            onAction: _ready && (original == null || _touched) ? _save : null,
            onCancel: () => Navigator.of(context).maybePop(),
          ),
        ],
      ),
    );
  }
}
