// The order of the sections of the start page and which are shown: by dragging,
// and the same with buttons.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../overview.dart';
import 'theme.dart';

class OverviewEditScreen extends StatelessWidget {
  const OverviewEditScreen({super.key, required this.controller});

  final OverviewController controller;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = colorsOf(context);
    return Scaffold(
      appBar: AppBar(
        title: Text(l.overviewEditTitle),
        actions: [
          TextButton(
            key: const Key('overview-usual'),
            onPressed: () => controller.arrange(usualLayout),
            child: Text(l.overviewEditReset),
          ),
        ],
      ),
      body: ListenableBuilder(
        listenable: controller,
        builder: (context, _) {
          final layout = controller.layout ?? usualLayout;
          final shown = [
            for (final s in layout.order)
              if (overviewSections.contains(s)) s,
          ];
          void move(int from, int to) =>
              controller.arrange(moveSection(layout, from, to));
          return ReorderableListView(
            padding: const EdgeInsets.fromLTRB(14, 12, 14, 24),
            buildDefaultDragHandles: false,
            // The new index counts the dragged one too.
            onReorder: (from, to) => move(from, to > from ? to - 1 : to),
            header: Padding(
              padding: const EdgeInsets.only(bottom: 12),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    l.overviewEditHint,
                    style: TextStyle(color: c.mutedForeground),
                  ),
                  if (controller.layoutFailed)
                    Padding(
                      padding: const EdgeInsets.only(top: 8),
                      child: Text(
                        l.overviewEditSaveFailed,
                        style: TextStyle(color: c.destructiveText),
                      ),
                    ),
                ],
              ),
            ),
            children: [
              for (final (i, s) in shown.indexed)
                Card(
                  key: ValueKey(s),
                  margin: const EdgeInsets.only(bottom: 8),
                  child: Row(
                    children: [
                      ReorderableDragStartListener(
                        index: i,
                        child: const Padding(
                          padding: EdgeInsets.all(12),
                          child: Icon(Icons.drag_indicator, size: 20),
                        ),
                      ),
                      Expanded(
                        child: Text(
                          sectionName(l, s),
                          style: layout.hidden.contains(s)
                              ? TextStyle(color: c.mutedForeground)
                              : null,
                        ),
                      ),
                      IconButton(
                        key: Key('up-$s'),
                        tooltip: l.overviewEditUp(sectionName(l, s)),
                        onPressed: i == 0 ? null : () => move(i, i - 1),
                        icon: const Icon(Icons.arrow_upward, size: 20),
                      ),
                      IconButton(
                        key: Key('down-$s'),
                        tooltip: l.overviewEditDown(sectionName(l, s)),
                        onPressed: i == shown.length - 1
                            ? null
                            : () => move(i, i + 1),
                        icon: const Icon(Icons.arrow_downward, size: 20),
                      ),
                      Semantics(
                        label: l.overviewEditShow(sectionName(l, s)),
                        child: Switch(
                          key: Key('show-$s'),
                          value: !layout.hidden.contains(s),
                          onChanged: (_) =>
                              controller.arrange(toggleSection(layout, s)),
                        ),
                      ),
                      const SizedBox(width: 8),
                    ],
                  ),
                ),
            ],
          );
        },
      ),
    );
  }
}
