// The words for the values the setup forms choose from. A value this build
// does not know is shown as the server writes it.
import '../../l10n/app_localizations.dart';

/// What a rule of this type does.
String ruleTypeHelp(L l, String value) => switch (value) {
  'inventory_change' => l.ruleTypeHelpInventoryChange,
  'anomaly' => l.ruleTypeHelpAnomaly,
  'slo_burn' => l.ruleTypeHelpSloBurn,
  'apm_error' => l.ruleTypeHelpApmError,
  'metric_threshold' => l.ruleTypeHelpMetricThreshold,
  'log_match' => l.ruleTypeHelpLogMatch,
  'no_data' => l.ruleTypeHelpNoData,
  'discovery' => l.ruleTypeHelpDiscovery,
  'apm' => l.ruleTypeHelpApm,
  'apm_no_data' => l.ruleTypeHelpApmNoData,
  'oql' => l.ruleTypeHelpOql,
  _ => value,
};

String ruleAggregation(L l, String value) => switch (value) {
  'avg' => l.ruleFormAggregationsAvg,
  'min' => l.ruleFormAggregationsMin,
  'max' => l.ruleFormAggregationsMax,
  'sum' => l.ruleFormAggregationsSum,
  'last' => l.ruleFormAggregationsLast,
  'count' => l.ruleFormAggregationsCount,
  'rate' => l.ruleFormAggregationsRate,
  'p50' => l.ruleFormAggregationsP50,
  'p95' => l.ruleFormAggregationsP95,
  'p99' => l.ruleFormAggregationsP99,
  _ => value,
};

String ruleSeriesAggregation(L l, String value) => switch (value) {
  'avg' => l.ruleFormSeriesAggregationsAvg,
  'sum' => l.ruleFormSeriesAggregationsSum,
  'min' => l.ruleFormSeriesAggregationsMin,
  'max' => l.ruleFormSeriesAggregationsMax,
  _ => value,
};

String ruleOperator(L l, String value) => switch (value) {
  'gt' => l.ruleFormOperatorsGt,
  'gte' => l.ruleFormOperatorsGte,
  'lt' => l.ruleFormOperatorsLt,
  'lte' => l.ruleFormOperatorsLte,
  _ => value,
};

/// What a rule does while data is missing.
String ruleMissing(L l, String value) => switch (value) {
  'keep' => l.ruleFormMissingKeep,
  'ok' => l.ruleFormMissingOk,
  'breach' => l.ruleFormMissingBreach,
  _ => value,
};

String ruleFilterField(L l, String value) => switch (value) {
  'host.id' => l.ruleFormFieldsHostId,
  'host.name' => l.ruleFormFieldsHostName,
  'service.name' => l.ruleFormFieldsServiceName,
  'attr' => l.ruleFormFieldsAttr,
  'resource' => l.ruleFormFieldsResource,
  _ => value,
};

String ruleFilterOp(L l, String value) => switch (value) {
  'eq' => l.ruleFormOpsEq,
  'neq' => l.ruleFormOpsNeq,
  'in' => l.ruleFormOpsIn,
  'not_in' => l.ruleFormOpsNotIn,
  'contains' => l.ruleFormOpsContains,
  _ => value,
};

String ruleSignal(L l, String value) => switch (value) {
  'host' => l.ruleFormSignalsHost,
  'metric' => l.ruleFormSignalsMetric,
  'log' => l.ruleFormSignalsLog,
  _ => value,
};

String ruleEvent(L l, String value) => switch (value) {
  'service_disappeared' => l.ruleFormEventsServiceDisappeared,
  'port_opened' => l.ruleFormEventsPortOpened,
  'new_group' => l.ruleFormEventsNewGroup,
  'regressed' => l.ruleFormEventsRegressed,
  _ => value,
};

String ruleApmMetric(L l, String value) => switch (value) {
  'throughput' => l.ruleFormApmMetricsThroughput,
  'error_rate' => l.ruleFormApmMetricsErrorRate,
  'errors' => l.ruleFormApmMetricsErrors,
  'avg_ms' => l.ruleFormApmMetricsAvgMs,
  'p50_ms' => l.ruleFormApmMetricsP50Ms,
  'p95_ms' => l.ruleFormApmMetricsP95Ms,
  'p99_ms' => l.ruleFormApmMetricsP99Ms,
  'apdex' => l.ruleFormApmMetricsApdex,
  _ => value,
};

String ruleAnomalySignal(L l, String value) => switch (value) {
  'metric' => l.ruleFormAnomalySignalsMetric,
  'apm' => l.ruleFormAnomalySignalsApm,
  _ => value,
};

String ruleSeasonality(L l, String value) => switch (value) {
  'none' => l.ruleFormSeasonalitiesNone,
  'hourly' => l.ruleFormSeasonalitiesHourly,
  'daily' => l.ruleFormSeasonalitiesDaily,
  'weekly' => l.ruleFormSeasonalitiesWeekly,
  _ => value,
};

String ruleDirection(L l, String value) => switch (value) {
  'upper' => l.ruleFormDirectionsUpper,
  'lower' => l.ruleFormDirectionsLower,
  'both' => l.ruleFormDirectionsBoth,
  _ => value,
};

/// What a query may not have in a rule.
String ruleOqlIssue(L l, String value) => switch (value) {
  'columns' => l.ruleOqlColumns,
  'timeseries' => l.ruleOqlTimeseries,
  'since' => l.ruleOqlSince,
  'until' => l.ruleOqlUntil,
  'compare' => l.ruleOqlCompare,
  'histogram' => l.ruleOqlHistogram,
  'variables' => l.ruleOqlVariables,
  _ => value,
};

String channelTypeName(L l, String value) => switch (value) {
  'slack' => l.channelFormTypesSlack,
  'email' => l.channelFormTypesEmail,
  'webhook' => l.channelFormTypesWebhook,
  'teams' => l.channelFormTypesTeams,
  'pagerduty' => l.channelFormTypesPagerduty,
  'opsgenie' => l.channelFormTypesOpsgenie,
  'telegram' => l.channelFormTypesTelegram,
  _ => value,
};

String syntheticKindName(L l, String value) => switch (value) {
  'http' => l.syntheticKindHttp,
  'tcp' => l.syntheticKindTcp,
  'dns' => l.syntheticKindDns,
  'tls' => l.syntheticKindTls,
  _ => value,
};

String syntheticKindHint(L l, String value) => switch (value) {
  'http' => l.syntheticKindHintHttp,
  'tcp' => l.syntheticKindHintTcp,
  'dns' => l.syntheticKindHintDns,
  'tls' => l.syntheticKindHintTls,
  _ => value,
};

String syntheticAssertionName(L l, String value) => switch (value) {
  'none' => l.syntheticAssertionNone,
  'contains' => l.syntheticAssertionContains,
  'not_contains' => l.syntheticAssertionNotContains,
  'json_path' => l.syntheticAssertionJsonPath,
  _ => value,
};

String syntheticIssue(L l, String value) => switch (value) {
  'hostPort' => l.syntheticCheckHostPort,
  'hostname' => l.syntheticCheckHostname,
  'warningDays' => l.syntheticCheckWarningDays,
  'required' => l.syntheticCheckRequired,
  'url' => l.syntheticCheckUrl,
  'expectedStatus' => l.syntheticCheckExpectedStatus,
  'headers' => l.syntheticCheckHeaders,
  'timeout' => l.syntheticCheckTimeout,
  'interval' => l.syntheticCheckInterval,
  'assertionValue' => l.syntheticCheckAssertionValue,
  'assertionPath' => l.syntheticCheckAssertionPath,
  _ => value,
};

String cloudServiceName(L l, String value) => switch (value) {
  'rds' => l.cloudServiceRds,
  's3' => l.cloudServiceS3,
  'lambda' => l.cloudServiceLambda,
  'sqs' => l.cloudServiceSqs,
  'dynamodb' => l.cloudServiceDynamodb,
  'elb' => l.cloudServiceElb,
  'elasticache' => l.cloudServiceElasticache,
  'azure_sql' => l.cloudServiceAzureSql,
  'azure_storage' => l.cloudServiceAzureStorage,
  'azure_vm' => l.cloudServiceAzureVm,
  'azure_functions' => l.cloudServiceAzureFunctions,
  'azure_cosmos' => l.cloudServiceAzureCosmos,
  'cloud_sql' => l.cloudServiceCloudSql,
  'gcs' => l.cloudServiceGcs,
  'cloud_functions' => l.cloudServiceCloudFunctions,
  'pubsub' => l.cloudServicePubsub,
  'gce' => l.cloudServiceGce,
  _ => value,
};

String cloudCredentialName(L l, String value) => switch (value) {
  'access_key_id' => l.cloudCredentialAccessKeyId,
  'secret_access_key' => l.cloudCredentialSecretAccessKey,
  'session_token' => l.cloudCredentialSessionToken,
  'tenant_id' => l.cloudCredentialTenantId,
  'client_id' => l.cloudCredentialClientId,
  'client_secret' => l.cloudCredentialClientSecret,
  'client_email' => l.cloudCredentialClientEmail,
  'private_key' => l.cloudCredentialPrivateKey,
  'token_uri' => l.cloudCredentialTokenUri,
  _ => value,
};

String cloudScopeName(L l, String value) => switch (value) {
  'region' => l.cloudScopeOneRegion,
  'subscription' => l.cloudScopeOneSubscription,
  'project' => l.cloudScopeOneProject,
  'scope' => l.cloudScopeOneScope,
  _ => value,
};

String cloudScopesName(L l, String value) => switch (value) {
  'region' => l.cloudScopeManyRegion,
  'subscription' => l.cloudScopeManySubscription,
  'project' => l.cloudScopeManyProject,
  'scope' => l.cloudScopeManyScope,
  _ => value,
};

String cloudIssue(L l, String value) => switch (value) {
  'required' => l.cloudCheckRequired,
  'scopes' => l.cloudCheckScopes,
  'services' => l.cloudCheckServices,
  'interval' => l.cloudCheckInterval,
  'maxMetrics' => l.cloudCheckMaxMetrics,
  'maxCalls' => l.cloudCheckMaxCalls,
  'credentials' => l.cloudCheckCredentials,
  _ => value,
};

String jobIssue(L l, String value) => switch (value) {
  'required' => l.jobCheckRequired,
  'cron' => l.jobCheckCron,
  'interval' => l.jobCheckInterval,
  'grace' => l.jobCheckGrace,
  'timeZone' => l.jobCheckTimeZone,
  _ => value,
};

String sloIssue(L l, String value) => switch (value) {
  'required' => l.sloCheckRequired,
  'objective' => l.sloCheckObjective,
  'latency' => l.sloCheckLatency,
  _ => value,
};
