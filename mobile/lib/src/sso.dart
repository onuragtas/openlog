// Single sign-on: the connections, the domains that use them, whether it is
// enforced, which group becomes which role, and the SCIM tokens. What the web's
// settings tab does, with the same endpoints.
import 'package:flutter/foundation.dart';

import 'api/client.dart';
import 'api/schema.g.dart';
import 'session.dart';
import 'step_up.dart';

class SsoController extends ChangeNotifier {
  SsoController(this.client);

  final OpenlogClient client;

  SSOState? state;
  List<SSODomain> domains = const [];
  List<SCIMToken> scimTokens = const [];
  String scimBaseUrl = '';

  bool loading = false;
  SessionFailure? failure;

  Future<void> load() async {
    loading = true;
    failure = null;
    notifyListeners();
    final (_, failed) = await attempt(_read);
    failure = failed?.kind == 'sectionForbidden'
        ? const SessionFailure('ssoForbidden', '')
        : failed;
    loading = false;
    notifyListeners();
  }

  Future<void> _read() async {
    state = await client.ssoConnections();
    domains = (await client.ssoDomains()).domains;
    // Only when the server has SCIM at all: asking otherwise would be a
    // 404 that says nothing about this organization.
    if (state?.scimEnabled ?? false) {
      final page = await client.scimTokens();
      scimTokens = page.tokens;
      scimBaseUrl = page.baseUrl;
    } else {
      scimTokens = const [];
    }
  }

  /// Runs a change and reads everything again: one thing here decides another,
  /// such as whether single sign-on can be enforced.
  Future<T> change<T>(Future<T> Function() send) async {
    final result = await send();
    final (_, failed) = await attempt(_read);
    failure = failed;
    notifyListeners();
    return result;
  }

  SSOConnection? connection(String id) {
    for (final c in state?.connections ?? const <SSOConnection>[]) {
      if (c.id == id) return c;
    }
    return null;
  }
}

/// A connection by its name, or by its protocol when it has none.
String ssoConnectionLabel(SSOConnection c) => c.name.isNotEmpty
    ? c.name
    : c.protocol == SSOConnectionProtocol.oidc
    ? 'OpenID Connect'
    : 'SAML 2.0';

/// Whether the sign-ins of [d] use connection [id]. A domain without one of its
/// own uses the default, which is the first.
bool ssoRoutesTo(SSODomain d, List<SSOConnection> connections, String id) =>
    (d.connectionId ?? (connections.isEmpty ? null : connections.first.id)) ==
    id;

/// What sends the settings of [c] back unchanged but for [enabled]. The stored
/// secret, metadata and pinned certificate stay because they are left out.
Map<String, Object?> ssoConnectionInput(
  SSOConnection c, {
  required bool enabled,
}) => (SsoDraft.of(c)..enabled = enabled).toInput(c);

const ssoMaxAges = [0, 3600, 8 * 3600, 24 * 3600, 7 * 24 * 3600];

List<String> _lines(String text) => [
  for (final line in text.split('\n'))
    if (line.trim().isNotEmpty) line.trim(),
];

/// The form of a connection. Secrets in it are what somebody typed; what is
/// stored never comes back.
class SsoDraft {
  SsoDraft();

  factory SsoDraft.of(SSOConnection? c) {
    final d = SsoDraft();
    if (c == null) return d;
    return d
      ..protocol = c.protocol
      ..name = c.name
      ..enabled = c.enabled
      ..issuer = c.oidc?.issuer ?? ''
      ..clientId = c.oidc?.clientId ?? ''
      ..scopes = (c.oidc?.scopes ?? const []).join(' ')
      ..requireEmailVerified = c.oidc?.requireEmailVerified ?? true
      ..metadataUrl = c.saml?.idpMetadataUrl ?? ''
      ..allowUnsignedMetadata = c.saml?.allowUnsignedMetadata ?? false
      ..allowIdpInitiated = c.saml?.allowIdpInitiated ?? false
      ..relayStates = (c.saml?.relayStateAllowlist ?? const []).join('\n')
      ..signRequests = c.saml?.signAuthnRequests ?? false
      ..emailAttribute = c.emailAttribute
      ..nameAttribute = c.nameAttribute
      ..groupsAttribute = c.groupsAttribute
      ..jit = c.jitEnabled
      ..defaultRole = c.defaultRole.wire
      ..maxAge = c.sessionMaxAgeSeconds
      ..logoutRedirects = c.logoutRedirectAllowlist.join('\n')
      ..allowExternalInvitations = c.allowExternalInvitations;
  }

  SSOConnectionProtocol protocol = SSOConnectionProtocol.oidc;
  String name = '';
  bool enabled = true;
  String issuer = '';
  String clientId = '';
  String clientSecret = '';
  bool removeSecret = false;
  String scopes = '';
  bool requireEmailVerified = true;
  String metadataUrl = '';
  String metadataXml = '';
  String metadataSigningCert = '';
  bool allowUnsignedMetadata = false;
  bool allowIdpInitiated = false;
  String relayStates = '';
  bool signRequests = false;
  String emailAttribute = '';
  String nameAttribute = '';
  String groupsAttribute = '';
  bool jit = true;
  String defaultRole = 'viewer';
  int maxAge = 0;
  String logoutRedirects = '';
  bool allowExternalInvitations = true;

  Map<String, Object?> toInput(SSOConnection? stored) {
    final oidc = protocol == SSOConnectionProtocol.oidc;
    // Left out, a stored secret stays; empty, it goes.
    final secret = removeSecret
        ? ''
        : clientSecret.isNotEmpty
        ? clientSecret
        : stored?.protocol == SSOConnectionProtocol.oidc
        ? null
        : '';
    return {
      'protocol': protocol.wire,
      'name': name,
      'enabled': enabled,
      'email_attribute': emailAttribute,
      'name_attribute': nameAttribute,
      'groups_attribute': groupsAttribute,
      'jit_enabled': jit,
      'default_role': defaultRole,
      'session_max_age_seconds': maxAge,
      'logout_redirect_allowlist': _lines(logoutRedirects),
      'allow_external_invitations': allowExternalInvitations,
      if (oidc)
        'oidc': {
          'issuer': issuer.trim(),
          'client_id': clientId.trim(),
          'client_secret': ?secret,
          'scopes': [
            for (final s in scopes.split(RegExp(r'\s+')))
              if (s.isNotEmpty) s,
          ],
          'require_email_verified': requireEmailVerified,
        }
      else
        'saml': {
          'idp_metadata_url': metadataUrl.trim(),
          'idp_metadata_xml': metadataXml.trim(),
          if (metadataSigningCert.trim().isNotEmpty)
            'metadata_signing_certificate_pem': metadataSigningCert.trim(),
          'allow_unsigned_metadata': allowUnsignedMetadata,
          'allow_idp_initiated': allowIdpInitiated,
          'relay_state_allowlist': allowIdpInitiated
              ? _lines(relayStates)
              : const <String>[],
          'sign_authn_requests': signRequests,
        },
    };
  }

  /// To tell whether something was changed.
  String get fingerprint => [
    '${toInput(null)}',
    clientSecret,
    relayStates,
    '$removeSecret',
  ].join('\x00');
}

/// Whether a group may be mapped twice, or a row is half filled in, is the
/// server's to say; what is left out here is only an empty row.
List<SSORoleMapping> ssoFilledMappings(List<(String, String)> rows) => [
  for (final (group, role) in rows)
    if (group.trim().isNotEmpty)
      SSORoleMapping(
        group: group.trim(),
        role: SSORoleMappingRole.fromJson(role, 'role'),
      ),
];
