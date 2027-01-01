// openlog-scanner on the phone: whether it is there, what it may look at and
// what it did last (docs/contracts/scanner.md, D-162, D-170). Setting one up
// is in scanner_setup_screen.dart; adding targets and switching scanning on
// stays on the web, because the server wants a browser session for that. What a scanner or a host wrote is drawn as text.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../security.dart';
import 'failure_text.dart';
import 'security_labels.dart';
import 'severity.dart';

String scanLabel(L l, SecurityScanName scan) => switch (scan) {
  SecurityScanName.openvas => l.securityScanOpenvas,
  SecurityScanName.nuclei => l.securityScanNuclei,
  SecurityScanName.domain => l.securityScanDomain,
  SecurityScanName.trivy => l.securityScanTrivy,
  SecurityScanName.github => l.securityScanGithub,
  SecurityScanName.discovery => l.securityScanDiscovery,
  SecurityScanName.unknown => '?',
};

(String, SeverityLevel) scanOutcome(L l, String status) => switch (status) {
  'complete' => (l.securityScanComplete, SeverityLevel.good),
  'partial' => (l.securityScanPartial, SeverityLevel.warning),
  'failed' => (l.securityScanFailed, SeverityLevel.critical),
  _ => (l.securityScannerNeverRan, SeverityLevel.unknown),
};

class ScannerStatus extends StatelessWidget {
  const ScannerStatus({
    super.key,
    required this.controller,
    required this.baseUrl,
  });

  final SecurityScannerController controller;
  final String baseUrl;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: controller,
    builder: (context, _) {
      final l = L.of(context);
      final v = controller.value;
      if (controller.failure != null) {
        return FailureBanner(failure: controller.failure, baseUrl: baseUrl);
      }
      // An older server, or an installation that does not offer it: then there
      // is nothing to say about it.
      if (v == null || !v.scanner.available) return const SizedBox.shrink();
      return Column(
        key: const Key('scanner-status'),
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ..._scanners(context, l, v.scanner),
          const SizedBox(height: 12),
          Text(
            l.securityScannerTargets,
            style: Theme.of(context).textTheme.titleMedium,
          ),
          if (v.targets.isEmpty) Text(l.securityScannerNoTargets),
          for (final t in v.targets) _target(context, l, v.scanner, t),
          const SizedBox(height: 12),
          Text(
            l.securityScannerJobs,
            style: Theme.of(context).textTheme.titleMedium,
          ),
          if (v.jobs.isEmpty) Text(l.securityScannerNoJobs),
          for (final j in v.jobs) _job(context, l, j),
          if (controller.canShowMore)
            TextButton(
              key: const Key('scanner-more'),
              onPressed: controller.showMore,
              child: Text(l.securityScannerMore),
            ),
          const SizedBox(height: 16),
        ],
      );
    },
  );

  Widget _card(BuildContext context, Key key, List<Widget> children) => Card(
    key: key,
    margin: const EdgeInsets.symmetric(vertical: 5),
    child: Padding(
      padding: const EdgeInsets.all(14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: children,
      ),
    ),
  );

  List<Widget> _scanners(BuildContext context, L l, SecurityScanner s) {
    final theme = Theme.of(context);
    final settings = s.settings;
    final scanners = s.scanners ?? const [];
    return [
      Text(l.securityScannerTitle, style: theme.textTheme.titleMedium),
      if (settings != null)
        Text(
          settings.enabled
              ? l.securityScannerWindow(
                  settings.window.end,
                  settings.window.start,
                  settings.window.timezone,
                )
              : l.securityScannerOff,
          style: theme.textTheme.bodySmall,
        ),
      ..._options(context, l, s),
      if (scanners.isEmpty) Text(l.securityScannerNone),
      for (final c in scanners)
        _card(context, Key('scanner-${c.instance}'), [
          Text(
            '${c.instance} ${c.version}'.trim(),
            style: theme.textTheme.titleSmall,
          ),
          const SizedBox(height: 6),
          Wrap(
            spacing: 6,
            runSpacing: 4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              if (c.keyRevoked ?? false)
                Tag(
                  label: l.securityScannerRevoked,
                  level: SeverityLevel.critical,
                )
              else if (scannerIsAway(c.lastSeenAt))
                Tag(label: l.securityScannerAway, level: SeverityLevel.critical)
              else if ((c.enrolled ?? false) && c.engines.isEmpty)
                Tag(label: l.securityScannerStarting)
              else if (c.state.isNotEmpty)
                Tag(
                  label: l.securityScannerPaused,
                  level: SeverityLevel.warning,
                )
              else
                Tag(label: l.securityScannerReady, level: SeverityLevel.good),
              Text(
                securityMoment(c.lastSeenAt),
                style: theme.textTheme.bodySmall,
              ),
            ],
          ),
          if (c.state.isNotEmpty)
            Text(c.state, style: theme.textTheme.bodySmall),
          if (c.keyRevoked ?? false)
            Text(
              l.securityScannerRevokedHint,
              style: theme.textTheme.bodySmall,
            ),
          if (c.environment?.isNotEmpty ?? false)
            Text(
              l.securityScannerEnvironment(
                [
                  for (final e in c.environment!.entries)
                    e.value.isEmpty ? e.key : '${e.key} = ${e.value}',
                ].join(', '),
              ),
              style: theme.textTheme.bodySmall,
            ),
          if (c.engines.any((e) => !e.ready))
            Text(
              l.securityScannerNotReady(
                c.engines.where((e) => !e.ready).map((e) => e.name).join(', '),
              ),
              style: theme.textTheme.bodySmall?.copyWith(
                color: theme.colorScheme.error,
              ),
            ),
        ]),
    ];
  }

  /// What was chosen in the web console; nothing on an older server.
  List<Widget> _options(BuildContext context, L l, SecurityScanner s) {
    final theme = Theme.of(context);
    final style = theme.textTheme.bodySmall;
    final github = s.options?.github;
    final off = s.options?.disabledScans ?? const <SecurityScanName>[];
    final pending = s.pendingCode;
    return [
      if (off.isNotEmpty)
        Text(
          l.securityScannerScansOff(off.map((x) => scanLabel(l, x)).join(', ')),
          style: style,
        ),
      if (s.options?.nucleiUpdates == false)
        Text(l.securityScannerTemplatesOff, style: style),
      if (github != null && github.tokenUnreadable)
        Text(
          l.securityScannerTokenUnreadable,
          style: style?.copyWith(color: theme.colorScheme.error),
        )
      else if (github != null && github.tokenSet)
        Text(l.securityScannerToken(github.tokenSetByEmail), style: style),
      if (pending != null)
        Text(
          l.securityScannerPending(securityMoment(pending.expiresAt)),
          style: style,
        ),
    ];
  }

  Widget _target(
    BuildContext context,
    L l,
    SecurityScanner scanner,
    SecurityScanTarget t,
  ) {
    final theme = Theme.of(context);
    final unproven = t.kind == SecurityScanKind.domain && t.verifiedAt == null;
    return _card(context, Key('scan-target-${t.id}'), [
      Text(t.name.isEmpty ? t.ref : t.name, style: theme.textTheme.titleSmall),
      if (t.address.isNotEmpty)
        Text(t.address, style: theme.textTheme.bodySmall),
      const SizedBox(height: 6),
      Wrap(
        spacing: 6,
        runSpacing: 4,
        children: [
          if (!t.enabled) Tag(label: l.securityScannerTargetOff),
          if (unproven)
            Tag(label: l.securityScannerUnproven, level: SeverityLevel.warning),
        ],
      ),
      for (final s in t.scans)
        Padding(
          padding: const EdgeInsets.only(top: 6),
          child: Wrap(
            spacing: 6,
            runSpacing: 4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(scanLabel(l, s.scan), style: theme.textTheme.bodySmall),
              Tag(
                label: scanOutcome(l, s.lastStatus.wire).$1,
                level: scanOutcome(l, s.lastStatus.wire).$2,
              ),
              if (t.enabled &&
                  !unproven &&
                  scanHasNoEngine(s.scan.wire, scanner))
                Text(
                  l.securityScannerNoEngine,
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: theme.colorScheme.error,
                  ),
                ),
            ],
          ),
        ),
    ]);
  }

  Widget _job(BuildContext context, L l, SecurityScanJob j) {
    final theme = Theme.of(context);
    final running = j.status == SecurityScanJobStatus.running;
    final (label, level) = running
        ? (l.securityScannerRunning(j.progress), SeverityLevel.unknown)
        : scanOutcome(l, j.status.wire);
    final why = j.error.isNotEmpty ? j.error : j.phase;
    return _card(context, Key('scan-job-${j.id}'), [
      Text(j.name.isEmpty ? j.ref : j.name, style: theme.textTheme.titleSmall),
      Text(
        '${scanLabel(l, j.scan)} · ${securityMoment(j.startedAt)}',
        style: theme.textTheme.bodySmall,
      ),
      const SizedBox(height: 6),
      Wrap(
        spacing: 6,
        runSpacing: 4,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          Tag(label: label, level: level),
          Text(
            l.securityScannerFindings(j.findings),
            style: theme.textTheme.bodySmall,
          ),
        ],
      ),
      if (why.isNotEmpty) Text(why, style: theme.textTheme.bodySmall),
      if (running && j.cancelReason.isNotEmpty)
        Text(l.securityScannerStopping, style: theme.textTheme.bodySmall),
      Wrap(
        children: [
          if (j.suppressed > 0)
            TextButton(
              key: Key('scan-suppressed-${j.id}'),
              onPressed: () => _suppressed(context, j.id),
              child: Text(l.securityScannerSuppressed(j.suppressed)),
            ),
          if (running && j.cancelReason.isEmpty)
            TextButton(
              key: Key('scan-stop-${j.id}'),
              onPressed: controller.stopping != null
                  ? null
                  : () => _stop(context, j.id),
              child: Text(l.securityScannerStop),
            ),
        ],
      ),
    ]);
  }

  Future<void> _stop(BuildContext context, String id) async {
    final l = L.of(context);
    final sure = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: Text(l.securityScannerStopTitle),
        content: Text(l.securityScannerStopBody),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: Text(l.cancel),
          ),
          FilledButton(
            key: const Key('scan-stop-confirm'),
            onPressed: () => Navigator.of(context).pop(true),
            child: Text(l.securityScannerStop),
          ),
        ],
      ),
    );
    if (sure == true) await controller.stop(id);
  }

  Future<void> _suppressed(BuildContext context, String id) =>
      showModalBottomSheet<void>(
        context: context,
        isScrollControlled: true,
        showDragHandle: true,
        builder: (context) => _SuppressedSheet(controller.suppressed(id)),
      );
}

class _SuppressedSheet extends StatelessWidget {
  const _SuppressedSheet(this.events);

  final Future<List<SecurityScanSuppressedEvent>> events;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    return SafeArea(
      child: FutureBuilder(
        future: events,
        builder: (context, snapshot) => ListView(
          shrinkWrap: true,
          padding: const EdgeInsets.fromLTRB(16, 0, 16, 24),
          children: [
            Text(
              l.securityScannerSuppressedHint,
              style: theme.textTheme.bodySmall,
            ),
            const SizedBox(height: 8),
            if (snapshot.hasError)
              Text(
                snapshot.error is ApiException
                    ? (snapshot.error! as ApiException).message
                    : l.securityNotLoaded,
              )
            else if (!snapshot.hasData)
              const Center(child: CircularProgressIndicator())
            else
              for (final e in snapshot.data!)
                Padding(
                  padding: const EdgeInsets.only(bottom: 10),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        '${securityMoment(e.at)} · ${e.sourceAddress}',
                        style: theme.textTheme.bodySmall,
                      ),
                      SelectableText(e.text),
                    ],
                  ),
                ),
          ],
        ),
      ),
    );
  }
}
