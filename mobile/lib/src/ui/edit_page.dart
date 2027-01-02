// The form of one thing that can be created, edited and deleted: its page with
// the button that saves it always in view, the question before leaving with
// changes, and the fields that keep their own text.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../durations.dart';
import '../session.dart';
import '../step_up.dart';
import 'failure_text.dart';
import 'form_parts.dart';
import 'pick_sheet.dart';

/// A page with a form in it, which does not lose what was typed by accident.
class EditPage extends StatelessWidget {
  const EditPage({
    super.key,
    required this.title,
    required this.dirty,
    required this.busy,
    required this.failure,
    required this.baseUrl,
    required this.action,
    required this.onSave,
    required this.children,
    this.problem,
    this.more = const [],
    this.actions,
  });

  final String title;

  /// Whether something was changed and not saved.
  final bool dirty;
  final bool busy;
  final SessionFailure? failure;
  final String baseUrl;
  final String action;
  final VoidCallback? onSave;
  final List<Widget> children;

  /// Said beside the button, such as that a field needs attention.
  final String? problem;

  /// Buttons beside the one that saves.
  final List<Widget> more;
  final List<Widget>? actions;

  @override
  Widget build(BuildContext context) => PopScope<Object?>(
    canPop: !dirty,
    onPopInvokedWithResult: (popped, _) async {
      if (popped) return;
      final navigator = Navigator.of(context);
      if (await _askDiscard(context)) navigator.pop();
    },
    child: Scaffold(
      appBar: AppBar(
        title: Text(title, overflow: TextOverflow.ellipsis),
        actions: actions,
      ),
      // Not a lazy list: a field that scrolled away would lose its focus, and
      // one with an error could not be scrolled to.
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(16, 14, 16, 24),
        keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
        child: SafeArea(
          top: false,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final c in children) ...[c, const SizedBox(height: 14)],
            ],
          ),
        ),
      ),
      bottomNavigationBar: Material(
        elevation: 8,
        child: SafeArea(
          top: false,
          child: Padding(
            padding: const EdgeInsets.fromLTRB(16, 8, 16, 8),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (problem != null)
                  Text(
                    problem!,
                    key: const Key('edit-problem'),
                    style: TextStyle(
                      color: Theme.of(context).colorScheme.error,
                    ),
                  )
                else if (dirty)
                  Text(
                    L.of(context).settingsUnsaved,
                    key: const Key('edit-unsaved'),
                  ),
                FailureBanner(failure: failure, baseUrl: baseUrl),
                const SizedBox(height: 4),
                FormButtons(
                  actionKey: const Key('edit-save'),
                  action: action,
                  busy: busy,
                  onAction: onSave,
                  between: more,
                ),
              ],
            ),
          ),
        ),
      ),
    ),
  );
}

Future<bool> _askDiscard(BuildContext context) async {
  final l = L.of(context);
  final leave = await showDialog<bool>(
    context: context,
    builder: (context) => AlertDialog(
      title: Text(l.editDiscardTitle),
      content: Text(l.editDiscardBody),
      actions: [
        TextButton(
          key: const Key('edit-keep'),
          onPressed: () => Navigator.of(context).pop(false),
          child: Text(l.editDiscardKeep),
        ),
        TextButton(
          key: const Key('edit-discard'),
          onPressed: () => Navigator.of(context).pop(true),
          child: Text(l.editDiscardLeave),
        ),
      ],
    ),
  );
  return leave ?? false;
}

/// The first field below [context] that says what is wrong with it, brought
/// into view: on a phone it can be three screens away from the button.
void showFirstError(BuildContext context) =>
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!context.mounted) return;
      Element? found;
      void visit(Element e) {
        if (found != null) return;
        final w = e.widget;
        if (w is ErrorText ||
            w is InputDecorator && w.decoration.errorText != null) {
          found = e;
        } else {
          e.visitChildren(visit);
        }
      }

      context.visitChildElements(visit);
      if (found case final e?) {
        Scrollable.ensureVisible(
          e,
          alignment: 0.2,
          duration: const Duration(milliseconds: 250),
        );
      }
    });

/// What is wrong with something that is not a text field.
class ErrorText extends StatelessWidget {
  const ErrorText(this.text, {super.key});

  final String text;

  @override
  Widget build(BuildContext context) => Text(
    text,
    style: Theme.of(
      context,
    ).textTheme.bodySmall?.copyWith(color: Theme.of(context).colorScheme.error),
  );
}

/// A text field that keeps its own controller: the form holds only the value,
/// and a value the form changes itself shows up here.
class ValueField extends StatefulWidget {
  const ValueField({
    super.key,
    required this.value,
    required this.onChanged,
    required this.label,
    this.helper,
    this.hint,
    this.error,
    this.plain = true,
    this.code = false,
    this.lines = 1,
    this.maxLength,
    this.keyboard,
    this.enabled = true,
    this.suggestions,
  });

  final String value;
  final ValueChanged<String> onChanged;
  final String label;
  final String? helper;
  final String? hint;
  final String? error;
  final bool plain;
  final bool code;
  final int lines;
  final int? maxLength;
  final TextInputType? keyboard;
  final bool enabled;

  /// What can be picked instead of typed. Asked for when the list is opened.
  final Future<List<String>> Function()? suggestions;

  @override
  State<ValueField> createState() => _ValueFieldState();
}

class _ValueFieldState extends State<ValueField> {
  late final _text = TextEditingController(text: widget.value);
  bool _loading = false;

  @override
  void didUpdateWidget(ValueField old) {
    super.didUpdateWidget(old);
    if (widget.value != old.value && widget.value != _text.text) {
      _text.text = widget.value;
    }
  }

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  Future<void> _pick() async {
    setState(() => _loading = true);
    final (options, failure) = await attempt(widget.suggestions!);
    if (!mounted) return;
    setState(() => _loading = false);
    if (failure != null) {
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(failureText(context, failure, baseUrl: '')!)),
      );
      return;
    }
    final picked = await pickOne(
      context,
      title: widget.label,
      options: options!,
    );
    if (picked == null || !mounted) return;
    _text.text = picked;
    widget.onChanged(picked);
  }

  @override
  Widget build(BuildContext context) => LabelledField(
    controller: _text,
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
    suffix: widget.suggestions == null
        ? null
        : IconButton(
            tooltip: L.of(context).editPickFromList,
            onPressed: _loading || !widget.enabled ? null : _pick,
            icon: _loading
                ? const SizedBox(
                    width: 18,
                    height: 18,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Icon(Icons.manage_search),
          ),
  );
}

const numberKeyboard = TextInputType.numberWithOptions(decimal: true);

/// A duration as a number and its unit.
class DurationField extends StatefulWidget {
  const DurationField({
    super.key,
    required this.label,
    required this.seconds,
    required this.onChanged,
    this.helper,
    this.error,
  });

  final String label;
  final int seconds;

  /// Gets -1 for something that is not a number, which no field accepts.
  final ValueChanged<int> onChanged;
  final String? helper;
  final String? error;

  @override
  State<DurationField> createState() => _DurationFieldState();
}

class _DurationFieldState extends State<DurationField> {
  late String _unit;
  late String _value;

  void _read() {
    final (value, unit) = splitDuration(widget.seconds);
    _value = '$value';
    _unit = unit;
  }

  @override
  void initState() {
    super.initState();
    _read();
  }

  @override
  void didUpdateWidget(DurationField old) {
    super.didUpdateWidget(old);
    if (widget.seconds != (joinDuration(_value, _unit) ?? -1)) _read();
  }

  void _changed(VoidCallback change) {
    setState(change);
    widget.onChanged(joinDuration(_value, _unit) ?? -1);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Expanded(
          flex: 3,
          child: ValueField(
            value: _value,
            label: widget.label,
            helper: widget.helper,
            error: widget.error,
            keyboard: numberKeyboard,
            onChanged: (v) => _changed(() => _value = v),
          ),
        ),
        const SizedBox(width: 8),
        Expanded(
          flex: 2,
          child: ChoiceField<String>(
            label: l.editUnit,
            value: _unit,
            options: [
              ('s', l.ruleFormUnitsS),
              ('m', l.ruleFormUnitsM),
              ('h', l.ruleFormUnitsH),
              ('d', l.ruleFormUnitsD),
            ],
            onChanged: (u) => _changed(() => _unit = u),
          ),
        ),
      ],
    );
  }
}

/// Any number of a few, as chips under a label.
class ChipsField<T> extends StatelessWidget {
  const ChipsField({
    super.key,
    required this.label,
    required this.options,
    required this.selected,
    required this.onChanged,
    this.helper,
    this.error,
    this.id,
  });

  final String label;
  final List<(T, String)> options;
  final List<T> selected;
  final ValueChanged<List<T>> onChanged;
  final String? helper;
  final String? error;

  /// The start of each chip's key, for the tests.
  final String? id;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      Text(label, style: Theme.of(context).textTheme.titleSmall),
      if (helper != null)
        Padding(
          padding: const EdgeInsets.only(top: 2),
          child: Text(helper!, style: mutedText(context)),
        ),
      const SizedBox(height: 6),
      Wrap(
        spacing: 6,
        runSpacing: 4,
        children: [
          for (final (v, name) in options)
            FilterChip(
              key: id == null ? null : Key('$id-$v'),
              label: Text(name),
              selected: selected.contains(v),
              // In the order of the options, so that what is sent does not
              // depend on the order of the taps.
              // What this list does not know stays chosen.
              onSelected: (on) => onChanged([
                for (final s in selected)
                  if (!options.any((o) => o.$1 == s)) s,
                for (final (o, _) in options)
                  if (o == v ? on : selected.contains(o)) o,
              ]),
            ),
        ],
      ),
      if (error != null) ErrorText(error!),
    ],
  );
}

/// A switch with what it does under it.
class SwitchField extends StatelessWidget {
  const SwitchField({
    super.key,
    required this.label,
    required this.value,
    required this.onChanged,
    this.helper,
  });

  final String label;
  final bool value;
  final ValueChanged<bool>? onChanged;
  final String? helper;

  @override
  Widget build(BuildContext context) => SwitchListTile(
    contentPadding: EdgeInsets.zero,
    title: Text(label),
    subtitle: helper == null ? null : Text(helper!),
    value: value,
    onChanged: onChanged,
  );
}

/// A named part of a form.
class FormSection extends StatelessWidget {
  const FormSection({
    super.key,
    required this.title,
    required this.children,
    this.helper,
  });

  final String title;
  final String? helper;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      const SizedBox(height: 4),
      Text(title, style: Theme.of(context).textTheme.titleMedium),
      if (helper != null) Text(helper!, style: mutedText(context)),
      const SizedBox(height: 12),
      for (final (i, c) in children.indexed) ...[
        if (i > 0) const SizedBox(height: 14),
        c,
      ],
    ],
  );
}

/// Asks, and then deletes: what went wrong is said in the same dialog. True
/// when it is gone.
Future<bool> confirmDelete(
  BuildContext context, {
  required String title,
  required String body,
  required String action,
  required String baseUrl,
  required Future<void> Function() remove,
}) async =>
    await showDialog<bool>(
      context: context,
      builder: (_) => _ConfirmDialog(
        title: title,
        body: body,
        action: action,
        baseUrl: baseUrl,
        change: remove,
      ),
    ) ??
    false;

class _ConfirmDialog extends StatefulWidget {
  const _ConfirmDialog({
    required this.title,
    required this.body,
    required this.action,
    required this.baseUrl,
    required this.change,
  });

  final String title;
  final String body;
  final String action;
  final String baseUrl;
  final Future<void> Function() change;

  @override
  State<_ConfirmDialog> createState() => _ConfirmDialogState();
}

class _ConfirmDialogState extends State<_ConfirmDialog>
    with Changes<_ConfirmDialog> {
  Future<void> _run() async {
    final done = await run(widget.change);
    if (!mounted) return;
    // Somebody else was faster, which is what was asked for.
    if (done != null || failure?.kind == 'detailGone') {
      Navigator.of(context).pop(true);
    }
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    scrollable: true,
    title: Text(widget.title),
    content: Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(widget.body),
        FailureBanner(failure: failure, baseUrl: widget.baseUrl),
      ],
    ),
    actions: [
      TextButton(
        onPressed: busy ? null : () => Navigator.of(context).pop(false),
        child: Text(L.of(context).cancel),
      ),
      FilledButton(
        key: const Key('delete-confirm'),
        style: FilledButton.styleFrom(
          backgroundColor: Theme.of(context).colorScheme.error,
          foregroundColor: Theme.of(context).colorScheme.onError,
        ),
        onPressed: busy ? null : _run,
        child: Text(widget.action),
      ),
    ],
  );
}

/// What can be done with one record, behind the three dots.
class RecordMenu extends StatelessWidget {
  const RecordMenu({super.key, required this.items});

  /// The key of an entry, its text and what it does.
  final List<(String, String, VoidCallback)> items;

  @override
  Widget build(BuildContext context) => PopupMenuButton<VoidCallback>(
    key: const Key('record-menu'),
    onSelected: (run) => run(),
    itemBuilder: (context) => [
      for (final (key, text, run) in items)
        PopupMenuItem(key: Key('record-$key'), value: run, child: Text(text)),
    ],
  );
}

/// The button above a list that adds to it.
class NewButton extends StatelessWidget {
  const NewButton({super.key, required this.label, required this.onPressed});

  final String label;
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) => Align(
    alignment: Alignment.centerLeft,
    child: FilledButton.tonalIcon(
      onPressed: onPressed,
      icon: const Icon(Icons.add, size: 18),
      label: Text(label),
    ),
  );
}
