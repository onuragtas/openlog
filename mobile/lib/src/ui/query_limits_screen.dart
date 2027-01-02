// What one query of this organization may use (docs/contracts/usage.md §4.5).
// An empty field inherits from the plan and the server.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../session.dart';
import '../usage.dart';
import 'admin_edit_page.dart';
import 'form_parts.dart';

String limitSourceName(L l, QueryLimitSource s) => switch (s) {
  QueryLimitSource.defaultValue => l.limitsSourcesDefault,
  QueryLimitSource.plan => l.limitsSourcesPlan,
  QueryLimitSource.organization => l.limitsSourcesOrganization,
  QueryLimitSource.environment => l.limitsSourcesEnvironment,
  _ => s.wire,
};

class QueryLimitsScreen extends StatefulWidget {
  const QueryLimitsScreen({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final UsageDetailController controller;

  @override
  State<QueryLimitsScreen> createState() => _QueryLimitsScreenState();
}

class _QueryLimitsScreenState extends State<QueryLimitsScreen>
    with Changes<QueryLimitsScreen> {
  late final OrgQueryLimits _q = widget.controller.limits!;
  late final _memory = _text(_q.organization?.maxMemoryUsage);
  late final _rows = _text(_q.organization?.maxRowsToRead);
  late final _bytes = _text(_q.organization?.maxBytesToRead);
  bool _changed = false;

  static TextEditingController _text(int? v) =>
      TextEditingController(text: v == null ? '' : '$v');

  @override
  void dispose() {
    for (final c in [_memory, _rows, _bytes]) {
      c.dispose();
    }
    super.dispose();
  }

  static bool _valid(TextEditingController c) {
    final text = c.text.trim();
    return text.isEmpty ||
        (RegExp(r'^\d+$').hasMatch(text) && int.tryParse(text) != null);
  }

  void _done(OrgQueryLimits next) {
    final l = L.of(context);
    widget.controller.tookLimits(next);
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(content: Text(l.limitsSaved('${next.refreshSeconds}'))),
    );
    Navigator.of(context).pop();
  }

  Future<void> _save() async {
    final r = await run(
      () => widget.controller.client.updateQueryLimits({
        'max_memory_usage': int.tryParse(_memory.text.trim()),
        'max_rows_to_read': int.tryParse(_rows.text.trim()),
        'max_bytes_to_read': int.tryParse(_bytes.text.trim()),
      }),
    );
    if (r != null) _done(r.$1);
  }

  Future<void> _reset() async {
    final l = L.of(context);
    if (!await confirmAction(
      context,
      title: l.limitsReset,
      body: l.limitsResetBody,
      action: l.limitsReset,
    )) {
      return;
    }
    final r = await run(widget.controller.client.resetQueryLimits);
    if (r != null) _done(r.$1);
  }

  Widget _field(
    L l, {
    required String name,
    required String label,
    required TextEditingController text,
    required int Function(QueryLimitValues) of,
    required QueryLimitSource source,
    bool rows = false,
  }) {
    String shown(int v) => v <= 0
        ? l.limitsUnlimited
        : rows
        ? formatCount(v)
        : formatBytes(v);
    final typed = int.tryParse(text.text.trim());
    return LabelledField(
      key: Key('limits-$name'),
      controller: text,
      label: label,
      hint: l.limitsInherit,
      helper: [
        // A number of bytes is not readable while it is typed.
        if (typed != null) '= ${shown(typed)}',
        '${shown(of(_q.effective))} · ${limitSourceName(l, source)}',
        l.limitsLayers(
          shown(of(_q.defaults)),
          of(_q.plan) > 0 ? shown(of(_q.plan)) : '-',
        ),
      ].join('\n'),
      error: _valid(text) ? null : l.limitsInvalid,
      keyboard: TextInputType.number,
      plain: true,
      onChanged: (_) => setState(() => _changed = true),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return AdminEditPage(
      title: l.limitsTitle,
      session: widget.session,
      changed: _changed,
      saveLabel: l.limitsSave,
      onSave: [_memory, _rows, _bytes].every(_valid) ? _save : null,
      busy: busy,
      failure: failure,
      children: [
        Text(l.limitsDescription, style: mutedText(context)),
        if (_q.environment != null)
          NoteBox(text: l.limitsEnvironmentNote, warning: true),
        _field(
          l,
          name: 'memory',
          label: l.limitsSettingsMaxMemoryUsage,
          text: _memory,
          of: (v) => v.maxMemoryUsage,
          source: _q.sources.maxMemoryUsage,
        ),
        _field(
          l,
          name: 'rows',
          label: l.limitsSettingsMaxRowsToRead,
          text: _rows,
          of: (v) => v.maxRowsToRead,
          source: _q.sources.maxRowsToRead,
          rows: true,
        ),
        _field(
          l,
          name: 'bytes',
          label: l.limitsSettingsMaxBytesToRead,
          text: _bytes,
          of: (v) => v.maxBytesToRead,
          source: _q.sources.maxBytesToRead,
        ),
        Text(l.limitsHint, style: mutedText(context)),
        if (!_changed) ChangeFailure(failure: failure, session: widget.session),
        if (_q.organization != null)
          OutlinedButton(
            key: const Key('limits-reset'),
            onPressed: busy ? null : _reset,
            child: Text(l.limitsReset),
          ),
      ],
    );
  }
}
