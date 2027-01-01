// Reviews with AI on a phone: nothing is switched on without the whole text
// about what is sent, and the key goes in only.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/security_review.dart';
import 'package:openlog_mobile/src/security_setup.dart';
import 'package:openlog_mobile/src/ui/review_settings_screen.dart';

import 'setup_harness.dart';

const _at = '2027-01-01T10:00:00Z';

Map<String, Object?> _settings({
  bool enabled = false,
  bool key = true,
  int consent = 0,
}) => {
  'enabled': enabled,
  'active': enabled,
  'automatic': false,
  'questions': false,
  'model': 'model-a',
  'language': 'en',
  'daily_limit': 20,
  'used_today': 3,
  'api_key_set': key,
  'api_key_set_at': key ? _at : null,
  'api_key_set_by_email': key ? 'ada@example.com' : '',
  'api_key_unreadable': false,
  'consent_version': consent,
  'required_consent_version': 2,
  'consent_email': consent > 0 ? 'ada@example.com' : '',
  'consent_at': consent > 0 ? _at : null,
  'models': [
    {'id': 'model-a', 'name': 'Model A'},
    {'id': 'model-b', 'name': 'Model B'},
  ],
  'secrets_configured': true,
  'gateway': false,
};

Map<String, Object?> _note(String id, String text) => {
  'id': id,
  'scope': 'host',
  'scope_value': 'h1',
  'host_name': 'web-1',
  'text': text,
  'suggested': false,
  'created_by_email': 'ada@example.com',
  'created_at': _at,
  'updated_at': _at,
};

void main() {
  Future<void> open(
    WidgetTester tester,
    SetupServer s, {
    String locale = 'en',
  }) => showSetup(
    tester,
    s,
    locale: locale,
    ReviewSettingsScreen(
      session: s.session,
      client: s.client,
      controller: SecurityReviewSettingsController(s.client),
    ),
  );
  FilledButton save(WidgetTester tester) =>
      tester.widget(find.byKey(const Key('review-save')));

  testWidgets('switching on needs the consent, all of it on the screen', (
    tester,
  ) async {
    final s = SetupServer((r) => (200, _settings()));
    await open(tester, s);
    expect(find.byKey(const Key('review-consent')), findsNothing);
    await tapKey(tester, 'review-enabled');
    expect(
      find.descendant(
        of: find.byKey(const Key('review-consent')),
        matching: find.textContaining('• '),
      ),
      findsNWidgets(6),
    );
    expect(save(tester).onPressed, isNull);
    await tapKey(tester, 'review-agree');
    await tapAndBeAsked(tester, 'review-save');
    await confirmPassword(tester);
    final sent = s.bodyOf('PUT security/review-settings');
    expect(sent['consent_version'], 2);
    expect(sent['enabled'], true);
    expect(sent.containsKey('api_key'), isFalse); // the stored one stays
  });

  testWidgets('an older consent is asked for again', (tester) async {
    final s = SetupServer(
      (r) => (200, _settings(enabled: true, consent: 1)),
      elevated: true,
    );
    await open(tester, s);
    await tapKey(tester, 'review-enabled');
    expect(find.byKey(const Key('review-consent')), findsOneWidget);
  });

  testWidgets('the key is sent, cleared, and removing it asks', (tester) async {
    final s = SetupServer(
      (r) => (200, _settings(enabled: true, consent: 2)),
      elevated: true,
    );
    await open(tester, s);
    await type(tester, 'review-key', ' sk-ant-new ');
    await tapKey(tester, 'review-save');
    expect(s.bodyOf('PUT security/review-settings')['api_key'], 'sk-ant-new');
    expect(find.text(' sk-ant-new '), findsNothing);

    await tapKey(tester, 'review-key-remove');
    await tapKey(tester, 'review-save');
    expect(s.changes, hasLength(1));
    await tapKey(tester, 'security-confirm');
    final sent = s.bodyOf('PUT security/review-settings');
    expect(sent['api_key'], '');
    expect(sent['enabled'], false);
  });

  testWidgets('the test of the connection says what went wrong', (
    tester,
  ) async {
    final s = SetupServer(elevated: true, (r) {
      if (r.method == 'POST') {
        return (
          200,
          {
            'ok': false,
            'model': 'model-a',
            'milliseconds': 300,
            'error_code': 'auth',
            'error': 'HTTP 401',
          },
        );
      }
      return (200, _settings(consent: 2));
    });
    await open(tester, s);
    await tapKey(tester, 'review-test');
    expect(
      find.textContaining('Anthropic does not accept the API key.'),
      findsOneWidget,
    );
    expect(find.textContaining('HTTP 401'), findsOneWidget);
  });

  testWidgets('a limit out of range cannot be saved', (tester) async {
    final s = SetupServer((r) => (200, _settings(consent: 2)), elevated: true);
    await open(tester, s);
    await type(tester, 'review-limit', '501');
    expect(save(tester).onPressed, isNull);
  });

  testWidgets('notes are added, changed and deleted', (tester) async {
    final s = SetupServer(elevated: true, (r) {
      if (r.method == 'GET') {
        return (
          200,
          {
            'notes': [_note('n1', 'The backup logs in at 03:00')],
            'max_notes': 200,
          },
        );
      }
      return r.method == 'DELETE' ? (204, null) : (200, _note('n1', 'x'));
    });
    await showSetup(
      tester,
      s,
      ReviewNotesScreen(
        session: s.session,
        controller: ReviewNotesController(s.client),
      ),
    );
    expect(find.text('The backup logs in at 03:00'), findsOneWidget);
    await tapKey(tester, 'note-add');
    await type(tester, 'note-text', 'Port scans come from our own scanner');
    await tapKey(tester, 'note-save');
    expect(s.bodyOf('POST security/review-notes'), {
      'scope': 'organization',
      'scope_value': '',
      'text': 'Port scans come from our own scanner',
      'suggested': false,
    });
    await tapKey(tester, 'note-edit-n1');
    await type(tester, 'note-text', 'The backup logs in at 04:00');
    await tapKey(tester, 'note-save');
    expect(s.bodyOf('PUT security/review-notes/n1')['scope_value'], 'h1');
    await tapKey(tester, 'note-delete-n1');
    expect(s.changes, hasLength(2));
    await tapKey(tester, 'security-confirm');
    expect(s.changes.last, 'DELETE security/review-notes/n1');
  });

  testWidgets('it fits on the smallest phone in Turkish', (tester) async {
    final s = SetupServer((r) => (200, _settings()));
    await open(tester, s, locale: 'tr');
    await tapKey(tester, 'review-enabled');
    tester.view.physicalSize = const Size(320 * 2, 568 * 2);
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);
  });
}
