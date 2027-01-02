// Single sign-on settings on a phone: what each page sends, and what it must
// not quietly change.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/sso.dart';
import 'package:openlog_mobile/src/ui/sso_connection_screen.dart';
import 'package:openlog_mobile/src/ui/sso_pages.dart';
import 'package:openlog_mobile/src/ui/sso_tab.dart';

import 'phone.dart';
import 'setup_harness.dart';

const _at = '2026-09-01T00:00:00.000000000Z';

Map<String, Object?> oidc({
  String id = 'c1',
  bool enforce = false,
  bool enabled = true,
  bool tested = true,
  List<String> breakGlass = const ['u7'],
}) => {
  'id': id,
  'protocol': 'oidc',
  'name': id == 'c1' ? 'Okta' : '',
  'enabled': enabled,
  'default': id == 'c1',
  'oidc': {
    'issuer': 'https://idp.example.com',
    'client_id': 'abc',
    'scopes': ['groups'],
    'require_email_verified': true,
    'client_secret_set': true,
  },
  'saml': null,
  'email_attribute': 'mail',
  'name_attribute': '',
  'groups_attribute': 'groups',
  'jit_enabled': true,
  'default_role': 'member',
  'session_max_age_seconds': 36000,
  'logout_redirect_allowlist': ['/goodbye'],
  'allow_external_invitations': false,
  'enforce': enforce,
  'break_glass_user_ids': breakGlass,
  'config_version': 3,
  'tested': tested,
  'last_test': {
    'at': _at,
    'ok': true,
    'current': false,
    'error': '',
    'details': {
      'email': 'ada@example.com',
      'role': 'admin',
      'groups': ['sre', 'dev'],
    },
  },
  'health': {
    'status': 'warning',
    'message': 'the signing certificate ends in 5 days',
    'checked_at': _at,
    'next_at': null,
    'failures': 0,
    'metadata_valid_until': null,
  },
  'created_at': _at,
  'updated_at': _at,
};

Map<String, Object?> saml() => {
  ...oidc(id: 'c2'),
  'protocol': 'saml',
  'oidc': null,
  'saml': {
    'idp_metadata_url': 'https://idp.example.com/metadata',
    'idp_entity_id': 'https://idp.example.com/entity',
    'idp_sso_url': 'https://idp.example.com/sso',
    'idp_slo_url': null,
    'idp_certificates': ['ab' * 32],
    'idp_cert_not_after': '2027-03-01T00:00:00Z',
    'allow_idp_initiated': false,
    'relay_state_allowlist': <String>[],
    'sign_authn_requests': true,
    'metadata_signing_certificates': ['cd' * 32],
    'allow_unsigned_metadata': true,
    'pending_metadata': {
      'digest': 'digest-1',
      'reason': 'signer_changed',
      'detected_at': _at,
      'idp_certificates': ['ef' * 32],
      'idp_sso_url': 'https://idp.example.com/sso2',
      'idp_slo_url': null,
      'signer_certificate': '01' * 32,
    },
  },
};

Map<String, Object?> state(
  List<Map<String, Object?>> connections, {
  Map<String, Object?>? one,
  bool scim = true,
}) => {
  'available': true,
  'secrets_encrypted': true,
  'scim_enabled': scim,
  'email_verification_available': true,
  'domain_email_local_parts': ['admin', 'postmaster'],
  'service_provider': {
    'oidc_redirect_uri': 'https://apm.example.com/api/v1/sso/oidc/callback',
    'oidc_post_logout_redirect_uri': 'https://apm.example.com/out',
    'oidc_backchannel_logout_uri': one == null
        ? null
        : 'https://x.example/back',
    'oidc_frontchannel_logout_uri': one == null
        ? null
        : 'https://x.example/front',
    'scim_base_url': 'https://apm.example.com/api/scim/v2',
    'saml_entity_id': one?['protocol'] == 'saml' ? 'urn:openlog' : null,
    'saml_acs_url': one?['protocol'] == 'saml' ? 'https://x.example/acs' : null,
    'saml_slo_url': null,
    'saml_slo_soap_url': null,
    'saml_metadata_url': one?['protocol'] == 'saml'
        ? 'https://x.example/metadata'
        : null,
    'saml_certificate_pem': null,
  },
  'connection': one,
  'connections': connections,
};

Map<String, Object?> domain(
  String id,
  String name, {
  bool verified = true,
  String? sentTo,
}) => {
  'id': id,
  'domain': name,
  'verified': verified,
  'verified_at': verified ? _at : null,
  'verification_method': verified ? 'dns_txt' : null,
  'dns_record': {
    'type': 'TXT',
    'name': '_openlog-verification.$name',
    'value': 'openlog-domain-verification=${'a' * 40}',
  },
  'email_address': sentTo,
  'email_expires_at': null,
  'last_checked_at': null,
  'connection_id': null,
  'created_at': _at,
};

class SsoServer extends SetupServer {
  SsoServer({
    List<Map<String, Object?>>? connections,
    super.elevated = true,
    super.stepUp,
    super.browser,
    super.confirmEach,
    bool scim = true,
    String role = 'owner',
  }) : super((r) {
         final all = connections ?? [oidc(), saml()];
         final path = r.url.path.replaceFirst('/api/v1/', '');
         final id = RegExp(r'^sso/connections/(\w+)').firstMatch(path)?[1];
         final one = all.where((c) => c['id'] == id).firstOrNull;
         return switch ((r.method, path)) {
           ('GET', 'sso/domains') => (
             200,
             {
               'domains': [
                 domain('d1', 'example.com'),
                 domain(
                   'd2',
                   'a-rather-long-name.example.org',
                   verified: false,
                 ),
               ],
             },
           ),
           ('POST', 'sso/domains/d2/verify') => (
             200,
             domain(
               'd2',
               'a-rather-long-name.example.org',
               verified: false,
               sentTo: 'postmaster@a-rather-long-name.example.org',
             ),
           ),
           ('DELETE', _) => (204, null),
           ('GET', 'scim/tokens') => (
             200,
             {
               'tokens': [
                 {
                   'id': 't1',
                   'name': 'Okta',
                   'prefix': 'ols_abcd',
                   'created_by_email': 'ada@example.com',
                   'created_at': _at,
                   'last_used_at': null,
                   'expires_at': null,
                   'revoked_at': null,
                 },
               ],
               'base_url': 'https://apm.example.com/api/scim/v2',
               'enabled': true,
             },
           ),
           ('POST', 'scim/tokens') => (
             201,
             {
               'token': {
                 'id': 't2',
                 'name': 'New',
                 'prefix': 'ols_new',
                 'created_by_email': '',
                 'created_at': _at,
                 'last_used_at': null,
                 'expires_at': null,
                 'revoked_at': null,
               },
               'secret': 'ols_shown_once',
             },
           ),
           ('GET', 'members') => (
             200,
             {
               'members': [
                 for (final (id, mail, role) in [
                   ('u1', 'ada@example.com', 'owner'),
                   ('u7', 'grace@example.com', 'owner'),
                   ('u9', 'member@example.com', 'member'),
                 ])
                   {
                     'user_id': id,
                     'email': mail,
                     'name': '',
                     'role': role,
                     'joined_at': _at,
                   },
               ],
             },
           ),
           (_, _) when path.endsWith('role-mappings') => (
             200,
             {
               'mappings': [
                 {'group': 'sre', 'role': 'admin'},
               ],
             },
           ),
           ('POST', _) when path.endsWith('/test') => (
             200,
             {
               'ok': false,
               'checks': [
                 {'name': 'discovery', 'ok': true, 'message': 'read'},
                 {'name': 'jwks', 'ok': false, 'message': 'no keys'},
               ],
             },
           ),
           ('POST', _) when path.endsWith('/test/start') => (
             200,
             {'redirect_url': 'https://apm.example.com/begin?ticket=t'},
           ),
           ('POST', 'sso/domains') => (
             201,
             domain('d3', 'new.example', verified: false),
           ),
           ('PUT', 'sso/domains/d1') => (200, domain('d1', 'example.com')),
           ('POST', 'sso/connections') => (
             201,
             state(all, one: all.first, scim: scim),
           ),
           _ when path.startsWith('sso/connections') => (
             200,
             state(all, one: one, scim: scim),
           ),
           _ => null,
         };
       }) {
    session.me = Me.fromJson({
      ...meJson(stepUp: session.me!.stepUp!.available),
      'role': role,
    });
    controller = SsoController(client);
  }

  late final SsoController controller;

  Widget get tab => Scaffold(
    body: SsoTab(session: session, controller: controller),
  );

  Widget page(String? id) => SsoConnectionScreen(
    session: session,
    controller: controller,
    connectionId: id,
  );
}

Future<void> _pick(WidgetTester tester, String key, String text) async {
  await tapKey(tester, key);
  await tester.tap(find.text(text).last);
  await tester.pumpAndSettle();
}

void main() {
  for (final (locale, scale) in looks) {
    testWidgets('every page fits a phone ($locale, $scale)', (tester) async {
      final server = SsoServer();
      await server.controller.load();
      final pages = <Widget>[
        server.tab,
        SsoMappingsScreen(
          session: server.session,
          controller: server.controller,
        ),
        SsoEnforcementScreen(
          session: server.session,
          controller: server.controller,
        ),
        SsoScimScreen(session: server.session, controller: server.controller),
      ];
      for (final page in pages) {
        await showOnPhone(tester, server, page, locale: locale, scale: scale);
        await scrollThrough(tester);
      }
      for (final id in [null, 'c1', 'c2']) {
        await showOnPhone(
          tester,
          server,
          KeyedSubtree(key: ValueKey(id), child: server.page(id)),
          locale: locale,
          scale: scale,
        );
        for (var step = 0; step < 4; step++) {
          await tapKey(tester, 'sso-step-$step');
          await scrollThrough(tester);
        }
      }
    });
  }

  testWidgets('looking asks for nothing, changing asks for the password', (
    tester,
  ) async {
    final server = SsoServer(elevated: false);
    await server.controller.load();
    expect(server.controller.failure, isNull);
    await showSetup(tester, server, server.tab);
    expect(find.text('Okta'), findsOneWidget);
    await tapAndBeAsked(tester, 'sso-enabled-c1');
    await confirmPassword(tester);
    // The whole connection goes back, with one thing changed in it. What is
    // stored and never shown is left out, which keeps it.
    final body = server.bodyOf('PUT sso/connections/c1');
    expect(body['enabled'], isFalse);
    expect(body['session_max_age_seconds'], 36000);
    expect(body['default_role'], 'member');
    expect(body['logout_redirect_allowlist'], ['/goodbye']);
    expect(body['allow_external_invitations'], isFalse);
    expect(body['oidc'], {
      'issuer': 'https://idp.example.com',
      'client_id': 'abc',
      'scopes': ['groups'],
      'require_email_verified': true,
    });
  });

  testWidgets('domains: both ways to verify, which connection, and removing', (
    tester,
  ) async {
    final server = SsoServer();
    await server.controller.load();
    await showSetup(tester, server, server.tab);

    await type(tester, 'sso-domain', ' new.example ');
    await tapKey(tester, 'sso-domain-add');
    expect(server.bodyOf('POST sso/domains'), {'domain': 'new.example'});
    await tapKey(tester, 'sso-verify-dns-d2');
    expect(server.bodyOf('POST sso/domains/d2/verify'), {'method': 'dns_txt'});
    await _pick(
      tester,
      'sso-mailbox-d2',
      'postmaster@a-rather-long-name.example.org',
    );
    await tapKey(tester, 'sso-verify-email-d2');
    expect(server.bodyOf('POST sso/domains/d2/verify'), {
      'method': 'email',
      'email_local_part': 'postmaster',
    });
    expect(
      find.text(
        'Verification e-mail sent to '
        'postmaster@a-rather-long-name.example.org.',
      ),
      findsOneWidget,
    );
    await _pick(tester, 'sso-domain-connection-d1', 'SAML 2.0');
    expect(server.bodyOf('PUT sso/domains/d1'), {'connection_id': 'c2'});

    await tapKey(tester, 'sso-domain-remove-d1');
    expect(server.changes, isNot(contains('DELETE sso/domains/d1')));
    await tapKey(tester, 'security-confirm');
    expect(server.changes, contains('DELETE sso/domains/d1'));
  });

  testWidgets('a connection is refreshed, and deleted only when sure', (
    tester,
  ) async {
    final server = SsoServer();
    await server.controller.load();
    await showSetup(tester, server, server.tab);
    await tapKey(tester, 'sso-refresh-c1');
    await tapKey(tester, 'sso-delete-c2');
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();
    expect(server.changes, ['POST sso/connections/c1/refresh']);
    await tapKey(tester, 'sso-delete-c2');
    await tapKey(tester, 'security-confirm');
    expect(server.changes.last, 'DELETE sso/connections/c2');
  });

  testWidgets('a new OIDC connection', (tester) async {
    final server = SsoServer(connections: [oidc()]);
    await server.controller.load();
    await showSetup(tester, server, server.page(null));
    await type(tester, 'sso-name', 'Keycloak');
    await tapKey(tester, 'sso-step-next');
    expect(
      find.text('https://apm.example.com/api/v1/sso/oidc/callback'),
      findsOneWidget,
    );
    await tapKey(tester, 'sso-step-next');
    await type(tester, 'sso-issuer', 'https://sso.example.com/realms/x');
    await type(tester, 'sso-client-id', 'openlog');
    await type(tester, 'sso-client-secret', 'a secret');
    await type(tester, 'sso-scopes', 'groups  roles');
    await tapKey(tester, 'sso-step-next');
    await _pick(tester, 'sso-default-role', 'Member');
    await _pick(tester, 'sso-max-age', '8 hours');
    await type(tester, 'sso-logout-redirects', '/bye\n\n /home ');
    await tapKey(tester, 'sso-save');
    expect(server.bodyOf('POST sso/connections'), {
      'protocol': 'oidc',
      'name': 'Keycloak',
      'enabled': true,
      'email_attribute': '',
      'name_attribute': '',
      'groups_attribute': '',
      'jit_enabled': true,
      'default_role': 'member',
      'session_max_age_seconds': 28800,
      'logout_redirect_allowlist': ['/bye', '/home'],
      'allow_external_invitations': true,
      'oidc': {
        'issuer': 'https://sso.example.com/realms/x',
        'client_id': 'openlog',
        'client_secret': 'a secret',
        'scopes': ['groups', 'roles'],
        'require_email_verified': true,
      },
    });
    // What was typed as a secret is gone with the save.
    await tapKey(tester, 'sso-step-2');
    expect(find.text('a secret'), findsNothing);
  });

  testWidgets('who may sign in is confirmed each time', (tester) async {
    final server = SsoServer(
      connections: [oidc()],
      confirmEach: ['PUT sso/connections/c1'],
    );
    await server.controller.load();
    await showSetup(tester, server, server.page('c1'));
    for (final id in ['one', 'two']) {
      await type(tester, 'sso-client-id', id);
      await tapAndBeAsked(tester, 'sso-save');
      await confirmPassword(tester);
      expect(
        (server.bodyOf('PUT sso/connections/c1')['oidc']! as Map)['client_id'],
        id,
      );
    }
  });

  testWidgets('a stored secret is kept, or removed on purpose', (tester) async {
    final server = SsoServer(connections: [oidc()]);
    await server.controller.load();
    await showSetup(tester, server, server.page('c1'));
    await type(tester, 'sso-client-id', 'other');
    await tapKey(tester, 'sso-save');
    Map<Object?, Object?> sent() =>
        server.bodyOf('PUT sso/connections/c1')['oidc']! as Map;
    expect(sent().containsKey('client_secret'), isFalse);
    await tapKey(tester, 'sso-remove-secret');
    await tapKey(tester, 'sso-save');
    expect(sent()['client_secret'], '');
  });

  testWidgets('SAML: what waits for confirmation, and what is sent', (
    tester,
  ) async {
    final server = SsoServer();
    await server.controller.load();
    await showSetup(tester, server, server.page('c2'));
    expect(find.byKey(const Key('sso-pending')), findsOneWidget);
    await tapKey(tester, 'sso-pending-accept');
    expect(server.bodyOf('POST sso/connections/c2/metadata/accept'), {
      'digest': 'digest-1',
    });
    await tapKey(tester, 'sso-idp-initiated');
    await type(tester, 'sso-relay-states', '/hosts');
    await type(tester, 'sso-metadata-cert', 'PEM');
    await tapKey(tester, 'sso-save');
    expect(server.bodyOf('PUT sso/connections/c2')['saml'], {
      'idp_metadata_url': 'https://idp.example.com/metadata',
      'idp_metadata_xml': '',
      'metadata_signing_certificate_pem': 'PEM',
      'allow_unsigned_metadata': true,
      'allow_idp_initiated': true,
      'relay_state_allowlist': ['/hosts'],
      'sign_authn_requests': true,
    });
    await tapKey(tester, 'sso-step-1');
    expect(find.text('https://x.example/acs'), findsOneWidget);
  });

  testWidgets('the checks, and a test sign-in in the browser', (tester) async {
    final opened = <Uri>[];
    final server = SsoServer(
      browser: (a) async {
        opened.add(a);
        return Uri.parse('openlog://sso?error=email_missing');
      },
    );
    await server.controller.load();
    await showSetup(tester, server, server.page('c1'));
    expect(
      find.text('Signed in as ada@example.com with the role Admin.'),
      findsOneWidget,
    );
    expect(find.text('The settings changed since this test.'), findsOneWidget);
    await tapKey(tester, 'sso-check');
    expect(find.text('jwks: no keys'), findsOneWidget);
    await tapKey(tester, 'sso-test-sign-in');
    expect(opened.single.queryParameters['ticket'], 't');
    expect(
      find.textContaining('did not send an e-mail address'),
      findsOneWidget,
    );
  });

  testWidgets('changes are not lost without a word', (tester) async {
    final server = SsoServer();
    await server.controller.load();
    await showSetup(
      tester,
      server,
      Builder(
        builder: (context) => TextButton(
          key: const Key('open'),
          onPressed: () => Navigator.of(
            context,
          ).push(MaterialPageRoute<void>(builder: (_) => server.page('c1'))),
          child: const Text('open'),
        ),
      ),
    );
    await tapKey(tester, 'open');
    await type(tester, 'sso-issuer', 'https://other.example.com');
    expect(find.byKey(const Key('sso-unsaved')), findsOneWidget);
    await tester.pageBack();
    await tester.pumpAndSettle();
    await tapKey(tester, 'unsaved-stay');
    expect(find.byType(SsoConnectionScreen), findsOneWidget);
    await tester.pageBack();
    await tester.pumpAndSettle();
    await tapKey(tester, 'unsaved-leave');
    expect(find.byType(SsoConnectionScreen), findsNothing);
    expect(server.changes, isEmpty);
  });

  testWidgets('enforcing asks first, and keeps the break-glass owners', (
    tester,
  ) async {
    final server = SsoServer(connections: [oidc()]);
    await server.controller.load();
    await showSetup(
      tester,
      server,
      SsoEnforcementScreen(
        session: server.session,
        controller: server.controller,
      ),
    );
    // Owners only: a member cannot get past the identity provider.
    expect(find.byKey(const Key('sso-break-glass-u9')), findsNothing);
    await tapKey(tester, 'sso-break-glass-u1');
    await tapKey(tester, 'sso-enforce');
    expect(server.changes, isEmpty);
    await tapKey(tester, 'sso-enforce-confirm');
    expect(server.bodyOf('PUT sso/connections/c1/enforcement'), {
      'enforce': true,
      'break_glass_user_ids': ['u7', 'u1'],
    });
  });

  testWidgets('enforcing is not offered before it can work', (tester) async {
    Future<FilledButton?> button(SsoServer server) async {
      await server.controller.load();
      await showSetup(
        tester,
        server,
        SsoEnforcementScreen(
          key: UniqueKey(),
          session: server.session,
          controller: server.controller,
        ),
      );
      final b = find.byKey(const Key('sso-enforce'));
      return b.evaluate().isEmpty ? null : tester.widget<FilledButton>(b);
    }

    final ready = await button(SsoServer(connections: [oidc()]));
    expect(ready!.onPressed, isNotNull);
    for (final c in [
      oidc(tested: false),
      oidc(enabled: false),
      oidc(breakGlass: const []),
    ]) {
      expect((await button(SsoServer(connections: [c])))!.onPressed, isNull);
    }
    // An admin sees it and cannot change it.
    expect(
      await button(SsoServer(connections: [oidc()], role: 'admin')),
      isNull,
    );
  });

  testWidgets('mappings are sent whole, of the organization or a connection', (
    tester,
  ) async {
    final server = SsoServer();
    await server.controller.load();
    await showSetup(
      tester,
      server,
      SsoMappingsScreen(session: server.session, controller: server.controller),
    );
    await tapKey(tester, 'sso-mapping-add');
    await type(tester, 'sso-mapping-group-1', ' devs ');
    await tapKey(tester, 'sso-mapping-add'); // stays empty, and is left out
    await tapKey(tester, 'sso-mapping-save');
    expect(server.bodyOf('PUT sso/role-mappings'), {
      'mappings': [
        {'group': 'sre', 'role': 'admin'},
        {'group': 'devs', 'role': 'viewer'},
      ],
    });
    await _pick(tester, 'sso-mapping-scope', 'Okta');
    await tapKey(tester, 'sso-mapping-remove-0');
    await tapKey(tester, 'sso-mapping-save');
    expect(server.bodyOf('PUT sso/connections/c1/role-mappings'), {
      'mappings': <Object>[],
    });
  });

  testWidgets('a SCIM token is shown once', (tester) async {
    final server = SsoServer();
    await server.controller.load();
    await showSetup(
      tester,
      server,
      SsoScimScreen(session: server.session, controller: server.controller),
    );
    await type(tester, 'scim-name', 'Entra');
    await tapKey(tester, 'scim-create');
    expect(server.bodyOf('POST scim/tokens'), {'name': 'Entra'});
    expect(find.text('ols_shown_once'), findsOneWidget);
    await tapKey(tester, 'once-close');
    expect(find.text('ols_shown_once'), findsNothing);
    await tapKey(tester, 'scim-revoke-t1');
    await tapKey(tester, 'key-revoke-confirm');
    expect(server.changes.last, 'DELETE scim/tokens/t1');
  });

  test('SCIM tokens are only asked for when the server has SCIM', () async {
    for (final scim in [false, true]) {
      final server = SsoServer(scim: scim);
      await server.controller.load();
      expect(
        server.requests.where((r) => r.url.path.endsWith('/scim/tokens')),
        hasLength(scim ? 1 : 0),
      );
    }
  });

  testWidgets('an account without a password is told so', (tester) async {
    final server = SsoServer(stepUp: false, elevated: false);
    await server.controller.load();
    await showSetup(tester, server, server.tab);
    expect(find.byKey(const Key('step-up-note')), findsOneWidget);
    // And is not asked for one that does not exist.
    await tapKey(tester, 'sso-refresh-c1');
    expect(find.byKey(const Key('step-up-password')), findsNothing);
    expect(find.byKey(const Key('step-up-no-password')), findsOneWidget);
    await tapKey(tester, 'step-up-close');
    expect(server.changes, ['POST sso/connections/c1/refresh']);
  });
}
