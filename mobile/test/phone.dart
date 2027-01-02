// A page on a screen the size of a phone, also with larger text. What does not
// fit there fails the test by itself.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'setup_harness.dart';

/// The ways each screen is looked at.
const looks = [('en', 1.0), ('tr', 1.0), ('tr', 1.3)];

Future<void> showOnPhone(
  WidgetTester tester,
  SetupServer server,
  Widget page, {
  String locale = 'en',
  double scale = 1,
}) => showSetup(
  tester,
  server,
  page,
  locale: locale,
  size: const Size(390, 844),
  textScale: scale,
);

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
