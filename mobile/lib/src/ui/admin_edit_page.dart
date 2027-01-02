// A page that edits something the server keeps: what was changed and not saved
// yet is announced below the form, and leaving with it asks first.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../session.dart';
import 'form_parts.dart';
import 'failure_text.dart';

/// A moment as the phone writes dates, in its own time zone.
String dateTimeText(BuildContext context, DateTime at) {
  final m = MaterialLocalizations.of(context);
  final local = at.toLocal();
  return '${m.formatMediumDate(local)} '
      '${m.formatTimeOfDay(TimeOfDay.fromDateTime(local), alwaysUse24HourFormat: MediaQuery.alwaysUse24HourFormatOf(context))}';
}

/// Asks before something that cannot simply be taken back.
Future<bool> confirmAction(
  BuildContext context, {
  required String title,
  required String body,
  required String action,
  String? cancel,
}) async {
  final scheme = Theme.of(context).colorScheme;
  final ok = await showDialog<bool>(
    context: context,
    builder: (context) => AlertDialog(
      title: Text(title),
      content: SingleChildScrollView(child: Text(body)),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(false),
          child: Text(cancel ?? L.of(context).cancel),
        ),
        FilledButton(
          key: const Key('confirm-action'),
          style: FilledButton.styleFrom(
            backgroundColor: scheme.error,
            foregroundColor: scheme.onError,
          ),
          onPressed: () => Navigator.of(context).pop(true),
          child: Text(action),
        ),
      ],
    ),
  );
  return ok ?? false;
}

/// Keeps somebody from leaving with [unsaved] changes by accident.
class LeaveGuard extends StatelessWidget {
  const LeaveGuard({
    super.key,
    required this.unsaved,
    required this.child,
    this.body,
  });

  final bool unsaved;

  /// What is lost, when it is more than the changes.
  final String? body;
  final Widget child;

  @override
  Widget build(BuildContext context) => PopScope<Object?>(
    canPop: !unsaved,
    onPopInvokedWithResult: (left, _) async {
      if (left) return;
      final l = L.of(context);
      final navigator = Navigator.of(context);
      if (await confirmAction(
        context,
        title: l.editLeaveTitle,
        body: body ?? l.editLeaveBody,
        action: l.editLeaveDiscard,
        cancel: l.editLeaveStay,
      )) {
        navigator.pop();
      }
    },
    child: child,
  );
}

class AdminEditPage extends StatelessWidget {
  const AdminEditPage({
    super.key,
    required this.title,
    required this.session,
    required this.children,
    required this.changed,
    required this.saveLabel,
    required this.onSave,
    required this.busy,
    required this.failure,
    this.destructive = false,
    this.alwaysSave = false,
  });

  final String title;
  final SessionController session;
  final List<Widget> children;

  /// Something was changed and not saved yet.
  final bool changed;
  final String saveLabel;

  /// Null while the form cannot be saved as it stands.
  final VoidCallback? onSave;
  final bool busy;
  final bool destructive;

  /// Saving means something without a change too.
  final bool alwaysSave;
  final SessionFailure? failure;

  @override
  Widget build(BuildContext context) => LeaveGuard(
    unsaved: changed,
    child: Scaffold(
      appBar: AppBar(title: Text(title, overflow: TextOverflow.ellipsis)),
      // Not a lazy list: a field that scrolled away would be thrown out, and
      // the focus with it.
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(16, 12, 16, 32),
        keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final c in children) ...[c, const SizedBox(height: 14)],
          ],
        ),
      ),
      bottomNavigationBar: !changed && !alwaysSave
          ? null
          : Material(
              elevation: 8,
              child: SafeArea(
                top: false,
                child: Padding(
                  // Above the keyboard, which the bar does not do by itself.
                  padding: EdgeInsets.fromLTRB(
                    16,
                    8,
                    16,
                    MediaQuery.viewInsetsOf(context).bottom + 8,
                  ),
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      FailureBanner(
                        failure: failure,
                        baseUrl: session.baseUrl ?? '',
                      ),
                      if (changed)
                        Padding(
                          padding: const EdgeInsets.only(bottom: 8),
                          child: Text(
                            L.of(context).settingsUnsaved,
                            key: const Key('edit-unsaved'),
                          ),
                        ),
                      FormButtons(
                        actionKey: const Key('edit-save'),
                        action: saveLabel,
                        destructive: destructive,
                        busy: busy,
                        onAction: onSave,
                      ),
                    ],
                  ),
                ),
              ),
            ),
    ),
  );
}

/// A value that is picked rather than typed: a time of day, a moment.
class PickedField extends StatelessWidget {
  const PickedField({
    super.key,
    required this.label,
    required this.value,
    required this.onTap,
    this.helper,
    this.icon = Icons.schedule,
    this.onClear,
  });

  final String label;
  final String value;
  final String? helper;
  final IconData icon;

  /// Null where it cannot be changed.
  final VoidCallback? onTap;

  /// Takes the value away, where there may be none.
  final VoidCallback? onClear;

  @override
  Widget build(BuildContext context) => Semantics(
    button: onTap != null,
    child: InkWell(
      borderRadius: BorderRadius.circular(4),
      onTap: onTap,
      child: InputDecorator(
        decoration: InputDecoration(
          labelText: label,
          helperText: helper,
          helperMaxLines: 6,
          enabled: onTap != null,
          border: const OutlineInputBorder(),
          suffixIcon: onClear == null
              ? Icon(icon)
              : IconButton(
                  tooltip: L.of(context).incidentsClear,
                  onPressed: onClear,
                  icon: const Icon(Icons.clear),
                ),
        ),
        child: Text(value),
      ),
    ),
  );
}

/// Asks for a day and then for a time. Null when either was not given.
Future<DateTime?> pickMoment(
  BuildContext context,
  DateTime current, {
  DateTime? first,
  DateTime? last,
}) async {
  final date = await showDatePicker(
    context: context,
    initialDate: current,
    firstDate: first ?? DateTime(2000),
    lastDate: last ?? DateTime(2100),
  );
  if (date == null || !context.mounted) return null;
  final time = await showTimePicker(
    context: context,
    initialTime: TimeOfDay.fromDateTime(current),
  );
  if (time == null) return null;
  return DateTime(date.year, date.month, date.day, time.hour, time.minute);
}
