// Making a dashboard, taking one over from a file, and its settings: name, who
// sees it, pages and variables.
import 'dart:convert';

import 'package:file_selector/file_selector.dart';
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

/// Answers the dashboard that was made.
class CreateDashboardScreen extends StatefulWidget {
  const CreateDashboardScreen({
    super.key,
    required this.session,
    required this.client,
  });

  final SessionController session;
  final OpenlogClient client;

  @override
  State<CreateDashboardScreen> createState() => _CreateDashboardScreenState();
}

class _CreateDashboardScreenState extends State<CreateDashboardScreen>
    with Changes<CreateDashboardScreen> {
  final _name = TextEditingController();
  final _description = TextEditingController();
  String _visibility = DashboardVisibility.org.wire;

  @override
  void dispose() {
    _name.dispose();
    _description.dispose();
    super.dispose();
  }

  Future<void> _create() async {
    final page = L.of(context).dashboardsDefaultPage;
    final made = await run(
      () => widget.client.createDashboard({
        'name': _name.text.trim(),
        'description': _description.text,
        'visibility': _visibility,
        'pages': [
          {'name': page, 'widgets': <Object?>[]},
        ],
      }),
    );
    if (made != null && mounted) Navigator.of(context).pop(made.$1);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return UnsavedGuard(
      changed: _name.text.isNotEmpty || _description.text.isNotEmpty,
      child: FormPage(
        title: l.dashboardsCreateTitle,
        failure: failure,
        baseUrl: widget.session.baseUrl ?? '',
        children: [
          DashboardNameFields(
            name: _name,
            description: _description,
            visibility: _visibility,
            onChanged: () => setState(() {}),
            onVisibility: (v) => setState(() => _visibility = v),
          ),
          FormButtons(
            actionKey: const Key('dashboard-create-save'),
            action: l.dashboardsCreate,
            busy: busy,
            onAction: _name.text.trim().isEmpty ? null : _create,
            onCancel: () => Navigator.of(context).maybePop(),
          ),
        ],
      ),
    );
  }
}

/// What the server reads of one document.
const _maxFile = 4 << 20;

/// Answers the dashboard that was made from the file.
class ImportDashboardScreen extends StatefulWidget {
  const ImportDashboardScreen({
    super.key,
    required this.session,
    required this.client,
    this.pickFile = openFile,
  });

  final SessionController session;
  final OpenlogClient client;

  /// The system's own file dialog; a test hands its own file.
  final Future<XFile?> Function() pickFile;

  @override
  State<ImportDashboardScreen> createState() => _ImportDashboardScreenState();
}

class _ImportDashboardScreenState extends State<ImportDashboardScreen>
    with Changes<ImportDashboardScreen> {
  final _text = TextEditingController();

  /// Said after the first attempt, not while somebody is still pasting.
  ImportError? _problem;

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  Future<void> _file() async {
    final messenger = ScaffoldMessenger.of(context);
    final tooLarge = L.of(context).dashboardsImportTooLarge;
    final file = await widget.pickFile();
    if (file == null) return;
    if (await file.length() > _maxFile) {
      messenger.showSnackBar(SnackBar(content: Text(tooLarge)));
      return;
    }
    final text = utf8.decode(await file.readAsBytes(), allowMalformed: true);
    if (!mounted) return;
    setState(() {
      _text.text = text;
      _problem = null;
    });
  }

  Future<void> _import() async {
    final (file, problem) = parseDashboardFile(_text.text);
    setState(() => _problem = problem);
    if (file == null) return;
    final made = await run(() => widget.client.importDashboard(file));
    if (made != null && mounted) Navigator.of(context).pop(made.$1);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return FormPage(
      title: l.dashboardsImportTitle,
      failure: failure,
      baseUrl: widget.session.baseUrl ?? '',
      children: [
        Text(l.dashboardsImportHint, style: mutedText(context)),
        Align(
          alignment: Alignment.centerLeft,
          child: TextButton.icon(
            key: const Key('dashboard-import-file'),
            onPressed: busy ? null : _file,
            icon: const Icon(Icons.upload_file_outlined, size: 18),
            label: Text(l.dashboardsImportFile),
          ),
        ),
        LabelledField(
          key: const Key('dashboard-import-text'),
          controller: _text,
          label: l.dashboardsImportJson,
          error: switch (_problem) {
            ImportError.json => l.dashboardsImportErrorsJson,
            ImportError.format => l.dashboardsImportErrorsFormat,
            null => null,
          },
          plain: true,
          code: true,
          lines: 6,
          onChanged: (_) => setState(() => _problem = null),
        ),
        FormButtons(
          actionKey: const Key('dashboard-import-save'),
          action: l.dashboardsImport,
          busy: busy,
          onAction: _text.text.trim().isEmpty ? null : _import,
          onCancel: () => Navigator.of(context).pop(),
        ),
      ],
    );
  }
}

class _Page {
  _Page(this.id, String name, this.widgets)
    : name = TextEditingController(text: name);

  final String id;
  final TextEditingController name;
  final int widgets;
}

class _Variable {
  _Variable(this.json, OpenlogClient client)
    : name = TextEditingController(text: '${json['name'] ?? ''}'),
      label = TextEditingController(text: '${json['label'] ?? ''}'),
      query = TextEditingController(text: '${json['query'] ?? ''}'),
      values = TextEditingController(text: _joined(json['values'])),
      fallback = TextEditingController(text: _joined(json['default'])),
      type = '${json['type'] ?? 'list'}',
      multi = json['multi'] == true,
      includeAll = json['include_all'] == true,
      validation = OqlValidationController(client);

  static String _joined(Object? list) => list is List ? list.join(', ') : '';

  /// As it was stored.
  final Json json;
  final TextEditingController name;
  final TextEditingController label;
  final TextEditingController query;
  final TextEditingController values;
  final TextEditingController fallback;
  String type;
  bool multi;
  bool includeAll;
  final OqlValidationController validation;

  Json toJson() => {
    ...json,
    'name': name.text,
    'label': label.text.trim(),
    'type': type,
    'query': query.text,
    'values': splitList(values.text),
    'default': splitList(fallback.text),
    'multi': multi,
    'include_all': includeAll,
  };

  void dispose() {
    for (final c in [name, label, query, values, fallback]) {
      c.dispose();
    }
    validation.dispose();
  }
}

class DashboardSettingsScreen extends StatefulWidget {
  const DashboardSettingsScreen({
    super.key,
    required this.session,
    required this.sections,
    required this.dashboard,
  });

  final SessionController session;
  final Sections sections;
  final DashboardViewController dashboard;

  @override
  State<DashboardSettingsScreen> createState() =>
      _DashboardSettingsScreenState();
}

class _DashboardSettingsScreenState extends State<DashboardSettingsScreen> {
  late final Dashboard _d = widget.dashboard.dashboard!;
  late final _name = TextEditingController(text: _d.name);
  late final _description = TextEditingController(text: _d.description);
  late String _visibility = _d.visibility.wire;
  late final List<_Page> _pages = [
    for (final p in _d.pages) _Page(p.id, p.name, p.widgets.length),
  ];
  late final List<_Variable> _variables = [
    for (final v in widget.dashboard.document!.json['variables'] as List)
      _Variable((v as Map).cast<String, Object?>(), widget.sections.client),
  ];

  /// What was taken away, which is still on the screen for one frame.
  final _gone = <VoidCallback>[];

  bool _changed = false;
  bool _busy = false;
  SessionFailure? _failure;

  @override
  void dispose() {
    _name.dispose();
    _description.dispose();
    for (final p in _pages) {
      p.name.dispose();
    }
    for (final v in _variables) {
      v.dispose();
    }
    for (final f in _gone) {
      f();
    }
    super.dispose();
  }

  void _edit([VoidCallback? what]) => setState(() {
    what?.call();
    _changed = true;
  });

  String? _variableError(L l, int i) {
    final name = _variables[i].name.text;
    if (!variableName.hasMatch(name)) return l.dashboardsValidationVariableName;
    return _variables.indexWhere((v) => v.name.text == name) != i
        ? l.dashboardsValidationVariableDuplicate
        : null;
  }

  bool _valid(L l) =>
      _name.text.trim().isNotEmpty &&
      _pages.every((p) => p.name.text.trim().isNotEmpty) &&
      [
        for (var i = 0; i < _variables.length; i++) _variableError(l, i),
      ].every((e) => e == null);

  void _addVariable() {
    final used = {for (final v in _variables) v.name.text};
    var n = _variables.length + 1;
    while (used.contains('var$n')) {
      n++;
    }
    _edit(
      () => _variables.add(
        _Variable({
          'name': 'var$n',
          'type': 'list',
          'include_all': true,
        }, widget.sections.client),
      ),
    );
  }

  Future<void> _save() async {
    setState(() {
      _busy = true;
      _failure = null;
    });
    final failed = await widget.dashboard.commit(
      (d) => d.withSettings(
        name: _name.text.trim(),
        description: _description.text,
        visibility: _visibility,
        variables: [for (final v in _variables) v.toJson()],
        pages: [for (final p in _pages) (id: p.id, name: p.name.text.trim())],
      ),
    );
    if (!mounted) return;
    if (failed == null) return Navigator.of(context).pop();
    setState(() {
      _busy = false;
      _failure = failed;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return UnsavedGuard(
      changed: _changed,
      child: FormPage(
        title: l.dashboardsSettingsTitle,
        children: [
          DashboardNameFields(
            name: _name,
            description: _description,
            visibility: _visibility,
            nameError: _name.text.trim().isEmpty
                ? l.dashboardsValidationName
                : null,
            onChanged: _edit,
            onVisibility: (v) => _edit(() => _visibility = v),
          ),
          FormHeading(
            text: l.dashboardsSettingsPages,
            action: TextButton.icon(
              key: const Key('page-add'),
              onPressed: _pages.length >= maxPages
                  ? null
                  : () => _edit(
                      () => _pages.add(
                        _Page(
                          newDraftId(),
                          l.dashboardsSettingsNewPage(_pages.length + 1),
                          0,
                        ),
                      ),
                    ),
              icon: const Icon(Icons.add, size: 18),
              label: Text(l.dashboardsSettingsAddPage),
            ),
          ),
          for (final (i, p) in _pages.indexed) _page(l, i, p),
          FormHeading(
            text: l.dashboardsVariablesTitle,
            action: TextButton.icon(
              key: const Key('variable-add'),
              onPressed: _variables.length >= maxVariables
                  ? null
                  : _addVariable,
              icon: const Icon(Icons.add, size: 18),
              label: Text(l.dashboardsVariablesAdd),
            ),
          ),
          Text(
            l.dashboardsVariablesHint('{{name}}', 'host.name IN ({{host}})'),
            style: mutedText(context),
          ),
          for (final (i, v) in _variables.indexed) _variable(l, i, v),
          DashboardFailure(
            failure: _failure,
            baseUrl: widget.session.baseUrl ?? '',
            onReload: () {
              widget.dashboard.load();
              Navigator.of(context).pop();
            },
          ),
          FormButtons(
            actionKey: const Key('dashboard-settings-save'),
            action: l.dashboardsSettingsSave,
            busy: _busy,
            onAction: _valid(l) ? _save : null,
            onCancel: () => Navigator.of(context).maybePop(),
          ),
        ],
      ),
    );
  }

  Widget _page(L l, int i, _Page p) {
    final name = p.name.text;
    void move(int by) => _edit(() => _pages.insert(i + by, _pages.removeAt(i)));
    return Row(
      key: ObjectKey(p),
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Expanded(
          child: LabelledField(
            key: Key('page-name-$i'),
            controller: p.name,
            label: l.dashboardsSettingsPageName(i + 1),
            helper: p.widgets > 0
                ? l.dashboardsSettingsPageWidgets(p.widgets)
                : null,
            error: name.trim().isEmpty ? l.dashboardsValidationPageName : null,
            maxLength: 100,
            onChanged: (_) => _edit(),
          ),
        ),
        IconButton(
          key: Key('page-up-$i'),
          visualDensity: VisualDensity.compact,
          tooltip: l.dashboardsSettingsMoveUp(name),
          onPressed: i == 0 ? null : () => move(-1),
          icon: const Icon(Icons.arrow_upward),
        ),
        IconButton(
          key: Key('page-down-$i'),
          visualDensity: VisualDensity.compact,
          tooltip: l.dashboardsSettingsMoveDown(name),
          onPressed: i == _pages.length - 1 ? null : () => move(1),
          icon: const Icon(Icons.arrow_downward),
        ),
        IconButton(
          key: Key('page-remove-$i'),
          visualDensity: VisualDensity.compact,
          tooltip: l.dashboardsSettingsRemovePage(name),
          onPressed: _pages.length == 1
              ? null
              : () => _edit(() => _gone.add(_pages.removeAt(i).name.dispose)),
          icon: const Icon(Icons.delete_outline),
        ),
      ],
    );
  }

  Widget _variable(L l, int i, _Variable v) => Card(
    key: ObjectKey(v),
    child: Padding(
      padding: const EdgeInsets.all(12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (final field in [
            LabelledField(
              key: Key('variable-name-$i'),
              controller: v.name,
              label: l.dashboardsVariablesName,
              error: _variableError(l, i),
              plain: true,
              onChanged: (_) => _edit(),
            ),
            LabelledField(
              key: Key('variable-label-$i'),
              controller: v.label,
              label: l.dashboardsVariablesLabel,
              onChanged: (_) => _edit(),
            ),
            ChoiceField<String>(
              key: Key('variable-type-$i'),
              label: l.dashboardsVariablesType,
              value: v.type,
              options: [
                ('query', l.dashboardsVariablesTypesQuery),
                ('list', l.dashboardsVariablesTypesList),
                ('text', l.dashboardsVariablesTypesText),
              ],
              onChanged: (t) => _edit(() => v.type = t),
            ),
            if (v.type == 'query')
              OqlEditor(
                fieldKey: Key('variable-query-$i'),
                controller: v.query,
                schema: widget.sections.oqlSchema,
                validation: v.validation,
                label: l.dashboardsVariablesQuery,
                hint: 'SELECT count(*) FROM Log FACET host.name',
                minLines: 2,
                onChanged: (_) => _edit(),
              ),
            if (v.type == 'list')
              LabelledField(
                key: Key('variable-values-$i'),
                controller: v.values,
                label: l.dashboardsVariablesValues,
                hint: 'prod, staging',
                plain: true,
                onChanged: (_) => _edit(),
              ),
            LabelledField(
              key: Key('variable-default-$i'),
              controller: v.fallback,
              label: l.dashboardsVariablesDefault,
              plain: true,
              onChanged: (_) => _edit(),
            ),
            if (v.type != 'text') ...[
              FormSwitch(
                label: l.dashboardsVariablesMulti,
                value: v.multi,
                onChanged: (on) => _edit(() => v.multi = on),
              ),
              FormSwitch(
                label: l.dashboardsVariablesIncludeAll,
                value: v.includeAll,
                onChanged: (on) => _edit(() => v.includeAll = on),
              ),
            ],
          ]) ...[field, const SizedBox(height: 12)],
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton.icon(
              key: Key('variable-remove-$i'),
              onPressed: () =>
                  _edit(() => _gone.add(_variables.removeAt(i).dispose)),
              icon: const Icon(Icons.delete_outline, size: 18),
              label: Text(l.dashboardsVariablesRemove(v.name.text)),
            ),
          ),
        ],
      ),
    ),
  );
}
