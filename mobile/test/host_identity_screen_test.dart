// The identity of one host on a phone: everything said, nothing cut off, and
// text from a machine shown as text.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/ui/host_identity_screen.dart';

import 'host_identity_test.dart' show failure, host, key;

void main() {
  for (final language in ['en', 'tr']) {
    testWidgets('a waiting key fits a phone in $language', (tester) async {
      tester.view.physicalSize = const Size(320, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          locale: Locale(language),
          localizationsDelegates: L.localizationsDelegates,
          supportedLocales: L.supportedLocales,
          home: Scaffold(
            body: SingleChildScrollView(
              child: HostIdentityView(
                mode: HostIdentityMode.enforce,
                host: HostIdentityHost.fromJson(
                  host({
                    'other_keys': [key('pending')],
                    'failures': [
                      failure('2027-01-01T11:00:00Z'),
                      {
                        ...failure('2027-01-01T11:00:00Z'),
                        'reason': '<b>newer</b>',
                      },
                    ],
                  }),
                ),
              ),
            ),
          ),
        ),
      );
      final l = await L.delegate.load(Locale(language));
      expect(tester.takeException(), isNull);
      expect(find.text(l.identityVerdictPending), findsOneWidget);
      expect(find.text(l.identityReasonUnsigned), findsOneWidget);
      expect(find.textContaining('cdcd cdcd'), findsOneWidget);
      expect(find.text('<b>newer</b>'), findsOneWidget);
    });
  }
}
