// The question "is it really you" that a sensitive change asks on a phone, and
// what is said where it cannot be asked.
import 'dart:async';

import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../session.dart';
import '../step_up.dart';
import 'failure_text.dart';
import 'form_parts.dart';

/// Asks for the password, and for a code when the account has a second factor.
/// True once the server has accepted them.
Future<bool> askStepUp(BuildContext context, SessionController session) async {
  final ok = await showModalBottomSheet<bool>(
    context: context,
    isScrollControlled: true,
    useSafeArea: true,
    showDragHandle: true,
    builder: (_) => _StepUpSheet(session: session),
  );
  return ok ?? false;
}

class _StepUpSheet extends StatefulWidget {
  const _StepUpSheet({required this.session});

  final SessionController session;

  @override
  State<_StepUpSheet> createState() => _StepUpSheetState();
}

class _StepUpSheetState extends State<_StepUpSheet> {
  final _password = TextEditingController();
  final _code = TextEditingController();
  late bool _asksCode = widget.session.me?.twoFactor?.enabled ?? false;
  late final bool _once = widget.session.client?.confirmingOnce ?? false;
  bool _busy = false;
  SessionFailure? _failure;

  @override
  void dispose() {
    _password.dispose();
    _code.dispose();
    super.dispose();
  }

  bool get _ready =>
      !_busy &&
      _password.text.isNotEmpty &&
      (!_asksCode || _code.text.trim().isNotEmpty);

  Future<void> _confirm() async {
    if (!_ready) return;
    setState(() {
      _busy = true;
      _failure = null;
    });
    final failure = await confirmStepUp(
      widget.session,
      password: _password.text,
      code: _asksCode ? _code.text.trim() : '',
    );
    if (!mounted) return;
    if (failure == null) {
      Navigator.of(context).pop(true);
      return;
    }
    setState(() {
      _busy = false;
      // The second factor was set up since this phone signed in.
      if (failure.kind == 'stepUpNeedsCode') _asksCode = true;
      _failure = failure;
      if (failure.kind == 'stepUpWrongPassword') _password.clear();
      _code.clear();
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final text = Theme.of(context).textTheme;
    // Signed in with single sign-on: there is no password to ask for.
    if (stepUpOffer(widget.session.me) == StepUpOffer.noPassword) {
      return SheetBody(
        children: [
          Text(l.stepUpNoPassword, key: const Key('step-up-no-password')),
          const SizedBox(height: 16),
          Align(
            alignment: Alignment.centerLeft,
            child: FilledButton(
              key: const Key('step-up-close'),
              onPressed: () => Navigator.of(context).pop(false),
              child: Text(l.close),
            ),
          ),
        ],
      );
    }
    return SheetBody(
      children: [
        Text(
          _once ? l.stepUpOnceTitle : l.stepUpTitle,
          style: text.titleMedium,
        ),
        const SizedBox(height: 4),
        Text(
          _once ? l.stepUpOnceBody : l.stepUpBody,
          style: mutedText(context),
        ),
        const SizedBox(height: 16),
        SecretField(
          key: const Key('step-up-password'),
          controller: _password,
          label: l.securityCurrentPassword,
          autofocus: true,
          autofillHint: AutofillHints.password,
          onChanged: (_) => setState(() {}),
          onSubmitted: _asksCode ? null : (_) => _confirm(),
        ),
        if (_asksCode) ...[
          const SizedBox(height: 12),
          LabelledField(
            key: const Key('step-up-code'),
            controller: _code,
            label: l.blockingCode,
            helper: l.stepUpCodeHint,
            plain: true,
            autofillHint: AutofillHints.oneTimeCode,
            onChanged: (_) => setState(() {}),
            onSubmitted: (_) => _confirm(),
          ),
        ],
        FailureBanner(
          key: const Key('step-up-failure'),
          failure: _failure,
          baseUrl: widget.session.baseUrl ?? '',
        ),
        const SizedBox(height: 16),
        FormButtons(
          actionKey: const Key('step-up-confirm'),
          action: l.stepUpConfirm,
          busy: _busy,
          onAction: _ready ? _confirm : null,
          onCancel: () => Navigator.of(context).pop(false),
        ),
      ],
    );
  }
}

/// Why this phone cannot make sensitive changes, or nothing when it can.
class StepUpNote extends StatelessWidget {
  const StepUpNote({super.key, required this.session});

  final SessionController session;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final text = switch (stepUpOffer(session.me)) {
      StepUpOffer.offered => null,
      StepUpOffer.olderServer => l.stepUpOlderServer,
      StepUpOffer.noPassword => l.stepUpNoPassword,
    };
    if (text == null) return const SizedBox.shrink();
    return Padding(
      key: const Key('step-up-note'),
      padding: const EdgeInsets.only(bottom: 12),
      child: NoteBox(text: text),
    );
  }
}

/// Whether this phone may be offered sensitive changes at all.
bool canStepUp(SessionController session) =>
    stepUpOffer(session.me) == StepUpOffer.offered;

/// Says while this device is trusted with sensitive changes, and ends it for
/// somebody who hands the phone on.
class StepUpStatus extends StatefulWidget {
  const StepUpStatus({super.key, required this.session});

  final SessionController session;

  @override
  State<StepUpStatus> createState() => _StepUpStatusState();
}

class _StepUpStatusState extends State<StepUpStatus> with Changes {
  Timer? _end;

  @override
  void initState() {
    super.initState();
    widget.session.addListener(_follow);
    _follow();
  }

  @override
  void dispose() {
    _end?.cancel();
    widget.session.removeListener(_follow);
    super.dispose();
  }

  void _follow() {
    _end?.cancel();
    final now = DateTime.now();
    final until = elevatedUntil(widget.session.me, now);
    if (until != null) {
      _end = Timer(until.difference(now), () {
        if (mounted) setState(() {});
      });
    }
    if (mounted) setState(() {});
  }

  Future<void> _close() async {
    setState(() => busy = true);
    final failed = await endStepUp(widget.session);
    if (!mounted) return;
    setState(() {
      busy = false;
      failure = failed;
    });
  }

  @override
  Widget build(BuildContext context) {
    final until = elevatedUntil(widget.session.me, DateTime.now());
    if (until == null) return const SizedBox.shrink();
    final l = L.of(context);
    final time = TimeOfDay.fromDateTime(until.toLocal()).format(context);
    return Card(
      key: const Key('step-up-active'),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 4),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(l.stepUpActive(time)),
            ChangeFailure(failure: failure, session: widget.session),
            TextButton(
              key: const Key('step-up-end'),
              onPressed: busy ? null : _close,
              child: Text(l.stepUpEnd),
            ),
          ],
        ),
      ),
    );
  }
}
