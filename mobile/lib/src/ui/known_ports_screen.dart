// Listening ports that raise nothing: learned in the first days, or expected by
// a person, on one host or all; and "this is expected" on a finding about a
// port or a connection (docs/contracts/security-operations.md §7 and §8,
// D-185). Programs come from the hosts and are only ever shown as text.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../roles.dart';
import '../security_operations.dart';
import '../session.dart';
import 'form_parts.dart';
import 'list_scaffold.dart';
import 'security_labels.dart';
import 'security_operations_labels.dart';
import 'severity.dart';
import 'theme.dart';

class KnownPortsScreen extends StatefulWidget {
  const KnownPortsScreen({
    super.key,
    required this.session,
    required this.client,
    required this.learning,
  });

  final SessionController session;
  final OpenlogClient client;

  /// Names the hosts to choose from.
  final SecurityLearning learning;

  @override
  State<KnownPortsScreen> createState() => _KnownPortsScreenState();
}

class _KnownPortsScreenState extends State<KnownPortsScreen> {
  late final _c = SecurityPortsController(widget.client);
  final _search = TextEditingController();

  bool get _mayWrite => can(widget.session.me?.role, 'security.write');

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _c.refresh());
  }

  @override
  void dispose() {
    _search.dispose();
    _c.dispose();
    super.dispose();
  }

  void _ask(void Function() change) {
    change();
    _c.refresh();
  }

  Future<void> _expect([SecurityPort? port]) async {
    final saved = await Navigator.of(context).push<bool>(
      MaterialPageRoute(
        builder: (_) => PortFormScreen(
          session: widget.session,
          client: widget.client,
          hosts: hostNames(
            widget.learning,
            ownId: port?.hostId ?? _c.hostId,
            ownName: port?.hostName ?? '',
          ),
          hostId: port?.hostId ?? _c.hostId,
          start: port,
        ),
      ),
    );
    if ((saved ?? false) && mounted) await _c.refresh();
  }

  Future<void> _remove(SecurityPort p) async {
    final l = L.of(context);
    if (await confirmSecurity(
      context,
      title: '${portText(p.protocol.wire, p.port)} · ${portProgram(p.program)}',
      body: p.hostId.isEmpty ? l.portsConfirmRemoveAll : l.portsConfirmRemove,
      action: l.portsRemove,
    )) {
      await _c.remove(p.id);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(l.portsTitle)),
      body: ListenableBuilder(
        listenable: _c,
        builder: (context, _) => ListScreen<SecurityPort>(
          controller: _c,
          baseUrl: widget.session.baseUrl ?? '',
          emptyTitle: _c.notOffered ? l.serverNotOffered : l.portsEmpty,
          search: _c.notOffered
              ? null
              : Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Text(l.portsHint, style: mutedText(context)),
                    if (_mayWrite)
                      Align(
                        alignment: Alignment.centerLeft,
                        child: TextButton.icon(
                          key: const Key('port-add'),
                          onPressed: _expect,
                          icon: const Icon(Icons.add, size: 18),
                          label: Text(l.portsAdd),
                        ),
                      ),
                    LabelledField(
                      key: const Key('ports-q'),
                      controller: _search,
                      label: l.portsSearch,
                      hint: '5432, nginx',
                      plain: true,
                      maxLength: 200,
                      onSubmitted: (v) => _ask(() => _c.query = v.trim()),
                    ),
                    const SizedBox(height: 10),
                    ChoiceField<String>(
                      key: const Key('ports-host'),
                      label: l.containersHost,
                      value: _c.hostId,
                      options: [
                        ('', l.expectedAllHosts),
                        for (final h in hostNames(widget.learning).entries)
                          (h.key, h.value),
                      ],
                      onChanged: (v) => _ask(() => _c.hostId = v),
                    ),
                    Wrap(
                      spacing: 8,
                      children: [
                        for (final s in ['', 'expected', 'learned', 'reported'])
                          ChoiceChip(
                            key: Key('ports-state-$s'),
                            label: Text(
                              s.isEmpty ? l.portsAll : portState(l, s).$1,
                            ),
                            selected: _c.state == s,
                            onSelected: (_) => _ask(() => _c.state = s),
                          ),
                      ],
                    ),
                  ],
                ),
          itemBuilder: (context, i) => _card(l, _c.items[i]),
        ),
      ),
    );
  }

  Widget _card(L l, SecurityPort p) {
    final theme = Theme.of(context);
    final (state, level) = portState(l, p.state.wire);
    final program = portProgram(p.program);
    return Card(
      key: Key('port-${p.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 4),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    portText(p.protocol.wire, p.port),
                    style: mono(theme.textTheme.titleSmall),
                  ),
                ),
                Tag(label: state, level: level),
              ],
            ),
            Text(
              program.isEmpty ? l.portsUnknownProgram : program,
              style: mono(theme.textTheme.bodySmall),
            ),
            const SizedBox(height: 4),
            Text(
              p.hostId.isEmpty
                  ? l.expectedAllHosts
                  : p.hostName.isEmpty
                  ? p.hostId
                  : p.hostName,
            ),
            if (p.note.isNotEmpty) Text(p.note),
            Text(
              [
                relativeTimeOf(l, p.lastSeenAt),
                if (p.decidedByEmail.isNotEmpty) p.decidedByEmail,
              ].join(' · '),
              style: mutedText(context),
            ),
            if (_mayWrite)
              Wrap(
                spacing: 8,
                children: [
                  if (p.state != SecurityPortState.expected &&
                      p.program.isNotEmpty)
                    TextButton(
                      key: Key('port-expect-${p.id}'),
                      onPressed: _c.acting != null ? null : () => _expect(p),
                      child: Text(l.expectedThis),
                    ),
                  TextButton(
                    key: Key('port-remove-${p.id}'),
                    onPressed: _c.acting != null ? null : () => _remove(p),
                    child: Text(l.portsRemove),
                  ),
                ],
              ),
          ],
        ),
      ),
    );
  }
}

/// Which port, of which program, on which host.
class PortFormScreen extends StatefulWidget {
  const PortFormScreen({
    super.key,
    required this.session,
    required this.client,
    required this.hosts,
    this.hostId = '',
    this.start,
  });

  final SessionController session;
  final OpenlogClient client;
  final Map<String, String> hosts;
  final String hostId;
  final SecurityPort? start;

  @override
  State<PortFormScreen> createState() => _PortFormScreenState();
}

class _PortFormScreenState extends State<PortFormScreen>
    with Changes<PortFormScreen> {
  late final _port = TextEditingController(
    text: widget.start == null ? '' : '${widget.start!.port}',
  );
  late final _program = TextEditingController(text: widget.start?.program);
  final _note = TextEditingController();
  late String _protocol = widget.start?.protocol.wire ?? 'tcp';
  late String _host = widget.hostId;

  @override
  void dispose() {
    _port.dispose();
    _program.dispose();
    _note.dispose();
    super.dispose();
  }

  bool get _complete {
    final port = int.tryParse(_port.text.trim());
    return port != null &&
        port >= 0 &&
        port <= 65535 &&
        _program.text.trim().isNotEmpty;
  }

  Future<void> _save() async {
    final l = L.of(context);
    final messenger = ScaffoldMessenger.of(context);
    final saved = await run(
      () => widget.client.expectSecurityPort({
        'host_id': _host,
        'protocol': _protocol,
        'port': int.parse(_port.text.trim()),
        'program': _program.text.trim(),
        'note': _note.text.trim(),
      }),
    );
    if (saved == null) return;
    messenger.showSnackBar(SnackBar(content: Text(l.setupSaved)));
    if (mounted) Navigator.of(context).pop(true);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return FormPage(
      title: l.portsAdd,
      failure: failure,
      baseUrl: widget.session.baseUrl ?? '',
      children: [
        Text(l.allowPort, style: mutedText(context)),
        LabelledField(
          key: const Key('port-number'),
          controller: _port,
          label: l.portsPort,
          helper: l.portsPortHint,
          keyboard: TextInputType.number,
          plain: true,
          onChanged: (_) => setState(() {}),
        ),
        ChoiceField<String>(
          key: const Key('port-protocol'),
          label: l.portsProtocol,
          value: _protocol,
          options: const [('tcp', 'TCP'), ('udp', 'UDP')],
          onChanged: (v) => setState(() => _protocol = v),
        ),
        LabelledField(
          key: const Key('port-program'),
          controller: _program,
          label: l.portsProgram,
          helper: l.portsProgramHint,
          hint: '/usr/sbin/nginx',
          plain: true,
          code: true,
          maxLength: 600,
          onChanged: (_) => setState(() {}),
        ),
        ChoiceField<String>(
          key: const Key('port-host'),
          label: l.containersHost,
          value: _host,
          options: [
            ('', l.expectedAllHosts),
            for (final h in widget.hosts.entries) (h.key, h.value),
          ],
          onChanged: (v) => setState(() => _host = v),
        ),
        LabelledField(
          key: const Key('port-note'),
          controller: _note,
          label: l.allowNote,
          maxLength: 1000,
        ),
        FormButtons(
          actionKey: const Key('port-save'),
          action: l.securitySave,
          busy: busy,
          onAction: _complete ? _save : null,
          onCancel: () => Navigator.of(context).pop(false),
        ),
      ],
    );
  }
}

/// "This is expected" for a new listening port or a new connection: on this
/// host or on every host.
class AllowScreen extends StatefulWidget {
  const AllowScreen({
    super.key,
    required this.session,
    required this.client,
    required this.finding,
  });

  final SessionController session;
  final OpenlogClient client;
  final SecurityFindingDetail finding;

  @override
  State<AllowScreen> createState() => _AllowScreenState();
}

class _AllowScreenState extends State<AllowScreen> with Changes<AllowScreen> {
  final _note = TextEditingController();
  bool _everyHost = false;

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final saved = await run(
      () => widget.client.allowSecurityFinding(
        widget.finding.id,
        everyHost: _everyHost,
        note: _note.text.trim(),
      ),
    );
    if (saved != null && mounted) Navigator.of(context).pop(true);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final f = widget.finding;
    return FormPage(
      title: l.expectedThis,
      failure: failure,
      baseUrl: widget.session.baseUrl ?? '',
      children: [
        Text(f.allowKind == 'port' ? l.allowPort : l.allowOutbound),
        Text(f.item, style: mono(Theme.of(context).textTheme.bodyMedium)),
        Text(l.allowWhere, style: Theme.of(context).textTheme.titleSmall),
        RadioGroup<bool>(
          groupValue: _everyHost,
          onChanged: (v) => setState(() => _everyHost = v ?? false),
          child: Column(
            children: [
              RadioListTile<bool>(
                key: const Key('allow-this-host'),
                contentPadding: EdgeInsets.zero,
                value: false,
                title: Text(
                  l.allowThisHost(
                    (f.subject.name ?? '').isEmpty
                        ? f.subject.id
                        : f.subject.name!,
                  ),
                ),
              ),
              RadioListTile<bool>(
                key: const Key('allow-every-host'),
                contentPadding: EdgeInsets.zero,
                value: true,
                title: Text(l.allowEveryHost),
              ),
            ],
          ),
        ),
        LabelledField(
          key: const Key('allow-note'),
          controller: _note,
          label: l.allowNote,
          maxLength: 1000,
        ),
        FormButtons(
          actionKey: const Key('allow-save'),
          action: l.securitySave,
          busy: busy,
          onAction: _save,
          onCancel: () => Navigator.of(context).pop(false),
        ),
      ],
    );
  }
}
