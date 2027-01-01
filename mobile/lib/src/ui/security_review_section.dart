// The review of a finding with AI on the phone, and whether reviews run
// (docs/contracts/security-review.md, D-173). review_settings_screen.dart sets them up.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../sections.dart';
import '../security_review.dart';
import '../session.dart';
import '../usage.dart' show formatCount;
import 'detail_scaffold.dart';
import 'failure_text.dart';
import 'security_labels.dart';
import 'security_questions_screen.dart';
import 'severity.dart';
import 'theme.dart';

/// A harmless verdict is not green: it is an opinion, and green reads as
/// settled.
(String, SeverityLevel) reviewVerdict(L l, String verdict) => switch (verdict) {
  'attack' => (l.reviewVerdictAttack, SeverityLevel.critical),
  'suspicious' => (l.reviewVerdictSuspicious, SeverityLevel.warning),
  'likely_authorized' => (
    l.reviewVerdictLikelyAuthorized,
    SeverityLevel.unknown,
  ),
  'false_positive' => (l.reviewVerdictFalsePositive, SeverityLevel.unknown),
  'unclear' => (l.reviewVerdictUnclear, SeverityLevel.unknown),
  _ => (verdict, SeverityLevel.unknown),
};

/// A word of a newer server is shown as it is.
String reviewError(L l, String code) => switch (code) {
  'switched_off' => l.reviewErrorSwitchedOff,
  'key_unreadable' => l.reviewErrorKeyUnreadable,
  'interrupted' => l.reviewErrorInterrupted,
  'auth' => l.reviewErrorAuth,
  'permission' => l.reviewErrorPermission,
  'billing' => l.reviewErrorBilling,
  'model' => l.reviewErrorModel,
  'rejected' => l.reviewErrorRejected,
  'rate_limited' => l.reviewErrorRateLimited,
  'overloaded' => l.reviewErrorOverloaded,
  'network' => l.reviewErrorNetwork,
  'timeout' => l.reviewErrorTimeout,
  'refused' => l.reviewErrorRefused,
  'invalid_answer' => l.reviewErrorInvalidAnswer,
  'limit' => l.reviewErrorLimit,
  'internal' => l.reviewErrorInternal,
  'no_reviewer' => l.reviewErrorNoReviewer,
  'reviewer_gone' => l.reviewErrorReviewerGone,
  'reviewer_busy' => l.reviewErrorReviewerBusy,
  'signed_out' => l.reviewErrorSignedOut,
  'tool_limit' => l.reviewErrorToolLimit,
  'tool_failed' => l.reviewErrorToolFailed,
  _ => code,
};

/// Why the reviewer of the installation cannot be asked: none is there, or the
/// state of the one that is.
String reviewerProblem(L l, String code) => switch (code) {
  'no_reviewer' => l.reviewErrorNoReviewer,
  'ready' => l.reviewerStateReady,
  'idle' => l.reviewerStateIdle,
  'busy_machine' => l.reviewerStateBusyMachine,
  'not_installed' => l.reviewerStateNotInstalled,
  'installing' => l.reviewerStateInstalling,
  'install_failed' => l.reviewerStateInstallFailed,
  'signed_out' => l.reviewerStateSignedOut,
  'tool_failed' => l.reviewerStateToolFailed,
  _ => code,
};

String reviewWarning(L l, String code) => switch (code) {
  'unsupported_reasons' => l.reviewWarningUnsupportedReasons,
  'harmless_unsupported' => l.reviewWarningHarmlessUnsupported,
  'instructions_in_data' => l.reviewWarningInstructionsInData,
  'missing_data' => l.reviewWarningMissingData,
  'limit_reached' => l.reviewWarningLimitReached,
  _ => code,
};

String reviewTool(L l, String tool) => switch (tool) {
  'list_hosts' => l.reviewToolListHosts,
  'search_findings' => l.reviewToolSearchFindings,
  'get_finding' => l.reviewToolGetFinding,
  'logins' => l.reviewToolLogins,
  'timeline' => l.reviewToolTimeline,
  'search_logs' => l.reviewToolSearchLogs,
  'sensor_events' => l.reviewToolSensorEvents,
  'host_changes' => l.reviewToolHostChanges,
  'seen_elsewhere' => l.reviewToolSeenElsewhere,
  'earlier_decisions' => l.reviewToolEarlierDecisions,
  'openlog_activity' => l.reviewToolOpenlogActivity,
  'allowed_here' => l.reviewToolAllowedHere,
  _ => tool,
};

class ReviewWarning extends StatelessWidget {
  const ReviewWarning({super.key, required this.code});

  final String code;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 6),
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Icon(
          Icons.warning_amber_outlined,
          size: 16,
          color: Theme.of(context).colorScheme.error,
        ),
        const SizedBox(width: 6),
        Expanded(child: Text(reviewWarning(L.of(context), code))),
      ],
    ),
  );
}

/// Exactly what was sent, in order; [first] names step 0.
class ReviewSteps extends StatelessWidget {
  const ReviewSteps({
    super.key,
    required this.id,
    required this.steps,
    required this.first,
  });

  final String id;
  final List<SecurityReviewStep> steps;
  final String first;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (steps.isEmpty) Text(l.reviewSentGone, style: muted),
        for (final s in steps)
          ExpansionTile(
            key: Key('review-step-$id-${s.n}'),
            tilePadding: EdgeInsets.zero,
            title: Text(
              '${s.n}. ${s.tool.isEmpty ? first : reviewTool(l, s.tool)}',
              style: theme.textTheme.bodyMedium,
            ),
            subtitle: s.input.isEmpty ? null : Text('${s.input}', style: muted),
            children: [
              SelectableText(s.output, style: mono(theme.textTheme.bodySmall)),
            ],
          ),
      ],
    );
  }
}

class ReviewSection extends StatelessWidget {
  const ReviewSection({super.key, required this.controller});

  final SecurityReviewsController controller;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: controller,
    builder: (context, _) {
      final l = L.of(context);
      final v = controller.value;
      // An older server does not have it, and then there is nothing to say.
      if (controller.notOffered || (v == null && controller.failure == null)) {
        return const SizedBox.shrink();
      }
      final theme = Theme.of(context);
      final muted = theme.textTheme.bodySmall?.copyWith(
        color: theme.colorScheme.onSurfaceVariant,
      );
      final older = v == null ? const <SecurityReview>[] : v.reviews.skip(1);
      return DetailSection(
        key: const Key('review-section'),
        title: l.reviewTitle,
        children: [
          Text(l.reviewHint, style: muted),
          if (controller.failure != null)
            FailureBanner(failure: controller.failure, baseUrl: ''),
          if (v != null && !v.active)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Text(l.reviewOff),
            ),
          if (controller.problem.isNotEmpty)
            Padding(
              key: const Key('review-problem'),
              padding: const EdgeInsets.only(top: 8),
              child: Text(
                '${l.reviewNoReviewer} '
                '${reviewerProblem(l, controller.problem)}',
              ),
            ),
          if (controller.newest != null)
            _review(context, l, controller.newest!),
          if (v != null && v.active) ...[
            const SizedBox(height: 8),
            OutlinedButton.icon(
              key: const Key('review-ask'),
              onPressed: controller.canAsk ? controller.ask : null,
              icon: const Icon(Icons.auto_awesome_outlined, size: 16),
              label: Text(
                controller.newest == null ? l.reviewAsk : l.reviewAgain,
              ),
            ),
            Text(
              controller.limited
                  ? l.reviewLimited(v.dailyLimit)
                  : l.reviewUsed(v.usedToday, v.dailyLimit),
              style: muted,
            ),
          ],
          if (v != null && v.notes.isNotEmpty) ...[
            const SizedBox(height: 12),
            Text(l.reviewKnown, style: theme.textTheme.titleSmall),
            for (final n in v.notes)
              Padding(
                padding: const EdgeInsets.only(top: 4),
                child: SelectableText('• ${n.text}'),
              ),
          ],
          if (older.isNotEmpty)
            ExpansionTile(
              key: const Key('review-older'),
              tilePadding: EdgeInsets.zero,
              title: Text(l.reviewOlder(older.length), style: muted),
              children: [for (final r in older) _review(context, l, r)],
            ),
        ],
      );
    },
  );

  Widget _review(BuildContext context, L l, SecurityReview r) {
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final heading = theme.textTheme.titleSmall;
    final running = reviewIsRunning(r);
    final done = r.status == SecurityReviewStatus.done;
    final note = r.suggestedNote;
    final sent = controller.sent[r.id];
    return Card(
      key: Key('review-${r.id}'),
      margin: const EdgeInsets.symmetric(vertical: 8),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (running)
              Text(
                r.status == SecurityReviewStatus.queued
                    ? l.reviewQueued
                    : l.reviewRunning(r.checks),
              ),
            if (r.status == SecurityReviewStatus.failed)
              SelectableText(
                [
                  l.reviewFailed,
                  reviewError(l, r.errorCode),
                  if (r.error.isNotEmpty) r.error,
                ].join(' '),
                style: TextStyle(color: theme.colorScheme.error),
              ),
            if (done) ...[
              Wrap(
                spacing: 8,
                runSpacing: 4,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  Tag(
                    label: reviewVerdict(l, r.verdict.wire).$1,
                    level: reviewVerdict(l, r.verdict.wire).$2,
                  ),
                  Text(
                    '${l.reviewConfidence(r.confidence)} · '
                    '${l.reviewChecks(r.checks)}',
                    style: muted,
                  ),
                ],
              ),
              const SizedBox(height: 8),
              SelectableText(r.summary),
              for (final w in r.warnings) ReviewWarning(code: w),
              if (r.statedVerdict != r.verdict.wire)
                Text(
                  l.reviewStated(
                    reviewVerdict(l, r.statedVerdict).$1,
                    r.statedConfidence,
                  ),
                  style: muted,
                ),
              if (r.reasons.isNotEmpty) ...[
                const SizedBox(height: 10),
                Text(l.reviewReasons, style: heading),
                for (final x in r.reasons) ...[
                  const SizedBox(height: 4),
                  SelectableText('• ${x.text}'),
                  Text(
                    x.supported
                        ? l.reviewFromChecks(x.checks.join(', '))
                        : l.reviewUnsupported,
                    style: x.supported
                        ? muted
                        : muted?.copyWith(color: theme.colorScheme.error),
                  ),
                ],
              ],
              if (r.todo.isNotEmpty) ...[
                const SizedBox(height: 10),
                Text(l.reviewTodo, style: heading),
                for (final (i, x) in r.todo.indexed)
                  Padding(
                    padding: const EdgeInsets.only(top: 4),
                    child: SelectableText('${i + 1}. $x'),
                  ),
              ],
              if (note != null && !controller.added.contains(r.id)) ...[
                const SizedBox(height: 10),
                Text(l.reviewSuggested, style: heading),
                SelectableText(note.text),
                Align(
                  alignment: Alignment.centerLeft,
                  child: TextButton(
                    key: Key('review-note-${r.id}'),
                    onPressed: controller.busy
                        ? null
                        : () => _addNote(context, r, note),
                    child: Text(l.reviewAddNote),
                  ),
                ),
              ],
            ],
            const SizedBox(height: 8),
            Text(
              [
                r.automatic
                    ? l.reviewByItself
                    : l.reviewAskedBy(
                        r.requestedByEmail.isEmpty
                            ? l.reviewSomebody
                            : r.requestedByEmail,
                      ),
                securityMoment(r.requestedAt),
                if (r.model.isNotEmpty) r.model,
                if (r.requests > 0)
                  l.reviewTokens(
                    formatCount(r.inputTokens),
                    formatCount(r.cachedTokens),
                    formatCount(r.outputTokens),
                  ),
              ].join(' · '),
              style: muted,
            ),
            if (!running && sent == null)
              Align(
                alignment: Alignment.centerLeft,
                child: TextButton(
                  key: Key('review-sent-${r.id}'),
                  onPressed: controller.busy
                      ? null
                      : () => controller.showSent(r.id),
                  child: Text(l.reviewShowSent),
                ),
              ),
            if (sent != null)
              ReviewSteps(id: r.id, steps: sent, first: l.reviewToolFinding),
          ],
        ),
      ),
    );
  }

  Future<void> _addNote(
    BuildContext context,
    SecurityReview r,
    SecurityReviewNoteDraft note,
  ) async {
    final l = L.of(context);
    final messenger = ScaffoldMessenger.of(context);
    final ok = await confirmSecurity(
      context,
      title: l.reviewNoteTitle,
      body: '${note.text}\n\n${note.scopeValue}',
      action: l.reviewAddNote,
    );
    if (ok && await controller.addNote(r)) {
      messenger.showSnackBar(SnackBar(content: Text(l.reviewNoteAdded)));
    }
  }
}

/// Whether reviews run, where the phone shows what watches the hosts.
class ReviewStatus extends StatelessWidget {
  const ReviewStatus({
    super.key,
    required this.controller,
    required this.session,
    required this.sections,
  });

  final SecurityReviewSettingsController controller;
  final SessionController session;
  final Sections sections;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: controller,
    builder: (context, _) {
      final v = controller.value;
      // The lists below say what went wrong; this is a line of its own only
      // when there is something to say.
      if (v == null || controller.notOffered) return const SizedBox.shrink();
      final l = L.of(context);
      final theme = Theme.of(context);
      final name = v.models
          .where((m) => m.id == v.model)
          .map((m) => m.name)
          .firstOrNull;
      // Who makes the reviews; an older server only knows its own way.
      final own = v.provider == 'own' ? v.own : null;
      final lines = [
        if (own == null && v.apiKeyUnreadable)
          l.reviewErrorKeyUnreadable
        else if (!v.active)
          l.reviewOff
        else ...[
          if (own == null)
            l.reviewStateOn(name ?? v.model)
          else
            l.reviewStateOwn,
          if (own != null)
            reviewerProblem(l, own.problem.isEmpty ? 'ready' : own.problem),
          v.automatic ? l.reviewStateAutomatic : l.reviewStateManual,
          if (v.questions != null)
            v.questions! ? l.reviewStateQuestions : l.reviewStateNoQuestions,
          l.reviewUsed(v.usedToday, v.dailyLimit),
          if ((own?.consentEmail ?? v.consentEmail).isNotEmpty)
            l.reviewStateConsent(own?.consentEmail ?? v.consentEmail),
        ],
        l.reviewStateWeb,
      ];
      return Padding(
        key: const Key('review-status'),
        padding: const EdgeInsets.only(bottom: 16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(l.reviewTitle, style: theme.textTheme.titleMedium),
            for (final x in lines) Text(x, style: theme.textTheme.bodySmall),
            // A server that does not know the setting has no questions either.
            if (v.questions != null)
              TextButton(
                key: const Key('review-questions'),
                onPressed: () => Navigator.of(context).push(
                  MaterialPageRoute<void>(
                    builder: (_) => SecurityQuestionsScreen(
                      session: session,
                      sections: sections,
                    ),
                  ),
                ),
                child: Text(l.questionsTitle),
              ),
          ],
        ),
      );
    },
  );
}
