// Which ports the internet reaches: what is not allowed comes first, what a
// host is called is text, and a port that is none is not sent.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/security_exposure.dart';
import 'package:openlog_mobile/src/ui/security_exposure_screen.dart';

Map<String, Object?> _address(String address, Map<String, Object?> more) => {
  'address': address,
  'host_id': 'h1',
  'name': 'web-1',
  'source': 'host',
  'asked_at': '2027-01-05T10:00:00Z',
  'answered_at': '2027-01-05T10:00:00Z',
  'known': true,
  'ports': <int>[],
  'cves': <String>[],
  'tags': <String>[],
  'error': '',
  ...more,
};

void main() {
  test('ports are read as on the web', () {
    expect(parsePorts('443, 22 80,22'), [22, 80, 443]);
    expect(parsePorts(''), isEmpty);
    for (final bad in ['0', '70000', 'ssh', '80-90', '1.5']) {
      expect(parsePorts(bad), isNull, reason: bad);
    }
    expect(exposedPorts([22, 443, 5432], [22, 443]), [
      (5432, false),
      (22, true),
      (443, true),
    ]);
  });

  late List<Object?> sent;

  Future<void> open(WidgetTester tester, {int status = 200}) async {
    tester.view.physicalSize = const Size(1080, 4200);
    addTearDown(tester.view.reset);
    sent = [];
    var ports = [22, 80, 443];
    await tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: L.localizationsDelegates,
        supportedLocales: L.supportedLocales,
        home: SecurityExposureScreen(
          baseUrl: 'http://openlog.test',
          client: OpenlogClient(
            baseUrl: 'http://openlog.test',
            httpClient: MockClient((r) async {
              http.Response answer(int status, Object? body) =>
                  http.Response.bytes(utf8.encode(jsonEncode(body)), status);
              if (status != 200) {
                return answer(status, {
                  'error': {'code': 'not_found', 'message': 'no such endpoint'},
                });
              }
              if (r.method == 'PUT') {
                final body = jsonDecode(r.body) as Map<String, Object?>;
                sent.add(body);
                if ((body['addresses']! as List).contains('10.0.0.1')) {
                  return answer(400, {
                    'error': {
                      'code': 'invalid_argument',
                      'message': '"10.0.0.1" is not one public IP address',
                    },
                  });
                }
                ports = (body['allowed_ports']! as List).cast<int>();
              }
              return answer(200, {
                'enabled': true,
                'allowed': true,
                'index_url': 'https://index.example.com',
                'addresses': <String>[],
                'allowed_ports': ports,
                'results': [
                  _address('192.0.2.10', {
                    'name': '<b>db-1</b>',
                    'ports': [22, 5432],
                  }),
                  _address('192.0.2.20', {
                    'answered_at': null,
                    'error': 'the index answered 503',
                  }),
                ],
              });
            }),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
  }

  testWidgets('shows the addresses and saves what is allowed', (tester) async {
    await open(tester);
    expect(find.text('<b>db-1</b>'), findsOneWidget);
    expect(find.text('5432'), findsOneWidget);
    expect(find.text('the index answered 503'), findsOneWidget);
    expect(find.textContaining('https://index.example.com'), findsOneWidget);

    await tester.enterText(find.byKey(const Key('exposure-ports')), '22, x');
    await tester.pump();
    await tester.tap(find.byKey(const Key('exposure-save')));
    await tester.pumpAndSettle();
    expect(sent, isEmpty);

    await tester.enterText(
      find.byKey(const Key('exposure-ports')),
      '443, 5432',
    );
    await tester.enterText(
      find.byKey(const Key('exposure-addresses')),
      '10.0.0.1',
    );
    await tester.pump();
    await tester.tap(find.byKey(const Key('exposure-save')));
    await tester.pumpAndSettle();
    expect(find.textContaining('is not one public IP address'), findsOneWidget);

    await tester.enterText(find.byKey(const Key('exposure-addresses')), '');
    await tester.tap(find.byKey(const Key('exposure-save')));
    await tester.pumpAndSettle();
    expect(sent.last, {
      'enabled': true,
      'addresses': <String>[],
      'allowed_ports': [443, 5432],
    });
  });

  testWidgets('an older server does not offer it', (tester) async {
    await open(tester, status: 404);
    expect(find.byKey(const Key('not-offered')), findsOneWidget);
  });
}
