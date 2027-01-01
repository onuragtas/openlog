// Writing a custom check (docs/contracts/custom-checks.md §7, D-175): a query
// with a test that shows its rows and opens no finding, or a watch over the
// log of a database.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../security_checks.dart';
import '../security.dart' show securitySeverities;
import '../session.dart';
import '../step_up.dart';
import 'detail_scaffold.dart';
import 'form_parts.dart';
import 'security_checks_body.dart';
import 'security_labels.dart';
import 'step_up_sheet.dart';

/// Opens the form for a new check, or for [check]. True when it was saved.
Future<bool> editSecurityCheck(
  BuildContext context,
  SessionController session,
  OpenlogClient client, {
  required bool watch,
  SecurityCheck? check,
}) async {
  final saved = await Navigator.of(context).push<bool>(
    MaterialPageRoute(
      builder: (_) => watch
          ? WatchFormScreen(session: session, client: client, check: check)
          : QueryFormScreen(session: session, client: client, check: check),
    ),
  );
  return saved ?? false;
}

/// What both forms share: the name, the id of a new check, and saving.
mixin _CheckForm<W extends StatefulWidget> on State<W>, Changes<W> {
  SessionController get session;
  OpenlogClient get client;
  SecurityCheck? get check;

  late final name = TextEditingController(text: check?.definition.name);
  final ownId = TextEditingController();
  bool _idTyped = false;

  bool get nameReady =>
      name.text.trim().isNotEmpty &&
      (check != null || checkIdPattern.hasMatch(ownId.text.trim()));

  void nameChanged() => setState(() {
    if (!_idTyped) ownId.text = checkId(name.text);
  });

  Future<void> save(Map<String, Object?> definition) async {
    final c = check;
    final r = await run<void>(
      () => c == null
          ? client.createSecurityCheck(ownId.text.trim(), definition)
          : client.updateSecurityCheck(c.id, c.version, definition),
    );
    if (r != null && mounted) Navigator.of(context).pop(true);
  }

  List<Widget> nameFields(L l, {String? hint}) => [
    StepUpNote(session: session),
    LabelledField(
      key: const Key('check-name'),
      controller: name,
      label: l.checksFormName,
      helper: hint,
      maxLength: 200,
      onChanged: (_) => nameChanged(),
    ),
    if (check == null)
      LabelledField(
        key: const Key('check-id'),
        controller: ownId,
        label: l.checksFormId,
        helper: l.checksFormIdHint,
        plain: true,
        code: true,
        maxLength: 100,
        onChanged: (_) => setState(() => _idTyped = true),
      ),
  ];

  Widget saveButtons(
    L l, {
    required VoidCallback? onSave,
    List<Widget>? more,
  }) => FormButtons(
    actionKey: const Key('check-save'),
    action: check == null ? l.checksFormCreate : l.checksFormSave,
    busy: busy,
    onAction: canStepUp(session) ? onSave : null,
    between: more ?? const [],
    onCancel: () => Navigator.of(context).pop(false),
  );
}

class _Column {
  _Column(String name, this.mask) : name = TextEditingController(text: name);

  final TextEditingController name;
  String mask;
}

class QueryFormScreen extends StatefulWidget {
  const QueryFormScreen({
    super.key,
    required this.session,
    required this.client,
    this.check,
  });

  final SessionController session;
  final OpenlogClient client;
  final SecurityCheck? check;

  @override
  State<QueryFormScreen> createState() => _QueryFormScreenState();
}

class _QueryFormScreenState extends State<QueryFormScreen>
    with Changes<QueryFormScreen>, _CheckForm<QueryFormScreen> {
  @override
  SessionController get session => widget.session;
  @override
  OpenlogClient get client => widget.client;
  @override
  SecurityCheck? get check => widget.check;

  late final _d = widget.check?.definition;
  late final _q = _d?.query;
  late final _sql = TextEditingController(text: _q?.sql);
  late final _remediation = TextEditingController(text: _d?.remediation);
  late String _description = _d?.description ?? '';
  late String _severity = _d?.severity ?? 'high';
  late String _kind = _q?.kind ?? 'rows';
  late String _operator = (_q?.operator ?? '').isEmpty ? '>' : _q!.operator!;
  late final _threshold = TextEditingController(text: _number(_q?.threshold));
  late final _allowedRows = TextEditingController(
    text: '${_q?.allowedRows ?? 0}',
  );
  late final _minutes = TextEditingController(
    text: _number((_q?.intervalSeconds ?? 300) / 60),
  );
  late final _seconds = TextEditingController(
    text: '${_q?.timeoutSeconds ?? 5}',
  );
  late final List<_Column> _columns = [
    for (final c in _q?.columns ?? const [SecurityCheckColumn(name: 'id')])
      _Column(c.name, c.mask ?? ''),
  ];

  List<SecurityCheckHost>? _hosts;
  List<SecurityCheckTemplate> _templates = const [];
  SecurityCheckTemplate? _template;
  late CheckPlace? _place = _d == null
      ? null
      : CheckPlace(
          hostId: _d.hostId,
          database: _q?.database ?? '',
          label:
              '${widget.check!.hostName.isEmpty ? _d.hostId : widget.check!.hostName}'
              ' · ${_q?.database ?? ''}',
          allowed: false, // until a host says so
        );

  SecurityCheckTest? _test;
  bool _testing = false;

  static String _number(num? v) {
    final n = v ?? 0;
    return n == n.roundToDouble() ? '${n.round()}' : '$n';
  }

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    for (final c in [
      name, ownId, _sql, _remediation, _threshold, _allowedRows, //
      _minutes, _seconds, ..._columns.map((c) => c.name),
    ]) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _load() async {
    final (hosts, failed) = await attempt(client.securityCheckHosts);
    final (templates, _) = widget.check != null
        ? (null, null)
        : await attempt(client.securityCheckTemplates);
    if (!mounted) return;
    setState(() {
      failure = failed ?? failure;
      _hosts = hosts;
      _templates = templates ?? const [];
      for (final p in checkPlaces(hosts ?? const [])) {
        if (p == _place) _place = p;
      }
    });
  }

  String _sqlOf(SecurityCheckTemplate t, String engine) =>
      engine == 'mysql' ? t.sql.mysql : t.sql.postgresql;

  /// A result belongs to the query it was made with.
  void _change(VoidCallback what) => setState(() {
    what();
    _test = null;
  });

  void _applyTemplate(SecurityCheckTemplate? t, String locale) {
    _change(() {
      _template = t;
      if (t == null) return;
      name.text = localCheckText(t.name, locale) ?? '';
      _description = localCheckText(t.description, locale) ?? '';
      _severity = t.severity;
      _kind = t.kind;
      _operator = t.operator.isEmpty ? '>' : t.operator;
      _threshold.text = _number(t.threshold);
      _minutes.text = _number(t.intervalSeconds / 60);
      _sql.text = _sqlOf(t, _place?.engine ?? '');
      for (final c in _columns) {
        c.name.dispose();
      }
      _columns
        ..clear()
        ..addAll([for (final c in t.columns) _Column(c.name, c.mask ?? '')]);
    });
    nameChanged();
  }

  void _choose(CheckPlace p) => _change(() {
    // The two engines write times differently. What somebody has changed
    // already is theirs.
    final t = _template;
    if (t != null &&
        (_sql.text == t.sql.postgresql || _sql.text == t.sql.mysql)) {
      _sql.text = _sqlOf(t, p.engine);
    }
    _place = p;
  });

  int _whole(TextEditingController c) => int.tryParse(c.text.trim()) ?? -1;
  double? _decimal(TextEditingController c) =>
      double.tryParse(c.text.trim().replaceAll(',', '.'));

  bool get _ready {
    bool within(int v, int min, int max) => v >= min && v <= max;
    return nameReady &&
        _place != null &&
        _sql.text.trim().isNotEmpty &&
        within(_whole(_minutes), 1, 1440) &&
        within(_whole(_seconds), 1, 30) &&
        (_kind != 'rows' || within(_whole(_allowedRows), 0, 999)) &&
        (_kind != 'number' || _decimal(_threshold) != null);
  }

  Map<String, Object?> _query() => {
    'kind': _kind,
    'database': _place?.database ?? '',
    'sql': _sql.text,
    'columns': [
      for (final c in _columns)
        if (c.name.text.trim().isNotEmpty)
          {'name': c.name.text.trim(), 'mask': c.mask},
    ],
    'interval_seconds': _whole(_minutes) * 60,
    'timeout_seconds': _whole(_seconds),
    if (_kind == 'number') ...{
      'operator': _operator,
      'threshold': _decimal(_threshold) ?? 0,
    },
    if (_kind == 'rows') 'allowed_rows': _whole(_allowedRows),
  };

  Future<void> _try() async {
    setState(() {
      _test = null;
      _testing = true;
    });
    final r = await run(
      () => testSecurityCheck(client, _place!.hostId, _query()),
    );
    if (!mounted) return;
    setState(() {
      _testing = false;
      _test = r?.$1;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final hosts = _hosts;
    final places = checkPlaces(hosts ?? const []);
    void typed(String _) => _change(() {});
    final test = _test;
    final result = test?.result;
    return FormPage(
      title: widget.check?.definition.name ?? l.checksNewQuery,
      failure: failure,
      baseUrl: session.baseUrl ?? '',
      children: [
        if (widget.check == null && _templates.isNotEmpty)
          ChoiceField<String>(
            label: l.checksFormTemplate,
            helper: l.checksFormTemplateHint,
            value: _template?.id ?? '',
            options: [
              ('', l.checksFormNoTemplate),
              for (final t in _templates)
                (t.id, localCheckText(t.name, l.localeName) ?? t.id),
            ],
            onChanged: (id) => _applyTemplate(
              _templates.where((t) => t.id == id).firstOrNull,
              l.localeName,
            ),
          ),
        ...nameFields(l, hint: l.checksFormNameHint),
        ChoiceField<CheckPlace>(
          label: l.checksFormDatabase,
          helper: hosts != null && hosts.isEmpty
              ? l.checksFormNoHosts
              : l.checksFormDatabaseHint,
          value: _place,
          options: [
            for (final p in places)
              (p, p.allowed ? p.label : l.checksFormNotAllowed(p.label)),
            if (_place case final p? when !places.contains(p)) (p, p.label),
          ],
          disabled: {
            for (final p in places)
              if (!p.allowed) p,
          },
          onChanged: _choose,
        ),
        ChoiceField<String>(
          label: l.checksFormKind,
          helper: switch (_kind) {
            'number' => l.checksKindHintsNumber,
            'events' => l.checksKindHintsEvents('{since}'),
            _ => l.checksKindHintsRows,
          },
          value: _kind,
          options: [
            ('rows', l.checksKindsRows),
            ('number', l.checksKindsNumber),
            ('events', l.checksKindsEvents),
          ],
          onChanged: (k) => _change(() => _kind = k),
        ),
        LabelledField(
          key: const Key('check-sql'),
          controller: _sql,
          label: l.checksFormSql,
          helper: l.checksFormSqlHint,
          plain: true,
          code: true,
          lines: 8,
          maxLength: 16384,
          onChanged: typed,
        ),
        _columnFields(context, l),
        if (_kind == 'rows')
          LabelledField(
            key: const Key('check-allowed'),
            controller: _allowedRows,
            label: l.checksFormAllowedRows,
            helper: l.checksFormAllowedRowsHint,
            keyboard: TextInputType.number,
            onChanged: typed,
          ),
        if (_kind == 'number')
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              SizedBox(
                width: 96,
                child: ChoiceField<String>(
                  label: l.checksFormOperator,
                  value: _operator,
                  options: [for (final o in checkOperators) (o, o)],
                  onChanged: (o) => _change(() => _operator = o),
                ),
              ),
              const SizedBox(width: 8),
              Expanded(
                child: LabelledField(
                  key: const Key('check-threshold'),
                  controller: _threshold,
                  label: l.checksFormThreshold,
                  keyboard: const TextInputType.numberWithOptions(
                    decimal: true,
                    signed: true,
                  ),
                  onChanged: typed,
                ),
              ),
            ],
          ),
        ChoiceField<String>(
          label: l.securitySortSeverity,
          value: _severity,
          options: [
            for (final s in securitySeverities)
              (s, securitySeverityLabel(l, s).$1),
          ],
          onChanged: (s) => setState(() => _severity = s),
        ),
        LabelledField(
          key: const Key('check-interval'),
          controller: _minutes,
          label: l.checksFormInterval,
          keyboard: TextInputType.number,
          onChanged: typed,
        ),
        LabelledField(
          key: const Key('check-timeout'),
          controller: _seconds,
          label: l.checksFormTimeout,
          keyboard: TextInputType.number,
          onChanged: typed,
        ),
        LabelledField(
          key: const Key('check-remediation'),
          controller: _remediation,
          label: l.securityRemediation,
          helper: l.checksFormRemediationHint,
          lines: 3,
          maxLength: 4000,
        ),
        saveButtons(
          l,
          onSave: _ready
              ? () => save({
                  'name': name.text.trim(),
                  'description': _description,
                  'severity': _severity,
                  'remediation': _remediation.text,
                  'host_id': _place!.hostId,
                  'query': _query(),
                })
              : null,
          more: [
            OutlinedButton(
              key: const Key('check-test'),
              onPressed:
                  busy ||
                      !canStepUp(session) ||
                      !(_place?.allowed ?? false) ||
                      _sql.text.trim().isEmpty
                  ? null
                  : _try,
              child: Text(_testing ? l.checksTestRunning : l.checksTestRun),
            ),
          ],
        ),
        if (test != null)
          DetailSection(
            key: const Key('check-test-result'),
            title: l.checksTestTitle,
            children: [
              Text(l.checksTestHint, style: mutedText(context)),
              const SizedBox(height: 8),
              if (result == null)
                Text(l.checksTestExpired)
              else
                CheckResultView(state: result, columns: test.columns),
            ],
          ),
      ],
    );
  }

  Widget _columnFields(BuildContext context, L l) => DetailSection(
    title: l.checksFormColumns,
    children: [
      Text(switch (_kind) {
        'number' => l.checksColumnHintsNumber,
        'events' => l.checksColumnHintsEvents,
        _ => l.checksColumnHintsRows,
      }, style: mutedText(context)),
      for (final (i, c) in _columns.indexed)
        Padding(
          key: ObjectKey(c),
          padding: const EdgeInsets.only(top: 10),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                flex: 3,
                child: LabelledField(
                  key: Key('check-column-$i'),
                  controller: c.name,
                  label: l.checksFormColumnName('${i + 1}'),
                  plain: true,
                  code: true,
                  maxLength: 63,
                  onChanged: (_) => _change(() {}),
                ),
              ),
              const SizedBox(width: 8),
              Expanded(
                flex: 3,
                child: ChoiceField<String>(
                  label: l.checksColumnLeaves,
                  value: c.mask,
                  options: [
                    for (final m in checkMasks)
                      (
                        m,
                        switch (m) {
                          'partial' => l.checksMasksPartial,
                          'hash' => l.checksMasksHash,
                          _ => l.checksMasksNone,
                        },
                      ),
                  ],
                  onChanged: (m) => _change(() => c.mask = m),
                ),
              ),
              IconButton(
                key: Key('check-column-remove-$i'),
                tooltip: l.checksFormRemoveColumn('${i + 1}'),
                onPressed: () => _change(() {
                  _columns.removeAt(i);
                  // Its field is still on the screen until the next frame.
                  WidgetsBinding.instance.addPostFrameCallback(
                    (_) => c.name.dispose(),
                  );
                }),
                icon: const Icon(Icons.close),
              ),
            ],
          ),
        ),
      if (_columns.length < maxCheckColumns)
        TextButton.icon(
          key: const Key('check-column-add'),
          onPressed: () => _change(() => _columns.add(_Column('', ''))),
          icon: const Icon(Icons.add, size: 18),
          label: Text(l.checksFormAddColumn),
        ),
    ],
  );
}

/// A watch over who uses a database, read from its audit log.
class WatchFormScreen extends StatefulWidget {
  const WatchFormScreen({
    super.key,
    required this.session,
    required this.client,
    this.check,
  });

  final SessionController session;
  final OpenlogClient client;
  final SecurityCheck? check;

  @override
  State<WatchFormScreen> createState() => _WatchFormScreenState();
}

class _WatchFormScreenState extends State<WatchFormScreen>
    with Changes<WatchFormScreen>, _CheckForm<WatchFormScreen> {
  @override
  SessionController get session => widget.session;
  @override
  OpenlogClient get client => widget.client;
  @override
  SecurityCheck? get check => widget.check;

  late final _d = widget.check?.definition;
  late final _w = _d?.watch;
  late String _hostId = _d?.hostId ?? '';
  late String _engine = _w?.engine ?? 'postgresql';
  late String _inspect = _w?.inspect ?? '';
  late final _database = TextEditingController(text: _w?.database);
  late final _container = TextEditingController(text: _w?.container);
  late final _quiet = TextEditingController(text: '${_w?.quietMinutes ?? 0}');
  late final _tables = TextEditingController(text: _w?.tables?.join('\n'));
  late final _writers = TextEditingController(text: _w?.writers?.join('\n'));
  late final _clients = TextEditingController(text: _w?.clients?.join('\n'));
  late final _decoyRoles = TextEditingController(
    text: _w?.decoyRoles?.join('\n'),
  );
  late final _decoyTables = TextEditingController(
    text: decoyTablesText(_w?.decoyTables),
  );

  List<Host> _hosts = const [];
  List<SecurityCheckHost> _offering = const [];

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    for (final c in [
      name, ownId, _database, _container, _quiet, _tables, _writers, //
      _clients, _decoyRoles, _decoyTables,
    ]) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _load() async {
    final (hosts, failed) = await attempt(() => client.hosts(limit: 500));
    final (offering, _) = await attempt(client.securityCheckHosts);
    if (!mounted) return;
    setState(() {
      failure = failed ?? failure;
      _hosts = hosts?.hosts ?? const [];
      _offering = offering ?? const [];
    });
  }

  bool get _ready {
    final quiet = int.tryParse(_quiet.text.trim()) ?? -1;
    return nameReady &&
        _hostId.isNotEmpty &&
        _database.text.trim().isNotEmpty &&
        quiet >= 0 &&
        quiet <= 10080;
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    void typed(String _) => setState(() {});
    final engine = _engine == 'mariadb' ? 'mysql' : 'postgresql';
    final inspectable = [
      for (final h in _offering)
        if (h.hostId == _hostId)
          for (final d in h.databases)
            if (d.engine == engine) d.name,
    ];
    Widget list(
      String key,
      TextEditingController c,
      String label,
      String helper,
      String hint,
    ) => LabelledField(
      key: Key(key),
      controller: c,
      label: label,
      helper: helper,
      hint: hint,
      plain: true,
      code: true,
      lines: 3,
    );
    return FormPage(
      title: widget.check?.definition.name ?? l.checksNewWatch,
      failure: failure,
      baseUrl: session.baseUrl ?? '',
      children: [
        Text(l.checksWatchIntro, style: mutedText(context)),
        ...nameFields(l),
        ChoiceField<String>(
          label: l.checksWatchHost,
          value: _hostId.isEmpty ? null : _hostId,
          options: [
            for (final h in _hosts)
              (h.hostId, h.hostName.isEmpty ? h.hostId : h.hostName),
            if (_hostId.isNotEmpty && !_hosts.any((h) => h.hostId == _hostId))
              (
                _hostId,
                (widget.check?.hostName ?? '').isEmpty
                    ? _hostId
                    : widget.check!.hostName,
              ),
          ],
          onChanged: (h) => setState(() => _hostId = h),
        ),
        ChoiceField<String>(
          label: l.checksWatchEngine,
          value: _engine,
          options: const [
            ('postgresql', 'PostgreSQL (pgaudit)'),
            ('mariadb', 'MariaDB (server_audit)'),
          ],
          onChanged: (e) => setState(() {
            _engine = e;
            _inspect = '';
          }),
        ),
        LabelledField(
          key: const Key('watch-database'),
          controller: _database,
          label: l.checksWatchDatabase,
          helper: l.checksWatchDatabaseHint,
          plain: true,
          maxLength: 128,
          onChanged: typed,
        ),
        LabelledField(
          key: const Key('watch-container'),
          controller: _container,
          label: l.checksWatchContainer,
          helper: l.checksWatchContainerHint,
          plain: true,
          maxLength: 200,
        ),
        ChoiceField<String>(
          label: l.checksWatchInspect,
          helper: l.checksWatchInspectHint,
          value: _inspect,
          options: [
            ('', l.checksWatchNoInspect),
            for (final d in inspectable) (d, d),
          ],
          onChanged: (d) => setState(() => _inspect = d),
        ),
        LabelledField(
          key: const Key('watch-quiet'),
          controller: _quiet,
          label: l.checksWatchQuiet,
          helper: l.checksWatchQuietHint,
          keyboard: TextInputType.number,
          onChanged: typed,
        ),
        list(
          'watch-tables',
          _tables,
          l.checksWatchTables,
          l.checksWatchTablesHint,
          'public.wallet\npublic.payout',
        ),
        list(
          'watch-writers',
          _writers,
          l.checksWatchWriters,
          l.checksWatchWritersHint,
          'shop_app@192.0.2.10',
        ),
        list(
          'watch-clients',
          _clients,
          l.checksWatchClients,
          l.checksWatchClientsHint,
          'openlog_check@127.0.0.1\nbackup@local',
        ),
        list(
          'watch-decoy-roles',
          _decoyRoles,
          l.checksWatchDecoyRoles,
          l.checksWatchDecoyRolesHint,
          'reporting_old',
        ),
        list(
          'watch-decoy-tables',
          _decoyTables,
          l.checksWatchDecoyTables,
          l.checksWatchDecoyTablesHint,
          'public.bank_accounts_old backup@local',
        ),
        saveButtons(
          l,
          onSave: _ready
              ? () => save({
                  'name': name.text.trim(),
                  'host_id': _hostId,
                  'watch': {
                    'engine': _engine,
                    'database': _database.text.trim(),
                    'container': _container.text.trim(),
                    'inspect': _inspect,
                    'quiet_minutes': int.parse(_quiet.text.trim()),
                    'tables': typedLines(_tables.text),
                    'writers': typedLines(_writers.text),
                    'clients': typedLines(_clients.text),
                    'decoy_roles': typedLines(_decoyRoles.text),
                    'decoy_tables': parseDecoyTables(_decoyTables.text),
                  },
                })
              : null,
        ),
      ],
    );
  }
}
