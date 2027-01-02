// A dashboard as it is stored, and the changes that can be made to it: the
// phone's side of web/src/lib/dashboards.ts.
//
// Changes are made to the JSON and not to the parsed classes. Saving replaces
// the whole document, so a visualization or an option that this build does not
// know has to go back exactly as it came.
import 'dart:convert';
import 'dart:math' as math;

import 'api/schema.g.dart';

typedef Json = Map<String, Object?>;

const gridColumns = 12;
const maxPages = 20;
const maxVariables = 10;
const maxThresholds = 10;

const visualizations = [
  'line',
  'area',
  'bar',
  'table',
  'billboard',
  'pie',
  'heatmap',
  'markdown',
];
const widgetUnits = [
  '',
  'number',
  'percent',
  'bytes',
  'bytesPerSec',
  'ms',
  's',
];

final variableName = RegExp(r'^[A-Za-z_][A-Za-z0-9_]{0,63}$');

/// Ids that exist only here until the dashboard is saved.
const draftPrefix = 'draft-';
int _drafts = 0;
String newDraftId() => '$draftPrefix${++_drafts}';
bool isDraft(Object? id) => id is String && id.startsWith(draftPrefix);

/// Where a widget is on the web's grid of twelve columns.
typedef Box = ({int x, int y, int w, int h});

List<Json> _maps(Object? list) => [
  for (final e in list is List ? list : const <Object?>[])
    if (e is Map) e.cast<String, Object?>(),
];

int _int(Object? v, int fallback) => v is num ? v.round() : fallback;

Box boxOf(Json widget) {
  final l = widget['layout'];
  final m = l is Map ? l : const <Object?, Object?>{};
  return (
    x: _int(m['x'], 0),
    y: _int(m['y'], 0),
    w: _int(m['w'], 6),
    h: _int(m['h'], 3),
  );
}

/// Within what the contract takes.
Box clampBox(Box b) {
  final w = b.w.clamp(1, gridColumns);
  return (
    x: b.x.clamp(0, gridColumns - w),
    y: b.y.clamp(0, 10000),
    w: w,
    h: b.h.clamp(1, 50),
  );
}

Json withBox(Json widget, Box b) => {
  ...widget,
  'layout': {'x': b.x, 'y': b.y, 'w': b.w, 'h': b.h},
};

bool _overlap(Box a, Box b) =>
    a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h;

bool _before(Box a, Box b) => a.y != b.y ? a.y < b.y : a.x < b.x;

/// The widgets in the order they are read in: by row, then by column. It is
/// the order of the web's single column as well.
List<Json> readingOrder(List<Json> widgets) {
  final indexed = widgets.indexed.toList()
    ..sort((a, b) {
      final (p, q) = (boxOf(a.$2), boxOf(b.$2));
      if (p.y != q.y) return p.y - q.y;
      return p.x != q.x ? p.x - q.x : a.$1 - b.$1;
    });
  return [for (final (_, w) in indexed) w];
}

int bottomOf(List<Json> widgets) => widgets.fold(0, (m, w) {
  final b = boxOf(w);
  return math.max(m, b.y + b.h);
});

Json newWidget(List<Json> others, {String visualization = 'line'}) {
  final small = visualization == 'billboard';
  return {
    'id': newDraftId(),
    'title': '',
    'visualization': visualization,
    'layout': {
      'x': 0,
      'y': bottomOf(others),
      'w': small ? 4 : 6,
      'h': small ? 2 : 3,
    },
    'query': '',
    'markdown': '',
    'unit': '',
    'thresholds': <Object?>[],
    'options': <String, Object?>{'legend': true},
  };
}

/// Puts widgets on the grid in the order they are given. Each one keeps its
/// place, except one that would cover a widget before it, or would be read
/// before it: that one goes down as far as it has to. Columns and sizes stay.
List<Json> _settle(List<Json> ordered) {
  final placed = <Box>[];
  return [
    for (final w in ordered)
      () {
        var b = clampBox(boxOf(w));
        for (var again = true; again && b.y < 10000;) {
          again = false;
          final last = placed.lastOrNull;
          if (last != null && !_before(last, b)) {
            b = (x: b.x, y: b.x > last.x ? last.y : last.y + 1, w: b.w, h: b.h);
            again = true;
          }
          for (final p in placed) {
            if (_overlap(p, b)) {
              b = (x: b.x, y: p.y + p.h, w: b.w, h: b.h);
              again = true;
            }
          }
        }
        placed.add(b);
        return b == boxOf(w) ? w : withBox(w, b);
      }(),
  ];
}

/// One dashboard. Every change answers a new one.
class DashboardDocument {
  DashboardDocument(this.json);

  final Json json;

  /// The same, as the screens read it.
  late final Dashboard view = Dashboard.fromJson(json);

  List<Json> get pages => _maps(json['pages']);

  Json? page(String id) =>
      pages.where((p) => p['id'] == id).firstOrNull ?? pages.firstOrNull;

  List<Json> widgetsOf(String pageId) => _maps(page(pageId)?['widgets']);

  Json? widget(String pageId, String id) =>
      widgetsOf(pageId).where((w) => w['id'] == id).firstOrNull;

  DashboardDocument _with(Json changes) =>
      DashboardDocument({...json, ...changes});

  DashboardDocument _withWidgets(String pageId, List<Json> widgets) => _with({
    'pages': [
      for (final p in pages) p['id'] == pageId ? {...p, 'widgets': widgets} : p,
    ],
  });

  /// Writes [changed] back over the widgets of the page that have its ids, in
  /// the order they were stored in, so that a version shows only what changed.
  DashboardDocument _replace(String pageId, List<Json> changed) {
    final byId = {for (final w in changed) w['id']: w};
    return _withWidgets(pageId, [
      for (final w in widgetsOf(pageId)) byId[w['id']] ?? w,
    ]);
  }

  /// Saves one widget, or adds it under the others. Another size makes room
  /// for itself; nothing else moves.
  DashboardDocument putWidget(String pageId, Json widget) {
    final old = this.widget(pageId, '${widget['id']}');
    if (old == null) {
      final all = widgetsOf(pageId);
      final b = boxOf(widget);
      final placed = withBox(
        widget,
        clampBox((x: 0, y: bottomOf(all), w: b.w, h: b.h)),
      );
      return _withWidgets(pageId, [...all, placed]);
    }
    final next = _replace(pageId, [withBox(widget, boxOf(old))]);
    final size = boxOf(widget);
    return next.resizeWidget(pageId, '${widget['id']}', w: size.w, h: size.h);
  }

  DashboardDocument removeWidget(String pageId, String id) =>
      _withWidgets(pageId, [
        for (final w in widgetsOf(pageId))
          if (w['id'] != id) w,
      ]);

  DashboardDocument duplicateWidget(String pageId, String id, String suffix) {
    final w = widget(pageId, id);
    if (w == null) return this;
    final all = widgetsOf(pageId);
    final title = '${w['title'] ?? ''}';
    final b = boxOf(w);
    return _withWidgets(pageId, [
      ...all,
      withBox(
        {
          ...w,
          'id': newDraftId(),
          'title': title.isEmpty ? '' : '$title $suffix',
        },
        (x: b.x, y: bottomOf(all), w: b.w, h: b.h),
      ),
    ]);
  }

  /// Another width or height. The left edge stays where the widget still fits;
  /// what it would cover goes down.
  DashboardDocument resizeWidget(
    String pageId,
    String id, {
    required int w,
    required int h,
  }) {
    final order = readingOrder(widgetsOf(pageId));
    final i = order.indexWhere((e) => e['id'] == id);
    if (i < 0) return this;
    final b = boxOf(order[i]);
    final next = clampBox((x: b.x, y: b.y, w: w, h: h));
    if (next == b) return this;
    order[i] = withBox(order[i], next);
    return _replace(pageId, _settle(order));
  }

  /// Moves a widget one place up (-1) or down (1) in the reading order.
  ///
  /// The two widgets trade places. Side by side, the pair keeps the columns it
  /// has together; otherwise each takes the corner the other had. Only what
  /// this would cover goes down.
  DashboardDocument moveWidget(String pageId, String id, int by) {
    final order = readingOrder(widgetsOf(pageId));
    final at = order.indexWhere((e) => e['id'] == id);
    final i = math.min(at, at + by);
    if (at < 0 || i < 0 || math.max(at, at + by) >= order.length) return this;
    final (a, b) = (boxOf(order[i]), boxOf(order[i + 1]));
    final beside = a.y == b.y;
    final first = withBox(
      order[i + 1],
      clampBox((x: a.x, y: a.y, w: b.w, h: b.h)),
    );
    final second = withBox(
      order[i],
      clampBox((x: beside ? b.x + b.w - a.w : b.x, y: b.y, w: a.w, h: a.h)),
    );
    order[i] = first;
    order[i + 1] = second;
    return _replace(pageId, _settle(order));
  }

  /// The settings form: name, description, visibility, variables and the list
  /// of pages, each with the widgets it has by now.
  DashboardDocument withSettings({
    required String name,
    required String description,
    required String visibility,
    required List<Json> variables,
    required List<({String id, String name})> pages,
  }) {
    final byId = {for (final p in this.pages) p['id']: p};
    return _with({
      'name': name,
      'description': description,
      'visibility': visibility,
      'variables': variables,
      'pages': [
        for (final p in pages)
          {'widgets': <Object?>[], ...?byId[p.id], 'id': p.id, 'name': p.name},
      ],
    });
  }

  /// What is sent to save it, with the version that was read. The server gives
  /// ids to what is new.
  Json toInput() {
    Json known(Json m) => isDraft(m['id']) ? ({...m}..remove('id')) : m;
    return {
      for (final k in const ['name', 'description', 'visibility', 'variables'])
        k: json[k],
      'pages': [
        for (final p in pages)
          {
            ...known(p),
            'widgets': [
              for (final w in _maps(p['widgets']))
                {
                  ...known(w),
                  if (w['visualization'] == 'markdown')
                    'query': ''
                  else
                    'markdown': '',
                },
            ],
          },
      ],
      'version': json['version'],
    };
  }
}

// ---- variables ----

/// What is selected, by variable. One that is not in it has its default.
typedef VariableValues = Map<String, List<String>>;

/// `*` is everything.
List<String> selectedValues(DashboardVariable v, VariableValues values) {
  final chosen = values[v.name];
  if (chosen != null) return chosen;
  if (v.defaultValue.isNotEmpty) return v.defaultValue;
  return v.includeAll ? const ['*'] : const [];
}

bool isAll(List<String> values) => values.isEmpty || values.contains('*');

/// The selections that go into a share link or a report: without the ones on
/// "all".
Map<String, List<String>> lockedVariables(
  List<DashboardVariable> variables,
  VariableValues values,
) {
  final out = <String, List<String>>{};
  for (final v in variables) {
    final chosen = [
      for (final s in selectedValues(v, values))
        if (s.isNotEmpty) s,
    ];
    if (isAll(chosen)) continue;
    out[v.name] = v.multi ? chosen : chosen.take(1).toList();
  }
  return out;
}

/// The same for a query, where a variable of one value is a text.
Map<String, Object?> requestVariables(
  List<DashboardVariable> variables,
  VariableValues values,
) {
  final locked = lockedVariables(variables, values);
  return {
    for (final v in variables)
      if (locked[v.name] case final chosen?)
        v.name: v.multi ? chosen : chosen.first,
  };
}

/// What a query variable offers: the first facet of every row.
List<String> variableOptions(List<OqlRow> rows) => {
  for (final r in rows)
    if (r.facets.isNotEmpty && r.facets.first.isNotEmpty) r.facets.first,
}.toList();

/// `a, b ,c` as a list.
List<String> splitList(String text) => [
  for (final s in text.split(','))
    if (s.trim().isNotEmpty) s.trim(),
];

// ---- filters across widgets ----

const maxFilters = 10;

/// A value somebody tapped in one widget, which then limits all of them.
class DashboardFilter {
  const DashboardFilter(this.attribute, this.value, this.eventType);

  final String attribute;
  final String value;

  /// The event type it was taken from.
  final String eventType;

  Json toJson() => {
    'attribute': attribute,
    'value': value,
    if (eventType.isNotEmpty) 'event_type': eventType,
  };

  @override
  bool operator ==(Object other) =>
      other is DashboardFilter &&
      other.attribute == attribute &&
      other.value == value;

  @override
  int get hashCode => Object.hash(attribute, value);
}

List<DashboardFilter> filtersForFacets(OqlResult result, List<String> values) =>
    [
      for (final (i, name) in result.facets.indexed)
        if (name.isNotEmpty && i < values.length)
          DashboardFilter(name, values[i], result.eventType),
    ];

/// Adds them, or takes them away when all of them are set already.
List<DashboardFilter> toggleFilters(
  List<DashboardFilter> current,
  List<DashboardFilter> tapped,
) {
  if (tapped.every(current.contains)) {
    return [
      for (final f in current)
        if (!tapped.contains(f)) f,
    ];
  }
  final next = {...current, ...tapped}.toList();
  return next.length > maxFilters
      ? next.sublist(next.length - maxFilters)
      : next;
}

// ---- files ----

enum ImportError { json, format }

/// Reads an exported dashboard. The server checks the details.
(Json?, ImportError?) parseDashboardFile(String text) {
  Object? v;
  try {
    v = jsonDecode(text);
  } on FormatException {
    return (null, ImportError.json);
  }
  if (v is! Map ||
      v['openlog_dashboard'] == null ||
      v['name'] is! String ||
      v['pages'] is! List) {
    return (null, ImportError.format);
  }
  return (
    {
      ...v.cast<String, Object?>(),
      'description': v['description'] is String ? v['description'] : '',
      'variables': v['variables'] is List ? v['variables'] : <Object?>[],
    },
    null,
  );
}

String exportFileName(String name) {
  var slug = name
      .toLowerCase()
      .replaceAll(RegExp(r'[^a-z0-9]+'), '-')
      .replaceAll(RegExp(r'^-+|-+$'), '');
  if (slug.length > 60) slug = slug.substring(0, 60);
  return '${slug.isEmpty ? 'dashboard' : slug}.openlog-dashboard.json';
}
