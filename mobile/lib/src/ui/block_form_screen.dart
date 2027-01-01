// Approving a block at the firewall: which address, why, for how long and
// where (docs/contracts/blocking.md §3, D-178). The server checks all of it
// again and says why it refuses an address; here the refusal is shown before
// the person fills in the rest. The password is asked by the step-up (D-181).
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../security_setup.dart';
import '../session.dart';
import '../step_up.dart';
import 'detail_scaffold.dart';
import 'firewalls_screen.dart';
import 'form_parts.dart';
import 'step_up_sheet.dart';

const _hours = [1, 24, 72, 168];

/// Why the server refuses to block an address, in the app's own words when it
/// knows the reason.
String blockRefusal(L l, SecurityBlockCheck c) {
  final text = switch (c.code) {
    'invalid' => l.blockingRefusedInvalid,
    'range' => l.blockingRefusedRange,
    'private' => l.blockingRefusedPrivate,
    'reserved' => l.blockingRefusedReserved,
    'proxy' => l.blockingRefusedProxy,
    'dns' => l.blockingRefusedDns,
    'own_host' => l.blockingRefusedOwnHost,
    'own_domain' => l.blockingRefusedOwnDomain,
    'openlog' => l.blockingRefusedOpenlog,
    'scanner' => l.blockingRefusedScanner,
    'firewall' => l.blockingRefusedFirewall,
    'yourself' => l.blockingRefusedYourself,
    'protected' => l.blockingRefusedProtected,
    _ => c.message,
  };
  return c.detail.isEmpty ? text : '$text (${c.detail})';
}

/// Opens the form. True when an address was blocked.
Future<bool> blockAddress(
  BuildContext context,
  SessionController session,
  OpenlogClient client, {
  List<String> addresses = const [],
  String address = '',
  String reason = '',
  String findingId = '',
  List<String> firewallIds = const [],
  bool renew = false,
}) async {
  final done = await Navigator.of(context).push<bool>(
    MaterialPageRoute(
      builder: (_) => BlockFormScreen(
        session: session,
        client: client,
        addresses: addresses,
        address: address,
        reason: reason,
        findingId: findingId,
        firewallIds: firewallIds,
        renew: renew,
      ),
    ),
  );
  return done ?? false;
}

class BlockFormScreen extends StatefulWidget {
  const BlockFormScreen({
    super.key,
    required this.session,
    required this.client,
    this.addresses = const [],
    this.address = '',
    this.reason = '',
    this.findingId = '',
    this.firewallIds = const [],
    this.renew = false,
  });

  final SessionController session;
  final OpenlogClient client;

  /// Those of a finding, to choose from. With none the address is typed.
  final List<String> addresses;
  final String address;
  final String reason;
  final String findingId;

  /// Where it is blocked already, for another approval.
  final List<String> firewallIds;
  final bool renew;

  @override
  State<BlockFormScreen> createState() => _BlockFormScreenState();
}

class _BlockFormScreenState extends State<BlockFormScreen>
    with Changes<BlockFormScreen> {
  late final _c = FirewallsController(widget.client);
  late final _address = TextEditingController(
    text: widget.addresses.isEmpty ? widget.address : widget.addresses.first,
  );
  late final _reason = TextEditingController(text: widget.reason);
  final _addressFocus = FocusNode();
  int? _duration;
  Set<String>? _chosen;
  bool _submitted = false;

  /// What the server said about an address, and which one that was.
  SecurityBlockCheck? _check;
  String _checked = '';

  bool get _fixed => widget.renew || widget.addresses.isNotEmpty;
  bool get _can => canStepUp(widget.session);

  @override
  void initState() {
    super.initState();
    _c.refresh();
    _addressFocus.addListener(() {
      if (!_addressFocus.hasFocus) _checkAddress();
    });
  }

  @override
  void dispose() {
    _c.dispose();
    _address.dispose();
    _reason.dispose();
    _addressFocus.dispose();
    super.dispose();
  }

  /// Before the rest is filled in, and only on a device that is trusted
  /// already: a question about an address is not worth asking for a password.
  Future<void> _checkAddress() async {
    final address = _address.text.trim();
    if (address.isEmpty ||
        address == _checked ||
        elevatedUntil(widget.session.me, DateTime.now()) == null) {
      return;
    }
    final (answer, _) = await attempt(
      () => widget.client.checkSecurityBlock(address),
    );
    if (!mounted || answer == null || _address.text.trim() != address) return;
    setState(() {
      _checked = address;
      _check = answer;
    });
  }

  List<SecurityFirewall> _walls(SecurityFirewallList v) => [
    for (final f in v.firewalls)
      if (f.enabled) f,
  ];

  Set<String> _selection(List<SecurityFirewall> walls) => _chosen ??= () {
    final before = {
      for (final f in walls)
        if (widget.firewallIds.contains(f.id)) f.id,
    };
    return before.isNotEmpty ? before : {for (final f in walls) f.id};
  }();

  Future<void> _block(SecurityFirewallList v) async {
    setState(() => _submitted = true);
    final address = _address.text.trim();
    final chosen = _selection(_walls(v));
    if (address.isEmpty || _reason.text.trim().isEmpty || chosen.isEmpty) {
      return;
    }
    final r = await run(
      () => widget.client.createSecurityBlock(
        address: address,
        reason: _reason.text.trim(),
        hours: _duration ?? v.defaultDurationHours,
        firewallIds: [...chosen],
        findingId: widget.findingId,
        renew: widget.renew,
      ),
    );
    if (r != null && mounted) Navigator.of(context).pop(true);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(l.blockingTitle)),
      body: ListenableBuilder(
        listenable: _c,
        builder: (context, _) {
          final v = _c.value;
          if (v == null) {
            return DetailBody<SecurityFirewallList>(
              controller: _c,
              baseUrl: widget.session.baseUrl ?? '',
              builder: (_, _) => const [],
            );
          }
          return SingleChildScrollView(
            padding: const EdgeInsets.fromLTRB(16, 12, 16, 32),
            keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: _form(context, l, v),
            ),
          );
        },
      ),
    );
  }

  List<Widget> _form(BuildContext context, L l, SecurityFirewallList v) {
    final walls = _walls(v);
    if (walls.isEmpty) {
      return [
        NoteBox(key: const Key('no-firewall'), text: l.blockingNoFirewall),
        TextButton(
          key: const Key('block-set-up'),
          onPressed: () => Navigator.of(context).pushReplacement(
            MaterialPageRoute<void>(
              builder: (_) => FirewallsScreen(
                session: widget.session,
                controller: FirewallsController(widget.client),
              ),
            ),
          ),
          child: Text(l.blockingSetUp),
        ),
      ];
    }
    final chosen = _selection(walls);
    final check = _check;
    final refusal =
        check != null && !check.allowed && _checked == _address.text.trim()
        ? blockRefusal(l, check)
        : null;
    String? missing(String text) =>
        _submitted && text.trim().isEmpty ? l.securityRequired : null;
    return [
      Text(l.blockingIntro, style: mutedText(context)),
      const SizedBox(height: 12),
      StepUpNote(session: widget.session),
      if (widget.addresses.length > 1 && !widget.renew)
        ChoiceField<String>(
          label: l.blockingAddress,
          value: _address.text,
          options: [for (final a in widget.addresses) (a, a)],
          onChanged: (a) {
            setState(() => _address.text = a);
            _checkAddress();
          },
        )
      else
        LabelledField(
          key: const Key('block-address'),
          controller: _address,
          focusNode: _addressFocus,
          label: l.blockingAddress,
          plain: true,
          enabled: !_fixed,
          error: refusal ?? missing(_address.text),
          onChanged: (_) => setState(() {}),
        ),
      if (refusal != null && _fixed)
        Padding(
          padding: const EdgeInsets.only(top: 6),
          child: Text(
            refusal,
            style: TextStyle(color: Theme.of(context).colorScheme.error),
          ),
        ),
      const SizedBox(height: 14),
      LabelledField(
        key: const Key('block-reason'),
        controller: _reason,
        label: l.securityReason,
        maxLength: 500,
        error: missing(_reason.text),
        onChanged: (_) => setState(() {}),
      ),
      const SizedBox(height: 14),
      ChoiceField<int>(
        label: l.blockingDuration,
        value: _duration ?? v.defaultDurationHours,
        options: [
          for (final h in _hours)
            if (h <= v.maxDurationHours)
              (
                h,
                h % 24 == 0 && h > 24
                    ? l.blockingDays(h ~/ 24)
                    : l.blockingHours(h),
              ),
        ],
        onChanged: (h) => setState(() => _duration = h),
      ),
      const SizedBox(height: 14),
      Text(l.blockingWhere, style: Theme.of(context).textTheme.titleSmall),
      for (final f in walls)
        CheckboxListTile(
          key: Key('block-at-${f.id}'),
          contentPadding: EdgeInsets.zero,
          controlAffinity: ListTileControlAffinity.leading,
          title: Text(f.name),
          subtitle: Text(firewallKindLabel(l, f.kind)),
          value: chosen.contains(f.id),
          onChanged: (on) => setState(
            () => on ?? false ? chosen.add(f.id) : chosen.remove(f.id),
          ),
        ),
      if (_submitted && chosen.isEmpty)
        Text(
          l.securityRequired,
          style: TextStyle(color: Theme.of(context).colorScheme.error),
        ),
      if (walls.any(
        (f) => f.kind == SecurityFirewallKind.feed && chosen.contains(f.id),
      ))
        Text(l.blockingFeedWaits, style: mutedText(context)),
      ChangeFailure(failure: failure, session: widget.session),
      const SizedBox(height: 16),
      FormButtons(
        actionKey: const Key('block-submit'),
        action: widget.renew ? l.blockingRenew : l.blockingBlock,
        destructive: true,
        busy: busy,
        onAction: !_can || refusal != null ? null : () => _block(v),
        onCancel: () => Navigator.of(context).pop(false),
      ),
    ];
  }
}
