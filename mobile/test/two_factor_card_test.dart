// Setting a second factor up on the phone itself (D-198): the key is shown
// once, turned on with a code of the app, and the recovery codes are not lost
// by a tap on "back".
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/ui/two_factor_card.dart';
import 'package:openlog_mobile/src/ui/two_factor_gate.dart';
import 'package:qr/qr.dart';

import 'setup_harness.dart';

const _each = [
  'POST auth/two-factor',
  'POST auth/two-factor/disable',
  'POST auth/two-factor/recovery-codes',
];
const _uri =
    'otpauth://totp/openlog%20%28apm.example.com%29:ada@example.com?secret=JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP&issuer=openlog%20%28apm.example.com%29';

SetupServer _server({bool on = false}) {
  late SetupServer s;
  s = SetupServer(twoFactor: on, confirmEach: _each, (r) {
    switch ('${r.method} ${r.url.path.replaceFirst('/api/v1/', '')}') {
      case 'GET auth/me':
        return (200, meJson(twoFactor: s.twoFactor));
      case 'POST auth/two-factor':
        return (
          200,
          {'secret': 'JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP', 'otpauth_uri': _uri},
        );
      case 'POST auth/two-factor/confirm':
        if (!r.body.contains('123456')) {
          return (400, SetupServer.error('invalid_argument', 'wrong code'));
        }
        s.twoFactor = true;
        return (
          200,
          {
            'recovery_codes': ['aaaa-1111', 'bbbb-2222'],
          },
        );
      case 'POST auth/two-factor/recovery-codes':
        return (
          200,
          {
            'recovery_codes': ['cccc-3333'],
          },
        );
      case 'POST auth/two-factor/disable':
        s.twoFactor = false;
        return (204, null);
    }
    return null;
  });
  return s;
}

void main() {
  Widget page(SetupServer s) => Scaffold(
    body: SingleChildScrollView(
      child: ListenableBuilder(
        listenable: s.session,
        builder: (_, _) => TwoFactorCard(session: s.session),
      ),
    ),
  );

  for (final (size, scale) in [
    (const Size(390, 844), 1.0),
    (const Size(390, 844), 1.3),
  ]) {
    testWidgets('set up, with text at $scale', (tester) async {
      final s = _server();
      await showSetup(tester, s, page(s), size: size, textScale: scale);
      await tapAndBeAsked(tester, 'two-factor-set-up');
      await confirmPassword(tester);

      expect(find.byType(QrPicture), findsOneWidget);
      expect(find.text('JBSW Y3DP EHPK 3PXP JBSW Y3DP EHPK 3PXP'), findsOne);
      await type(tester, 'two-factor-code', '12345');
      expect(
        tester
            .widget<FilledButton>(find.byKey(const Key('two-factor-confirm')))
            .onPressed,
        isNull,
      );
      await type(tester, 'two-factor-code', '000000');
      await tapKey(tester, 'two-factor-confirm');
      expect(find.text('wrong code'), findsOneWidget);
      await type(tester, 'two-factor-code', '123 456');
      await tapKey(tester, 'two-factor-confirm');
      expect(find.textContaining('aaaa-1111'), findsOneWidget);

      // "Back" asks: they are not shown again.
      await tester.binding.handlePopRoute();
      await tester.pumpAndSettle();
      await tester.tap(find.text('Cancel'));
      await tester.pumpAndSettle();
      expect(find.textContaining('aaaa-1111'), findsOneWidget);
      await tapKey(tester, 'recovery-codes-saved');
      expect(find.byKey(const Key('two-factor-off')), findsOneWidget);
      // The password went to the elevation and nowhere else.
      expect(s.bodyOf('POST auth/two-factor'), isEmpty);
    });
  }

  testWidgets('new codes and turning it off ask first, and then for a code', (
    tester,
  ) async {
    final s = _server(on: true);
    await showSetup(tester, s, page(s));
    Future<void> prove() async {
      await type(tester, 'step-up-password', password);
      await type(tester, 'step-up-code', '123456');
      await tapKey(tester, 'step-up-confirm');
    }

    await tapKey(tester, 'two-factor-new-codes');
    await tapAndBeAsked(tester, 'security-confirm');
    await prove();
    expect(find.textContaining('cccc-3333'), findsOneWidget);
    await tapKey(tester, 'recovery-codes-saved');

    await tapKey(tester, 'two-factor-off');
    await tapAndBeAsked(tester, 'security-confirm');
    await prove();
    expect(s.changes.last, 'POST auth/two-factor/disable');
    expect(find.byKey(const Key('two-factor-set-up')), findsOneWidget);
  });

  testWidgets('whoever is kept out without one sets it up at the gate', (
    tester,
  ) async {
    final s = _server();
    s.session.updateMe(
      Me.fromJson({
        ...meJson(),
        'organization': null,
        'role': null,
        'organizations': [
          {
            'id': 'o1',
            'tenant_id': 't1',
            'name': 'Org',
            'role': 'admin',
            'two_factor_setup_required': true,
          },
        ],
      }),
    );
    await showSetup(tester, s, TwoFactorGate(session: s.session));
    expect(find.textContaining('Org requires'), findsOneWidget);
    await tapAndBeAsked(tester, 'two-factor-set-up');
    await confirmPassword(tester);
    expect(find.byType(QrPicture), findsOneWidget);
  });

  test('the picture holds an address of that length', () {
    final image = QrImage(
      QrCode(
        payload: QrPayload.fromString(_uri),
        errorCorrectLevel: QrErrorCorrectLevel.medium,
      ),
    );
    expect(image.moduleCount, greaterThan(40));
  });
}
