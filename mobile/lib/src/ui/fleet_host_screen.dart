// One agent: what it runs, what it does next, and what differs on this host
// from the policy of the fleet.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../fleet_policy.dart' show isFleetVersion;
import '../sections.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'fleet_labels.dart';
import 'form_parts.dart';
import 'list_scaffold.dart';
import 'severity.dart';
import 'theme.dart';

class FleetHostScreen extends StatefulWidget {
  const FleetHostScreen({
    super.key,
    required this.session,
    required this.controller,
    required this.hostId,
    required this.canManage,
  });

  final SessionController session;
  final FleetController controller;
  final String hostId;
  final bool canManage;

  @override
  State<FleetHostScreen> createState() => _FleetHostScreenState();
}

class _FleetHostScreenState extends State<FleetHostScreen> {
  FleetController get _c => widget.controller;

  /// What was last seen of it: a filter of the list may drop it after a change.
  late FleetHost _host = _c.items.firstWhere((h) => h.hostId == widget.hostId);

  FleetHost get host {
    for (final h in _c.items) {
      if (h.hostId == widget.hostId) _host = h;
    }
    return _host;
  }

  Future<void> _pin() async {
    final version = await showDialog<String>(
      context: context,
      builder: (_) =>
          _PinDialog(version: host.override?.version ?? host.agent.version),
    );
    if (version == null) return;
    await _c.act(
      () => _c.client.setFleetOverride(widget.hostId, version: version),
    );
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) {
      final l = L.of(context);
      final h = host;
      final busy = _c.acting;
      final name = h.hostName.isEmpty ? h.hostId : h.hostName;
      final red = TextStyle(color: Theme.of(context).colorScheme.error);
      return Scaffold(
        appBar: AppBar(title: Text(name, overflow: TextOverflow.ellipsis)),
        body: ListView(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 32),
          children: [
            ChangeFailure(failure: _c.failure, session: widget.session),
            _row(l.fleetHostsVersion, h.agent.version, [
              if (!h.supported)
                Tag(label: l.fleetUnsupported, level: SeverityLevel.critical)
              else if (h.outdated)
                Tag(
                  label: l.fleetSummaryOutdated,
                  level: SeverityLevel.warning,
                ),
            ]),
            _row('', '${h.agent.os}/${h.agent.arch}'),
            _row(
              l.fleetHostsColumnsInstall,
              fleetInstallLabel(
                l,
                h.agent.installMethod.isEmpty
                    ? 'unknown'
                    : h.agent.installMethod,
              ),
              [
                if (!h.agent.updateCapable)
                  Tag(
                    label: l.fleetHostsNotCapable,
                    level: SeverityLevel.warning,
                  ),
              ],
            ),
            _row(l.fleetHostsColumnsStatus, h.statusTarget ?? '', [
              Tag(
                label: fleetStatusLabel(l, h.status.wire),
                level: fleetStatusLevel(h.status.wire),
              ),
            ]),
            if (h.update.error.isNotEmpty)
              Text(l.fleetHostsError(h.update.error), style: red),
            _row(l.fleetHostsColumnsLastSync, relativeTimeOf(l, h.lastSyncAt)),
            DetailSection(
              title: l.fleetHostsColumnsOverride,
              children: [
                if (h.override case final o?)
                  Tag(
                    label: o.action == FleetOverrideAction.hold
                        ? l.fleetHostsHeld
                        : l.fleetHostsPinnedTo(o.version ?? ''),
                    level: SeverityLevel.warning,
                  ),
                if (widget.canManage)
                  Wrap(
                    spacing: 8,
                    children: [
                      if (h.override != null)
                        OutlinedButton(
                          key: const Key('fleet-host-clear'),
                          onPressed: busy
                              ? null
                              : () => _c.act(
                                  () => _c.client.clearFleetOverride(h.hostId),
                                ),
                          child: Text(l.fleetHostsClear),
                        )
                      else ...[
                        OutlinedButton(
                          key: const Key('fleet-host-hold'),
                          onPressed: busy
                              ? null
                              : () => _c.act(
                                  () => _c.client.setFleetOverride(h.hostId),
                                ),
                          child: Text(l.fleetHostsHold),
                        ),
                        OutlinedButton(
                          key: const Key('fleet-host-pin'),
                          onPressed: busy ? null : _pin,
                          child: Text(l.fleetHostsPin),
                        ),
                      ],
                    ],
                  )
                else if (h.override == null)
                  const Text('–'),
              ],
            ),
            DetailSection(
              title: l.fleetPolicyPhpTitle,
              children: _php(l, h.phpAgent, busy, red),
            ),
            DetailSection(
              title: l.fleetPolicyJavaTitle,
              children: _java(l, h.javaAgent, busy, red),
            ),
          ],
        ),
      );
    },
  );

  Widget _row(String label, String value, [List<Widget> tags = const []]) =>
      Padding(
        padding: const EdgeInsets.symmetric(vertical: 4),
        child: Wrap(
          spacing: 8,
          runSpacing: 4,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            if (label.isNotEmpty) Text(label, style: mutedText(context)),
            if (value.isNotEmpty) Text(value),
            ...tags,
          ],
        ),
      );

  Widget _mode(
    String key,
    String label,
    String value,
    List<(String, String)> options,
    Future<void> Function(String mode) change,
  ) => Padding(
    padding: const EdgeInsets.only(top: 10),
    child: ChoiceField<String>(
      key: Key(key),
      label: label,
      value: value,
      options: options,
      onChanged: _c.acting
          ? null
          : (v) {
              if (v != value) _c.act(() => change(v));
            },
    ),
  );

  List<Widget> _php(L l, FleetHostPHPAgent p, bool busy, TextStyle red) {
    if (!p.reported) return [Text(l.fleetHostsPhpNotReported)];
    final update = p.update;
    return [
      if (p.runtimes.isEmpty)
        Text(l.fleetHostsPhpNone)
      else
        for (final r in p.runtimes)
          Text(
            '${l.fleetHostsPhpRuntime(r.bin, r.version)} (${r.excluded
                ? l.fleetHostsPhpExcluded
                : !r.supported
                ? l.fleetHostsPhpUnsupported
                : r.loaded
                ? l.fleetHostsPhpLoaded
                : l.fleetHostsPhpNotLoaded})',
          ),
      _row(
        '',
        switch (p.version) {
          final v? when v.isNotEmpty => l.fleetHostsPhpInstalled(v),
          _ => '',
        },
        [
          Tag(
            label: fleetPhpStatusLabel(l, p.status.wire, p.statusTarget),
            level: fleetStatusLevel(p.status.wire),
          ),
          if (update != null && update.state != 'applied')
            Tag(
              label: '${fleetPhpStateLabel(l, update.state)} ${update.version}',
              level: update.state == 'failed' || update.state == 'rolled_back'
                  ? SeverityLevel.critical
                  : SeverityLevel.info,
            ),
        ],
      ),
      if (update != null && update.error.isNotEmpty)
        Text(l.fleetHostsError(update.error), style: red),
      if (widget.canManage)
        _mode(
          'fleet-host-php',
          l.fleetPolicyPhpMode,
          p.override?.mode.wire ?? '',
          [
            ('', l.fleetHostsPhpFollowPolicy),
            ('auto', l.fleetHostsPhpForceAuto),
            ('manual', l.fleetHostsPhpForceManual),
            ('off', l.fleetHostsPhpForceOff),
          ],
          (m) => m.isEmpty
              ? _c.client.clearFleetPhpMode(widget.hostId)
              : _c.client.setFleetPhpMode(widget.hostId, m),
        ),
    ];
  }

  List<Widget> _java(L l, FleetHostJavaAgent p, bool busy, TextStyle red) {
    if (!p.reported) return [Text(l.fleetHostsJavaNotReported)];
    final pending = p.jvms.where((j) => j.restartPending).length;
    final update = p.update;
    return [
      _row(
        '',
        switch (p.version) {
          final v? when v.isNotEmpty => l.fleetHostsJavaInstalled(v),
          _ => '',
        },
        [
          if (p.state.isNotEmpty) Tag(label: fleetJavaStateLabel(l, p.state)),
          Tag(
            label: fleetJavaStatusLabel(l, p.status.wire, p.statusTarget),
            level: fleetStatusLevel(p.status.wire),
          ),
          if (pending > 0)
            Tag(
              label: l.fleetHostsJavaRestartPending(pending),
              level: SeverityLevel.warning,
            ),
        ],
      ),
      if (p.detail.isNotEmpty) Text(p.detail, style: mutedText(context)),
      if (update != null && update.error.isNotEmpty)
        Text(l.fleetHostsError(update.error), style: red),
      if (pending > 0 && (p.version ?? '').isNotEmpty)
        NoteBox(text: l.fleetJavaRestartHint(p.version!)),
      if (p.jvms.isEmpty) Text(l.fleetHostsJavaNoJvms),
      for (final j in p.jvms)
        Padding(
          padding: const EdgeInsets.only(top: 8),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              _row('${j.pid}', j.name, [
                Tag(
                  label: j.container
                      ? l.fleetJavaContainer
                      : !j.managed
                      ? l.fleetJavaNotManaged
                      : j.restartPending
                      ? l.fleetJavaRestart
                      : l.fleetJavaCurrent,
                  level: j.restartPending && j.managed && !j.container
                      ? SeverityLevel.warning
                      : SeverityLevel.unknown,
                ),
                Text(
                  j.loadedVersion.isEmpty
                      ? l.fleetJavaUnknown
                      : j.loadedVersion,
                ),
              ]),
              Text(
                '${j.command}\n${j.agentPath}',
                maxLines: 4,
                overflow: TextOverflow.ellipsis,
                style: mono(Theme.of(context).textTheme.bodySmall),
              ),
            ],
          ),
        ),
      if (widget.canManage)
        _mode(
          'fleet-host-java',
          l.fleetPolicyJavaMode,
          p.override?.mode.wire ?? '',
          [
            ('', l.fleetHostsJavaFollowPolicy),
            ('auto', l.fleetHostsJavaForceAuto),
            ('manual', l.fleetHostsJavaForceManual),
            ('off', l.fleetHostsJavaForceOff),
          ],
          (m) => m.isEmpty
              ? _c.client.clearFleetJavaMode(widget.hostId)
              : _c.client.setFleetJavaMode(widget.hostId, m),
        ),
    ];
  }
}

class _PinDialog extends StatefulWidget {
  const _PinDialog({required this.version});

  final String version;

  @override
  State<_PinDialog> createState() => _PinDialogState();
}

class _PinDialogState extends State<_PinDialog> {
  late final _version = TextEditingController(text: widget.version);

  @override
  void dispose() {
    _version.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final ok = isFleetVersion(_version.text);
    return AlertDialog(
      title: Text(l.fleetPinTitle),
      content: LabelledField(
        key: const Key('fleet-pin-version'),
        controller: _version,
        label: l.fleetHostsVersion,
        plain: true,
        error: ok ? null : l.fleetPolicyPinnedError,
        onChanged: (_) => setState(() {}),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: Text(l.cancel),
        ),
        FilledButton(
          key: const Key('fleet-pin-save'),
          onPressed: ok
              ? () => Navigator.of(context).pop(_version.text.trim())
              : null,
          child: Text(l.fleetHostsPinSave),
        ),
      ],
    );
  }
}
