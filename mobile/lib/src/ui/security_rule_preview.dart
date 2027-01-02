// What a rule would have done with what is stored, and what it makes of a line
// somebody pastes. Everything here comes from the server, which tries the rule with
// the code that evaluates it.
import 'dart:math';

import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../rule_form.dart';
import '../session.dart';
import 'failure_text.dart';
import 'form_parts.dart';
import 'list_scaffold.dart';
import 'rule_form_labels.dart';
import 'rule_form_parts.dart';
import 'security_labels.dart';
import 'severity.dart';
import 'theme.dart';

/// The result in one sentence, and how good it is.
(String, SeverityLevel)? ruleVerdict(
  L l,
  SecurityRulePreviewRun? run,
  int hours, {
  required bool log,
}) {
  if (run == null) return null;
  final period = switch (hours) {
    1 => l.ruleFormInHoursH1,
    168 => l.ruleFormInHoursH168,
    _ => l.ruleFormInHoursH24,
  };
  String lines(int n) => log ? l.ruleFormTryLine(n) : l.ruleFormTryEvent(n);
  return switch (run.verdict) {
    SecurityRulePreviewRunVerdict.tooMany => (
      l.ruleFormTryTooMany(l.ruleFormTryFinding(run.findingsPerDay)),
      SeverityLevel.warning,
    ),
    SecurityRulePreviewRunVerdict.learning => (
      l.ruleFormTryLearning(run.findings, period),
      SeverityLevel.good,
    ),
    SecurityRulePreviewRunVerdict.fine => (
      l.ruleFormTryFine(
        l.ruleFormTryFinding(run.findings),
        lines(run.reported),
        period,
      ),
      SeverityLevel.good,
    ),
    SecurityRulePreviewRunVerdict.noEvents => (
      l.ruleFormTryNoEvents,
      SeverityLevel.warning,
    ),
    _ => (
      run.matched > 0
          ? l.ruleFormTryNothingRepeat(lines(run.matched), period)
          : l.ruleFormTryNothing(period),
      SeverityLevel.unknown,
    ),
  };
}

String _noteText(L l, SecurityRulePreviewRunNotesItem n) => switch (n.code) {
  'learning' => l.ruleFormTryNotesLearning(n.count),
  'scans' => l.ruleFormTryNotesScans(n.count),
  'repeat_except' => l.ruleFormTryNotesRepeatExcept,
  'no_system_log' => l.ruleFormTryNotesNoSystemLog,
  'no_sensor' => l.ruleFormTryNotesNoSensor,
  'no_watch' => l.ruleFormTryNotesNoWatch,
  'files_unknown' => l.ruleFormTryNotesFilesUnknown(n.count),
  'new_program' => l.ruleFormTryNotesNewProgram,
  'allowed_unknown' => l.ruleFormTryNotesAllowedUnknown,
  _ => n.code,
};

/// Why a line does not match.
String ruleReasonText(L l, SecurityRuleReason r) {
  final values = r.values.take(4).map((v) => '"${ruleValueLabel(l, v)}"');
  final want =
      values.join(' ${l.ruleFormOr} ') + (r.values.length > 4 ? ' ...' : '');
  final field = ruleFieldLabel(l, r.field);
  final how = ruleComparisonLabel(l, r.comparison);
  return switch (r.code) {
    SecurityRuleReasonCode.program when r.got.isEmpty =>
      l.ruleFormReasonsProgramNone(want),
    SecurityRuleReasonCode.program => l.ruleFormReasonsProgram(r.got, want),
    SecurityRuleReasonCode.extract => l.ruleFormReasonsExtract,
    SecurityRuleReasonCode.condition => l.ruleFormReasonsCondition(
      how,
      field,
      want,
    ),
    SecurityRuleReasonCode.except => l.ruleFormReasonsExcept(how, field, want),
    SecurityRuleReasonCode.protocol => l.ruleFormReasonsProtocol,
    SecurityRuleReasonCode.known => l.ruleFormReasonsKnown(r.got),
    _ => r.code.wire,
  };
}

class RulePreviewView extends StatelessWidget {
  const RulePreviewView({
    super.key,
    required this.preview,
    required this.failure,
    required this.baseUrl,
    required this.missing,
    required this.hours,
    required this.log,
    required this.pasted,
    required this.onPasted,
    required this.tests,
    required this.onTests,
  });

  final SecurityRulePreview? preview;
  final SessionFailure? failure;
  final String baseUrl;
  final List<String> missing;
  final int hours;
  final bool log;
  final String pasted;
  final ValueChanged<String> onPasted;
  final List<SecurityRuleTest> tests;

  /// Null: the samples cannot be changed here, because the rule is open as YAML.
  final ValueChanged<List<SecurityRuleTest>>? onTests;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final text = Theme.of(context).textTheme;
    final p = preview;
    final run = p?.run;
    final verdict = ruleVerdict(l, run, hours, log: log);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      spacing: 12,
      children: [
        FailureBanner(failure: failure, baseUrl: baseUrl),
        if (missing.isNotEmpty)
          NoteBox(
            key: const Key('rule-missing'),
            text: [
              l.ruleFormTryBroken,
              for (final m in missing) '• $m',
            ].join('\n'),
          ),
        if (run != null && verdict != null) ...[
          _verdict(context, verdict),
          for (final n in [
            if (run.limit.wire.isNotEmpty)
              l.ruleFormTryPartial(
                securityMoment(run.coveredFrom),
                securityMoment(run.coveredTo),
              ),
            for (final n in run.notes) _noteText(l, n),
          ])
            Text(n, style: mutedText(context)),
          if (run.reported > 0) _histogram(context, l, run),
          if (run.groups.isNotEmpty) _finding(context, l, run),
        ],
        if (log) ...[
          ValueField(
            key: const Key('rule-own-line'),
            value: pasted,
            label: l.ruleFormTryOwn,
            helper: l.ruleFormTryOwnHint,
            plain: true,
            code: true,
            lines: 2,
            onChanged: onPasted,
          ),
          if (pasted.trim().isNotEmpty && missing.isEmpty)
            for (final x in p?.lines ?? const <SecurityRulePreviewLine>[])
              _result(context, l, x),
        ],
        if (run != null && run.examples.isNotEmpty)
          _Examples(
            key: const Key('rule-matches'),
            title: l.ruleFormTryMatches,
            list: run.examples,
            tests: tests,
            onTests: onTests,
          ),
        if (run != null && run.missed.isNotEmpty)
          _Examples(
            key: const Key('rule-missed'),
            title: l.ruleFormTryMissed,
            list: run.missed,
            tests: tests,
            onTests: onTests,
            reasons: true,
          ),
        if (p != null && onTests != null) ...[
          Text(l.ruleFormTrySamples, style: text.titleSmall),
          Text(l.ruleFormTrySamplesHint, style: mutedText(context)),
          if (p.tests.length == tests.length)
            for (final (i, t) in p.tests.indexed) _sample(context, l, i, t),
        ],
      ],
    );
  }

  Widget _verdict(BuildContext context, (String, SeverityLevel) v) {
    final colors = severityChipColors(context, v.$2);
    return Semantics(
      liveRegion: true,
      child: Container(
        key: const Key('rule-verdict'),
        padding: const EdgeInsets.all(12),
        decoration: BoxDecoration(
          color: colors.background,
          borderRadius: BorderRadius.circular(10),
        ),
        child: Text(
          v.$1,
          style: TextStyle(
            color: colors.foreground,
            fontWeight: FontWeight.w600,
          ),
        ),
      ),
    );
  }

  Widget _histogram(BuildContext context, L l, SecurityRulePreviewRun run) {
    final top = run.buckets.fold(1, (m, b) => max(m, b.count));
    final muted = mutedText(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      spacing: 4,
      children: [
        Text(l.ruleFormTryChart, style: muted),
        Semantics(
          label: [
            l.ruleFormTryChart,
            for (final b in run.buckets)
              if (b.count > 0) '${securityMoment(b.at)}: ${b.count}',
          ].join(', '),
          child: SizedBox(
            height: 56,
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.end,
              spacing: 2,
              children: [
                for (final b in run.buckets)
                  Expanded(
                    child: Container(
                      height: b.count == 0 ? 1 : max(4, 56 * b.count / top),
                      color: b.count == 0
                          ? Theme.of(context).colorScheme.outlineVariant
                          : Theme.of(context).colorScheme.primary,
                    ),
                  ),
              ],
            ),
          ),
        ),
        Row(
          children: [
            Expanded(child: Text(relativeTimeOf(l, run.from), style: muted)),
            Text(relativeTimeOf(l, run.to), style: muted),
          ],
        ),
      ],
    );
  }

  Widget _finding(BuildContext context, L l, SecurityRulePreviewRun run) {
    final g = run.groups.first;
    final scheme = Theme.of(context).colorScheme;
    final muted = mutedText(context);
    final (name, level) = securitySeverityLabel(l, g.severity);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      spacing: 4,
      children: [
        Text(l.ruleFormTryFindingCard, style: muted),
        Container(
          key: const Key('rule-finding'),
          padding: const EdgeInsets.all(12),
          decoration: BoxDecoration(
            border: Border.all(color: scheme.outlineVariant),
            borderRadius: BorderRadius.circular(10),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            spacing: 4,
            children: [
              Wrap(
                spacing: 8,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  Tag(label: name, level: level),
                  Text(
                    g.hostName.isEmpty ? g.hostId : g.hostName,
                    style: muted,
                  ),
                ],
              ),
              Text(g.title, style: Theme.of(context).textTheme.titleSmall),
              if (g.item.isNotEmpty) Text(g.item, style: muted),
              Text(
                '${l.ruleFormTryTimes(g.count)}, ${relativeTimeOf(l, g.lastAt)}',
                style: muted,
              ),
            ],
          ),
        ),
        if (run.findings > 1)
          Text(l.ruleFormTryMore(run.findings - 1), style: muted),
        if (g.message.isNotEmpty) ...[
          const SizedBox(height: 4),
          Text(l.ruleFormTryMessage, style: muted),
          Container(
            key: const Key('rule-message'),
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              color: scheme.surfaceContainerHighest,
              borderRadius: const BorderRadius.only(
                topRight: Radius.circular(12),
                bottomLeft: Radius.circular(12),
                bottomRight: Radius.circular(12),
              ),
            ),
            child: Text(
              g.message,
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ),
        ],
      ],
    );
  }

  /// What the rule makes of one line, and why.
  Widget _result(BuildContext context, L l, SecurityRulePreviewLine x) {
    final c = colorsOf(context);
    final repeat = x.reasons
        .where((r) => r.code == SecurityRuleReasonCode.repeat)
        .firstOrNull;
    final color = x.match ? c.successText : c.destructiveText;
    return Container(
      key: const Key('rule-line-result'),
      padding: const EdgeInsets.fromLTRB(10, 8, 10, 4),
      decoration: BoxDecoration(
        border: Border(left: BorderSide(color: color, width: 4)),
        color: Theme.of(context).colorScheme.surfaceContainerHighest,
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: 4,
        children: [
          Text.rich(lineSpan(context, x)),
          Row(
            spacing: 6,
            children: [
              Icon(x.match ? Icons.check : Icons.close, size: 18, color: color),
              Expanded(
                child: Text(
                  !x.match
                      ? l.ruleFormTryNo
                      : repeat == null
                      ? l.ruleFormTryYes
                      : l.ruleFormTryYesCounts(int.tryParse(repeat.got) ?? 1),
                  style: TextStyle(color: color, fontWeight: FontWeight.w600),
                ),
              ),
            ],
          ),
          if (!x.match)
            for (final r in x.reasons.take(5))
              Text('• ${ruleReasonText(l, r)}'),
          if (x.match && x.title.isNotEmpty)
            Text(x.title, style: mutedText(context)),
          if (onTests case final change?)
            _SampleButtons(line: x, tests: tests, onTests: change),
        ],
      ),
    );
  }

  Widget _sample(BuildContext context, L l, int i, SecurityRulePreviewTest t) {
    final c = colorsOf(context);
    final line = lineOf(t);
    final wrong = line.reasons
        .where((r) => r.code != SecurityRuleReasonCode.repeat)
        .firstOrNull;
    return Row(
      key: Key('rule-sample-$i'),
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            spacing: 2,
            children: [
              Text.rich(
                TextSpan(
                  children: [
                    TextSpan(
                      text: t.expect == SecurityRulePreviewTestExpect.match
                          ? l.ruleFormTrySampleMatch
                          : l.ruleFormTrySampleClean,
                    ),
                    const TextSpan(text: ': '),
                    TextSpan(
                      text: t.ok
                          ? l.ruleFormTrySampleOk
                          : l.ruleFormTrySampleWrong,
                      style: TextStyle(
                        color: t.ok ? c.successText : c.destructiveText,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ],
                ),
              ),
              Text.rich(lineSpan(context, line)),
              if (!t.ok && wrong != null)
                Text(ruleReasonText(l, wrong), style: mutedText(context)),
            ],
          ),
        ),
        IconButton(
          key: Key('rule-sample-remove-$i'),
          tooltip: l.ruleFormRemove,
          icon: const Icon(Icons.close, size: 18),
          onPressed: () => onTests!([...tests]..removeAt(i)),
        ),
      ],
    );
  }
}

class _SampleButtons extends StatelessWidget {
  const _SampleButtons({
    required this.line,
    required this.tests,
    required this.onTests,
  });

  final SecurityRulePreviewLine line;
  final List<SecurityRuleTest> tests;
  final ValueChanged<List<SecurityRuleTest>> onTests;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final now = expectedOf(tests, line.test);
    return Wrap(
      spacing: 6,
      children: [
        for (final (e, label) in [
          ('match', l.ruleFormTryShouldMatch),
          ('clean', l.ruleFormTryShouldNot),
        ])
          ChoiceChip(
            key: Key('rule-expect-$e'),
            visualDensity: VisualDensity.compact,
            label: Text(label),
            selected: now == e,
            onSelected: (_) => onTests(withSample(tests, line.test, e)),
          ),
      ],
    );
  }
}

class _Examples extends StatefulWidget {
  const _Examples({
    super.key,
    required this.title,
    required this.list,
    required this.tests,
    required this.onTests,
    this.reasons = false,
  });

  final String title;
  final List<SecurityRulePreviewExample> list;
  final List<SecurityRuleTest> tests;
  final ValueChanged<List<SecurityRuleTest>>? onTests;
  final bool reasons;

  @override
  State<_Examples> createState() => _ExamplesState();
}

class _ExamplesState extends State<_Examples> {
  bool _all = false;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final muted = mutedText(context);
    final shown = _all ? widget.list : widget.list.take(3).toList();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      spacing: 6,
      children: [
        Text(widget.title, style: Theme.of(context).textTheme.titleSmall),
        for (final x in shown) ...[
          Text(
            [
              relativeTimeOf(l, x.at),
              if (x.hostName.isEmpty) x.hostId else x.hostName,
              if (x.program.isNotEmpty) x.program,
            ].join(' · '),
            style: muted,
          ),
          Text.rich(lineSpan(context, lineOf(x))),
          if (widget.reasons && x.reasons.isNotEmpty)
            Text(ruleReasonText(l, x.reasons.first), style: muted),
          if (widget.onTests case final change?)
            _SampleButtons(
              line: lineOf(x),
              tests: widget.tests,
              onTests: change,
            ),
          const Divider(height: 8),
        ],
        if (widget.list.length > shown.length)
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton(
              onPressed: () => setState(() => _all = true),
              child: Text(
                l.ruleFormTryShowAll(widget.list.length - shown.length),
              ),
            ),
          ),
      ],
    );
  }
}
