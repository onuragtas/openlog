// The same values as web/src/lib/security-operations.test.ts.
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/security_operations.dart';

SecurityCoverageAreasItem area(
  String id,
  String state, [
  String reason = '',
  bool optional = false,
]) => SecurityCoverageAreasItem.fromJson({
  'id': id,
  'state': state,
  'reason': reason,
  'on': 0,
  'total': 0,
  'optional': optional,
});

void main() {
  test('what needs somebody is before what is a bonus and what is there', () {
    final groups = areaGroups([
      area('ports', 'on'),
      area('sensors', 'on', 'some_hosts'),
      area('decoy_ssh', 'waiting', 'not_set', true),
      area('connections', 'off', 'switched_off'),
    ]);
    expect(
      [for (final (g, list) in groups) '${g.name}: ${list.map((a) => a.id)}'],
      ['todo: (sensors, connections)', 'optional: (decoy_ssh)', 'on: (ports)'],
    );
  });

  test('an exception that is nearly a switched-off rule', () {
    bool wide(String rule, String host, String item) =>
        wideScope(ruleId: rule, hostId: host, item: item);
    expect(wide('openlog.sudo-refused', '', ''), isTrue);
    expect(wide('openlog.sudo-refused', '', ' * '), isTrue);
    expect(wide('openlog.sudo-*', 'h1', 'ci'), isTrue);
    expect(wide('openlog.sudo-refused', 'h1', ''), isFalse);
    expect(wide('openlog.sudo-refused', '', 'ci*'), isFalse);
    expect(['*', 'a*b', 'openlog.*'].map(ruleNamed), [false, false, true]);
  });

  test('a file is read only as far as it has to be', () {
    expect(parseImport(' ').$2, ImportProblem.empty);
    expect(parseImport('{').$2, ImportProblem.notJson);
    expect(parseImport('[]').$2, ImportProblem.otherFormat);
    expect(parseImport('{"format":"other"}').$2, ImportProblem.otherFormat);
    expect(parseImport('{"format":"openlog-security-import","version":1}').$1, {
      'format': 'openlog-security-import',
      'version': 1,
    });
    expect(
      importCounts({'notes': 1, 'newer': 2, 'exceptions': 3, 'ports': 0}),
      [('exceptions', 3), ('notes', 1), ('newer', 2)],
    );
  });

  test('names and ports as people write them', () {
    expect(decoyNames('svc-old, svc-archive\n\nsvc-old'), [
      'svc-old',
      'svc-archive',
    ]);
    expect(portText('tcp', 443), 'tcp 443');
    expect(portText('udp', 0), 'udp > 32767');
    expect(portProgram('image:postgres'), 'postgres');
    expect(portProgram('/usr/sbin/nginx'), '/usr/sbin/nginx');
  });
}
