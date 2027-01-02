// Encryption of the backups (D-188): the public keys they are encrypted for. A
// new private key is on the screen once, and encryption goes on only after the
// person showed that they have it, because a backup nobody has the key of is
// lost.
import 'dart:convert';

import 'package:file_selector/file_selector.dart';
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../files.dart';
import '../installation.dart';
import '../session.dart';
import 'admin_edit_page.dart';
import 'form_parts.dart';
import 'theme.dart';

/// A key file is a few lines; anything larger is another file.
const _maxKeyFile = 64 * 1024;

class BackupEncryptionScreen extends StatefulWidget {
  const BackupEncryptionScreen({
    super.key,
    required this.session,
    required this.controller,
    this.pickFile = openFile,
    this.save = saveFile,
  });

  final SessionController session;
  final InstallationController controller;

  /// The system's own dialogs; a test hands its own.
  final Future<XFile?> Function() pickFile;
  final SaveFile save;

  @override
  State<BackupEncryptionScreen> createState() => _BackupEncryptionScreenState();
}

class _BackupEncryptionScreenState extends State<BackupEncryptionScreen>
    with Changes<BackupEncryptionScreen> {
  InstallationBackupKey? _key;
  final _entered = TextEditingController();

  /// The saved file was picked, and the key is in it.
  bool _fromFile = false;
  bool _wrongFile = false;
  bool _ownOpen = false;
  final _own = TextEditingController();

  @override
  void dispose() {
    _entered.dispose();
    _own.dispose();
    super.dispose();
  }

  void _reset() {
    _key = null;
    _entered.clear();
    _fromFile = _wrongFile = _ownOpen = false;
    _own.clear();
  }

  Future<void> _save(List<String> recipients) async {
    final saved = L.of(context).srvSaved;
    final messenger = ScaffoldMessenger.of(context);
    final done = await run(
      () => widget.controller.change({
        'backup': {'recipients': recipients},
      }),
    );
    if (done == null) return;
    setState(_reset);
    messenger.showSnackBar(SnackBar(content: Text(saved)));
  }

  Future<void> _make() async {
    final made = await run(widget.controller.client.createBackupKey);
    if (made != null) setState(() => _key = made.$1);
  }

  Future<void> _remove(List<String> keys, String key) async {
    final l = L.of(context);
    if (await confirmAction(
      context,
      title: l.srvBackupEncryptionRemoveConfirm,
      body: keys.length == 1
          ? l.srvBackupEncryptionRemoveLast
          : l.srvBackupEncryptionRemoveOne,
      action: l.srvRemove,
    )) {
      await _save([
        for (final k in keys)
          if (k != key) k,
      ]);
    }
  }

  Future<void> _saveFile(InstallationBackupKey key) async {
    final l = L.of(context);
    final messenger = ScaffoldMessenger.of(context);
    final result = await widget.save(
      'openlog-backup-key.txt',
      'text/plain',
      (out) async => out.add(utf8.encode(key.keyFile)),
    );
    if (result == SaveResult.cancelled) return;
    messenger.showSnackBar(
      SnackBar(
        content: Text(
          result == SaveResult.saved ? l.fileSaved : l.fileNotSaved,
        ),
      ),
    );
  }

  Future<void> _pick(InstallationBackupKey key) async {
    final file = await widget.pickFile();
    if (file == null) return;
    final text = await file.length() > _maxKeyFile
        ? ''
        : utf8.decode(await file.readAsBytes(), allowMalformed: true);
    if (!mounted) return;
    setState(() {
      _fromFile = _same(text, key);
      _wrongFile = !_fromFile;
    });
  }

  bool _same(String text, InstallationBackupKey key) =>
      privateKeyIn(text) == key.privateKey.toUpperCase();

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: widget.controller,
    builder: (context, _) {
      final l = L.of(context);
      final backup = widget.controller.value!.backup;
      final keys = backup.recipients ?? const <String>[];
      final fixed = fixedByServer(backup.sources.recipients);
      return UnsavedGuard(
        changed: _key != null,
        body: l.srvKeyLeave,
        child: FormPage(
          title: l.srvBackupEncryptionTitle,
          failure: failure,
          baseUrl: widget.session.baseUrl ?? '',
          children: [
            Text(l.srvBackupEncryptionDescription, style: mutedText(context)),
            if (backup.encryptionWarning case final w? when w.isNotEmpty)
              NoteBox(text: w, warning: true),
            if (keys.isNotEmpty && !(backup.encrypted ?? false))
              Text(l.srvBackupEncryptionFromNext),
            for (final k in keys)
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(
                    child: SelectableText(
                      k,
                      style: mono(Theme.of(context).textTheme.bodySmall),
                    ),
                  ),
                  if (!fixed)
                    TextButton(
                      key: Key('remove-$k'),
                      onPressed: busy ? null : () => _remove(keys, k),
                      child: Text(l.srvRemove),
                    ),
                ],
              ),
            if (fixed)
              Text(
                l.srvFixed('OPENLOG_BACKUP_RECIPIENTS'),
                style: mutedText(context),
              )
            else if (_key case final key?)
              ..._newKey(l, key, keys)
            else if (_ownOpen)
              ..._ownKey(l, keys)
            else
              Wrap(
                spacing: 8,
                runSpacing: 4,
                children: [
                  FilledButton(
                    key: const Key('key-make'),
                    onPressed: busy ? null : _make,
                    child: Text(
                      keys.isEmpty
                          ? l.srvBackupEncryptionMake
                          : l.srvBackupEncryptionMakeAnother,
                    ),
                  ),
                  TextButton(
                    key: const Key('key-own'),
                    onPressed: () => setState(() => _ownOpen = true),
                    child: Text(l.srvBackupEncryptionOwn),
                  ),
                ],
              ),
          ],
        ),
      );
    },
  );

  List<Widget> _newKey(L l, InstallationBackupKey key, List<String> keys) {
    final entered = _entered.text;
    final same = _fromFile || _same(entered, key);
    return [
      OnceBox(intro: l.srvBackupEncryptionKeep, text: key.keyFile),
      Align(
        alignment: Alignment.centerLeft,
        child: OutlinedButton.icon(
          key: const Key('key-save'),
          onPressed: () => _saveFile(key),
          icon: const Icon(Icons.save_alt, size: 18),
          label: Text(l.srvKeySaveFile),
        ),
      ),
      SecretField(
        key: const Key('key-entered'),
        controller: _entered,
        label: l.srvBackupEncryptionPaste,
        helper: entered.isNotEmpty && !same
            ? l.srvBackupEncryptionDifferent
            : l.srvBackupEncryptionPasteHelp,
        onChanged: (_) => setState(() {}),
      ),
      Wrap(
        spacing: 8,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          OutlinedButton(
            key: const Key('key-pick'),
            onPressed: () => _pick(key),
            child: Text(l.srvKeyPickFile),
          ),
          if (_fromFile) Text(l.srvKeyFromFile),
          if (_wrongFile) Text(l.srvBackupEncryptionDifferent),
        ],
      ),
      FormButtons(
        actionKey: const Key('key-use'),
        action: l.srvBackupEncryptionUse,
        busy: busy,
        onAction: same ? () => _save([...keys, key.publicKey]) : null,
        onCancel: () => setState(_reset),
      ),
    ];
  }

  List<Widget> _ownKey(L l, List<String> keys) {
    final key = _own.text.trim();
    return [
      LabelledField(
        key: const Key('key-own-value'),
        controller: _own,
        label: l.srvBackupEncryptionOwnLabel,
        helper: l.srvBackupEncryptionOwnHelp,
        hint: 'age1…',
        plain: true,
        onChanged: (_) => setState(() {}),
      ),
      FormButtons(
        actionKey: const Key('key-own-use'),
        action: l.srvBackupEncryptionUse,
        busy: busy,
        onAction: key.startsWith('age1') ? () => _save([...keys, key]) : null,
        onCancel: () => setState(_reset),
      ),
    ];
  }
}
