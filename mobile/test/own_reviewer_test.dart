// Who makes the reviews (D-184): a text of its own for each choice, no key for
// the reviewer, and nothing new towards a server that has no choice.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/security_review.dart';
import 'package:openlog_mobile/src/ui/review_settings_screen.dart';

import 'setup_harness.dart';

const _at = '2027-01-01T10:00:00Z';
const _put = 'PUT security/review-settings';

Map<String, Object?> _reviewer({
  String state = 'ready',
  String instance = '4c910fa7e020',
  bool connected = true,
  Map<String, Object?>? test,
}) => {
  'instance': instance,
  'version': '0.1.168',
  'tool': 'claude-code',
  'tool_version': state == 'not_installed' ? '' : '2.1.352',
  'state': state,
  'connected': connected,
  'last_seen_at': _at,
  'last_job_at': null,
  'test': test,
};

Map<String, Object?> _test({String? finished = _at, String error = ''}) => {
  'requested_at': _at,
  'finished_at': finished,
  'ok': finished != null && error.isEmpty,
  'error_code': error,
  'model': 'model-x',
  'milliseconds': 2100,
};

Map<String, Object?> _settings({
  String? provider = 'api',
  bool enabled = false,
  int ownConsent = 0,
  bool setUp = true,
  bool available = true,
  String problem = '',
  List<Object?>? reviewers,
}) => {
  'enabled': enabled,
  'active': enabled,
  'automatic': false,
  'questions': false,
  'model': 'model-a',
  'language': 'en',
  'daily_limit': 20,
  'used_today': 3,
  'api_key_set': false,
  'api_key_set_at': null,
  'api_key_set_by_email': '',
  'api_key_unreadable': false,
  'consent_version': 0,
  'required_consent_version': 2,
  'consent_email': '',
  'consent_at': null,
  'models': [
    {'id': 'model-a', 'name': 'Model A'},
  ],
  'secrets_configured': true,
  'gateway': false,
  if (provider != null) ...{
    'provider': provider,
    'own': {
      'set_up': setUp,
      'available': available,
      'problem': problem,
      'reviewers': reviewers ?? [_reviewer()],
      'consent_version': ownConsent,
      'required_consent_version': 7,
      'consent_email': ownConsent > 0 ? 'grace@example.com' : '',
      'consent_at': ownConsent > 0 ? _at : null,
    },
  },
};

void main() {
  final opened = <Uri>[];

  Future<SetupServer> open(
    WidgetTester tester,
    Map<String, Object?> Function() settings, {
    String locale = 'en',
  }) async {
    opened.clear();
    final s = SetupServer(elevated: true, (r) {
      if (r.method == 'POST') {
        return (
          200,
          {
            'ok': false,
            'pending': true,
            'model': '',
            'milliseconds': 0,
            'error_code': '',
            'error': '',
          },
        );
      }
      return (200, settings());
    });
    await showSetup(
      tester,
      s,
      locale: locale,
      ReviewSettingsScreen(
        session: s.session,
        client: s.client,
        controller: SecurityReviewSettingsController(s.client),
        openLink: (uri) async {
          opened.add(uri);
          return true;
        },
      ),
    );
    return s;
  }

  FilledButton save(WidgetTester tester) =>
      tester.widget(find.byKey(const Key('review-save')));

  Map<String, Object?> own({
    bool setUp = true,
    bool available = true,
    String problem = '',
    List<Object?>? reviewers,
  }) => _settings(
    provider: 'own',
    enabled: true,
    ownConsent: 7,
    setUp: setUp,
    available: available,
    problem: problem,
    reviewers: reviewers,
  );

  testWidgets('an older server shows no choice and is not sent one', (
    tester,
  ) async {
    final s = await open(tester, () => _settings(provider: null));
    expect(find.byKey(const Key('review-provider')), findsNothing);
    expect(find.byKey(const Key('own-reviewer')), findsNothing);
    expect(find.byKey(const Key('review-key')), findsOneWidget);
    await tapKey(tester, 'review-save');
    expect(s.bodyOf(_put).containsKey('provider'), isFalse);
  });

  testWidgets('the own reviewer has its own text and no key or model', (
    tester,
  ) async {
    final s = await open(tester, _settings);
    await type(tester, 'review-key', 'sk-ant-typed');
    await tapKey(tester, 'review-enabled');
    expect(find.text('What is sent to Anthropic'), findsOneWidget);
    await tapKey(tester, 'review-agree');
    expect(save(tester).onPressed, isNotNull);

    await tapKey(tester, 'review-provider-own');
    expect(find.text('What is sent to Anthropic'), findsNothing);
    expect(find.text('What your own reviewer gets'), findsOneWidget);
    expect(
      find.descendant(
        of: find.byKey(const Key('review-consent')),
        matching: find.textContaining('• '),
      ),
      findsNWidgets(6),
    );
    expect(find.byKey(const Key('review-key')), findsNothing);
    expect(find.byKey(const Key('review-test')), findsNothing);
    expect(find.text('Model'), findsNothing);
    expect(find.textContaining('An ordinary API key'), findsNothing);
    expect(find.textContaining('with the stored key'), findsNothing);
    // Not saved yet, so there is nothing to test.
    expect(find.byKey(const Key('reviewer-test')), findsNothing);

    // Agreeing to the other text says nothing about this one.
    expect(save(tester).onPressed, isNull);
    expect(find.textContaining('tick the box'), findsOne);
    await tapKey(tester, 'review-terms');
    expect(opened.single.host, 'code.claude.com');
    await tapKey(tester, 'review-agree');
    await tapKey(tester, 'review-save');
    final sent = s.bodyOf(_put);
    expect(sent['provider'], 'own');
    expect(sent['enabled'], true);
    expect(sent['consent_version'], 7);
    expect(sent.containsKey('api_key'), isFalse);
  });

  testWidgets('without a reviewer it gives the command of the installer', (
    tester,
  ) async {
    await open(tester, () => _settings(setUp: false, reviewers: []));
    await tapKey(tester, 'review-provider-own');
    expect(find.textContaining('before it came with a reviewer'), findsOne);
    expect(find.textContaining('install-server.sh | sudo sh'), findsOne);
    await tapKey(tester, 'review-enabled');
    await tapKey(tester, 'review-agree');
    expect(save(tester).onPressed, isNull);
    expect(find.textContaining('run the command above'), findsOne);
  });

  testWidgets('a reviewer that is gone counts as not connected', (
    tester,
  ) async {
    await open(
      tester,
      () =>
          own(problem: 'no_reviewer', reviewers: [_reviewer(connected: false)]),
    );
    expect(find.textContaining('The reviewer is not connected'), findsOne);
    expect(find.textContaining('install-server.sh | sudo sh'), findsOne);
  });

  testWidgets('without the permission of the operator it says so', (
    tester,
  ) async {
    await open(tester, () => _settings(available: false));
    await tapKey(tester, 'review-provider-own');
    expect(find.textContaining('the operator allows it for each'), findsOne);
    expect(find.textContaining('openlog-reviewer sign-in'), findsNothing);
    await tapKey(tester, 'review-enabled');
    await tapKey(tester, 'review-agree');
    expect(save(tester).onPressed, isNull);
    expect(find.textContaining('has to allow the reviewer'), findsOne);
  });

  testWidgets('the sign-in is a command, and the page sees it happen', (
    tester,
  ) async {
    var signedIn = false;
    final s = await open(
      tester,
      () => own(
        problem: signedIn ? '' : 'signed_out',
        reviewers: [_reviewer(state: signedIn ? 'ready' : 'signed_out')],
      ),
    );
    expect(find.text('Nobody is signed in'), findsOneWidget);
    expect(
      find.text('sudo docker exec -it 4c910fa7e020 openlog-reviewer sign-in'),
      findsOneWidget,
    );
    expect(find.textContaining('grace@example.com'), findsOneWidget);
    await type(tester, 'review-limit', '30');

    signedIn = true;
    await tester.pump(const Duration(seconds: 3));
    await tester.pumpAndSettle();
    expect(find.text('Ready'), findsOneWidget);
    expect(find.byKey(const Key('reviewer-sign-in')), findsNothing);
    // What was typed stays, and nobody asks again once it works.
    expect(find.text('30'), findsOneWidget);
    final asked = s.requests.length;
    await tester.pump(const Duration(seconds: 10));
    expect(s.requests, hasLength(asked));
  });

  testWidgets('a name that is no container gives no command', (tester) async {
    await open(
      tester,
      () => own(
        problem: 'signed_out',
        reviewers: [_reviewer(state: 'signed_out', instance: r'$(id)')],
      ),
    );
    expect(find.textContaining('docker exec'), findsNothing);
    expect(
      find.textContaining('in the container of the reviewer'),
      findsOneWidget,
    );
  });

  testWidgets('the test is made by the reviewer and its end is shown', (
    tester,
  ) async {
    Map<String, Object?>? test;
    final s = await open(tester, () => own(reviewers: [_reviewer(test: test)]));
    test = _test(finished: null);
    await tapKey(tester, 'reviewer-test');
    expect(s.changes, ['POST security/review-settings/test']);
    expect(find.text('The test runs…'), findsOneWidget);
    expect(
      tester
          .widget<OutlinedButton>(find.byKey(const Key('reviewer-test')))
          .onPressed,
      isNull,
    );

    test = _test();
    await tester.pump(const Duration(seconds: 3));
    await tester.pumpAndSettle();
    expect(
      find.text('It works: model-x answered in 2.1 seconds.'),
      findsOneWidget,
    );
  });

  testWidgets('a test that failed says why', (tester) async {
    await open(
      tester,
      () => own(
        reviewers: [_reviewer(test: _test(error: 'tool_limit'))],
      ),
    );
    expect(find.textContaining('has reached its usage limit'), findsOne);
  });

  for (final state in ['install_failed', 'signed_out']) {
    testWidgets('$state fits on the smallest phone in Turkish', (tester) async {
      await open(
        tester,
        () => own(
          problem: state,
          reviewers: [
            _reviewer(
              state: state,
              instance: 'openlog-reviewer-7d9c5b6f4-x2x9k',
            ),
          ],
        ),
        locale: 'tr',
      );
      tester.view.physicalSize = const Size(320 * 2, 2400 * 2);
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(find.textContaining('kubectl exec'), findsOneWidget);
    });
  }
}
