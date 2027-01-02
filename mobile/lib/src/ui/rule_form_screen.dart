// Writing an alert rule: the web's editor (web/src/components/alerts/
// RuleEditor.tsx) on one scrolling page. The condition of each type, its
// preview over the last hours, how it is evaluated and who is told.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../alert_rules.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../oql.dart';
import '../oql_alert.dart';
import '../roles.dart';
import '../sections.dart';
import '../session.dart';
import '../step_up.dart';
import 'channel_form_screen.dart';
import 'edit_page.dart';
import 'form_labels.dart';
import 'form_parts.dart';
import 'host_changes_screen.dart' show changeKindLabel;
import 'inventory_screen.dart' show inventoryCategoryLabel;
import 'oql_wizard.dart';
import 'rule_preview.dart';
import 'rule_screen.dart' show ruleTypeLabel;
import 'severity.dart';

/// Opens the form for a new rule, for a stored one ([id]), or for a draft that
/// came from somewhere else. True when it was saved.
Future<bool> openRuleForm(
  BuildContext context, {
  required SessionController session,
  required Sections sections,
  RuleDraft? draft,
  String? id,
}) async {
  final saved = await Navigator.of(context).push<bool>(
    MaterialPageRoute(
      builder: (_) => RuleFormScreen(
        session: session,
        sections: sections,
        initial: draft ?? RuleDraft('metric_threshold'),
        id: id,
      ),
    ),
  );
  if (saved ?? false) await sections.rules.refresh();
  return saved ?? false;
}

String ruleIssueText(L l, RuleIssue issue) => switch (issue.kind) {
  'number' => l.ruleCheckNumber,
  'range' => l.ruleCheckRange('${issue.min}', '${issue.max}'),
  'recoverySide' => l.ruleCheckRecoverySide,
  'labelKey' => l.ruleCheckLabelKey,
  'dimensions' => l.ruleFormDimensionsHint,
  'filterValues' => l.ruleCheckFilterValues,
  'renotify' => l.ruleCheckRenotify,
  'url' => l.ruleCheckUrl,
  'oqlQuery' => l.ruleCheckOqlQuery,
  'anomalySeason' => l.ruleCheckAnomalySeason,
  'anomalySamples' => l.ruleCheckAnomalySamples(issue.count ?? 0),
  _ => l.ruleCheckRequired,
};

/// The names of the services that send traces, for picking one.
Future<List<String>> serviceNames(OpenlogClient client) async => {
  for (final s in (await client.services(limit: 200)).services) s.serviceName,
}.toList();

class RuleFormScreen extends StatefulWidget {
  const RuleFormScreen({
    super.key,
    required this.session,
    required this.sections,
    required this.initial,
    this.id,
  });

  final SessionController session;
  final Sections sections;
  final RuleDraft initial;

  /// The stored rule that is written over, or null for a new one.
  final String? id;

  @override
  State<RuleFormScreen> createState() => _RuleFormScreenState();
}

class _RuleFormScreenState extends State<RuleFormScreen>
    with Changes<RuleFormScreen> {
  OpenlogClient get _client => widget.sections.client;

  late RuleDraft _d = widget.initial;
  // A draft that came filled in is not stored anywhere yet.
  late bool _dirty = widget.id == null && widget.initial.name.isNotEmpty;
  bool _submitted = false;

  /// Fields that were changed, whose mistakes are shown before saving.
  final _touched = <String>{};

  Map<String, AlertRuleTypeInfo> _types = const {};
  List<AlertChannel>? _channels;
  List<(String, String)>? _slos;
  late final _oql = OqlValidationController(_client);

  @override
  void initState() {
    super.initState();
    _load();
    if (_d.type == 'slo_burn') _loadSlos();
    if (_d.type == 'oql') _oql.schedule(_d.query);
  }

  @override
  void dispose() {
    _oql.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    final (types, _) = await attempt(_client.alertRuleTypes);
    final (channels, failed) = await attempt(_client.alertChannels);
    if (!mounted) return;
    setState(() {
      _types = {for (final t in types?.types ?? const []) t.type.wire: t};
      _channels = channels?.channels;
      failure = failed ?? failure;
    });
  }

  Future<void> _loadSlos() async {
    if (_slos != null) return;
    final (page, failed) = await attempt(() => _client.slos(status: false));
    if (!mounted) return;
    setState(() {
      _slos = [for (final s in page?.slos ?? const []) (s.id, s.name)];
      failure = failed ?? failure;
    });
  }

  void _set(VoidCallback change, [String? field]) => setState(() {
    change();
    _dirty = true;
    if (field != null) _touched.add(field);
  });

  Future<void> _save() async {
    setState(() => _submitted = true);
    if (validateRule(_d).isNotEmpty) {
      showFirstError(context);
      return;
    }
    final id = widget.id;
    final input = _d.toInput();
    final done = await run(
      () => id == null
          ? _client.createAlertRule(input)
          : _client.updateAlertRule(id, input),
    );
    if (done == null || !mounted) return;
    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text(L.of(context).ruleFormSaved)));
    Navigator.of(context).pop(true);
  }

  Future<void> _addChannel() async {
    final channel = await openChannelForm(
      context,
      session: widget.session,
      sections: widget.sections,
    );
    if (channel == null || !mounted) return;
    _set(() {
      _channels = [...?_channels, channel];
      _d.channelIds = [..._d.channelIds, channel.id];
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final errors = validateRule(_d);
    String? error(String field) => _submitted || _touched.contains(field)
        ? switch (errors[field]) {
            final issue? => ruleIssueText(l, issue),
            null => null,
          }
        : null;

    final type = _types[_d.type];
    return EditPage(
      title: widget.id == null ? l.ruleFormNewTitle : l.ruleFormEditTitle,
      dirty: _dirty,
      busy: busy,
      failure: failure,
      baseUrl: widget.session.baseUrl ?? '',
      action: widget.id == null ? l.ruleFormCreate : l.ruleFormSave,
      onSave: _save,
      problem: _submitted && errors.isNotEmpty ? l.ruleFormFixErrors : null,
      children: [
        ValueField(
          key: const Key('rule-name'),
          value: _d.name,
          label: l.ruleFormName,
          plain: false,
          maxLength: 200,
          error: error('name'),
          onChanged: (v) => _set(() => _d.name = v, 'name'),
        ),
        ChoiceField<String>(
          key: const Key('rule-type'),
          label: l.ruleFormType,
          value: _d.type,
          helper: [
            ruleTypeHelp(l, _d.type),
            if (type != null && !type.available) type.reason,
          ].join('\n'),
          options: [
            for (final t in alertRuleTypes)
              (
                t,
                _types[t]?.available ?? true
                    ? _typeName(l, t)
                    : '${_typeName(l, t)} (${l.ruleTypeUnavailable})',
              ),
          ],
          disabled: {
            for (final t in _types.entries)
              if (!t.value.available && t.key != _d.type) t.key,
          },
          onChanged: (t) {
            if (t == _d.type) return;
            _set(() {
              _d = _d.changeType(t);
              _touched.clear();
            });
            if (t == 'slo_burn') _loadSlos();
          },
        ),
        ChoiceField<String>(
          key: const Key('rule-severity'),
          label: l.ruleFormSeverity,
          value: _d.severity,
          options: [for (final s in alertSeverities) (s, severityName(l, s))],
          onChanged: (s) => _set(() => _d.severity = s),
        ),
        ValueField(
          key: const Key('rule-description'),
          value: _d.description,
          label: l.ruleFormDescription,
          plain: false,
          lines: 2,
          maxLength: 2000,
          onChanged: (v) => _set(() => _d.description = v),
        ),
        // By type, so that the fields of two types never share their state.
        FormSection(
          key: ValueKey('condition-${_d.type}-${_d.signal}'),
          title: l.ruleFormSectionsCondition,
          children: _condition(l, error),
        ),
        FormSection(
          title: l.rulePreviewTitle,
          children: [
            RulePreview(
              client: _client,
              rule: _d.toPreview(),
              baseUrl: widget.session.baseUrl ?? '',
            ),
          ],
        ),
        FormSection(
          title: l.ruleFormSectionsEvaluation,
          children: _evaluation(l, error),
        ),
        FormSection(
          title: l.ruleFormSectionsNotifications,
          children: _notifications(l),
        ),
      ],
    );
  }

  String _typeName(L l, String type) =>
      ruleTypeLabel(l, AlertRuleType.fromJson(type, 'type'));

  // ---- the condition

  Widget _window(L l, String? Function(String) error) => DurationField(
    key: const Key('rule-window'),
    label: l.ruleFormWindow,
    seconds: _d.windowSeconds,
    error: error('window'),
    onChanged: (s) => _set(() => _d.windowSeconds = s, 'window'),
  );

  Widget _lookback(L l, String? Function(String) error) => DurationField(
    key: const Key('rule-lookback'),
    label: l.ruleFormLookback,
    seconds: _d.lookbackSeconds,
    error: error('lookback'),
    onChanged: (s) => _set(() => _d.lookbackSeconds = s, 'lookback'),
  );

  Widget _metric(L l, String? Function(String) error) => ValueField(
    key: const Key('rule-metric'),
    value: _d.metric,
    label: l.ruleFormMetric,
    helper: l.ruleFormMetricPick,
    hint: 'system.cpu.utilization',
    code: true,
    error: error('metric'),
    suggestions: () async => [
      for (final m in await _client.metricNames()) m.name,
    ],
    onChanged: (v) => _set(() => _d.metric = v, 'metric'),
  );

  List<Widget> _aggregation(L l, List<String> options) => [
    ChoiceField<String>(
      key: const Key('rule-aggregation'),
      label: l.ruleFormAggregation,
      value: _d.aggregation,
      options: [for (final a in options) (a, ruleAggregation(l, a))],
      onChanged: (a) => _set(() => _d.aggregation = a),
    ),
    ChoiceField<String>(
      key: const Key('rule-series-aggregation'),
      label: l.ruleFormSeriesAggregation,
      value: _d.seriesAggregation,
      options: [
        ('', l.ruleFormAuto),
        for (final a in seriesAggregations) (a, ruleSeriesAggregation(l, a)),
      ],
      onChanged: (a) => _set(() => _d.seriesAggregation = a),
    ),
  ];

  List<Widget> _threshold(L l, String? Function(String) error) => [
    ChoiceField<String>(
      key: const Key('rule-operator'),
      label: l.ruleFormOperator,
      value: _d.operator,
      options: [for (final o in alertOperators) (o, ruleOperator(l, o))],
      onChanged: (o) => _set(() => _d.operator = o),
    ),
    ValueField(
      key: const Key('rule-threshold'),
      value: _d.threshold,
      label: l.ruleFormThreshold,
      error: error('threshold'),
      keyboard: const TextInputType.numberWithOptions(
        decimal: true,
        signed: true,
      ),
      onChanged: (v) => _set(() => _d.threshold = v, 'threshold'),
    ),
    ValueField(
      key: const Key('rule-recovery'),
      value: _d.recoveryThreshold,
      label: l.ruleFormRecoveryThreshold,
      helper: l.ruleFormRecoveryHint,
      error: error('recovery_threshold'),
      keyboard: const TextInputType.numberWithOptions(
        decimal: true,
        signed: true,
      ),
      onChanged: (v) =>
          _set(() => _d.recoveryThreshold = v, 'recovery_threshold'),
    ),
  ];

  Widget _missing(L l) => ChoiceField<String>(
    key: const Key('rule-missing'),
    label: l.ruleFormMissingData,
    value: _d.missingData,
    options: [
      for (final m in const ['keep', 'ok', 'breach']) (m, ruleMissing(l, m)),
    ],
    onChanged: (m) => _set(() => _d.missingData = m),
  );

  Widget _groups(L l, List<(String, String)> options) => ChipsField<String>(
    id: 'rule-group',
    label: l.ruleFormGroupBy,
    options: options,
    selected: _d.groupBy,
    onChanged: (g) => _set(() => _d.groupBy = g),
  );

  List<Widget> _hostGroups(L l, String? Function(String) error) => [
    _groups(l, [
      ('host', l.ruleFormGroupHost),
      ('service', l.ruleFormGroupService),
    ]),
    ValueField(
      key: const Key('rule-dimensions'),
      value: _d.dimensions,
      label: l.ruleFormDimensions,
      helper: l.ruleFormDimensionsHint,
      error: error('dimensions'),
      code: true,
      onChanged: (v) => _set(() => _d.dimensions = v, 'dimensions'),
    ),
  ];

  Widget _transactionGroups(L l) => _groups(l, [
    ('environment', l.ruleFormGroupEnvironment),
    ('transaction', l.ruleFormGroupTransaction),
  ]);

  Widget _service(L l, String? Function(String) error, {bool all = false}) =>
      ValueField(
        key: const Key('rule-service'),
        value: _d.serviceName,
        label: l.ruleFormServiceName,
        helper: all ? l.ruleFormServiceNameAllHint : null,
        hint: 'checkout',
        error: error('service_name'),
        suggestions: () => serviceNames(_client),
        onChanged: (v) => _set(() => _d.serviceName = v, 'service_name'),
      );

  Widget _environment(L l) => ValueField(
    key: const Key('rule-environment'),
    value: _d.environment,
    label: l.ruleFormEnvironment,
    helper: l.ruleFormEnvironmentHint,
    onChanged: (v) => _set(() => _d.environment = v),
  );

  Widget _transaction(L l) => ValueField(
    key: const Key('rule-transaction'),
    value: _d.transactionName,
    label: l.ruleFormTransactionName,
    helper: l.ruleFormTransactionHint,
    onChanged: (v) => _set(() => _d.transactionName = v),
  );

  Widget _minRequests(L l, String? Function(String) error) => ValueField(
    key: const Key('rule-min-requests'),
    value: _d.minRequests,
    label: l.ruleFormMinRequests,
    error: error('min_requests'),
    keyboard: numberKeyboard,
    onChanged: (v) => _set(() => _d.minRequests = v, 'min_requests'),
  );

  Widget _apmMetric(L l) => ChoiceField<String>(
    key: const Key('rule-apm-metric'),
    label: l.ruleFormApmMetric,
    value: _d.metric,
    options: [for (final m in apmMetrics) (m, ruleApmMetric(l, m))],
    onChanged: (m) => _set(() => _d.metric = m),
  );

  Widget _event(L l, List<String> options) => ChoiceField<String>(
    key: const Key('rule-event'),
    label: l.ruleFormEvent,
    value: _d.event,
    options: [for (final e in options) (e, ruleEvent(l, e))],
    onChanged: (e) => _set(() => _d.event = e),
  );

  Widget _hint(String text) => Text(text, style: mutedText(context));

  List<Widget> _condition(
    L l,
    String? Function(String) error,
  ) => switch (_d.type) {
    'metric_threshold' => [
      _metric(l, error),
      ..._aggregation(l, aggregations),
      _window(l, error),
      _filters(l, error),
      ..._hostGroups(l, error),
      ..._threshold(l, error),
      _missing(l),
    ],
    'log_match' => [
      ValueField(
        key: const Key('rule-query'),
        value: _d.query,
        label: l.ruleFormQuery,
        hint: 'timeout',
        onChanged: (v) => _set(() => _d.query = v),
      ),
      ChoiceField<String>(
        key: const Key('rule-severity-min'),
        label: l.ruleFormSeverityMin,
        value: _d.severityMin,
        options: [
          for (final s in logSeverities)
            (s, s.isEmpty ? l.ruleFormAnySeverity : s),
        ],
        onChanged: (s) => _set(() => _d.severityMin = s),
      ),
      _window(l, error),
      _filters(l, error),
      ..._hostGroups(l, error),
      ..._threshold(l, error),
    ],
    'no_data' => [
      ChoiceField<String>(
        key: const Key('rule-signal'),
        label: l.ruleFormSignal,
        value: _d.signal,
        options: [
          for (final s in const ['host', 'metric', 'log'])
            (s, ruleSignal(l, s)),
        ],
        onChanged: (s) => _set(() => _d.changeNoDataSignal(s)),
      ),
      if (_d.signal == 'metric') _metric(l, error),
      _window(l, error),
      _lookback(l, error),
      _filters(l, error),
      if (_d.signal != 'host')
        ChoiceField<String>(
          key: const Key('rule-no-data-group'),
          label: l.ruleFormGroupBy,
          value: _d.groupBy.firstOrNull ?? 'host',
          options: [
            ('host', l.ruleFormGroupHost),
            ('service', l.ruleFormGroupService),
          ],
          onChanged: (g) => _set(() => _d.groupBy = [g]),
        ),
    ],
    'discovery' => [
      _hint(l.ruleFormEventHint),
      _event(l, const ['service_disappeared', 'port_opened']),
      _match(l, l.ruleFormMatch, 'redis'),
      _window(l, error),
      _lookback(l, error),
      _filters(l, error),
    ],
    'inventory_change' => [
      _hint(l.ruleFormChangeHint),
      ChoiceField<String>(
        key: const Key('rule-category'),
        label: l.ruleFormChangeCategory,
        value: _d.category,
        options: [
          for (final c in watchedCategories) (c, inventoryCategoryLabel(l, c)),
        ],
        onChanged: (c) => _set(() => _d.category = c),
      ),
      ValueField(
        key: const Key('rule-key-pattern'),
        value: _d.keyPattern,
        label: l.ruleFormKeyPattern,
        helper: l.ruleFormKeyPatternHint,
        hint: 'tcp:0.0.0.0:*',
        code: true,
        onChanged: (v) => _set(() => _d.keyPattern = v),
      ),
      ChipsField<String>(
        id: 'rule-kind',
        label: l.ruleFormChangeKinds,
        options: [
          for (final k in watchedKinds)
            (k, changeKindLabel(l, InventoryChangeKind.fromJson(k, 'kind')).$1),
        ],
        selected: _d.kinds,
        error: error('kinds'),
        onChanged: (k) => _set(() => _d.kinds = k, 'kinds'),
      ),
      _window(l, error),
      SwitchField(
        key: const Key('rule-unexplained'),
        label: l.ruleFormUnexplainedOnly,
        value: _d.unexplainedOnly,
        onChanged: (v) => _set(() => _d.unexplainedOnly = v),
      ),
      _filters(l, error),
    ],
    'apm' => [
      _service(l, error),
      _apmMetric(l),
      _environment(l),
      _transaction(l),
      _window(l, error),
      _minRequests(l, error),
      _transactionGroups(l),
      ..._threshold(l, error),
      _missing(l),
    ],
    'apm_no_data' => [
      _service(l, error, all: true),
      _environment(l),
      _window(l, error),
      _lookback(l, error),
      _groups(l, [
        ('namespace', l.ruleFormGroupNamespace),
        ('environment', l.ruleFormGroupEnvironment),
      ]),
    ],
    'apm_error' => [
      _hint(l.ruleFormErrorEventHint),
      _event(l, const ['new_group', 'regressed']),
      _service(l, error, all: true),
      _environment(l),
      _match(l, l.ruleFormErrorMatch, 'timeout'),
      _window(l, error),
      if (_d.event == 'new_group')
        ValueField(
          key: const Key('rule-min-count'),
          value: _d.minCount,
          label: l.ruleFormMinCount,
          error: error('min_count'),
          keyboard: numberKeyboard,
          onChanged: (v) => _set(() => _d.minCount = v, 'min_count'),
        ),
    ],
    'oql' => [
      ..._query(l, error),
      _window(l, error),
      ..._threshold(l, error),
      _missing(l),
    ],
    'slo_burn' => _burn(l, error),
    _ => _anomaly(l, error),
  };

  Widget _match(L l, String label, String hint) => ValueField(
    key: const Key('rule-match'),
    value: _d.match,
    label: label,
    hint: hint,
    onChanged: (v) => _set(() => _d.match = v),
  );

  List<Widget> _query(L l, String? Function(String) error) => [
    ValueField(
      key: const Key('rule-oql'),
      value: _d.query,
      label: l.ruleFormOqlQuery,
      helper: l.ruleFormOqlQueryHint,
      hint: "SELECT count(*) FROM Log WHERE severity = 'ERROR'",
      code: true,
      lines: 4,
      error: error('query'),
      onChanged: (v) {
        _set(() => _d.query = v, 'query');
        _oql.schedule(v);
      },
    ),
    // What the web underlines: what a rule cannot have, and what the server
    // says about the language.
    ListenableBuilder(
      listenable: _oql,
      builder: (context, _) => Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          for (final i in alertQueryIssues(_d.query))
            ErrorText(ruleOqlIssue(l, i)),
          for (final p in _oql.diagnosticsFor(_d.query))
            if (p.error)
              ErrorText(
                l.queryProblem(
                  p.diagnostic.line,
                  p.diagnostic.column,
                  p.diagnostic.message,
                ),
              ),
          TextButton.icon(
            key: const Key('rule-oql-build'),
            onPressed: _build,
            icon: const Icon(Icons.auto_fix_high, size: 18),
            label: Text(l.wizardTitle),
          ),
        ],
      ),
    ),
  ];

  /// The guided builder, whose query loses the clause a rule cannot have.
  Future<void> _build() async {
    final query = await Navigator.of(context).push<String>(
      MaterialPageRoute(
        builder: (context) => Scaffold(
          appBar: AppBar(title: Text(L.of(context).wizardTitle)),
          body: SingleChildScrollView(
            padding: const EdgeInsets.all(16),
            child: OqlWizard(
              session: widget.session,
              schema: widget.sections.oqlSchema,
              fields: widget.sections.fields,
              runLabel: L.of(context).ruleFormUseQuery,
              onRun: (q) => Navigator.of(context).pop(q),
            ),
          ),
        ),
      ),
    );
    if (query == null || !mounted) return;
    final q = query.replaceFirst(RegExp(r'\s+TIMESERIES AUTO$'), '');
    _set(() => _d.query = q, 'query');
    _oql.schedule(q);
  }

  List<Widget> _burn(L l, String? Function(String) error) {
    final slos = _slos;
    return [
      ChoiceField<String>(
        key: const Key('rule-slo'),
        label: l.ruleSloSlo,
        helper: slos != null && slos.isEmpty
            ? l.ruleSloNoSlos
            : l.ruleSloSloHint,
        value: _d.sloId.isEmpty ? null : _d.sloId,
        options: slos ?? const [],
        error: error('slo_id'),
        onChanged: (id) => _set(() => _d.sloId = id, 'slo_id'),
      ),
      _hint(l.ruleSloWindowsHint),
      for (final (w, name) in [
        (_d.fast, l.ruleSloFast),
        (_d.slow, l.ruleSloSlow),
      ]) ...[
        ValueField(
          key: Key('rule-${w.name}-factor'),
          value: w.factor,
          label: '$name · ${l.ruleSloFactor}',
          error: error('${w.name}_factor'),
          keyboard: numberKeyboard,
          onChanged: (v) => _set(() => w.factor = v, '${w.name}_factor'),
        ),
        DurationField(
          key: Key('rule-${w.name}-long'),
          label: '$name · ${l.ruleSloLong}',
          seconds: w.longSeconds,
          error: error('${w.name}_long'),
          onChanged: (s) => _set(() => w.longSeconds = s, '${w.name}_long'),
        ),
        DurationField(
          key: Key('rule-${w.name}-short'),
          label: '$name · ${l.ruleSloShort}',
          seconds: w.shortSeconds,
          error: error('${w.name}_short'),
          onChanged: (s) => _set(() => w.shortSeconds = s, '${w.name}_short'),
        ),
      ],
    ];
  }

  List<Widget> _anomaly(L l, String? Function(String) error) {
    final apm = _d.signal == 'apm';
    return [
      _hint(l.ruleFormAnomalyHint),
      ChoiceField<String>(
        key: const Key('rule-signal'),
        label: l.ruleFormSignal,
        value: apm ? 'apm' : 'metric',
        options: [
          for (final s in const ['metric', 'apm']) (s, ruleAnomalySignal(l, s)),
        ],
        onChanged: (s) => _set(() => _d.changeAnomalySignal(s)),
      ),
      if (apm) ...[
        _apmMetric(l),
        _service(l, error),
        _environment(l),
        _transaction(l),
        _minRequests(l, error),
        _transactionGroups(l),
      ] else ...[
        _metric(l, error),
        ..._aggregation(l, rollupAggregations),
        _filters(l, error),
        ..._hostGroups(l, error),
      ],
      _window(l, error),
      ChoiceField<String>(
        key: const Key('rule-seasonality'),
        label: l.ruleFormSeasonality,
        value: _d.seasonality,
        options: [
          for (final s in anomalySeasons.keys) (s, ruleSeasonality(l, s)),
        ],
        // It decides which windows and lookbacks fit.
        onChanged: (s) => _set(() {
          _d.seasonality = s;
          _touched.add('window');
        }, 'lookback_days'),
      ),
      ValueField(
        key: const Key('rule-lookback-days'),
        value: _d.lookbackDays,
        label: l.ruleFormLookbackDays,
        error: error('lookback_days'),
        keyboard: TextInputType.number,
        onChanged: (v) => _set(() => _d.lookbackDays = v, 'lookback_days'),
      ),
      ChoiceField<String>(
        key: const Key('rule-direction'),
        label: l.ruleFormDirection,
        value: _d.direction,
        options: [
          for (final d in const ['upper', 'lower', 'both'])
            (d, ruleDirection(l, d)),
        ],
        onChanged: (d) => _set(() => _d.direction = d),
      ),
      ValueField(
        key: const Key('rule-sensitivity'),
        value: _d.sensitivity,
        label: l.ruleFormSensitivity,
        helper: l.ruleFormSensitivityHint,
        error: error('sensitivity'),
        keyboard: numberKeyboard,
        onChanged: (v) => _set(() => _d.sensitivity = v, 'sensitivity'),
      ),
      ValueField(
        key: const Key('rule-min-samples'),
        value: _d.minSamples,
        label: l.ruleFormMinSamples,
        error: error('min_samples'),
        keyboard: TextInputType.number,
        onChanged: (v) => _set(() => _d.minSamples = v, 'min_samples'),
      ),
      ValueField(
        key: const Key('rule-min-deviation'),
        value: _d.minDeviation,
        label: l.ruleFormMinDeviation,
        helper: l.ruleFormMinDeviationHint,
        error: error('min_deviation'),
        keyboard: numberKeyboard,
        onChanged: (v) => _set(() => _d.minDeviation = v, 'min_deviation'),
      ),
    ];
  }

  // ---- filters

  Future<List<String>> _hosts(String field) async => [
    for (final h in (await _client.hosts(limit: 500)).hosts)
      field == 'host.id' ? h.hostId : h.hostName,
  ];

  Widget _filters(L l, String? Function(String) error) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      Text(l.ruleFormFilters, style: Theme.of(context).textTheme.titleSmall),
      for (final (i, f) in _d.filters.indexed)
        Card(
          key: ObjectKey(f),
          margin: const EdgeInsets.only(top: 8),
          child: Padding(
            padding: const EdgeInsets.fromLTRB(12, 14, 12, 12),
            child: _filter(l, i, f, error('filters.$i')),
          ),
        ),
      Align(
        alignment: Alignment.centerLeft,
        child: TextButton.icon(
          key: const Key('rule-add-filter'),
          onPressed: () => _set(
            () => _d.filters = [
              ..._d.filters,
              FilterDraft(field: _d.filterFields.first),
            ],
          ),
          icon: const Icon(Icons.add, size: 18),
          label: Text(l.ruleFormAddFilter),
        ),
      ),
    ],
  );

  Widget _filter(L l, int i, FilterDraft f, String? error) {
    final key = attributeKey(f.field);
    final kind = key == null ? f.field : f.field.split('.').first;
    final list = f.op == 'in' || f.op == 'not_in';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(
              child: ChoiceField<String>(
                key: Key('rule-filter-field-$i'),
                label: l.ruleFormFilterField,
                value: kind,
                options: [
                  for (final k in _d.filterFields) (k, ruleFilterField(l, k)),
                ],
                onChanged: (k) => _set(
                  () => f.field = k == 'attr' || k == 'resource'
                      ? '$k.${key ?? ''}'
                      : k,
                ),
              ),
            ),
            IconButton(
              key: Key('rule-filter-remove-$i'),
              tooltip: l.ruleFormRemoveFilter('${i + 1}'),
              onPressed: () => _set(
                () => _d.filters = [
                  for (final x in _d.filters)
                    if (x != f) x,
                ],
              ),
              icon: const Icon(Icons.close),
            ),
          ],
        ),
        if (key != null) ...[
          const SizedBox(height: 12),
          ValueField(
            key: Key('rule-filter-key-$i'),
            value: key,
            label: l.ruleFormFilterKey,
            hint: 'cpu.mode',
            code: true,
            onChanged: (v) => _set(() => f.field = '$kind.$v'),
          ),
        ],
        const SizedBox(height: 12),
        ChoiceField<String>(
          key: Key('rule-filter-op-$i'),
          label: l.ruleFormFilterOp,
          value: f.op,
          options: [for (final o in filterOps) (o, ruleFilterOp(l, o))],
          onChanged: (o) => _set(() => f.op = o),
        ),
        const SizedBox(height: 12),
        ValueField(
          // Another field offers other values.
          key: Key('rule-filter-values-$i-$kind'),
          value: f.values,
          label: l.ruleFormFilterValues,
          helper: list ? l.ruleFormFilterValuesHint : null,
          code: true,
          error: error,
          suggestions: switch (kind) {
            'host.id' || 'host.name' => () => _hosts(kind),
            'service.name' => () => serviceNames(_client),
            _ => null,
          },
          onChanged: (v) => _set(() => f.values = v, 'filters.$i'),
        ),
      ],
    );
  }

  // ---- evaluation and notifications

  List<Widget> _evaluation(L l, String? Function(String) error) => [
    DurationField(
      key: const Key('rule-interval'),
      label: l.ruleFormInterval,
      seconds: _d.intervalSeconds,
      error: error('interval'),
      onChanged: (s) => _set(() => _d.intervalSeconds = s, 'interval'),
    ),
    if (!isEventRule(_d.type))
      DurationField(
        key: const Key('rule-for'),
        label: l.ruleFormFor,
        helper: l.ruleFormForHint,
        seconds: _d.forSeconds,
        error: error('for'),
        onChanged: (s) => _set(() => _d.forSeconds = s, 'for'),
      ),
    DurationField(
      key: const Key('rule-recovery-for'),
      label: l.ruleFormRecoveryFor,
      seconds: _d.recoveryForSeconds,
      error: error('recovery_for'),
      onChanged: (s) => _set(() => _d.recoveryForSeconds = s, 'recovery_for'),
    ),
    DurationField(
      key: const Key('rule-renotify'),
      label: l.ruleFormRenotify,
      helper: l.ruleFormRenotifyHint,
      seconds: _d.renotifySeconds,
      error: error('renotify'),
      onChanged: (s) => _set(() => _d.renotifySeconds = s, 'renotify'),
    ),
    SwitchField(
      key: const Key('rule-flapping'),
      label: l.ruleFormFlapping,
      helper: l.ruleFormFlappingHint,
      value: _d.flapping,
      onChanged: (v) => _set(() => _d.flapping = v),
    ),
    if (_d.flapping) ...[
      ValueField(
        key: const Key('rule-flapping-transitions'),
        value: _d.flappingTransitions,
        label: l.ruleFormFlappingTransitions,
        error: error('flapping'),
        keyboard: TextInputType.number,
        onChanged: (v) => _set(() => _d.flappingTransitions = v, 'flapping'),
      ),
      DurationField(
        key: const Key('rule-flapping-window'),
        label: l.ruleFormFlappingWindow,
        seconds: _d.flappingWindow,
        error: error('flapping_window'),
        onChanged: (s) => _set(() => _d.flappingWindow = s, 'flapping_window'),
      ),
      DurationField(
        key: const Key('rule-flapping-hold'),
        label: l.ruleFormFlappingHold,
        seconds: _d.flappingHold,
        error: error('flapping_hold'),
        onChanged: (s) => _set(() => _d.flappingHold = s, 'flapping_hold'),
      ),
    ],
    ValueField(
      key: const Key('rule-runbook'),
      value: _d.runbookUrl,
      label: l.ruleFormRunbook,
      hint: 'https://',
      error: error('runbook_url'),
      keyboard: TextInputType.url,
      onChanged: (v) => _set(() => _d.runbookUrl = v, 'runbook_url'),
    ),
    Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(l.ruleFormLabels, style: Theme.of(context).textTheme.titleSmall),
        for (final (i, label) in _d.labels.indexed)
          Padding(
            key: ObjectKey(label),
            padding: const EdgeInsets.only(top: 10),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  child: ValueField(
                    key: Key('rule-label-key-$i'),
                    value: label.key,
                    label: l.ruleFormLabelKey('${i + 1}'),
                    hint: 'team',
                    error: error('labels.$i'),
                    onChanged: (v) => _set(() => label.key = v, 'labels.$i'),
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: ValueField(
                    key: Key('rule-label-value-$i'),
                    value: label.value,
                    label: l.ruleFormLabelValue('${i + 1}'),
                    hint: 'infra',
                    onChanged: (v) => _set(() => label.value = v),
                  ),
                ),
                IconButton(
                  tooltip: l.ruleFormRemoveLabel('${i + 1}'),
                  onPressed: () => _set(
                    () => _d.labels = [
                      for (final x in _d.labels)
                        if (x != label) x,
                    ],
                  ),
                  icon: const Icon(Icons.close),
                ),
              ],
            ),
          ),
        Align(
          alignment: Alignment.centerLeft,
          child: TextButton.icon(
            key: const Key('rule-add-label'),
            onPressed: () =>
                _set(() => _d.labels = [..._d.labels, LabelDraft()]),
            icon: const Icon(Icons.add, size: 18),
            label: Text(l.ruleFormAddLabel),
          ),
        ),
      ],
    ),
  ];

  List<Widget> _notifications(L l) {
    final channels = _channels;
    final manages = can(widget.session.me?.role, 'alerts.manage');
    return [
      if (channels == null)
        const LinearProgressIndicator()
      else if (channels.isEmpty)
        _hint(manages ? l.ruleFormNoChannelsYet : l.ruleFormNoChannels)
      else
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              l.ruleFormChannels,
              style: Theme.of(context).textTheme.titleSmall,
            ),
            for (final c in channels)
              CheckboxListTile(
                key: Key('rule-channel-${c.id}'),
                contentPadding: EdgeInsets.zero,
                dense: true,
                title: Text(c.name),
                subtitle: Text(
                  [
                    channelTypeName(l, c.type.wire),
                    if (!c.enabled) l.ruleFormChannelDisabled,
                  ].join(' · '),
                ),
                value: _d.channelIds.contains(c.id),
                onChanged: (on) => _set(
                  () => _d.channelIds = [
                    for (final id in _d.channelIds)
                      if (id != c.id) id,
                    if (on ?? false) c.id,
                  ],
                ),
              ),
          ],
        ),
      if (manages)
        Align(
          alignment: Alignment.centerLeft,
          child: TextButton.icon(
            key: const Key('rule-add-channel'),
            onPressed: _addChannel,
            icon: const Icon(Icons.add, size: 18),
            label: Text(l.ruleFormAddChannel),
          ),
        ),
      SwitchField(
        key: const Key('rule-enabled'),
        label: l.ruleFormEnabled,
        value: _d.enabled,
        onChanged: (v) => _set(() => _d.enabled = v),
      ),
    ];
  }
}
