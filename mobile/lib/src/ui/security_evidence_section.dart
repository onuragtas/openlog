// What a host looked like when its sensor saw something critical. Written by a
// machine that may be in somebody else's hands, so it is only shown as text.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../security_sensor.dart';
import 'detail_scaffold.dart';
import 'security_labels.dart';
import 'theme.dart';

class HostEvidenceSection extends StatefulWidget {
  const HostEvidenceSection({super.key, required this.controller});

  /// The screen's own: every read is audited, so scrolling must not ask again.
  final HostEvidenceController controller;

  @override
  State<HostEvidenceSection> createState() => _HostEvidenceSectionState();
}

class _HostEvidenceSectionState extends State<HostEvidenceSection> {
  HostEvidenceController get _c => widget.controller;

  @override
  void initState() {
    super.initState();
    if (!_c.loaded && !_c.loadingFirst) {
      WidgetsBinding.instance.addPostFrameCallback((_) => _c.refresh());
    }
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) {
      final packages = _c.value ?? const [];
      // Most findings have none, and an older server knows none.
      if (packages.isEmpty) return const SizedBox.shrink();
      final l = L.of(context);
      final theme = Theme.of(context);
      final muted = theme.textTheme.bodySmall?.copyWith(
        color: theme.colorScheme.onSurfaceVariant,
      );
      return DetailSection(
        key: const Key('finding-host-evidence'),
        title: l.evidenceTitle,
        children: [
          Text(l.evidenceHint, style: muted),
          for (final p in packages) ...[
            const SizedBox(height: 8),
            Text(
              [
                securityMoment(p.at),
                evidenceTriggerLabel(l, p.trigger),
                if ((p.program ?? '').isNotEmpty) p.program!,
              ].join(' · '),
            ),
            for (final s in p.sections)
              ExpansionTile(
                key: Key('evidence-${s.name}'),
                tilePadding: EdgeInsets.zero,
                expandedCrossAxisAlignment: CrossAxisAlignment.start,
                title: Text(
                  '${evidenceSectionLabel(l, s.name)} (${s.lines.length})',
                ),
                children: [
                  SingleChildScrollView(
                    scrollDirection: Axis.horizontal,
                    child: SelectableText(
                      s.lines.join('\n'),
                      style: mono(theme.textTheme.bodySmall),
                    ),
                  ),
                ],
              ),
            if (p.truncated ?? false) Text(l.evidenceTruncated, style: muted),
          ],
        ],
      );
    },
  );
}
