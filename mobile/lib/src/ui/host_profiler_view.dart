// The whole-host profiler of a host (ebpf-profiler.md §8): its version, and why
// it is older than the infra agent that keeps it current. The web's twin is
// components/fleet/ProfilerPanel.tsx.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import 'severity.dart';

class HostProfilerView extends StatelessWidget {
  const HostProfilerView({
    super.key,
    required this.profiler,
    required this.agentVersion,
  });

  final FleetHostProfiler profiler;
  final String agentVersion;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final p = profiler;
    final failed = switch (p.update) {
      final u? when u.state == 'failed' || u.state == 'rolled_back' => u,
      _ => null,
    };

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Wrap(
          spacing: 8,
          runSpacing: 4,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            Text(
              p.version ?? l.profilerVersionUnknown,
              style: theme.textTheme.bodyMedium,
            ),
            if (p.active)
              Text(l.profilerRunning, style: muted)
            else
              Tag(label: l.profilerNotRunning, level: SeverityLevel.warning),
            if (p.behind)
              Tag(
                label: l.profilerBehind(agentVersion),
                level: SeverityLevel.warning,
              ),
          ],
        ),
        if (p.detail.isNotEmpty) Text(p.detail, style: muted),
        if (failed != null)
          Text(
            [
              failed.state == 'failed'
                  ? l.profilerFailed(failed.version)
                  : l.profilerRolledBack(failed.version),
              if (failed.error != p.detail) failed.error,
            ].join(' '),
            style: theme.textTheme.bodySmall?.copyWith(
              color: theme.colorScheme.error,
            ),
          ),
        if (p.behind && p.detail.isEmpty && failed == null)
          Text(l.profilerSoon, style: muted),
      ],
    );
  }
}
