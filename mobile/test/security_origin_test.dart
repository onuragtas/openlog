// DMARC reports and the origin of programs (D-176): the rules, with the values
// of web/src/lib/program-origin.test.ts, and the two tabs.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/security_origin.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';
import 'package:openlog_mobile/src/ui/security_dmarc_body.dart';
import 'package:openlog_mobile/src/ui/security_origin_body.dart';

const _at = '2027-01-01T10:00:00Z';

Map<String, Object?> _build({
  bool accepted = false,
  String commit = '0123456789abcdef',
}) => {
  'id': 'b1',
  'job': 'acme/shop',
  'build': '42',
  'commit': commit,
  'built_at': _at,
  'received_at': _at,
  'accepted': accepted,
  'note': accepted ? 'by hand' : '',
  'sent_by': 'ada@example.com',
  'artifacts': 2,
};

Map<String, Object?> _program(
  String name,
  String verdict, {
  Object? build,
  Object? previous,
  String skipped = '',
}) => {
  'host_id': 'h1',
  'host_name': 'web-1',
  'kind': 'program',
  'name': name,
  'reference': name,
  'hash': 'a' * 64,
  'used_by': ['shop.service'],
  'size': 1,
  'skipped': skipped,
  'since': _at,
  'verdict': verdict,
  'reported_at': _at,
  'build': build,
  'previous_build': previous,
};

Map<String, Object?> _origin(String state) => {
  'state': state,
  'paths': ['/opt/*/*'],
  'image_prefixes': <String>[],
  'verdicts': {'unknown': 1, 'changed': 1, 'match': 1},
  'hosts': 2,
  'silent_hosts': 1,
  'builds': 3,
  'last_build_at': _at,
  'builds_silent': false,
};

final _domain = {
  'domain': 'shop.example',
  'policy': 'none',
  'sub_policy': '',
  'percent': 100,
  'reports': 4,
  'reporters': 2,
  'from': _at,
  'to': _at,
  'current': true,
  'messages': 10000,
  'passed': 9999,
  'sources': 2,
  'unauthorized': 1,
  'ready_for_reject': false,
};

final _dmarc = {
  'min_messages': 10,
  'secrets_configured': true,
  'mailbox': {
    'host': 'imap.shop.example',
    'username': 'dmarc@shop.example',
    'folder': 'INBOX',
    'password_set': true,
    'password_unreadable': false,
    'last_read_at': _at,
    'last_ok_at': _at,
    'last_error': '',
    'next_read_at': _at,
    'last_result': {
      'mails': 3,
      'added': 1,
      'duplicate': 1,
      'old': 0,
      'no_report': 0,
      'full': 0,
      'unproven': 1,
      'unproven_domains': ['other.example'],
    },
  },
  'domains': [_domain],
};

final _detail = {
  'domain': _domain,
  'sources': [
    {
      'address': '192.0.2.66',
      'name': '',
      'owner': '<b>Net</b>',
      'messages': 40,
      'spf_passed': 0,
      'dkim_passed': 0,
      'passed': 0,
      'last_seen_at': _at,
      'allowed': false,
      'unauthorized': true,
    },
  ],
  'allowed': <Object?>[],
};

(Sections, List<http.Request>) _sections(
  (int, Object?) Function(http.Request r) answer,
) {
  final requests = <http.Request>[];
  final s = Sections(
    client: OpenlogClient(
      baseUrl: 'http://openlog.test',
      httpClient: MockClient((r) async {
        requests.add(r);
        final (status, body) = answer(r);
        return body == null
            ? http.Response('', status)
            : http.Response.bytes(utf8.encode(jsonEncode(body)), status);
      }),
    ),
  );
  addTearDown(s.dispose);
  return (s, requests);
}

SessionController _session(Role role) =>
    SessionController(store: MemoryTokenStore())
      ..me = Me(
        auth: MeAuth.device,
        user: const User(
          id: 'u1',
          email: 'ada@example.com',
          name: 'Ada',
          emailVerified: true,
          language: UserLanguage.en,
        ),
        role: role,
        organizations: const [],
      );

Future<void> _show(
  WidgetTester tester,
  Widget body, {
  String locale = 'en',
}) async {
  await tester.binding.setSurfaceSize(const Size(420, 3200));
  addTearDown(() => tester.binding.setSurfaceSize(null));
  await tester.pumpWidget(
    MaterialApp(
      localizationsDelegates: L.localizationsDelegates,
      supportedLocales: L.supportedLocales,
      locale: Locale(locale),
      home: Scaffold(body: body),
    ),
  );
  await tester.pumpAndSettle();
}

(int, Object?) _answer(http.Request r, {String state = 'preview'}) => switch ((
  r.method,
  r.url.path,
)) {
  ('GET', '/api/v1/security/origin') => (200, _origin(state)),
  ('PUT', '/api/v1/security/origin/settings') => (200, _origin('on')),
  ('GET', '/api/v1/security/origin/programs') => (
    200,
    {
      'programs': [
        _program('/opt/shop/api', 'changed', previous: _build()),
        _program('/opt/py/<b>x</b>', 'unchecked', skipped: 'interpreter'),
        _program('/opt/a/b', 'match', build: _build(accepted: true)),
      ],
      'total': 3,
      'has_more': false,
    },
  ),
  ('POST', '/api/v1/security/origin/accept') => (200, {'accepted': 2}),
  ('GET', '/api/v1/security/builds') => (
    200,
    {
      'builds': [_build()],
      'total': 1,
      'has_more': false,
    },
  ),
  ('GET', '/api/v1/security/dmarc') => (200, _dmarc),
  ('PUT', '/api/v1/security/dmarc/settings') => (200, _dmarc),
  ('POST', '/api/v1/security/dmarc/read') => (202, null),
  (_, '/api/v1/security/dmarc/domains/shop.example') => (200, _detail),
  (_, '/api/v1/security/dmarc/domains/shop.example/allowed') => (200, _detail),
  _ => (
    404,
    {
      'error': {'code': 'not_found', 'message': 'no such endpoint'},
    },
  ),
};

void main() {
  test('counts what is or would be a finding', () {
    expect(
      wrongCount({'unknown': 2, 'changed': 1, 'waiting': 5, 'match': 9}),
      3,
    );
    expect(wrongCount({}), 0);
  });

  test('names a build', () {
    expect(
      buildLabel(SecurityBuild.fromJson(_build())),
      'acme/shop #42 (0123456789ab)',
    );
    expect(
      buildLabel(SecurityBuild.fromJson(_build(commit: ''))),
      'acme/shop #42',
    );
  });

  test('reads one entry per line or comma', () {
    expect(entries(' /opt/*/*\n\n/srv/**, /opt/*/* '), ['/opt/*/*', '/srv/**']);
  });

  test('never rounds a failure away', () {
    expect(passShare(9999, 10000), 99.9);
    expect(passShare(10, 10), 100);
    expect(passShare(0, 0), null);
  });

  testWidgets('the origin tab shows what would be reported', (tester) async {
    final (s, requests) = _sections(_answer);
    await _show(
      tester,
      SecurityOriginBody(
        session: _session(Role.admin),
        sections: s,
        active: true,
      ),
    );
    expect(find.text('2 programs or images would be findings'), findsOneWidget);
    expect(find.textContaining('has not said for 3 hours'), findsOneWidget);
    expect(find.text('Before: acme/shop #42 (0123456789ab)'), findsOneWidget);
    expect(find.text('/opt/py/<b>x</b>'), findsOneWidget);
    expect(find.textContaining('its code is not one file'), findsWidgets);
    expect(find.text('Accepted by ada@example.com: by hand'), findsOneWidget);

    await tester.tap(find.byKey(const Key('origin-verdict-unknown')));
    await tester.pumpAndSettle();
    expect(requests.last.url.queryParameters['verdict'], 'unknown');

    // Accepting needs a reason and is asked once more.
    final accept = find.byKey(const Key('origin-accept'));
    expect(tester.widget<TextButton>(accept).onPressed, isNull);
    await tester.enterText(
      find.byKey(const Key('origin-reason')),
      'built before',
    );
    await tester.pump();
    await tester.tap(accept);
    await tester.pumpAndSettle();
    expect(requests.where((r) => r.method == 'POST'), isEmpty);
    await tester.tap(find.byKey(const Key('security-confirm')));
    await tester.pumpAndSettle();
    expect(jsonDecode(requests.firstWhere((r) => r.method == 'POST').body), {
      'reason': 'built before',
    });
    expect(find.text('2 accepted.'), findsOneWidget);
  });

  testWidgets('switching findings on says how many it opens', (tester) async {
    final (s, requests) = _sections(_answer);
    await _show(
      tester,
      SecurityOriginBody(
        session: _session(Role.admin),
        sections: s,
        active: true,
      ),
    );
    await tester.tap(find.byKey(const Key('origin-settings')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('origin-state-on')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('origin-save')));
    await tester.pumpAndSettle();
    expect(find.textContaining('This opens 2 findings now'), findsOneWidget);
    expect(requests.where((r) => r.method == 'PUT'), isEmpty);
    await tester.tap(find.byKey(const Key('security-confirm')));
    await tester.pumpAndSettle();
    expect(jsonDecode(requests.firstWhere((r) => r.method == 'PUT').body), {
      'state': 'on',
      'paths': ['/opt/*/*'],
      'image_prefixes': <String>[],
    });
    expect(find.byKey(const Key('origin-save')), findsNothing);
  });

  testWidgets('the e-mail tab shows domains and never the password', (
    tester,
  ) async {
    final (s, requests) = _sections(_answer);
    await _show(
      tester,
      SecurityDmarcBody(
        session: _session(Role.admin),
        sections: s,
        active: true,
      ),
      locale: 'tr',
    );
    expect(find.text('1 bilinmeyen gönderici'), findsOneWidget);
    expect(find.textContaining('%99,9'), findsOneWidget);
    expect(find.textContaining('other.example'), findsOneWidget);
    await tester.tap(find.byKey(const Key('dmarc-read')));
    await tester.pumpAndSettle();
    expect(find.text('Bir dakika içinde okunur.'), findsOneWidget);

    await tester.tap(find.byKey(const Key('dmarc-settings')));
    await tester.pumpAndSettle();
    FilledButton save() =>
        tester.widget<FilledButton>(find.byKey(const Key('dmarc-save')));
    expect(save().onPressed, isNotNull); // the stored password is kept
    await tester.enterText(
      find.byKey(const Key('dmarc-host')),
      'imap.other.example',
    );
    await tester.pump();
    expect(save().onPressed, isNull); // it is for the old server only
    await tester.enterText(find.byKey(const Key('dmarc-password')), 'pw');
    await tester.pump();
    await tester.tap(find.byKey(const Key('dmarc-save')));
    await tester.pumpAndSettle();
    final sent = jsonDecode(requests.firstWhere((r) => r.method == 'PUT').body);
    expect(sent['mailbox']['host'], 'imap.other.example');
    expect(sent['mailbox']['password'], 'pw');
  });

  testWidgets('a sender of a domain is allowed', (tester) async {
    final (s, requests) = _sections(_answer);
    await _show(
      tester,
      SecurityDmarcBody(
        session: _session(Role.admin),
        sections: s,
        active: true,
      ),
    );
    await tester.tap(find.byKey(const Key('dmarc-domain-shop.example')));
    await tester.pumpAndSettle();
    expect(find.text('Unknown sender'), findsOneWidget);
    expect(find.text('<b>Net</b>'), findsOneWidget);
    await tester.tap(find.byKey(const Key('dmarc-allow-192.0.2.66')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('dmarc-allow')));
    await tester.pumpAndSettle();
    expect(jsonDecode(requests.firstWhere((r) => r.method == 'POST').body), {
      'network': '192.0.2.66',
      'note': '',
    });
  });

  testWidgets('an older server is not an error', (tester) async {
    final (s, _) = _sections(
      (r) => (
        404,
        {
          'error': {'code': 'not_found', 'message': 'no such endpoint'},
        },
      ),
    );
    await _show(
      tester,
      Column(
        children: [
          Expanded(
            child: SecurityOriginBody(
              session: _session(Role.admin),
              sections: s,
              active: true,
            ),
          ),
          Expanded(
            child: SecurityDmarcBody(
              session: _session(Role.admin),
              sections: s,
              active: true,
            ),
          ),
        ],
      ),
    );
    expect(find.byKey(const Key('not-offered')), findsNWidgets(2));
  });
}
