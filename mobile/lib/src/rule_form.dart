// Writing a security rule with a form (docs/contracts/security.md §4.2, D-197): what a
// person changes in it. A port of `web/src/lib/security-rule.ts`, tested with the same
// values. The server turns a form into YAML and back, and tries the rule.
import 'dart:convert';
import 'dart:math';

import 'api/schema.g.dart';

/// What a rule can read, as a person would say it. The first four are all the
/// log.
const ruleSourceChoices = [
  'ssh', 'sudo', 'program', 'any_program', //
  'process_creation', 'network_connection', 'file_event', 'database_activity',
];

extension RuleFormChanges on SecurityRuleForm {
  /// The form with other values under the keys of the API.
  SecurityRuleForm change(Map<String, Object?> values) =>
      SecurityRuleForm.fromJson({...toJson(), ...values});

  bool get overLog => source == SecurityRuleFormSource.log;

  String get sourceChoice => !overLog
      ? source.wire
      : switch (service) {
          'sshd' => 'ssh',
          'sudo' => 'sudo',
          '' || 'auth' || 'syslog' => 'any_program',
          _ => 'program',
        };

  /// Another source has other fields, so the conditions and everything taken
  /// from the event start anew when the kind of event changes.
  SecurityRuleForm withSource(String choice) {
    final service = switch (choice) {
      'ssh' => 'sshd',
      'sudo' => 'sudo',
      'program' => 'app',
      _ => '',
    };
    final log = ruleSourceChoices.take(4).contains(choice);
    final next = log ? 'log' : choice;
    if (next == source.wire) return change({'service': service});
    return change({
      'source': next,
      'service': service,
      'conditions': [
        ruleGroup('all', [
          [newRuleRow(next)],
        ]).toJson(),
      ],
      'extract': <Object?>[],
      'item': '',
      'learn': null,
      'repeat': null,
      'tests': <Object?>[],
    });
  }

  SecurityRuleForm withConditions(List<SecurityRuleGroup> groups) =>
      change({'conditions': jsonOf(groups)});

  SecurityRuleForm withExtract(List<SecurityRuleExtract> list) =>
      change({'extract': jsonOf(list)});

  SecurityRuleForm withTests(List<SecurityRuleTest> tests) =>
      change({'tests': jsonOf(tests)});

  /// Changes the part about repeated events.
  SecurityRuleForm withRepeat(Map<String, Object?>? values) => change({
    'repeat': values == null ? null : {...?repeat?.toJson(), ...values},
  });

  /// Names of the values that are taken out of a line.
  List<String> get names => extractedNames(extract);

  List<String> get conditionFields => overLog
      ? {'message', ...names, ..._logFields}.toList()
      : _eventFields[source.wire]!.keys.toList();

  /// What a title or an identity may contain.
  List<String> get templateFields => overLog
      ? {...names, 'program', 'host.name'}.toList()
      : [
          for (final e in _eventFields[source.wire]!.entries)
            if (e.value) e.key,
        ];
}

List<Object?> jsonOf(List<dynamic> list) => [
  for (final x in list) (x as dynamic).toJson(),
];

const _logFields = ['program', 'host.name', 'unit', 'command', 'file.path'];

/// Fields of the events of the sensor. False: different in every event, so it
/// cannot be in a title or an identity.
const _eventFields = {
  'process_creation': {
    'Image': true, 'CommandLine': false, 'User': true, 'LogonUser': true, //
    'ParentImage': true, 'StartedBy': true, 'CurrentDirectory': false,
    'Tool': true, 'Root': true, 'Container': true, 'Deleted': true,
    'Socket': true,
  },
  'network_connection': {
    'Image': true, 'User': true, 'Destination': true, 'DestinationIp': true, //
    'DestinationPort': true, 'Protocol': true, 'DestinationScope': true,
    'Listed': true, 'Tool': true, 'Container': true,
  },
  'file_event': {
    'TargetFilename': true, 'Change': true, 'FileCategory': true, //
    'Owner': true, 'Mode': true, 'Package': true, 'User': true,
    'Account': true, 'Detail': true,
  },
  'database_activity': {
    'Operation': true, 'Command': true, 'Role': true, 'Client': true, //
    'Database': true, 'Table': true, 'Object': true, 'Sensitive': true,
    'Decoy': true,
  },
};

const _yesNo = ['true', 'false'];

/// Fields with a few possible values, which are chosen and not typed.
const ruleFieldValues = {
  'Root': _yesNo,
  'Container': _yesNo,
  'Deleted': _yesNo,
  'Socket': _yesNo,
  'Sensitive': _yesNo,
  'Tool': ['shell', 'interpreter', 'download'],
  'StartedBy': ['person', 'job', 'package'],
  'Protocol': ['tcp', 'udp'],
  'DestinationScope': ['external', 'internal', 'loopback'],
  'Listed': ['c2', 'hijacked', 'tor'],
  'Change': [
    'added', 'modified', 'removed', 'key_added', 'key_changed', //
    'key_removed', 'account_shell', 'account_group',
  ],
  'FileCategory': [
    'sshd', 'pam', 'sudoers', 'cron', 'systemd', 'preload', //
    'authorized_keys', 'suid', 'accounts', 'profile', 'watched', 'programs',
  ],
  'Operation': [
    'write', 'read', 'schema', 'privilege', 'connect', 'refused', //
    'settings',
  ],
};

// ---- conditions ----

SecurityRuleRow ruleRow(
  String field,
  String comparison,
  List<String> values, {
  bool not = false,
}) => SecurityRuleRow.fromJson({
  'field': field,
  'comparison': comparison,
  'values': values,
  'not': not,
});

SecurityRuleGroup ruleGroup(String kind, List<List<SecurityRuleRow>> sets) =>
    SecurityRuleGroup.fromJson({
      'kind': kind,
      'sets': [
        for (final rows in sets) {'rows': jsonOf(rows)},
      ],
    });

SecurityRuleRow newRuleRow(String source) => switch (source) {
  'log' => ruleRow('message', 'contains', ['']),
  'database_activity' => ruleRow('Operation', 'equals', ['write']),
  _ => ruleRow(_eventFields[source]!.keys.first, 'ends_with', ['']),
};

/// A row about another field keeps what was typed, unless the new field offers
/// its values.
SecurityRuleRow rowWithField(SecurityRuleRow row, String field) {
  final choices = ruleFieldValues[field];
  if (choices != null) return ruleRow(field, 'equals', [choices.first]);
  if (ruleFieldValues.containsKey(row.field)) {
    return ruleRow(field, 'contains', ['']);
  }
  return ruleRow(field, row.comparison.wire, row.values, not: row.not);
}

typedef RulePlace = ({int group, int set, int row});

List<List<SecurityRuleRow>> _setsOf(SecurityRuleGroup g) => [
  for (final s in g.sets) [...s.rows],
];

List<SecurityRuleGroup> _withSets(
  List<SecurityRuleGroup> groups,
  int at,
  List<List<SecurityRuleRow>> sets,
) => [
  for (final (i, g) in groups.indexed)
    if (i != at) g else if (sets.isNotEmpty) ruleGroup(g.kind.wire, sets),
];

/// Replaces one row. Null takes it away, and with it a set and a group that is
/// left empty.
List<SecurityRuleGroup> replaceRow(
  List<SecurityRuleGroup> groups,
  RulePlace at,
  SecurityRuleRow? row,
) {
  final sets = _setsOf(groups[at.group]);
  if (row == null) {
    sets[at.set].removeAt(at.row);
  } else {
    sets[at.set][at.row] = row;
  }
  sets.removeWhere((s) => s.isEmpty);
  return _withSets(groups, at.group, sets);
}

/// Adds a row where the kind of group wants it: to the one set of "all", and as
/// another alternative of the others. With [set] it joins that alternative.
List<SecurityRuleGroup> addRow(
  List<SecurityRuleGroup> groups,
  int group,
  SecurityRuleRow row, {
  int? set,
}) {
  final sets = _setsOf(groups[group]);
  final into = groups[group].kind == SecurityRuleGroupKind.all ? 0 : set;
  if (into != null && sets.isNotEmpty) {
    sets[into].add(row);
  } else {
    sets.add([row]);
  }
  return _withSets(groups, group, sets);
}

/// Groups stand in the order in which they are read: all, any, except.
List<SecurityRuleGroup> addGroup(
  List<SecurityRuleGroup> groups,
  String kind,
  SecurityRuleRow row,
) {
  const order = ['all', 'any', 'except'];
  final at = groups.indexWhere(
    (g) => order.indexOf(g.kind.wire) > order.indexOf(kind),
  );
  return [...groups]..insert(
    at < 0 ? groups.length : at,
    ruleGroup(kind, [
      [row],
    ]),
  );
}

SecurityRuleForm emptyRuleForm() => SecurityRuleForm.fromJson({
  for (final k in const [
    'id', 'title', 'description', 'service', 'finding_title', 'item', //
    'remediation',
  ])
    k: '',
  for (final k in const ['extract', 'references', 'tags', 'tests'])
    k: <Object?>[],
  'false_positives': <Object?>[],
  'severity': 'medium',
  'source': 'log',
  'conditions': [
    ruleGroup('all', [
      [newRuleRow('log')],
    ]).toJson(),
  ],
  'other': <String, Object?>{},
});

// ---- values of a line ----

/// The three shapes in which the preview returns an event, as one.
SecurityRulePreviewLine lineOf(Object x) => switch (x) {
  SecurityRulePreviewLine() => x,
  SecurityRulePreviewTest() => SecurityRulePreviewLine.fromJson(x.toJson()),
  SecurityRulePreviewExample() => SecurityRulePreviewLine.fromJson(x.toJson()),
  _ => throw ArgumentError.value(x),
};

List<String> extractedNames(List<SecurityRuleExtract> list) => {
  for (final x in list)
    ...(x.marks ?? const []).isEmpty ? x.names : x.marks!.map((m) => m.name),
}.toList();

const _letters = {
  'ı': 'i', 'ş': 's', 'ğ': 'g', 'ç': 'c', 'ö': 'o', 'ü': 'u', 'ß': 'ss', //
  'æ': 'ae', 'ø': 'o', 'á': 'a', 'à': 'a', 'â': 'a', 'ä': 'a', 'ã': 'a',
  'å': 'a', 'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e', 'í': 'i', 'ì': 'i',
  'î': 'i', 'ï': 'i', 'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ú': 'u',
  'ù': 'u', 'û': 'u', 'ñ': 'n', 'ý': 'y', '\u0307': '',
};

String _ascii(String s) => s
    .replaceAll('İ', 'i')
    .toLowerCase()
    .split('')
    .map((c) => _letters[c] ?? c)
    .join();

/// A name as the server takes it: "Client IP" becomes client_ip.
String markName(String s) {
  final name = _ascii(
    s,
  ).replaceAll(RegExp('[^a-z]+'), '_').replaceAll(RegExp(r'^_+|_+$'), '');
  return name.substring(0, min(name.length, 40));
}

/// Takes one more value out of a line. What a pattern already finds in this
/// line stays.
List<SecurityRuleExtract> addMark(
  List<SecurityRuleExtract> list,
  SecurityRulePreviewLine line,
  SecurityRuleMark mark,
) {
  final found = [
    for (final p in line.parts)
      if (p.kind == SecurityRuleLinePartKind.field)
        SecurityRuleMark(name: p.name, start: p.start, end: p.end),
  ];
  final at = list.indexWhere(
    (x) =>
        x.line == line.text ||
        x.names.isNotEmpty &&
            found.isNotEmpty &&
            x.names.every((n) => found.any((f) => f.name == n)),
  );
  final before = at < 0
      ? const <SecurityRuleMark>[]
      : list[at].line == line.text
      ? list[at].marks ?? const <SecurityRuleMark>[]
      : found;
  final marks = [
    for (final m in before)
      if (m.name != mark.name && (m.end <= mark.start || m.start >= mark.end))
        m,
    SecurityRuleMark(name: mark.name, start: mark.start, end: mark.end),
  ];
  final next = SecurityRuleExtract(
    pattern: '',
    names: [for (final m in marks) m.name],
    line: line.text,
    marks: marks,
  );
  return at < 0
      ? [...list, next]
      : [for (final (i, x) in list.indexed) i == at ? next : x];
}

/// Forgets a value. The pattern of a line that has others still finds its
/// place, and only no longer names it.
List<SecurityRuleExtract> removeName(
  List<SecurityRuleExtract> list,
  String name,
) => [
  for (final x in list)
    if (!x.names.contains(name))
      x
    else if (x.names.length > 1)
      SecurityRuleExtract(
        pattern: x.pattern.replaceAll('(?P<$name>', '(?:'),
        names: [...x.names.where((n) => n != name)],
        line: x.line,
        marks: x.marks == null
            ? null
            : [...x.marks!.where((m) => m.name != name)],
      ),
];

typedef TextPiece = ({String text, String kind, String name});

/// Cuts a line into pieces for highlighting. A value inside the text of a
/// condition is shown as the value.
List<TextPiece> linePieces(String text, List<SecurityRuleLinePart> parts) {
  SecurityRuleLinePart? at(int i) {
    final here = parts.where((p) => p.start <= i && i < p.end);
    return here
            .where((p) => p.kind == SecurityRuleLinePartKind.field)
            .firstOrNull ??
        here.firstOrNull;
  }

  final edges = {
    0,
    text.length,
    for (final p in parts) ...[p.start, p.end],
  }.where((i) => i >= 0 && i <= text.length).toList()..sort();
  return [
    for (var i = 0; i + 1 < edges.length; i++)
      (
        text: text.substring(edges[i], edges[i + 1]),
        kind: at(edges[i])?.kind.wire ?? '',
        name: at(edges[i])?.name ?? '',
      ),
  ];
}

// ---- id, repeated events, samples ----

/// The id of a new rule, from its name, and not one that exists.
String ruleId(String title, Iterable<String> taken) {
  var slug = _ascii(
    title,
  ).replaceAll(RegExp('[^a-z0-9]+'), '-').replaceAll(RegExp(r'^-+|-+$'), '');
  slug = slug.substring(0, min(slug.length, 80)).replaceAll(RegExp(r'-+$'), '');
  if (slug.isEmpty) return '';
  final base = 'custom.$slug';
  var id = base;
  for (var i = 2; taken.contains(id); i++) {
    id = '$base-$i';
  }
  return id;
}

/// "At least N times" counts the reported event; the rule counts those before
/// it.
int timesOf(SecurityRuleRepeat r) => r.sameEvents ? r.count + 1 : r.count;

String _sampleKey(SecurityRuleTest t) =>
    jsonEncode([t.program ?? '', t.message ?? '', t.line ?? '', t.event]);

SecurityRuleTest _expecting(SecurityRuleTest t, String expect) =>
    SecurityRuleTest.fromJson({...t.toJson(), 'expect': expect});

/// What was said about a line: that it should match, or that it should not.
String? expectedOf(List<SecurityRuleTest> tests, SecurityRuleTest sample) =>
    tests
        .where((t) => _sampleKey(t) == _sampleKey(sample))
        .firstOrNull
        ?.expect
        .wire;

/// Marks a line as one that should or should not match; what was said about it
/// before is replaced.
List<SecurityRuleTest> withSample(
  List<SecurityRuleTest> tests,
  SecurityRuleTest sample,
  String expect,
) => [
  ...tests.where((t) => _sampleKey(t) != _sampleKey(sample)),
  _expecting(sample, expect),
];

/// A rule carries a sample that matches and one that does not. What the person
/// did not choose comes from the preview, which has tried them.
SecurityRuleForm completeSamples(
  SecurityRuleForm form,
  SecurityRulePreview preview,
) {
  final tests = [...form.tests];
  final offers = [
    ...?preview.run?.suggestedTests,
    for (final l in preview.lines)
      if (l.reports) l.test,
  ];
  for (final expect in const [
    SecurityRuleTestExpect.match,
    SecurityRuleTestExpect.clean,
  ]) {
    final offer = offers.where((t) => t.expect == expect).firstOrNull;
    if (offer != null && !tests.any((t) => t.expect == expect)) {
      tests.add(offer);
    }
  }
  return form.withTests(tests);
}

/// Lines somebody pasted, as the preview takes them. The program is read from
/// the line, or is that of the rule.
List<Map<String, Object?>> pastedLines(String text) => [
  for (final l in text.split('\n').map((l) => l.trim()).where((l) => l != ''))
    {'program': '', 'message': l},
].take(20).toList();
