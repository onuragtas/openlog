// The box an OQL query is written in: what could come next as a row of chips,
// and what the server says is wrong with it underneath. On the web the first
// is a popup at the cursor, which a thumb would cover.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../oql.dart';
import '../oql_complete.dart';
import 'form_parts.dart' show mutedText;
import 'theme.dart';

class OqlEditor extends StatefulWidget {
  const OqlEditor({
    super.key,
    required this.controller,
    required this.schema,
    required this.validation,
    this.fieldKey = const Key('oql-text'),
    this.label,
    this.hint,
    this.minLines = 3,
    this.onChanged,
  });

  final TextEditingController controller;
  final OqlSchemaController schema;

  /// One for each box: it holds the answer about one text.
  final OqlValidationController validation;
  final Key fieldKey;
  final String? label;
  final String? hint;
  final int minLines;
  final ValueChanged<String>? onChanged;

  @override
  State<OqlEditor> createState() => _OqlEditorState();
}

class _OqlEditorState extends State<OqlEditor> {
  final _focus = FocusNode();
  late String _seen = _text.text;

  TextEditingController get _text => widget.controller;

  @override
  void initState() {
    super.initState();
    _focus.addListener(_focused);
    _text.addListener(_changed);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted && _seen.isNotEmpty) widget.validation.schedule(_seen);
    });
  }

  @override
  void didUpdateWidget(OqlEditor old) {
    super.didUpdateWidget(old);
    if (old.controller == _text) return;
    old.controller.removeListener(_changed);
    _text.addListener(_changed);
  }

  @override
  void dispose() {
    _text.removeListener(_changed);
    _focus.dispose();
    super.dispose();
  }

  void _focused() {
    if (_focus.hasFocus) _schema();
    setState(() {});
  }

  void _schema() => widget.schema.load(eventType: eventTypeOf(_text.text));

  void _changed() {
    if (!mounted) return;
    if (_text.text != _seen) {
      _seen = _text.text;
      // Validated while typing, as on the web: the server answers this without
      // reading telemetry.
      widget.validation.schedule(_seen);
      if (_focus.hasFocus) _schema();
      widget.onChanged?.call(_seen);
    }
    setState(() {}); // the cursor may have moved
  }

  List<OqlSuggestion> get _suggestions {
    final at = _text.selection.baseOffset;
    if (!_focus.hasFocus || !_text.selection.isCollapsed || at < 0) {
      return const [];
    }
    final type = canonicalEventType(eventTypeOf(_text.text));
    return oqlSuggestions(
      _text.text,
      at,
      eventType: type,
      base: widget.schema.base,
      detail: widget.schema.detail[type],
    );
  }

  void _take(OqlSuggestion s) {
    final at = _text.selection.baseOffset;
    final from = oqlPlace(_text.text, at)?.from ?? at;
    _text.value = TextEditingValue(
      text: _text.text.replaceRange(from, at, s.insert),
      selection: TextSelection.collapsed(offset: from + s.insert.length),
    );
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: Listenable.merge([widget.validation, widget.schema]),
    builder: (context, _) {
      final l = L.of(context);
      final theme = Theme.of(context);
      final problems = widget.validation.diagnosticsFor(_text.text);
      final wrong = problems.any((p) => p.error);
      OutlineInputBorder? red(double width) => wrong
          ? OutlineInputBorder(
              borderSide: BorderSide(
                color: theme.colorScheme.error,
                width: width,
              ),
            )
          : null;
      final suggestions = _suggestions;
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TextField(
            key: widget.fieldKey,
            controller: _text,
            focusNode: _focus,
            minLines: widget.minLines,
            maxLines: widget.minLines * 4,
            // Enter inserts a newline rather than running: OQL wraps over
            // several lines.
            keyboardType: TextInputType.multiline,
            textInputAction: TextInputAction.newline,
            autocorrect: false,
            enableSuggestions: false,
            smartDashesType: SmartDashesType.disabled,
            smartQuotesType: SmartQuotesType.disabled,
            textCapitalization: TextCapitalization.none,
            maxLength: 8192,
            style: mono(theme.textTheme.bodyMedium),
            decoration: InputDecoration(
              labelText: widget.label,
              alignLabelWithHint: true,
              hintText: widget.hint,
              hintMaxLines: 3,
              counterText: '',
              border: const OutlineInputBorder(),
              enabledBorder: red(1),
              focusedBorder: red(2),
            ),
          ),
          if (suggestions.isNotEmpty)
            SizedBox(
              height: 48 * MediaQuery.textScalerOf(context).scale(1),
              child: ListView.separated(
                key: const Key('oql-suggestions'),
                scrollDirection: Axis.horizontal,
                itemCount: suggestions.length,
                separatorBuilder: (_, _) => const SizedBox(width: 6),
                itemBuilder: (context, i) => Center(
                  child: ActionChip(
                    key: Key('oql-suggest-${suggestions[i].label}'),
                    label: Text(suggestions[i].label),
                    tooltip: suggestions[i].detail.isEmpty
                        ? null
                        : suggestions[i].detail,
                    onPressed: () => _take(suggestions[i]),
                  ),
                ),
              ),
            ),
          if (problems.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 6),
              child: Column(
                key: const Key('query-problems'),
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(l.queryProblems, style: mutedText(context)),
                  for (final p in problems)
                    Text(
                      '${p.error ? l.queryError : l.queryWarning}: '
                      '${l.queryProblem(p.diagnostic.line, p.diagnostic.column, p.diagnostic.message)}',
                      style: theme.textTheme.bodySmall?.copyWith(
                        color: p.error
                            ? theme.colorScheme.error
                            : theme.colorScheme.tertiary,
                      ),
                    ),
                ],
              ),
            ),
        ],
      );
    },
  );
}
