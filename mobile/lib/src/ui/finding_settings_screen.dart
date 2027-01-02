// The finding settings (docs/contracts/security.md §6, D-161;
// docs/contracts/security-operations.md, D-185): fix targets, channels, what is
// sent at once, the daily digest, the language, decoy accounts and how long
// lines about logins are kept. What an older server does not know is not shown
// and not sent.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../security_operations.dart';
import '../security_setup.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'form_parts.dart';

const _maxChannels = 20;

class FindingSettingsScreen extends StatefulWidget {
  const FindingSettingsScreen({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final FindingSettingsController controller;

  @override
  State<FindingSettingsScreen> createState() => _FindingSettingsScreenState();
}

class _FindingSettingsScreenState extends State<FindingSettingsScreen>
    with Changes<FindingSettingsScreen> {
  FindingSettingsController get _c => widget.controller;

  /// What was changed here and not saved yet, by the name of the field.
  final _changed = <String, Object?>{};
  final _fields = <String, TextEditingController>{};

  @override
  void initState() {
    super.initState();
    _c.refresh();
  }

  @override
  void dispose() {
    for (final f in _fields.values) {
      f.dispose();
    }
    _c.dispose();
    super.dispose();
  }

  TextEditingController _field(String name, String stored) =>
      _fields.putIfAbsent(name, () => TextEditingController(text: stored));

  void _set(String name, Object? value) =>
      setState(() => _changed[name] = value);

  static bool _within(String text, int min, int max) {
    final n = int.tryParse(text.trim());
    return n != null && n >= min && n <= max;
  }

  /// Every number that is typed is one the server takes.
  bool get _valid => _fields.entries.every(
    (e) => switch (e.key) {
      'keep' => _within(e.value.text, 14, 365),
      'decoys' || 'timezone' => true,
      _ => _within(e.value.text, 1, 365),
    },
  );

  Future<void> _save() async {
    final l = L.of(context);
    final messenger = ScaffoldMessenger.of(context);
    if (await run(() => _c.save({..._changed})) == null) return;
    messenger.showSnackBar(SnackBar(content: Text(l.setupSaved)));
    await _c.refresh();
    if (!mounted) return;
    setState(() {
      _changed.clear();
      for (final f in _fields.values) {
        f.dispose();
      }
      _fields.clear();
    });
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailScreen<SecuritySettings>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      title: L.of(context).findingSettingsTitle,
      builder: _content,
      bottom: _changed.isEmpty ? null : _unsaved(context),
    ),
  );

  Widget _buttons(BuildContext context) => FormButtons(
    actionKey: const Key('settings-save'),
    action: L.of(context).securitySave,
    busy: busy,
    onAction: _changed.isEmpty || !_valid ? null : _save,
  );

  /// The form is long, and its button far from most of what it saves.
  Widget _unsaved(BuildContext context) => Material(
    key: const Key('settings-unsaved'),
    elevation: 8,
    child: SafeArea(
      top: false,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 8, 16, 8),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(L.of(context).settingsUnsaved),
            const SizedBox(height: 8),
            _buttons(context),
          ],
        ),
      ),
    ),
  );

  List<Widget> _content(BuildContext context, SecuritySettings s) {
    final l = L.of(context);
    final muted = mutedText(context);
    final chosen = [
      for (final id in (_changed['channel_ids'] ?? s.channelIds) as List)
        if (_c.channels.any((c) => c.id == id)) id as String,
    ];
    final digest = (_changed['digest_enabled'] ?? s.digestEnabled) as bool;
    return [
      DetailSection(
        title: l.findingSettingsChannels,
        children: [
          Text(l.findingSettingsChannelsHint, style: muted),
          if (_c.channels.isEmpty) Text(l.findingSettingsNoChannels),
          for (final c in _c.channels)
            CheckboxListTile(
              key: Key('settings-channel-${c.id}'),
              contentPadding: EdgeInsets.zero,
              dense: true,
              title: Text(c.name),
              subtitle: Text(
                [c.type.wire, if (!c.enabled) l.channelOff].join(' · '),
              ),
              value: chosen.contains(c.id),
              onChanged: !chosen.contains(c.id) && chosen.length >= _maxChannels
                  ? null
                  : (on) => _set('channel_ids', [
                      for (final id in chosen)
                        if (id != c.id) id,
                      if (on ?? false) c.id,
                    ]),
            ),
          if (chosen.isEmpty)
            NoteBox(warning: true, text: l.findingSettingsNoneChosen),
        ],
      ),
      // Missing from older servers, which send critical and high ones.
      if (s.notifySeverity != null)
        DetailSection(
          title: l.notifyTitle,
          children: [
            Text(l.notifyHint, style: muted),
            const SizedBox(height: 12),
            ChoiceField<String>(
              key: const Key('settings-notify'),
              label: l.notifyFrom,
              value:
                  (_changed['notify_severity'] ?? s.notifySeverity!.wire)
                      as String,
              options: [
                ('critical', l.notifyCritical),
                ('high', l.notifyHigh),
                ('medium', l.notifyMedium),
                ('low', l.notifyLow),
              ],
              onChanged: (v) => _set('notify_severity', v),
            ),
          ],
        ),
      DetailSection(
        title: l.findingSettingsDigest,
        children: [
          Text(l.findingSettingsDigestHint, style: muted),
          SwitchListTile(
            key: const Key('settings-digest'),
            contentPadding: EdgeInsets.zero,
            title: Text(l.findingSettingsDigestEnabled),
            value: digest,
            onChanged: (v) => _set('digest_enabled', v),
          ),
          if (s.digestDaily != null)
            SwitchListTile(
              key: const Key('settings-daily'),
              contentPadding: EdgeInsets.zero,
              title: Text(l.findingSettingsDigestDaily),
              subtitle: Text(l.findingSettingsDigestDailyHint),
              value: (_changed['digest_daily'] ?? s.digestDaily!) as bool,
              onChanged: digest ? (v) => _set('digest_daily', v) : null,
            ),
          const SizedBox(height: 8),
          ChoiceField<int>(
            key: const Key('settings-hour'),
            label: l.findingSettingsDigestHour,
            value: (_changed['digest_hour'] ?? s.digestHour) as int,
            options: [
              for (var h = 0; h < 24; h++) (h, '${'$h'.padLeft(2, '0')}:00'),
            ],
            onChanged: (v) => _set('digest_hour', v),
          ),
          const SizedBox(height: 12),
          LabelledField(
            key: const Key('settings-timezone'),
            controller: _field('timezone', s.digestTimezone),
            label: l.findingSettingsTimezone,
            helper: l.findingSettingsTimezoneHint,
            hint: 'Europe/Istanbul',
            plain: true,
            onChanged: (v) => _set('digest_timezone', v.trim()),
          ),
        ],
      ),
      if (s.language != null)
        DetailSection(
          title: l.findingSettingsLanguage,
          children: [
            Text(l.findingSettingsLanguageHint, style: muted),
            const SizedBox(height: 12),
            ChoiceField<String>(
              key: const Key('settings-language'),
              label: l.findingSettingsLanguageLabel,
              value: (_changed['language'] ?? s.language!.wire) as String,
              options: [
                ('', l.findingSettingsLanguageOrg),
                ('en', 'English'),
                ('tr', 'Türkçe'),
              ],
              onChanged: (v) => _set('language', v),
            ),
          ],
        ),
      if (s.decoyUsers != null)
        DetailSection(
          title: l.findingSettingsDecoys,
          children: [
            Text(l.findingSettingsDecoysHint, style: muted),
            const SizedBox(height: 12),
            LabelledField(
              key: const Key('settings-decoys'),
              controller: _field('decoys', s.decoyUsers!.join('\n')),
              label: l.findingSettingsDecoyNames,
              helper: l.findingSettingsDecoyNamesHint,
              hint: 'svc-archive-old',
              plain: true,
              code: true,
              lines: 3,
              onChanged: (v) => _set('decoy_users', decoyNames(v)),
            ),
          ],
        ),
      if (s.logKeepDays != null)
        DetailSection(
          title: l.findingSettingsLogKeep,
          children: [
            Text(l.findingSettingsLogKeepHint, style: muted),
            const SizedBox(height: 12),
            LabelledField(
              key: const Key('settings-keep'),
              controller: _field('keep', '${s.logKeepDays}'),
              label: l.findingSettingsLogKeepDays,
              helper: l.findingSettingsLogKeepDaysHint,
              keyboard: TextInputType.number,
              plain: true,
              onChanged: (v) => _set('log_keep_days', int.tryParse(v.trim())),
            ),
          ],
        ),
      DetailSection(
        title: l.findingSettingsFixTargets,
        children: [
          Text(l.findingSettingsFixTargetsHint, style: muted),
          const SizedBox(height: 12),
          for (final (name, label, days) in [
            ('critical', l.vulnSeverityCritical, s.fixDays.critical),
            ('high', l.vulnSeverityHigh, s.fixDays.high),
            ('medium', l.vulnSeverityMedium, s.fixDays.medium),
            ('low', l.vulnSeverityLow, s.fixDays.low),
          ]) ...[
            LabelledField(
              key: Key('settings-fix-$name'),
              controller: _field(name, '$days'),
              label: l.findingSettingsDaysFor(label),
              keyboard: TextInputType.number,
              plain: true,
              onChanged: (v) => _set('fix_days', {
                ...s.fixDays.toJson(),
                ...?_changed['fix_days'] as Map<String, Object?>?,
                name: int.tryParse(v.trim()),
              }),
            ),
            const SizedBox(height: 10),
          ],
        ],
      ),
      ChangeFailure(failure: failure, session: widget.session),
      const SizedBox(height: 16),
      if (_changed.isEmpty) _buttons(context),
    ];
  }
}
