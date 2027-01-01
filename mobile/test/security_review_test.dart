// Reviews of findings with AI on the phone: asked for, waited for, read; that
// a model's words stay text, and that what was sent is read only on request.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/security_review.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';
import 'package:openlog_mobile/src/ui/security_review_section.dart';

Map<String, Object?> review(
  String id, {
  String status = 'done',
  Map<String, Object?> patch = const {},
}) => {
  'id': id,
  'finding_id': 'f1',
  'status': status,
  'automatic': false,
  'requested_by_email': 'grace@example.com',
  'requested_at': '2027-01-05T14:10:00Z',
  'started_at': null,
  'finished_at': null,
  'model': 'claude-opus-5-6',
  'language': 'en',
  'verdict': status == 'done' ? 'suspicious' : '',
  'confidence': 47,
  'summary': status == 'done'
      ? 'Most likely a test. [x](https://e.example)'
      : '',
  'reasons': [
    {
      'text': 'deploy logged in with a key.',
      'checks': [1, 2],
      'supported': true,
    },
    {
      'text': 'The address attacked others.',
      'checks': <int>[],
      'supported': false,
    },
  ],
  'todo': ['Ask deploy.'],
  'warnings': ['unsupported_reasons', 'a_warning_of_tomorrow'],
  'stated_verdict': status == 'done' ? 'suspicious' : '',
  'stated_confidence': 70,
  'suggested_note': {
    'scope': 'address',
    'scope_value': '198.51.100.7',
    'text': '198.51.100.7 is the office.',
  },
  'error_code': '',
  'error': '',
  'checks': 2,
  'requests': status == 'done' ? 3 : 0,
  'input_tokens': 41250,
  'cached_tokens': 30000,
  'output_tokens': 2100,
  ...patch,
};

Map<String, Object?> page(
  List<Object?> reviews, {
  bool active = true,
  int used = 1,
}) => {
  'active': active,
  'used_today': used,
  'daily_limit': 20,
  'reviews': reviews,
  'notes': <Object?>[],
};

(SecurityReviewsController, List<http.Request>) answering(
  (int, Object?) Function(http.Request r) answer,
) {
  final requests = <http.Request>[];
  final c = SecurityReviewsController(
    OpenlogClient(
      baseUrl: 'http://openlog.test',
      httpClient: MockClient((r) async {
        requests.add(r);
        final (status, body) = answer(r);
        return http.Response.bytes(utf8.encode(jsonEncode(body)), status);
      }),
    ),
    'f1',
  );
  addTearDown(c.dispose);
  return (c, requests);
}

Future<void> show(WidgetTester tester, Widget child) async {
  await tester.binding.setSurfaceSize(const Size(390, 1800));
  addTearDown(() => tester.binding.setSurfaceSize(null));
  await tester.pumpWidget(
    MaterialApp(
      localizationsDelegates: L.localizationsDelegates,
      supportedLocales: L.supportedLocales,
      locale: const Locale('en'),
      home: Scaffold(body: ListView(children: [child])),
    ),
  );
}

void main() {
  testWidgets('asks, polls until it is done, and shows what supports it', (
    tester,
  ) async {
    var reads = 0;
    final (c, requests) = answering((r) {
      if (r.method == 'POST' && r.url.path.endsWith('/reviews')) {
        return (202, page([review('r1', status: 'queued')]));
      }
      if (r.url.path.endsWith('/reviews/r1')) {
        return (
          200,
          review(
            'r1',
            patch: {
              'steps': [
                {
                  'n': 1,
                  'tool': 'search_logs',
                  'input': {'contains': 'deploy'},
                  'output': 'DB_PASSWORD=***',
                  'failed': false,
                  'at': '2027-01-05T14:10:00Z',
                },
              ],
            },
          ),
        );
      }
      if (r.url.path.endsWith('/review-notes')) {
        final sent = jsonDecode(r.body) as Map<String, Object?>;
        expect(sent, {
          'scope': 'address',
          'scope_value': '198.51.100.7',
          'text': '198.51.100.7 is the office.',
          'suggested': true,
        });
        return (
          201,
          {
            ...sent,
            'id': 'n1',
            'host_name': '',
            'created_by_email': 'grace@example.com',
            'created_at': '2027-01-05T14:10:00Z',
            'updated_at': '2027-01-05T14:10:00Z',
          },
        );
      }
      return switch (reads++) {
        0 => (200, page([])),
        1 => (200, page([review('r1', status: 'running')])),
        _ => (200, page([review('r1')])),
      };
    });
    await show(tester, ReviewSection(controller: c));
    await c.refresh();
    await tester.pumpAndSettle();
    await tester.pump(const Duration(seconds: 30));
    expect(requests, hasLength(1), reason: 'nothing runs, so nothing is asked');

    await tester.tap(find.byKey(const Key('review-ask')));
    await tester.pumpAndSettle();
    expect(find.text('Waiting to start…'), findsOneWidget);
    expect(c.canAsk, isFalse);
    await tester.pump(const Duration(seconds: 3));
    await tester.pumpAndSettle();
    expect(find.textContaining('2 checks made'), findsOneWidget);
    await tester.pump(const Duration(seconds: 3));
    await tester.pumpAndSettle();
    expect(find.text('Suspicious'), findsOneWidget);
    expect(find.text('Confidence 47% · 2 checks made'), findsOneWidget);
    expect(
      find.text('Most likely a test. [x](https://e.example)'),
      findsOneWidget,
    );
    expect(find.text('(check 1, 2)'), findsOneWidget);
    expect(find.text('no check behind this'), findsOneWidget);
    expect(find.text('a_warning_of_tomorrow'), findsOneWidget);
    expect(
      find.textContaining(
        '41\u{202f}250 tokens read (30\u{202f}000 from the cache), 2\u{202f}100',
      ),
      findsOneWidget,
    );
    final before = requests.length;
    await tester.pump(const Duration(seconds: 30));
    expect(requests, hasLength(before));

    await tester.tap(find.byKey(const Key('review-sent-r1')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('review-step-r1-1')));
    await tester.pumpAndSettle();
    expect(find.text('DB_PASSWORD=***'), findsOneWidget);

    await tester.tap(find.byKey(const Key('review-note-r1')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('security-confirm')));
    await tester.pumpAndSettle();
    expect(find.text('The note was added.'), findsOneWidget);
    expect(find.byKey(const Key('review-note-r1')), findsNothing);
  });

  testWidgets('off, at the limit, failed, and an older server', (tester) async {
    var answer = (200, page([], active: false) as Object?);
    final (c, _) = answering((_) => answer);
    await show(tester, ReviewSection(controller: c));
    await c.refresh();
    await tester.pumpAndSettle();
    expect(
      find.textContaining('Reviews with AI are switched off'),
      findsOneWidget,
    );
    expect(find.byKey(const Key('review-ask')), findsNothing);

    answer = (200, page([], used: 20));
    await c.refresh();
    await tester.pumpAndSettle();
    expect(c.canAsk, isFalse);
    expect(
      find.text('The limit of 20 reviews in 24 hours is reached.'),
      findsOneWidget,
    );

    answer = (
      200,
      page([
        review('r1', status: 'failed', patch: {'error_code': 'billing'}),
      ]),
    );
    await c.refresh();
    await tester.pumpAndSettle();
    expect(
      find.text('The review failed. The Anthropic account has no credit.'),
      findsOneWidget,
    );

    // The reviewer of the installation is not there: said before asking.
    answer = (200, {...page([]), 'problem': 'no_reviewer'});
    await c.refresh();
    await tester.pumpAndSettle();
    expect(c.canAsk, isFalse);
    expect(
      find.text('A review cannot be asked for now. No reviewer is connected.'),
      findsOneWidget,
    );
    answer = (200, {...page([]), 'problem': ''});
    await c.refresh();
    await tester.pumpAndSettle();
    expect(c.canAsk, isTrue);
    expect(find.byKey(const Key('review-problem')), findsNothing);

    answer = (
      404,
      {
        'error': {'code': 'not_found', 'message': 'no such endpoint'},
      },
    );
    final (old, _) = answering((_) => answer);
    await show(tester, ReviewSection(controller: old));
    await old.refresh();
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('review-section')), findsNothing);
  });

  testWidgets('the state of the settings, without a way to change them', (
    tester,
  ) async {
    final settings = <String, Object?>{
      'enabled': true,
      'active': true,
      'automatic': true,
      'questions': true,
      'model': 'claude-opus-5-6',
      'language': 'en',
      'daily_limit': 20,
      'used_today': 3,
      'api_key_set': true,
      'api_key_set_at': null,
      'api_key_set_by_email': 'grace@example.com',
      'api_key_unreadable': false,
      'consent_version': 1,
      'required_consent_version': 1,
      'consent_email': 'grace@example.com',
      'consent_at': null,
      'models': [
        {'id': 'claude-opus-5-6', 'name': 'Claude Opus 5.6'},
      ],
      'secrets_configured': true,
      'gateway': false,
    };
    final sections = Sections(
      client: OpenlogClient(
        baseUrl: 'http://openlog.test',
        httpClient: MockClient((r) async {
          Map<String, Object?> question({bool steps = false}) => {
            'id': 'q1',
            'question': 'who logged in?',
            'follows_id': '',
            'channel': 'ops',
            'asked_by_email': 'grace@example.com',
            'asked_at': '2027-01-05T14:10:00Z',
            'finished_at': null,
            'status': 'done',
            'model': 'claude-opus-5-6',
            'answer': 'Only deploy. [x](https://e.example)',
            'facts': [
              {
                'text': 'deploy used a key.',
                'checks': [1],
                'supported': true,
              },
            ],
            'warnings': ['instructions_in_data'],
            'error_code': '',
            'error': '',
            'checks': 1,
            'requests': 2,
            'input_tokens': 10,
            'cached_tokens': 0,
            'output_tokens': 5,
            if (steps)
              'steps': [
                {
                  'n': 0,
                  'tool': '',
                  'input': <String, Object?>{},
                  'output': 'the text',
                  'failed': false,
                  'at': '2027-01-05T14:10:00Z',
                },
              ],
          };
          final body = switch (r.url.path.split('/').last) {
            'review-settings' => settings,
            'questions' => {
              'questions': [question()],
              'total': 1,
              'has_more': false,
            },
            _ => question(steps: true),
          };
          return http.Response(jsonEncode(body), 200);
        }),
      ),
    );
    addTearDown(sections.dispose);
    final c = sections.securityReviewSettings;
    await show(
      tester,
      ReviewStatus(
        controller: c,
        session: SessionController(store: MemoryTokenStore()),
        sections: sections,
      ),
    );
    await c.refresh();
    await tester.pumpAndSettle();
    expect(find.text('On. Model: Claude Opus 5.6'), findsOneWidget);
    expect(
      find.text('3 of 20 reviews used in the last 24 hours'),
      findsOneWidget,
    );
    expect(find.text('Agreed by grace@example.com'), findsOneWidget);
    expect(find.text('Questions from Telegram are answered.'), findsOneWidget);

    settings
      ..['provider'] = 'own'
      ..['own'] = {
        'set_up': true,
        'available': true,
        'problem': 'signed_out',
        'reviewers': <Object?>[],
        'consent_version': 1,
        'required_consent_version': 1,
        'consent_email': 'ada@example.com',
        'consent_at': null,
      };
    await c.refresh();
    await tester.pumpAndSettle();
    expect(
      find.text('On, with a reviewer on the server of openlog'),
      findsOneWidget,
    );
    expect(find.text('Nobody is signed in'), findsOneWidget);
    expect(find.text('Agreed by ada@example.com'), findsOneWidget);

    await tester.tap(find.byKey(const Key('review-questions')));
    await tester.pumpAndSettle();
    expect(find.text('who logged in?'), findsOneWidget);
    expect(find.text('Only deploy. [x](https://e.example)'), findsOneWidget);
    expect(find.textContaining('tries to instruct a reviewer'), findsOneWidget);
    await tester.tap(find.byKey(const Key('question-sent-q1')));
    await tester.pumpAndSettle();
    expect(find.text('0. The question'), findsOneWidget);
    expect(find.text('(check 1)'), findsOneWidget);
  });

  test('every verdict of the server has a name', () {
    expect(
      SecurityReviewVerdict.values
          .map((v) => v.wire)
          .where((w) => w.isNotEmpty && w != 'unknown')
          .toSet(),
      reviewVerdicts.toSet(),
    );
  });
}
