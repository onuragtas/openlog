// The whole update policy of the fleet: which version, in which steps, when,
// and what the agents do about the PHP and Java agents.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../fleet_policy.dart';
import '../session.dart';
import 'form_parts.dart';
import 'list_scaffold.dart' show relativeTimeOf;
import 'step_up_sheet.dart';

class FleetPolicyScreen extends StatefulWidget {
  const FleetPolicyScreen({
    super.key,
    required this.session,
    required this.client,
    required this.policy,
  });

  final SessionController session;
  final OpenlogClient client;
  final FleetPolicy policy;

  @override
  State<FleetPolicyScreen> createState() => _FleetPolicyScreenState();
}

class _FleetPolicyScreenState extends State<FleetPolicyScreen>
    with Changes<FleetPolicyScreen> {
  late final _d = FleetPolicyDraft.of(widget.policy);
  late final String _before = _d.toJson().toString();
  final _fields = <String, TextEditingController>{};
  bool _left = false;

  @override
  void initState() {
    super.initState();
    _before; // before anything is changed
  }

  @override
  void dispose() {
    for (final c in _fields.values) {
      c.dispose();
    }
    super.dispose();
  }

  bool get _changed => !_left && _d.toJson().toString() != _before;

  Future<void> _save() async {
    final r = await run(() => widget.client.putFleetPolicy(_d.toJson()));
    if (r == null || !mounted) return;
    setState(() => _left = true);
    Navigator.of(context).pop(true);
  }

  Widget _field(
    String key,
    String label,
    String value,
    ValueChanged<String> set, {
    String? helper,
    String? error,
    String? hint,
    int lines = 1,
    TextInputType? keyboard,
  }) => LabelledField(
    key: Key('policy-$key'),
    controller: _fields.putIfAbsent(
      key,
      () => TextEditingController(text: value),
    ),
    label: label,
    helper: helper,
    error: error,
    hint: hint,
    lines: lines,
    plain: true,
    keyboard: keyboard,
    onChanged: (v) => setState(() => set(v)),
  );

  Widget _choice(
    String key,
    String label,
    String value,
    List<(String, String)> options,
    ValueChanged<String> set, {
    String? helper,
  }) => ChoiceField<String>(
    key: Key('policy-$key'),
    label: label,
    helper: helper,
    value: value,
    options: options,
    onChanged: (v) => setState(() => set(v)),
  );

  Widget _heading(String title, [String? about]) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      const Divider(),
      Text(title, style: Theme.of(context).textTheme.titleMedium),
      if (about != null) Text(about, style: mutedText(context)),
    ],
  );

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final p = widget.policy;
    final updated = p.updatedAt;
    return UnsavedGuard(
      changed: _changed,
      child: FormPage(
        title: l.fleetPolicy,
        failure: failure,
        baseUrl: widget.session.baseUrl ?? '',
        children: [
          Text(
            [
              l.fleetPolicyDescription,
              if (p.isDefault)
                l.fleetPolicyDefault
              else if (updated != null)
                '${l.fleetPolicyUpdatedBy(p.updatedByEmail)} '
                    '${relativeTimeOf(l, updated)}',
            ].join('\n'),
            style: mutedText(context),
          ),
          StepUpNote(session: widget.session),
          _choice(
            'mode',
            l.fleetPolicyMode,
            _d.mode,
            [
              ('off', l.fleetPolicyModesOff),
              ('notify', l.fleetPolicyModesNotify),
              ('auto', l.fleetPolicyModesAuto),
            ],
            (v) => _d.mode = v,
            helper: switch (_d.mode) {
              'off' => l.fleetPolicyModeHelpOff,
              'notify' => l.fleetPolicyModeHelpNotify,
              'auto' => l.fleetPolicyModeHelpAuto,
              _ => null,
            },
          ),
          _choice('channel', l.fleetPolicyChannel, _d.channel, [
            ('stable', l.fleetPolicyChannelsStable),
            ('beta', l.fleetPolicyChannelsBeta),
          ], (v) => _d.channel = v),
          _choice('target', l.fleetPolicyTarget, _d.target, [
            ('latest', l.fleetPolicyTargetsLatest),
            ('patch', l.fleetPolicyTargetsPatch),
            ('pinned', l.fleetPolicyTargetsPinned),
          ], (v) => _d.target = v),
          if (_d.target == 'pinned')
            _field(
              'pinned',
              l.fleetPolicyPinnedVersion,
              _d.pinned,
              (v) => _d.pinned = v,
              hint: '0.4.0',
              error: _d.pinnedWrong ? l.fleetPolicyPinnedError : null,
            ),
          _field(
            'waves',
            l.fleetPolicyWaves,
            _d.waves,
            (v) => _d.waves = v,
            helper: l.fleetPolicyWavesHelp,
            error: switch (_d.wavesProblem) {
              WavesProblem.empty => l.fleetPolicyWavesErrorsEmpty,
              WavesProblem.invalid => l.fleetPolicyWavesErrorsInvalid,
              WavesProblem.order => l.fleetPolicyWavesErrorsOrder,
              WavesProblem.last => l.fleetPolicyWavesErrorsLast,
              null => null,
            },
          ),
          _field(
            'soak',
            l.fleetPolicySoak,
            _d.soak,
            (v) => _d.soak = v,
            helper: l.fleetPolicySoakHelp,
            error: _d.soakWrong ? l.fleetPolicySoakError : null,
            keyboard: TextInputType.number,
          ),
          _field(
            'halt',
            l.fleetPolicyHaltRate,
            _d.halt,
            (v) => _d.halt = v,
            helper: l.fleetPolicyHaltRateHelp,
            error: _d.haltWrong ? l.fleetPolicyHaltRateError : null,
            keyboard: const TextInputType.numberWithOptions(decimal: true),
          ),
          _heading(l.fleetPolicyWindows, l.fleetPolicyWindowsHelp),
          for (final (i, w) in _d.windows.indexed) _window(l, i, w),
          Align(
            alignment: Alignment.centerLeft,
            child: OutlinedButton.icon(
              key: const Key('policy-window-add'),
              onPressed: () => setState(
                () => _d.windows.add(
                  FleetWindowDraft({'sat', 'sun'}, '02:00', '05:00'),
                ),
              ),
              icon: const Icon(Icons.add, size: 18),
              label: Text(l.fleetPolicyAddWindow),
            ),
          ),
          _heading(l.fleetPolicyPhpTitle, l.fleetPolicyPhpDescription),
          _choice(
            'php-mode',
            l.fleetPolicyPhpMode,
            _d.phpMode,
            [
              ('off', l.fleetPolicyPhpModesOff),
              ('manual', l.fleetPolicyPhpModesManual),
              ('auto', l.fleetPolicyPhpModesAuto),
            ],
            (v) => _d.phpMode = v,
            helper: switch (_d.phpMode) {
              'off' => l.fleetPolicyPhpModeHelpOff,
              'manual' => l.fleetPolicyPhpModeHelpManual,
              'auto' => l.fleetPolicyPhpModeHelpAuto,
              _ => null,
            },
          ),
          _field(
            'php-version',
            l.fleetPolicyPhpVersion,
            _d.phpVersion,
            (v) => _d.phpVersion = v,
            helper: l.fleetPolicyPhpVersionHelp,
            error: _d.phpVersionWrong ? l.fleetPolicyPhpVersionError : null,
          ),
          _choice('php-reload', l.fleetPolicyPhpReload, _d.phpReload, [
            ('none', l.fleetPolicyPhpReloadsNone),
            ('graceful', l.fleetPolicyPhpReloadsGraceful),
          ], (v) => _d.phpReload = v),
          _field(
            'php-exclude',
            l.fleetPolicyPhpExcludeBins,
            _d.phpExclude,
            (v) => _d.phpExclude = v,
            helper: l.fleetPolicyPhpExcludeBinsHelp,
            error: _d.excludeWrong ? l.fleetPolicyPhpExcludeBinsError : null,
            hint: '/usr/bin/php7.4',
            lines: 2,
          ),
          _heading(l.fleetPolicyJavaTitle, l.fleetPolicyJavaDescription),
          _choice(
            'java-mode',
            l.fleetPolicyJavaMode,
            _d.javaMode,
            [
              ('off', l.fleetPolicyJavaModesOff),
              ('manual', l.fleetPolicyJavaModesManual),
              ('auto', l.fleetPolicyJavaModesAuto),
            ],
            (v) => _d.javaMode = v,
            helper: switch (_d.javaMode) {
              'off' => l.fleetPolicyJavaModeHelpOff,
              'manual' => l.fleetPolicyJavaModeHelpManual,
              'auto' => l.fleetPolicyJavaModeHelpAuto,
              _ => null,
            },
          ),
          _field(
            'java-version',
            l.fleetPolicyJavaVersion,
            _d.javaVersion,
            (v) => _d.javaVersion = v,
            helper: l.fleetPolicyJavaVersionHelp,
            error: _d.javaVersionWrong ? l.fleetPolicyJavaVersionError : null,
          ),
          FormButtons(
            actionKey: const Key('policy-save'),
            action: l.fleetPolicySave,
            busy: busy,
            onAction: _changed && _d.valid && canStepUp(widget.session)
                ? _save
                : null,
            onCancel: () => Navigator.of(context).maybePop(),
          ),
        ],
      ),
    );
  }

  String _day(L l, String d) => switch (d) {
    'mon' => l.fleetPolicyWeekdaysMon,
    'tue' => l.fleetPolicyWeekdaysTue,
    'wed' => l.fleetPolicyWeekdaysWed,
    'thu' => l.fleetPolicyWeekdaysThu,
    'fri' => l.fleetPolicyWeekdaysFri,
    'sat' => l.fleetPolicyWeekdaysSat,
    _ => l.fleetPolicyWeekdaysSun,
  };

  Widget _time(
    String key,
    String label,
    String value,
    ValueChanged<String> set,
  ) => Expanded(
    child: ClockField(
      key: Key(key),
      label: label,
      value: value,
      onChanged: (v) => setState(() => set(v)),
    ),
  );

  Widget _window(L l, int i, FleetWindowDraft w) => Card(
    key: ObjectKey(w),
    child: Padding(
      padding: const EdgeInsets.all(12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(child: Text(l.fleetPolicyWindowLabel('${i + 1}'))),
              IconButton(
                key: Key('policy-window-remove-$i'),
                tooltip: l.fleetPolicyRemoveWindow('${i + 1}'),
                onPressed: () => setState(() => _d.windows.removeAt(i)),
                icon: const Icon(Icons.delete_outline, size: 20),
              ),
            ],
          ),
          Wrap(
            spacing: 6,
            children: [
              for (final d in fleetWeekdays)
                FilterChip(
                  key: Key('policy-window-$i-$d'),
                  label: Text(_day(l, d)),
                  selected: w.days.contains(d),
                  onSelected: (on) =>
                      setState(() => on ? w.days.add(d) : w.days.remove(d)),
                ),
            ],
          ),
          if (w.days.isEmpty)
            Text(l.fleetPolicyEveryDay, style: mutedText(context)),
          const SizedBox(height: 6),
          Row(
            children: [
              _time(
                'policy-window-$i-start',
                l.fleetPolicyStart,
                w.start,
                (v) => w.start = v,
              ),
              const SizedBox(width: 8),
              // A day ends at 24:00 here, which a clock cannot say.
              _time(
                'policy-window-$i-end',
                l.fleetPolicyEnd,
                w.end,
                (v) => w.end = v == '00:00' ? '24:00' : v,
              ),
            ],
          ),
          if (w.problem != null)
            Text(
              w.problem == WindowProblem.equal
                  ? l.fleetPolicyWindowErrorsEqual
                  : l.fleetPolicyWindowErrorsClock,
              style: TextStyle(color: Theme.of(context).colorScheme.error),
            ),
        ],
      ),
    ),
  );
}
