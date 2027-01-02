// The security report on a phone (docs/contracts/security.md §17, D-195).
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/percent.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/ui/security_report_body.dart';

import 'security_data.dart';
import 'setup_harness.dart';

const _at = '2027-01-01T10:00:00Z';
const _names = ['critical', 'high', 'medium', 'low', 'info'];

Map<String, Object?> _times(String? severity, {int? days, int? median}) => {
  'severity': ?severity,
  'fix_days': days,
  'opened': 9,
  'closed': 7,
  'fixed': median == null ? 0 : 4,
  'fixed_median_seconds': median,
  'fixed_with_target': median == null ? 0 : 4,
  'fixed_in_time': median == null ? 0 : 3,
  'handled': 2,
  'handled_median_seconds': 7200,
  'open': 5,
  'overdue': 1,
};

Map<String, Object?> _area(String id, String state, String reason) => {
  'id': id,
  'state': state,
  'reason': reason,
  'on': 2,
  'total': 3,
  'optional': false,
};

Map<String, Object?> _report(int days, {bool backup = true}) => {
  'generated_at': _at,
  'from': _at,
  'to': _at,
  'days': days,
  'organization': 'Acme',
  'generated_by': {'email': 'ada@example.com', 'api_key_name': ''},
  'findings': {
    'by_status': {'open': 5},
    'by_severity': {for (final s in _names) s: 1},
    'worst': [finding('f1')],
    'overdue_total': 1,
    'overdue': [finding('f1', overdue: true)],
  },
  'fix_times': {
    'by_severity': [
      _times('critical', days: 1),
      _times('high', days: 7, median: 216000),
    ],
    'total': _times(null, median: 216000),
  },
  'attacks': {
    'total': 0,
    'open': 0,
    'by_severity': {for (final s in _names) s: 0},
    'items': <Object?>[],
  },
  'exceptions': {
    'total': 3,
    'items': [exception('e1')],
  },
  'exception_patterns': {'total': 0, 'items': <Object?>[]},
  'blocks': {'total': 0, 'items': <Object?>[]},
  'compliance': {
    'frameworks': [
      {
        'id': 'cis-v8',
        'name': 'CIS Controls v8',
        'total': 153,
        'open_findings': 4,
        'no_open_findings': 9,
        'not_monitored': 140,
      },
    ],
    'unmapped_open': 0,
  },
  'coverage': {
    'areas': [
      _area('sensors', 'on', 'some_hosts'),
      _area('connections', 'off', 'switched_off'),
      _area('ports', 'on', ''),
    ],
    'hosts': 3,
    'hosts_fully_seen': 2,
    'rules': 10,
    'rules_on': 8,
  },
  'backup': backup
      ? {'last_success_at': _at, 'tested_at': null, 'problem': ''}
      : null,
};

void main() {
  // The same examples as in web/src/components/security/report.test.tsx.
  test('how long a fix took', () {
    final en = lookupL(const Locale('en')), tr = lookupL(const Locale('tr'));
    for (final (seconds, inEnglish, inTurkish) in [
      (null, '–', '–'),
      (10, '1 minute', '1 dakika'),
      (2400, '40 minutes', '40 dakika'),
      (72000, '20 hours', '20 saat'),
      (86400, '1 day', '1 gün'),
      (100000, '28 hours', '28 saat'),
      (216000, '2.5 days', '2,5 gün'),
      (604800, '7 days', '7 gün'),
    ]) {
      expect(formatFixTime(en, seconds), inEnglish);
      expect(formatFixTime(tr, seconds), inTurkish);
    }
  });

  for (final locale in ['en', 'tr']) {
    testWidgets('shows the numbers and what is missing ($locale)', (
      tester,
    ) async {
      final l = lookupL(Locale(locale));
      percentLanguage = locale;
      addTearDown(() => percentLanguage = 'en');
      final links = <Uri>[];
      final s = SetupServer(
        (r) => r.url.path.endsWith('/report')
            ? (
                200,
                _report(
                  int.parse(r.url.queryParameters['days']!),
                  backup: r.url.queryParameters['days'] == '30',
                ),
              )
            : null,
      );
      await showSetup(
        tester,
        s,
        locale: locale,
        Scaffold(
          body: SecurityReportBody(
            session: s.session,
            sections: Sections(client: s.client),
            active: true,
            openLink: (u) async {
              links.add(u);
              return true;
            },
          ),
        ),
      );
      expect(tester.takeException(), isNull);
      expect(find.text(l.securityReportHeading('Acme')), findsOneWidget);
      expect(find.text('ada@example.com'), findsOneWidget);
      expect(find.text(formatFixTime(l, 216000)), findsOneWidget);
      expect(find.text(locale == 'tr' ? '%75' : '75%'), findsOneWidget);
      expect(find.byKey(const Key('report-overdue-f1')), findsOneWidget);
      // 4 of 5 open ones and 2 of 3 accepted risks are not on the page.
      expect(find.text(l.securityReportMore(4)), findsOneWidget);

      await tapKey(tester, 'report-print');
      expect('${links.single}', endsWith('/security/report?days=30'));

      Future<void> reach(Finder f) async {
        await tester.scrollUntilVisible(
          f,
          400,
          scrollable: find
              .descendant(
                of: find.byType(ListView),
                matching: find.byType(Scrollable),
              )
              .first,
        );
      }

      await reach(find.text(l.securityReportMore(2)));
      await reach(
        find.textContaining(
          '${l.coverageAreasSensorsName}: ${l.coverageOfHosts(2, 3)}',
        ),
      );
      await reach(find.text(l.securityNever)); // never restored as a test
      await reach(find.text(l.securityReportNotCoveredItemsBackups));

      await tapKey(tester, 'report-days-90');
      await reach(find.text(l.securityReportNoBackup));
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('an older server does not offer the report', (tester) async {
    final s = SetupServer((r) => null);
    await showSetup(
      tester,
      s,
      Scaffold(
        body: SecurityReportBody(
          session: s.session,
          sections: Sections(client: s.client),
          active: true,
        ),
      ),
    );
    final l = lookupL(const Locale('en'));
    expect(find.text(l.serverNotOffered), findsOneWidget);
    expect(find.byKey(const Key('report-days-30')), findsNothing);
  });
}
