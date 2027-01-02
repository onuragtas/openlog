// The forms behind the server settings. Each saves only its own part, so that
// one the server refuses does not hold back the others.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../installation.dart';
import '../session.dart';
import 'admin_edit_page.dart';
import 'form_parts.dart';

/// Who is told about problems of openlog, in one sentence.
String noticesTarget(L l, InstallationNotices n) => n.organizationName.isEmpty
    ? l.srvNoticesNobody
    : n.here
    ? l.srvNoticesHere
    : l.srvNoticesElsewhere(n.organizationName);

abstract class _ServerForm extends StatefulWidget {
  const _ServerForm({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final InstallationController controller;
}

abstract class _ServerFormState<W extends _ServerForm> extends State<W>
    with Changes<W> {
  bool changed = false;

  /// What the server had when the form was opened.
  late final InstallationSettings settings = widget.controller.value!;

  void edit([VoidCallback? what]) => setState(() {
    what?.call();
    changed = true;
  });

  Future<void> save(Map<String, Object?> patch) async {
    final saved = L.of(context).srvSaved;
    final messenger = ScaffoldMessenger.of(context);
    final navigator = Navigator.of(context);
    if (await run(() => widget.controller.change(patch)) == null) return;
    messenger.showSnackBar(SnackBar(content: Text(saved)));
    navigator.pop();
  }

  Widget page({
    required String title,
    required List<Widget> children,
    required VoidCallback? onSave,
    String? saveLabel,
    bool alwaysSave = false,
  }) => AdminEditPage(
    title: title,
    session: widget.session,
    changed: changed,
    saveLabel: saveLabel ?? L.of(context).srvSave,
    onSave: onSave,
    alwaysSave: alwaysSave,
    busy: busy,
    failure: failure,
    children: children,
  );
}

/// Says that a value is set on the server, where it wins over a console.
class _Fixed extends StatelessWidget {
  const _Fixed(this.name);

  final String name;

  @override
  Widget build(BuildContext context) =>
      Text(L.of(context).srvFixed(name), style: mutedText(context));
}

class HeartbeatScreen extends _ServerForm {
  const HeartbeatScreen({
    super.key,
    required super.session,
    required super.controller,
  });

  @override
  State<HeartbeatScreen> createState() => _HeartbeatScreenState();
}

class _HeartbeatScreenState extends _ServerFormState<HeartbeatScreen> {
  final _url = TextEditingController();

  @override
  void dispose() {
    _url.dispose();
    super.dispose();
  }

  Future<void> _remove() async {
    final l = L.of(context);
    if (await confirmAction(
      context,
      title: l.srvHeartbeatTitle,
      body: l.installationHeartbeatOff,
      action: l.srvRemove,
    )) {
      await save({'heartbeat_url': ''});
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final h = settings.heartbeat;
    final url = _url.text.trim();
    return page(
      title: l.srvHeartbeatTitle,
      onSave: url.isEmpty ? null : () => save({'heartbeat_url': url}),
      children: [
        Text(l.srvHeartbeatDescription, style: mutedText(context)),
        if (fixedByServer(h.source))
          const _Fixed('OPENLOG_HEARTBEAT_URL')
        else ...[
          SecretField(
            key: const Key('heartbeat-url'),
            controller: _url,
            label: l.srvHeartbeatUrl,
            hint: 'https://hc-ping.com/…',
            helper: h.set ? l.srvHeartbeatUrlReplace : l.srvHeartbeatUrlHelp,
            enabled: settings.secretsAvailable,
            // Cleared again, there is nothing to lose.
            onChanged: (v) => setState(() => changed = v.trim().isNotEmpty),
          ),
          if (!settings.secretsAvailable)
            NoteBox(text: l.srvNoSecretsKey, warning: true),
          // The bar that shows failures is there only with a change.
          if (!changed)
            ChangeFailure(failure: failure, session: widget.session),
          if (h.set)
            Align(
              alignment: Alignment.centerLeft,
              child: TextButton(
                key: const Key('heartbeat-remove'),
                onPressed: busy ? null : _remove,
                child: Text(l.srvRemove),
              ),
            ),
        ],
      ],
    );
  }
}

class NoticesScreen extends _ServerForm {
  const NoticesScreen({
    super.key,
    required super.session,
    required super.controller,
  });

  @override
  State<NoticesScreen> createState() => _NoticesScreenState();
}

class _NoticesScreenState extends _ServerFormState<NoticesScreen> {
  late final _ids = {...settings.notices.channelIds};

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final n = settings.notices;
    return page(
      title: l.srvNoticesTitle,
      saveLabel: n.here ? null : l.srvNoticesTakeOver,
      // As it is, it makes this the organization that is told.
      alwaysSave: !n.here && n.channels.isNotEmpty,
      onSave: () => save({
        'notices': {
          // A channel that is gone would be refused.
          'channel_ids': [
            for (final c in n.channels)
              if (_ids.contains(c.id)) c.id,
          ],
        },
      }),
      children: [
        Text(l.srvNoticesDescription, style: mutedText(context)),
        Text(noticesTarget(l, n)),
        if (n.channels.isEmpty)
          NoteBox(text: l.srvNoticesNoChannels, warning: true)
        else ...[
          Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                l.srvNoticesChannels,
                style: Theme.of(context).textTheme.titleSmall,
              ),
              for (final c in n.channels)
                CheckboxListTile(
                  key: Key('notices-${c.id}'),
                  contentPadding: EdgeInsets.zero,
                  title: Text(c.name),
                  subtitle: Text(
                    [c.type, if (!c.enabled) l.srvNoticesDisabled].join(' · '),
                  ),
                  value: _ids.contains(c.id),
                  onChanged: (on) => edit(
                    () => on ?? false ? _ids.add(c.id) : _ids.remove(c.id),
                  ),
                ),
            ],
          ),
          Text(l.srvNoticesNone, style: mutedText(context)),
        ],
        Text(l.srvNoticesLevels, style: mutedText(context)),
      ],
    );
  }
}

class BackupScreen extends _ServerForm {
  const BackupScreen({
    super.key,
    required super.session,
    required super.controller,
  });

  @override
  State<BackupScreen> createState() => _BackupScreenState();
}

class _BackupScreenState extends _ServerFormState<BackupScreen> {
  InstallationBackup get _b => settings.backup;
  InstallationBackupSources get _src => _b.sources;

  late bool _enabled = _b.enabled;
  late String _at = _b.at;
  late final _keep = TextEditingController(text: '${_b.keepDays}');
  late bool _copy = _b.s3 != null;
  late final _url = TextEditingController(text: _b.s3?.url);
  late final _region = TextEditingController(text: _b.s3?.region);
  late final _key = TextEditingController(text: _b.s3?.accessKeyId);
  final _secret = TextEditingController();
  late bool _test = _b.restoreTest?.enabled ?? true;
  late bool _logs = _b.securityLogs?.enabled ?? false;

  @override
  void dispose() {
    for (final c in [_keep, _url, _region, _key, _secret]) {
      c.dispose();
    }
    super.dispose();
  }

  bool get _copyFixed => fixedByServer(_src.s3);
  bool get _secretNeeded =>
      s3SecretNeeded(_b.s3, url: _url.text, key: _key.text);

  bool get _targetChanged {
    final old = _b.s3;
    if (!_copy || old == null) return _copy != (old != null);
    return _url.text.trim() != old.url ||
        _region.text.trim() != old.region ||
        _key.text.trim() != old.accessKeyId ||
        _secret.text.isNotEmpty;
  }

  bool get _keepValid {
    final n = int.tryParse(_keep.text.trim());
    return n != null && n >= 1 && n <= 365;
  }

  bool get _valid =>
      (fixedByServer(_src.keepDays) || _keepValid) &&
      (_copyFixed ||
          !_copy ||
          (_url.text.trim().isNotEmpty &&
              !(_secretNeeded && _secret.text.isEmpty)));

  Map<String, Object?> get _patch => {
    if (!fixedByServer(_src.enabled)) 'enabled': _enabled,
    if (!fixedByServer(_src.at)) 'at': _at,
    if (!fixedByServer(_src.keepDays))
      'keep_days': int.parse(_keep.text.trim()),
    // Where the copies go is confirmed with the password each time, so it is
    // sent only when it is what was changed.
    if (!_copyFixed && _targetChanged)
      's3': !_copy
          ? null
          : {
              'url': _url.text.trim(),
              'region': _region.text.trim(),
              'access_key_id': _key.text.trim(),
              if (_key.text.trim().isNotEmpty && _secret.text.isNotEmpty)
                'secret_access_key': _secret.text,
            },
    // What an older server does not know is not sent.
    if (_b.restoreTest != null && !fixedByServer(_src.restoreTest))
      'restore_test': _test,
    if (_b.securityLogs != null && !fixedByServer(_src.securityLogs))
      'security_logs': _copy && _logs,
  };

  Future<void> _pickTime() async {
    final parts = _at.split(':');
    final time = await showTimePicker(
      context: context,
      initialTime: TimeOfDay(
        hour: int.tryParse(parts.first) ?? 0,
        minute: int.tryParse(parts.last) ?? 0,
      ),
    );
    if (time == null || !mounted) return;
    String two(int n) => '$n'.padLeft(2, '0');
    edit(() => _at = '${two(time.hour)}:${two(time.minute)}');
  }

  Widget _switch({
    required String name,
    required String label,
    required bool value,
    required ValueChanged<bool> onChanged,
    String? help,
    InstallationSettingSource? source,
    String variable = '',
  }) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      SwitchListTile(
        key: Key(name),
        contentPadding: EdgeInsets.zero,
        title: Text(label),
        subtitle: help == null ? null : Text(help),
        value: value,
        onChanged: fixedByServer(source)
            ? null
            : (v) => edit(() => onChanged(v)),
      ),
      if (fixedByServer(source)) _Fixed(variable),
    ],
  );

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final keepFixed = fixedByServer(_src.keepDays);
    return page(
      title: l.srvBackupTitle,
      onSave: _valid ? () => save({'backup': _patch}) : null,
      children: [
        Text(l.srvBackupDescription, style: mutedText(context)),
        if (!_b.available) NoteBox(text: l.srvBackupUnavailable, warning: true),
        _switch(
          name: 'backup-enabled',
          label: l.srvBackupEnabled,
          value: _enabled,
          onChanged: (v) => _enabled = v,
          source: _src.enabled,
          variable: 'OPENLOG_BACKUP_ENABLED',
        ),
        PickedField(
          key: const Key('backup-at'),
          label: l.srvBackupAt,
          value: _at,
          helper: fixedByServer(_src.at)
              ? l.srvFixed('OPENLOG_BACKUP_AT')
              : null,
          onTap: fixedByServer(_src.at) ? null : _pickTime,
        ),
        LabelledField(
          key: const Key('backup-keep'),
          controller: _keep,
          label: l.srvBackupKeep,
          keyboard: TextInputType.number,
          plain: true,
          enabled: !keepFixed,
          helper: keepFixed ? l.srvFixed('OPENLOG_BACKUP_KEEP_DAYS') : null,
          error: keepFixed || _keepValid ? null : l.srvKeepInvalid,
          onChanged: (_) => edit(),
        ),
        if (_b.restoreTest != null)
          _switch(
            name: 'backup-restore-test',
            label: l.srvBackupTest,
            help: l.srvBackupTestHelp,
            value: _test,
            onChanged: (v) => _test = v,
            source: _src.restoreTest,
            variable: 'OPENLOG_BACKUP_RESTORE_TEST',
          ),
        if (_copyFixed) ...[
          if (_b.s3 case final target?) Text(l.srvBackupCopyTo(target.url)),
          const _Fixed('OPENLOG_BACKUP_S3_URL'),
        ] else ...[
          _switch(
            name: 'backup-copy',
            label: l.srvBackupCopy,
            value: _copy,
            onChanged: (v) => _copy = v,
          ),
          if (_copy) ..._target(l),
        ],
        if (_b.securityLogs != null && _copy)
          _switch(
            name: 'backup-logs',
            label: l.srvBackupLogs,
            help: l.srvBackupLogsHelp,
            value: _logs,
            onChanged: (v) => _logs = v,
            source: _src.securityLogs,
            variable: 'OPENLOG_BACKUP_SECURITY_LOGS',
          ),
      ],
    );
  }

  List<Widget> _target(L l) => [
    LabelledField(
      key: const Key('backup-s3-url'),
      controller: _url,
      label: l.srvBackupS3Url,
      hint: 'https://s3.eu-central-1.amazonaws.com/my-bucket/openlog/',
      helper: l.srvBackupS3UrlHelp,
      error: _url.text.trim().isEmpty ? l.fieldRequired : null,
      keyboard: TextInputType.url,
      plain: true,
      onChanged: (_) => edit(),
    ),
    LabelledField(
      key: const Key('backup-s3-region'),
      controller: _region,
      label: l.srvBackupS3Region,
      plain: true,
      onChanged: (_) => edit(),
    ),
    LabelledField(
      key: const Key('backup-s3-key'),
      controller: _key,
      label: l.srvBackupS3Key,
      helper: l.srvBackupS3KeyHelp,
      plain: true,
      onChanged: (_) => edit(),
    ),
    if (_key.text.trim().isNotEmpty)
      SecretField(
        key: const Key('backup-s3-secret'),
        controller: _secret,
        label: l.srvBackupS3Secret,
        helper: _secretNeeded
            ? l.srvBackupS3SecretNeeded
            : l.srvBackupS3SecretKept,
        enabled: settings.secretsAvailable,
        onChanged: (_) => edit(),
      ),
    if (!settings.secretsAvailable)
      NoteBox(text: l.srvNoSecretsKey, warning: true),
  ];
}

class UpdaterScreen extends _ServerForm {
  const UpdaterScreen({
    super.key,
    required super.session,
    required super.controller,
  });

  @override
  State<UpdaterScreen> createState() => _UpdaterScreenState();
}

class _UpdaterScreenState extends _ServerFormState<UpdaterScreen> {
  InstallationUpdater get _u => settings.updater!;
  bool get _intervalFixed => fixedByServer(_u.intervalSource);
  bool get _windowFixed => fixedByServer(_u.maintenanceWindowSource);

  // The built-in interval is not somebody's choice, so the field stays empty.
  late final _interval = TextEditingController(
    text: _u.intervalSource == InstallationSettingSource.defaultValue
        ? ''
        : _u.interval,
  );
  late final _window = TextEditingController(text: _u.maintenanceWindow);

  @override
  void dispose() {
    _interval.dispose();
    _window.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return page(
      title: l.srvUpdaterTitle,
      onSave: () => save({
        'updater': {
          if (!_intervalFixed) 'interval': _interval.text.trim(),
          if (!_windowFixed) 'maintenance_window': _window.text.trim(),
        },
      }),
      children: [
        Text(l.srvUpdaterDescription, style: mutedText(context)),
        LabelledField(
          key: const Key('updater-interval'),
          controller: _interval,
          label: l.srvUpdaterInterval,
          hint: '1h',
          helper: _intervalFixed
              ? l.srvFixed('OPENLOG_UPDATER_INTERVAL')
              : l.srvUpdaterIntervalHelp,
          plain: true,
          enabled: !_intervalFixed,
          onChanged: (_) => edit(),
        ),
        LabelledField(
          key: const Key('updater-window'),
          controller: _window,
          label: l.srvUpdaterWindow,
          hint: 'sat,sun 02:00-05:00',
          helper: _windowFixed
              ? l.srvFixed('OPENLOG_UPDATER_MAINTENANCE_WINDOW')
              : l.srvUpdaterWindowHelp,
          plain: true,
          enabled: !_windowFixed,
          onChanged: (_) => edit(),
        ),
      ],
    );
  }
}
