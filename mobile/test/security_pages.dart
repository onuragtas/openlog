// Opening a page of the Security section the way a person does: its group,
// then the page.
import 'package:flutter/foundation.dart';
import 'package:flutter_test/flutter_test.dart';

const _groupOf = {
  'findings': 'findings',
  'exceptions': 'findings',
  'blocks': 'findings',
  'coverage': 'overview',
  'compliance': 'overview',
  'report': 'overview',
  'sensors': 'watching',
  'log': 'watching',
  'outbound': 'watching',
  'origin': 'watching',
  'dmarc': 'watching',
  'rules': 'rules',
  'checks': 'rules',
  'scans': 'rules',
  'learning': 'rules',
  'settings': 'settings',
};

Future<void> openSecurityPage(WidgetTester tester, String page) async {
  // The only page of its group has no mark of its own.
  for (final key in [
    'security-group-${_groupOf[page]}',
    if (page != 'settings') 'security-tab-$page',
  ]) {
    final mark = find.byKey(Key(key));
    await tester.ensureVisible(mark);
    await tester.pumpAndSettle();
    await tester.tap(mark);
    await tester.pumpAndSettle();
  }
}
