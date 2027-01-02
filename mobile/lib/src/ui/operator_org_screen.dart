// One organization, as whoever operates the installation sees it: its state,
// plan, people and trail, never its data. Looking at the data takes the support
// access that an owner grants.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../operator.dart';
import '../session.dart';
import '../usage.dart';
import 'admin_edit_page.dart' show dateTimeText;
import 'detail_scaffold.dart';
import 'form_parts.dart';
import 'list_scaffold.dart' show relativeTimeOf;
import 'operator_screen.dart';
import 'org_admin_screen.dart';
import 'severity.dart';
import 'theme.dart';

class OperatorOrgScreen extends StatefulWidget {
  const OperatorOrgScreen({
    super.key,
    required this.session,
    required this.client,
    required this.orgId,
    required this.name,
    this.plans = const [],
  });

  final SessionController session;
  final OpenlogClient client;
  final String orgId;
  final String name;
  final List<Plan> plans;

  @override
  State<OperatorOrgScreen> createState() => _OperatorOrgScreenState();
}

class _OperatorOrgScreenState extends State<OperatorOrgScreen> {
  late final _c = OperatorOrgController(widget.client, widget.orgId);

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _c.refresh());
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  Future<void> _act(
    String title,
    Future<void> Function(String reason) send, {
    bool destructive = false,
    String? hint,
    List<Widget> Function(BuildContext, StateSetter)? fields,
  }) async {
    final messenger = ScaffoldMessenger.of(context);
    final l = L.of(context);
    final done = await askReason(
      context,
      session: widget.session,
      title: title,
      hint: hint,
      destructive: destructive,
      fields: fields,
      send: send,
    );
    if (!done || !mounted) return;
    messenger.showSnackBar(SnackBar(content: Text(l.operatorActionsDone)));
    await _c.refresh();
  }

  /// A plan to try, or more days for the one that is being tried.
  Future<void> _trial(OperatorOrgDetail d) async {
    final l = L.of(context);
    final running = trialRuns(d.lifecycle);
    final plans = [
      for (final p in widget.plans)
        if (p.trialDays > 0) p,
    ];
    String? plan;
    final days = TextEditingController(text: running ? '14' : '');
    await _act(
      running ? l.operatorActionsExtendTrial : l.operatorActionsTrial,
      (reason) {
        final n = int.tryParse(days.text.trim());
        return widget.client.setOrgTrial(
          widget.orgId,
          reason: reason,
          planId: running ? null : plan,
          days: n != null && n > 0 ? n : null,
        );
      },
      fields: (context, setState) => [
        if (!running) ...[
          if (plans.isEmpty)
            Text(l.operatorActionsNoTrialPlans, style: mutedText(context))
          else
            ChoiceField<String>(
              key: const Key('trial-plan'),
              label: l.operatorActionsTrialPlan,
              value: plan,
              options: [
                for (final p in plans)
                  (
                    p.id,
                    l.operatorActionsTrialPlanOption(
                      p.trialDays,
                      p.name.isEmpty ? p.id : p.name,
                    ),
                  ),
              ],
              onChanged: (v) => setState(() {
                plan = v;
                days.text = '${plans.firstWhere((p) => p.id == v).trialDays}';
              }),
            ),
          const SizedBox(height: 12),
        ],
        LabelledField(
          key: const Key('trial-days'),
          controller: days,
          label: l.operatorActionsTrialDays,
          hint: running ? null : l.operatorActionsTrialDaysDefault,
          keyboard: TextInputType.number,
          plain: true,
        ),
        const SizedBox(height: 12),
      ],
    );
  }

  Future<void> _support() async {
    final l = L.of(context);
    SupportSession? view; // kept for another try when only looking failed
    await askReason(
      context,
      session: widget.session,
      title: l.operatorActionsSupport,
      hint: l.operatorSupportHint,
      send: (reason) async {
        final started = view ??= await widget.client.startSupportSession(
          widget.orgId,
          reason,
        );
        // Closes every page above the app's first one (main.dart).
        await widget.session.enterSupport(started);
      },
    );
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailScreen<OperatorOrgDetail>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      title: _c.value?.organization.name ?? widget.name,
      subtitle: _c.value?.organization.tenantId,
      builder: _content,
    ),
  );

  List<Widget> _content(BuildContext context, OperatorOrgDetail d) {
    final l = L.of(context);
    final o = d.organization;
    String ago(DateTime? at) => at == null ? '–' : relativeTimeOf(l, at);
    return [
      Align(
        alignment: Alignment.centerLeft,
        child: OperatorStateTag(state: o.state.wire),
      ),
      _actions(context, d),
      DetailSection(
        title: l.operatorDetailOverview,
        children: [
          KeyValue(
            name: l.operatorDetailTenant,
            value: '${o.tenantId} · ${o.id}',
          ),
          KeyValue(
            name: l.operatorDetailCreated,
            value: dateTimeText(context, o.createdAt),
          ),
          KeyValue(
            name: l.operatorDetailPlan,
            value: o.planAssigned
                ? o.planId
                : '${o.planId} (${l.usagePlanDefault})',
          ),
          if (o.suspendedAt case final at?)
            KeyValue(
              name: l.operatorStatesSuspended,
              value: '${dateTimeText(context, at)} · ${o.suspendReason}',
            ),
          if (o.trialEndsAt case final at?)
            KeyValue(
              name: l.operatorDetailTrialEnds,
              value: '${o.trialPlanId} · ${dateTimeText(context, at)}',
            ),
          KeyValue(
            name: l.operatorDetailSupportAccess,
            value: o.supportAccessUntil == null
                ? '–'
                : [
                    dateTimeText(context, o.supportAccessUntil!),
                    if (o.supportAccessGrantedBy.isNotEmpty)
                      '(${o.supportAccessGrantedBy})',
                  ].join(' '),
          ),
          KeyValue(
            name: l.operatorDetailLastIngest,
            value: ago(o.keys.lastIngestAt),
          ),
          KeyValue(
            name: l.operatorDetailKeys,
            value: l.operatorDetailKeysValue(
              o.keys.licenseKeysActive,
              o.keys.licenseKeysRevoked,
              o.keys.apiKeysActive,
              o.keys.scimTokensActive,
            ),
          ),
          KeyValue(
            name: l.operatorDetailDomains,
            value: '${o.verifiedDomains}',
          ),
          KeyValue(
            name: l.operatorDetailInvitations,
            value: '${o.pendingInvitations}',
          ),
        ],
      ),
      DetailSection(
        title: l.operatorDetailQuota,
        children: [
          if (d.quota == null)
            Text(l.operatorDetailNoQuota, style: mutedText(context))
          else
            for (final m in d.quota!.metrics) _meter(context, l, m),
          if (!d.usage.available)
            Text(l.operatorDetailUsageUnavailable, style: mutedText(context))
          else if (d.usage.days.isNotEmpty) ...[
            const SizedBox(height: 8),
            Text(l.operatorDetailUsage, style: mutedText(context)),
            const SizedBox(height: 4),
            _bars(context, d.usage.days),
          ],
        ],
      ),
      OrgAdminSections(
        session: widget.session,
        client: widget.client,
        orgId: o.id,
        tenantId: o.tenantId,
        name: o.name,
        seen: d,
        onChanged: _c.refresh,
      ),
      DetailSection(
        title: l.operatorDetailMembers,
        children: [
          for (final m in o.memberList)
            Padding(
              padding: const EdgeInsets.only(bottom: 8),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(m.email),
                  Wrap(
                    spacing: 6,
                    runSpacing: 4,
                    crossAxisAlignment: WrapCrossAlignment.center,
                    children: [
                      Tag(
                        label: switch (m.role) {
                          OperatorMemberRole.owner => l.roleOwner,
                          OperatorMemberRole.admin => l.roleAdmin,
                          OperatorMemberRole.member => l.roleMember,
                          _ => l.roleViewer,
                        },
                      ),
                      if (!m.emailVerified)
                        Tag(
                          label: l.operatorDetailUnverified,
                          level: SeverityLevel.warning,
                        ),
                      if (m.disabled) Tag(label: l.operatorDetailDisabled),
                      Text(ago(m.lastLoginAt), style: mutedText(context)),
                    ],
                  ),
                ],
              ),
            ),
        ],
      ),
      DetailSection(
        title: l.operatorDetailSso,
        children: [
          if (o.ssoConnections.isEmpty)
            Text(l.operatorDetailNoSso, style: mutedText(context)),
          for (final c in o.ssoConnections)
            Padding(
              padding: const EdgeInsets.only(bottom: 8),
              child: Wrap(
                spacing: 6,
                runSpacing: 4,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  Text(c.name.isEmpty ? c.protocol.wire.toUpperCase() : c.name),
                  Tag(label: c.protocol.wire),
                  if (c.enabled)
                    Tag(
                      label: l.operatorDetailSsoEnabled,
                      level: SeverityLevel.good,
                    ),
                  if (c.enforce)
                    Tag(
                      label: l.operatorDetailSsoEnforced,
                      level: SeverityLevel.warning,
                    ),
                  if (c.jitEnabled) Tag(label: l.operatorDetailSsoJit),
                ],
              ),
            ),
        ],
      ),
      DetailSection(
        title: l.operatorDetailSupportSessions,
        children: [
          if (o.supportSessions.isEmpty)
            Text(l.operatorDetailNoSupportSessions, style: mutedText(context)),
          for (final s in o.supportSessions)
            Padding(
              padding: const EdgeInsets.only(bottom: 6),
              child: Text(
                '${s.operatorEmail} · ${dateTimeText(context, s.startedAt)} · ${s.reason}',
              ),
            ),
        ],
      ),
      if (o.flags.isNotEmpty)
        DetailSection(
          title: l.operatorDetailFlags,
          children: [
            for (final f in o.flags)
              FlagCard(
                flag: f,
                session: widget.session,
                client: widget.client,
                onChanged: _c.refresh,
              ),
          ],
        ),
      DetailSection(
        title: l.operatorDetailAudit,
        children: [
          for (final e in d.audit)
            Padding(
              padding: const EdgeInsets.only(bottom: 8),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    e.action,
                    style: mono(Theme.of(context).textTheme.bodySmall),
                  ),
                  Text(
                    '${e.actorEmail} · ${dateTimeText(context, e.createdAt)}',
                    style: mutedText(context),
                  ),
                ],
              ),
            ),
        ],
      ),
    ];
  }

  Widget _actions(BuildContext context, OperatorOrgDetail d) {
    final l = L.of(context);
    final c = widget.client;
    final id = widget.orgId;
    final o = d.organization;
    final supported = o.supportAccessUntil?.isAfter(DateTime.now()) ?? false;
    final scanner = d.lifecycle.scannerAllowed;
    final reviewer = d.lifecycle.reviewerAllowed;
    Widget action(
      String key,
      String label,
      VoidCallback? onPressed, {
      bool destructive = false,
    }) => OutlinedButton(
      key: Key('operator-$key'),
      style: destructive
          ? OutlinedButton.styleFrom(
              foregroundColor: Theme.of(context).colorScheme.error,
            )
          : null,
      onPressed: onPressed,
      child: Text(label),
    );
    return DetailSection(
      title: l.operatorActionsTitle,
      children: [
        Wrap(
          spacing: 8,
          runSpacing: 4,
          children: [
            if (o.state == OperatorOrgDetailOrganizationState.suspended)
              action(
                'unsuspend',
                l.operatorActionsUnsuspend,
                () => _act(
                  l.operatorActionsUnsuspend,
                  (r) => c.unsuspendOrg(id, r),
                ),
              )
            else
              action(
                'suspend',
                l.operatorActionsSuspend,
                () => _act(
                  l.operatorActionsSuspend,
                  (r) => c.suspendOrg(id, r),
                  hint: l.operatorSuspendHint,
                  destructive: true,
                ),
                destructive: true,
              ),
            action(
              'trial',
              trialRuns(d.lifecycle)
                  ? l.operatorActionsExtendTrial
                  : l.operatorActionsTrial,
              () => _trial(d),
            ),
            action(
              'reset-notifications',
              l.operatorActionsResetNotifications,
              () => _act(
                l.operatorActionsResetNotifications,
                (r) => c.resetOrgQuotaNotifications(id, r),
              ),
            ),
            action(
              'force-logout',
              l.operatorActionsForceLogout,
              () => _act(
                l.operatorActionsForceLogout,
                (r) => c.forceOrgLogout(id, r),
                hint: l.operatorForceLogoutHint,
                destructive: true,
              ),
              destructive: true,
            ),
            action(
              'resend-verification',
              l.operatorActionsResendVerification,
              () => _act(
                l.operatorActionsResendVerification,
                (r) => c.resendOrgVerification(id, r),
              ),
            ),
            // Missing from an older server.
            if (scanner != null)
              action(
                'scanner',
                scanner
                    ? l.operatorActionsDenyScanner
                    : l.operatorActionsAllowScanner,
                () => _act(
                  scanner
                      ? l.operatorActionsDenyScanner
                      : l.operatorActionsAllowScanner,
                  (r) =>
                      c.setOrgScannerAllowed(id, allowed: !scanner, reason: r),
                  hint: scanner ? null : l.operatorActionsAllowScannerHint,
                ),
              ),
            if (reviewer != null)
              action(
                'reviewer',
                reviewer
                    ? l.operatorActionsDenyReviewer
                    : l.operatorActionsAllowReviewer,
                () => _act(
                  reviewer
                      ? l.operatorActionsDenyReviewer
                      : l.operatorActionsAllowReviewer,
                  (r) => c.setOrgReviewerAllowed(
                    id,
                    allowed: !reviewer,
                    reason: r,
                  ),
                  hint: reviewer ? null : l.operatorActionsAllowReviewerHint,
                ),
              ),
            action(
              'support',
              l.operatorActionsSupport,
              supported ? _support : null,
            ),
          ],
        ),
        if (!supported)
          Padding(
            padding: const EdgeInsets.only(top: 6),
            child: Text(
              l.operatorActionsSupportUnavailable,
              style: mutedText(context),
            ),
          ),
      ],
    );
  }

  Widget _meter(BuildContext context, L l, QuotaMetric m) {
    final name = switch (m.metric) {
      QuotaMetricMetric.ingestBytes => l.usageIngest,
      QuotaMetricMetric.hosts => l.usageHosts,
      QuotaMetricMetric.users => l.usageUsers,
      _ => m.metric.wire,
    };
    return Padding(
      padding: const EdgeInsets.only(bottom: 10),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            alignment: WrapAlignment.spaceBetween,
            spacing: 8,
            children: [Text(name), Text(quotaValue(m))],
          ),
          const SizedBox(height: 4),
          LinearProgressIndicator(
            value: (m.percent / 100).clamp(0, 1),
            color: switch (m.level) {
              QuotaLevel.exceeded => severityTextColor(
                context,
                SeverityLevel.critical,
              ),
              QuotaLevel.warning => severityTextColor(
                context,
                SeverityLevel.warning,
              ),
              _ => null,
            },
          ),
        ],
      ),
    );
  }

  /// A column a day, read out as its day and its bytes.
  Widget _bars(BuildContext context, List<UsageDay> days) {
    final most = days.fold<double>(
      1,
      (a, d) => d.ingestBytes > a ? d.ingestBytes : a,
    );
    return SizedBox(
      height: 72,
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.end,
        children: [
          for (final d in days)
            Expanded(
              child: Semantics(
                label: '${d.day}: ${formatBytes(d.ingestBytes)}',
                child: Tooltip(
                  message: '${d.day}: ${formatBytes(d.ingestBytes)}',
                  triggerMode: TooltipTriggerMode.tap,
                  child: Container(
                    margin: const EdgeInsets.symmetric(horizontal: 1),
                    height: 2 + 70 * d.ingestBytes / most,
                    color: Theme.of(context).colorScheme.primary,
                  ),
                ),
              ),
            ),
        ],
      ),
    );
  }
}
