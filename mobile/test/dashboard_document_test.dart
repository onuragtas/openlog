// What a phone may do to a layout somebody made on the web: change the widget
// that was meant, and move another one only where it is in the way.
import 'dart:math';

import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/dashboard_document.dart';

Json w(String id, int x, int y, int width, int h) => {
  'id': id,
  'title': id,
  'visualization': 'line',
  'layout': {'x': x, 'y': y, 'w': width, 'h': h},
  'query': 'q-$id',
  'markdown': '',
  'unit': '',
  'thresholds': <Object?>[],
  'options': <String, Object?>{},
};

DashboardDocument doc(List<Json> widgets) => DashboardDocument({
  'id': 'd1',
  'name': 'Checkout',
  'description': '',
  'visibility': 'org',
  'version': 7,
  'variables': <Object?>[],
  'pages': [
    {'id': 'p1', 'name': 'One', 'widgets': widgets},
    {
      'id': 'p2',
      'name': 'Two',
      'widgets': [w('z', 0, 0, 12, 4)],
    },
  ],
  'created_by_user_id': 'u1',
  'created_by_email': 'ada@example.com',
  'created_at': '2026-01-01T00:00:00Z',
  'updated_at': '2026-01-01T00:00:00Z',
  'can_edit': true,
});

Map<Object?, Box> boxes(DashboardDocument d) => {
  for (final e in d.widgetsOf('p1')) e['id']: boxOf(e),
};
List<Object?> order(DashboardDocument d) => [
  for (final e in readingOrder(d.widgetsOf('p1'))) e['id'],
];

void expectNoOverlap(DashboardDocument d) {
  final all = boxes(d).values.toList();
  for (final (i, a) in all.indexed) {
    expect(a.x >= 0 && a.w >= 1 && a.x + a.w <= 12, isTrue, reason: '$a');
    for (final b in all.skip(i + 1)) {
      final apart =
          a.x + a.w <= b.x ||
          b.x + b.w <= a.x ||
          a.y + a.h <= b.y ||
          b.y + b.h <= a.y;
      expect(apart, isTrue, reason: '$a covers $b');
    }
  }
}

void main() {
  // Two beside each other, a wide one, a tall one with two small ones beside.
  final grid = doc([
    w('a', 0, 0, 6, 3),
    w('b', 6, 0, 6, 3),
    w('c', 0, 3, 12, 2),
    w('d', 0, 5, 4, 6),
    w('e', 4, 5, 8, 3),
    w('f', 4, 8, 8, 3),
  ]);

  test('editing a widget leaves every other one where it is', () {
    final before = boxes(grid);
    final next = grid.putWidget('p1', {
      ...grid.widget('p1', 'e')!,
      'title': 'new',
      'query': 'SELECT 1',
    });
    expect(boxes(next), before);
    expect(next.widget('p1', 'e')!['title'], 'new');
    // Nor is anything else about them, on this page or the next.
    for (final id in ['a', 'b', 'c', 'd', 'f']) {
      expect(next.widget('p1', id), grid.widget('p1', id));
    }
    expect(next.widgetsOf('p2'), grid.widgetsOf('p2'));
  });

  test('a new widget goes under the others', () {
    final next = grid.putWidget('p1', newWidget(grid.widgetsOf('p1')));
    expect(boxes(next), {
      ...boxes(grid),
      next.widgetsOf('p1').last['id']: (x: 0, y: 11, w: 6, h: 3),
    });
  });

  test(
    'a smaller widget moves nobody, a larger one only who is in the way',
    () {
      expect(boxes(grid.resizeWidget('p1', 'a', w: 4, h: 2)), {
        ...boxes(grid),
        'a': (x: 0, y: 0, w: 4, h: 2),
      });
      final wide = grid.resizeWidget('p1', 'a', w: 12, h: 3);
      expect(boxes(wide)['a'], (x: 0, y: 0, w: 12, h: 3));
      expect(order(wide), ['a', 'b', 'c', 'd', 'e', 'f']);
      expectNoOverlap(wide);
      // A widget at the right edge grows to the left.
      final b = grid.resizeWidget('p1', 'b', w: 12, h: 3);
      expect(boxes(b)['b'], (x: 0, y: 3, w: 12, h: 3));
      expect(boxes(b)['a'], boxes(grid)['a']);
      expectNoOverlap(b);
    },
  );

  test('neighbours trade places without touching the rest', () {
    final next = grid.moveWidget('p1', 'b', -1);
    expect(order(next), ['b', 'a', 'c', 'd', 'e', 'f']);
    expect(boxes(next), {
      ...boxes(grid),
      'b': (x: 0, y: 0, w: 6, h: 3),
      'a': (x: 6, y: 0, w: 6, h: 3),
    });
    // And back again.
    expect(boxes(next.moveWidget('p1', 'b', 1)), boxes(grid));
    // Of different widths: the pair keeps the columns it has together.
    final uneven = grid.moveWidget('p1', 'd', 1);
    expect(order(uneven).take(5), ['a', 'b', 'c', 'e', 'd']);
    expect(boxes(uneven)['e']!.x, 0);
    expect(boxes(uneven)['d']!.x, 8);
    expectNoOverlap(uneven);
  });

  test('the first does not go up nor the last down', () {
    expect(grid.moveWidget('p1', 'a', -1), same(grid));
    expect(grid.moveWidget('p1', 'f', 1), same(grid));
    expect(grid.moveWidget('p1', 'nobody', 1), same(grid));
  });

  test('on any layout a move swaps two places in the order and no more', () {
    final random = Random(7);
    for (var round = 0; round < 400; round++) {
      // As the web makes one: each widget as high up as it fits.
      final placed = <Json>[];
      for (var i = 0; i < 2 + random.nextInt(9); i++) {
        final width = 2 + random.nextInt(11);
        final h = 1 + random.nextInt(5);
        final x = random.nextInt(13 - width);
        var y = 0;
        bool hits(Json o) {
          final b = boxOf(o);
          return x < b.x + b.w &&
              b.x < x + width &&
              y < b.y + b.h &&
              b.y < y + h;
        }

        while (placed.any(hits)) {
          y++;
        }
        placed.add(w('w$i', x, y, width, h));
      }
      final d = doc(placed);
      final was = order(d);
      final at = random.nextInt(was.length - 1);
      final next = d.moveWidget('p1', '${was[at]}', 1);
      final want = [...was]
        ..[at] = was[at + 1]
        ..[at + 1] = was[at];
      expect(order(next), want, reason: '${boxes(d)}');
      expectNoOverlap(next);
      // Who is read before the two is not touched.
      for (final id in order(d).take(at)) {
        expect(boxes(next)[id], boxes(d)[id]);
      }
      final resized = d.resizeWidget(
        'p1',
        '${want.first}',
        w: 1 + random.nextInt(12),
        h: 1 + random.nextInt(6),
      );
      expect(order(resized), order(d));
      expectNoOverlap(resized);
    }
  });

  test('saving sends what this build does not know as it came', () {
    final d = doc([
      {
        ...w('a', 0, 0, 6, 3),
        'visualization': 'sankey',
        'options': {'legend': true, 'palette': 'warm'},
      },
    ]);
    final added = d.putWidget('p1', newWidget(d.widgetsOf('p1')));
    final input = added.toInput();
    expect(input['version'], 7);
    expect(input.containsKey('can_edit'), isFalse);
    final widgets = ((input['pages'] as List).first as Map)['widgets'] as List;
    expect((widgets.first as Map)['visualization'], 'sankey');
    expect((widgets.first as Map)['options'], {
      'legend': true,
      'palette': 'warm',
    });
    expect((widgets.first as Map)['id'], 'a');
    // The server names what is new.
    expect((widgets.last as Map).containsKey('id'), isFalse);
  });

  test('the settings keep the widgets of pages that stay', () {
    final next = grid.withSettings(
      name: 'New',
      description: 'd',
      visibility: 'private',
      variables: const [],
      pages: [(id: 'p2', name: 'First'), (id: 'draft-x', name: 'Empty')],
    );
    final pages = next.toInput()['pages'] as List;
    expect([for (final p in pages) (p as Map)['name']], ['First', 'Empty']);
    expect((pages.first as Map)['widgets'], hasLength(1));
    expect((pages.last as Map)['widgets'], isEmpty);
    expect((pages.last as Map).containsKey('id'), isFalse);
  });

  test('variables: default, all, one and several', () {
    DashboardVariable v(
      String name, {
      List<String> def = const [],
      bool multi = false,
      bool all = true,
    }) => DashboardVariable(
      name: name,
      label: '',
      type: DashboardVariableType.list,
      query: '',
      values: const [],
      defaultValue: def,
      multi: multi,
      includeAll: all,
    );
    final vars = [
      v('env', def: ['prod']),
      v('host', multi: true),
      v('svc', multi: true),
    ];
    final chosen = {
      'svc': ['a', 'b'],
      'host': ['*'],
    };
    // "All" is not sent: the server then leaves the condition out.
    expect(requestVariables(vars, chosen), {
      'env': 'prod',
      'svc': ['a', 'b'],
    });
    expect(lockedVariables(vars, chosen), {
      'env': ['prod'],
      'svc': ['a', 'b'],
    });
  });

  test('tapping the same value again takes the filter away', () {
    const host = DashboardFilter('host.name', 'web-1', 'Log');
    const env = DashboardFilter('env', 'prod', 'Log');
    expect(toggleFilters(const [], [host]), [host]);
    expect(toggleFilters([host, env], [host]), [env]);
  });

  test('a file that is no dashboard is refused here', () {
    expect(parseDashboardFile('{').$2, ImportError.json);
    expect(parseDashboardFile('{"name": "x"}').$2, ImportError.format);
    final (file, problem) = parseDashboardFile(
      '{"openlog_dashboard": 1, "name": "x", "pages": []}',
    );
    expect(problem, isNull);
    expect(file!['variables'], isEmpty);
    expect(
      exportFileName('Ödeme / Checkout'),
      'deme-checkout.openlog-dashboard.json',
    );
  });
}
