// Host identity: whether a machine's data is proven to come from it, and the
// decisions about it: which key speaks for a machine, and what happens to data
// without its signature (host-identity.md).
//
// Names, ids and addresses come from the machines themselves, so they are
// shown as plain text.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../host_identity.dart';
import '../roles.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'form_parts.dart';
import 'list_scaffold.dart';
import 'sections_screen.dart';
import 'security_labels.dart' show confirmSecurity;
import 'severity.dart';
import 'step_up_sheet.dart';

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
    return Tag(
      key: const Key('host-identity-mark'),
      label: '${l.identityTitle}: ${hostIdentityLabel(l, verdict)}',
      level: _level(verdict),
    );
  }
}

/// One host's identity: the verdict in words, its key, the other keys that
/// signed for it and the requests that failed a check.
class HostIdentityView extends StatelessWidget {
  const HostIdentityView({
    super.key,
    required this.mode,
    required this.host,
    this.decide,
  });

  final HostIdentityMode mode;
  final HostIdentityHost? host;

  /// Carries a decision out, and is null where none may be taken.
  final Future<void> Function(Future<void> Function(OpenlogClient client) what)?
  decide;

  /// A decision about one key, which the button names. The question says what
  /// it does: none of them is undone by tapping again.
  Widget _button(
    BuildContext context,
    String key,
    String label,
    String confirm,
    String about,
    Future<void> Function(OpenlogClient client) what,
  ) => OutlinedButton(
    key: Key('identity-$key'),
    onPressed: () async {
      if (await confirmSecurity(
        context,
        title: '$label?',
        body: about,
        action: confirm,
      )) {
        await decide!(what);
      }
    },
    child: Text(label),
  );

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
          Text(
            [
              '${l.identityBound} ${relativeTimeOf(l, h.enrolledAt)}',
              h.approvedAt == null
                  ? l.identityFirstUse
                  : l.identityApprovedBy(h.approvedByEmail ?? '–'),
              if (h.enrolledFrom.isNotEmpty) h.enrolledFrom,
            ].join(' · '),
            style: muted,
          ),
          if (h.revokedAt case final at?)
            Text(
              '${l.identityRevokedAt} ${relativeTimeOf(l, at)}',
              style: muted,
            ),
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
            if (h.otherKeys.any((k) => k.status == 'pending'))
              Text(l.identityOtherKeysHint, style: muted),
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
              if (decide != null)
                Wrap(
                  spacing: 8,
                  children: [
                    _button(
                      context,
                      'approve-${k.fingerprint}',
                      l.identityApprove,
                      l.identityApproveConfirm,
                      '${l.identityOtherKeysHint}\n\n${groupFingerprint(k.fingerprint)}',
                      (c) => c.approveHostKey(h.hostId, k.fingerprint),
                    ),
                    if (k.status == 'pending')
                      _button(
                        context,
                        'reject-${k.fingerprint}',
                        l.identityReject,
                        l.identityRejectConfirm,
                        groupFingerprint(k.fingerprint),
                        (c) => c.rejectHostKey(h.hostId, k.fingerprint),
                      ),
                  ],
                ),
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
          if (decide != null) ...[
            const SizedBox(height: 10),
            Wrap(
              spacing: 8,
              children: [
                if (h.status == 'active' && h.passwordsAllowed == false)
                  _button(
                    context,
                    'approve-host',
                    l.identityApproveHost,
                    l.identityApproveConfirm,
                    '${l.identityPasswordsWithheld}\n\n${groupFingerprint(h.fingerprint)}',
                    (c) => c.approveHostKey(h.hostId, h.fingerprint),
                  ),
                if (h.status == 'active')
                  _button(
                    context,
                    'revoke',
                    l.identityRevoke,
                    l.identityRevokeConfirm,
                    '${l.identityExplainRevoked}\n\n${groupFingerprint(h.fingerprint)}',
                    (c) => c.revokeHostKey(h.hostId, h.fingerprint),
                  ),
                _button(
                  context,
                  'forget',
                  l.identityForget,
                  l.identityForgetConfirm,
                  h.hostName.isEmpty ? h.hostId : h.hostName,
                  (c) => c.forgetHostIdentity(h.hostId),
                ),
              ],
            ),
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

String _modeHelp(L l, HostIdentityMode mode) => switch (mode) {
  HostIdentityMode.off => l.identityModeHelpOff,
  HostIdentityMode.observe => l.identityModeHelpObserve,
  HostIdentityMode.enforce => l.identityModeHelpEnforce,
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

class _HostIdentitiesScreenState extends State<HostIdentitiesScreen>
    with Changes<HostIdentitiesScreen> {
  /// The mode that was picked and not saved yet.
  HostIdentityMode? _draft;

  Future<void> _decide(Future<void> Function(OpenlogClient) what) async {
    if (await run<void>(() => what(widget.controller.client)) != null) {
      await widget.controller.refresh();
    }
  }

  Future<void> _saveMode(HostIdentityMode mode) async {
    final l = L.of(context);
    if (!await confirmSecurity(
      context,
      title: l.identitySaveMode,
      body: _modeHelp(l, mode),
      action: switch (mode) {
        HostIdentityMode.off => l.identitySaveModeConfirmOff,
        HostIdentityMode.observe => l.identitySaveModeConfirmObserve,
        _ => l.identitySaveModeConfirmEnforce,
      },
    )) {
      return;
    }
    await _decide((c) => c.setHostIdentityMode(mode.wire));
    if (mounted && failure == null) setState(() => _draft = null);
  }

  List<Widget> _modes(L l, HostIdentityOverview o) {
    final next = _draft ?? o.mode;
    final counts = o.counts;
    return [
      ChoiceField<HostIdentityMode>(
        key: const Key('identity-mode'),
        label: l.identityMode,
        helper: _modeHelp(l, next),
        value: next,
        options: [
          (HostIdentityMode.off, l.identityModesOff),
          (HostIdentityMode.observe, l.identityModesObserve),
          (HostIdentityMode.enforce, l.identityModesEnforce),
        ],
        onChanged: busy ? null : (m) => setState(() => _draft = m),
      ),
      // What enforce would refuse today, before it does.
      if (next == HostIdentityMode.enforce &&
          o.mode != HostIdentityMode.enforce &&
          counts.failing + counts.pending > 0)
        Padding(
          padding: const EdgeInsets.only(top: 8),
          child: NoteBox(
            key: const Key('identity-enforce-warning'),
            warning: true,
            text: l.identityEnforceWarning(
              '${counts.failing}',
              '${counts.pending}',
            ),
          ),
        ),
      if (next != o.mode)
        Padding(
          padding: const EdgeInsets.only(top: 8),
          child: FilledButton(
            key: const Key('identity-mode-save'),
            onPressed: busy ? null : () => _saveMode(next),
            child: Text(l.identitySaveMode),
          ),
        ),
    ];
  }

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
    final manager = can(widget.session.me?.role, 'fleet.manage');
    final manages = manager && canStepUp(widget.session);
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
              Text(l.identityDescription, style: mutedText(context)),
              const SizedBox(height: 12),
              if (manager) StepUpNote(session: widget.session),
              ChangeFailure(failure: failure, session: widget.session),
              if (c.overview case final o?) ...[
                if (manages) ..._modes(l, o) else Text(_mode(l, o.mode)),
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
                decide: manages && !busy ? _decide : null,
              ),
            ],
          ),
        ),
      ),
    );
  }
}
