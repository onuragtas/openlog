// One security finding: what it is, what was seen, and what a person does
// about it.
//
// Everything written here comes from a monitored host or a scanner and may be
// an attacker's own words, so it is drawn as plain text and nothing in it is
// tappable. The references are the one exception, and only as http or https.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../rule_text.dart';
import '../sections.dart';
import '../security.dart';
import '../security_review.dart';
import '../security_sensor.dart';
import '../session.dart';
import 'block_form_screen.dart';
import 'detail_scaffold.dart';
import 'host_screen.dart';
import 'list_scaffold.dart';
import 'pick_sheet.dart';
import 'security_attacks_screen.dart';
import 'exception_patterns_screen.dart';
import 'known_ports_screen.dart';
import 'security_evidence_section.dart';
import 'security_labels.dart';
import 'system_log_hint.dart';
import 'security_learning_body.dart';
import 'security_review_section.dart';
import 'security_timeline_screen.dart';
import 'severity.dart';
import 'step_up_sheet.dart';
import 'theme.dart';

class SecurityFindingScreen extends StatefulWidget {
  const SecurityFindingScreen({
    super.key,
    required this.session,
    required this.sections,
    required this.id,
    this.onChanged,
    this.openLink = openInBrowser,
  });

  final SessionController session;
  final Sections sections;
  final String id;

  /// Told when something was changed here, so the lists behind can catch up.
  final VoidCallback? onChanged;

  /// Injectable, because a test has no browser to open.
  final Future<bool> Function(Uri uri) openLink;

  @override
  State<SecurityFindingScreen> createState() => _SecurityFindingScreenState();
}

class _SecurityFindingScreenState extends State<SecurityFindingScreen> {
  late final SecurityFindingController _c = widget.sections.securityFinding(
    widget.id,
  );

  late final SecurityReviewsController _reviews = widget.sections
      .securityReviews(widget.id);

  late final _evidence = HostEvidenceController(
    widget.sections.client,
    widget.id,
  );

  @override
  void initState() {
    super.initState();
    _c.addListener(_report);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _c.refresh();
      _reviews.refresh();
    });
  }

  void _report() {
    if (_c.changed) widget.onChanged?.call();
  }

  @override
  void dispose() {
    _c.dispose();
    _reviews.dispose();
    _evidence.dispose();
    super.dispose();
  }

  Future<void> _open(Uri uri) async {
    final messenger = ScaffoldMessenger.of(context);
    final failed = L.of(context).securityLinkFailed;
    var ok = false;
    try {
      ok = await widget.openLink(uri);
    } catch (_) {
      // No browser, or one that refused: the same thing to the person.
    }
    if (!ok) messenger.showSnackBar(SnackBar(content: Text(failed)));
  }

  Future<void> _assign() async {
    final l = L.of(context);
    final members = await _c.members();
    if (members == null || !mounted) return;
    final email = await pickOne(
      context,
      title: l.securityAssignTitle,
      options: [for (final m in members) m.email],
      firstLabel: l.securityUnassign,
    );
    if (email == null) return;
    await _c.assign(
      email.isEmpty ? '' : members.firstWhere((m) => m.email == email).userId,
    );
  }

  Future<void> _note() async {
    final text = await showDialog<String>(
      context: context,
      builder: (_) => const _NoteDialog(),
    );
    if (text != null) await _c.note(text);
  }

  Future<void> _accept() async {
    final members = await _c.members();
    if (members == null || !mounted) return;
    final input = await showModalBottomSheet<_Acceptance>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      builder: (_) => _AcceptSheet(
        members: members,
        myUserId: widget.session.me?.user?.id ?? '',
        maxDays: _c.value?.maxExceptionDays ?? maxExceptionDays,
      ),
    );
    if (input == null) return;
    await _c.accept(
      reason: input.reason,
      ownerUserId: input.ownerUserId,
      expiresAt: input.expiresAt,
    );
  }

  Future<void> _block(SecurityFindingDetail f) async {
    final l = L.of(context);
    final title = findingTitle(f.title, l.localeName, ruleId: f.ruleId);
    final done = await blockAddress(
      context,
      widget.session,
      widget.sections.client,
      addresses: f.blockableAddresses ?? const [],
      reason: title.length > 500 ? title.substring(0, 500) : title,
      findingId: f.id,
    );
    if (!done || !mounted) return;
    final blocks = widget.sections.securityBlocks;
    if (blocks.loaded) await blocks.refresh();
    await _c.refresh();
  }

  Future<void> _expect(SecurityExpectable start) async {
    // Names the other hosts to choose from.
    final learning = widget.sections.securityLearning;
    if (!learning.loaded) await learning.refresh();
    if (!mounted) return;
    final saved = await openExpectedForm(
      context,
      widget.session,
      widget.sections.client,
      start,
      findingId: widget.id,
      learning: learning.value,
    );
    // The server has closed this finding and what else the entry covers.
    if (saved) await _c.reload();
  }

  /// "This is expected" for a new port or a new connection.
  Future<void> _allow(SecurityFindingDetail f) async {
    final saved = await Navigator.of(context).push<bool>(
      MaterialPageRoute(
        builder: (_) => AllowScreen(
          session: widget.session,
          client: widget.sections.client,
          finding: f,
        ),
      ),
    );
    if (saved ?? false) await _c.reload();
  }

  Future<void> _acceptEverywhere(SecurityFindingDetail f) async {
    final saved = await openPatternForm(
      context,
      widget.session,
      widget.sections,
      ruleId: f.ruleId,
      item: f.item,
    );
    if (saved) await _c.reload();
  }

  Future<void> _revoke() async {
    if (await confirmRevokeException(context)) await _c.revokeException();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return ListenableBuilder(
      listenable: _c,
      builder: (context, _) => Scaffold(
        appBar: AppBar(
          title: Text(l.securityFinding),
          actions: [
            IconButton(
              key: const Key('finding-refresh'),
              tooltip: l.refresh,
              onPressed: _c.busy ? null : _c.refresh,
              icon: const Icon(Icons.refresh),
            ),
          ],
        ),
        body: DetailBody<SecurityFindingDetail>(
          controller: _c,
          baseUrl: widget.session.baseUrl ?? '',
          builder: (context, f) => _body(context, l, f),
        ),
      ),
    );
  }

  List<Widget> _body(BuildContext context, L l, SecurityFindingDetail f) {
    // Only what a rule of openlog found: a scanner can call its rules what it
    // likes.
    String? own(String key) =>
        f.source == 'rules' ? ruleText(f.ruleId, key, l.localeName) : null;
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final (severity, level) = securitySeverityLabel(l, f.severity.wire);
    final exception = f.exception;
    final isHost = f.subject.type == 'host' && f.subject.id.isNotEmpty;

    return [
      SelectableText(
        findingTitle(f.title, l.localeName, ruleId: f.ruleId),
        style: theme.textTheme.titleLarge,
      ),
      const SizedBox(height: 8),
      Wrap(
        spacing: 6,
        runSpacing: 4,
        children: [
          Tag(label: severity, level: level),
          Tag(label: securityStatusLabel(l, f.status.wire)),
          Tag(label: securityKindLabel(l, f.kind.wire)),
          if (f.overdue)
            Tag(label: l.securityOverdue, level: SeverityLevel.critical),
          if ((f.deployments ?? const []).isNotEmpty)
            Tag(label: l.changeDuringDeployment),
        ],
      ),
      if ((f.deployments ?? const []).isNotEmpty)
        Padding(
          key: const Key('finding-deployments'),
          padding: const EdgeInsets.only(top: 8),
          child: Text(
            '${f.deployments!.map(deploymentText).join(', ')} · '
            '${l.securityDeploymentHint}',
            style: muted,
          ),
        ),
      const SizedBox(height: 12),
      _actions(l, f),
      if (_c.stale)
        Padding(
          key: const Key('finding-stale'),
          padding: const EdgeInsets.only(top: 12),
          child: Row(
            children: [
              Expanded(child: Text(l.securityStale, style: muted)),
              TextButton(onPressed: _c.refresh, child: Text(l.refresh)),
            ],
          ),
        ),
      const SizedBox(height: 16),
      ReviewSection(controller: _reviews),
      KeyValue(name: l.securitySubject, value: subjectName(f.subject)),
      if (isHost)
        Align(
          alignment: Alignment.centerLeft,
          child: TextButton.icon(
            key: const Key('finding-open-host'),
            onPressed: () => Navigator.of(context).push(
              MaterialPageRoute<void>(
                builder: (_) => HostScreen(
                  session: widget.session,
                  sections: widget.sections,
                  hostId: f.subject.id,
                  hostName: (f.subject.name ?? '').isEmpty
                      ? f.subject.id
                      : f.subject.name!,
                ),
              ),
            ),
            icon: const Icon(Icons.dns_outlined, size: 16),
            label: Text(l.securityOpenHost),
          ),
        ),
      KeyValue(
        name: l.securityHostIdentity,
        value: switch (f.hostVerified) {
          true => l.securityHostVerified,
          false => l.securityHostNotVerified,
          null => l.securityHostNotChecked,
        },
      ),
      if (f.item.isNotEmpty) KeyValue(name: l.securityItem, value: f.item),
      KeyValue(
        name: l.securityFilterSource,
        value: securitySourceLabel(l, f.source),
      ),
      KeyValue(name: l.securityRule, value: f.ruleId),
      if (f.scope.isNotEmpty) KeyValue(name: l.securityScope, value: f.scope),
      KeyValue(
        name: l.securityAssignee,
        value: f.assigneeEmail.isEmpty ? l.securityNobody : f.assigneeEmail,
      ),
      if (!_c.stale)
        KeyValue(
          name: l.securitySortDue,
          value: f.dueAt == null
              ? l.securityNoTarget
              : '${securityMoment(f.dueAt!)} (${relativeTimeOf(l, f.dueAt!)})',
        ),
      KeyValue(
        name: l.securitySortFirstSeen,
        value: securityMoment(f.firstSeenAt),
      ),
      KeyValue(
        name: l.securitySortLastSeen,
        value: securityMoment(f.lastSeenAt),
      ),
      KeyValue(
        name: l.securityOccurrences,
        // The server stops counting events there.
        value:
            f.kind == SecurityFindingDetailKind.event && f.occurrences >= 1000
            ? '1000+'
            : '${f.occurrences}',
      ),
      if (f.reopenCount > 0)
        KeyValue(name: l.securityReopened, value: '${f.reopenCount}'),
      if (!_c.stale && f.acknowledgedAt != null)
        KeyValue(
          name: l.securityAcknowledgedBy,
          value: [
            if (f.acknowledgedByEmail.isNotEmpty) f.acknowledgedByEmail,
            securityMoment(f.acknowledgedAt!),
          ].join(' · '),
        ),
      if (!_c.stale && f.resolvedAt != null)
        KeyValue(
          name: l.securityResolvedBy,
          value: [
            if (f.resolveReason == SecurityFindingDetailResolveReason.fixed)
              l.securityResolvedFixed
            else if (f.resolvedByEmail.isNotEmpty)
              f.resolvedByEmail,
            securityMoment(f.resolvedAt!),
          ].join(' · '),
        ),
      if (exception != null)
        DetailSection(
          title: l.securityStatusAccepted,
          children: [
            SelectableText(exception.reason),
            const SizedBox(height: 4),
            Text(
              [
                l.securityOwnerIs(
                  exception.ownerEmail.isEmpty
                      ? l.securityOwnerGone
                      : exception.ownerEmail,
                ),
                l.securityExpiresOn(securityMoment(exception.expiresAt)),
              ].join(' · '),
              style: muted,
            ),
            TextButton(
              key: const Key('finding-revoke'),
              onPressed: _c.busy ? null : _revoke,
              child: Text(l.securityRevoke),
            ),
          ],
        ),
      if (f.ruleId == 'openlog.host-no-system-log' && f.source == 'rules')
        DetailSection(
          title: l.systemLogTitle,
          children: const [SystemLogHint()],
        ),
      if ((f.attackId ?? '').isNotEmpty)
        Padding(
          key: const Key('finding-attack'),
          padding: const EdgeInsets.only(top: 12),
          child: Wrap(
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(l.attackPartOf),
              TextButton(
                onPressed: () => openSecurityAttack(
                  context,
                  widget.session,
                  widget.sections,
                  f.attackId!,
                ),
                child: Text(l.attackOpen),
              ),
            ],
          ),
        ),
      ..._context(l, theme, muted, f.context ?? const {}),
      ..._addresses(l, theme, muted, f.addresses ?? const []),
      if (isHost && f.source == 'rules')
        HostEvidenceSection(controller: _evidence),
      if (f.description.isNotEmpty)
        DetailSection(
          title: l.securityDescription,
          children: [SelectableText(own('description') ?? f.description)],
        ),
      if (f.remediation.isNotEmpty)
        DetailSection(
          title: l.securityRemediation,
          children: [SelectableText(own('remediation') ?? f.remediation)],
        ),
      if (f.notice != null && f.notice!.isNotEmpty)
        Padding(
          key: const Key('finding-notice'),
          padding: const EdgeInsets.symmetric(vertical: 8),
          child: SelectableText(f.notice!, style: muted),
        ),
      if (f.references.isNotEmpty)
        DetailSection(
          title: l.securityReferences,
          children: [for (final r in f.references) _reference(theme, r)],
        ),
      if (f.evidence.isNotEmpty)
        DetailSection(
          title: l.securityEvidence,
          children: [
            for (final e in f.evidence)
              Padding(
                padding: const EdgeInsets.only(bottom: 12),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(securityMoment(e.at), style: muted),
                    SelectableText(
                      e.text,
                      style: mono(theme.textTheme.bodySmall),
                    ),
                    for (final a in e.attributes.entries)
                      SelectableText('${a.key}: ${a.value}', style: muted),
                  ],
                ),
              ),
          ],
        ),
      DetailSection(
        title: l.timelineTitle,
        children: [
          Text(l.timelineHint, style: muted),
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton.icon(
              key: const Key('finding-timeline'),
              onPressed: () => Navigator.of(context).push(
                MaterialPageRoute<void>(
                  builder: (_) => SecurityTimelineScreen(
                    session: widget.session,
                    sections: widget.sections,
                    id: f.id,
                  ),
                ),
              ),
              icon: const Icon(Icons.timeline, size: 16),
              label: Text(l.timelineShow),
            ),
          ),
        ],
      ),
      DetailSection(
        title: l.securityHistory,
        children: [
          for (final h in f.history) _history(l, theme, muted, h),
          Text(l.securityAuditNote, style: muted),
        ],
      ),
    ];
  }

  /// What was known when it opened. Chosen by whoever ran the command, so it
  /// is text like everything else here.
  List<Widget> _context(
    L l,
    ThemeData theme,
    TextStyle? muted,
    Map<String, String> known,
  ) {
    final keys = contextKeysOf(known);
    if (keys.isEmpty) return const [];
    String text(String key) {
      final v = known[key]!;
      if (key == 'container' && v == 'yes') return l.contextSomeContainer;
      final at = key == 'login_at' ? DateTime.tryParse(v) : null;
      return at == null ? v : securityMoment(at);
    }

    return [
      DetailSection(
        key: const Key('finding-context'),
        title: l.contextTitle,
        children: [
          for (final k in keys)
            k == 'command_line'
                ? Padding(
                    padding: const EdgeInsets.only(bottom: 6),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(contextKeyLabel(l, k), style: muted),
                        SelectableText(
                          text(k),
                          style: mono(theme.textTheme.bodySmall),
                        ),
                      ],
                    ),
                  )
                : KeyValue(name: contextKeyLabel(l, k), value: text(k)),
        ],
      ),
    ];
  }

  /// Whose the addresses are. A name is what the owner of the address wrote.
  List<Widget> _addresses(
    L l,
    ThemeData theme,
    TextStyle? muted,
    List<SecurityAddress> addresses,
  ) {
    if (addresses.isEmpty) return const [];
    Widget one(SecurityAddress a) {
      final owner = addressOwner(a);
      final report = a.report;
      final host = a.host;
      return Padding(
        padding: const EdgeInsets.only(bottom: 12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            SelectableText(a.address, style: mono(theme.textTheme.bodyMedium)),
            Wrap(
              spacing: 6,
              runSpacing: 4,
              children: [
                for (final x in a.lists)
                  Tag(
                    label:
                        '${addressKindLabel(l, x.kind)}: '
                        '${addressListName(x.list)}',
                    level: x.kind == 'tor'
                        ? SeverityLevel.warning
                        : SeverityLevel.critical,
                  ),
                if (a.scanner) const Tag(label: 'openlog-scanner'),
                if (!a.public) Tag(label: l.addressNotPublic),
              ],
            ),
            if (host != null)
              Text(
                l.addressOwnHost(
                  (host.name ?? '').isEmpty ? host.id : host.name!,
                ),
              ),
            if (owner.isNotEmpty) SelectableText(owner),
            if (report != null)
              Text(l.addressReport(report.score, report.reports)),
            if (a.public &&
                owner.isEmpty &&
                report == null &&
                a.lists.isEmpty &&
                host == null)
              Text(l.addressNothing, style: muted),
          ],
        ),
      );
    }

    return [
      DetailSection(
        key: const Key('finding-addresses'),
        title: l.addressTitle,
        children: [for (final a in addresses) one(a)],
      ),
    ];
  }

  Widget _actions(L l, SecurityFindingDetail f) {
    final open = f.status == SecurityFindingStatus.open;
    final acknowledged = f.status == SecurityFindingStatus.acknowledged;
    final resolved = f.status == SecurityFindingStatus.resolved;
    Widget button(String key, String label, Future<void> Function() run) =>
        OutlinedButton(
          key: Key(key),
          onPressed: _c.busy ? null : run,
          child: Text(label),
        );
    return Wrap(
      spacing: 8,
      runSpacing: 4,
      children: [
        if (open)
          button(
            'finding-acknowledge',
            l.securityAcknowledge,
            () => _c.setStatus('acknowledged'),
          ),
        if (!resolved)
          button(
            'finding-resolve',
            l.securityResolve,
            () => _c.setStatus('resolved'),
          ),
        if (acknowledged || resolved)
          button(
            'finding-reopen',
            l.securityReopen,
            () => _c.setStatus('open'),
          ),
        button('finding-assign', l.securityAssign, _assign),
        if (!resolved) button('finding-accept', l.securityAccept, _accept),
        // Missing from older servers.
        if (!resolved && f.expectable != null)
          button(
            'finding-expected',
            l.expectedThis,
            () => _expect(f.expectable!),
          ),
        if (!resolved && (f.allowKind ?? '').isNotEmpty)
          button('finding-allow', l.expectedThis, () => _allow(f)),
        // The field came together with the exceptions by pattern.
        if (!resolved && f.allowKind != null)
          button(
            'finding-accept-everywhere',
            l.exceptionPatternsFromFinding,
            () => _acceptEverywhere(f),
          ),
        button('finding-note', l.securityAddNote, _note),
        if ((f.blockableAddresses ?? const []).isNotEmpty &&
            canStepUp(widget.session))
          button('finding-block', l.blockingBlockAddress, () => _block(f)),
      ],
    );
  }

  /// A link shows its whole address, so what is opened is what was read. One
  /// that may not be opened stays as text.
  Widget _reference(ThemeData theme, String reference) {
    final uri = referenceUri(reference);
    if (uri == null) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: 6),
        child: SelectableText(reference),
      );
    }
    return InkWell(
      onTap: () => _open(uri),
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 6),
        child: Text(
          reference,
          style: TextStyle(
            color: theme.colorScheme.primary,
            decoration: TextDecoration.underline,
          ),
        ),
      ),
    );
  }

  Widget _history(
    L l,
    ThemeData theme,
    TextStyle? muted,
    SecurityHistoryEntry h,
  ) {
    final what = switch (h.kind) {
      'opened' => l.securityHistoryOpened,
      'reopened' => l.securityHistoryReopened,
      'acknowledged' => l.securityStatusAcknowledged,
      'accepted' => l.securityStatusAccepted,
      'exception_expired' => l.securityHistoryExpired,
      'exception_revoked' => l.securityHistoryRevoked,
      'resolved' => l.securityStatusResolved,
      'assigned' => l.securityHistoryAssigned,
      'note' => l.securityNote,
      'notified' => l.securityHistoryNotified,
      'review_requested' => l.reviewHistoryAsked,
      'reviewed' => l.reviewHistoryDone,
      'review_failed' => l.reviewHistoryFailed,
      'address_blocked' => l.securityHistoryBlocked,
      'address_unblocked' => l.securityHistoryUnblocked,
      'address_block_expired' => l.securityHistoryBlockExpired,
      _ => h.kind,
    };
    final by = h.actorEmail.isNotEmpty
        ? h.actorEmail
        : h.actorApiKeyName.isNotEmpty
        ? h.actorApiKeyName
        : l.securityByOpenlog;
    final d = h.details;
    final expires = DateTime.tryParse('${d['expires_at'] ?? ''}');
    final assignee = '${d['assignee'] ?? ''}';
    final more = [
      if (h.kind == 'assigned') assignee.isEmpty ? l.securityNobody : assignee,
      if (h.kind == 'resolved' && d['reason'] == 'fixed')
        l.securityResolvedFixed,
      if (h.kind == 'reviewed') ...[
        reviewVerdict(l, '${d['verdict'] ?? ''}').$1,
        l.reviewConfidence(int.tryParse('${d['confidence']}') ?? 0),
      ],
      if (h.kind == 'review_failed') reviewError(l, '${d['error'] ?? ''}'),
      if (h.kind == 'accepted') ...[
        if (d['owner'] != null) l.securityOwnerIs('${d['owner']}'),
        if (expires != null) l.securityExpiresOn(securityMoment(expires)),
      ],
    ].join(' · ');

    return Padding(
      padding: const EdgeInsets.only(bottom: 10),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(what, style: theme.textTheme.bodyMedium),
          Text('${securityMoment(h.at)} · $by', style: muted),
          if (more.isNotEmpty) Text(more, style: muted),
          if (h.note.isNotEmpty) SelectableText(h.note),
        ],
      ),
    );
  }
}

class _NoteDialog extends StatefulWidget {
  const _NoteDialog();

  @override
  State<_NoteDialog> createState() => _NoteDialogState();
}

class _NoteDialogState extends State<_NoteDialog> {
  final _text = TextEditingController();

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final text = _text.text.trim();
    return AlertDialog(
      title: Text(l.securityAddNote),
      content: TextField(
        key: const Key('finding-note-text'),
        controller: _text,
        autofocus: true,
        minLines: 2,
        maxLines: 6,
        maxLength: 4000,
        onChanged: (_) => setState(() {}),
        decoration: InputDecoration(
          labelText: l.securityNote,
          border: const OutlineInputBorder(),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: Text(l.cancel),
        ),
        FilledButton(
          key: const Key('finding-note-save'),
          onPressed: text.isEmpty
              ? null
              : () => Navigator.of(context).pop(text),
          child: Text(l.securitySave),
        ),
      ],
    );
  }
}

typedef _Acceptance = ({String reason, String ownerUserId, DateTime expiresAt});

/// Accepting a risk: why, whose it is, and until when. All three are needed.
class _AcceptSheet extends StatefulWidget {
  const _AcceptSheet({
    required this.members,
    required this.myUserId,
    required this.maxDays,
  });

  final List<Member> members;
  final String myUserId;

  /// Less than usual for a finding that says openlog does not see something.
  final int maxDays;

  @override
  State<_AcceptSheet> createState() => _AcceptSheetState();
}

class _AcceptSheetState extends State<_AcceptSheet> {
  final _reason = TextEditingController();
  late String? _owner = widget.members.any((m) => m.userId == widget.myUserId)
      ? widget.myUserId
      : null;

  /// One or the other: a number of days, or a day off the calendar.
  int? _days;
  DateTime? _date;

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  DateTime? _expiry() {
    final now = DateTime.now();
    final days = _days;
    final date = _date;
    if (days != null) {
      return exceptionExpiry(now, days, maxDays: widget.maxDays);
    }
    return date == null
        ? null
        : exceptionExpiryOn(now, date, maxDays: widget.maxDays);
  }

  Future<void> _pickDate() async {
    final now = DateTime.now();
    final date = await showDatePicker(
      context: context,
      initialDate: _date ?? now.add(const Duration(days: 7)),
      firstDate: now,
      lastDate: now.add(Duration(days: widget.maxDays)),
    );
    if (date == null || !mounted) return;
    setState(() {
      _date = date;
      _days = null;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final reason = _reason.text.trim();
    final owner = _owner;
    final expiry = _expiry();
    final ready = reason.isNotEmpty && owner != null && expiry != null;

    return SingleChildScrollView(
      padding: EdgeInsets.fromLTRB(
        16,
        16,
        16,
        MediaQuery.viewInsetsOf(context).bottom + 16,
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(l.securityAccept, style: theme.textTheme.titleMedium),
          const SizedBox(height: 6),
          Text(l.securityAcceptHint, style: theme.textTheme.bodySmall),
          const SizedBox(height: 12),
          TextField(
            key: const Key('accept-reason'),
            controller: _reason,
            minLines: 2,
            maxLines: 5,
            maxLength: 2000,
            onChanged: (_) => setState(() {}),
            decoration: InputDecoration(
              labelText: l.securityReason,
              border: const OutlineInputBorder(),
            ),
          ),
          DropdownButtonFormField<String>(
            key: const Key('accept-owner'),
            initialValue: _owner,
            isExpanded: true,
            decoration: InputDecoration(
              labelText: l.securityOwner,
              border: const OutlineInputBorder(),
              isDense: true,
            ),
            items: [
              for (final m in widget.members)
                DropdownMenuItem(
                  value: m.userId,
                  child: Text(m.email, overflow: TextOverflow.ellipsis),
                ),
            ],
            onChanged: (v) => setState(() => _owner = v),
          ),
          const SizedBox(height: 12),
          Text(l.securityExpiry, style: theme.textTheme.titleSmall),
          const SizedBox(height: 6),
          Wrap(
            spacing: 8,
            runSpacing: 4,
            children: [
              for (final d in exceptionPresets.where(
                (d) => d <= widget.maxDays,
              ))
                ChoiceChip(
                  key: Key('accept-days-$d'),
                  label: Text(l.securityDays(d)),
                  selected: _days == d,
                  onSelected: (_) => setState(() {
                    _days = d;
                    _date = null;
                  }),
                ),
              ChoiceChip(
                key: const Key('accept-date'),
                label: Text(l.securityPickDate),
                selected: _date != null,
                onSelected: (_) => _pickDate(),
              ),
            ],
          ),
          if (expiry != null)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Text(l.securityExpiresOn(securityMoment(expiry))),
            ),
          const SizedBox(height: 12),
          Align(
            alignment: Alignment.centerRight,
            child: FilledButton(
              key: const Key('accept-save'),
              onPressed: !ready
                  ? null
                  : () => Navigator.of(context).pop((
                      reason: reason,
                      ownerUserId: owner,
                      // Read again: the sheet may have been open for a while.
                      expiresAt: _expiry()!,
                    )),
              child: Text(l.securityAccept),
            ),
          ),
        ],
      ),
    );
  }
}
