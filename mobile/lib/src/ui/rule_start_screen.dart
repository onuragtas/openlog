// What a new rule starts from: a line of the log, a template, or nothing.
import 'dart:async';

import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../rule_form.dart';
import '../session.dart';
import '../step_up.dart';
import 'failure_text.dart';
import 'form_parts.dart';
import 'list_scaffold.dart';
import 'theme.dart';

String ruleHoursLabel(L l, int hours) => switch (hours) {
  1 => l.ruleFormHoursH1,
  168 => l.ruleFormHoursH168,
  _ => l.ruleFormHoursH24,
};

class RuleStart extends StatefulWidget {
  const RuleStart({
    super.key,
    required this.client,
    required this.baseUrl,
    required this.onStart,
  });

  final OpenlogClient client;
  final String baseUrl;
  final ValueChanged<SecurityRuleForm> onStart;

  @override
  State<RuleStart> createState() => _RuleStartState();
}

class _RuleStartState extends State<RuleStart> {
  List<SecurityRuleTemplate> _templates = const [];
  SessionFailure? _failure;
  bool _asked = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_asked) return;
    _asked = true;
    _load(L.of(context).localeName == 'tr' ? 'tr' : 'en');
  }

  Future<void> _load(String lang) async {
    final (list, failed) = await attempt(
      () => widget.client.securityRuleTemplates(lang),
    );
    if (!mounted) return;
    setState(() {
      _templates = list ?? const [];
      _failure = failed;
    });
  }

  Future<void> _pick() async {
    final form = await Navigator.of(context).push<SecurityRuleForm>(
      MaterialPageRoute(
        builder: (_) =>
            RuleLineScreen(client: widget.client, baseUrl: widget.baseUrl),
      ),
    );
    if (form != null && mounted) widget.onStart(form);
  }

  Widget _card(String key, String name, String hint, VoidCallback onTap) =>
      Card(
        margin: const EdgeInsets.symmetric(vertical: 4),
        child: ListTile(
          key: Key(key),
          title: Text(name),
          subtitle: Text(hint),
          trailing: const Icon(Icons.chevron_right),
          onTap: onTap,
        ),
      );

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Text(
          l.ruleFormStartTitle,
          style: Theme.of(context).textTheme.titleMedium,
        ),
        const SizedBox(height: 8),
        _card(
          'rule-start-line',
          l.ruleFormStartLine,
          l.ruleFormStartLineHint,
          _pick,
        ),
        for (final t in _templates)
          _card(
            'rule-template-${t.id}',
            t.name,
            t.description,
            () => widget.onStart(t.form),
          ),
        _card(
          'rule-start-empty',
          l.ruleFormStartEmpty,
          l.ruleFormStartEmptyHint,
          () => widget.onStart(emptyRuleForm()),
        ),
        FailureBanner(failure: _failure, baseUrl: widget.baseUrl),
      ],
    );
  }
}

/// The newest lines of the system log, one of each shape. Answers with the form
/// that openlog makes of the one that is chosen.
class RuleLineScreen extends StatefulWidget {
  const RuleLineScreen({
    super.key,
    required this.client,
    required this.baseUrl,
  });

  final OpenlogClient client;
  final String baseUrl;

  @override
  State<RuleLineScreen> createState() => _RuleLineScreenState();
}

class _RuleLineScreenState extends State<RuleLineScreen> {
  final _q = TextEditingController();
  final _program = TextEditingController();
  int _hours = 24;
  List<SecurityRuleRecentLine>? _lines;
  SessionFailure? _failure;
  Timer? _timer;
  int _asked = 0;
  bool _using = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _timer?.cancel();
    _q.dispose();
    _program.dispose();
    super.dispose();
  }

  void _soon() {
    _timer?.cancel();
    _timer = Timer(const Duration(milliseconds: 500), _load);
  }

  Future<void> _load() async {
    final mine = ++_asked;
    final (lines, failed) = await attempt(
      () => widget.client.securityRuleLines(
        q: _q.text.trim(),
        program: _program.text.trim(),
        hours: _hours,
      ),
    );
    if (!mounted || mine != _asked) return;
    setState(() {
      _lines = lines ?? _lines;
      _failure = failed;
    });
  }

  Future<void> _use(SecurityRuleRecentLine line) async {
    if (_using) return;
    setState(() => _using = true);
    final (made, failed) = await attempt(
      () => widget.client.convertSecurityRule(line: line),
    );
    if (!mounted) return;
    if (made?.form case final form?) {
      Navigator.of(context).pop(form);
      return;
    }
    setState(() {
      _using = false;
      _failure = failed;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final lines = _lines;
    final muted = mutedText(context);
    return Scaffold(
      appBar: AppBar(title: Text(l.ruleFormStartLine)),
      body: ListView(
        padding: const EdgeInsets.fromLTRB(16, 12, 16, 32),
        keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
        children: [
          LabelledField(
            key: const Key('rule-lines-q'),
            controller: _q,
            label: l.ruleFormStartSearch,
            plain: true,
            maxLength: 200,
            onChanged: (_) => _soon(),
          ),
          const SizedBox(height: 12),
          LabelledField(
            key: const Key('rule-lines-program'),
            controller: _program,
            label: l.ruleFormStartProgram,
            plain: true,
            code: true,
            maxLength: 200,
            onChanged: (_) => _soon(),
          ),
          const SizedBox(height: 12),
          ChoiceField<int>(
            label: l.ruleFormStartPeriod,
            value: _hours,
            options: [
              for (final h in const [1, 24, 168]) (h, ruleHoursLabel(l, h)),
            ],
            onChanged: (h) {
              setState(() => _hours = h);
              _load();
            },
          ),
          const SizedBox(height: 12),
          FailureBanner(failure: _failure, baseUrl: widget.baseUrl),
          if (lines == null && _failure == null)
            const Center(child: CircularProgressIndicator())
          else if (lines != null && lines.isEmpty)
            Text(l.ruleFormStartNone),
          for (final (i, x) in (lines ?? const []).indexed) ...[
            if (i > 0) const Divider(height: 1),
            ListTile(
              key: Key('rule-line-$i'),
              contentPadding: EdgeInsets.zero,
              enabled: !_using,
              title: Text.rich(
                TextSpan(
                  children: [
                    TextSpan(
                      text: x.program,
                      style: const TextStyle(fontWeight: FontWeight.w600),
                    ),
                    TextSpan(
                      text: [
                        '',
                        if (x.hostName.isEmpty) x.hostId else x.hostName,
                        relativeTimeOf(l, x.at),
                        if (x.similar > 1) l.ruleFormStartSimilar(x.similar),
                      ].join(' · '),
                    ),
                  ],
                ),
                style: muted,
              ),
              subtitle: Text(
                x.message,
                maxLines: 4,
                overflow: TextOverflow.ellipsis,
                style: mono(Theme.of(context).textTheme.bodySmall),
              ),
              onTap: () => _use(x),
            ),
          ],
        ],
      ),
    );
  }
}
