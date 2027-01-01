// Host identity: the verdict, which has to be the web's
// (web/src/lib/host-identity.test.ts has the same examples), the list and an
// older server.
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/client.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/host_identity.dart';
import 'package:openlog_mobile/src/ui/host_identity_screen.dart';

import 'fake_server.dart';

final now = DateTime.parse('2027-01-01T12:00:00Z');

Map<String, Object?> key(String status) => {
  'fingerprint': 'cd' * 32,
  'status': status,
  'requests': 1,
  'first_seen_at': '2027-01-01T10:00:00Z',
  'last_seen_at': '2027-01-01T11:00:00Z',
  'last_address': '',
};

Map<String, Object?> failure(String at) => {
  'reason': 'unsigned',
  'requests': 1,
  'first_at': at,
  'last_at': at,
  'last_address': '',
};

Map<String, Object?> host([Map<String, Object?> over = const {}]) => {
  'host_id': 'h1',
  'host_name': 'web-1',
  'fingerprint': 'ab' * 32,
  'status': 'active',
  'enrolled_at': '2026-12-01T00:00:00Z',
  'enrolled_from': '',
  'last_verified_at': '2027-01-01T11:59:00Z',
  'approved_at': null,
  'approved_by_email': null,
  'revoked_at': null,
  'other_keys': <Object>[],
  'failures': <Object>[],
  ...over,
};

Map<String, Object?> overview = {
  'mode': 'enforce',
  'counts': {
    'active': 2,
    'revoked': 0,
    'pending': 1,
    'failing': 1,
    'unenrolled': 0,
  },
};

void main() {
  test('the host page shows the card only when somebody has to look', () {
    bool card(String mode, Map<String, Object?>? h) =>
        hostIdentityNeedsAttention(
          HostIdentityMode.fromJson(mode, 'mode'),
          h == null ? null : HostIdentityHost.fromJson(h),
        );
    expect(card('enforce', host()), isFalse);
    expect(card('observe', null), isFalse);
    expect(card('enforce', host({'status': 'revoked'})), isTrue);
    expect(
      card(
        'observe',
        host({
          'other_keys': [key('pending')],
        }),
      ),
      isTrue,
    );
    // Its passwords wait for somebody to approve it here.
    expect(card('observe', host({'passwords_allowed': false})), isTrue);
    expect(card('off', host({'passwords_allowed': false})), isFalse);
  });

  group('the verdict', () {
    final cases = <(HostIdentityVerdict, String, Map<String, Object?>?)>[
      (
        HostIdentityVerdict.off,
        'off',
        host({
          'other_keys': [key('pending')],
        }),
      ),
      (HostIdentityVerdict.none, 'observe', null),
      (HostIdentityVerdict.verified, 'enforce', host()),
      (
        HostIdentityVerdict.verified,
        'observe',
        host({
          'other_keys': [key('rejected'), key('replaced')],
        }),
      ),
      (
        HostIdentityVerdict.verified,
        'observe',
        host({
          'failures': [failure('2026-12-31T11:59:00Z')],
        }),
      ),
      (
        HostIdentityVerdict.failing,
        'observe',
        host({
          'failures': [failure('2026-12-31T12:01:00Z')],
        }),
      ),
      (
        HostIdentityVerdict.pending,
        'enforce',
        host({
          'status': 'revoked',
          'other_keys': [key('pending')],
        }),
      ),
      (
        HostIdentityVerdict.revoked,
        'enforce',
        host({
          'status': 'revoked',
          'failures': [failure('2027-01-01T11:00:00Z')],
        }),
      ),
      (
        HostIdentityVerdict.waiting,
        'enforce',
        host({'last_verified_at': null}),
      ),
    ];
    for (final (i, (want, mode, h)) in cases.indexed) {
      test('$i: ${want.name}', () {
        expect(
          hostIdentityVerdict(
            HostIdentityMode.fromJson(mode, ''),
            h == null ? null : HostIdentityHost.fromJson(h),
            now,
          ),
          want,
        );
      });
    }
  });

  test('a fingerprint is read in groups', () {
    expect(groupFingerprint('abcdef0123'), 'abcd ef01 23');
  });

  test('what waits for a decision is listed first, by the server', () async {
    final server = await FakeServer.start((req, seen) {
      if (seen.path.endsWith('/hosts')) {
        final next = seen.query.contains('cursor=h1') ? null : 'h1';
        writeJson(req, 200, {
          'hosts': [
            host({'host_id': next == null ? 'h2' : 'h1'}),
          ],
          'next_cursor': next,
        });
      } else {
        writeJson(req, 200, overview);
      }
    });
    addTearDown(server.stop);
    final c = HostIdentitiesController(
      OpenlogClient(baseUrl: server.baseUrl)..token = 'olm_x',
    );
    addTearDown(c.dispose);

    await c.refresh();
    await c.loadMore();

    expect(c.overview!.counts.pending, 1);
    expect(c.items.map((h) => h.hostId), ['h1', 'h2']);
    expect(server.requests.map((r) => '${r.path}?${r.query}'), [
      '/api/v1/host-identity?',
      '/api/v1/host-identity/hosts?limit=50&state=pending',
      '/api/v1/host-identity/hosts?limit=50&state=pending&cursor=h1',
    ]);
  });

  test(
    'an older server has no host identity, and that is not an error',
    () async {
      final server = await FakeServer.start(
        (req, _) => writeJson(req, 404, {
          'error': {'code': 'not_found', 'message': 'not found'},
        }),
      );
      addTearDown(server.stop);
      expect(
        await hostIdentityOrNull(
          OpenlogClient(baseUrl: server.baseUrl)..token = 'olm_x',
        ),
        isNull,
      );
    },
  );
}
