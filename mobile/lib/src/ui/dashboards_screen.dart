// The dashboards: the list, one of them, and changing it.
//
// On the web a dashboard is a grid of twelve columns that widgets are dragged
// around on. A phone shows the same widgets in one column, in reading order,
// and changes the grid through that order (dashboard_document.dart, D-200).
import 'dart:async';
import 'dart:convert';

import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../dashboard_document.dart';
import '../dashboards.dart';
import '../files.dart';
import '../roles.dart';
import '../sections.dart';
import '../session.dart';
import '../step_up.dart';
import 'dashboard_forms.dart';
import 'dashboard_parts.dart';
import 'dashboard_sharing_screen.dart';
import 'dashboard_versions_screen.dart';
import 'failure_text.dart';
import 'form_parts.dart';
import 'list_paging.dart';
import 'list_scaffold.dart';
import 'range_picker.dart';
import 'security_labels.dart' show confirmSecurity;
import 'widget_editor_screen.dart';

Future<void> openDashboard(
  BuildContext context, {
  required SessionController session,
  required Sections sections,
  required String id,
  required String name,
}) => Navigator.of(context).push(
  MaterialPageRoute<void>(
    builder: (_) => DashboardViewScreen(
      session: session,
      sections: sections,
      id: id,
      title: name,
    ),
  ),
);

/// Fetches the file of a dashboard and hands it to the person.
Future<SessionFailure?> exportDashboard(OpenlogClient client, String id) async {
  final (file, failed) = await attempt(() => client.exportDashboard(id));
  if (file == null) return failed;
  final saved = await saveFile(
    exportFileName('${file['name']}'),
    'application/json',
    (out) async =>
        out.add(utf8.encode(const JsonEncoder.withIndent('  ').convert(file))),
  );
  return saved == SaveResult.failed
      ? const SessionFailure('fileNotSaved', '')
      : null;
}

class DashboardsBody extends StatefulWidget {
  const DashboardsBody({
    super.key,
    required this.session,
    required this.sections,
  });

  final SessionController session;
  final Sections sections;

  @override
  State<DashboardsBody> createState() => _DashboardsBodyState();
}

class _DashboardsBodyState extends State<DashboardsBody>
    with Changes<DashboardsBody> {
  final _search = TextEditingController();

  DashboardsController get _c => widget.sections.dashboards;
  OpenlogClient get _client => widget.sections.client;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _c.refresh());
  }

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  bool get _mayCreate => can(widget.session.me?.role, 'dashboards.write');

  Future<void> _open(String id, String name) async {
    await openDashboard(
      context,
      session: widget.session,
      sections: widget.sections,
      id: id,
      name: name,
    );
    if (mounted) unawaited(_c.refresh());
  }

  /// A form that makes a dashboard, which is then opened.
  Future<void> _make(Widget form) async {
    final made = await Navigator.of(
      context,
    ).push<Json>(MaterialPageRoute(builder: (_) => form));
    if (made == null || !mounted) return;
    await _open('${made['id']}', '${made['name']}');
  }

  Future<void> _settings() async {
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => DashboardOrgSettingsScreen(
          session: widget.session,
          client: _client,
        ),
      ),
    );
    if (mounted) unawaited(_c.refresh());
  }

  Future<void> _act(String action, DashboardSummary d) async {
    final l = L.of(context);
    switch (action) {
      case 'duplicate':
        final made = await run(() => _client.duplicateDashboard(d.id));
        if (made != null) await _c.refresh();
      case 'export':
        final done = await run(() => exportDashboard(_client, d.id));
        if (done?.$1 case final failed?) setState(() => failure = failed);
      case 'delete':
        final sure = await confirmSecurity(
          context,
          title: l.dashboardsDeleteTitle(d.name),
          body: l.dashboardsDeleteBody,
          action: l.dashboardsDelete,
        );
        if (!sure) return;
        final done = await run(() => _client.deleteDashboard(d.id));
        if (done != null) await _c.refresh();
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return ListenableBuilder(
      listenable: _c,
      builder: (context, _) => ListScreen(
        controller: _c,
        baseUrl: widget.session.baseUrl ?? '',
        search: SearchField(
          fieldKey: const Key('dashboards-search'),
          controller: _search,
          hint: l.dashboardsSearch,
          onSubmitted: (value) {
            _c.query = value;
            _c.refresh();
          },
        ),
        emptyTitle: _c.unavailable
            ? l.dashboardsUnavailable
            : _c.query.trim().isNotEmpty
            ? l.dashboardsNoMatches
            : l.dashboardsEmpty,
        header: _c.unavailable ? null : _header(l),
        itemBuilder: (context, i) => _DashboardTile(
          summary: _c.items[i],
          mayCreate: _mayCreate,
          busy: busy,
          onOpen: () => _open(_c.items[i].id, _c.items[i].name),
          onAction: (a) => _act(a, _c.items[i]),
        ),
      ),
    );
  }

  Widget _header(L l) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      Wrap(
        spacing: 8,
        runSpacing: 8,
        children: [
          if (_mayCreate) ...[
            FilledButton.icon(
              key: const Key('dashboard-create'),
              onPressed: () => _make(
                CreateDashboardScreen(session: widget.session, client: _client),
              ),
              icon: const Icon(Icons.add, size: 18),
              label: Text(l.dashboardsCreate),
            ),
            OutlinedButton.icon(
              key: const Key('dashboard-import'),
              onPressed: () => _make(
                ImportDashboardScreen(session: widget.session, client: _client),
              ),
              icon: const Icon(Icons.upload_file_outlined, size: 18),
              label: Text(l.dashboardsImport),
            ),
          ],
          if (_c.settings?.canEdit ?? false)
            OutlinedButton.icon(
              key: const Key('dashboard-org-settings'),
              onPressed: _settings,
              icon: const Icon(Icons.settings_outlined, size: 18),
              label: Text(l.dashboardSharing),
            ),
        ],
      ),
      if (_c.settings case final s?) ...[
        const SizedBox(height: 8),
        Text(
          s.shareLinksEnabled ? l.dashboardSharingOn : l.dashboardSharingOff,
          style: mutedText(context),
        ),
        if (s.reportDomains.isNotEmpty)
          Text(
            '${l.dashboardReportDomains}: ${s.reportDomains.join(', ')}',
            style: mutedText(context),
          ),
      ],
      ChangeFailure(failure: failure, session: widget.session),
      if (_c.items.length > 1)
        ListSortBar(
          controller: _c,
          columns: DashboardsController.sorts,
          label: (c) => switch (c) {
            'visibility' => l.dashboardsColumnsVisibility,
            'widgets' => l.dashboardsColumnsWidgets,
            'owner' => l.dashboardsColumnsOwner,
            'updated' => l.dashboardsColumnsUpdated,
            _ => l.dashboardsColumnsName,
          },
        ),
    ],
  );
}

class _DashboardTile extends StatelessWidget {
  const _DashboardTile({
    required this.summary,
    required this.mayCreate,
    required this.busy,
    required this.onOpen,
    required this.onAction,
  });

  final DashboardSummary summary;
  final bool mayCreate;
  final bool busy;
  final VoidCallback onOpen;
  final ValueChanged<String> onAction;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final d = summary;
    return Card(
      key: Key('dashboard-${d.id}'),
      margin: const EdgeInsets.symmetric(vertical: 6, horizontal: 4),
      child: ListTile(
        title: Text(d.name),
        subtitle: Text(
          [
            if (d.description.isNotEmpty) d.description,
            '${visibilityName(l, d.visibility)} · '
                '${l.dashboardWidgets(d.widgetCount, d.pageCount)}',
            [
              if (d.createdByEmail.isNotEmpty) d.createdByEmail,
              relativeTimeOf(l, d.updatedAt),
            ].join(' · '),
          ].join('\n'),
        ),
        trailing: PopupMenuButton<String>(
          key: Key('dashboard-menu-${d.id}'),
          enabled: !busy,
          tooltip: l.dashboardsColumnsActions,
          onSelected: onAction,
          itemBuilder: (_) => [
            if (mayCreate)
              PopupMenuItem(
                value: 'duplicate',
                child: Text(l.dashboardsDuplicate),
              ),
            PopupMenuItem(value: 'export', child: Text(l.dashboardsExport)),
            if (mayCreate && d.canEdit)
              PopupMenuItem(value: 'delete', child: Text(l.dashboardsDelete)),
          ],
        ),
        onTap: onOpen,
      ),
    );
  }
}

/// Several taps on "up" are one version.
const _moveWait = Duration(milliseconds: 800);

class DashboardViewScreen extends StatefulWidget {
  const DashboardViewScreen({
    super.key,
    required this.session,
    required this.sections,
    required this.id,
    required this.title,
  });

  final SessionController session;
  final Sections sections;
  final String id;
  final String title;

  @override
  State<DashboardViewScreen> createState() => _DashboardViewScreenState();
}

class _DashboardViewScreenState extends State<DashboardViewScreen>
    with Changes<DashboardViewScreen> {
  late final _c = DashboardViewController(widget.sections.client, widget.id);
  bool _editing = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _c.load());
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  Role? get _role => widget.session.me?.role;
  bool get _mayEdit =>
      (_c.dashboard?.canEdit ?? false) && can(_role, 'dashboards.write');

  Future<void> _push(Widget page) =>
      Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => page));

  Future<void> _editWidget(Json w, {bool isNew = false}) => _push(
    WidgetEditorScreen(
      session: widget.session,
      sections: widget.sections,
      dashboard: _c,
      pageId: _c.pageId,
      initial: w,
      isNew: isNew,
    ),
  );

  void _add() =>
      _editWidget(newWidget(_c.document!.widgetsOf(_c.pageId)), isNew: true);

  Future<void> _menu(String action) async {
    switch (action) {
      case 'settings':
        await _push(
          DashboardSettingsScreen(
            session: widget.session,
            sections: widget.sections,
            dashboard: _c,
          ),
        );
      case 'share':
        await _push(
          DashboardSharesScreen(
            session: widget.session,
            client: _c.client,
            dashboard: _c.dashboard!,
            range: widget.sections.range.value,
            locked: lockedVariables(_c.dashboard!.variables, _c.variables),
          ),
        );
      case 'reports':
        await _push(
          DashboardReportsScreen(
            session: widget.session,
            client: _c.client,
            dashboard: _c.dashboard!,
            locked: lockedVariables(_c.dashboard!.variables, _c.variables),
          ),
        );
      case 'history':
        // The history compares with what is stored.
        await _c.save();
        if (!mounted) return;
        final restored = await Navigator.of(context).push<Json>(
          MaterialPageRoute(
            builder: (_) => DashboardVersionsScreen(
              session: widget.session,
              client: _c.client,
              dashboard: _c.dashboard!,
            ),
          ),
        );
        if (restored != null) _c.replaced(restored);
      case 'duplicate':
        final made = await run(() => _c.client.duplicateDashboard(widget.id));
        if (made == null || !mounted) return;
        await openDashboard(
          context,
          session: widget.session,
          sections: widget.sections,
          id: '${made.$1['id']}',
          name: '${made.$1['name']}',
        );
      case 'export':
        final done = await run(() => exportDashboard(_c.client, widget.id));
        if (done?.$1 case final failed?) setState(() => failure = failed);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return ListenableBuilder(
      listenable: _c,
      builder: (context, _) {
        final d = _c.dashboard;
        final mayShare =
            d != null && (_mayEdit || can(_role, 'dashboards.manage'));
        final page = Scaffold(
          appBar: AppBar(
            title: Text(
              d?.name ?? widget.title,
              overflow: TextOverflow.ellipsis,
            ),
            actions: [
              if (d != null)
                RangeChip(
                  controller: widget.sections.range,
                  onPick: () {
                    widget.sections.markRangeStale();
                    _c.runWidgets(again: true);
                  },
                ),
              if (_mayEdit)
                IconButton(
                  key: const Key('dashboard-edit'),
                  tooltip: _editing
                      ? l.dashboardsDoneEditing
                      : l.dashboardsEdit,
                  isSelected: _editing,
                  onPressed: () => setState(() => _editing = !_editing),
                  icon: const Icon(Icons.edit_outlined),
                  selectedIcon: const Icon(Icons.check),
                ),
              if (d != null)
                PopupMenuButton<String>(
                  key: const Key('dashboard-menu'),
                  enabled: !busy,
                  tooltip: l.dashboardsColumnsActions,
                  onSelected: _menu,
                  itemBuilder: (_) => [
                    for (final (value, label, shown) in [
                      ('settings', l.dashboardsSettingsTitle, _mayEdit),
                      ('share', l.dashboardsShareTitle, mayShare),
                      ('reports', l.dashboardsReportsTitle, mayShare),
                      ('history', l.dashboardsHistoryTitle, true),
                      (
                        'duplicate',
                        l.dashboardsDuplicate,
                        can(_role, 'dashboards.write'),
                      ),
                      ('export', l.dashboardsExport, true),
                    ])
                      if (shown)
                        PopupMenuItem(value: value, child: Text(label)),
                  ],
                ),
            ],
          ),
          floatingActionButton: _mayEdit && !_c.conflict
              ? FloatingActionButton.extended(
                  key: const Key('widget-add'),
                  // It comes and goes with a conflict, also while a page closes.
                  heroTag: null,
                  // Only the plus while reading, so that less is under it.
                  isExtended: _editing,
                  tooltip: l.dashboardsAddWidget,
                  onPressed: _add,
                  icon: const Icon(Icons.add),
                  label: Text(l.dashboardsAddWidget),
                )
              : null,
          body: SafeArea(
            child: d == null
                ? _c.failure == null
                      ? const Center(child: CircularProgressIndicator())
                      : ListView(
                          padding: const EdgeInsets.all(16),
                          children: [
                            FailureBanner(
                              failure: _c.failure,
                              baseUrl: widget.session.baseUrl ?? '',
                            ),
                            TextButton(
                              onPressed: _c.load,
                              child: Text(l.retry),
                            ),
                          ],
                        )
                : _content(l, d),
          ),
        );
        // A change that could not be saved is not given up by leaving.
        return UnsavedGuard(changed: _c.saveFailure != null, child: page);
      },
    );
  }

  Widget _content(L l, Dashboard d) {
    final widgets = _c.widgets;
    final head = [
      Text(
        [
          visibilityName(l, d.visibility),
          if (_c.saving) l.dashboardsSaving,
        ].join(' · '),
        key: const Key('dashboard-state'),
        style: mutedText(context),
      ),
      if (d.description.isNotEmpty) Text(d.description),
      FailureBanner(
        failure: _c.failure ?? failure,
        baseUrl: widget.session.baseUrl ?? '',
      ),
      if (_c.conflict) ConflictBox(onReload: _c.load),
      if (_c.saveFailure != null) ...[
        FailureBanner(
          failure: _c.saveFailure,
          baseUrl: widget.session.baseUrl ?? '',
        ),
        Wrap(
          spacing: 8,
          children: [
            TextButton(
              key: const Key('dashboard-save-retry'),
              onPressed: _c.save,
              child: Text(l.retry),
            ),
            TextButton(
              key: const Key('dashboard-save-discard'),
              onPressed: _c.discard,
              child: Text(l.unsavedLeave),
            ),
          ],
        ),
      ],
      if (d.variables.isNotEmpty) VariablesBar(controller: _c),
      if (_c.filters.isNotEmpty) _filters(l),
      if (d.pages.length > 1)
        SingleChildScrollView(
          scrollDirection: Axis.horizontal,
          child: Row(
            children: [
              for (final p in d.pages)
                Padding(
                  padding: const EdgeInsets.only(right: 8),
                  child: ChoiceChip(
                    key: Key('page-${p.id}'),
                    label: Text(p.name),
                    selected: p.id == _c.pageId,
                    onSelected: (_) => _c.showPage(p.id),
                  ),
                ),
            ],
          ),
        ),
      if (_editing) Text(l.dashboardsPhoneEditHint, style: mutedText(context)),
      if (widgets.isEmpty)
        Padding(
          padding: const EdgeInsets.symmetric(vertical: 40),
          child: Text(l.dashboardsEmptyPage, textAlign: TextAlign.center),
        ),
    ];
    return RefreshIndicator(
      // What is not saved yet stays; reading it again would give it up.
      onRefresh: () =>
          _c.unsaved || _c.conflict ? _c.runWidgets(again: true) : _c.load(),
      child: ListView.builder(
        padding: const EdgeInsets.fromLTRB(12, 12, 12, 96),
        itemCount: head.length + widgets.length + 1,
        itemBuilder: (context, i) {
          if (i < head.length) {
            return Padding(
              padding: const EdgeInsets.fromLTRB(4, 0, 4, 8),
              child: head[i],
            );
          }
          final n = i - head.length;
          if (n == widgets.length) {
            return _c.loading
                ? Padding(
                    padding: const EdgeInsets.all(16),
                    child: Text(
                      l.dashboardLoading,
                      textAlign: TextAlign.center,
                    ),
                  )
                : const SizedBox.shrink();
          }
          return _WidgetCard(
            // So that a chart keeps its state while it is moved.
            key: Key('widget-${widgets[n].id}'),
            controller: _c,
            widget: widgets[n],
            editing: _editing && _mayEdit && !_c.conflict,
            first: n == 0,
            last: n == widgets.length - 1,
            onEdit: _editWidget,
          );
        },
      ),
    );
  }

  Widget _filters(L l) => Wrap(
    key: const Key('dashboard-filters'),
    spacing: 8,
    runSpacing: 4,
    crossAxisAlignment: WrapCrossAlignment.center,
    children: [
      for (final f in _c.filters)
        InputChip(
          label: Text(
            '${f.attribute} = ${f.value.isEmpty ? l.oqlResultEmptyValue : f.value}',
          ),
          deleteButtonTooltipMessage: l.dashboardsFiltersRemove(
            f.attribute,
            f.value,
          ),
          onDeleted: () => _c.setFilters([
            for (final g in _c.filters)
              if (g != f) g,
          ]),
        ),
      TextButton(
        onPressed: () => _c.setFilters(const []),
        child: Text(l.dashboardsFiltersClear),
      ),
    ],
  );
}

class _WidgetCard extends StatelessWidget {
  const _WidgetCard({
    super.key,
    required this.controller,
    required this.widget,
    required this.editing,
    required this.first,
    required this.last,
    required this.onEdit,
  });

  final DashboardViewController controller;
  final DashboardWidget widget;
  final bool editing;
  final bool first;
  final bool last;
  final ValueChanged<Json> onEdit;

  void _move(int by) {
    final (page, id) = (controller.pageId, widget.id);
    controller.change((d) => d.moveWidget(page, id, by), wait: _moveWait);
  }

  Future<void> _act(BuildContext context, String action) async {
    final l = L.of(context);
    final (page, id) = (controller.pageId, widget.id);
    switch (action) {
      case 'edit':
        final stored = controller.document?.widget(page, id);
        if (stored != null) onEdit(stored);
      case 'size':
        final size = await showModalBottomSheet<(int, int)>(
          context: context,
          isScrollControlled: true,
          useSafeArea: true,
          showDragHandle: true,
          builder: (_) => _SizeSheet(w: widget.layout.w, h: widget.layout.h),
        );
        if (size == null) return;
        controller.change(
          (d) => d.resizeWidget(page, id, w: size.$1, h: size.$2),
        );
      case 'duplicate':
        controller.change(
          (d) => d.duplicateWidget(page, id, l.dashboardsCopySuffix),
        );
      case 'delete':
        final sure = await confirmSecurity(
          context,
          title: l.dashboardsWidgetDeleteTitle(
            widget.title.isEmpty ? l.dashboardsWidgetUntitled : widget.title,
          ),
          body: l.dashboardsWidgetDeleteBody,
          action: l.dashboardsWidgetDelete,
        );
        if (sure) controller.change((d) => d.removeWidget(page, id));
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final text = Theme.of(context).textTheme;
    final title = widget.title.isEmpty
        ? l.dashboardsWidgetUntitled
        : widget.title;
    // What was just added has no id yet that a change could name.
    final changeable = editing && !isDraft(widget.id);
    return Card(
      margin: const EdgeInsets.symmetric(vertical: 6, horizontal: 4),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (editing || widget.title.isNotEmpty)
              Padding(
                padding: const EdgeInsets.only(bottom: 10),
                child: Row(
                  children: [
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(title, style: text.titleSmall),
                          if (editing)
                            Text(
                              '${widthName(l, widget.layout.w)} · '
                              '${l.dashboardsSizeRows(widget.layout.h)}',
                              style: mutedText(context),
                            ),
                        ],
                      ),
                    ),
                    if (changeable) ...[
                      IconButton(
                        key: Key('widget-up-${widget.id}'),
                        tooltip: l.dashboardsWidgetMoveUp(title),
                        onPressed: first ? null : () => _move(-1),
                        icon: const Icon(Icons.arrow_upward),
                      ),
                      IconButton(
                        key: Key('widget-down-${widget.id}'),
                        tooltip: l.dashboardsWidgetMoveDown(title),
                        onPressed: last ? null : () => _move(1),
                        icon: const Icon(Icons.arrow_downward),
                      ),
                      PopupMenuButton<String>(
                        key: Key('widget-menu-${widget.id}'),
                        tooltip: l.dashboardsWidgetMenu(title),
                        onSelected: (a) => _act(context, a),
                        itemBuilder: (_) => [
                          for (final (value, label) in [
                            ('edit', l.dashboardsWidgetEdit),
                            ('size', l.dashboardsSizeTitle),
                            ('duplicate', l.dashboardsWidgetDuplicate),
                            ('delete', l.dashboardsWidgetDelete),
                          ])
                            PopupMenuItem(value: value, child: Text(label)),
                        ],
                      ),
                    ],
                  ],
                ),
              ),
            DashboardWidgetBody(
              widget: widget,
              result: controller.results[widget.id],
              error: controller.widgetErrors[widget.id],
              onSelect: editing
                  ? null
                  : (result, values) => controller.setFilters(
                      toggleFilters(
                        controller.filters,
                        filtersForFacets(result, values),
                      ),
                    ),
            ),
          ],
        ),
      ),
    );
  }
}

class _SizeSheet extends StatefulWidget {
  const _SizeSheet({required this.w, required this.h});

  final int w;
  final int h;

  @override
  State<_SizeSheet> createState() => _SizeSheetState();
}

class _SizeSheetState extends State<_SizeSheet> {
  late int _w = widget.w;
  late int _h = widget.h;

  @override
  Widget build(BuildContext context) => SheetBody(
    children: [
      Text(
        L.of(context).dashboardsSizeTitle,
        style: Theme.of(context).textTheme.titleMedium,
      ),
      const SizedBox(height: 14),
      SizeFields(
        w: _w,
        h: _h,
        onChanged: (w, h) => setState(() {
          _w = w;
          _h = h;
        }),
      ),
      const SizedBox(height: 14),
      FormButtons(
        actionKey: const Key('size-save'),
        action: L.of(context).dashboardsSizeSave,
        onAction: () => Navigator.of(context).pop((_w, _h)),
        onCancel: () => Navigator.of(context).pop(),
      ),
    ],
  );
}

/// One chip for each variable of the dashboard, with what is selected.
class VariablesBar extends StatelessWidget {
  const VariablesBar({super.key, required this.controller});

  final DashboardViewController controller;

  Future<void> _choose(BuildContext context, DashboardVariable v) async {
    final chosen = await showModalBottomSheet<List<String>>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      showDragHandle: true,
      builder: (_) => _VariableSheet(
        client: controller.client,
        variable: v,
        selected: selectedValues(v, controller.variables),
      ),
    );
    if (chosen != null) controller.setVariable(v.name, chosen);
  }

  String _chosen(L l, DashboardVariable v) =>
      switch (selectedValues(v, controller.variables)) {
        final s when isAll(s) => l.dashboardsSharedAll,
        [final one] => one,
        final s => l.dashboardsVariablesSelected(s.length),
      };

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Wrap(
      key: const Key('dashboard-variables'),
      spacing: 8,
      runSpacing: 4,
      children: [
        for (final v
            in controller.dashboard?.variables ?? const <DashboardVariable>[])
          ActionChip(
            key: Key('variable-${v.name}'),
            avatar: const Icon(Icons.arrow_drop_down),
            label: Text(
              '${v.label.isEmpty ? v.name : v.label}: ${_chosen(l, v)}',
            ),
            onPressed: () => _choose(context, v),
          ),
      ],
    );
  }
}

class _VariableSheet extends StatefulWidget {
  const _VariableSheet({
    required this.client,
    required this.variable,
    required this.selected,
  });

  final OpenlogClient client;
  final DashboardVariable variable;
  final List<String> selected;

  @override
  State<_VariableSheet> createState() => _VariableSheetState();
}

class _VariableSheetState extends State<_VariableSheet>
    with Changes<_VariableSheet> {
  late final _text = TextEditingController(
    text: isAll(widget.selected) ? '' : widget.selected.first,
  );
  late Set<String> _chosen = isAll(widget.selected)
      ? {}
      : widget.selected.toSet();
  late List<String> _options = {...widget.variable.values, ..._chosen}.toList();

  @override
  void initState() {
    super.initState();
    final v = widget.variable;
    if (v.type == DashboardVariableType.query && v.query.trim().isNotEmpty) {
      WidgetsBinding.instance.addPostFrameCallback((_) => _load());
    }
  }

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    final found = await run(
      () => widget.client.runQuery(
        widget.variable.query,
        range: widget.client.windowQuery(),
      ),
    );
    if (found == null) return;
    setState(
      () => _options = {...variableOptions(found.$1.rows), ..._chosen}.toList(),
    );
  }

  void _done(List<String> values) => Navigator.of(context).pop(values);

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final v = widget.variable;
    final text = v.type == DashboardVariableType.text;
    return SheetBody(
      children: [
        Text(
          v.label.isEmpty ? v.name : v.label,
          style: Theme.of(context).textTheme.titleMedium,
        ),
        const SizedBox(height: 10),
        FailureBanner(failure: failure, baseUrl: widget.client.baseUrl),
        if (busy) const LinearProgressIndicator(),
        if (text)
          LabelledField(
            key: const Key('variable-text'),
            controller: _text,
            label: l.dashboardsVariablesValue,
            plain: true,
          )
        else ...[
          if (v.includeAll || _chosen.isEmpty)
            CheckboxListTile(
              key: const Key('variable-all'),
              contentPadding: EdgeInsets.zero,
              title: Text(l.dashboardsSharedAll),
              value: _chosen.isEmpty,
              onChanged: (_) =>
                  v.multi ? setState(() => _chosen = {}) : _done(const ['*']),
            ),
          for (final o in _options)
            CheckboxListTile(
              key: Key('variable-option-$o'),
              contentPadding: EdgeInsets.zero,
              title: Text(o),
              value: _chosen.contains(o),
              // One value is chosen with one tap.
              onChanged: (on) => v.multi
                  ? setState(() => on! ? _chosen.add(o) : _chosen.remove(o))
                  : _done([o]),
            ),
        ],
        if (text || v.multi) ...[
          const SizedBox(height: 10),
          FormButtons(
            actionKey: const Key('variable-apply'),
            action: l.rangeApply,
            onAction: () {
              final typed = _text.text.trim();
              if (text) return _done(typed.isEmpty ? const [] : [typed]);
              _done(_chosen.isEmpty ? const ['*'] : _chosen.toList());
            },
          ),
        ],
      ],
    );
  }
}
