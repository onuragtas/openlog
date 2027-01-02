// Proving again who holds this phone, before it may make a sensitive change
// (docs/contracts/api.md "Step-up on a device", D-181).
//
// A device session lives for months, so the server refuses it what would do
// harm in the wrong hands, until the person has entered the password again and
// the second factor if they have one. That holds for ten minutes, on this
// device and in this organization. What makes something that outlives them (a
// key, an invitation, a new role) is asked about each time (D-198), and the
// client sends the answer along with that one request. The server decides; what is here only says
// beforehand whether it can work.
import 'api/client.dart';
import 'api/schema.g.dart';
import 'session.dart';

enum StepUpOffer {
  /// The server asks for the password when it is needed.
  offered,

  /// An older server, which keeps these changes to a browser.
  olderServer,

  /// The account has no password: its proof is at the identity provider, which
  /// only a browser reaches.
  noPassword,
}

StepUpOffer stepUpOffer(Me? me) => switch (me?.stepUp) {
  null => StepUpOffer.olderServer,
  StepUp(available: false) => StepUpOffer.noPassword,
  _ => StepUpOffer.offered,
};

/// Until when this device is trusted with them, null when it is not.
DateTime? elevatedUntil(Me? me, DateTime now) {
  final until = me?.stepUp?.elevatedUntil;
  return until != null && until.isAfter(now) ? until : null;
}

Me _with(Me me, StepUp state) =>
    Me.fromJson({...me.toJson(), 'step_up': state.toJson()});

/// Confirms with [password] and [code]. Null when it worked.
Future<SessionFailure?> confirmStepUp(
  SessionController session, {
  required String password,
  String code = '',
}) async {
  final client = session.client;
  if (client == null) return const SessionFailure('unexpected', '');
  try {
    final state = await client.stepUp(password: password, code: code);
    final me = session.me;
    if (me != null) session.updateMe(_with(me, state));
    return null;
  } on ApiUnreachable {
    return const SessionFailure('unreachable', '');
  } on ApiException catch (e) {
    return switch (e.code) {
      'wrong_password' => const SessionFailure('stepUpWrongPassword', ''),
      'two_factor_code_wrong' => const SessionFailure('stepUpWrongCode', ''),
      'two_factor_code_required' => const SessionFailure('stepUpNeedsCode', ''),
      _ when e.status == 429 => const SessionFailure('stepUpTooMany', ''),
      _ when e.noSuchEndpoint => const SessionFailure('stepUpOlderServer', ''),
      _ => SessionFailure('refused', e.message),
    };
  }
}

/// Gives the trust back before its time.
Future<SessionFailure?> endStepUp(SessionController session) async {
  try {
    await session.client?.endStepUp();
  } on ApiUnreachable {
    return const SessionFailure('unreachable', '');
  } on ApiException catch (e) {
    return SessionFailure('refused', e.message);
  }
  final me = session.me;
  if (me?.stepUp case final state?) {
    session.updateMe(
      _with(me!, StepUp(available: state.available, elevatedUntil: null)),
    );
  }
  return null;
}

/// Runs a change that a form sends, and turns what went wrong into something
/// to show. The server's own words are kept where it refused the input: they
/// say which field and why, and this app could only say less.
Future<(T?, SessionFailure?)> attempt<T>(Future<T> Function() change) async {
  try {
    return (await change(), null);
  } on ApiUnreachable {
    return (null, const SessionFailure('unreachable', ''));
  } on ApiException catch (e) {
    return (null, changeFailureOf(e));
  } on ApiShapeError catch (e) {
    return (null, SessionFailure('unexpected', e.toString()));
  }
}

SessionFailure changeFailureOf(ApiException e) {
  if (e.code == 'step_up_cancelled' || e.needsStepUp || e.needsConfirmation) {
    return const SessionFailure('stepUpCancelled', '');
  }
  if (e.noSuchEndpoint) return const SessionFailure('serverOlder', '');
  // A server from before D-198 keeps some of these to a browser whatever the
  // phone proves, and says so only in words.
  if (e.status == 403 && e.message.contains('signed-in browser session')) {
    return const SessionFailure('stepUpOlderServer', '');
  }
  return switch (e.status) {
    403 => const SessionFailure('sectionForbidden', ''),
    404 => const SessionFailure('detailGone', ''),
    400 || 409 || 422 || 429 => SessionFailure('refused', e.message),
    _ => SessionFailure('unexpected', e.message),
  };
}
