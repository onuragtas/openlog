// Writing one widget of a dashboard, with the answer drawn underneath while it
// is written: everything the web's drawer has.
import 'dart:async';

import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../dashboard_document.dart';
import '../dashboards.dart';
import '../oql.dart';
import '../sections.dart';
import '../session.dart';
import 'dashboard_parts.dart';
import 'form_parts.dart';
import 'oql_editor.dart';
import 'oql_view.dart' show thresholdName;
import 'oql_wizard.dart';

const _maxMarkdown = 20000;
const _charts = {'line', 'area', 'bar'};

class _Threshold {
  _Threshold(String value, this.severity)
    : value = TextEditingController(text: value);

  final TextEditingController value;
  String severity;

  double? get number => double.tryParse(value.text.trim().replaceAll(',', '.'));
}

class WidgetEditorScreen extends StatefulWidget {
  const WidgetEditorScreen({
    super.key,
    required this.session,
    required this.sections,
    required this.dashboard,
    required this.pageId,
    required this.initial,
    required this.isNew,
  });

  final SessionController session;
  final Sections sections;
  final DashboardViewController dashboard;
  final String pageId;
  final Json initial;
  final bool isNew;

  @override
  State<WidgetEditorScreen> createState() => _WidgetEditorScreenState();
}

class _WidgetEditorScreenState extends State<WidgetEditorScreen> {
  late final Json _w = widget.initial;
  late final _title = TextEditingController(text: '${_w['title'] ?? ''}');
  late final _query = TextEditingController(text: '${_w['query'] ?? ''}');
  late final _markdown = TextEditingController(text: '${_w['markdown'] ?? ''}');
  late String _visualization = '${_w['visualization']}';
  late String _unit = '${_w['unit'] ?? ''}';
  late Json _options = {
    if (_w['options'] case final Map<Object?, Object?> o)
      ...o.cast<String, Object?>(),
  };
  late final List<_Threshold> _thresholds = [
    for (final t in readWidget(_w).thresholds)
      _Threshold(
        t.value == t.value.roundToDouble() && t.value.abs() < 1e15
            ? '${t.value.round()}'
            : '${t.value}',
        t.severity.wire,
      ),
  ];
  late int _width = boxOf(_w).w;
  late int _rows = boxOf(_w).h;

  late final _validation = OqlValidationController(
    widget.sections.client,
    variables: () => widget.dashboard.queryVariables,
  );

  bool _changed = false;
  bool _wizard = false;
  bool _busy = false;
  SessionFailure? _failure;

  Timer? _timer;
  String _asked = '';
  OqlResult? _result;
  String? _error;

  @override
  void initState() {
    super.initState();
    _preview();
  }

  @override
  void dispose() {
    _timer?.cancel();
    _validation.dispose();
    for (final c in [
      _title,
      _query,
      _markdown,
      ..._thresholds.map((t) => t.value),
    ]) {
      c.dispose();
    }
    super.dispose();
  }

  void _edit(VoidCallback what) => setState(() {
    what();
    _changed = true;
  });

  void _queryChanged(String _) {
    _edit(() {});
    _timer?.cancel();
    _timer = Timer(const Duration(milliseconds: 500), _preview);
  }

  Future<void> _preview() async {
    final query = _query.text.trim();
    if (query == _asked) return;
    _asked = query;
    OqlResult? answer;
    String? error;
    if (query.isNotEmpty) {
      try {
        answer = await widget.sections.client.runQuery(
          query,
          range: widget.sections.client.windowQuery(),
          variables: widget.dashboard.queryVariables,
        );
      } on ApiException catch (e) {
        error = e.message;
      } on ApiUnreachable {
        error = '';
      } on ApiShapeError catch (e) {
        error = e.toString();
      }
    }
    if (!mounted || _asked != query) return;
    setState(() {
      _result = answer;
      _error = error;
    });
  }

  bool get _isText => _visualization == 'markdown';

  bool get _valid => _isText
      ? _markdown.text.length <= _maxMarkdown
      : _query.text.trim().isNotEmpty &&
            _thresholds.every((t) => t.number != null);

  Json _draft() => withBox(
    {
      ..._w,
      'title': _title.text.trim(),
      'visualization': _visualization,
      'query': _query.text,
      'markdown': _markdown.text,
      'unit': _unit,
      'options': _options,
      'thresholds': [
        for (final t in _thresholds)
          if (t.number case final v?) {'value': v, 'severity': t.severity},
      ],
    },
    (x: boxOf(_w).x, y: boxOf(_w).y, w: _width, h: _rows),
  );

  Future<void> _save() async {
    setState(() {
      _busy = true;
      _failure = null;
    });
    final draft = _draft();
    final failed = await widget.dashboard.commit(
      (d) => d.putWidget(widget.pageId, draft),
    );
    if (!mounted) return;
    if (failed == null) return Navigator.of(context).pop();
    setState(() {
      _busy = false;
      _failure = failed;
    });
  }

  void _reload() {
    widget.dashboard.load();
    Navigator.of(context).pop();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final small = mutedText(context);
    return UnsavedGuard(
      changed: _changed,
      child: FormPage(
        title: widget.isNew
            ? l.dashboardsWidgetAddTitle
            : l.dashboardsWidgetEditTitle,
        children: [
          LabelledField(
            key: const Key('widget-title'),
            controller: _title,
            label: l.dashboardsWidgetTitle,
            maxLength: 200,
            onChanged: (_) => _edit(() {}),
          ),
          ChoiceField<String>(
            key: const Key('widget-visualization'),
            label: l.dashboardsWidgetVisualization,
            value: _visualization,
            options: [
              for (final v in visualizations) (v, visualizationName(l, v)),
            ],
            onChanged: (v) => _edit(() => _visualization = v),
          ),
          if (_isText)
            LabelledField(
              key: const Key('widget-markdown'),
              controller: _markdown,
              label: l.dashboardsWidgetMarkdown,
              helper: l.dashboardsWidgetMarkdownHint,
              lines: 6,
              maxLength: _maxMarkdown,
              onChanged: (_) => _edit(() {}),
            )
          else ...[
            OqlEditor(
              fieldKey: const Key('widget-query'),
              controller: _query,
              schema: widget.sections.oqlSchema,
              validation: _validation,
              label: l.dashboardsWidgetQuery,
              hint: l.queryHint,
              onChanged: _queryChanged,
            ),
            Align(
              alignment: Alignment.centerLeft,
              child: TextButton.icon(
                key: const Key('widget-wizard'),
                onPressed: () => setState(() => _wizard = !_wizard),
                icon: const Icon(Icons.auto_fix_high_outlined, size: 18),
                label: Text(l.wizardTitle),
              ),
            ),
            if (_wizard)
              Card(
                child: Padding(
                  padding: const EdgeInsets.all(12),
                  child: OqlWizard(
                    session: widget.session,
                    schema: widget.sections.oqlSchema,
                    fields: widget.sections.fields,
                    onRun: (q) {
                      _query.text = q;
                      setState(() => _wizard = false);
                    },
                  ),
                ),
              ),
          ],
          _previewCard(context, l),
          if (!_isText) ..._looks(context, l, small),
          SizeFields(
            w: _width,
            h: _rows,
            onChanged: (w, h) => _edit(() {
              _width = w;
              _rows = h;
            }),
          ),
          DashboardFailure(
            failure: _failure,
            baseUrl: widget.session.baseUrl ?? '',
            onReload: _reload,
          ),
          FormButtons(
            actionKey: const Key('widget-save'),
            action: l.dashboardsWidgetSave,
            busy: _busy,
            onAction: _valid ? _save : null,
            onCancel: () => Navigator.of(context).maybePop(),
          ),
        ],
      ),
    );
  }

  Widget _previewCard(BuildContext context, L l) => Card(
    key: const Key('widget-preview'),
    child: Padding(
      padding: const EdgeInsets.all(12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            l.dashboardsWidgetPreview,
            style: Theme.of(context).textTheme.titleSmall,
          ),
          const SizedBox(height: 8),
          DashboardWidgetBody(
            widget: readWidget(_draft()),
            result: _result,
            error: _error,
          ),
        ],
      ),
    ),
  );

  List<Widget> _looks(BuildContext context, L l, TextStyle? small) => [
    ChoiceField<String>(
      key: const Key('widget-unit'),
      label: l.dashboardsWidgetUnit,
      value: _unit,
      options: [
        for (final u in widgetUnits)
          (
            u,
            switch (u) {
              '' => l.dashboardsUnitsAuto,
              'number' => l.dashboardsUnitsNumber,
              'percent' => l.dashboardsUnitsPercent,
              'bytes' => l.dashboardsUnitsBytes,
              'bytesPerSec' => l.dashboardsUnitsBytesPerSec,
              'ms' => l.dashboardsUnitsMs,
              _ => l.dashboardsUnitsS,
            },
          ),
      ],
      onChanged: (v) => _edit(() => _unit = v),
    ),
    if (_charts.contains(_visualization))
      FormSwitch(
        key: const Key('widget-stacked'),
        label: l.dashboardsWidgetStacked,
        // An area is stacked unless somebody turned that off.
        value: _visualization == 'area'
            ? _options['stacked'] != false
            : _options['stacked'] == true,
        onChanged: (v) => _edit(() => _options = {..._options, 'stacked': v}),
      ),
    if (_charts.contains(_visualization) || _visualization == 'pie')
      FormSwitch(
        key: const Key('widget-legend'),
        label: l.dashboardsWidgetLegend,
        value: _options['legend'] != false,
        onChanged: (v) => _edit(() => _options = {..._options, 'legend': v}),
      ),
    FormHeading(
      text: l.dashboardsWidgetThresholds,
      action: TextButton.icon(
        key: const Key('threshold-add'),
        onPressed: _thresholds.length >= maxThresholds
            ? null
            : () => _edit(() => _thresholds.add(_Threshold('0', 'warning'))),
        icon: const Icon(Icons.add, size: 18),
        label: Text(l.dashboardsWidgetAddThreshold),
      ),
    ),
    Text(l.dashboardsWidgetThresholdsHint, style: small),
    for (final (i, t) in _thresholds.indexed)
      Row(
        key: ObjectKey(t),
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            child: LabelledField(
              key: Key('threshold-$i'),
              controller: t.value,
              label: l.dashboardsWidgetThresholdValue(i + 1),
              error: t.number == null ? l.templatesNumber : null,
              keyboard: const TextInputType.numberWithOptions(
                decimal: true,
                signed: true,
              ),
              onChanged: (_) => _edit(() {}),
            ),
          ),
          const SizedBox(width: 8),
          Expanded(
            child: ChoiceField<String>(
              key: Key('threshold-severity-$i'),
              label: l.dashboardsWidgetThresholdSeverity(i + 1),
              value: t.severity,
              options: [
                for (final s in const [
                  DashboardThresholdSeverity.warning,
                  DashboardThresholdSeverity.critical,
                ])
                  (s.wire, thresholdName(l, s)),
              ],
              onChanged: (v) => _edit(() => t.severity = v),
            ),
          ),
          IconButton(
            tooltip: l.dashboardsWidgetRemoveThreshold(i + 1),
            onPressed: () {
              _edit(() => _thresholds.removeAt(i));
              WidgetsBinding.instance.addPostFrameCallback(
                (_) => t.value.dispose(),
              );
            },
            icon: const Icon(Icons.delete_outline),
          ),
        ],
      ),
  ];
}
