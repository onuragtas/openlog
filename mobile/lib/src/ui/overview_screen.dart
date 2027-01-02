// The start page: a sentence, what needs somebody, what changed and how
// everything is. The web's /overview (web/src/routes/overview.tsx), one
// section under the other.
import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:intl/intl.dart' show DateFormat;

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../chart_scale.dart';
import '../overview.dart';
import '../percent.dart';
import '../sections.dart';
import '../session.dart';
import '../usage.dart' show formatBytes;
import 'failure_text.dart';
import 'overview_chart.dart';
import 'overview_edit_screen.dart';
import 'severity.dart';
import 'theme.dart';

class OverviewBody extends StatefulWidget {
  const OverviewBody({
    super.key,
    required this.session,
    required this.sections,
    required this.active,
    required this.onOpen,
  });

  final SessionController session;
  final Sections sections;
  final bool active;

  /// Opens the page a line leads to, with the window of this page.
  final ValueChanged<Place> onOpen;

  @override
  State<OverviewBody> createState() => _OverviewBodyState();
}

class _OverviewBodyState extends State<OverviewBody> {
  OverviewController get _c => widget.sections.overview;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _load());
  }

  @override
  void didUpdateWidget(OverviewBody old) {
    super.didUpdateWidget(old);
    WidgetsBinding.instance.addPostFrameCallback((_) => _load());
  }

  void _load() {
    if (mounted && widget.active && !_c.loaded && !_c.loadingFirst) {
      _c.refresh();
    }
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) {
      final l = L.of(context);
      final o = _c.value;
      final layout = _c.layout;
      return RefreshIndicator(
        onRefresh: _c.refresh,
        child: ListView(
          key: const Key('overview-list'),
          padding: const EdgeInsets.fromLTRB(14, 12, 14, 24),
          children: [
            Wrap(
              alignment: WrapAlignment.spaceBetween,
              crossAxisAlignment: WrapCrossAlignment.center,
              spacing: 8,
              runSpacing: 8,
              children: [
                _RangePick(range: _c.range, onPick: (r) => _c.choose(r)),
                if (layout != null && o != null && !o.newValue)
                  OutlinedButton.icon(
                    key: const Key('overview-edit'),
                    onPressed: () => Navigator.of(context).push(
                      MaterialPageRoute<void>(
                        builder: (_) => OverviewEditScreen(controller: _c),
                      ),
                    ),
                    icon: const Icon(Icons.tune, size: 18),
                    label: Text(l.overviewEditButton),
                  ),
              ],
            ),
            FailureBanner(
              failure: _c.failure,
              baseUrl: widget.session.baseUrl ?? '',
            ),
            const SizedBox(height: 12),
            if (o == null)
              if (_c.failure == null) const _Loading() else const SizedBox()
            else ...[
              _Status(o: o),
              const SizedBox(height: 12),
              if (o.newValue)
                _FirstHost(onOpen: widget.onOpen)
              else
                for (final s in shownSections(layout, o)) ...[
                  _section(s, o),
                  const SizedBox(height: 12),
                ],
              Text(
                l.overviewUpdated(clock(l, o.generatedAt, o.generatedAt)),
                style: Theme.of(context).textTheme.bodySmall?.copyWith(
                  color: colorsOf(context).mutedForeground,
                ),
              ),
            ],
          ],
        ),
      );
    },
  );

  Widget _section(String s, Overview o) => switch (s) {
    'first' => _First(
      key: const Key('overview-first'),
      o: o,
      open: widget.onOpen,
    ),
    'changes' => _Changes(
      key: const Key('overview-changes'),
      o: o,
      open: widget.onOpen,
    ),
    'anomalies' => _Anomalies(
      key: const Key('overview-anomalies'),
      o: o,
      a: o.anomalies!,
    ),
    'machines' => _Machines(
      key: const Key('overview-machines'),
      o: o,
      open: widget.onOpen,
    ),
    'applications' => _Applications(
      key: const Key('overview-applications'),
      o: o,
      open: widget.onOpen,
    ),
    'security' => _Security(
      key: const Key('overview-security'),
      s: o.security!,
      open: widget.onOpen,
    ),
    _ => _Checks(key: const Key('overview-checks'), o: o, open: widget.onOpen),
  };
}

String _rangeName(L l, String r) => switch (r) {
  '1h' => l.overviewRange1h,
  '7d' => l.overviewRange7d,
  _ => l.overviewRange24h,
};

class _RangePick extends StatelessWidget {
  const _RangePick({required this.range, required this.onPick});

  final String range;
  final ValueChanged<String> onPick;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return PopupMenuButton<String>(
      key: const Key('overview-range'),
      initialValue: range,
      onSelected: onPick,
      itemBuilder: (_) => [
        for (final r in overviewRanges)
          PopupMenuItem(value: r, child: Text(_rangeName(l, r))),
      ],
      child: Container(
        constraints: const BoxConstraints(minHeight: 40),
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
        decoration: BoxDecoration(
          color: colorsOf(context).card,
          border: Border.all(color: colorsOf(context).input),
          borderRadius: BorderRadius.circular(Radii.md),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Flexible(child: Text(_rangeName(l, range))),
            const SizedBox(width: 6),
            const Icon(Icons.expand_more, size: 18),
          ],
        ),
      ),
    );
  }
}

/// As tall as the page will be at the top, so nothing jumps.
class _Loading extends StatelessWidget {
  const _Loading();

  @override
  Widget build(BuildContext context) => Semantics(
    label: MaterialLocalizations.of(context).refreshIndicatorSemanticLabel,
    child: Column(
      children: [
        for (final h in const [112.0, 420.0, 400.0, 620.0])
          Container(
            height: h,
            margin: const EdgeInsets.only(bottom: 12),
            decoration: BoxDecoration(
              color: colorsOf(context).muted,
              borderRadius: BorderRadius.circular(Radii.xl),
            ),
          ),
      ],
    ),
  );
}

class _Status extends StatelessWidget {
  const _Status({required this.o});

  final Overview o;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = colorsOf(context);
    final text = statusText(l, o);
    final (icon, color) = switch (o.status.state) {
      OverviewStatusState.attention => (
        Icons.error_outline,
        seriesColor(context, 1),
      ),
      OverviewStatusState.ok => (Icons.check_circle_outline, c.success),
      OverviewStatusState.newValue => (
        Icons.hourglass_empty,
        c.mutedForeground,
      ),
      _ => (Icons.help_outline, c.warning),
    };
    return Semantics(
      container: true,
      child: Container(
        key: const Key('overview-status'),
        clipBehavior: Clip.antiAlias,
        decoration: BoxDecoration(
          color: c.card,
          border: Border.all(color: c.border),
          borderRadius: BorderRadius.circular(Radii.xl),
        ),
        child: DecoratedBox(
          decoration: BoxDecoration(
            border: Border(left: BorderSide(color: color, width: 4)),
          ),
          child: Padding(
            padding: const EdgeInsets.fromLTRB(14, 14, 16, 14),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Icon(icon, color: color, size: 24),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Semantics(
                        header: true,
                        child: Text(
                          text.headline,
                          style: const TextStyle(
                            fontSize: 18,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ),
                      const SizedBox(height: 2),
                      Text(
                        text.detail,
                        style: TextStyle(color: c.mutedForeground),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// Nothing has ever reported: the way to begin instead of empty boxes.
class _FirstHost extends StatelessWidget {
  const _FirstHost({required this.onOpen});

  final ValueChanged<Place> onOpen;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    void open() => onOpen(const Place(PlaceKind.addData));
    return _Box(
      title: l.overviewNewTitle,
      children: [
        Text(
          l.overviewNewText,
          style: TextStyle(color: colorsOf(context).mutedForeground),
        ),
        FilledButton.icon(
          key: const Key('overview-add-host'),
          onPressed: open,
          icon: const Icon(Icons.add, size: 18),
          label: Text(l.overviewNewButton),
        ),
        TextButton(onPressed: open, child: Text(l.overviewNewOther)),
      ],
    );
  }
}

// ---- parts ----

class _Box extends StatelessWidget {
  const _Box({
    required this.title,
    required this.children,
    this.link,
    this.onLink,
  });

  final String title;
  final String? link;
  final VoidCallback? onLink;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Card(
    child: Padding(
      padding: const EdgeInsets.fromLTRB(16, 12, 16, 14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Flexible(
                child: Semantics(
                  header: true,
                  child: Text(
                    title,
                    style: const TextStyle(
                      fontSize: 16,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
              ),
              if (link case final text?)
                Flexible(
                  child: TextButton.icon(
                    onPressed: onLink,
                    style: TextButton.styleFrom(
                      padding: const EdgeInsets.symmetric(horizontal: 4),
                      minimumSize: const Size(0, 40),
                    ),
                    iconAlignment: IconAlignment.end,
                    icon: const Icon(Icons.arrow_forward, size: 16),
                    label: Text(text),
                  ),
                )
              else
                const SizedBox(height: 40),
            ],
          ),
          for (final (i, w) in children.indexed) ...[
            if (i > 0) const SizedBox(height: 14),
            w,
          ],
        ],
      ),
    ),
  );
}

enum _Tone { critical, warning, ok, quiet }

/// The mark of a line. The shape says the same as the color: a square is
/// critical, a diamond a warning, a circle neither.
class _Mark extends StatelessWidget {
  const _Mark(this.tone);

  final _Tone tone;

  @override
  Widget build(BuildContext context) {
    final c = colorsOf(context);
    final l = L.of(context);
    final (color, size, radius) = switch (tone) {
      _Tone.critical => (c.destructive, 10.0, 2.0),
      _Tone.warning => (c.warning, 8.0, 1.0),
      _Tone.ok => (c.success, 8.0, 4.0),
      _Tone.quiet => (c.mutedForeground.withValues(alpha: 0.5), 8.0, 4.0),
    };
    final box = Container(
      width: size,
      height: size,
      decoration: BoxDecoration(
        color: color,
        borderRadius: BorderRadius.circular(radius),
      ),
    );
    return Semantics(
      label: switch (tone) {
        _Tone.critical => l.overviewFirstSeverityCritical,
        _Tone.warning => l.overviewFirstSeverityWarning,
        _ => null,
      },
      child: SizedBox(
        width: 14,
        height: 20,
        child: Center(
          child: tone == _Tone.warning
              ? Transform.rotate(angle: math.pi / 4, child: box)
              : box,
        ),
      ),
    );
  }
}

class _LineTile extends StatelessWidget {
  const _LineTile({
    required this.line,
    required this.tone,
    required this.time,
    required this.onTap,
  });

  final PageLine line;
  final _Tone tone;
  final String time;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final c = colorsOf(context);
    return InkWell(
      onTap: onTap,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 10),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            _Mark(tone),
            const SizedBox(width: 10),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    line.title,
                    style: const TextStyle(fontWeight: FontWeight.w500),
                  ),
                  if (line.detail.isNotEmpty)
                    Text(
                      line.detail,
                      style: TextStyle(fontSize: 13, color: c.mutedForeground),
                    ),
                ],
              ),
            ),
            if (time.isNotEmpty) ...[
              const SizedBox(width: 8),
              Text(
                time,
                style: TextStyle(fontSize: 12, color: c.mutedForeground),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// The first six lines, and the rest on demand.
class _Fold extends StatefulWidget {
  const _Fold(this.lines);

  final List<Widget> lines;

  @override
  State<_Fold> createState() => _FoldState();
}

class _FoldState extends State<_Fold> {
  bool _all = false;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final n = widget.lines.length;
    final shown = _all ? n : math.min(n, 6);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (var i = 0; i < shown; i++) ...[
          if (i > 0) const Divider(),
          widget.lines[i],
        ],
        if (n > 6)
          TextButton(
            onPressed: () => setState(() => _all = !_all),
            style: TextButton.styleFrom(padding: EdgeInsets.zero),
            child: Text(_all ? l.overviewFewer : l.overviewAll(n)),
          ),
      ],
    );
  }
}

Widget _note(BuildContext context, String text) =>
    Text(text, style: TextStyle(color: colorsOf(context).mutedForeground));

/// A section that only says a sentence: it failed, or there is nothing of its
/// kind yet and this is how to begin.
Widget _sentence(
  BuildContext context,
  String title,
  bool failed,
  String empty, {
  String? start,
  VoidCallback? onStart,
}) => _Box(
  title: title,
  children: [
    _note(context, failed ? L.of(context).overviewFailed : empty),
    if (!failed && start != null)
      Align(
        alignment: AlignmentDirectional.centerStart,
        child: OutlinedButton(onPressed: onStart, child: Text(start)),
      ),
  ],
);

class _Status extends StatelessWidget {
  const _Status({required this.o});

  final Overview o;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = colorsOf(context);
    final text = statusText(l, o);
    final (icon, color) = switch (o.status.state) {
      OverviewStatusState.attention => (
        Icons.error_outline,
        seriesColor(context, 1),
      ),
      OverviewStatusState.ok => (Icons.check_circle_outline, c.success),
      OverviewStatusState.newValue => (
        Icons.hourglass_empty,
        c.mutedForeground,
      ),
      _ => (Icons.help_outline, c.warning),
    };
    return Semantics(
      container: true,
      child: Container(
        key: const Key('overview-status'),
        clipBehavior: Clip.antiAlias,
        decoration: BoxDecoration(
          color: c.card,
          border: Border.all(color: c.border),
          borderRadius: BorderRadius.circular(Radii.xl),
        ),
        child: DecoratedBox(
          decoration: BoxDecoration(
            border: Border(left: BorderSide(color: color, width: 4)),
          ),
          child: Padding(
            padding: const EdgeInsets.fromLTRB(14, 14, 16, 14),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Icon(icon, color: color, size: 24),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Semantics(
                        header: true,
                        child: Text(
                          text.headline,
                          style: const TextStyle(
                            fontSize: 18,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ),
                      const SizedBox(height: 2),
                      Text(
                        text.detail,
                        style: TextStyle(color: c.mutedForeground),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// Nothing has ever reported: the way to begin instead of empty boxes.
class _FirstHost extends StatelessWidget {
  const _FirstHost({required this.onOpen});

  final ValueChanged<Place> onOpen;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    void open() => onOpen(const Place(PlaceKind.addData));
    return _Box(
      title: l.overviewNewTitle,
      children: [
        Text(
          l.overviewNewText,
          style: TextStyle(color: colorsOf(context).mutedForeground),
        ),
        FilledButton.icon(
          key: const Key('overview-add-host'),
          onPressed: open,
          icon: const Icon(Icons.add, size: 18),
          label: Text(l.overviewNewButton),
        ),
        TextButton(onPressed: open, child: Text(l.overviewNewOther)),
      ],
    );
  }
}

// ---- parts ----

class _Box extends StatelessWidget {
  const _Box({
    required this.title,
    required this.children,
    this.link,
    this.onLink,
  });

  final String title;
  final String? link;
  final VoidCallback? onLink;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Card(
    child: Padding(
      padding: const EdgeInsets.fromLTRB(16, 12, 16, 14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Flexible(
                child: Semantics(
                  header: true,
                  child: Text(
                    title,
                    style: const TextStyle(
                      fontSize: 16,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
              ),
              if (link case final text?)
                Flexible(
                  child: TextButton.icon(
                    onPressed: onLink,
                    style: TextButton.styleFrom(
                      padding: const EdgeInsets.symmetric(horizontal: 4),
                      minimumSize: const Size(0, 40),
                    ),
                    iconAlignment: IconAlignment.end,
                    icon: const Icon(Icons.arrow_forward, size: 16),
                    label: Text(text),
                  ),
                )
              else
                const SizedBox(height: 40),
            ],
          ),
          for (final (i, w) in children.indexed) ...[
            if (i > 0) const SizedBox(height: 14),
            w,
          ],
        ],
      ),
    ),
  );
}

enum _Tone { critical, warning, ok, quiet }

/// The mark of a line. The shape says the same as the color: a square is
/// critical, a diamond a warning, a circle neither.
class _Mark extends StatelessWidget {
  const _Mark(this.tone);

  final _Tone tone;

  @override
  Widget build(BuildContext context) {
    final c = colorsOf(context);
    final l = L.of(context);
    final (color, size, radius) = switch (tone) {
      _Tone.critical => (c.destructive, 10.0, 2.0),
      _Tone.warning => (c.warning, 8.0, 1.0),
      _Tone.ok => (c.success, 8.0, 4.0),
      _Tone.quiet => (c.mutedForeground.withValues(alpha: 0.5), 8.0, 4.0),
    };
    final box = Container(
      width: size,
      height: size,
      decoration: BoxDecoration(
        color: color,
        borderRadius: BorderRadius.circular(radius),
      ),
    );
    return Semantics(
      label: switch (tone) {
        _Tone.critical => l.overviewFirstSeverityCritical,
        _Tone.warning => l.overviewFirstSeverityWarning,
        _ => null,
      },
      child: SizedBox(
        width: 14,
        height: 20,
        child: Center(
          child: tone == _Tone.warning
              ? Transform.rotate(angle: math.pi / 4, child: box)
              : box,
        ),
      ),
    );
  }
}

class _LineTile extends StatelessWidget {
  const _LineTile({
    required this.line,
    required this.tone,
    required this.time,
    required this.onTap,
  });

  final PageLine line;
  final _Tone tone;
  final String time;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final c = colorsOf(context);
    return InkWell(
      onTap: onTap,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 10),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            _Mark(tone),
            const SizedBox(width: 10),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    line.title,
                    style: const TextStyle(fontWeight: FontWeight.w500),
                  ),
                  if (line.detail.isNotEmpty)
                    Text(
                      line.detail,
                      style: TextStyle(fontSize: 13, color: c.mutedForeground),
                    ),
                ],
              ),
            ),
            if (time.isNotEmpty) ...[
              const SizedBox(width: 8),
              Text(
                time,
                style: TextStyle(fontSize: 12, color: c.mutedForeground),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// The first six lines, and the rest on demand.
class _Fold extends StatefulWidget {
  const _Fold(this.lines);

  final List<Widget> lines;

  @override
  State<_Fold> createState() => _FoldState();
}

class _FoldState extends State<_Fold> {
  bool _all = false;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final n = widget.lines.length;
    final shown = _all ? n : math.min(n, 6);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (var i = 0; i < shown; i++) ...[
          if (i > 0) const Divider(),
          widget.lines[i],
        ],
        if (n > 6)
          TextButton(
            onPressed: () => setState(() => _all = !_all),
            style: TextButton.styleFrom(padding: EdgeInsets.zero),
            child: Text(_all ? l.overviewFewer : l.overviewAll(n)),
          ),
      ],
    );
  }
}

Widget _note(BuildContext context, String text) =>
    Text(text, style: TextStyle(color: colorsOf(context).mutedForeground));

/// A section that only says a sentence: it failed, or there is nothing of its
/// kind yet and this is how to begin.
Widget _sentence(
  BuildContext context,
  String title,
  bool failed,
  String empty, {
  String? start,
  VoidCallback? onStart,
}) => _Box(
  title: title,
  children: [
    _note(context, failed ? L.of(context).overviewFailed : empty),
    if (!failed && start != null)
      Align(
        alignment: AlignmentDirectional.centerStart,
        child: OutlinedButton(onPressed: onStart, child: Text(start)),
      ),
  ],
);

class _Heading extends StatelessWidget {
  const _Heading(this.text, {this.aside, this.onTap});

  final String text;
  final String? aside;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => InkWell(
    onTap: onTap,
    child: Padding(
      padding: const EdgeInsets.symmetric(vertical: 4),
      child: Row(
        children: [
          Expanded(
            child: Semantics(
              header: true,
              child: Text(
                text,
                style: const TextStyle(fontWeight: FontWeight.w500),
              ),
            ),
          ),
          if (aside case final a?)
            Flexible(
              child: Text(
                a,
                textAlign: TextAlign.end,
                style: TextStyle(
                  fontSize: 12,
                  color: colorsOf(context).mutedForeground,
                ),
              ),
            ),
        ],
      ),
    ),
  );
}

class _Stat extends StatelessWidget {
  const _Stat(this.value, this.label, {this.color, this.onTap});

  final String value;
  final String label;
  final Color? color;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => MergeSemantics(
    child: InkWell(
      onTap: onTap,
      child: ConstrainedBox(
        constraints: const BoxConstraints(minHeight: 44, minWidth: 44),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              value,
              style: TextStyle(
                fontSize: 24,
                height: 1.2,
                fontWeight: FontWeight.w600,
                color: color,
              ),
            ),
            Text(
              label,
              style: TextStyle(
                fontSize: 12,
                color: colorsOf(context).mutedForeground,
              ),
            ),
          ],
        ),
      ),
    ),
  );
}

Widget _legend(
  BuildContext context,
  List<(Widget, String, VoidCallback?)> of,
) => Wrap(
  spacing: 12,
  runSpacing: 2,
  children: [
    for (final (mark, name, onTap) in of)
      InkWell(
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 4),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              mark,
              const SizedBox(width: 6),
              Flexible(
                child: Text(
                  name,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    fontSize: 12,
                    color: colorsOf(context).mutedForeground,
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
  ],
);

class _Bar extends StatelessWidget {
  const _Bar(this.share, this.color);

  final double share;
  final Color color;

  @override
  Widget build(BuildContext context) => ClipRRect(
    borderRadius: BorderRadius.circular(4),
    child: ExcludeSemantics(
      child: LinearProgressIndicator(
        value: share.clamp(0, 1),
        minHeight: 8,
        color: color,
        backgroundColor: colorsOf(context).muted,
      ),
    ),
  );
}

// ---- the lists ----

class _First extends StatelessWidget {
  const _First({super.key, required this.o, required this.open});

  final Overview o;
  final ValueChanged<Place> open;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return _Box(
      title: l.overviewFirstTitle,
      children: [
        _Fold([
          for (final x in o.first.items)
            () {
              final line = itemLine(l, x, o.generatedAt);
              return _LineTile(
                line: line,
                tone: x.taken
                    ? _Tone.quiet
                    : x.severity == OverviewItemSeverity.critical
                    ? _Tone.critical
                    : _Tone.warning,
                time: x.since == null
                    ? ''
                    : shortTime(l, o.generatedAt.difference(x.since!)),
                onTap: line.place.kind == PlaceKind.anomalies
                    ? null
                    : () => open(line.place),
              );
            }(),
        ]),
      ],
    );
  }
}

class _Changes extends StatelessWidget {
  const _Changes({super.key, required this.o, required this.open});

  final Overview o;
  final ValueChanged<Place> open;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final title = switch (o.range) {
      '1h' => l.overviewChangesTitle1h,
      '7d' => l.overviewChangesTitle7d,
      _ => l.overviewChangesTitle24h,
    };
    return _Box(
      title: title,
      children: [
        if (o.changes.state == OverviewChangesState.failed)
          _note(context, l.overviewFailed)
        else
          _Fold([
            for (final c in o.changes.items)
              () {
                final line = changeLine(l, c);
                return _LineTile(
                  line: line,
                  tone: switch (c.kind) {
                    'host_gone' => _Tone.warning,
                    'incident_ended' => _Tone.ok,
                    _ => _Tone.quiet,
                  },
                  time: clock(l, c.at, o.generatedAt),
                  onTap: () => open(line.place),
                );
              }(),
          ]),
      ],
    );
  }
}

// ---- sudden changes ----

class _Anomalies extends StatelessWidget {
  const _Anomalies({super.key, required this.o, required this.a});

  final Overview o;
  final OverviewAnomalies a;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final cov = a.coverage;
    final until = cov?.learningUntil == null
        ? ''
        : clock(l, cov!.learningUntil!, o.generatedAt);
    final learning = cov != null && cov.learning > 0 && until.isNotEmpty;
    return _Box(
      title: l.overviewAnomaliesTitle,
      children: [
        if (a.state == OverviewAnomaliesState.failed)
          _note(context, l.overviewFailed)
        else if (a.items.isEmpty)
          _note(
            context,
            [
              if (cov != null && cov.watched > 0)
                l.overviewAnomaliesNone(cov.watched),
              if (learning)
                cov.watched > 0
                    ? l.overviewAnomaliesLearningSome(cov.learning, until)
                    : l.overviewAnomaliesLearning(until),
            ].join(' '),
          )
        else ...[
          for (final x in a.items) _AnomalyCard(x),
          _legend(context, [
            (
              const ChartMark.band(),
              '${l.overviewAnomaliesNormal}, ${l.overviewAnomaliesHint}',
              null,
            ),
          ]),
          if (learning)
            _note(
              context,
              l.overviewAnomaliesLearningSome(cov.learning, until),
            ),
        ],
      ],
    );
  }
}

class _AnomalyCard extends StatelessWidget {
  const _AnomalyCard(this.x);

  final OverviewAnomalyChart x;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = colorsOf(context);
    final a = x.anomaly;
    final over = a.state == 'ended';
    String value(double? v) => signalValue(l, v, a.unit);
    final title = '${a.subject.name} · ${signalName(l, a.signal)}';
    final text = (over ? l.overviewAnomaliesEnded : l.overviewAnomaliesNow)(
      value(a.value),
      value(a.normalLow),
      value(a.normalHigh),
    );
    final series = x.series ?? const <OverviewAnomalyPoint>[];
    return Container(
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        border: Border.all(color: c.border),
        borderRadius: BorderRadius.circular(Radii.lg),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: Text(
                  title,
                  style: const TextStyle(fontWeight: FontWeight.w500),
                ),
              ),
              const SizedBox(width: 8),
              Tag(
                label: anomalyBadge(l, a),
                level: over
                    ? SeverityLevel.info
                    : a.severity == 'critical'
                    ? SeverityLevel.critical
                    : SeverityLevel.warning,
              ),
            ],
          ),
          const SizedBox(height: 8),
          OverviewChart(
            times: [for (final p in series) p.t],
            lines: [
              ChartLine(
                l.overviewAnomaliesValue,
                over ? c.primary : seriesColor(context, 1),
                [for (final p in series) p.value],
              ),
            ],
            band: ChartBand(
              l.overviewAnomaliesNormal,
              [for (final p in series) p.normalLow],
              [for (final p in series) p.normalHigh],
            ),
            format: value,
            zero: false,
            height: 88,
            label: '$title. $text',
          ),
          const SizedBox(height: 8),
          Text(text, style: TextStyle(fontSize: 13, color: c.mutedForeground)),
        ],
      ),
    );
  }
}

// ---- machines ----

class _Machines extends StatelessWidget {
  const _Machines({super.key, required this.o, required this.open});

  final Overview o;
  final ValueChanged<Place> open;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = colorsOf(context);
    final m = o.machines;
    if (m.state != OverviewMachinesState.ok) {
      return _sentence(
        context,
        l.overviewMachinesTitle,
        m.state == OverviewMachinesState.failed,
        l.overviewMachinesEmpty,
        start: l.overviewMachinesStart,
        onStart: () => open(const Place(PlaceKind.addData)),
      );
    }
    final colors = assignColors([
      for (final chart in [m.cpu, m.memory, m.disk, m.network])
        [for (final h in chart?.hosts ?? const <OverviewLine>[]) h.hostId],
    ]);
    void hosts([String sort = '']) => open(Place(PlaceKind.hosts, sort: sort));

    Widget chart(
      String title,
      OverviewFleetChart? data, {
      required String Function(double) format,
      double? cap,
      bool bytes = false,
      String sort = '',
    }) {
      final lines = [
        for (final h in data?.hosts ?? const <OverviewLine>[])
          ChartLine(
            h.hostName,
            seriesColor(context, colors[h.hostId] ?? 0),
            h.values,
          ),
      ];
      final rest = data == null || data.restCount == 0
          ? null
          : l.overviewMachinesRest(data.restCount);
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _Heading(title, onTap: () => hosts(sort)),
          if (data == null)
            SizedBox(
              height: 112,
              child: Center(child: _note(context, l.overviewChartFailed)),
            )
          else ...[
            OverviewChart(
              times: o.times,
              lines: lines,
              band: rest == null
                  ? null
                  : ChartBand(rest, data.restLow, data.restHigh),
              format: format,
              cap: cap,
              bytes: bytes,
              label:
                  '$title: ${[for (final line in lines)
                    if (lastValue(line.values) case final v?) l.overviewMachinesBusiest(line.name, format(v))].join(', ')}',
            ),
            _legend(context, [
              for (final (i, line) in lines.indexed)
                (
                  ChartMark(color: line.color),
                  line.name,
                  () => open(
                    Place(
                      PlaceKind.hosts,
                      id: data.hosts[i].hostId,
                      name: line.name,
                    ),
                  ),
                ),
              if (rest != null) (const ChartMark.band(), rest, null),
            ]),
          ],
        ],
      );
    }

    return _Box(
      title: l.overviewMachinesTitle,
      link: l.overviewMachinesLink(m.running + m.silent),
      onLink: hosts,
      children: [
        Wrap(
          spacing: 28,
          runSpacing: 8,
          children: [
            _Stat('${m.running}', l.overviewMachinesRunning, onTap: hosts),
            _Stat(
              '${m.silent}',
              l.overviewMachinesSilent,
              color: m.silent > 0 ? c.destructiveText : null,
              onTap: () => hosts('last_seen'),
            ),
            if (m.containers case final n?)
              _Stat(
                '$n',
                l.overviewMachinesContainers,
                onTap: () => open(const Place(PlaceKind.containers)),
              ),
          ],
        ),
        chart(
          l.overviewMachinesCpu,
          m.cpu,
          format: formatPercent,
          cap: 1,
          sort: 'cpu',
        ),
        chart(
          l.overviewMachinesMemory,
          m.memory,
          format: formatPercent,
          cap: 1,
          sort: 'memory',
        ),
        chart(
          l.overviewMachinesDisk,
          m.disk,
          format: formatPercent,
          cap: 1,
          sort: 'disk',
        ),
        chart(
          l.overviewMachinesNetwork,
          m.network,
          format: (v) => '${formatBytes(v)}/s',
          bytes: true,
        ),
        if (o.unread.contains('disks') || m.disks.isNotEmpty)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              _Heading(l.overviewMachinesDisks, onTap: () => hosts('disk')),
              if (o.unread.contains('disks'))
                _note(context, l.overviewChartFailed),
              for (final d in m.disks) _disk(context, l, c, d),
            ],
          ),
      ],
    );
  }

  Widget _disk(BuildContext context, L l, AppColors c, OverviewDisk d) {
    final full = d.fullAt;
    return InkWell(
      onTap: () => open(Place(PlaceKind.hosts, id: d.hostId, name: d.hostName)),
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 6),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Wrap(
              alignment: WrapAlignment.spaceBetween,
              spacing: 8,
              children: [
                Text.rich(
                  TextSpan(
                    text: '${d.hostName} ',
                    children: [
                      TextSpan(
                        text: d.mountpoint,
                        style: TextStyle(color: c.mutedForeground),
                      ),
                    ],
                  ),
                ),
                Text.rich(
                  TextSpan(
                    text: formatPercent(d.used),
                    children: [
                      if (full != null)
                        TextSpan(
                          text:
                              ' · ${l.overviewMachinesFullIn(shortTime(l, full.difference(o.generatedAt)))}',
                          style: TextStyle(color: c.mutedForeground),
                        ),
                    ],
                  ),
                ),
              ],
            ),
            const SizedBox(height: 4),
            _Bar(
              d.used,
              d.used >= 0.9
                  ? c.destructive
                  : d.used >= 0.8
                  ? c.warning
                  : c.primary,
            ),
          ],
        ),
      ),
    );
  }
}

// ---- applications ----

/// More than this much worse than before is said in a color too.
const _worse = 0.2;

class _Applications extends StatelessWidget {
  const _Applications({super.key, required this.o, required this.open});

  final Overview o;
  final ValueChanged<Place> open;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = colorsOf(context);
    final a = o.applications;
    if (a.state != OverviewApplicationsState.ok) {
      return _sentence(
        context,
        l.overviewApplicationsTitle,
        a.state == OverviewApplicationsState.failed,
        l.overviewApplicationsEmpty,
        start: l.overviewApplicationsStart,
        onStart: () => open(const Place(PlaceKind.addData)),
      );
    }
    final (before, beforeTo) = switch (o.range) {
      '1h' => (
        l.overviewApplicationsBefore1h,
        l.overviewApplicationsBeforeTo1h,
      ),
      '7d' => (
        l.overviewApplicationsBefore7d,
        l.overviewApplicationsBeforeTo7d,
      ),
      _ => (l.overviewApplicationsBefore24h, l.overviewApplicationsBeforeTo24h),
    };
    String rate(double v) => formatPercent(v, digits: v < 0.1 ? 1 : 0);
    void services([String sort = '']) =>
        open(Place(PlaceKind.services, sort: sort));

    Widget chart(
      String title,
      OverviewCompared? d,
      String Function(double) format, {
      required VoidCallback onTap,
      bool upIsBad = false,
      double? cap,
    }) {
      var delta = '';
      var worse = false;
      final now = d?.value;
      final was = d?.previous;
      if (now != null && was != null && was > 0) {
        final r = now / was - 1;
        worse = upIsBad && r > _worse;
        delta = r.abs() < 0.01
            ? l.overviewApplicationsSame(before)
            : (r > 0 ? l.overviewApplicationsMore : l.overviewApplicationsLess)(
                formatPercent(r.abs()),
                beforeTo,
              );
      }
      final value = now == null ? '–' : format(now);
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _Heading(title, onTap: onTap),
          Text(
            value,
            style: const TextStyle(
              fontSize: 24,
              height: 1.2,
              fontWeight: FontWeight.w600,
            ),
          ),
          Text(
            delta.isEmpty ? ' ' : delta,
            style: TextStyle(
              fontSize: 12,
              color: worse ? c.destructiveText : c.mutedForeground,
              fontWeight: worse ? FontWeight.w600 : null,
            ),
          ),
          const SizedBox(height: 6),
          if (d == null)
            SizedBox(
              height: 112,
              child: Center(child: _note(context, l.overviewChartFailed)),
            )
          else
            OverviewChart(
              times: o.times,
              lines: [
                if (d.previousValues.isNotEmpty)
                  ChartLine(
                    before,
                    c.chartAxis,
                    d.previousValues,
                    dashed: true,
                  ),
                ChartLine(l.overviewApplicationsCurrent, c.primary, d.values),
              ],
              format: format,
              cap: cap,
              label: '$title: $value${delta.isEmpty ? '' : ', $delta'}',
            ),
        ],
      );
    }

    Widget list(
      String title,
      List<OverviewService> of,
      String Function(OverviewService) value,
      String sort, {
      String none = '–',
    }) => Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _Heading(title, onTap: () => services(sort)),
        if (of.isEmpty) _note(context, none),
        for (final s in of)
          _row(
            context,
            s.serviceName,
            s.environment,
            value(s),
            () => open(
              Place(PlaceKind.services, id: s.serviceName, name: s.serviceName),
            ),
          ),
      ],
    );

    final traced = a.services > 0;
    return _Box(
      title: l.overviewApplicationsTitle,
      link: traced ? l.overviewApplicationsLink(a.services) : null,
      onLink: services,
      children: [
        if (traced) ...[
          chart(
            l.overviewApplicationsRequests,
            a.requests,
            (v) => overviewCount(l, v),
            onTap: services,
          ),
          chart(
            l.overviewApplicationsErrorRate,
            a.errorRate,
            rate,
            upIsBad: true,
            cap: 1,
            onTap: () => open(const Place(PlaceKind.errors)),
          ),
          chart(
            l.overviewApplicationsP95,
            a.p95Ms,
            (v) => overviewMs(l, v),
            upIsBad: true,
            onTap: () => services('p95'),
          ),
        ],
        if (a.visits != null || o.unread.contains('visits'))
          chart(
            l.overviewApplicationsVisits,
            a.visits,
            (v) => overviewCount(l, v),
            onTap: () => open(const Place(PlaceKind.rum)),
          ),
        _legend(context, [
          (ChartMark(color: c.primary), l.overviewApplicationsCurrent, null),
          (ChartMark(color: c.chartAxis, dashed: true), before, null),
        ]),
        if (traced) ...[
          list(
            l.overviewApplicationsSlowest,
            a.slowest,
            (s) => s.p95Ms == null ? '–' : overviewMs(l, s.p95Ms!),
            'p95',
          ),
          list(
            l.overviewApplicationsFailing,
            a.failing,
            (s) => rate(s.errorRate),
            'error_rate',
            none: l.overviewApplicationsNoFailing,
          ),
          if (!o.unread.contains('errors'))
            Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                _Heading(
                  a.newErrors > 0
                      ? l.overviewApplicationsNewErrors(a.newErrors)
                      : l.overviewApplicationsNoNewErrors,
                  onTap: () => open(const Place(PlaceKind.errors)),
                ),
                for (final e in a.newErrorGroups)
                  _row(
                    context,
                    '${e.serviceName}: ${e.errorType}',
                    e.message,
                    '${overviewCount(l, e.count.toDouble())}×',
                    () => open(
                      Place(
                        PlaceKind.services,
                        id: e.serviceName,
                        name: e.serviceName,
                      ),
                    ),
                  ),
              ],
            ),
        ],
      ],
    );
  }
}

Widget _row(
  BuildContext context,
  String name,
  String more,
  String value,
  VoidCallback onTap,
) => InkWell(
  onTap: onTap,
  child: Padding(
    padding: const EdgeInsets.symmetric(vertical: 8),
    child: Row(
      children: [
        Expanded(
          child: Text.rich(
            TextSpan(
              text: '$name ',
              children: [
                TextSpan(
                  text: more,
                  style: TextStyle(color: colorsOf(context).mutedForeground),
                ),
              ],
            ),
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
          ),
        ),
        const SizedBox(width: 10),
        Text(value),
      ],
    ),
  ),
);

// ---- security ----

class _Security extends StatelessWidget {
  const _Security({super.key, required this.s, required this.open});

  final OverviewSecurity s;
  final ValueChanged<Place> open;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = colorsOf(context);
    void sensors() => open(const Place(PlaceKind.sensors));
    void findings() => open(const Place(PlaceKind.findings));
    if (s.state != OverviewSecurityState.ok) {
      return _sentence(
        context,
        l.overviewSecurityTitle,
        s.state == OverviewSecurityState.failed,
        l.overviewSecurityEmpty,
        start: l.overviewSecurityStart,
        onStart: sensors,
      );
    }
    int sum(List<int> v) => v.fold(0, (a, b) => a + b);
    final opened = '${sum(s.opened)} ${l.overviewSecurityOpened}';
    final fixed = '${sum(s.fixed)} ${l.overviewSecurityFixed}';
    String day(String iso) => DateFormat(
      'd MMM',
      l.localeName,
    ).format(DateTime.tryParse(iso) ?? DateTime(1970));
    Widget gap(_Tone tone, String text) => InkWell(
      onTap: sensors,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 8),
        child: Row(
          children: [
            _Mark(tone),
            const SizedBox(width: 10),
            Expanded(child: Text(text)),
          ],
        ),
      ),
    );
    Widget square(Color color) => Container(
      width: 10,
      height: 10,
      decoration: BoxDecoration(
        color: color,
        borderRadius: BorderRadius.circular(2),
      ),
    );
    return _Box(
      title: l.overviewSecurityTitle,
      link: l.overviewSecurityLink,
      onLink: findings,
      children: [
        Wrap(
          spacing: 22,
          runSpacing: 8,
          children: [
            _Stat(
              '${s.critical}',
              l.overviewSecurityCritical,
              color: s.critical > 0 ? c.destructiveText : null,
              onTap: findings,
            ),
            _Stat('${s.high}', l.overviewSecurityHigh, onTap: findings),
            _Stat(
              '${s.attacks}',
              l.overviewSecurityAttacks(s.attacks),
              color: s.attacks > 0 ? c.destructiveText : null,
              onTap: () => open(const Place(PlaceKind.attacks)),
            ),
            _Stat(
              '${s.overdue}',
              l.overviewSecurityOverdue,
              color: s.overdue > 0 ? c.warningText : null,
              onTap: findings,
            ),
            _Stat('${s.dueSoon}', l.overviewSecurityDueSoon, onTap: findings),
          ],
        ),
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            _Heading(
              l.overviewSecurityTrend,
              onTap: () => open(const Place(PlaceKind.report)),
            ),
            DayBars(
              opened: s.opened,
              fixed: s.fixed,
              label: '${l.overviewSecurityTrend}: $opened, $fixed',
            ),
            if (s.days.isNotEmpty)
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  for (final d in [s.days.first, s.days.last])
                    Text(
                      day(d),
                      style: TextStyle(fontSize: 11, color: c.chartAxis),
                    ),
                ],
              ),
            _legend(context, [
              (square(seriesColor(context, 1)), '↑ $opened', null),
              (square(c.primary), '↓ $fixed', null),
            ]),
          ],
        ),
        Column(
          children: [
            if (s.hosts > 0)
              gap(
                s.withoutSensor > 0 ? _Tone.warning : _Tone.ok,
                l.overviewSecurityCovered(
                  '${s.hosts - s.withoutSensor}',
                  s.hosts,
                ),
              ),
            if (s.silentSensors > 0)
              gap(
                _Tone.warning,
                l.overviewSecuritySilent(
                  s.silentNames.join(', '),
                  s.silentSensors,
                ),
              ),
          ],
        ),
      ],
    );
  }
}

// ---- checks ----

class _Checks extends StatelessWidget {
  const _Checks({super.key, required this.o, required this.open});

  final Overview o;
  final ValueChanged<Place> open;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = colorsOf(context);
    final k = o.checks;
    if (k.state != OverviewChecksState.ok) {
      return _sentence(
        context,
        l.overviewChecksTitle,
        k.state == OverviewChecksState.failed,
        l.overviewChecksEmpty,
        start: l.overviewChecksStart,
        onStart: () => open(const Place(PlaceKind.synthetics)),
      );
    }
    String summary(int count, int failing) => failing > 0
        ? l.overviewChecksFailing('$failing', count)
        : l.overviewChecksAllGood(count);
    String ago(DateTime t) => shortTime(l, o.generatedAt.difference(t));
    String uptime(double? v) => formatPercent(v, digits: 2);

    Widget group(
      String title,
      PlaceKind kind,
      List<Widget> rows, {
      String? aside,
    }) => Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _Heading(title, aside: aside, onTap: () => open(Place(kind))),
        ...rows,
      ],
    );
    Widget row(_Tone tone, String name, Place place, List<Widget> rest) =>
        InkWell(
          onTap: () => open(place),
          child: Padding(
            padding: const EdgeInsets.symmetric(vertical: 8),
            child: Row(
              children: [
                _Mark(tone),
                const SizedBox(width: 10),
                Expanded(
                  flex: 3,
                  child: Text(name, overflow: TextOverflow.ellipsis),
                ),
                const SizedBox(width: 8),
                ...rest,
              ],
            ),
          ),
        );
    final muted = TextStyle(fontSize: 13, color: c.mutedForeground);

    return _Box(
      title: l.overviewChecksTitle,
      children: [
        if (k.syntheticsTotal > 0)
          group(
            l.overviewChecksSynthetics,
            PlaceKind.synthetics,
            aside: summary(k.syntheticsTotal, k.syntheticsFailing),
            [
              for (final x in k.synthetics)
                row(
                  x.passing == null
                      ? _Tone.quiet
                      : x.passing!
                      ? _Tone.ok
                      : _Tone.critical,
                  x.name,
                  Place(PlaceKind.synthetics, id: x.id, name: x.name),
                  [
                    Expanded(
                      flex: 3,
                      child: _History(
                        x.bars,
                        label: l.overviewChecksHistory(
                          x.name,
                          uptime(x.uptime),
                          '${x.bars.where((b) => b != null && b < 1).length}',
                          x.bars.length,
                        ),
                      ),
                    ),
                    const SizedBox(width: 8),
                    ConstrainedBox(
                      constraints: const BoxConstraints(minWidth: 52),
                      child: Text(
                        uptime(x.uptime),
                        textAlign: TextAlign.end,
                        style: muted,
                      ),
                    ),
                  ],
                ),
            ],
          ),
        if (k.jobsTotal > 0)
          group(
            l.overviewChecksJobs,
            PlaceKind.jobs,
            aside: summary(k.jobsTotal, k.jobsFailing),
            [
              for (final x in k.jobs)
                row(
                  switch (x.status) {
                    OverviewJobStatus.ok => _Tone.ok,
                    OverviewJobStatus.failed ||
                    OverviewJobStatus.late => _Tone.warning,
                    _ => _Tone.quiet,
                  },
                  x.name,
                  Place(PlaceKind.jobs, id: x.id, name: x.name),
                  [
                    Flexible(
                      flex: 3,
                      child: Text(
                        [
                          switch (x.status) {
                            OverviewJobStatus.ok => l.overviewChecksStatusOk,
                            OverviewJobStatus.failed =>
                              l.overviewChecksStatusFailed,
                            OverviewJobStatus.late =>
                              l.overviewChecksStatusLate,
                            _ => l.overviewChecksStatusWaiting,
                          },
                          if (x.lastAt case final t?) ago(t),
                        ].join(' · '),
                        textAlign: TextAlign.end,
                        style: muted,
                      ),
                    ),
                  ],
                ),
            ],
          ),
        if (k.slosTotal > 0)
          group(
            l.overviewChecksSlos,
            PlaceKind.slos,
            aside: l.overviewChecksBudget,
            [
              for (final x in k.slos)
                () {
                  final used = x.used;
                  final tone = used == null
                      ? _Tone.quiet
                      : used >= 1
                      ? _Tone.critical
                      : used >= 0.75
                      ? _Tone.warning
                      : _Tone.ok;
                  return row(
                    tone,
                    x.name,
                    Place(PlaceKind.slos, id: x.id, name: x.name),
                    used == null
                        ? [
                            Flexible(
                              flex: 3,
                              child: Text(
                                l.overviewChecksNoRequests,
                                style: muted,
                              ),
                            ),
                          ]
                        : [
                            Expanded(
                              flex: 3,
                              child: _Bar(
                                used,
                                tone == _Tone.critical
                                    ? c.destructive
                                    : tone == _Tone.warning
                                    ? c.warning
                                    : c.primary,
                              ),
                            ),
                            const SizedBox(width: 8),
                            Text(
                              formatPercent(used),
                              semanticsLabel: l.overviewChecksUsed(
                                formatPercent(used),
                              ),
                              style: muted,
                            ),
                          ],
                  );
                }(),
            ],
          ),
        if (k.backup case final b?)
          group(l.overviewChecksBackup, PlaceKind.server, [
            InkWell(
              onTap: () => open(const Place(PlaceKind.server)),
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: 8),
                child: Row(
                  children: [
                    _Mark(b.problem.isEmpty ? _Tone.ok : _Tone.warning),
                    const SizedBox(width: 10),
                    Expanded(
                      child: Text(
                        [
                          if (b.problem.isNotEmpty)
                            b.problem == 'restore_test'
                                ? l.overviewChecksProblemRestoreTest
                                : l.overviewChecksProblemLate,
                          b.lastSuccessAt == null
                              ? l.overviewChecksBackupNever
                              : l.overviewChecksBackupAt(ago(b.lastSuccessAt!)),
                          b.testedAt == null
                              ? l.overviewChecksUntested
                              : l.overviewChecksTested(ago(b.testedAt!)),
                        ].join(' · '),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ]),
      ],
    );
  }
}

/// The runs of a check in equal parts of the range. A part with a failure is
/// higher, so that it is seen without the color.
class _History extends StatelessWidget {
  const _History(this.bars, {required this.label});

  final List<double?> bars;
  final String label;

  @override
  Widget build(BuildContext context) {
    final c = colorsOf(context);
    return Semantics(
      image: true,
      label: label,
      child: SizedBox(
        height: 20,
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.end,
          children: [
            for (final v in bars)
              Expanded(
                child: Container(
                  height: v == null
                      ? 2
                      : v < 1
                      ? 20
                      : 12,
                  margin: const EdgeInsets.only(right: 1),
                  color: v == null
                      ? c.mutedForeground.withValues(alpha: 0.3)
                      : v < 1
                      ? c.destructive
                      : c.success,
                ),
              ),
          ],
        ),
      ),
    );
  }
}
