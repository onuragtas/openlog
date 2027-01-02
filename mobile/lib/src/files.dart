// Saving a file where the person wants it. The system asks where, so the app
// needs no permission, and it keeps no copy of its own.
import 'dart:io';

import 'package:flutter/services.dart';

const _platform = MethodChannel('openlog/files');

enum SaveResult { saved, cancelled, failed }

/// Writes a file with [write] and lets the person say where it goes. What
/// [write] throws is thrown on: nothing was saved then.
typedef SaveFile =
    Future<SaveResult> Function(
      String name,
      String type,
      Future<void> Function(Sink<List<int>> out) write,
    );

Future<SaveResult> saveFile(
  String name,
  String type,
  Future<void> Function(Sink<List<int>> out) write,
) async {
  // In the app's own temporary directory, which nobody else reads, until the
  // system has copied it.
  final dir = await Directory.systemTemp.createTemp('openlog');
  try {
    final file = File('${dir.path}/$name');
    final out = _FileSink(file.openSync(mode: FileMode.write));
    try {
      await write(out);
    } finally {
      out.close();
    }
    final saved = await _platform.invokeMethod<bool>('save', {
      'path': file.path,
      'name': name,
      'type': type,
    });
    return saved ?? false ? SaveResult.saved : SaveResult.cancelled;
  } on FileSystemException {
    return SaveResult.failed;
  } on PlatformException {
    return SaveResult.failed;
  } on MissingPluginException {
    return SaveResult.failed;
  } finally {
    await dir.delete(recursive: true);
  }
}

/// Writes at once, so that a large download does not gather in memory.
class _FileSink implements Sink<List<int>> {
  _FileSink(this._file);

  final RandomAccessFile _file;

  @override
  void add(List<int> data) => _file.writeFromSync(data);

  @override
  void close() => _file.closeSync();
}
