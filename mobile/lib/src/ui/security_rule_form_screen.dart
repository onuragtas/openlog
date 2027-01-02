// Writing a security rule on a phone as on the web (docs/contracts/security.md §4.2
// and §4.3, D-197): what should be noticed, what the finding says, and trying it with
// what is stored. The YAML is what is saved; the server makes it from the form.
import 'dart:async';
import 'dart:convert';

import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../rule_form.dart';
import '../security.dart' show securitySeverities;
import '../session.dart';
import '../step_up.dart';
import 'failure_text.dart';
import 'form_parts.dart';
import 'rule_form_labels.dart';
import 'rule_form_parts.dart';
import 'security_rule_preview.dart';
import 'rule_start_screen.dart';
import 'security_labels.dart';

/// Opens the form: for [rule], for a copy of it, or for a new one. True when
/// something was saved.
Future<bool> editSecurityRule(
  BuildContext context,
  SessionController session,
  OpenlogClient client, {
  SecurityRule? rule,
  bool copy = false,
  Iterable<String> taken = const [],
}) async {
  final saved = await Navigator.of(context).push<bool>(
    MaterialPageRoute(
      builder: (_) => SecurityRuleFormScreen(
        session: session,
        client: client,
        rule: rule,
        copy: copy,
        taken: taken.toSet(),
      ),
    ),
  );
  return saved ?? false;
}

/// Stands in for an id that is not there yet, so that the rest can be tried
/// before the rule has a name.
const _draftId = 'custom.draft';

class SecurityRuleFormScreen extends StatefulWidget {
  const SecurityRuleFormScreen({
    super.key,
    required this.session,
    required this.client,
    this.rule,
    this.copy = false,
    this.taken = const {},
  });

  final SessionController session;
  final OpenlogClient client;
  final SecurityRule? rule;
  final bool copy;
  final Set<String> taken;

  @override
  State<SecurityRuleFormScreen> createState() => _SecurityRuleFormScreenState();
}

class _SecurityRuleFormScreenState extends State<SecurityRuleFormScreen>
    with Changes<SecurityRuleFormScreen> {
  /// The rule that is replaced; null when one is created.
  SecurityRule? get _stored => widget.copy ? null : widget.rule;

  bool _loading = true;
  SessionFailure? _notOpened;
  bool _notCopied = false;

  SecurityRuleForm? _form;
  String _source = '';
  bool _yaml = false;
  String _reason = '';

  /// The YAML is what counts until the form is changed: it may have comments,
  /// which a form does not know.
  bool _formCounts = true;
  bool _changed = false;
  late bool _ownId = _stored != null;

  int _hours = 24;
  String _pasted = '';
  String _earlier = '';
  int _markLine = 0;
  bool _sure = false;

  SecurityRulePreview? _preview;
  SecurityRulePreviewLine? _earlierLine;
  SessionFailure? _previewFailure;
  int _previewHours = 24;

  /// What was sent last, and what the answer on the screen belongs to.
  String _sent = '';
  String _answered = '';
  Timer? _timer;

  bool get _started => _form != null || _yaml;

  @override
  void initState() {
    super.initState();
    _open();
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }

  Future<void> _open() async {
    final rule = widget.rule;
    if (rule == null) {
      setState(() => _loading = false);
      return;
    }
    final (r, failed) = await attempt(
      () => widget.client.convertSecurityRule(
        source: rule.source,
        copy: widget.copy,
      ),
    );
    if (!mounted) return;
    setState(() {
      _loading = false;
      _notOpened = failed;
      if (r == null) return;
      _notCopied = widget.copy && r.form == null;
      if (_notCopied) return;
      _source = r.source;
      _reason = r.formReason.wire;
      _yaml = r.form == null;
      _form = widget.copy
          ? r.form!.change({'id': ruleId(r.form!.title, widget.taken)})
          : r.form;
      _formCounts = widget.copy;
      _changed = widget.copy;
      _ownEarlier();
    });
    _tryNow();
  }

  void _start(SecurityRuleForm form) {
    setState(() {
      _form = form.change({'id': ruleId(form.title, widget.taken)});
      _formCounts = true;
      _changed = true;
      _ownEarlier();
    });
    _tryNow();
  }

  /// A rule with samples has one of the earlier lines already.
  void _ownEarlier() => _earlier =
      _form?.tests
          .expand((t) => t.before ?? const <SecurityRuleSampleLine>[])
          .firstOrNull
          ?.message ??
      '';

  void _set(SecurityRuleForm next) {
    setState(() {
      _form = _ownId || next.title == _form?.title
          ? next
          : next.change({'id': ruleId(next.title, widget.taken)});
      _formCounts = true;
      _changed = true;
      _sure = false;
    });
    _trySoon();
  }

  // ---- trying it ----

  bool get _withForm => !_yaml && _formCounts && _form != null;

  Map<String, Object?> _input() => {
    if (_withForm)
      'form': _form!.change({
        if (_form!.id.isEmpty) 'id': _draftId,
        if (_form!.title.trim().isEmpty) 'title': L.of(context).ruleFormNew,
      }).toJson()
    else
      'source': _source,
    'lines': pastedLines(_pasted),
    'hours': _hours,
  };

  void _trySoon() {
    _timer?.cancel();
    _timer = Timer(const Duration(milliseconds: 700), _tryNow);
  }

  Future<void> _tryNow() async {
    _timer?.cancel();
    if (!mounted || !_started) return;
    final input = _input();
    final key = jsonEncode(input);
    final hours = _hours;
    setState(() => _sent = key);
    unawaited(_tryEarlier());
    final (p, failed) = await attempt(
      () => widget.client.previewSecurityRule(input),
    );
    // Another was sent in the meantime: its answer is the one that counts.
    if (!mounted || key != _sent) return;
    setState(() {
      _previewFailure = failed;
      if (p == null) return;
      _preview = p;
      _previewHours = hours;
      _answered = key;
    });
  }

  /// The line that stands for the events counted before, read with the patterns
  /// of those.
  Future<void> _tryEarlier() async {
    final f = _form;
    final repeat = f?.repeat;
    if (f == null || repeat == null || repeat.sameEvents) return;
    if (_earlier.trim().isEmpty) {
      setState(() => _earlierLine = null);
      return;
    }
    final (p, _) = await attempt(
      () => widget.client.previewSecurityRule({
        'form': f.change({
          'id': _draftId,
          'title': 'x',
          'finding_title': '',
          'item': '',
          'learn': null,
          'repeat': null,
          'tests': <Object?>[],
          'extract': jsonOf(repeat.extract),
          'conditions': [
            {'kind': 'any', 'sets': jsonOf(repeat.sets)},
          ],
        }).toJson(),
        'lines': [
          {'program': f.service, 'message': _earlier.trim()},
        ],
        'hours': 0,
      }),
    );
    if (mounted && p != null) {
      setState(() => _earlierLine = p.lines.firstOrNull);
    }
  }

  bool get _current =>
      _answered.isNotEmpty &&
      _answered == _sent &&
      _sent == jsonEncode(_input()) &&
      _previewFailure == null;

  List<String> _missing(L l) => {
    if (_withForm && _form!.title.trim().isEmpty) l.ruleFormProblemsTitle,
    for (final p in _preview?.problems ?? const <SecurityRuleProblem>[])
      ruleProblemText(l, p),
  }.toList();

  // ---- YAML and saving ----

  Future<void> _toYaml() async {
    if (!_formCounts) {
      setState(() => _yaml = true);
      return;
    }
    final r = await run(() => widget.client.convertSecurityRule(form: _form));
    if (r == null) return;
    setState(() {
      _source = r.$1.source;
      _yaml = true;
      _reason = '';
    });
    _tryNow();
  }

  Future<void> _toForm() async {
    final r = await run(
      () => widget.client.convertSecurityRule(source: _source),
    );
    if (r == null) return;
    setState(() {
      _reason = r.$1.formReason.wire;
      if (r.$1.form == null) return;
      _form = r.$1.form;
      _ownId = true;
      _formCounts = false;
      _yaml = false;
    });
    _tryNow();
  }

  Future<void> _save({required bool quiet}) async {
    if (quiet && !_sure) {
      setState(() => _sure = true);
      return;
    }
    final preview = _preview!;
    final client = widget.client;
    final done = await run<void>(() async {
      final source = _withForm
          ? (await client.convertSecurityRule(
              form: completeSamples(_form!, preview),
            )).source
          : preview.source;
      final old = _stored;
      await (old == null
          ? client.createSecurityRule(source)
          : client.updateSecurityRule(old.id, source));
    });
    if (done != null && mounted) Navigator.of(context).pop(true);
  }

  Future<void> _leave() async {
    final l = L.of(context);
    final leave = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        content: Text(l.ruleFormLeaveQuestion),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: Text(l.ruleFormStay),
          ),
          TextButton(
            key: const Key('rule-leave'),
            onPressed: () => Navigator.of(context).pop(true),
            child: Text(l.ruleFormLeave),
          ),
        ],
      ),
    );
    if (leave == true && mounted) Navigator.of(context).pop(false);
  }

  // ---- the page ----

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final title = widget.copy
        ? l.ruleFormCopyTitle
        : _stored?.title ?? l.securityRuleFormNewTitle;
    return PopScope(
      canPop: !(_started && _changed),
      onPopInvokedWithResult: (popped, _) {
        if (!popped) _leave();
      },
      child: Scaffold(
        appBar: AppBar(title: Text(title, overflow: TextOverflow.ellipsis)),
        bottomNavigationBar: _started ? _bar(l) : null,
        body: _loading
            ? const Center(child: CircularProgressIndicator())
            : _notOpened != null || _notCopied
            ? Padding(
                padding: const EdgeInsets.all(16),
                child: _notCopied
                    ? Text(l.ruleFormNotCopied)
                    : _notOpened!.kind == 'serverOlder'
                    ? Text(l.ruleFormOlder)
                    : FailureBanner(
                        failure: _notOpened,
                        baseUrl: widget.session.baseUrl ?? '',
                      ),
              )
            : !_started
            ? RuleStart(
                client: widget.client,
                baseUrl: widget.session.baseUrl ?? '',
                onStart: _start,
              )
            : SingleChildScrollView(
                padding: const EdgeInsets.fromLTRB(12, 8, 12, 24),
                keyboardDismissBehavior:
                    ScrollViewKeyboardDismissBehavior.onDrag,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  spacing: 12,
                  children: _editor(l),
                ),
              ),
      ),
    );
  }

  /// Stays on the screen: the result is far below what is being changed.
  Widget _bar(L l) {
    final missing = _missing(l);
    final current = _current;
    final ready = current && _preview!.valid && missing.isEmpty;
    final quiet = ready && _preview!.run?.reported == 0;
    final verdict = ruleVerdict(
      l,
      _preview?.run,
      _previewHours,
      log: _form?.overLog ?? true,
    );
    final status = !_changed
        ? l.ruleFormSaveUnchanged
        : ready
        ? verdict?.$1 ?? l.ruleFormSaveReady
        : !current && _previewFailure == null
        ? l.ruleFormSaveWait
        : missing.isNotEmpty
        ? '${l.ruleFormTryBroken} ${missing.first}'
        : l.ruleFormSaveNotReady;
    return Material(
      elevation: 3,
      child: SafeArea(
        child: Padding(
          padding: EdgeInsets.fromLTRB(
            12,
            8,
            12,
            8 + MediaQuery.viewInsetsOf(context).bottom,
          ),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            spacing: 6,
            children: [
              FailureBanner(
                failure: failure,
                baseUrl: widget.session.baseUrl ?? '',
              ),
              Row(
                spacing: 10,
                children: [
                  FilledButton(
                    key: const Key('rule-save'),
                    onPressed: ready && _changed && !busy
                        ? () => _save(quiet: quiet)
                        : null,
                    child: Text(
                      _stored == null
                          ? l.ruleFormSaveCreate
                          : l.ruleFormSaveUpdate,
                    ),
                  ),
                  Expanded(
                    child: Text(
                      status,
                      key: const Key('rule-status'),
                      maxLines: 3,
                      overflow: TextOverflow.ellipsis,
                      style: mutedText(context),
                    ),
                  ),
                ],
              ),
              if (quiet && _sure)
                OutlinedButton(
                  key: const Key('rule-save-anyway'),
                  onPressed: busy ? null : () => _save(quiet: true),
                  child: Text(l.ruleFormSaveAnyway),
                ),
            ],
          ),
        ),
      ),
    );
  }

  List<Widget> _editor(L l) {
    final form = _form;
    final missing = _missing(l);
    return [
      Wrap(
        alignment: WrapAlignment.spaceBetween,
        children: [
          if (widget.rule == null && !_yaml)
            TextButton(
              onPressed: () => setState(() {
                _form = null;
                _ownId = false;
                _preview = null;
                _pasted = '';
              }),
              child: Text(l.ruleFormStartAgain),
            )
          else
            const SizedBox.shrink(),
          TextButton(
            key: const Key('rule-yaml-toggle'),
            onPressed: busy ? null : (_yaml ? _toForm : _toYaml),
            child: Text(_yaml ? l.ruleFormYamlHide : l.ruleFormYamlShow),
          ),
        ],
      ),
      if (_yaml)
        _yamlCard(l)
      else if (form != null) ...[
        _Step(n: 1, title: l.ruleFormStep1, children: _notice(l, form)),
        _Step(n: 2, title: l.ruleFormStep2, children: _finding(l, form)),
      ],
      _Step(
        n: _yaml ? 2 : 3,
        title: l.ruleFormStep3,
        children: [
          ChoiceField<int>(
            label: l.ruleFormTryPeriod,
            value: _hours,
            options: [
              for (final h in const [1, 24, 168]) (h, ruleHoursLabel(l, h)),
            ],
            onChanged: (h) {
              setState(() => _hours = h);
              _tryNow();
            },
          ),
          OutlinedButton.icon(
            key: const Key('rule-try'),
            onPressed: _tryNow,
            icon: const Icon(Icons.refresh, size: 18),
            label: Text(
              _current || _previewFailure != null
                  ? l.ruleFormTryAgain
                  : l.ruleFormTryRunning,
            ),
          ),
          RulePreviewView(
            preview: _preview,
            failure: _previewFailure,
            baseUrl: widget.session.baseUrl ?? '',
            missing: missing,
            hours: _previewHours,
            log: form?.overLog ?? true,
            pasted: _pasted,
            onPasted: (v) {
              setState(() => _pasted = v);
              _trySoon();
            },
            tests: form?.tests ?? const [],
            onTests: _yaml || form == null
                ? null
                : (tests) => _set(form.withTests(tests)),
          ),
        ],
      ),
    ];
  }

  Widget _yamlCard(L l) => Card(
    child: Padding(
      padding: const EdgeInsets.all(12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: 10,
        children: [
          if (_reason.isNotEmpty)
            NoteBox(
              key: const Key('rule-yaml-reason'),
              warning: true,
              text: switch (_reason) {
                'nested' => l.ruleFormYamlReasonsNested,
                'expected' => l.ruleFormYamlReasonsExpected,
                'builtin_source' => l.ruleFormYamlReasonsBuiltinSource,
                'broken' => l.ruleFormYamlReasonsBroken,
                _ => l.ruleFormYamlReasonsOther,
              },
            ),
          Text(
            '${l.ruleFormYamlHint} ${l.ruleFormYamlComments}',
            style: mutedText(context),
          ),
          ValueField(
            key: const Key('rule-yaml'),
            value: _source,
            label: l.ruleFormYamlLabel,
            plain: true,
            code: true,
            lines: 16,
            maxLength: 65536,
            onChanged: (v) {
              setState(() {
                _source = v;
                _changed = true;
                _reason = '';
                _sure = false;
              });
              _trySoon();
            },
          ),
        ],
      ),
    ),
  );

  /// The line that values are taken from: what was pasted, what matched, or the
  /// samples; one after the other.
  Widget _marker(L l, SecurityRuleForm form) {
    final p = _preview;
    final lines = <String, SecurityRulePreviewLine>{};
    for (final x in [
      if (_pasted.trim().isNotEmpty) ...?p?.lines,
      ...?p?.run?.examples.take(5),
      ...?p?.tests.where(
        (t) => t.expect == SecurityRulePreviewTestExpect.match,
      ),
    ]) {
      final line = lineOf(x);
      if (line.text.isNotEmpty) lines.putIfAbsent(line.text, () => line);
    }
    final list = [
      ...lines.values.where((x) => x.match),
      ...lines.values.where((x) => !x.match),
    ];
    if (list.isEmpty) return NoteBox(text: l.ruleFormExtractNoLine);
    final line = list[_markLine % list.length];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        LineMarker(
          key: ValueKey(line.text),
          line: line,
          names: form.names,
          onAdd: (m) => _set(form.withExtract(addMark(form.extract, line, m))),
          onRemove: (n) => _set(form.withExtract(removeName(form.extract, n))),
        ),
        if (list.length > 1)
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton(
              onPressed: () => setState(() => _markLine++),
              child: Text(l.ruleFormExtractOther),
            ),
          ),
      ],
    );
  }

  Widget _switch(String key, String label, bool value, ValueChanged<bool> on) =>
      SwitchListTile(
        key: Key(key),
        contentPadding: EdgeInsets.zero,
        title: Text(label),
        value: value,
        onChanged: on,
      );

  List<Widget> _notice(L l, SecurityRuleForm form) {
    final repeat = form.repeat;
    final learn = form.learn;
    final names = form.names;
    final pasted = _pasted.trim().isEmpty
        ? const <SecurityRulePreviewLine>[]
        : _preview?.lines ?? const <SecurityRulePreviewLine>[];
    return [
      ChoiceField<String>(
        key: const Key('rule-source'),
        label: l.ruleFormSource,
        value: form.sourceChoice,
        options: [
          for (final s in ruleSourceChoices) (s, ruleSourceLabel(l, s)),
        ],
        onChanged: (s) => _set(form.withSource(s)),
      ),
      if (form.sourceChoice == 'program')
        ValueField(
          key: const Key('rule-program'),
          value: form.service,
          label: l.ruleFormProgramName,
          helper: l.ruleFormProgramHint,
          plain: true,
          code: true,
          maxLength: 100,
          onChanged: (v) => _set(
            form.change({'service': v.trim().isEmpty ? 'app' : v.trim()}),
          ),
        ),
      RuleConditions(
        source: form.source.wire,
        groups: form.conditions,
        fields: form.conditionFields,
        problems: _current ? _preview!.problems : const [],
        line: _current && pasted.length == 1 ? pasted.first : null,
        onChanged: (g) => _set(form.withConditions(g)),
      ),
      if (form.overLog) ...[
        const Divider(),
        _switch(
          'rule-repeat',
          l.ruleFormRepeatOn,
          repeat != null,
          (on) => _set(
            form.withRepeat(
              on
                  ? {
                      'count': 4,
                      'within_seconds': 600,
                      'same': names.take(1).toList(),
                      'same_events': true,
                      'sets': <Object?>[],
                      'extract': <Object?>[],
                    }
                  : null,
            ),
          ),
        ),
        if (repeat != null) ..._repeat(l, form, repeat),
        _switch(
          'rule-learn',
          l.ruleFormLearnOn,
          learn != null,
          (on) => _set(
            form.change({
              'learn': on
                  ? {
                      'value': form.item.isNotEmpty
                          ? form.item
                          : names.take(2).map((n) => '{$n}').join(' '),
                      'days': 7,
                    }
                  : null,
            }),
          ),
        ),
        if (learn != null) ...[
          Text(l.ruleFormLearnHint, style: mutedText(context)),
          TemplateField(
            value: learn.value,
            label: l.ruleFormLearnValue,
            fields: [...names, 'program'],
            onChanged: (v) => _set(
              form.change({
                'learn': {'value': v, 'days': learn.days},
              }),
            ),
          ),
          if (names.isEmpty) _marker(l, form),
          NumberField(
            value: learn.days,
            label: l.ruleFormLearnDays,
            min: 1,
            max: 30,
            onChanged: (d) => _set(
              form.change({
                'learn': {'value': learn.value, 'days': d},
              }),
            ),
          ),
        ],
      ],
    ];
  }

  List<Widget> _repeat(L l, SecurityRuleForm form, SecurityRuleRepeat repeat) {
    final same = {...form.names, ...repeat.same}.toList();
    final own = repeat.sameEvents ? 1 : 0;
    final earlier = _earlierLine;
    return [
      Row(
        spacing: 8,
        children: [
          Expanded(
            child: NumberField(
              key: const Key('rule-times'),
              value: timesOf(repeat),
              label: l.ruleFormRepeatAtLeast,
              min: 1 + own,
              max: 100,
              onChanged: (n) => _set(form.withRepeat({'count': n - own})),
            ),
          ),
          Flexible(child: Text(l.ruleFormRepeatTimes)),
          Expanded(
            child: NumberField(
              value: (repeat.withinSeconds / 60).round(),
              label: '',
              min: 1,
              max: 60,
              onChanged: (n) =>
                  _set(form.withRepeat({'within_seconds': n * 60})),
            ),
          ),
        ],
      ),
      Wrap(
        spacing: 6,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          Text(l.ruleFormRepeatMinutes),
          for (final n in same)
            FilterChip(
              key: Key('rule-same-$n'),
              label: Text(ruleFieldLabel(l, n)),
              selected: repeat.same.contains(n),
              onSelected: (on) => _set(
                form.withRepeat({
                  'same': on
                      ? [...repeat.same, n]
                      : [...repeat.same.where((x) => x != n)],
                }),
              ),
            ),
        ],
      ),
      if (same.isEmpty) ...[
        NoteBox(text: l.ruleFormRepeatNeedValue, warning: true),
        _marker(l, form),
      ],
      RadioGroup<bool>(
        groupValue: repeat.sameEvents,
        onChanged: (v) => _set(
          form.withRepeat({
            'same_events': v,
            'sets': v!
                ? <Object?>[]
                : [
                    {
                      'rows': [newRuleRow('log').toJson()],
                    },
                  ],
            'extract': v ? <Object?>[] : jsonOf(form.extract),
          }),
        ),
        child: Column(
          children: [
            RadioListTile(
              contentPadding: EdgeInsets.zero,
              value: true,
              title: Text(l.ruleFormRepeatSameEvents),
            ),
            RadioListTile(
              key: const Key('rule-other-events'),
              contentPadding: EdgeInsets.zero,
              value: false,
              title: Text(l.ruleFormRepeatOtherEvents),
            ),
          ],
        ),
      ),
      if (!repeat.sameEvents) ...[
        Text(l.ruleFormRepeatOtherHint),
        RuleConditions(
          simple: true,
          source: 'log',
          groups: [
            ruleGroup('any', [for (final s in repeat.sets) s.rows]),
          ],
          fields: ['message', ...extractedNames(repeat.extract)],
          onChanged: (g) => _set(
            form.withRepeat({
              'sets': g.isEmpty
                  ? [
                      {
                        'rows': [newRuleRow('log').toJson()],
                      },
                    ]
                  : jsonOf(g.first.sets),
            }),
          ),
        ),
        ValueField(
          key: const Key('rule-earlier'),
          value: _earlier,
          label: l.ruleFormRepeatOtherValue,
          helper: l.ruleFormRepeatOtherLine,
          plain: true,
          code: true,
          maxLength: 8192,
          onChanged: (v) {
            _earlier = v;
            _trySoon();
          },
        ),
        if (earlier != null)
          LineMarker(
            key: ValueKey('earlier ${earlier.text}'),
            line: earlier,
            names: extractedNames(repeat.extract),
            onAdd: (m) => _set(
              form.withRepeat({
                'extract': jsonOf(addMark(repeat.extract, earlier, m)),
              }),
            ),
            onRemove: (n) => _set(
              form.withRepeat({
                'extract': jsonOf(removeName(repeat.extract, n)),
              }),
            ),
          ),
      ],
    ];
  }

  List<Widget> _finding(L l, SecurityRuleForm form) {
    final fields = form.templateFields;
    Widget lines(String key, String label, List<String> value) => ValueField(
      value: value.join('\n'),
      label: label,
      lines: 2,
      onChanged: (v) =>
          _set(form.change({key: v.isEmpty ? <Object?>[] : v.split('\n')})),
    );
    return [
      ValueField(
        key: const Key('rule-name'),
        value: form.title,
        label: l.securityRuleFormName,
        hint: l.ruleFormNamePlaceholder,
        maxLength: 200,
        onChanged: (v) => _set(form.change({'title': v})),
      ),
      ChoiceField<String>(
        key: const Key('rule-severity'),
        label: l.securityRuleFormSeverity,
        value: form.severity.wire,
        options: [
          for (final s in securitySeverities)
            (s, securitySeverityLabel(l, s).$1),
        ],
        onChanged: (s) => _set(form.change({'severity': s})),
      ),
      if (form.overLog) ...[
        Text(l.ruleFormExtractHint, style: mutedText(context)),
        _marker(l, form),
        if (form.extract.isNotEmpty)
          _More(
            title: l.ruleFormExtractPatterns,
            children: [
              for (final x in form.extract)
                SelectableText(x.pattern.isEmpty ? x.line ?? '' : x.pattern),
            ],
          ),
      ],
      TemplateField(
        key: const Key('rule-finding-title'),
        value: form.findingTitle,
        label: l.ruleFormFindingTitle,
        helper: l.ruleFormFindingTitleHint,
        hint: form.title,
        fields: fields,
        onChanged: (v) => _set(form.change({'finding_title': v})),
      ),
      TemplateField(
        key: const Key('rule-item'),
        value: form.item,
        label: l.ruleFormItem,
        helper: l.ruleFormItemHint,
        fields: [...fields.where((f) => f != 'host.name')],
        onChanged: (v) => _set(form.change({'item': v})),
      ),
      ValueField(
        value: form.remediation,
        label: l.ruleFormRemediation,
        hint: l.ruleFormRemediationPlaceholder,
        lines: 2,
        maxLength: 4000,
        onChanged: (v) => _set(form.change({'remediation': v})),
      ),
      _More(
        title: l.ruleFormMore,
        children: [
          ValueField(
            key: const Key('rule-id'),
            value: form.id,
            label: l.ruleFormId,
            helper: l.ruleFormIdHint,
            plain: true,
            code: true,
            maxLength: 100,
            enabled: _stored == null,
            onChanged: (v) {
              _ownId = v.isNotEmpty;
              _set(
                form.change({
                  'id': v.isEmpty ? ruleId(form.title, widget.taken) : v,
                }),
              );
            },
          ),
          ValueField(
            value: form.description,
            label: l.securityRuleFormDescription,
            lines: 2,
            maxLength: 4000,
            onChanged: (v) => _set(form.change({'description': v})),
          ),
          lines(
            'false_positives',
            l.ruleFormFalsePositives,
            form.falsePositives,
          ),
          lines('references', l.ruleFormReferences, form.references),
          lines('tags', l.ruleFormTags, form.tags),
        ],
      ),
    ];
  }
}

class _Step extends StatelessWidget {
  const _Step({required this.n, required this.title, required this.children});

  final int n;
  final String title;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Card(
      margin: EdgeInsets.zero,
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          spacing: 12,
          children: [
            Row(
              spacing: 8,
              children: [
                CircleAvatar(
                  radius: 12,
                  backgroundColor: scheme.primary,
                  child: Text(
                    '$n',
                    style: TextStyle(fontSize: 12, color: scheme.onPrimary),
                  ),
                ),
                Expanded(
                  child: Text(
                    title,
                    style: Theme.of(context).textTheme.titleMedium,
                  ),
                ),
              ],
            ),
            ...children,
          ],
        ),
      ),
    );
  }
}

class _More extends StatelessWidget {
  const _More({required this.title, required this.children});

  final String title;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Theme(
    data: Theme.of(context).copyWith(dividerColor: Colors.transparent),
    child: ExpansionTile(
      tilePadding: EdgeInsets.zero,
      childrenPadding: const EdgeInsets.only(top: 8),
      expandedCrossAxisAlignment: CrossAxisAlignment.stretch,
      maintainState: true,
      title: Text(title, style: Theme.of(context).textTheme.bodyMedium),
      children: [
        for (final c in children) ...[c, const SizedBox(height: 12)],
      ],
    ),
  );
}
