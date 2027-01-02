// The dashboards: the list, and one of them with the changes made to it.
import 'dart:async';

import 'package:flutter/foundation.dart';

import 'api/client.dart';
import 'api/schema.g.dart';
import 'dashboard_document.dart';
import 'list_controller.dart';
import 'session.dart';
import 'step_up.dart';

/// The list. The server sends all of it, so it is sorted here, as on the web.
class DashboardsController extends PagedListController<DashboardSummary> {
  DashboardsController(this._client)
    : super(
        sort: 'name',
        dir: 'asc',
        ascendingSorts: const {'name', 'visibility', 'owner'},
      );

  static const sorts = ['name', 'visibility', 'widgets', 'owner', 'updated'];

  final OpenlogClient _client;

  String query = '';

  /// What the organization allows: share links, and where reports may go. Null
  /// where the caller may not read it or the installation has none.
  DashboardSettings? settings;

  /// An installation without accounts has no dashboards.
  bool unavailable = false;

  @override
  String get forbiddenKind => 'dashboardsForbidden';

  @override
  Future<ListPage<DashboardSummary>> fetchPage(int offset) async {
    final List<DashboardSummary> found;
    try {
      found = (await _client.dashboards(q: query.trim())).dashboards;
      unavailable = false;
    } on ApiException catch (e) {
      if (!e.noSuchEndpoint) rethrow;
      unavailable = true;
      return const ListPage([]);
    }
    try {
      settings = await _client.dashboardSettings();
    } on ApiException {
      settings = null;
    } on ApiUnreachable {
      settings = null;
    }
    return ListPage(_sorted(found));
  }

  List<DashboardSummary> _sorted(List<DashboardSummary> all) {
    int text(String a, String b) => a.toLowerCase().compareTo(b.toLowerCase());
    final up = dir == 'asc' ? 1 : -1;
    return [...all]..sort((a, b) {
      final d = switch (sort) {
        'visibility' => text(a.visibility.wire, b.visibility.wire),
        'widgets' => a.widgetCount - b.widgetCount,
        'owner' => text(a.createdByEmail, b.createdByEmail),
        'updated' => a.updatedAt.compareTo(b.updatedAt),
        _ => text(a.name, b.name),
      };
      return d != 0 ? d * up : text(a.name, b.name);
    });
  }
}

typedef DashboardChange = DashboardDocument Function(DashboardDocument d);

/// One dashboard: its widgets, and what each widget's query answered.
///
/// A widget holds a query, not data, so opening a dashboard is one request for
/// the layout and then one per widget of the page. They run one after another
/// rather than all at once: a page can hold twenty, and twenty concurrent
/// queries from a phone is a load spike the person did not ask for.
///
/// Changes are applied here first and saved as a whole document, one save at a
/// time. They are kept as functions: what was done while a save was on its way
/// is done again on top of what the server answered.
class DashboardViewController extends ChangeNotifier {
  DashboardViewController(this.client, this.id);

  final OpenlogClient client;
  final String id;

  /// As the server has it, and the same with the changes not saved yet.
  DashboardDocument? _stored;
  DashboardDocument? _shown;

  DashboardDocument? get document => _shown;
  Dashboard? get dashboard => _shown?.view;

  /// Widget id to its answer, filled in as each query returns, so the screen
  /// shows the first widget while the last is still running.
  final Map<String, OqlResult> results = {};

  /// Widget id to why its query did not answer. One widget failing is not the
  /// dashboard failing: the other nineteen are still worth showing.
  final Map<String, String> widgetErrors = {};

  /// What each answer above was asked with.
  final Map<String, String> _asked = {};

  bool loading = false;
  SessionFailure? failure;

  String _pageId = '';
  VariableValues variables = const {};
  List<DashboardFilter> filters = const [];

  String get pageId => _shown?.page(_pageId)?['id'] as String? ?? '';

  /// The widgets of the page, in reading order.
  List<DashboardWidget> get widgets => [
    for (final w in readingOrder(_shown?.widgetsOf(_pageId) ?? const []))
      DashboardWidget.fromJson(w),
  ];

  Map<String, Object?> get queryVariables =>
      requestVariables(dashboard?.variables ?? const [], variables);

  int _generation = 0;
  bool _gone = false;

  void _tell() {
    if (!_gone) notifyListeners();
  }

  /// Reads the dashboard again. What was not saved is given up.
  Future<void> load() async {
    _timer?.cancel();
    _pending.clear();
    conflict = false;
    saveFailure = null;
    loading = true;
    failure = null;
    notifyListeners();
    await _saving;
    try {
      final read = DashboardDocument(await client.dashboard(id));
      read.view; // what cannot be read is said here
      _stored = _shown = read;
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      failure = switch (e.status) {
        403 => const SessionFailure('dashboardsForbidden', ''),
        404 => const SessionFailure('detailGone', ''),
        _ => SessionFailure('unexpected', e.message),
      };
    } on ApiShapeError catch (e) {
      failure = SessionFailure('unexpected', e.toString());
    }
    if (failure != null) {
      loading = false;
      _tell();
      return;
    }
    await runWidgets(again: true);
  }

  /// Runs the queries of the page. Without [again] only those that were not
  /// asked like this before.
  Future<void> runWidgets({bool again = false}) async {
    if (_gone) return;
    final generation = ++_generation;
    loading = true;
    _tell();
    final vars = queryVariables;
    final sent = [for (final f in filters) f.toJson()];
    final range = client.windowQuery();
    final window = client.window?.call();
    for (final widget in widgets) {
      if (widget.visualization == DashboardVisualization.markdown ||
          widget.query.trim().isEmpty ||
          isDraft(widget.id)) {
        continue;
      }
      final asked = '${widget.query}\n$vars\n$sent\n${window.hashCode}';
      if (!again && _asked[widget.id] == asked) continue;
      try {
        final answer = await client.runQuery(
          widget.query,
          range: range,
          variables: vars,
          filters: sent,
        );
        if (generation != _generation || _gone) return;
        results[widget.id] = answer;
        widgetErrors.remove(widget.id);
      } on ApiUnreachable {
        if (generation != _generation || _gone) return;
        results.remove(widget.id);
        widgetErrors[widget.id] = '';
      } on ApiException catch (e) {
        if (generation != _generation || _gone) return;
        results.remove(widget.id);
        widgetErrors[widget.id] = e.message;
      } on ApiShapeError catch (e) {
        if (generation != _generation || _gone) return;
        results.remove(widget.id);
        widgetErrors[widget.id] = e.toString();
      }
      _asked[widget.id] = asked;
      _tell();
    }
    if (generation != _generation) return;
    loading = false;
    _tell();
  }

  void showPage(String id) {
    _pageId = id;
    runWidgets();
  }

  void setVariable(String name, List<String> values) {
    variables = {...variables, name: values};
    runWidgets();
  }

  void setFilters(List<DashboardFilter> next) {
    filters = next;
    runWidgets();
  }

  // ---- changing it ----

  /// Somebody else saved it in the meantime. Nothing more is saved from here
  /// until it has been read again.
  bool conflict = false;

  /// Why the last save did not work, with the changes still waiting.
  SessionFailure? saveFailure;

  final List<DashboardChange> _pending = [];
  Timer? _timer;
  Future<void>? _saving;

  bool get saving => _saving != null;
  bool get unsaved => _pending.isNotEmpty || saving;

  /// Applies [change] and saves it after [wait], which gathers several taps
  /// on "up" into one version.
  void change(DashboardChange change, {Duration wait = Duration.zero}) {
    final now = _shown;
    if (now == null || conflict) return;
    _shown = change(now);
    _pending.add(change);
    notifyListeners();
    _timer?.cancel();
    if (wait == Duration.zero) {
      unawaited(save());
    } else {
      _timer = Timer(wait, save);
    }
  }

  /// Saves what is waiting. Also what to call before something that needs the
  /// stored version, such as the version history.
  Future<void> save() {
    _timer?.cancel();
    return _saving ??= _drain().whenComplete(() {
      _saving = null;
      _tell();
    });
  }

  Future<void> _drain() async {
    while (_pending.isNotEmpty && !conflict) {
      final sent = _pending.length;
      saveFailure = null;
      final input = _shown!.toInput();
      final (answer, failed) = await _put(input);
      if (answer == null) {
        if (!conflict) saveFailure = failed;
        return;
      }
      // A reload in the meantime has given these changes up.
      if (_pending.length < sent) return;
      _pending.removeRange(0, sent);
      _adopt(answer);
    }
  }

  Future<(Json?, SessionFailure?)> _put(Json input) async {
    try {
      return (await client.updateDashboard(id, input), null);
    } on ApiUnreachable {
      return (null, const SessionFailure('unreachable', ''));
    } on ApiException catch (e) {
      if (e.status == 409) {
        conflict = true;
        return (null, const SessionFailure('dashboardConflict', ''));
      }
      return (null, changeFailureOf(e));
    }
  }

  /// Takes what the server answered, with what has been done since on top.
  void _adopt(Json answer) {
    _stored = DashboardDocument(answer);
    _shown = _pending.fold<DashboardDocument>(_stored!, (d, c) => c(d));
    _tell();
    runWidgets();
  }

  /// Saves the change of a form at once. What went wrong is the form's to
  /// show, and the change is not kept here then. Null when it worked.
  Future<SessionFailure?> commit(DashboardChange change) async {
    while (unsaved) {
      await save();
      if (conflict) return const SessionFailure('dashboardConflict', '');
      if (saveFailure != null) return saveFailure;
    }
    final now = _shown;
    if (now == null) return const SessionFailure('detailGone', '');
    if (conflict) return const SessionFailure('dashboardConflict', '');
    final done = Completer<void>();
    _saving = done.future;
    _tell();
    final (answer, failed) = await _put(change(now).toInput());
    _saving = null;
    done.complete();
    if (answer != null) {
      _adopt(answer);
      if (_pending.isNotEmpty) unawaited(save());
    } else {
      _tell();
    }
    return failed;
  }

  /// A version that was restored, or a dashboard another screen has changed.
  void replaced(Json answer) {
    _timer?.cancel();
    _pending.clear();
    conflict = false;
    saveFailure = null;
    _adopt(answer);
  }

  /// Gives up what could not be saved.
  void discard() {
    _pending.clear();
    saveFailure = null;
    _shown = _stored;
    notifyListeners();
    runWidgets();
  }

  @override
  void dispose() {
    // A move that was still waiting is sent; its answer interests nobody.
    if (_timer?.isActive ?? false) unawaited(save());
    _gone = true;
    super.dispose();
  }
}
