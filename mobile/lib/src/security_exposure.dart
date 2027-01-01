// Which ports of the own public addresses the internet reaches, by a public
// index (docs/contracts/security.md §16, D-187).
import 'api/client.dart';
import 'api/schema.g.dart';
import 'detail.dart';

class SecurityExposureController extends DetailController<SecurityExposure> {
  SecurityExposureController(this._client);

  final OpenlogClient _client;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  bool get endpointMayBeMissing => true;

  @override
  Future<SecurityExposure> fetch() => _client.securityExposure();

  /// Saves and shows what the server made of it. What it refuses is thrown, for
  /// the form to say.
  Future<void> save({
    required bool enabled,
    required List<String> addresses,
    required List<int> allowedPorts,
  }) async {
    value = await _client.updateSecurityExposure(
      enabled: enabled,
      addresses: addresses,
      allowedPorts: allowedPorts,
    );
    notifyListeners();
  }
}

/// Ports as a person writes them, "22, 443"; null when one of them is none. The
/// web reads them the same way (parsePorts in lib/security.ts).
List<int>? parsePorts(String text) {
  final out = <int>{};
  for (final part in text.split(RegExp(r'[\s,;]+'))) {
    if (part.isEmpty) continue;
    final n = RegExp(r'^\d+$').hasMatch(part) ? int.tryParse(part) : null;
    if (n == null || n < 1 || n > 65535) return null;
    out.add(n);
  }
  return out.toList()..sort();
}

/// The open ports of an address, those that are not meant to be open first.
List<(int, bool)> exposedPorts(List<int> ports, List<int> allowed) =>
    [for (final p in ports) (p, allowed.contains(p))]..sort(
      (a, b) =>
          a.$2 == b.$2 ? a.$1.compareTo(b.$1) : (a.$2 ? 1 : 0) - (b.$2 ? 1 : 0),
    );
