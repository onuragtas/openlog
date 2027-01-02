// One connection to an identity provider: what to register there, what to enter
// here, who comes in with which role, and the tests. The steps of the web's
// wizard, as pages of one form that is saved as a whole.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../auth_browser.dart';
import '../session.dart';
import '../sso.dart';
import '../step_up.dart';
import 'failure_text.dart';
import 'form_parts.dart';
import 'list_scaffold.dart' show relativeTimeOf;
import 'severity.dart';
import 'sso_pages.dart';
import 'step_up_sheet.dart';
import 'theme.dart';

class SsoConnectionScreen extends StatefulWidget {
  const SsoConnectionScreen({
    super.key,
    required this.session,
    required this.controller,
    this.connectionId,
  });

  final SessionController session;
  final SsoController controller;

  /// Null makes a new one.
  final String? connectionId;

  @override
  State<SsoConnectionScreen> createState() => _SsoConnectionScreenState();
}

class _SsoConnectionScreenState extends State<SsoConnectionScreen>
    with Changes {
  late String? _id = widget.connectionId;
  late SsoDraft _d;
  late String _saved;
  late int _step = widget.connectionId == null ? 0 : 2;

  /// What the identity provider has to be told about this one connection.
  SSOStateServiceProvider? _sp;
  final _fields = <String, TextEditingController>{};

  SSOTestResult? _checks;
  bool _testing = false;
  String? _testFailure;

  @override
  void initState() {
    super.initState();
    _d = SsoDraft.of(_stored);
    _saved = _d.fingerprint;
    WidgetsBinding.instance.addPostFrameCallback((_) => _loadProvider());
  }

  @override
  void dispose() {
    for (final c in _fields.values) {
      c.dispose();
    }
    super.dispose();
  }

  SSOConnection? get _stored =>
      _id == null ? null : widget.controller.connection(_id!);

  bool get _dirty => _d.fingerprint != _saved;

  Future<void> _loadProvider() async {
    final id = _id;
    if (id == null) return;
    final (state, _) = await attempt(
      () => widget.controller.client.ssoConnection(id),
    );
    if (mounted && state != null) {
      setState(() => _sp = state.serviceProvider);
    }
  }

  /// Starts again from what is stored, without the secrets that were typed.
  void _reset() {
    _d = SsoDraft.of(_stored);
    _saved = _d.fingerprint;
    final old = [..._fields.values];
    _fields.clear();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      for (final c in old) {
        c.dispose();
      }
    });
  }

  Future<void> _save() async {
    final messenger = ScaffoldMessenger.of(context);
    final l = L.of(context);
    final c = widget.controller;
    final before = _stored;
    final r = await run(
      () => c.change(
        () => before == null
            ? c.client.createSsoConnection(_d.toInput(null))
            : c.client.updateSsoConnection(before.id, _d.toInput(before)),
      ),
    );
    if (r == null) return;
    setState(() {
      _id = r.$1.connection?.id ?? _id;
      _sp = r.$1.serviceProvider;
      _checks = null;
      _reset();
      // The values for the identity provider exist only now.
      if (_d.protocol == SSOConnectionProtocol.saml &&
          before?.protocol != SSOConnectionProtocol.saml) {
        _step = 1;
      }
    });
    messenger.showSnackBar(SnackBar(content: Text(l.ssoConnectionSaved)));
  }

  Future<void> _check() async {
    final c = widget.controller;
    final r = await run(() => c.change(() => c.client.testSsoConnection(_id!)));
    if (r != null) setState(() => _checks = r.$1);
  }

  /// A sign-in at the identity provider that signs nobody in here.
  Future<void> _testSignIn() async {
    final l = L.of(context);
    final c = widget.controller;
    setState(() => _testFailure = null);
    final r = await run(() => c.client.startSsoTest(_id!));
    if (r == null || !mounted) return;
    setState(() => _testing = true);
    String? failed;
    try {
      final back = await widget.session.browser(Uri.parse(r.$1));
      final error = back?.queryParameters['error'];
      if (error != null && error != 'cancelled') {
        failed = ssoErrorText(l, error);
      }
    } on AuthBrowserUnavailable {
      failed = l.ssoLoginNoBrowser;
    }
    if (!mounted) return;
    setState(() {
      _testing = false;
      _testFailure = failed;
    });
    // The result is on the connection, also when the browser was closed.
    await c.load();
    if (mounted && !_dirty) setState(_reset);
  }

  Future<void> _accept(String digest) async {
    final messenger = ScaffoldMessenger.of(context);
    final l = L.of(context);
    final c = widget.controller;
    final r = await run(
      () => c.change(() => c.client.acceptSsoMetadata(_id!, digest)),
    );
    if (r == null) return;
    messenger.showSnackBar(
      SnackBar(content: Text(l.ssoConnectionPendingConfirmed)),
    );
  }

  TextEditingController _text(String key, String value) =>
      _fields.putIfAbsent(key, () => TextEditingController(text: value));

  Widget _field(
    String key,
    String label,
    String value,
    void Function(String) set, {
    String? helper,
    String? hint,
    int lines = 1,
    bool code = false,
    TextInputType? keyboard,
    int? maxLength,
  }) => LabelledField(
    key: Key('sso-$key'),
    controller: _text(key, value),
    label: label,
    helper: helper,
    hint: hint,
    plain: true,
    code: code,
    lines: lines,
    keyboard: keyboard,
    maxLength: maxLength,
    onChanged: (v) => setState(() => set(v)),
  );

  Widget _switch(
    String key,
    String label,
    bool value,
    void Function(bool) set, {
    String? hint,
  }) => SwitchListTile(
    key: Key('sso-$key'),
    contentPadding: EdgeInsets.zero,
    title: Text(label),
    subtitle: hint == null ? null : Text(hint),
    value: value,
    onChanged: (v) => setState(() => set(v)),
  );

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: widget.controller,
    builder: (context, _) {
      final l = L.of(context);
      final state = widget.controller.state;
      final stored = _stored;
      final steps = [
        l.ssoConnectionStepProtocol,
        l.ssoConnectionStepServiceProvider,
        l.ssoConnectionStepIdentityProvider,
        l.ssoConnectionStepUsers,
      ];
      return UnsavedGuard(
        changed: _dirty,
        child: FormPage(
          title: stored == null
              ? l.ssoConnectionNewTitle
              : l.ssoConnectionEditTitle(ssoConnectionLabel(stored)),
          failure: failure,
          baseUrl: widget.session.baseUrl ?? '',
          children: [
            StepUpNote(session: widget.session),
            Text(l.ssoConnectionDescription, style: mutedText(context)),
            Semantics(
              label: l.ssoConnectionStepsLabel,
              container: true,
              child: Wrap(
                spacing: 6,
                children: [
                  for (final (i, name) in steps.indexed)
                    ChoiceChip(
                      key: Key('sso-step-$i'),
                      label: Text('${i + 1}. $name'),
                      showCheckmark: false,
                      selected: _step == i,
                      onSelected: (_) => setState(() => _step = i),
                    ),
                ],
              ),
            ),
            ...switch (_step) {
              0 => _protocol(l),
              1 => _provider(context, l),
              2 =>
                _d.protocol == SSOConnectionProtocol.oidc
                    ? _oidc(l)
                    : _saml(context, l),
              _ => _users(l),
            },
            if (_dirty) Text(l.settingsUnsaved, key: const Key('sso-unsaved')),
            FormButtons(
              actionKey: const Key('sso-save'),
              action: l.ssoConnectionSave,
              busy: busy,
              onAction:
                  !(state?.available ?? false) || (stored != null && !_dirty)
                  ? null
                  : _save,
              between: [
                OutlinedButton(
                  key: const Key('sso-step-back'),
                  onPressed: _step == 0 ? null : () => setState(() => _step--),
                  child: Text(l.ssoConnectionBack),
                ),
                if (_step < steps.length - 1)
                  OutlinedButton(
                    key: const Key('sso-step-next'),
                    onPressed: () => setState(() => _step++),
                    child: Text(l.ssoConnectionNext),
                  ),
              ],
            ),
            if (stored != null) ..._tests(context, l, stored),
          ],
        ),
      );
    },
  );

  List<Widget> _protocol(L l) => [
    RadioGroup<SSOConnectionProtocol>(
      groupValue: _d.protocol,
      onChanged: (v) => setState(() => _d.protocol = v ?? _d.protocol),
      child: Column(
        children: [
          RadioListTile(
            key: const Key('sso-protocol-oidc'),
            contentPadding: EdgeInsets.zero,
            value: SSOConnectionProtocol.oidc,
            title: Text(l.ssoConnectionOidc),
            subtitle: Text(l.ssoConnectionOidcHelp),
          ),
          RadioListTile(
            key: const Key('sso-protocol-saml'),
            contentPadding: EdgeInsets.zero,
            value: SSOConnectionProtocol.saml,
            title: Text(l.ssoConnectionSaml),
            subtitle: Text(l.ssoConnectionSamlHelp),
          ),
        ],
      ),
    ),
    _field(
      'name',
      l.ssoConnectionName,
      _d.name,
      (v) => _d.name = v,
      maxLength: 200,
    ),
    _switch(
      'enabled',
      l.ssoConnectionEnabled,
      _d.enabled,
      (v) => _d.enabled = v,
    ),
  ];

  List<Widget> _provider(BuildContext context, L l) {
    final sp = _sp ?? widget.controller.state?.serviceProvider;
    if (sp == null) return const [];
    final stored = _stored;
    final rows = <(String, String?)>[];
    String? note;
    if (_d.protocol == SSOConnectionProtocol.oidc) {
      rows.addAll([
        (l.ssoConnectionRedirectUri, sp.oidcRedirectUri),
        (l.ssoConnectionPostLogoutRedirectUri, sp.oidcPostLogoutRedirectUri),
      ]);
      if (stored?.protocol == SSOConnectionProtocol.oidc &&
          sp.oidcBackchannelLogoutUri != null) {
        rows.addAll([
          (l.ssoConnectionBackchannelLogoutUri, sp.oidcBackchannelLogoutUri),
          (l.ssoConnectionFrontchannelLogoutUri, sp.oidcFrontchannelLogoutUri),
        ]);
        note = l.ssoConnectionLogoutUrisHint;
      } else {
        note = l.ssoConnectionLogoutUrisSaveFirst;
      }
    } else if (stored?.protocol == SSOConnectionProtocol.saml &&
        sp.samlEntityId != null) {
      rows.addAll([
        (l.ssoConnectionEntityId, sp.samlEntityId),
        (l.ssoConnectionAcsUrl, sp.samlAcsUrl),
        (l.ssoConnectionSloUrl, sp.samlSloUrl),
        (l.ssoConnectionSloSoapUrl, sp.samlSloSoapUrl),
        (l.ssoConnectionMetadataUrl, sp.samlMetadataUrl),
        (l.ssoConnectionCertificate, sp.samlCertificatePem),
      ]);
    } else {
      note = l.ssoConnectionSamlSaveFirst;
    }
    return [
      Text(l.ssoConnectionSpIntro),
      Column(
        children: [
          for (final (label, value) in rows)
            if (value != null) CopyRow(label: label, value: value),
        ],
      ),
      if (note != null) Text(note, style: mutedText(context)),
    ];
  }

  List<Widget> _oidc(L l) {
    final secretSet = _stored?.oidc?.clientSecretSet ?? false;
    return [
      _field(
        'issuer',
        l.ssoConnectionIssuer,
        _d.issuer,
        (v) => _d.issuer = v,
        helper: l.ssoConnectionIssuerHint,
        keyboard: TextInputType.url,
      ),
      _field(
        'client-id',
        l.ssoConnectionClientId,
        _d.clientId,
        (v) => _d.clientId = v,
      ),
      SecretField(
        key: const Key('sso-client-secret'),
        controller: _text('client-secret', _d.clientSecret),
        label: l.ssoConnectionClientSecret,
        helper: secretSet ? l.ssoConnectionClientSecretKeep : null,
        enabled: !_d.removeSecret,
        onChanged: (v) => setState(() => _d.clientSecret = v),
      ),
      if (secretSet)
        _switch(
          'remove-secret',
          l.ssoConnectionClientSecretRemove,
          _d.removeSecret,
          (v) => _d.removeSecret = v,
        ),
      _field(
        'scopes',
        l.ssoConnectionScopes,
        _d.scopes,
        (v) => _d.scopes = v,
        helper: l.ssoConnectionScopesHint,
      ),
    ];
  }

  List<Widget> _saml(BuildContext context, L l) {
    final saml = _stored?.saml;
    return [
      Text(
        saml == null
            ? l.ssoConnectionMetadataHint
            : l.ssoConnectionMetadataStored,
        style: mutedText(context),
      ),
      _field(
        'metadata-url',
        l.ssoConnectionMetadataUrlLabel,
        _d.metadataUrl,
        (v) => _d.metadataUrl = v,
        keyboard: TextInputType.url,
      ),
      if (_d.metadataUrl.trim().isNotEmpty) ...[
        _field(
          'metadata-cert',
          l.ssoConnectionMetadataSigningCert,
          _d.metadataSigningCert,
          (v) => _d.metadataSigningCert = v,
          helper: l.ssoConnectionMetadataSigningCertHint,
          hint: '-----BEGIN CERTIFICATE-----',
          lines: 3,
          code: true,
        ),
        _switch(
          'unsigned',
          l.ssoConnectionAllowUnsignedMetadata,
          _d.allowUnsignedMetadata,
          (v) => _d.allowUnsignedMetadata = v,
          hint: l.ssoConnectionAllowUnsignedMetadataHint,
        ),
      ],
      _field(
        'metadata-xml',
        l.ssoConnectionMetadataXml,
        _d.metadataXml,
        (v) => _d.metadataXml = v,
        lines: 3,
        code: true,
      ),
      if (saml != null) _idp(context, l, saml),
      if (saml?.pendingMetadata case final pending?)
        _pending(context, l, pending),
      _switch(
        'sign-requests',
        l.ssoConnectionSignRequests,
        _d.signRequests,
        (v) => _d.signRequests = v,
      ),
      _switch(
        'idp-initiated',
        l.ssoConnectionAllowIdpInitiated,
        _d.allowIdpInitiated,
        (v) => _d.allowIdpInitiated = v,
        hint: l.ssoConnectionAllowIdpInitiatedHint,
      ),
      if (_d.allowIdpInitiated)
        _field(
          'relay-states',
          l.ssoConnectionRelayStates,
          _d.relayStates,
          (v) => _d.relayStates = v,
          helper: l.ssoConnectionRelayStatesHint,
          lines: 2,
        ),
    ];
  }

  Widget _values(BuildContext context, List<(String, String)> rows) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      for (final (label, value) in rows) ...[
        Text(label, style: mutedText(context)),
        SelectableText(
          value,
          style: mono(Theme.of(context).textTheme.bodySmall),
        ),
        const SizedBox(height: 8),
      ],
    ],
  );

  Widget _idp(BuildContext context, L l, SSOConnectionSaml s) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      _values(context, [
        (l.ssoConnectionIdpEntityId, s.idpEntityId),
        (l.ssoConnectionIdpSsoUrl, s.idpSsoUrl),
        if (s.idpSloUrl case final url?) (l.ssoConnectionIdpSloUrl, url),
        (l.ssoConnectionIdpCert, s.idpCertificates.join('\n')),
        if (s.metadataSigningCertificates.isNotEmpty)
          (
            l.ssoConnectionMetadataSigningPinned,
            s.metadataSigningCertificates.join('\n'),
          ),
      ]),
      if (s.idpCertNotAfter case final at?)
        Text(
          l.ssoConnectionIdpCertExpires(
            MaterialLocalizations.of(context).formatMediumDate(at.toLocal()),
          ),
        ),
      if (s.idpSloUrl == null)
        Text(l.ssoConnectionIdpNoSlo, style: mutedText(context)),
    ],
  );

  Widget _pending(
    BuildContext context,
    L l,
    SSOConnectionSamlPendingMetadata p,
  ) => Container(
    key: const Key('sso-pending'),
    padding: const EdgeInsets.all(12),
    decoration: BoxDecoration(
      border: Border.all(color: Theme.of(context).colorScheme.error),
      borderRadius: BorderRadius.circular(8),
    ),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          l.ssoConnectionPendingTitle,
          style: Theme.of(context).textTheme.titleSmall,
        ),
        const SizedBox(height: 4),
        Text(
          p.reason == SSOConnectionSamlPendingMetadataReason.signerChanged
              ? l.ssoConnectionPendingSignerChanged
              : l.ssoConnectionPendingChanged,
        ),
        const SizedBox(height: 8),
        _values(context, [
          (l.ssoConnectionIdpCert, p.idpCertificates.join('\n')),
          (l.ssoConnectionIdpSsoUrl, p.idpSsoUrl),
          if (p.idpSloUrl case final url?) (l.ssoConnectionIdpSloUrl, url),
          if (p.signerCertificate case final cert?)
            (l.ssoConnectionPendingSigner, cert),
        ]),
        OutlinedButton(
          key: const Key('sso-pending-accept'),
          onPressed: busy ? null : () => _accept(p.digest),
          child: Text(l.ssoConnectionPendingConfirm),
        ),
      ],
    ),
  );

  List<Widget> _users(L l) => [
    for (final (key, label, value, set, standard) in [
      (
        'email-attribute',
        l.ssoConnectionEmailAttribute,
        _d.emailAttribute,
        (String v) {
          _d.emailAttribute = v;
        },
        'email',
      ),
      (
        'name-attribute',
        l.ssoConnectionNameAttribute,
        _d.nameAttribute,
        (String v) {
          _d.nameAttribute = v;
        },
        'name',
      ),
      (
        'groups-attribute',
        l.ssoConnectionGroupsAttribute,
        _d.groupsAttribute,
        (String v) {
          _d.groupsAttribute = v;
        },
        'groups',
      ),
    ])
      _field(
        key,
        label,
        value,
        set,
        helper: l.ssoConnectionAttributeDefault(standard),
      ),
    ChoiceField<String>(
      key: const Key('sso-default-role'),
      label: l.ssoConnectionDefaultRole,
      helper: l.ssoConnectionDefaultRoleHint,
      value: _d.defaultRole,
      options: [...ssoRoles(l).reversed],
      onChanged: (v) => setState(() => _d.defaultRole = v),
    ),
    ChoiceField<int>(
      key: const Key('sso-max-age'),
      label: l.ssoConnectionSessionMaxAge,
      helper: l.ssoConnectionSessionMaxAgeHint,
      value: _d.maxAge,
      options: [
        (0, l.ssoConnectionMaxAgeNone),
        (3600, l.ssoConnectionMaxAge1h),
        (8 * 3600, l.ssoConnectionMaxAge8h),
        (24 * 3600, l.ssoConnectionMaxAge24h),
        (7 * 24 * 3600, l.ssoConnectionMaxAge7d),
        // Set through the API: kept, and shown in minutes.
        if (!ssoMaxAges.contains(_d.maxAge))
          (_d.maxAge, '${(_d.maxAge / 60).round()} min'),
      ],
      onChanged: (v) => setState(() => _d.maxAge = v),
    ),
    _switch('jit', l.ssoConnectionJit, _d.jit, (v) => _d.jit = v),
    if (_d.protocol == SSOConnectionProtocol.oidc)
      _switch(
        'email-verified',
        l.ssoConnectionRequireEmailVerified,
        _d.requireEmailVerified,
        (v) => _d.requireEmailVerified = v,
      ),
    _field(
      'logout-redirects',
      l.ssoConnectionLogoutRedirects,
      _d.logoutRedirects,
      (v) => _d.logoutRedirects = v,
      helper: l.ssoConnectionLogoutRedirectsHint,
      lines: 2,
    ),
    _switch(
      'external-invitations',
      l.ssoConnectionAllowExternalInvitations,
      _d.allowExternalInvitations,
      (v) => _d.allowExternalInvitations = v,
      hint: l.ssoConnectionAllowExternalInvitationsHint,
    ),
  ];

  List<Widget> _tests(BuildContext context, L l, SSOConnection stored) {
    final last = stored.lastTest;
    final email = last?.details['email'];
    final groups = last?.details['groups'];
    final role = switch (last?.details['role']) {
      'admin' => l.roleAdmin,
      'member' => l.roleMember,
      _ => l.roleViewer,
    };
    return [
      const Divider(),
      Text(
        l.ssoConnectionTestTitle,
        style: Theme.of(context).textTheme.titleSmall,
      ),
      Text(l.ssoConnectionTestSignInHint, style: mutedText(context)),
      Wrap(
        spacing: 8,
        runSpacing: 4,
        children: [
          OutlinedButton(
            key: const Key('sso-check'),
            onPressed: busy || _testing ? null : _check,
            child: Text(l.ssoConnectionTestChecks),
          ),
          OutlinedButton(
            key: const Key('sso-test-sign-in'),
            onPressed: busy || _testing ? null : _testSignIn,
            child: Text(l.ssoConnectionTestSignIn),
          ),
        ],
      ),
      if (_testing) Text(l.ssoLoginInBrowser),
      if (_testFailure case final text?) NoteBox(warning: true, text: text),
      for (final c in _checks?.checks ?? const <SSOTestResultChecksItem>[])
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Icon(
              c.ok ? Icons.check_circle : Icons.cancel,
              size: 18,
              semanticLabel: c.ok
                  ? l.ssoConnectionCheckOk
                  : l.ssoConnectionCheckFailed,
              color: severityTextColor(
                context,
                c.ok ? SeverityLevel.good : SeverityLevel.critical,
              ),
            ),
            const SizedBox(width: 8),
            Expanded(child: Text('${c.name}: ${c.message}')),
          ],
        ),
      if (last != null)
        Column(
          key: const Key('sso-last-test'),
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Wrap(
              spacing: 8,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                Text(l.ssoConnectionLastTest),
                Tag(
                  label: last.ok
                      ? l.ssoConnectionLastTestOk
                      : l.ssoConnectionLastTestFailed,
                  level: last.ok ? SeverityLevel.good : SeverityLevel.critical,
                ),
                Text(relativeTimeOf(l, last.at), style: mutedText(context)),
              ],
            ),
            if (last.ok && !last.current)
              Text(
                l.ssoConnectionLastTestOutdated,
                style: TextStyle(
                  color: severityTextColor(context, SeverityLevel.warning),
                ),
              ),
            if (last.error.isNotEmpty)
              Text(
                last.error,
                style: TextStyle(color: Theme.of(context).colorScheme.error),
              ),
            if (last.ok && email is String) ...[
              Text(l.ssoConnectionTestedAs(email, role)),
              Text(
                groups is List && groups.isNotEmpty
                    ? l.ssoConnectionTestedGroups(groups.join(', '))
                    : l.ssoConnectionTestedNoGroups,
              ),
            ],
          ],
        ),
    ];
  }
}
