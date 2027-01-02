// Telling an integration how to reach its service: the endpoint, the user, the
// password and the database, as far as it uses them
// (web/src/components/integrations/IntegrationConfig.tsx).
//
// The password is write-only: an empty field keeps what is stored, and removing
// it is a choice of its own.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../detail.dart';
import '../discovery.dart';
import '../integration_settings.dart';
import '../session.dart';
import '../step_up.dart';
import 'detail_scaffold.dart';
import 'edit_page.dart';
import 'form_parts.dart';
import 'log_detail_screen.dart' show copyToClipboard;
import 'severity.dart';
import 'theme.dart';

/// Opens the settings of one discovered instance. True when something was
/// saved, so that the caller can say the change is on its way.
Future<bool> editIntegration(
  BuildContext context, {
  required SessionController session,
  required IntegrationSettingsController controller,
  required IntegrationInstance instance,
}) async {
  if (!controller.loading && controller.host == null) await controller.load();
  if (!context.mounted) return false;
  final name = instance.service.instance ?? instance.key;
  final stored = controller.settingFor(instance.name, name);
  await Navigator.of(context).push<bool>(
    MaterialPageRoute(
      builder: (_) => IntegrationFormScreen(
        session: session,
        client: controller.client,
        draft: stored == null
            ? IntegrationDraft(
                hostId: instance.hostId,
                integration: instance.name,
                instance: name,
              )
            : IntegrationDraft.of(stored),
        discovered: instance,
        host: controller,
      ),
    ),
  );
  return controller.saved;
}

class IntegrationFormScreen extends StatefulWidget {
  const IntegrationFormScreen({
    super.key,
    required this.session,
    required this.client,
    required this.draft,
    this.discovered,
    this.host,
    this.hosts = const [],
  });

  final SessionController session;
  final OpenlogClient client;
  final IntegrationDraft draft;

  /// The instance this is about. Null for a setting whose hosts and instances
  /// are chosen here.
  final IntegrationInstance? discovered;

  /// The settings of that instance's host.
  final IntegrationSettingsController? host;

  /// What can be chosen when there is no instance.
  final List<Host> hosts;

  @override
  State<IntegrationFormScreen> createState() => _IntegrationFormScreenState();
}

class _IntegrationFormScreenState extends State<IntegrationFormScreen>
    with Changes<IntegrationFormScreen> {
  IntegrationDraft get _d => widget.draft;
  final _password = TextEditingController();
  bool _dirty = false;
  bool _submitted = false;
  Host? _machine;

  @override
  void initState() {
    super.initState();
    // Only for the path and the command of its operating system.
    if (widget.discovered?.service.integration?.hint?.isNotEmpty ?? false) {
      attempt(() => widget.client.host(widget.discovered!.hostId)).then((r) {
        if (mounted) setState(() => _machine = r.$1);
      });
    }
  }

  @override
  void dispose() {
    _password.dispose();
    super.dispose();
  }

  void _set(VoidCallback change) => setState(() {
    change();
    _dirty = true;
  });

  Future<void> _save() async {
    setState(() => _submitted = true);
    if (!_d.valid) {
      showFirstError(context);
      return;
    }
    final stored = _d.stored;
    final done = await run<void>(
      () => stored == null
          ? widget.client.createIntegrationSetting(_d.toInput())
          : widget.client.updateIntegrationSetting(stored.id, _d.toInput()),
    );
    if (done == null || !mounted) return;
    await widget.host?.reload();
    if (mounted) Navigator.of(context).pop(true);
  }

  Future<void> _remove() async {
    final l = L.of(context);
    final gone = await confirmDelete(
      context,
      title: l.integDeleteTitle,
      body: l.integDeleteBody,
      action: l.channelFormDelete,
      baseUrl: widget.session.baseUrl ?? '',
      remove: () => widget.client.deleteIntegrationSetting(_d.stored!.id),
    );
    if (!gone || !mounted) return;
    await widget.host?.reload();
    if (mounted) Navigator.of(context).pop(true);
  }

  Future<void> _switchHost(bool on) async {
    final done = await run(
      () => widget.host!.setEnabledOnHost(_d.integration, on: on),
    );
    if (done != null) await widget.host!.reload();
    if (mounted) setState(() {});
  }

  /// The server's refusal of a password it cannot store names a variable of
  /// its environment; this says what it means.
  SessionFailure? get _failure =>
      failure?.kind == 'refused' && failure!.detail.contains('SECRETS_KEY')
      ? SessionFailure('refused', L.of(context).integPanelConfigNoKey)
      : failure;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final fields = _d.fields;
    final found = widget.discovered;
    final host = widget.host;
    return EditPage(
      title: found?.name ?? l.integSettingTitle,
      dirty: _dirty,
      busy: busy,
      failure: _failure,
      baseUrl: widget.session.baseUrl ?? '',
      action: l.integPanelConfigSave,
      onSave: fields.isEmpty && found != null ? null : _save,
      problem: _submitted && !_d.valid ? l.ruleFormFixErrors : null,
      actions: [
        if (_d.stored != null)
          RecordMenu(items: [('delete', l.channelFormDelete, _remove)]),
      ],
      children: [
        if (found != null) ...[
          Text('${found.hostName} · ${_d.instance}', style: mutedText(context)),
          if (found.service.integration?.error case final error?
              when error.isNotEmpty)
            ErrorText(error),
          if (host?.host?.remoteConfigDisabled ?? false)
            Text(
              // Saving would be theatre: the agent is not listening.
              l.integRemoteOff,
              key: const Key('integration-remote-off'),
              style: TextStyle(
                color: severityTextColor(context, SeverityLevel.warning),
              ),
            )
          else
            Text(
              l.integPanelConfigIntro(found.hostName),
              style: mutedText(context),
            ),
        ] else
          ..._target(l),
        if (found != null && fields.isEmpty)
          Text(l.integPanelConfigNoSettings)
        else
          SwitchField(
            key: const Key('integration-enabled'),
            label: found != null
                ? l.integPanelConfigEnabled
                : l.integCollectAny,
            value: _d.enabled,
            onChanged: (v) => _set(() => _d.enabled = v),
          ),
        if (fields.contains('endpoint'))
          ValueField(
            key: const Key('integration-endpoint'),
            value: _d.endpoint,
            label: l.integPanelConfigEndpoint,
            helper: switch (_d.integration) {
              'nginx' => l.integPanelConfigEndpointHelpNginx,
              'mssql' => l.integPanelConfigEndpointHelpMssql,
              _ => l.integPanelConfigEndpointHelp,
            },
            hint: endpointPlaceholders[_d.integration],
            code: true,
            maxLength: 512,
            keyboard: TextInputType.url,
            error: !_submitted
                ? null
                : switch (endpointError(_d.integration, _d.endpoint)) {
                    'url' => l.integPanelConfigErrorsUrl,
                    'hostPort' => l.integPanelConfigErrorsHostPort,
                    _ => null,
                  },
            onChanged: (v) => _set(() => _d.endpoint = v),
          ),
        if (fields.contains('username'))
          ValueField(
            key: const Key('integration-username'),
            value: _d.username,
            label: l.integPanelConfigUsername,
            maxLength: 512,
            onChanged: (v) => _set(() => _d.username = v),
          ),
        if (fields.contains('password')) ...[
          SecretField(
            key: const Key('integration-password'),
            controller: _password,
            label: l.integPanelConfigPassword,
            helper: _d.stored?.passwordSet ?? false
                ? l.integPanelConfigPasswordSet
                : null,
            error: _d.passwordNeeded ? l.integPanelConfigPasswordAgain : null,
            enabled: !_d.clearPassword,
            onChanged: (v) => _set(() => _d.password = v),
          ),
          if (_d.stored?.passwordSet ?? false)
            CheckboxListTile(
              key: const Key('integration-clear-password'),
              contentPadding: EdgeInsets.zero,
              dense: true,
              controlAffinity: ListTileControlAffinity.leading,
              title: Text(l.integPanelConfigClearPassword),
              value: _d.clearPassword,
              onChanged: (v) => _set(() {
                _d
                  ..clearPassword = v ?? false
                  ..password = '';
                _password.clear();
              }),
            ),
        ],
        if (fields.contains('database'))
          ValueField(
            key: const Key('integration-database'),
            value: _d.database,
            label: l.integPanelConfigDatabase,
            hint: l.integPanelConfigDatabasePlaceholder,
            maxLength: 512,
            onChanged: (v) => _set(() => _d.database = v),
          ),
        if (found != null && host != null)
          SwitchField(
            key: const Key('integration-host-toggle'),
            label: l.integPanelConfigHostToggle(found.name),
            helper: l.integPanelConfigHostToggleHelp(
              found.name,
              found.hostName,
            ),
            value: host.enabledOnHost(_d.integration),
            onChanged: busy ? null : _switchHost,
          ),
        if (found?.service.integration?.hint case final hint?
            when hint.isNotEmpty)
          _Manual(
            hint: hint,
            hostName: found!.hostName,
            os: _machine?.resourceAttributes['os.type'] ?? '',
          ),
      ],
    );
  }

  /// Which hosts and which instances a setting is for.
  List<Widget> _target(L l) => [
    Text(l.integSettingsHint, style: mutedText(context)),
    ChoiceField<String>(
      key: const Key('integration-host'),
      label: l.integSettingHost,
      value: _d.hostId ?? '',
      options: [
        ('', l.integAllHosts),
        for (final h in widget.hosts)
          (h.hostId, h.hostName.isEmpty ? h.hostId : h.hostName),
      ],
      onChanged: (v) => _set(() => _d.hostId = v.isEmpty ? null : v),
    ),
    ChoiceField<String>(
      key: const Key('integration-name'),
      label: l.integSettingIntegration,
      value: _d.integration,
      options: [for (final name in configFields.keys) (name, name)],
      onChanged: (v) => _set(() => _d.integration = v),
    ),
    FormSection(
      title: l.integMatchTitle,
      helper: l.integMatchHint,
      children: [
        ValueField(
          key: const Key('integration-match-port'),
          value: _d.port,
          label: l.integMatchPort,
          error: _d.portValid ? null : l.ruleCheckRange('1', '65535'),
          keyboard: TextInputType.number,
          onChanged: (v) => _set(() => _d.port = v),
        ),
        ValueField(
          key: const Key('integration-match-container'),
          value: _d.container,
          label: l.integMatchContainer,
          maxLength: 512,
          onChanged: (v) => _set(() => _d.container = v),
        ),
        ValueField(
          key: const Key('integration-match-endpoint'),
          value: _d.matchEndpoint,
          label: l.integMatchEndpoint,
          maxLength: 512,
          onChanged: (v) => _set(() => _d.matchEndpoint = v),
        ),
        ValueField(
          key: const Key('integration-match-instance'),
          value: _d.instance,
          label: l.integMatchInstance,
          hint: '/usr/bin/redis-server',
          maxLength: 512,
          onChanged: (v) => _set(() => _d.instance = v),
        ),
      ],
    ),
  ];
}

/// The same settings in the agent's own file, for whoever prefers that.
class _Manual extends StatelessWidget {
  const _Manual({required this.hint, required this.hostName, required this.os});

  final String hint;
  final String hostName;

  /// The `os.type` of the host; anything unknown reads as Linux.
  final String os;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final (path, restart) = switch (os) {
      'windows' => (
        r'C:\ProgramData\openlog\infra-agent\config.yaml',
        'Restart-Service openlog-infra-agent',
      ),
      'darwin' => (
        '/etc/openlog-infra-agent/config.yaml',
        'sudo launchctl kickstart -k system/org.openlog.infra-agent',
      ),
      _ => (
        '/etc/openlog-infra-agent/config.yaml',
        'sudo systemctl restart openlog-infra-agent',
      ),
    };
    Widget code(String key, String text) => Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Expanded(
          child: SelectableText(
            text,
            style: mono(Theme.of(context).textTheme.bodySmall),
          ),
        ),
        IconButton(
          key: Key(key),
          tooltip: l.copy,
          onPressed: () => copyToClipboard(context, text),
          icon: const Icon(Icons.copy, size: 18),
        ),
      ],
    );
    return ExpansionTile(
      key: const Key('integration-manual'),
      tilePadding: EdgeInsets.zero,
      childrenPadding: const EdgeInsets.only(bottom: 12),
      expandedCrossAxisAlignment: CrossAxisAlignment.start,
      title: Text(l.integPanelManualTitle),
      children: [
        Text(
          l.integPanelManualIntro(hostName, path),
          style: mutedText(context),
        ),
        const SizedBox(height: 8),
        code('integration-copy-hint', hint),
        code('integration-copy-restart', restart),
      ],
    );
  }
}

/// What happened to a saved change: the agent has to fetch it and report
/// back, so "saved" is not the same as "applied".
String? applyPhaseText(L l, ApplyPhase phase) => switch (phase) {
  ApplyPhase.sent => l.integApplySent,
  ApplyPhase.awaitingStatus => l.integApplyAwaiting,
  ApplyPhase.disabled => l.integRemoteOff,
  ApplyPhase.passwordsIdentityOff => l.integPasswordsIdentityOff,
  ApplyPhase.passwordsNoKey => l.integPasswordsNoKey,
  ApplyPhase.passwordsNotApproved => l.integPasswordsNotApproved,
  ApplyPhase.idle => null,
};

/// Every stored setting of the organization, the ones for all hosts first.
class IntegrationSettingsListController
    extends DetailController<List<IntegrationSetting>> {
  IntegrationSettingsListController(this.client);

  final OpenlogClient client;
  List<Host> hosts = const [];

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<List<IntegrationSetting>> fetch() async {
    final page = await client.integrationSettings();
    // Only for their names.
    final (found, _) = await attempt(() => client.hosts(limit: 500));
    hosts = found?.hosts ?? hosts;
    return page.items;
  }

  String hostName(String id) =>
      hosts
          .where((h) => h.hostId == id && h.hostName.isNotEmpty)
          .firstOrNull
          ?.hostName ??
      id;
}

class IntegrationSettingsScreen extends StatefulWidget {
  const IntegrationSettingsScreen({
    super.key,
    required this.session,
    required this.client,
    required this.manages,
  });

  final SessionController session;
  final OpenlogClient client;
  final bool manages;

  @override
  State<IntegrationSettingsScreen> createState() =>
      _IntegrationSettingsScreenState();
}

class _IntegrationSettingsScreenState extends State<IntegrationSettingsScreen> {
  late final _c = IntegrationSettingsListController(widget.client);

  @override
  void initState() {
    super.initState();
    _c.refresh();
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  Future<void> _open(IntegrationDraft draft) async {
    final saved = await openIntegrationForm(
      context,
      IntegrationFormScreen(
        session: widget.session,
        client: widget.client,
        draft: draft,
        hosts: _c.hosts,
      ),
    );
    if (saved && mounted) await _c.refresh();
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) {
      final l = L.of(context);
      return DetailScreen<List<IntegrationSetting>>(
        controller: _c,
        baseUrl: widget.session.baseUrl ?? '',
        title: l.integSettingsTitle,
        builder: (context, items) => [
          Text(l.integSettingsHint, style: mutedText(context)),
          const SizedBox(height: 10),
          if (widget.manages)
            NewButton(
              key: const Key('integration-settings-new'),
              label: l.integSettingsNew,
              onPressed: () => _open(IntegrationDraft()),
            )
          else
            Text(l.integPanelConfigReadOnly, style: mutedText(context)),
          const SizedBox(height: 10),
          if (items.isEmpty) Text(l.integSettingsEmpty),
          for (final s in items)
            Card(
              key: Key('integration-setting-${s.id}'),
              margin: const EdgeInsets.symmetric(vertical: 5),
              child: ListTile(
                title: Text(s.integration.wire),
                subtitle: Text(
                  [
                    if (s.hostId case final id?)
                      _c.hostName(id)
                    else
                      l.integAllHosts,
                    for (final m in [
                      if (s.match.port != null) '${s.match.port}',
                      s.match.container,
                      s.match.endpoint,
                      s.match.instance,
                    ])
                      if (m.isNotEmpty) m,
                    if (s.endpoint.isNotEmpty) '→ ${s.endpoint}',
                    if (s.username.isNotEmpty) s.username,
                  ].join(' · '),
                ),
                trailing: s.enabled ? null : Tag(label: l.channelOff),
                // One this build has never heard of cannot be sent back.
                onTap:
                    widget.manages && s.integration != IntegrationName.unknown
                    ? () => _open(IntegrationDraft.of(s))
                    : null,
              ),
            ),
        ],
      );
    },
  );
}

Future<bool> openIntegrationForm(
  BuildContext context,
  IntegrationFormScreen form,
) async =>
    await Navigator.of(
      context,
    ).push<bool>(MaterialPageRoute(builder: (_) => form)) ??
    false;
