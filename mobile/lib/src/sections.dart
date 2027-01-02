// The sections that are a list of things with a search box.
//
// One file, because they are one shape: fetch a page, keep the rows, let
// ListController handle what happens when the request fails. A section that
// needs more than that -- alerts can be acknowledged, dashboards run queries --
// has a file of its own.
import 'package:flutter/foundation.dart';

import 'alerts.dart';
import 'anomalies.dart';
import 'account.dart';
import 'api/client.dart';
import 'audit.dart';
import 'cloud.dart';
import 'api/schema.g.dart';
import 'app_libraries.dart';
import 'dashboards.dart';
import 'databases.dart';
import 'detail.dart';
import 'agents.dart';
import 'discovery.dart';
import 'fields.dart';
import 'fleet_policy.dart';
import 'host_identity.dart';
import 'errors.dart';
import 'integration_settings.dart';
import 'keys.dart';
import 'kubernetes.dart';
import 'list_controller.dart';
import 'logs.dart';
import 'machines.dart';
import 'members.dart';
import 'mute_schedule.dart';
import 'session.dart';
import 'step_up.dart';
import 'volume.dart';
import 'sso.dart';
import 'usage.dart';
import 'version.dart';
import 'overview.dart';
import 'oql.dart';
import 'query.dart';
import 'analytics.dart';
import 'rum.dart';
import 'sampling.dart';
import 'security.dart';
import 'security_learning.dart';
import 'security_operations.dart';
import 'security_origin.dart';
import 'security_review.dart';
import 'security_checks.dart';
import 'security_sensor.dart';
import 'saved_views.dart';
import 'status.dart';
import 'synthetics.dart';
import 'templates.dart';
import 'time_range.dart';
import 'services.dart';

/// Every section's controller, for one signed-in client.
///
/// One object rather than thirteen parameters: the shell needs all of them,
/// the app has to dispose all of them, and a list that long threaded through
/// two widgets is a list that will one day be missing an entry.
class Sections {
  Sections({
    required this.client,
    TimeRangeController? range,
    OverviewController? overview,
    HostsController? hosts,
    ContainersController? containers,
    PodsController? pods,
    PodsController Function()? scopedPods,
    KubernetesScope? k8s,
    KubernetesClusterController? k8sCluster,
    KubernetesNodesController? k8sNodes,
    KubernetesWorkloadsController? k8sWorkloads,
    KubernetesEventsController? k8sEvents,
    ServicesController? services,
    DatabasesController? databases,
    DbActivityController Function(String instance)? dbActivity,
    DbQueriesController Function(String instance)? dbQueries,
    DbSessionsController Function(String instance)? dbSessions,
    DbQueryController Function({
      required String instance,
      required String fingerprint,
    })?
    dbQuery,
    SlosController? slos,
    SyntheticsController? synthetics,
    JobsController? jobs,
    VulnWorkController? vulnWork,
    VulnerabilitiesController? vulnerabilities,
    LogsController? logs,
    LogPatternsController? logPatterns,
    VolumeController? logVolume,
    VolumeController? traceVolume,
    SavedViewsController? logViews,
    SavedViewsController? traceViews,
    FieldsController Function(String signal)? fields,
    TracesController? traces,
    MetricsController? metrics,
    RumController? rum,
    VersionController? versionInfo,
    StatusPageController? statusPage,
    CostsController? costs,
    InventoryController? inventory,
    FleetController? fleet,
    IntegrationsController? integrations,
    IntegrationSettingsController Function(String hostId)? integrationSettings,
    CloudConnectionsController? cloud,
    CloudRunsController Function(String id)? cloudRuns,
    ProfilesController? profiles,
    OnboardingController? onboarding,
    SessionsController? sessions,
    AccountController? account,
    OrgController? org,
    PrivacyController? privacy,
    MembersController? members,
    LicenseKeysController? licenseKeys,
    ApiKeysController? apiKeys,
    BrowserKeysController? browserKeys,
    SourceMapsController? sourceMaps,
    AuditController? audit,
    UsageController? usage,
    UsageDetailController? usageDetail,
    StorageController? storage,
    SsoController? sso,
    LogsController Function({
      String traceId,
      String podUid,
      String containerId,
    })?
    scopedLogs,
    DashboardsController? dashboards,
    AlertsController? alerts,
    AnomaliesController? anomalies,
    AlertRulesController? rules,
    AlertChannelsController? channels,
    AlertMutesController? mutes,
    AlertRoutesController? routes,
    AlertCalendarsController? calendars,
    AlertDeliveriesController Function(String channelId)? deliveries,
    ApmAgentsController? agents,
    SamplingController Function()? sampling,
    ErrorInboxController? errors,
    ErrorGroupController Function(ApmErrorGroup group)? errorGroup,
    TemplatesController? templates,
    TemplateSetupController Function(AlertTemplate template, String language)?
    templateSetup,
    QueryController? query,
    OqlSchemaController? oqlSchema,
    OqlValidationController? oqlValidation,
    IncidentController Function(String id)? incident,
    SyntheticDetailController Function(String id)? syntheticDetail,
    TemplatesController Function(String category)? templatesFor,
    ServiceOverviewController Function(String serviceName)? serviceOverview,
    ServiceErrorsController Function(String serviceName)? serviceErrors,
    ServiceTracesController Function(String serviceName)? serviceTraces,
    ServiceMapController Function(String serviceName)? serviceMap,
    ServiceTransactionsController Function(String serviceName)?
    serviceTransactions,
    ServiceDatabasesController Function(String serviceName)? serviceDatabases,
    ServiceDeploymentsController Function(String serviceName)?
    serviceDeployments,
    ServiceAboutController Function(String serviceName)? serviceAbout,
    TraceController Function(String traceId)? trace,
    MetricController Function(String name)? metric,
    RumOverviewController Function(String app)? rumOverview,
    RumPagesController Function(String app)? rumPages,
    RumSessionsController Function(String app)? rumSessions,
    RumReleasesController Function(String app)? rumReleases,
    RumFunnelController Function(String app)? rumFunnel,
    RumCrashesController Function(String app)? rumCrashes,
    AnalyticsController Function(String app)? analytics,
    RumRouteVitalsController Function(
      String app,
      String route,
      String deviceType,
    )?
    rumRouteVitals,
    RumSessionController Function(String sessionId)? rumSession,
    HostController Function(String hostId)? host,
    ContainerController Function(String containerId)? container,
    PodController Function(String podUid)? pod,
    ProfileFunctionsController Function({
      required String service,
      required String type,
      required String environment,
    })?
    profileFunctions,
    ProfileFlameController Function({
      required String service,
      required String type,
      required String environment,
    })?
    profileFlame,
  }) : overview = overview ?? OverviewController(client),
       range = range ?? TimeRangeController(),
       incident = incident ?? ((id) => IncidentController(client, id)),
       syntheticDetail =
           syntheticDetail ?? ((id) => SyntheticDetailController(client, id)),
       templatesFor =
           templatesFor ??
           ((category) => TemplatesController(client)..category = category),
       serviceOverview =
           serviceOverview ??
           ((name) => ServiceOverviewController(client, name)),
       serviceErrors =
           serviceErrors ?? ((name) => ServiceErrorsController(client, name)),
       serviceTraces =
           serviceTraces ?? ((name) => ServiceTracesController(client, name)),
       serviceMap =
           serviceMap ?? ((name) => ServiceMapController(client, name)),
       serviceTransactions =
           serviceTransactions ??
           ((name) => ServiceTransactionsController(client, name)),
       serviceDatabases =
           serviceDatabases ??
           ((name) => ServiceDatabasesController(client, name)),
       serviceDeployments =
           serviceDeployments ??
           ((name) => ServiceDeploymentsController(client, name)),
       serviceAbout =
           serviceAbout ?? ((name) => ServiceAboutController(client, name)),
       trace = trace ?? ((id) => TraceController(client, id)),
       metric = metric ?? ((name) => MetricController(client, name)),
       rumOverview =
           rumOverview ?? ((app) => RumOverviewController(client, app)),
       rumPages = rumPages ?? ((app) => RumPagesController(client, app)),
       rumSessions =
           rumSessions ?? ((app) => RumSessionsController(client, app)),
       rumReleases =
           rumReleases ?? ((app) => RumReleasesController(client, app)),
       rumFunnel = rumFunnel ?? ((app) => RumFunnelController(client, app)),
       rumCrashes = rumCrashes ?? ((app) => RumCrashesController(client, app)),
       analytics = analytics ?? ((app) => AnalyticsController(client, app)),
       rumRouteVitals =
           rumRouteVitals ??
           ((app, route, device) => RumRouteVitalsController(
             client,
             app,
             route,
             deviceType: device,
           )),
       rumSession = rumSession ?? ((id) => RumSessionController(client, id)),
       host = host ?? ((id) => HostController(client, id)),
       container = container ?? ((id) => ContainerController(client, id)),
       pod = pod ?? ((uid) => PodController(client, uid)),
       profileFunctions =
           profileFunctions ??
           (({
             required String service,
             required String type,
             required String environment,
           }) => ProfileFunctionsController(
             client,
             service: service,
             type: type,
             environment: environment,
           )),
       profileFlame =
           profileFlame ??
           (({
             required String service,
             required String type,
             required String environment,
           }) => ProfileFlameController(
             client,
             service: service,
             type: type,
             environment: environment,
           )),
       hosts = hosts ?? HostsController(client),
       containers = containers ?? ContainersController(client),
       pods = pods ?? PodsController(client),
       scopedPods = scopedPods ?? (() => PodsController(client)),
       k8s = k8s ?? KubernetesScope(client),
       k8sCluster = k8sCluster ?? KubernetesClusterController(client),
       k8sNodes = k8sNodes ?? KubernetesNodesController(client),
       k8sWorkloads = k8sWorkloads ?? KubernetesWorkloadsController(client),
       k8sEvents = k8sEvents ?? KubernetesEventsController(client),
       services = services ?? ServicesController(client),
       databases = databases ?? DatabasesController(client),
       dbActivity =
           dbActivity ?? ((instance) => DbActivityController(client, instance)),
       dbQueries =
           dbQueries ?? ((instance) => DbQueriesController(client, instance)),
       dbSessions =
           dbSessions ?? ((instance) => DbSessionsController(client, instance)),
       dbQuery =
           dbQuery ??
           (({required String instance, required String fingerprint}) =>
               DbQueryController(
                 client,
                 instance: instance,
                 fingerprint: fingerprint,
               )),
       slos = slos ?? SlosController(client),
       synthetics = synthetics ?? SyntheticsController(client),
       jobs = jobs ?? JobsController(client),
       vulnWork = vulnWork ?? VulnWorkController(client),
       vulnerabilities = vulnerabilities ?? VulnerabilitiesController(client),
       logs = logs ?? LogsController(client),
       logPatterns = logPatterns ?? LogPatternsController(client),
       logVolume = logVolume ?? VolumeController(client, signal: 'logs'),
       traceVolume = traceVolume ?? VolumeController(client, signal: 'traces'),
       logViews = logViews ?? SavedViewsController(client, signal: 'logs'),
       traceViews =
           traceViews ?? SavedViewsController(client, signal: 'traces'),
       fields =
           fields ?? ((signal) => FieldsController(client, signal: signal)),
       traces = traces ?? TracesController(client),
       metrics = metrics ?? MetricsController(client),
       rum = rum ?? RumController(client),
       versionInfo = versionInfo ?? VersionController(client),
       statusPage = statusPage ?? StatusPageController(client),
       costs = costs ?? CostsController(client),
       inventory = inventory ?? InventoryController(client),
       fleet = fleet ?? FleetController(client),
       integrations = integrations ?? IntegrationsController(client),
       integrationSettings =
           integrationSettings ??
           ((hostId) => IntegrationSettingsController(client, hostId: hostId)),
       cloud = cloud ?? CloudConnectionsController(client),
       cloudRuns = cloudRuns ?? ((id) => CloudRunsController(client, id)),
       profiles = profiles ?? ProfilesController(client),
       onboarding = onboarding ?? OnboardingController(client),
       sessions = sessions ?? SessionsController(client),
       account = account ?? AccountController(client),
       org = org ?? OrgController(client),
       privacy = privacy ?? PrivacyController(client),
       members = members ?? MembersController(client),
       licenseKeys = licenseKeys ?? LicenseKeysController(client),
       apiKeys = apiKeys ?? ApiKeysController(client),
       browserKeys = browserKeys ?? BrowserKeysController(client),
       sourceMaps = sourceMaps ?? SourceMapsController(client),
       audit = audit ?? AuditController(client),
       usage = usage ?? UsageController(client),
       usageDetail = usageDetail ?? UsageDetailController(client),
       storage = storage ?? StorageController(client),
       sso = sso ?? SsoController(client),
       scopedLogs =
           scopedLogs ??
           (({
             String traceId = '',
             String podUid = '',
             String containerId = '',
           }) => LogsController(
             client,
             traceId: traceId,
             podUid: podUid,
             containerId: containerId,
           )),
       dashboards = dashboards ?? DashboardsController(client),
       query = query ?? QueryController(client),
       oqlSchema = oqlSchema ?? OqlSchemaController(client),
       oqlValidation = oqlValidation ?? OqlValidationController(client),
       rules = rules ?? AlertRulesController(client),
       channels = channels ?? AlertChannelsController(client),
       mutes = mutes ?? AlertMutesController(client),
       routes = routes ?? AlertRoutesController(client),
       calendars = calendars ?? AlertCalendarsController(client),
       anomalies = anomalies ?? AnomaliesController(client),
       deliveries =
           deliveries ??
           ((channelId) =>
               AlertDeliveriesController(client, channelId: channelId)),
       agents = agents ?? ApmAgentsController(client),
       sampling = sampling ?? (() => SamplingController(client)),
       errors = errors ?? ErrorInboxController(client),
       errorGroup =
           errorGroup ?? ((group) => ErrorGroupController(client, group)),
       templates = templates ?? TemplatesController(client),
       templateSetup =
           templateSetup ??
           ((template, language) =>
               TemplateSetupController(client, template, language: language)),
       alerts = alerts ?? AlertsController(client) {
    // Every ranged request carries the chosen window, resolved when it is
    // made. This is the one place that has both the client and the range,
    // and threading a window argument through forty call sites would be
    // forty chances to forget one.
    client.window = () => this.range.value;
  }

  final OpenlogClient client;

  /// The window every screen is about, as the web's URL range is.
  final TimeRangeController range;

  final HostsController hosts;
  final ContainersController containers;
  final PodsController pods;

  /// One node's or one workload's pods, on a screen of its own: a list made
  /// for that screen rather than the tab's, which is still about the
  /// cluster the person left behind.
  final PodsController Function() scopedPods;

  /// The Kubernetes screen: the chosen cluster, and the three lists that
  /// follow it.
  final KubernetesScope k8s;
  final KubernetesClusterController k8sCluster;
  final KubernetesNodesController k8sNodes;
  final KubernetesWorkloadsController k8sWorkloads;
  final KubernetesEventsController k8sEvents;
  final ServicesController services;
  final DatabasesController databases;

  /// The Databases section's other side: the statements as the applications
  /// measured them, needing no connection to the database server.
  late final AppDbQueriesController appDbQueries = AppDbQueriesController(
    client,
  );

  /// The security section: its six lists, and one finding per screen.
  late final SecurityFindingsController securityFindings =
      SecurityFindingsController(client);
  late final SecurityExceptionsController securityExceptions =
      SecurityExceptionsController(client);
  late final SecurityBlocksController securityBlocks = SecurityBlocksController(
    client,
  );
  late final SecurityRulesController securityRules = SecurityRulesController(
    client,
  );
  late final SecurityScansController securityScans = SecurityScansController(
    client,
  );
  late final SecurityChecksController securityChecks = SecurityChecksController(
    client,
  );
  late final SecurityScannerController securityScanner =
      SecurityScannerController(client);
  late final SecurityReviewSettingsController securityReviewSettings =
      SecurityReviewSettingsController(client);

  /// The scans tab shows all three.
  Future<void> refreshSecurityScans() => Future.wait([
    securityScans.refresh(),
    securityScanner.refresh(),
    securityReviewSettings.refresh(),
  ]);

  late final SecurityComplianceController securityCompliance =
      SecurityComplianceController(client);
  late final MachinesController machines = MachinesController(client);
  late final SecuritySensorsController securitySensors =
      SecuritySensorsController(client);
  late final SecurityOutboundController securityOutbound =
      SecurityOutboundController(client);
  late final SecurityInboundController securityInbound =
      SecurityInboundController(client);
  late final SecurityLearningController securityLearning =
      SecurityLearningController(client);

  /// What is watched, and what waits for a setting (D-185).
  late final SecurityCoverageController securityCoverage =
      SecurityCoverageController(client);

  /// The findings, fixes and risks of a period on one page (D-195).
  /// The start page.
  final OverviewController overview;

  late final SecurityReportController securityReport = SecurityReportController(
    client,
  );

  /// The kept lines about logins, sudo and accounts.
  late final SecurityLogController securityLog = SecurityLogController(client);
  late final SecurityDmarcController securityDmarc = SecurityDmarcController(
    client,
  );
  late final SecurityOriginController securityOrigin = SecurityOriginController(
    client,
  );
  SecurityReviewsController securityReviews(String findingId) =>
      SecurityReviewsController(client, findingId);
  SecurityFindingController securityFinding(String id) =>
      SecurityFindingController(client, id);
  AppVulnerabilitiesController appVulnerabilities({String service = ''}) =>
      AppVulnerabilitiesController(client, service: service);
  ServicePackagesController servicePackages(String service) =>
      ServicePackagesController(client, service);
  SecurityTimelineController securityTimeline(String id) =>
      SecurityTimelineController(client, id);

  /// Made per screen, like the instance's: each is about one statement, one
  /// instance or one transaction the person opened.
  AppDbPlansController appDbPlans(String dbSystem, String statement) =>
      AppDbPlansController(client, dbSystem: dbSystem, statement: statement);
  DbLookupController dbLookup() => DbLookupController(client);
  DbActivityWaitsController dbActivityWaits(String instance) =>
      DbActivityWaitsController(client, instance);
  DbActivityQueriesController dbActivityQueries(String instance) =>
      DbActivityQueriesController(client, instance);
  ApmTransactionController apmTransaction(String service, String name) =>
      ApmTransactionController(client, service, name);
  LogsController transactionLogs(String service, String name) =>
      LogsController(client, transaction: name, transactionService: service);

  /// One instance's three tabs and one statement, made per screen: they
  /// are about an instance the person opened, not about the section.
  final DbActivityController Function(String instance) dbActivity;
  final DbQueriesController Function(String instance) dbQueries;
  final DbSessionsController Function(String instance) dbSessions;
  final DbQueryController Function({
    required String instance,
    required String fingerprint,
  })
  dbQuery;
  final SlosController slos;
  final SyntheticsController synthetics;
  final JobsController jobs;
  final VulnWorkController vulnWork;
  final VulnerabilitiesController vulnerabilities;
  final LogsController logs;

  /// The same logs, grouped by what they say.
  final LogPatternsController logPatterns;

  /// How much arrived and when, above each explorer.
  final VolumeController logVolume;
  final VolumeController traceVolume;

  /// The explorer views somebody kept, per signal. Shared with the web:
  /// one saved here opens in a browser and the other way round.
  final SavedViewsController logViews;
  final SavedViewsController traceViews;

  /// The dictionary a filter is built from, one per signal. Made per
  /// sheet, because it holds which key is being looked at.
  final FieldsController Function(String signal) fields;
  final TracesController traces;
  final MetricsController metrics;
  final RumController rum;

  /// What this installation runs and what the updater is doing about it.
  final VersionController versionInfo;

  /// The public status page, where the installation publishes one.
  final StatusPageController statusPage;
  final CostsController costs;
  final InventoryController inventory;
  final FleetController fleet;
  final IntegrationsController integrations;

  /// What one host's integrations were told: made per host, because a
  /// setting is about the host whose instance is being configured.
  final IntegrationSettingsController Function(String hostId)
  integrationSettings;

  /// The cloud accounts openlog polls, reached from the integrations
  /// section as they are on the web, and one connection's polls.
  final CloudConnectionsController cloud;
  final CloudRunsController Function(String id) cloudRuns;
  final ProfilesController profiles;
  final OnboardingController onboarding;
  final SessionsController sessions;

  /// The account behind the token: its password and its language.
  final AccountController account;

  /// The organization itself: its name, its ids, its language.
  final OrgController org;

  /// What this account may ask for: an export, a deletion.
  final PrivacyController privacy;

  /// Who is in the organization, and who has been asked to join.
  final MembersController members;

  /// The three kinds of key the settings tabs manage.
  final LicenseKeysController licenseKeys;
  final ApiKeysController apiKeys;
  final BrowserKeysController browserKeys;

  /// The source maps that un-minify browser stacks, and the organization's
  /// own record of what changed.
  final SourceMapsController sourceMaps;
  final AuditController audit;

  /// What the organization used this period, against its plan.
  final UsageController usage;

  /// The days, the top storers, the quota and the query limits.
  final UsageDetailController usageDetail;

  /// How full the ClickHouse disks are.
  final StorageController storage;

  /// Single sign-on: connections, domains, enforcement, mappings, SCIM.
  final SsoController sso;

  /// The logs of one request, pod or container. A controller per screen,
  /// disposed with it, because each one answers about a different thing.
  final LogsController Function({
    String traceId,
    String podUid,
    String containerId,
  })
  scopedLogs;
  final DashboardsController dashboards;
  final QueryController query;

  /// What OQL offers and what is wrong with what was typed. Both belong to
  /// the console, and both are asked for only once it is opened.
  final OqlSchemaController oqlSchema;
  final OqlValidationController oqlValidation;
  final AlertRulesController rules;
  final AlertChannelsController channels;
  final AlertMutesController mutes;
  final AlertRoutesController routes;

  /// Reached from the mutes screen, which is the only thing that uses them.
  final AlertCalendarsController calendars;

  /// The delivery log, for one channel or for all of them. A controller per
  /// screen, like the detail ones: which channel it is about is fixed when
  /// the screen opens.
  final AlertDeliveriesController Function(String channelId) deliveries;

  /// Which language agent each service runs, reached from the services
  /// list as on the web.
  final ApmAgentsController agents;

  /// The tail sampling policy. A controller per screen: it holds a draft
  /// somebody is editing, which has no business outliving the screen.
  final SamplingController Function() sampling;

  /// The error inbox of every service, and one group's comments and
  /// actions. The group controller is per screen: it holds the comments of
  /// the group that was opened.
  final ErrorInboxController errors;
  final ErrorGroupController Function(ApmErrorGroup group) errorGroup;

  /// The template catalog, and one template being set up. The setup is a
  /// controller per screen: it holds a rendered rule and its preview, which
  /// belong to that one visit.
  final TemplatesController templates;
  final TemplateSetupController Function(
    AlertTemplate template,
    String language,
  )
  templateSetup;
  final AlertsController alerts;

  /// Sudden changes that openlog found without a rule.
  final AnomaliesController anomalies;

  /// Detail screens get a controller each, made when the screen opens and
  /// disposed with it -- unlike the sections, whose rows are worth keeping while
  /// the person moves between tabs. Functions rather than instances so a test
  /// can hand a screen a scripted one without a server.
  final IncidentController Function(String id) incident;

  /// One check, for the screen a tapped row opens.
  final SyntheticDetailController Function(String id) syntheticDetail;

  /// A catalog of its own for a screen that opens the templates with a
  /// category already chosen, so the alerts tab's filter stays where it was.
  final TemplatesController Function(String category) templatesFor;
  final ServiceOverviewController Function(String serviceName) serviceOverview;
  final ServiceErrorsController Function(String serviceName) serviceErrors;
  final ServiceTracesController Function(String serviceName) serviceTraces;
  final ServiceMapController Function(String serviceName) serviceMap;
  final ServiceTransactionsController Function(String serviceName)
  serviceTransactions;
  final ServiceDatabasesController Function(String serviceName)
  serviceDatabases;
  final ServiceDeploymentsController Function(String serviceName)
  serviceDeployments;
  final ServiceAboutController Function(String serviceName) serviceAbout;
  final TraceController Function(String traceId) trace;
  final MetricController Function(String name) metric;
  final RumOverviewController Function(String app) rumOverview;

  /// The rest of one browser application, each its own endpoint: the routes,
  /// the visits, the versions, a funnel, and the vitals of a single route.
  final RumPagesController Function(String app) rumPages;
  final RumSessionsController Function(String app) rumSessions;
  final RumReleasesController Function(String app) rumReleases;
  final RumFunnelController Function(String app) rumFunnel;
  final RumCrashesController Function(String app) rumCrashes;
  final AnalyticsController Function(String app) analytics;
  final RumRouteVitalsController Function(
    String app,
    String route,
    String deviceType,
  )
  rumRouteVitals;
  final RumSessionController Function(String sessionId) rumSession;
  final HostController Function(String hostId) host;
  final ContainerController Function(String containerId) container;
  final PodController Function(String podUid) pod;
  final ProfileFunctionsController Function({
    required String service,
    required String type,
    required String environment,
  })
  profileFunctions;

  /// The same profile as a tree of frames, which is the other tab.
  final ProfileFlameController Function({
    required String service,
    required String type,
    required String environment,
  })
  profileFlame;

  /// Everything that has to be disposed, in the order the drawer lists them,
  /// which is the web's order. Calendars are in here too although the drawer
  /// does not list them: they are reached from the mutes screen, and a
  /// controller left out of this list is a controller never disposed.
  List<ChangeNotifier> get all => [
    overview,
    onboarding,
    sessions,
    account,
    org,
    privacy,
    members,
    licenseKeys,
    apiKeys,
    browserKeys,
    sourceMaps,
    audit,
    usage,
    usageDetail,
    storage,
    sso,
    hosts,
    containers,
    costs,
    pods,
    k8s,
    k8sCluster,
    k8sNodes,
    k8sWorkloads,
    k8sEvents,
    integrations,
    cloud,
    services,
    agents,
    errors,
    rum,
    versionInfo,
    statusPage,
    profiles,
    databases,
    appDbQueries,
    slos,
    synthetics,
    jobs,
    vulnWork,
    vulnerabilities,
    securityFindings,
    securityExceptions,
    securityBlocks,
    securityRules,
    securityScans,
    securityScanner,
    securityReviewSettings,
    securityCompliance,
    securitySensors,
    machines,
    securityOutbound,
    securityInbound,
    securityLearning,
    securityCoverage,
    securityReport,
    securityLog,
    securityChecks,
    securityDmarc,
    securityOrigin,
    logs,
    logPatterns,
    logVolume,
    traceVolume,
    logViews,
    traceViews,
    traces,
    metrics,
    query,
    oqlSchema,
    oqlValidation,
    dashboards,
    inventory,
    fleet,
    rules,
    channels,
    mutes,
    calendars,
    routes,
    templates,
    alerts,
    anomalies,
  ];

  /// A different window is a different question, so what was loaded for
  /// the old one is not an answer any more.
  ///
  /// Marked stale rather than reloaded: reloading thirteen sections at
  /// once would be thirteen requests for screens nobody is looking at.
  /// Each one asks again the first time it is looked at, which is the
  /// same rule as the first load.
  void markRangeStale() {
    for (final c in all) {
      if (c is ListController) c.loaded = false;
      if (c is DetailController) c.loaded = false;
    }
  }

  void dispose() {
    for (final c in all) {
      c.dispose();
    }
    range.dispose();
  }
}

/// Everything these sections share: a client, a search box, and a fetch.
abstract class SectionController<T> extends ListController<T> {
  SectionController(this.client);

  final OpenlogClient client;

  /// What is in the search box. Sent to the server rather than filtered here,
  /// so a search is not limited to the rows that fit in the first page.
  String query = '';

  @override
  String get forbiddenKind => 'sectionForbidden';
}

/// A section the server sorts and cuts, with the same search box.
abstract class PagedSectionController<T> extends PagedListController<T>
    implements SectionController<T> {
  PagedSectionController(
    this.client, {
    super.sort,
    super.dir,
    super.ascendingSorts,
  });

  @override
  final OpenlogClient client;

  @override
  String query = '';

  @override
  String get forbiddenKind => 'sectionForbidden';
}

class HostsController extends PagedSectionController<Host> {
  HostsController(super.client)
    : super(
        sort: 'name',
        dir: 'asc',
        ascendingSorts: const {'name', 'os', 'agent'},
      );

  @override
  Future<ListPage<Host>> fetchPage(int offset) async {
    final page = await client.hosts(
      q: query,
      sort: sort,
      dir: dir,
      limit: limit,
      offset: offset,
    );
    return ListPage(page.hosts, hasMore: page.hasMore ?? false);
  }

  /// The hosts a filter chooses from, as many as the web's own picker asks
  /// for: the list above holds one page of them.
  Future<List<Host>> forPicker() async =>
      (await client.hosts(limit: 1000)).hosts;
}

class ContainersController extends PagedSectionController<ApiContainer> {
  ContainersController(super.client)
    : super(
        sort: 'name',
        dir: 'asc',
        ascendingSorts: const {'name', 'state', 'image', 'compose', 'host'},
      );

  /// The web's filters. [composeProject] is null for every project and ""
  /// for the containers that belong to none, which is a filter the web
  /// offers as its own option.
  String hostId = '';
  String? composeProject;
  String state = '';

  /// Grouped by compose service, as the web's toggle does. The grouping
  /// itself happens where the rows are drawn; this is only the switch.
  bool grouped = false;

  int total = 0;

  /// The projects to choose from, from `containers/groups`.
  List<ComposeProject> projects = const [];

  /// Which host the projects were asked for, so changing the host asks
  /// again rather than offering projects of a host nobody is looking at.
  String _projectsOf = '-';

  @override
  Future<ListPage<ApiContainer>> fetchPage(int offset) async {
    if (_projectsOf != hostId) {
      projects = (await client.containerGroups(hostId: hostId)).projects;
      _projectsOf = hostId;
    }
    // A group's running count and summed CPU are of the rows it holds, so a
    // group cut by a page would add up wrong. The grouped view takes what one
    // request gives, in the API's order, as the web's does, and says when
    // there were more.
    final page = await client.containers(
      q: query,
      hostId: hostId,
      composeProject: composeProject,
      state: state,
      sort: grouped ? 'name' : sort,
      dir: grouped ? 'asc' : dir,
      limit: grouped ? 0 : limit,
      offset: offset,
    );
    total = page.total;
    return ListPage(
      page.containers,
      hasMore: !grouped && (page.hasMore ?? false),
    );
  }
}

/// The container states the server filters by, in the contract's order.
const containerStates = [
  'running',
  'paused',
  'restarting',
  'exited',
  'created',
  'dead',
  'removing',
  'unknown',
];

/// One compose service's containers, as the web groups them.
class ContainerGroup {
  ContainerGroup(this.project, this.service);

  final String project;
  final String service;
  final containers = <ApiContainer>[];
  int running = 0;
  double? cpu;
  double? memory;

  /// True for the containers that belong to no compose project, which the
  /// web puts last and labels "tek başına".
  bool get standalone => project.isEmpty && service.isEmpty;
}

/// Groups containers by compose project and service, the web's own way:
/// only reporting containers count towards the numbers, and the ones in no
/// project come last.
List<ContainerGroup> groupByComposeService(List<ApiContainer> containers) {
  final index = <String, ContainerGroup>{};
  final order = <ContainerGroup>[];
  for (final c in containers) {
    final key = c.composeProject.isNotEmpty || c.composeService.isNotEmpty
        ? '${c.composeProject}/${c.composeService}'
        : '';
    final g = index.putIfAbsent(key, () {
      final made = ContainerGroup(c.composeProject, c.composeService);
      order.add(made);
      return made;
    });
    g.containers.add(c);
    if (!c.reporting) continue;
    if (c.state == 'running') g.running++;
    if (c.cpuUtilization != null) g.cpu = (g.cpu ?? 0) + c.cpuUtilization!;
    if (c.memoryUsage != null) g.memory = (g.memory ?? 0) + c.memoryUsage!;
  }
  return [
    for (final g in order)
      if (!g.standalone) g,
    for (final g in order)
      if (g.standalone) g,
  ];
}

class PodsController extends PagedSectionController<KubernetesPod> {
  PodsController(super.client)
    : super(
        sort: 'name',
        dir: 'asc',
        ascendingSorts: const {
          'name',
          'status',
          'workload',
          'node',
          'ip',
          'cluster',
        },
      );

  /// The web's own filters. Empty means "every one of them", which is what
  /// the server does with a missing parameter.
  String clusterUid = '';
  String namespace = '';
  String phase = '';

  /// Set when this list was opened from somewhere -- a node's pods, a
  /// workload's pods -- rather than chosen here.
  String node = '';
  String workloadKind = '';
  String workloadName = '';

  /// How many matched before the server's limit.
  int total = 0;

  @override
  Future<ListPage<KubernetesPod>> fetchPage(int offset) async {
    final page = await client.pods(
      q: query,
      clusterUid: clusterUid,
      namespace: namespace,
      phase: phase,
      node: node,
      workloadKind: workloadKind,
      workloadName: workloadName,
      sort: sort,
      dir: dir,
      limit: limit,
      offset: offset,
    );
    total = page.total;
    return ListPage(page.pods, hasMore: page.hasMore ?? false);
  }
}

class SlosController extends SectionController<SloListItem> {
  SlosController(super.client);

  @override
  Future<List<SloListItem>> fetch() async {
    final slos = (await client.slos(q: query)).slos;
    // The ones in trouble first. An SLO list read top-down on a phone has to
    // start with the budget that is nearly gone, not with the alphabet.
    return [...slos]..sort((a, b) {
      final ar = a.status?.budget.remainingRatio ?? 2;
      final br = b.status?.budget.remainingRatio ?? 2;
      return ar.compareTo(br);
    });
  }
}

class SyntheticsController extends SectionController<SyntheticCheckListItem> {
  SyntheticsController(super.client);

  @override
  Future<List<SyntheticCheckListItem>> fetch() async =>
      (await client.synthetics(q: query)).checks;
}

class JobsController extends SectionController<JobMonitor> {
  JobsController(super.client);

  @override
  Future<List<JobMonitor>> fetch() async =>
      (await client.jobMonitors(q: query)).monitors;
}

/// What to do about the vulnerabilities, in the server's order. There is no
/// sort to pick: the order is the answer.
class VulnWorkController extends PagedSectionController<VulnWork> {
  VulnWorkController(super.client, {this.waiting});

  /// One of the groups that are only counted, or null for what to do now.
  final VulnWaiting? waiting;

  /// The server is older than this list, and the CVEs are all it has.
  bool notOffered = false;

  int total = 0;
  VulnWorkPageWaiting? counts;
  VulnCoverageSummary? coverage;
  VulnCatalogStatus? catalog;

  /// A feed nobody read and hosts nobody looked at do not mean "nothing to do".
  bool get nobodyLooked {
    final c = coverage;
    return (catalog != null && catalog!.lastSyncedAt == null) ||
        (c != null && c.covered + c.partial == 0);
  }

  @override
  Future<ListPage<VulnWork>> fetchPage(int offset) async {
    try {
      final page = await client.vulnerabilityWork(
        waiting: waiting,
        limit: limit,
        offset: offset,
      );
      notOffered = false;
      total = page.total;
      counts = page.waiting;
      coverage = page.coverage;
      if (offset == 0 && waiting == null) {
        try {
          catalog = await client.vulnCatalogStatus();
        } on ApiException {
          catalog = null; // A note next to the list, as below.
        } on ApiUnreachable {
          catalog = null;
        }
      }
      return ListPage(page.work, hasMore: page.hasMore);
    } on ApiException catch (e) {
      if (e.status != 404) rethrow;
      notOffered = true;
      return const ListPage([]);
    }
  }
}

class VulnerabilitiesController extends PagedSectionController<VulnGroup> {
  VulnerabilitiesController(super.client)
    : super(
        sort: 'priority',
        dir: 'asc',
        ascendingSorts: const {'priority', 'advisory', 'severity'},
      );

  /// One severity's advisories, or empty for all of them. The web's counters
  /// double as this filter.
  String severity = '';

  /// How many of each severity, of the whole list rather than of the page.
  Map<String, int> severityCounts = const {};

  /// How many hosts the list says nothing, or not everything, about.
  VulnCoverageSummary? coverage;

  /// What the advisory catalog holds, read with the list.
  ///
  /// Without it an empty list is unreadable: "nothing is vulnerable" and
  /// "the feed never synced, so nothing was compared" look identical, and
  /// only one of them is good news. Null where the installation keeps no
  /// catalog at all (404), which is a third thing again.
  VulnCatalogStatus? catalog;
  bool catalogUnavailable = false;

  @override
  Future<ListPage<VulnGroup>> fetchPage(int offset) async {
    final page = await client.vulnerabilities(
      q: query,
      severity: severity,
      sort: sort,
      dir: dir,
      limit: limit,
      offset: offset,
    );
    severityCounts = page.severityCounts;
    coverage = page.coverage;
    // Once per list, not once per page: it says nothing about which page.
    if (offset == 0) {
      try {
        catalog = await client.vulnCatalogStatus();
        catalogUnavailable = false;
      } on ApiException catch (e) {
        // The catalog is a note under the list, not the list: its failure
        // must not blank the findings.
        if (e.status == 404) catalogUnavailable = true;
        catalog = null;
      } on ApiUnreachable {
        catalog = null;
      }
    }
    return ListPage(page.vulnerabilities, hasMore: page.hasMore ?? false);
  }
}

/// The instances with query monitoring in the range, heaviest first. No search
/// box: the endpoint takes no query, as the web's list has none.
class DatabasesController extends PagedListController<DbInstance> {
  DatabasesController(this.client)
    : super(sort: 'time', ascendingSorts: const {'instance', 'host', 'wait'});

  final OpenlogClient client;

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<ListPage<DbInstance>> fetchPage(int offset) async {
    final page = await client.dbInstances(
      sort: sort,
      dir: dir,
      limit: limit,
      offset: offset,
    );
    return ListPage(page.instances, hasMore: page.hasMore ?? false);
  }
}

/// Entry spans: the traces section, which is a list of requests.
class TracesController extends PagedSectionController<SpanQueryRow> {
  TracesController(super.client);

  /// What the filter builder added, AND-ed with the search box.
  List<Filter> filters = const [];

  /// Slowest instead of newest. The two questions a traces list answers are
  /// "what just happened" and "what is slow", and on a phone a switch between
  /// them beats the web's sort menu.
  bool slowest = false;

  /// Paged by the server's cursor, which belongs to the order it was made
  /// in: switching to slowest starts over from the first page.
  @override
  Future<ListPage<SpanQueryRow>> fetchPage(int offset) async {
    final page = await client.traces(
      q: query.trim(),
      slowest: slowest,
      filters: [for (final f in filters) f.toJson()],
      limit: limit,
      cursor: offset == 0 ? null : cursor,
    );
    return ListPage(page.rows, next: page.nextCursor);
  }
}

/// Metric names, for the metrics explorer.
class MetricsController extends SectionController<MetricInfo> {
  MetricsController(super.client);

  @override
  Future<List<MetricInfo>> fetch() async =>
      (await client.metrics(q: query.trim())).metrics;
}

/// Browser applications, for the RUM section.
///
/// Busiest first, as on the web: the application with the page views is the
/// one whose vitals anybody is going to look at. Paged like the routes, and
/// a section all the same, so it `implements` what a section adds.
class RumController extends PagedListController<RumApp>
    implements SectionController<RumApp> {
  RumController(this.client)
    : super(sort: 'views', ascendingSorts: const {'app', 'environment'});

  @override
  final OpenlogClient client;

  /// The endpoint takes no search; here because a section has one.
  @override
  String query = '';

  @override
  String get forbiddenKind => 'sectionForbidden';

  @override
  Future<ListPage<RumApp>> fetchPage(int offset) async {
    final page = await client.rumApps(
      sort: sort,
      dir: dir,
      limit: limit,
      offset: offset,
    );
    return ListPage(page.apps, hasMore: page.hasMore ?? false);
  }
}

/// Inventory search: one category at a time, across every host.
class InventoryController extends SectionController<InventorySearchItem> {
  InventoryController(super.client);

  /// Packages to begin with: "which hosts have openssl" is the question this
  /// screen exists for, and it is asked about packages far more than about
  /// mounts.
  String category = 'package';

  @override
  Future<List<InventorySearchItem>> fetch() async =>
      (await client.inventory(category: category, q: query.trim())).items;
}

/// The agent fleet, read-only: how far behind it is and which host is where.
///
/// Two requests in one fetch, so the summary on top and the list under it
/// always describe the same moment -- separate controllers would let the
/// header say "3 outdated" over a list that has already moved on.
///
/// Read-only on purpose. Changing a rollout policy is a fleet-wide action
/// with a blast radius, and a phone in a pocket is the wrong place for the
/// button that starts one.
class FleetController extends PagedSectionController<FleetHost> {
  FleetController(super.client);

  FleetSummary? summary;

  /// What the server filters the hosts by; empty is all.
  String version = '';
  String updateState = '';

  /// How the fleet updates itself, and the rollouts it has run. One fetch
  /// for the three, because the screen shows them together and three
  /// windows of the same fleet would contradict each other.
  FleetPolicy? policy;
  List<FleetRollout> rollouts = const [];

  /// True while a rollout action is in flight, so the buttons can say so
  /// rather than let two pauses race.
  bool acting = false;

  /// Host identity: null when the server does not have it.
  HostIdentityOverview? identity;

  Future<FleetHostPage> _hosts([String? cursor]) => client.fleetHosts(
    q: query.trim(),
    version: version,
    state: updateState,
    cursor: cursor,
  );

  /// The first page brings the summary, the policy and the rollouts with
  /// it; a next page is only more hosts.
  @override
  Future<ListPage<FleetHost>> fetchPage(int offset) async {
    if (offset > 0) {
      final page = await _hosts(cursor);
      return ListPage(page.hosts, next: page.nextCursor);
    }
    final answers = await Future.wait([
      client.fleetSummary(),
      _hosts(),
      client.fleetPolicy(),
      client.fleetRollouts(),
      hostIdentityOrNull(client),
    ]);
    identity = answers[4] as HostIdentityOverview?;
    summary = answers[0] as FleetSummary;
    policy = answers[2] as FleetPolicy;
    rollouts = (answers[3] as FleetRolloutPage).rollouts;
    final hosts = answers[1] as FleetHostPage;
    return ListPage(hosts.hosts, next: hosts.nextCursor);
  }

  /// Runs one rollout action and reloads: pausing a rollout changes the
  /// summary, the host list and the rollout itself.
  Future<bool> act(Future<void> Function() action) async {
    if (acting) return false;
    acting = true;
    failure = null;
    notifyListeners();
    try {
      await action();
      return true;
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
      return false;
    } on ApiException catch (e) {
      final failed = changeFailureOf(e);
      failure = failed.kind == 'sectionForbidden'
          ? const SessionFailure('fleetForbidden', '')
          : failed;
      return false;
    } finally {
      acting = false;
      notifyListeners();
      if (failure == null) await refresh();
    }
  }

  /// Changes one field of the policy and sends the rest back as it came:
  /// the contract takes the whole policy, and a PUT that left the waves
  /// out would quietly reset them.
  Future<bool> setMode(String mode) {
    final p = policy;
    if (p == null) return Future.value(false);
    final draft = FleetPolicyDraft.of(p)..mode = mode;
    return act(() => client.putFleetPolicy(draft.toJson()));
  }
}

/// The versions the fleet may be rolled back to: the versions it is
/// running that are older than the one it is rolling towards, newest
/// first. The web's own rule.
List<String> rollbackCandidates(List<String> running, String? from) {
  final seen = <String>{};
  final out = [
    for (final v in running)
      if (_isVersion(v) &&
          (from == null || _compareVersions(v, from) < 0) &&
          seen.add(v))
        v,
  ];
  out.sort((a, b) => _compareVersions(b, a));
  return out;
}

bool _isVersion(String v) =>
    RegExp(r'^\d+\.\d+\.\d+').hasMatch(v.startsWith('v') ? v.substring(1) : v);

int _compareVersions(String a, String b) {
  List<int> parts(String v) => [
    for (final p in (v.startsWith('v') ? v.substring(1) : v).split('.'))
      int.tryParse(RegExp(r'^\d+').stringMatch(p) ?? '') ?? 0,
  ];
  final x = parts(a);
  final y = parts(b);
  for (var i = 0; i < 3; i++) {
    final d = (i < x.length ? x[i] : 0) - (i < y.length ? y[i] : 0);
    if (d != 0) return d;
  }
  return 0;
}

/// Integrations, read from the agents' own discovery.
///
/// The same inventory search the web's Integrations page is built on: the
/// `discovered_service` body carries whether the integration is collecting,
/// so neither side has to derive a status and the two cannot disagree.
class IntegrationsController extends SectionController<IntegrationInstance> {
  IntegrationsController(super.client);

  @override
  Future<List<IntegrationInstance>> fetch() async {
    final page = await client.inventory(
      category: 'discovered_service',
      q: query.trim(),
      limit: 200,
    );
    return [
      for (final item in page.items)
        ?instanceOf(
          hostId: item.hostId,
          hostName: item.hostName ?? item.hostId,
          key: item.key,
          data: item.data,
        ),
    ]..sort(compareInstances);
  }

  /// How many of each status, for the header -- the same counts the web puts
  /// above its table.
  ({int enabled, int needsConfiguration, int error, int notAvailable})
  get counts {
    var enabled = 0, needs = 0, error = 0, notAvailable = 0;
    for (final i in items) {
      switch (i.status) {
        case DiscoveredServiceIntegrationStatus.enabled:
          enabled++;
        case DiscoveredServiceIntegrationStatus.needsConfiguration:
          needs++;
        case DiscoveredServiceIntegrationStatus.error:
          error++;
        default:
          notAvailable++;
      }
    }
    return (
      enabled: enabled,
      needsConfiguration: needs,
      error: error,
      notAvailable: notAvailable,
    );
  }
}

/// What has been profiled, one row per service, environment and type.
class ProfilesController extends PagedSectionController<ProfileService> {
  ProfilesController(super.client)
    : super(
        sort: 'samples',
        ascendingSorts: const {'service', 'environment', 'type'},
      );

  @override
  Future<ListPage<ProfileService>> fetchPage(int offset) async {
    // The server takes no query for this list, so a search filters here. Over
    // a page it would answer "nothing" about a row on the next one, so a search
    // reads as many as the list can sensibly be, and has no next page.
    final q = query.trim().toLowerCase();
    final page = await client.profileServices(
      sort: sort,
      dir: dir,
      limit: q.isEmpty ? limit : 1000,
      offset: offset,
    );
    if (q.isEmpty) {
      return ListPage(page.services, hasMore: page.hasMore ?? false);
    }
    return ListPage([
      for (final p in page.services)
        if (p.service.toLowerCase().contains(q) ||
            p.type.toLowerCase().contains(q))
          p,
    ]);
  }
}

/// The alert rules, and the write an on-call person makes most: turning a noisy
/// one off. The form that writes one is a screen of its own.
class AlertRulesController extends SectionController<AlertRule> {
  AlertRulesController(super.client);

  /// Which rule is being switched, so only that row is busy.
  String? busy;

  @override
  String get forbiddenKind => 'alertsForbidden';

  @override
  Future<List<AlertRule>> fetch() async {
    final rules = [...(await client.alertRules()).rules];
    final q = query.trim().toLowerCase();
    final matched = q.isEmpty
        ? rules
        : [
            for (final r in rules)
              if (r.name.toLowerCase().contains(q) ||
                  r.description.toLowerCase().contains(q))
                r,
          ];
    // Firing first, then the ones that are merely on, then the disabled: the
    // list is read from the top and what is paging someone belongs there.
    int rank(AlertRule r) => switch (r.status.state) {
      AlertRuleStatusState.firing => 0,
      AlertRuleStatusState.error => 1,
      AlertRuleStatusState.pending => 2,
      AlertRuleStatusState.disabled => 4,
      _ => 3,
    };
    matched.sort((a, b) {
      final byState = rank(a) - rank(b);
      return byState != 0 ? byState : a.name.compareTo(b.name);
    });
    return matched;
  }

  /// Turns [id] on or off, then reloads so the row shows the server's answer
  /// rather than this app's guess at it.
  Future<void> setEnabled(String id, {required bool enabled}) async {
    busy = id;
    failure = null;
    notifyListeners();
    try {
      await client.setAlertRuleEnabled(id, enabled: enabled);
      await refresh();
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      failure = e.status == 403
          ? const SessionFailure('alertsForbidden', '')
          : SessionFailure('unexpected', e.message);
    } finally {
      busy = null;
      notifyListeners();
    }
  }
}

/// The notification channels, and whether they still reach anyone. The form
/// that writes one is a screen of its own.
class AlertChannelsController extends SectionController<AlertChannel> {
  AlertChannelsController(super.client);

  /// False when OPENLOG_SECRETS_KEY is not set: the installation cannot store
  /// channel secrets at all, so an empty list means "not possible here"
  /// rather than "nobody made one".
  bool secretsConfigured = true;

  /// Which channel is being tested, so only that row is busy.
  String? testing;

  /// What each test said, kept by channel id. Not cleared on refresh: the
  /// answer to "did this work" should survive the list reloading under it.
  final results = <String, AlertChannelTestResult>{};

  @override
  String get forbiddenKind => 'alertsForbidden';

  @override
  Future<List<AlertChannel>> fetch() async {
    final page = await client.alertChannels();
    secretsConfigured = page.secretsConfigured;
    final q = query.trim().toLowerCase();
    return [
      for (final c in page.channels)
        if (q.isEmpty ||
            c.name.toLowerCase().contains(q) ||
            c.type.wire.contains(q))
          c,
    ];
  }

  /// Tests [id] and keeps the answer.
  ///
  /// The result is the body, not the status code: the server answers 200 with
  /// `success: false` when the receiver refused, and reporting that as a
  /// success would tell someone their pager works when it does not.
  Future<void> test(String id) async {
    testing = id;
    failure = null;
    notifyListeners();
    try {
      results[id] = await client.testAlertChannel(id);
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      failure = switch (e.status) {
        403 => const SessionFailure('alertsForbidden', ''),
        // 409: the installation has no secrets key, so there is nothing to
        // send with. Saying "forbidden" would send someone to the wrong place.
        409 => const SessionFailure('channelsNoSecrets', ''),
        _ => SessionFailure('unexpected', e.message),
      };
    } finally {
      testing = null;
      notifyListeners();
    }
  }
}

/// The mute windows: what is silenced, and until when.
///
/// The on-call write this screen exists for is "silence everything for the
/// next two hours while we deploy". The whole form, schedule and all, is a
/// screen of its own for when that is not enough.
class AlertMutesController extends SectionController<AlertMute> {
  AlertMutesController(super.client);

  /// Which mute is being ended, so only that row is busy.
  String? busy;

  /// True while a new one is being created.
  bool creating = false;

  /// True while the form is saving.
  bool saving = false;

  /// Why the form could not save: kept apart from [failure], which is about
  /// the list behind it.
  SessionFailure? saveFailure;

  /// This server has no editing of mutes yet, which is not a failure.
  bool saveNotOffered = false;

  /// Creates one from the whole form, or writes over [id].
  ///
  /// Returns whether it was saved, so the form closes only when the server
  /// took it: closing on failure would lose what somebody just typed.
  Future<bool> save(String? id, Map<String, Object?> input) async {
    saving = true;
    saveFailure = null;
    saveNotOffered = false;
    notifyListeners();
    try {
      if (id == null) {
        await client.createAlertMuteFrom(input);
      } else {
        await client.updateAlertMute(id, input);
      }
      await refresh();
      return true;
    } on ApiUnreachable {
      saveFailure = const SessionFailure('unreachable', '');
      return false;
    } on ApiException catch (e) {
      if (e.noSuchEndpoint) {
        saveNotOffered = true;
      } else {
        saveFailure = switch (e.status) {
          403 => const SessionFailure('alertsForbidden', ''),
          404 => const SessionFailure('detailGone', ''),
          _ => SessionFailure('unexpected', e.message),
        };
      }
      return false;
    } on ApiShapeError catch (e) {
      saveFailure = SessionFailure('unexpected', e.toString());
      return false;
    } finally {
      saving = false;
      notifyListeners();
    }
  }

  @override
  String get forbiddenKind => 'alertsForbidden';

  @override
  Future<List<AlertMute>> fetch() async {
    final mutes = [...(await client.alertMutes()).mutes];
    final q = query.trim().toLowerCase();
    final matched = q.isEmpty
        ? mutes
        : [
            for (final m in mutes)
              if (m.name.toLowerCase().contains(q) ||
                  m.comment.toLowerCase().contains(q))
                m,
          ];
    // Active, then scheduled, then ended, the web's order, and by when they end
    // within each: what is silencing alerts right now is the thing somebody
    // came here to find.
    final now = DateTime.now();
    matched.sort((a, b) {
      final rank = muteStatus(a, now).index - muteStatus(b, now).index;
      if (rank != 0) return rank;
      return a.endsAt.compareTo(b.endsAt);
    });
    return matched;
  }

  /// Silences for [duration] from now.
  Future<void> createFor({
    required String name,
    required Duration duration,
    List<String> ruleIds = const [],
  }) async {
    creating = true;
    failure = null;
    notifyListeners();
    final now = DateTime.now().toUtc();
    try {
      await client.createAlertMute(
        name: name,
        startsAt: now,
        endsAt: now.add(duration),
        ruleIds: ruleIds,
      );
      await refresh();
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      failure = e.status == 403
          ? const SessionFailure('alertsForbidden', '')
          : SessionFailure('unexpected', e.message);
    } finally {
      creating = false;
      notifyListeners();
    }
  }

  /// Ends [id] now, by deleting the window.
  Future<void> end(String id) async {
    busy = id;
    failure = null;
    notifyListeners();
    try {
      await client.deleteAlertMute(id);
      await refresh();
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      // 404: it expired between the list being drawn and the button being
      // pressed. Reload and let the row go rather than show a red banner.
      if (e.status == 404) {
        await refresh();
      } else {
        failure = e.status == 403
            ? const SessionFailure('alertsForbidden', '')
            : SessionFailure('unexpected', e.message);
      }
    } finally {
      busy = null;
      notifyListeners();
    }
  }
}

/// The routing rules, in the order the server evaluates them.
///
/// The question this screen answers is "why did that page go there": routes
/// are tried in order and the first match wins, so the order is the answer
/// and a list that showed them any other way would be misleading.
class AlertRoutesController extends SectionController<AlertRoutingRule> {
  AlertRoutesController(super.client);

  /// Which rule is being switched, so only that row is busy.
  String? busy;

  /// True while a new order is being saved.
  bool reordering = false;

  @override
  String get forbiddenKind => 'alertsForbidden';

  @override
  Future<List<AlertRoutingRule>> fetch() async {
    final rules = (await client.alertRoutingRules()).routingRules;
    // Evaluation order, which is what `position` means. Not sorted by name,
    // not filtered: a search box that hid a route would hide the reason a
    // page went somewhere. The default one is tried last, wherever it is
    // stored (alerting.md §5.6).
    return [...rules]..sort((a, b) {
      if (a.isDefault != b.isDefault) return a.isDefault ? 1 : -1;
      return a.position.compareTo(b.position);
    });
  }

  /// Moves the rule at [from] to [to] and saves the whole order.
  ///
  /// The list is reordered locally first so the row follows the finger, then
  /// the server is told; a failure reloads, which puts it back.
  Future<void> move(int from, int to) async {
    // Nothing comes after the default one.
    final movable = items.where((r) => !r.isDefault).length;
    final target = (to > from ? to - 1 : to).clamp(0, movable - 1);
    if (from >= movable || target == from) return;
    final next = [...items];
    next.insert(target, next.removeAt(from));
    items = next;
    reordering = true;
    failure = null;
    notifyListeners();
    try {
      // Every id exactly once: the server rejects a partial list rather than
      // reshuffling quietly, so this sends the whole order it just drew.
      await client.reorderAlertRoutingRules([for (final r in next) r.id]);
      await refresh();
    } on ApiUnreachable {
      // Reload first and report after: a successful refresh() clears
      // `failure`, so setting it before the reload throws the message away
      // and leaves an order the server never accepted looking accepted.
      await refresh();
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      final reported = e.status == 403
          ? const SessionFailure('alertsForbidden', '')
          : SessionFailure('unexpected', e.message);
      await refresh();
      failure = reported;
    } finally {
      reordering = false;
      notifyListeners();
    }
  }

  Future<void> setEnabled(
    AlertRoutingRule rule, {
    required bool enabled,
  }) async {
    busy = rule.id;
    failure = null;
    notifyListeners();
    try {
      await client.setAlertRoutingRuleEnabled(rule, enabled: enabled);
      await refresh();
    } on ApiUnreachable {
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      failure = e.status == 403
          ? const SessionFailure('alertsForbidden', '')
          : SessionFailure('unexpected', e.message);
    } finally {
      busy = null;
      notifyListeners();
    }
  }
}

/// The holiday calendars: named date lists a recurring mute skips.
///
/// They belong to the mutes screen because that is the only thing that uses
/// them, and the only reason to open this list is a mute that fired on a
/// holiday.
class AlertCalendarsController extends SectionController<AlertHolidayCalendar> {
  AlertCalendarsController(super.client);

  /// Which calendar is being deleted, so only that row is busy.
  String? busy;

  /// True while the form is saving.
  bool saving = false;

  @override
  String get forbiddenKind => 'alertsForbidden';

  @override
  Future<List<AlertHolidayCalendar>> fetch() async =>
      (await client.alertHolidayCalendars()).calendars;

  /// Creates one, or replaces [id] when it is given.
  ///
  /// Returns whether it was saved, so the form can close itself only when the
  /// server took it -- a form that closed on failure would lose the dates
  /// somebody just typed.
  Future<bool> save({
    String? id,
    required String name,
    required String description,
    required List<String> dates,
  }) async {
    saving = true;
    failure = null;
    notifyListeners();
    try {
      if (id == null) {
        await client.createAlertHolidayCalendar(
          name: name,
          description: description,
          dates: dates,
        );
      } else {
        await client.updateAlertHolidayCalendar(
          id,
          name: name,
          description: description,
          dates: dates,
        );
      }
      await refresh();
      return true;
    } on ApiUnreachable {
      await refresh();
      failure = const SessionFailure('unreachable', '');
      return false;
    } on ApiException catch (e) {
      // 409 is a name already taken; the message says which, so it is shown
      // rather than replaced with something about calendars in general.
      final reported = e.status == 403
          ? const SessionFailure('alertsForbidden', '')
          : SessionFailure('unexpected', e.message);
      await refresh();
      failure = reported;
      return false;
    } finally {
      saving = false;
      notifyListeners();
    }
  }

  /// Deletes [id].
  ///
  /// The server answers 409 while a mute still references the calendar, which
  /// is the whole reason the rows show how many use it.
  Future<void> remove(String id) async {
    busy = id;
    failure = null;
    notifyListeners();
    try {
      await client.deleteAlertHolidayCalendar(id);
      await refresh();
    } on ApiUnreachable {
      await refresh();
      failure = const SessionFailure('unreachable', '');
    } on ApiException catch (e) {
      if (e.status == 404) {
        // Already gone. Reload and let the row go rather than say so.
        await refresh();
      } else {
        final reported = e.status == 403
            ? const SessionFailure('alertsForbidden', '')
            : SessionFailure('unexpected', e.message);
        await refresh();
        failure = reported;
      }
    } finally {
      busy = null;
      notifyListeners();
    }
  }
}

/// The delivery log: what was sent, where, and whether it arrived.
///
/// Opened from a channel, or from the channels screen for all of them. The
/// question is always the same one -- "did the page actually go out" -- which
/// is why the filter is the status rather than a search box.
class AlertDeliveriesController extends SectionController<AlertDelivery> {
  AlertDeliveriesController(super.client, {this.channelId = ''});

  /// Empty for every channel. Fixed for the life of the controller: the
  /// screen is opened from one channel or from none.
  final String channelId;

  /// The wire value of [AlertNotificationStatus], or empty for all of them.
  String status = '';

  @override
  String get forbiddenKind => 'alertsForbidden';

  @override
  Future<List<AlertDelivery>> fetch() async =>
      // Filtered by the server, not here: the limit is applied before any
      // filtering, so keeping the failures out of a page of 200 would show
      // the failures among the last 200 notifications rather than the last
      // 200 failures.
      (await client.alertDeliveries(
        channelId: channelId,
        status: status,
      )).deliveries;
}
