// The screens of two-factor sign-in on a phone. In a file of their own: a widget
// test turns the network off for the tests beside it.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';
import 'package:openlog_mobile/src/ui/sign_in_screen.dart';
import 'package:openlog_mobile/src/ui/two_factor_gate.dart';

Map<String, Object?> _me({required bool blocked}) => {
  'auth': 'device',
  'user': {
    'id': 'u1',
    'email': 'owner@example.com',
    'name': '',
    'email_verified': true,
    'language': 'auto',
  },
  'api_key': null,
  'organization': blocked
      ? null
      : {'id': 'o1', 'tenant_id': 't1', 'name': 'Org', 'role': 'owner'},
  'role': blocked ? null : 'owner',
  'organizations': [
    {
      'id': 'o1',
      'tenant_id': 't1',
      'name': 'Org',
      'role': 'owner',
      if (blocked) 'two_factor_setup_required': true,
    },
  ],
  'csrf_token': null,
};

SessionController _controller(TokenStore store) => SessionController(
  store: store,
  openClient: (baseUrl) =>
      OpenlogClient(baseUrl: baseUrl, timeout: const Duration(seconds: 5)),
);

void main() {
  testWidgets('the screen asks for the code and can go back', (tester) async {
    final c = _controller(MemoryTokenStore())..pendingToken = 'olq_1';
    addTearDown(c.dispose);
    await tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: L.localizationsDelegates,
        supportedLocales: L.supportedLocales,
        home: ListenableBuilder(
          listenable: c,
          builder: (_, _) => SignInScreen(session: c),
        ),
      ),
    );
    expect(find.byKey(const Key('code')), findsOneWidget);
    expect(find.byKey(const Key('password')), findsNothing);
    await tester.tap(find.byKey(const Key('code-back')));
    await tester.pump();
    expect(find.byKey(const Key('password')), findsOneWidget);
  });

  testWidgets('an organization that requires it names the place to set it up', (
    tester,
  ) async {
    final c = _controller(MemoryTokenStore());
    addTearDown(c.dispose);
    final me = Me.fromJson(_me(blocked: true));
    expect(needsTwoFactorSetup(me), isTrue);
    c.updateMe(me);
    await tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: L.localizationsDelegates,
        supportedLocales: L.supportedLocales,
        home: TwoFactorGate(session: c),
      ),
    );
    expect(
      find.textContaining('Org requires two-factor sign-in'),
      findsOneWidget,
    );
    expect(find.byKey(const Key('two-factor-sign-out')), findsOneWidget);
  });
}
