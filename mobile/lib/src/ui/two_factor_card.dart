// The signed-in person's own second factor: setting it up, turning it off, and
// new recovery codes (D-169, D-198). The server asks for the password, and for
// a code while there is one, every time; the client puts that question.
import 'dart:async';

import 'package:flutter/material.dart';
import 'package:qr/qr.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../host_identity.dart' show groupFingerprint;
import '../secrets.dart';
import '../session.dart';
import 'form_parts.dart';
import 'security_labels.dart';
import 'severity.dart';
import 'step_up_sheet.dart';
import 'theme.dart';

class TwoFactorCard extends StatefulWidget {
  const TwoFactorCard({super.key, required this.session, this.onChanged});

  final SessionController session;

  /// Called after it was turned on or off.
  final VoidCallback? onChanged;

  @override
  State<TwoFactorCard> createState() => _TwoFactorCardState();
}

class _TwoFactorCardState extends State<TwoFactorCard>
    with Changes<TwoFactorCard> {
  Future<void> _reload() async {
    await widget.session.reloadMe();
    widget.onChanged?.call();
  }

  Future<void> _setUp() async {
    final client = widget.session.client;
    if (client == null) return;
    final setup = await run(client.startTwoFactor);
    if (setup == null || !mounted) return;
    final on = await Navigator.of(context).push(
      MaterialPageRoute<bool>(
        builder: (_) =>
            TwoFactorSetupScreen(session: widget.session, setup: setup.$1),
      ),
    );
    if (on ?? false) await _reload();
  }

  Future<void> _turnOff() async {
    final l = L.of(context);
    if (!await confirmSecurity(
      context,
      title: '${l.twoFactorTitle}: ${l.twoFactorTurnOff}?',
      body: l.twoFactorTurnOffBody,
      action: l.twoFactorTurnOff,
    )) {
      return;
    }
    final client = widget.session.client;
    if (client == null) return;
    if (await run<void>(client.disableTwoFactor) != null) await _reload();
  }

  Future<void> _newCodes() async {
    final l = L.of(context);
    if (!await confirmSecurity(
      context,
      title: '${l.twoFactorNewCodes}?',
      body: l.twoFactorNewCodesBody,
      action: l.twoFactorNewCodes,
    )) {
      return;
    }
    final client = widget.session.client;
    if (client == null) return;
    final codes = await run(client.renewRecoveryCodes);
    if (codes == null || !mounted) return;
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => RecoveryCodesScreen(codes: codes.$1),
      ),
    );
    if (mounted) await _reload();
  }

  @override
  Widget build(BuildContext context) {
    final status = widget.session.me?.twoFactor;
    if (status == null) return const SizedBox.shrink();
    final l = L.of(context);
    final can = canStepUp(widget.session);
    final left = status.recoveryCodesLeft;
    return Card(
      key: const Key('two-factor-card'),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              l.twoFactorTitle,
              style: Theme.of(context).textTheme.titleSmall,
            ),
            const SizedBox(height: 4),
            Text(l.twoFactorDescription, style: mutedText(context)),
            const SizedBox(height: 10),
            if (status.enabled) ...[
              Wrap(
                spacing: 8,
                runSpacing: 4,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  Tag(label: l.twoFactorStateOn, level: SeverityLevel.good),
                  Text(
                    l.twoFactorCodesLeft(left),
                    style: left < 3
                        ? TextStyle(
                            color: severityTextColor(
                              context,
                              SeverityLevel.warning,
                            ),
                          )
                        : mutedText(context),
                  ),
                ],
              ),
              if (can)
                Wrap(
                  spacing: 8,
                  children: [
                    OutlinedButton(
                      key: const Key('two-factor-new-codes'),
                      onPressed: busy ? null : _newCodes,
                      child: Text(l.twoFactorNewCodes),
                    ),
                    OutlinedButton(
                      key: const Key('two-factor-off'),
                      onPressed: busy ? null : _turnOff,
                      child: Text(l.twoFactorTurnOff),
                    ),
                  ],
                ),
            ] else if (!status.available)
              Text(l.twoFactorUnavailable, style: mutedText(context))
            else if (can)
              FilledButton(
                key: const Key('two-factor-set-up'),
                onPressed: busy ? null : _setUp,
                child: Text(l.twoFactorSetUp),
              ),
            ChangeFailure(failure: failure, session: widget.session),
          ],
        ),
      ),
    );
  }
}

/// The key as a picture and as text, and the first code that proves that the
/// app has it. Then the recovery codes, in the same place: whoever leaves
/// between the two would have a second factor and no way back in.
class TwoFactorSetupScreen extends StatefulWidget {
  const TwoFactorSetupScreen({
    super.key,
    required this.session,
    required this.setup,
  });

  final SessionController session;
  final TwoFactorSetup setup;

  @override
  State<TwoFactorSetupScreen> createState() => _TwoFactorSetupScreenState();
}

class _TwoFactorSetupScreenState extends State<TwoFactorSetupScreen>
    with Changes<TwoFactorSetupScreen> {
  final _code = TextEditingController();
  List<String>? _codes;

  @override
  void initState() {
    super.initState();
    secretShown();
  }

  @override
  void dispose() {
    secretHidden();
    _code.dispose();
    super.dispose();
  }

  bool get _ready => RegExp(r'^\d{6}$').hasMatch(_digits);
  String get _digits => _code.text.replaceAll(RegExp(r'\s'), '');

  Future<void> _confirm() async {
    final client = widget.session.client;
    if (!_ready || client == null) return;
    final codes = await run(() => client.confirmTwoFactor(_digits));
    if (codes != null) setState(() => _codes = codes.$1);
  }

  void _say(String text) =>
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));

  Future<void> _copy() async {
    final copied = L.of(context).copied;
    await copySecret(widget.setup.secret);
    if (mounted) _say(copied);
  }

  Future<void> _open() async {
    final none = L.of(context).twoFactorNoApp;
    var opened = false;
    try {
      opened = await launchUrl(
        Uri.parse(widget.setup.otpauthUri),
        mode: LaunchMode.externalApplication,
      );
    } catch (_) {
      // No app for it: the platform throws rather than answers.
    }
    if (!opened && mounted) _say(none);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    if (_codes case final codes?) {
      return RecoveryCodesScreen(
        codes: codes,
        onDone: () => Navigator.of(context).pop(true),
      );
    }
    return FormPage(
      title: l.twoFactorTitle,
      failure: failure,
      baseUrl: widget.session.baseUrl ?? '',
      children: [
        Text(l.twoFactorScan),
        Center(
          child: QrPicture(
            text: widget.setup.otpauthUri,
            label: l.twoFactorQrLabel,
          ),
        ),
        Align(
          alignment: Alignment.centerLeft,
          child: OutlinedButton.icon(
            key: const Key('two-factor-open-app'),
            onPressed: _open,
            icon: const Icon(Icons.open_in_new, size: 18),
            label: Text(l.twoFactorOpenApp),
          ),
        ),
        Text(l.twoFactorManual, style: mutedText(context)),
        Row(
          children: [
            Expanded(
              child: SelectableText(
                groupFingerprint(widget.setup.secret),
                key: const Key('two-factor-secret'),
                style: mono(Theme.of(context).textTheme.bodyMedium),
              ),
            ),
            IconButton(
              key: const Key('two-factor-copy'),
              tooltip: l.copy,
              onPressed: _copy,
              icon: const Icon(Icons.copy, size: 20),
            ),
          ],
        ),
        LabelledField(
          key: const Key('two-factor-code'),
          controller: _code,
          label: l.twoFactorCode,
          plain: true,
          keyboard: TextInputType.number,
          autofillHint: AutofillHints.oneTimeCode,
          onChanged: (_) => setState(() {}),
          onSubmitted: (_) => _confirm(),
        ),
        FormButtons(
          actionKey: const Key('two-factor-confirm'),
          action: l.twoFactorTurnOn,
          busy: busy,
          onAction: _ready ? _confirm : null,
          onCancel: () => Navigator.of(context).pop(false),
        ),
      ],
    );
  }
}

/// The recovery codes, which the server says once. Leaving asks first.
class RecoveryCodesScreen extends StatefulWidget {
  const RecoveryCodesScreen({super.key, required this.codes, this.onDone});

  final List<String> codes;
  final VoidCallback? onDone;

  @override
  State<RecoveryCodesScreen> createState() => _RecoveryCodesScreenState();
}

class _RecoveryCodesScreenState extends State<RecoveryCodesScreen> {
  bool _done = false;

  void _leave() {
    setState(() => _done = true);
    final done = widget.onDone ?? () => Navigator.of(context).pop();
    // After the frame in which leaving is allowed.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) done();
    });
  }

  Future<void> _ask() async {
    final l = L.of(context);
    if (await confirmSecurity(
          context,
          title: l.twoFactorRecoveryTitle,
          body: l.twoFactorCodesLeave,
          action: l.twoFactorSaved,
        ) &&
        mounted) {
      _leave();
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return PopScope(
      canPop: _done,
      onPopInvokedWithResult: (popped, _) {
        if (!popped) unawaited(_ask());
      },
      child: FormPage(
        title: l.twoFactorRecoveryTitle,
        children: [
          NoteBox(text: l.twoFactorRecoveryNote),
          OnceBox(
            key: const Key('recovery-codes'),
            text: widget.codes.join('\n'),
            share: true,
          ),
          FormButtons(
            actionKey: const Key('recovery-codes-saved'),
            action: l.twoFactorSaved,
            onAction: _leave,
          ),
        ],
      ),
    );
  }
}

/// A QR code drawn on the phone: what it says is never sent anywhere to be
/// turned into a picture. Dark on light whatever the theme, because some
/// scanners do not read it the other way round.
class QrPicture extends StatelessWidget {
  const QrPicture({super.key, required this.text, required this.label});

  final String text;
  final String label;

  @override
  Widget build(BuildContext context) => Semantics(
    label: label,
    image: true,
    child: Container(
      width: 220,
      height: 220,
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(8),
      ),
      child: CustomPaint(
        painter: _QrPainter(
          QrImage(
            QrCode(
              payload: QrPayload.fromString(text),
              errorCorrectLevel: QrErrorCorrectLevel.medium,
            ),
          ),
        ),
      ),
    ),
  );
}

class _QrPainter extends CustomPainter {
  const _QrPainter(this.image);

  final QrImage image;

  @override
  void paint(Canvas canvas, Size size) {
    final n = image.moduleCount;
    final side = size.shortestSide / n;
    final paint = Paint()
      ..color = Colors.black
      ..isAntiAlias = false;
    for (var y = 0; y < n; y++) {
      for (var x = 0; x < n; x++) {
        if (image.isDark(y, x)) {
          canvas.drawRect(Rect.fromLTWH(x * side, y * side, side, side), paint);
        }
      }
    }
  }

  @override
  bool shouldRepaint(_QrPainter old) => old.image != image;
}
