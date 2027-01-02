// The step-up (D-181): asked once for what needs it, the change is sent again
// afterwards, and nothing is changed without it.
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/step_up.dart';
import 'package:openlog_mobile/src/ui/step_up_sheet.dart';

import 'setup_harness.dart';

(int, Object?)? _ok(Object? r) => (204, null);

void main() {
  Widget page(SetupServer s) => Scaffold(
    body: Column(
      children: [
        StepUpNote(session: s.session),
        StepUpStatus(session: s.session),
      ],
    ),
  );

  testWidgets('the password is asked once, and the change sent again', (
    tester,
  ) async {
    final s = SetupServer(_ok);
    await showSetup(tester, s, page(s));
    var done = 0;
    // Two at the same moment share the question.
    for (final id in ['a', 'b']) {
      s.client.deleteSecurityCheck(id).then((_) => done++);
    }
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('step-up-password')), findsOneWidget);
    expect(done, 0);

    await type(tester, 'step-up-password', 'wrong');
    await tapKey(tester, 'step-up-confirm');
    expect(find.text('That is not your password.'), findsOneWidget);
    expect(done, 0);
    await confirmPassword(tester);
    expect(done, 2);
    expect(find.byKey(const Key('step-up-password')), findsNothing);

    // Trusted now, and the next one does not ask.
    expect(find.byKey(const Key('step-up-active')), findsOneWidget);
    await s.client.deleteSecurityCheck('c');
    expect(find.byKey(const Key('step-up-password')), findsNothing);

    await tapKey(tester, 'step-up-end');
    expect(s.elevated, isFalse);
    expect(find.byKey(const Key('step-up-active')), findsNothing);
  });

  testWidgets('a cancelled question changes nothing and says so', (
    tester,
  ) async {
    final s = SetupServer(_ok);
    await showSetup(tester, s, page(s));
    final result = attempt(() => s.client.deleteSecurityCheck('a'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();
    expect((await result).$2?.kind, 'stepUpCancelled');
    expect(s.changes, ['DELETE security/checks/a']); // the refused one only
  });

  testWidgets('a code is asked for with two-factor sign-in', (tester) async {
    final s = SetupServer(_ok, twoFactor: true);
    await showSetup(tester, s, page(s));
    final result = attempt(() => s.client.deleteSecurityCheck('a'));
    await tester.pumpAndSettle();
    await type(tester, 'step-up-password', password);
    final confirm = find.byKey(const Key('step-up-confirm'));
    expect(tester.widget<FilledButton>(confirm).onPressed, isNull);
    await type(tester, 'step-up-code', '000000');
    await tapKey(tester, 'step-up-confirm');
    expect(find.byKey(const Key('step-up-failure')), findsOneWidget);
    await type(tester, 'step-up-code', '123456');
    await tapKey(tester, 'step-up-confirm');
    expect((await result).$2, isNull);
  });

  testWidgets('a second factor set up since is asked for too', (tester) async {
    final s = SetupServer(_ok, twoFactor: true);
    await showSetup(tester, s, page(s));
    s.session.updateMe(Me.fromJson(meJson())); // what the phone last heard
    final result = attempt(() => s.client.deleteSecurityCheck('a'));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('step-up-code')), findsNothing);
    await confirmPassword(tester);
    await type(tester, 'step-up-code', '123456');
    await tapKey(tester, 'step-up-confirm');
    expect((await result).$2, isNull);
  });

  testWidgets('what outlives the ten minutes is asked about each time', (
    tester,
  ) async {
    final s = SetupServer(
      (r) => r.url.path.endsWith('/api-keys') ? (500, null) : (204, null),
      elevated: true,
      confirmEach: [
        'DELETE members/u2/two-factor',
        'DELETE members/u3/two-factor',
      ],
    );
    await showSetup(tester, s, page(s));
    for (final id in ['u2', 'u3']) {
      final result = attempt(() => s.client.resetMemberTwoFactor(id));
      await tester.pumpAndSettle();
      expect(find.text('Confirm this change'), findsOneWidget);
      await confirmPassword(tester);
      expect((await result).$2, isNull, reason: id);
    }
    // And one of them can be refused.
    final result = attempt(() => s.client.resetMemberTwoFactor('u2'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();
    expect((await result).$2?.kind, 'stepUpCancelled');
  });

  testWidgets('two that each need a proof are asked about one after the other, '
      'and one that needs none waits for it', (tester) async {
    final s = SetupServer(
      _ok,
      confirmEach: [
        'DELETE members/u2/two-factor',
        'DELETE members/u3/two-factor',
      ],
    );
    await showSetup(tester, s, page(s));
    final done = <String>[];
    s.client.resetMemberTwoFactor('u2').then((_) => done.add('u2'));
    s.client.deleteSecurityCheck('a').then((_) => done.add('a'));
    s.client.resetMemberTwoFactor('u3').then((_) => done.add('u3'));
    await tester.pumpAndSettle();
    await confirmPassword(tester);
    expect(done, unorderedEquals(['u2', 'a']));
    expect(find.byKey(const Key('step-up-password')), findsOneWidget);
    await confirmPassword(tester);
    expect(done, contains('u3'));
  });

  test('one answer is enough where the server asks for both', () async {
    // First for the ten minutes, then for the request itself.
    final asked = <String>[];
    late SetupServer s;
    s = SetupServer((r) {
      if (r.headers['x-openlog-confirmation'] == null) {
        return (403, SetupServer.error('confirmation_required'));
      }
      return (204, null);
    });
    s.client.onStepUp = () async {
      asked.add('once: ${s.client.confirmingOnce}');
      await s.client.stepUp(password: password);
      return true;
    };
    final (_, failure) = await attempt(() => s.client.deleteSecurityCheck('a'));
    expect(failure, isNull);
    expect(asked, ['once: false']);
  });

  test('a server from before D-198 says that it keeps it to a browser', () async {
    final s = SetupServer(
      elevated: true,
      (r) => (
        403,
        SetupServer.error(
          'permission_denied',
          'this operation requires a signed-in browser session; a device session cannot perform it',
        ),
      ),
    );
    final (_, failure) = await attempt(() => s.client.deleteSecurityCheck('a'));
    expect(failure?.kind, 'stepUpOlderServer');
  });

  for (final (stepUp, offer, words) in [
    (null, StepUpOffer.olderServer, 'does not let the app'),
    (false, StepUpOffer.noPassword, 'has no password'),
  ]) {
    testWidgets('$offer is said beforehand', (tester) async {
      final s = SetupServer(_ok, stepUp: stepUp);
      await showSetup(tester, s, page(s));
      expect(stepUpOffer(s.session.me), offer);
      expect(find.textContaining(words), findsOneWidget);
    });
  }

  test('an older server refuses as before, without a question', () async {
    final s = SetupServer((r) => (403, SetupServer.error('permission_denied')))
      ..elevated = true;
    var asked = false;
    s.client.onStepUp = () async => asked = true;
    final (_, failure) = await attempt(() => s.client.deleteSecurityCheck('a'));
    expect(failure?.kind, 'sectionForbidden');
    expect(asked, isFalse);
  });

  test('a server that asks again after a yes is not asked for ever', () async {
    final s = SetupServer(_ok);
    var asked = 0;
    s.client.onStepUp = () async {
      asked++;
      return true; // and the server did not hear of it
    };
    final (_, failure) = await attempt(() => s.client.deleteSecurityCheck('a'));
    expect(failure?.kind, 'stepUpCancelled');
    expect(asked, 1);
  });

  testWidgets('the app is covered while a secret is on the screen', (
    tester,
  ) async {
    final calls = <String>[];
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      const MethodChannel('openlog/secrets'),
      (call) async {
        calls.add('${call.method} ${call.arguments}');
        return null;
      },
    );
    final s = SetupServer(_ok);
    await showSetup(tester, s, page(s));
    final result = attempt(() => s.client.deleteSecurityCheck('a'));
    await tester.pumpAndSettle();
    expect(calls, ['secure true']);
    await confirmPassword(tester);
    await result;
    expect(calls, ['secure true', 'secure false']);
  });

  test('the password is in no message of a failure', () async {
    final s = SetupServer(_ok);
    await s.session.useServer('https://apm.example.com');
    final failure = await confirmStepUp(s.session, password: 'my secret');
    expect('${failure?.kind} ${failure?.detail}', isNot(contains('secret')));
  });
}
