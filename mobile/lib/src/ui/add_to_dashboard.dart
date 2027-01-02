// Putting a query on a dashboard, from wherever the query was: the console or
// a chart of an explorer.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../dashboard_document.dart';
import '../explorer_oql.dart';
import '../roles.dart';
import '../sections.dart';
import '../session.dart';
import '../step_up.dart';
import 'dashboard_parts.dart';
import 'dashboards_screen.dart';
import 'form_parts.dart';
import 'theme.dart';

Future<void> addToDashboard(
  BuildContext context, {
  required SessionController session,
  required Sections sections,
  required String query,
  String title = '',
  DashboardVisualization visualization = DashboardVisualization.line,
  DashboardUnit unit = DashboardUnit.empty,
  bool stacked = false,
}) => Navigator.of(context).push(
  MaterialPageRoute<void>(
    builder: (_) => AddToDashboardScreen(
      session: session,
      sections: sections,
      query: query,
      title: title,
      visualization: visualization,
      unit: unit,
      stacked: stacked,
    ),
  ),
);

/// The button for it beside a chart. Nothing for who may not change a
/// dashboard; where the chart has no query it says why.
class AddToDashboardButton extends StatelessWidget {
  const AddToDashboardButton({
    super.key,
    required this.session,
    required this.sections,
    required this.oql,
    required this.title,
    this.visualization = DashboardVisualization.line,
    this.unit = DashboardUnit.empty,
    this.stacked = false,
  });

  final SessionController session;
  final Sections sections;
  final ExplorerOql oql;
  final String title;
  final DashboardVisualization visualization;
  final DashboardUnit unit;
  final bool stacked;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    if (!can(session.me?.role, 'dashboards.write')) {
      return const SizedBox.shrink();
    }
    final why = switch (oql.problem) {
      OqlUnsupported.regex => l.explorerOqlUnsupportedRegex,
      OqlUnsupported.key => l.explorerOqlUnsupportedKey,
      OqlUnsupported.aggregation => l.metricsExplorerOqlUnsupportedAggregation,
      null => null,
    };
    return IconButton(
      tooltip: '${l.oqlAddToDashboardButton}: $title',
      visualDensity: VisualDensity.compact,
      color: why == null ? null : Theme.of(context).disabledColor,
      onPressed: () {
        if (why != null) {
          ScaffoldMessenger.of(
            context,
          ).showSnackBar(SnackBar(content: Text(why)));
          return;
        }
        addToDashboard(
          context,
          session: session,
          sections: sections,
          query: oql.query,
          title: title,
          visualization: visualization,
          unit: unit,
          stacked: stacked,
        );
      },
      icon: const Icon(Icons.dashboard_customize_outlined, size: 20),
    );
  }
}

class AddToDashboardScreen extends StatefulWidget {
  const AddToDashboardScreen({
    super.key,
    required this.session,
    required this.sections,
    required this.query,
    required this.title,
    required this.visualization,
    required this.unit,
    required this.stacked,
  });

  final SessionController session;
  final Sections sections;
  final String query;
  final String title;
  final DashboardVisualization visualization;
  final DashboardUnit unit;
  final bool stacked;

  @override
  State<AddToDashboardScreen> createState() => _AddToDashboardScreenState();
}

class _AddToDashboardScreenState extends State<AddToDashboardScreen>
    with Changes<AddToDashboardScreen> {
  late final _title = TextEditingController(text: widget.title);
  final _name = TextEditingController();
  late String _visualization = widget.visualization.wire;

  List<DashboardSummary>? _dashboards;
  bool _unavailable = false;
  bool _new = false;
  String _id = '';
  List<DashboardPage> _pages = const [];
  String _page = '';
  Json? _done;

  OpenlogClient get _client => widget.sections.client;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _title.dispose();
    _name.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    final (list, failed) = await attempt(_client.dashboards);
    if (!mounted) return;
    setState(() {
      // A server without accounts has none at all.
      _unavailable = failed?.kind == 'serverOlder';
      failure = _unavailable ? null : failed;
      if (list == null) return;
      _dashboards = [
        for (final d in list.dashboards)
          if (d.canEdit) d,
      ]..sort((a, b) => a.name.toLowerCase().compareTo(b.name.toLowerCase()));
      _new = _dashboards!.isEmpty;
    });
    if (_dashboards case [final first, ...]) await _choose(first.id);
  }

  Future<void> _choose(String id) async {
    setState(() {
      _id = id;
      _page = '';
      _pages = const [];
    });
    final (read, failed) = await attempt(
      () async => Dashboard.fromJson(await _client.dashboard(id)),
    );
    if (!mounted || _id != id) return;
    setState(() {
      failure = failed;
      _pages = read?.pages ?? const [];
      _page = _pages.firstOrNull?.id ?? '';
    });
  }

  Future<void> _save() async {
    final first = L.of(context).dashboardsDefaultPage;
    final small = _visualization == 'billboard';
    final input = <String, Object?>{
      'title': _title.text.trim(),
      'visualization': _visualization,
      // The server puts it under the others.
      'layout': {'x': 0, 'y': 0, 'w': small ? 4 : 6, 'h': small ? 2 : 3},
      'query': widget.query,
      'unit': widget.unit.wire,
      'thresholds': <Object?>[],
      'options': {'legend': true, if (widget.stacked) 'stacked': true},
    };
    final done = await run(
      () => _new
          ? _client.createDashboard({
              'name': _name.text.trim(),
              'description': '',
              'visibility': DashboardVisibility.org.wire,
              'pages': [
                {
                  'name': first,
                  'widgets': [input],
                },
              ],
            })
          : _client.addDashboardWidget(_id, input, pageId: _page),
    );
    if (done != null) setState(() => _done = done.$1);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final all = _dashboards;
    return FormPage(
      title: l.oqlAddToDashboardTitle,
      failure: failure,
      baseUrl: widget.session.baseUrl ?? '',
      children: [
        if (_done case final done?) ...[
          Text(l.oqlAddToDashboardAdded('${done['name']}')),
          FormButtons(
            actionKey: const Key('add-open'),
            action: l.oqlAddToDashboardOpen,
            onAction: () {
              final navigator = Navigator.of(context)..pop();
              openDashboard(
                navigator.context,
                session: widget.session,
                sections: widget.sections,
                id: '${done['id']}',
                name: '${done['name']}',
              );
            },
            between: [
              TextButton(
                onPressed: () => Navigator.of(context).pop(),
                child: Text(l.close),
              ),
            ],
          ),
        ] else if (_unavailable)
          Text(l.dashboardsUnavailable)
        else if (all == null && failure == null)
          const LinearProgressIndicator()
        else if (all != null)
          ..._form(l, all),
      ],
    );
  }

  List<Widget> _form(L l, List<DashboardSummary> all) {
    final ready = _new ? _name.text.trim().isNotEmpty : _page.isNotEmpty;
    return [
      ChoiceField<bool>(
        key: const Key('add-target'),
        label: l.oqlAddToDashboardTarget,
        value: _new,
        options: [
          (false, l.oqlAddToDashboardExisting),
          (true, l.oqlAddToDashboardNew),
        ],
        disabled: {if (all.isEmpty) false},
        onChanged: (v) => setState(() => _new = v),
      ),
      if (_new)
        LabelledField(
          key: const Key('add-name'),
          controller: _name,
          label: l.dashboardsFieldsName,
          maxLength: 200,
          onChanged: (_) => setState(() {}),
        )
      else ...[
        ChoiceField<String>(
          key: const Key('add-dashboard'),
          label: l.oqlAddToDashboardDashboard,
          value: _id,
          options: [for (final d in all) (d.id, d.name)],
          onChanged: _choose,
        ),
        ChoiceField<String>(
          key: const Key('add-page'),
          label: l.oqlAddToDashboardPage,
          value: _page.isEmpty ? null : _page,
          options: [for (final p in _pages) (p.id, p.name)],
          onChanged: (p) => setState(() => _page = p),
        ),
      ],
      LabelledField(
        key: const Key('add-title'),
        controller: _title,
        label: l.dashboardsWidgetTitle,
        maxLength: 200,
      ),
      ChoiceField<String>(
        key: const Key('add-visualization'),
        label: l.dashboardsWidgetVisualization,
        value: _visualization,
        options: [
          for (final v in visualizations)
            if (v != 'markdown') (v, visualizationName(l, v)),
        ],
        onChanged: (v) => setState(() => _visualization = v),
      ),
      Text(widget.query, style: mono(Theme.of(context).textTheme.bodySmall)),
      FormButtons(
        actionKey: const Key('add-save'),
        action: l.oqlAddToDashboardSubmit,
        busy: busy,
        onAction: ready ? _save : null,
        onCancel: () => Navigator.of(context).pop(),
      ),
    ];
  }
}
