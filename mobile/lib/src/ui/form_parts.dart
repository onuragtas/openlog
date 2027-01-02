// The parts that the setup forms share: fields that say what belongs in them,
// secrets that go in and never come out, and a result that is shown once.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../secrets.dart';
import '../session.dart';
import '../step_up.dart';
import 'failure_text.dart';
import 'theme.dart';

TextStyle? mutedText(BuildContext context) => Theme.of(context)
    .textTheme
    .bodySmall
    ?.copyWith(color: Theme.of(context).colorScheme.onSurfaceVariant);

/// The content of a bottom sheet that stays above the keyboard.
class SheetBody extends StatelessWidget {
  const SheetBody({super.key, required this.children});

  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Padding(
    padding: EdgeInsets.fromLTRB(
      16,
      0,
      16,
      MediaQuery.viewInsetsOf(context).bottom + 16,
    ),
    child: SingleChildScrollView(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: children,
      ),
    ),
  );
}

class NoteBox extends StatelessWidget {
  const NoteBox({super.key, required this.text, this.warning = false});

  final String text;
  final bool warning;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Container(
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        border: Border.all(
          color: warning ? scheme.error : scheme.outlineVariant,
        ),
        borderRadius: BorderRadius.circular(8),
      ),
      child: Text(text),
    );
  }
}

/// A text field with its label and what belongs in it. [plain] is for names,
/// addresses and SQL, where a keyboard that corrects does harm.
class LabelledField extends StatelessWidget {
  const LabelledField({
    super.key,
    required this.controller,
    required this.label,
    this.helper,
    this.hint,
    this.error,
    this.plain = false,
    this.code = false,
    this.lines = 1,
    this.maxLength,
    this.keyboard,
    this.autofillHint,
    this.enabled = true,
    this.onChanged,
    this.onSubmitted,
    this.focusNode,
    this.suffix,
  });

  final TextEditingController controller;
  final String label;
  final String? helper;
  final String? hint;
  final String? error;
  final bool plain;

  /// In the font of code.
  final bool code;

  /// More than one makes it a field of several lines that grows.
  final int lines;
  final int? maxLength;
  final TextInputType? keyboard;
  final String? autofillHint;
  final bool enabled;
  final ValueChanged<String>? onChanged;
  final ValueChanged<String>? onSubmitted;
  final FocusNode? focusNode;

  /// A button at the end of the field, such as the one that opens a list.
  final Widget? suffix;

  @override
  Widget build(BuildContext context) => TextField(
    controller: controller,
    focusNode: focusNode,
    enabled: enabled,
    autocorrect: !plain,
    enableSuggestions: !plain,
    textCapitalization: plain
        ? TextCapitalization.none
        : TextCapitalization.sentences,
    smartDashesType: plain ? SmartDashesType.disabled : null,
    smartQuotesType: plain ? SmartQuotesType.disabled : null,
    minLines: lines > 1 ? lines : null,
    maxLines: lines > 1 ? lines * 3 : 1,
    maxLength: maxLength,
    keyboardType:
        keyboard ?? (lines > 1 ? TextInputType.multiline : TextInputType.text),
    autofillHints: autofillHint == null ? null : [autofillHint!],
    style: code ? mono(Theme.of(context).textTheme.bodyMedium) : null,
    onChanged: onChanged,
    onSubmitted: onSubmitted,
    decoration: InputDecoration(
      labelText: label,
      alignLabelWithHint: lines > 1,
      helperText: helper,
      helperMaxLines: 6,
      hintText: hint,
      errorText: error,
      errorMaxLines: 6,
      counterText: '',
      suffixIcon: suffix,
      border: const OutlineInputBorder(),
    ),
  );
}

/// A password, key or token. It is never filled in with what is stored, the
/// keyboard does not learn it, and the app is covered in the app switcher
/// while it is on the screen.
class SecretField extends StatefulWidget {
  const SecretField({
    super.key,
    required this.controller,
    required this.label,
    this.helper,
    this.hint,
    this.error,
    this.enabled = true,
    this.autofocus = false,
    this.autofillHint,
    this.onChanged,
    this.onSubmitted,
    this.lines = 1,
  });

  final TextEditingController controller;
  final String label;
  final String? helper;
  final String? hint;
  final String? error;

  /// More than one for a key of several lines. Such a field shows what is in
  /// it: a field that hides its text drops the line breaks.
  final int lines;
  final bool enabled;
  final bool autofocus;
  final String? autofillHint;
  final ValueChanged<String>? onChanged;
  final ValueChanged<String>? onSubmitted;

  @override
  State<SecretField> createState() => _SecretFieldState();
}

class _SecretFieldState extends State<SecretField> {
  @override
  void initState() {
    super.initState();
    secretShown();
  }

  @override
  void dispose() {
    secretHidden();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => TextField(
    controller: widget.controller,
    enabled: widget.enabled,
    autofocus: widget.autofocus,
    obscureText: widget.lines == 1,
    minLines: widget.lines == 1 ? null : widget.lines,
    maxLines: widget.lines == 1 ? 1 : widget.lines * 2,
    smartDashesType: SmartDashesType.disabled,
    smartQuotesType: SmartQuotesType.disabled,
    textCapitalization: TextCapitalization.none,
    autocorrect: false,
    enableSuggestions: false,
    enableIMEPersonalizedLearning: false,
    autofillHints: widget.autofillHint == null ? null : [widget.autofillHint!],
    onChanged: widget.onChanged,
    onSubmitted: widget.onSubmitted,
    decoration: InputDecoration(
      labelText: widget.label,
      helperText: widget.helper,
      helperMaxLines: 6,
      errorText: widget.error,
      errorMaxLines: 6,
      hintText: widget.hint,
      hintMaxLines: 2,
      floatingLabelBehavior: widget.hint == null
          ? null
          : FloatingLabelBehavior.always,
      border: const OutlineInputBorder(),
    ),
  );
}

/// A choice from a short list. A value the list does not know is kept and
/// shown, so that opening a form does not change it.
class ChoiceField<T> extends StatelessWidget {
  const ChoiceField({
    super.key,
    required this.label,
    required this.value,
    required this.options,
    required this.onChanged,
    this.helper,
    this.error,
    this.disabled = const {},
  });

  final String label;
  final T? value;
  final List<(T, String)> options;
  final Set<T> disabled;
  final String? helper;
  final String? error;
  final ValueChanged<T>? onChanged;

  @override
  Widget build(BuildContext context) => DropdownButtonFormField<T>(
    // A form that fills itself in from a template changes the value.
    key: ValueKey(value),
    initialValue: value,
    isExpanded: true,
    items: [
      for (final (v, name) in options)
        DropdownMenuItem(
          value: v,
          enabled: !disabled.contains(v),
          child: Text(
            name,
            overflow: TextOverflow.ellipsis,
            style: disabled.contains(v)
                ? TextStyle(color: Theme.of(context).disabledColor)
                : null,
          ),
        ),
      if (value case final v? when !options.any((o) => o.$1 == v))
        DropdownMenuItem(value: v, child: Text('$v')),
    ],
    onChanged: onChanged == null
        ? null
        : (v) {
            if (v != null) onChanged!(v);
          },
    decoration: InputDecoration(
      labelText: label,
      helperText: helper,
      helperMaxLines: 6,
      errorText: error,
      errorMaxLines: 6,
      border: const OutlineInputBorder(),
    ),
  );
}

/// A time of day, HH:MM, picked on the system's clock.
class ClockField extends StatelessWidget {
  const ClockField({
    super.key,
    required this.label,
    required this.value,
    required this.onChanged,
    this.helper,
  });

  final String label;
  final String value;
  final String? helper;
  final ValueChanged<String> onChanged;

  Future<void> _pick(BuildContext context) async {
    final parts = value.split(':');
    final picked = await showTimePicker(
      context: context,
      initialTime: TimeOfDay(
        hour: (int.tryParse(parts.first) ?? 0) % 24,
        minute: (int.tryParse(parts.last) ?? 0) % 60,
      ),
      // What is sent is a time of 24 hours, so that is what is picked.
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(context).copyWith(alwaysUse24HourFormat: true),
        child: child!,
      ),
    );
    if (picked == null) return;
    String two(int v) => v.toString().padLeft(2, '0');
    onChanged('${two(picked.hour)}:${two(picked.minute)}');
  }

  @override
  Widget build(BuildContext context) => Semantics(
    button: true,
    child: InkWell(
      onTap: () => _pick(context),
      child: InputDecorator(
        decoration: InputDecoration(
          labelText: label,
          helperText: helper,
          helperMaxLines: 3,
          suffixIcon: const Icon(Icons.schedule, size: 20),
          border: const OutlineInputBorder(),
        ),
        child: Text(value),
      ),
    ),
  );
}

/// The two buttons under a form, which wrap rather than squeeze.
class FormButtons extends StatelessWidget {
  const FormButtons({
    super.key,
    required this.action,
    required this.onAction,
    this.actionKey,
    this.busy = false,
    this.destructive = false,
    this.onCancel,
    this.between = const [],
  });

  final String action;
  final Key? actionKey;
  final bool busy;
  final bool destructive;
  final VoidCallback? onAction;
  final VoidCallback? onCancel;
  final List<Widget> between;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Wrap(
      spacing: 8,
      runSpacing: 8,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        FilledButton(
          key: actionKey,
          style: destructive
              ? FilledButton.styleFrom(
                  backgroundColor: scheme.error,
                  foregroundColor: scheme.onError,
                )
              : null,
          onPressed: busy ? null : onAction,
          child: busy
              ? const SizedBox(
                  width: 18,
                  height: 18,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              : Text(action),
        ),
        ...between,
        if (onCancel != null)
          TextButton(
            onPressed: busy ? null : onCancel,
            child: Text(L.of(context).cancel),
          ),
      ],
    );
  }
}

/// Something the server says once: a command with a code in it, the secret
/// address of a list. It can be copied as a secret, and shared on purpose.
class OnceBox extends StatefulWidget {
  const OnceBox({
    super.key,
    required this.text,
    this.intro = '',
    this.after = '',
    this.share = false,
    this.onClose,
  });

  final String intro;
  final String text;
  final String after;
  final bool share;
  final VoidCallback? onClose;

  @override
  State<OnceBox> createState() => _OnceBoxState();
}

class _OnceBoxState extends State<OnceBox> {
  @override
  void initState() {
    super.initState();
    secretShown();
  }

  @override
  void dispose() {
    secretHidden();
    super.dispose();
  }

  Future<void> _copy() async {
    final messenger = ScaffoldMessenger.of(context);
    final copied = L.of(context).copied;
    await copySecret(widget.text);
    messenger.showSnackBar(SnackBar(content: Text(copied)));
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    return Container(
      margin: const EdgeInsets.symmetric(vertical: 8),
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        border: Border.all(color: theme.colorScheme.primary),
        borderRadius: BorderRadius.circular(8),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (widget.intro.isNotEmpty) ...[
            Text(widget.intro),
            const SizedBox(height: 8),
          ],
          SelectableText(
            widget.text,
            key: const Key('once-text'),
            style: mono(theme.textTheme.bodySmall),
          ),
          if (widget.after.isNotEmpty) ...[
            const SizedBox(height: 8),
            Text(widget.after, style: mutedText(context)),
          ],
          const SizedBox(height: 4),
          Wrap(
            spacing: 4,
            children: [
              TextButton.icon(
                key: const Key('once-copy'),
                onPressed: _copy,
                icon: const Icon(Icons.copy, size: 18),
                label: Text(l.copy),
              ),
              if (widget.share)
                TextButton.icon(
                  key: const Key('once-share'),
                  onPressed: () => shareText(widget.text),
                  icon: const Icon(Icons.ios_share, size: 18),
                  label: Text(l.share),
                ),
              if (widget.onClose != null)
                TextButton(
                  key: const Key('once-close'),
                  onPressed: widget.onClose,
                  child: Text(l.close),
                ),
            ],
          ),
        ],
      ),
    );
  }
}

/// A form or a page that sends changes: one at a time, with what went wrong.
mixin Changes<W extends StatefulWidget> on State<W> {
  bool busy = false;
  SessionFailure? failure;

  /// Runs [change]. Null when it failed, or when this is gone by then.
  Future<(T,)?> run<T>(Future<T> Function() change) async {
    if (busy) return null;
    setState(() {
      busy = true;
      failure = null;
    });
    final (value, failed) = await attempt(change);
    if (!mounted) return null;
    setState(() {
      busy = false;
      failure = failed;
    });
    return failed == null ? (value as T,) : null;
  }
}

/// A page with a form in it.
class FormPage extends StatelessWidget {
  const FormPage({
    super.key,
    required this.title,
    required this.children,
    this.failure,
    this.baseUrl = '',
  });

  final String title;
  final List<Widget> children;
  final SessionFailure? failure;
  final String baseUrl;

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: Text(title, overflow: TextOverflow.ellipsis)),
    // Not a lazy list: a field that scrolled away would be thrown out, and the
    // focus with it.
    body: SingleChildScrollView(
      padding: const EdgeInsets.fromLTRB(16, 12, 16, 32),
      keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
      child: SafeArea(
        top: false,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final c in children) ...[c, const SizedBox(height: 14)],
            FailureBanner(failure: failure, baseUrl: baseUrl),
          ],
        ),
      ),
    ),
  );
}

/// Asks before somebody leaves a form in which something [changed].
class UnsavedGuard extends StatelessWidget {
  const UnsavedGuard({
    super.key,
    required this.changed,
    required this.child,
    this.body,
  });

  final bool changed;

  /// What is lost, when it is more than the changes.
  final String? body;
  final Widget child;

  Future<void> _ask(BuildContext context) async {
    final l = L.of(context);
    final navigator = Navigator.of(context);
    final leave = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: Text(l.unsavedLeaveTitle),
        content: Text(body ?? l.unsavedLeaveBody),
        actions: [
          TextButton(
            key: const Key('unsaved-stay'),
            onPressed: () => Navigator.of(context).pop(false),
            child: Text(l.unsavedStay),
          ),
          FilledButton(
            key: const Key('unsaved-leave'),
            onPressed: () => Navigator.of(context).pop(true),
            child: Text(l.unsavedLeave),
          ),
        ],
      ),
    );
    if (leave ?? false) navigator.pop();
  }

  @override
  Widget build(BuildContext context) => PopScope(
    canPop: !changed,
    onPopInvokedWithResult: (popped, _) {
      if (!popped) _ask(context);
    },
    child: child,
  );
}

/// What went wrong with a change, for a page that is not a [FormPage].
class ChangeFailure extends StatelessWidget {
  const ChangeFailure({
    super.key,
    required this.failure,
    required this.session,
  });

  final SessionFailure? failure;
  final SessionController session;

  @override
  Widget build(BuildContext context) =>
      FailureBanner(failure: failure, baseUrl: session.baseUrl ?? '');
}

/// Covers the app in the app switcher while [child] is on the screen, for a
/// field that may hold a secret beside other things.
class SecretShown extends StatefulWidget {
  const SecretShown({super.key, required this.child});

  final Widget child;

  @override
  State<SecretShown> createState() => _SecretShownState();
}

class _SecretShownState extends State<SecretShown> {
  @override
  void initState() {
    super.initState();
    secretShown();
  }

  @override
  void dispose() {
    secretHidden();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => widget.child;
}
