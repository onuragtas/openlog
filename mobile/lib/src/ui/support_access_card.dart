// Whether openlog support may look at this organization, and until when
// (D-105). Only owners allow it. Nothing is shown where the server has no such
// state.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../session.dart';
import '../step_up.dart';
import 'admin_edit_page.dart';
import 'form_parts.dart';
import 'step_up_sheet.dart';

class SupportAccessCard extends StatefulWidget {
  const SupportAccessCard({
    super.key,
    required this.session,
    required this.client,
  });

  final SessionController session;
  final OpenlogClient client;

  @override
  State<SupportAccessCard> createState() => _SupportAccessCardState();
}

class _SupportAccessCardState extends State<SupportAccessCard>
    with Changes<SupportAccessCard> {
  OrgSaaSState? _state;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    final (state, _) = await attempt(widget.client.orgSaaSState);
    if (mounted && state != null) setState(() => _state = state);
  }

  Future<void> _change(Future<OrgSaaSState> Function() change) async {
    final r = await run(change);
    if (r != null) setState(() => _state = r.$1);
  }

  Future<void> _end() async {
    final l = L.of(context);
    if (await confirmAction(
      context,
      title: l.supportTitle,
      body: l.supportRevokeBody,
      action: l.supportRevoke,
    )) {
      await _change(widget.client.endSupport);
    }
  }

  @override
  Widget build(BuildContext context) {
    final s = _state;
    if (s == null || s.supportSession != null) return const SizedBox.shrink();
    final l = L.of(context);
    final until = s.supportAccess?.until;
    return Card(
      key: const Key('support-access'),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(l.supportTitle, style: Theme.of(context).textTheme.titleSmall),
            const SizedBox(height: 4),
            Text(l.supportDescription, style: mutedText(context)),
            const SizedBox(height: 8),
            Text(
              until == null
                  ? l.supportInactive
                  : l.supportActive(dateTimeText(context, until)),
            ),
            const SizedBox(height: 8),
            if (!s.canManageSupportAccess)
              Text(l.supportOwnersOnly, style: mutedText(context))
            else if (!canStepUp(widget.session))
              StepUpNote(session: widget.session)
            else
              Wrap(
                spacing: 8,
                runSpacing: 4,
                children: [
                  for (final (time, label) in [
                    ('24h', l.supportGrant24h),
                    ('7d', l.supportGrant7d),
                  ])
                    OutlinedButton(
                      key: Key('support-$time'),
                      onPressed: busy
                          ? null
                          : () =>
                                _change(() => widget.client.allowSupport(time)),
                      child: Text(label),
                    ),
                  if (until != null)
                    TextButton(
                      key: const Key('support-end'),
                      onPressed: busy ? null : _end,
                      child: Text(l.supportRevoke),
                    ),
                ],
              ),
            ChangeFailure(failure: failure, session: widget.session),
          ],
        ),
      ),
    );
  }
}
