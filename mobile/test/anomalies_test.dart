// Sudden changes on a phone: the list, one with its curve, and the settings,
// in both languages and with larger text.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/l10n/app_localizations_en.dart';
import 'package:openlog_mobile/l10n/app_localizations_tr.dart';
import 'package:openlog_mobile/src/anomalies.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/percent.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/ui/anomalies_screen.dart';

import 'phone.dart';
import 'setup_harness.dart';

const _began = '2027-01-01T10:00:00Z';

Map<String, Object?> row(
  String id, {
  String area = 'service',
  Map<String, Object?> subject = const {
    'type': 'service',
    'id': 'checkout',
    'name': 'checkout',
    'environment': 'production',
  },
  String signal = 'response_time',
  String direction = 'up',
  double value = 1240,
  String unit = 'ms',
  String? ended,
  String? reason,
  List<String> related = const [],
  Object? deployment,
}) => {
  'id': id,
  'area': area,
  'subject': subject,
  'signal': signal,
  'direction': direction,
  'state': ended == null ? 'active' : 'ended',
  'severity': 'warning',
  'value': value,
  'normal_low': 120.0,
  'normal_high': 410.0,
  'ratio': 5.2,
  'unit': unit,
  'started_at': _began,
  'last_seen_at': _began,
  'ended_at': ended,
  'end_reason': reason,
  'incident_id': 'i1',
  'expected': false,
  'deployment': deployment,
  'related': related,
};

const _deployment = {
  'service': 'checkout',
  'version': '1.4.2',
  'previous_version': '1.4.1',
  'at': '2027-01-01T09:55:00Z',
};

const _web1 = {'type': 'host', 'id': 'h1', 'name': 'web-1', 'environment': ''};

Map<String, Object?> settings({
  List<Object?> muted = const [
    {
      'subject': _web1,
      'signal': 'cpu',
      'created_at': _began,
      'created_by_email': 'ada@example.com',
    },
  ],
}) => {
  'enabled': true,
  'areas': ['service', 'web', 'host', 'log'],
  'sensitivity': 'normal',
  'notify': 'all',
  'muted': muted,
  'updated_at': null,
  'updated_by_email': '',
};

SetupServer server({String role = 'admin', int list = 200}) => SetupServer(
  role: role,
  elevated: true,
  (r) {
    final path = r.url.path.replaceFirst('/api/v1/', '');
    return switch ((r.method, path)) {
      ('GET', 'anomalies') when list != 200 => (
        list,
        {
          'error': {'code': 'not_found', 'message': 'not found'},
        },
      ),
      ('GET', 'anomalies') => (
        200,
        {
          'anomalies': r.url.queryParameters['state'] == 'ended'
              ? [row('a9', ended: '2027-01-01T12:00:00Z', reason: 'new_level')]
              : [
                  row('a1', related: ['a2'], deployment: _deployment),
                  row(
                    'a2',
                    area: 'host',
                    subject: _web1,
                    signal: 'cpu',
                    value: 94,
                    unit: 'percent',
                  ),
                ],
          'total': 2,
          'has_more': false,
          'coverage': {
            'watched': 42,
            'learning': 3,
            'learning_until': '2027-01-02T10:00:00Z',
            'skipped': 0,
            'state': 'behind',
            'checked_at': _began,
          },
        },
      ),
      ('GET', 'anomalies/settings') => (200, settings()),
      ('PUT', 'anomalies/settings') => (200, settings(muted: const [])),
      ('GET', 'anomalies/a1') => (
        200,
        {
          ...row('a1', related: ['a2'], deployment: _deployment),
          'series': [
            for (var i = 0; i < 90; i++)
              {
                't': DateTime.utc(
                  2027,
                  1,
                  1,
                  4,
                ).add(Duration(minutes: 5 * i)).toIso8601String(),
                'value': i == 20
                    ? null
                    : i < 72
                    ? 240.0 + i % 7 * 10
                    : 1200.0 + i % 5 * 30,
                'normal_low': i < 4 ? null : 120.0,
                'normal_high': i < 4 ? null : 410.0,
              },
          ],
          'step_seconds': 300,
          'why': ['season_weekly', 'sudden', 'something_new', 'began_first'],
          'related_anomalies': [
            row(
              'a2',
              area: 'host',
              subject: _web1,
              signal: 'cpu',
              value: 94,
              unit: 'percent',
            ),
          ],
        },
      ),
      ('POST', 'anomalies/a1/expected') => (200, row('a1')),
      _ => null,
    };
  },
);

void main() {
  tearDown(() => percentLanguage = 'en');

  for (final (locale, scale) in looks) {
    testWidgets('the list on a phone, $locale at $scale', (tester) async {
      final s = server();
      final sections = Sections(client: s.client);
      addTearDown(sections.dispose);
      await showOnPhone(
        tester,
        s,
        Scaffold(
          body: AnomaliesBody(
            session: s.session,
            sections: sections,
            active: true,
          ),
        ),
        locale: locale,
        scale: scale,
      );
      expect(
        find.text(
          locale == 'tr'
              ? 'checkout: cevap süresi arttı'
              : 'checkout: response time went up',
        ),
        findsOneWidget,
      );
      expect(find.byKey(const Key('anomalies-coverage')), findsOneWidget);
      await scrollThrough(tester);

      await tester.tap(find.byKey(const Key('anomalies-ended')));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('anomaly-a9')), findsOneWidget);
    });

    testWidgets('one change on a phone, $locale at $scale', (tester) async {
      final s = server();
      final sections = Sections(client: s.client);
      addTearDown(sections.dispose);
      await showOnPhone(
        tester,
        s,
        AnomalyScreen(session: s.session, sections: sections, anomalyId: 'a1'),
        locale: locale,
        scale: scale,
      );
      expect(find.byKey(const Key('anomaly-chart')), findsOneWidget);
      // A finger on the curve asks for that moment.
      String moment() => tester
          .widgetList<Text>(
            find.descendant(
              of: find.byKey(const Key('range-chart-moment')),
              matching: find.byType(Text),
            ),
          )
          .map((t) => t.data)
          .join(' ');
      final last = moment();
      await tester.tapAt(
        tester.getTopLeft(find.byKey(const Key('anomaly-chart'))) +
            const Offset(40, 120),
      );
      await tester.pump();
      expect(moment(), isNot(last));
      await scrollThrough(tester);

      await tester.scrollUntilVisible(
        find.byKey(const Key('anomaly-signal')),
        200,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('anomaly-signal')));
      await tester.pumpAndSettle();
      expect(s.changes, ['POST anomalies/a1/expected']);
      expect(s.bodyOf('POST anomalies/a1/expected'), {'scope': 'signal'});
      expect(find.byKey(const Key('anomaly-marked')), findsOneWidget);
    });

    testWidgets('the settings on a phone, $locale at $scale', (tester) async {
      final s = server();
      final sections = Sections(client: s.client);
      addTearDown(sections.dispose);
      await showOnPhone(
        tester,
        s,
        AnomalySettingsScreen(session: s.session, sections: sections),
        locale: locale,
        scale: scale,
      );
      Future<void> press(String key) async {
        await tester.ensureVisible(find.byKey(Key(key)));
        await tester.pumpAndSettle();
        await tester.tap(find.byKey(Key(key)));
        await tester.pumpAndSettle();
      }

      await press('anomalies-notify-big');
      await press('anomalies-area-log');
      await press('anomalies-unmute-0');
      await tester.tap(find.byKey(const Key('edit-save')));
      await tester.pumpAndSettle();
      expect(s.bodyOf('PUT anomalies/settings'), {
        'enabled': true,
        'areas': ['service', 'web', 'host'],
        'sensitivity': 'normal',
        'notify': 'big',
        'muted': <Object?>[],
      });
    });
  }

  testWidgets('an older server has no such list', (tester) async {
    final s = server(list: 404);
    final sections = Sections(client: s.client);
    addTearDown(sections.dispose);
    await showOnPhone(
      tester,
      s,
      Scaffold(
        body: AnomaliesBody(
          session: s.session,
          sections: sections,
          active: true,
        ),
      ),
    );
    expect(find.byKey(const Key('not-offered')), findsOneWidget);
  });

  testWidgets('a viewer reads and changes nothing', (tester) async {
    final s = server(role: 'viewer');
    final sections = Sections(client: s.client);
    addTearDown(sections.dispose);
    await showOnPhone(
      tester,
      s,
      AnomalyScreen(session: s.session, sections: sections, anomalyId: 'a1'),
    );
    await scrollThrough(tester);
    expect(find.byKey(const Key('anomaly-once')), findsNothing);
  });

  test('values are written as the language does', () {
    final (en, tr) = (LEn(), LTr());
    expect(anomalyValue(en, 820.4, AnomalyUnit.ms), '820 ms');
    expect(anomalyValue(en, 12, AnomalyUnit.percent), '12%');
    percentLanguage = 'tr';
    expect(anomalyValue(tr, 23.4, AnomalyUnit.percent), '%23,4');
    expect(anomalyValue(tr, 320, AnomalyUnit.perMinute), 'dakikada 320');
    expect(anomalyValue(tr, 1240, AnomalyUnit.ms), '1,2 s');
  });

  test('a reason this build does not know is left out', () {
    expect(anomalyWhy(LEn(), ['sudden', 'something_new']), hasLength(1));
  });
}
