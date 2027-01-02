// The pages behind the single sign-on tab: which group becomes which role, who
// must sign in with it, and the tokens that an identity provider provisions
// people with.
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../session.dart';
import '../sso.dart';
import '../step_up.dart';
import 'form_parts.dart';
import 'keys_tabs.dart' show confirmRevoke;
import 'list_scaffold.dart' show relativeTimeOf;
import 'severity.dart';
import 'theme.dart';

/// A value to take to another program, with a button that copies it. Nothing
/// secret: for those there is [OnceBox].
class CopyRow extends StatelessWidget {
  const CopyRow({super.key, required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Padding(
      padding: const EdgeInsets.only(top: 8),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(label, style: mutedText(context)),
                SelectableText(
                  value,
                  style: mono(Theme.of(context).textTheme.bodySmall),
                ),
              ],
            ),
          ),
          IconButton(
            tooltip: '${l.copy}: $label',
            icon: const Icon(Icons.copy, size: 18),
            onPressed: () async {
              final messenger = ScaffoldMessenger.of(context);
              await Clipboard.setData(ClipboardData(text: value));
              messenger.showSnackBar(SnackBar(content: Text(l.copied)));
            },
          ),
        ],
      ),
    );
  }
}

/// Asks before a page with changes that are not saved is left.
class UnsavedGuard extends StatelessWidget {
  const UnsavedGuard({super.key, required this.dirty, required this.child});

  final bool dirty;
  final Widget child;

  @override
  Widget build(BuildContext context) => PopScope(
    canPop: !dirty,
    onPopInvokedWithResult: (left, _) async {
      if (left) return;
      final l = L.of(context);
      final navigator = Navigator.of(context);
      final leave = await showDialog<bool>(
        context: context,
        builder: (context) => AlertDialog(
          title: Text(l.settingsUnsaved),
          actions: [
            TextButton(
              key: const Key('unsaved-stay'),
              onPressed: () => Navigator.of(context).pop(false),
              child: Text(l.unsavedStay),
            ),
            FilledButton(
              key: const Key('unsaved-leave'),
              onPressed: () => Navigator.of(context).pop(true),
              child: Text(l.unsavedLeave),
            ),
          ],
        ),
      );
      if (leave ?? false) navigator.pop();
    },
    child: child,
  );
}

/// IdP groups to roles, of the organization or of one connection.
class SsoMappingsScreen extends StatefulWidget {
  const SsoMappingsScreen({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final SsoController controller;

  @override
  State<SsoMappingsScreen> createState() => _SsoMappingsScreenState();
}

class _MappingRow {
  _MappingRow(String group, this.role)
    : group = TextEditingController(text: group);

  final TextEditingController group;
  String role;
}

class _SsoMappingsScreenState extends State<SsoMappingsScreen> with Changes {
  String _scope = '';
  List<_MappingRow>? _rows;
  bool _dirty = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _load());
  }

  @override
  void dispose() {
    _drop();
    super.dispose();
  }

  void _drop() {
    for (final r in _rows ?? const <_MappingRow>[]) {
      r.group.dispose();
    }
  }

  String? get _connection => _scope.isEmpty ? null : _scope;

  void _show(List<SSORoleMapping> mappings) => setState(() {
    final old = _rows;
    _rows = [for (final m in mappings) _MappingRow(m.group, m.role.wire)];
    _dirty = false;
    // After the fields that use them are gone.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      for (final r in old ?? const <_MappingRow>[]) {
        r.group.dispose();
      }
    });
  });

  Future<void> _load() async {
    final r = await run(
      () => widget.controller.client.ssoRoleMappings(_connection),
    );
    if (r != null) _show(r.$1);
  }

  Future<void> _save() async {
    final messenger = ScaffoldMessenger.of(context);
    final saved = L.of(context).ssoMappingsSaved;
    final r = await run(
      () => widget.controller.client.putSsoRoleMappings(
        _connection,
        ssoFilledMappings([for (final r in _rows!) (r.group.text, r.role)]),
      ),
    );
    if (r == null) return;
    _show(r.$1);
    messenger.showSnackBar(SnackBar(content: Text(saved)));
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final rows = _rows;
    return UnsavedGuard(
      dirty: _dirty,
      child: FormPage(
        title: l.ssoMappingsTitle,
        failure: failure,
        baseUrl: widget.session.baseUrl ?? '',
        children: [
          Text(l.ssoMappingsDescription, style: mutedText(context)),
          ChoiceField<String>(
            key: const Key('sso-mapping-scope'),
            label: l.ssoMappingsScope,
            helper: l.ssoMappingsFallbackHint,
            value: _scope,
            options: [
              ('', l.ssoMappingsOrgWide),
              for (final c
                  in widget.controller.state?.connections ??
                      const <SSOConnection>[])
                (c.id, ssoConnectionLabel(c)),
            ],
            // What was typed for the one before would be gone.
            onChanged: busy || _dirty
                ? null
                : (v) {
                    _scope = v;
                    _load();
                  },
          ),
          if (rows == null && busy)
            const Center(child: CircularProgressIndicator()),
          if (rows != null) ...[
            if (rows.isEmpty)
              Text(l.ssoMappingsEmpty, style: mutedText(context)),
            for (final (i, r) in rows.indexed)
              Card(
                key: ObjectKey(r),
                margin: EdgeInsets.zero,
                child: Padding(
                  padding: const EdgeInsets.fromLTRB(12, 14, 12, 4),
                  child: Column(
                    children: [
                      LabelledField(
                        key: Key('sso-mapping-group-$i'),
                        controller: r.group,
                        label: l.ssoMappingsGroup,
                        plain: true,
                        maxLength: 512,
                        onChanged: (_) => setState(() => _dirty = true),
                      ),
                      const SizedBox(height: 10),
                      ChoiceField<String>(
                        key: Key('sso-mapping-role-$i'),
                        label: l.ssoMappingsRole,
                        value: r.role,
                        options: ssoRoles(l),
                        onChanged: (v) => setState(() {
                          r.role = v;
                          _dirty = true;
                        }),
                      ),
                      Align(
                        alignment: Alignment.centerRight,
                        child: TextButton(
                          key: Key('sso-mapping-remove-$i'),
                          onPressed: () => setState(() {
                            rows.removeAt(i);
                            _dirty = true;
                            WidgetsBinding.instance.addPostFrameCallback(
                              (_) => r.group.dispose(),
                            );
                          }),
                          child: Text(l.ssoMappingsRemove),
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            if (_dirty) Text(l.settingsUnsaved),
            FormButtons(
              actionKey: const Key('sso-mapping-save'),
              action: l.ssoMappingsSave,
              busy: busy,
              onAction: _dirty ? _save : null,
              between: [
                OutlinedButton(
                  key: const Key('sso-mapping-add'),
                  onPressed: busy
                      ? null
                      : () => setState(() {
                          rows.add(_MappingRow('', 'viewer'));
                          _dirty = true;
                        }),
                  child: Text(l.ssoMappingsAdd),
                ),
              ],
            ),
          ],
        ],
      ),
    );
  }
}

/// The roles that a group or a connection can give. Owner is given by a person.
List<(String, String)> ssoRoles(L l) => [
  ('admin', l.roleAdmin),
  ('member', l.roleMember),
  ('viewer', l.roleViewer),
];

/// Who has to sign in with single sign-on, and which owners may still use their
/// password.
class SsoEnforcementScreen extends StatefulWidget {
  const SsoEnforcementScreen({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final SsoController controller;

  @override
  State<SsoEnforcementScreen> createState() => _SsoEnforcementScreenState();
}

class _SsoEnforcementScreenState extends State<SsoEnforcementScreen>
    with Changes {
  List<Member>? _owners;
  SessionFailure? _ownersFailed;
  String? _id;

  /// Null until somebody changes it.
  Set<String>? _breakGlass;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _loadOwners());
  }

  Future<void> _loadOwners() async {
    final (members, failed) = await attempt(
      () async => (await widget.controller.client.members()).members,
    );
    if (!mounted) return;
    setState(() {
      _owners = [
        for (final m in members ?? const <Member>[])
          if (m.role == Role.owner) m,
      ];
      _ownersFailed = failed;
    });
  }

  Future<void> _send(SSOConnection x, bool enforce, Set<String> chosen) async {
    final l = L.of(context);
    final c = widget.controller;
    if (enforce && !x.enforce) {
      final sure = await showDialog<bool>(
        context: context,
        builder: (context) => AlertDialog(
          title: Text(l.ssoEnforcementEnforce),
          content: Text(l.ssoEnforcementConfirm),
          actions: [
            TextButton(
              onPressed: () => Navigator.of(context).pop(false),
              child: Text(l.cancel),
            ),
            FilledButton(
              key: const Key('sso-enforce-confirm'),
              onPressed: () => Navigator.of(context).pop(true),
              child: Text(l.ssoEnforcementConfirmButton),
            ),
          ],
        ),
      );
      if (!(sure ?? false) || !mounted) return;
    }
    final r = await run(
      () => c.change(
        () => c.client.setSsoEnforcement(
          x.id,
          enforce: enforce,
          breakGlassUserIds: [...chosen],
        ),
      ),
    );
    if (r != null) setState(() => _breakGlass = null);
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: widget.controller,
    builder: (context, _) => UnsavedGuard(
      dirty: _breakGlass != null,
      child: FormPage(
        title: L.of(context).ssoEnforcementTitle,
        failure: failure ?? _ownersFailed,
        baseUrl: widget.session.baseUrl ?? '',
        children: _content(context),
      ),
    ),
  );

  List<Widget> _content(BuildContext context) {
    final l = L.of(context);
    final connections =
        widget.controller.state?.connections ?? const <SSOConnection>[];
    if (connections.isEmpty) return [Text(l.ssoNoConnections)];
    final x = widget.controller.connection(_id ?? '') ?? connections.first;
    final me = widget.session.me;
    final owner = me?.role == Role.owner;
    final chosen = _breakGlass ?? {...x.breakGlassUserIds};
    final needs = [
      (x.enabled, l.ssoEnforcementReqEnabled),
      (x.tested, l.ssoEnforcementReqTested),
      (
        widget.controller.domains.any(
          (d) => d.verified && ssoRoutesTo(d, connections, x.id),
        ),
        l.ssoEnforcementReqDomain,
      ),
      (chosen.isNotEmpty, l.ssoEnforcementReqBreakGlass),
    ];
    return [
      Text(l.ssoEnforcementDescription, style: mutedText(context)),
      if (connections.length > 1)
        ChoiceField<String>(
          key: const Key('sso-enforce-connection'),
          label: l.ssoEnforcementConnection,
          value: x.id,
          options: [for (final c in connections) (c.id, ssoConnectionLabel(c))],
          onChanged: busy
              ? null
              : (v) => setState(() {
                  _id = v;
                  _breakGlass = null;
                }),
        ),
      Text(
        x.enforce ? l.ssoEnforcementActive : l.ssoEnforcementInactive,
        key: const Key('sso-enforce-state'),
        style: Theme.of(context).textTheme.titleSmall,
      ),
      if (!owner) NoteBox(text: l.ssoEnforcementOwnerOnly),
      if (!x.enforce)
        Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(l.ssoEnforcementPrerequisites),
            for (final (ok, text) in needs)
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Icon(
                      ok ? Icons.check_circle : Icons.circle_outlined,
                      size: 18,
                      color: ok
                          ? severityTextColor(context, SeverityLevel.good)
                          : null,
                      semanticLabel: ok ? l.ssoConnectionCheckOk : null,
                    ),
                    const SizedBox(width: 8),
                    Expanded(child: Text(text)),
                  ],
                ),
              ),
          ],
        ),
      Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(l.ssoEnforcementBreakGlass),
          Text(l.ssoEnforcementBreakGlassHint, style: mutedText(context)),
          for (final o in _owners ?? const <Member>[])
            CheckboxListTile(
              key: Key('sso-break-glass-${o.userId}'),
              contentPadding: EdgeInsets.zero,
              dense: true,
              title: Text(
                o.userId == me?.user?.id
                    ? '${o.email} ${l.ssoEnforcementYou}'
                    : o.email,
              ),
              value: chosen.contains(o.userId),
              onChanged: !owner || busy
                  ? null
                  : (on) => setState(
                      () => _breakGlass = {
                        for (final id in chosen)
                          if (id != o.userId) id,
                        if (on ?? false) o.userId,
                      },
                    ),
            ),
        ],
      ),
      if (_breakGlass != null) Text(l.settingsUnsaved),
      if (owner && x.enforce)
        FormButtons(
          actionKey: const Key('sso-enforce-save'),
          action: l.ssoEnforcementSaveBreakGlass,
          busy: busy,
          onAction: _breakGlass == null || chosen.isEmpty
              ? null
              : () => _send(x, true, chosen),
          between: [
            OutlinedButton(
              key: const Key('sso-enforce-stop'),
              onPressed: busy ? null : () => _send(x, false, chosen),
              child: Text(l.ssoEnforcementDisable),
            ),
          ],
        )
      else if (owner)
        FormButtons(
          actionKey: const Key('sso-enforce'),
          action: l.ssoEnforcementEnforce,
          busy: busy,
          onAction: needs.every((n) => n.$1)
              ? () => _send(x, true, chosen)
              : null,
        ),
    ];
  }
}

/// The tokens that an identity provider provisions people with.
class SsoScimScreen extends StatefulWidget {
  const SsoScimScreen({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final SsoController controller;

  @override
  State<SsoScimScreen> createState() => _SsoScimScreenState();
}

class _SsoScimScreenState extends State<SsoScimScreen> with Changes {
  final _name = TextEditingController();
  String? _secret;

  @override
  void dispose() {
    _name.dispose();
    super.dispose();
  }

  Future<void> _create() async {
    final c = widget.controller;
    final r = await run(
      () => c.change(() => c.client.createScimToken(_name.text.trim())),
    );
    if (r == null) return;
    setState(() {
      _secret = r.$1.secret;
      _name.clear();
    });
  }

  Future<void> _revoke(SCIMToken t) async {
    final c = widget.controller;
    final sure = await confirmRevoke(
      context,
      t.name,
      L.of(context).ssoScimRevokeBody,
    );
    if (!sure || !mounted) return;
    await run<void>(() => c.change(() => c.client.revokeScimToken(t.id)));
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: widget.controller,
    builder: (context, _) {
      final l = L.of(context);
      final c = widget.controller;
      final on = c.state?.scimEnabled ?? false;
      return FormPage(
        title: l.ssoScimTitle,
        failure: failure,
        baseUrl: widget.session.baseUrl ?? '',
        children: [
          Text(l.ssoScimDescription, style: mutedText(context)),
          if (!on)
            NoteBox(text: l.ssoScimDisabled)
          else ...[
            CopyRow(label: l.ssoScimBaseUrl, value: c.scimBaseUrl),
            LabelledField(
              key: const Key('scim-name'),
              controller: _name,
              label: l.ssoScimTokenName,
              hint: l.ssoScimTokenPlaceholder,
              maxLength: 200,
              onChanged: (_) => setState(() {}),
            ),
            FormButtons(
              actionKey: const Key('scim-create'),
              action: l.ssoScimCreate,
              busy: busy,
              onAction: _name.text.trim().isEmpty ? null : _create,
            ),
            if (_secret case final secret?)
              OnceBox(
                intro: '${l.ssoScimTokenCreated}. ${l.invitationsTokenOnce}',
                text: secret,
                onClose: () => setState(() => _secret = null),
              ),
            if (c.scimTokens.isEmpty)
              Text(l.ssoScimEmpty, style: mutedText(context)),
            for (final t in c.scimTokens)
              Card(
                key: Key('scim-${t.id}'),
                margin: EdgeInsets.zero,
                child: Padding(
                  padding: const EdgeInsets.fromLTRB(14, 12, 14, 8),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(t.name),
                      Text(
                        '${t.prefix}…',
                        style: mono(Theme.of(context).textTheme.bodySmall),
                      ),
                      Text(
                        [
                          if (t.createdByEmail.isNotEmpty) t.createdByEmail,
                          relativeTimeOf(l, t.createdAt),
                          if (t.lastUsedAt case final at?)
                            l.keysLastUsed(relativeTimeOf(l, at))
                          else
                            l.keysNeverUsed,
                        ].join(' · '),
                        style: mutedText(context),
                      ),
                      if (t.revokedAt != null)
                        Tag(label: l.keysRevoked)
                      else
                        TextButton(
                          key: Key('scim-revoke-${t.id}'),
                          onPressed: busy ? null : () => _revoke(t),
                          child: Text(l.keysRevoke),
                        ),
                    ],
                  ),
                ),
              ),
          ],
        ],
      );
    },
  );
}
