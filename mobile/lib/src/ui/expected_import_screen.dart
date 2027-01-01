// Adding expected logins from lines of user, network and host
// (docs/contracts/security.md §4.1, D-183). The server says what it understood
// first; only then can it be stored, and what was changed since is looked at
// again.
import 'dart:convert';

import 'package:file_selector/file_selector.dart';
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/client.dart';
import '../api/schema.g.dart';
import '../security_learning.dart';
import '../session.dart';
import 'form_parts.dart';
import 'theme.dart';

/// What the server takes in one request.
const maxImportText = 262144;

class ExpectedImportScreen extends StatefulWidget {
  const ExpectedImportScreen({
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
  State<ExpectedImportScreen> createState() => _ExpectedImportScreenState();
}

class _ExpectedImportScreenState extends State<ExpectedImportScreen>
    with Changes<ExpectedImportScreen> {
  final _text = TextEditingController();
  final _reason = TextEditingController();
  DateTime? _date;

  /// What the lines of now mean, null when nobody has asked yet.
  SecurityExpectedImport? _seen;

  @override
  void dispose() {
    _text.dispose();
    _reason.dispose();
    super.dispose();
  }

  bool get _understood {
    final s = _seen;
    return s != null && s.errors.isEmpty && s.entries.isNotEmpty;
  }

  Future<void> _pickDate() async {
    final now = DateTime.now();
    final date = await showDatePicker(
      context: context,
      initialDate: _date ?? now.add(const Duration(days: 30)),
      firstDate: now,
      lastDate: now.add(const Duration(days: 3650)),
    );
    if (date != null && mounted) setState(() => _date = date);
  }

  Future<void> _file() async {
    final messenger = ScaffoldMessenger.of(context);
    final tooLarge = L.of(context).expectedImportTooLarge;
    final file = await widget.pickFile();
    if (file == null) return;
    if (await file.length() > maxImportText) {
      messenger.showSnackBar(SnackBar(content: Text(tooLarge)));
      return;
    }
    final text = utf8.decode(await file.readAsBytes(), allowMalformed: true);
    if (!mounted) return;
    setState(() {
      _text.text = text;
      _seen = null;
    });
  }

  Future<void> _send() async {
    final l = L.of(context);
    final messenger = ScaffoldMessenger.of(context);
    final date = _date;
    final r = await run(
      () => widget.client.importSecurityExpected(
        text: _text.text,
        reason: _reason.text.trim(),
        dryRun: !_understood,
        // Through the whole of that day, as on the web.
        expiresAt: date == null
            ? null
            : DateTime(date.year, date.month, date.day, 23, 59, 59),
      ),
    );
    if (r == null) return;
    if (!r.$1.saved) {
      setState(() => _seen = r.$1);
      return;
    }
    messenger.showSnackBar(SnackBar(content: Text(l.setupSaved)));
    if (mounted) Navigator.of(context).pop(true);
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final seen = _seen;
    return FormPage(
      title: l.expectedImport,
      failure: failure,
      baseUrl: widget.session.baseUrl ?? '',
      children: [
        LabelledField(
          key: const Key('import-text'),
          controller: _text,
          label: l.expectedImportLines,
          helper: l.expectedImportLinesHint,
          hint: 'ada, 192.0.2.0/24, web-1\ndeploy, 198.51.100.7, *',
          plain: true,
          code: true,
          lines: 6,
          maxLength: maxImportText,
          onChanged: (_) => setState(() => _seen = null),
        ),
        Align(
          alignment: Alignment.centerLeft,
          child: TextButton.icon(
            key: const Key('import-file'),
            onPressed: busy ? null : _file,
            icon: const Icon(Icons.upload_file_outlined, size: 18),
            label: Text(l.expectedImportFile),
          ),
        ),
        LabelledField(
          key: const Key('import-reason'),
          controller: _reason,
          label: l.securityReason,
          maxLength: 1000,
          onChanged: (_) => setState(() {}),
        ),
        Wrap(
          spacing: 8,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            Text('${l.expectedUntil}:'),
            ChoiceChip(
              key: const Key('import-no-end'),
              label: Text(l.expectedNoEnd),
              selected: _date == null,
              onSelected: (_) => setState(() => _date = null),
            ),
            ChoiceChip(
              key: const Key('import-date'),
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
        if (seen != null && seen.errors.isNotEmpty)
          NoteBox(
            key: const Key('import-errors'),
            warning: true,
            text: [
              l.expectedImportErrors(seen.errors.length),
              for (final e in seen.errors)
                '${l.expectedImportLine('${e.line}')}: ${e.message}',
            ].join('\n'),
          ),
        if (seen != null && seen.errors.isEmpty && seen.entries.isEmpty)
          Text(l.expectedImportEmpty),
        if (_understood)
          Column(
            key: const Key('import-preview'),
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(l.expectedImportPreview(seen!.entries.length)),
              const SizedBox(height: 4),
              // Up to 2000 lines: a list of its own that draws what it shows.
              ConstrainedBox(
                constraints: const BoxConstraints(maxHeight: 240),
                child: ListView.builder(
                  shrinkWrap: true,
                  itemCount: seen.entries.length,
                  itemBuilder: (_, i) {
                    final e = seen.entries[i];
                    final host = (e.hostName ?? '').isNotEmpty
                        ? e.hostName!
                        : (e.hostId ?? '');
                    return Text(
                      '${expectedText(kind: 'ssh_login', user: e.user ?? '', network: e.network ?? '')}'
                      ' · ${host.isEmpty ? '*' : host}',
                      style: mono(theme.textTheme.bodySmall),
                    );
                  },
                ),
              ),
            ],
          ),
        FormButtons(
          actionKey: const Key('import-send'),
          action: _understood ? l.expectedImportSave : l.expectedImportCheck,
          busy: busy,
          onAction: _text.text.trim().isEmpty || _reason.text.trim().isEmpty
              ? null
              : _send,
          onCancel: () => Navigator.of(context).pop(false),
        ),
      ],
    );
  }
}
