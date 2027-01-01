// The Program origin tab: does what runs on the hosts come from the CI? Paths,
// services and images are chosen on the hosts, where an attacker may be, so
// they are only shown as text.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../roles.dart';
import '../security_origin.dart';
import '../session.dart';
import 'detail_scaffold.dart';
import 'failure_text.dart';
import 'list_scaffold.dart';
import 'security_labels.dart';
import 'security_section.dart';
import 'severity.dart';

(String, SeverityLevel) originVerdictLabel(L l, String verdict) =>
    switch (verdict) {
      'changed' => (l.originVerdictChanged, SeverityLevel.critical),
      'unknown' => (l.originVerdictUnknown, SeverityLevel.critical),
      'waiting' => (l.originVerdictWaiting, SeverityLevel.warning),
      'unchecked' => (l.originVerdictUnchecked, SeverityLevel.unknown),
      'match' => (l.originVerdictMatch, SeverityLevel.good),
      'outside' => (l.originVerdictOutside, SeverityLevel.unknown),
      '' => (l.originNotCompared, SeverityLevel.unknown),
      _ => (verdict, SeverityLevel.unknown),
    };

/// Where it is from, or why that is not known; empty when there is nothing to
/// say.
String originFrom(L l, SecurityOriginProgram p) {
  if (p.build case final b?) {
    return b.accepted
        ? l.originAcceptedBy(b.sentBy, b.note)
        : '${l.originFrom}: ${buildLabel(b)}';
  }
  if (p.skipped.isNotEmpty) {
    return switch (p.skipped) {
      'interpreter' => l.originSkippedInterpreter,
      'too_large' => l.originSkippedTooLarge,
      'unreadable' => l.originSkippedUnreadable,
      'no_digest' => l.originSkippedNoDigest,
      _ => p.skipped,
    };
  }
  final before = p.previousBuild;
  return p.verdict == 'changed' && before != null
      ? l.originBefore(buildLabel(before))
      : '';
}

/// One program or image. The host is named where the list is of all of them.
class OriginProgramCard extends StatelessWidget {
  const OriginProgramCard({
    super.key,
    required this.program,
    this.host = false,
  });

  final SecurityOriginProgram program;
  final bool host;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final p = program;
    final (label, level) = originVerdictLabel(l, p.verdict);
    final from = originFrom(l, p);
    return Card(
      key: Key('origin-${p.hostId}-${p.name}-${p.hash}'),
      margin: const EdgeInsets.symmetric(vertical: 5),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              p.reference.isEmpty ? p.name : p.reference,
              style: theme.textTheme.titleSmall,
            ),
            const SizedBox(height: 4),
            Align(
              alignment: Alignment.centerLeft,
              child: Tag(label: label, level: level),
            ),
            const SizedBox(height: 4),
            if (from.isNotEmpty) Text(from),
            Text(
              [
                if (host) p.hostName.isEmpty ? p.hostId : p.hostName,
                if (p.usedBy.isNotEmpty)
                  '${l.originUsedBy}: ${p.usedBy.join(', ')}',
                '${l.originSince}: ${relativeTimeOf(l, p.since)}',
                if (p.hash.isNotEmpty)
                  p.hash.substring(0, p.hash.length < 12 ? p.hash.length : 12),
              ].join(' · '),
              style: muted,
            ),
          ],
        ),
      ),
    );
  }
}

class SecurityOriginBody extends SecurityTabBody {
  const SecurityOriginBody({
    super.key,
    required super.session,
    required super.sections,
    required super.active,
  });

  @override
  State<SecurityOriginBody> createState() => _SecurityOriginBodyState();
}

class _SecurityOriginBodyState extends SecurityTabState<SecurityOriginBody> {
  final _search = TextEditingController();
  final _reason = TextEditingController();

  SecurityOriginController get _c => widget.sections.securityOrigin;
  bool get _mayWrite => can(widget.session.me?.role, 'security.write');

  @override
  void loadIfNeeded() {
    if (!_c.loaded && !_c.loadingFirst) _c.refresh();
  }

  @override
  void dispose() {
    _search.dispose();
    _reason.dispose();
    super.dispose();
  }

  Future<void> _accept(int count) async {
    final l = L.of(context);
    final sure = await confirmSecurity(
      context,
      title: l.originAcceptAction(count),
      body: l.originAcceptHint,
      action: l.originAcceptConfirm,
    );
    if (sure && await _c.accept(_reason.text) && mounted) _reason.clear();
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _c,
    builder: (context, _) => DetailBody<SecurityOrigin>(
      controller: _c,
      baseUrl: widget.session.baseUrl ?? '',
      builder: _content,
    ),
  );

  Widget _note(BuildContext context, String text) => Padding(
    padding: const EdgeInsets.only(top: 8),
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const Icon(Icons.info_outline, size: 18),
        const SizedBox(width: 8),
        Expanded(child: Text(text)),
      ],
    ),
  );

  List<Widget> _content(BuildContext context, SecurityOrigin v) {
    final l = L.of(context);
    final muted = Theme.of(context).textTheme.bodySmall?.copyWith(
      color: Theme.of(context).colorScheme.onSurfaceVariant,
    );
    final wrong = wrongCount(v.verdicts);
    final open = wrong + (v.verdicts['waiting'] ?? 0);
    final preview = v.state == SecurityOriginState.preview;
    final programs = _c.programs;
    return [
      Text(l.originIntro, style: muted),
      const SizedBox(height: 10),
      Wrap(
        spacing: 8,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          Tag(
            label: originStateLabel(l, v.state.wire),
            level: switch (v.state) {
              SecurityOriginState.on => SeverityLevel.good,
              SecurityOriginState.preview => SeverityLevel.warning,
              _ => SeverityLevel.unknown,
            },
          ),
          if (preview && wrong > 0) Text(l.originWouldReport(wrong)),
        ],
      ),
      KeyValue(name: l.originHosts, value: '${v.hosts}'),
      KeyValue(name: l.originBuildCount, value: '${v.builds}'),
      KeyValue(
        name: l.originLastBuild,
        value: v.lastBuildAt == null ? '–' : relativeTimeOf(l, v.lastBuildAt!),
      ),
      if (v.buildsSilent) _note(context, l.originBuildsSilent),
      if (v.silentHosts > 0) _note(context, l.originSilentHosts(v.silentHosts)),
      if (v.state != SecurityOriginState.off && v.builds == 0)
        _note(context, l.originNoBuilds),
      if (_mayWrite)
        Padding(
          padding: const EdgeInsets.only(top: 10),
          child: OutlinedButton(
            key: const Key('origin-settings'),
            onPressed: _c.busy
                ? null
                : () {
                    _c.clearFailure();
                    Navigator.of(context).push(
                      MaterialPageRoute<void>(
                        builder: (_) => OriginSettingsScreen(
                          session: widget.session,
                          controller: _c,
                        ),
                      ),
                    );
                  },
            child: Text(l.originSettingsOpen),
          ),
        ),
      if (_mayWrite && preview && open > 0)
        DetailSection(
          title: l.originAcceptReason,
          children: [
            Text(l.originAcceptHint, style: muted),
            const SizedBox(height: 8),
            TextField(
              key: const Key('origin-reason'),
              controller: _reason,
              maxLength: 500,
              onChanged: (_) => setState(() {}),
              decoration: InputDecoration(
                hintText: l.originAcceptPlaceholder,
                hintMaxLines: 2,
                counterText: '',
                border: const OutlineInputBorder(),
              ),
            ),
            TextButton(
              key: const Key('origin-accept'),
              onPressed: _reason.text.trim().isEmpty || _c.busy
                  ? null
                  : () => _accept(open),
              child: Text(l.originAcceptAction(open)),
            ),
          ],
        ),
      if (_c.accepted case final n?) Text(l.originAcceptDone(n)),
      DetailSection(
        title: l.originPrograms,
        children: [
          Text(l.originProgramsHint, style: muted),
          const SizedBox(height: 8),
          SearchField(
            fieldKey: const Key('origin-search'),
            controller: _search,
            hint: l.originSearchPlaceholder,
            onSubmitted: (q) {
              programs.query = q;
              programs.refresh();
            },
          ),
          const SizedBox(height: 6),
          Wrap(
            spacing: 8,
            children: [
              for (final k in ['', ...originVerdicts])
                ChoiceChip(
                  key: Key('origin-verdict-${k.isEmpty ? 'all' : k}'),
                  label: Text(
                    k.isEmpty
                        ? l.securityAll
                        : '${originVerdictLabel(l, k).$1} (${v.verdicts[k] ?? 0})',
                  ),
                  selected: programs.verdict == k,
                  onSelected: (_) {
                    programs.verdict = k;
                    programs.refresh();
                  },
                ),
            ],
          ),
          FailureBanner(
            failure: programs.failure,
            baseUrl: widget.session.baseUrl ?? '',
          ),
          if (programs.loaded && programs.items.isEmpty)
            Text(v.hosts == 0 ? l.originNoHosts : l.originNoPrograms),
          for (final p in programs.items)
            OriginProgramCard(program: p, host: true),
          if (programs.hasMore)
            Center(
              child: TextButton(
                key: const Key('origin-more'),
                onPressed: programs.loadingMore ? null : programs.loadMore,
                child: Text(l.outboundShowMore),
              ),
            ),
          Text(l.originScope, style: muted),
        ],
      ),
      DetailSection(
        title: l.originBuilds,
        children: [
          Text(
            _c.builds.isEmpty ? l.originNoBuilds : l.originBuildsHint,
            style: muted,
          ),
          for (final b in _c.builds)
            ListTile(
              contentPadding: EdgeInsets.zero,
              dense: true,
              title: Text(
                b.accepted
                    ? l.originAcceptedBy(b.sentBy, b.note)
                    : buildLabel(b),
              ),
              subtitle: Text(
                '${l.originArtifacts(b.artifacts ?? 0)} · '
                '${relativeTimeOf(l, b.receivedAt)}',
              ),
            ),
          Text(l.originStepHint, style: muted),
          TextButton(
            key: const Key('origin-guide'),
            onPressed: () => openInBrowser(originDocsUri(l.localeName)),
            child: Text(l.originGuide),
          ),
        ],
      ),
    ];
  }
}

String originStateLabel(L l, String state) => switch (state) {
  'off' => l.originStateOff,
  'preview' => l.originStatePreview,
  'on' => l.originStateOn,
  _ => state,
};

/// What has to come from the CI, and whether findings are opened.
class OriginSettingsScreen extends StatefulWidget {
  const OriginSettingsScreen({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final SecurityOriginController controller;

  @override
  State<OriginSettingsScreen> createState() => _OriginSettingsScreenState();
}

class _OriginSettingsScreenState extends State<OriginSettingsScreen> {
  late final _now = widget.controller.value!;
  late final _paths = TextEditingController(text: _now.paths.join('\n'));
  late final _images = TextEditingController(
    text: _now.imagePrefixes.join('\n'),
  );
  late String _state = _now.state.wire;

  @override
  void dispose() {
    _paths.dispose();
    _images.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final l = L.of(context);
    final navigator = Navigator.of(context);
    // Switching findings on opens all of these at once, so their number is
    // said first.
    final opens = _state == 'on' && _now.state != SecurityOriginState.on
        ? wrongCount(_now.verdicts)
        : 0;
    if (opens > 0 &&
        !await confirmSecurity(
          context,
          title: l.originStateOn,
          body: l.originOpens(opens),
          action: l.originFormConfirm,
        )) {
      return;
    }
    final done = await widget.controller.save(
      state: _state,
      paths: _paths.text,
      images: _images.text,
    );
    if (done && mounted) navigator.pop();
  }

  Widget _field(
    String key,
    TextEditingController controller,
    String label,
    String hint,
    String example,
  ) => Padding(
    padding: const EdgeInsets.only(bottom: 14),
    child: TextField(
      key: Key(key),
      controller: controller,
      autocorrect: false,
      minLines: 2,
      maxLines: 6,
      decoration: InputDecoration(
        labelText: label,
        helperText: hint,
        helperMaxLines: 3,
        hintText: example,
        border: const OutlineInputBorder(),
      ),
    ),
  );

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final c = widget.controller;
    return Scaffold(
      appBar: AppBar(title: Text(l.originFormTitle)),
      body: ListenableBuilder(
        listenable: c,
        builder: (context, _) => ListView(
          padding: const EdgeInsets.all(16),
          children: [
            _field(
              'origin-paths',
              _paths,
              l.originFormPaths,
              l.originFormPathsHint,
              '/opt/*/*',
            ),
            _field(
              'origin-images',
              _images,
              l.originFormImages,
              l.originFormImagesHint,
              'registry.example.com/shop/',
            ),
            Text(l.originFormState),
            RadioGroup<String>(
              groupValue: _state,
              onChanged: (v) => setState(() => _state = v ?? _state),
              child: Column(
                children: [
                  for (final (value, hint) in [
                    ('off', l.originHintOff),
                    ('preview', l.originHintPreview),
                    ('on', l.originHintOn),
                  ])
                    RadioListTile<String>(
                      key: Key('origin-state-$value'),
                      contentPadding: EdgeInsets.zero,
                      value: value,
                      title: Text(originStateLabel(l, value)),
                      subtitle: Text(hint),
                    ),
                ],
              ),
            ),
            FailureBanner(
              failure: c.failure,
              baseUrl: widget.session.baseUrl ?? '',
            ),
            FilledButton(
              key: const Key('origin-save'),
              onPressed: c.busy ? null : _save,
              child: Text(l.securitySave),
            ),
          ],
        ),
      ),
    );
  }
}
