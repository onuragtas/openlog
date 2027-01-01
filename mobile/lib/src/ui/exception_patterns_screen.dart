// Exceptions by pattern: one decision for the same expected thing on many hosts
// (docs/contracts/security-operations.md §6, D-185). What one would accept now
// is shown before it is saved.
import 'dart:async';

import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../roles.dart';
import '../rule_text.dart';
import '../sections.dart';
import '../security.dart';
import '../security_operations.dart';
import '../session.dart';
import '../step_up.dart';
import 'form_parts.dart';
import 'list_scaffold.dart';
import 'security_labels.dart';
import 'theme.dart';

class ExceptionPatternsScreen extends StatefulWidget {
  const ExceptionPatternsScreen({
    super.key,
    required this.session,
    required this.sections,
  });

  final SessionController session;
  final Sections sections;

  @override
  State<ExceptionPatternsScreen> createState() =>
      _ExceptionPatternsScreenState();
}

class _ExceptionPatternsScreenState extends State<ExceptionPatternsScreen> {
  late final _c = SecurityPatternsController(widget.sections.client);

  bool get _mayWrite => can(widget.session.me?.role, 'security.write');

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _c.refresh();
      // Names the rules.
      final rules = widget.sections.securityRules;
      if (!rules.loaded && !rules.loadingFirst) rules.refresh();
    });
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  Future<void> _add() async {
    if (await openPatternForm(context, widget.session, widget.sections)) {
      await _c.refresh();
    }
  }

  Future<void> _end(SecurityExceptionPattern p) async {
    final l = L.of(context);
    if (await confirmSecurity(
      context,
      title: l.exceptionPatternsEnd,
      body: l.exceptionPatternsConfirmEnd,
      action: l.exceptionPatternsEnd,
    )) {
      await _c.end(p.id);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(l.exceptionPatternsTitle)),
      body: ListenableBuilder(
        listenable: Listenable.merge([_c, widget.sections.securityRules]),
        builder: (context, _) => ListScreen<SecurityExceptionPattern>(
          controller: _c,
          baseUrl: widget.session.baseUrl ?? '',
          emptyTitle: _c.notOffered
              ? l.serverNotOffered
              : _c.ended
              ? l.exceptionPatternsEmptyEnded
              : l.exceptionPatternsEmpty,
          search: _c.notOffered
              ? null
              : Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(l.exceptionPatternsHint, style: mutedText(context)),
                    if (_mayWrite)
                      TextButton.icon(
                        key: const Key('pattern-add'),
                        onPressed: _add,
                        icon: const Icon(Icons.add, size: 18),
                        label: Text(l.exceptionPatternsAdd),
                      ),
                    Wrap(
                      spacing: 8,
                      children: [
                        for (final (ended, label) in [
                          (false, l.securityExceptionsActive),
                          (true, l.securityExceptionsEnded),
                        ])
                          ChoiceChip(
                            key: Key('patterns-${ended ? 'ended' : 'active'}'),
                            label: Text(label),
                            selected: _c.ended == ended,
                            onSelected: (_) {
                              _c.ended = ended;
                              _c.refresh();
                            },
                          ),
                      ],
                    ),
                  ],
                ),
          itemBuilder: (context, i) => _card(l, _c.items[i]),
        ),
      ),
    );
  }

  Widget _card(L l, SecurityExceptionPattern p) {
    final theme = Theme.of(context);
    final muted = mutedText(context);
    final until = p.endedAt ?? p.expiresAt;
    final reason = switch (p.endReason) {
      'expired' => l.securityEndExpired,
      'revoked' => l.securityEndRevoked,
      'replaced' => l.securityEndReplaced,
      _ => p.endReason,
    };
    return Card(
      key: Key('pattern-${p.id}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              ruleNameOf(widget.sections, l, p.ruleId),
              style: theme.textTheme.titleSmall,
            ),
            const SizedBox(height: 4),
            Text(
              p.hostId.isEmpty
                  ? l.expectedAllHosts
                  : p.hostName.isEmpty
                  ? p.hostId
                  : p.hostName,
            ),
            if (p.item == '*')
              Text(l.exceptionPatternsAnything)
            else
              Text(p.item, style: mono(theme.textTheme.bodySmall)),
            Text(p.reason),
            const SizedBox(height: 4),
            Text(
              [
                if (p.ownerEmail.isNotEmpty)
                  '${l.securityOwner}: ${p.ownerEmail}',
                l.learningUntil(securityMoment(until)),
                if (_c.ended && reason.isNotEmpty) reason,
                if (!_c.ended) l.exceptionPatternsCovers(p.findings),
                if (p.lastUsedAt != null)
                  '${l.exceptionPatternsLastUsed}: ${relativeTimeOf(l, p.lastUsedAt!)}',
              ].join(' · '),
              style: muted,
            ),
            if (_mayWrite && !_c.ended)
              Align(
                alignment: Alignment.centerLeft,
                child: TextButton(
                  key: Key('pattern-end-${p.id}'),
                  onPressed: _c.acting != null ? null : () => _end(p),
                  child: Text(l.exceptionPatternsEnd),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

/// The title of a rule by its id, and the id itself for one that is gone or
/// stands for several.
String ruleNameOf(Sections sections, L l, String id) {
  final own = [
    for (final r
        in sections.securityRules.value?.rules ?? const <SecurityRule>[])
      if (r.id == id) r.title,
  ];
  return ruleText(id, 'title', l.localeName) ??
      (own.isEmpty || own.first.isEmpty ? id : own.first);
}

/// Opens the form and says whether an exception was stored. It reads the
/// members, the rules and the hosts to choose from first.
Future<bool> openPatternForm(
  BuildContext context,
  SessionController session,
  Sections sections, {
  String ruleId = '',
  String item = '',
}) async {
  final (rules, learning) = (sections.securityRules, sections.securityLearning);
  if (!rules.loaded) await rules.refresh();
  if (!learning.loaded) await learning.refresh();
  final (members, _) = await attempt(sections.client.members);
  if (!context.mounted) return false;
  return await Navigator.of(context).push<bool>(
        MaterialPageRoute(
          builder: (_) => PatternFormScreen(
            session: session,
            sections: sections,
            members: members?.members ?? const [],
            ruleId: ruleId,
            item: item,
          ),
        ),
      ) ??
      false;
}

class PatternFormScreen extends StatefulWidget {
  const PatternFormScreen({
    super.key,
    required this.session,
    required this.sections,
    required this.members,
    this.ruleId = '',
    this.item = '',
  });

  final SessionController session;
  final Sections sections;
  final List<Member> members;
  final String ruleId;
  final String item;

  @override
  State<PatternFormScreen> createState() => _PatternFormScreenState();
}

class _PatternFormScreenState extends State<PatternFormScreen>
    with Changes<PatternFormScreen> {
  late final _rule = TextEditingController(text: widget.ruleId);
  late final _item = TextEditingController(text: widget.item);
  final _ruleFocus = FocusNode();
  final _reason = TextEditingController();
  String _host = '';
  late String _owner = widget.session.me?.user?.id ?? '';
  int? _days;
  DateTime? _date;

  Timer? _typing;
  int _asked = 0;
  SecurityPatternPreview? _preview;
  SessionFailure? _previewFailure;

  @override
  void initState() {
    super.initState();
    _look();
  }

  @override
  void dispose() {
    _typing?.cancel();
    _rule.dispose();
    _ruleFocus.dispose();
    _item.dispose();
    _reason.dispose();
    super.dispose();
  }

  Map<String, Object?> get _scope => {
    'rule_id': _rule.text.trim(),
    'host_id': _host,
    'item': _item.text.trim(),
  };

  /// Asks what the pattern would accept, a moment after the last key.
  void _look() {
    _typing?.cancel();
    final turn = ++_asked;
    if (!ruleNamed(_rule.text)) {
      _preview = null;
      return;
    }
    _typing = Timer(const Duration(milliseconds: 400), () async {
      final (found, failed) = await attempt(
        () => widget.sections.client.previewSecurityPattern(_scope),
      );
      if (!mounted || turn != _asked) return;
      setState(() {
        _preview = found;
        _previewFailure = failed;
      });
    });
  }

  void _edited() => setState(_look);

  DateTime? _expiry() {
    final now = DateTime.now();
    final date = _date;
    if (_days != null) return exceptionExpiry(now, _days!);
    return date == null ? null : exceptionExpiryOn(now, date);
  }

  Future<void> _pickDate() async {
    final now = DateTime.now();
    final date = await showDatePicker(
      context: context,
      initialDate: _date ?? now.add(const Duration(days: 7)),
      firstDate: now,
      lastDate: now.add(const Duration(days: maxExceptionDays)),
    );
    if (date == null || !mounted) return;
    setState(() {
      _date = date;
      _days = null;
    });
  }

  Future<void> _save() async {
    final l = L.of(context);
    final messenger = ScaffoldMessenger.of(context);
    final saved = await run(
      () => widget.sections.client.createSecurityPattern({
        ..._scope,
        'reason': _reason.text.trim(),
        'owner_user_id': _owner,
        'expires_at': _expiry()!.toUtc().toIso8601String(),
      }),
    );
    if (saved == null) return;
    messenger.showSnackBar(SnackBar(content: Text(l.setupSaved)));
    if (mounted) Navigator.of(context).pop(true);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final preview = _preview;
    final named = ruleNamed(_rule.text);
    final title = ruleNameOf(widget.sections, l, _rule.text.trim());
    final hosts = hostNames(widget.sections.securityLearning.value);
    final owners = {
      for (final m in widget.members)
        m.userId: m.name.isEmpty ? m.email : '${m.name} (${m.email})',
    };
    final ready =
        named &&
        _reason.text.trim().isNotEmpty &&
        owners.containsKey(_owner) &&
        _expiry() != null;
    return FormPage(
      title: l.exceptionPatternsAdd,
      failure: failure ?? (named ? _previewFailure : null),
      baseUrl: widget.session.baseUrl ?? '',
      children: [
        Text(
          l.exceptionPatternsFormIntro(maxExceptionDays),
          style: mutedText(context),
        ),
        RawAutocomplete<String>(
          textEditingController: _rule,
          focusNode: _ruleFocus,
          optionsBuilder: (v) {
            final q = v.text.trim().toLowerCase();
            return [
              for (final r
                  in widget.sections.securityRules.value?.rules ??
                      const <SecurityRule>[])
                if (r.id != v.text.trim() &&
                    (r.id.contains(q) ||
                        ruleNameOf(
                          widget.sections,
                          l,
                          r.id,
                        ).toLowerCase().contains(q)))
                  r.id,
            ];
          },
          onSelected: (_) => _edited(),
          fieldViewBuilder: (context, controller, focus, _) => LabelledField(
            key: const Key('pattern-rule'),
            controller: controller,
            focusNode: focus,
            label: l.securityRule,
            helper: title == _rule.text.trim()
                ? l.exceptionPatternsRuleHint
                : title,
            plain: true,
            code: true,
            maxLength: 200,
            onChanged: (_) => _edited(),
          ),
          optionsViewBuilder: (context, onSelected, options) => Align(
            alignment: Alignment.topLeft,
            child: Material(
              elevation: 4,
              child: ConstrainedBox(
                constraints: const BoxConstraints(maxHeight: 240),
                child: ListView(
                  padding: EdgeInsets.zero,
                  shrinkWrap: true,
                  children: [
                    for (final id in options)
                      ListTile(
                        dense: true,
                        title: Text(ruleNameOf(widget.sections, l, id)),
                        subtitle: Text(id),
                        onTap: () => onSelected(id),
                      ),
                  ],
                ),
              ),
            ),
          ),
        ),
        ChoiceField<String>(
          key: const Key('pattern-host'),
          label: l.containersHost,
          value: _host,
          options: [
            ('', l.expectedAllHosts),
            for (final h in hosts.entries) (h.key, h.value),
          ],
          onChanged: (v) {
            _host = v;
            _edited();
          },
        ),
        LabelledField(
          key: const Key('pattern-item'),
          controller: _item,
          label: l.exceptionPatternsItem,
          helper: l.exceptionPatternsItemHint,
          hint: '*',
          plain: true,
          code: true,
          maxLength: 1000,
          onChanged: (_) => _edited(),
        ),
        if (named && preview != null)
          NoteBox(
            key: const Key('pattern-preview'),
            text: [
              l.exceptionPatternsPreview(preview.findings),
              for (final t in preview.examples)
                '• ${findingTitle(t, l.localeName)}',
            ].join('\n'),
          ),
        if (named &&
            wideScope(
              ruleId: _rule.text.trim(),
              hostId: _host,
              item: _item.text,
            ))
          NoteBox(
            key: const Key('pattern-wide'),
            warning: true,
            text: l.exceptionPatternsWide,
          ),
        LabelledField(
          key: const Key('pattern-reason'),
          controller: _reason,
          label: l.securityReason,
          maxLength: 2000,
          onChanged: (_) => setState(() {}),
        ),
        ChoiceField<String?>(
          key: const Key('pattern-owner'),
          label: l.securityOwner,
          value: owners.containsKey(_owner) ? _owner : null,
          options: [for (final o in owners.entries) (o.key, o.value)],
          onChanged: (v) => setState(() => _owner = v ?? ''),
        ),
        Wrap(
          spacing: 8,
          children: [
            for (final d in exceptionPresets)
              ChoiceChip(
                key: Key('pattern-days-$d'),
                label: Text(l.securityDays(d)),
                selected: _days == d,
                onSelected: (_) => setState(() {
                  _days = d;
                  _date = null;
                }),
              ),
            ChoiceChip(
              key: const Key('pattern-date'),
              label: Text(
                _date == null
                    ? l.securityPickDate
                    : MaterialLocalizations.of(
                        context,
                      ).formatMediumDate(_date!),
              ),
              selected: _date != null,
              onSelected: (_) => _pickDate(),
            ),
          ],
        ),
        FormButtons(
          actionKey: const Key('pattern-save'),
          action: l.exceptionPatternsSave,
          busy: busy,
          onAction: ready ? _save : null,
          onCancel: () => Navigator.of(context).pop(false),
        ),
      ],
    );
  }
}
