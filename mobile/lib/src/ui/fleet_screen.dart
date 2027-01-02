// The agent fleet: how far behind it is, what is rolling out, and which
// host is where.
//
// Everything the web's page does is here: the rollouts, the policy, the
// exceptions of single hosts, and host identity. What changes something asks
// first and is for admins; the server says so, and so does the screen.
import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../roles.dart';
import '../sections.dart';
import '../session.dart';
import 'failure_text.dart';
import 'fleet_host_screen.dart';
import 'fleet_labels.dart';
import 'fleet_policy_screen.dart';
import 'form_parts.dart';
import 'detail_scaffold.dart';
import 'host_identity_screen.dart';
import 'list_scaffold.dart';
import 'sections_screen.dart';
import 'severity.dart';
import 'step_up_sheet.dart';
import 'theme.dart';

class FleetBody extends StatelessWidget {
  const FleetBody({
    super.key,
    required this.session,
    required this.sections,
    required this.active,
  });

  final SessionController session;
  final Sections sections;
  final bool active;

  bool get _canManage =>
      can(session.me?.role, 'fleet.manage') && canStepUp(session);

  @override
  Widget build(BuildContext context) {
    final c = sections.fleet;

    return SectionBody<FleetHost>(
      session: session,
      controller: c,
      searchKey: 'fleet-search',
      active: active,
      emptyTitle: (l) => l.fleetEmpty,
      header: ListenableBuilder(
        listenable: c,
        builder: (context, _) {
          final s = c.summary;
          if (s == null) return const SizedBox.shrink();
          final canManage = _canManage;
          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              if (can(session.me?.role, 'fleet.manage'))
                StepUpNote(session: session),
              _Summary(summary: s),
              _Rollout(
                session: session,
                controller: c,
                summary: s,
                canManage: canManage,
              ),
              _Policy(session: session, controller: c, canManage: canManage),
              if (c.identity case final identity?)
                HostIdentityTile(
                  overview: identity,
                  onOpen: () => openHostIdentities(
                    context,
                    session: session,
                    client: c.client,
                  ),
                ),
              const SizedBox(height: 10),
              _Filters(controller: c, versions: s.versions),
              const SizedBox(height: 10),
            ],
          );
        },
      ),
      card: (context, host) => InkWell(
        onTap: () => Navigator.of(context).push(
          MaterialPageRoute<void>(
            builder: (_) => FleetHostScreen(
              session: session,
              controller: c,
              hostId: host.hostId,
              canManage: _canManage,
            ),
          ),
        ),
        child: _HostRow(host: host),
      ),
    );
  }
}

class _Summary extends StatelessWidget {
  const _Summary({required this.summary});

  final FleetSummary summary;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final latest = summary.latest.stable?.version ?? '';

    return Padding(
      padding: const EdgeInsets.only(bottom: 10),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: Stat(
                  label: l.fleetAgents,
                  value: '${summary.activeHosts}',
                ),
              ),
              Expanded(
                child: Stat(
                  label: l.fleetOutdated,
                  value: '${summary.outdated}',
                  color: summary.outdated > 0
                      ? severityTextColor(context, SeverityLevel.warning)
                      : null,
                ),
              ),
              Expanded(
                child: Stat(
                  label: l.fleetInProgress,
                  value: '${summary.inProgress}',
                ),
              ),
              Expanded(
                child: Stat(
                  label: l.fleetFailed,
                  value: '${summary.failed}',
                  color: summary.failed > 0
                      ? severityTextColor(context, SeverityLevel.critical)
                      : null,
                ),
              ),
            ],
          ),
          const SizedBox(height: 8),
          // Without a catalogue the server has nothing to compare against, so
          // "0 outdated" above would mean "unknown", not "all up to date".
          if (summary.catalog.status != FleetCatalogStatusStatus.ok)
            Text(
              l.fleetNoCatalog,
              style: theme.textTheme.bodySmall?.copyWith(
                color: severityTextColor(context, SeverityLevel.warning),
              ),
            )
          else if (latest.isNotEmpty)
            Text(l.fleetLatest(latest), style: muted),
          if (summary.updateAvailable && summary.policyMode == FleetMode.notify)
            Text(
              '${l.fleetSummaryUpdateAvailable('${summary.outdated}', summary.target?.version ?? '')} '
              '${l.fleetSummaryUpdateAvailableNotify}',
            ),
          ExpansionTile(
            key: const Key('fleet-summary-more'),
            tilePadding: EdgeInsets.zero,
            childrenPadding: const EdgeInsets.only(bottom: 12),
            expandedCrossAxisAlignment: CrossAxisAlignment.start,
            title: Text(
              '${l.fleetSummaryVersions} · ${l.fleetSummaryReleases}',
              style: theme.textTheme.titleSmall,
            ),
            children: _more(context, l, muted),
          ),
        ],
      ),
    );
  }

  /// What the web has in its cards beside the numbers above.
  List<Widget> _more(BuildContext context, L l, TextStyle? muted) {
    final s = summary;
    Widget release(String name, FleetReleaseInfo? r) => Row(
      children: [
        Expanded(child: Text('$name: ${r?.version ?? l.fleetSummaryNone}')),
        // http and https only, whatever the catalog has.
        if (Uri.tryParse(r?.notesUrl ?? '') case final url?
            when url.isScheme('https') || url.isScheme('http'))
          TextButton(
            onPressed: () =>
                launchUrl(url, mode: LaunchMode.externalApplication),
            child: Text(l.fleetSummaryNotes),
          ),
      ],
    );
    return [
      Text(
        l.fleetSummaryActive('${s.activeHosts}', '${s.totalHosts}'),
        style: muted,
      ),
      Text(l.fleetSummaryCapable(s.updateCapable), style: muted),
      if (s.notUpdateCapable.isNotEmpty)
        Text(
          '${l.fleetSummaryNotCapable}: ${[for (final r in s.notUpdateCapable) '${fleetInstallLabel(l, r.reason)} ${r.hosts}'].join(', ')}',
          style: muted,
        ),
      Text(
        '${l.fleetSummaryUnsupportedCount}: ${s.unsupported} · '
        '${l.fleetSummaryHeld}: ${s.held} · '
        '${l.fleetSummaryPinned}: ${s.pinned}',
        style: muted,
      ),
      const SizedBox(height: 8),
      for (final v in s.versions)
        Padding(
          padding: const EdgeInsets.symmetric(vertical: 2),
          child: Wrap(
            spacing: 8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(v.version),
              Text(l.fleetSummaryHostsCount(v.hosts), style: muted),
              if (v.latest)
                Tag(label: l.fleetSummaryLatest, level: SeverityLevel.good),
              if (!v.supported)
                Tag(label: l.fleetUnsupported, level: SeverityLevel.critical)
              else if (v.outdated)
                Tag(label: l.fleetSummaryOutdated),
            ],
          ),
        ),
      const SizedBox(height: 8),
      release(l.fleetSummaryStable, s.latest.stable),
      release(l.fleetSummaryBeta, s.latest.beta),
      Text(
        '${l.fleetSummaryTarget}: ${s.target?.version ?? (s.policyMode == FleetMode.off ? '–' : l.fleetSummaryTargetPatch)}',
      ),
      Text(
        '${l.fleetSummaryCatalog}: ${switch (s.catalog.status) {
          FleetCatalogStatusStatus.ok => l.fleetSummaryCatalogStatusOk,
          FleetCatalogStatusStatus.pending => l.fleetSummaryCatalogStatusPending,
          FleetCatalogStatusStatus.error => l.fleetSummaryCatalogStatusError,
          FleetCatalogStatusStatus.disabled => l.fleetSummaryCatalogStatusDisabled,
          _ => s.catalog.status.wire,
        }}',
      ),
      if (s.catalog.error.isNotEmpty)
        Text(
          s.catalog.error,
          style: TextStyle(color: Theme.of(context).colorScheme.error),
        ),
      if (s.oldestSupportedVersion.isNotEmpty)
        Text(
          l.fleetSummaryOldestSupported(s.oldestSupportedVersion),
          style: muted,
        ),
    ];
  }
}

/// The version and the state of the update, both filtered by the server.
class _Filters extends StatelessWidget {
  const _Filters({required this.controller, required this.versions});

  final FleetController controller;
  final List<FleetSummaryVersionsItem> versions;

  static const _states = [
    'idle',
    'downloading',
    'verifying',
    'staged',
    'restarting',
    'confirming',
    'succeeded',
    'failed',
    'rolled_back',
  ];

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = controller;
    return Column(
      children: [
        ChoiceField<String>(
          key: const Key('fleet-filter-version'),
          label: l.fleetHostsVersion,
          value: c.version,
          options: [
            ('', l.fleetHostsAllVersions),
            for (final v in versions)
              if (v.version.isNotEmpty) (v.version, v.version),
          ],
          onChanged: (v) {
            c.version = v;
            c.refresh();
          },
        ),
        const SizedBox(height: 10),
        ChoiceField<String>(
          key: const Key('fleet-filter-state'),
          label: l.fleetHostsState,
          value: c.updateState,
          options: [
            ('', l.fleetHostsAllStates),
            for (final s in _states) (s, _stateWord(l, s)),
          ],
          onChanged: (v) {
            c.updateState = v;
            c.refresh();
          },
        ),
      ],
    );
  }
}

class _HostRow extends StatelessWidget {
  const _HostRow({required this.host});

  final FleetHost host;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final updating =
        host.update.state.isNotEmpty && host.update.state != 'idle';

    return Padding(
      key: Key('fleet-${host.hostId}'),
      padding: const EdgeInsets.symmetric(vertical: 8, horizontal: 4),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  host.hostName.isEmpty ? host.hostId : host.hostName,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: theme.textTheme.bodyMedium,
                ),
              ),
              const SizedBox(width: 8),
              Text(
                host.agent.version,
                style: theme.textTheme.bodyMedium?.copyWith(
                  fontWeight: FontWeight.w600,
                  color: host.outdated
                      ? severityTextColor(context, SeverityLevel.warning)
                      : null,
                ),
              ),
            ],
          ),
          const SizedBox(height: 2),
          Wrap(
            spacing: 8,
            runSpacing: 4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text('${host.agent.os}/${host.agent.arch}', style: muted),
              Text(
                fleetInstallLabel(l, host.agent.installMethod),
                style: muted,
              ),
              if (!host.supported)
                Tag(label: l.fleetUnsupported, level: SeverityLevel.critical),
              Tag(
                label: fleetStatusLabel(l, host.status.wire),
                level: fleetStatusLevel(host.status.wire),
              ),
              if (host.override case final o?)
                Tag(
                  label: o.action == FleetOverrideAction.hold
                      ? l.fleetHostsHeld
                      : l.fleetHostsPinnedTo(o.version ?? ''),
                  level: SeverityLevel.warning,
                ),
              if (updating)
                Text(
                  l.fleetStatePrefix(_stateWord(l, host.update.state)),
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: host.update.state == 'failed'
                        ? severityTextColor(context, SeverityLevel.critical)
                        : theme.colorScheme.primary,
                  ),
                ),
              Text(relativeTimeOf(l, host.lastSyncAt), style: muted),
            ],
          ),
          if (host.update.error.isNotEmpty)
            Text(
              host.update.error,
              style: theme.textTheme.bodySmall?.copyWith(
                color: theme.colorScheme.error,
              ),
            ),
        ],
      ),
    );
  }
}

/// The nine states the contract names, in the person's language.
///
/// Anything else is shown as the server wrote it: the contract says unknown
/// values are passed through, which means a newer server can invent one, and
/// its own word beats this build's "unknown".
String _stateWord(L l, String state) => switch (state) {
  'idle' => l.fleetStateIdle,
  'downloading' => l.fleetStateDownloading,
  'verifying' => l.fleetStateVerifying,
  'staged' => l.fleetStateStaged,
  'restarting' => l.fleetStateRestarting,
  'confirming' => l.fleetStateConfirming,
  'succeeded' => l.fleetStateSucceeded,
  'failed' => l.fleetStateFailed,
  'rolled_back' => l.fleetStateRolledBack,
  _ => state,
};

/// What is rolling out right now: which wave, how it is going, and the
/// buttons that stop or finish it.
class _Rollout extends StatelessWidget {
  const _Rollout({
    required this.session,
    required this.controller,
    required this.summary,
    required this.canManage,
  });

  final SessionController session;
  final FleetController controller;
  final FleetSummary summary;
  final bool canManage;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final r = summary.currentRollout;
    final running = [for (final v in summary.versions) v.version];
    final candidates = rollbackCandidates(
      running,
      r?.toVersion ?? summary.target?.version,
    );

    return Padding(
      padding: const EdgeInsets.only(top: 10),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(l.fleetRollout, style: theme.textTheme.titleSmall),
          FailureBanner(
            failure: controller.failure,
            baseUrl: session.baseUrl ?? '',
          ),
          if (r == null)
            Text(
              l.fleetNoRollout,
              key: const Key('fleet-no-rollout'),
              style: muted,
            )
          else
            _RolloutDetails(rollout: r),
          if (canManage) ...[
            const SizedBox(height: 8),
            Wrap(
              spacing: 8,
              runSpacing: 4,
              children: [
                if (r != null && r.state == FleetRolloutState.active)
                  _Action(
                    actionKey: const Key('fleet-pause'),
                    label: l.fleetPause,
                    confirm: l.fleetConfirmPause,
                    busy: controller.acting,
                    onConfirm: () => controller.act(
                      () => controller.client.pauseRollout(r.id),
                    ),
                  ),
                if (r != null &&
                    r.state == FleetRolloutState.active &&
                    r.currentWave < r.waves.length - 1)
                  _Action(
                    actionKey: const Key('fleet-deploy-now'),
                    label: l.fleetDeployNow,
                    // The rest of the fleet at once, so it says so.
                    confirm: l.fleetConfirmDeployNow,
                    busy: controller.acting,
                    onConfirm: () => controller.act(
                      () => controller.client.deployRolloutNow(r.id),
                    ),
                  ),
                if (r != null &&
                    (r.state == FleetRolloutState.paused ||
                        r.state == FleetRolloutState.halted))
                  _Action(
                    actionKey: const Key('fleet-resume'),
                    label: l.fleetResume,
                    confirm: l.fleetConfirmResume,
                    busy: controller.acting,
                    onConfirm: () => controller.act(
                      () => controller.client.resumeRollout(r.id),
                    ),
                  ),
                if (candidates.isNotEmpty)
                  _Rollback(controller: controller, candidates: candidates),
              ],
            ),
          ],
          if (controller.rollouts.length > 1) ...[
            const SizedBox(height: 10),
            Text(l.fleetHistory, style: muted),
            for (final past in controller.rollouts.skip(1).take(5))
              Padding(
                key: Key('fleet-rollout-${past.id}'),
                padding: const EdgeInsets.symmetric(vertical: 3),
                child: Text(
                  '${_rolloutName(l, past)} · ${_stateLabel(l, past.state)} · '
                  '${relativeTimeOf(l, past.createdAt)}',
                  style: muted,
                ),
              ),
          ],
        ],
      ),
    );
  }
}

class _RolloutDetails extends StatelessWidget {
  const _RolloutDetails({required this.rollout});

  final FleetRollout rollout;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final r = rollout;
    final c = r.counters;
    final done = c.succeeded + c.failed + c.rolledBack;
    final total = done + c.pending;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            Expanded(
              child: Text(_rolloutName(l, r), style: theme.textTheme.bodyLarge),
            ),
            Tag(
              label: _stateLabel(l, r.state),
              level: switch (r.state) {
                FleetRolloutState.active => SeverityLevel.info,
                FleetRolloutState.paused => SeverityLevel.warning,
                FleetRolloutState.halted => SeverityLevel.critical,
                _ => SeverityLevel.unknown,
              },
            ),
          ],
        ),
        Text(
          // Which wave, and how big it is: a rollout at 10% of the fleet
          // is a different thing from the same rollout at 100%.
          l.fleetWave(r.currentWave + 1, r.waves.length, r.wavePercent),
          style: muted,
        ),
        if (r.stateReason.isNotEmpty)
          Text(
            r.stateReason,
            style: theme.textTheme.bodySmall?.copyWith(
              color: severityTextColor(context, SeverityLevel.warning),
            ),
          ),
        const SizedBox(height: 6),
        if (total > 0) ...[
          // Three shares, not one bar: with seven agents updated and one
          // failed, a bar that turns red says the rollout failed.
          ClipRRect(
            borderRadius: BorderRadius.circular(3),
            child: SizedBox(
              height: 6,
              child: Row(
                key: const Key('fleet-progress'),
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (c.succeeded > 0)
                    Expanded(
                      flex: c.succeeded,
                      child: ColoredBox(color: theme.colorScheme.primary),
                    ),
                  if (c.failed + c.rolledBack > 0)
                    Expanded(
                      flex: c.failed + c.rolledBack,
                      child: ColoredBox(
                        color: severityTextColor(
                          context,
                          SeverityLevel.critical,
                        ),
                      ),
                    ),
                  if (c.pending > 0)
                    Expanded(
                      flex: c.pending,
                      child: ColoredBox(
                        color: theme.colorScheme.surfaceContainerHighest,
                      ),
                    ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 4),
          Text(
            [
              l.fleetSucceeded(c.succeeded),
              if (c.failed + c.rolledBack > 0)
                l.fleetFailedCount(c.failed + c.rolledBack),
              l.fleetPending(c.pending),
              if (r.nextWaveAt != null)
                l.fleetNextWave(relativeTimeOf(l, r.nextWaveAt!)),
            ].join(' · '),
            style: muted,
          ),
        ],
      ],
    );
  }
}

/// Back to a version that runs somewhere, the newest of them unless another is
/// picked.
class _Rollback extends StatefulWidget {
  const _Rollback({required this.controller, required this.candidates});

  final FleetController controller;
  final List<String> candidates;

  @override
  State<_Rollback> createState() => _RollbackState();
}

class _RollbackState extends State<_Rollback> {
  String? _picked;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = widget.controller;
    final to = widget.candidates.contains(_picked)
        ? _picked!
        : widget.candidates.first;
    return Wrap(
      spacing: 8,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        if (widget.candidates.length > 1)
          DropdownButton<String>(
            key: const Key('fleet-rollback-version'),
            value: to,
            items: [
              for (final v in widget.candidates)
                DropdownMenuItem(value: v, child: Text(v)),
            ],
            onChanged: (v) => setState(() => _picked = v),
          ),
        _Action(
          key: ValueKey(to),
          actionKey: const Key('fleet-rollback'),
          label: l.fleetRollback(to),
          confirm: l.fleetConfirmRollback,
          destructive: true,
          busy: c.acting,
          onConfirm: () => c.act(() => c.client.rollbackFleet(to)),
        ),
      ],
    );
  }
}

/// How the fleet updates itself. The mode is a switch here, the rest a form of
/// its own.
class _Policy extends StatelessWidget {
  const _Policy({
    required this.session,
    required this.controller,
    required this.canManage,
  });

  final SessionController session;
  final FleetController controller;
  final bool canManage;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final p = controller.policy;
    if (p == null) return const SizedBox.shrink();

    return Padding(
      padding: const EdgeInsets.only(top: 14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(l.fleetPolicy, style: theme.textTheme.titleSmall),
          const SizedBox(height: 6),
          if (canManage)
            SegmentedButton<String>(
              key: const Key('fleet-mode'),
              showSelectedIcon: false,
              segments: [
                ButtonSegment(value: 'off', label: Text(l.fleetModeOff)),
                ButtonSegment(value: 'notify', label: Text(l.fleetModeNotify)),
                ButtonSegment(value: 'auto', label: Text(l.fleetModeAuto)),
              ],
              selected: {p.mode.wire},
              onSelectionChanged: controller.acting
                  ? null
                  : (set) => controller.setMode(set.first),
            )
          else
            Text(_modeLabel(l, p.mode), style: theme.textTheme.bodyMedium),
          const SizedBox(height: 6),
          Text(
            [
              p.channel.wire,
              p.pinnedVersion == null
                  ? p.target.wire
                  : l.fleetPinned(p.pinnedVersion!),
              l.fleetWaves(p.waves.join('%, ')),
              l.fleetSoak(p.waveSoakMinutes),
              l.fleetHalt((p.haltFailureRate * 100).round()),
            ].join(' · '),
            style: muted,
          ),
          if (p.maintenanceWindows.isNotEmpty)
            Text(l.fleetWindows(p.maintenanceWindows.length), style: muted),
          if (canManage)
            OutlinedButton(
              key: const Key('fleet-policy-edit'),
              onPressed: controller.acting
                  ? null
                  : () async {
                      final saved = await Navigator.of(context).push(
                        MaterialPageRoute<bool>(
                          builder: (_) => FleetPolicyScreen(
                            session: session,
                            client: controller.client,
                            policy: p,
                          ),
                        ),
                      );
                      if (saved ?? false) await controller.refresh();
                    },
              child: Text(l.fleetPolicyEdit),
            ),
        ],
      ),
    );
  }
}

/// A button that asks before it does something to the whole fleet.
class _Action extends StatefulWidget {
  const _Action({
    super.key,
    required this.actionKey,
    required this.label,
    required this.confirm,
    required this.busy,
    required this.onConfirm,
    this.destructive = false,
  });

  final Key actionKey;
  final String label;
  final String confirm;
  final bool busy;
  final bool destructive;
  final VoidCallback onConfirm;

  @override
  State<_Action> createState() => _ActionState();
}

class _ActionState extends State<_Action> {
  bool _asking = false;

  @override
  Widget build(BuildContext context) {
    final colors = colorsOf(context);
    if (!_asking) {
      return OutlinedButton(
        key: widget.actionKey,
        onPressed: widget.busy ? null : () => setState(() => _asking = true),
        child: Text(
          widget.label,
          style: widget.destructive
              ? TextStyle(color: colors.destructiveText)
              : null,
        ),
      );
    }
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        FilledButton(
          key: Key('${(widget.actionKey as ValueKey<String>).value}-confirm'),
          onPressed: widget.busy
              ? null
              : () {
                  setState(() => _asking = false);
                  widget.onConfirm();
                },
          child: Text(widget.confirm),
        ),
        TextButton(
          onPressed: () => setState(() => _asking = false),
          child: Text(L.of(context).cancel),
        ),
      ],
    );
  }
}

String _rolloutName(L l, FleetRollout r) {
  if (r.toVersion == null) return l.fleetRolloutPatch;
  return r.action == FleetRolloutAction.rollback
      ? l.fleetRolloutRollback(r.toVersion!)
      : l.fleetRolloutUpgrade(r.toVersion!);
}

String _stateLabel(L l, FleetRolloutState state) => switch (state) {
  FleetRolloutState.active => l.fleetRolloutActive,
  FleetRolloutState.paused => l.fleetRolloutPaused,
  FleetRolloutState.halted => l.fleetRolloutHalted,
  FleetRolloutState.completed => l.fleetRolloutCompleted,
  FleetRolloutState.superseded => l.fleetRolloutSuperseded,
  _ => state.wire,
};

String _modeLabel(L l, FleetMode mode) => switch (mode) {
  FleetMode.off => l.fleetModeOff,
  FleetMode.notify => l.fleetModeNotify,
  FleetMode.auto => l.fleetModeAuto,
  _ => mode.wire,
};
