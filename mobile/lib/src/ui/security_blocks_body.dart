// Addresses blocked at the firewall: who blocked them, why, until when, and
// whether the firewall did it. Approving one is in block_form_screen.dart.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../rule_text.dart';
import '../security.dart';
import 'block_form_screen.dart';
import 'list_scaffold.dart';
import 'security_labels.dart';
import 'security_section.dart';
import 'severity.dart';
import 'step_up_sheet.dart';

/// What a block is doing at one firewall. A list that the firewall fetches is
/// only as fresh as its last fetch, and the words say so.
(String, SeverityLevel) blockStateLabel(L l, SecurityBlockTarget t) {
  final feed = t.kind.wire == 'feed';
  return switch (t.state.wire) {
    'pending' => (
      feed ? l.securityBlockFeedPending : l.securityBlockPending,
      SeverityLevel.info,
    ),
    'applied' => (
      feed ? l.securityBlockFeedApplied : l.securityBlockApplied,
      SeverityLevel.good,
    ),
    'foreign' => (l.securityBlockForeign, SeverityLevel.good),
    'gone' => (l.securityBlockGone, SeverityLevel.warning),
    'removing' => (
      feed ? l.securityBlockFeedRemoving : l.securityBlockRemoving,
      SeverityLevel.info,
    ),
    'removed' => (l.securityBlockRemoved, SeverityLevel.unknown),
    'abandoned' => (l.securityBlockAbandoned, SeverityLevel.warning),
    final other => (other, SeverityLevel.unknown),
  };
}

class SecurityBlocksBody extends SecurityTabBody {
  const SecurityBlocksBody({
    super.key,
    required super.session,
    required super.sections,
    required super.active,
  });

  @override
  State<SecurityBlocksBody> createState() => _SecurityBlocksBodyState();
}

class _SecurityBlocksBodyState extends SecurityTabState<SecurityBlocksBody> {
  @override
  void loadIfNeeded() {
    final c = widget.sections.securityBlocks;
    if (!c.loaded && !c.loadingFirst) c.refresh();
  }

  void _show({required bool ended}) {
    final c = widget.sections.securityBlocks;
    if (c.ended == ended) return;
    c.ended = ended;
    c.refresh();
  }

  /// A new block, or another approval for [b], which is there already.
  Future<void> _block([SecurityBlock? b]) async {
    final done = await blockAddress(
      context,
      widget.session,
      widget.sections.client,
      address: b?.address ?? '',
      reason: b?.reason ?? '',
      findingId: b?.findingId ?? '',
      firewallIds: [for (final t in b?.firewalls ?? const []) t.firewallId],
      renew: b != null,
    );
    if (done && mounted) await widget.sections.securityBlocks.refresh();
  }

  Future<void> _unblock(SecurityBlock b) async {
    final l = L.of(context);
    final sure = await confirmSecurity(
      context,
      title: l.securityUnblockTitle(b.address),
      body: l.securityUnblockBody,
      action: l.securityUnblock,
    );
    if (sure) await widget.sections.securityBlocks.unblock(b.id);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = widget.sections.securityBlocks;
    return ListenableBuilder(
      listenable: c,
      builder: (context, _) => ListScreen<SecurityBlock>(
        controller: c,
        baseUrl: widget.session.baseUrl ?? '',
        emptyTitle: c.notOffered
            ? l.serverNotOffered
            : c.failure != null
            ? l.securityNotLoaded
            : c.ended
            ? l.securityBlocksEmptyEnded
            : l.securityBlocksEmpty,
        search: c.notOffered
            ? null
            : Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    l.securityBlocksHint,
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                  const SizedBox(height: 6),
                  Wrap(
                    spacing: 8,
                    children: [
                      ChoiceChip(
                        key: const Key('security-blocks-active'),
                        label: Text(l.securityBlocksActive),
                        selected: !c.ended,
                        onSelected: (_) => _show(ended: false),
                      ),
                      ChoiceChip(
                        key: const Key('security-blocks-ended'),
                        label: Text(l.securityBlocksEnded),
                        selected: c.ended,
                        onSelected: (_) => _show(ended: true),
                      ),
                    ],
                  ),
                  if (canStepUp(widget.session))
                    TextButton.icon(
                      key: const Key('security-block-new'),
                      onPressed: _block,
                      icon: const Icon(Icons.block_outlined, size: 18),
                      label: Text(l.blockingBlockAddress),
                    ),
                ],
              ),
        itemBuilder: (context, i) => _card(context, l, c, c.items[i]),
      ),
    );
  }

  Widget _card(
    BuildContext context,
    L l,
    SecurityBlocksController c,
    SecurityBlock b,
  ) {
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    // A block that has ended and is still at a firewall is in the first list.
    final endedAt = b.endedAt;
    final reason = switch (b.endReason.wire) {
      'expired' => l.securityBlockExpired,
      'unblocked' => l.securityBlockUnblocked,
      'renewed' => l.securityBlockRenewed,
      'protected' => l.securityBlockProtected,
      _ => '',
    };
    return Card(
      key: Key('block-${b.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 6),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            SelectableText(b.address, style: theme.textTheme.titleSmall),
            const SizedBox(height: 4),
            Text(b.reason, style: theme.textTheme.bodyMedium),
            if (b.findingTitle.isNotEmpty)
              Text(
                findingTitle(b.findingTitle, l.localeName),
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: muted,
              ),
            const SizedBox(height: 6),
            for (final t in b.firewalls) ...[
              Wrap(
                spacing: 6,
                runSpacing: 4,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  Text(t.name, style: theme.textTheme.bodySmall),
                  Tag(
                    label: blockStateLabel(l, t).$1,
                    level: t.error.isEmpty
                        ? blockStateLabel(l, t).$2
                        : SeverityLevel.warning,
                  ),
                ],
              ),
              if (t.error.isNotEmpty) Text(t.error, style: muted),
              const SizedBox(height: 4),
            ],
            Text(
              [
                l.securityBlockBy(
                  b.createdByEmail.isEmpty
                      ? l.securityOwnerGone
                      : b.createdByEmail,
                ),
                endedAt == null
                    ? l.securityBlockUntil(securityMoment(b.expiresAt))
                    : l.securityBlockEndedOn(securityMoment(endedAt)),
                if (reason.isNotEmpty) reason,
              ].join(' · '),
              style: muted,
            ),
            Wrap(
              children: [
                if (b.findingId.isNotEmpty)
                  TextButton(
                    key: Key('block-open-${b.id}'),
                    onPressed: () => openSecurityFinding(
                      context,
                      widget.session,
                      widget.sections,
                      b.findingId,
                    ),
                    child: Text(l.securityOpenFinding),
                  ),
                if (endedAt == null && canStepUp(widget.session))
                  TextButton(
                    key: Key('block-renew-${b.id}'),
                    onPressed: c.ending != null ? null : () => _block(b),
                    child: Text(l.blockingRenew),
                  ),
                if (endedAt == null)
                  TextButton(
                    key: Key('block-end-${b.id}'),
                    onPressed: c.ending != null ? null : () => _unblock(b),
                    child: Text(l.securityUnblock),
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
