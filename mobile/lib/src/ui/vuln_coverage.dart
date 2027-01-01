// How much of the hosts could be checked (api.md "Vulnerabilities"). An empty
// list of findings is good news only for a host that is covered, so whatever
// shows such a list shows this next to it.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import 'severity.dart';

String _status(L l, VulnCoverageStatus s) => switch (s) {
  VulnCoverageStatus.covered => l.vulnCovered,
  VulnCoverageStatus.partial => l.vulnPartlyCovered,
  // A status this build does not know is not a clean bill either.
  _ => l.vulnNotCovered,
};

String _reason(L l, VulnCoverageReason r, String os, String release) {
  final name = os.isEmpty ? '–' : os;
  final rel = release.isEmpty ? '–' : release;
  return switch (r) {
    VulnCoverageReason.notChecked => l.vulnReasonNotChecked,
    VulnCoverageReason.noPackages => l.vulnReasonNoPackages,
    VulnCoverageReason.unknownOs => l.vulnReasonUnknownOs,
    VulnCoverageReason.unsupportedOs => l.vulnReasonUnsupportedOs(name),
    VulnCoverageReason.noAdvisories => l.vulnReasonNoAdvisories(rel),
    VulnCoverageReason.incompleteFeed => l.vulnReasonIncompleteFeed(rel),
    VulnCoverageReason.oldAgent => l.vulnReasonOldAgent,
    _ => '',
  };
}

/// One host's. Nothing when it is covered in full, or when the server is older
/// than the question.
class HostCoverageNote extends StatelessWidget {
  const HostCoverageNote({super.key, required this.coverage});

  final VulnCoverage? coverage;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = coverage;
    final theme = Theme.of(context);
    if (c == null) return const SizedBox.shrink();
    final covered = c.status == VulnCoverageStatus.covered;
    if (covered && !(c.fixedOnly ?? false)) return const SizedBox.shrink();
    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Text(
        covered
            ? l.vulnFixedOnly(c.release)
            : '${_status(l, c.status)} ${_reason(l, c.reason, c.osName, c.release)}',
        key: const Key('vuln-coverage'),
        style: theme.textTheme.bodySmall?.copyWith(
          color: covered
              ? theme.colorScheme.onSurfaceVariant
              : severityTextColor(context, SeverityLevel.warning),
        ),
      ),
    );
  }
}

/// The organization's: how many hosts the list says nothing, or not
/// everything, about.
class CoverageSummaryNote extends StatelessWidget {
  const CoverageSummaryNote({super.key, required this.coverage});

  final VulnCoverageSummary? coverage;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = coverage;
    if (c == null || c.partial + c.notCovered == 0) {
      return const SizedBox.shrink();
    }
    final theme = Theme.of(context);
    final warning = theme.textTheme.bodySmall?.copyWith(
      color: severityTextColor(context, SeverityLevel.warning),
    );
    return Theme(
      data: theme.copyWith(dividerColor: Colors.transparent),
      child: ExpansionTile(
        key: const Key('vuln-coverage-summary'),
        tilePadding: EdgeInsets.zero,
        childrenPadding: const EdgeInsets.only(bottom: 8),
        expandedCrossAxisAlignment: CrossAxisAlignment.start,
        title: Text(
          l.vulnCoverageSummary(
            c.covered + c.partial + c.notCovered,
            c.notCovered,
            c.partial,
          ),
          style: warning,
        ),
        children: [
          for (final g in c.gaps)
            Padding(
              padding: const EdgeInsets.only(bottom: 6),
              child: Text(
                '${l.vulnCoverageHosts(g.hosts)} · '
                '${g.osName.isEmpty ? l.vulnUnnamedOs : g.osName} · '
                '${_status(l, g.status)} ${_reason(l, g.reason, g.osName, g.release)}',
                style: theme.textTheme.bodySmall,
              ),
            ),
        ],
      ),
    );
  }
}

/// What keeps an update from changing anything, null when nothing is known to.
String? blockedNote(L l, VulnBlocked? blocked, String? offered) =>
    switch (blocked) {
      VulnBlocked.held => l.vulnBlockedHeld,
      VulnBlocked.notOffered =>
        (offered ?? '').isEmpty
            ? l.vulnBlockedNotOffered
            : l.vulnBlockedNotOfferedVersion(offered!),
      VulnBlocked.othersFixed => l.vulnBlockedOthersFixed,
      VulnBlocked.dropped => l.vulnBlockedDropped,
      _ => null,
    };

/// Why a finding has no version to upgrade to, or null when it has one.
String? fixNote(L l, VulnFinding f) => switch (f.fixState) {
  VulnFindingFixState.subscription => l.vulnFixSubscription(
    f.subscription ?? '',
    f.subscriptionFix ?? '',
  ),
  VulnFindingFixState.wontFix => l.vulnFixWont,
  VulnFindingFixState.none => l.vulnFixNone,
  _ => null,
};
