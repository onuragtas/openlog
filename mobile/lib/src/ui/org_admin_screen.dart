// What the operators of an installation do about its organizations: the plan of
// each (docs/contracts/usage.md, D-079) and its deletion with the certificate
// of what was removed (D-107).
import 'dart:convert';

import 'package:crypto/crypto.dart';
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../detail.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'edit_page.dart';
import 'form_parts.dart';
import 'list_scaffold.dart';
import 'scanner_permission_screen.dart' show ScannerPermissionController;
import 'severity.dart';
import 'step_up_sheet.dart';
import 'theme.dart';

/// What the server files a certificate under: the hash of the tenant id.
String subjectHash(String id) => sha256.convert(utf8.encode(id)).toString();

class OrgAdminListScreen extends StatefulWidget {
  const OrgAdminListScreen({
    super.key,
    required this.session,
    required this.client,
  });

  final SessionController session;
  final OpenlogClient client;

  @override
  State<OrgAdminListScreen> createState() => _OrgAdminListScreenState();
}

class _OrgAdminListScreenState extends State<OrgAdminListScreen> {
  late final _c = ScannerPermissionController(widget.client);
  final _search = TextEditingController();

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _c.refresh());
  }

  @override
  void dispose() {
    _c.dispose();
    _search.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(l.orgAdminTitle)),
      body: ListenableBuilder(
        listenable: _c,
        builder: (context, _) => ListScreen<OperatorOrg>(
          controller: _c,
          baseUrl: widget.session.baseUrl ?? '',
          emptyTitle: _c.failure == null
              ? l.orgAdminEmpty
              : l.securityNotLoaded,
          search: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              StepUpNote(session: widget.session),
              SearchField(
                fieldKey: const Key('org-admin-search'),
                controller: _search,
                hint: l.orgAdminSearch,
                onSubmitted: (v) {
                  _c.query = v;
                  _c.refresh();
                },
              ),
            ],
          ),
          itemBuilder: (context, i) {
            final o = _c.items[i];
            return Card(
              margin: const EdgeInsets.symmetric(vertical: 5),
              child: ListTile(
                key: Key('org-admin-${o.id}'),
                title: Text(o.name),
                subtitle: Text('${o.tenantId} · ${o.planId}'),
                trailing: const Icon(Icons.chevron_right),
                onTap: () => Navigator.of(context).push(
                  MaterialPageRoute<void>(
                    builder: (_) => OrgAdminScreen(
                      session: widget.session,
                      client: widget.client,
                      orgId: o.id,
                      tenantId: o.tenantId,
                      name: o.name,
                    ),
                  ),
                ),
              ),
            );
          },
        ),
      ),
    );
  }
}

typedef _OrgAdmin = ({
  OrgPlan plan,
  List<OrgDeletion> deletions,
  List<DeletionCertificate> certificates,
});

class _OrgAdminController extends DetailController<_OrgAdmin> {
  _OrgAdminController(this.client, this.orgId, this.tenantId);

  final OpenlogClient client;
  final String orgId;
  final String tenantId;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<_OrgAdmin> fetch() async {
    // Not a record's wait, which hides the server's answer in an error of its
    // own.
    final answers = await Future.wait<Object>([
      client.orgPlan(orgId),
      client.orgDeletions(),
      client.deletionCertificates(subjectHash(tenantId)),
    ]);
    final all = answers[1] as List<OrgDeletion>;
    return (
      plan: answers[0] as OrgPlan,
      deletions: [
        for (final d in all)
          if (d.organizationId == orgId) d,
      ],
      certificates: answers[2] as List<DeletionCertificate>,
    );
  }
}

/// One organization, for an operator.
class OrgAdminScreen extends StatefulWidget {
  const OrgAdminScreen({
    super.key,
    required this.session,
    required this.client,
    required this.orgId,
    required this.tenantId,
    required this.name,
  });

  final SessionController session;
  final OpenlogClient client;
  final String orgId;
  final String tenantId;
  final String name;

  @override
  State<OrgAdminScreen> createState() => _OrgAdminScreenState();
}

class _OrgAdminScreenState extends State<OrgAdminScreen>
    with Changes<OrgAdminScreen> {
  late final _c = _OrgAdminController(
    widget.client,
    widget.orgId,
    widget.tenantId,
  );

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

  Future<void> _cancel(OrgDeletion d) async {
    final l = L.of(context);
    if (!await confirmAction(
      context,
      title: l.orgDelCancel,
      body: widget.name,
      action: l.orgDelConfirmCancel,
      cancel: l.close,
    )) {
      return;
    }
    if (await run(() => widget.client.adminCancelOrgDeletion(d.id)) != null) {
      await _c.refresh();
    }
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailScreen<_OrgAdmin>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      title: widget.name,
      subtitle: widget.tenantId,
      builder: _content,
    ),
  );

  String _moment(String at) {
    final t = DateTime.tryParse(at);
    return t == null ? at : dateTimeText(context, t);
  }

  List<Widget> _content(BuildContext context, _OrgAdmin v) {
    final l = L.of(context);
    final p = v.plan;
    final active = v.deletions.where(
      (d) =>
          d.status == OrgDeletionStatus.scheduled ||
          d.status == OrgDeletionStatus.deleting,
    );
    final earlier = [
      for (final d in v.deletions)
        if (!active.contains(d)) d,
    ];
    return [
      DetailSection(
        title: l.planAssign,
        children: [
          KeyValue(
            name: l.planPlan,
            value:
                '${p.effective.name}${p.assigned ? '' : ' (${l.planDefault})'}',
          ),
          if (p.note.isNotEmpty) KeyValue(name: l.planNote, value: p.note),
          if (p.updatedAt case final at? when p.updatedBy.isNotEmpty)
            Text(
              l.planUpdatedBy(p.updatedBy, relativeTimeOf(l, at)),
              style: mutedText(context),
            ),
          const SizedBox(height: 8),
          OutlinedButton(
            key: const Key('org-plan-change'),
            onPressed: () => _push(
              OrgPlanScreen(
                session: widget.session,
                client: widget.client,
                org: widget.orgId,
              ),
            ),
            child: Text(l.srvChange),
          ),
        ],
      ),
      DetailSection(
        title: l.orgDelTitle,
        children: [
          Text(l.orgDelDescription, style: mutedText(context)),
          const SizedBox(height: 8),
          if (active.isEmpty)
            OutlinedButton(
              key: const Key('org-delete'),
              style: OutlinedButton.styleFrom(
                foregroundColor: Theme.of(context).colorScheme.error,
              ),
              onPressed: () => _push(
                OrgDeletionScreen(
                  session: widget.session,
                  client: widget.client,
                  orgId: widget.orgId,
                  tenantId: widget.tenantId,
                  name: widget.name,
                ),
              ),
              child: Text(l.orgDelSchedule),
            )
          else
            for (final d in active) _pending(l, d),
          ChangeFailure(failure: failure, session: widget.session),
        ],
      ),
      if (earlier.isNotEmpty)
        DetailSection(
          title: l.orgDelHistory,
          children: [
            for (final d in earlier)
              KeyValue(
                name: _moment(d.requestedAt),
                value: [
                  _status(l, d.status),
                  if (d.reason case final r? when r.isNotEmpty) r,
                ].join(' · '),
              ),
          ],
        ),
      DetailSection(
        title: l.orgDelCertificates,
        children: [
          if (v.certificates.isEmpty)
            Text(l.orgDelNoCertificates)
          else
            for (final c in v.certificates) _certificate(l, c),
        ],
      ),
    ];
  }

  String _status(L l, OrgDeletionStatus s) => switch (s) {
    OrgDeletionStatus.scheduled => l.orgDelStatusScheduled,
    OrgDeletionStatus.cancelled => l.orgDelStatusCancelled,
    OrgDeletionStatus.deleting => l.orgDelStatusDeleting,
    OrgDeletionStatus.completed => l.orgDelStatusCompleted,
    _ => s.wire,
  };

  Widget _pending(L l, OrgDeletion d) => Column(
    key: const Key('org-deletion-pending'),
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      NoteBox(
        warning: true,
        text:
            '${d.status == OrgDeletionStatus.deleting ? l.orgDelDeleting : l.orgDelScheduled} '
            '${_moment(d.purgeAfter)}',
      ),
      const SizedBox(height: 8),
      KeyValue(
        name: l.orgDelInitiator,
        value: [
          d.initiator == OrgDeletionInitiator.owner
              ? l.orgDelInitiatorsOwner
              : l.orgDelInitiatorsOperator,
          if (d.requestedByEmail case final who? when who.isNotEmpty) who,
        ].join(' · '),
      ),
      KeyValue(name: l.orgDelRequested, value: _moment(d.requestedAt)),
      if (d.reason case final r? when r.isNotEmpty)
        KeyValue(name: l.orgDelReasonLabel, value: r),
      if (d.lastError case final e? when e.isNotEmpty)
        KeyValue(name: l.orgDelLastError, value: e),
      if (d.cancellable)
        OutlinedButton(
          key: const Key('org-deletion-cancel'),
          onPressed: busy ? null : () => _cancel(d),
          child: Text(l.orgDelCancel),
        )
      else
        Text(l.orgDelNotCancellable, style: mutedText(context)),
    ],
  );

  Widget _certificate(L l, DeletionCertificate c) {
    int total(Map<String, int> rows) => rows.values.fold(0, (a, b) => a + b);
    return Padding(
      key: Key('certificate-${c.id}'),
      padding: const EdgeInsets.only(bottom: 12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SelectableText(
            c.id,
            style: mono(Theme.of(context).textTheme.bodySmall),
          ),
          const SizedBox(height: 4),
          c.verified
              ? Tag(label: l.orgDelVerified, level: SeverityLevel.good)
              : Tag(label: l.orgDelUnverified, level: SeverityLevel.warning),
          Text(
            [
              switch (c.initiator) {
                DeletionCertificateInitiator.owner => l.orgDelInitiatorsOwner,
                DeletionCertificateInitiator.operator =>
                  l.orgDelInitiatorsOperator,
                _ => l.orgDelInitiatorsSelf,
              },
              _moment(c.completedAt),
              l.orgDelRows(
                '${total(c.postgresRows)}',
                '${total(c.clickhouseRows)}',
              ),
            ].join(' · '),
            style: mutedText(context),
          ),
        ],
      ),
    );
  }
}

/// Assigning a plan and the limits that replace some of its own. Pops with true
/// when it was saved.
class OrgPlanScreen extends StatefulWidget {
  const OrgPlanScreen({
    super.key,
    required this.session,
    required this.client,
    required this.org,
  });

  final SessionController session;
  final OpenlogClient client;

  /// The id or tenant id.
  final String org;

  @override
  State<OrgPlanScreen> createState() => _OrgPlanScreenState();
}

class _OrgPlanScreenState extends State<OrgPlanScreen>
    with Changes<OrgPlanScreen> {
  List<Plan>? _plans;
  String _plan = '';
  final _note = TextEditingController();
  final _overrides = TextEditingController();
  bool _changed = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    final r = await run(
      () => Future.wait<Object>([
        widget.client.plans(),
        widget.client.orgPlan(widget.org),
      ]),
    );
    if (r == null) return;
    final catalog = r.$1[0] as PlanCatalog;
    final now = r.$1[1] as OrgPlan;
    setState(() {
      _plans = catalog.plans;
      _plan = now.planId;
      _note.text = now.note;
      _overrides.text = const JsonEncoder.withIndent(
        '  ',
      ).convert(_withoutNulls(now.overrides.toJson()));
    });
  }

  static Object? _withoutNulls(Object? v) => v is Map
      ? {
          for (final e in v.entries)
            if (e.value != null) e.key: _withoutNulls(e.value),
        }
      : v;

  @override
  void dispose() {
    _note.dispose();
    _overrides.dispose();
    super.dispose();
  }

  /// Null when it is no JSON object.
  Map<String, Object?>? get _parsed {
    final text = _overrides.text.trim();
    if (text.isEmpty) return const {};
    try {
      final v = jsonDecode(text);
      return v is Map<String, Object?> ? v : null;
    } on FormatException {
      return null;
    }
  }

  Future<void> _save() async {
    final saved = L.of(context).planSaved;
    final messenger = ScaffoldMessenger.of(context);
    final navigator = Navigator.of(context);
    final done = await run(
      () => widget.client.updateOrgPlan(widget.org, {
        'plan_id': _plan,
        'overrides': _parsed,
        'note': _note.text,
      }),
    );
    if (done == null) return;
    messenger.showSnackBar(SnackBar(content: Text(saved)));
    navigator.pop(true);
  }

  void _edit([VoidCallback? what]) => setState(() {
    what?.call();
    _changed = true;
  });

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final plans = _plans;
    return EditPage(
      title: l.planTitle,
      session: widget.session,
      changed: _changed,
      saveLabel: l.planSave,
      onSave: _parsed == null ? null : _save,
      busy: busy,
      failure: failure,
      children: [
        Text(l.planDescription, style: mutedText(context)),
        if (!_changed) ChangeFailure(failure: failure, session: widget.session),
        if (plans == null)
          if (busy) const Center(child: CircularProgressIndicator()),
        if (plans != null) ...[
          ChoiceField<String>(
            key: const Key('plan-id'),
            label: l.planPlan,
            value: _plan,
            options: [for (final p in plans) (p.id, p.name)],
            helper: plans
                .where((p) => p.id == _plan)
                .map((p) => p.description)
                .where((d) => d.isNotEmpty)
                .firstOrNull,
            onChanged: (v) => _edit(() => _plan = v),
          ),
          LabelledField(
            key: const Key('plan-note'),
            controller: _note,
            label: l.planNote,
            maxLength: 1000,
            onChanged: (_) => _edit(),
          ),
          LabelledField(
            key: const Key('plan-overrides'),
            controller: _overrides,
            label: l.planOverrides,
            helper: l.planOverridesHint,
            error: _parsed == null ? l.planInvalidJson : null,
            plain: true,
            code: true,
            lines: 6,
            onChanged: (_) => _edit(),
          ),
        ],
      ],
    );
  }
}

/// Scheduling the deletion of an organization. Pops with true when it was done.
class OrgDeletionScreen extends StatefulWidget {
  const OrgDeletionScreen({
    super.key,
    required this.session,
    required this.client,
    required this.orgId,
    required this.tenantId,
    required this.name,
  });

  final SessionController session;
  final OpenlogClient client;
  final String orgId;
  final String tenantId;
  final String name;

  @override
  State<OrgDeletionScreen> createState() => _OrgDeletionScreenState();
}

class _OrgDeletionScreenState extends State<OrgDeletionScreen>
    with Changes<OrgDeletionScreen> {
  final _reason = TextEditingController();
  final _confirm = TextEditingController();
  bool _immediate = false;

  @override
  void dispose() {
    _reason.dispose();
    _confirm.dispose();
    super.dispose();
  }

  bool get _reasonGiven => _reason.text.trim().length >= 3;
  bool get _ready =>
      _reasonGiven && (!_immediate || _confirm.text.trim() == widget.tenantId);

  Future<void> _schedule() async {
    final l = L.of(context);
    final navigator = Navigator.of(context);
    if (!await confirmAction(
      context,
      title: _immediate ? l.orgDelConfirmImmediate : l.orgDelConfirmSchedule,
      body: l.orgDelWarning(widget.name),
      action: _immediate ? l.orgDelConfirmImmediate : l.orgDelConfirmSchedule,
    )) {
      return;
    }
    final done = await run(
      () => widget.client.adminScheduleOrgDeletion(
        widget.orgId,
        reason: _reason.text.trim(),
        immediate: _immediate,
      ),
    );
    if (done != null) navigator.pop(true);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return EditPage(
      title: l.orgDelSchedule,
      session: widget.session,
      changed: _reason.text.isNotEmpty || _immediate,
      saveLabel: _immediate
          ? l.orgDelConfirmImmediate
          : l.orgDelConfirmSchedule,
      destructive: true,
      onSave: _ready ? _schedule : null,
      busy: busy,
      failure: failure,
      children: [
        NoteBox(text: l.orgDelWarning(widget.name), warning: true),
        LabelledField(
          key: const Key('org-delete-reason'),
          controller: _reason,
          label: l.orgDelReasonLabel,
          helper: l.orgDelReason,
          error: _reason.text.isNotEmpty && !_reasonGiven
              ? l.orgDelReasonShort
              : null,
          lines: 2,
          maxLength: 1000,
          onChanged: (_) => setState(() {}),
        ),
        SwitchListTile(
          key: const Key('org-delete-immediate'),
          contentPadding: EdgeInsets.zero,
          title: Text(l.orgDelImmediate),
          value: _immediate,
          onChanged: (v) => setState(() => _immediate = v),
        ),
        if (_immediate) ...[
          NoteBox(text: l.orgDelImmediateWarning, warning: true),
          LabelledField(
            key: const Key('org-delete-confirm'),
            controller: _confirm,
            label: l.orgDelConfirmTenant(widget.tenantId),
            plain: true,
            onChanged: (_) => setState(() {}),
          ),
        ],
      ],
    );
  }
}
