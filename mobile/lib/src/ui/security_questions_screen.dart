// What people asked Claude in Telegram chats, and what it answered
// (docs/contracts/security-review.md, D-177). Read-only, and every text is
// drawn as plain text: an answer may repeat an attacker's words.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../sections.dart';
import '../security_review.dart';
import '../session.dart';
import '../usage.dart' show formatCount;
import 'list_scaffold.dart';
import 'security_labels.dart';
import 'security_review_section.dart';

class SecurityQuestionsScreen extends StatefulWidget {
  const SecurityQuestionsScreen({
    super.key,
    required this.session,
    required this.sections,
  });

  final SessionController session;
  final Sections sections;

  @override
  State<SecurityQuestionsScreen> createState() =>
      _SecurityQuestionsScreenState();
}

class _SecurityQuestionsScreenState extends State<SecurityQuestionsScreen> {
  late final _c = SecurityQuestionsController(widget.sections.client);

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

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(l.questionsTitle)),
      body: ListenableBuilder(
        listenable: _c,
        builder: (context, _) => ListScreen<SecurityQuestion>(
          controller: _c,
          baseUrl: widget.session.baseUrl ?? '',
          emptyTitle: _c.notOffered ? l.serverNotOffered : l.questionsEmpty,
          search: Text(
            l.questionsHint,
            style: theme.textTheme.bodySmall?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
          itemBuilder: (context, i) => _question(context, l, _c.items[i]),
        ),
      ),
    );
  }

  Widget _question(BuildContext context, L l, SecurityQuestion q) {
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final running =
        q.status == SecurityQuestionStatus.queued ||
        q.status == SecurityQuestionStatus.running;
    final sent = _c.sent[q.id];
    return Card(
      key: Key('question-${q.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            SelectableText(q.question, style: theme.textTheme.titleSmall),
            const SizedBox(height: 6),
            if (running) Text(l.reviewRunning(q.checks)),
            if (q.status == SecurityQuestionStatus.failed)
              Text(
                '${l.questionsFailed} ${reviewError(l, q.errorCode)}',
                style: TextStyle(color: theme.colorScheme.error),
              ),
            if (q.answer.isNotEmpty) SelectableText(q.answer),
            for (final w in q.warnings) ReviewWarning(code: w),
            const SizedBox(height: 6),
            Text(
              [
                q.askedByEmail.isEmpty ? l.securityOwnerGone : q.askedByEmail,
                securityMoment(q.askedAt),
                if (q.channel.isNotEmpty) q.channel,
                if (q.model.isNotEmpty) q.model,
                if (q.requests > 0)
                  l.reviewTokens(
                    formatCount(q.inputTokens),
                    formatCount(q.cachedTokens),
                    formatCount(q.outputTokens),
                  ),
              ].join(' · '),
              style: muted,
            ),
            if (!running && sent == null)
              Align(
                alignment: Alignment.centerLeft,
                child: TextButton(
                  key: Key('question-sent-${q.id}'),
                  onPressed: _c.busy ? null : () => _c.showSent(q.id),
                  child: Text(l.questionsShow),
                ),
              ),
            if (sent != null) ...[
              for (final f in q.facts) ...[
                const SizedBox(height: 4),
                SelectableText('• ${f.text}'),
                Text(
                  f.supported
                      ? l.reviewFromChecks(f.checks.join(', '))
                      : l.reviewUnsupported,
                  style: muted,
                ),
              ],
              ReviewSteps(id: q.id, steps: sent, first: l.reviewToolQuestion),
            ],
          ],
        ),
      ),
    );
  }
}
