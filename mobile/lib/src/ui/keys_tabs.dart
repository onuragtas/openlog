// The three key tabs: license, API and browser keys.
//
// One shape for all three, because the web's three tabs are one shape too:
// a list of credentials, a form that makes one, and the value the server
// shows exactly once. What differs is the fields the form asks for and the
// line under each row.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../keys.dart';
import '../percent.dart';
import '../roles.dart';
import '../session.dart';
import 'failure_text.dart';
import 'form_parts.dart';
import 'list_scaffold.dart';
import 'log_detail_screen.dart' show copyToClipboard;
import 'severity.dart';
import 'step_up_sheet.dart';
import 'theme.dart';

/// The frame all three share.
class KeysTab<T> extends StatelessWidget {
  const KeysTab({
    super.key,
    required this.session,
    required this.controller,
    required this.emptyText,
    required this.rows,
    required this.form,
    this.createdNote = '',
  });

  final SessionController session;
  final KeysController<T> controller;
  final String emptyText;

  /// One row per key, built by the tab that knows what a key of its kind
  /// has to say.
  final List<Widget> Function(BuildContext, List<T>) rows;

  /// The form that makes one, or nothing when this role may not.
  final Widget? form;

  /// What the value that was just made is for.
  final String createdNote;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final c = controller;

    return ListenableBuilder(
      listenable: c,
      builder: (context, _) {
        if (c.loading) {
          return const Center(child: CircularProgressIndicator());
        }
        return RefreshIndicator(
          onRefresh: c.load,
          child: ListView(
            padding: const EdgeInsets.all(16),
            children: [
              // Said only to those who would otherwise see the forms.
              if (form != null) StepUpNote(session: session),
              FailureBanner(failure: c.failure, baseUrl: session.baseUrl ?? ''),
              if (c.createdValue != null || c.createdName != null)
                CreatedKeyCard(controller: c, note: createdNote),
              if (c.items.isEmpty)
                Padding(
                  padding: const EdgeInsets.symmetric(vertical: 12),
                  child: Text(
                    emptyText,
                    key: const Key('keys-empty'),
                    style: theme.textTheme.bodySmall?.copyWith(
                      color: theme.colorScheme.onSurfaceVariant,
                    ),
                  ),
                )
              else
                ...rows(context, c.items),
              if (form != null) ...[const SizedBox(height: 14), form!],
            ],
          ),
        );
      },
    );
  }
}

/// The value the server shows once.
class CreatedKeyCard extends StatelessWidget {
  const CreatedKeyCard({super.key, required this.controller, this.note = ''});

  final KeysController<Object?> controller;
  final String note;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final created = l.keysCreated(controller.createdName ?? '');
    final value = controller.createdValue;
    if (value != null) {
      return OnceBox(
        key: const Key('key-created'),
        intro: created,
        text: value,
        after: [l.keysShownOnce, note].join(' ').trim(),
        share: true,
        onClose: controller.dismissCreated,
      );
    }
    // An imported license key: the operator chose the value, so there is
    // nothing for the server to reveal.
    return Padding(
      key: const Key('key-created'),
      padding: const EdgeInsets.only(bottom: 12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          NoteBox(text: '$created ${l.keysImported}'),
          TextButton(
            key: const Key('key-dismiss'),
            onPressed: controller.dismissCreated,
            child: Text(l.invitationsDone),
          ),
        ],
      ),
    );
  }
}

/// One credential: its name, what it is, and the way to revoke it.
class KeyRow extends StatelessWidget {
  const KeyRow({
    super.key,
    required this.name,
    required this.prefix,
    required this.subtitle,
    required this.revokedAt,
    required this.busy,
    required this.onRevoke,
    this.tags = const [],
    this.value = '',
    this.onEdit,
  });

  final String name;
  final String prefix;
  final String subtitle;
  final DateTime? revokedAt;
  final bool busy;
  final VoidCallback? onRevoke;
  final VoidCallback? onEdit;
  final List<Widget> tags;

  /// The whole key, for one that is no secret. It can be copied.
  final String value;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final revoked = revokedAt != null;

    return Opacity(
      // A revoked key stays in the list -- the web keeps them too, because
      // "this key existed and was revoked" is part of the answer to "who
      // could write to us".
      opacity: revoked ? 0.55 : 1,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 6),
        child: Row(
          children: [
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Wrap(
                    spacing: 6,
                    runSpacing: 2,
                    crossAxisAlignment: WrapCrossAlignment.center,
                    children: [
                      Text(name, style: theme.textTheme.bodyMedium),
                      if (revoked)
                        Tag(label: l.keysRevoked, level: SeverityLevel.unknown),
                      ...tags,
                    ],
                  ),
                  if (value.isNotEmpty)
                    Row(
                      children: [
                        Expanded(
                          child: SelectableText(
                            value,
                            style: mono(theme.textTheme.bodySmall),
                          ),
                        ),
                        IconButton(
                          key: Key('key-copy-$prefix'),
                          tooltip: l.copy,
                          icon: const Icon(Icons.copy, size: 18),
                          onPressed: () => copyToClipboard(context, value),
                        ),
                      ],
                    ),
                  Text(
                    value.isEmpty ? '$prefix… · $subtitle' : subtitle,
                    style: theme.textTheme.bodySmall?.copyWith(
                      color: theme.colorScheme.onSurfaceVariant,
                    ),
                  ),
                ],
              ),
            ),
            if (busy)
              const Padding(
                padding: EdgeInsets.all(8),
                child: SizedBox(
                  width: 16,
                  height: 16,
                  child: CircularProgressIndicator(strokeWidth: 2),
                ),
              )
            else if (!revoked)
              Column(
                children: [
                  if (onEdit != null)
                    TextButton(
                      key: Key('key-edit-$prefix'),
                      onPressed: onEdit,
                      child: Text(l.browserKeysEdit),
                    ),
                  if (onRevoke != null)
                    TextButton(
                      key: Key('key-revoke-$prefix'),
                      onPressed: onRevoke,
                      child: Text(l.keysRevoke),
                    ),
                ],
              ),
          ],
        ),
      ),
    );
  }
}

/// Asks before revoking: a key cannot be un-revoked, and whatever was using
/// it stops working.
Future<bool> confirmRevoke(
  BuildContext context,
  String name,
  String what,
) async {
  final l = L.of(context);
  final ok = await showDialog<bool>(
    context: context,
    builder: (context) => AlertDialog(
      title: Text(l.keysRevokeTitle(name)),
      content: Text(what),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(false),
          child: Text(l.ruleCancel),
        ),
        FilledButton(
          key: const Key('key-revoke-confirm'),
          onPressed: () => Navigator.of(context).pop(true),
          child: Text(l.keysRevoke),
        ),
      ],
    ),
  );
  return ok ?? false;
}

/// Lisans anahtarları: what an agent sends data with.
class LicenseKeysTab extends StatefulWidget {
  const LicenseKeysTab({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final LicenseKeysController controller;

  @override
  State<LicenseKeysTab> createState() => _LicenseKeysTabState();
}

class _LicenseKeysTabState extends State<LicenseKeysTab> {
  final _name = TextEditingController();
  final _value = TextEditingController();
  bool _own = false;

  @override
  void dispose() {
    _name.dispose();
    _value.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = widget.controller;
    final manage =
        can(widget.session.me?.role, 'license_keys.manage') &&
        canStepUp(widget.session);
    final value = _value.text.trim();
    final problem = _own && value.isNotEmpty ? customKeyProblem(value) : null;

    return KeysTab<LicenseKey>(
      session: widget.session,
      controller: c,
      emptyText: l.licenseKeysEmpty,
      createdNote: l.licenseKeysUsage,
      rows: (context, keys) => [
        for (final k in keys)
          KeyRow(
            key: Key('license-key-${k.id}'),
            name: k.name,
            prefix: k.prefix,
            tags: [if (k.custom) Tag(label: l.licenseKeysCustom)],
            subtitle: [
              if (k.createdByEmail.isNotEmpty)
                l.keysCreatedBy(k.createdByEmail),
              relativeTimeOf(l, k.createdAt),
              k.lastUsedAt == null
                  ? l.keysNeverUsed
                  : l.keysLastUsed(relativeTimeOf(l, k.lastUsedAt!)),
            ].join(' · '),
            revokedAt: k.revokedAt,
            busy: c.busy == k.id,
            onRevoke: !manage
                ? null
                : () async {
                    if (await confirmRevoke(
                      context,
                      k.name,
                      // The server's own behaviour, said before the tap:
                      // ingest keeps accepting it while the auth cache is
                      // warm.
                      l.licenseKeysRevokeBody,
                    )) {
                      await c.revoke(k.id);
                    }
                  },
          ),
      ],
      form: !manage
          ? null
          : _NameForm(
              fieldKey: const Key('license-key-name'),
              buttonKey: const Key('license-key-create'),
              title: l.licenseKeysNew,
              label: l.keysName,
              busy: c.busy != null,
              controller: _name,
              onChanged: () => setState(() {}),
              ready: !_own || (value.isNotEmpty && problem == null),
              extra: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  SwitchListTile(
                    key: const Key('license-key-own'),
                    contentPadding: EdgeInsets.zero,
                    title: Text(l.licenseKeysUseOwn),
                    value: _own,
                    onChanged: (v) => setState(() {
                      _own = v;
                      _value.clear();
                    }),
                  ),
                  if (_own)
                    SecretField(
                      key: const Key('license-key-value'),
                      controller: _value,
                      label: l.licenseKeysValue,
                      helper: l.licenseKeysValueHelp,
                      error: switch (problem) {
                        CustomKeyProblem.chars => l.licenseKeysValueChars,
                        CustomKeyProblem.length => l.licenseKeysValueLength(
                          '$customKeyMin',
                          '$customKeyMax',
                          '${value.length}',
                        ),
                        null => null,
                      },
                      onChanged: (_) => setState(() {}),
                    ),
                ],
              ),
              onSubmit: () async {
                await c.add(_name.text.trim(), value: _own ? value : null);
                if (c.failure != null || !mounted) return;
                setState(() {
                  _name.clear();
                  _value.clear();
                  _own = false;
                });
              },
            ),
    );
  }
}

/// API anahtarları: what a script reads with.
class ApiKeysTab extends StatefulWidget {
  const ApiKeysTab({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final ApiKeysController controller;

  @override
  State<ApiKeysTab> createState() => _ApiKeysTabState();
}

class _ApiKeysTabState extends State<ApiKeysTab> {
  final _name = TextEditingController();
  APIKeyRole _role = APIKeyRole.viewer;
  APIKeyRole _made = APIKeyRole.viewer;

  /// Days until the key ends; null is never. The web's four, and its default.
  int? _days = 90;

  String _usage(L l) => switch (_made) {
    APIKeyRole.viewer => l.apiKeysUsageRead,
    APIKeyRole.findingsWriter => l.apiKeysUsageFindings,
    APIKeyRole.scanner => l.apiKeysUsageScanner,
    APIKeyRole.securityReader => l.apiKeysUsageSecurityReader,
    APIKeyRole.buildWriter => l.apiKeysUsageBuilds,
    _ => l.apiKeysUsageWriting,
  };

  @override
  void dispose() {
    _name.dispose();
    super.dispose();
  }

  String _roleName(L l, APIKeyRole r) => switch (r) {
    APIKeyRole.admin => l.roleAdmin,
    APIKeyRole.member => l.roleMember,
    APIKeyRole.viewer => l.roleViewer,
    APIKeyRole.findingsWriter => l.roleFindingsWriter,
    APIKeyRole.scanner => l.roleScanner,
    APIKeyRole.securityReader => l.roleSecurityReader,
    APIKeyRole.buildWriter => l.roleBuildWriter,
    _ => l.roleUnknown,
  };

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = widget.controller;
    final role = widget.session.me?.role;
    final create = can(role, 'api_keys.create') && canStepUp(widget.session);
    // Everybody revokes the keys they made, an admin all of them.
    final revokeAny = can(role, 'api_keys.revoke_any');
    final myId = widget.session.me?.user?.id;
    // A key above viewer changes configuration, so only admins and owners
    // may make one (D-133) -- the choice is narrowed, not the whole form.
    final writing = can(role, 'api_keys.create_writing');

    return KeysTab<APIKey>(
      session: widget.session,
      controller: c,
      emptyText: l.apiKeysEmpty,
      createdNote: _usage(l),
      rows: (context, keys) => [
        for (final k in keys)
          KeyRow(
            key: Key('api-key-${k.id}'),
            name: k.name,
            prefix: k.prefix,
            tags: [
              // A key that can change something is marked.
              Tag(
                label: _roleName(l, k.role),
                level: k.scope == APIKeyScope.write
                    ? SeverityLevel.warning
                    : SeverityLevel.unknown,
              ),
              if (k.revokedAt == null &&
                  (k.expiresAt?.isBefore(DateTime.now()) ?? false))
                Tag(label: l.keysExpired, level: SeverityLevel.warning),
            ],
            subtitle: [
              if (k.createdByEmail.isNotEmpty)
                l.keysCreatedBy(k.createdByEmail),
              if (k.lastUsedAt != null)
                l.keysLastUsed(relativeTimeOf(l, k.lastUsedAt!))
              else
                l.keysNeverUsed,
              if (k.expiresAt != null)
                l.keysExpires(relativeTimeOf(l, k.expiresAt!)),
            ].join(' · '),
            revokedAt: k.revokedAt,
            busy: c.busy == k.id,
            onRevoke: !create || !(revokeAny || k.createdByUserId == myId)
                ? null
                : () async {
                    if (await confirmRevoke(
                      context,
                      k.name,
                      l.apiKeysRevokeBody,
                    )) {
                      await c.revoke(k.id);
                    }
                  },
          ),
      ],
      form: !create
          ? null
          : _NameForm(
              fieldKey: const Key('api-key-name'),
              buttonKey: const Key('api-key-create'),
              title: l.apiKeysNew,
              label: l.keysName,
              busy: c.busy != null,
              controller: _name,
              onChanged: () => setState(() {}),
              extra: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  DropdownButtonFormField<APIKeyRole>(
                    key: const Key('api-key-role'),
                    isExpanded: true,
                    initialValue: _role,
                    decoration: InputDecoration(
                      labelText: l.membersRole,
                      helperText: !writing
                          ? l.apiKeysViewerOnly
                          : _role == APIKeyRole.findingsWriter
                          ? l.roleFindingsWriterHint
                          : _role == APIKeyRole.scanner
                          ? l.roleScannerHint
                          : _role == APIKeyRole.securityReader
                          ? l.roleSecurityReaderHint
                          : _role == APIKeyRole.buildWriter
                          ? l.roleBuildWriterHint
                          : null,
                      helperMaxLines: 2,
                      border: const OutlineInputBorder(),
                      isDense: true,
                    ),
                    items: [
                      DropdownMenuItem(
                        value: APIKeyRole.viewer,
                        child: Text(_roleName(l, APIKeyRole.viewer)),
                      ),
                      if (writing) ...[
                        DropdownMenuItem(
                          value: APIKeyRole.securityReader,
                          child: Text(_roleName(l, APIKeyRole.securityReader)),
                        ),
                        DropdownMenuItem(
                          value: APIKeyRole.member,
                          child: Text(_roleName(l, APIKeyRole.member)),
                        ),
                        DropdownMenuItem(
                          value: APIKeyRole.admin,
                          child: Text(_roleName(l, APIKeyRole.admin)),
                        ),
                        DropdownMenuItem(
                          value: APIKeyRole.findingsWriter,
                          child: Text(_roleName(l, APIKeyRole.findingsWriter)),
                        ),
                        DropdownMenuItem(
                          value: APIKeyRole.scanner,
                          child: Text(_roleName(l, APIKeyRole.scanner)),
                        ),
                        DropdownMenuItem(
                          value: APIKeyRole.buildWriter,
                          child: Text(_roleName(l, APIKeyRole.buildWriter)),
                        ),
                      ],
                    ],
                    onChanged: (r) => setState(() => _role = r ?? _role),
                  ),
                  const SizedBox(height: 10),
                  ChoiceField<int>(
                    key: const Key('api-key-expiry'),
                    label: l.apiKeysExpiry,
                    value: _days ?? 0,
                    options: [
                      (0, l.apiKeysExpiryOptionsNever),
                      (30, l.apiKeysExpiryOptionsD30),
                      (90, l.apiKeysExpiryOptionsD90),
                      (365, l.apiKeysExpiryOptionsD365),
                    ],
                    onChanged: (v) => setState(() => _days = v == 0 ? null : v),
                  ),
                ],
              ),
              onSubmit: () async {
                setState(() => _made = _role);
                await c.add(
                  _name.text.trim(),
                  _role.wire,
                  expiresAt: _days == null
                      ? null
                      : DateTime.now().add(Duration(days: _days!)),
                );
                if (c.failure == null) _name.clear();
              },
            ),
    );
  }
}

/// Tarayıcı anahtarları: what a web page or an app sends RUM with.
class BrowserKeysTab extends StatefulWidget {
  const BrowserKeysTab({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final BrowserKeysController controller;

  @override
  State<BrowserKeysTab> createState() => _BrowserKeysTabState();
}

class _BrowserKeysTabState extends State<BrowserKeysTab> {
  Future<void> _edit([BrowserKey? key]) => Navigator.of(context).push(
    MaterialPageRoute<void>(
      builder: (_) => BrowserKeyFormScreen(
        session: widget.session,
        controller: widget.controller,
        original: key,
      ),
    ),
  );

  String _mode(L l, BrowserKeyAnalyticsMode? m) => switch (m) {
    BrowserKeyAnalyticsMode.visitors => l.browserKeysAnalyticsModesVisitors,
    BrowserKeyAnalyticsMode.sessions => l.browserKeysAnalyticsModesSessions,
    _ => l.browserKeysAnalyticsModesOff,
  };

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = widget.controller;
    final manage =
        can(widget.session.me?.role, 'browser_keys.manage') &&
        canStepUp(widget.session);

    return KeysTab<BrowserKey>(
      session: widget.session,
      controller: c,
      emptyText: l.browserKeysEmpty,
      createdNote: l.browserKeysUsage,
      rows: (context, keys) => [
        for (final k in keys)
          KeyRow(
            key: Key('browser-key-${k.id}'),
            name: k.name,
            prefix: k.prefix,
            // The one credential openlog reads back: it ships inside a web
            // page, so withholding it here would only be theatre.
            value: k.key,
            subtitle: [
              k.serviceName,
              if (k.environment.isNotEmpty) k.environment,
              (k.kind == BrowserKeyKind.mobile ? k.appIds : k.origins).join(
                ', ',
              ),
              '${l.browserKeysSampleRate} ${formatPercent(k.sampleRate, digits: 2)}',
              '${k.rateLimitPerMinute} ${l.browserKeysRateLimit}',
              '${l.browserKeysAnalyticsMode}: ${_mode(l, k.analyticsMode)}',
              k.lastUsedAt == null
                  ? l.keysNeverUsed
                  : l.keysLastUsed(relativeTimeOf(l, k.lastUsedAt!)),
            ].join(' · '),
            revokedAt: k.revokedAt,
            busy: c.busy == k.id,
            onEdit: manage ? () => _edit(k) : null,
            onRevoke: !manage
                ? null
                : () async {
                    if (await confirmRevoke(
                      context,
                      k.name,
                      l.browserKeysRevokeBody,
                    )) {
                      await c.revoke(k.id);
                    }
                  },
          ),
      ],
      form: !manage
          ? null
          : Align(
              alignment: Alignment.centerLeft,
              child: FilledButton(
                key: const Key('browser-key-new'),
                onPressed: c.busy != null ? null : _edit,
                child: Text(l.browserKeysNew),
              ),
            ),
    );
  }
}

/// Everything a browser key may do. Its value is not here: it stays as it is,
/// so a change needs no new version of the page or app.
class BrowserKeyFormScreen extends StatefulWidget {
  const BrowserKeyFormScreen({
    super.key,
    required this.session,
    required this.controller,
    this.original,
  });

  final SessionController session;
  final BrowserKeysController controller;

  /// Null to make a new one.
  final BrowserKey? original;

  @override
  State<BrowserKeyFormScreen> createState() => _BrowserKeyFormScreenState();
}

class _BrowserKeyFormScreenState extends State<BrowserKeyFormScreen> {
  late final _d = switch (widget.original) {
    final k? => BrowserKeyDraft.of(k),
    null => BrowserKeyDraft(),
  };
  late final _before = _text;
  late final _fields = {
    for (final (key, value) in [
      ('name', _d.name),
      ('service', _d.serviceName),
      ('environment', _d.environment),
      ('origins', _d.origins),
      ('apps', _d.appIds),
      ('rate', _d.rateLimit),
      ('sample', _d.sampleRate),
    ])
      key: TextEditingController(text: value),
  };
  bool _leave = false;

  /// What the form would send, to see whether anything was changed.
  String get _text => [
    _d.name,
    _d.serviceName,
    _d.environment,
    _d.mobile,
    _d.origins,
    _d.appIds,
    _d.rateLimit,
    _d.sampleRate,
    _d.analyticsMode,
  ].join('\u0000');

  @override
  void initState() {
    super.initState();
    _before; // before anything is typed
  }

  @override
  void dispose() {
    for (final c in _fields.values) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _save() async {
    final c = widget.controller;
    switch (widget.original) {
      case final k?:
        await c.change(k.id, _d);
      case null:
        await c.add(_d);
    }
    if (!mounted) return;
    if (c.failure == null) {
      setState(() => _leave = true);
      Navigator.of(context).pop();
    }
  }

  Widget _field(
    String key,
    String label,
    ValueChanged<String> set, {
    String? helper,
    String? hint,
    String? error,
    int lines = 1,
    TextInputType? keyboard,
    bool enabled = true,
  }) => LabelledField(
    key: Key('browser-key-$key'),
    controller: _fields[key]!,
    label: label,
    helper: helper,
    hint: hint,
    error: error,
    lines: lines,
    plain: true,
    keyboard: keyboard,
    enabled: enabled,
    onChanged: (v) => setState(() => set(v)),
  );

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = widget.controller;
    return UnsavedGuard(
      changed: !_leave && _text != _before,
      child: ListenableBuilder(
        listenable: c,
        builder: (context, _) => FormPage(
          title: widget.original == null
              ? l.browserKeysNew
              : l.browserKeysEditTitle,
          failure: c.failure,
          baseUrl: widget.session.baseUrl ?? '',
          children: [
            if (widget.original != null)
              Text(l.browserKeysEditDescription, style: mutedText(context)),
            _field('name', l.keysName, (v) => _d.name = v),
            _field(
              'service',
              l.browserKeysService,
              (v) => _d.serviceName = v,
              hint: 'shop-web',
            ),
            _field(
              'environment',
              l.browserKeysEnvironment,
              (v) => _d.environment = v,
              hint: 'production',
            ),
            SegmentedButton<bool>(
              key: const Key('browser-key-kind'),
              showSelectedIcon: false,
              segments: [
                ButtonSegment(
                  value: false,
                  label: Text(l.browserKeysKindBrowser),
                ),
                ButtonSegment(
                  value: true,
                  label: Text(l.browserKeysKindMobile),
                ),
              ],
              selected: {_d.mobile},
              onSelectionChanged: (v) => setState(() => _d.mobile = v.first),
            ),
            Text(l.browserKeysKindHelp, style: mutedText(context)),
            // Exactly one list goes with the kind, and the other one is a 400.
            if (_d.mobile)
              _field(
                'apps',
                l.browserKeysAppIds,
                (v) => _d.appIds = v,
                helper: l.browserKeysAppIdsHelp,
                hint: 'com.example.shop',
                lines: 2,
              )
            else
              _field(
                'origins',
                l.browserKeysOriginsLabel,
                (v) => _d.origins = v,
                helper: l.browserKeysOriginsHelp,
                hint: 'https://shop.example.com',
                lines: 2,
                keyboard: TextInputType.multiline,
              ),
            _field(
              'rate',
              l.browserKeysRateLimit,
              (v) => _d.rateLimit = v,
              error: _d.rateWrong
                  ? l.browserKeysRateLimitHelp(
                      '${BrowserKeyDraft.minRate}',
                      '${BrowserKeyDraft.maxRate}',
                    )
                  : null,
              keyboard: TextInputType.number,
            ),
            _field(
              'sample',
              l.browserKeysSampleRate,
              (v) => _d.sampleRate = v,
              helper: l.browserKeysSampleRateHelp,
              error: _d.sampleWrong ? l.browserKeysSampleRateHelp : null,
              keyboard: const TextInputType.numberWithOptions(decimal: true),
            ),
            ChoiceField<String>(
              key: const Key('browser-key-analytics'),
              label: l.browserKeysAnalyticsMode,
              helper: l.browserKeysAnalyticsModeHelp,
              value: _d.analyticsMode,
              options: [
                ('visitors', l.browserKeysAnalyticsModesVisitors),
                ('sessions', l.browserKeysAnalyticsModesSessions),
                ('off', l.browserKeysAnalyticsModesOff),
              ],
              onChanged: (v) => setState(() => _d.analyticsMode = v),
            ),
            FormButtons(
              actionKey: const Key('browser-key-save'),
              action: widget.original == null ? l.keysCreate : l.keysSave,
              busy: c.busy != null,
              onAction:
                  _d.complete && (widget.original == null || _text != _before)
                  ? _save
                  : null,
              onCancel: () => Navigator.of(context).maybePop(),
            ),
          ],
        ),
      ),
    );
  }
}

/// The form two of the three tabs share: a name, maybe one more field, and
/// a button.
class _NameForm extends StatelessWidget {
  const _NameForm({
    required this.fieldKey,
    required this.buttonKey,
    required this.title,
    required this.label,
    required this.busy,
    required this.controller,
    required this.onChanged,
    required this.onSubmit,
    this.extra,
    this.ready = true,
  });

  /// Whether what [extra] asks for is filled in.
  final bool ready;
  final Key fieldKey;
  final Key buttonKey;
  final String title;
  final String label;
  final bool busy;
  final TextEditingController controller;
  final VoidCallback onChanged;
  final Future<void> Function() onSubmit;
  final Widget? extra;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(title, style: theme.textTheme.titleSmall),
            const SizedBox(height: 10),
            TextField(
              key: fieldKey,
              controller: controller,
              onChanged: (_) => onChanged(),
              decoration: InputDecoration(
                labelText: label,
                border: const OutlineInputBorder(),
                isDense: true,
              ),
            ),
            if (extra != null) ...[const SizedBox(height: 10), extra!],
            const SizedBox(height: 10),
            Align(
              alignment: Alignment.centerRight,
              child: FilledButton(
                key: buttonKey,
                onPressed: busy || !ready || controller.text.trim().isEmpty
                    ? null
                    : onSubmit,
                child: Text(l.keysCreate),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
