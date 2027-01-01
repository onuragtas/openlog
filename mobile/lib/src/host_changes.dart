// What changed on a host between its inventory snapshots (api.md "Inventory changes").
//
// The same filters, defaults, order and wording rules as the web's Changes tab;
// `fieldChanges` is its `lib/changes.ts` and is tested with the same values.
import 'dart:convert';

import 'api/client.dart';
import 'api/schema.g.dart';
import 'list_controller.dart';
import 'time_range.dart';

/// The categories a change can have, in the order of the web's filter.
const changeCategories = [
  'package',
  'listening_port',
  'user',
  'systemd_unit',
  'discovered_service',
  'container',
  'kernel_module',
  'mount',
  'network_interface',
  'os',
  'hardware',
  'launchd_service',
  'windows_service',
];
const changeKinds = ['added', 'removed', 'changed'];

/// Days to look back; changes are kept for 90.
const changeDays = [1, 7, 30, 90];

/// One field of a change. [from] is null for what was added, [to] for what was
/// removed.
typedef FieldChange = ({String field, String? from, String? to});

String _text(Object? v) {
  if (v == null || v == '') return '–';
  if (v is List) return v.isEmpty ? '–' : v.map(_text).join(', ');
  if (v is Map) return jsonEncode(v);
  return '$v';
}

/// The fields that differ, or every field of an item that came or went.
List<FieldChange> fieldChanges(
  Map<String, Object?>? before,
  Map<String, Object?>? after,
) {
  if (before == null || after == null) {
    final only = after ?? before ?? const <String, Object?>{};
    return [
      for (final e in only.entries)
        if (_text(e.value) != '–')
          (
            field: e.key,
            from: after == null ? _text(e.value) : null,
            to: after == null ? null : _text(e.value),
          ),
    ];
  }
  final fields = {...before.keys, ...after.keys}.toList()..sort();
  return [
    for (final f in fields)
      if (jsonEncode(before[f]) != jsonEncode(after[f]))
        (field: f, from: _text(before[f]), to: _text(after[f])),
  ];
}

/// "dpkg:nginx" → "nginx": the manager only makes the key unique.
String packageName(String key) => key.substring(key.indexOf(':') + 1);

class HostChangesController extends PagedListController<InventoryChange> {
  HostChangesController(this._client, this.hostId, {this.window})
    : super(
        sort: 'time',
        ascendingSorts: const {'category', 'key', 'kind', 'relevance'},
      );

  final OpenlogClient _client;
  final String hostId;

  int days = 7;

  /// Instead of the days: the window of an incident, until days are picked.
  TimeRange? window;

  /// Empty is all of them.
  String category = '';
  String kind = '';

  /// Leave out what a package installation, upgrade or removal explains.
  bool unexplained = false;
  String query = '';

  /// A server older than this list has no such endpoint, which is not a failure.
  bool notOffered = false;

  @override
  String get forbiddenKind => 'sectionForbidden';

  Future<void> filter({
    int? days,
    String? category,
    String? kind,
    bool? unexplained,
    String? query,
  }) {
    if (days != null) window = null;
    this.days = days ?? this.days;
    this.category = category ?? this.category;
    this.kind = kind ?? this.kind;
    this.unexplained = unexplained ?? this.unexplained;
    this.query = query ?? this.query;
    return refresh();
  }

  @override
  Future<ListPage<InventoryChange>> fetchPage(int offset) async {
    try {
      final page = await _client.hostChanges(
        hostId,
        from: window?.from ?? DateTime.now().subtract(Duration(days: days)),
        to: window?.to,
        category: category,
        kind: kind,
        unexplained: unexplained,
        q: query.trim(),
        sort: sort,
        dir: dir,
        limit: limit,
        offset: offset,
      );
      notOffered = false;
      return ListPage(page.changes, hasMore: page.hasMore);
    } on ApiException catch (e) {
      if (!e.noSuchEndpoint) rethrow;
      notOffered = true;
      return const ListPage([]);
    }
  }
}
