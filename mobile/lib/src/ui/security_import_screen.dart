// Taking over what another tool knew: exceptions, what is expected, and notes,
// from one JSON file (docs/contracts/security-operations.md §14, D-185). The
// first step only says what would happen.
import 'dart:convert';

import 'package:file_selector/file_selector.dart';
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../security_operations.dart';
import '../session.dart';
import 'form_parts.dart';
import 'security_operations_labels.dart';

/// What the server takes in one request.
const _maxFile = 2 << 20;

class SecurityImportScreen extends StatefulWidget {
  const SecurityImportScreen({
    super.key,
    required this.session,
    required this.client,
    this.pickFile = openFile,
  });

  final SessionController session;
  final OpenlogClient client;

  /// The system's own file dialog; a test hands its own file.
  final Future<XFile?> Function() pickFile;

  @override
  State<SecurityImportScreen> createState() => _SecurityImportScreenState();
}

class _SecurityImportScreenState extends State<SecurityImportScreen>
    with Changes<SecurityImportScreen> {
  final _text = TextEditingController();

  /// What would become of the text of now, null when nobody has asked yet.
  SecurityImportReport? _report;

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  bool get _ready {
    final r = _report;
    return r != null && !r.saved && importCounts(r.added).isNotEmpty;
  }

  Future<void> _file() async {
    final messenger = ScaffoldMessenger.of(context);
    final tooLarge = L.of(context).expectedImportTooLarge;
    final file = await widget.pickFile();
    if (file == null) return;
    if (await file.length() > _maxFile) {
      messenger.showSnackBar(SnackBar(content: Text(tooLarge)));
      return;
    }
    final text = utf8.decode(await file.readAsBytes(), allowMalformed: true);
    if (!mounted) return;
    setState(() {
      _text.text = text;
      _report = null;
    });
  }

  Future<void> _send(Map<String, Object?> file) async {
    final r = await run(
      () => widget.client.importSecurity(file, dryRun: !_ready),
    );
    if (r != null) setState(() => _report = r.$1);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final (file, problem) = parseImport(_text.text);
    final r = _report;
    final counts = r == null ? const <(String, int)>[] : importCounts(r.added);
    return FormPage(
      title: l.securityImportTitle,
      failure: failure,
      baseUrl: widget.session.baseUrl ?? '',
      children: [
        Text(l.securityImportHint, style: mutedText(context)),
        Align(
          alignment: Alignment.centerLeft,
          child: TextButton.icon(
            key: const Key('security-import-file'),
            onPressed: busy ? null : _file,
            icon: const Icon(Icons.upload_file_outlined, size: 18),
            label: Text(l.securityImportFile),
          ),
        ),
        LabelledField(
          key: const Key('security-import-text'),
          controller: _text,
          label: l.securityImportText,
          hint: '{"format": "$importFormat", "version": 1, …}',
          error: switch (problem) {
            ImportProblem.notJson => l.securityImportProblemsNotJson,
            ImportProblem.otherFormat => l.securityImportProblemsOtherFormat,
            _ => null,
          },
          plain: true,
          code: true,
          lines: 6,
          onChanged: (_) => setState(() => _report = null),
        ),
        if (r != null)
          NoteBox(
            key: const Key('security-import-report'),
            text: [
              if (counts.isEmpty)
                l.securityImportNothing
              else
                r.saved ? l.securityImportSaved : l.securityImportPreview,
              for (final (list, n) in counts)
                '• ${importListName(l, list)}: $n',
              if (r.acceptedFindings > 0)
                r.saved
                    ? l.securityImportAccepted(r.acceptedFindings)
                    : l.securityImportWouldAccept(r.acceptedFindings),
            ].join('\n'),
          ),
        if (r != null && r.problems.isNotEmpty)
          NoteBox(
            key: const Key('security-import-problems'),
            warning: true,
            text: [
              l.securityImportWrong(r.problems.length),
              for (final p in r.problems)
                '• ${l.securityImportEntry(importListName(l, p.list), p.index + 1)}: ${p.problem}',
            ].join('\n'),
          ),
        FormButtons(
          actionKey: const Key('security-import-send'),
          action: _ready ? l.securityImportSave : l.securityImportCheck,
          busy: busy,
          onAction: file == null || (r?.saved ?? false)
              ? null
              : () => _send(file),
          onCancel: () => Navigator.of(context).pop(),
        ),
      ],
    );
  }
}
