// What binds a single sign-on to this app (docs/contracts/api.md "Single
// sign-on on a device", D-202).
//
// Any app on the phone can claim openlog:// for itself, so the address that
// ends the sign-in is taken to be readable by others. It carries a code that is
// worth nothing without [verifier], which never leaves this object before the
// exchange and is not stored.
import 'dart:convert';
import 'dart:math';

import 'package:crypto/crypto.dart';

class SsoSecret {
  SsoSecret._(this.verifier);

  factory SsoSecret() {
    final random = Random.secure();
    return SsoSecret._(
      _plain([for (var i = 0; i < 32; i++) random.nextInt(256)]),
    );
  }

  final String verifier;

  /// What the server gets beforehand.
  String get challenge => _plain(sha256.convert(ascii.encode(verifier)).bytes);

  static String _plain(List<int> bytes) =>
      base64Url.encode(bytes).replaceAll('=', '');
}

/// A link from an e-mail of openlog, or the code in it.
enum MailLinkKind { invitation, verifyEmail, verifyDomain }

class MailLink {
  const MailLink(this.kind, this.token, this.server);

  final MailLinkKind kind;
  final String token;

  /// The server it was sent from. Null for a code without its address.
  final String? server;

  /// Reads what somebody pasted, or null when it is neither.
  static MailLink? parse(String input) {
    final text = input.trim();
    if (_kindOf(text) case final kind?) return MailLink(kind, text, null);
    final uri = Uri.tryParse(text);
    if (uri == null || !(uri.isScheme('https') || uri.isScheme('http'))) {
      return null;
    }
    for (final part in [uri.fragment, uri.query]) {
      final String? token;
      try {
        token = Uri.splitQueryString(part)['token'];
      } on ArgumentError {
        continue; // a percent sign that encodes nothing
      }
      final kind = token == null ? null : _kindOf(token);
      if (kind == null) continue;
      final page = switch (kind) {
        MailLinkKind.invitation => '/invite',
        MailLinkKind.verifyEmail => '/verify-email',
        MailLinkKind.verifyDomain => '/sso/verify-domain',
      };
      if (!uri.path.endsWith(page)) return null;
      return MailLink(
        kind,
        token!,
        Uri(
          scheme: uri.scheme,
          host: uri.host,
          port: uri.hasPort ? uri.port : null,
          path: uri.path.substring(0, uri.path.length - page.length),
        ).toString(),
      );
    }
    return null;
  }

  static final _code = RegExp(r'^(oli|olv|oldv)_[A-Za-z0-9_-]{16,128}$');

  static MailLinkKind? _kindOf(String token) =>
      switch (_code.firstMatch(token)?.group(1)) {
        'oli' => MailLinkKind.invitation,
        'olv' => MailLinkKind.verifyEmail,
        'oldv' => MailLinkKind.verifyDomain,
        _ => null,
      };
}
