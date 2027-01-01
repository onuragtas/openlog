// Reviews of findings with AI: asked for here, done on the server
// (docs/contracts/security-review.md, D-173). What a model wrote may repeat an
// attacker's words, so the screens draw all of it as plain text.
import 'dart:async';

import 'api/client.dart';
import 'api/schema.g.dart';
import 'detail.dart';
import 'list_controller.dart';
import 'databases.dart' show OlderServerList;
import 'security.dart';
import 'session.dart';

/// Every verdict the server knows, the worst first.
const reviewVerdicts = <String>[
  'attack',
  'suspicious',
  'likely_authorized',
  'false_positive',
  'unclear',
];

bool reviewIsRunning(SecurityReview? r) =>
    r?.status == SecurityReviewStatus.queued ||
    r?.status == SecurityReviewStatus.running;

/// The reviews of one finding. Polls while one is running and only then.
class SecurityReviewsController extends DetailController<SecurityReviewList> {
  SecurityReviewsController(
    this._client,
    this.findingId, {
    this.poll = const Duration(seconds: 3),
  });

  final OpenlogClient _client;
  final String findingId;
  final Duration poll;

  Timer? _timer;
  bool _disposed = false;
  bool busy = false;

  /// Reviews whose suggested note was added here.
  final added = <String>{};

  /// What was sent, by review, once somebody opened it.
  final sent = <String, List<SecurityReviewStep>>{};

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  SecurityReview? get newest {
    final all = value?.reviews ?? const <SecurityReview>[];
    return all.isEmpty ? null : all.first;
  }

  bool get limited => value != null && value!.usedToday >= value!.dailyLimit;

  /// Why nobody would take a review now; empty when somebody would.
  String get problem => (value?.active ?? false) ? value?.problem ?? '' : '';

  bool get canAsk =>
      (value?.active ?? false) &&
      problem.isEmpty &&
      !busy &&
      !limited &&
      !reviewIsRunning(newest);

  @override
  Future<SecurityReviewList> fetch() => _client.securityReviews(findingId);

  @override
  Future<void> refresh() async {
    _timer?.cancel();
    await super.refresh();
    _schedule();
  }

  void _schedule() {
    _timer?.cancel();
    if (!_disposed && reviewIsRunning(newest)) _timer = Timer(poll, refresh);
  }

  Future<void> ask() => _act(() async {
    value = await _client.requestSecurityReview(findingId);
    _schedule();
  });

  /// Reads what was sent; every read is an audit event, so it is kept.
  Future<void> showSent(String id) => _act(() async {
    sent[id] ??= (await _client.securityReview(findingId, id)).steps ?? [];
  });

  Future<bool> addNote(SecurityReview r) async {
    final n = r.suggestedNote;
    if (n == null) return false;
    await _act(() async {
      await _client.addSecurityReviewNote(
        scope: n.scope.wire,
        scopeValue: n.scopeValue,
        text: n.text,
        suggested: true,
      );
      added.add(r.id);
    });
    return added.contains(r.id);
  }

  Future<void> _act(Future<void> Function() call) async {
    if (busy) return;
    busy = true;
    failure = null;
    notifyListeners();
    try {
      await call();
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      // Off, running already or at the limit: the server says which.
      failure = e.status == 409 || e.status == 429
          ? SessionFailure('unexpected', e.message)
          : securityFailureOf(e);
    } on ApiShapeError catch (e) {
      failure = SessionFailure('unexpected', e.toString());
    } finally {
      busy = false;
      if (!_disposed) notifyListeners();
    }
  }

  @override
  void notifyListeners() {
    if (!_disposed) super.notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    _timer?.cancel();
    super.dispose();
  }
}

/// Whether reviews run, for the page that says what watches the hosts.
class SecurityReviewSettingsController
    extends DetailController<SecurityReviewSettings> {
  SecurityReviewSettingsController(this._client);

  final OpenlogClient _client;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  /// Somebody is at the server and waits for the page to see it: a sign-in, an
  /// installation, a test. The web has the same in api/security-review.ts.
  bool get waiting {
    final own = value?.provider == 'own' ? value?.own : null;
    return own != null &&
        (own.problem.isNotEmpty ||
            own.reviewers.any(
              (r) => r.test != null && r.test!.finishedAt == null,
            ));
  }

  int _asked = 0;

  /// An answer that a later question overtook is dropped: read before a change
  /// was saved, it would take the form back to what it was.
  @override
  Future<SecurityReviewSettings> fetch() async {
    final n = ++_asked;
    final answer = await _client.securityReviewSettings();
    return n == _asked ? answer : value ?? answer;
  }
}

/// What people asked Claude in Telegram chats. Read-only: questions are asked
/// there.
class SecurityQuestionsController extends PagedListController<SecurityQuestion>
    with OlderServerList<SecurityQuestion> {
  SecurityQuestionsController(this._client) : super(sort: 'asked');

  final OpenlogClient _client;

  /// What was sent, by question, once somebody opened it.
  final sent = <String, List<SecurityReviewStep>>{};
  bool busy = false;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<ListPage<SecurityQuestion>> fetchPage(int offset) =>
      readOrNotOffered(() async {
        final page = await _client.securityQuestions(
          limit: limit,
          offset: offset,
        );
        return ListPage(page.questions, hasMore: page.hasMore);
      });

  /// Reads what was sent; every read is an audit event, so it is kept.
  Future<void> showSent(String id) async {
    if (busy) return;
    busy = true;
    failure = null;
    notifyListeners();
    try {
      sent[id] ??= (await _client.securityQuestion(id)).steps ?? [];
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      failure = securityFailureOf(e);
    } on ApiShapeError catch (e) {
      failure = SessionFailure('unexpected', e.toString());
    } finally {
      busy = false;
      notifyListeners();
    }
  }
}
