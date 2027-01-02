// The Outbound tab: where the hosts' programs may connect to. What was seen
// while the hosts were learning, for a person to decide, and what was decided.
// Programs and addresses come from the hosts, so they are only shown as text.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../roles.dart';
import '../security_sensor.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'failure_text.dart';
import 'list_scaffold.dart';
import 'security_labels.dart';
import 'security_section.dart';
import 'severity.dart';

/// How many cards of a group are drawn before somebody asks for more: the
/// allowlist comes whole and can be thousands long.
const _page = 50;

class SecurityOutboundBody extends SecurityTabBody {
  const SecurityOutboundBody({
    super.key,
    required super.session,
    required super.sections,
    required super.active,
  });

  @override
  State<SecurityOutboundBody> createState() => _SecurityOutboundBodyState();
}

class _SecurityOutboundBodyState
    extends SecurityTabState<SecurityOutboundBody> {
  int _proposed = _page;
  int _single = _page;
  int _rules = _page;

  SecurityOutboundController get _c => widget.sections.securityOutbound;
  bool get _mayWrite => can(widget.session.me?.role, 'security.write');

  @override
  void loadIfNeeded() {
    if (!_c.loaded && !_c.loadingFirst) _c.refresh();
  }

  Future<void> _delete(SecurityOutboundRulesItem r) async {
    final l = L.of(context);
    final sure = await confirmSecurity(
      context,
      title: l.outboundDeleteTitle,
      body: '${r.program}\n\n${l.outboundDeleteBody}',
      action: l.outboundDeleteConfirm,
    );
    if (sure) await _c.delete(r.id);
  }

  void _add() {
    _c.clearFailure();
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) =>
            OutboundRuleScreen(session: widget.session, controller: _c),
      ),
    );
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailBody<SecurityOutbound>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      builder: _content,
    ),
  );

  List<Widget> _content(BuildContext context, SecurityOutbound v) {
    final l = L.of(context);
    final muted = Theme.of(context).textTheme.bodySmall?.copyWith(
      color: Theme.of(context).colorScheme.onSurfaceVariant,
    );
    final proposed = _c.proposed;
    final single = _c.single;
    final picked = _c.selected.length;
    final idle = _mayWrite && !_c.busy;

    return [
      Text(l.outboundIntro, style: muted),
      SwitchListTile(
        key: const Key('outbound-alerts'),
        contentPadding: EdgeInsets.zero,
        title: Text(l.outboundAlerts),
        subtitle: Text(l.outboundAlertsHint),
        value: v.alertsEnabled,
        onChanged: idle ? _c.setAlerts : null,
      ),
      // Missing from older servers.
      if (v.learnedCounts != null)
        SwitchListTile(
          key: const Key('outbound-learned-counts'),
          contentPadding: EdgeInsets.zero,
          title: Text(l.outboundLearnedCounts),
          subtitle: Text(l.outboundLearnedCountsHint),
          value: v.learnedCounts!,
          onChanged: idle && v.alertsEnabled ? _c.setLearnedCounts : null,
        ),
      KeyValue(name: l.outboundLearning, value: '${v.hostsLearning}'),
      if ((v.hostsLearningUdp ?? 0) > 0)
        KeyValue(name: l.outboundLearningUdp, value: '${v.hostsLearningUdp}'),
      KeyValue(name: l.outboundLearned, value: '${v.hostsLearned}'),

      DetailSection(
        title: l.outboundProposed,
        children: [
          Text(
            proposed.isEmpty ? l.outboundNoProposals : l.outboundProposedHint,
            style: muted,
          ),
          if (proposed.isNotEmpty && _mayWrite) ...[
            CheckboxListTile(
              key: const Key('outbound-select-all'),
              contentPadding: EdgeInsets.zero,
              controlAffinity: ListTileControlAffinity.leading,
              title: Text(l.outboundSelectAll(proposed.length)),
              subtitle: Text(l.securitySelected(picked)),
              value: picked == proposed.length,
              onChanged: idle ? (on) => _c.selectAll(on ?? false) : null,
            ),
            Wrap(
              spacing: 8,
              runSpacing: 4,
              children: [
                FilledButton(
                  key: const Key('outbound-allow-selected'),
                  onPressed: idle && picked > 0
                      ? () => _c.decideSelected('allow')
                      : null,
                  child: Text(l.outboundAllowSelected),
                ),
                OutlinedButton(
                  key: const Key('outbound-reject-selected'),
                  onPressed: idle && picked > 0
                      ? () => _c.decideSelected('reject')
                      : null,
                  child: Text(l.outboundRejectSelected),
                ),
              ],
            ),
          ],
          for (final p in proposed.take(_proposed))
            _ProposalCard(
              proposal: p,
              host: _host(l, p.hostId, p.hosts),
              leading: !_mayWrite
                  ? null
                  : Checkbox(
                      key: Key('outbound-select-${p.program}-${p.port}'),
                      semanticLabel: p.program,
                      value: _c.selected.contains(proposalKey(p)),
                      onChanged: idle ? (_) => _c.toggle(p) : null,
                    ),
            ),
          _more(
            l,
            'outbound-more-proposed',
            proposed.length > _proposed,
            () => _proposed += _page,
          ),
        ],
      ),

      if (single.isNotEmpty)
        DetailSection(
          key: const Key('outbound-single'),
          title: l.outboundSingle,
          children: [
            Text(l.outboundSingleHint, style: muted),
            for (final p in single.take(_single))
              _ProposalCard(
                proposal: p,
                host: _host(l, p.hostId, p.hosts),
                actions: !_mayWrite
                    ? const []
                    : [
                        TextButton(
                          key: Key('outbound-allow-${p.program}-${p.port}'),
                          onPressed: idle ? () => _c.decide(p, 'allow') : null,
                          child: Text(l.outboundAllow),
                        ),
                        TextButton(
                          key: Key('outbound-reject-${p.program}-${p.port}'),
                          onPressed: idle ? () => _c.decide(p, 'reject') : null,
                          child: Text(l.outboundReject),
                        ),
                      ],
              ),
            _more(
              l,
              'outbound-more-single',
              single.length > _single,
              () => _single += _page,
            ),
          ],
        ),

      DetailSection(
        title: l.outboundRules,
        children: [
          Text(
            v.rules.isEmpty ? l.outboundNoRules : l.outboundRulesHint,
            style: muted,
          ),
          if (_mayWrite)
            TextButton.icon(
              key: const Key('outbound-add'),
              onPressed: idle ? _add : null,
              icon: const Icon(Icons.add, size: 18),
              label: Text(l.outboundFormTitle),
            ),
          for (final r in v.rules.take(_rules)) _ruleCard(context, l, r, muted),
          _more(
            l,
            'outbound-more-rules',
            v.rules.length > _rules,
            () => _rules += _page,
          ),
        ],
      ),
    ];
  }

  Widget _more(L l, String key, bool more, VoidCallback show) => !more
      ? const SizedBox.shrink()
      : Center(
          child: TextButton(
            key: Key(key),
            onPressed: () => setState(show),
            child: Text(l.outboundShowMore),
          ),
        );

  String _host(L l, String hostId, int? hosts) => hostId.isNotEmpty
      ? _c.hostName(hostId)
      : [
          l.outboundAllHosts,
          if (hosts != null) l.outboundSeenOn(hosts),
        ].join(' · ');

  Widget _ruleCard(
    BuildContext context,
    L l,
    SecurityOutboundRulesItem r,
    TextStyle? muted,
  ) {
    final theme = Theme.of(context);
    final (decision, level) = switch (r.decision) {
      SecurityOutboundRulesItemDecision.allow => (
        l.outboundAllowed,
        SeverityLevel.good,
      ),
      SecurityOutboundRulesItemDecision.reject => (
        l.outboundRejected,
        SeverityLevel.critical,
      ),
      _ => (r.decision.wire, SeverityLevel.unknown),
    };
    return Card(
      key: Key('outbound-rule-${r.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 6),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(r.program, style: theme.textTheme.titleSmall),
            const SizedBox(height: 4),
            Align(
              alignment: Alignment.centerLeft,
              child: Tag(label: decision, level: level),
            ),
            const SizedBox(height: 4),
            _Target(
              destination: r.destination,
              port: r.port,
              protocol: r.protocol,
              host: _host(l, r.hostId, null),
            ),
            if (r.note.isNotEmpty) Text(r.note),
            Text(
              '${r.createdByEmail.isEmpty ? l.securityOwnerGone : r.createdByEmail}'
              ' · ${relativeTimeOf(l, r.createdAt)}',
              style: muted,
            ),
            if (_mayWrite)
              Align(
                alignment: Alignment.centerLeft,
                child: TextButton(
                  key: Key('outbound-delete-${r.id}'),
                  onPressed: _c.busy ? null : () => _delete(r),
                  child: Text(l.outboundDelete),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

/// "Own network · Port: 443", and the host it is about.
class _Target extends StatelessWidget {
  const _Target({
    required this.destination,
    required this.port,
    required this.protocol,
    required this.host,
  });

  final String destination;
  final int port;
  final String? protocol;
  final String host;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Text(
      '${outboundDestinationLabel(l, destination)} · '
      '${l.outboundPort}: ${outboundPortLabel(l, port, protocol)}\n$host',
      style: Theme.of(context).textTheme.bodySmall,
    );
  }
}

class _ProposalCard extends StatelessWidget {
  const _ProposalCard({
    required this.proposal,
    required this.host,
    this.leading,
    this.actions = const [],
  });

  final SecurityOutboundProposalsItem proposal;
  final String host;
  final Widget? leading;
  final List<Widget> actions;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final p = proposal;
    return Card(
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: EdgeInsets.fromLTRB(
          leading == null ? 14 : 0,
          12,
          14,
          actions.isEmpty ? 12 : 4,
        ),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            ?leading,
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(p.program, style: theme.textTheme.titleSmall),
                  if (p.tool.isNotEmpty)
                    Text(
                      '${outboundToolLabel(l, p.tool)}: '
                      '${l.outboundToolReason}',
                      style: muted,
                    ),
                  const SizedBox(height: 4),
                  _Target(
                    destination: p.destination,
                    port: p.port,
                    protocol: p.protocol,
                    host: host,
                  ),
                  Text(
                    '${l.securitySortLastSeen}: '
                    '${relativeTimeOf(l, p.lastSeenAt)}',
                    style: muted,
                  ),
                  if (actions.isNotEmpty) Wrap(children: actions),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// A rule written by hand.
class OutboundRuleScreen extends StatefulWidget {
  const OutboundRuleScreen({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final SecurityOutboundController controller;

  @override
  State<OutboundRuleScreen> createState() => _OutboundRuleScreenState();
}

class _OutboundRuleScreenState extends State<OutboundRuleScreen> {
  final _program = TextEditingController();
  final _destination = TextEditingController();
  final _port = TextEditingController();
  final _host = TextEditingController();
  final _note = TextEditingController();
  String _protocol = '';
  String _decision = 'allow';

  late final _all = [_program, _destination, _port, _host, _note];

  @override
  void dispose() {
    for (final c in _all) {
      c.dispose();
    }
    super.dispose();
  }

  bool get _complete =>
      _program.text.trim().isNotEmpty &&
      _destination.text.trim().isNotEmpty &&
      int.tryParse(_port.text.trim()) != null;

  Future<void> _save() async {
    final navigator = Navigator.of(context);
    final done = await widget.controller.add(
      host: _host.text,
      program: _program.text,
      destination: _destination.text,
      port: int.parse(_port.text.trim()),
      protocol: _protocol,
      decision: _decision,
      note: _note.text,
    );
    if (done && mounted) navigator.pop();
  }

  Widget _field(
    String key,
    TextEditingController controller,
    String label, {
    String? hint,
    String? example,
    TextInputType? keyboard,
    int? max,
  }) => Padding(
    padding: const EdgeInsets.only(bottom: 14),
    child: TextField(
      key: Key(key),
      controller: controller,
      keyboardType: keyboard,
      autocorrect: false,
      maxLength: max,
      onChanged: (_) => setState(() {}),
      decoration: InputDecoration(
        labelText: label,
        helperText: hint,
        helperMaxLines: 3,
        hintText: example,
        counterText: '',
        border: const OutlineInputBorder(),
      ),
    ),
  );

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = widget.controller;
    return Scaffold(
      appBar: AppBar(title: Text(l.outboundFormTitle)),
      body: ListenableBuilder(
        listenable: c,
        builder: (context, _) => ListView(
          padding: const EdgeInsets.all(16),
          children: [
            _field(
              'outbound-form-program',
              _program,
              l.outboundProgram,
              hint: l.outboundProgramHint,
              example: '/usr/bin/example',
              max: 512,
            ),
            _field(
              'outbound-form-destination',
              _destination,
              l.outboundDestination,
              hint: l.outboundDestinationHint,
              example: '203.0.113.0/24',
            ),
            _field(
              'outbound-form-port',
              _port,
              l.outboundPort,
              hint: l.outboundPortHint,
              example: '443',
              keyboard: TextInputType.number,
              max: 5,
            ),
            Text(
              l.outboundProtocol,
              style: Theme.of(context).textTheme.bodySmall,
            ),
            const SizedBox(height: 6),
            Wrap(
              spacing: 8,
              children: [
                for (final (value, label) in [
                  ('', l.outboundBothProtocols),
                  ('udp', l.outboundOnlyUdp),
                ])
                  ChoiceChip(
                    key: Key('outbound-form-protocol-$value'),
                    label: Text(label),
                    selected: _protocol == value,
                    onSelected: (_) => setState(() => _protocol = value),
                  ),
              ],
            ),
            const SizedBox(height: 14),
            _field(
              'outbound-form-host',
              _host,
              l.outboundHost,
              hint: l.outboundHostHint,
            ),
            Text(
              l.outboundDecision,
              style: Theme.of(context).textTheme.bodySmall,
            ),
            const SizedBox(height: 6),
            Wrap(
              spacing: 8,
              children: [
                for (final (value, label) in [
                  ('allow', l.outboundAllow),
                  ('reject', l.outboundReject),
                ])
                  ChoiceChip(
                    key: Key('outbound-form-$value'),
                    label: Text(label),
                    selected: _decision == value,
                    onSelected: (_) => setState(() => _decision = value),
                  ),
              ],
            ),
            const SizedBox(height: 14),
            _field('outbound-form-note', _note, l.securityNote, max: 1000),
            FilledButton(
              key: const Key('outbound-form-save'),
              onPressed: _complete && !c.busy ? _save : null,
              child: Text(l.outboundAdd),
            ),
            FailureBanner(
              failure: c.failure,
              baseUrl: widget.session.baseUrl ?? '',
            ),
          ],
        ),
      ),
    );
  }
}
