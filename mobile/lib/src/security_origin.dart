// Who sends e-mail in the name of the organization's domains
// (docs/contracts/dmarc.md), and whether what runs comes from its CI
// (docs/contracts/program-origin.md).
//
// The rules here are those of `web/src/lib/program-origin.ts` and
// `web/src/lib/dmarc.ts` and are tested with the same values. Names, paths and
// addresses come from strangers: the screens draw them as plain text.
import 'dart:async';

import 'api/client.dart';
import 'api/schema.g.dart';
import 'databases.dart' show OlderServerList;
import 'detail.dart';
import 'list_controller.dart';
import 'security.dart' show securityFailureOf;
import 'session.dart';

/// What a program can be, what is wrong first.
const originVerdicts = [
  'changed',
  'unknown',
  'waiting',
  'unchecked',
  'match',
  'outside',
];

/// What is a finding when findings are on, and would be one in the preview.
int wrongCount(Map<String, int> verdicts) =>
    (verdicts['unknown'] ?? 0) + (verdicts['changed'] ?? 0);

/// "job #build (commit)"
String buildLabel(SecurityBuild b) =>
    '${b.job} #${b.build}'
    '${b.commit.isEmpty ? '' : ' (${b.commit.length > 12 ? b.commit.substring(0, 12) : b.commit})'}';

/// One entry per line or comma, without blanks.
List<String> entries(String text) => {
  for (final s in text.split(RegExp('[\\n,]')))
    if (s.trim().isNotEmpty) s.trim(),
}.toList();

/// The share of messages that passed in tenths of a percent, rounded down:
/// 9,999 of 10,000 is not all of them. Null without messages.
double? passShare(int passed, int messages) =>
    messages > 0 ? (passed * 1000 ~/ messages) / 10 : null;

/// The guide, in the language of the app.
Uri originDocsUri(String language) => Uri.parse(
  'https://github.com/onuragtas/openlog/blob/master/docs/'
  '${language.startsWith('tr') ? 'tr/' : ''}guide/program-origin.md',
);

/// A record with changes that run one at a time and say why they failed.
abstract class _Changing<T> extends DetailController<T> {
  bool busy = false;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  void clearFailure() {
    failure = null;
    notifyListeners();
  }

  Future<bool> act(Future<void> Function() call) async {
    if (busy) return false;
    busy = true;
    failure = null;
    notifyListeners();
    try {
      await call();
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      failure = securityFailureOf(e);
    } on ApiShapeError catch (e) {
      failure = SessionFailure('unexpected', e.toString());
    }
    busy = false;
    notifyListeners();
    return failure == null;
  }
}

/// The largest report the server takes (dmarc.MaxFile).
const maxDmarcFile = 16 << 20;

class SecurityDmarcController extends _Changing<SecurityDmarc> {
  SecurityDmarcController(this._client);

  final OpenlogClient _client;

  /// Somebody asked for the mailbox to be read, and it will be.
  bool requested = false;

  @override
  Future<SecurityDmarc> fetch() => _client.securityDmarc();

  Future<bool> read({required bool fromStart}) async {
    requested = false;
    final done = await act(
      () => _client.readSecurityDmarc(fromStart: fromStart),
    );
    requested = done;
    notifyListeners();
    return done;
  }

  /// Sends a report that somebody saved, and answers with what was in it.
  Future<SecurityDmarcResult?> upload(List<int> file) async {
    SecurityDmarcResult? result;
    final done = await act(() async {
      result = await _client.uploadSecurityDmarcReport(file);
    });
    if (done) await refresh();
    return done ? result : null;
  }

  /// An empty [host] removes the mailbox, and an empty [password] keeps the
  /// stored one.
  Future<bool> save({
    required String host,
    required String username,
    required String folder,
    required String password,
    required int minMessages,
  }) => act(() async {
    value = await _client.updateSecurityDmarc(
      minMessages: minMessages,
      mailbox: host.trim().isEmpty
          ? null
          : {
              'host': host.trim(),
              'username': username.trim(),
              'folder': folder.trim().isEmpty ? 'INBOX' : folder.trim(),
              if (password.isNotEmpty) 'password': password,
            },
    );
  });

  SecurityDmarcDomainController domain(String name) =>
      SecurityDmarcDomainController(_client, name);
}

/// One domain and who sends in its name.
class SecurityDmarcDomainController
    extends _Changing<SecurityDmarcDomainDetail> {
  SecurityDmarcDomainController(this._client, this.domain);

  final OpenlogClient _client;
  final String domain;

  @override
  Future<SecurityDmarcDomainDetail> fetch() =>
      _client.securityDmarcDomain(domain);

  Future<bool> allow(String network, String note) => act(() async {
    value = await _client.allowSecurityDmarcSource(
      domain,
      network.trim(),
      note.trim(),
    );
  });

  Future<bool> delete(String id) async {
    final done = await act(() => _client.deleteSecurityDmarcSource(id));
    if (done) await refresh();
    return done;
  }
}

/// What runs: on every host, or on one.
class OriginProgramsController
    extends PagedListController<SecurityOriginProgram>
    with OlderServerList<SecurityOriginProgram> {
  OriginProgramsController(this._client, {this.hostId = '', super.limit});

  final OpenlogClient _client;
  final String hostId;

  String verdict = '';
  String query = '';

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<ListPage<SecurityOriginProgram>> fetchPage(int offset) =>
      readOrNotOffered(() async {
        final page = await _client.securityOriginPrograms(
          hostId: hostId,
          verdict: verdict,
          q: query.trim(),
          limit: limit,
          offset: offset,
        );
        return ListPage(page.programs, hasMore: page.hasMore);
      });
}

class SecurityOriginController extends _Changing<SecurityOrigin> {
  SecurityOriginController(this._client)
    : programs = OriginProgramsController(_client) {
    programs.addListener(notifyListeners);
  }

  final OpenlogClient _client;
  final OriginProgramsController programs;
  List<SecurityBuild> builds = const [];

  /// How many programs were accepted the last time somebody did.
  int? accepted;

  @override
  Future<SecurityOrigin> fetch() async {
    final v = await _client.securityOrigin();
    final list = programs.refresh();
    builds = (await _client.securityBuilds()).builds;
    await list;
    return v;
  }

  Future<bool> save({
    required String state,
    required String paths,
    required String images,
  }) async {
    final done = await act(() async {
      value = await _client.updateSecurityOrigin(
        state: state,
        paths: entries(paths),
        imagePrefixes: entries(images),
      );
    });
    if (done) await programs.refresh();
    return done;
  }

  Future<bool> accept(String reason) async {
    accepted = null;
    final done = await act(() async {
      accepted = await _client.acceptSecurityOrigin(reason.trim());
    });
    if (done) await refresh();
    return done;
  }

  @override
  void dispose() {
    programs.dispose();
    super.dispose();
  }
}
