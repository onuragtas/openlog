// Reviews with AI: whether, with which key and how often, and the notes they
// are given (docs/contracts/security-review.md §2 and §6, D-173). Nothing is
// sent before a person has agreed to the text about what is sent; a newer text
// asks again. The key goes in and never comes out.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../security_review.dart';
import '../security_setup.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'form_parts.dart';
import 'security_labels.dart';
import 'security_review_section.dart' show reviewError;
import 'severity.dart';
import 'step_up_sheet.dart';

const _languages = [('en', 'English'), ('tr', 'Türkçe')];

class ReviewSettingsScreen extends StatefulWidget {
  const ReviewSettingsScreen({
    super.key,
    required this.session,
    required this.client,
    required this.controller,
  });

  final SessionController session;
  final OpenlogClient client;

  /// The section's, so that what it says elsewhere follows a change here.
  final SecurityReviewSettingsController controller;

  @override
  State<ReviewSettingsScreen> createState() => _ReviewSettingsScreenState();
}

class _ReviewSettingsScreenState extends State<ReviewSettingsScreen> {
  @override
  void initState() {
    super.initState();
    widget.controller.refresh();
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: widget.controller,
    builder: (context, _) => DetailScreen<SecurityReviewSettings>(
      controller: widget.controller,
      baseUrl: widget.session.baseUrl ?? '',
      title: L.of(context).reviewSettingsTitle,
      builder: (context, s) => [
        Text(
          L.of(context).reviewSettingsDescription,
          style: mutedText(context),
        ),
        const SizedBox(height: 12),
        StepUpNote(session: widget.session),
        _SettingsForm(
          key: ValueKey('${s.apiKeySet}-${s.consentVersion}'),
          session: widget.session,
          client: widget.client,
          settings: s,
          onSaved: widget.controller.refresh,
        ),
      ],
    ),
  );
}

class _SettingsForm extends StatefulWidget {
  const _SettingsForm({
    super.key,
    required this.session,
    required this.client,
    required this.settings,
    required this.onSaved,
  });

  final SessionController session;
  final OpenlogClient client;
  final SecurityReviewSettings settings;
  final Future<void> Function() onSaved;

  @override
  State<_SettingsForm> createState() => _SettingsFormState();
}

class _SettingsFormState extends State<_SettingsForm>
    with Changes<_SettingsForm>, AutomaticKeepAliveClientMixin {
  /// What was typed stays while the page is scrolled.
  @override
  bool get wantKeepAlive => true;

  SecurityReviewSettings get _s => widget.settings;
  late final _agreedBefore = _s.consentVersion >= _s.requiredConsentVersion;
  late bool _enabled = _s.enabled && _agreedBefore;
  late bool _automatic = _s.automatic;
  late bool _questions = _s.questions ?? false;
  late String _model = _s.model;
  late String _language = _s.language;
  late final _limit = TextEditingController(text: '${_s.dailyLimit}');
  final _key = TextEditingController();
  bool _agree = false;
  bool _remove = false;
  bool _saved = false;
  SecurityReviewTest? _test;

  @override
  void dispose() {
    _limit.dispose();
    _key.dispose();
    super.dispose();
  }

  bool get _needsConsent => _enabled && !_agreedBefore;
  bool get _hasKey => (_s.apiKeySet && !_remove) || _key.text.trim().isNotEmpty;

  bool get _ready {
    final limit = int.tryParse(_limit.text.trim()) ?? 0;
    return canStepUp(widget.session) &&
        limit >= 1 &&
        limit <= 500 &&
        !(_enabled && !_hasKey) &&
        !(_needsConsent && !_agree);
  }

  void _change(VoidCallback what) => setState(() {
    what();
    _saved = false;
  });

  Future<void> _save() async {
    final l = L.of(context);
    if (_remove &&
        !await confirmSecurity(
          context,
          title: l.reviewSettingsKeyRemove,
          body: l.reviewSettingsKeyRemoveBody,
          action: l.reviewSettingsSave,
        )) {
      return;
    }
    final key = _key.text.trim();
    final r = await run(
      () => widget.client.updateSecurityReviewSettings({
        'enabled': _enabled,
        'automatic': _automatic,
        'questions': _questions,
        'model': _model,
        'language': _language,
        'daily_limit': int.parse(_limit.text.trim()),
        if (_remove) 'api_key': '' else if (key.isNotEmpty) 'api_key': key,
        if (_needsConsent && _agree)
          'consent_version': _s.requiredConsentVersion,
      }),
    );
    if (r == null) return;
    setState(() {
      _key.clear();
      _remove = false;
      _saved = true;
    });
    await widget.onSaved();
  }

  Future<void> _try() async {
    setState(() => _test = null);
    final r = await run(widget.client.testSecurityReviewSettings);
    if (r != null) setState(() => _test = r.$1);
  }

  @override
  Widget build(BuildContext context) {
    super.build(context);
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = mutedText(context);
    final red = TextStyle(color: theme.colorScheme.error);
    final keyAt = _s.apiKeySetAt;
    final consentAt = _s.consentAt;
    final test = _test;
    Widget toggle(
      String key,
      String title,
      String? hint,
      bool value,
      ValueChanged<bool> set,
    ) => SwitchListTile(
      key: Key(key),
      contentPadding: EdgeInsets.zero,
      title: Text(title),
      subtitle: hint == null ? null : Text(hint),
      value: value,
      onChanged: (v) => _change(() => set(v)),
    );

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        toggle('review-enabled', l.reviewSettingsEnabled, null, _enabled, (v) {
          _enabled = v;
          if (v) _remove = false;
        }),
        if (_needsConsent)
          Container(
            key: const Key('review-consent'),
            margin: const EdgeInsets.symmetric(vertical: 8),
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              border: Border.all(color: theme.colorScheme.error),
              borderRadius: BorderRadius.circular(8),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text(l.reviewConsentTitle, style: theme.textTheme.titleSmall),
                for (final p in [
                  l.reviewConsentWhat,
                  l.reviewConsentQuestions,
                  l.reviewConsentMasking,
                  l.reviewConsentWhere,
                  l.reviewConsentCost,
                  l.reviewConsentOpinion,
                  if (_s.gateway) l.reviewConsentGateway,
                ])
                  Padding(
                    padding: const EdgeInsets.only(top: 6),
                    child: Text('• $p'),
                  ),
                CheckboxListTile(
                  key: const Key('review-agree'),
                  contentPadding: EdgeInsets.zero,
                  controlAffinity: ListTileControlAffinity.leading,
                  title: Text(l.reviewConsentAgree),
                  value: _agree,
                  onChanged: (v) => _change(() => _agree = v ?? false),
                ),
              ],
            ),
          ),
        if (_agreedBefore && consentAt != null)
          Text(
            '${l.reviewConsentGiven(_s.consentEmail)} '
            '${securityMoment(consentAt)}',
            style: muted,
          ),
        toggle(
          'review-automatic',
          l.reviewSettingsAutomatic,
          l.reviewSettingsAutomaticHint,
          _automatic,
          (v) => _automatic = v,
        ),
        if (_s.questions != null)
          toggle(
            'review-questions',
            l.reviewSettingsQuestions,
            l.reviewSettingsQuestionsHint,
            _questions,
            (v) => _questions = v,
          ),
        const SizedBox(height: 12),
        SecretField(
          key: const Key('review-key'),
          controller: _key,
          label: l.reviewSettingsKey,
          helper: l.reviewSettingsKeyHint,
          hint: _s.apiKeySet ? l.reviewSettingsKeyStored : 'sk-ant-…',
          enabled: !_remove && _s.secretsConfigured,
          onChanged: (_) => _change(() {}),
        ),
        if (!_s.secretsConfigured)
          Text(l.reviewSettingsNoSecretsKey, style: red),
        if (_s.apiKeyUnreadable)
          Text(l.reviewSettingsKeyUnreadable, style: red),
        if (_s.apiKeySet) ...[
          const SizedBox(height: 4),
          Text(
            [
              l.reviewSettingsKeySetBy(_s.apiKeySetByEmail),
              if (keyAt != null) securityMoment(keyAt),
            ].join(' '),
            style: muted,
          ),
          CheckboxListTile(
            key: const Key('review-key-remove'),
            contentPadding: EdgeInsets.zero,
            controlAffinity: ListTileControlAffinity.leading,
            title: Text(l.reviewSettingsKeyRemove),
            value: _remove,
            onChanged: (v) => _change(() {
              _remove = v ?? false;
              if (_remove) {
                _enabled = false;
                _key.clear();
              }
            }),
          ),
        ],
        const SizedBox(height: 14),
        ChoiceField<String>(
          label: l.reviewSettingsModel,
          helper: l.reviewSettingsModelHint,
          value: _model,
          options: [for (final m in _s.models) (m.id, m.name)],
          onChanged: (v) => _change(() => _model = v),
        ),
        const SizedBox(height: 14),
        LabelledField(
          key: const Key('review-limit'),
          controller: _limit,
          label: l.reviewSettingsLimit,
          helper: l.reviewSettingsLimitHint(_s.usedToday),
          keyboard: TextInputType.number,
          onChanged: (_) => _change(() {}),
        ),
        const SizedBox(height: 14),
        ChoiceField<String>(
          label: l.reviewSettingsLanguage,
          value: _language,
          options: _languages,
          onChanged: (v) => _change(() => _language = v),
        ),
        ChangeFailure(failure: failure, session: widget.session),
        const SizedBox(height: 16),
        FormButtons(
          actionKey: const Key('review-save'),
          action: l.reviewSettingsSave,
          busy: busy,
          onAction: _ready ? _save : null,
          between: [
            OutlinedButton(
              key: const Key('review-test'),
              onPressed:
                  busy ||
                      !canStepUp(widget.session) ||
                      !_s.apiKeySet ||
                      _remove ||
                      _key.text.isNotEmpty
                  ? null
                  : _try,
              child: Text(l.reviewSettingsTest),
            ),
          ],
        ),
        const SizedBox(height: 8),
        if (_saved) Text(l.reviewSettingsSaved),
        Text(l.reviewSettingsTestHint, style: muted),
        if (test != null)
          Padding(
            key: const Key('review-test-result'),
            padding: const EdgeInsets.only(top: 8),
            child: Text(
              test.ok
                  ? l.reviewSettingsTestOk(
                      test.model,
                      (test.milliseconds / 1000).toStringAsFixed(1),
                    )
                  : [
                      reviewError(l, test.errorCode),
                      if (test.error.isNotEmpty) test.error,
                    ].join(' '),
              style: test.ok ? null : red,
            ),
          ),
      ],
    );
  }
}

String noteScopeLabel(L l, SecurityReviewNoteScope s) => switch (s) {
  SecurityReviewNoteScope.organization => l.reviewNotesScopesOrganization,
  SecurityReviewNoteScope.host => l.reviewNotesScopesHost,
  SecurityReviewNoteScope.rule => l.reviewNotesScopesRule,
  SecurityReviewNoteScope.address => l.reviewNotesScopesAddress,
  SecurityReviewNoteScope.unknown => '?',
};

/// The facts that reviews are given.
class ReviewNotesScreen extends StatefulWidget {
  const ReviewNotesScreen({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final ReviewNotesController controller;

  @override
  State<ReviewNotesScreen> createState() => _ReviewNotesScreenState();
}

class _ReviewNotesScreenState extends State<ReviewNotesScreen>
    with Changes<ReviewNotesScreen> {
  ReviewNotesController get _c => widget.controller;

  @override
  void initState() {
    super.initState();
    _c.refresh();
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  Future<void> _edit([SecurityReviewNote? n]) async {
    final saved = await showModalBottomSheet<bool>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      showDragHandle: true,
      builder: (_) =>
          _NoteSheet(session: widget.session, client: _c.client, note: n),
    );
    if ((saved ?? false) && mounted) await _c.refresh();
  }

  Future<void> _delete(SecurityReviewNote n) async {
    final l = L.of(context);
    if (!await confirmSecurity(
      context,
      title: l.reviewNotesConfirmDelete,
      body: n.text,
      action: l.reviewNotesDelete,
    )) {
      return;
    }
    await run(() => _c.client.deleteSecurityReviewNote(n.id));
    if (mounted) await _c.refresh();
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) {
      final l = L.of(context);
      final can = canStepUp(widget.session);
      return DetailScreen<List<SecurityReviewNote>>(
        controller: _c,
        baseUrl: widget.session.baseUrl ?? '',
        title: l.reviewNotesTitle,
        builder: (context, notes) => [
          Text(l.reviewNotesDescription, style: mutedText(context)),
          const SizedBox(height: 12),
          StepUpNote(session: widget.session),
          ChangeFailure(failure: failure, session: widget.session),
          if (notes.isEmpty) Text(l.reviewNotesEmpty),
          for (final n in notes)
            Card(
              key: Key('note-${n.id}'),
              margin: const EdgeInsets.symmetric(vertical: 5),
              child: Padding(
                padding: const EdgeInsets.fromLTRB(14, 12, 14, 6),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    SelectableText(n.text),
                    const SizedBox(height: 6),
                    Wrap(
                      spacing: 6,
                      runSpacing: 4,
                      children: [
                        Tag(
                          label: [
                            noteScopeLabel(l, n.scope),
                            if (n.hostName.isNotEmpty)
                              n.hostName
                            else if (n.scopeValue.isNotEmpty)
                              n.scopeValue,
                          ].join(': '),
                        ),
                        if (n.suggested) Tag(label: l.reviewNotesSuggested),
                      ],
                    ),
                    Text(
                      '${n.createdByEmail} ${securityMoment(n.updatedAt)}',
                      style: mutedText(context),
                    ),
                    if (can)
                      Wrap(
                        children: [
                          TextButton(
                            key: Key('note-edit-${n.id}'),
                            onPressed: busy ? null : () => _edit(n),
                            child: Text(l.reviewNotesEdit),
                          ),
                          TextButton(
                            key: Key('note-delete-${n.id}'),
                            onPressed: busy ? null : () => _delete(n),
                            child: Text(l.reviewNotesDelete),
                          ),
                        ],
                      ),
                  ],
                ),
              ),
            ),
          if (can) ...[
            const SizedBox(height: 12),
            OutlinedButton(
              key: const Key('note-add'),
              onPressed: busy ? null : _edit,
              child: Text(l.reviewNotesAdd),
            ),
          ],
        ],
      );
    },
  );
}

class _NoteSheet extends StatefulWidget {
  const _NoteSheet({required this.session, required this.client, this.note});

  final SessionController session;
  final OpenlogClient client;
  final SecurityReviewNote? note;

  @override
  State<_NoteSheet> createState() => _NoteSheetState();
}

class _NoteSheetState extends State<_NoteSheet> with Changes<_NoteSheet> {
  late final _text = TextEditingController(text: widget.note?.text);
  late final _value = TextEditingController(text: widget.note?.scopeValue);
  late SecurityReviewNoteScope _scope =
      widget.note?.scope ?? SecurityReviewNoteScope.organization;

  bool get _everywhere => _scope == SecurityReviewNoteScope.organization;

  @override
  void dispose() {
    _text.dispose();
    _value.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final n = widget.note;
    final value = _everywhere ? '' : _value.text.trim();
    final text = _text.text.trim();
    final r = await run<void>(
      () => n == null
          ? widget.client.addSecurityReviewNote(
              scope: _scope.wire,
              scopeValue: value,
              text: text,
            )
          : widget.client.updateSecurityReviewNote(n.id, {
              'scope': _scope.wire,
              'scope_value': value,
              'text': text,
              'suggested': n.suggested,
            }),
    );
    if (r != null && mounted) Navigator.of(context).pop(true);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    return SheetBody(
      children: [
        LabelledField(
          key: const Key('note-text'),
          controller: _text,
          label: l.reviewNotesText,
          helper: l.reviewNotesTextHint,
          lines: 2,
          maxLength: 1000,
          onChanged: (_) => setState(() {}),
        ),
        const SizedBox(height: 14),
        ChoiceField<SecurityReviewNoteScope>(
          label: l.reviewNotesScope,
          value: _scope,
          options: [
            for (final s in SecurityReviewNoteScope.values)
              if (s != SecurityReviewNoteScope.unknown)
                (s, noteScopeLabel(l, s)),
          ],
          onChanged: (s) => setState(() {
            _scope = s;
            _value.text = s == widget.note?.scope
                ? widget.note!.scopeValue
                : '';
          }),
        ),
        if (!_everywhere) ...[
          const SizedBox(height: 14),
          LabelledField(
            key: const Key('note-value'),
            controller: _value,
            label: switch (_scope) {
              SecurityReviewNoteScope.host => l.reviewNotesValuesHost,
              SecurityReviewNoteScope.rule => l.reviewNotesValuesRule,
              _ => l.reviewNotesValuesAddress,
            },
            hint: switch (_scope) {
              SecurityReviewNoteScope.host => 'host.id',
              SecurityReviewNoteScope.rule => 'openlog.ssh-login-new-source',
              _ => '192.0.2.0/28',
            },
            plain: true,
            maxLength: 512,
            onChanged: (_) => setState(() {}),
          ),
        ],
        ChangeFailure(failure: failure, session: widget.session),
        const SizedBox(height: 16),
        FormButtons(
          actionKey: const Key('note-save'),
          action: l.reviewNotesSave,
          busy: busy,
          onAction:
              _text.text.trim().isEmpty ||
                  (!_everywhere && _value.text.trim().isEmpty)
              ? null
              : _save,
          onCancel: () => Navigator.of(context).pop(false),
        ),
      ],
    );
  }
}
