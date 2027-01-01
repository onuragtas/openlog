// What the setup screens compute. The examples are those of the web's tests
// (scanner.test.tsx, checks.test.tsx), so that both consoles agree.
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/security_checks.dart';
import 'package:openlog_mobile/src/security_setup.dart';

void main() {
  final code = 'ole_${'0123456789ab' * 4}';

  test('the scanner command holds nothing a shell reads differently', () {
    expect(
      scannerCommand(
        version: '0.1.157',
        code: code,
        apiUrl: 'https://apm.resoft.org',
        openvas: true,
      ),
      'curl -fsSL https://github.com/onuragtas/openlog/releases/download/'
      'v0.1.157/install-server.sh | sudo sh -s -- --scanner-code $code '
      '--api-url https://apm.resoft.org --openvas',
    );
    expect(scannerCommand(version: '0.1.157'), endsWith(' --scanner'));
    for (final bad in ['ole_x', '$code;id', r'$(id)' + code, '']) {
      expect(scannerCommand(code: bad), isNull, reason: bad);
    }
    for (final bad in [
      'https://a b',
      'https://a;id',
      r'https://a/$(id)',
      'javascript:alert(1)',
      'https://u:p@a',
      'https://a\nid',
    ]) {
      expect(
        scannerCommand(code: code, apiUrl: bad),
        isNull,
        reason: bad,
      );
    }
    expect(installerUrl('0.0.0-dev'), installerUrl(''));
    expect(installerUrl('1.0.0 && id'), installerUrl(''));
  });

  test('an address that another machine cannot reach', () {
    expect(isLoopback('http://127.0.0.1:8080'), isTrue);
    expect(isLoopback('http://localhost'), isTrue);
    expect(isLoopback('http://[::1]:8080'), isTrue);
    expect(isLoopback('https://apm.resoft.org'), isFalse);
    expect(
      originOf('https://apm.resoft.org/openlog'),
      'https://apm.resoft.org',
    );
  });

  test('an id is made of a name', () {
    expect(checkId('Ödeme: onaysız, çıkış!'), 'odeme-onaysiz-cikis');
    expect(checkId('İade'), 'iade');
    expect(checkId('  '), '');
    expect(checkId('a' * 59 + ' b').length, 59);
  });

  test('decoy tables are read and written back', () {
    const text = 'public.old backup@local mon@192.0.2.4\nother';
    final parsed = parseDecoyTables('$text\n\n');
    expect(parsed, [
      {
        'name': 'public.old',
        'readers': ['backup@local', 'mon@192.0.2.4'],
      },
      {'name': 'other', 'readers': <String>[]},
    ]);
    expect(
      decoyTablesText([
        for (final t in parsed) SecurityCheckWatchDecoyTablesItem.fromJson(t),
      ]),
      text,
    );
  });

  test('a list is typed with spaces, commas or lines', () {
    expect(typedList(' 192.0.2.1, 192.0.2.0/28\n\n203.0.113.7 '), [
      '192.0.2.1',
      '192.0.2.0/28',
      '203.0.113.7',
    ]);
  });
}
