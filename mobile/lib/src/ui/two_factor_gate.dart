// What somebody sees when their organization lets nobody in without a second
// factor and they have none: they set it up here, or in a browser.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../session.dart';
import 'failure_text.dart';
import 'step_up_sheet.dart';
import 'two_factor_card.dart';

/// Whether the session can act nowhere until a second factor is set up.
bool needsTwoFactorSetup(Me? me) =>
    me != null &&
    me.organization == null &&
    me.organizations.any((o) => o.twoFactorSetupRequired ?? false);

class TwoFactorGate extends StatefulWidget {
  const TwoFactorGate({super.key, required this.session});

  final SessionController session;

  @override
  State<TwoFactorGate> createState() => _TwoFactorGateState();
}

class _TwoFactorGateState extends State<TwoFactorGate> {
  OpenlogClient? _client;

  Future<bool> _ask() async =>
      mounted && await askStepUp(context, widget.session);

  /// The app shell, which otherwise puts the question, is not there. One that
  /// was there until now takes its own back at the end of this frame.
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) return;
      _client = widget.session.client?..onStepUp = _ask;
    });
  }

  @override
  void dispose() {
    if (_client?.onStepUp == _ask) _client?.onStepUp = null;
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final session = widget.session;
    final baseUrl = session.baseUrl ?? '';
    final orgs = [
      for (final o in session.me?.organizations ?? const <OrgRef>[])
        if (o.twoFactorSetupRequired ?? false) o.name,
    ];
    return Scaffold(
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(24),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 420),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Text(
                    l.twoFactorTitle,
                    style: Theme.of(context).textTheme.headlineSmall,
                  ),
                  const SizedBox(height: 12),
                  Text(l.twoFactorGate(orgs.join(', '), baseUrl)),
                  const SizedBox(height: 20),
                  TwoFactorCard(session: session),
                  const SizedBox(height: 12),
                  OutlinedButton(
                    key: const Key('two-factor-retry'),
                    onPressed: session.busy ? null : session.reloadMe,
                    child: Text(l.twoFactorRetry),
                  ),
                  FailureBanner(failure: session.failure, baseUrl: baseUrl),
                  TextButton(
                    key: const Key('two-factor-sign-out'),
                    onPressed: session.busy ? null : session.signOut,
                    child: Text(l.homeSignOut),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
