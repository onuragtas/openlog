// Machines without an agent: who saw them, what they probably are, and what
// somebody decided. Everything a machine wrote itself is drawn as text.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../machines.dart';
import '../roles.dart';
import '../sections.dart';
import '../session.dart';
import 'host_screen.dart';
import 'list_paging.dart';
import 'list_scaffold.dart';
import 'security_labels.dart';
import 'severity.dart';

String machineFilterLabel(L l, String filter) => switch (filter) {
  '' => l.machineStateAll,
  'new' => l.machineStateNew,
  'install' => l.machineStateInstall,
  'cannot_install' => l.machineStateCannotInstall,
  'not_ours' => l.machineStateNotOurs,
  'ignored' => l.machineStateIgnored,
  'closed' => l.machineStateClosed,
  _ => filter,
};

String machineDecisionLabel(L l, String state) => switch (state) {
  'install' => l.machineStateInstall,
  'cannot_install' => l.machineDecideCannotInstall,
  'not_ours' => l.machineStateNotOurs,
  'ignored' => l.machineDecideIgnore,
  'new' => l.machineDecideNew,
  _ => state,
};

String _system(L l, MachineGuessSystem s) => switch (s) {
  MachineGuessSystem.linux => 'Linux',
  MachineGuessSystem.freebsd => 'FreeBSD',
  MachineGuessSystem.windows => 'Windows',
  MachineGuessSystem.networkDevice => l.machineSystemNetworkDevice,
  MachineGuessSystem.printer => l.machineSystemPrinter,
  MachineGuessSystem.unknown => '?',
};

String _reason(L l, MachineGuess g) => switch (g.reason) {
  MachineGuessReason.sshBanner => l.machineReasonSsh(g.detail),
  MachineGuessReason.httpTitle => l.machineReasonTitle(g.detail),
  MachineGuessReason.ports => l.machineReasonPorts(g.detail),
  MachineGuessReason.gateway => l.machineReasonGateway,
  MachineGuessReason.unknown => g.detail,
};

String _via(L l, MachineSeenByItemVia via) => switch (via) {
  MachineSeenByItemVia.neighbor => l.machineViaNeighbor,
  MachineSeenByItemVia.connection => l.machineViaConnection,
  MachineSeenByItemVia.probe => l.machineViaProbe,
  MachineSeenByItemVia.unknown => '',
};

String _sort(L l, String column) => switch (column) {
  'address' => l.machineSortAddress,
  'name' => l.machineSortName,
  'first_seen' => l.machineSortFirstSeen,
  _ => l.machineSortLastSeen,
};

class MachinesScreen extends StatefulWidget {
  const MachinesScreen({
    super.key,
    required this.session,
    required this.sections,
    this.openLink = openInBrowser,
  });

  final SessionController session;
  final Sections sections;

  /// Injectable, because a test has no browser to open.
  final Future<bool> Function(Uri uri) openLink;

  @override
  State<MachinesScreen> createState() => _MachinesScreenState();
}

class _MachinesScreenState extends State<MachinesScreen> {
  MachinesController get _c => widget.sections.machines;
  late final _search = TextEditingController(text: _c.query);

  bool get _mayRead => can(widget.session.me?.role, 'security.read');
  bool get _mayDecide => can(widget.session.me?.role, 'security.write');

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _c.refresh();
      if (_mayRead) _c.loadWithoutSensor();
    });
  }

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  Future<void> _install(String target, String name) async {
    final l = L.of(context);
    final messenger = ScaffoldMessenger.of(context);
    final uri = installUri(widget.session.baseUrl ?? '', target, name);
    if (!await widget.openLink(uri)) {
      messenger.showSnackBar(SnackBar(content: Text(l.securityLinkFailed)));
    }
  }

  void _openHost(String id, String name) => Navigator.of(context).push(
    MaterialPageRoute<void>(
      builder: (_) => HostScreen(
        session: widget.session,
        sections: widget.sections,
        hostId: id,
        hostName: name,
      ),
    ),
  );

  Future<void> _decide() async {
    final choice = await showModalBottomSheet<_Decision>(
      context: context,
      isScrollControlled: true,
      showDragHandle: true,
      builder: (_) => _DecisionSheet(count: _c.picked.length),
    );
    if (choice == null) return;
    await _c.decide(choice.state, reason: choice.reason, until: choice.until);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return ListenableBuilder(
      listenable: _c,
      builder: (context, _) => Scaffold(
        appBar: AppBar(title: Text(l.machinesTitle)),
        floatingActionButton: _c.picked.isEmpty || !_mayDecide
            ? null
            : FloatingActionButton.extended(
                key: const Key('machine-decide'),
                onPressed: _c.busy ? null : _decide,
                icon: const Icon(Icons.rule),
                label: Text(l.machineDecide(_c.picked.length)),
              ),
        body: ListScreen<Machine>(
          controller: _c,
          baseUrl: widget.session.baseUrl ?? '',
          emptyTitle: _c.notOffered
              ? l.serverNotOffered
              : _c.query.trim().isNotEmpty || _c.filter.isNotEmpty
              ? l.machinesEmptyFiltered
              : _c.discovery?.reportingHosts == 0
              ? l.machinesNobodyLooks
              : l.machinesEmpty,
          search: _c.notOffered
              ? null
              : Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    SearchField(
                      fieldKey: const Key('machine-search'),
                      controller: _search,
                      hint: l.machinesSearch,
                      onSubmitted: (v) {
                        _c.query = v;
                        _c.refresh();
                      },
                    ),
                    ListSortBar(
                      controller: _c,
                      columns: MachinesController.sorts,
                      label: (c) => _sort(l, c),
                    ),
                  ],
                ),
          header: _c.notOffered || !_c.loaded ? null : _header(l),
          itemBuilder: (context, i) => _card(l, _c.items[i]),
        ),
      ),
    );
  }

  Widget _header(L l) {
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final d = _c.discovery;
    final until = d?.learningUntil;
    final hosts = _c.withoutSensor?.hosts ?? const [];
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 4, 4, 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(l.machinesIntro, style: muted),
          if (d != null)
            Text(l.machinesReporting(d.reportingHosts), style: muted),
          if (d != null && d.lastError.isNotEmpty)
            Text(
              d.lastError,
              style: muted?.copyWith(color: theme.colorScheme.error),
            ),
          if (_mayRead && d != null)
            SwitchListTile(
              key: const Key('machine-alerts'),
              contentPadding: EdgeInsets.zero,
              dense: true,
              title: Text(l.machinesAlertNew),
              subtitle: Text(
                d.alertNew && until != null
                    ? l.machinesLearning(securityMoment(until))
                    : l.machinesAlertNewHint,
              ),
              value: d.alertNew,
              onChanged: _mayDecide && !_c.busy ? _c.alertNew : null,
            ),
          if (hosts.isNotEmpty)
            ExpansionTile(
              key: const Key('machine-sensorless'),
              tilePadding: EdgeInsets.zero,
              title: Text(
                l.machinesWithoutSensor(
                  hosts.length,
                  _c.withoutSensor!.linuxHosts,
                ),
                style: theme.textTheme.bodyMedium,
              ),
              children: [
                for (final h in hosts)
                  ListTile(
                    dense: true,
                    title: Text(h.hostName.isEmpty ? h.hostId : h.hostName),
                    trailing: const Icon(Icons.chevron_right, size: 18),
                    onTap: () => _openHost(h.hostId, h.hostName),
                  ),
                TextButton.icon(
                  key: const Key('machine-sensor-install'),
                  onPressed: () => _install('security/sensor', ''),
                  icon: const Icon(Icons.open_in_new, size: 16),
                  label: Text(l.machineInstallCommand),
                ),
              ],
            ),
          const SizedBox(height: 6),
          Wrap(
            spacing: 6,
            runSpacing: 4,
            children: [
              for (final f in machineFilters)
                ChoiceChip(
                  key: Key('machine-filter-$f'),
                  label: Text('${machineFilterLabel(l, f)} ${_c.count(f)}'),
                  selected: _c.filter == f,
                  onSelected: (_) => _c.show(f),
                ),
            ],
          ),
        ],
      ),
    );
  }

  Widget _card(L l, Machine m) {
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final guess = m.guess;
    final target = installTarget(guess?.system);
    final others = [
      for (final a in m.addresses)
        if (a != m.address) a,
    ];
    final until = m.until;
    final certificate = m.evidence.tlsNames ?? const <String>[];
    final title = m.evidence.httpTitle ?? '';
    final closed = m.hostId.isNotEmpty;
    final state = m.state.wire;
    return Card(
      key: Key('machine-${m.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 10, 14, 10),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(m.address, style: theme.textTheme.titleSmall),
                ),
                if (!closed)
                  Tag(
                    label: machineFilterLabel(l, state),
                    level: state == 'new'
                        ? SeverityLevel.warning
                        : SeverityLevel.unknown,
                  ),
                if (_mayDecide && !closed)
                  Checkbox(
                    key: Key('machine-pick-${m.id}'),
                    value: _c.picked.contains(m.id),
                    onChanged: (v) => _c.pick(m.id, v ?? false),
                  ),
              ],
            ),
            if (m.name.isNotEmpty) Text(m.name),
            Text(
              guess == null
                  ? l.machineGuessUnknown
                  : guess.certainty == MachineGuessCertainty.likely
                  ? _system(l, guess.system)
                  : l.machineGuessPossible(_system(l, guess.system)),
            ),
            if (guess != null) Text(_reason(l, guess), style: muted),
            if (title.isNotEmpty &&
                guess?.reason != MachineGuessReason.httpTitle)
              Text(l.machinePageTitle(title), style: muted),
            if (certificate.isNotEmpty)
              Text(l.machineCertificate(certificate.join(', ')), style: muted),
            if (others.isNotEmpty)
              Text(l.machineAlsoAt(others.join(', ')), style: muted),
            if (m.mac.isNotEmpty)
              Text(
                [
                  m.mac,
                  if (m.vendor == 'random')
                    l.machineRandomMac
                  else if (m.vendor.isNotEmpty)
                    m.vendor,
                ].join(' · '),
                style: muted,
              ),
            if (m.ports.isNotEmpty)
              Text(
                l.machineReasonPorts(m.ports.map((p) => p.port).join(', ')),
                style: muted,
              ),
            for (final o in m.seenBy.take(3))
              Text(
                [
                  l.machineSeenBy(
                    o.hostId.isEmpty
                        ? l.machineScannerIn(o.network)
                        : o.hostName.isEmpty
                        ? o.hostId
                        : o.hostName,
                  ),
                  _via(l, o.via),
                ].where((x) => x.isNotEmpty).join(' · '),
                style: muted,
              ),
            if (m.seenBy.length > 3)
              Text(l.machineMore(m.seenBy.length - 3), style: muted),
            Text(
              '${l.machineSortFirstSeen}: ${relativeTimeOf(l, m.firstSeenAt)}'
              ' · ${l.machineSortLastSeen}: '
              '${relativeTimeOf(l, m.lastSeenAt)}',
              style: muted,
            ),
            if (until != null)
              Text(l.machineIgnoredUntil(securityMoment(until)), style: muted),
            if (m.reason.isNotEmpty) Text(m.reason),
            if (m.decidedByEmail.isNotEmpty)
              Text(m.decidedByEmail, style: muted),
            if (closed)
              TextButton(
                key: Key('machine-host-${m.id}'),
                onPressed: () => _openHost(m.hostId, m.name),
                child: Text(l.machineOpenHost),
              )
            else if (state == 'new' || state == 'install')
              if (target != null)
                TextButton.icon(
                  key: Key('machine-install-${m.id}'),
                  onPressed: () => _install(target, m.name),
                  icon: const Icon(Icons.open_in_new, size: 16),
                  label: Text(l.machineInstallCommand),
                )
              else
                Text(l.machineNoAgent, style: muted),
          ],
        ),
      ),
    );
  }
}

typedef _Decision = ({String state, String reason, DateTime? until});

/// One decision for everything that is chosen, with what it needs.
class _DecisionSheet extends StatefulWidget {
  const _DecisionSheet({required this.count});

  final int count;

  @override
  State<_DecisionSheet> createState() => _DecisionSheetState();
}

class _DecisionSheetState extends State<_DecisionSheet> {
  final _reason = TextEditingController();
  String _state = machineDecisions.first;
  DateTime? _until;

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  Future<void> _pickDate() async {
    final now = DateTime.now();
    final day = await showDatePicker(
      context: context,
      firstDate: now,
      lastDate: now.add(const Duration(days: 365)),
      initialDate: now.add(const Duration(days: 30)),
    );
    if (day != null) setState(() => _until = ignoreUntil(day, now));
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final ready = switch (_state) {
      'cannot_install' => _reason.text.trim().isNotEmpty,
      'ignored' => _until != null,
      _ => true,
    };
    return SafeArea(
      child: SingleChildScrollView(
        padding: EdgeInsets.fromLTRB(
          16,
          0,
          16,
          16 + MediaQuery.viewInsetsOf(context).bottom,
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              l.machineDecide(widget.count),
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 8),
            Wrap(
              spacing: 6,
              children: [
                for (final s in machineDecisions)
                  ChoiceChip(
                    key: Key('machine-state-$s'),
                    label: Text(machineDecisionLabel(l, s)),
                    selected: _state == s,
                    onSelected: (_) => setState(() => _state = s),
                  ),
              ],
            ),
            if (_state == 'ignored')
              TextButton.icon(
                key: const Key('machine-until'),
                onPressed: _pickDate,
                icon: const Icon(Icons.event, size: 18),
                label: Text(
                  _until == null
                      ? l.machineChooseDate
                      : l.machineIgnoredUntil(securityMoment(_until!)),
                ),
              ),
            if (_state != 'new')
              TextField(
                key: const Key('machine-reason'),
                controller: _reason,
                maxLength: 500,
                onChanged: (_) => setState(() {}),
                decoration: InputDecoration(
                  labelText: _state == 'cannot_install'
                      ? l.machineReasonRequired
                      : l.machineReason,
                ),
              ),
            const SizedBox(height: 8),
            FilledButton(
              key: const Key('machine-apply'),
              onPressed: ready
                  ? () => Navigator.of(context).pop((
                      state: _state,
                      reason: _state == 'new' ? '' : _reason.text.trim(),
                      until: _state == 'ignored' ? _until : null,
                    ))
                  : null,
              child: Text(l.machineApply),
            ),
          ],
        ),
      ),
    );
  }
}
