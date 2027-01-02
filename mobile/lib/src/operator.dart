// The operator console (docs/operations/saas.md, D-105, D-202): every
// organization of the installation, for whoever runs it. The server asks a phone
// for the password before any of it, reading included.
import 'api/client.dart';
import 'api/schema.g.dart';
import 'detail.dart';
import 'list_controller.dart';

const operatorStates = ['active', 'trial', 'suspended', 'flagged'];
const operatorSorts = ['created', 'name', 'ingest', 'members', 'last_ingest'];

class OperatorOrgsController extends PagedListController<OperatorOrg> {
  OperatorOrgsController(this.client)
    : super(sort: 'created', ascendingSorts: const {'name'});

  final OpenlogClient client;
  String query = '';
  String plan = '';
  String state = '';
  int total = 0;

  /// The plans to filter by. Without them the filter is not offered.
  List<Plan> plans = const [];

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<ListPage<OperatorOrg>> fetchPage(int offset) async {
    final page = await client.operatorOrgs(
      q: query,
      plan: plan,
      state: state,
      sort: sort,
      dir: dir,
      limit: limit,
      offset: offset,
    );
    total = page.total;
    return ListPage(
      page.organizations,
      hasMore: offset + page.organizations.length < page.total,
    );
  }

  Future<void> loadPlans() async {
    try {
      plans = (await client.plans()).plans;
      notifyListeners();
    } on ApiException {
      // No filter then.
    } on ApiUnreachable {
      // The same.
    } on ApiShapeError {
      // The same.
    }
  }
}

class OperatorFlagsController extends ListController<AbuseFlag> {
  OperatorFlagsController(this.client);

  final OpenlogClient client;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<List<AbuseFlag>> fetch() => client.operatorFlags();
}

class OperatorOrgController extends DetailController<OperatorOrgDetail> {
  OperatorOrgController(this.client, this.orgId);

  final OpenlogClient client;
  final String orgId;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<OperatorOrgDetail> fetch() => client.operatorOrg(orgId);
}

/// Whether the trial of [l] is still running.
bool trialRuns(OrgLifecycle l) =>
    l.trialEndsAt != null && l.trialEndedAt == null;
