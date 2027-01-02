// What a person changes in the form for a rule: the same values as
// web/src/lib/security-rule.test.ts.
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/rule_form.dart';

SecurityRuleRow _row(String v) => ruleRow('message', 'contains', [v]);

SecurityRuleExtract _extract(String pattern, List<String> names) =>
    SecurityRuleExtract(pattern: pattern, names: names);

SecurityRulePreviewLine _line(String text, List<Map<String, Object?>> parts) =>
    SecurityRulePreviewLine.fromJson({
      'program': 'app',
      'text': text,
      'match': true,
      'reports': true,
      'parts': parts,
      'rows': <Object?>[],
      'reasons': <Object?>[],
      'fields': <String, Object?>{},
      'recognised': <Object?>[],
      'title': '',
      'item': '',
      'test': {'expect': 'match'},
    });

SecurityRuleTest _test(String expect, String message) =>
    SecurityRuleTest.fromJson({
      'expect': expect,
      'program': 'app',
      'message': message,
    });

void main() {
  test('conditions drop what is left empty and keep their order', () {
    var g = addGroup(addGroup([], 'except', _row('x')), 'all', _row('a'));
    List<String> kinds() => [for (final x in g) x.kind.wire];
    expect(kinds(), ['all', 'except']);
    g = addGroup(g, 'any', _row('b'));
    expect(kinds(), ['all', 'any', 'except']);
    g = addRow(addRow(g, 0, _row('a2')), 1, _row('b2'));
    expect(g[0].sets.single.rows, hasLength(2));
    expect(g[1].sets, hasLength(2));
    g = replaceRow(g, (group: 2, set: 0, row: 0), null);
    expect(kinds(), ['all', 'any']);
  });

  test('other events start anew, another program does not', () {
    final f = emptyRuleForm().change({
      'service': 'sshd',
      'extract': jsonOf([
        _extract('x (?P<user>.)', ['user']),
      ]),
      'item': '{user}',
    });
    expect(f.sourceChoice, 'ssh');
    expect(f.withSource('sudo').service, 'sudo');
    expect(f.withSource('sudo').item, '{user}');
    final sensor = f.withSource('process_creation');
    expect(sensor.source, SecurityRuleFormSource.processCreation);
    expect((sensor.service, sensor.item), ('', ''));
    expect(sensor.extract, isEmpty);
  });

  test('marking one more value keeps what a pattern found', () {
    final line = _line('refused order 12 by bob', [
      {'kind': 'field', 'name': 'user', 'start': 20, 'end': 23},
    ]);
    final list = addMark(
      [
        _extract(r'by (?P<user>\S+)', ['user']),
      ],
      line,
      const SecurityRuleMark(name: 'order_no', start: 14, end: 16),
    );
    expect(list.single.pattern, '');
    expect(list.single.line, line.text);
    expect(
      [for (final m in list.single.marks!) (m.name, m.start, m.end)],
      [('user', 20, 23), ('order_no', 14, 16)],
    );
    expect(extractedNames(list), ['user', 'order_no']);
    expect(extractedNames(removeName(list, 'user')), ['order_no']);
    final two = [
      _extract('(?P<a>x) (?P<b>y)', ['a', 'b']),
    ];
    expect(removeName(two, 'a').single.pattern, '(?:x) (?P<b>y)');
    expect(removeName(removeName(two, 'a'), 'b'), isEmpty);
  });

  test('a value inside the text of a condition is shown as the value', () {
    final line = _line('order 12 by bob', [
      {'kind': 'condition', 'name': 'message', 'start': 0, 'end': 15},
      {'kind': 'field', 'name': 'user', 'start': 12, 'end': 15},
    ]);
    expect(
      [for (final p in linePieces(line.text, line.parts)) (p.text, p.kind)],
      [('order 12 by ', 'condition'), ('bob', 'field')],
    );
  });

  test('names and ids of what people write', () {
    expect(markName('Müşteri No 2'), 'musteri_no');
    expect(
      ruleId('Ödeme İSTEĞİ reddedildi!', const []),
      'custom.odeme-istegi-reddedildi',
    );
    expect(ruleId('A b', const ['custom.a-b', 'custom.a-b-2']), 'custom.a-b-3');
    expect(ruleId(' ?! ', const []), '');
  });

  test('the reported event is one of the repeated ones', () {
    SecurityRuleRepeat repeat(bool same) => SecurityRuleRepeat(
      count: 4,
      withinSeconds: 600,
      same: const [],
      sameEvents: same,
      sets: const [],
      extract: const [],
    );
    expect(timesOf(repeat(true)), 5);
    expect(timesOf(repeat(false)), 4);
  });

  test('samples come from the preview only where nobody chose', () {
    final line = _line('a', const []);
    final preview = SecurityRulePreview.fromJson({
      'source': '',
      'form': null,
      'form_reason': '',
      'problems': <Object?>[],
      'valid': true,
      'lines': [line.toJson()],
      'tests': <Object?>[],
      'run': null,
    });
    expect(completeSamples(emptyRuleForm(), preview).tests, hasLength(1));
    final mine = emptyRuleForm().withTests([_test('match', 'mine')]);
    expect(completeSamples(mine, preview).tests.single.message, 'mine');
    final turned = withSample(
      [_test('match', 'a')],
      _test('match', 'a'),
      'clean',
    );
    expect(turned.single.expect, SecurityRuleTestExpect.clean);
  });

  test('pasted text is one line per line, as many as the server takes', () {
    expect(
      [for (final l in pastedLines(' a \n\n b')) l['message']],
      ['a', 'b'],
    );
    expect(pastedLines('x\n' * 50), hasLength(20));
  });
}
