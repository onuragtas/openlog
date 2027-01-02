// What the public status page announces, written by the operators of the
// installation (docs/contracts/api.md "Status page", D-108).
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../detail.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'admin_edit_page.dart';
import 'form_parts.dart';
import 'list_scaffold.dart' show relativeTimeOf;
import 'severity.dart';
import 'status_tab.dart' show componentName;
import 'step_up_sheet.dart';

const _statuses = {
  StatusIncidentKind.incident: [
    StatusIncidentStatus.investigating,
    StatusIncidentStatus.identified,
    StatusIncidentStatus.monitoring,
    StatusIncidentStatus.resolved,
  ],
  StatusIncidentKind.maintenance: [
    StatusIncidentStatus.scheduled,
    StatusIncidentStatus.inProgress,
    StatusIncidentStatus.completed,
  ],
};

String incidentStatusName(L l, StatusIncidentStatus s) => switch (s) {
  StatusIncidentStatus.investigating => l.incidentsIncidentStatusInvestigating,
  StatusIncidentStatus.identified => l.incidentsIncidentStatusIdentified,
  StatusIncidentStatus.monitoring => l.incidentsIncidentStatusMonitoring,
  StatusIncidentStatus.resolved => l.incidentsIncidentStatusResolved,
  StatusIncidentStatus.scheduled => l.incidentsIncidentStatusScheduled,
  StatusIncidentStatus.inProgress => l.incidentsIncidentStatusInProgress,
  StatusIncidentStatus.completed => l.incidentsIncidentStatusCompleted,
  _ => s.wire,
};

String incidentImpactName(L l, StatusIncidentImpact i) => switch (i) {
  StatusIncidentImpact.none => l.incidentsImpactNone,
  StatusIncidentImpact.minor => l.incidentsImpactMinor,
  StatusIncidentImpact.major => l.incidentsImpactMajor,
  StatusIncidentImpact.critical => l.incidentsImpactCritical,
  _ => i.wire,
};

String _kindName(L l, StatusIncidentKind k) => switch (k) {
  StatusIncidentKind.incident => l.incidentsKindIncident,
  StatusIncidentKind.maintenance => l.incidentsKindMaintenance,
  _ => k.wire,
};

class _IncidentsController extends DetailController<List<StatusIncident>> {
  _IncidentsController(this.client);

  final OpenlogClient client;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<List<StatusIncident>> fetch() => client.statusIncidents();
}

class StatusIncidentsScreen extends StatefulWidget {
  const StatusIncidentsScreen({
    super.key,
    required this.session,
    required this.client,
  });

  final SessionController session;
  final OpenlogClient client;

  @override
  State<StatusIncidentsScreen> createState() => _StatusIncidentsScreenState();
}

class _StatusIncidentsScreenState extends State<StatusIncidentsScreen>
    with Changes<StatusIncidentsScreen> {
  late final _c = _IncidentsController(widget.client);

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

  Future<void> _push(Widget screen) async {
    final done = await Navigator.of(
      context,
    ).push(MaterialPageRoute<bool>(builder: (_) => screen));
    if ((done ?? false) && mounted) await _c.refresh();
  }

  Future<void> _delete(StatusIncident i) async {
    final l = L.of(context);
    if (!await confirmAction(
      context,
      title: i.title,
      body: l.incidentsDeleteBody,
      action: l.incidentsDelete,
    )) {
      return;
    }
    if (await run(() => widget.client.deleteStatusIncident(i.id)) != null) {
      await _c.refresh();
    }
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailScreen<List<StatusIncident>>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      title: L.of(context).incidentsAdminTitle,
      builder: _content,
    ),
  );

  List<Widget> _content(BuildContext context, List<StatusIncident> incidents) {
    final l = L.of(context);
    return [
      StepUpNote(session: widget.session),
      Text(l.incidentsAdminDescription, style: mutedText(context)),
      const SizedBox(height: 8),
      Align(
        alignment: Alignment.centerLeft,
        child: FilledButton(
          key: const Key('incident-new'),
          onPressed: () => _push(
            NewStatusIncidentScreen(
              session: widget.session,
              client: widget.client,
            ),
          ),
          child: Text(l.incidentsNew),
        ),
      ),
      ChangeFailure(failure: failure, session: widget.session),
      if (incidents.isEmpty)
        Padding(
          padding: const EdgeInsets.symmetric(vertical: 16),
          child: Text(l.incidentsEmpty),
        ),
      for (final i in incidents) _card(l, i),
    ];
  }

  Widget _card(L l, StatusIncident i) {
    final over =
        i.status == StatusIncidentStatus.resolved ||
        i.status == StatusIncidentStatus.completed;
    final starts = DateTime.tryParse(i.startsAt);
    return Card(
      key: Key('incident-${i.id}'),
      margin: const EdgeInsets.symmetric(vertical: 6),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(i.title, style: Theme.of(context).textTheme.titleSmall),
            const SizedBox(height: 4),
            Wrap(
              spacing: 8,
              runSpacing: 4,
              children: [
                Tag(label: _kindName(l, i.kind)),
                Tag(
                  label: incidentStatusName(l, i.status),
                  level: over ? SeverityLevel.good : SeverityLevel.warning,
                ),
                Tag(label: incidentImpactName(l, i.impact)),
              ],
            ),
            const SizedBox(height: 4),
            Text(
              [
                starts == null ? i.startsAt : dateTimeText(context, starts),
                for (final c in i.components)
                  componentName(
                    l,
                    StatusPageComponentsItemId.values.firstWhere(
                      (v) => v.wire == c,
                      orElse: () => StatusPageComponentsItemId.unknown,
                    ),
                  ),
              ].where((s) => s.isNotEmpty).join(' · '),
              style: mutedText(context),
            ),
            for (final u in i.updates.take(5))
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: Text(
                  [
                    incidentStatusName(
                      l,
                      StatusIncidentStatus.values.firstWhere(
                        (v) => v.wire == u.status,
                        orElse: () => StatusIncidentStatus.unknown,
                      ),
                    ),
                    u.message,
                    if (DateTime.tryParse(u.createdAt) case final at?)
                      relativeTimeOf(l, at),
                  ].where((s) => s.isNotEmpty).join(' · '),
                ),
              ),
            Wrap(
              spacing: 8,
              children: [
                if (!over)
                  OutlinedButton(
                    key: Key('incident-update-${i.id}'),
                    onPressed: () => _push(
                      StatusIncidentUpdateScreen(
                        session: widget.session,
                        client: widget.client,
                        incident: i,
                      ),
                    ),
                    child: Text(l.incidentsPostUpdate),
                  ),
                TextButton(
                  key: Key('incident-delete-${i.id}'),
                  onPressed: busy ? null : () => _delete(i),
                  child: Text(l.incidentsDelete),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

/// Pops with true when it was published.
class NewStatusIncidentScreen extends StatefulWidget {
  const NewStatusIncidentScreen({
    super.key,
    required this.session,
    required this.client,
  });

  final SessionController session;
  final OpenlogClient client;

  @override
  State<NewStatusIncidentScreen> createState() =>
      _NewStatusIncidentScreenState();
}

class _NewStatusIncidentScreenState extends State<NewStatusIncidentScreen>
    with Changes<NewStatusIncidentScreen> {
  StatusIncidentKind _kind = StatusIncidentKind.incident;
  StatusIncidentStatus _status = StatusIncidentStatus.investigating;
  StatusIncidentImpact _impact = StatusIncidentImpact.minor;
  final _components = <StatusPageComponentsItemId>{};
  final _title = TextEditingController();
  final _message = TextEditingController();
  DateTime? _starts;
  DateTime? _ends;
  bool _changed = false;

  @override
  void dispose() {
    _title.dispose();
    _message.dispose();
    super.dispose();
  }

  void _edit([VoidCallback? what]) => setState(() {
    what?.call();
    _changed = true;
  });

  bool get _orderly =>
      _ends == null || _ends!.isAfter(_starts ?? DateTime.now());

  Future<void> _publish() async {
    final navigator = Navigator.of(context);
    final message = _message.text.trim();
    final done = await run(
      () => widget.client.createStatusIncident({
        'kind': _kind.wire,
        'title': _title.text.trim(),
        'status': _status.wire,
        'impact': _impact.wire,
        'components': [
          for (final c in StatusPageComponentsItemId.values)
            if (_components.contains(c)) c.wire,
        ],
        if (message.isNotEmpty) 'message': message,
        'starts_at': ?_starts?.toUtc().toIso8601String(),
        'ends_at': ?_ends?.toUtc().toIso8601String(),
      }),
    );
    if (done != null) navigator.pop(true);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return AdminEditPage(
      title: l.incidentsNew,
      session: widget.session,
      changed: _changed,
      saveLabel: l.incidentsCreate,
      onSave: _title.text.trim().isEmpty || !_orderly ? null : _publish,
      busy: busy,
      failure: failure,
      children: [
        ChoiceField<StatusIncidentKind>(
          key: const Key('incident-kind'),
          label: l.incidentsFieldKind,
          value: _kind,
          options: [for (final k in _statuses.keys) (k, _kindName(l, k))],
          onChanged: (v) => _edit(() {
            _kind = v;
            _status = _statuses[v]!.first;
          }),
        ),
        LabelledField(
          key: const Key('incident-title'),
          controller: _title,
          label: l.incidentsFieldTitle,
          maxLength: 200,
          error: _changed && _title.text.trim().isEmpty
              ? l.fieldRequired
              : null,
          onChanged: (_) => _edit(),
        ),
        ChoiceField<StatusIncidentStatus>(
          key: const Key('incident-status'),
          label: l.incidentsFieldStatus,
          value: _status,
          options: [
            for (final s in _statuses[_kind]!) (s, incidentStatusName(l, s)),
          ],
          onChanged: (v) => _edit(() => _status = v),
        ),
        ChoiceField<StatusIncidentImpact>(
          key: const Key('incident-impact'),
          label: l.incidentsFieldImpact,
          value: _impact,
          options: [
            for (final i in StatusIncidentImpact.values)
              if (i != StatusIncidentImpact.unknown)
                (i, incidentImpactName(l, i)),
          ],
          onChanged: (v) => _edit(() => _impact = v),
        ),
        Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              l.incidentsFieldComponents,
              style: Theme.of(context).textTheme.titleSmall,
            ),
            for (final c in StatusPageComponentsItemId.values)
              if (c != StatusPageComponentsItemId.unknown)
                CheckboxListTile(
                  key: Key('incident-component-${c.wire}'),
                  contentPadding: EdgeInsets.zero,
                  dense: true,
                  title: Text(componentName(l, c)),
                  value: _components.contains(c),
                  onChanged: (on) => _edit(
                    () => on ?? false
                        ? _components.add(c)
                        : _components.remove(c),
                  ),
                ),
          ],
        ),
        PickedField(
          key: const Key('incident-starts'),
          label: l.incidentsFieldStart,
          value: _starts == null
              ? l.incidentsNow
              : dateTimeText(context, _starts!),
          icon: Icons.event,
          onTap: () async {
            final at = await pickMoment(context, _starts ?? DateTime.now());
            if (at != null && mounted) _edit(() => _starts = at);
          },
          onClear: _starts == null ? null : () => _edit(() => _starts = null),
        ),
        PickedField(
          key: const Key('incident-ends'),
          label: l.incidentsFieldEnd,
          value: _ends == null
              ? l.incidentsNoEnd
              : dateTimeText(context, _ends!),
          icon: Icons.event,
          helper: _orderly ? null : l.exportsRangeInvalid,
          onTap: () async {
            final at = await pickMoment(
              context,
              _ends ?? _starts ?? DateTime.now(),
            );
            if (at != null && mounted) _edit(() => _ends = at);
          },
          onClear: _ends == null ? null : () => _edit(() => _ends = null),
        ),
        LabelledField(
          key: const Key('incident-message'),
          controller: _message,
          label: l.incidentsFieldMessage,
          lines: 3,
          maxLength: 5000,
          onChanged: (_) => _edit(),
        ),
      ],
    );
  }
}

/// Another entry in the timeline of an incident. Pops with true when published.
class StatusIncidentUpdateScreen extends StatefulWidget {
  const StatusIncidentUpdateScreen({
    super.key,
    required this.session,
    required this.client,
    required this.incident,
  });

  final SessionController session;
  final OpenlogClient client;
  final StatusIncident incident;

  @override
  State<StatusIncidentUpdateScreen> createState() =>
      _StatusIncidentUpdateScreenState();
}

class _StatusIncidentUpdateScreenState extends State<StatusIncidentUpdateScreen>
    with Changes<StatusIncidentUpdateScreen> {
  late StatusIncidentStatus _status = widget.incident.status;
  final _message = TextEditingController();

  @override
  void dispose() {
    _message.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final navigator = Navigator.of(context);
    final done = await run(
      () => widget.client.addStatusIncidentUpdate(
        widget.incident.id,
        status: _status.wire,
        message: _message.text.trim(),
      ),
    );
    if (done != null) navigator.pop(true);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final text = _message.text.trim();
    return AdminEditPage(
      title: widget.incident.title,
      session: widget.session,
      changed: text.isNotEmpty || _status != widget.incident.status,
      saveLabel: l.incidentsPostUpdate,
      onSave: text.isEmpty ? null : _send,
      busy: busy,
      failure: failure,
      children: [
        ChoiceField<StatusIncidentStatus>(
          key: const Key('update-status'),
          label: l.incidentsFieldStatus,
          value: _status,
          options: [
            for (final s
                in _statuses[widget.incident.kind] ??
                    const <StatusIncidentStatus>[])
              (s, incidentStatusName(l, s)),
          ],
          onChanged: (v) => setState(() => _status = v),
        ),
        LabelledField(
          key: const Key('update-message'),
          controller: _message,
          label: l.incidentsFieldMessage,
          lines: 3,
          maxLength: 5000,
          onChanged: (_) => setState(() {}),
        ),
      ],
    );
  }
}
