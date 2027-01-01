// What somebody sees when their organization lets nobody in without a second
// factor and they have none: where to set it up, which is not here. A phone
// holds a device session, and the server takes changes to how an account is
// protected from a browser session only.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../session.dart';
import 'failure_text.dart';

/// Whether the session can act nowhere until a second factor is set up.
bool needsTwoFactorSetup(Me? me) =>
    me != null &&
    me.organization == null &&
    me.organizations.any((o) => o.twoFactorSetupRequired ?? false);

class TwoFactorGate extends StatelessWidget {
  const TwoFactorGate({super.key, required this.session});

  final SessionController session;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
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
                  FilledButton(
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
