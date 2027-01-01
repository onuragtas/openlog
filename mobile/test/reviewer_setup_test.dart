// The same examples as web/src/lib/reviewer-setup.test.ts.
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/reviewer_setup.dart';

void main() {
  test('knows containers and pods, and nothing a shell reads differently', () {
    expect(
      reviewerCommand('4c910fa7e020', 'sign-in'),
      'sudo docker exec -it 4c910fa7e020 openlog-reviewer sign-in',
    );
    expect(
      reviewerCommand('openlog-reviewer-7d9c5b6f4-x2x9k', 'status'),
      'kubectl exec -it openlog-reviewer-7d9c5b6f4-x2x9k -- openlog-reviewer status',
    );
    for (final bad in [
      r'$(id)',
      '4c910fa7e020; rm -rf /',
      'my reviewer',
      '',
      '4C910FA7E020',
      '4c910fa7e020\n',
    ]) {
      expect(reviewerCommand(bad, 'sign-in'), isNull, reason: bad);
    }
  });
}
