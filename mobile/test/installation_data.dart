// Answers of a server about itself, and a phone to look at them on.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/files.dart';

import 'setup_harness.dart';

const _at = '2027-01-01T09:00:00Z';

Map<String, Object?> installation({
  bool canManage = true,
  bool secrets = true,
  Map<String, Object?> heartbeat = const {},
  Map<String, Object?> signup = const {},
  Map<String, Object?> notices = const {},
  Map<String, Object?> backup = const {},
  Map<String, Object?>? updater = const {
    'interval': '1h0m0s',
    'maintenance_window': '',
    'interval_source': 'default',
    'maintenance_window_source': 'default',
  },
}) => {
  'can_manage': canManage,
  'secrets_available': secrets,
  'signup': {'open': true, 'allowed': true, ...signup},
  'heartbeat': {
    'set': true,
    'host': 'hc.example.com',
    'source': 'console',
    'checked_at': _at,
    'last_success_at': _at,
    'problem': '',
    'error': '',
    ...heartbeat,
  },
  'notices': {
    'organization_name': 'Org',
    'here': true,
    'channel_ids': ['c1'],
    'channels': [
      {'id': 'c1', 'name': 'Ops', 'type': 'slack', 'enabled': true},
      {'id': 'c2', 'name': 'Mail', 'type': 'email', 'enabled': false},
    ],
    ...notices,
  },
  'backup': {
    'available': true,
    'enabled': true,
    'at': '02:30',
    'keep_days': 7,
    's3': null,
    'sources': {
      'enabled': 'default',
      'at': 'default',
      'keep_days': 'default',
      's3': 'default',
    },
    'last_success_at': _at,
    'last_file': 'daily-1.dump',
    'size_bytes': 2048,
    'error': '',
    'copy_last_success_at': null,
    'copy_error': '',
    'warning': '',
    'last_request': null,
    'recipients': <String>[],
    'can_encrypt': true,
    'encrypted': false,
    'encryption_warning': '',
    'restore_test': {
      'enabled': true,
      'last_success_at': null,
      'last_attempt_at': null,
      'file': '',
      'tables': 0,
      'rows': 0,
      'seconds': 0,
      'error': '',
      'warning': '',
    },
    'security_logs': {'enabled': false, 'last_success_at': null, 'error': ''},
    ...backup,
  },
  'updater': updater,
};

void beOwner(SetupServer s) =>
    s.session.me = Me.fromJson({...s.session.me!.toJson(), 'role': 'owner'});

/// Looks at what is shown on a phone of common size, with the letters as they
/// are and larger. What does not fit throws.
Future<void> fitsOnAPhone(WidgetTester tester) async {
  tester.view.physicalSize = const Size(390 * 2, 844 * 2);
  for (final scale in [1.0, 1.3]) {
    tester.platformDispatcher.textScaleFactorTestValue = scale;
    await tester.pumpAndSettle();
    final lists = find.byType(Scrollable);
    if (lists.evaluate().isNotEmpty) {
      await tester.drag(
        lists.first,
        const Offset(0, -3000),
        warnIfMissed: false,
      );
      await tester.pumpAndSettle();
    }
    expect(tester.takeException(), isNull, reason: 'at $scale');
  }
  tester.platformDispatcher.clearTextScaleFactorTestValue();
  tester.view.physicalSize = const Size(375 * 2, 2400 * 2);
  await tester.pumpAndSettle();
}

/// Stands for the system's dialog, and keeps what was saved by its name.
class SavedFiles {
  final files = <String, String>{};
  SaveResult result = SaveResult.saved;

  Future<SaveResult> save(
    String name,
    String type,
    Future<void> Function(Sink<List<int>> out) write,
  ) async {
    final bytes = <int>[];
    final sink = ByteConversionSink.withCallback(bytes.addAll);
    await write(sink);
    sink.close();
    files[name] = utf8.decode(bytes, allowMalformed: true);
    return result;
  }
}
