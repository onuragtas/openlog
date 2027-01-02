// What a dashboard was before: its versions, what each one changed, and going
// back to one. Going back saves the old version as a new one.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../dashboard_document.dart';
import '../detail.dart';
import '../session.dart';
import '../step_up.dart';
import 'dashboard_parts.dart';
import 'detail_scaffold.dart';
import 'form_parts.dart';
import 'security_labels.dart' show confirmSecurity, securityMoment;

class _Versions extends DetailController<DashboardVersionList> {
  _Versions(this.client, this.id);

  final OpenlogClient client;
  final String id;

  @override
  String get forbiddenKind => 'dashboardsForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<DashboardVersionList> fetch() => client.dashboardVersions(id);
}

/// Answers the document when a version was restored.
class DashboardVersionsScreen extends StatefulWidget {
  const DashboardVersionsScreen({
    super.key,
    required this.session,
    required this.client,
    required this.dashboard,
  });

  final SessionController session;
  final OpenlogClient client;
  final Dashboard dashboard;

  @override
  State<DashboardVersionsScreen> createState() =>
      _DashboardVersionsScreenState();
}

class _DashboardVersionsScreenState extends State<DashboardVersionsScreen>
    with Changes<DashboardVersionsScreen> {
  late final _c = _Versions(widget.client, widget.dashboard.id);
  int? _open;
  DashboardVersionDetail? _detail;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _c.refresh());
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  Future<void> _look(int version) async {
    final same = _open == version;
    setState(() {
      _open = same ? null : version;
      _detail = null;
      failure = null;
    });
    if (same) return;
    final (found, failed) = await attempt(
      () => widget.client.dashboardVersion(widget.dashboard.id, version),
    );
    if (!mounted || _open != version) return;
    setState(() {
      _detail = found;
      failure = failed;
    });
  }

  Future<void> _restore(int version) async {
    final l = L.of(context);
    final sure = await confirmSecurity(
      context,
      title: l.dashboardsHistoryRestore,
      body: l.dashboardsHistoryConfirmRestore(version),
      action: l.dashboardsHistoryRestoreAction,
    );
    if (!sure) return;
    final done = await run(() async {
      try {
        return (
          await widget.client.restoreDashboardVersion(
            widget.dashboard.id,
            version,
            current: widget.dashboard.version,
          ),
          false,
        );
      } on ApiException catch (e) {
        if (e.status != 409) rethrow;
        return (const <String, Object?>{}, true);
      }
    });
    if (done == null || !mounted) return;
    final (Json document, conflict) = done.$1;
    if (conflict) {
      return setState(
        () => failure = const SessionFailure('dashboardConflict', ''),
      );
    }
    Navigator.of(context).pop(document);
  }

  /// Reads the dashboard as it is now, which the screen behind then shows.
  Future<void> _reload() async {
    final now = await run(() => widget.client.dashboard(widget.dashboard.id));
    if (now != null && mounted) Navigator.of(context).pop(now.$1);
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailScreen<DashboardVersionList>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      title: L.of(context).dashboardsHistoryTitle,
      subtitle: widget.dashboard.name,
      builder: _content,
    ),
  );

  List<Widget> _content(BuildContext context, DashboardVersionList list) {
    final l = L.of(context);
    final current = widget.dashboard.version;
    return [
      Text(
        l.dashboardsHistoryHint(list.versions.length),
        style: mutedText(context),
      ),
      const SizedBox(height: 8),
      for (final v in list.versions)
        Card(
          key: Key('version-${v.version}'),
          margin: const EdgeInsets.symmetric(vertical: 5),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              ListTile(
                title: Text(
                  [
                    l.dashboardsHistoryVersion(v.version),
                    if (v.version == current) l.dashboardsHistoryCurrent,
                  ].join(' · '),
                ),
                subtitle: Text(
                  [
                    if (v.restoredFrom case final from?)
                      l.dashboardsHistoryRestoredFrom(from),
                    '${securityMoment(v.createdAt)} · '
                        '${v.authorEmail.isEmpty ? l.dashboardsHistoryUnknownAuthor : v.authorEmail}',
                    l.dashboardWidgets(v.widgetCount, v.pageCount),
                  ].join('\n'),
                ),
                trailing: Icon(
                  _open == v.version ? Icons.expand_less : Icons.expand_more,
                ),
                onTap: busy ? null : () => _look(v.version),
              ),
              if (_open == v.version)
                Padding(
                  padding: const EdgeInsets.fromLTRB(16, 0, 16, 14),
                  child: _opened(l, v.version, list.canRestore),
                ),
            ],
          ),
        ),
    ];
  }

  Widget _opened(L l, int version, bool mayRestore) {
    final d = _detail;
    final titles = Theme.of(context).textTheme.titleSmall;
    final other = version != widget.dashboard.version;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (d == null && failure == null) const LinearProgressIndicator(),
        if (d != null) ...[
          Text(l.dashboardsHistoryChanges, style: titles),
          const SizedBox(height: 4),
          if (d.changes case final c?)
            _Diff(c)
          else
            Text(l.dashboardsHistoryFirstVersion, style: mutedText(context)),
          if (other) ...[
            const SizedBox(height: 12),
            Text(l.dashboardsHistoryRestoreEffect, style: titles),
            const SizedBox(height: 4),
            _Diff(d.differencesFromCurrent),
          ],
        ],
        DashboardFailure(
          failure: failure,
          baseUrl: widget.session.baseUrl ?? '',
          onReload: _reload,
        ),
        if (d != null && other && mayRestore) ...[
          const SizedBox(height: 12),
          FormButtons(
            actionKey: const Key('version-restore'),
            action: l.dashboardsHistoryRestore,
            busy: busy,
            onAction: () => _restore(version),
          ),
        ],
      ],
    );
  }
}

class _Diff extends StatelessWidget {
  const _Diff(this.diff);

  final DashboardDiff diff;

  static String _field(L l, DashboardWidgetRefFieldsItem f) => switch (f) {
    DashboardWidgetRefFieldsItem.title => l.dashboardsHistoryFieldsTitle,
    DashboardWidgetRefFieldsItem.visualization =>
      l.dashboardsHistoryFieldsVisualization,
    DashboardWidgetRefFieldsItem.layout => l.dashboardsHistoryFieldsLayout,
    DashboardWidgetRefFieldsItem.query => l.dashboardsHistoryFieldsQuery,
    DashboardWidgetRefFieldsItem.markdown => l.dashboardsHistoryFieldsMarkdown,
    DashboardWidgetRefFieldsItem.unit => l.dashboardsHistoryFieldsUnit,
    DashboardWidgetRefFieldsItem.thresholds =>
      l.dashboardsHistoryFieldsThresholds,
    DashboardWidgetRefFieldsItem.options => l.dashboardsHistoryFieldsOptions,
    DashboardWidgetRefFieldsItem.page => l.dashboardsHistoryFieldsPage,
    DashboardWidgetRefFieldsItem.unknown => '',
  };

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final d = diff;
    String title(DashboardWidgetRef w) =>
        w.title.isEmpty ? l.dashboardsWidgetUntitled : w.title;
    String pages(List<DashboardPageRef> p) =>
        [for (final e in p) e.name].join(', ');
    String widgets(List<DashboardWidgetRef> w) => w.map(title).join(', ');
    final lines = [
      if (d.name) l.dashboardsHistoryDiffName,
      if (d.description) l.dashboardsHistoryDiffDescription,
      if (d.visibility) l.dashboardsHistoryDiffVisibility,
      if (d.variables) l.dashboardsHistoryDiffVariables,
      if (d.pagesAdded.isNotEmpty)
        l.dashboardsHistoryDiffPagesAdded(pages(d.pagesAdded)),
      if (d.pagesRemoved.isNotEmpty)
        l.dashboardsHistoryDiffPagesRemoved(pages(d.pagesRemoved)),
      if (d.pagesRenamed.isNotEmpty)
        l.dashboardsHistoryDiffPagesRenamed(pages(d.pagesRenamed)),
      if (d.widgetsAdded.isNotEmpty)
        l.dashboardsHistoryDiffWidgetsAdded(
          d.widgetsAdded.length,
          widgets(d.widgetsAdded),
        ),
      if (d.widgetsRemoved.isNotEmpty)
        l.dashboardsHistoryDiffWidgetsRemoved(
          d.widgetsRemoved.length,
          widgets(d.widgetsRemoved),
        ),
      for (final w in d.widgetsChanged)
        l.dashboardsHistoryDiffWidgetChanged(
          title(w),
          [
            for (final f in w.fields ?? const <DashboardWidgetRefFieldsItem>[])
              if (_field(l, f).isNotEmpty) _field(l, f),
          ].join(', '),
        ),
    ];
    return Text(
      lines.isEmpty
          ? l.dashboardsHistoryDiffNone
          : [for (final s in lines) '• $s'].join('\n'),
    );
  }
}
