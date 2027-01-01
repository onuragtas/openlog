// What decides how soon a finding should be fixed (api.md "Vulnerabilities").
// The order itself is the server's.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import 'list_scaffold.dart' show relativeTimeOf;
import 'severity.dart';

/// The three answers in words. "Unknown" is said as such and never reads like
/// "no"; a server older than them sends none and nothing is shown.
List<Widget> priorityTags(
  L l, {
  required VulnAnswer? exploited,
  required bool? ransomware,
  required VulnAnswer? running,
  required VulnAnswer? exposed,
}) {
  if (exploited == null || running == null || exposed == null) return const [];
  Tag tag(VulnAnswer a, SeverityLevel yes, String y, String n, String u) =>
      switch (a) {
        VulnAnswer.yes => Tag(label: y, level: yes),
        VulnAnswer.no => Tag(label: n),
        _ => Tag(label: u),
      };
  return [
    tag(
      exploited,
      SeverityLevel.critical,
      l.vulnExploitedYes,
      l.vulnExploitedNo,
      l.vulnExploitedUnknown,
    ),
    if (ransomware ?? false)
      Tag(label: l.vulnRansomware, level: SeverityLevel.critical),
    tag(
      running,
      SeverityLevel.warning,
      l.vulnRunningYes,
      l.vulnRunningNo,
      l.vulnRunningUnknown,
    ),
    tag(
      exposed,
      SeverityLevel.warning,
      l.vulnExposedYes,
      l.vulnExposedNo,
      l.vulnExposedUnknown,
    ),
  ];
}

/// Whether the flaw is exploited, alone: a library has no port.
Tag exploitedTag(L l, VulnAnswer a) => switch (a) {
  VulnAnswer.yes => Tag(
    label: l.vulnExploitedYes,
    level: SeverityLevel.critical,
  ),
  VulnAnswer.no => Tag(label: l.vulnExploitedNo),
  _ => Tag(label: l.vulnExploitedUnknown),
};

/// Why the list is in this order.
class PriorityHint extends StatelessWidget {
  const PriorityHint({super.key});

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Text(
        L.of(context).vulnPriorityHint,
        style: theme.textTheme.bodySmall?.copyWith(
          color: theme.colorScheme.onSurfaceVariant,
        ),
      ),
    );
  }
}

/// How fresh the KEV and EPSS feeds are. "Not known exploited" means little
/// when nobody has asked.
class VulnFeedLines extends StatelessWidget {
  const VulnFeedLines({super.key, required this.feeds});

  final List<VulnCatalogStatusFeedsItem> feeds;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    return Column(
      key: const Key('vuln-feeds'),
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (final (source, name) in [
          ('kev', l.vulnFeedKev),
          ('epss', l.vulnFeedEpss),
        ])
          () {
            final feed = feeds
                .where((f) => f.source.wire == source)
                .firstOrNull;
            final at = feed?.succeededAt;
            final failed = feed != null && feed.error.isNotEmpty;
            return Text(
              [
                at == null
                    ? l.vulnFeedNever(name)
                    : l.vulnFeedSynced(
                        name,
                        feed!.count,
                        relativeTimeOf(l, at),
                      ),
                if (failed) l.vulnFeedFailed(feed.error),
              ].join(' · '),
              style: theme.textTheme.bodySmall?.copyWith(
                color: failed
                    ? severityTextColor(context, SeverityLevel.warning)
                    : theme.colorScheme.onSurfaceVariant,
              ),
            );
          }(),
      ],
    );
  }
}
