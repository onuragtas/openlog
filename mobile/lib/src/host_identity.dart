// Whether a host's data is proven to come from it (host-identity.md).
//
// What a host's identity amounts to in one word is computed here, from the
// same fields and by the same rule as web/src/lib/host-identity.ts; the two
// tests share their examples.
import 'api/client.dart';
import 'api/schema.g.dart';
import 'list_controller.dart';
import 'sections.dart';

enum HostIdentityVerdict {
  /// The organization does not check signatures.
  off,

  /// No key is bound to the host.
  none,

  /// Another key signs for the host and waits for a decision.
  pending,
  revoked,

  /// A check failed in the last 24 hours.
  failing,
  verified,

  /// The key is accepted and has not been used since.
  waiting,
}

HostIdentityVerdict hostIdentityVerdict(
  HostIdentityMode mode,
  HostIdentityHost? host,
  DateTime now,
) {
  if (mode == HostIdentityMode.off) return HostIdentityVerdict.off;
  if (host == null) return HostIdentityVerdict.none;
  if (host.otherKeys.any((k) => k.status == 'pending')) {
    return HostIdentityVerdict.pending;
  }
  if (host.status == 'revoked') return HostIdentityVerdict.revoked;
  if (host.failures.any(
    (f) => now.difference(f.lastAt) < const Duration(hours: 24),
  )) {
    return HostIdentityVerdict.failing;
  }
  return host.lastVerifiedAt == null
      ? HostIdentityVerdict.waiting
      : HostIdentityVerdict.verified;
}

/// A fingerprint in groups of four, as the agent prints it.
String groupFingerprint(String fp) =>
    fp.replaceAllMapped(RegExp(r'(.{4})(?=.)'), (m) => '${m[1]} ');

/// The filters of the list, what needs a decision first, as on the web.
const hostIdentityStates = <String>[
  'pending',
  'unapproved',
  'failing',
  'revoked',
  '',
];

/// The hosts with a key, filtered by the server.
class HostIdentitiesController
    extends PagedSectionController<HostIdentityHost> {
  HostIdentitiesController(super.client);

  /// One of [hostIdentityStates].
  String state = 'pending';

  HostIdentityOverview? overview;

  @override
  Future<ListPage<HostIdentityHost>> fetchPage(int offset) async {
    if (offset == 0) overview = await client.hostIdentity();
    final page = await client.hostIdentities(
      state: state,
      q: query,
      cursor: offset == 0 ? null : cursor,
    );
    return ListPage(page.hosts, next: page.nextCursor);
  }
}

/// The overview, or null when the server has no such endpoint: it is older,
/// or runs with static keys. The screens then simply do not show it.
Future<HostIdentityOverview?> hostIdentityOrNull(OpenlogClient client) async {
  try {
    return await client.hostIdentity();
  } on ApiUnreachable {
    rethrow;
  } on ApiException {
    return null;
  } on ApiShapeError {
    return null;
  }
}
