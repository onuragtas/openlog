// The libraries applications run with, and what is known to be wrong with them
// (apm.md §14): the web's Libraries tab and its Applications list.
import 'api/client.dart';
import 'api/schema.g.dart';
import 'list_controller.dart';

const appVulnSorts = ['priority', 'severity', 'score', 'epss', 'package'];
const servicePackageSorts = ['name', 'ecosystem', 'hosts'];

/// The page of an advisory at osv.dev, where the catalog comes from.
Uri osvLink(String id) =>
    Uri.parse('https://osv.dev/vulnerability/${Uri.encodeComponent(id)}');

/// "1.0.0, 1.1.0 → 1.2.0", or what is installed alone when no fix is known.
String libraryUpgradeText(ServiceVuln v) {
  final installed = v.versions.join(', ');
  return v.fixedIn.isEmpty ? installed : '$installed → ${v.fixedIn}';
}

class AppVulnerabilitiesController extends PagedListController<ServiceVuln> {
  AppVulnerabilitiesController(this._client, {this.service = ''})
    : super(
        sort: 'priority',
        dir: 'asc',
        ascendingSorts: const {'priority', 'severity', 'package', 'service'},
      );

  final OpenlogClient _client;

  /// One service, or empty for all of them.
  final String service;

  String severity = '';

  /// Of the whole list, whatever the severity picked.
  Map<String, int> severityCounts = const {};

  /// A server older than this list has no such endpoint, which is not a failure.
  bool notOffered = false;

  @override
  String get forbiddenKind => 'sectionForbidden';

  Future<void> pick(String severity) {
    this.severity = severity;
    return refresh();
  }

  @override
  Future<ListPage<ServiceVuln>> fetchPage(int offset) async {
    try {
      final page = await _client.serviceVulnerabilities(
        service: service,
        severity: severity,
        sort: sort,
        dir: dir,
        limit: limit,
        offset: offset,
      );
      notOffered = false;
      severityCounts = page.severityCounts;
      return ListPage(page.findings, hasMore: page.hasMore);
    } on ApiException catch (e) {
      if (!e.noSuchEndpoint) rethrow;
      notOffered = true;
      return const ListPage([]);
    }
  }
}

class ServicePackagesController extends PagedListController<ServicePackage> {
  ServicePackagesController(this._client, this.service)
    : super(
        sort: 'name',
        dir: 'asc',
        ascendingSorts: const {'name', 'ecosystem'},
      );

  final OpenlogClient _client;
  final String service;
  String query = '';

  /// What the list comes from. Empty means that the service never said what it
  /// runs with, which must not read as "nothing is wrong".
  List<ServicePackageReport> reports = const [];
  bool notOffered = false;

  @override
  String get forbiddenKind => 'servicesForbidden';

  Future<void> search(String text) {
    query = text;
    return refresh();
  }

  @override
  Future<ListPage<ServicePackage>> fetchPage(int offset) async {
    try {
      final page = await _client.servicePackages(
        service,
        q: query.trim(),
        sort: sort,
        dir: dir,
        limit: limit,
        offset: offset,
      );
      notOffered = false;
      reports = page.reports;
      return ListPage(page.packages, hasMore: page.hasMore);
    } on ApiException catch (e) {
      if (!e.noSuchEndpoint) rethrow;
      notOffered = true;
      return const ListPage([]);
    }
  }
}
