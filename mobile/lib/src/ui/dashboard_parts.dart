// What the dashboard screens share: one widget drawn, its size on the web's
// grid, and the two things that can go wrong with a form.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../dashboard_document.dart';
import '../session.dart';
import 'failure_text.dart';
import 'form_parts.dart';
import 'markdown_view.dart';
import 'oql_view.dart';
import 'security_labels.dart' show confirmSecurity;

/// What a widget shows: its text, or the answer to its query.
class DashboardWidgetBody extends StatelessWidget {
  const DashboardWidgetBody({
    super.key,
    required this.widget,
    required this.result,
    this.error,
    this.onSelect,
  });

  final DashboardWidget widget;
  final OqlResult? result;
  final String? error;
  final void Function(OqlResult result, List<String> values)? onSelect;

  /// As tall as the web's plot, within what a phone can show at once.
  double get _height {
    final h = widget.layout.h;
    return (h * 80 + (h - 1) * 12 - 110).clamp(110, 300).toDouble();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    if (widget.visualization == DashboardVisualization.markdown) {
      return MarkdownView(text: widget.markdown);
    }
    if (error case final e?) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            l.dashboardWidgetFailed,
            style: TextStyle(color: Theme.of(context).colorScheme.error),
          ),
          // The server says what is wrong with the query.
          if (e.isNotEmpty) Text(e, style: mutedText(context)),
        ],
      );
    }
    if (widget.query.trim().isEmpty) {
      return Text(l.dashboardNoQuery, style: mutedText(context));
    }
    final r = result;
    if (r == null) {
      return const Align(
        alignment: Alignment.centerLeft,
        child: SizedBox.square(
          dimension: 18,
          child: CircularProgressIndicator(strokeWidth: 2),
        ),
      );
    }
    final ignored = {...?r.metadata.ignoredFilters};
    final select = onSelect;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (ignored.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(bottom: 6),
            child: Text(
              l.dashboardsFiltersIgnored(ignored.join(', ')),
              style: mutedText(context),
            ),
          ),
        OqlChart(
          result: r,
          visualization: widget.visualization,
          unit: widget.unit,
          thresholds: widget.thresholds,
          options: widget.options,
          height: _height,
          onSelect: select == null ? null : (values) => select(r, values),
        ),
      ],
    );
  }
}

String visualizationName(L l, String v) => switch (v) {
  'line' => l.dashboardsVisualizationsLine,
  'area' => l.dashboardsVisualizationsArea,
  'bar' => l.dashboardsVisualizationsBar,
  'table' => l.dashboardsVisualizationsTable,
  'billboard' => l.dashboardsVisualizationsBillboard,
  'pie' => l.dashboardsVisualizationsPie,
  'heatmap' => l.dashboardsVisualizationsHeatmap,
  'markdown' => l.dashboardsVisualizationsMarkdown,
  _ => v,
};

String widthName(L l, int columns) => switch (columns) {
  3 => l.dashboardsSizeQuarter,
  4 => l.dashboardsSizeThird,
  6 => l.dashboardsSizeHalf,
  8 => l.dashboardsSizeTwoThirds,
  9 => l.dashboardsSizeThreeQuarters,
  12 => l.dashboardsSizeFull,
  _ => l.dashboardsSizeColumns(columns),
};

/// How wide and how tall a widget is on the web. A phone always shows one
/// column, so this is the only place where the grid is seen.
class SizeFields extends StatelessWidget {
  const SizeFields({
    super.key,
    required this.w,
    required this.h,
    required this.onChanged,
  });

  final int w;
  final int h;
  final void Function(int w, int h) onChanged;

  static List<int> _with(List<int> options, int value) =>
      {...options, value}.toList()..sort();

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ChoiceField<int>(
          label: l.dashboardsSizeWidth,
          value: w,
          options: [
            for (final c in _with(const [3, 4, 6, 8, 9, 12], w))
              (c, widthName(l, c)),
          ],
          onChanged: (v) => onChanged(v, h),
        ),
        const SizedBox(height: 14),
        ChoiceField<int>(
          label: l.dashboardsSizeHeight,
          helper: l.dashboardsSizeHint,
          value: h,
          options: [
            for (final r in _with(const [1, 2, 3, 4, 5, 6, 8, 10, 12], h))
              (r, l.dashboardsSizeRows(r)),
          ],
          onChanged: (v) => onChanged(w, v),
        ),
      ],
    );
  }
}

/// Asks before a page with changes is left.
class UnsavedGuard extends StatelessWidget {
  const UnsavedGuard({super.key, required this.changed, required this.child});

  final bool changed;
  final Widget child;

  @override
  Widget build(BuildContext context) => PopScope(
    canPop: !changed,
    onPopInvokedWithResult: (popped, _) async {
      if (popped) return;
      final l = L.of(context);
      final navigator = Navigator.of(context);
      final leave = await confirmSecurity(
        context,
        title: l.dashboardsUnsavedTitle,
        body: l.dashboardsUnsavedBody,
        action: l.dashboardsUnsavedDiscard,
      );
      if (leave) navigator.pop();
    },
    child: child,
  );
}

/// Why a form could not be saved. Where somebody else has changed the
/// dashboard the way on is to read it again, which gives the form up.
class DashboardFailure extends StatelessWidget {
  const DashboardFailure({
    super.key,
    required this.failure,
    required this.baseUrl,
    required this.onReload,
  });

  final SessionFailure? failure;
  final String baseUrl;
  final VoidCallback onReload;

  @override
  Widget build(BuildContext context) => failure?.kind == 'dashboardConflict'
      ? ConflictBox(onReload: onReload)
      : FailureBanner(failure: failure, baseUrl: baseUrl);
}

class ConflictBox extends StatelessWidget {
  const ConflictBox({super.key, required this.onReload});

  final VoidCallback onReload;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Column(
      key: const Key('dashboard-conflict'),
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        NoteBox(warning: true, text: l.dashboardsConflict),
        Align(
          alignment: Alignment.centerLeft,
          child: TextButton(
            key: const Key('dashboard-reload'),
            onPressed: onReload,
            child: Text(l.dashboardsReload),
          ),
        ),
      ],
    );
  }
}

/// A switch in a form, with its text on the left.
class FormSwitch extends StatelessWidget {
  const FormSwitch({
    super.key,
    required this.label,
    required this.value,
    required this.onChanged,
  });

  final String label;
  final bool value;
  final ValueChanged<bool>? onChanged;

  @override
  Widget build(BuildContext context) => SwitchListTile(
    contentPadding: EdgeInsets.zero,
    title: Text(label),
    value: value,
    onChanged: onChanged,
  );
}

/// The heading of a part of a form, with what adds to it.
class FormHeading extends StatelessWidget {
  const FormHeading({super.key, required this.text, this.action});

  final String text;
  final Widget? action;

  @override
  Widget build(BuildContext context) => Wrap(
    alignment: WrapAlignment.spaceBetween,
    crossAxisAlignment: WrapCrossAlignment.center,
    children: [
      Text(text, style: Theme.of(context).textTheme.titleMedium),
      ?action,
    ],
  );
}

String visibilityName(L l, DashboardVisibility v) =>
    v == DashboardVisibility.private
    ? l.dashboardsVisibilityPrivate
    : l.dashboardsVisibilityOrg;

/// Name, description and who sees it: what creating a dashboard asks for, and
/// its settings start with.
class DashboardNameFields extends StatelessWidget {
  const DashboardNameFields({
    super.key,
    required this.name,
    required this.description,
    required this.visibility,
    required this.onChanged,
    required this.onVisibility,
    this.nameError,
  });

  final TextEditingController name;
  final TextEditingController description;
  final String visibility;
  final String? nameError;
  final VoidCallback onChanged;
  final ValueChanged<String> onVisibility;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        LabelledField(
          key: const Key('dashboard-name'),
          controller: name,
          label: l.dashboardsFieldsName,
          error: nameError,
          maxLength: 200,
          onChanged: (_) => onChanged(),
        ),
        const SizedBox(height: 14),
        LabelledField(
          key: const Key('dashboard-description'),
          controller: description,
          label: l.dashboardsFieldsDescription,
          lines: 2,
          maxLength: 2000,
          onChanged: (_) => onChanged(),
        ),
        const SizedBox(height: 14),
        ChoiceField<String>(
          key: const Key('dashboard-visibility'),
          label: l.dashboardsFieldsVisibility,
          value: visibility,
          options: [
            for (final v in const [
              DashboardVisibility.org,
              DashboardVisibility.private,
            ])
              (v.wire, visibilityName(l, v)),
          ],
          onChanged: onVisibility,
        ),
      ],
    );
  }
}

/// The widget of a stored document, as the screens read it.
DashboardWidget readWidget(Json w) => DashboardWidget.fromJson(w);
