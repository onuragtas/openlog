// Settings of the server itself (docs/operations/server-health.md, D-168): what
// each part last did, and the way to its form. Who may not change them sees
// them; where the environment of the server decides, the form says so.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../installation.dart';
import '../session.dart';
import '../step_up.dart';
import '../usage.dart' show formatBytes;
import 'backup_encryption_screen.dart';
import 'detail_scaffold.dart';
import 'admin_edit_page.dart';
import 'form_parts.dart';
import 'list_scaffold.dart' show relativeTimeOf;
import 'org_admin_screen.dart';
import 'server_forms.dart';
import 'severity.dart';
import 'step_up_sheet.dart';

class ServerTab extends StatefulWidget {
  const ServerTab({super.key, required this.session, required this.controller});

  final SessionController session;
  final InstallationController controller;

  @override
  State<ServerTab> createState() => _ServerTabState();
}

class _ServerTabState extends State<ServerTab> with Changes<ServerTab> {
  InstallationController get _c => widget.controller;
  InstallationHeartbeatTest? _answer;
  bool _operator = false;

  /// The section whose button was pressed last, which then says what went
  /// wrong.
  String _at = '';

  Future<(T,)?> _act<T>(String section, Future<T> Function() change) {
    _at = section;
    return run(change);
  }

  Widget _failure(String section) => _at != section
      ? const SizedBox.shrink()
      : ChangeFailure(failure: failure, session: widget.session);

  @override
  void initState() {
    super.initState();
    _askOperator();
  }

  Future<void> _askOperator() async {
    final (me, _) = await attempt(_c.client.operatorMe);
    if (mounted && (me?.operator ?? false)) setState(() => _operator = true);
  }

  Future<void> _open(Widget screen) => Navigator.of(
    context,
  ).push(MaterialPageRoute<void>(builder: (_) => screen));

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailBody<InstallationSettings>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      builder: _content,
    ),
  );

  List<Widget> _content(BuildContext context, InstallationSettings s) {
    final l = L.of(context);
    final may = s.canManage && canStepUp(widget.session);
    return [
      if (s.canManage)
        StepUpNote(session: widget.session)
      else
        Text(l.installationOnWeb, style: mutedText(context)),
      _heartbeat(l, s, may),
      _signup(l, s, may),
      _notices(l, s, may),
      _backup(l, s, may),
      _encryption(l, s, may),
      _updater(l, s, may),
      if (_operator)
        Card(
          child: ListTile(
            key: const Key('server-orgs'),
            title: Text(l.orgAdminTitle),
            subtitle: Text(l.orgAdminHint),
            trailing: const Icon(Icons.chevron_right),
            onTap: () => _open(
              OrgAdminListScreen(session: widget.session, client: _c.client),
            ),
          ),
        ),
    ];
  }

  Widget _error(String text) => Text(
    text,
    style: Theme.of(context).textTheme.bodySmall?.copyWith(
      color: severityTextColor(context, SeverityLevel.critical),
    ),
  );

  String _when(DateTime? at) =>
      at == null ? L.of(context).srvNever : relativeTimeOf(L.of(context), at);

  Widget _changeButton(String key, Widget Function() screen) => OutlinedButton(
    key: Key(key),
    onPressed: () => _open(screen()),
    child: Text(L.of(context).srvChange),
  );

  Widget _heartbeat(L l, InstallationSettings s, bool may) {
    final h = s.heartbeat;
    final failing = h.error.isNotEmpty || h.problem.isNotEmpty;
    return _Section(
      key: const Key('server-heartbeat'),
      title: l.srvHeartbeatTitle,
      tag: !h.set
          ? Tag(label: l.srvHeartbeatOff)
          : failing
          ? Tag(label: l.srvHeartbeatFailing, level: SeverityLevel.critical)
          : Tag(label: l.srvHeartbeatOn, level: SeverityLevel.good),
      description: l.srvHeartbeatDescription,
      buttons: [
        if (may)
          _changeButton(
            'heartbeat-change',
            () => HeartbeatScreen(session: widget.session, controller: _c),
          ),
        if (may && h.set)
          OutlinedButton(
            key: const Key('heartbeat-test'),
            onPressed: busy
                ? null
                : () async {
                    setState(() => _answer = null);
                    final r = await _act('heartbeat', _c.client.testHeartbeat);
                    if (r != null) setState(() => _answer = r.$1);
                  },
            child: Text(l.srvHeartbeatTest),
          ),
      ],
      children: [
        if (h.set) ...[
          KeyValue(name: l.srvHeartbeatUrl, value: h.host),
          KeyValue(name: l.srvHeartbeatLast, value: _when(h.lastSuccessAt)),
        ],
        if (h.problem.isNotEmpty) _error(l.srvHeartbeatProblem(h.problem)),
        if (h.set && h.error.isNotEmpty) _error(h.error),
        if (_answer case final a?)
          a.ok
              ? Text(
                  [
                    l.srvHeartbeatTestOk,
                    if (a.problem.isNotEmpty) l.srvHeartbeatTestHeldBack,
                  ].join(' '),
                  key: const Key('heartbeat-answer'),
                )
              : _error(a.error),
        _failure('heartbeat'),
      ],
    );
  }

  Widget _signup(L l, InstallationSettings s, bool may) {
    final open = s.signup.open;
    return _Section(
      key: const Key('server-signup'),
      title: l.srvSignupTitle,
      tag: open
          ? Tag(label: l.srvSignupOpen, level: SeverityLevel.warning)
          : Tag(label: l.srvSignupClosed),
      description: l.srvSignupDescription,
      buttons: [
        if (may && s.signup.allowed)
          OutlinedButton(
            key: const Key('signup-toggle'),
            onPressed: busy ? null : () => _setSignup(!open),
            child: Text(open ? l.srvSignupClose : l.srvSignupReopen),
          ),
      ],
      children: [
        Text(
          s.signup.allowed ? l.srvSignupNote : l.srvSignupNotAllowed,
          style: mutedText(context),
        ),
        _failure('signup'),
      ],
    );
  }

  Future<void> _setSignup(bool open) async {
    final l = L.of(context);
    if (open &&
        !await confirmAction(
          context,
          title: l.srvSignupConfirmTitle,
          body: l.srvSignupConfirmBody,
          action: l.srvSignupConfirm,
        )) {
      return;
    }
    await _act('signup', () => _c.change({'signup_open': open}));
  }

  Widget _notices(L l, InstallationSettings s, bool may) {
    final n = s.notices;
    final chosen = [
      for (final c in n.channels)
        if (n.channelIds.contains(c.id)) c.name,
    ];
    return _Section(
      key: const Key('server-notices'),
      title: l.srvNoticesTitle,
      description: l.srvNoticesDescription,
      buttons: [
        if (may)
          _changeButton(
            'notices-change',
            () => NoticesScreen(session: widget.session, controller: _c),
          ),
      ],
      children: [
        Text(noticesTarget(l, n)),
        if (chosen.isNotEmpty)
          KeyValue(name: l.srvNoticesChannels, value: chosen.join(', ')),
      ],
    );
  }

  Widget _backup(L l, InstallationSettings s, bool may) {
    final b = s.backup;
    final test = b.restoreTest;
    final logs = b.securityLogs;
    final running = backupRunning(b.lastRequest);
    final ready = b.available && !running && !busy;
    return _Section(
      key: const Key('server-backup'),
      title: l.srvBackupTitle,
      tag: b.enabled
          ? Tag(label: '${b.at} UTC', level: SeverityLevel.good)
          : Tag(label: l.installationBackupOff, level: SeverityLevel.warning),
      description: l.srvBackupDescription,
      buttons: [
        if (may) ...[
          _changeButton(
            'backup-change',
            () => BackupScreen(session: widget.session, controller: _c),
          ),
          OutlinedButton(
            key: const Key('backup-run'),
            onPressed: ready ? () => _act('backup', _c.backup) : null,
            child: Text(running ? l.srvBackupRunning : l.srvBackupRun),
          ),
          if (b.canEncrypt ?? false)
            OutlinedButton(
              key: const Key('backup-test'),
              onPressed: ready
                  ? () => _act('backup', () => _c.backup(test: true))
                  : null,
              child: Text(l.srvBackupTestNow),
            ),
        ],
      ],
      children: [
        KeyValue(name: l.srvBackupLast, value: _when(b.lastSuccessAt)),
        if (b.lastFile.isNotEmpty)
          Text(
            '${b.lastFile} · ${formatBytes(b.sizeBytes)}',
            style: mutedText(context),
          ),
        if (b.s3 case final target?) ...[
          KeyValue(name: l.srvBackupS3Url, value: target.url),
          KeyValue(
            name: l.srvBackupLastCopy,
            value: _when(b.copyLastSuccessAt),
          ),
        ],
        // Missing from older servers.
        if (test != null && test.enabled) ...[
          KeyValue(name: l.srvBackupLastTest, value: _when(test.lastSuccessAt)),
          if (test.lastSuccessAt != null)
            Text(
              l.srvBackupTestResult(
                '${test.tables}',
                '${test.rows}',
                '${test.seconds}',
              ),
              style: mutedText(context),
            ),
        ],
        if (logs != null && logs.enabled)
          KeyValue(name: l.srvBackupLastLogs, value: _when(logs.lastSuccessAt)),
        if (test != null)
          if (test.warning.isNotEmpty)
            _error(test.warning)
          else if (test.error.isNotEmpty)
            _error(test.error),
        if (logs != null && logs.error.isNotEmpty) _error(logs.error),
        if (b.warning.isNotEmpty)
          _error('${l.srvBackupOld} ${b.warning}')
        else if (b.error.isNotEmpty || b.copyError.isNotEmpty)
          _error(b.error.isNotEmpty ? b.error : b.copyError),
        if (!b.available) Text(l.srvBackupUnavailable),
        if (b.lastRequest case final r? when !running)
          Text(
            '${r.state == InstallationBackupRequestState.done ? l.srvBackupRequestDone : l.srvBackupRequestFailed}'
            ' ${r.message} (${_when(r.finishedAt ?? r.requestedAt)})',
            key: const Key('backup-request'),
          ),
        const SizedBox(height: 8),
        Text(l.srvBackupNotIn),
        for (final line in [
          l.srvBackupNotInTelemetry,
          if ((b.recipients ?? const []).isEmpty) l.srvBackupEnvNotIn,
          l.srvBackupNotInFiles,
        ])
          Text('• $line', style: mutedText(context)),
        _failure('backup'),
      ],
    );
  }

  Widget _encryption(L l, InstallationSettings s, bool may) {
    final keys = s.backup.recipients;
    if (keys == null) return const SizedBox.shrink(); // an older server
    return _Section(
      key: const Key('server-encryption'),
      title: l.srvBackupEncryptionTitle,
      tag: keys.isEmpty
          ? Tag(label: l.srvBackupEncryptionOff, level: SeverityLevel.warning)
          : Tag(label: l.srvBackupEncryptionOn, level: SeverityLevel.good),
      description: l.srvBackupEncryptionDescription,
      buttons: [
        if (may)
          _changeButton(
            'encryption-change',
            () =>
                BackupEncryptionScreen(session: widget.session, controller: _c),
          ),
      ],
      children: [
        if (s.backup.encryptionWarning case final w? when w.isNotEmpty)
          _error(w),
        if (keys.isNotEmpty && !(s.backup.encrypted ?? false))
          Text(l.srvBackupEncryptionFromNext),
      ],
    );
  }

  Widget _updater(L l, InstallationSettings s, bool may) {
    final u = s.updater;
    return _Section(
      key: const Key('server-updater'),
      title: l.srvUpdaterTitle,
      description: u == null ? l.srvUpdaterNone : l.srvUpdaterDescription,
      buttons: [
        if (may && u != null)
          _changeButton(
            'updater-change',
            () => UpdaterScreen(session: widget.session, controller: _c),
          ),
      ],
      children: [
        if (u != null) ...[
          KeyValue(name: l.srvUpdaterInterval, value: u.interval),
          if (u.maintenanceWindow.isNotEmpty)
            KeyValue(name: l.srvUpdaterWindow, value: u.maintenanceWindow),
        ],
      ],
    );
  }
}

class _Section extends StatelessWidget {
  const _Section({
    super.key,
    required this.title,
    required this.description,
    required this.children,
    required this.buttons,
    this.tag,
  });

  final String title;
  final String description;
  final Widget? tag;
  final List<Widget> children;
  final List<Widget> buttons;

  @override
  Widget build(BuildContext context) => Card(
    margin: const EdgeInsets.symmetric(vertical: 6),
    child: Padding(
      padding: const EdgeInsets.all(14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            spacing: 8,
            runSpacing: 4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(title, style: Theme.of(context).textTheme.titleSmall),
              ?tag,
            ],
          ),
          const SizedBox(height: 4),
          Text(description, style: mutedText(context)),
          const SizedBox(height: 8),
          ...children,
          if (buttons.isNotEmpty) ...[
            const SizedBox(height: 8),
            Wrap(spacing: 8, runSpacing: 4, children: buttons),
          ],
        ],
      ),
    ),
  );
}
