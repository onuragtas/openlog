// The security report (docs/contracts/security.md §17, D-195): the sections and
// numbers of the page the web console prints. The PDF is made there, because the
// browser is what prints.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../percent.dart';
import '../rule_text.dart';
import '../security_operations.dart';
import 'detail_scaffold.dart';
import 'form_parts.dart';
import 'security_attacks_screen.dart';
import 'security_labels.dart';
import 'security_operations_labels.dart';
import 'security_section.dart';
import 'severity.dart';

const _severities = ['critical', 'high', 'medium', 'low', 'info'];

/// How long a fix took, in the one unit that says enough: "40 minutes", "26
/// hours", "2.5 days". The same as in the web console.
String formatFixTime(L l, int? seconds) {
  const day = 86400;
  if (seconds == null) return '–';
  if (seconds < 3600) {
    final minutes = (seconds / 60).round();
    return l.securityReportMinutes(minutes < 1 ? 1 : minutes);
  }
  if (seconds < 2 * day && seconds % day != 0) {
    return l.securityReportHours((seconds / 3600).round());
  }
  var text = (seconds / day).toStringAsFixed(1);
  if (text.endsWith('.0')) text = text.substring(0, text.length - 2);
  if (text == '1') return l.securityReportOneDay;
  return l.securityReportDays(
    l.localeName == 'tr' ? text.replaceAll('.', ',') : text,
  );
}

String _periodLabel(L l, int days) => switch (days) {
  30 => l.securityReportPeriodsD30,
  90 => l.securityReportPeriodsD90,
  _ => l.securityReportPeriodsD365,
};

class SecurityReportBody extends SecurityTabBody {
  const SecurityReportBody({
    super.key,
    required super.session,
    required super.sections,
    required super.active,
    this.openLink = openInBrowser,
  });

  final Future<bool> Function(Uri) openLink;

  @override
  State<SecurityReportBody> createState() => _SecurityReportBodyState();
}

class _SecurityReportBodyState extends SecurityTabState<SecurityReportBody> {
  SecurityReportController get _c => widget.sections.securityReport;

  @override
  void loadIfNeeded() {
    if (!_c.loaded && !_c.loadingFirst) _c.refresh();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return ListenableBuilder(
      listenable: _c,
      builder: (context, _) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (!_c.notOffered)
            SingleChildScrollView(
              scrollDirection: Axis.horizontal,
              padding: const EdgeInsets.fromLTRB(16, 4, 16, 0),
              child: Row(
                spacing: 8,
                children: [
                  for (final d in reportDays)
                    ChoiceChip(
                      key: Key('report-days-$d'),
                      label: Text(_periodLabel(l, d)),
                      selected: _c.days == d,
                      onSelected: (_) => _c.show(d),
                    ),
                ],
              ),
            ),
          Expanded(
            child: DetailBody<SecurityReport>(
              controller: _c,
              baseUrl: widget.session.baseUrl ?? '',
              builder: _content,
            ),
          ),
        ],
      ),
    );
  }

  List<Widget> _content(BuildContext context, SecurityReport r) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = mutedText(context);
    final total = r.fixTimes.total;
    final accepted = r.exceptions.total + r.exceptionPatterns.total;
    return [
      Text(
        l.securityReportHeading(r.organization),
        style: theme.textTheme.titleMedium,
      ),
      const SizedBox(height: 8),
      KeyValue(
        name: l.securityReportPeriod,
        value:
            '${securityMoment(r.from)} – ${securityMoment(r.to)} (${_periodLabel(l, r.days)})',
      ),
      KeyValue(
        name: l.securityReportCreatedAt,
        value: securityMoment(r.generatedAt),
      ),
      KeyValue(
        key: const Key('report-created-by'),
        name: l.securityReportCreatedBy,
        value: r.generatedBy.email.isEmpty
            ? l.securityReportByKey(r.generatedBy.apiKeyName)
            : r.generatedBy.email,
      ),
      Text(l.securityReportLimits, style: muted),
      const SizedBox(height: 8),
      Align(
        alignment: Alignment.centerLeft,
        child: OutlinedButton.icon(
          key: const Key('report-print'),
          onPressed: () => widget.openLink(
            Uri.parse(
              '${widget.session.baseUrl ?? ''}/security/report?days=${r.days}',
            ),
          ),
          icon: const Icon(Icons.print_outlined),
          label: Text(l.securityReportPrint),
        ),
      ),
      const SizedBox(height: 12),
      Wrap(
        key: const Key('report-numbers'),
        spacing: 24,
        runSpacing: 12,
        children: [
          Stat(label: l.securityReportTilesOpen, value: '${total.open}'),
          Stat(
            label: l.securityReportTilesOverdue,
            value: '${total.overdue}',
            color: total.overdue > 0 ? theme.colorScheme.error : null,
          ),
          Stat(
            label: l.securityReportTilesAttacks,
            value: '${r.attacks.total}',
          ),
          Stat(
            label: l.securityReportTilesMedian,
            value: formatFixTime(l, total.fixedMedianSeconds),
          ),
          Stat(
            label: l.securityReportTilesOnTime,
            value: formatPercent(onTimeShare(total)),
          ),
          Stat(label: l.securityReportTilesAccepted, value: '$accepted'),
        ],
      ),
      DetailSection(
        title: l.securityReportOpen,
        children: [
          Text(l.securityReportOpenHint, style: muted),
          _counts(l, r.findings.bySeverity),
          if (r.findings.worst.isEmpty) Text(l.securityReportNoneOpen),
          for (final f in r.findings.worst) _finding(l, 'worst', f),
          ..._more(l, total.open, r.findings.worst.length),
          ..._notices(r.findings.worst),
        ],
      ),
      DetailSection(
        title: l.securityReportOverdue,
        children: [
          Text(l.securityReportOverdueHint, style: muted),
          if (r.findings.overdue.isEmpty) Text(l.securityReportNoneOverdue),
          for (final f in r.findings.overdue) _finding(l, 'overdue', f),
          ..._more(l, r.findings.overdueTotal, r.findings.overdue.length),
          ..._notices(r.findings.overdue),
        ],
      ),
      DetailSection(
        title: l.securityReportFix,
        children: [
          Text(l.securityReportFixHint, style: muted),
          for (final x in r.fixTimes.bySeverity) _fix(l, x),
          _fix(l, total),
          for (final note in [
            l.securityReportFixNotesFixed,
            l.securityReportFixNotesHandled,
            l.securityReportFixNotesAccepted,
            l.securityReportFixNotesReopened,
          ])
            _bullet(note, style: muted),
        ],
      ),
      DetailSection(
        title: l.securityReportAttacks,
        children: [
          Text(l.securityReportAttacksHint, style: muted),
          if (r.attacks.total == 0)
            Text(l.securityReportNoAttacks)
          else
            _counts(l, r.attacks.bySeverity),
          for (final a in r.attacks.items)
            _row(
              l,
              key: Key('report-attack-${a.id}'),
              severity: a.severity.wire,
              title: findingTitle(a.title, l.localeName),
              details: [
                a.hosts.join(', '),
                securityStatusLabel(l, a.status.wire),
                l.attackOpenOf(a.openFindingCount, a.findingCount),
                '${securityMoment(a.firstSeenAt)} – ${securityMoment(a.lastSeenAt)}',
              ],
              onTap: () => Navigator.of(context).push(
                MaterialPageRoute<void>(
                  builder: (_) => SecurityAttackScreen(
                    session: widget.session,
                    sections: widget.sections,
                    id: a.id,
                  ),
                ),
              ),
            ),
          ..._more(l, r.attacks.total, r.attacks.items.length),
        ],
      ),
      DetailSection(
        title: l.securityReportAccepted,
        children: [
          Text(l.securityReportAcceptedHint, style: muted),
          if (accepted == 0) Text(l.securityReportNoneAccepted),
          for (final e in r.exceptions.items)
            _row(
              l,
              key: Key('report-exception-${e.id}'),
              severity: e.findingSeverity,
              title: e.findingTitle == null
                  ? l.securityFinding
                  : findingTitle(e.findingTitle!, l.localeName),
              details: [
                if (e.subject != null) subjectName(e.subject!),
                ..._risk(l, e.reason, e.ownerEmail, e.expiresAt),
              ],
            ),
          ..._more(l, r.exceptions.total, r.exceptions.items.length),
          if (r.exceptionPatterns.total > 0) ...[
            const SizedBox(height: 8),
            Text(l.securityReportPatterns, style: theme.textTheme.titleSmall),
          ],
          for (final p in r.exceptionPatterns.items)
            _row(
              l,
              key: Key('report-pattern-${p.id}'),
              title: [
                ruleText(p.ruleId, 'title', l.localeName) ?? p.ruleId,
                p.hostName.isNotEmpty
                    ? p.hostName
                    : p.hostId.isNotEmpty
                    ? p.hostId
                    : l.securityReportEveryHost,
                if (p.item.isNotEmpty && p.item != '*') p.item,
              ].join(' · '),
              details: [
                ..._risk(l, p.reason, p.ownerEmail, p.expiresAt),
                l.securityReportCovers(p.findings),
              ],
            ),
          ..._more(
            l,
            r.exceptionPatterns.total,
            r.exceptionPatterns.items.length,
          ),
        ],
      ),
      DetailSection(
        title: l.securityReportBlocks,
        children: [
          Text(l.securityReportBlocksHint, style: muted),
          if (r.blocks.total == 0) Text(l.securityReportNoBlocks),
          for (final b in r.blocks.items)
            _row(
              l,
              key: Key('report-block-${b.id}'),
              title: b.address,
              details: [
                b.reason,
                b.createdByEmail,
                '${l.securityReportUntil} ${securityMoment(b.expiresAt)}',
              ],
            ),
          ..._more(l, r.blocks.total, r.blocks.items.length),
        ],
      ),
      _coverage(l, theme, muted, r.coverage),
      DetailSection(
        title: l.securityReportCompliance,
        children: [
          Text(l.securityReportComplianceHint, style: muted),
          for (final f in r.compliance.frameworks)
            Padding(
              key: Key('report-framework-${f.id}'),
              padding: const EdgeInsets.only(top: 10),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(f.name, style: theme.textTheme.titleSmall),
                  Text(
                    [
                      '${l.securityReportControls}: ${f.total}',
                      '${l.securityReportWithOpen}: ${f.openFindings}',
                      '${l.securityReportWithoutOpen}: ${f.noOpenFindings}',
                      '${l.securityReportNotMonitored}: ${f.notMonitored}',
                    ].join(' · '),
                  ),
                ],
              ),
            ),
          if (r.compliance.unmappedOpen > 0)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Text(
                l.securityComplianceUnmapped(r.compliance.unmappedOpen),
                style: muted,
              ),
            ),
        ],
      ),
      DetailSection(
        title: l.securityReportBackup,
        children: switch (r.backup) {
          null => [Text(l.securityReportNoBackup)],
          final b => [
            KeyValue(
              name: l.securityReportLastBackup,
              value: _momentOr(l, b.lastSuccessAt),
            ),
            KeyValue(
              name: l.securityReportLastTest,
              value: _momentOr(l, b.testedAt),
            ),
            if (b.problem.isNotEmpty)
              KeyValue(name: l.securityReportBackupProblem, value: b.problem),
          ],
        },
      ),
      DetailSection(
        key: const Key('report-not-covered'),
        title: l.securityReportNotCovered,
        children: [
          for (final text in [
            l.securityReportNotCoveredItemsWatched,
            l.securityReportNotCoveredItemsAssessment,
            l.securityReportNotCoveredItemsNow,
            l.securityReportNotCoveredItemsDelay,
            l.securityReportNotCoveredItemsGone,
            l.securityReportNotCoveredItemsBackups,
          ])
            _bullet(text),
        ],
      ),
    ];
  }

  String _momentOr(L l, DateTime? at) =>
      at == null ? l.securityNever : securityMoment(at);

  List<String> _risk(L l, String reason, String owner, DateTime until) => [
    '${l.securityReason}: $reason',
    l.securityOwnerIs(owner.isEmpty ? l.securityOwnerGone : owner),
    '${l.securityReportUntil} ${securityMoment(until)}',
  ];

  Widget _bullet(String text, {TextStyle? style}) => Padding(
    padding: const EdgeInsets.only(top: 6),
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text('•  ', style: style),
        Expanded(child: Text(text, style: style)),
      ],
    ),
  );

  Widget _counts(L l, Map<String, int> counts) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 8),
    child: Wrap(
      spacing: 6,
      runSpacing: 6,
      children: [
        for (final s in _severities)
          if (securitySeverityLabel(l, s) case (final name, final level))
            Tag(label: '$name ${counts[s] ?? 0}', level: level),
      ],
    ),
  );

  List<Widget> _more(L l, int total, int shown) => [
    if (total > shown)
      Padding(
        padding: const EdgeInsets.only(top: 8),
        child: Text(
          l.securityReportMore(total - shown),
          style: mutedText(context),
        ),
      ),
  ];

  /// What the licence of a scanner's data asks to be shown with its findings.
  List<Widget> _notices(List<SecurityFinding> list) => [
    for (final n in {for (final f in list) f.notice ?? ''})
      if (n.isNotEmpty)
        Padding(
          padding: const EdgeInsets.only(top: 8),
          child: SelectableText(n, style: mutedText(context)),
        ),
  ];

  Widget _finding(L l, String list, SecurityFinding f) => _row(
    l,
    key: Key('report-$list-${f.id}'),
    severity: f.severity.wire,
    title: findingTitle(f.title, l.localeName, ruleId: f.ruleId),
    overdue: f.overdue,
    details: [
      subjectName(f.subject),
      '${l.securityReportOpenSince} ${securityMoment(f.openedAt)}',
      if (f.dueAt != null) '${l.securitySortDue}: ${securityMoment(f.dueAt!)}',
      if (f.assigneeEmail.isNotEmpty) f.assigneeEmail,
    ],
    onTap: () =>
        openSecurityFinding(context, widget.session, widget.sections, f.id),
  );

  Widget _row(
    L l, {
    required Key key,
    String? severity,
    required String title,
    required List<String> details,
    bool overdue = false,
    VoidCallback? onTap,
  }) => InkWell(
    key: key,
    onTap: onTap,
    child: Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (severity != null || overdue)
            Padding(
              padding: const EdgeInsets.only(bottom: 4),
              child: Wrap(
                spacing: 6,
                children: [
                  if (severity != null)
                    if (securitySeverityLabel(l, severity) case (
                      final name,
                      final level,
                    ))
                      Tag(label: name, level: level),
                  if (overdue)
                    Tag(
                      label: l.securityOverdue,
                      level: SeverityLevel.critical,
                    ),
                ],
              ),
            ),
          Text(title, style: Theme.of(context).textTheme.titleSmall),
          Text(details.join(' · '), style: mutedText(context)),
        ],
      ),
    ),
  );

  /// The row of the table on the web, which a phone has no width for.
  Widget _fix(L l, SecurityFixTimes x) {
    final severity = x.severity?.wire;
    final onTime = x.fixedWithTarget == 0
        ? '–'
        : '${formatPercent(onTimeShare(x))} (${x.fixedInTime}/${x.fixedWithTarget})';
    return Padding(
      key: Key('report-fix-${severity ?? 'all'}'),
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (severity == null)
            Text(
              l.securityReportAll,
              style: Theme.of(context).textTheme.titleSmall,
            )
          else if (securitySeverityLabel(l, severity) case (
            final name,
            final level,
          ))
            Tag(label: name, level: level),
          const SizedBox(height: 4),
          Text(
            [
              if (x.fixDays != null)
                '${l.securityReportFixColumnsTarget}: ${formatFixTime(l, x.fixDays! * 86400)}',
              '${l.securityReportFixColumnsOpened}: ${x.opened}',
              '${l.securityReportFixColumnsClosed}: ${x.closed}',
              '${l.securityReportFixColumnsFixed}: ${x.fixed}',
              '${l.securityReportFixColumnsMedian}: ${formatFixTime(l, x.fixedMedianSeconds)}',
              '${l.securityReportFixColumnsOnTime}: $onTime',
              '${l.securityReportFixColumnsHandled}: ${x.handled}${x.handled == 0 ? '' : ' (${formatFixTime(l, x.handledMedianSeconds)})'}',
              '${l.securityReportFixColumnsOverdue}: ${x.overdue}',
            ].join(' · '),
          ),
        ],
      ),
    );
  }

  Widget _coverage(
    L l,
    ThemeData theme,
    TextStyle? muted,
    SecurityReportCoverage c,
  ) => DetailSection(
    title: l.securityReportCoverage,
    children: [
      Text(l.securityReportCoverageHint, style: muted),
      const SizedBox(height: 6),
      Text(
        '${l.securityReportHostsSeen(c.hostsFullySeen, c.hosts)} ${l.securityReportRulesOn(c.rulesOn, c.rules)}',
      ),
      for (final (group, areas) in areaGroups(c.areas)) ...[
        const SizedBox(height: 10),
        Text(switch (group) {
          AreaGroup.todo => l.securityReportAreasTodo,
          AreaGroup.optional => l.securityReportAreasOptional,
          AreaGroup.on => l.securityReportAreasOn,
        }, style: theme.textTheme.titleSmall),
        if (group == AreaGroup.on)
          Text(areas.map((a) => coverageAreaName(l, a.id)).join(', '))
        else
          for (final a in areas)
            // The reason "some hosts" points at the list of the coverage page.
            _bullet(
              '${coverageAreaName(l, a.id)}: ${a.reason == 'some_hosts' ? l.coverageOfHosts(a.on, a.total) : coverageReason(l, a.reason)}',
            ),
      ],
    ],
  );
}
