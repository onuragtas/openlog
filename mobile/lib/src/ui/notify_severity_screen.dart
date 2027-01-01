// How severe an event has to be to be sent at once (D-183). It is one of the
// finding settings, which the server takes as a whole: the others are read
// right before and sent back as they are, and are changed on the web.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../security_setup.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'form_parts.dart';

class NotifySeverityScreen extends StatefulWidget {
  const NotifySeverityScreen({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final NotifySeverityController controller;

  @override
  State<NotifySeverityScreen> createState() => _NotifySeverityScreenState();
}

class _NotifySeverityScreenState extends State<NotifySeverityScreen>
    with Changes<NotifySeverityScreen> {
  NotifySeverityController get _c => widget.controller;
  String? _from;

  @override
  void initState() {
    super.initState();
    _c.refresh();
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  Future<void> _save(String from) async {
    final l = L.of(context);
    final messenger = ScaffoldMessenger.of(context);
    if (await run(() => _c.save(from)) == null) return;
    messenger.showSnackBar(SnackBar(content: Text(l.setupSaved)));
    await _c.refresh();
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailScreen<SecuritySettings>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      title: L.of(context).notifyTitle,
      builder: _content,
    ),
  );

  List<Widget> _content(BuildContext context, SecuritySettings s) {
    final l = L.of(context);
    final stored = s.notifySeverity?.wire;
    // Missing from older servers, which send critical and high ones.
    if (stored == null) return const [NotOfferedNote()];
    final from = _from ?? stored;
    return [
      Text(l.notifyHint, style: mutedText(context)),
      const SizedBox(height: 16),
      ChoiceField<String>(
        label: l.notifyFrom,
        value: from,
        options: [
          ('critical', l.notifyCritical),
          ('high', l.notifyHigh),
          ('medium', l.notifyMedium),
          ('low', l.notifyLow),
        ],
        onChanged: (v) => setState(() => _from = v),
      ),
      ChangeFailure(failure: failure, session: widget.session),
      const SizedBox(height: 16),
      FormButtons(
        actionKey: const Key('notify-save'),
        action: l.securitySave,
        busy: busy,
        onAction: from == stored ? null : () => _save(from),
      ),
    ];
  }
}
