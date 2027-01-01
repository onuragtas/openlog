// The Checks tab: a check that does not run is never shown as clean, what came
// from a database is text, and switching off asks first.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/session.dart';
import 'package:openlog_mobile/src/storage/token_store.dart';
import 'package:openlog_mobile/src/ui/security_section.dart';

Map<String, Object?> _state(Map<String, Object?> more) => {
  'status': 'ok',
  'error': '',
  'error_text': null,
  'last_run_at': '2027-01-05T10:00:00Z',
  'duration_ms': 12,
  'row_count': 0,
  'truncated': false,
  'value': null,
  'rows': <Object?>[],
  'problems': <Object?>[],
  ...more,
};

Map<String, Object?> _check(
  String id,
  String name,
  Map<String, Object?> state, {
  bool enabled = true,
}) => {
  'id': id,
  'type': 'query',
  'origin': 'console',
  'enabled': enabled,
  'version': 1,
  'definition': {
    'name': name,
    'severity': 'critical',
    'host_id': 'h1',
    'remediation': 'Stop the payouts.',
    'query': {
      'kind': 'rows',
      'database': 'shop',
      'sql': 'SELECT id, owner FROM wallet',
      'columns': [
        {'name': 'id'},
        {'name': 'owner'},
      ],
    },
  },
  'host_name': 'db-1',
  'state': state,
  'open_findings': 0,
  'created_by_email': '',
  'updated_by_email': '',
  'created_at': '2027-01-01T10:00:00Z',
  'updated_at': '2027-01-01T10:00:00Z',
};

void main() {
  late List<http.Request> requests;
  late bool off;

  Future<void> open(
    WidgetTester tester, {
    String locale = 'en',
    bool older = false,
  }) async {
    requests = [];
    off = false;
    final sections = Sections(
      client: OpenlogClient(
        baseUrl: 'http://openlog.test',
        httpClient: MockClient((r) async {
          requests.add(r);
          http.Response answer(int status, Object? body) =>
              http.Response.bytes(utf8.encode(jsonEncode(body)), status);
          final found = _check(
            'wallet',
            'Balance does not match',
            _state({
              'status': 'violated',
              'row_count': 2,
              'rows': [
                {
                  'values': ['17', '<b>ada</b>'],
                },
              ],
            }),
            enabled: !off,
          );
          if (!r.url.path.startsWith('/api/v1/security/checks') || older) {
            return answer(404, {
              'error': {'code': 'not_found', 'message': 'no such endpoint'},
            });
          }
          if (r.method == 'PUT') {
            off = true;
            return http.Response('', 204);
          }
          if (r.url.path.endsWith('/wallet')) {
            return answer(200, {
              ...found,
              'versions': <Object?>[],
              'runs': [
                {
                  'version': 1,
                  'status': 'ok',
                  'error': '',
                  'row_count': 0,
                  'value': null,
                  'runs': 540,
                  'first_at': '2027-01-03T10:00:00Z',
                  'last_at': '2027-01-05T09:00:00Z',
                  'duration_ms': 9,
                },
              ],
            });
          }
          return answer(200, {
            'can_manage': false,
            'checks': [
              found,
              _check(
                'admins',
                'New administrator',
                _state({
                  'status': 'error',
                  'error': 'sqlstate_42501',
                  'error_text': {
                    'en': 'The account may not read this table.',
                    'tr': 'Hesap bu tabloyu okuyamaz.',
                  },
                }),
              ),
            ],
          });
        }),
      ),
    );
    addTearDown(sections.dispose);
    await tester.binding.setSurfaceSize(const Size(420, 2600));
    addTearDown(() => tester.binding.setSurfaceSize(null));
    await tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: L.localizationsDelegates,
        supportedLocales: L.supportedLocales,
        locale: Locale(locale),
        home: Scaffold(
          body: SecuritySection(
            session: SessionController(store: MemoryTokenStore())
              ..me = Me(
                auth: MeAuth.device,
                user: const User(
                  id: 'u1',
                  email: 'ada@example.com',
                  name: 'Ada',
                  emailVerified: true,
                  language: UserLanguage.en,
                ),
                role: Role.admin,
                organizations: const [],
              ),
            sections: sections,
            active: true,
            onTab: (_) {},
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    await tester.ensureVisible(find.byKey(const Key('security-tab-checks')));
    await tester.tap(find.byKey(const Key('security-tab-checks')));
    await tester.pumpAndSettle();
  }

  testWidgets('a check that does not run says why', (tester) async {
    await open(tester, locale: 'tr');
    expect(find.text('Çalışmıyor'), findsOneWidget);
    expect(
      find.text('Hesap bu tabloyu okuyamaz. sqlstate_42501'),
      findsOneWidget,
    );
    expect(find.text('Temiz'), findsNothing);
  });

  testWidgets('what was found is text, with the runs before', (tester) async {
    await open(tester);
    await tester.tap(find.text('Balance does not match'));
    await tester.pumpAndSettle();
    expect(find.text('2 rows'), findsOneWidget);
    expect(find.text('<b>ada</b>'), findsOneWidget);
    expect(find.text('owner'), findsOneWidget);
    expect(find.textContaining('540 runs'), findsOneWidget);
    expect(find.text('Stop the payouts.'), findsOneWidget);
  });

  testWidgets('switching off asks first', (tester) async {
    await open(tester);
    await tester.tap(find.byKey(const Key('security-check-off-wallet')));
    await tester.pumpAndSettle();
    expect(requests.where((r) => r.method == 'PUT'), isEmpty);
    await tester.tap(find.byKey(const Key('security-confirm')));
    await tester.pumpAndSettle();
    final put = requests.singleWhere((r) => r.method == 'PUT');
    expect(put.url.path, '/api/v1/security/checks/wallet/enabled');
    expect(jsonDecode(put.body), {'enabled': false});
    expect(find.text('Off'), findsOneWidget);
    expect(find.byKey(const Key('security-check-off-wallet')), findsNothing);
  });

  testWidgets('an older server has no such tab content', (tester) async {
    await open(tester, older: true);
    expect(find.byKey(const Key('security-check-wallet')), findsNothing);
    expect(tester.takeException(), isNull);
  });
}
