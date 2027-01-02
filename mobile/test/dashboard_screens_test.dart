// Building a dashboard on a phone: what is sent, and that everything fits.
import 'dart:convert';

import 'package:file_selector/file_selector.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/sections.dart';
import 'package:openlog_mobile/src/ui/add_to_dashboard.dart';
import 'package:openlog_mobile/src/ui/dashboard_forms.dart';
import 'package:openlog_mobile/src/ui/dashboards_screen.dart';
import 'package:openlog_mobile/src/ui/theme.dart';

import 'setup_harness.dart';

typedef J = Map<String, Object?>;

J box(int x, int y, int w, int h) => {'x': x, 'y': y, 'w': w, 'h': h};

J tile(String id, String vis, J layout, {String? title, J more = const {}}) => {
  'id': id,
  'title': title ?? 'Widget $id',
  'visualization': vis,
  'layout': layout,
  'query': vis == 'markdown' ? '' : 'SELECT $id',
  'markdown': vis == 'markdown'
      ? '# Runbook\n\nSee [the wiki](https://example.com) and **call** first.\n\n- one\n- two'
      : '',
  'unit': '',
  'thresholds': <Object?>[],
  'options': {'legend': true},
  ...more,
};

J board({List<J>? widgets, int version = 3, bool canEdit = true}) => {
  'id': 'd1',
  'name': 'Checkout health of every region',
  'description': 'What the on-call person looks at first',
  'visibility': 'org',
  'version': version,
  'variables': [
    {
      'name': 'env',
      'label': 'Environment',
      'type': 'list',
      'query': '',
      'values': ['prod', 'staging'],
      'default': <Object?>[],
      'multi': true,
      'include_all': true,
    },
    {
      'name': 'host',
      'label': '',
      'type': 'query',
      'query': 'SELECT hosts',
      'values': <Object?>[],
      'default': ['web-1'],
      'multi': false,
      'include_all': true,
    },
  ],
  'pages': [
    {
      'id': 'p1',
      'name': 'Overview',
      'widgets':
          widgets ??
          [
            tile('line', 'line', box(0, 0, 6, 3)),
            tile('area', 'area', box(6, 0, 6, 3)),
            tile('bar', 'bar', box(0, 3, 12, 3)),
            tile(
              'number',
              'billboard',
              box(0, 6, 4, 2),
              more: {
                'unit': 'ms',
                'thresholds': [
                  {'value': 100, 'severity': 'warning'},
                  {'value': 200, 'severity': 'critical'},
                ],
              },
            ),
            tile('pie', 'pie', box(4, 6, 8, 4)),
            tile('table', 'table', box(0, 10, 12, 4)),
            tile('heat', 'heatmap', box(0, 14, 12, 3)),
            tile('text', 'markdown', box(0, 17, 12, 2)),
          ],
    },
    {
      'id': 'p2',
      'name': 'Details',
      'widgets': [tile('other', 'line', box(0, 0, 5, 3))],
    },
  ],
  'created_by_user_id': 'u1',
  'created_by_email': 'ada@example.com',
  'created_at': '2026-12-01T00:00:00Z',
  'updated_at': '2026-12-08T00:00:00Z',
  'can_edit': canEdit,
};

J answer(String query) {
  final single = query.contains('number');
  final groups = query.contains('pie') || query.contains('table');
  final hosts = query.contains('hosts');
  List<Object?> points(int seed) => [
    for (var i = 0; i < 12; i++)
      [1765180800000 + i * 300000, i == 5 ? null : (i * seed) % 17],
  ];
  return {
    'kind': single
        ? 'single'
        : groups || hosts
        ? 'facets'
        : 'timeseries',
    'event_type': 'Log',
    'columns': [
      {'name': 'count(*)', 'function': 'count', 'type': 'number'},
    ],
    'facets': single ? <String>[] : ['service.name'],
    'rows': [
      if (single)
        {
          'facets': <String>[],
          'values': [250],
        },
      if (groups)
        for (var i = 0; i < 14; i++)
          {
            'facets': ['a-service-with-a-rather-long-name-$i'],
            'values': [1000000 - i * 70000],
          },
      if (hosts)
        for (final h in ['web-1', 'web-2'])
          {
            'facets': [h],
            'values': [1],
          },
    ],
    'series': [
      if (!single && !groups && !hosts)
        for (var i = 1; i < 8; i++)
          {
            'facets': ['a-service-with-a-rather-long-name-$i'],
            'column': 0,
            'points': points(i),
          },
    ],
    'buckets': <Object?>[],
    'compare': !single
        ? null
        : {
            'offset_seconds': 86400,
            'rows': [
              {
                'facets': <String>[],
                'values': [200],
              },
            ],
            'series': <Object?>[],
            'buckets': <Object?>[],
          },
    'metadata': {
      'from': '2025-12-08T08:00:00Z',
      'to': '2025-12-08T09:00:00Z',
      'bucket_seconds': 300,
      'rollup': false,
      'table': 'logs',
      'rows_read': 10,
      'bytes_read': 100,
      'elapsed_ms': 3,
      'queries': 1,
      'facet_limit': 20,
      'truncated': false,
      'warnings': <String>[],
      'ignored_filters': query.contains('pie') ? ['host.name'] : <String>[],
    },
  };
}

J summary({bool canEdit = true}) => {
  'id': 'd1',
  'name': 'Checkout health of every region',
  'description': 'What the on-call person looks at first',
  'visibility': 'private',
  'page_count': 2,
  'widget_count': 9,
  'created_by_email': 'ada@example.com',
  'updated_at': '2026-12-08T00:00:00Z',
  'can_edit': canEdit,
};

J settings({bool on = true}) => {
  'share_links_enabled': on,
  'report_domains': ['example.com'],
  'updated_at': null,
  'can_edit': true,
};

/// A server that keeps the one dashboard, as the real one does.
class Boards {
  Boards({J? start, this.conflict = false, this.sharing = true})
    : stored = start ?? board() {
    server = SetupServer(_answer, elevated: true);
  }

  J stored;
  bool conflict;
  bool sharing;
  late final SetupServer server;
  late final sections = Sections(client: server.client);

  List<J> bodies(String change) => [
    for (final r in server.requests)
      if ('${r.method} ${r.url.path.replaceFirst('/api/v1/', '')}' == change)
        jsonDecode(r.body) as J,
  ];

  (int, Object?)? _answer(dynamic r) {
    final path = (r.url.path as String).replaceFirst('/api/v1/', '');
    final body = r.body.isEmpty
        ? const <String, Object?>{}
        : jsonDecode(r.body) as J;
    J save(J with_) => stored = {
      ...stored,
      ...with_,
      'version': (stored['version']! as int) + 1,
      'pages': [
        for (final p in with_['pages'] as List? ?? stored['pages'] as List)
          {
            'id': 'p-new',
            ...p as J,
            'widgets': [
              for (final w in p['widgets'] as List) {'id': 'w-new', ...w as J},
            ],
          },
      ],
    };
    switch ('${r.method} $path') {
      case 'GET dashboards':
        return (
          200,
          {
            'dashboards': [summary()],
          },
        );
      case 'GET dashboards/settings':
        return (200, settings(on: sharing));
      case 'PUT dashboards/settings':
        sharing = body['share_links_enabled']! as bool;
        return (200, {...settings(on: sharing), ...body});
      case 'GET dashboards/d1':
        return (200, stored);
      case 'PUT dashboards/d1' || 'POST dashboards/d1/versions/2/restore':
        if (conflict || body['version'] != stored['version']) {
          return (409, SetupServer.error('failed_precondition', 'changed'));
        }
        return (200, save(body));
      case 'POST dashboards' || 'POST dashboards/import':
        return (201, {...board(widgets: const []), 'name': body['name']});
      case 'POST dashboards/d1/widgets':
        return (200, stored);
      case 'DELETE dashboards/d1' ||
          'DELETE dashboards/d1/reports/r1' ||
          'DELETE dashboards/d1/shares/s1':
        return (204, null);
      case 'POST query':
        return (200, answer('${body['query']}'));
      case 'POST query/validate':
        return (
          200,
          {
            'valid': false,
            'kind': null,
            'event_type': '',
            'columns': <Object?>[],
            'facets': <Object?>[],
            'variables': <Object?>[],
            'errors': [
              {
                'message': 'unknown function',
                'line': 1,
                'column': 8,
                'length': 3,
                'offset': 7,
              },
            ],
            'warnings': <Object?>[],
          },
        );
      case 'GET dashboards/d1/versions':
        return (
          200,
          {
            'versions': [
              for (final v in [3, 2])
                {
                  'version': v,
                  'author_user_id': 'u1',
                  'author_email': 'ada@example.com',
                  'created_at': '2026-12-08T00:00:00Z',
                  'restored_from': null,
                  'page_count': 2,
                  'widget_count': 9,
                },
            ],
            'current_version': 3,
            'can_restore': true,
          },
        );
      case 'GET dashboards/d1/versions/2':
        J diff(List<Object?> added) => {
          for (final k in ['name', 'description', 'visibility', 'variables'])
            k: false,
          for (final k in ['pages_added', 'pages_removed', 'pages_renamed'])
            k: <Object?>[],
          'widgets_added': added,
          'widgets_removed': <Object?>[],
          'widgets_changed': [
            {
              'id': 'w1',
              'title': 'Errors',
              'page': 'Overview',
              'fields': ['layout', 'query'],
            },
          ],
        };
        return (
          200,
          {
            'version': 2,
            'author_user_id': 'u1',
            'author_email': 'ada@example.com',
            'created_at': '2026-12-07T00:00:00Z',
            'restored_from': null,
            'page_count': 2,
            'widget_count': 9,
            'document': {
              for (final k in [
                'name',
                'description',
                'visibility',
                'variables',
                'pages',
              ])
                k: stored[k],
            },
            'current_version': 3,
            'previous_version': 1,
            'changes': diff([
              {'id': 'w2', 'title': '', 'page': 'Overview'},
            ]),
            'differences_from_current': diff(const []),
          },
        );
      case 'GET dashboards/d1/shares':
        return (
          200,
          {
            'shares': [
              share,
              {
                ...share,
                'id': 's0',
                'label': '',
                'revoked_at': '2026-01-01T00:00:00Z',
              },
            ],
            'share_links_enabled': sharing,
          },
        );
      case 'POST dashboards/d1/shares':
        return (
          201,
          {...share, 'token': 'tok', 'path': '/shared/dashboards/tok'},
        );
      case 'GET dashboards/d1/reports':
        return (
          200,
          {
            'reports': [report],
          },
        );
      case 'POST dashboards/d1/reports' || 'PUT dashboards/d1/reports/r1':
        return (200, report);
    }
    return null;
  }

  static final share = <String, Object?>{
    'id': 's1',
    'label': 'Office TV',
    'range': '24h',
    'from': null,
    'to': null,
    'variables': <String, Object?>{},
    'created_by_email': 'ada@example.com',
    'created_at': '2026-12-08T00:00:00Z',
    'expires_at': '2099-12-08T00:00:00Z',
    'revoked_at': null,
    'last_used_at': null,
    'use_count': 0,
    'active': true,
  };
  static final report = <String, Object?>{
    'id': 'r1',
    'name': '',
    'frequency': 'weekly',
    'weekday': 1,
    'hour': 9,
    'minute': 5,
    'timezone': 'Europe/Istanbul',
    'recipients': ['ada@example.com'],
    'language': 'tr',
    'range': '7d',
    'variables': {
      'env': ['prod'],
    },
    'enabled': true,
    'created_by_email': 'ada@example.com',
    'created_at': '2026-12-08T00:00:00Z',
    'updated_at': '2026-12-08T00:00:00Z',
    'next_run_at': '2026-12-14T06:05:00Z',
    'last_run': {
      'period': '2026-12-07',
      'status': 'failed',
      'error': 'no mail server',
      'recipients': 1,
      'started_at': '2026-12-07T06:05:00Z',
      'finished_at': null,
    },
  };
}

Future<void> show(
  WidgetTester tester,
  Boards b,
  Widget page, {
  double scale = 1,
  String locale = 'en',
  Brightness brightness = Brightness.light,
}) async {
  tester.view.physicalSize = const Size(390 * 3, 844 * 3);
  tester.view.devicePixelRatio = 3;
  addTearDown(tester.view.reset);
  await b.server.session.useServer('https://apm.example.com');
  await tester.pumpWidget(
    MaterialApp(
      localizationsDelegates: L.localizationsDelegates,
      supportedLocales: L.supportedLocales,
      locale: Locale(locale),
      theme: openlogTheme(brightness),
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(
          context,
        ).copyWith(textScaler: TextScaler.linear(scale)),
        child: child!,
      ),
      home: page,
    ),
  );
  await tester.pumpAndSettle();
}

Widget view(Boards b) => DashboardViewScreen(
  session: b.server.session,
  sections: b.sections,
  id: 'd1',
  title: 'Checkout',
);

Widget list(Boards b) => Scaffold(
  body: DashboardsBody(session: b.server.session, sections: b.sections),
);

/// Scrolls through the whole page, so that all of it is laid out once.
Future<void> walk(WidgetTester tester) async {
  final page = find.byType(Scrollable).first;
  for (var i = 0; i < 12; i++) {
    await tester.drag(page, const Offset(0, -500));
    await tester.pumpAndSettle();
  }
  for (var i = 0; i < 12; i++) {
    await tester.drag(page, const Offset(0, 600));
    await tester.pumpAndSettle();
  }
}

Future<void> tap(WidgetTester tester, String key) async {
  final f = find.byKey(Key(key));
  if (f.evaluate().isEmpty) {
    await tester.scrollUntilVisible(
      f,
      200,
      scrollable: find.byType(Scrollable).first,
    );
  }
  await tapKey(tester, key);
}

Future<void> menu(WidgetTester tester, String key, String entry) async {
  await tap(tester, key);
  await tester.tap(find.text(entry).last);
  await tester.pumpAndSettle();
}

Future<void> choose(WidgetTester tester, String key, String option) async {
  await tap(tester, key);
  await tester.tap(find.text(option).last);
  await tester.pumpAndSettle();
}

J boxesIn(J input) => {
  for (final w in ((input['pages']! as List).first as J)['widgets']! as List)
    '${(w as J)['id']}': w['layout'],
};

void main() {
  for (final (scale, locale, brightness) in [
    (1.0, 'en', Brightness.light),
    (1.3, 'tr', Brightness.dark),
  ]) {
    testWidgets('a dashboard with every widget fits at $scale in $locale', (
      tester,
    ) async {
      final b = Boards();
      await show(
        tester,
        b,
        view(b),
        scale: scale,
        locale: locale,
        brightness: brightness,
      );
      await walk(tester);
      await tap(tester, 'dashboard-edit');
      await walk(tester);
      expect(tester.takeException(), isNull);
      // Only the page that is looked at is asked about.
      expect(
        b.bodies('POST query').map((q) => q['query']),
        isNot(contains('SELECT other')),
      );
    });

    testWidgets('its forms fit at $scale in $locale', (tester) async {
      final b = Boards();
      final l = lookupL(Locale(locale));
      await show(tester, b, view(b), scale: scale, locale: locale);
      for (final entry in [
        l.dashboardsSettingsTitle,
        l.dashboardsShareTitle,
        l.dashboardsReportsTitle,
        l.dashboardsHistoryTitle,
      ]) {
        await menu(tester, 'dashboard-menu', entry);
        if (entry == l.dashboardsSettingsTitle) {
          await tap(tester, 'variable-add');
        }
        if (entry == l.dashboardsHistoryTitle) {
          await tester.tap(find.byKey(const Key('version-2')));
          await tester.pumpAndSettle();
        }
        if (entry == l.dashboardsReportsTitle) {
          await tap(tester, 'report-edit-r1');
          await walk(tester);
          await tester.tap(find.byType(BackButton));
          await tester.pumpAndSettle();
        }
        await walk(tester);
        expect(tester.takeException(), isNull, reason: entry);
        await tester.tap(find.byType(BackButton));
        await tester.pumpAndSettle();
        if (entry == l.dashboardsSettingsTitle) {
          // It was changed, so leaving it is asked about.
          await tester.tap(find.text(l.dashboardsUnsavedDiscard));
          await tester.pumpAndSettle();
        }
      }
      await tap(tester, 'widget-add');
      await tap(tester, 'threshold-add');
      await walk(tester);
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('moving a widget up saves the order and nothing else', (
    tester,
  ) async {
    final b = Boards();
    final before = boxesIn(b.stored);
    await show(tester, b, view(b));
    await tap(tester, 'dashboard-edit');
    await tap(tester, 'widget-down-line');
    await tester.pump(const Duration(seconds: 1));
    await tester.pumpAndSettle();

    final sent = b.bodies('PUT dashboards/d1').single;
    expect(sent['version'], 3);
    expect(boxesIn(sent), {
      ...before,
      'line': box(6, 0, 6, 3),
      'area': box(0, 0, 6, 3),
    });
  });

  testWidgets('a move is saved when the page is left right after it', (
    tester,
  ) async {
    final b = Boards();
    await show(tester, b, list(b));
    await tap(tester, 'dashboard-d1');
    await tap(tester, 'dashboard-edit');
    await tap(tester, 'widget-down-line');
    await tester.tap(find.byType(BackButton));
    await tester.pumpAndSettle();
    expect(b.bodies('PUT dashboards/d1'), hasLength(1));
  });

  testWidgets('a widget is edited with its answer in view, and only it', (
    tester,
  ) async {
    final b = Boards();
    final before = jsonDecode(jsonEncode(b.stored)) as J;
    await show(tester, b, view(b));
    await tap(tester, 'dashboard-edit');
    await menu(tester, 'widget-menu-line', 'Edit');
    await tester.enterText(
      find.byKey(const Key('widget-query')),
      'SELECT number',
    );
    await tester.pump(const Duration(milliseconds: 600));
    await tester.pumpAndSettle();
    // The server's words about the query, and the answer under it.
    expect(find.textContaining('unknown function'), findsOneWidget);
    await choose(tester, 'widget-visualization', 'Billboard');
    await tap(tester, 'threshold-add');
    await type(tester, 'threshold-0', '200');
    await choose(tester, 'threshold-severity-0', 'Critical');
    await tester.ensureVisible(find.byKey(const Key('widget-preview')));
    expect(
      find.descendant(
        of: find.byKey(const Key('widget-preview')),
        matching: find.text('Critical'),
      ),
      findsOneWidget,
    );
    expect(find.textContaining('25%'), findsOneWidget);
    await choose(tester, 'widget-unit', 'Bytes');
    await tap(tester, 'widget-save');

    final sent = b.bodies('PUT dashboards/d1').single;
    final was = ((before['pages']! as List).first as J)['widgets']! as List;
    final now = ((sent['pages']! as List).first as J)['widgets']! as List;
    expect(now.skip(1).toList(), was.skip(1).toList());
    expect(now.first, {
      ...was.first as J,
      'query': 'SELECT number',
      'visualization': 'billboard',
      'unit': 'bytes',
      'thresholds': [
        {'value': 200, 'severity': 'critical'},
      ],
    });
    expect((sent['pages']! as List).last, (before['pages']! as List).last);
    // Back on the dashboard, with the new widget asked.
    expect(find.byKey(const Key('widget-save')), findsNothing);
  });

  testWidgets('the editor suggests what comes next', (tester) async {
    final b = Boards();
    await show(tester, b, view(b));
    await tap(tester, 'widget-add');
    await tester.enterText(
      find.byKey(const Key('widget-query')),
      'SELECT count(*) FROM Lo',
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('oql-suggest-Log')));
    await tester.pumpAndSettle();
    expect(
      tester
          .widget<TextField>(find.byKey(const Key('widget-query')))
          .controller!
          .text,
      'SELECT count(*) FROM Log',
    );
    await choose(tester, 'widget-unit', 'Seconds');
    await tap(tester, 'widget-save');
    final sent = b.bodies('PUT dashboards/d1').single;
    final added =
        (((sent['pages']! as List).first as J)['widgets']! as List).last as J;
    // Under everything else, and named by the server.
    expect(added['layout'], box(0, 19, 6, 3));
    expect(added.containsKey('id'), isFalse);
  });

  testWidgets('somebody else saved first: nothing is written over', (
    tester,
  ) async {
    final b = Boards();
    await show(tester, b, view(b));
    await tap(tester, 'dashboard-edit');
    await menu(tester, 'widget-menu-line', 'Edit');
    b.stored = {...b.stored, 'name': 'Renamed elsewhere', 'version': 9};
    await type(tester, 'widget-title', 'Mine');
    await tap(tester, 'widget-save');
    expect(find.byKey(const Key('dashboard-conflict')), findsOneWidget);
    expect(b.stored['version'], 9);
    await tap(tester, 'dashboard-reload');
    expect(find.text('Renamed elsewhere'), findsOneWidget);
    expect(find.text('Mine'), findsNothing);
    expect(find.byKey(const Key('dashboard-conflict')), findsNothing);
  });

  testWidgets('a smaller widget is the web\'s grid, and others stay', (
    tester,
  ) async {
    final b = Boards();
    final before = boxesIn(b.stored);
    await show(tester, b, view(b));
    await tap(tester, 'dashboard-edit');
    await menu(tester, 'widget-menu-line', 'Size');
    await tester.tap(find.text('Half').last);
    await tester.pumpAndSettle();
    await tester.tap(find.text('A third').last);
    await tester.pumpAndSettle();
    await tap(tester, 'size-save');
    expect(boxesIn(b.bodies('PUT dashboards/d1').single), {
      ...before,
      'line': box(0, 0, 4, 3),
    });
  });

  testWidgets('variables and filters go with every query', (tester) async {
    final b = Boards();
    await show(tester, b, view(b));
    // The default of a variable is in effect from the start, "all" is not sent.
    expect(b.bodies('POST query').first['variables'], {'host': 'web-1'});
    await tap(tester, 'variable-env');
    await tap(tester, 'variable-option-prod');
    b.server.requests.clear();
    await tap(tester, 'variable-apply');
    expect(b.bodies('POST query').first['variables'], {
      'env': ['prod'],
      'host': 'web-1',
    });
    await tester.ensureVisible(
      find.byKey(const Key('facet-a-service-with-a-rather-long-name-1')).first,
    );
    await tester.pumpAndSettle();
    b.server.requests.clear();
    await tester.tap(
      find.byKey(const Key('facet-a-service-with-a-rather-long-name-1')).first,
    );
    await tester.pumpAndSettle();
    expect(b.bodies('POST query').first['filters'], [
      {
        'attribute': 'service.name',
        'value': 'a-service-with-a-rather-long-name-1',
        'event_type': 'Log',
      },
    ]);
  });

  testWidgets('the settings change pages and variables', (tester) async {
    final b = Boards();
    await show(tester, b, view(b));
    await menu(tester, 'dashboard-menu', 'Dashboard settings');
    await tap(tester, 'page-down-0');
    await tap(tester, 'page-add');
    await tap(tester, 'variable-add');
    await type(tester, 'variable-name-2', 'env');
    expect(find.text('Variable names must be unique.'), findsOneWidget);
    await type(tester, 'variable-name-2', 'region');
    await type(tester, 'variable-values-2', 'eu, us');
    await tap(tester, 'dashboard-settings-save');
    final sent = b.bodies('PUT dashboards/d1').single;
    expect(
      [for (final p in sent['pages']! as List) (p as J)['name']],
      ['Details', 'Overview', 'Page 3'],
    );
    expect((sent['variables']! as List).last, {
      'name': 'region',
      'label': '',
      'type': 'list',
      'query': '',
      'values': ['eu', 'us'],
      'default': <Object?>[],
      'multi': false,
      'include_all': true,
    });
    // What was not touched goes back as it came.
    expect(
      (sent['variables']! as List).first,
      (board()['variables']! as List).first,
    );
  });

  testWidgets('an old version is looked at and restored', (tester) async {
    final b = Boards();
    await show(tester, b, view(b));
    await menu(tester, 'dashboard-menu', 'Version history');
    await tester.tap(find.textContaining('Version 2'));
    await tester.pumpAndSettle();
    expect(find.textContaining('1 widget added'), findsOneWidget);
    expect(
      find.textContaining('Errors changed: position or size, query'),
      findsWidgets,
    );
    await tap(tester, 'version-restore');
    await tester.tap(find.text('Restore'));
    await tester.pumpAndSettle();
    expect(b.bodies('POST dashboards/d1/versions/2/restore'), [
      {'version': 3},
    ]);
    expect(find.byKey(const Key('dashboard-menu')), findsOneWidget);
  });

  testWidgets('a share link is shown once, copied as a secret and revoked', (
    tester,
  ) async {
    final calls = <MethodCall>[];
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      const MethodChannel('openlog/secrets'),
      (call) async {
        calls.add(call);
        return null;
      },
    );
    final b = Boards();
    await show(tester, b, view(b));
    await menu(tester, 'dashboard-menu', 'Share links');
    await type(tester, 'share-label', 'TV');
    await choose(tester, 'share-expiry', '30 days');
    await tap(tester, 'share-create');
    final sent = b.bodies('POST dashboards/d1/shares').single;
    expect(sent['label'], 'TV');
    expect(sent['range'], '1h');
    expect(sent['variables'], {
      'host': ['web-1'],
    });
    final days = DateTime.parse(
      '${sent['expires_at']}',
    ).difference(DateTime.now()).inHours;
    expect(days, closeTo(30 * 24, 1));
    expect(
      find.text('https://apm.example.com/shared/dashboards/tok'),
      findsOneWidget,
    );
    await tap(tester, 'once-copy');
    expect(
      calls.any((c) => c.method == 'copy' && '${c.arguments}'.endsWith('/tok')),
      isTrue,
    );
    await tap(tester, 'share-revoke-s1');
    await tester.tap(find.text('Revoke'));
    await tester.pumpAndSettle();
    expect(b.server.changes, contains('DELETE dashboards/d1/shares/s1'));
    // A link that is revoked has no button for it.
    expect(find.byKey(const Key('share-revoke-s0')), findsNothing);
  });

  testWidgets('links that are off are turned on where they are needed', (
    tester,
  ) async {
    final b = Boards(sharing: false);
    await show(tester, b, view(b));
    await menu(tester, 'dashboard-menu', 'Share links');
    expect(find.byKey(const Key('share-create')), findsNothing);
    await tap(tester, 'share-enable');
    // The domains go along, or they would be taken away.
    expect(b.bodies('PUT dashboards/settings').single, {
      'share_links_enabled': true,
      'report_domains': ['example.com'],
    });
    await tap(tester, 'share-create');
    expect(b.bodies('POST dashboards/d1/shares'), hasLength(1));
  });

  testWidgets('a report is made, changed and deleted', (tester) async {
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      const MethodChannel('openlog/device'),
      (call) async => call.method == 'timeZone' ? 'Europe/Istanbul' : null,
    );
    final b = Boards();
    await show(tester, b, view(b));
    await menu(tester, 'dashboard-menu', 'Scheduled reports');
    expect(
      find.textContaining('Every Monday at 09:05 (Europe/Istanbul)'),
      findsOneWidget,
    );
    expect(find.text('no mail server'), findsOneWidget);
    await tap(tester, 'report-new');
    await choose(tester, 'report-frequency', 'Weekly');
    await type(tester, 'report-recipients', 'a@example.com; b@example.com');
    await tap(tester, 'report-save');
    expect(b.bodies('POST dashboards/d1/reports').single, {
      'name': '',
      'frequency': 'weekly',
      'weekday': 1,
      'hour': 9,
      'minute': 0,
      'timezone': 'Europe/Istanbul',
      'recipients': ['a@example.com', 'b@example.com'],
      'language': 'en',
      'range': '7d',
      'enabled': true,
      'variables': {
        'host': ['web-1'],
      },
    });
    await tap(tester, 'report-edit-r1');
    await tap(tester, 'report-enabled');
    await tap(tester, 'report-lock');
    await tap(tester, 'report-save');
    final changed = b.bodies('PUT dashboards/d1/reports/r1').single;
    expect(changed['enabled'], isFalse);
    expect(changed['variables'], {
      'env': ['prod'],
    });
    await tap(tester, 'report-delete-r1');
    await tester.tap(find.text('Delete').last);
    await tester.pumpAndSettle();
    expect(b.server.changes, contains('DELETE dashboards/d1/reports/r1'));
  });

  testWidgets('the list makes, imports, exports and deletes', (tester) async {
    final files = <MethodCall>[];
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      const MethodChannel('openlog/device'),
      (call) async {
        files.add(call);
        return true;
      },
    );
    final b = Boards();
    await show(tester, b, list(b), scale: 1.3);
    expect(tester.takeException(), isNull);
    await tap(tester, 'dashboard-create');
    await type(tester, 'dashboard-name', 'Payments');
    await choose(tester, 'dashboard-visibility', 'Private');
    await tap(tester, 'dashboard-create-save');
    expect(b.bodies('POST dashboards').single, {
      'name': 'Payments',
      'description': '',
      'visibility': 'private',
      'pages': [
        {'name': 'Page 1', 'widgets': <Object?>[]},
      ],
    });
    // What was made is opened.
    expect(find.byType(DashboardViewScreen), findsOneWidget);
    await tester.tap(find.byType(BackButton));
    await tester.pumpAndSettle();

    await menu(tester, 'dashboard-menu-d1', 'Delete');
    expect(b.server.changes, isNot(contains('DELETE dashboards/d1')));
    await tester.tap(find.text('Delete').last);
    await tester.pumpAndSettle();
    expect(b.server.changes, contains('DELETE dashboards/d1'));
  });

  testWidgets('a file is checked before it is sent', (tester) async {
    final b = Boards();
    await show(
      tester,
      b,
      ImportDashboardScreen(
        session: b.server.session,
        client: b.server.client,
        pickFile: () async => XFile.fromData(
          utf8.encode('{"openlog_dashboard": 1, "name": "x", "pages": []}'),
          name: 'x.json',
        ),
      ),
    );
    await type(tester, 'dashboard-import-text', '{"a": 1}');
    await tap(tester, 'dashboard-import-save');
    expect(
      find.text('This is not an openlog dashboard export.'),
      findsOneWidget,
    );
    expect(b.server.changes, isEmpty);
    await tester.runAsync(() async {
      await tester.tap(find.byKey(const Key('dashboard-import-file')));
      await Future<void>.delayed(const Duration(milliseconds: 50));
    });
    await tester.pumpAndSettle();
    await tap(tester, 'dashboard-import-save');
    expect(b.bodies('POST dashboards/import').single['name'], 'x');
  });

  testWidgets('a chart goes to a page of a dashboard', (tester) async {
    final b = Boards();
    await show(
      tester,
      b,
      AddToDashboardScreen(
        session: b.server.session,
        sections: b.sections,
        query: 'SELECT count(*) FROM Log TIMESERIES AUTO',
        title: 'Log volume',
        visualization: DashboardVisualization.bar,
        unit: DashboardUnit.empty,
        stacked: true,
      ),
      scale: 1.3,
    );
    await choose(tester, 'add-page', 'Details');
    await tap(tester, 'add-save');
    expect(b.bodies('POST dashboards/d1/widgets').single, {
      'page_id': 'p2',
      'widget': {
        'title': 'Log volume',
        'visualization': 'bar',
        'layout': box(0, 0, 6, 3),
        'query': 'SELECT count(*) FROM Log TIMESERIES AUTO',
        'unit': '',
        'thresholds': <Object?>[],
        'options': {'legend': true, 'stacked': true},
      },
    });
    expect(tester.takeException(), isNull);
    await tap(tester, 'add-open');
    expect(find.byType(DashboardViewScreen), findsOneWidget);
  });

  testWidgets('who may not change a dashboard is not offered it', (
    tester,
  ) async {
    final b = Boards(start: board(canEdit: false));
    b.server.session.me = Me.fromJson({...meJson(), 'role': 'viewer'});
    await show(tester, b, view(b));
    expect(find.byKey(const Key('dashboard-edit')), findsNothing);
    expect(find.byKey(const Key('widget-add')), findsNothing);
    await tap(tester, 'dashboard-menu');
    expect(find.text('Version history'), findsOneWidget);
    expect(find.text('Export'), findsOneWidget);
    for (final hidden in [
      'Dashboard settings',
      'Share links',
      'Scheduled reports',
      'Duplicate',
    ]) {
      expect(find.text(hidden), findsNothing);
    }
  });
}
