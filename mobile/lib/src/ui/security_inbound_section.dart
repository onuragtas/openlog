// Who may reach hosts from the internet. openlog cannot know which hosts are
// meant to be public, so the alerts are off until somebody has said who is
// expected; what connected in the last day shows what they would say.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../roles.dart';
import '../security_sensor.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'failure_text.dart';

class InboundSettingsScreen extends StatelessWidget {
  const InboundSettingsScreen({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final SecurityInboundController controller;

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: Text(L.of(context).inboundTitle)),
    body: ListenableBuilder(
      listenable: controller,
      builder: (context, _) => ListView(
        padding: const EdgeInsets.fromLTRB(16, 4, 16, 32),
        children: [
          if (controller.loadingFirst) const LinearProgressIndicator(),
          if (controller.notOffered) const NotOfferedNote(),
          SecurityInboundSection(
            controller: controller,
            baseUrl: session.baseUrl ?? '',
            mayWrite: can(session.me?.role, 'security.write'),
          ),
        ],
      ),
    ),
  );
}

class SecurityInboundSection extends StatefulWidget {
  const SecurityInboundSection({
    super.key,
    required this.controller,
    required this.baseUrl,
    required this.mayWrite,
  });

  final SecurityInboundController controller;
  final String baseUrl;
  final bool mayWrite;

  @override
  State<SecurityInboundSection> createState() => _SecurityInboundSectionState();
}

class _SecurityInboundSectionState extends State<SecurityInboundSection>
    with AutomaticKeepAliveClientMixin {
  /// What was typed must survive scrolling away.
  @override
  bool get wantKeepAlive => true;

  final _expected = TextEditingController();
  bool _alerts = false;

  SecurityInboundController get _c => widget.controller;

  @override
  void initState() {
    super.initState();
    _take();
    if (!_c.loaded && !_c.loadingFirst) {
      WidgetsBinding.instance.addPostFrameCallback((_) async {
        await _c.refresh();
        if (mounted) setState(_take);
      });
    }
  }

  void _take() {
    final v = _c.value;
    if (v == null) return;
    _alerts = v.alertsEnabled;
    _expected.text = v.expected.join('\n');
  }

  @override
  void dispose() {
    _expected.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final messenger = ScaffoldMessenger.of(context);
    final saved = L.of(context).inboundSaved;
    if (await _c.save(alerts: _alerts, expected: _expected.text) && mounted) {
      setState(_take);
      messenger.showSnackBar(SnackBar(content: Text(saved)));
    }
  }

  @override
  Widget build(BuildContext context) {
    super.build(context);
    return ListenableBuilder(listenable: _c, builder: _section);
  }

  Widget _section(BuildContext context, Widget? _) {
    final v = _c.value;
    if (_c.notOffered || v == null && _c.failure == null) {
      return const SizedBox.shrink();
    }
    final l = L.of(context);
    final muted = Theme.of(context).textTheme.bodySmall?.copyWith(
      color: Theme.of(context).colorScheme.onSurfaceVariant,
    );
    final idle = widget.mayWrite && !_c.busy;
    return DetailSection(
      key: const Key('inbound'),
      title: l.inboundExpected,
      children: [
        Text(l.inboundHint, style: muted),
        FailureBanner(failure: _c.failure, baseUrl: widget.baseUrl),
        if (v != null) ...[
          SwitchListTile(
            key: const Key('inbound-alerts'),
            contentPadding: EdgeInsets.zero,
            title: Text(l.inboundAlerts),
            value: _alerts,
            onChanged: idle ? (on) => setState(() => _alerts = on) : null,
          ),
          TextField(
            key: const Key('inbound-expected'),
            controller: _expected,
            enabled: idle,
            minLines: 3,
            maxLines: 10,
            autocorrect: false,
            decoration: InputDecoration(
              labelText: l.inboundExpected,
              helperText: l.inboundExpectedHint,
              helperMaxLines: 6,
            ),
          ),
          if (widget.mayWrite)
            Align(
              alignment: Alignment.centerLeft,
              child: FilledButton(
                key: const Key('inbound-save'),
                onPressed: idle ? _save : null,
                child: Text(l.inboundSave),
              ),
            ),
          const SizedBox(height: 12),
          Text(v.seen.isEmpty ? l.inboundNone : l.inboundSeen),
          for (final s in v.seen) _seen(l, s),
        ],
      ],
    );
  }

  Widget _seen(L l, SecurityInboundSeenItem s) => KeyValue(
    name:
        '${s.hostName.isEmpty ? s.hostId : s.hostName} · '
        '${s.program.isEmpty ? '–' : s.program}:${s.port}',
    value: s.unexpectedCount == 0
        ? l.inboundAllExpected
        : l.inboundAddresses(s.unexpectedCount, s.unexpected.join(', ')),
  );
}
