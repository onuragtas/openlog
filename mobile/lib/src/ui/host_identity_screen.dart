// Host identity: whether a machine's data is proven to come from it.
//
// Read only. Which key speaks for a machine is decided in the web console:
// the server takes that decision from a browser session only, so that a
// stolen phone cannot make it (host-identity.md).
//
// Names, ids and addresses come from the machines themselves, so they are
// shown as plain text.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../host_identity.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'list_scaffold.dart';
import 'sections_screen.dart';
import 'severity.dart';

String hostIdentityLabel(L l, HostIdentityVerdict v) => switch (v) {
  HostIdentityVerdict.off => l.identityVerdictOff,
  HostIdentityVerdict.none => l.identityVerdictNone,
  HostIdentityVerdict.pending => l.identityVerdictPending,
  HostIdentityVerdict.revoked => l.identityVerdictRevoked,
  HostIdentityVerdict.failing => l.identityVerdictFailing,
  HostIdentityVerdict.verified => l.identityVerdictVerified,
  HostIdentityVerdict.waiting => l.identityVerdictWaiting,
};

String _explain(L l, HostIdentityVerdict v) => switch (v) {
  HostIdentityVerdict.off => l.identityExplainOff,
  HostIdentityVerdict.none => l.identityExplainNone,
  HostIdentityVerdict.pending => l.identityExplainPending,
  HostIdentityVerdict.revoked => l.identityExplainRevoked,
  HostIdentityVerdict.failing => l.identityExplainFailing,
  HostIdentityVerdict.verified => l.identityExplainVerified,
  HostIdentityVerdict.waiting => l.identityExplainWaiting,
};

SeverityLevel _level(HostIdentityVerdict v) => switch (v) {
  HostIdentityVerdict.verified => SeverityLevel.good,
  HostIdentityVerdict.pending ||
  HostIdentityVerdict.failing => SeverityLevel.warning,
  HostIdentityVerdict.revoked => SeverityLevel.critical,
  _ => SeverityLevel.unknown,
};

// A newer server may count something this version has no words for: its own
// word is better than none.
String _reason(L l, String reason) => switch (reason) {
  'unsigned' => l.identityReasonUnsigned,
  'key_mismatch' => l.identityReasonKeyMismatch,
  'revoked' => l.identityReasonRevoked,
  'bad_signature' => l.identityReasonBadSignature,
  'replay' => l.identityReasonReplay,
  'clock_skew' => l.identityReasonClockSkew,
  'payload_mismatch' => l.identityReasonPayloadMismatch,
  _ => reason,
};

String _keyStatus(L l, String status) => switch (status) {
  'pending' => l.identityKeyPending,
  'rejected' => l.identityKeyRejected,
  'replaced' => l.identityKeyReplaced,
  _ => status,
};

/// Whether somebody has to look: another key wants to be this host, its own was
/// taken away, its data fails the check, or its passwords wait for an approval.
bool hostIdentityNeedsAttention(
  HostIdentityMode mode,
  HostIdentityHost? host,
) => switch (hostIdentityVerdict(mode, host, DateTime.now())) {
  HostIdentityVerdict.pending ||
  HostIdentityVerdict.revoked ||
  HostIdentityVerdict.failing => true,
  _ => mode != HostIdentityMode.off && host?.passwordsAllowed == false,
};

/// The verdict as one word, for a page where all is well.
class HostIdentityMark extends StatelessWidget {
  const HostIdentityMark({super.key, required this.mode, required this.host});

  final HostIdentityMode mode;
  final HostIdentityHost? host;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final verdict = hostIdentityVerdict(mode, host, DateTime.now());
    return Semantics(
      label: l.identityTitle,
      child: Tag(
        key: const Key('host-identity-mark'),
        label: hostIdentityLabel(l, verdict),
        level: _level(verdict),
      ),
    );
  }
}

/// One host's identity: the verdict in words, its key, the other keys that
/// signed for it and the requests that failed a check.
class HostIdentityView extends StatelessWidget {
  const HostIdentityView({super.key, required this.mode, required this.host});

  final HostIdentityMode mode;
  final HostIdentityHost? host;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final mono = theme.textTheme.bodySmall?.copyWith(fontFamily: 'monospace');
    final verdict = hostIdentityVerdict(mode, host, DateTime.now());
    final h = verdict == HostIdentityVerdict.off ? null : host;
    String seen(int requests, DateTime at, String address) => [
      l.identityRequests(requests),
      relativeTimeOf(l, at),
      if (address.isNotEmpty) address,
    ].join(' · ');

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Tag(label: hostIdentityLabel(l, verdict), level: _level(verdict)),
        const SizedBox(height: 6),
        Text(_explain(l, verdict), style: muted),
        if (h != null) ...[
          const SizedBox(height: 10),
          Text(l.identityFingerprint, style: muted),
          SelectableText(groupFingerprint(h.fingerprint), style: mono),
          const SizedBox(height: 4),
          Text(switch (h.lastVerifiedAt) {
            final at? => l.identityLastVerified(relativeTimeOf(l, at)),
            null => l.identityNeverVerified,
          }, style: muted),
          // Null: an older server, which sends them to every host.
          if (h.status == 'active' && h.passwordsAllowed != null)
            Text(
              h.passwordsAllowed!
                  ? l.identityPasswordsSent
                  : l.identityPasswordsWithheld,
              key: const Key('identity-passwords'),
              style: muted,
            ),
          if (h.otherKeys.isNotEmpty) ...[
            const SizedBox(height: 12),
            Text(l.identityOtherKeys, style: theme.textTheme.titleSmall),
            for (final k in h.otherKeys) ...[
              const SizedBox(height: 8),
              Tag(
                label: _keyStatus(l, k.status),
                level: k.status == 'pending'
                    ? SeverityLevel.warning
                    : SeverityLevel.unknown,
              ),
              const SizedBox(height: 4),
              SelectableText(groupFingerprint(k.fingerprint), style: mono),
              Text(seen(k.requests, k.lastSeenAt, k.lastAddress), style: muted),
            ],
          ],
          if (h.failures.isNotEmpty) ...[
            const SizedBox(height: 12),
            Text(l.identityFailures, style: theme.textTheme.titleSmall),
            for (final f in h.failures) ...[
              const SizedBox(height: 6),
              Text(_reason(l, f.reason), style: theme.textTheme.bodySmall),
              Text(seen(f.requests, f.lastAt, f.lastAddress), style: muted),
            ],
          ],
        ],
      ],
    );
  }
}

/// The fleet screen's line about it: the mode, and what waits for somebody.
class HostIdentityTile extends StatelessWidget {
  const HostIdentityTile({
    super.key,
    required this.overview,
    required this.onOpen,
  });

  final HostIdentityOverview overview;
  final VoidCallback onOpen;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final pending = overview.counts.pending;
    return ListTile(
      key: const Key('fleet-host-identity'),
      contentPadding: EdgeInsets.zero,
      leading: const Icon(Icons.fingerprint),
      title: Text(l.identityTitle),
      subtitle: Text(
        pending > 0 ? l.identityWaitingShort(pending) : _mode(l, overview.mode),
        style: pending > 0
            ? TextStyle(
                color: severityTextColor(context, SeverityLevel.warning),
              )
            : null,
      ),
      trailing: const Icon(Icons.chevron_right),
      onTap: onOpen,
    );
  }
}

String _mode(L l, HostIdentityMode mode) => switch (mode) {
  HostIdentityMode.off => l.identityModeOff,
  HostIdentityMode.observe => l.identityModeObserve,
  HostIdentityMode.enforce => l.identityModeEnforce,
  HostIdentityMode.unknown => '',
};

Future<void> openHostIdentities(
  BuildContext context, {
  required SessionController session,
  required OpenlogClient client,
}) => Navigator.of(context).push(
  MaterialPageRoute<void>(
    builder: (_) => HostIdentitiesScreen(
      session: session,
      controller: HostIdentitiesController(client),
    ),
  ),
);

/// Every host with a key, those that wait for a decision first.
class HostIdentitiesScreen extends StatefulWidget {
  const HostIdentitiesScreen({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;

  /// Made for this screen, and disposed with it.
  final HostIdentitiesController controller;

  @override
  State<HostIdentitiesScreen> createState() => _HostIdentitiesScreenState();
}

class _HostIdentitiesScreenState extends State<HostIdentitiesScreen> {
  @override
  void dispose() {
    widget.controller.dispose();
    super.dispose();
  }

  String _state(L l, String state) => switch (state) {
    'pending' => l.identityPending,
    'unapproved' => l.identityUnapproved,
    'failing' => l.identityFailing,
    'revoked' => l.identityRevoked,
    _ => l.identityAll,
  };

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = widget.controller;
    return Scaffold(
      appBar: AppBar(title: Text(l.identityTitle)),
      body: SectionBody<HostIdentityHost>(
        session: widget.session,
        controller: c,
        searchKey: 'host-identity-search',
        searchHint: (l) => l.identitySearch,
        active: true,
        emptyTitle: (l) =>
            c.state == 'pending' ? l.identityEmptyPending : l.identityEmpty,
        header: ListenableBuilder(
          listenable: c,
          builder: (context, _) => Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              if (c.overview case final o?) ...[
                Text(_mode(l, o.mode)),
                const SizedBox(height: 10),
                Wrap(
                  spacing: 20,
                  runSpacing: 8,
                  children: [
                    for (final (label, value) in [
                      (l.identityActive, o.counts.active),
                      (l.identityPending, o.counts.pending),
                      if (o.counts.unapproved case final n?)
                        (l.identityUnapproved, n),
                      (l.identityFailing, o.counts.failing),
                      (l.identityRevoked, o.counts.revoked),
                      (l.identityUnenrolled, o.counts.unenrolled),
                    ])
                      Stat(label: label, value: '$value'),
                  ],
                ),
                const SizedBox(height: 10),
              ],
              Wrap(
                spacing: 8,
                children: [
                  for (final state in hostIdentityStates)
                    ChoiceChip(
                      key: Key(
                        'identity-filter-${state.isEmpty ? 'all' : state}',
                      ),
                      label: Text(_state(l, state)),
                      selected: c.state == state,
                      onSelected: (_) {
                        if (c.state == state) return;
                        c.state = state;
                        c.refresh();
                      },
                    ),
                ],
              ),
              const SizedBox(height: 10),
            ],
          ),
        ),
        card: (context, h) => Padding(
          key: Key('identity-${h.hostId}'),
          padding: const EdgeInsets.symmetric(vertical: 12),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                h.hostName.isEmpty ? h.hostId : h.hostName,
                style: Theme.of(context).textTheme.titleMedium,
              ),
              if (h.hostName.isNotEmpty)
                Text(h.hostId, style: Theme.of(context).textTheme.bodySmall),
              const SizedBox(height: 6),
              HostIdentityView(
                mode: c.overview?.mode ?? HostIdentityMode.unknown,
                host: h,
              ),
            ],
          ),
        ),
      ),
    );
  }
}
