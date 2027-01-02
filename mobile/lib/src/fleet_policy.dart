// The update policy of the fleet as a form has it, with the server's rules
// (fleet.Policy.Normalize), as web/src/lib/fleet.ts checks them.
import 'api/schema.g.dart';

enum WavesProblem { empty, invalid, order, last }

/// "10, 50, 100" as numbers: each larger than the one before, the last 100.
(List<int>, WavesProblem?) parseWaves(String text) {
  final parts = [
    for (final p in text.split(RegExp(r'[\s,;→>]+')))
      if (p.isNotEmpty) p,
  ];
  if (parts.isEmpty) return (const [], WavesProblem.empty);
  final waves = [for (final p in parts) int.tryParse(p) ?? -1];
  if (waves.length > 20 || waves.any((w) => w < 1 || w > 100)) {
    return (waves, WavesProblem.invalid);
  }
  for (var i = 1; i < waves.length; i++) {
    if (waves[i] <= waves[i - 1]) return (waves, WavesProblem.order);
  }
  return (waves, waves.last == 100 ? null : WavesProblem.last);
}

enum WindowProblem { clock, equal }

WindowProblem? windowProblem(String start, String end) {
  final clock = RegExp(r'^([01]\d|2[0-3]):[0-5]\d$');
  if (!clock.hasMatch(start) || !(clock.hasMatch(end) || end == '24:00')) {
    return WindowProblem.clock;
  }
  return start == end ? WindowProblem.equal : null;
}

bool isFleetVersion(String v) => RegExp(
  r'^v?(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$',
).hasMatch(v.trim());

const fleetWeekdays = ['mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun'];

class FleetWindowDraft {
  FleetWindowDraft(this.days, this.start, this.end);

  final Set<String> days;
  String start;
  String end;

  WindowProblem? get problem => windowProblem(start, end);

  Map<String, Object?> toJson() => {
    'days': [
      for (final d in fleetWeekdays)
        if (days.contains(d)) d,
    ],
    'start': start,
    'end': end,
  };
}

class FleetPolicyDraft {
  FleetPolicyDraft.of(FleetPolicy p)
    : mode = p.mode.wire,
      channel = p.channel.wire,
      target = p.target.wire,
      pinned = p.pinnedVersion ?? '',
      waves = p.waves.join(', '),
      soak = '${p.waveSoakMinutes}',
      halt = _plain((p.haltFailureRate * 1000).round() / 10),
      windows = [
        for (final w in p.maintenanceWindows)
          FleetWindowDraft({for (final d in w.days) d.wire}, w.start, w.end),
      ],
      phpMode = p.phpAgent.mode.wire,
      phpVersion = p.phpAgent.version,
      phpReload = p.phpAgent.reload.wire,
      phpExclude = p.phpAgent.excludeBins.join('\n'),
      javaMode = p.javaAgent.mode.wire,
      javaVersion = p.javaAgent.version;

  static String _plain(double v) =>
      v == v.roundToDouble() ? '${v.round()}' : '$v';

  String mode;
  String channel;
  String target;
  String pinned;
  String waves;
  String soak;

  /// In percent.
  String halt;
  final List<FleetWindowDraft> windows;
  String phpMode;
  String phpVersion;
  String phpReload;
  String phpExclude;
  String javaMode;
  String javaVersion;

  double? get _halt => double.tryParse(halt.trim().replaceAll(',', '.'));
  List<String> get _exclude => [
    for (final line in phpExclude.split('\n'))
      if (line.trim().isNotEmpty) line.trim(),
  ];

  bool get pinnedWrong => target == 'pinned' && !isFleetVersion(pinned);
  WavesProblem? get wavesProblem => parseWaves(waves).$2;
  bool get soakWrong {
    final v = int.tryParse(soak.trim());
    return v == null || v < 0 || v > 43200;
  }

  bool get haltWrong {
    final v = _halt;
    return v == null || !(v >= 0 && v <= 100);
  }

  static bool _agentWrong(String v) =>
      v.trim() != 'agent' && !isFleetVersion(v);
  bool get phpVersionWrong => _agentWrong(phpVersion);
  bool get javaVersionWrong => _agentWrong(javaVersion);
  bool get excludeWrong => _exclude.length > 50;

  bool get valid =>
      !pinnedWrong &&
      wavesProblem == null &&
      !soakWrong &&
      !haltWrong &&
      windows.every((w) => w.problem == null) &&
      !phpVersionWrong &&
      !excludeWrong &&
      !javaVersionWrong;

  /// The whole policy: the server replaces what it has with this.
  Map<String, Object?> toJson() => {
    'mode': mode,
    'channel': channel,
    'target': target,
    'pinned_version': target == 'pinned' ? pinned.trim() : null,
    'waves': parseWaves(waves).$1,
    'wave_soak_minutes': int.tryParse(soak.trim()) ?? 0,
    'halt_failure_rate': (_halt ?? 0) / 100,
    'maintenance_windows': [for (final w in windows) w.toJson()],
    'php_agent': {
      'mode': phpMode,
      'version': phpVersion.trim(),
      'reload': phpReload,
      'exclude_bins': _exclude,
    },
    'java_agent': {'mode': javaMode, 'version': javaVersion.trim()},
  };
}
