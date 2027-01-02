// The source maps the server keeps to un-minify browser stacks.
//
// A map usually comes from the build machine. One that was missed can be
// picked from the phone's files here.
import 'package:file_selector/file_selector.dart';
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../keys.dart';
import '../roles.dart';
import '../session.dart';
import '../usage.dart' show formatBytes;
import 'form_parts.dart';
import 'keys_tabs.dart';
import 'list_scaffold.dart';
import 'step_up_sheet.dart';

class SourceMapsTab extends StatelessWidget {
  const SourceMapsTab({
    super.key,
    required this.session,
    required this.controller,
    this.pickFile = openFile,
  });

  final SessionController session;
  final SourceMapsController controller;

  /// The system's own file dialog; a test hands its own file.
  final Future<XFile?> Function() pickFile;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final manage = can(session.me?.role, 'source_maps.manage');

    return KeysTab<SourceMap>(
      session: session,
      controller: controller,
      emptyText: '${l.sourceMapsEmpty}\n${l.sourceMapsEmptyHint}',
      rows: (context, maps) => [
        Padding(
          padding: const EdgeInsets.only(bottom: 6),
          child: Text(
            l.sourceMapsNote,
            style: Theme.of(context).textTheme.bodySmall?.copyWith(
              color: Theme.of(context).colorScheme.onSurfaceVariant,
            ),
          ),
        ),
        for (final m in maps)
          KeyRow(
            key: Key('source-map-${m.id}'),
            name: m.script,
            prefix: m.app,
            subtitle: [
              l.sourceMapsSize(_kb(m.sizeBytes)),
              relativeTimeOf(l, m.updatedAt),
              if (m.createdByEmail.isNotEmpty) l.sourceMapsBy(m.createdByEmail),
            ].join(' · '),
            revokedAt: null,
            busy: controller.busy == m.id,
            onRevoke: !manage
                ? null
                : () async {
                    if (await confirmRevoke(
                      context,
                      m.script,
                      l.sourceMapsDeleteBody,
                    )) {
                      await controller.remove(m.id);
                    }
                  },
          ),
      ],
      form: !manage
          ? null
          : canStepUp(session)
          ? _Upload(
              session: session,
              controller: controller,
              pickFile: pickFile,
            )
          : StepUpNote(session: session),
    );
  }

  /// Kilobytes, because a source map is never small enough for bytes to
  /// mean anything and rarely large enough for megabytes.
  String _kb(int bytes) => '${(bytes / 1024).round()}';
}

/// What the server takes.
const maxSourceMap = 32 * 1024 * 1024;

/// The script a map belongs to: the name without a path and without the ".map"
/// that a bundler adds.
String scriptOfMap(String fileName) {
  final name = fileName
      .split(RegExp('[?#]'))
      .first
      .split(RegExp(r'[/\\]'))
      .last;
  return name.endsWith('.map') ? name.substring(0, name.length - 4) : name;
}

class _Upload extends StatefulWidget {
  const _Upload({
    required this.session,
    required this.controller,
    required this.pickFile,
  });

  final SessionController session;
  final SourceMapsController controller;
  final Future<XFile?> Function() pickFile;

  @override
  State<_Upload> createState() => _UploadState();
}

class _UploadState extends State<_Upload> with Changes<_Upload> {
  final _app = TextEditingController();
  XFile? _file;
  bool _tooLarge = false;

  @override
  void dispose() {
    _app.dispose();
    super.dispose();
  }

  Future<void> _pick() async {
    final file = await widget.pickFile();
    if (file == null) return;
    final size = await file.length();
    if (!mounted) return;
    setState(() {
      _file = file;
      _tooLarge = size > maxSourceMap;
    });
  }

  Future<void> _send(XFile file) async {
    final done = await run(
      () async => widget.controller.client.uploadSourceMap(
        app: _app.text.trim(),
        script: scriptOfMap(file.name),
        file: await file.readAsBytes(),
      ),
    );
    if (done == null) return;
    setState(() => _file = null);
    await widget.controller.load();
  }

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final file = _file;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(l.sourceMapsDescription, style: mutedText(context)),
        const SizedBox(height: 12),
        LabelledField(
          key: const Key('source-map-app'),
          controller: _app,
          label: l.sourceMapsApplication,
          hint: 'shop-web',
          maxLength: 512,
          plain: true,
          onChanged: (_) => setState(() {}),
        ),
        const SizedBox(height: 12),
        Wrap(
          spacing: 8,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            OutlinedButton(
              key: const Key('source-map-pick'),
              onPressed: busy ? null : _pick,
              child: Text(l.sourceMapsPick),
            ),
            Text(file?.name ?? l.sourceMapsNoFile),
          ],
        ),
        Text(
          _tooLarge && file != null
              ? l.sourceMapsTooLarge(formatBytes(maxSourceMap))
              : file == null
              ? l.sourceMapsHint
              : l.sourceMapsWillStoreAs(scriptOfMap(file.name)),
          key: const Key('source-map-about'),
          style: _tooLarge && file != null
              ? TextStyle(color: Theme.of(context).colorScheme.error)
              : mutedText(context),
        ),
        const SizedBox(height: 12),
        FormButtons(
          actionKey: const Key('source-map-upload'),
          action: l.sourceMapsUpload,
          busy: busy,
          onAction: file == null || _tooLarge || _app.text.trim().isEmpty
              ? null
              : () => _send(file),
        ),
        ChangeFailure(failure: failure, session: widget.session),
      ],
    );
  }
}
