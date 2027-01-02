// The start page. What it says is tested with the values of the web's test
// (web/src/lib/overview.test.ts), which also made test/overview.json.
import 'dart:convert';
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/chart_scale.dart';
import 'package:openlog_mobile/src/overview.dart';
import 'package:openlog_mobile/src/percent.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/ui/app_shell.dart';
import 'package:openlog_mobile/src/ui/overview_chart.dart';
import 'package:openlog_mobile/src/ui/overview_screen.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'phone.dart';
import 'setup_harness.dart';

Map<String, Object?> overviewJson() =>
    jsonDecode(File('test/overview.json').readAsStringSync())
        as Map<String, Object?>;

Map<String, Object?> _in(Map<String, Object?> m, String key) =>
    m[key]! as Map<String, Object?>;

/// The day on which nothing is wrong.
Map<String, Object?> calmJson() => overviewJson()
  ..['status'] = {'state': 'ok', 'total': 0, 'counts': [], 'gaps': []}
  ..['first'] = {'state': 'empty', 'total': 0, 'items': []};

/// An installation nothing has reported to.
Map<String, Object?> newJson() {
  final o = calmJson()
    ..['new'] = true
    ..remove('security')
    ..remove('anomalies');
  _in(o, 'status')['state'] = 'new';
  _in(o, 'machines')['state'] = 'empty';
  _in(o, 'applications')['state'] = 'empty';
  _in(o, 'checks')['state'] = 'empty';
  return o;
}

SetupServer server(
  Map<String, Object?>? Function(String range) answer, {
  Map<String, Object?>? layout,
}) {
  var kept = layout ?? {'order': overviewSections, 'hidden': <String>[]};
  return SetupServer((r) {
    if (r.url.path.endsWith('/users/me/overview')) {
      if (r.method == 'PUT') {
        kept = jsonDecode(r.body) as Map<String, Object?>;
      }
      return (200, kept);
    }
    if (r.url.path.endsWith('/overview')) {
      final o = answer(r.url.queryParameters['range']!);
      return o == null ? (404, SetupServer.error('not_found')) : (200, o);
    }
    return null;
  }, elevated: true); // the logs behind the drawer are asked for with a POST
}

void main() {
  setUp(() => SharedPreferences.setMockInitialValues({}));
  setUpAll(() => initializeDateFormatting());
  final en = lookupL(const Locale('en'));
  final tr = lookupL(const Locale('tr'));
  final o = Overview.fromJson(overviewJson());

  test('says how long ago in the shortest way', () {
    expect(
      [
        for (final m in [0, 18, 59, 90, 47 * 60, 50 * 60])
          shortTime(en, Duration(minutes: m)),
      ],
      ['now', '18 min', '59 min', '2 h', '47 h', '2 days'],
    );
  });

  test('says what each line is about and where it leads', () {
    percentLanguage = 'en';
    final lines = [
      for (final x in o.first.items) itemLine(en, x, o.generatedAt),
    ];
    expect(
      [for (final l in lines) l.title],
      [
        'frontend: response time is 2.4 times the normal',
        'web-1: CPU 94% (limit 90%)',
        'Attack on web-1: SSH password login after repeated failures: root from 203.0.113.7',
        'Check is failing: Catalog API',
        'db-1: /var/lib/postgresql is 92% full',
        'Unexpected use of sudo: bob as root',
        'Job has not reported: Invoice sync',
        'Checkout availability: 82% of the error budget is used',
        'db-1: memory 91% (limit 90%)',
      ],
    );
    expect(
      lines[0].detail,
      contains('began 3 min after frontend 1.9.4 was deployed'),
    );
    expect(lines[4].detail, 'Full in 2 days at this rate');
    expect(lines[8].detail, contains('grace@example.com is on it'));
    expect(lines[1].place.kind, PlaceKind.incidents);
    expect(lines[4].place.id, o.first.items[4].hostId);
    percentLanguage = 'tr';
    expect(
      itemLine(tr, o.first.items[0], o.generatedAt).title,
      'frontend: cevap süresi normalin 2,4 katı',
    );
    final c = changeLine(tr, o.changes.items[1]);
    expect(c.title, 'web-1: 12 paket güncellendi');
    expect(c.detail, 'curl, nginx, openssl ve 9 tane daha');
    expect(c.place.kind, PlaceKind.hostChanges);
    percentLanguage = 'en';
  });

  test('is calm when all is well and honest when something is not known', () {
    expect(statusText(en, o).headline, '8 things need you');
    final calm = calmJson();
    expect(statusText(en, Overview.fromJson(calm)), (
      headline: 'Everything is fine',
      detail: 'No open incidents, nothing failing, nothing overdue.',
    ));
    calm['status'] = {
      'state': 'partial',
      'total': 0,
      'counts': <Object>[],
      'gaps': [
        {
          'kind': 'sensor_silent',
          'name': 'web-2',
          'count': 1,
          'since': '2027-01-02T10:05:00Z',
        },
        {'kind': 'unread', 'name': 'disks', 'count': 1, 'since': null},
      ],
    };
    expect(
      statusText(en, Overview.fromJson(calm)).detail,
      'The security sensor of web-2 has been silent for 2 h. Could not be read just now: disks.',
    );
  });

  test('a section of a newer server keeps its place when others move', () {
    const layout = OverviewLayout(
      order: ['weather', ...overviewSections],
      hidden: [],
    );
    final moved = moveSection(toggleSection(layout, 'checks'), 6, 0);
    expect(moved.order, [
      'weather',
      'checks',
      'first',
      'changes',
      'anomalies',
      'machines',
      'applications',
      'security',
    ]);
    expect(shownSections(moved, o), isNot(contains('checks')));
    expect(shownSections(layout, o), overviewSections);
    expect(
      shownSections(null, Overview.fromJson(calmJson())),
      isNot(contains('first')),
    );
  });

  test('a host has one color, and two in a chart never the same', () {
    const charts = [
      ['a', 'b', 'c'],
      ['c', 'd', 'e'],
      ['f', 'g', 'a'],
      ['h', 'i', 'b'],
    ];
    final colors = assignColors(charts);
    for (final c in charts) {
      expect({for (final x in c) colors[x]}, hasLength(c.length));
    }
  });

  test('the axis is round and a gap stays a gap', () {
    expect(
      [
        for (final v in [0.0, 0.0081, 0.94, 1240.0, 7.2]) niceMax(v),
      ],
      [1, closeTo(0.01, 1e-9), 1, 2000, 10],
    );
    expect(niceMax(3000000, bytes: true), 5 * 1024 * 1024);
    const v = [1.0, 2.0, null, 3.0];
    expect(stretches(v, v), [(0, 1), (3, 3)]);
  });

  for (final (locale, scale) in looks) {
    testWidgets('fits a phone, in $locale at $scale', (tester) async {
      final s = server((_) => overviewJson());
      final places = <Place>[];
      await showOnPhone(
        tester,
        s,
        Scaffold(
          body: OverviewBody(
            session: s.session,
            sections: Sections(client: s.client),
            active: true,
            onOpen: places.add,
          ),
        ),
        locale: locale,
        scale: scale,
      );
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('overview-status')), findsOneWidget);
      await tester.ensureVisible(find.textContaining('CPU').first);
      await tester.pumpAndSettle();
      await tester.tap(find.textContaining('CPU').first);
      expect(places.single.kind, PlaceKind.incidents);
      await scrollThrough(tester);
    });

    testWidgets('the sections are arranged, in $locale at $scale', (
      tester,
    ) async {
      final s = server((_) => overviewJson());
      await showOnPhone(
        tester,
        s,
        Scaffold(
          body: OverviewBody(
            session: s.session,
            sections: Sections(client: s.client),
            active: true,
            onOpen: (_) {},
          ),
        ),
        locale: locale,
        scale: scale,
      );
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('overview-edit')));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('down-first')));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('show-machines')));
      await tester.pumpAndSettle();
      final sent = s.bodyOf('PUT users/me/overview');
      expect((sent['order']! as List).take(2), ['changes', 'first']);
      expect(sent['hidden'], ['machines']);

      // By the handle.
      final from = tester.getCenter(find.byIcon(Icons.drag_indicator).last);
      final drag = await tester.startGesture(from);
      await tester.pump(const Duration(milliseconds: 200));
      for (var i = 0; i < 9; i++) {
        await drag.moveBy(const Offset(0, -10));
        await tester.pump(const Duration(milliseconds: 50));
      }
      await drag.up();
      await tester.pumpAndSettle();
      expect(
        (s.bodyOf('PUT users/me/overview')['order']! as List).last,
        'security',
      );
    });
  }

  test('a section that cannot be read does not take the page with it', () {
    for (final key in overviewSections) {
      final o = overviewJson()..[key] = {'state': 'ok', 'total': 'many'};
      final page = readOverview(o).toJson();
      expect((page[key]! as Map)['state'], 'failed', reason: key);
      for (final other in overviewSections.where((s) => s != key)) {
        expect(
          (page[other]! as Map)['state'],
          isNot('failed'),
          reason: '$other when $key is broken',
        );
      }
    }
  });

  for (final (name, anomalies, text) in [
    (
      'keeps the page when the sudden changes cannot be read',
      (Map<String, Object?> o) {
        final items = _in(o, 'anomalies')['items']! as List<Object?>;
        final series =
            (items.first! as Map<String, Object?>)['series']! as List<Object?>;
        (series.first! as Map<String, Object?>)['t'] = 'not a number';
      },
      'This could not be read just now',
    ),
    (
      'says that it is starting instead of an empty box',
      (Map<String, Object?> o) => o['anomalies'] = {
        'state': 'ok',
        'total': 0,
        'items': <Object?>[],
        'coverage': {
          'watched': 0,
          'learning': 0,
          'learning_until': null,
          'state': 'starting',
        },
      },
      'openlog is reading',
    ),
  ]) {
    testWidgets(name, (tester) async {
      final o = overviewJson();
      anomalies(o);
      final s = server((_) => o);
      await showOnPhone(
        tester,
        s,
        Scaffold(
          body: OverviewBody(
            session: s.session,
            sections: Sections(client: s.client),
            active: true,
            onOpen: (_) {},
          ),
        ),
      );
      await tester.scrollUntilVisible(
        find.textContaining(text),
        300,
        scrollable: find.byType(Scrollable).first,
      );
      expect(find.textContaining(text), findsOneWidget);
    });
  }

  testWidgets('a chart says its values under a finger and to a screen reader', (
    tester,
  ) async {
    final handle = tester.ensureSemantics();
    final s = server((_) => overviewJson());
    await showOnPhone(
      tester,
      s,
      Scaffold(
        body: OverviewBody(
          session: s.session,
          sections: Sections(client: s.client),
          active: true,
          onOpen: (_) {},
        ),
      ),
    );
    await tester.pumpAndSettle();
    await tester.scrollUntilVisible(
      find.byKey(const Key('overview-machines')),
      300,
      scrollable: find.byType(Scrollable).first,
    );
    await tester.pumpAndSettle();
    expect(find.bySemanticsLabel(RegExp(r'^CPU: web-1 \d+%')), findsOneWidget);
    final chart = find.byType(OverviewChart).first;
    await tester.ensureVisible(chart);
    await tester.pumpAndSettle();
    await tester.tapAt(tester.getCenter(chart));
    await tester.pump();
    expect(find.textContaining(' Jan '), findsWidgets);
    handle.dispose();
  });

  testWidgets('a new installation is shown the way to the first host', (
    tester,
  ) async {
    final s = server((_) => newJson());
    await showOnPhone(
      tester,
      s,
      AppShell(
        session: s.session,
        sections: Sections(client: s.client),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('overview-machines')), findsNothing);
    await tester.tap(find.byKey(const Key('overview-add-host')));
    await tester.pump();
    expect(find.byKey(const Key('add-data-body')), findsOneWidget);
  });

  testWidgets(
    'the app opens it, and a line leads to its page with its window',
    (tester) async {
      final asked = <String>[];
      final s = server((r) {
        asked.add(r);
        return overviewJson();
      });
      final sections = Sections(client: s.client);
      await showOnPhone(
        tester,
        s,
        AppShell(session: s.session, sections: sections),
      );
      await tester.pumpAndSettle();
      expect(find.text('8 things need you'), findsOneWidget);
      await tester.tap(find.byKey(const Key('overview-range')));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Last 7 days').last);
      await tester.pumpAndSettle();
      expect(asked, ['24h', '7d']);
      final disk = find.textContaining('postgresql is 92% full');
      await tester.ensureVisible(disk);
      await tester.pumpAndSettle();
      await tester.tap(disk);
      await tester.pump();
      expect(sections.range.value.range, '7d');
    },
  );

  testWidgets('a role without security has no such section', (tester) async {
    final s = server((_) => overviewJson()..remove('security'));
    await showOnPhone(
      tester,
      s,
      Scaffold(
        body: OverviewBody(
          session: s.session,
          sections: Sections(client: s.client),
          active: true,
          onOpen: (_) {},
        ),
      ),
    );
    await tester.pumpAndSettle();
    await scrollThrough(tester);
    expect(find.byKey(const Key('overview-security')), findsNothing);
  });
}
