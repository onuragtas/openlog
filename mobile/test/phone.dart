// A page on a screen the size of a phone, also with larger text. What does not
// fit there fails the test by itself.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/ui/step_up_sheet.dart';
import 'package:openlog_mobile/src/ui/theme.dart';

import 'setup_harness.dart';

/// The ways each screen is looked at.
const looks = [('en', 1.0), ('tr', 1.0), ('tr', 1.3)];

Future<void> showOnPhone(
  WidgetTester tester,
  SetupServer server,
  Widget page, {
  String locale = 'en',
  double scale = 1,
}) async {
  tester.view.physicalSize = const Size(390, 844);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await server.session.useServer('https://apm.example.com');
  await tester.pumpWidget(
    MaterialApp(
      localizationsDelegates: L.localizationsDelegates,
      supportedLocales: L.supportedLocales,
      locale: Locale(locale),
      theme: openlogTheme(Brightness.light),
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(
          context,
        ).copyWith(textScaler: TextScaler.linear(scale)),
        child: child!,
      ),
      home: Builder(
        builder: (context) {
          server.client.onStepUp = () => askStepUp(context, server.session);
          return page;
        },
      ),
    ),
  );
  await tester.pumpAndSettle();
}

/// Scrolls through the page that is open, so that all of it is laid out.
Future<void> scrollThrough(WidgetTester tester) async {
  for (var i = 0; i < 12; i++) {
    await tester.drag(
      find.byType(Scrollable).last,
      const Offset(0, -500),
      warnIfMissed: false,
    );
    await tester.pump();
  }
  for (var i = 0; i < 12; i++) {
    await tester.drag(
      find.byType(Scrollable).last,
      const Offset(0, 500),
      warnIfMissed: false,
    );
    await tester.pump();
  }
  await tester.pumpAndSettle();
}
