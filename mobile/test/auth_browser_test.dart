// What goes to the phone's browser and what is taken back from it.
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/auth_browser.dart';

void main() {
  final binding = TestWidgetsFlutterBinding.ensureInitialized();
  const channel = MethodChannel('openlog/auth_browser');
  void answer(Object? Function(MethodCall) f) {
    binding.defaultBinaryMessenger.setMockMethodCallHandler(
      channel,
      (call) async => f(call),
    );
    addTearDown(
      () => binding.defaultBinaryMessenger.setMockMethodCallHandler(
        channel,
        null,
      ),
    );
  }

  test('opens pages only, and takes back only its own address', () async {
    final calls = <MethodCall>[];
    String? back = 'openlog://sso?code=x';
    answer((call) {
      calls.add(call);
      return back;
    });
    final page = Uri.parse('https://apm.example.com/begin?ticket=t');
    expect((await openAuthBrowser(page))!.queryParameters['code'], 'x');
    expect(calls.single.arguments, '$page');
    for (back in ['openlog://other?code=x', 'https://evil.example/?code=x']) {
      expect(await openAuthBrowser(page), isNull);
    }
    calls.clear();
    for (final bad in ['javascript:alert(1)', 'file:///etc/passwd', 'x']) {
      await expectLater(
        openAuthBrowser(Uri.parse(bad)),
        throwsA(isA<AuthBrowserUnavailable>()),
      );
    }
    expect(calls, isEmpty);
  });
}
