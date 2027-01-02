// The parts of the form for a rule: a line with what was found in it, conditions
// as rows, and a text with values of the event in it.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../rule_form.dart';
import 'form_parts.dart';
import 'rule_form_labels.dart';
import 'theme.dart';

/// A text field that follows a value from outside without losing the cursor
/// while somebody types.
class ValueField extends StatefulWidget {
  const ValueField({
    super.key,
    required this.value,
    required this.label,
    required this.onChanged,
    this.helper,
    this.hint,
    this.error,
    this.plain = false,
    this.code = false,
    this.lines = 1,
    this.maxLength,
    this.keyboard,
    this.enabled = true,
    this.controller,
  });

  final String value;
  final String label;
  final ValueChanged<String> onChanged;
  final String? helper;
  final String? hint;
  final String? error;
  final bool plain;
  final bool code;
  final int lines;
  final int? maxLength;
  final TextInputType? keyboard;
  final bool enabled;
  final TextEditingController? controller;

  @override
  State<ValueField> createState() => _ValueFieldState();
}

class _ValueFieldState extends State<ValueField> {
  late final _own = widget.controller ?? TextEditingController();

  @override
  void initState() {
    super.initState();
    _own.text = widget.value;
  }

  @override
  void didUpdateWidget(ValueField old) {
    super.didUpdateWidget(old);
    if (widget.value != old.value && widget.value != _own.text) {
      _own.text = widget.value;
    }
  }

  @override
  void dispose() {
    if (widget.controller == null) _own.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => LabelledField(
    controller: _own,
    label: widget.label,
    helper: widget.helper,
    hint: widget.hint,
    error: widget.error,
    plain: widget.plain,
    code: widget.code,
    lines: widget.lines,
    maxLength: widget.maxLength,
    keyboard: widget.keyboard,
    enabled: widget.enabled,
    onChanged: widget.onChanged,
  );
}

/// A number between two bounds. What is being typed may be outside of them for a
/// moment.
class NumberField extends StatelessWidget {
  const NumberField({
    super.key,
    required this.value,
    required this.label,
    required this.min,
    required this.max,
    required this.onChanged,
  });

  final int value;
  final String label;
  final int min;
  final int max;
  final ValueChanged<int> onChanged;

  @override
  Widget build(BuildContext context) => ValueField(
    value: '$value',
    label: label,
    keyboard: TextInputType.number,
    onChanged: (v) {
      final n = int.tryParse(v.trim());
      if (n != null) onChanged(n.clamp(min, max));
    },
  );
}

/// The colours of a part of a line. A value is underlined as well, so that the
/// colour is not the only difference.
TextSpan lineSpan(BuildContext context, SecurityRulePreviewLine line) {
  final c = colorsOf(context);
  return TextSpan(
    style: mono(Theme.of(context).textTheme.bodySmall)?.copyWith(height: 1.5),
    children: [
      for (final p in linePieces(line.text, line.parts))
        TextSpan(
          text: p.text,
          style: switch (p.kind) {
            'field' => TextStyle(
              backgroundColor: c.successBadge.background,
              color: c.successBadge.foreground,
              decoration: TextDecoration.underline,
              fontWeight: FontWeight.w600,
            ),
            'condition' => TextStyle(
              backgroundColor: c.warningBadge.background,
              color: c.warningBadge.foreground,
            ),
            _ => null,
          },
        ),
    ],
  );
}

/// A line to take values from: a part that is selected gets a name, and what
/// openlog recognises is offered without that.
class LineMarker extends StatefulWidget {
  const LineMarker({
    super.key,
    required this.line,
    required this.names,
    required this.onAdd,
    required this.onRemove,
  });

  final SecurityRulePreviewLine line;
  final List<String> names;
  final ValueChanged<SecurityRuleMark> onAdd;
  final ValueChanged<String> onRemove;

  @override
  State<LineMarker> createState() => _LineMarkerState();
}

class _LineMarkerState extends State<LineMarker> {
  ({int start, int end})? _range;
  final _name = TextEditingController();

  @override
  void dispose() {
    _name.dispose();
    super.dispose();
  }

  void _selected(TextSelection s) {
    if (!s.isValid || s.isCollapsed) return;
    final text = widget.line.text;
    var (start, end) = (s.start, s.end);
    // Selecting a word can take the space beside it along.
    while (start < end && text[start] == ' ') {
      start++;
    }
    while (end > start && text[end - 1] == ' ') {
      end--;
    }
    if (start == end) return;
    setState(() => _range = (start: start, end: end));
  }

  void _add() {
    final name = markName(_name.text);
    final r = _range;
    if (r == null || name.isEmpty) return;
    widget.onAdd(SecurityRuleMark(name: name, start: r.start, end: r.end));
    _name.clear();
    setState(() => _range = null);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final scheme = Theme.of(context).colorScheme;
    final line = widget.line;
    final r = _range;
    final offers = [
      for (final m in line.recognised)
        if (!widget.names.contains(m.name)) m,
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      spacing: 8,
      children: [
        Container(
          padding: const EdgeInsets.all(10),
          decoration: BoxDecoration(
            color: scheme.surfaceContainerHighest,
            borderRadius: BorderRadius.circular(8),
          ),
          child: SelectableText.rich(
            lineSpan(context, line),
            key: const Key('rule-line'),
            semanticsLabel: l.ruleFormExtractLine,
            onSelectionChanged: (s, _) => _selected(s),
          ),
        ),
        if (r != null && r.end <= line.text.length) ...[
          LabelledField(
            key: const Key('rule-mark-name'),
            controller: _name,
            label: l.ruleFormExtractNameLabel(
              line.text.substring(r.start, r.end),
            ),
            hint: l.ruleFormExtractNamePlaceholder,
            plain: true,
            maxLength: 40,
            onChanged: (_) => setState(() {}),
            onSubmitted: (_) => _add(),
          ),
          FormButtons(
            actionKey: const Key('rule-mark-add'),
            action: l.ruleFormExtractAdd,
            onAction: markName(_name.text).isEmpty ? null : _add,
            onCancel: () => setState(() => _range = null),
          ),
        ],
        if (offers.isNotEmpty)
          Wrap(
            spacing: 6,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(l.ruleFormExtractFound, style: mutedText(context)),
              for (final m in offers)
                ActionChip(
                  key: Key('rule-take-${m.name}'),
                  avatar: const Icon(Icons.add, size: 16),
                  label: Text(
                    '${ruleFieldLabel(l, m.name)} '
                    '${line.text.substring(m.start, m.end)}',
                  ),
                  onPressed: () => widget.onAdd(m),
                ),
            ],
          ),
        if (widget.names.isNotEmpty)
          Wrap(
            spacing: 6,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(l.ruleFormExtractTaken, style: mutedText(context)),
              for (final n in widget.names)
                InputChip(
                  key: Key('rule-taken-$n'),
                  label: Text(
                    [ruleFieldLabel(l, n), ?line.fields[n]].join(' '),
                  ),
                  deleteButtonTooltipMessage: l.ruleFormExtractDrop(
                    ruleFieldLabel(l, n),
                  ),
                  onDeleted: () => widget.onRemove(n),
                ),
            ],
          ),
      ],
    );
  }
}

/// A text with values of the event in it, which are put in by tapping their
/// names.
class TemplateField extends StatefulWidget {
  const TemplateField({
    super.key,
    required this.value,
    required this.label,
    required this.fields,
    required this.onChanged,
    this.helper,
    this.hint,
  });

  final String value;
  final String label;
  final List<String> fields;
  final ValueChanged<String> onChanged;
  final String? helper;
  final String? hint;

  @override
  State<TemplateField> createState() => _TemplateFieldState();
}

class _TemplateFieldState extends State<TemplateField> {
  final _text = TextEditingController();

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  void _insert(String field) {
    final v = _text.text;
    final s = _text.selection;
    final (start, end) = s.isValid ? (s.start, s.end) : (v.length, v.length);
    final before = v.substring(0, start);
    final gap =
        before.isEmpty ||
            RegExp(
              r'[\s({"'
              "':]\$",
            ).hasMatch(before)
        ? ''
        : ' ';
    final head = '$before$gap{$field}';
    _text.value = TextEditingValue(
      text: head + v.substring(end),
      selection: TextSelection.collapsed(offset: head.length),
    );
    widget.onChanged(_text.text);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      spacing: 4,
      children: [
        ValueField(
          controller: _text,
          value: widget.value,
          label: widget.label,
          helper: widget.helper,
          hint: widget.hint,
          maxLength: 500,
          onChanged: widget.onChanged,
        ),
        Wrap(
          spacing: 6,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            Text(l.ruleFormInsert, style: mutedText(context)),
            for (final f in widget.fields)
              ActionChip(
                visualDensity: VisualDensity.compact,
                tooltip: l.ruleFormInsertField(ruleFieldLabel(l, f)),
                label: Text(ruleFieldLabel(l, f)),
                onPressed: () => _insert(f),
              ),
          ],
        ),
      ],
    );
  }
}

/// The conditions of a rule as rows, in groups: all of these, at least one of
/// these, except when.
class RuleConditions extends StatelessWidget {
  const RuleConditions({
    super.key,
    required this.source,
    required this.groups,
    required this.fields,
    required this.onChanged,
    this.problems = const [],
    this.line,
    this.simple = false,
  });

  final String source;
  final List<SecurityRuleGroup> groups;
  final List<String> fields;
  final ValueChanged<List<SecurityRuleGroup>> onChanged;
  final List<SecurityRuleProblem> problems;

  /// A line that was tried: every row then says whether it holds for it.
  final SecurityRulePreviewLine? line;

  /// One list of alternatives, without groups: the events counted before.
  final bool simple;

  bool _has(SecurityRuleGroupKind k) => groups.any((g) => g.kind == k);

  Widget _add(String key, String label, VoidCallback onPressed) => Align(
    alignment: Alignment.centerLeft,
    child: TextButton.icon(
      key: Key(key),
      onPressed: onPressed,
      icon: const Icon(Icons.add, size: 18),
      label: Text(label),
    ),
  );

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final scheme = Theme.of(context).colorScheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      spacing: 10,
      children: [
        for (final (gi, g) in groups.indexed)
          Container(
            padding: const EdgeInsets.fromLTRB(10, 8, 10, 2),
            decoration: BoxDecoration(
              border: Border.all(color: scheme.outlineVariant),
              borderRadius: BorderRadius.circular(10),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text(switch (g.kind) {
                  SecurityRuleGroupKind.any => l.ruleFormGroupsAny,
                  SecurityRuleGroupKind.except => l.ruleFormGroupsExcept,
                  _ => l.ruleFormGroupsAll,
                }, style: Theme.of(context).textTheme.titleSmall),
                for (final (si, s) in g.sets.indexed) ...[
                  if (si > 0) Text(l.ruleFormOr, style: mutedText(context)),
                  for (final (ri, row) in s.rows.indexed)
                    _row(l, context, (group: gi, set: si, row: ri), row),
                  if (g.kind != SecurityRuleGroupKind.all)
                    _add(
                      'rule-and-$gi-$si',
                      l.ruleFormAddAnd,
                      () => onChanged(
                        addRow(groups, gi, newRuleRow(source), set: si),
                      ),
                    ),
                ],
                _add(
                  'rule-add-$gi',
                  switch (g.kind) {
                    SecurityRuleGroupKind.any => l.ruleFormAddAny,
                    SecurityRuleGroupKind.except => l.ruleFormAddExcept,
                    _ => l.ruleFormAddAll,
                  },
                  () => onChanged(addRow(groups, gi, newRuleRow(source))),
                ),
              ],
            ),
          ),
        if (!simple)
          Wrap(
            children: [
              if (!_has(SecurityRuleGroupKind.all) &&
                  !_has(SecurityRuleGroupKind.any))
                _add(
                  'rule-add-all',
                  l.ruleFormAddAll,
                  () => onChanged(addGroup(groups, 'all', newRuleRow(source))),
                ),
              _add(
                'rule-add-any',
                l.ruleFormAddGroupAny,
                () => onChanged(addGroup(groups, 'any', newRuleRow(source))),
              ),
              if (!_has(SecurityRuleGroupKind.except))
                _add(
                  'rule-add-except',
                  l.ruleFormAddGroupExcept,
                  () =>
                      onChanged(addGroup(groups, 'except', newRuleRow(source))),
                ),
            ],
          ),
      ],
    );
  }

  Widget _row(L l, BuildContext context, RulePlace at, SecurityRuleRow row) {
    final c = colorsOf(context);
    final problem = problems
        .where(
          (p) =>
              p.place?.group == at.group &&
              p.place?.set == at.set &&
              p.place?.row == at.row,
        )
        .firstOrNull;
    final holds = line?.rows
        .where((r) => r.group == at.group && r.set == at.set && r.row == at.row)
        .firstOrNull
        ?.holds;
    void change(SecurityRuleRow? next) =>
        onChanged(replaceRow(groups, at, next));
    void values(List<String> v) => change(
      v.isEmpty
          ? null
          : ruleRow(row.field, row.comparison.wire, v, not: row.not),
    );
    final choices = ruleFieldValues[row.field];
    final place = '${at.group}-${at.set}-${at.row}';
    // A pattern is for the few who know how; it is not offered to others.
    const offered = ['contains', 'equals', 'starts_with', 'ends_with'];
    return Padding(
      key: Key('rule-row-$place'),
      padding: const EdgeInsets.symmetric(vertical: 6),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: 8,
        children: [
          Row(
            spacing: 6,
            children: [
              if (holds != null)
                Icon(
                  holds ? Icons.check : Icons.close,
                  size: 20,
                  color: holds ? c.success : c.destructive,
                  semanticLabel: holds ? l.ruleFormIs : l.ruleFormIsNot,
                ),
              if (row.not) Text(l.ruleFormNot),
              Expanded(
                flex: 2,
                child: ChoiceField<String>(
                  label: l.ruleFormField,
                  value: row.field,
                  options: [
                    for (final f in {...fields, row.field})
                      (f, ruleFieldLabel(l, f)),
                  ],
                  onChanged: (f) => change(rowWithField(row, f)),
                ),
              ),
              if (choices == null)
                Expanded(
                  flex: 3,
                  child: ChoiceField<String>(
                    label: l.ruleFormComparison,
                    value: row.comparison.wire,
                    options: [
                      for (final x in {...offered, row.comparison.wire})
                        (x, ruleComparisonLabel(l, x)),
                    ],
                    onChanged: (x) =>
                        change(ruleRow(row.field, x, row.values, not: row.not)),
                  ),
                ),
            ],
          ),
          for (final (i, v) in row.values.indexed)
            Row(
              children: [
                Expanded(
                  child: choices != null
                      ? ChoiceField<String>(
                          label: i == 0 ? l.ruleFormValue : l.ruleFormOr,
                          value: v,
                          options: [
                            for (final x in {...choices, v})
                              (x, ruleValueLabel(l, x)),
                          ],
                          onChanged: (x) => values([...row.values]..[i] = x),
                        )
                      : ValueField(
                          key: Key('rule-value-$place-$i'),
                          label: i == 0 ? l.ruleFormValue : l.ruleFormOr,
                          value: v,
                          plain: true,
                          code: true,
                          maxLength: 1024,
                          error: problem?.code == 'value' && v.isEmpty
                              ? ruleProblemText(l, problem!)
                              : null,
                          onChanged: (x) => values([...row.values]..[i] = x),
                        ),
                ),
                if (row.values.length > 1)
                  IconButton(
                    tooltip: l.ruleFormRemove,
                    icon: const Icon(Icons.close, size: 18),
                    onPressed: () => values([...row.values]..removeAt(i)),
                  )
                else
                  IconButton(
                    key: Key('rule-remove-$place'),
                    tooltip: l.ruleFormRemove,
                    icon: const Icon(Icons.delete_outline),
                    onPressed: () => change(null),
                  ),
              ],
            ),
          if (problem != null && problem.code != 'value')
            Text(
              ruleProblemText(l, problem),
              style: TextStyle(color: Theme.of(context).colorScheme.error),
            ),
          _add(
            'rule-or-$place',
            l.ruleFormAddValue,
            () => values([
              ...row.values,
              choices?.where((x) => !row.values.contains(x)).firstOrNull ?? '',
            ]),
          ),
        ],
      ),
    );
  }
}
