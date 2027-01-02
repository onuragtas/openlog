// What a rule would have done: its condition over the last hours, with the
// threshold and the times it would have been firing.
import 'dart:async';
import 'dart:convert';

import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../alert_rules.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../apm_format.dart';
import '../percent.dart';
import '../session.dart';
import '../step_up.dart';
import '../usage.dart' show formatBytes;
import 'failure_text.dart';
import 'form_parts.dart';
import 'oql_view.dart' show formatNumber;
import 'theme.dart';

const _previewHours = [1, 3, 6, 12, 24];

/// The web's colours for the lines of a chart.
const _light = [
  0xFF2563EB, 0xFF16A34A, 0xFFD97706, 0xFFDC2626, 0xFF7C3AED, //
  0xFF0891B2, 0xFFDB2777, 0xFF65A30D, 0xFFEA580C, 0xFF4F46E5,
];
const _dark = [
  0xFF60A5FA, 0xFF4ADE80, 0xFFFBBF24, 0xFFF87171, 0xFFA78BFA, //
  0xFF22D3EE, 0xFFF472B6, 0xFFA3E635, 0xFFFB923C, 0xFF818CF8,
];

Color _lineColor(BuildContext context, int i) => Color(
  (Theme.of(context).brightness == Brightness.dark ? _dark : _light)[i % 10],
);

String _amount(double v, String unit) => switch (unit) {
  'ms' => formatApmMs(v),
  'bytes' => formatBytes(v),
  'bytesPerSec' => '${formatBytes(v)}/s',
  'percent' => formatPercent(v, digits: 1),
  _ => formatNumber(v),
};

class RulePreview extends StatefulWidget {
  const RulePreview({
    super.key,
    required this.client,
    required this.rule,
    required this.baseUrl,
  });

  final OpenlogClient client;

  /// The rule as the form has it, or null while it has mistakes.
  final Map<String, Object?>? rule;
  final String baseUrl;

  @override
  State<RulePreview> createState() => _RulePreviewState();
}

class _RulePreviewState extends State<RulePreview> {
  int _hours = 6;
  Timer? _wait;
  String _asked = '';
  bool _loading = false;
  AlertRulePreview? _preview;
  SessionFailure? _failure;

  @override
  void initState() {
    super.initState();
    _schedule();
  }

  @override
  void didUpdateWidget(RulePreview old) {
    super.didUpdateWidget(old);
    _schedule();
  }

  @override
  void dispose() {
    _wait?.cancel();
    super.dispose();
  }

  /// Asks once the form has been left alone for a moment, as the web does.
  void _schedule() {
    final rule = widget.rule;
    final question = rule == null ? '' : '$_hours ${jsonEncode(rule)}';
    if (question == _asked) return;
    _asked = question;
    _wait?.cancel();
    if (rule == null) return;
    _wait = Timer(const Duration(milliseconds: 600), () => _ask(rule));
  }

  Future<void> _ask(Map<String, Object?> rule) async {
    final question = _asked;
    setState(() => _loading = true);
    final (preview, failure) = await attempt(
      () => widget.client.previewAlertRule(rule, hours: _hours),
    );
    // The form moved on, and another question is on its way.
    if (!mounted || question != _asked) return;
    setState(() {
      _loading = false;
      _failure = failure;
      _preview = preview ?? _preview;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final rule = widget.rule;
    final preview = _preview;
    final anomaly = rule?['type'] == 'anomaly';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Wrap(
          spacing: 6,
          runSpacing: 4,
          children: [
            for (final h in _previewHours)
              ChoiceChip(
                key: Key('preview-hours-$h'),
                label: Text(l.rulePreviewHoursOption(h)),
                selected: _hours == h,
                onSelected: (_) => setState(() {
                  _hours = h;
                  _schedule();
                }),
              ),
          ],
        ),
        const SizedBox(height: 8),
        if (anomaly)
          Text(l.ruleFormAnomalyPreviewHint, style: mutedText(context)),
        if (rule == null)
          Text(
            l.rulePreviewInvalid,
            key: const Key('preview-invalid'),
            style: mutedText(context),
          )
        else ...[
          if (_loading)
            const Padding(
              padding: EdgeInsets.symmetric(vertical: 4),
              child: LinearProgressIndicator(),
            ),
          if (_failure != null)
            FailureBanner(failure: _failure, baseUrl: widget.baseUrl)
          else if (preview == null)
            Text(l.rulePreviewLoading, style: mutedText(context))
          else
            _result(context, l, preview, rule),
        ],
      ],
    );
  }

  Widget _result(
    BuildContext context,
    L l,
    AlertRulePreview p,
    Map<String, Object?> rule,
  ) {
    final data = previewChart(p);
    if (data.series.isEmpty) {
      return Text(
        l.rulePreviewNoSeries,
        key: const Key('preview-empty'),
        style: mutedText(context),
      );
    }
    final condition = rule['condition'] as Map<String, Object?>;
    final unit = previewUnit(
      p.unit,
      '${rule['type']}',
      '${condition['metric'] ?? ''}',
    );
    final colors = colorsOf(context);
    final time = MaterialLocalizations.of(context);
    String at(DateTime t) =>
        time.formatTimeOfDay(TimeOfDay.fromDateTime(t.toLocal()));
    final recovery = p.recoveryThreshold == p.threshold
        ? null
        : p.recoveryThreshold;
    final values = [
      for (final s in data.series)
        for (final (_, v) in s.points) v,
      ?p.threshold,
      ?recovery,
    ];
    var low = 0.0, high = 1.0;
    if (values.isNotEmpty) {
      low = values.reduce((a, b) => a < b ? a : b);
      high = values.reduce((a, b) => a > b ? a : b);
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          l.rulePreviewWouldFire(data.incidents),
          key: const Key('preview-summary'),
          style: Theme.of(context).textTheme.titleSmall,
        ),
        const SizedBox(height: 8),
        Semantics(
          label: l.rulePreviewChartTitle,
          child: SizedBox(
            height: 160,
            child: CustomPaint(
              key: const Key('preview-chart'),
              painter: _PreviewPainter(
                data: data,
                from: p.from.millisecondsSinceEpoch,
                to: p.to.millisecondsSinceEpoch,
                low: low,
                high: high,
                threshold: p.threshold,
                recovery: recovery,
                lines: [
                  for (var i = 0; i < data.series.length; i++)
                    _lineColor(context, i),
                ],
                danger: colors.destructive,
                axis: colors.chartAxis,
                grid: colors.chartGrid,
              ),
            ),
          ),
        ),
        const SizedBox(height: 4),
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            Text(at(p.from), style: mutedText(context)),
            Flexible(
              child: Text(
                '${_amount(low, unit)} – ${_amount(high, unit)}',
                style: mutedText(context),
              ),
            ),
            Text(at(p.to), style: mutedText(context)),
          ],
        ),
        const SizedBox(height: 6),
        Wrap(
          spacing: 12,
          runSpacing: 4,
          children: [
            for (final (i, s) in data.series.indexed)
              _Legend(
                color: _lineColor(context, i),
                text: s.label.isEmpty ? l.rulePreviewSeries : s.label,
              ),
            if (p.threshold case final v?)
              _Legend(
                color: colors.destructive,
                thin: true,
                text: l.rulePreviewThresholdLine(_amount(v, unit)),
              ),
            if (recovery != null)
              _Legend(
                color: colors.chartAxis,
                thin: true,
                text: l.rulePreviewRecoveryLine(_amount(recovery, unit)),
              ),
            if (data.bands.isNotEmpty)
              _Legend(
                color: colors.destructive.withValues(alpha: 0.2),
                text: l.rulePreviewWouldFireBand,
              ),
          ],
        ),
        for (final note in [
          if (data.hiddenSeries > 0) l.rulePreviewMoreSeries(data.hiddenSeries),
          if (p.truncated) l.rulePreviewTruncated,
          if (p.approximate) l.rulePreviewApproximate,
        ])
          Padding(
            padding: const EdgeInsets.only(top: 4),
            child: Text(note, style: mutedText(context)),
          ),
      ],
    );
  }
}

class _Legend extends StatelessWidget {
  const _Legend({required this.color, required this.text, this.thin = false});

  final Color color;
  final String text;
  final bool thin;

  @override
  Widget build(BuildContext context) => Text.rich(
    TextSpan(
      children: [
        WidgetSpan(
          alignment: PlaceholderAlignment.middle,
          child: Container(
            width: thin ? 14 : 10,
            height: thin ? 2 : 10,
            margin: const EdgeInsets.only(right: 6),
            color: color,
          ),
        ),
        TextSpan(text: text),
      ],
    ),
    style: Theme.of(context).textTheme.bodySmall,
  );
}

class _PreviewPainter extends CustomPainter {
  _PreviewPainter({
    required this.data,
    required this.from,
    required this.to,
    required this.low,
    required this.high,
    required this.threshold,
    required this.recovery,
    required this.lines,
    required this.danger,
    required this.axis,
    required this.grid,
  });

  final PreviewChartData data;
  final int from;
  final int to;
  final double low;
  final double high;
  final double? threshold;
  final double? recovery;
  final List<Color> lines;
  final Color danger;
  final Color axis;
  final Color grid;

  @override
  void paint(Canvas canvas, Size size) {
    final pad = high == low ? 1.0 : (high - low) * 0.08;
    final bottom = low - pad, span = high - low + 2 * pad;
    final width = to > from ? to - from : 1;
    double x(int t) =>
        ((t - from) / width * size.width).clamp(0, size.width).toDouble();
    double y(double v) => size.height * (1 - (v - bottom) / span);

    for (var i = 0; i <= 3; i++) {
      final at = size.height * i / 3;
      canvas.drawLine(
        Offset(0, at),
        Offset(size.width, at),
        Paint()..color = grid,
      );
    }
    for (final (start, end) in data.bands) {
      final left = x(start), right = x(end);
      canvas.drawRect(
        Rect.fromLTRB(
          left,
          0,
          right - left < 2 ? left + 2 : right,
          size.height,
        ),
        Paint()..color = danger.withValues(alpha: 0.12),
      );
    }
    for (final (i, s) in data.series.indexed) {
      final path = Path();
      for (final (n, (t, v)) in s.points.indexed) {
        n == 0 ? path.moveTo(x(t), y(v)) : path.lineTo(x(t), y(v));
      }
      if (s.points.length == 1) {
        final (t, v) = s.points.first;
        canvas.drawCircle(Offset(x(t), y(v)), 2, Paint()..color = lines[i]);
      }
      canvas.drawPath(
        path,
        Paint()
          ..style = PaintingStyle.stroke
          ..strokeWidth = 1.5
          ..color = lines[i],
      );
    }
    if (recovery case final v?) {
      for (var left = 0.0; left < size.width; left += 10) {
        canvas.drawLine(
          Offset(left, y(v)),
          Offset(left + 6, y(v)),
          Paint()
            ..strokeWidth = 1.5
            ..color = axis,
        );
      }
    }
    if (threshold case final v?) {
      canvas.drawLine(
        Offset(0, y(v)),
        Offset(size.width, y(v)),
        Paint()
          ..strokeWidth = 1.5
          ..color = danger,
      );
    }
  }

  @override
  bool shouldRepaint(_PreviewPainter old) => true;
}
