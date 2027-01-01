// For whoever operates an installation that is open to others: which
// organizations may use openlog-scanner (docs/contracts/scanner.md, D-171). The
// rest of the operator console stays in the browser.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../list_controller.dart';
import '../session.dart';
import 'form_parts.dart';
import 'list_scaffold.dart';
import 'severity.dart';
import 'step_up_sheet.dart';

class ScannerPermissionController extends PagedListController<OperatorOrg> {
  ScannerPermissionController(this.client) : super(sort: 'name');

  final OpenlogClient client;
  String query = '';

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<ListPage<OperatorOrg>> fetchPage(int offset) async {
    final page = await client.operatorOrgs(
      q: query,
      limit: limit,
      offset: offset,
    );
    return ListPage(
      page.organizations,
      hasMore: offset + page.organizations.length < page.total,
    );
  }
}

class ScannerPermissionScreen extends StatefulWidget {
  const ScannerPermissionScreen({
    super.key,
    required this.session,
    required this.client,
  });

  final SessionController session;
  final OpenlogClient client;

  @override
  State<ScannerPermissionScreen> createState() =>
      _ScannerPermissionScreenState();
}

class _ScannerPermissionScreenState extends State<ScannerPermissionScreen> {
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

  Future<void> _ask(OperatorOrg o) async {
    final done = await showModalBottomSheet<bool>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      showDragHandle: true,
      builder: (_) => _PermissionSheet(
        session: widget.session,
        client: widget.client,
        org: o,
      ),
    );
    if ((done ?? false) && mounted) await _c.refresh();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(l.scannerPermissionTitle)),
      body: ListenableBuilder(
        listenable: _c,
        builder: (context, _) => ListScreen<OperatorOrg>(
          controller: _c,
          baseUrl: widget.session.baseUrl ?? '',
          emptyTitle: _c.failure == null
              ? l.scannerPermissionEmpty
              : l.securityNotLoaded,
          search: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                l.operatorActionsAllowScannerHint,
                style: mutedText(context),
              ),
              const SizedBox(height: 8),
              StepUpNote(session: widget.session),
              SearchField(
                fieldKey: const Key('scanner-permission-search'),
                controller: _search,
                hint: l.scannerPermissionSearch,
                onSubmitted: (v) {
                  _c.query = v;
                  _c.refresh();
                },
              ),
            ],
          ),
          itemBuilder: (context, i) {
            final o = _c.items[i];
            final allowed = o.scannerAllowed ?? false;
            return Card(
              key: Key('scanner-org-${o.id}'),
              margin: const EdgeInsets.symmetric(vertical: 5),
              child: Padding(
                padding: const EdgeInsets.fromLTRB(14, 12, 14, 6),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(o.name, style: Theme.of(context).textTheme.titleSmall),
                    Text(o.tenantId, style: mutedText(context)),
                    Wrap(
                      spacing: 8,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: [
                        if (allowed)
                          Tag(
                            label: l.scannerPermissionAllowed,
                            level: SeverityLevel.good,
                          ),
                        TextButton(
                          key: Key('scanner-permission-${o.id}'),
                          onPressed: () => _ask(o),
                          child: Text(
                            allowed
                                ? l.operatorActionsDenyScanner
                                : l.operatorActionsAllowScanner,
                          ),
                        ),
                      ],
                    ),
                  ],
                ),
              ),
            );
          },
        ),
      ),
    );
  }
}

/// Every change of an operator has a reason, which the organization can read.
class _PermissionSheet extends StatefulWidget {
  const _PermissionSheet({
    required this.session,
    required this.client,
    required this.org,
  });

  final SessionController session;
  final OpenlogClient client;
  final OperatorOrg org;

  @override
  State<_PermissionSheet> createState() => _PermissionSheetState();
}

class _PermissionSheetState extends State<_PermissionSheet>
    with Changes<_PermissionSheet> {
  final _reason = TextEditingController();
  late final bool _allow = !(widget.org.scannerAllowed ?? false);

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final r = await run<void>(
      () => widget.client.setOrgScannerAllowed(
        widget.org.id,
        allowed: _allow,
        reason: _reason.text.trim(),
      ),
    );
    if (r != null && mounted) Navigator.of(context).pop(true);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return SheetBody(
      children: [
        Text(widget.org.name, style: Theme.of(context).textTheme.titleMedium),
        const SizedBox(height: 12),
        LabelledField(
          key: const Key('scanner-permission-reason'),
          controller: _reason,
          label: l.securityReason,
          helper: l.scannerPermissionReasonHint,
          maxLength: 1000,
          onChanged: (_) => setState(() {}),
        ),
        ChangeFailure(failure: failure, session: widget.session),
        const SizedBox(height: 16),
        FormButtons(
          actionKey: const Key('scanner-permission-confirm'),
          action: _allow
              ? l.operatorActionsAllowScanner
              : l.operatorActionsDenyScanner,
          destructive: !_allow,
          busy: busy,
          onAction: _reason.text.trim().length < 3 ? null : _send,
          onCancel: () => Navigator.of(context).pop(false),
        ),
      ],
    );
  }
}
