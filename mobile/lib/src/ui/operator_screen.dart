// The operator console: the organizations of the installation and what looks
// like abuse. Only for its superadmins, and on a phone only after the password.
import 'dart:convert';

import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../operator.dart';
import '../session.dart';
import '../usage.dart' show formatBytes;
import 'form_parts.dart';
import 'list_paging.dart';
import 'list_scaffold.dart';
import 'operator_org_screen.dart';
import 'severity.dart';
import 'step_up_sheet.dart';
import 'theme.dart';

class OperatorScreen extends StatefulWidget {
  const OperatorScreen({
    super.key,
    required this.session,
    required this.client,
    required this.saasMode,
  });

  final SessionController session;
  final OpenlogClient client;

  /// Whether limits, trials and suspensions are enforced at all.
  final bool saasMode;

  @override
  State<OperatorScreen> createState() => _OperatorScreenState();
}

class _OperatorScreenState extends State<OperatorScreen> {
  late final _orgs = OperatorOrgsController(widget.client);
  late final _flags = OperatorFlagsController(widget.client);
  final _search = TextEditingController();
  bool _flagsAsked = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _orgs.refresh();
      _orgs.loadPlans();
    });
  }

  @override
  void dispose() {
    _orgs.dispose();
    _flags.dispose();
    _search.dispose();
    super.dispose();
  }

  Future<void> _open(String id, String name) async {
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => OperatorOrgScreen(
          session: widget.session,
          client: widget.client,
          orgId: id,
          name: name,
          plans: _orgs.plans,
        ),
      ),
    );
    if (!mounted) return;
    await _orgs.refresh();
    if (_flagsAsked && mounted) await _flags.refresh();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return DefaultTabController(
      length: 2,
      child: Scaffold(
        appBar: AppBar(
          title: Text(l.operatorTitle),
          bottom: TabBar(
            onTap: (i) {
              if (i != 1 || _flagsAsked) return;
              _flagsAsked = true;
              _flags.refresh();
            },
            tabs: [
              Tab(
                key: const Key('operator-tab-orgs'),
                text: l.operatorTabsOrganizations,
              ),
              Tab(
                key: const Key('operator-tab-flags'),
                text: l.operatorTabsFlagged,
              ),
            ],
          ),
        ),
        body: TabBarView(
          // Only the tabs switch, so that the second one is not built, and
          // asked for, by a swipe that was meant for something else.
          physics: const NeverScrollableScrollPhysics(),
          children: [_organizations(l), _flagList(l)],
        ),
      ),
    );
  }

  Widget _organizations(L l) => ListenableBuilder(
    listenable: _orgs,
    builder: (context, _) => ListScreen<OperatorOrg>(
      controller: _orgs,
      baseUrl: widget.session.baseUrl ?? '',
      emptyTitle: _orgs.failure == null ? l.operatorEmpty : l.securityNotLoaded,
      search: SearchField(
        fieldKey: const Key('operator-search'),
        controller: _search,
        hint: l.operatorFiltersSearchPlaceholder,
        onSubmitted: (v) {
          _orgs.query = v.trim();
          _orgs.refresh();
        },
      ),
      header: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          StepUpNote(session: widget.session),
          if (!widget.saasMode) ...[
            NoteBox(text: l.operatorSaasModeOff),
            const SizedBox(height: 12),
          ],
          ChoiceField<String>(
            key: const Key('operator-state'),
            label: l.operatorFiltersState,
            value: _orgs.state,
            options: [
              ('', l.operatorFiltersAny),
              for (final s in operatorStates) (s, operatorStateLabel(l, s)),
            ],
            onChanged: (v) {
              _orgs.state = v;
              _orgs.refresh();
            },
          ),
          const SizedBox(height: 10),
          if (_orgs.plans.isNotEmpty) ...[
            ChoiceField<String>(
              key: const Key('operator-plan'),
              label: l.operatorFiltersPlan,
              value: _orgs.plan,
              options: [
                ('', l.operatorFiltersAny),
                for (final p in _orgs.plans) (p.id, p.name),
              ],
              onChanged: (v) {
                _orgs.plan = v;
                _orgs.refresh();
              },
            ),
            const SizedBox(height: 4),
          ],
          ListSortBar(
            controller: _orgs,
            columns: operatorSorts,
            label: (c) => switch (c) {
              'name' => l.operatorSortName,
              'ingest' => l.operatorSortIngest,
              'members' => l.operatorSortMembers,
              'last_ingest' => l.operatorSortLastIngest,
              _ => l.operatorSortCreated,
            },
          ),
          if (_orgs.items.isNotEmpty)
            Text(l.operatorTotal(_orgs.total), style: mutedText(context)),
        ],
      ),
      itemBuilder: (context, i) {
        final o = _orgs.items[i];
        return Card(
          key: Key('operator-org-${o.id}'),
          margin: const EdgeInsets.symmetric(vertical: 5),
          clipBehavior: Clip.antiAlias,
          child: InkWell(
            onTap: () => _open(o.id, o.name),
            child: Padding(
              padding: const EdgeInsets.fromLTRB(14, 12, 14, 12),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(o.name, style: Theme.of(context).textTheme.titleSmall),
                  Text(o.tenantId, style: mutedText(context)),
                  const SizedBox(height: 6),
                  Wrap(
                    spacing: 6,
                    runSpacing: 4,
                    children: [
                      OperatorStateTag(state: o.state.wire),
                      if (o.openFlags > 0)
                        Tag(
                          label: '${l.operatorStatesFlagged}: ${o.openFlags}',
                          level: SeverityLevel.warning,
                        ),
                      Tag(label: o.planId),
                    ],
                  ),
                  const SizedBox(height: 6),
                  Text(
                    [
                      '${l.operatorColumnsMembers}: ${o.members}',
                      '${l.operatorColumnsHosts}: ${o.activeHosts}',
                      '${l.operatorColumnsIngest}: ${formatBytes(o.ingestBytes)}',
                      '${l.operatorColumnsLastIngest}: ${o.lastIngestAt == null ? '–' : relativeTimeOf(l, o.lastIngestAt!)}',
                    ].join(' · '),
                    style: mutedText(context),
                  ),
                ],
              ),
            ),
          ),
        );
      },
    ),
  );

  Widget _flagList(L l) => ListenableBuilder(
    listenable: _flags,
    builder: (context, _) => ListScreen<AbuseFlag>(
      controller: _flags,
      baseUrl: widget.session.baseUrl ?? '',
      emptyTitle: _flags.failure == null
          ? l.operatorFlagsEmpty
          : l.securityNotLoaded,
      itemBuilder: (context, i) => FlagCard(
        flag: _flags.items[i],
        session: widget.session,
        client: widget.client,
        onChanged: _flags.refresh,
        onOpen: () => _open(_flags.items[i].orgId, _flags.items[i].orgName),
      ),
    ),
  );
}

String operatorStateLabel(L l, String state) => switch (state) {
  'active' => l.operatorStatesActive,
  'trial' => l.operatorStatesTrial,
  'suspended' => l.operatorStatesSuspended,
  'flagged' => l.operatorStatesFlagged,
  _ => state,
};

class OperatorStateTag extends StatelessWidget {
  const OperatorStateTag({super.key, required this.state});

  final String state;

  @override
  Widget build(BuildContext context) => Tag(
    label: operatorStateLabel(L.of(context), state),
    level: switch (state) {
      'suspended' => SeverityLevel.critical,
      'trial' => SeverityLevel.warning,
      _ => SeverityLevel.good,
    },
  );
}

/// Something that looked like abuse, and what became of it.
class FlagCard extends StatelessWidget {
  const FlagCard({
    super.key,
    required this.flag,
    required this.session,
    required this.client,
    required this.onChanged,
    this.onOpen,
  });

  final AbuseFlag flag;
  final SessionController session;
  final OpenlogClient client;
  final VoidCallback onChanged;

  /// Opens its organization; null on the page of that organization.
  final VoidCallback? onOpen;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final f = flag;
    Future<void> resolve(String label, String status) async {
      final done = await askReason(
        context,
        session: session,
        title: label,
        label: l.operatorFlagsNote,
        send: (note) =>
            client.resolveOperatorFlag(f.id, status: status, note: note),
      );
      if (done) onChanged();
    }

    return Card(
      key: Key('flag-${f.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(switch (f.kind) {
              AbuseFlagKind.ingestSpike => l.operatorFlagsKindsIngestSpike,
              AbuseFlagKind.newOrgHosts => l.operatorFlagsKindsNewOrgHosts,
              AbuseFlagKind.ingestSourceIps =>
                l.operatorFlagsKindsIngestSourceIps,
              AbuseFlagKind.unknown => '?',
            }, style: Theme.of(context).textTheme.titleSmall),
            const SizedBox(height: 4),
            Wrap(
              spacing: 6,
              runSpacing: 4,
              children: [
                Tag(
                  label: switch (f.status) {
                    AbuseFlagStatus.open => l.operatorFlagsStatusOpen,
                    AbuseFlagStatus.dismissed => l.operatorFlagsStatusDismissed,
                    AbuseFlagStatus.actioned => l.operatorFlagsStatusActioned,
                    AbuseFlagStatus.unknown => '?',
                  },
                  level: f.status == AbuseFlagStatus.open
                      ? SeverityLevel.warning
                      : SeverityLevel.unknown,
                ),
                if (f.autoSuspended)
                  Tag(
                    label: l.operatorFlagsAutoSuspended,
                    level: SeverityLevel.critical,
                  ),
              ],
            ),
            if (onOpen != null)
              TextButton(
                key: Key('flag-org-${f.id}'),
                style: TextButton.styleFrom(padding: EdgeInsets.zero),
                onPressed: onOpen,
                child: Text('${f.orgName} (${f.tenantId})'),
              ),
            const SizedBox(height: 4),
            Text(
              jsonEncode(f.details ?? const <String, Object?>{}),
              style: mono(mutedText(context)),
            ),
            const SizedBox(height: 4),
            Text(
              '${l.operatorFlagsOccurrences(f.occurrences)} · '
              '${l.operatorFlagsLastSeen} ${relativeTimeOf(l, f.lastSeenAt)}',
              style: mutedText(context),
            ),
            if (f.status == AbuseFlagStatus.open)
              Wrap(
                spacing: 4,
                children: [
                  TextButton(
                    key: Key('flag-dismiss-${f.id}'),
                    onPressed: () =>
                        resolve(l.operatorFlagsDismiss, 'dismissed'),
                    child: Text(l.operatorFlagsDismiss),
                  ),
                  TextButton(
                    key: Key('flag-actioned-${f.id}'),
                    onPressed: () =>
                        resolve(l.operatorFlagsActioned, 'actioned'),
                    child: Text(l.operatorFlagsActioned),
                  ),
                ],
              ),
            if (f.resolutionNote.isNotEmpty) Text(f.resolutionNote),
          ],
        ),
      ),
    );
  }
}

/// Asks why, as every change of an operator does, and sends it. True when it was
/// done.
Future<bool> askReason(
  BuildContext context, {
  required SessionController session,
  required String title,
  required Future<void> Function(String reason) send,
  String? label,
  String? hint,
  bool destructive = false,
  List<Widget> Function(BuildContext context, StateSetter setState)? fields,
}) async {
  final done = await showModalBottomSheet<bool>(
    context: context,
    isScrollControlled: true,
    useSafeArea: true,
    showDragHandle: true,
    builder: (_) => _ReasonSheet(
      session: session,
      title: title,
      label: label,
      hint: hint,
      destructive: destructive,
      fields: fields,
      send: send,
    ),
  );
  return done ?? false;
}

class _ReasonSheet extends StatefulWidget {
  const _ReasonSheet({
    required this.session,
    required this.title,
    required this.send,
    required this.destructive,
    this.label,
    this.hint,
    this.fields,
  });

  final SessionController session;
  final String title;
  final String? label;
  final String? hint;
  final bool destructive;
  final List<Widget> Function(BuildContext, StateSetter)? fields;
  final Future<void> Function(String reason) send;

  @override
  State<_ReasonSheet> createState() => _ReasonSheetState();
}

class _ReasonSheetState extends State<_ReasonSheet> with Changes {
  final _reason = TextEditingController();

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final r = await run<void>(() => widget.send(_reason.text.trim()));
    if (r != null && mounted) Navigator.of(context).pop(true);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return SheetBody(
      children: [
        Text(widget.title, style: Theme.of(context).textTheme.titleMedium),
        if (widget.hint case final hint?) ...[
          const SizedBox(height: 8),
          Text(hint, style: mutedText(context)),
        ],
        const SizedBox(height: 12),
        ...?widget.fields?.call(context, setState),
        LabelledField(
          key: const Key('operator-reason'),
          controller: _reason,
          label: widget.label ?? l.securityReason,
          helper: widget.label == null ? l.scannerPermissionReasonHint : null,
          lines: 2,
          maxLength: 1000,
          onChanged: (_) => setState(() {}),
        ),
        ChangeFailure(failure: failure, session: widget.session),
        const SizedBox(height: 16),
        FormButtons(
          actionKey: const Key('operator-confirm'),
          action: widget.title,
          destructive: widget.destructive,
          busy: busy,
          onAction: _reason.text.trim().length < 3 ? null : _send,
          onCancel: () => Navigator.of(context).pop(false),
        ),
      ],
    );
  }
}
