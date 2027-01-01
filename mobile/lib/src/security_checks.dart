// Custom checks on the phone (docs/contracts/custom-checks.md, D-175): how
// they are, what they found, and switching one off.
import 'api/client.dart';
import 'api/schema.g.dart';
import 'detail.dart';
import 'security.dart';
import 'session.dart';

class SecurityChecksController extends DetailController<SecurityCheckPage> {
  SecurityChecksController(this._client);

  final OpenlogClient _client;

  /// Which check is being switched off, so only that one is busy.
  String? changing;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<SecurityCheckPage> fetch() => _client.securityChecks();

  Future<bool> switchOff(String id) async {
    if (changing != null) return false;
    changing = id;
    notifyListeners();
    SessionFailure? reported;
    try {
      await _client.setSecurityCheckEnabled(id, false);
    } on ApiUnreachable {
      reported = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      // Somebody deleted it: the refreshed list says so.
      if (e.status != 404) reported = securityFailureOf(e);
    }
    await refresh();
    failure = reported ?? failure;
    changing = null;
    notifyListeners();
    return reported == null;
  }
}

class SecurityCheckController extends DetailController<SecurityCheckDetail> {
  SecurityCheckController(this._client, this.id);

  final OpenlogClient _client;
  final String id;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<SecurityCheckDetail> fetch() => _client.securityCheck(id);
}

/// What the server says in both languages, in the one of this screen.
String? localCheckText(SecurityCheckText? text, String locale) =>
    text == null ? null : (locale.startsWith('tr') ? text.tr : text.en);

/// Samples of a result: a list of "column: value" for each row.
List<List<(String, String)>> checkRows(SecurityCheckDetail c) {
  final columns = c.definition.query?.columns ?? const [];
  return [
    for (final r in c.state.rows)
      if (r.values.isNotEmpty)
        [
          for (final (i, v) in r.values.indexed)
            (i < columns.length ? columns[i].name : '', v),
        ],
  ];
}
