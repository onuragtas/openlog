// The reviewer of the installation (docs/contracts/security-review.md §11,
// D-184): whether it is there, what is missing, and the command for what only a
// person at the server can do. Of the tool's sign-in openlog knows no more than
// yes or no.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../reviewer_setup.dart';
import '../session.dart';
import '../update_commands.dart';
import 'form_parts.dart';
import 'security_labels.dart';
import 'security_review_section.dart' show reviewError, reviewerProblem;
import 'severity.dart';
import 'step_up_sheet.dart';
import 'vuln_work.dart' show CommandBox;

class OwnReviewer extends StatelessWidget {
  const OwnReviewer({
    super.key,
    required this.session,
    required this.client,
    required this.own,
    required this.saved,
    required this.onTested,
  });

  final SessionController session;
  final OpenlogClient client;
  final SecurityOwnReviewer own;

  /// This is what the server uses, and not only a choice in the form.
  final bool saved;
  final Future<void> Function() onTested;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final connected = own.reviewers.where((r) => r.connected).toList();
    if (own.setUp && !own.available) {
      return NoteBox(
        key: const Key('own-reviewer'),
        text: l.ownReviewerNotAllowed,
        warning: true,
      );
    }
    if (!own.setUp || connected.isEmpty) {
      return Column(
        key: const Key('own-reviewer'),
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          NoteBox(
            text: own.setUp ? l.ownReviewerNotConnected : l.ownReviewerNotSetUp,
            warning: true,
          ),
          CommandBox(
            noticeCommand('compose_changes_pending', null)!.command,
            label: l.ownReviewerCommand,
          ),
          const SizedBox(height: 6),
          Text(l.ownReviewerInstallerHint, style: mutedText(context)),
        ],
      );
    }
    return Column(
      key: const Key('own-reviewer'),
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final r in connected)
          _ReviewerCard(
            key: ValueKey(r.instance),
            session: session,
            client: client,
            reviewer: r,
            saved: saved,
            onTested: onTested,
          ),
      ],
    );
  }
}

class _ReviewerCard extends StatefulWidget {
  const _ReviewerCard({
    super.key,
    required this.session,
    required this.client,
    required this.reviewer,
    required this.saved,
    required this.onTested,
  });

  final SessionController session;
  final OpenlogClient client;
  final SecurityReviewer reviewer;
  final bool saved;
  final Future<void> Function() onTested;

  @override
  State<_ReviewerCard> createState() => _ReviewerCardState();
}

class _ReviewerCardState extends State<_ReviewerCard>
    with Changes<_ReviewerCard> {
  /// The reviewer makes the test, and the settings say how it ended.
  Future<void> _try() async {
    final r = await run(widget.client.testSecurityReviewSettings);
    if (r != null) await widget.onTested();
  }

  String _failed(L l, String code) {
    final state = reviewerProblem(l, code);
    return state == code ? reviewError(l, code) : state;
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = mutedText(context);
    final r = widget.reviewer;
    final claude = r.tool == 'claude-code';
    final working = r.state == 'ready' || r.state == 'busy_machine';
    final signIn = reviewerCommand(r.instance, 'sign-in');
    final status = reviewerCommand(r.instance, 'status');
    final lastJob = r.lastJobAt;
    final test = r.test;
    final testing = test != null && test.finishedAt == null;
    return Card(
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Wrap(
              spacing: 8,
              runSpacing: 4,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                // install_failed is a sentence, which a Tag would not wrap.
                if (r.state == 'install_failed')
                  Text(
                    reviewerProblem(l, r.state),
                    style: TextStyle(color: theme.colorScheme.error),
                  )
                else
                  Tag(
                    label: reviewerProblem(l, r.state),
                    level: working ? SeverityLevel.good : SeverityLevel.warning,
                  ),
                Text(r.instance),
              ],
            ),
            const SizedBox(height: 8),
            if (claude) ...[
              Text(
                'Claude Code: '
                '${r.toolVersion.isEmpty ? l.ownReviewerNotInstalled : r.toolVersion}',
              ),
              if ((working || r.state == 'signed_out') &&
                  r.toolVersion.isNotEmpty)
                Text(
                  '${l.ownReviewerSignedIn}: '
                  '${working ? l.ownReviewerYes : l.ownReviewerNo}',
                ),
            ],
            Text(
              '${l.ownReviewerLastJob}: '
              '${lastJob == null ? l.ownReviewerNever : securityMoment(lastJob)}',
            ),
            if (r.state == 'idle') ...[
              const SizedBox(height: 8),
              Text(l.ownReviewerIdle, style: muted),
            ],
            if (claude &&
                const {
                  'signed_out',
                  'idle',
                  'not_installed',
                  'installing',
                }.contains(r.state)) ...[
              const SizedBox(height: 10),
              Text(l.ownReviewerSignIn),
              if (signIn != null)
                CommandBox(
                  signIn,
                  key: const Key('reviewer-sign-in'),
                  label: l.ownReviewerCommand,
                )
              else
                Text(l.ownReviewerNoCommand),
              const SizedBox(height: 6),
              Text(l.ownReviewerSignInHint, style: muted),
            ],
            if ((r.state == 'tool_failed' || r.state == 'install_failed') &&
                status != null)
              CommandBox(status, label: l.ownReviewerCommand),
            if (widget.saved) ...[
              const SizedBox(height: 10),
              if (canStepUp(widget.session))
                Align(
                  alignment: AlignmentDirectional.centerStart,
                  child: OutlinedButton(
                    key: const Key('reviewer-test'),
                    onPressed: busy || testing ? null : _try,
                    child: Text(l.ownReviewerTest),
                  ),
                ),
              ChangeFailure(failure: failure, session: widget.session),
              if (test != null && (testing || !test.ok || working))
                Padding(
                  key: const Key('reviewer-test-result'),
                  padding: const EdgeInsets.only(top: 8),
                  child: Text(
                    testing
                        ? l.ownReviewerTesting
                        : test.ok
                        ? l.reviewSettingsTestOk(
                            test.model.isEmpty ? r.tool : test.model,
                            (test.milliseconds / 1000).toStringAsFixed(1),
                          )
                        : _failed(l, test.errorCode),
                    style: testing
                        ? muted
                        : test.ok
                        ? null
                        : TextStyle(color: theme.colorScheme.error),
                  ),
                ),
            ],
            const SizedBox(height: 8),
            Text(l.ownReviewerTestHint, style: muted),
          ],
        ),
      ),
    );
  }
}
