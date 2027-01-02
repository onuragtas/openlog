// The levels the disks are reported at, and the deletion of old telemetry when
// one fills anyway (docs/operations/disk-space.md). The second deletes for good,
// so it is a part of its own and switching it on asks.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../session.dart';
import '../usage.dart';
import 'admin_edit_page.dart';
import 'form_parts.dart';

const _alertLevels = ['warn_percent', 'high_percent', 'hysteresis'];
const _shedLevels = [
  'shed_start_percent',
  'shed_stop_percent',
  'shed_min_partitions',
  'shed_max_drops_per_run',
];

class DiskLevelsScreen extends StatefulWidget {
  const DiskLevelsScreen({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final StorageController controller;

  @override
  State<DiskLevelsScreen> createState() => _DiskLevelsScreenState();
}

class _DiskLevelsScreenState extends State<DiskLevelsScreen>
    with Changes<DiskLevelsScreen> {
  late final DiskSpace _space = widget.controller.space!;
  late final Map<String, Object?> _stored = _space.configured?.toJson() ?? {};
  late final Map<String, Object?> _builtIn = _space.defaults.toJson();
  late final Map<String, Object?> _inForce = _space.effective.toJson();
  late final _fields = {
    for (final k in [..._alertLevels, ..._shedLevels])
      k: TextEditingController(text: '${_stored[k] ?? ''}'),
  };
  late bool _shed = _space.effective.shedEnabled;
  bool _changed = false;

  @override
  void dispose() {
    for (final f in _fields.values) {
      f.dispose();
    }
    super.dispose();
  }

  void _edit([VoidCallback? what]) => setState(() {
    what?.call();
    _changed = true;
  });

  /// Null for a field that is empty, which is the built-in value.
  int? _typed(String k) => int.tryParse(_fields[k]!.text.trim());

  int _level(String k) => _typed(k) ?? _builtIn[k]! as int;

  /// What is wrong with one field. The rules between the levels are those of
  /// the server, said here as sentences.
  String? _problem(L l, String k) {
    final text = _fields[k]!.text.trim();
    if (text.isNotEmpty && !RegExp(r'^\d+$').hasMatch(text)) {
      return l.diskInvalid;
    }
    final high = _level('high_percent');
    final start = _level('shed_start_percent');
    return switch (k) {
      'warn_percent' when _level(k) >= high => l.diskOrder,
      'shed_stop_percent' when _level(k) >= start => l.diskShedStopOrder,
      'shed_start_percent' when start < high => l.diskShedBelowHigh('$high'),
      _ => null,
    };
  }

  void _done(DiskSpace next) {
    final l = L.of(context);
    widget.controller.took(next);
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(content: Text(l.diskSaved('${next.intervalSeconds}'))),
    );
    Navigator.of(context).pop();
  }

  Future<void> _save() async {
    final l = L.of(context);
    if (_shed &&
        !_space.effective.shedEnabled &&
        !await confirmAction(
          context,
          title: l.diskShedConfirmTitle,
          body: l.diskShedWarning,
          action: l.diskSave,
        )) {
      return;
    }
    final r = await run(
      () => widget.controller.client.updateDiskSpace({
        for (final k in _fields.keys) k: _typed(k),
        // Off is the built-in value, so it is not stored as somebody's choice.
        'shed_enabled': _shed ? true : null,
      }),
    );
    if (r != null) _done(r.$1);
  }

  Future<void> _reset() async {
    final l = L.of(context);
    if (!await confirmAction(
      context,
      title: l.diskReset,
      body: l.diskResetBody,
      action: l.diskReset,
    )) {
      return;
    }
    final r = await run(widget.controller.client.resetDiskSpace);
    if (r != null) _done(r.$1);
  }

  Widget _field(L l, String k, String label) => LabelledField(
    key: Key('disk-$k'),
    controller: _fields[k]!,
    label: label,
    hint: l.diskUseDefault,
    helper: [
      '${_inForce[k]}',
      _stored[k] == null ? l.diskSourcesDefault : l.diskSourcesConfigured,
      l.diskBuiltIn('${_builtIn[k]}'),
    ].join(' · '),
    error: _problem(l, k),
    keyboard: TextInputType.number,
    plain: true,
    onChanged: (_) => _edit(),
  );

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final title = Theme.of(context).textTheme.titleSmall;
    final muted = mutedText(context);
    return AdminEditPage(
      title: l.diskAlertsTitle,
      session: widget.session,
      changed: _changed,
      saveLabel: l.diskSave,
      onSave: _fields.keys.every((k) => _problem(l, k) == null) ? _save : null,
      busy: busy,
      failure: failure,
      children: [
        Text(l.diskAlertsDescription, style: muted),
        _field(l, 'warn_percent', l.diskSettingsWarnPercent),
        _field(l, 'high_percent', l.diskSettingsHighPercent),
        _field(l, 'hysteresis', l.diskSettingsHysteresis),
        Text(l.diskHint, style: muted),
        const Divider(),
        Text(l.diskShedTitle, style: title),
        Text(l.diskShedDescription, style: muted),
        NoteBox(text: l.diskShedWarning, warning: true),
        SwitchListTile(
          key: const Key('disk-shed'),
          contentPadding: EdgeInsets.zero,
          title: Text(l.diskShedEnable),
          subtitle: _shed ? null : Text(l.diskShedCurrentlyOff),
          value: _shed,
          onChanged: (v) => _edit(() => _shed = v),
        ),
        _field(l, 'shed_start_percent', l.diskShedSettingsShedStartPercent),
        _field(l, 'shed_stop_percent', l.diskShedSettingsShedStopPercent),
        _field(l, 'shed_min_partitions', l.diskShedSettingsShedMinPartitions),
        _field(
          l,
          'shed_max_drops_per_run',
          l.diskShedSettingsShedMaxDropsPerRun,
        ),
        Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(l.diskShedOrderTitle, style: muted),
            for (final (i, what) in [
              l.diskShedOrderProfiles,
              l.diskShedOrderExemplars,
              l.diskShedOrderTraces,
              l.diskShedOrderSessionSamples,
              l.diskShedOrderLogs,
              l.diskShedOrderQueryStats,
              l.diskShedOrderRawMetrics,
            ].indexed)
              Text('${i + 1}. $what', style: muted),
            const SizedBox(height: 8),
            Text(l.diskShedNever, style: muted),
          ],
        ),
        if (!_changed) ChangeFailure(failure: failure, session: widget.session),
        if (_space.configured != null)
          OutlinedButton(
            key: const Key('disk-reset'),
            onPressed: busy ? null : _reset,
            child: Text(l.diskReset),
          ),
      ],
    );
  }
}
