// The Changes tab of a host. Everything in a row was written on the monitored
// host, so it is only ever shown as text.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../host_changes.dart';
import '../sections.dart';
import '../session.dart';
import '../time_range.dart';
import 'infra_sort.dart';
import 'inventory_screen.dart' show inventoryCategoryLabel;
import 'list_paging.dart';
import 'list_scaffold.dart';
import 'range_picker.dart' show rangeChipLabel;
import 'severity.dart';
import 'theme.dart';

(String, SeverityLevel) changeKindLabel(L l, InventoryChangeKind kind) =>
    switch (kind) {
      InventoryChangeKind.added => (l.changeAdded, SeverityLevel.warning),
      InventoryChangeKind.removed => (l.changeRemoved, SeverityLevel.unknown),
      InventoryChangeKind.changed => (l.changeChanged, SeverityLevel.info),
      _ => (kind.wire, SeverityLevel.unknown),
    };

class HostChangesScreen extends StatefulWidget {
  const HostChangesScreen({
    super.key,
    required this.session,
    required this.sections,
    required this.hostId,
    required this.hostName,
    this.window,
  });

  final SessionController session;
  final Sections sections;
  final String hostId;
  final String hostName;

  /// Opens on this window instead of the last days.
  final TimeRange? window;

  @override
  State<HostChangesScreen> createState() => _HostChangesScreenState();
}

class _HostChangesScreenState extends State<HostChangesScreen> {
  late final _c = HostChangesController(
    widget.sections.client,
    widget.hostId,
    window: widget.window,
  );
  final _search = TextEditingController();

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _c.refresh());
  }

  @override
  void dispose() {
    _c.dispose();
    _search.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Scaffold(
      appBar: AppBar(
        title: Text(l.hostTabChanges, overflow: TextOverflow.ellipsis),
      ),
      body: ListenableBuilder(
        listenable: _c,
        builder: (context, _) => ListScreen<InventoryChange>(
          controller: _c,
          baseUrl: widget.session.baseUrl ?? '',
          emptyTitle: _c.notOffered
              ? l.serverNotOffered
              : '${l.changesEmpty}\n${l.changesEmptyHint}',
          search: _filters(context),
          footer: LoadMoreTile(controller: _c),
          itemBuilder: (context, i) => ChangeCard(change: _c.items[i]),
        ),
      ),
    );
  }

  Widget _filters(BuildContext context) {
    final l = L.of(context);
    Widget pick<T>(
      String key,
      T value,
      List<(T, String)> options,
      void Function(T) onPick,
    ) => DropdownButton<T>(
      key: Key(key),
      value: value,
      underline: const SizedBox.shrink(),
      items: [
        for (final (v, label) in options)
          DropdownMenuItem(value: v, child: Text(label)),
      ],
      onChanged: (v) {
        if (v != null && v != value) onPick(v);
      },
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        TextField(
          key: const Key('changes-search'),
          controller: _search,
          textInputAction: TextInputAction.search,
          onSubmitted: (v) => _c.filter(query: v),
          decoration: InputDecoration(
            hintText: l.changesSearch,
            prefixIcon: const Icon(Icons.search),
            border: const OutlineInputBorder(),
            isDense: true,
          ),
        ),
        Wrap(
          spacing: 12,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            pick('changes-days', _c.window == null ? _c.days : 0, [
              if (_c.window != null) (0, rangeChipLabel(l, _c.window!)),
              for (final d in changeDays) (d, l.changesLastDays(d)),
            ], (v) => _c.filter(days: v)),
            pick('changes-category', _c.category, [
              ('', l.changesAnyCategory),
              for (final c in changeCategories)
                (c, inventoryCategoryLabel(l, c)),
            ], (v) => _c.filter(category: v)),
            pick('changes-kind', _c.kind, [
              ('', l.changesAnyKind),
              for (final k in changeKinds)
                (
                  k,
                  changeKindLabel(
                    l,
                    InventoryChangeKind.fromJson(k, 'kind'),
                  ).$1,
                ),
            ], (v) => _c.filter(kind: v)),
            FilterChip(
              key: const Key('changes-unexplained'),
              label: Text(l.changesHidePackages),
              selected: _c.unexplained,
              onSelected: (v) => _c.filter(unexplained: v),
            ),
          ],
        ),
        ListSortBar(
          controller: _c,
          columns: changeSorts,
          label: (s) => infraSortLabel(l, s),
        ),
        Padding(
          padding: const EdgeInsets.only(bottom: 6),
          child: Text(
            l.changesHint,
            style: Theme.of(context).textTheme.bodySmall?.copyWith(
              color: Theme.of(context).colorScheme.onSurfaceVariant,
            ),
          ),
        ),
      ],
    );
  }
}

class ChangeCard extends StatelessWidget {
  const ChangeCard({super.key, required this.change});

  final InventoryChange change;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final c = change;
    final (kind, level) = changeKindLabel(l, c.kind);

    Widget fields(Map<String, Object?>? before, Map<String, Object?>? after) =>
        Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            for (final f in fieldChanges(before, after))
              Text(
                f.from != null && f.to != null
                    ? '${f.field}: ${f.from} → ${f.to}'
                    : '${f.field}: ${f.to ?? f.from}',
                style: muted,
              ),
          ],
        );

    return Card(
      key: Key('change-${c.category.wire}-${c.key}-${c.kind.wire}'),
      margin: const EdgeInsets.symmetric(vertical: 6, horizontal: 4),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(c.key, style: theme.textTheme.titleSmall),
            const SizedBox(height: 6),
            Wrap(
              spacing: 8,
              runSpacing: 4,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                Tag(label: kind, level: level),
                Text(inventoryCategoryLabel(l, c.category.wire), style: muted),
                Text(relativeTimeOf(l, c.time), style: muted),
              ],
            ),
            const SizedBox(height: 6),
            fields(c.old, c.newValue),
            if (c.explainedBy.isNotEmpty && c.category.wire != 'package')
              Text(l.changeByPackage(packageName(c.explainedBy)), style: muted),
            if (c.related.isNotEmpty)
              Theme(
                data: theme.copyWith(dividerColor: Colors.transparent),
                child: ExpansionTile(
                  tilePadding: EdgeInsets.zero,
                  childrenPadding: const EdgeInsets.only(left: 12, bottom: 8),
                  expandedCrossAxisAlignment: CrossAxisAlignment.start,
                  title: Text(l.changeRelated(c.related.length), style: muted),
                  children: [
                    for (final r in c.related) ...[
                      Text(
                        '${inventoryCategoryLabel(l, r.category.wire)} · ${r.key} · ${changeKindLabel(l, r.kind).$1}',
                        style: theme.textTheme.bodySmall,
                      ),
                      fields(r.old, r.newValue),
                    ],
                  ],
                ),
              ),
            if (c.duringDeployment ?? false)
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: Tooltip(
                  message: l.changeDuringDeploymentHint,
                  child: Tag(label: l.changeDuringDeployment),
                ),
              ),
            for (final d in c.deployments)
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: Row(
                  children: [
                    Icon(
                      Icons.rocket_launch_outlined,
                      size: 14,
                      color: colorsOf(context).primary,
                    ),
                    const SizedBox(width: 6),
                    Expanded(
                      child: Text(
                        '${l.changeDeployment}: ${d.service} '
                        '${d.previousVersion.isEmpty ? d.version : '${d.previousVersion} → ${d.version}'} · '
                        '${relativeTimeOf(l, d.timestamp)}',
                        style: theme.textTheme.bodySmall,
                      ),
                    ),
                  ],
                ),
              ),
          ],
        ),
      ),
    );
  }
}
