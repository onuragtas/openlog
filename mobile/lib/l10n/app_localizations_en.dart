// ignore: unused_import
import 'package:intl/intl.dart' as intl;
import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for English (`en`).
class LEn extends L {
  LEn([String locale = 'en']) : super(locale);

  @override
  String get appTitle => 'openlog';

  @override
  String get serverNotOffered =>
      'This server does not offer this yet. It comes with a newer openlog on the server.';

  @override
  String get infraSortName => 'Name';

  @override
  String get infraSortOs => 'Operating system';

  @override
  String get infraSortCpu => 'CPU';

  @override
  String get infraSortMemory => 'Memory';

  @override
  String get infraSortDisk => 'Disk';

  @override
  String get infraSortLoad => 'Load';

  @override
  String get infraSortAgent => 'Agent';

  @override
  String get infraSortLastSeen => 'Last seen';

  @override
  String get infraSortState => 'State';

  @override
  String get infraSortImage => 'Image';

  @override
  String get infraSortCompose => 'Compose';

  @override
  String get infraSortHost => 'Host';

  @override
  String get infraSortStatus => 'Status';

  @override
  String get infraSortRestarts => 'Restarts';

  @override
  String get infraSortWorkload => 'Workload';

  @override
  String get infraSortNode => 'Node';

  @override
  String get infraSortIp => 'IP';

  @override
  String get infraSortAge => 'Age';

  @override
  String get infraSortCluster => 'Cluster';

  @override
  String get infraSortKind => 'Kind';

  @override
  String get infraSortHealth => 'Health';

  @override
  String get infraSortReplicas => 'Replicas';

  @override
  String get infraSortKubelet => 'Kubelet';

  @override
  String get infraSortInstance => 'Instance';

  @override
  String get infraSortCost => 'Cost';

  @override
  String get infraSortIdle => 'Idle';

  @override
  String get infraSortService => 'Service';

  @override
  String get infraSortEnvironment => 'Environment';

  @override
  String get infraSortContainers => 'Containers';

  @override
  String get infraSortType => 'Type';

  @override
  String get infraSortTotal => 'Total';

  @override
  String get infraSortSamples => 'Samples';

  @override
  String get infraSortAdvisory => 'Advisory';

  @override
  String get infraSortSeverity => 'Severity';

  @override
  String get infraSortScore => 'CVSS';

  @override
  String get infraSortHosts => 'Hosts';

  @override
  String get infraSortPackage => 'Package';

  @override
  String get infraSortVersion => 'Installed → fixed';

  @override
  String get infraSortEcosystem => 'Release';

  @override
  String get sloStatusHealthy => 'Healthy';

  @override
  String get sloStatusWarning => 'Budget low';

  @override
  String get sloStatusExhausted => 'Budget exhausted';

  @override
  String get sloStatusNone => 'No data';

  @override
  String sloWindowDays(int count) {
    return '$count d';
  }

  @override
  String get sloSliAvailability => 'Availability';

  @override
  String get sloSliLatency => 'Latency';

  @override
  String get sloObjective => 'Target';

  @override
  String get sloRemaining => 'Budget left';

  @override
  String get sloBurnRate => 'Burn rate';

  @override
  String get sloRequests => 'Requests';

  @override
  String get sloBad => 'Bad requests';

  @override
  String get sloBudgetTitle => 'Error budget';

  @override
  String get sloSeriesEmpty => 'No requests in this window yet.';

  @override
  String get sloBudgetFull => 'Full budget';

  @override
  String get sloBudgetEmpty => 'Exhausted';

  @override
  String get sloBurnTitle => 'Burn rate windows';

  @override
  String get sloBurnHint =>
      'A window alerts when the budget burns at least this many times too fast over both its long and its short window.';

  @override
  String get sloBurnFast => 'Fast (1 h / 5 m)';

  @override
  String get sloBurnSlow => 'Slow (6 h / 30 m)';

  @override
  String get sloBurnBreaching => 'Burning';

  @override
  String get sloBurnOk => 'Within budget';

  @override
  String get sloBurnThreshold => 'Alerts at';

  @override
  String get sloBurnLong => 'Long window';

  @override
  String get sloBurnShort => 'Short window';

  @override
  String get sloCheckLatency =>
      'Enter a whole number of milliseconds between 1 and 600000.';

  @override
  String get sloCheckObjective =>
      'Enter a percentage of at least 50 and below 100.';

  @override
  String get sloCheckRequired => 'Required.';

  @override
  String sloDeleteBody(String name) {
    return '“$name” and its error budget are gone. Burn rate rules that watch it stop working.';
  }

  @override
  String get sloDeleteTitle => 'Delete this SLO?';

  @override
  String get sloFormCreate => 'Create SLO';

  @override
  String get sloFormCreateTitle => 'New SLO';

  @override
  String get sloFormDescription => 'Description';

  @override
  String get sloFormEditTitle => 'Edit SLO';

  @override
  String get sloFormEnvironment => 'Environment';

  @override
  String get sloFormEnvironmentHint => 'Empty = every environment';

  @override
  String get sloFormLatencyThreshold => 'Latency threshold (ms)';

  @override
  String get sloFormName => 'Name';

  @override
  String get sloFormNamespace => 'Namespace';

  @override
  String get sloFormNamespaceHint => 'Empty = every namespace';

  @override
  String get sloFormObjective => 'Objective (%)';

  @override
  String get sloFormObjectiveHint =>
      'At least 50 and below 100, for example 99.9';

  @override
  String get sloFormSave => 'Save';

  @override
  String get sloFormService => 'Service';

  @override
  String get sloFormSliType => 'SLI';

  @override
  String get sloFormWindow => 'Rolling window';

  @override
  String get sloHintAvailability => 'Good = requests that did not fail.';

  @override
  String get sloHintLatency =>
      'Good = requests at or below the threshold, counted from the stored duration histogram.';

  @override
  String get sloNew => 'New SLO';

  @override
  String get jobStateOk => 'OK';

  @override
  String get jobStateLate => 'Late';

  @override
  String get jobStateFailing => 'Failing';

  @override
  String get jobStateRunning => 'Running';

  @override
  String get jobStatePaused => 'Paused';

  @override
  String get jobStateUnknown => 'No data';

  @override
  String get jobRunSuccess => 'Success';

  @override
  String get jobRunFailure => 'Failed';

  @override
  String get jobRunMissed => 'Missed';

  @override
  String get jobRunOverrun => 'Overrun';

  @override
  String get jobRunRunning => 'Running';

  @override
  String jobEvery(String interval) {
    return 'every $interval';
  }

  @override
  String get jobRuns => 'Runs (7 d)';

  @override
  String get jobFailures => 'Failures';

  @override
  String get jobMissed => 'Missed';

  @override
  String get jobAvg => 'Average';

  @override
  String get jobMax => 'Longest';

  @override
  String get jobNextRun => 'Next due';

  @override
  String get jobPingUrl => 'Ping URL';

  @override
  String get jobLastOutput => 'Last output';

  @override
  String get jobRunsTitle => 'Runs';

  @override
  String get jobRunsEmpty => 'No run in this range yet.';

  @override
  String get jobDuration => 'Duration';

  @override
  String get jobLate => 'Late';

  @override
  String get jobExit => 'Exit';

  @override
  String get jobCheckCron =>
      'Enter five fields (minute hour day month weekday) or a macro such as @daily.';

  @override
  String get jobCheckGrace => 'Enter a number of seconds between 0 and 86400.';

  @override
  String get jobCheckInterval =>
      'Enter a number of seconds between 60 and 7776000.';

  @override
  String get jobCheckRequired => 'Enter a name.';

  @override
  String get jobCheckTimeZone =>
      'Enter an IANA time zone such as Europe/Istanbul.';

  @override
  String jobDeleteBody(String name) {
    return 'The ping URL of “$name” stops working, and a missed run is not noticed any more.';
  }

  @override
  String get jobDeleteTitle => 'Delete this monitor?';

  @override
  String get jobDetailCommand => 'Command';

  @override
  String get jobDetailPingHint =>
      'Put this at the end of the crontab line. \$? is the exit status of the command before it, so one line reports both that the job ran and whether it worked.';

  @override
  String get jobDetailPingTitle => 'How the job reports';

  @override
  String get jobDetailRotate => 'New ping URL';

  @override
  String get jobDetailSimpleCommand => 'Show the one-line version';

  @override
  String get jobDetailStartCommand => 'Also report the start';

  @override
  String get jobDetailStartHint =>
      'Reporting the start makes an overrun visible: a run that began and never reported an end is not the same as a run that never began.';

  @override
  String get jobDetailTokenNote =>
      'The URL is public by construction — it lives in a crontab. What it authorizes is this monitor\'s own status; if it leaks, replace it with “New ping URL”.';

  @override
  String get jobFormCreate => 'Create monitor';

  @override
  String get jobFormCreateTitle => 'New job monitor';

  @override
  String get jobFormCron => 'Cron expression';

  @override
  String get jobFormCronHint =>
      'Five fields (minute hour day month weekday) or a macro such as @daily. The same line as the crontab that runs the job.';

  @override
  String get jobFormDescription => 'Description';

  @override
  String get jobFormDescriptionHint =>
      'What the job does, shown next to an alert about it.';

  @override
  String get jobFormEditTitle => 'Edit monitor';

  @override
  String get jobFormEnabled => 'Expect this job to report';

  @override
  String get jobFormEnabledHint =>
      'Turning this off stops the missed-run checks; the ping URL keeps working.';

  @override
  String get jobFormGrace => 'Grace period';

  @override
  String get jobFormGraceHint =>
      'How long after the expected time a report may still arrive before the run counts as missed.';

  @override
  String get jobFormInterval => 'Report at least every';

  @override
  String get jobFormIntervalHint =>
      '60 seconds to 90 days. Measured from the last report, not from a fixed grid.';

  @override
  String get jobFormKind => 'Schedule type';

  @override
  String get jobFormName => 'Name';

  @override
  String get jobFormSave => 'Save';

  @override
  String get jobFormTags => 'Tags';

  @override
  String get jobFormTagsHint =>
      'Comma separated; they group the monitors in the list.';

  @override
  String get jobFormTimeZone => 'Time zone';

  @override
  String get jobFormTimeZoneHint =>
      'The zone the expression is read in, so a nightly job keeps its local hour across a daylight-saving change.';

  @override
  String get jobKindCron => 'Cron schedule';

  @override
  String get jobKindHintCron =>
      'The crontab expression that starts the job; openlog expects a report at each occurrence.';

  @override
  String get jobKindHintInterval =>
      'The job reports at least this often, whenever it runs — what a daemon\'s heartbeat is.';

  @override
  String get jobKindInterval => 'Heartbeat';

  @override
  String get jobNew => 'New monitor';

  @override
  String get jobRotateBody =>
      'The old address stops working at once. Put the new one into the crontab, or the runs count as missed.';

  @override
  String get jobRotateTitle => 'Replace the ping URL?';

  @override
  String get vulnSeverityCritical => 'Critical';

  @override
  String get vulnSeverityHigh => 'High';

  @override
  String get vulnSeverityMedium => 'Medium';

  @override
  String get vulnSeverityLow => 'Low';

  @override
  String get vulnSeverityNone => 'Unrated';

  @override
  String vulnFilterAll(int count) {
    return 'All ($count)';
  }

  @override
  String get vulnNoFindings => 'No open findings of this advisory.';

  @override
  String vulnNoFix(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count hosts run a version the advisory has no fix for yet; upgrading will not resolve it.',
      one:
          '$count host runs a version the advisory has no fix for yet; upgrading will not resolve it.',
    );
    return '$_temp0';
  }

  @override
  String get vulnHostEmpty => 'No vulnerable package on this host.';

  @override
  String get vulnHostEmptyHint =>
      'Every package of its latest inventory snapshot was compared with the advisories of its release.';

  @override
  String get hostTabMetrics => 'Metrics';

  @override
  String get hostTabInventory => 'Inventory';

  @override
  String get hostTabVulns => 'Vulnerabilities';

  @override
  String get hostChartCpu => 'CPU utilization by mode';

  @override
  String get hostChartLoad => 'Load average';

  @override
  String get hostChartMemory => 'Memory usage by state';

  @override
  String get hostChartFilesystem => 'Filesystem utilization by mountpoint';

  @override
  String get hostChartDisk => 'Disk I/O';

  @override
  String get hostChartNetwork => 'Network I/O';

  @override
  String get hostChartBusy => 'Busy';

  @override
  String get hostInvNoSnapshot =>
      'This host has not sent a complete inventory snapshot yet.';

  @override
  String get hostInvEmpty => 'No inventory items.';

  @override
  String get hostInvAll => 'All';

  @override
  String get hostInvSearch => 'Filter by key or value…';

  @override
  String hostInvCount(int shown, int total) {
    return '$shown of $total';
  }

  @override
  String get hostInvNoMatch => 'No items match the filter.';

  @override
  String get costHostTitle => 'Cost';

  @override
  String costHostPerHour(String value) {
    return '$value per hour';
  }

  @override
  String costHostIdleShare(int percent) {
    return '$percent% idle';
  }

  @override
  String get costHostNotPriced =>
      'openlog could not price this host: it reported no cloud instance type and no CPU or memory capacity.';

  @override
  String get costHostFallback => 'Estimated from vCPU and memory';

  @override
  String get costHostOversubscribed =>
      'Its containers added up to more than the host used, so their shares were scaled down.';

  @override
  String get costHostServices => 'Services on this host';

  @override
  String get costHostContainers => 'Containers on this host';

  @override
  String costHostShare(int percent) {
    return '$percent% of the host';
  }

  @override
  String get workloadReplicas => 'Ready / desired';

  @override
  String get workloadAvailable => 'Available';

  @override
  String get workloadUpdated => 'Up to date';

  @override
  String get workloadSucceeded => 'Succeeded';

  @override
  String get workloadFailed => 'Failed';

  @override
  String get workloadHpa => 'Autoscaler';

  @override
  String workloadHpaValue(
    String name,
    String current,
    String desired,
    String min,
    String max,
  ) {
    return '$name: $current → $desired (min $min, max $max)';
  }

  @override
  String get workloadPods => 'Pods';

  @override
  String get workloadPodsEmpty =>
      'No pods of this workload in this time range.';

  @override
  String get workloadAllPods => 'Open in pod list';

  @override
  String get workloadEvents => 'Events';

  @override
  String get workloadEventsEmpty =>
      'No events of this workload in this time range.';

  @override
  String get containerServicesTitle => 'APM services';

  @override
  String get containerServicesEmpty =>
      'No APM service reported from this container in this range.';

  @override
  String get ruleTypeMetricThreshold => 'Metric threshold';

  @override
  String get ruleTypeLogMatch => 'Log match count';

  @override
  String get ruleTypeNoData => 'No data';

  @override
  String get ruleTypeDiscovery => 'Discovery event';

  @override
  String get ruleTypeApm => 'APM';

  @override
  String get ruleTypeApmNoData => 'APM service silent';

  @override
  String get ruleTypeApmError => 'APM error group';

  @override
  String get ruleTypeOql => 'OQL query';

  @override
  String get ruleTypeSloBurn => 'SLO burn rate';

  @override
  String get ruleTypeAnomaly => 'Baseline (anomaly)';

  @override
  String get ruleLastEvaluated => 'Last evaluated';

  @override
  String get ruleNotEvaluated => 'not yet';

  @override
  String get ruleNextEvaluation => 'Next evaluation';

  @override
  String get ruleConditionTitle => 'Condition';

  @override
  String get ruleSeriesTitle => 'Series';

  @override
  String get ruleSeriesEmpty => 'It is not watching any series yet.';

  @override
  String get ruleChannels => 'Channels';

  @override
  String get ruleLabels => 'Labels';

  @override
  String get ruleRunbook => 'Runbook';

  @override
  String get ruleHistoryTitle => 'Evaluation history';

  @override
  String ruleHistoryHours(int hours) {
    return '$hours h';
  }

  @override
  String get ruleHistoryEmpty => 'No evaluations recorded in this range yet.';

  @override
  String ruleHistorySummary(int count, int errors, int ms) {
    return '$count evaluations, $errors errors; the last one took $ms ms.';
  }

  @override
  String get ruleHistoryTruncated => 'Only part of the series is shown.';

  @override
  String get muteDayMon => 'Mon';

  @override
  String get muteDayTue => 'Tue';

  @override
  String get muteDayWed => 'Wed';

  @override
  String get muteDayThu => 'Thu';

  @override
  String get muteDayFri => 'Fri';

  @override
  String get muteDaySat => 'Sat';

  @override
  String get muteDaySun => 'Sun';

  @override
  String get muteOrdinalFirst => 'First';

  @override
  String get muteOrdinalSecond => 'Second';

  @override
  String get muteOrdinalThird => 'Third';

  @override
  String get muteOrdinalFourth => 'Fourth';

  @override
  String get muteOrdinalLast => 'Last';

  @override
  String get muteOpEq => 'equals';

  @override
  String get muteOpNeq => 'not equals';

  @override
  String get muteOpContains => 'contains';

  @override
  String muteSummaryMonthday(String days) {
    return 'Monthly on day $days';
  }

  @override
  String muteSummaryNthDay(String ordinal, String day) {
    return '$ordinal $day of the month';
  }

  @override
  String muteSummaryNthWeekday(String ordinal) {
    return '$ordinal weekday of the month';
  }

  @override
  String muteExceptionsSummary(int dates, int calendars) {
    return 'Exceptions: $dates dates, $calendars calendars';
  }

  @override
  String get muteEditTitle => 'Edit mute';

  @override
  String get muteName => 'Name';

  @override
  String get muteComment => 'Comment';

  @override
  String get muteRecurringToggle => 'Repeat on selected days';

  @override
  String get muteCreate => 'Create mute';

  @override
  String get muteSave => 'Save mute';

  @override
  String muteCreatedBy(String email) {
    return 'Created by $email';
  }

  @override
  String get muteStarts => 'Starts';

  @override
  String get muteEnds => 'Ends';

  @override
  String get muteWeekly => 'Weekly';

  @override
  String get muteMonthly => 'Monthly';

  @override
  String get muteTimezone => 'Time zone';

  @override
  String get muteStartTime => 'From (local time)';

  @override
  String get muteEndTime => 'To (local time)';

  @override
  String get muteEndTimeHint => 'Earlier than the start = next day.';

  @override
  String get muteModeMonthday => 'Day of the month';

  @override
  String get muteModeWeekday => 'Weekday of the month';

  @override
  String get muteCustomRule => 'Custom rule';

  @override
  String get muteMonthDays => 'Days of the month';

  @override
  String get muteMonthDaysHint => 'Comma-separated, 1–31; -1 is the last day.';

  @override
  String get muteMonthDaysInvalid => 'Enter days between 1 and 31 or -1 … -31.';

  @override
  String get muteAnyWeekday => 'Weekday (Mon–Fri)';

  @override
  String get muteExceptions => 'Exceptions';

  @override
  String get muteExceptionsHint =>
      'No occurrence starts on these local dates or on the dates of the selected holiday calendars.';

  @override
  String get muteAddException => 'Add date';

  @override
  String get muteUpcoming => 'Next occurrences';

  @override
  String get muteUpcomingInvalid =>
      'Complete the schedule to see its next occurrences.';

  @override
  String get muteUpcomingNone => 'No further occurrences.';

  @override
  String get muteRules => 'Rules';

  @override
  String get muteRulesHint => 'None selected = all rules.';

  @override
  String get muteMatchers => 'Label matchers';

  @override
  String get muteAddMatcher => 'Add matcher';

  @override
  String get muteRemoveMatcher => 'Remove matcher';

  @override
  String get mutesEdit => 'Edit';

  @override
  String get mutesDelete => 'Delete';

  @override
  String get mutesDetailed => 'New mute, with every option';

  @override
  String get mutesStatusScheduled => 'scheduled';

  @override
  String get mutesStatusEnded => 'ended';

  @override
  String get serverTitle => 'Connect to openlog';

  @override
  String get serverDescription =>
      'openlog runs on your own server. The address below is the hosted one — replace it with yours if you run your own.';

  @override
  String get serverAddressLabel => 'Server address';

  @override
  String get serverContinue => 'Continue';

  @override
  String get serverChecking => 'Checking…';

  @override
  String get serverInvalidAddress => 'That does not look like an address.';

  @override
  String serverUnreachable(String address) {
    return 'Cannot reach $address. Check the address and your connection.';
  }

  @override
  String get serverNotOpenlog =>
      'That address answered, but not like an openlog server.';

  @override
  String get serverChange => 'Change server';

  @override
  String get signInTitle => 'Sign in to openlog';

  @override
  String get signInDescription =>
      'Use the e-mail address and password of your openlog account.';

  @override
  String get emailLabel => 'E-mail';

  @override
  String get emailHint => 'you@example.com';

  @override
  String get passwordLabel => 'Password';

  @override
  String get signInSubmit => 'Sign in';

  @override
  String get signInChecking => 'Signing in…';

  @override
  String get signInInvalid => 'Wrong e-mail address or password.';

  @override
  String get signInCode => 'Code';

  @override
  String get signInCodeHint => 'Six digits, or one of your recovery codes.';

  @override
  String get signInCodeDescription =>
      'The password is right. Enter the code of your authenticator app.';

  @override
  String get signInCodeBack => 'Back';

  @override
  String get signInCodeWrong =>
      'Wrong code. Each code works once: wait for the next one and try again.';

  @override
  String get signInCodeExpired =>
      'This sign-in took too long or had too many wrong codes. Enter your password again.';

  @override
  String get twoFactorTitle => 'Two-factor sign-in';

  @override
  String get twoFactorOn => 'Two-factor sign-in on';

  @override
  String get twoFactorOff => 'Two-factor sign-in off';

  @override
  String get twoFactorStateOn => 'On';

  @override
  String get twoFactorStateOff => 'Off';

  @override
  String get twoFactorRequired => 'Two-factor sign-in required';

  @override
  String get twoFactorRetry => 'I have set it up';

  @override
  String get twoFactorDescription =>
      'After the password, openlog asks for a code of an authenticator app on your phone. A guessed or leaked password is then not enough to sign in.';

  @override
  String get twoFactorSetUp => 'Set up two-factor sign-in';

  @override
  String get twoFactorUnavailable =>
      'Not available for this account. It needs a password (with single sign-on, the identity provider asks for the second factor) and OPENLOG_SECRETS_KEY on the server.';

  @override
  String get twoFactorScan =>
      'Scan this code with your authenticator app, then enter the six digits it shows.';

  @override
  String get twoFactorQrLabel => 'QR code for the authenticator app';

  @override
  String get twoFactorManual => 'Or type this key into the app:';

  @override
  String get twoFactorOpenApp => 'Open an authenticator app on this phone';

  @override
  String get twoFactorNoApp =>
      'No app on this phone takes the key. Type it into your authenticator app.';

  @override
  String get twoFactorTurnOffBody =>
      'A password alone signs you in after that.';

  @override
  String get twoFactorNewCodesBody => 'The codes you have now stop working.';

  @override
  String get twoFactorResetTitle => 'Remove the second factor?';

  @override
  String twoFactorResetBody(String email) {
    return '$email signs in with the password alone until they set it up again.';
  }

  @override
  String get twoFactorCodesLeave =>
      'These codes are shown only now. Close only when you have saved them.';

  @override
  String get twoFactorCode => 'Code from the app';

  @override
  String get twoFactorTurnOn => 'Turn on';

  @override
  String get twoFactorTurnOff => 'Turn off';

  @override
  String get twoFactorNewCodes => 'New recovery codes';

  @override
  String twoFactorCodesLeft(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count recovery codes left',
      one: '$count recovery code left',
    );
    return '$_temp0';
  }

  @override
  String get twoFactorRecoveryTitle => 'Your recovery codes';

  @override
  String get twoFactorRecoveryNote =>
      'Each signs you in once if you lose your phone. They are shown only now: keep them somewhere safe, but not on that phone.';

  @override
  String get twoFactorSaved => 'I have saved them';

  @override
  String get twoFactorReset => 'Reset';

  @override
  String twoFactorGate(String org, String url) {
    return '$org requires two-factor sign-in. Set it up here, or in a browser at $url under Settings → Security, then come back.';
  }

  @override
  String get signInRateLimited =>
      'Too many failed attempts. Wait a few minutes and try again.';

  @override
  String get signInRequired => 'E-mail address and password are required.';

  @override
  String get signInStaticMode =>
      'This server runs with OPENLOG_AUTH_MODE=static and has no user accounts.';

  @override
  String get deviceNameLabel => 'Device name';

  @override
  String get deviceNameHelp =>
      'Shown in your session list, so you can tell this device from your others and sign it out.';

  @override
  String get deviceNameRequired => 'A device name is required.';

  @override
  String get signUpPrompt => 'No account?';

  @override
  String get signUpLink => 'Create an account';

  @override
  String get signUpTitle => 'Create your openlog account';

  @override
  String get signUpDescription =>
      'Start a new organization. You become its owner and can invite your team.';

  @override
  String get nameLabel => 'Your name';

  @override
  String get orgLabel => 'Organization name';

  @override
  String get orgHint => 'e.g. Acme Inc.';

  @override
  String passwordHintMin(int min) {
    return 'At least $min characters, and not your e-mail address.';
  }

  @override
  String get signUpSubmit => 'Create account';

  @override
  String get signUpSubmitting => 'Creating the account…';

  @override
  String get signUpRequired =>
      'Organization name, e-mail address and password are required.';

  @override
  String get signUpDisabled =>
      'Sign-up is closed on this server. Ask an administrator of your organization for an invitation.';

  @override
  String get signUpEmailTaken =>
      'An account with this e-mail address already exists. Sign in instead.';

  @override
  String get signUpRateLimited => 'Too many sign-up attempts. Try again later.';

  @override
  String signUpOnWeb(String address) {
    return 'This server asks for a CAPTCHA when signing up, which this app cannot show. Create the account at $address in a browser, then sign in here.';
  }

  @override
  String get signUpVerificationNote =>
      'We will e-mail you a link to confirm your address.';

  @override
  String get haveAccount => 'Already have an account?';

  @override
  String get toSignIn => 'Sign in';

  @override
  String homeSignedInAs(String email) {
    return 'Signed in as $email';
  }

  @override
  String get homeOrganization => 'Organization';

  @override
  String get homeRole => 'Role';

  @override
  String get homeSignOut => 'Sign out';

  @override
  String get homeNextPhase =>
      'Alerts, services and logs arrive in the next phase.';

  @override
  String get homeSwitchOrganization => 'Switch organization';

  @override
  String get roleOwner => 'Owner';

  @override
  String get roleAdmin => 'Admin';

  @override
  String get roleMember => 'Member';

  @override
  String get roleViewer => 'Viewer';

  @override
  String get roleUnknown => 'Unknown role';

  @override
  String get retry => 'Try again';

  @override
  String get cancel => 'Cancel';

  @override
  String get editPickFromList => 'Pick from a list';

  @override
  String get editUnit => 'Unit';

  @override
  String recordCopyOf(String name) {
    return '$name (copy)';
  }

  @override
  String get recordDuplicate => 'Duplicate';

  @override
  String get recordRetry => 'Try again';

  @override
  String errorUnexpected(String detail) {
    return 'Something went wrong: $detail';
  }

  @override
  String get alertsTitle => 'Alerts';

  @override
  String get alertsEmpty => 'Nothing is firing.';

  @override
  String get alertsEmptyHint =>
      'Open alerts show up here the moment a rule fires.';

  @override
  String get alertsForbidden => 'Your role does not allow reading alerts.';

  @override
  String get alertsAlreadyResolved =>
      'That alert resolved before it could be acknowledged.';

  @override
  String get alertsAcknowledge => 'Acknowledge';

  @override
  String alertsAcknowledgedBy(String email) {
    return 'Acknowledged by $email';
  }

  @override
  String get alertsAcknowledgedUnknown => 'Acknowledged';

  @override
  String alertsCounts(int open, int acknowledged) {
    return '$open open, $acknowledged acknowledged';
  }

  @override
  String alertsResolvedRecently(int count) {
    return '$count resolved in the last 7 days';
  }

  @override
  String get alertsMuted => 'Muted';

  @override
  String get alertsFlapping => 'Flapping';

  @override
  String alertsOpened(String when) {
    return 'Opened $when';
  }

  @override
  String get severityCritical => 'Critical';

  @override
  String get severityWarning => 'Warning';

  @override
  String get severityInfo => 'Info';

  @override
  String get severityUnknown => 'Unknown severity';

  @override
  String get refresh => 'Refresh';

  @override
  String get justNow => 'just now';

  @override
  String minutesAgo(int count) {
    return '${count}m ago';
  }

  @override
  String hoursAgo(int count) {
    return '${count}h ago';
  }

  @override
  String daysAgo(int count) {
    return '${count}d ago';
  }

  @override
  String get navAlerts => 'Alerts';

  @override
  String get navLogs => 'Logs';

  @override
  String get servicesEmpty => 'No service has reported in the last hour.';

  @override
  String get servicesSearch => 'Search services';

  @override
  String get servicesForbidden => 'Your role does not allow reading services.';

  @override
  String get svcThroughput => 'rpm';

  @override
  String get svcErrorRate => 'errors';

  @override
  String get svcP95 => 'p95';

  @override
  String get svcApdex => 'Apdex';

  @override
  String get svcNoData => '—';

  @override
  String get logsEmpty => 'No log records match.';

  @override
  String get logsSearch => 'Search in the message';

  @override
  String get logsForbidden => 'Your role does not allow reading logs.';

  @override
  String get logsSeverity => 'Severity';

  @override
  String get logsSeverityAll => 'All';

  @override
  String get logsNoService => 'no service';

  @override
  String get navDashboards => 'Dashboards';

  @override
  String get dashboardsEmpty => 'No dashboard yet.';

  @override
  String get dashboardsSearch => 'Search dashboards';

  @override
  String get dashboardsForbidden =>
      'Your role does not allow reading dashboards.';

  @override
  String dashboardWidgets(int count, int pages) {
    return '$count widgets on $pages pages';
  }

  @override
  String get dashboardNoQuery => 'Nothing to run';

  @override
  String get dashboardWidgetFailed => 'This widget\'s query did not answer.';

  @override
  String get dashboardLoading => 'Running the queries…';

  @override
  String get navApm => 'APM';

  @override
  String get navOperator => 'Operator';

  @override
  String get navSignOutEverywhere => 'Sign out everywhere (IdP)';

  @override
  String get navSettings => 'Settings';

  @override
  String get navMain => 'Main navigation';

  @override
  String get settingsAccount => 'Account';

  @override
  String get closeMenu => 'Close menu';

  @override
  String get navHosts => 'Hosts';

  @override
  String get navContainers => 'Containers';

  @override
  String get navKubernetes => 'Kubernetes';

  @override
  String get navDatabases => 'Databases';

  @override
  String get navSlos => 'SLOs';

  @override
  String get navSynthetics => 'Synthetics';

  @override
  String get navJobs => 'Job monitoring';

  @override
  String get navVulnerabilities => 'Vulnerabilities';

  @override
  String get sectionForbidden =>
      'Your role does not allow reading this section.';

  @override
  String get sectionSearch => 'Search';

  @override
  String get hostsEmpty => 'No host is reporting.';

  @override
  String get containersEmpty => 'No container is reporting.';

  @override
  String get podsEmpty => 'No pod found.';

  @override
  String get databasesEmpty =>
      'No database sends query statistics yet. Enable query monitoring on the infra agent of the database host (config.yaml) and restart it:\nintegrations.postgresql.query_stats.enabled: true';

  @override
  String get slosEmpty => 'No SLO defined.';

  @override
  String get syntheticsEmpty => 'No synthetic check defined.';

  @override
  String get jobsEmpty => 'No job monitor defined.';

  @override
  String get vulnerabilitiesEmpty => 'No vulnerability found.';

  @override
  String get statCpu => 'CPU';

  @override
  String get statMemory => 'Memory';

  @override
  String get statDisk => 'Disk';

  @override
  String get statRestarts => 'restarts';

  @override
  String get statUptime => 'uptime';

  @override
  String get statRuns => 'runs';

  @override
  String get statFailures => 'failures';

  @override
  String get statBudget => 'budget left';

  @override
  String get statObjective => 'objective';

  @override
  String get statScore => 'score';

  @override
  String get statHosts => 'hosts';

  @override
  String get statCalls => 'calls';

  @override
  String get stateDisabled => 'Disabled';

  @override
  String get stateNotReporting => 'Not reporting';

  @override
  String get stateReady => 'Ready';

  @override
  String get sloMet => 'Met';

  @override
  String get sloBreached => 'Breached';

  @override
  String get detailGone => 'That is no longer on the server.';

  @override
  String get incidentTimeline => 'Timeline';

  @override
  String get incidentNoEvents => 'Nothing has happened to this incident yet.';

  @override
  String get incidentDeliveries => 'Notifications';

  @override
  String get incidentNoDeliveries => 'Nothing was sent for this incident.';

  @override
  String get incidentLabels => 'Labels';

  @override
  String get incidentValue => 'Value';

  @override
  String get incidentThreshold => 'Threshold';

  @override
  String incidentOpenService(String name) {
    return 'Open $name';
  }

  @override
  String get incidentResolve => 'Resolve';

  @override
  String get incidentResolveHint =>
      'A series that is still breaching opens a new incident, so this does not silence anything.';

  @override
  String incidentResolvedBy(String email) {
    return 'Resolved by $email';
  }

  @override
  String incidentResolved(String when) {
    return 'Resolved $when';
  }

  @override
  String get incidentNote => 'Add a note';

  @override
  String get incidentNoteHint => 'What you found';

  @override
  String get incidentNoteSend => 'Send';

  @override
  String get incidentEventOpened => 'Opened';

  @override
  String get incidentEventChanged => 'Changed';

  @override
  String get incidentEventFlapping => 'Flapping';

  @override
  String get incidentEventAcknowledged => 'Acknowledged';

  @override
  String get incidentEventNote => 'Note';

  @override
  String get incidentEventRenotified => 'Re-notified';

  @override
  String get incidentEventResolved => 'Resolved';

  @override
  String get incidentEventDelivered => 'Notification delivered';

  @override
  String get incidentEventFailed => 'Notification failed';

  @override
  String get incidentEventSuppressed => 'Notification suppressed';

  @override
  String get incidentEventMuted => 'Notification muted';

  @override
  String get incidentEventUnknown => 'Event this app does not know';

  @override
  String get serviceSignals => 'Golden signals';

  @override
  String get serviceRequests => 'Requests';

  @override
  String get serviceErrors => 'Errors';

  @override
  String get serviceLatency => 'Latency';

  @override
  String get serviceNoData => 'This service has not reported in the window.';

  @override
  String get serviceThroughputChart => 'Requests per minute';

  @override
  String get serviceErrorRateChart => 'Error rate';

  @override
  String get deliveryPending => 'Pending';

  @override
  String get deliverySending => 'Sending';

  @override
  String get deliveryDelivered => 'Delivered';

  @override
  String get deliveryFailed => 'Failed';

  @override
  String get deliverySuppressed => 'Suppressed';

  @override
  String get deliveryUnknown => 'Unknown state';

  @override
  String deliveryAttempts(int count) {
    return '$count attempts';
  }

  @override
  String get serviceTabOverview => 'Overview';

  @override
  String get serviceTabErrors => 'Errors';

  @override
  String get errorsEmpty => 'No errors with this filter.';

  @override
  String errorsOccurrences(int count) {
    return '$count times';
  }

  @override
  String errorsLastSeen(String when) {
    return 'last $when';
  }

  @override
  String get errorStatusUnresolved => 'Unresolved';

  @override
  String get errorStatusResolved => 'Resolved';

  @override
  String get errorStatusIgnored => 'Ignored';

  @override
  String get errorStatusUnknown => 'Unknown state';

  @override
  String get errorsNoTrace => 'No trace was kept for this error.';

  @override
  String get errorsTruncated => 'Not every matching group; narrow the filter.';

  @override
  String get traceTitle => 'Trace';

  @override
  String traceSpans(int count) {
    return '$count spans';
  }

  @override
  String get traceEmpty => 'This trace has no spans.';

  @override
  String get traceRoot => 'root';

  @override
  String get navQuery => 'Query';

  @override
  String get queryHint => 'SELECT count(*) FROM logs SINCE 1 hour ago';

  @override
  String get queryRun => 'Run';

  @override
  String get queryEmpty => 'Write a query and press Run.';

  @override
  String get queryForbidden => 'Your role does not allow running queries.';

  @override
  String queryRejected(String detail) {
    return 'The server would not run that: $detail';
  }

  @override
  String queryMeta(int rows, int ms) {
    return '$rows rows read in $ms ms';
  }

  @override
  String get queryRecent => 'Recent';

  @override
  String get queryTruncated =>
      'The answer was cut short by the server\'s limit.';

  @override
  String get navTraces => 'Traces';

  @override
  String get tracesEmpty => 'No request has been traced in the window.';

  @override
  String get tracesNewest => 'Newest';

  @override
  String get tracesSlowest => 'Slowest';

  @override
  String get tracesError => 'error';

  @override
  String get navMetrics => 'Metrics';

  @override
  String get metricsEmpty => 'No metric has reported in the window.';

  @override
  String metricSeriesCount(int count) {
    return '$count series';
  }

  @override
  String metricNoChart(String detail) {
    return 'No series could be drawn: $detail';
  }

  @override
  String get metricNoPoints => 'This metric has no points in the window.';

  @override
  String get metricAttributes => 'Attributes';

  @override
  String get metricResourceKeys => 'Resource keys';

  @override
  String get metricTruncated => 'More series than the chart shows.';

  @override
  String metricOneSeries(int count) {
    return 'One of $count series.';
  }

  @override
  String get navRum => 'Web (RUM)';

  @override
  String get rumEmpty => 'No browser application has reported in the window.';

  @override
  String get rumViews => 'Page views';

  @override
  String get rumSessions => 'Sessions';

  @override
  String get rumErrors => 'Errors';

  @override
  String get rumAvgLoad => 'Average load';

  @override
  String get rumVitals => 'Core Web Vitals';

  @override
  String get rumVitalGood => 'good';

  @override
  String get rumVitalNeedsImprovement => 'needs work';

  @override
  String get rumVitalPoor => 'poor';

  @override
  String get rumVitalNoData => 'no measurements';

  @override
  String rumVitalShare(int percent) {
    return '$percent% good';
  }

  @override
  String get rumNoPoints => 'No page view in the window.';

  @override
  String get navCosts => 'Costs';

  @override
  String get costsOff => 'This installation does not estimate cost.';

  @override
  String get costsTotal => 'Total';

  @override
  String get costsPerHour => 'Per hour';

  @override
  String get costsIdle => 'Idle';

  @override
  String get costsHosts => 'Hosts';

  @override
  String costsEstimate(String updated, String note) {
    return 'An estimate from a price table, not a bill. Prices collected $updated. $note';
  }

  @override
  String costsUnpriced(int count) {
    return '$count hosts have no price.';
  }

  @override
  String get costsHostsTitle => 'Most expensive hosts';

  @override
  String costsUsed(int percent) {
    return '$percent% used';
  }

  @override
  String get costsNoPrice => 'no price';

  @override
  String costsMoreHosts(int count) {
    return 'and $count more';
  }

  @override
  String get navInventory => 'Inventory search';

  @override
  String get inventoryEmpty => 'Nothing matches in this category.';

  @override
  String get inventoryHint =>
      'Find items across all hosts — e.g. which hosts have openssl?';

  @override
  String get inventoryCategory => 'Category';

  @override
  String get inventorySearch => 'Key contains';

  @override
  String get invOs => 'OS';

  @override
  String get invHardware => 'Hardware';

  @override
  String get invPackage => 'Packages';

  @override
  String get invProcess => 'Processes';

  @override
  String get invListeningPort => 'Listening ports';

  @override
  String get invSystemdUnit => 'systemd units';

  @override
  String get invKernelModule => 'Kernel modules';

  @override
  String get invNetworkInterface => 'Network interfaces';

  @override
  String get invMount => 'Mounts';

  @override
  String get invUser => 'Users';

  @override
  String get invLaunchdService => 'launchd services';

  @override
  String get invWindowsService => 'Windows services';

  @override
  String get invDiscoveredService => 'Discovered services';

  @override
  String get navFleet => 'Fleet';

  @override
  String get fleetEmpty => 'No agent has reported.';

  @override
  String get fleetAgents => 'Agents';

  @override
  String get fleetOutdated => 'Outdated';

  @override
  String get fleetInProgress => 'Updating';

  @override
  String get fleetFailed => 'Failed';

  @override
  String fleetLatest(String version) {
    return 'Latest $version';
  }

  @override
  String get identityTitle => 'Host identity';

  @override
  String get identityModeOff => 'Off: signatures are not checked.';

  @override
  String get identityModeObserve =>
      'Observe: signatures are checked and counted, nothing is refused.';

  @override
  String get identityModeEnforce =>
      'Enforce: host data of a host with a key needs its signature.';

  @override
  String identityWaitingShort(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count hosts have a key waiting for a decision',
      one: '$count host has a key waiting for a decision',
    );
    return '$_temp0';
  }

  @override
  String get identityActive => 'With a key';

  @override
  String get identityPending => 'Waiting';

  @override
  String get identityFailing => 'Failed checks';

  @override
  String get identityRevoked => 'Revoked';

  @override
  String get identityUnapproved => 'Without passwords';

  @override
  String get identityPasswordsSent =>
      'Integration passwords are sent to this host.';

  @override
  String get identityPasswordsWithheld =>
      'Not sent: somebody has to approve this host first. Run sudo openlog-infra-agent -identity on the machine and compare the fingerprint.';

  @override
  String get identityUnenrolled => 'Without a key';

  @override
  String get identityAll => 'All';

  @override
  String get identityDescription =>
      'Each infra agent signs what it sends with a key that never leaves the machine. openlog binds a host to the first key it sees, so a stolen license key is not enough to speak for it.';

  @override
  String get identityMode => 'Mode';

  @override
  String get identityModesOff => 'Off';

  @override
  String get identityModesObserve => 'Observe';

  @override
  String get identityModesEnforce => 'Enforce';

  @override
  String get identityModeHelpOff =>
      'Signatures are not checked and new hosts get no key.';

  @override
  String get identityModeHelpObserve =>
      'Signatures are checked and problems are counted below. Nothing is refused.';

  @override
  String get identityModeHelpEnforce =>
      'Host metrics, inventory and logs of a host with a key are accepted only with its signature. Application traces, metrics and logs are not affected.';

  @override
  String get identitySaveMode => 'Change mode';

  @override
  String get identitySaveModeConfirmOff => 'Turn it off';

  @override
  String get identitySaveModeConfirmObserve => 'Observe';

  @override
  String get identitySaveModeConfirmEnforce => 'Enforce now';

  @override
  String identityEnforceWarning(String failing, String pending) {
    return 'Hosts with a failed check in the last 24 hours: $failing. Hosts with a key waiting for a decision: $pending. Data like theirs is refused from the moment you enforce; look at them first.';
  }

  @override
  String get identityBound => 'Bound';

  @override
  String get identityFirstUse => 'on first use';

  @override
  String identityApprovedBy(String email) {
    return 'approved by $email';
  }

  @override
  String get identityRevokedAt => 'Revoked';

  @override
  String get identityOtherKeysHint =>
      'On the machine, run sudo openlog-infra-agent -identity and compare the fingerprint. Approve only a match.';

  @override
  String get identityApprove => 'Approve';

  @override
  String get identityApproveHost => 'Approve host';

  @override
  String get identityApproveConfirm => 'Fingerprint matches, approve';

  @override
  String get identityReject => 'Reject';

  @override
  String get identityRejectConfirm => 'Reject this key';

  @override
  String get identityRevoke => 'Revoke key';

  @override
  String get identityRevokeConfirm => 'Stop accepting this key';

  @override
  String get identityForget => 'Forget host';

  @override
  String get identityForgetConfirm => 'Forget: the next key is bound';

  @override
  String get identityEmpty => 'No hosts match.';

  @override
  String get identityEmptyPending => 'No key is waiting for a decision.';

  @override
  String get identitySearch => 'Host name or id';

  @override
  String get identityVerdictOff => 'Not checked';

  @override
  String get identityVerdictNone => 'Not verified';

  @override
  String get identityVerdictPending => 'Key waiting';

  @override
  String get identityVerdictRevoked => 'Key revoked';

  @override
  String get identityVerdictFailing => 'Failed checks';

  @override
  String get identityVerdictVerified => 'Verified';

  @override
  String get identityVerdictWaiting => 'Not seen yet';

  @override
  String get identityExplainOff =>
      'Host identity is off for this organization.';

  @override
  String get identityExplainNone =>
      'No key is bound to this host. Its agent is older, or host.identity is off in its configuration.';

  @override
  String get identityExplainPending =>
      'Another key signs for this host id. That is a reinstalled machine, a clone, or somebody else: compare the fingerprint before you approve it.';

  @override
  String get identityExplainRevoked =>
      'The key of this host was revoked. Another key needs an approval.';

  @override
  String get identityExplainFailing =>
      'Some data that names this host failed a check in the last 24 hours.';

  @override
  String get identityExplainVerified =>
      'This host\'s agent signs its data, and the signatures match its key.';

  @override
  String get identityExplainWaiting =>
      'The key is accepted and has not been used since.';

  @override
  String get identityFingerprint => 'Key fingerprint';

  @override
  String identityLastVerified(String when) {
    return 'Last verified $when';
  }

  @override
  String get identityNeverVerified => 'Never verified';

  @override
  String get identityOtherKeys => 'Other keys that signed for this host';

  @override
  String get identityKeyPending => 'Waiting';

  @override
  String get identityKeyRejected => 'Rejected';

  @override
  String get identityKeyReplaced => 'Previous key';

  @override
  String get identityFailures => 'Failed checks';

  @override
  String identityRequests(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count requests',
      one: '$count request',
    );
    return '$_temp0';
  }

  @override
  String get identityReasonUnsigned => 'Host data without a signature';

  @override
  String get identityReasonKeyMismatch => 'Signed with another key';

  @override
  String get identityReasonRevoked => 'Signed with the revoked key';

  @override
  String get identityReasonBadSignature =>
      'Signature does not match the request';

  @override
  String get identityReasonReplay => 'Request received twice';

  @override
  String get identityReasonClockSkew =>
      'The host\'s clock is more than 5 minutes off';

  @override
  String get identityReasonPayloadMismatch =>
      'The data names another host than the signature';

  @override
  String get fleetNoCatalog =>
      'No release catalogue; the server cannot tell what is latest.';

  @override
  String get fleetUnsupported => 'unsupported';

  @override
  String fleetStatePrefix(String state) {
    return 'update $state';
  }

  @override
  String get fleetStateIdle => 'idle';

  @override
  String get fleetStateDownloading => 'downloading';

  @override
  String get fleetStateVerifying => 'verifying';

  @override
  String get fleetStateStaged => 'staged';

  @override
  String get fleetStateRestarting => 'restarting';

  @override
  String get fleetStateConfirming => 'confirming';

  @override
  String get fleetStateSucceeded => 'succeeded';

  @override
  String get fleetStateFailed => 'failed';

  @override
  String get fleetStateRolledBack => 'rolled back';

  @override
  String get fleetHostsVersion => 'Version';

  @override
  String get fleetHostsAllVersions => 'All versions';

  @override
  String get fleetHostsState => 'Update state';

  @override
  String get fleetHostsAllStates => 'All states';

  @override
  String get fleetHostsColumnsInstall => 'Install';

  @override
  String get fleetHostsColumnsStatus => 'Next update';

  @override
  String get fleetHostsColumnsOverride => 'Exception';

  @override
  String get fleetHostsColumnsLastSync => 'Last sync';

  @override
  String get fleetHostsNotCapable => 'Manual update';

  @override
  String get fleetHostsHold => 'Hold';

  @override
  String get fleetHostsPin => 'Pin';

  @override
  String get fleetPinTitle => 'Version to pin this host to';

  @override
  String get fleetHostsPinSave => 'Pin';

  @override
  String get fleetHostsClear => 'Remove exception';

  @override
  String get fleetHostsHeld => 'Held';

  @override
  String fleetHostsPinnedTo(String version) {
    return 'Pinned to $version';
  }

  @override
  String fleetHostsError(String message) {
    return 'Error: $message';
  }

  @override
  String get fleetHostsPhpNone => 'No PHP found';

  @override
  String get fleetHostsPhpNotReported => 'Not reported by this agent version';

  @override
  String fleetHostsPhpRuntime(String bin, String version) {
    return '$bin: PHP $version';
  }

  @override
  String get fleetHostsPhpLoaded => 'openlog loaded';

  @override
  String get fleetHostsPhpNotLoaded => 'not loaded';

  @override
  String get fleetHostsPhpUnsupported => 'no module';

  @override
  String get fleetHostsPhpExcluded => 'excluded';

  @override
  String fleetHostsPhpInstalled(String version) {
    return 'PHP agent $version';
  }

  @override
  String get fleetHostsPhpFollowPolicy => 'Follow the policy';

  @override
  String get fleetHostsPhpForceAuto => 'Enable on this host';

  @override
  String get fleetHostsPhpForceManual => 'Manual on this host';

  @override
  String get fleetHostsPhpForceOff => 'Disable on this host';

  @override
  String get fleetHostsJavaNotReported => 'Not reported by this agent version';

  @override
  String get fleetHostsJavaNoJvms => 'No JVMs';

  @override
  String fleetHostsJavaInstalled(String version) {
    return 'Java agent $version';
  }

  @override
  String fleetHostsJavaRestartPending(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count restarts pending',
      one: '$count restart pending',
    );
    return '$_temp0';
  }

  @override
  String get fleetHostsJavaFollowPolicy => 'Follow the policy';

  @override
  String get fleetHostsJavaForceAuto => 'Update on this host';

  @override
  String get fleetHostsJavaForceManual => 'Manual on this host';

  @override
  String get fleetHostsJavaForceOff => 'Remove on this host';

  @override
  String fleetPhpStatusOffer(String version) {
    return 'Installing $version';
  }

  @override
  String get fleetPhpStatusUpToDate => 'Up to date';

  @override
  String get fleetPhpStatusModeOff => 'Off';

  @override
  String get fleetPhpStatusManual => 'Manual';

  @override
  String get fleetPhpStatusNotReported => 'Not reported';

  @override
  String get fleetPhpStatusNotCapable => 'Cannot install';

  @override
  String get fleetPhpStatusManagedElsewhere => 'Installed by a package';

  @override
  String get fleetPhpStatusNoPhp => 'No supported PHP';

  @override
  String get fleetPhpStatusInvalidVersion => 'Unknown agent version';

  @override
  String get fleetPhpStatusNoCatalog => 'No release catalog';

  @override
  String get fleetPhpStatusTargetUnavailable => 'Version unavailable';

  @override
  String get fleetPhpStatusNoArtifact => 'No build for platform';

  @override
  String get fleetPhpStatusAlreadyFailed => 'Rolled back';

  @override
  String get fleetPhpStatusNotInWave => 'Later wave';

  @override
  String get fleetPhpStatusOutsideWindow => 'Outside maintenance window';

  @override
  String get fleetPhpStateDownloading => 'Downloading';

  @override
  String get fleetPhpStateRestarting => 'Installing';

  @override
  String get fleetPhpStateConfirming => 'Health check';

  @override
  String get fleetPhpStateApplied => 'Installed';

  @override
  String get fleetPhpStateFailed => 'Failed';

  @override
  String get fleetPhpStateRolledBack => 'Rolled back';

  @override
  String get fleetPhpStateUninstalled => 'Removed';

  @override
  String fleetJavaStatusOffer(String version) {
    return 'Installing $version';
  }

  @override
  String get fleetJavaStatusUpToDate => 'Up to date';

  @override
  String get fleetJavaStatusModeOff => 'Off';

  @override
  String get fleetJavaStatusManual => 'Manual';

  @override
  String get fleetJavaStatusNotReported => 'Not reported';

  @override
  String get fleetJavaStatusNotCapable => 'Cannot install';

  @override
  String get fleetJavaStatusInvalidVersion => 'Unknown agent version';

  @override
  String get fleetJavaStatusNoCatalog => 'No release catalog';

  @override
  String get fleetJavaStatusTargetUnavailable => 'Version unavailable';

  @override
  String get fleetJavaStatusNoArtifact => 'No jar in the release';

  @override
  String get fleetJavaStatusAlreadyFailed => 'Rolled back';

  @override
  String get fleetJavaStatusNotInWave => 'Later wave';

  @override
  String get fleetJavaStatusOutsideWindow => 'Outside maintenance window';

  @override
  String get fleetJavaStateInstalled => 'Installed';

  @override
  String get fleetJavaStateStaged => 'Installing';

  @override
  String get fleetJavaStateRestartPending => 'Restart pending';

  @override
  String get fleetJavaStateUnmanaged => 'Not managed';

  @override
  String get fleetJavaStateError => 'Error';

  @override
  String get fleetJavaStateNotFound => 'Not installed';

  @override
  String get fleetStatusOffer => 'Update offered';

  @override
  String get fleetStatusNoCatalog => 'No release catalog';

  @override
  String get fleetStatusModeOff => 'Updates off';

  @override
  String get fleetStatusNotifyOnly => 'Notify only';

  @override
  String get fleetStatusInvalidVersion => 'Unknown version';

  @override
  String get fleetStatusHold => 'On hold';

  @override
  String get fleetStatusNotCapable => 'Cannot self-update';

  @override
  String get fleetStatusNoRollout => 'No rollout';

  @override
  String get fleetStatusRolloutPaused => 'Rollout paused';

  @override
  String get fleetStatusRolloutHalted => 'Rollout halted';

  @override
  String get fleetStatusRolloutOutdated => 'Waiting for a new rollout';

  @override
  String get fleetStatusNotInRollout => 'Not in rollout';

  @override
  String get fleetStatusUpToDate => 'Up to date';

  @override
  String get fleetStatusNotInWave => 'Later wave';

  @override
  String get fleetStatusTargetUnavailable => 'Target unavailable';

  @override
  String get fleetStatusIncompatible => 'No upgrade path';

  @override
  String get fleetStatusAlreadyFailed => 'Update failed';

  @override
  String get fleetStatusNoArtifact => 'No build for platform';

  @override
  String get fleetStatusOutsideWindow => 'Outside maintenance window';

  @override
  String get fleetInstallMethodsTarball => 'Tarball';

  @override
  String get fleetInstallMethodsDeb => 'deb package';

  @override
  String get fleetInstallMethodsRpm => 'rpm package';

  @override
  String get fleetInstallMethodsContainer => 'Container';

  @override
  String get fleetInstallMethodsDev => 'Development build';

  @override
  String get fleetInstallMethodsZip => 'Zip archive (install.ps1)';

  @override
  String get fleetInstallMethodsMsi => 'MSI package';

  @override
  String get fleetInstallMethodsUnknown => 'Unknown';

  @override
  String fleetJavaRestartHint(String version) {
    return 'Restart these applications to load Java agent $version. The infra agent never restarts them; until then they keep running the version they started with.';
  }

  @override
  String get fleetJavaContainer => 'Container';

  @override
  String get fleetJavaNotManaged => 'Not managed';

  @override
  String get fleetJavaRestart => 'Restart pending';

  @override
  String get fleetJavaCurrent => 'Current';

  @override
  String get fleetJavaUnknown => 'Unknown';

  @override
  String fleetSummaryActive(String active, String total) {
    return '$active active of $total';
  }

  @override
  String fleetSummaryCapable(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count agents can update themselves',
      one: '$count agent can update itself',
    );
    return '$_temp0';
  }

  @override
  String get fleetSummaryNotCapable => 'Not update-capable';

  @override
  String get fleetSummaryVersions => 'Versions';

  @override
  String fleetSummaryHostsCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count agents',
      one: '$count agent',
    );
    return '$_temp0';
  }

  @override
  String get fleetSummaryLatest => 'latest';

  @override
  String get fleetSummaryOutdated => 'outdated';

  @override
  String get fleetSummaryUnsupportedCount => 'Unsupported';

  @override
  String get fleetSummaryHeld => 'On hold';

  @override
  String get fleetSummaryPinned => 'Pinned';

  @override
  String get fleetSummaryReleases => 'Releases';

  @override
  String get fleetSummaryStable => 'Stable';

  @override
  String get fleetSummaryBeta => 'Beta';

  @override
  String get fleetSummaryNone => 'No release';

  @override
  String get fleetSummaryTarget => 'Policy target';

  @override
  String get fleetSummaryTargetPatch => 'Newest patch per minor';

  @override
  String get fleetSummaryNotes => 'Notes';

  @override
  String get fleetSummaryCatalog => 'Release catalog';

  @override
  String get fleetSummaryCatalogStatusOk => 'Verified';

  @override
  String get fleetSummaryCatalogStatusPending => 'Loading';

  @override
  String get fleetSummaryCatalogStatusError => 'Error';

  @override
  String get fleetSummaryCatalogStatusDisabled => 'Disabled';

  @override
  String fleetSummaryOldestSupported(String version) {
    return 'Oldest supported agent: $version';
  }

  @override
  String fleetSummaryUpdateAvailable(String count, String version) {
    return 'Update available: $count agents are behind $version.';
  }

  @override
  String get fleetSummaryUpdateAvailableNotify =>
      'The policy only notifies; choose Automatic to roll it out.';

  @override
  String get navIntegrations => 'Integrations';

  @override
  String get integrationsEmpty =>
      'The agents have not discovered an integration.';

  @override
  String get integrationsSearch => 'Search integrations';

  @override
  String get integEnabled => 'collecting';

  @override
  String get integNeedsConfig => 'needs configuration';

  @override
  String get integError => 'error';

  @override
  String get integNotAvailable => 'not available';

  @override
  String integCounts(int enabled, int needs, int error) {
    return '$enabled collecting, $needs need configuration, $error failing';
  }

  @override
  String get navProfiles => 'Profiling';

  @override
  String get profilesEmpty => 'Nothing has been profiled in the window.';

  @override
  String get profilesSearch => 'Search services and types';

  @override
  String profileSamples(int count) {
    return '$count samples';
  }

  @override
  String get profileFunctions => 'By self time';

  @override
  String get profileNoFunctions => 'No function carries any of this profile.';

  @override
  String profileShare(String percent) {
    return '$percent%';
  }

  @override
  String get profileOfShown =>
      'Shares are of the rows shown, not of the whole window.';

  @override
  String get navAddData => 'Add data';

  @override
  String get addDataOtlpHttp => 'OTLP over HTTP';

  @override
  String get addDataOtlpGrpc => 'OTLP over gRPC';

  @override
  String get addDataCopied => 'Copied';

  @override
  String get addDataVersions => 'Versions';

  @override
  String addDataServer(String version) {
    return 'Server $version';
  }

  @override
  String addDataAgent(String version, String channel) {
    return 'Agents pinned to $version ($channel)';
  }

  @override
  String get addDataAgentDev =>
      'A development build; the commands pin nothing.';

  @override
  String get addDataBrowser => 'Browser data';

  @override
  String addDataCorsOn(String origins) {
    return 'Allowed from: $origins';
  }

  @override
  String get addDataCorsOff =>
      'Not configured, so a browser cannot send to this server.';

  @override
  String get addDataSourcesOnWeb =>
      'The data sources and their install commands are on the web; this screen has what you need to point something at this server.';

  @override
  String get addDataEndpointDerived =>
      'Derived, not configured — check it is reachable from outside.';

  @override
  String get onboardingForbidden => 'Your role does not allow reading this.';

  @override
  String get hostRuns => 'Running here';

  @override
  String get hostNoServices =>
      'The agent has not reported a snapshot for this host yet.';

  @override
  String hostServicesFailed(String detail) {
    return 'What runs here could not be read: $detail';
  }

  @override
  String get hostNothingFound => 'The agent found nothing it recognises.';

  @override
  String get hostCpu => 'CPU';

  @override
  String get hostMemory => 'Memory';

  @override
  String get hostDisk => 'Disk';

  @override
  String get hostLoad => 'Load';

  @override
  String hostAgent(String version) {
    return 'Agent $version';
  }

  @override
  String get hostAttributes => 'Resource attributes';

  @override
  String get containerCpu => 'CPU';

  @override
  String get containerMemory => 'Memory';

  @override
  String get containerNetwork => 'Network';

  @override
  String get containerDisk => 'Block I/O';

  @override
  String get containerNoSeries => 'Nothing was sampled in the window.';

  @override
  String containerSeriesFailed(String detail) {
    return 'The charts could not be read: $detail';
  }

  @override
  String get containerNoLimit =>
      'No memory limit, so there is no share to show.';

  @override
  String containerRestarts(int count) {
    return '$count restarts';
  }

  @override
  String get containerImage => 'Image';

  @override
  String get containerAttributes => 'Attributes';

  @override
  String containerOn(String host) {
    return 'on $host';
  }

  @override
  String get containerRxTx => 'in / out';

  @override
  String get containerReadWrite => 'read / write';

  @override
  String get podContainers => 'Containers';

  @override
  String get podEvents => 'Events';

  @override
  String get podNoEvents => 'No event about this pod.';

  @override
  String podEventsFailed(String detail) {
    return 'The events could not be read: $detail';
  }

  @override
  String get podLabels => 'Labels';

  @override
  String get podServices => 'Services';

  @override
  String get podRestartsLabel => 'Restarts';

  @override
  String get podNode => 'Node';

  @override
  String get podReady => 'ready';

  @override
  String get podNotReady => 'not ready';

  @override
  String podEventCount(int count) {
    return '$count×';
  }

  @override
  String get podCpu => 'CPU';

  @override
  String get podMemory => 'Working set';

  @override
  String get anomaliesTab => 'Sudden changes';

  @override
  String get anomaliesAbout =>
      'openlog learns what is normal for every service, web site, host and log, and reports what suddenly differs. Nobody has to write a rule.';

  @override
  String get anomaliesActive => 'Now';

  @override
  String get anomaliesEnded => 'Over';

  @override
  String get anomaliesAll => 'All';

  @override
  String get anomaliesAllAreas => 'All areas';

  @override
  String get anomaliesArea => 'Area';

  @override
  String get anomaliesAreaService => 'Services';

  @override
  String get anomaliesAreaWeb => 'Web sites';

  @override
  String get anomaliesAreaHost => 'Hosts';

  @override
  String get anomaliesAreaLog => 'Logs';

  @override
  String get anomaliesSubjectService => 'service';

  @override
  String get anomaliesSubjectSite => 'web site';

  @override
  String get anomaliesSubjectHost => 'host';

  @override
  String get anomaliesSubjectProgram => 'program';

  @override
  String get anomaliesSignalResponseTime => 'response time';

  @override
  String get anomaliesSignalRequests => 'requests';

  @override
  String get anomaliesSignalErrorRate => 'error rate';

  @override
  String get anomaliesSignalVisitors => 'visitors';

  @override
  String get anomaliesSignalPageViews => 'page views';

  @override
  String get anomaliesSignalPageLoad => 'page load time';

  @override
  String get anomaliesSignalBrowserErrors => 'browser errors';

  @override
  String get anomaliesSignalCpu => 'CPU';

  @override
  String get anomaliesSignalMemory => 'memory';

  @override
  String get anomaliesSignalDisk => 'disk use';

  @override
  String get anomaliesSignalNetworkIn => 'incoming traffic';

  @override
  String get anomaliesSignalNetworkOut => 'outgoing traffic';

  @override
  String get anomaliesSignalLogLines => 'log lines';

  @override
  String get anomaliesSignalLogErrors => 'errors in the log';

  @override
  String anomaliesUp(String subject, String signal) {
    return '$subject: $signal went up';
  }

  @override
  String anomaliesDown(String subject, String signal) {
    return '$subject: $signal went down';
  }

  @override
  String anomaliesPerMinute(String value) {
    return '$value a minute';
  }

  @override
  String anomaliesNormalHigh(String value) {
    return 'normally at most $value';
  }

  @override
  String anomaliesNormalLow(String value) {
    return 'normally at least $value';
  }

  @override
  String get anomaliesEmpty => 'Nothing changed suddenly.';

  @override
  String get anomaliesEmptyAll => 'No sudden change has been found yet.';

  @override
  String anomaliesOthers(int count) {
    return 'and $count more together with it';
  }

  @override
  String anomaliesWatched(int count) {
    return '$count services, sites, hosts and logs are watched.';
  }

  @override
  String anomaliesLearning(int count, String until) {
    return '$count are still being learned, until $until.';
  }

  @override
  String anomaliesSkipped(int count) {
    return '$count are left out because there are too many.';
  }

  @override
  String get anomaliesOff => 'Sudden changes are not looked for.';

  @override
  String get anomaliesStarting =>
      'openlog is reading the last four weeks to learn what is normal. This takes a few minutes.';

  @override
  String get anomaliesBehind =>
      'The detection cannot keep up or fails, so something may be missing here. The log of openlog-alert says why.';

  @override
  String get anomaliesOver => 'Over';

  @override
  String get anomaliesRecovered => 'back to normal';

  @override
  String get anomaliesNewLevel => 'the new level is normal now';

  @override
  String get anomaliesMarked => 'marked as normal';

  @override
  String get anomaliesNoData => 'no data any more';

  @override
  String get anomaliesSwitchedOff => 'switched off';

  @override
  String anomaliesCurve(String signal) {
    return '$signal and its normal range';
  }

  @override
  String get anomaliesValue => 'Value';

  @override
  String get anomaliesNormalRange => 'Normal range';

  @override
  String get anomaliesDeployed => 'deployment';

  @override
  String get anomaliesNoCurve =>
      'The values of that time are not kept any more.';

  @override
  String anomaliesTimesMore(String ratio) {
    return '$ratio times the usual value';
  }

  @override
  String anomaliesShare(String percent) {
    return '$percent of the usual value';
  }

  @override
  String anomaliesBegan(String when) {
    return 'Began $when';
  }

  @override
  String anomaliesEndedAt(String when) {
    return 'Over since $when';
  }

  @override
  String anomaliesDeployment(String service, String version, String previous) {
    return '$service was deployed shortly before: $version, before that $previous';
  }

  @override
  String get anomaliesTogether => 'Began together with it';

  @override
  String get anomaliesTogetherHint =>
      'What began first is at the top, and is the likely start.';

  @override
  String get anomaliesWhy => 'Why it was reported';

  @override
  String get anomaliesOpenIncident => 'Open the incident';

  @override
  String get anomaliesOpenService => 'Open the service';

  @override
  String get anomaliesOpenSite => 'Open the web site';

  @override
  String get anomaliesOpenHost => 'Open the host';

  @override
  String get anomaliesOpenLogs => 'Open the logs';

  @override
  String get anomaliesWhyWeekly =>
      'Compared with the same hour of the same weekday in the last four weeks.';

  @override
  String get anomaliesWhyDaily =>
      'Compared with the same hour of the last days.';

  @override
  String get anomaliesWhyRecent =>
      'Little is known yet, so it was compared with the last hours and days, and had to differ more.';

  @override
  String get anomaliesWhySudden =>
      'The value moved within minutes, and stayed outside the range.';

  @override
  String get anomaliesWhyStopped =>
      'Nothing at all arrives, while other data does.';

  @override
  String get anomaliesWhyFirst =>
      'It began before the others, so it is the likely start.';

  @override
  String get anomaliesWhyDeployment => 'There was a deployment shortly before.';

  @override
  String get anomaliesWhyBusy => 'Critical, because much depends on it.';

  @override
  String get anomaliesExpectedTitle => 'Is this normal?';

  @override
  String get anomaliesExpectedOnce => 'Yes, this time';

  @override
  String get anomaliesExpectedHint =>
      'It ends here. The same again within a week is not reported, unless it goes further.';

  @override
  String anomaliesExpectedSignal(String signal, String subject) {
    return 'Never report $signal of $subject';
  }

  @override
  String anomaliesExpectedSubject(String subject) {
    return 'Never report anything of $subject';
  }

  @override
  String get anomaliesExpectedDone => 'Marked as normal.';

  @override
  String get anomaliesExpectedReadOnly =>
      'Members can mark a change as normal.';

  @override
  String get anomaliesSettings => 'Settings of sudden changes';

  @override
  String get anomaliesEnabled => 'Look for sudden changes';

  @override
  String get anomaliesWhere => 'Where';

  @override
  String get anomaliesNotify => 'What is notified';

  @override
  String get anomaliesNotifyAll => 'Every change';

  @override
  String get anomaliesNotifyBig =>
      'Only big ones: critical, or a factor of three';

  @override
  String get anomaliesNotifyNone => 'Nothing: they are only listed here';

  @override
  String get anomaliesNotifyHint =>
      'A notified change opens an incident and goes to your channels, through the routing rules if you have any.';

  @override
  String get anomaliesSensitivity => 'How sensitive';

  @override
  String get anomaliesSensitivityLow => 'Low: only clear changes';

  @override
  String get anomaliesSensitivityNormal => 'Normal';

  @override
  String get anomaliesSensitivityHigh => 'High: smaller changes too';

  @override
  String get anomaliesMuted => 'Not reported';

  @override
  String get anomaliesMutedEmpty =>
      'Everything is reported. What you mark as normal for good appears here.';

  @override
  String get anomaliesMutedAll => 'everything';

  @override
  String get anomaliesUnmute => 'Report again';

  @override
  String get anomaliesSave => 'Save';

  @override
  String get anomaliesSettingsReadOnly => 'Admins can change these settings.';

  @override
  String get navRules => 'Rules';

  @override
  String get rulesEmpty => 'No alert rule.';

  @override
  String get rulesSearch => 'Search rules';

  @override
  String get ruleFiring => 'firing';

  @override
  String get rulePending => 'pending';

  @override
  String get ruleOk => 'ok';

  @override
  String get ruleError => 'error';

  @override
  String get ruleDisabled => 'off';

  @override
  String ruleOpenIncidents(int count) {
    return '$count open';
  }

  @override
  String ruleEvery(int seconds) {
    return 'every ${seconds}s';
  }

  @override
  String get ruleDisableTitle => 'Turn this rule off?';

  @override
  String ruleDisableBody(int count) {
    return 'It will stop evaluating, and its $count open incidents are resolved as well. Anything it is paging about now stops being tracked.';
  }

  @override
  String get ruleDisableBodyNone =>
      'It will stop evaluating until someone turns it back on.';

  @override
  String get ruleDisableConfirm => 'Turn off';

  @override
  String get ruleEnableTitle => 'Turn this rule back on?';

  @override
  String get ruleEnableConfirm => 'Turn on';

  @override
  String get ruleCancel => 'Cancel';

  @override
  String ruleCheckAnomalySamples(int count) {
    return 'This lookback gives only $count baseline samples.';
  }

  @override
  String get ruleCheckAnomalySeason =>
      'The window must divide the season evenly (an hour, a day or a week).';

  @override
  String get ruleCheckFilterValues => 'Enter at least one value.';

  @override
  String get ruleCheckLabelKey =>
      'Use letters, digits, dots, dashes and underscores.';

  @override
  String get ruleCheckNumber => 'Enter a number.';

  @override
  String get ruleCheckOqlQuery =>
      'This query cannot be used in an alert rule (see below).';

  @override
  String ruleCheckRange(String min, String max) {
    return 'Must be between $min and $max.';
  }

  @override
  String get ruleCheckRecoverySide =>
      'Must not be on the breaching side of the threshold.';

  @override
  String get ruleCheckRenotify => '0 (never) or between 5 minutes and 7 days.';

  @override
  String get ruleCheckRequired => 'Required.';

  @override
  String get ruleCheckUrl => 'Enter an http(s) URL.';

  @override
  String ruleDeleteBody(String name) {
    return '“$name” stops evaluating for good, and its open incidents are resolved.';
  }

  @override
  String get ruleDeleteTitle => 'Delete this rule?';

  @override
  String get ruleFormAddChannel => 'Add a channel';

  @override
  String get ruleFormAddFilter => 'Add filter';

  @override
  String get ruleFormAddLabel => 'Add label';

  @override
  String get ruleFormAggregation => 'Aggregation';

  @override
  String get ruleFormAggregationsAvg => 'average';

  @override
  String get ruleFormAggregationsCount => 'count';

  @override
  String get ruleFormAggregationsLast => 'last';

  @override
  String get ruleFormAggregationsMax => 'maximum';

  @override
  String get ruleFormAggregationsMin => 'minimum';

  @override
  String get ruleFormAggregationsP50 => 'p50';

  @override
  String get ruleFormAggregationsP95 => 'p95';

  @override
  String get ruleFormAggregationsP99 => 'p99';

  @override
  String get ruleFormAggregationsRate => 'rate per second';

  @override
  String get ruleFormAggregationsSum => 'sum';

  @override
  String get ruleFormAnomalyHint =>
      'The baseline is the median of the same seasonal slot over the lookback. The value is the deviation divided by the band, so the rule fires at 1 — exactly the sensitivity in standard deviations away from normal.';

  @override
  String get ruleFormAnomalyPreviewHint =>
      'The chart shows the deviation, not the raw signal: the line at 1 is the edge of the baseline band.';

  @override
  String get ruleFormAnomalySignalsApm => 'APM service';

  @override
  String get ruleFormAnomalySignalsMetric => 'metric';

  @override
  String get ruleFormAnySeverity => 'any';

  @override
  String get ruleFormApmMetric => 'APM metric';

  @override
  String get ruleFormApmMetricsApdex => 'Apdex';

  @override
  String get ruleFormApmMetricsAvgMs => 'average latency (ms)';

  @override
  String get ruleFormApmMetricsErrorRate => 'error rate';

  @override
  String get ruleFormApmMetricsErrors => 'errors';

  @override
  String get ruleFormApmMetricsP50Ms => 'p50 latency (ms)';

  @override
  String get ruleFormApmMetricsP95Ms => 'p95 latency (ms)';

  @override
  String get ruleFormApmMetricsP99Ms => 'p99 latency (ms)';

  @override
  String get ruleFormApmMetricsThroughput => 'throughput (requests/min)';

  @override
  String get ruleFormAuto => 'automatic';

  @override
  String get ruleFormChangeCategory => 'What to watch';

  @override
  String get ruleFormChangeHint =>
      'Fires once for each change the comparison of two inventory snapshots records, and resolves when it leaves the window. The agent takes a snapshot every hour and when ports, packages or units change.';

  @override
  String get ruleFormChangeKinds => 'Kinds of change';

  @override
  String get ruleFormChannelDisabled => 'disabled';

  @override
  String get ruleFormChannels => 'Notification channels';

  @override
  String get ruleFormCreate => 'Create rule';

  @override
  String get ruleFormDescription => 'Description';

  @override
  String get ruleFormDimensions => 'Attribute dimensions';

  @override
  String get ruleFormDimensionsHint =>
      'Comma-separated, e.g. attr.cpu.mode, resource.env';

  @override
  String get ruleFormDirection => 'Alert when the signal is';

  @override
  String get ruleFormDirectionsBoth => 'outside the band';

  @override
  String get ruleFormDirectionsLower => 'below the band';

  @override
  String get ruleFormDirectionsUpper => 'above the band';

  @override
  String get ruleFormEditTitle => 'Edit alert rule';

  @override
  String get ruleFormEnabled => 'Enabled';

  @override
  String get ruleFormEnvironment => 'Environment';

  @override
  String get ruleFormEnvironmentHint => 'Empty = all environments';

  @override
  String get ruleFormErrorEventHint =>
      'An incident opens per error group when the event is detected; \"for at least\" does not apply.';

  @override
  String get ruleFormErrorMatch => 'Error type or message contains';

  @override
  String get ruleFormEvent => 'Event';

  @override
  String get ruleFormEventHint =>
      'Event rules open an incident when the change is detected; \"for at least\" does not apply.';

  @override
  String get ruleFormEventsNewGroup => 'a new error group appeared';

  @override
  String get ruleFormEventsPortOpened => 'a new listening port opened';

  @override
  String get ruleFormEventsRegressed => 'a resolved error group regressed';

  @override
  String get ruleFormEventsServiceDisappeared =>
      'a discovered service disappeared';

  @override
  String get ruleFormFieldsAttr => 'attribute';

  @override
  String get ruleFormFieldsHostId => 'host id';

  @override
  String get ruleFormFieldsHostName => 'host name';

  @override
  String get ruleFormFieldsResource => 'resource attribute';

  @override
  String get ruleFormFieldsServiceName => 'service name';

  @override
  String get ruleFormFilterField => 'Field';

  @override
  String get ruleFormFilterKey => 'Attribute key';

  @override
  String get ruleFormFilterOp => 'Operator';

  @override
  String get ruleFormFilterValues => 'Values';

  @override
  String get ruleFormFilterValuesHint => 'Comma-separated for in / not in';

  @override
  String get ruleFormFilters => 'Filters';

  @override
  String get ruleFormFixErrors => 'Fix the highlighted fields.';

  @override
  String get ruleFormFlapping => 'Flapping protection';

  @override
  String get ruleFormFlappingHint =>
      'A signal that fires this often keeps its incident open until it has been calm for the hold time';

  @override
  String get ruleFormFlappingHold => 'Hold recovery';

  @override
  String get ruleFormFlappingTransitions => 'Openings';

  @override
  String get ruleFormFlappingWindow => 'Within';

  @override
  String get ruleFormFor => 'For at least';

  @override
  String get ruleFormForHint =>
      'The condition must hold this long before an incident opens';

  @override
  String get ruleFormGroupBy => 'One series per';

  @override
  String get ruleFormGroupEnvironment => 'environment';

  @override
  String get ruleFormGroupHost => 'host';

  @override
  String get ruleFormGroupNamespace => 'namespace';

  @override
  String get ruleFormGroupService => 'service';

  @override
  String get ruleFormGroupTransaction => 'transaction';

  @override
  String get ruleFormInterval => 'Evaluate every';

  @override
  String get ruleFormKeyPattern => 'Item key';

  @override
  String get ruleFormKeyPatternHint =>
      'Text in the key, for example ssh. With * for any text it has to match the whole key. Empty is every item.';

  @override
  String ruleFormLabelKey(String n) {
    return 'Label key $n';
  }

  @override
  String ruleFormLabelValue(String n) {
    return 'Label value $n';
  }

  @override
  String get ruleFormLabels => 'Labels';

  @override
  String get ruleFormLookback => 'Expected within';

  @override
  String get ruleFormLookbackDays => 'Baseline lookback (days)';

  @override
  String get ruleFormMatch => 'Item key contains';

  @override
  String get ruleFormMetric => 'Metric';

  @override
  String get ruleFormMetricPick =>
      'Type a name, or pick one of the metrics reported in the last 24 hours';

  @override
  String get ruleFormMinCount => 'Minimum occurrences in the window';

  @override
  String get ruleFormMinDeviation => 'Minimum deviation';

  @override
  String get ruleFormMinDeviationHint =>
      'Absolute change below which nothing alerts (0 = off)';

  @override
  String get ruleFormMinRequests => 'Minimum requests in the window';

  @override
  String get ruleFormMinSamples => 'Minimum baseline samples';

  @override
  String get ruleFormMissingBreach => 'treat as breaching';

  @override
  String get ruleFormMissingData => 'When data is missing';

  @override
  String get ruleFormMissingKeep => 'keep the current state';

  @override
  String get ruleFormMissingOk => 'treat as recovered';

  @override
  String get ruleFormName => 'Name';

  @override
  String get ruleFormNewTitle => 'New alert rule';

  @override
  String get ruleFormNoChannels =>
      'No channels yet. Admins create them under Channels.';

  @override
  String get ruleFormNoChannelsYet =>
      'No channels yet. Add one here; the rule stays as it is.';

  @override
  String get ruleFormOperator => 'Alert when value is';

  @override
  String get ruleFormOperatorsGt => 'above';

  @override
  String get ruleFormOperatorsGte => 'at or above';

  @override
  String get ruleFormOperatorsLt => 'below';

  @override
  String get ruleFormOperatorsLte => 'at or below';

  @override
  String get ruleFormOpsContains => 'contains';

  @override
  String get ruleFormOpsEq => 'equals';

  @override
  String get ruleFormOpsIn => 'in';

  @override
  String get ruleFormOpsNeq => 'not equals';

  @override
  String get ruleFormOpsNotIn => 'not in';

  @override
  String get ruleFormOqlQuery => 'OQL query';

  @override
  String get ruleFormOqlQueryHint =>
      'Exactly one column; FACET attributes become series. The window replaces SINCE/UNTIL.';

  @override
  String get ruleFormQuery => 'Log text contains';

  @override
  String get ruleFormRecoveryFor => 'Recovered for at least';

  @override
  String get ruleFormRecoveryHint => 'Empty = the threshold (hysteresis off)';

  @override
  String get ruleFormRecoveryThreshold => 'Recovery threshold';

  @override
  String ruleFormRemoveFilter(String n) {
    return 'Remove filter $n';
  }

  @override
  String ruleFormRemoveLabel(String n) {
    return 'Remove label $n';
  }

  @override
  String get ruleFormRenotify => 'Re-notify every';

  @override
  String get ruleFormRenotifyHint => '0 = never; stops when acknowledged';

  @override
  String get ruleFormRunbook => 'Runbook URL';

  @override
  String get ruleFormSave => 'Save rule';

  @override
  String get ruleFormSaved => 'Rule saved';

  @override
  String get ruleFormSeasonalitiesDaily => 'daily';

  @override
  String get ruleFormSeasonalitiesHourly => 'hourly';

  @override
  String get ruleFormSeasonalitiesNone => 'none (recent history)';

  @override
  String get ruleFormSeasonalitiesWeekly => 'weekly';

  @override
  String get ruleFormSeasonality => 'Seasonality';

  @override
  String get ruleFormSectionsCondition => 'Condition';

  @override
  String get ruleFormSectionsEvaluation => 'Evaluation';

  @override
  String get ruleFormSectionsNotifications => 'Notifications';

  @override
  String get ruleFormSensitivity => 'Sensitivity (σ)';

  @override
  String get ruleFormSensitivityHint =>
      'Half the band width in standard deviations; 3 is a good start';

  @override
  String get ruleFormSeriesAggregation => 'Across series';

  @override
  String get ruleFormSeriesAggregationsAvg => 'average';

  @override
  String get ruleFormSeriesAggregationsMax => 'maximum';

  @override
  String get ruleFormSeriesAggregationsMin => 'minimum';

  @override
  String get ruleFormSeriesAggregationsSum => 'sum';

  @override
  String get ruleFormServiceName => 'Service';

  @override
  String get ruleFormServiceNameAllHint => 'Empty = every service';

  @override
  String get ruleFormSeverity => 'Severity';

  @override
  String get ruleFormSeverityMin => 'Minimum severity';

  @override
  String get ruleFormSignal => 'Signal';

  @override
  String get ruleFormSignalsHost => 'host (any telemetry)';

  @override
  String get ruleFormSignalsLog => 'logs';

  @override
  String get ruleFormSignalsMetric => 'metric';

  @override
  String get ruleFormThreshold => 'Threshold';

  @override
  String get ruleFormTransactionHint => 'Empty = all transactions';

  @override
  String get ruleFormTransactionName => 'Transaction';

  @override
  String get ruleFormType => 'Rule type';

  @override
  String get ruleFormUnexplainedOnly =>
      'Leave out what a package installation, upgrade or removal explains';

  @override
  String get ruleFormUnitsD => 'days';

  @override
  String get ruleFormUnitsH => 'hours';

  @override
  String get ruleFormUnitsM => 'minutes';

  @override
  String get ruleFormUnitsS => 'seconds';

  @override
  String get ruleFormUseQuery => 'Use this query';

  @override
  String get ruleFormWindow => 'Window';

  @override
  String get ruleOqlColumns => 'The query must return exactly one column.';

  @override
  String get ruleOqlCompare => 'COMPARE WITH is not supported in alert rules.';

  @override
  String get ruleOqlHistogram => 'histogram() is not supported in alert rules.';

  @override
  String get ruleOqlSince => 'Remove SINCE: the window sets the range.';

  @override
  String get ruleOqlTimeseries =>
      'Remove TIMESERIES: the rule evaluates its own window.';

  @override
  String get ruleOqlUntil => 'Remove UNTIL: the window sets the range.';

  @override
  String get ruleOqlVariables =>
      'Dashboard variables are not supported in alert rules.';

  @override
  String get rulePreviewApproximate =>
      'Values are approximate: the preview step is coarser than the evaluation.';

  @override
  String get rulePreviewChartTitle =>
      'Preview of the rule condition with threshold and would-fire periods';

  @override
  String rulePreviewHoursOption(int count) {
    return 'last $count h';
  }

  @override
  String get rulePreviewInvalid => 'Complete the condition to see a preview.';

  @override
  String get rulePreviewLoading => 'Evaluating the rule…';

  @override
  String rulePreviewMoreSeries(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '+$count more series not shown',
      one: '+$count more series not shown',
    );
    return '$_temp0';
  }

  @override
  String get rulePreviewNoSeries =>
      'No data matches this condition in the range.';

  @override
  String rulePreviewRecoveryLine(String value) {
    return 'recovery $value';
  }

  @override
  String get rulePreviewSeries => 'value';

  @override
  String rulePreviewThresholdLine(String value) {
    return 'threshold $value';
  }

  @override
  String get rulePreviewTitle => 'Preview';

  @override
  String get rulePreviewTruncated => 'More series match than are shown.';

  @override
  String rulePreviewWouldFire(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Would have opened $count incidents in this range.',
      one: 'Would have opened $count incident in this range.',
    );
    return '$_temp0';
  }

  @override
  String get rulePreviewWouldFireBand => 'would be firing';

  @override
  String get ruleSloFactor => 'Factor (×)';

  @override
  String get ruleSloFast => 'Fast window';

  @override
  String get ruleSloLong => 'Long window';

  @override
  String get ruleSloNoSlos => 'No SLOs yet: create one on the SLOs page first.';

  @override
  String get ruleSloShort => 'Short window';

  @override
  String get ruleSloSlo => 'SLO';

  @override
  String get ruleSloSloHint =>
      'The objective whose error budget this rule watches.';

  @override
  String get ruleSloSlow => 'Slow window';

  @override
  String get ruleSloWindowsHint =>
      'A window alerts when the budget burns at least `factor` times too fast over both windows.';

  @override
  String get ruleTypeHelpAnomaly =>
      'Alert when a signal leaves the band of its own recent history instead of a fixed threshold.';

  @override
  String get ruleTypeHelpApm => 'Error rate, latency or Apdex of a service.';

  @override
  String get ruleTypeHelpApmError =>
      'Alert when a new error group appears or a resolved group regresses.';

  @override
  String get ruleTypeHelpApmNoData =>
      'Alert when a service stops reporting transactions.';

  @override
  String get ruleTypeHelpDiscovery =>
      'Alert when a discovered service disappears or a new port opens.';

  @override
  String get ruleTypeHelpInventoryChange =>
      'Alert when a port, user, package, service or another inventory item is added, removed or changed on a host.';

  @override
  String get ruleTypeHelpLogMatch =>
      'Count log records that match text and severity.';

  @override
  String get ruleTypeHelpMetricThreshold =>
      'Aggregate a metric over a window and compare it with a threshold.';

  @override
  String get ruleTypeHelpNoData =>
      'Alert when a host, metric or log stream stops reporting.';

  @override
  String get ruleTypeHelpOql =>
      'Compare the single value of an OQL query with a threshold, one series per FACET group.';

  @override
  String get ruleTypeHelpSloBurn =>
      'Alert when an SLO\'s error budget burns too fast over two windows at once.';

  @override
  String get ruleTypeUnavailable => 'coming soon';

  @override
  String get navChannels => 'Channels';

  @override
  String get channelsEmpty => 'No notification channel.';

  @override
  String get channelsSearch => 'Search channels';

  @override
  String get channelsNoSecrets =>
      'This installation has no secrets key, so channels cannot be stored or tested.';

  @override
  String get channelTest => 'Send a test';

  @override
  String channelTestOk(int ms) {
    return 'Reached in $ms ms';
  }

  @override
  String channelTestFailedCode(int code, String error) {
    return 'Refused with $code: $error';
  }

  @override
  String channelTestFailed(String error) {
    return 'Did not get through: $error';
  }

  @override
  String channelLastDelivery(String when) {
    return 'last $when';
  }

  @override
  String channelTelegramTopic(String chat, String topic) {
    return '$chat · topic $topic';
  }

  @override
  String get channelOff => 'off';

  @override
  String channelDeleteBody(String name) {
    return 'Nothing is sent to “$name” any more, also not by the rules that name it.';
  }

  @override
  String get channelDeleteTitle => 'Delete this channel?';

  @override
  String get channelFormApiKey => 'API key';

  @override
  String get channelFormApiKeyHint =>
      'Opsgenie API key with alert create permission';

  @override
  String get channelFormBotToken => 'Bot token';

  @override
  String get channelFormBotTokenHint =>
      'The token @BotFather gives when you create a bot';

  @override
  String get channelFormButtons => 'Buttons under security findings';

  @override
  String get channelFormButtonsHint =>
      'Lets people acknowledge findings from the chat. openlog then reads the messages of this bot, and no other program may read them at the same time, so use a bot of its own. Who may press a button is set under Security → Settings.';

  @override
  String get channelFormChatId => 'Chat ID';

  @override
  String get channelFormChatIdHelpDocs => 'The whole guide';

  @override
  String get channelFormChatIdHelpLink =>
      'In a private group or channel, copy the link of a message. In https://t.me/c/1234567890/57 the ID is -1001234567890: -100 and the first number.';

  @override
  String get channelFormChatIdHelpStart =>
      'Let the bot in: press Start in a private chat, add it to the group, or make it an administrator of the channel. A public channel or group needs no number, only its @name.';

  @override
  String get channelFormChatIdHelpTitle => 'How do I find the chat ID?';

  @override
  String get channelFormChatIdHelpUpdates =>
      'Anywhere else, write to the bot and ask Telegram what it saw, with the command in the guide: it keeps the token out of your history. The ID is chat.id, with its minus sign.';

  @override
  String get channelFormChatIdHint =>
      'A number, negative for groups and channels, or @name of a public channel. Add the bot to the chat first.';

  @override
  String get channelFormCreate => 'Create channel';

  @override
  String get channelFormDelete => 'Delete';

  @override
  String get channelFormEdit => 'Edit';

  @override
  String get channelFormEnabled => 'Enabled';

  @override
  String get channelFormGeneratedSecret =>
      'HMAC secret for verifying X-Openlog-Signature';

  @override
  String get channelFormHmacHint => 'Leave empty to generate one';

  @override
  String get channelFormHmacSecret => 'HMAC secret';

  @override
  String get channelFormLanguage => 'Language of its messages';

  @override
  String get channelFormLanguageDefault => 'As set for the organization';

  @override
  String get channelFormLanguageHint =>
      'For security messages without a choice: the language set under Security, Settings. Other alerts are in English then.';

  @override
  String get channelFormName => 'Name';

  @override
  String get channelFormNew => 'New channel';

  @override
  String get channelFormPriority => 'Priority';

  @override
  String get channelFormPriorityAuto => 'From the severity (P1/P3/P5)';

  @override
  String get channelFormReadOnly =>
      'Only admins can create, change or test channels.';

  @override
  String get channelFormRegion => 'Region';

  @override
  String get channelFormResponderTeam => 'Responder team';

  @override
  String get channelFormRoutingKey => 'Integration key';

  @override
  String get channelFormRoutingKeyHint =>
      'Events API v2 integration key of the PagerDuty service';

  @override
  String get channelFormSave => 'Save channel';

  @override
  String get channelFormSaveAndTest => 'Save and send a test';

  @override
  String get channelFormSmtpFrom => 'From address';

  @override
  String get channelFormSmtpHost => 'SMTP host';

  @override
  String get channelFormSmtpOverride => 'Use a different SMTP server';

  @override
  String get channelFormSmtpPassword => 'SMTP password';

  @override
  String get channelFormSmtpPort => 'SMTP port';

  @override
  String get channelFormSmtpTls => 'TLS';

  @override
  String get channelFormSmtpUsername => 'SMTP username';

  @override
  String get channelFormTags => 'Tags';

  @override
  String get channelFormTagsHint =>
      'Comma-separated; openlog always adds openlog and severity:<level>.';

  @override
  String get channelFormTesting => 'Saving and sending a test…';

  @override
  String get channelFormThreadId => 'Topic ID';

  @override
  String get channelFormThreadIdHint =>
      'Optional: a topic of a group with topics';

  @override
  String get channelFormTo => 'Recipients';

  @override
  String get channelFormToHint => 'Comma-separated e-mail addresses';

  @override
  String get channelFormType => 'Type';

  @override
  String get channelFormTypesEmail => 'E-mail';

  @override
  String get channelFormTypesOpsgenie => 'Opsgenie';

  @override
  String get channelFormTypesPagerduty => 'PagerDuty';

  @override
  String get channelFormTypesSlack => 'Slack';

  @override
  String get channelFormTypesTeams => 'Microsoft Teams';

  @override
  String get channelFormTypesTelegram => 'Telegram';

  @override
  String get channelFormTypesWebhook => 'Webhook';

  @override
  String get channelFormUrl => 'Webhook URL';

  @override
  String channelFormUrlKeep(String hint) {
    return 'Stored: $hint. Leave empty to keep it.';
  }

  @override
  String get sessionsTitle => 'Signed in on';

  @override
  String get sessionsThisDevice => 'this device';

  @override
  String get sessionsBrowser => 'browser';

  @override
  String sessionsLastSeen(String when) {
    return 'last used $when';
  }

  @override
  String sessionsExpires(String when) {
    return 'expires $when';
  }

  @override
  String get sessionsEnd => 'End';

  @override
  String get sessionsEndTitle => 'End this session?';

  @override
  String get sessionsEndBody =>
      'Whatever is signed in there is signed out. If it is a device you no longer have, this is the thing to do.';

  @override
  String get sessionsNone => 'No other session.';

  @override
  String sessionsFailed(String detail) {
    return 'The sessions could not be read: $detail';
  }

  @override
  String get logsService => 'Service';

  @override
  String get logsScopedTrace => 'Logs of this request';

  @override
  String get logsScopedPod => 'Logs of this pod';

  @override
  String get logsScopedContainer => 'Logs of this container';

  @override
  String get logsScopedAll =>
      'Every level, because a request\'s logs are all of them.';

  @override
  String get logsOpenForTrace => 'Logs';

  @override
  String get logsEmptyScoped => 'Nothing was logged for this.';

  @override
  String get navMutes => 'Mutes';

  @override
  String get mutesEmpty => 'Nothing is silenced.';

  @override
  String get mutesSearch => 'Search mutes';

  @override
  String get mutesActive => 'silencing now';

  @override
  String mutesUpcoming(String when) {
    return 'starts $when';
  }

  @override
  String mutesUntil(String when) {
    return 'until $when';
  }

  @override
  String get mutesEnd => 'End now';

  @override
  String get mutesEndTitle => 'End this mute?';

  @override
  String get mutesEndBody =>
      'Alerting starts again immediately for whatever this was silencing.';

  @override
  String get mutesNew => 'Silence alerting';

  @override
  String get mutesNewName => 'Why';

  @override
  String get mutesNewNameHint => 'e.g. deploying checkout';

  @override
  String get mutesFor => 'for';

  @override
  String get mutesCreate => 'Silence';

  @override
  String get mutesAllRules => 'every rule';

  @override
  String mutesSomeRules(int count) {
    return '$count rules';
  }

  @override
  String get mutesRecurring => 'recurring';

  @override
  String get mutesDuration30m => '30 min';

  @override
  String get mutesDuration1h => '1 hour';

  @override
  String get mutesDuration2h => '2 hours';

  @override
  String get mutesDuration4h => '4 hours';

  @override
  String get rightNow => 'any moment';

  @override
  String inMinutes(int count) {
    return 'in $count min';
  }

  @override
  String inHours(int count) {
    return 'in $count h';
  }

  @override
  String inDays(int count) {
    return 'in $count days';
  }

  @override
  String get navRoutes => 'Routing';

  @override
  String get routesEmpty =>
      'No routing rule; every incident goes to the rule\'s own channels.';

  @override
  String get routesOrder =>
      'Tried in this order; the first match wins. Drag to reorder.';

  @override
  String get routesDefault => 'default';

  @override
  String get routesOff => 'off';

  @override
  String routesChannels(int count) {
    return '$count channels';
  }

  @override
  String get routesMatchAll => 'matches everything';

  @override
  String routesSeverities(String list) {
    return 'severity $list';
  }

  @override
  String routesServices(String list) {
    return 'service $list';
  }

  @override
  String routesTypes(String list) {
    return 'type $list';
  }

  @override
  String routesLabels(int count) {
    return '$count label conditions';
  }

  @override
  String routesWindow(String start, String end, String tz) {
    return '$start–$end $tz';
  }

  @override
  String routeDeleteBody(String name) {
    return 'Incidents that matched “$name” go on to the next rule.';
  }

  @override
  String get routeDeleteTitle => 'Delete this routing rule?';

  @override
  String get routeFormAddLabel => 'Add matcher';

  @override
  String get routeFormAddService => 'Add a service from the list';

  @override
  String get routeFormChannels => 'Channels';

  @override
  String get routeFormChannelsHint => 'Create a notification channel first.';

  @override
  String get routeFormConditions => 'Conditions';

  @override
  String get routeFormCreate => 'Create routing rule';

  @override
  String get routeFormDays => 'Days';

  @override
  String get routeFormDescription =>
      'The first matching rule decides which channels an incident reaches. Without a match the channels of the alert rule are notified.';

  @override
  String get routeFormEnabled => 'Enabled';

  @override
  String get routeFormEndTime => 'To (local time)';

  @override
  String get routeFormEndTimeHint => 'Earlier than the start = next day.';

  @override
  String get routeFormIsDefault => 'Default route (matches every incident)';

  @override
  String routeFormLabelName(String n) {
    return 'Label $n';
  }

  @override
  String routeFormLabelOp(String n) {
    return 'Operator $n';
  }

  @override
  String routeFormLabelValue(String n) {
    return 'Value $n';
  }

  @override
  String get routeFormLabels => 'Label matchers';

  @override
  String get routeFormName => 'Name';

  @override
  String get routeFormNew => 'New routing rule';

  @override
  String get routeFormReadOnly =>
      'Only admins can create, change or reorder routing rules.';

  @override
  String routeFormRemoveLabel(String n) {
    return 'Remove matcher $n';
  }

  @override
  String get routeFormRuleTypes => 'Rule types';

  @override
  String get routeFormSave => 'Save routing rule';

  @override
  String get routeFormServices => 'Services';

  @override
  String get routeFormServicesHint =>
      'Comma-separated service names; empty = any service.';

  @override
  String get routeFormSeverities => 'Severities';

  @override
  String get routeFormStartTime => 'From (local time)';

  @override
  String get routeFormTimeWindowToggle => 'Only inside a time window';

  @override
  String get routeFormTimezone => 'Time zone';

  @override
  String get calendarsTitle => 'Holiday calendars';

  @override
  String get calendarsAbout =>
      'Named lists of dates a recurring mute skips, such as public holidays.';

  @override
  String get calendarsEmpty => 'No holiday calendars.';

  @override
  String get calendarsNew => 'New holiday calendar';

  @override
  String get calendarsName => 'Name';

  @override
  String get calendarsDescription => 'Description';

  @override
  String get calendarsDates => 'Dates';

  @override
  String get calendarsDatesHint =>
      'One per line: YYYY-MM-DD for one date, MM-DD for every year.';

  @override
  String calendarsInvalid(String list) {
    return 'Invalid dates: $list';
  }

  @override
  String calendarsCount(int count) {
    return '$count dates';
  }

  @override
  String calendarsSummary(int count, int mutes) {
    return '$count dates, used by $mutes mutes';
  }

  @override
  String get calendarsCreate => 'Create';

  @override
  String get calendarsSave => 'Save';

  @override
  String get calendarsEdit => 'Edit';

  @override
  String get calendarsDelete => 'Delete';

  @override
  String calendarsDeleteTitle(String name) {
    return 'Delete $name?';
  }

  @override
  String get calendarsDeleteBody => 'The calendar goes; no mute uses it.';

  @override
  String calendarsDeleteInUse(int count) {
    return '$count mutes use this calendar; the server refuses to delete it while they do.';
  }

  @override
  String get mutesCalendars => 'Holiday calendars';

  @override
  String get deliveriesTitle => 'Delivery log';

  @override
  String deliveriesFor(String channel) {
    return '$channel deliveries';
  }

  @override
  String get deliveriesEmpty => 'No deliveries with this filter.';

  @override
  String get deliveriesAll => 'All';

  @override
  String get deliveriesOpen => 'Delivery log';

  @override
  String deliveryForRule(String rule) {
    return 'rule: $rule';
  }

  @override
  String deliveryAttempt(int attempt, String status, int ms) {
    return 'Attempt $attempt: $status, $ms ms';
  }

  @override
  String get deliveryAttemptOk => 'succeeded';

  @override
  String get deliveryAttemptFailed => 'failed';

  @override
  String get templatesTitle => 'New rule';

  @override
  String get templatesAll => 'All';

  @override
  String get templatesHosts => 'Hosts';

  @override
  String get templatesContainers => 'Containers';

  @override
  String get templatesApm => 'APM';

  @override
  String get templatesIntegrations => 'Integrations';

  @override
  String get templatesKubernetes => 'Kubernetes';

  @override
  String get templatesSynthetics => 'Synthetic checks';

  @override
  String get syntheticCreateAlert => 'Create alert';

  @override
  String get syntheticSummaryTitle => 'Uptime and latency';

  @override
  String get syntheticSeriesEmpty => 'No run in this period yet.';

  @override
  String get syntheticLocationsTitle => 'Locations';

  @override
  String get syntheticFailuresTitle => 'Recent failures';

  @override
  String get syntheticFailuresEmpty => 'No failed run in this period.';

  @override
  String get syntheticLastRun => 'Last run';

  @override
  String get syntheticNextRun => 'Next run';

  @override
  String get syntheticNever => 'never';

  @override
  String get syntheticInterval => 'Interval';

  @override
  String get syntheticSecretHeaders => 'Headers with a hidden value';

  @override
  String get syntheticTimeout => 'Timeout';

  @override
  String get syntheticUptime => 'Uptime';

  @override
  String get syntheticRuns => 'Runs';

  @override
  String get syntheticFailureCount => 'Failures';

  @override
  String get syntheticAvg => 'Average';

  @override
  String get syntheticP95 => 'p95';

  @override
  String get syntheticP99 => 'p99';

  @override
  String get syntheticStateUp => 'Up';

  @override
  String get syntheticStateDown => 'Down';

  @override
  String get syntheticStateUnknown => 'Unknown';

  @override
  String get syntheticAssertionContains => 'Body contains';

  @override
  String get syntheticAssertionJsonPath => 'JSON path equals';

  @override
  String get syntheticAssertionNone => 'None';

  @override
  String get syntheticAssertionNotContains => 'Body does not contain';

  @override
  String get syntheticCheckAssertionPath =>
      'Enter a dotted path such as data.items.0.status.';

  @override
  String get syntheticCheckAssertionValue => 'Required for this assertion.';

  @override
  String get syntheticCheckExpectedStatus =>
      'Enter up to 10 status codes between 100 and 599.';

  @override
  String get syntheticCheckHeaders =>
      'Enter one header per line, as Name: value.';

  @override
  String get syntheticCheckHostPort =>
      'Enter host:port, e.g. shop.example.com:443.';

  @override
  String get syntheticCheckHostname => 'Enter a name such as shop.example.com.';

  @override
  String get syntheticCheckInterval => 'Enter 5 to 86400 seconds.';

  @override
  String get syntheticCheckRequired => 'Required.';

  @override
  String get syntheticCheckTimeout =>
      'Enter 500 to 60000 milliseconds, not longer than the interval.';

  @override
  String get syntheticCheckUrl =>
      'Enter an http or https URL without credentials.';

  @override
  String get syntheticCheckWarningDays =>
      'Enter a whole number of days between 0 and 365.';

  @override
  String syntheticDeleteBody(String name) {
    return '“$name” is not run any more.';
  }

  @override
  String get syntheticDeleteTitle => 'Delete this check?';

  @override
  String get syntheticFormAssertionPath => 'JSON path';

  @override
  String get syntheticFormAssertionPathHint =>
      'For example data.items.0.status';

  @override
  String get syntheticFormAssertionType => 'Body assertion';

  @override
  String get syntheticFormAssertionValue => 'Expected value';

  @override
  String get syntheticFormAssertionValueHint =>
      'Empty with a JSON path: the path only has to exist';

  @override
  String get syntheticFormBody => 'Request body';

  @override
  String get syntheticFormCreate => 'Create check';

  @override
  String get syntheticFormCreateTitle => 'New check';

  @override
  String get syntheticFormDnsExpected => 'Expected answers';

  @override
  String get syntheticFormDnsExpectedHint =>
      'Comma separated. Empty means any answer counts; otherwise every listed answer must be resolved.';

  @override
  String get syntheticFormEditTitle => 'Edit check';

  @override
  String get syntheticFormEnabled => 'Enabled';

  @override
  String get syntheticFormEnabledHint =>
      'A paused check keeps its history but is not run.';

  @override
  String get syntheticFormExpectedStatus => 'Expected status codes';

  @override
  String get syntheticFormExpectedStatusHint =>
      'Comma separated; the run fails on any other code';

  @override
  String get syntheticFormHeaders => 'Request headers';

  @override
  String get syntheticFormHeadersHint =>
      'One per line, as Name: value. Values such as tokens are stored and never shown again; enter a header again to change it.';

  @override
  String get syntheticFormHostPort => 'Host and port';

  @override
  String get syntheticFormHostPortHint =>
      'host:port — the port is explicit, so the check means what you wrote (e.g. shop.example.com:443).';

  @override
  String get syntheticFormHostname => 'Hostname';

  @override
  String get syntheticFormHostnameHint =>
      'The name to resolve, without a scheme or a path.';

  @override
  String get syntheticFormInterval => 'Interval';

  @override
  String get syntheticFormIntervalHint => '5 seconds to 1 day';

  @override
  String get syntheticFormMethod => 'Method';

  @override
  String get syntheticFormName => 'Name';

  @override
  String get syntheticFormRecordType => 'Record';

  @override
  String get syntheticFormSave => 'Save';

  @override
  String get syntheticFormSecretHeaderRemove => 'Remove';

  @override
  String syntheticFormSecretHeaderRemoveLabel(String name) {
    return 'Remove the header $name';
  }

  @override
  String get syntheticFormSecretHeaderSet => 'set, value not shown';

  @override
  String get syntheticFormTimeout => 'Timeout (ms)';

  @override
  String get syntheticFormTimeoutHint =>
      '500–60000, and not longer than the interval';

  @override
  String get syntheticFormType => 'Check type';

  @override
  String get syntheticFormUrl => 'URL';

  @override
  String get syntheticFormWarningDays => 'Warn before (days)';

  @override
  String get syntheticFormWarningDaysHint =>
      'The check fails while the certificate expires within this many days, so the alert arrives before the outage. 0 = only an expired certificate fails.';

  @override
  String get syntheticKindDns => 'DNS record';

  @override
  String get syntheticKindHintDns =>
      'Resolves a name and compares the answer with what you expect.';

  @override
  String get syntheticKindHintHttp =>
      'Requests a URL and checks the status code, the body and how long it took.';

  @override
  String get syntheticKindHintTcp =>
      'Opens a connection to a port and closes it again; nothing is written to the socket.';

  @override
  String get syntheticKindHintTls =>
      'Completes the handshake and fails while the certificate is expired, untrusted, or expiring soon.';

  @override
  String get syntheticKindHttp => 'HTTP request';

  @override
  String get syntheticKindTcp => 'TCP port';

  @override
  String get syntheticKindTls => 'TLS certificate';

  @override
  String get syntheticNew => 'New check';

  @override
  String get templatesEmpty => 'No ready-made rules in this category.';

  @override
  String get templatesSetUp => 'Set up';

  @override
  String get templatesPreview => 'Preview';

  @override
  String get templatesCreate => 'Create rule';

  @override
  String get templatesCustomize => 'Customize in editor';

  @override
  String templatesCreated(String name) {
    return '$name created.';
  }

  @override
  String templatesWouldFire(int count) {
    return 'Would have fired $count times in the last 6 hours.';
  }

  @override
  String get templatesNoData =>
      'No data for this rule to look at in the last 6 hours.';

  @override
  String templatesThreshold(String value) {
    return 'Threshold: $value';
  }

  @override
  String templatesOneSeries(int count) {
    return 'The busiest of $count series is drawn.';
  }

  @override
  String templatesReference(String metric, String value) {
    return '$metric is $value now; the threshold is a ratio of it.';
  }

  @override
  String get templatesRequired => 'Required.';

  @override
  String get templatesNumber => 'Enter a number.';

  @override
  String templatesRange(String min, String max) {
    return 'Must be between $min and $max.';
  }

  @override
  String get templatesSeconds => 's';

  @override
  String get templatesPerSecond => '/s';

  @override
  String get rulesNew => 'New rule';

  @override
  String templatesUnavailable(String list) {
    return 'Rule types this installation cannot use: $list';
  }

  @override
  String templatesPercent(String value) {
    return '$value%';
  }

  @override
  String get navErrors => 'Errors';

  @override
  String get errorsSearch => 'Search errors';

  @override
  String get errorsSort => 'Sort';

  @override
  String get errorsSortCount => 'By count';

  @override
  String get errorsSortLastSeen => 'By last seen';

  @override
  String get errorsSortFirstSeen => 'By first seen';

  @override
  String get errorsAll => 'All';

  @override
  String get errorsUnresolved => 'Unresolved';

  @override
  String get errorsResolved => 'Resolved';

  @override
  String get errorsIgnored => 'Ignored';

  @override
  String get errorsRegressed => 'Regressed';

  @override
  String get errorsNoWorkflow =>
      'This installation has no error workflow (it needs PostgreSQL); every group reads as unresolved.';

  @override
  String errorsCount(int count) {
    return '$count times';
  }

  @override
  String errorsCountOfTotal(int count, int total) {
    return '$count in this range, $total within retention';
  }

  @override
  String errorsFirstSeen(String when) {
    return 'first $when';
  }

  @override
  String errorsResolvedIn(String version) {
    return 'resolved in $version';
  }

  @override
  String errorsRegressions(int count) {
    return 'came back $count times';
  }

  @override
  String get errorsLastTrace => 'Open the last trace';

  @override
  String get errorsResolve => 'Resolve';

  @override
  String get errorsResolveInVersion => 'Resolve in version…';

  @override
  String get errorsVersion => 'Version';

  @override
  String get errorsVersionHint =>
      'Seen again after this version and the group reopens by itself.';

  @override
  String get errorsIgnore => 'Ignore';

  @override
  String get errorsReopen => 'Reopen';

  @override
  String get errorsComments => 'Comments';

  @override
  String get errorsNoComments => 'No comments.';

  @override
  String get errorsComment => 'Comment';

  @override
  String get errorsCommentTooLong => 'The comment is too long.';

  @override
  String get errorsSend => 'Send';

  @override
  String get errorsDeleteComment => 'Delete the comment';

  @override
  String get agentsTitle => 'Agent versions';

  @override
  String get agentsSearch => 'Search service, agent or version';

  @override
  String get agentsEmpty => 'No agents with this filter.';

  @override
  String get agentsOutdatedOnly => 'Behind only';

  @override
  String agentsLatest(String version, String channel) {
    return 'Latest release $version ($channel)';
  }

  @override
  String get agentsNoCatalog =>
      'The release catalog could not be read; statuses are unknown.';

  @override
  String get agentsOk => 'current';

  @override
  String get agentsOutdated => 'outdated';

  @override
  String get agentsUnsupported => 'unsupported';

  @override
  String get agentsThirdParty => 'third party';

  @override
  String get agentsUnknown => 'unknown';

  @override
  String agentsInstances(int count) {
    return '$count instances';
  }

  @override
  String get servicesAgents => 'Agent versions';

  @override
  String get tracesFilters => 'Filters';

  @override
  String get tracesTransaction => 'Transaction';

  @override
  String get tracesMinMs => 'Min ms';

  @override
  String get tracesMaxMs => 'Max ms';

  @override
  String get tracesAttributes => 'Attributes';

  @override
  String get tracesAttributesHint =>
      'key=value, separated by spaces; at most 10.';

  @override
  String get tracesErrorsOnly => 'Errors only';

  @override
  String get tracesSearch => 'Search';

  @override
  String get serviceTabTraces => 'Traces';

  @override
  String get samplingTitle => 'Sampling';

  @override
  String get samplingOffHere =>
      'Tail sampling is off on this server; the policy is stored but not applied.';

  @override
  String get samplingDefault =>
      'No policy is stored; the server\'s default is shown.';

  @override
  String samplingUpdated(String when, String email) {
    return 'updated $when by $email';
  }

  @override
  String get samplingEnabled => 'Policy active';

  @override
  String get samplingEnabledHint =>
      'Off keeps every trace; the policy stays but drops nothing.';

  @override
  String get samplingBaseline => 'Baseline ratio';

  @override
  String get samplingBaselineHint =>
      'The share kept of traces that match no rule.';

  @override
  String get samplingMaxSpans => 'Max spans per second';

  @override
  String get samplingMaxSpansHint => 'Per sampler instance; 0 means unlimited.';

  @override
  String get samplingPercentRange => 'Enter a percentage between 0 and 100.';

  @override
  String get samplingRules => 'Rules';

  @override
  String get samplingOrder =>
      'Tried in order; the first matching rule decides the ratio. Drag to reorder.';

  @override
  String get samplingNoRules => 'No rules; every trace falls to the baseline.';

  @override
  String get samplingAddRule => 'Add rule';

  @override
  String get samplingEditRule => 'Edit rule';

  @override
  String get samplingRuleName => 'Name';

  @override
  String get samplingRuleType => 'Type';

  @override
  String get samplingRuleRatio => 'Keep ratio';

  @override
  String get samplingRuleThreshold => 'Threshold (ms)';

  @override
  String get samplingRuleServices => 'Services';

  @override
  String get samplingRuleServicesHint => 'Comma separated.';

  @override
  String get samplingRuleService => 'Service (optional)';

  @override
  String get samplingRuleServiceHint =>
      'Filled in, the rule looks only at this service\'s spans.';

  @override
  String get samplingRuleRoute => 'Route';

  @override
  String get samplingRuleRouteHint =>
      'Glob on http.route; a trailing * is a prefix match.';

  @override
  String get samplingRuleKey => 'Attribute key';

  @override
  String get samplingRuleValue => 'Value (optional)';

  @override
  String get samplingRuleValueHint =>
      'Left empty, the key only has to be present.';

  @override
  String get samplingTypeError => 'failed traces';

  @override
  String get samplingTypeLatency => 'slow traces';

  @override
  String get samplingTypeService => 'by service';

  @override
  String get samplingTypeRoute => 'by route';

  @override
  String get samplingTypeAttribute => 'by attribute';

  @override
  String samplingOverMs(int ms) {
    return 'over $ms ms';
  }

  @override
  String samplingKeepRatio(String percent) {
    return 'keeps $percent%';
  }

  @override
  String samplingMatched(String percent) {
    return 'matched $percent% of traces in the last estimate';
  }

  @override
  String get samplingEstimate => 'Estimate';

  @override
  String get samplingSave => 'Save';

  @override
  String samplingKeeps(String traces, String spans) {
    return '$traces% of traces and $spans% of spans would be kept.';
  }

  @override
  String samplingExamined(int count, int minutes) {
    return '$count traces in the last $minutes minutes were examined.';
  }

  @override
  String get samplingNoRateLimit =>
      'The rate limit is not part of this estimate.';

  @override
  String get samplingConflict =>
      'Somebody else saved while you were editing; reload and try again.';

  @override
  String get samplingUnavailable =>
      'This installation cannot store a sampling policy.';

  @override
  String get serviceTabMap => 'Map';

  @override
  String get mapEmpty => 'No calls into or out of this service in this range.';

  @override
  String get mapIncoming => 'Callers';

  @override
  String get mapIncomingHint => 'Services that send requests to this one.';

  @override
  String get mapOutgoing => 'Dependencies';

  @override
  String get mapOutgoingHint =>
      'Services, databases and external addresses this one depends on.';

  @override
  String get mapKindDb => 'database';

  @override
  String get mapKindExternal => 'external';

  @override
  String get mapKindMessaging => 'queue';

  @override
  String mapCalls(int count) {
    return '$count calls';
  }

  @override
  String mapErrorRate(String percent) {
    return '$percent% errors';
  }

  @override
  String mapP95(String ms) {
    return 'p95 $ms ms';
  }

  @override
  String mapAvg(String ms) {
    return 'avg $ms ms';
  }

  @override
  String get mapOnPath => 'on this path';

  @override
  String mapPathOf(String transaction, int count) {
    return 'The dependencies $count traces of $transaction go through are marked.';
  }

  @override
  String get mapPathClear => 'Clear the transaction';

  @override
  String get mapShowPath => 'Show this transaction\'s path';

  @override
  String get navTemplates => 'Templates';

  @override
  String get navOverview => 'Overview';

  @override
  String get overviewTitle => 'Overview';

  @override
  String get overviewRange1h => 'Last hour';

  @override
  String get overviewRange24h => 'Last 24 hours';

  @override
  String get overviewRange7d => 'Last 7 days';

  @override
  String get overviewStatusOk => 'Everything is fine';

  @override
  String get overviewStatusOkDetail =>
      'No open incidents, nothing failing, nothing overdue.';

  @override
  String get overviewStatusPartial =>
      'Nothing needs you, but not everything is known';

  @override
  String overviewStatusAttention(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count things need you',
      one: '$count thing needs you',
    );
    return '$_temp0';
  }

  @override
  String get overviewStatusRest => 'Everything else is fine.';

  @override
  String get overviewStatusTaken => 'Somebody is already working on the rest.';

  @override
  String get overviewStatusNew => 'No data yet';

  @override
  String get overviewStatusNewDetail =>
      'As soon as a machine or an application sends something, this page says how it is.';

  @override
  String overviewStatusCountsIncident(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count open incidents',
      one: '$count open incident',
    );
    return '$_temp0';
  }

  @override
  String overviewStatusCountsAnomaly(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count sudden changes',
      one: '$count sudden change',
    );
    return '$_temp0';
  }

  @override
  String overviewStatusCountsAttack(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count attacks going on',
      one: '$count attack going on',
    );
    return '$_temp0';
  }

  @override
  String overviewStatusCountsFinding(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count findings that are critical or due',
      one: '$count finding that is critical or due',
    );
    return '$_temp0';
  }

  @override
  String overviewStatusCountsHostSilent(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count silent hosts',
      one: '$count silent host',
    );
    return '$_temp0';
  }

  @override
  String overviewStatusCountsDisk(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count disks filling up',
      one: '$count disk filling up',
    );
    return '$_temp0';
  }

  @override
  String overviewStatusCountsCheck(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count failing checks',
      one: '$count failing check',
    );
    return '$_temp0';
  }

  @override
  String overviewStatusCountsJob(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count jobs with a problem',
      one: '$count job with a problem',
    );
    return '$_temp0';
  }

  @override
  String overviewStatusCountsBackup(int count) {
    return 'openlog\'s own backup';
  }

  @override
  String overviewStatusCountsSlo(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count error budgets nearly used up',
      one: '$count error budget nearly used up',
    );
    return '$_temp0';
  }

  @override
  String overviewStatusSensor(String name, String time, int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          'The security sensors of $count hosts are silent, $name for $time.',
      one: 'The security sensor of $name has been silent for $time.',
    );
    return '$_temp0';
  }

  @override
  String overviewStatusUnread(String parts) {
    return 'Could not be read just now: $parts.';
  }

  @override
  String get overviewStatusPartsHosts => 'hosts';

  @override
  String get overviewStatusPartsIncidents => 'incidents';

  @override
  String get overviewStatusPartsAnomalies => 'sudden changes';

  @override
  String get overviewStatusPartsDisks => 'disks';

  @override
  String get overviewStatusPartsSecurity => 'security';

  @override
  String get overviewStatusPartsChecks => 'checks';

  @override
  String get overviewStatusPartsJobs => 'jobs';

  @override
  String get overviewStatusPartsSlos => 'error budgets';

  @override
  String get overviewStatusPartsBackup => 'backup';

  @override
  String get overviewTimeNow => 'now';

  @override
  String overviewTimeMinutes(int n) {
    return '$n min';
  }

  @override
  String overviewTimeHours(int n) {
    return '$n h';
  }

  @override
  String overviewTimeDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count days',
      one: '$count day',
    );
    return '$_temp0';
  }

  @override
  String overviewUpdated(String time) {
    return 'As of $time';
  }

  @override
  String overviewAll(int count) {
    return 'Show all $count';
  }

  @override
  String get overviewFewer => 'Show fewer';

  @override
  String get overviewFailed =>
      'This could not be read just now. The rest of the page is up to date.';

  @override
  String get overviewChartFailed => 'Could not be read just now.';

  @override
  String get overviewChartEmpty => 'No data in this range';

  @override
  String get overviewFirstTitle => 'First these';

  @override
  String overviewFirstSince(String time) {
    return 'since $time';
  }

  @override
  String overviewFirstAfter(String time, String service, String version) {
    return 'began $time after $service $version was deployed';
  }

  @override
  String overviewFirstTakenBy(String name) {
    return '$name is on it';
  }

  @override
  String get overviewFirstTaken => 'taken or muted';

  @override
  String overviewFirstMore(String names, int count) {
    return '$names and $count more';
  }

  @override
  String get overviewFirstSeverityCritical => 'Critical';

  @override
  String get overviewFirstSeverityWarning => 'Warning';

  @override
  String overviewFirstIncidents(int count, String name) {
    return '$count incidents: $name';
  }

  @override
  String overviewFirstAnomalyUp(String name, String signal, String ratio) {
    return '$name: $signal is $ratio times the normal';
  }

  @override
  String overviewFirstAnomalyDown(String name, String signal, String share) {
    return '$name: $signal is $share below the normal';
  }

  @override
  String overviewFirstAnomalies(int count) {
    return '$count sudden changes';
  }

  @override
  String overviewFirstAttack(String name, String title) {
    return 'Attack on $name: $title';
  }

  @override
  String overviewFirstAttacks(int count) {
    return '$count attacks going on';
  }

  @override
  String overviewFirstFindings(int count) {
    return '$count findings are critical or due';
  }

  @override
  String get overviewFirstDueOverdue => 'the time to fix it is over';

  @override
  String get overviewFirstDueToday => 'to be fixed today';

  @override
  String get overviewFirstDueTomorrow => 'to be fixed by tomorrow';

  @override
  String overviewFirstHostSilent(String name) {
    return '$name sends no data';
  }

  @override
  String overviewFirstHostsSilent(int count) {
    return '$count hosts send no data';
  }

  @override
  String overviewFirstDisk(String name, String mount, String used) {
    return '$name: $mount is $used full';
  }

  @override
  String overviewFirstDisks(int count) {
    return '$count disks are filling up';
  }

  @override
  String overviewFirstFull(String time) {
    return 'Full in $time at this rate';
  }

  @override
  String overviewFirstCheck(String name) {
    return 'Check is failing: $name';
  }

  @override
  String overviewFirstChecks(int count) {
    return '$count checks are failing';
  }

  @override
  String overviewFirstJobLate(String name) {
    return 'Job has not reported: $name';
  }

  @override
  String overviewFirstJobFailed(String name) {
    return 'Job failed: $name';
  }

  @override
  String overviewFirstJobs(int count) {
    return '$count jobs failed or did not report';
  }

  @override
  String get overviewFirstBackupLate =>
      'openlog has no recent backup of itself';

  @override
  String get overviewFirstBackupRestoreTest =>
      'Restoring openlog\'s backup did not work in the test';

  @override
  String overviewFirstSlo(String name, String used) {
    return '$name: $used of the error budget is used';
  }

  @override
  String overviewFirstSlos(int count) {
    return '$count error budgets are nearly used up';
  }

  @override
  String get overviewChangesTitle1h => 'What changed in the last hour';

  @override
  String get overviewChangesTitle24h => 'What changed in the last 24 hours';

  @override
  String get overviewChangesTitle7d => 'What changed in the last 7 days';

  @override
  String overviewChangesDeployment(String name, String version) {
    return '$name $version deployed';
  }

  @override
  String overviewChangesRollback(String name, String version) {
    return '$name went back to $version';
  }

  @override
  String overviewChangesFrom(String version) {
    return 'from $version';
  }

  @override
  String overviewChangesOpenlog(String version) {
    return 'openlog updated to $version';
  }

  @override
  String overviewChangesAgents(String version) {
    return 'Agents updated to $version';
  }

  @override
  String overviewChangesAgentCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count hosts',
      one: '$count host',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesHostNew(String name) {
    return 'New host: $name';
  }

  @override
  String overviewChangesHostGone(String name) {
    return 'Host is gone: $name';
  }

  @override
  String get overviewChangesHostGoneHint => 'no data since then';

  @override
  String overviewChangesIncident(String name) {
    return 'Incident over: $name';
  }

  @override
  String overviewChangesLasted(String time) {
    return 'lasted $time';
  }

  @override
  String overviewChangesHosts(int count) {
    return '$count hosts';
  }

  @override
  String overviewChangesInventoryPackageAdded(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count packages installed',
      one: '$count package installed',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesInventoryPackageRemoved(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count packages removed',
      one: '$count package removed',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesInventoryPackageChanged(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count packages updated',
      one: '$count package updated',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesInventoryContainerAdded(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count new containers',
      one: '$count new container',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesInventoryContainerRemoved(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count containers are gone',
      one: '$count container is gone',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesInventoryContainerChanged(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count containers changed',
      one: '$count container changed',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesInventoryServiceAdded(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count new system services',
      one: '$count new system service',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesInventoryServiceRemoved(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count system services are gone',
      one: '$count system service is gone',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesInventoryServiceChanged(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count system services configured differently',
      one: '$count system service configured differently',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesInventoryUserAdded(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count new users',
      one: '$count new user',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesInventoryUserRemoved(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count users removed',
      one: '$count user removed',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesInventoryUserChanged(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count users changed',
      one: '$count user changed',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesInventoryListeningPortAdded(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count ports opened',
      one: '$count port opened',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesInventoryListeningPortRemoved(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count ports closed',
      one: '$count port closed',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesInventoryListeningPortChanged(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count ports used by something else',
      one: '$count port used by something else',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesInventoryOtherAdded(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count settings of the system added',
      one: '$count setting of the system added',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesInventoryOtherRemoved(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count settings of the system removed',
      one: '$count setting of the system removed',
    );
    return '$_temp0';
  }

  @override
  String overviewChangesInventoryOtherChanged(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count settings of the system changed',
      one: '$count setting of the system changed',
    );
    return '$_temp0';
  }

  @override
  String get overviewAnomaliesTitle => 'Sudden changes';

  @override
  String get overviewAnomaliesAll => 'All';

  @override
  String get overviewAnomaliesHint =>
      'compared with what is usual at this time';

  @override
  String overviewAnomaliesNone(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Nothing unusual. $count series are watched.',
      one: 'Nothing unusual. $count series is watched.',
    );
    return '$_temp0';
  }

  @override
  String overviewAnomaliesLearning(String time) {
    return 'openlog is still learning what is normal, until $time at the latest.';
  }

  @override
  String overviewAnomaliesLearningSome(int count, String time) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count more series are still being learned, until $time at the latest.',
      one:
          '$count more series is still being learned, until $time at the latest.',
    );
    return '$_temp0';
  }

  @override
  String overviewAnomaliesUp(String ratio) {
    return '$ratio times';
  }

  @override
  String overviewAnomaliesDown(String share) {
    return '$share lower';
  }

  @override
  String get overviewAnomaliesOver => 'Back to normal';

  @override
  String overviewAnomaliesNow(String value, String low, String high) {
    return 'Now $value, usually $low to $high at this time.';
  }

  @override
  String overviewAnomaliesEnded(String value, String low, String high) {
    return 'Was $value, usually $low to $high.';
  }

  @override
  String get overviewAnomaliesNormal => 'usual range';

  @override
  String get overviewAnomaliesValue => 'measured';

  @override
  String get overviewAnomaliesSignalsResponseTime => 'response time';

  @override
  String get overviewAnomaliesSignalsRequests => 'requests';

  @override
  String get overviewAnomaliesSignalsErrorRate => 'error rate';

  @override
  String get overviewAnomaliesSignalsVisitors => 'visitors';

  @override
  String get overviewAnomaliesSignalsPageViews => 'page views';

  @override
  String get overviewAnomaliesSignalsPageLoad => 'page load time';

  @override
  String get overviewAnomaliesSignalsBrowserErrors => 'browser errors';

  @override
  String get overviewAnomaliesSignalsCpu => 'CPU';

  @override
  String get overviewAnomaliesSignalsMemory => 'memory';

  @override
  String get overviewAnomaliesSignalsDisk => 'disk use';

  @override
  String get overviewAnomaliesSignalsNetworkIn => 'network in';

  @override
  String get overviewAnomaliesSignalsNetworkOut => 'network out';

  @override
  String get overviewAnomaliesSignalsLogLines => 'log lines';

  @override
  String get overviewAnomaliesSignalsLogErrors => 'error lines';

  @override
  String overviewAnomaliesPerMinute(String value) {
    return '$value/min';
  }

  @override
  String get overviewMachinesTitle => 'Machines';

  @override
  String overviewMachinesLink(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count hosts',
      one: '$count host',
    );
    return '$_temp0';
  }

  @override
  String get overviewMachinesRunning => 'running';

  @override
  String get overviewMachinesSilent => 'silent';

  @override
  String get overviewMachinesContainers => 'containers';

  @override
  String get overviewMachinesEmpty => 'No host sends data yet.';

  @override
  String get overviewMachinesStart => 'Add the first host';

  @override
  String get overviewMachinesCpu => 'CPU';

  @override
  String get overviewMachinesMemory => 'Memory';

  @override
  String get overviewMachinesDisk => 'Fullest disk';

  @override
  String get overviewMachinesNetwork => 'Network';

  @override
  String overviewMachinesBusiest(String name, String value) {
    return '$name $value';
  }

  @override
  String overviewMachinesRest(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count other hosts',
      one: '$count other host',
    );
    return '$_temp0';
  }

  @override
  String get overviewMachinesDisks => 'Fullest disks';

  @override
  String overviewMachinesFullIn(String time) {
    return 'full in $time';
  }

  @override
  String get overviewApplicationsTitle => 'Applications';

  @override
  String overviewApplicationsLink(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count services',
      one: '$count service',
    );
    return '$_temp0';
  }

  @override
  String get overviewApplicationsEmpty => 'No application sends traces yet.';

  @override
  String get overviewApplicationsStart => 'Connect an application';

  @override
  String get overviewApplicationsRequests => 'Requests per minute';

  @override
  String get overviewApplicationsErrorRate => 'Error rate';

  @override
  String get overviewApplicationsP95 => 'Response time (p95)';

  @override
  String get overviewApplicationsVisits => 'Visits';

  @override
  String get overviewApplicationsBefore1h => 'the hour before';

  @override
  String get overviewApplicationsBefore24h => 'the day before';

  @override
  String get overviewApplicationsBefore7d => 'the week before';

  @override
  String get overviewApplicationsBeforeTo1h => 'the hour before';

  @override
  String get overviewApplicationsBeforeTo24h => 'the day before';

  @override
  String get overviewApplicationsBeforeTo7d => 'the week before';

  @override
  String get overviewApplicationsCurrent => 'this period';

  @override
  String overviewApplicationsMore(String share, String beforeTo) {
    return '$share more than $beforeTo';
  }

  @override
  String overviewApplicationsLess(String share, String beforeTo) {
    return '$share less than $beforeTo';
  }

  @override
  String overviewApplicationsSame(String before) {
    return 'as $before';
  }

  @override
  String get overviewApplicationsSlowest => 'Slowest services';

  @override
  String get overviewApplicationsFailing => 'Most failing services';

  @override
  String get overviewApplicationsNoFailing => 'No service had errors.';

  @override
  String overviewApplicationsNewErrors(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count new errors',
      one: '$count new error',
    );
    return '$_temp0';
  }

  @override
  String get overviewApplicationsNoNewErrors => 'No new errors';

  @override
  String get overviewSecurityTitle => 'Security';

  @override
  String get overviewSecurityLink => 'Findings';

  @override
  String get overviewSecurityCritical => 'critical';

  @override
  String get overviewSecurityHigh => 'high';

  @override
  String overviewSecurityAttacks(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'attacks going on',
      one: 'attack going on',
    );
    return '$_temp0';
  }

  @override
  String get overviewSecurityOverdue => 'overdue';

  @override
  String get overviewSecurityDueSoon => 'due today';

  @override
  String get overviewSecurityEmpty => 'No host has the security sensor yet.';

  @override
  String get overviewSecurityStart => 'See how it is set up';

  @override
  String get overviewSecurityTrend => 'Findings, last 30 days';

  @override
  String get overviewSecurityOpened => 'opened';

  @override
  String get overviewSecurityFixed => 'fixed';

  @override
  String overviewSecurityCovered(String watched, int count) {
    return '$watched of $count Linux hosts are watched';
  }

  @override
  String overviewSecuritySilent(String names, int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count sensors are silent: $names',
      one: 'The sensor of $names is silent',
    );
    return '$_temp0';
  }

  @override
  String get overviewChecksTitle => 'Checks';

  @override
  String get overviewChecksEmpty => 'No check, job or objective is set up yet.';

  @override
  String get overviewChecksStart => 'Add a check of your site';

  @override
  String get overviewChecksSynthetics => 'Uptime checks';

  @override
  String get overviewChecksJobs => 'Scheduled jobs';

  @override
  String get overviewChecksSlos => 'Objectives (SLO)';

  @override
  String get overviewChecksBackup => 'openlog\'s own backup';

  @override
  String overviewChecksAllGood(int count) {
    return 'all $count fine';
  }

  @override
  String overviewChecksFailing(String failing, int count) {
    return '$failing of $count failing';
  }

  @override
  String overviewChecksHistory(
    String name,
    String uptime,
    String failed,
    int count,
  ) {
    return '$name: $uptime up, failures in $failed of $count parts of the range';
  }

  @override
  String get overviewChecksStatusOk => 'on time';

  @override
  String get overviewChecksStatusFailed => 'failed';

  @override
  String get overviewChecksStatusLate => 'not reported';

  @override
  String get overviewChecksStatusWaiting => 'no run yet';

  @override
  String overviewChecksUsed(String used) {
    return '$used of the error budget used';
  }

  @override
  String get overviewChecksNoRequests => 'no requests yet';

  @override
  String overviewChecksBackupAt(String time) {
    return 'last one $time ago';
  }

  @override
  String get overviewChecksBackupNever => 'there is none yet';

  @override
  String overviewChecksTested(String time) {
    return 'restore tested $time ago';
  }

  @override
  String get overviewChecksUntested => 'never restored as a test';

  @override
  String get overviewChecksBudget => 'error budget used';

  @override
  String get overviewChecksProblemLate => 'late';

  @override
  String get overviewChecksProblemRestoreTest => 'the restore test failed';

  @override
  String get overviewNewTitle => 'Add your first host';

  @override
  String get overviewNewText =>
      'One command installs the agent. The machine, its disks, containers and logs are here a minute later.';

  @override
  String get overviewNewButton => 'Add a host';

  @override
  String get overviewNewOther =>
      'Or start with an application, a website or a database';

  @override
  String get overviewEditButton => 'Edit';

  @override
  String get overviewEditTitle => 'Arrange this page';

  @override
  String get overviewEditHint =>
      'Drag a section or move it with the arrows. This is for you only, on the web and on the phone.';

  @override
  String get overviewEditSectionsFirst => 'First these';

  @override
  String get overviewEditSectionsChanges => 'What changed';

  @override
  String get overviewEditSectionsAnomalies => 'Sudden changes';

  @override
  String get overviewEditSectionsMachines => 'Machines';

  @override
  String get overviewEditSectionsApplications => 'Applications';

  @override
  String get overviewEditSectionsSecurity => 'Security';

  @override
  String get overviewEditSectionsChecks => 'Checks';

  @override
  String overviewEditUp(String name) {
    return 'Move $name up';
  }

  @override
  String overviewEditDown(String name) {
    return 'Move $name down';
  }

  @override
  String overviewEditShow(String name) {
    return 'Show $name';
  }

  @override
  String get overviewEditReset => 'Usual order';

  @override
  String get overviewEditSaveFailed => 'Your change could not be saved.';

  @override
  String get navIncidents => 'Incidents';

  @override
  String get serviceTabTransactions => 'Transactions';

  @override
  String get serviceTabDatabases => 'Databases';

  @override
  String get transactionsEmpty => 'No transactions in this range.';

  @override
  String get serviceDatabasesEmpty => 'No database queries in this range.';

  @override
  String transactionsShare(String percent) {
    return '$percent% of the time';
  }

  @override
  String get sortTimeConsumed => 'Time consumed';

  @override
  String get sortThroughput => 'Throughput';

  @override
  String get sortCalls => 'Calls';

  @override
  String get sortSlowest => 'Slowest';

  @override
  String get sortErrors => 'Errors';

  @override
  String get deploymentsTitle => 'Deployments';

  @override
  String get deploymentsEmpty => 'No version changes in this range.';

  @override
  String get deploymentsRollback => 'rollback';

  @override
  String get deploymentsFirst => 'first version';

  @override
  String deploymentsWindow(int minutes) {
    return '$minutes minutes before and after';
  }

  @override
  String deploymentsNewErrors(int count) {
    return '$count error groups first seen after this deployment';
  }

  @override
  String get serviceLatencyChart => 'Latency (p95)';

  @override
  String get serviceApdexChart => 'Apdex';

  @override
  String get serviceTopTransactions => 'Top transactions by time consumed';

  @override
  String get serviceAllTransactions => 'All transactions';

  @override
  String get serviceHosts => 'Hosts';

  @override
  String get serviceContainers => 'Containers';

  @override
  String get servicePods => 'Pods';

  @override
  String get apdexTitle => 'Apdex threshold';

  @override
  String get apdexExplain =>
      'Requests up to this duration count as satisfied; up to four times it, half satisfied.';

  @override
  String get apdexThreshold => 'Milliseconds';

  @override
  String apdexDefault(int ms) {
    return 'Apdex $ms ms (default)';
  }

  @override
  String apdexSet(int ms) {
    return 'Apdex $ms ms';
  }

  @override
  String get apdexUnavailable =>
      'This installation cannot store service settings.';

  @override
  String get serviceUnknownHost =>
      'No agent data for this one; there is no page to open.';

  @override
  String get errorsLastMessage => 'Last message';

  @override
  String get errorsStacktrace => 'Stack trace';

  @override
  String get errorsNoStack => 'No stack trace for this group.';

  @override
  String errorsSymbolicated(int count) {
    return '$count frames resolved with a source map.';
  }

  @override
  String get errorsAffected => 'Affected';

  @override
  String get errorsAffectedVersions => 'Versions';

  @override
  String get errorsAffectedHosts => 'Hosts';

  @override
  String get errorsAffectedContainers => 'Containers';

  @override
  String get errorsAffectedTransactions => 'Transactions';

  @override
  String get errorsSamples => 'Sample requests';

  @override
  String get errorsNoSamples => 'No sample requests were kept.';

  @override
  String get errorsActivity => 'History';

  @override
  String get hostApmServices => 'Services sending traces';

  @override
  String get settingsProfile => 'Profile';

  @override
  String get settingsSecurity => 'Security';

  @override
  String get profileLanguage => 'Language';

  @override
  String get profileLanguageHint =>
      'Of this app, the web console and the e-mails to you. Automatic: the organization\'s language, without one the phone\'s.';

  @override
  String get profileLanguageAuto => 'Automatic';

  @override
  String get securityPassword => 'Password';

  @override
  String get securityPasswordHint =>
      'Changing the password ends your other sessions; this device stays signed in.';

  @override
  String get securityCurrentPassword => 'Current password';

  @override
  String get securityNewPassword => 'New password';

  @override
  String get securityConfirmPassword => 'Repeat new password';

  @override
  String get securityMismatch => 'The new passwords do not match.';

  @override
  String securityMinLength(int count) {
    return 'At least $count characters.';
  }

  @override
  String get securityChangePassword => 'Change password';

  @override
  String get securityPasswordChanged =>
      'The password changed; the other sessions were ended.';

  @override
  String get settingsMembers => 'Members';

  @override
  String get membersTitle => 'Members';

  @override
  String get membersRole => 'Role';

  @override
  String get membersYou => 'you';

  @override
  String membersJoined(String when) {
    return 'joined $when';
  }

  @override
  String membersKeysRevoked(String keys) {
    return 'API keys revoked, because the new role may not have them: $keys';
  }

  @override
  String get membersRemove => 'Remove';

  @override
  String get membersRemoveTitle => 'Remove the member?';

  @override
  String membersRemoveBody(String email) {
    return '$email loses access to this organization.';
  }

  @override
  String get membersLeave => 'Leave';

  @override
  String get membersLeaveTitle => 'Leave the organization?';

  @override
  String membersLeaveBody(String org) {
    return 'You lose access to $org; getting back in takes a new invitation.';
  }

  @override
  String get membersForbidden => 'Your role does not allow managing members.';

  @override
  String get invitationsTitle => 'Invitations';

  @override
  String get invitationsEmpty => 'No pending invitations.';

  @override
  String get invitationsNew => 'New invitation';

  @override
  String get invitationsEmail => 'E-mail';

  @override
  String get invitationsSend => 'Send invitation';

  @override
  String get invitationsResend => 'Renew';

  @override
  String get invitationsRevoke => 'Revoke the invitation';

  @override
  String get invitationsExpired => 'expired';

  @override
  String invitationsExpires(String when) {
    return 'expires $when';
  }

  @override
  String invitationsSentTo(String email) {
    return 'An invitation e-mail went to $email.';
  }

  @override
  String invitationsNotSent(String email) {
    return 'The invitation for $email was created but no e-mail could be sent; pass the link on yourself.';
  }

  @override
  String get invitationsDone => 'Done';

  @override
  String get inviteAlreadyMember =>
      'You are already a member of this organization.';

  @override
  String get inviteConfirmLabel => 'Repeat password';

  @override
  String inviteDescription(String email, String role) {
    return '$email was invited with the role $role.';
  }

  @override
  String get inviteExistingUser =>
      'You already have an account. Enter your password to accept the invitation.';

  @override
  String get inviteInvalid =>
      'This invitation link is invalid, already used or expired.';

  @override
  String get inviteMismatch => 'The passwords do not match.';

  @override
  String get inviteNameLabel => 'Your name';

  @override
  String get inviteNewUser => 'Choose a password to create your account.';

  @override
  String get invitePasswordLabel => 'Password';

  @override
  String get inviteSubmit => 'Accept invitation';

  @override
  String inviteTitle(String org) {
    return 'Join $org';
  }

  @override
  String get inviteWrongPassword => 'Incorrect password.';

  @override
  String get mailLinkContinue => 'Continue';

  @override
  String get mailLinkHint =>
      'Paste the link of an invitation or of a confirmation e-mail. Copy it in your mail app by holding it down.';

  @override
  String get mailLinkLabel => 'Link or code';

  @override
  String get mailLinkNeedsServer =>
      'A code alone does not say which server it is from. Paste the whole link.';

  @override
  String get mailLinkOpen => 'I have a link from an e-mail';

  @override
  String mailLinkOtherServer(String server) {
    return 'This link is from $server. Sign out here first.';
  }

  @override
  String get mailLinkTitle => 'Link from an e-mail';

  @override
  String get mailLinkUnknown =>
      'This is not a link of an openlog invitation or confirmation.';

  @override
  String get verifyEmailInvalid =>
      'This confirmation link is invalid, already used or expired. Sign in and request a new one.';

  @override
  String get verifyEmailSuccess => 'Your e-mail address is confirmed.';

  @override
  String invitationsExpiredAt(String when) {
    return 'ended $when';
  }

  @override
  String invitationsBy(String email) {
    return 'by $email';
  }

  @override
  String invitationsSentAt(String when) {
    return 'e-mail sent $when';
  }

  @override
  String get invitationsNotMailed => 'no e-mail sent';

  @override
  String invitationsRevokeBody(String email) {
    return 'The link that $email got stops working.';
  }

  @override
  String get invitationsDescription =>
      'Invitations are not emailed yet: send the link to the person you invite. It expires after 7 days.';

  @override
  String get invitationsDescriptionEmail =>
      'The invited person gets an e-mail with a link to join. Links expire after 7 days; resend to renew.';

  @override
  String get invitationsLinkNote =>
      'Anyone with this link can join with the invited role until it expires. It is shown only once.';

  @override
  String get settingsLicenseKeys => 'License keys';

  @override
  String get settingsApiKeys => 'API keys';

  @override
  String get settingsBrowserKeys => 'Browser keys';

  @override
  String get keysName => 'Name';

  @override
  String get keysCreate => 'Create';

  @override
  String get keysSave => 'Save';

  @override
  String keysCreated(String name) {
    return '$name was created.';
  }

  @override
  String get keysShownOnce => 'This value is shown only once.';

  @override
  String get keysImported =>
      'The value was supplied from outside, so there is nothing to show.';

  @override
  String get keysRevoke => 'Revoke';

  @override
  String get keysRevoked => 'revoked';

  @override
  String keysRevokeTitle(String name) {
    return 'Revoke $name?';
  }

  @override
  String keysLastUsed(String when) {
    return 'last used $when';
  }

  @override
  String get keysNeverUsed => 'never used';

  @override
  String keysExpires(String when) {
    return 'expires $when';
  }

  @override
  String get keysExpired => 'expired';

  @override
  String keysCreatedBy(String email) {
    return 'created by $email';
  }

  @override
  String get keysForbidden => 'Your role does not allow managing these keys.';

  @override
  String get licenseKeysEmpty => 'No license keys.';

  @override
  String get licenseKeysNew => 'New license key';

  @override
  String get licenseKeysRevokeBody =>
      'Agents sending data with this key stop. The server may keep accepting it for a short while, until its auth cache expires.';

  @override
  String get licenseKeysUseOwn => 'Use my own key value';

  @override
  String get licenseKeysValue => 'Key value';

  @override
  String get licenseKeysValueHelp =>
      'Use this to keep an existing key from another backend; the value is stored only as a hash and can\'t be shown again.';

  @override
  String get licenseKeysValueChars =>
      'Use printable ASCII characters only — no spaces, quotes or backslashes.';

  @override
  String licenseKeysValueLength(String min, String max, String count) {
    return 'Must be $min–$max characters ($count now).';
  }

  @override
  String get licenseKeysCustom => 'custom';

  @override
  String get licenseKeysUsage =>
      'Send it as the openlog-license-key header (or Authorization: Bearer). It is shown only once.';

  @override
  String get apiKeysEmpty => 'No API keys.';

  @override
  String get apiKeysNew => 'New API key';

  @override
  String get apiKeysViewerOnly => 'Only admins can create a key that writes.';

  @override
  String get apiKeysRevokeBody =>
      'Scripts using this key stop working immediately.';

  @override
  String get apiKeysExpiry => 'Expires';

  @override
  String get apiKeysExpiryOptionsNever => 'Never';

  @override
  String get apiKeysExpiryOptionsD30 => 'In 30 days';

  @override
  String get apiKeysExpiryOptionsD90 => 'In 90 days';

  @override
  String get apiKeysExpiryOptionsD365 => 'In 1 year';

  @override
  String get apiKeysUsageRead =>
      'Send it as Authorization: Bearer <key>. It can only read data and is shown only once.';

  @override
  String get apiKeysUsageWriting =>
      'Send it as Authorization: Bearer <key>. It can read data and change configuration, and is shown only once.';

  @override
  String get apiKeysUsageFindings =>
      'Send it as Authorization: Bearer <key>. It can only send scanner results and read nothing, and is shown only once.';

  @override
  String get apiKeysUsageScanner =>
      'Set it as OPENLOG_SCANNER_API_KEY of openlog-scanner. It can only take the scan that is due and send its results, and is shown only once.';

  @override
  String get apiKeysUsageSecurityReader =>
      'Send it as Authorization: Bearer <key>, or set it as OPENLOG_MCP_API_KEY of openlog-mcp. It reads what a viewer reads and the security findings, changes nothing, and is shown only once.';

  @override
  String get apiKeysUsageBuilds =>
      'Send it as Authorization: Bearer <key> from your CI. It can only say what was built and read nothing, and is shown only once.';

  @override
  String get browserKeysEmpty => 'No browser keys.';

  @override
  String get browserKeysNew => 'New browser key';

  @override
  String get browserKeysService => 'Service name';

  @override
  String get browserKeysKindBrowser => 'Browser';

  @override
  String get browserKeysKindMobile => 'Mobile';

  @override
  String get browserKeysOriginsLabel => 'Allowed origins';

  @override
  String get browserKeysAppIds => 'Allowed app ids';

  @override
  String get browserKeysRevokeBody =>
      'Pages and apps sending data with this key stop.';

  @override
  String get browserKeysEnvironment => 'Environment';

  @override
  String get browserKeysRateLimit => 'Events/min';

  @override
  String browserKeysRateLimitHelp(String min, String max) {
    return 'Between $min and $max events per minute.';
  }

  @override
  String get browserKeysSampleRate => 'Sampling';

  @override
  String get browserKeysSampleRateHelp =>
      'A fraction above 0 and at most 1 (1 keeps every event).';

  @override
  String get browserKeysAnalyticsMode => 'Analytics';

  @override
  String get browserKeysAnalyticsModesOff => 'Off';

  @override
  String get browserKeysAnalyticsModesSessions => 'Sessions';

  @override
  String get browserKeysAnalyticsModesVisitors => 'Visitors';

  @override
  String get browserKeysAnalyticsModeHelp =>
      'Visitors keeps a persistent id on each device for DAU, MAU and retention, which may need your visitors\' consent.';

  @override
  String get browserKeysKindHelp =>
      'A browser key is scoped by origins, which the browser sets and a page cannot forge. A mobile app has no origin, so it declares its own application id instead — a weaker check, because anything can claim any id.';

  @override
  String get browserKeysOriginsHelp =>
      'Exact origins or subdomain wildcards, separated by commas. An empty list is refused: a blank field must not be the unsafe setting.';

  @override
  String get browserKeysAppIdsHelp =>
      'Android package names and iOS bundle identifiers, separated by commas. This narrows casual reuse of a copied key; it does not stop a program from claiming your app id.';

  @override
  String get browserKeysEditTitle => 'Change key';

  @override
  String get browserKeysEditDescription =>
      'Origins, sampling and the rate limit take effect on the next cache refresh, without touching the site.';

  @override
  String get browserKeysEdit => 'Edit';

  @override
  String get browserKeysUsage =>
      'Give this value to the SDK in the page or app. A lost key is replaced, not looked up.';

  @override
  String get settingsSourceMaps => 'Source maps';

  @override
  String get settingsAuditLog => 'Audit log';

  @override
  String get sourceMapsDescription =>
      'A source map turns a minified browser stack back into your own files, so an error reads at greet (src/app.ts:5:3) instead of at n (main.3f2a1b9c.js:1:842). Maps are matched by file name, so each deploy uploads the maps of its new bundles.';

  @override
  String get sourceMapsApplication => 'Application';

  @override
  String get sourceMapsUpload => 'Upload';

  @override
  String get sourceMapsHint =>
      'Pick the .map file your build produced; it is stored under the script it belongs to.';

  @override
  String sourceMapsWillStoreAs(String script) {
    return 'Stored for $script';
  }

  @override
  String sourceMapsTooLarge(String size) {
    return 'The file is larger than $size.';
  }

  @override
  String get sourceMapsEmptyHint =>
      'Browser stacks stay minified until the maps of their bundles are uploaded here.';

  @override
  String get sourceMapsNote =>
      'Uploading a script again replaces the map held for it. Maps are never served back; they are read only to un-minify a stack.';

  @override
  String get sourceMapsNoFile => 'No file picked';

  @override
  String get sourceMapsPick => 'Pick a file';

  @override
  String sourceMapsBy(String who) {
    return 'by $who';
  }

  @override
  String get sourceMapsEmpty => 'No source maps stored.';

  @override
  String sourceMapsSize(String kb) {
    return '$kb KB';
  }

  @override
  String get sourceMapsDeleteBody =>
      'Browser stacks of the build this file belongs to stop being un-minified.';

  @override
  String get auditActor => 'Who';

  @override
  String get auditAction => 'Action';

  @override
  String get auditActionHint => 'A prefix: member. or member.remove';

  @override
  String get auditEmpty => 'No entries with this filter.';

  @override
  String get auditMore => 'Older';

  @override
  String get auditEnd => 'End of the log.';

  @override
  String get auditUnknownActor => 'unknown';

  @override
  String get auditWithKey => 'with an API key';

  @override
  String get auditForbidden =>
      'Your role does not allow reading the audit log.';

  @override
  String get settingsOrganization => 'Organization';

  @override
  String get orgName => 'Name';

  @override
  String get orgRename => 'Rename';

  @override
  String get orgCreated => 'Created';

  @override
  String get orgTenantId => 'Tenant id';

  @override
  String get orgId => 'Organization id';

  @override
  String get orgLanguage => 'Organization language';

  @override
  String get orgLanguageHint =>
      'For people who have not chosen one: their e-mails, and this app on their phones.';

  @override
  String get orgLanguageNone => 'Not chosen';

  @override
  String get orgForbidden =>
      'Your role does not allow changing the organization.';

  @override
  String get settingsSampling => 'APM sampling';

  @override
  String get settingsUsage => 'Usage and plan';

  @override
  String get usagePeriod => 'Period';

  @override
  String get usageCurrent => 'This period';

  @override
  String get usagePrevious => 'Previous period';

  @override
  String get usageSaas => 'SaaS';

  @override
  String get usageSelfHosted => 'Self-hosted';

  @override
  String get usagePlanDefault =>
      'No plan assigned; the catalog default applies.';

  @override
  String get usageBlocked => 'Ingest is blocked: the plan limit was exceeded.';

  @override
  String get usageIngest => 'Ingest';

  @override
  String get usageHosts => 'Hosts';

  @override
  String get usageUsers => 'Users';

  @override
  String get usageContainers => 'Containers';

  @override
  String get usageServices => 'Services';

  @override
  String get usageQueries => 'Queries';

  @override
  String get usageStored => 'Stored (compressed)';

  @override
  String get usageUnlimited => 'Unlimited';

  @override
  String usageProjected(String value) {
    return 'Projected at period end: $value';
  }

  @override
  String usageProjectedPercent(String value, int percent) {
    return 'Projected at period end: $value ($percent% of the limit)';
  }

  @override
  String get usageBySignal => 'By signal';

  @override
  String get usageRetention => 'Retention';

  @override
  String usageDays(int count) {
    return '$count days';
  }

  @override
  String get usageForbidden => 'Your role does not allow seeing usage.';

  @override
  String get settingsStorage => 'Storage';

  @override
  String get storageNotMeasured => 'The disks have not been measured yet.';

  @override
  String storageLevels(int warn, int high) {
    return 'Warning at $warn%, high at $high%.';
  }

  @override
  String storageFree(String free, String total) {
    return '$free free of $total';
  }

  @override
  String get installationHeartbeatOff =>
      'No heartbeat is set up: nobody is told when openlog itself stops.';

  @override
  String get installationBackupOff => 'Daily backups are off.';

  @override
  String get installationOnWeb => 'These settings are changed on the web.';

  @override
  String srvFixed(String name) {
    return 'Set by $name on the server, which wins over the app. Remove it there to change the value here.';
  }

  @override
  String get srvSaved =>
      'Saved. It applies within a minute, without a restart.';

  @override
  String get srvSave => 'Save';

  @override
  String get srvRemove => 'Remove';

  @override
  String get srvNoSecretsKey =>
      'OPENLOG_SECRETS_KEY is not set on the server, so secrets cannot be stored.';

  @override
  String get srvHeartbeatTitle => 'Heartbeat';

  @override
  String get srvHeartbeatDescription =>
      'While openlog works and stores data, it requests an address of an outside service every minute. When the requests stop, that service tells you. openlog cannot tell you itself that it is down.';

  @override
  String get srvHeartbeatOn => 'Sent';

  @override
  String get srvHeartbeatOff => 'Not set up';

  @override
  String get srvHeartbeatFailing => 'Not sent';

  @override
  String get srvHeartbeatLast => 'Last answer:';

  @override
  String srvHeartbeatProblem(String reason) {
    return 'No request is made, because openlog does not work: $reason';
  }

  @override
  String get srvHeartbeatUrl => 'Address';

  @override
  String get srvHeartbeatUrlHelp =>
      'Create a check with a period of 1 minute at healthchecks.io or a similar service and paste its ping address. It is stored encrypted and not shown again.';

  @override
  String get srvHeartbeatUrlReplace =>
      'An address is set and is not shown again. Enter another one to replace it.';

  @override
  String get srvHeartbeatTest => 'Test now';

  @override
  String get srvHeartbeatTestOk => 'The service answered.';

  @override
  String get srvHeartbeatTestHeldBack =>
      'The regular requests are held back at the moment, because openlog does not work.';

  @override
  String get srvSignupTitle => 'Sign-up';

  @override
  String get srvSignupDescription =>
      'Whether anybody who reaches this server can create an account and an organization.';

  @override
  String get srvSignupOpen => 'Open to everybody';

  @override
  String get srvSignupClosed => 'Closed';

  @override
  String get srvSignupClose => 'Close sign-up';

  @override
  String get srvSignupReopen => 'Open sign-up again';

  @override
  String get srvSignupConfirmTitle => 'Open sign-up to everybody?';

  @override
  String get srvSignupConfirmBody =>
      'Anybody who can reach this server will be able to create an account and an organization of their own.';

  @override
  String get srvSignupConfirm => 'Open sign-up';

  @override
  String get srvSignupNote =>
      'Closing does not touch existing accounts and organizations. Invitations and single sign-on into an existing organization keep working, and who has signed up already can still confirm the e-mail address.';

  @override
  String get srvSignupNotAllowed =>
      'This server does not run with OPENLOG_SIGNUP_ENABLED=true. Sign-up can be opened there only, because that setting also decides who may manage the server and which networks checks may reach.';

  @override
  String get srvNoticesTitle => 'Who is told about problems of openlog';

  @override
  String get srvNoticesDescription =>
      'A disk that fills, data that cannot be stored, a backup that is too old: openlog sends one message when it begins and one when it is over. In an installation with several organizations, only one of them is told.';

  @override
  String get srvNoticesHere => 'This organization is told.';

  @override
  String srvNoticesElsewhere(String name) {
    return 'The organization $name is told.';
  }

  @override
  String get srvNoticesNobody =>
      'Nobody is told. Save this form to tell this organization.';

  @override
  String get srvNoticesChannels => 'Channels';

  @override
  String get srvNoticesNone =>
      'With no channel selected, the routing rules decide, and without a matching rule every channel gets the message. PagerDuty and Opsgenie then get only critical ones.';

  @override
  String get srvNoticesNoChannels =>
      'This organization has no notification channel yet. Add one under Alerts, Channels.';

  @override
  String get srvNoticesDisabled => 'Disabled';

  @override
  String get srvNoticesTakeOver => 'Tell this organization instead';

  @override
  String get srvNoticesLevels =>
      'From which percentage a disk is reported is set under Storage.';

  @override
  String get srvBackupTitle => 'Backups';

  @override
  String get srvBackupDescription =>
      'A daily copy of the PostgreSQL database: users, organizations, keys, rules and dashboards.';

  @override
  String get srvBackupLast => 'Last good backup';

  @override
  String get srvBackupLastCopy => 'Last copy to S3';

  @override
  String get srvBackupOld => 'The last good backup is too old.';

  @override
  String get srvBackupUnavailable =>
      'openlog-updater makes the backups, and none is running here. On Kubernetes, back PostgreSQL up with its operator or your provider.';

  @override
  String get srvBackupEnabled => 'Back up every day';

  @override
  String get srvBackupAt => 'Time (UTC)';

  @override
  String get srvBackupKeep => 'Keep for (days)';

  @override
  String get srvBackupCopy => 'Copy each backup to S3-compatible storage';

  @override
  String srvBackupCopyTo(String url) {
    return 'Each backup is copied to $url.';
  }

  @override
  String get srvBackupS3Url => 'Bucket address';

  @override
  String get srvBackupS3UrlHelp =>
      'With a prefix, ending with /. openlog does not delete there: set an expiry rule on the bucket.';

  @override
  String get srvBackupS3Region => 'Region';

  @override
  String get srvBackupS3Key => 'Access key';

  @override
  String get srvBackupS3KeyHelp => 'Empty: the server\'s own AWS role.';

  @override
  String get srvBackupS3Secret => 'Secret key';

  @override
  String get srvBackupS3SecretNeeded =>
      'Stored encrypted and not shown again. It is needed again when the address or the access key changes.';

  @override
  String get srvBackupS3SecretKept =>
      'A secret key is stored. Leave empty to keep it.';

  @override
  String get srvBackupLastTest => 'Last restore test';

  @override
  String srvBackupTestResult(String tables, String rows, String seconds) {
    return '$tables tables, $rows rows, $seconds s';
  }

  @override
  String get srvBackupLastLogs => 'Last copy of the security logs';

  @override
  String get srvBackupTest => 'Restore the newest backup once a week as a test';

  @override
  String get srvBackupTestHelp =>
      'Into a database that is thrown away afterwards, away from the running one. It needs some free disk space for a few minutes, and half a processor.';

  @override
  String get srvBackupTestNow => 'Test a restore now';

  @override
  String get srvBackupLogs => 'Also copy the security logs, every 15 minutes';

  @override
  String get srvBackupLogsHelp =>
      'Sign-ins, sudo, accounts, cron, the events of the sensor, findings and the audit log. If the server is destroyed, these show what happened before.';

  @override
  String get srvBackupNotIn => 'What is not in a backup';

  @override
  String get srvBackupNotInTelemetry =>
      'Logs, metrics, traces and the events of the sensor. If the server is lost, they are lost, except what the copy of the security logs holds.';

  @override
  String get srvBackupEnvNotIn =>
      'The file .env, because the backups are not encrypted. Without OPENLOG_SECRETS_KEY from .env stored passwords cannot be read: keep a copy in a password manager.';

  @override
  String get srvBackupNotInFiles =>
      'Files you put on the server yourself, such as certificates.';

  @override
  String get srvBackupEncryptionTitle => 'Encryption';

  @override
  String get srvBackupEncryptionOn => 'Encrypted';

  @override
  String get srvBackupEncryptionOff => 'Not encrypted';

  @override
  String get srvBackupEncryptionDescription =>
      'Backups are encrypted with a public key. Only the private key opens them, and you keep it outside the server. Without it nobody can restore a backup, you included.';

  @override
  String get srvBackupEncryptionFromNext =>
      'The next backup will be encrypted. Earlier ones stay as they are until their time is over.';

  @override
  String get srvBackupEncryptionMake => 'Make a key';

  @override
  String get srvBackupEncryptionMakeAnother => 'Add another key';

  @override
  String get srvBackupEncryptionOwn => 'Use my own public key';

  @override
  String get srvBackupEncryptionOwnLabel => 'Public key (age)';

  @override
  String get srvBackupEncryptionOwnHelp =>
      'Begins with age1. Made with age-keygen, for example. Never enter the private key here.';

  @override
  String get srvBackupEncryptionKeep =>
      'Put this into a password manager now. It is shown once and not stored on the server.';

  @override
  String get srvBackupEncryptionPaste =>
      'Enter the private key from where you put it';

  @override
  String get srvBackupEncryptionPasteHelp =>
      'This shows that you have it. It is compared on this phone and not sent.';

  @override
  String get srvBackupEncryptionDifferent =>
      'This is not the private key above.';

  @override
  String get srvBackupEncryptionUse => 'Encrypt the backups with this key';

  @override
  String get srvBackupEncryptionRemoveOne =>
      'Backups from now on cannot be opened with this key. Remove it?';

  @override
  String get srvBackupEncryptionRemoveLast =>
      'This is the last key: backups will not be encrypted any more, and .env will not be in them. Remove it?';

  @override
  String get srvBackupEncryptionRemoveConfirm => 'Remove the key';

  @override
  String get srvBackupRun => 'Back up now';

  @override
  String get srvBackupRunning => 'Backing up…';

  @override
  String get srvBackupRequestDone => 'Backup written:';

  @override
  String get srvBackupRequestFailed => 'The backup failed:';

  @override
  String get srvUpdaterTitle => 'Update schedule';

  @override
  String get srvUpdaterDescription =>
      'When openlog-updater looks for new versions, and when it may install them.';

  @override
  String get srvUpdaterNone =>
      'No openlog-updater runs that reads these settings.';

  @override
  String get srvUpdaterInterval => 'Check every';

  @override
  String get srvUpdaterIntervalHelp =>
      'From 5m to 168h. Empty: every hour. On Kubernetes the schedule of the CronJob decides.';

  @override
  String get srvUpdaterWindow => 'Maintenance window (UTC)';

  @override
  String get srvUpdaterWindowHelp =>
      'For example sat,sun 02:00-05:00; mon-fri 03:00-04:00. Empty: any time.';

  @override
  String get srvTab => 'Server';

  @override
  String get srvChange => 'Change';

  @override
  String get srvForbidden =>
      'Only who may update the server sees its settings.';

  @override
  String get srvKeyPickFile => 'Pick the saved file';

  @override
  String get srvKeySaveFile => 'Save as a file';

  @override
  String get srvKeyFromFile => 'The file holds the key.';

  @override
  String get srvKeyLeave =>
      'The new key is not in use yet. If you leave, it is gone.';

  @override
  String get srvNever => 'never';

  @override
  String get srvKeepInvalid => 'A whole number from 1 to 365.';

  @override
  String get fieldRequired => 'Required.';

  @override
  String get fileSaved => 'Saved.';

  @override
  String get fileNotSaved => 'The file could not be saved on this phone.';

  @override
  String get storageBroken => 'The disk cannot be read.';

  @override
  String get storageForbidden => 'Your role does not allow seeing disk status.';

  @override
  String get settingsSso => 'SSO';

  @override
  String get ssoUnavailable =>
      'SSO cannot be used: the server\'s public URL (OPENLOG_PUBLIC_URL) is not set.';

  @override
  String get ssoConnections => 'Connections';

  @override
  String get ssoNoConnections => 'No SSO connections.';

  @override
  String get ssoDomains => 'Domains';

  @override
  String get ssoRoleMappings => 'Group mappings';

  @override
  String get ssoForbidden =>
      'Your role does not allow seeing the SSO settings.';

  @override
  String get ssoConnectionAcsUrl => 'Assertion consumer service (ACS) URL';

  @override
  String get ssoConnectionAllowExternalInvitations =>
      'Allow invitations to other organizations with a password';

  @override
  String get ssoConnectionAllowExternalInvitationsHint =>
      'Members whose domain signs in through this connection may accept invitations of other organizations with a password.';

  @override
  String get ssoConnectionAllowIdpInitiated => 'Allow IdP-initiated sign-in';

  @override
  String get ssoConnectionAllowIdpInitiatedHint =>
      'Sign-ins started from the identity provider\'s app launcher cannot be bound to the browser; leave this off unless you need it.';

  @override
  String get ssoConnectionAllowUnsignedMetadata => 'Allow unsigned metadata';

  @override
  String get ssoConnectionAllowUnsignedMetadataHint =>
      'Only for identity providers that do not sign their metadata. New signing certificates or endpoints then wait for your confirmation.';

  @override
  String ssoConnectionAttributeDefault(String value) {
    return 'Default: $value';
  }

  @override
  String get ssoConnectionBack => 'Back';

  @override
  String get ssoConnectionBackchannelLogoutUri => 'Back-channel logout URI';

  @override
  String get ssoConnectionCertificate => 'Service provider certificate';

  @override
  String get ssoConnectionCheckFailed => 'Failed';

  @override
  String get ssoConnectionCheckOk => 'OK';

  @override
  String get ssoConnectionClientId => 'Client ID';

  @override
  String get ssoConnectionClientSecret => 'Client secret';

  @override
  String get ssoConnectionClientSecretKeep =>
      'A secret is stored. Leave empty to keep it.';

  @override
  String get ssoConnectionClientSecretRemove =>
      'Remove the stored secret (public client with PKCE)';

  @override
  String get ssoConnectionDefaultRole => 'Default role';

  @override
  String get ssoConnectionDefaultRoleHint =>
      'Role of new members when no group mapping matches.';

  @override
  String get ssoConnectionDelete => 'Delete connection';

  @override
  String get ssoConnectionDeleteBody =>
      'Sessions that came from this connection end at once. Its settings cannot be brought back.';

  @override
  String get ssoConnectionDescription =>
      'Connect an OIDC or SAML 2.0 identity provider (Okta, Microsoft Entra ID, Google Workspace, Keycloak …).';

  @override
  String ssoConnectionEditTitle(String name) {
    return 'Edit connection: $name';
  }

  @override
  String get ssoConnectionEmailAttribute => 'E-mail attribute';

  @override
  String get ssoConnectionEnabled => 'Enable sign-in with this connection';

  @override
  String get ssoConnectionEntityId => 'Entity ID (audience)';

  @override
  String get ssoConnectionFrontchannelLogoutUri => 'Front-channel logout URI';

  @override
  String get ssoConnectionGroupsAttribute => 'Groups attribute';

  @override
  String get ssoConnectionIdpCert => 'IdP signing certificate (SHA-256)';

  @override
  String ssoConnectionIdpCertExpires(String date) {
    return 'Certificate valid until $date';
  }

  @override
  String get ssoConnectionIdpEntityId => 'IdP entity ID';

  @override
  String get ssoConnectionIdpNoSlo =>
      'The IdP metadata has no single logout service: signing out everywhere ends only the openlog sessions.';

  @override
  String get ssoConnectionIdpSloUrl => 'IdP single logout URL';

  @override
  String get ssoConnectionIdpSsoUrl => 'IdP sign-in URL';

  @override
  String get ssoConnectionIssuer => 'Issuer URL';

  @override
  String get ssoConnectionIssuerHint =>
      'e.g. https://acme.okta.com or https://login.microsoftonline.com/<tenant>/v2.0';

  @override
  String get ssoConnectionJit =>
      'Create members on first sign-in (just-in-time provisioning)';

  @override
  String get ssoConnectionLastTest => 'Last test sign-in';

  @override
  String get ssoConnectionLastTestFailed => 'Failed';

  @override
  String get ssoConnectionLastTestOk => 'Succeeded';

  @override
  String get ssoConnectionLastTestOutdated =>
      'The settings changed since this test.';

  @override
  String get ssoConnectionLogoutRedirects => 'Logout redirect paths';

  @override
  String get ssoConnectionLogoutRedirectsHint =>
      'One relative path per line, e.g. /goodbye. After signing out everywhere the identity provider may return to these pages; /login is always allowed.';

  @override
  String get ssoConnectionLogoutUrisHint =>
      'Register one of these at the identity provider (with session required) so that signing out there also ends the openlog sessions.';

  @override
  String get ssoConnectionLogoutUrisSaveFirst =>
      'The back-channel and front-channel logout URIs are shown after the connection is saved.';

  @override
  String get ssoConnectionMaxAge1h => '1 hour';

  @override
  String get ssoConnectionMaxAge24h => '24 hours';

  @override
  String get ssoConnectionMaxAge7d => '7 days';

  @override
  String get ssoConnectionMaxAge8h => '8 hours';

  @override
  String get ssoConnectionMaxAgeNone => 'Server default';

  @override
  String get ssoConnectionMetadataHint =>
      'Enter the metadata URL or paste the metadata XML.';

  @override
  String get ssoConnectionMetadataSigningCert =>
      'Metadata signing certificate (PEM)';

  @override
  String get ssoConnectionMetadataSigningCertHint =>
      'The certificate the metadata from the URL must be signed with. Leave empty to keep the pinned certificate; signed metadata pins its signer when first saved.';

  @override
  String get ssoConnectionMetadataSigningPinned =>
      'Pinned metadata signing certificate (SHA-256)';

  @override
  String get ssoConnectionMetadataStored =>
      'IdP metadata is stored; leave both empty to keep it.';

  @override
  String get ssoConnectionMetadataUrl => 'Service provider metadata URL';

  @override
  String get ssoConnectionMetadataUrlLabel => 'IdP metadata URL';

  @override
  String get ssoConnectionMetadataXml => 'IdP metadata XML';

  @override
  String get ssoConnectionName => 'Display name';

  @override
  String get ssoConnectionNameAttribute => 'Name attribute';

  @override
  String get ssoConnectionNewTitle => 'New connection';

  @override
  String get ssoConnectionNext => 'Next';

  @override
  String get ssoConnectionOidc => 'OpenID Connect';

  @override
  String get ssoConnectionOidcHelp =>
      'Authorization code flow with PKCE. Recommended when your provider supports it.';

  @override
  String get ssoConnectionPendingChanged =>
      'The unsigned metadata now lists other signing certificates or endpoints. Verify them with your identity provider before confirming.';

  @override
  String get ssoConnectionPendingConfirm => 'Confirm change';

  @override
  String get ssoConnectionPendingConfirmed =>
      'The metadata change was applied.';

  @override
  String get ssoConnectionPendingSigner => 'New metadata signing certificate';

  @override
  String get ssoConnectionPendingSignerChanged =>
      'The metadata is signed by a certificate that is not pinned. Verify its fingerprint with your identity provider before confirming.';

  @override
  String get ssoConnectionPendingTitle =>
      'An IdP metadata change awaits confirmation';

  @override
  String get ssoConnectionPostLogoutRedirectUri => 'Post-logout redirect URI';

  @override
  String get ssoConnectionRedirectUri => 'Redirect URI';

  @override
  String get ssoConnectionRelayStates => 'Allowed start pages (RelayState)';

  @override
  String get ssoConnectionRelayStatesHint =>
      'One relative path per line, e.g. /hosts';

  @override
  String get ssoConnectionRequireEmailVerified =>
      'Require email_verified=true from the provider';

  @override
  String get ssoConnectionSaml => 'SAML 2.0';

  @override
  String get ssoConnectionSamlHelp =>
      'Signed assertions: HTTP-Redirect request, HTTP-POST response.';

  @override
  String get ssoConnectionSamlSaveFirst =>
      'The SAML service provider values are generated when the connection is saved for the first time.';

  @override
  String get ssoConnectionSave => 'Save connection';

  @override
  String get ssoConnectionSaved => 'Connection saved.';

  @override
  String get ssoConnectionScopes => 'Additional scopes';

  @override
  String get ssoConnectionScopesHint => 'Space-separated, e.g. groups';

  @override
  String get ssoConnectionSessionMaxAge => 'Maximum session length';

  @override
  String get ssoConnectionSessionMaxAgeHint =>
      'After this time users sign in at the identity provider again.';

  @override
  String get ssoConnectionSignRequests => 'Sign authentication requests';

  @override
  String get ssoConnectionSloSoapUrl => 'SOAP single logout URL (back-channel)';

  @override
  String get ssoConnectionSloUrl => 'Single logout URL';

  @override
  String get ssoConnectionSpIntro =>
      'Register openlog at your identity provider with these values.';

  @override
  String get ssoConnectionStepIdentityProvider => 'Identity provider';

  @override
  String get ssoConnectionStepProtocol => 'Protocol';

  @override
  String get ssoConnectionStepServiceProvider => 'Service provider';

  @override
  String get ssoConnectionStepUsers => 'Users and roles';

  @override
  String get ssoConnectionStepsLabel => 'Setup steps';

  @override
  String get ssoConnectionTestChecks => 'Check configuration';

  @override
  String get ssoConnectionTestSignIn => 'Test sign-in';

  @override
  String get ssoConnectionTestSignInHint =>
      'Signs you in at the identity provider without creating a session or member. Enforcement needs a successful test of the current settings.';

  @override
  String get ssoConnectionTestTitle => 'Test the connection';

  @override
  String ssoConnectionTestedAs(String email, String role) {
    return 'Signed in as $email with the role $role.';
  }

  @override
  String ssoConnectionTestedGroups(String groups) {
    return 'Groups: $groups';
  }

  @override
  String get ssoConnectionTestedNoGroups => 'The provider sent no groups.';

  @override
  String get ssoConnectionsAdd => 'Add connection';

  @override
  String get ssoConnectionsDefault => 'Default';

  @override
  String get ssoConnectionsDescription =>
      'Each verified domain signs in through one connection. Domains without an assignment use the default connection.';

  @override
  String get ssoConnectionsDisable => 'Disable';

  @override
  String get ssoConnectionsDisabled => 'Disabled';

  @override
  String get ssoConnectionsEdit => 'Edit';

  @override
  String get ssoConnectionsEnable => 'Enable';

  @override
  String get ssoConnectionsEnabled => 'Enabled';

  @override
  String get ssoConnectionsEnforced => 'Enforced';

  @override
  String get ssoConnectionsHealthError => 'Error';

  @override
  String get ssoConnectionsHealthOk => 'Healthy';

  @override
  String get ssoConnectionsHealthUnknown => 'Not checked yet';

  @override
  String get ssoConnectionsHealthWarning => 'Warning';

  @override
  String get ssoConnectionsLastChecked => 'Last checked';

  @override
  String get ssoConnectionsRefresh => 'Refresh now';

  @override
  String get ssoConnectionsTitle => 'Connections';

  @override
  String get ssoDomainsAdd => 'Add domain';

  @override
  String get ssoDomainsCheckDns => 'Check DNS';

  @override
  String get ssoDomainsConnection => 'Connection';

  @override
  String get ssoDomainsDefaultConnection => 'Default connection';

  @override
  String get ssoDomainsDescription =>
      'Claim your organization\'s e-mail domains. Only addresses in a verified domain can sign in with SSO or be provisioned by SCIM.';

  @override
  String get ssoDomainsDnsHint => 'Create this DNS TXT record, then check DNS.';

  @override
  String ssoDomainsEmailSent(String address) {
    return 'Verification e-mail sent to $address.';
  }

  @override
  String get ssoDomainsEmailTo => 'Or send a link to';

  @override
  String get ssoDomainsEmpty => 'No domains claimed yet.';

  @override
  String get ssoDomainsLabel => 'Domain';

  @override
  String get ssoDomainsPending => 'Not verified';

  @override
  String get ssoDomainsPlaceholder => 'example.com';

  @override
  String get ssoDomainsRecordName => 'Record name';

  @override
  String get ssoDomainsRecordValue => 'Record value';

  @override
  String get ssoDomainsRemove => 'Remove';

  @override
  String get ssoDomainsRemoveBody =>
      'People of this domain can then no longer sign in with single sign-on.';

  @override
  String get ssoDomainsSendEmail => 'Send e-mail';

  @override
  String get ssoDomainsTitle => 'Verified domains';

  @override
  String get ssoDomainsVerified => 'Verified';

  @override
  String get ssoDomainsViaDns => 'via DNS TXT record';

  @override
  String get ssoDomainsViaEmail => 'via e-mail';

  @override
  String get ssoEmailRequired => 'Enter your work e-mail address.';

  @override
  String get ssoEnforcementActive => 'Single sign-on is enforced.';

  @override
  String get ssoEnforcementBreakGlass => 'Break-glass owners';

  @override
  String get ssoEnforcementBreakGlassHint =>
      'These owners can still sign in with a password when the identity provider is unavailable.';

  @override
  String get ssoEnforcementConfirm =>
      'Password sessions of affected members lose access immediately.';

  @override
  String get ssoEnforcementConfirmButton => 'Enforce now';

  @override
  String get ssoEnforcementConnection => 'Connection';

  @override
  String get ssoEnforcementDescription =>
      'Enforcement applies to members whose verified e-mail domain signs in through this connection: they must sign in with SSO. The break-glass owners you select can still use their password.';

  @override
  String get ssoEnforcementDisable => 'Stop enforcing';

  @override
  String get ssoEnforcementEnforce => 'Enforce SSO';

  @override
  String get ssoEnforcementInactive => 'Single sign-on is optional.';

  @override
  String get ssoEnforcementOwnerOnly => 'Only owners can change enforcement.';

  @override
  String get ssoEnforcementPrerequisites => 'Before enforcing';

  @override
  String get ssoEnforcementReqBreakGlass =>
      'At least one break-glass owner is selected';

  @override
  String get ssoEnforcementReqDomain =>
      'At least one verified domain signs in through this connection';

  @override
  String get ssoEnforcementReqEnabled => 'The connection is enabled';

  @override
  String get ssoEnforcementReqTested =>
      'A test sign-in of the current settings succeeded';

  @override
  String get ssoEnforcementSaveBreakGlass => 'Save break-glass owners';

  @override
  String get ssoEnforcementTitle => 'Enforce single sign-on';

  @override
  String get ssoEnforcementYou => '(you)';

  @override
  String get ssoLoginBack => 'Sign in with password';

  @override
  String get ssoLoginButton => 'Continue with SSO';

  @override
  String get ssoLoginContinue => 'Continue';

  @override
  String get ssoLoginDescription =>
      'Enter your work e-mail address. You continue at your organization\'s identity provider.';

  @override
  String get ssoLoginEmailLabel => 'Work e-mail';

  @override
  String get ssoLoginErrorsAccountDisabled => 'This account is disabled.';

  @override
  String get ssoLoginErrorsDeprovisioned =>
      'Your access was removed by your organization\'s provisioning.';

  @override
  String get ssoLoginErrorsDisabled =>
      'Single sign-on is not enabled for your organization.';

  @override
  String get ssoLoginErrorsDomainNotVerified =>
      'Your e-mail domain is not verified for this organization.';

  @override
  String get ssoLoginErrorsEmailMissing =>
      'Your identity provider did not send an e-mail address. Contact your administrator.';

  @override
  String get ssoLoginErrorsEmailNotVerified =>
      'Your identity provider has not verified your e-mail address.';

  @override
  String get ssoLoginErrorsExpired =>
      'The sign-in expired or was started in another browser. Please try again.';

  @override
  String get ssoLoginErrorsIdpError =>
      'Your identity provider did not complete the sign-in.';

  @override
  String get ssoLoginErrorsInvalidRequest =>
      'The sign-in request was invalid. Please try again.';

  @override
  String get ssoLoginErrorsInvalidResponse =>
      'The response of your identity provider could not be verified. Contact your administrator.';

  @override
  String get ssoLoginErrorsNotMember =>
      'You do not have access to this organization. Ask an administrator to add you.';

  @override
  String get ssoLoginErrorsReplay =>
      'This sign-in response was already used. Please sign in again.';

  @override
  String get ssoLoginErrorsUnavailable =>
      'Single sign-on is temporarily unavailable. Try again later.';

  @override
  String get ssoLoginErrorsUserLimit =>
      'Your organization has reached the user limit of its plan. Ask an owner to upgrade the plan or contact support.';

  @override
  String get ssoLoginInBrowser =>
      'Continue in the browser that has opened, then come back here.';

  @override
  String ssoLoginInviteClaimed(String org, String email) {
    return '$org uses single sign-on for $email.';
  }

  @override
  String get ssoLoginInviteOtherOrg =>
      'Your organization requires single sign-on; ask the inviting organization to invite another address.';

  @override
  String get ssoLoginInviteSameOrg =>
      'Sign in with single sign-on to accept the invitation.';

  @override
  String get ssoLoginLogoutOk =>
      'You are signed out of openlog and your identity provider.';

  @override
  String get ssoLoginLogoutPartial =>
      'You are signed out of openlog, but the identity provider did not confirm the sign-out. Close the browser to end the IdP session.';

  @override
  String get ssoLoginNoBrowser =>
      'The phone could not open a browser for the sign-in.';

  @override
  String get ssoLoginNotConfigured =>
      'Single sign-on is not set up for this e-mail domain. Sign in with your password.';

  @override
  String get ssoLoginOlderServer =>
      'This server cannot sign the app in with single sign-on yet. Update the server, or use the web console.';

  @override
  String get ssoLoginRedirecting => 'Redirecting…';

  @override
  String get ssoLoginRequired => 'Your organization requires single sign-on.';

  @override
  String get ssoLoginTitle => 'Sign in with single sign-on';

  @override
  String get ssoMappingsAdd => 'Add mapping';

  @override
  String get ssoMappingsDescription =>
      'Map identity provider groups (OIDC claim, SAML attribute or SCIM group name) to roles. The highest matching role wins; owners are never changed.';

  @override
  String get ssoMappingsEmpty =>
      'No mappings: members keep the role they got when they joined.';

  @override
  String get ssoMappingsFallbackHint =>
      'A connection without its own mappings uses the organization-wide mappings.';

  @override
  String get ssoMappingsGroup => 'Group';

  @override
  String get ssoMappingsOrgWide => 'Organization-wide';

  @override
  String get ssoMappingsRemove => 'Remove mapping';

  @override
  String get ssoMappingsRole => 'Role';

  @override
  String get ssoMappingsSave => 'Save mappings';

  @override
  String get ssoMappingsSaved => 'Mappings saved.';

  @override
  String get ssoMappingsScope => 'Applies to';

  @override
  String get ssoMappingsTitle => 'Role mappings';

  @override
  String get ssoScimBaseUrl => 'SCIM base URL';

  @override
  String get ssoScimCreate => 'Create SCIM token';

  @override
  String get ssoScimDescription =>
      'Let your identity provider create, update and deactivate members. Deactivated members lose access immediately.';

  @override
  String get ssoScimDisabled =>
      'SCIM is disabled on this server (OPENLOG_SCIM_ENABLED).';

  @override
  String get ssoScimEmpty => 'No SCIM tokens.';

  @override
  String get ssoScimRevokeBody =>
      'The identity provider can no longer create, change or deactivate members with it.';

  @override
  String get ssoScimTitle => 'SCIM provisioning';

  @override
  String get ssoScimTokenCreated => 'SCIM token';

  @override
  String get ssoScimTokenName => 'Token name';

  @override
  String get ssoScimTokenPlaceholder => 'e.g. Okta provisioning';

  @override
  String get ssoSecretsUnencrypted =>
      'Neither OPENLOG_SSO_SECRET_KEY nor OPENLOG_KEY_HASH_SECRET is set: client secrets and SAML keys are stored unencrypted.';

  @override
  String get ssoVerifyDomainInvalid =>
      'The verification link is invalid or expired.';

  @override
  String ssoVerifyDomainSuccess(String domain) {
    return 'The domain $domain is verified.';
  }

  @override
  String get privacySsoReauth =>
      'This account has no password; the server wants a recent single sign-on instead.';

  @override
  String get privacyDelete => 'Delete';

  @override
  String privacyUnverified(String email) {
    return '$email is not verified.';
  }

  @override
  String get privacyResend => 'Send the verification e-mail again';

  @override
  String get privacyVerificationSent => 'The verification e-mail went out.';

  @override
  String get exportsExportTitle => 'Data export';

  @override
  String get exportsExportDescription =>
      'Download the organization\'s data: members, invitations, key metadata, dashboards, alerts, single sign-on settings and the audit log as JSON, and optionally the telemetry of a time range. Secrets are never included. The archive is e-mailed to you as an expiring link.';

  @override
  String get exportsSignals => 'Telemetry';

  @override
  String get exportsSignalLogs => 'Logs';

  @override
  String get exportsSignalTraces => 'Traces';

  @override
  String get exportsSignalMetrics => 'Metrics';

  @override
  String get exportsFrom => 'From';

  @override
  String get exportsTo => 'To';

  @override
  String get exportsNoTelemetry =>
      'Without telemetry only the organization\'s settings and records are exported.';

  @override
  String get exportsRequest => 'Request export';

  @override
  String get exportsRequested =>
      'Export queued. You get an e-mail with a download link when it is ready.';

  @override
  String get exportsEmpty => 'No exports yet.';

  @override
  String get exportsStatusPending => 'Queued';

  @override
  String get exportsStatusRunning => 'Running';

  @override
  String get exportsStatusCompleted => 'Ready';

  @override
  String get exportsStatusFailed => 'Failed';

  @override
  String get exportsStatusExpired => 'Expired';

  @override
  String get exportsCreated => 'Requested';

  @override
  String get exportsExpires => 'Available until';

  @override
  String get exportsTruncated =>
      'Incomplete: a size or row limit was reached (see manifest.json)';

  @override
  String get exportsDownload => 'Download';

  @override
  String get exportsRangeInvalid => 'The end has to be after the start.';

  @override
  String get exportsDisabled => 'Data exports are switched off on this server.';

  @override
  String get supportTitle => 'openlog support access';

  @override
  String get supportDescription =>
      'Allow openlog support to open a read-only view of this organization for a limited time. Every page support opens is recorded in the audit log.';

  @override
  String supportActive(String date) {
    return 'Support access is allowed until $date.';
  }

  @override
  String get supportInactive => 'Support access is not allowed.';

  @override
  String get supportGrant24h => 'Allow for 24 hours';

  @override
  String get supportGrant7d => 'Allow for 7 days';

  @override
  String get supportRevoke => 'Revoke access';

  @override
  String get supportOwnersOnly => 'Only owners can change support access.';

  @override
  String get supportRevokeBody =>
      'openlog support can no longer open this organization.';

  @override
  String get privacyExport => 'A copy of my data';

  @override
  String get privacyExportHint =>
      'Profile, memberships, sessions, keys and the audit entries about you, as an archive.';

  @override
  String get privacyExportRequest => 'Request a copy';

  @override
  String get privacyExportQueued =>
      'Requested; an e-mail arrives when it is ready.';

  @override
  String privacyOrgDeletion(String org, String when) {
    return '$org is scheduled for deletion: it goes permanently $when.';
  }

  @override
  String get privacyCancelDeletion => 'Cancel the deletion';

  @override
  String get privacyDangerous => 'Cannot be undone';

  @override
  String get privacyDeleteOrg => 'Delete the organization';

  @override
  String get privacyDeleteOrgTitle => 'Delete the organization';

  @override
  String privacyDeleteOrgBody(String org, int days) {
    return '$org and everything in it is deleted permanently after $days days. You can cancel until then. Type its name to confirm.';
  }

  @override
  String get privacyDeleteAccount => 'Delete my account';

  @override
  String get privacyDeleteAccountTitle => 'Delete the account';

  @override
  String get privacyDeleteAccountBody =>
      'Your account and your personal data are deleted. Type your e-mail address to confirm.';

  @override
  String get alreadyVerified => 'This address is already verified.';

  @override
  String get reauthNeeded =>
      'Prove it is you: the password was wrong, or the single sign-on is too old.';

  @override
  String get filterAdd => 'Filter';

  @override
  String get filterPickKey => 'Pick a field';

  @override
  String get filterSearchKey => 'Search fields';

  @override
  String get filterSearchValue => 'Search values';

  @override
  String get filterBack => 'Back to the fields';

  @override
  String get filterExists => 'Only where it exists';

  @override
  String get filterApply => 'Apply';

  @override
  String filterRecords(int count) {
    return '$count records';
  }

  @override
  String filterDistinct(int count) {
    return '$count distinct values';
  }

  @override
  String get filterEmptyValue => '(empty)';

  @override
  String get filterSampled =>
      'Counted from a sample; the most frequent are listed.';

  @override
  String get logsTabRecords => 'Records';

  @override
  String get logsTabPatterns => 'Patterns';

  @override
  String get patternsEmpty => 'No patterns with this filter.';

  @override
  String patternsTotal(int count) {
    return '$count records';
  }

  @override
  String patternsUnclassified(int count) {
    return '$count without a pattern';
  }

  @override
  String get patternsRollup => 'from the hourly rollup';

  @override
  String get patternsTruncated => 'Not every pattern; narrow the filter.';

  @override
  String patternsErrors(int count) {
    return '$count errors';
  }

  @override
  String volumeTotal(int count, String step) {
    return '$count records · $step buckets';
  }

  @override
  String volumeP95(String ms) {
    return 'p95 $ms ms';
  }

  @override
  String get metricExemplars => 'Sample traces';

  @override
  String get metricExemplarsLoad => 'Fetch the traces behind this metric';

  @override
  String metricExemplarsFailed(String message) {
    return 'The sample traces could not be read: $message';
  }

  @override
  String get metricExemplarsTruncated =>
      'Not all of them; the range holds more.';

  @override
  String get correlationsTitle => 'What else changed';

  @override
  String get correlationsAbout =>
      'Series that behaved differently during the incident\'s window than before it.';

  @override
  String get correlationsLoad => 'Compute';

  @override
  String correlationsFailed(String message) {
    return 'Could not be computed: $message';
  }

  @override
  String get correlationsNoRatio => 'no ratio';

  @override
  String correlationsMeans(String baseline, String window, String score) {
    return 'before $baseline → after $window · score $score';
  }

  @override
  String get savedViewsButton => 'Views';

  @override
  String get savedViewsTitle => 'Saved views';

  @override
  String get savedViewsEmpty =>
      'No saved views yet. Give the filters on screen a name below and keep them.';

  @override
  String get savedViewsAbout =>
      'Filters kept under a name; the same view opens in a browser.';

  @override
  String get savedViewPrivate => 'Private';

  @override
  String get savedViewOrg => 'Organization';

  @override
  String get savedViewVisibility => 'Who can see it';

  @override
  String get savedViewName => 'Name';

  @override
  String get savedViewNameHint => 'e.g. Checkout errors';

  @override
  String get savedViewSave => 'Save view';

  @override
  String get savedViewOverwrite => 'Overwrite';

  @override
  String savedViewOverwriteHint(String name) {
    return 'Save what is on screen into $name';
  }

  @override
  String get savedViewDelete => 'Delete';

  @override
  String get savedViewDeleteConfirm => 'Delete it?';

  @override
  String savedViewApplied(String name) {
    return '$name applied';
  }

  @override
  String savedViewGroupsIgnored(int count) {
    return 'This view has $count OR groups the phone cannot show; the list was filtered by its AND conditions only.';
  }

  @override
  String get savedViewAllSpans =>
      'This view asks for every span; the phone lists only the root span of each trace.';

  @override
  String get viewsFull =>
      'The organization is at its limit of saved views (500). Delete one before saving another.';

  @override
  String get viewGone => 'That view is gone; reload the list.';

  @override
  String get wizardTitle => 'Build a query';

  @override
  String get wizardSubtitle =>
      'Pick what you want to look at; the OQL is written for you.';

  @override
  String get wizardDataType => 'Look at';

  @override
  String get wizardTypeLog => 'Logs';

  @override
  String get wizardTypeSpan => 'Spans (every trace step)';

  @override
  String get wizardTypeTransaction => 'Transactions (requests)';

  @override
  String get wizardTypeMetric => 'Metrics';

  @override
  String get wizardTypeHost => 'Hosts';

  @override
  String get wizardTypeContainer => 'Containers';

  @override
  String get wizardMeasure => 'Show';

  @override
  String get wizardMeasureCount => 'How many';

  @override
  String get wizardMeasureAverage => 'Average of';

  @override
  String get wizardMeasureSum => 'Sum of';

  @override
  String get wizardMeasureMin => 'Smallest';

  @override
  String get wizardMeasureMax => 'Largest';

  @override
  String get wizardMeasureUnique => 'Distinct values';

  @override
  String get wizardMeasureMedian => 'Median of';

  @override
  String get wizardMeasurePercentile => 'Percentiles (50, 95, 99)';

  @override
  String get wizardMeasureLatest => 'Latest value';

  @override
  String get wizardAttribute => 'Field';

  @override
  String get wizardChooseAttribute => 'Choose a field';

  @override
  String get wizardMetric => 'Metric';

  @override
  String get wizardChooseMetric => 'Choose a metric';

  @override
  String get wizardFilters => 'Only when';

  @override
  String get wizardAddFilter => 'Add a condition';

  @override
  String get wizardRemoveFilter => 'Remove the condition';

  @override
  String get wizardFilterKey => 'Field';

  @override
  String get wizardFilterOp => 'Condition';

  @override
  String get wizardFilterValue => 'Value';

  @override
  String get wizardOpEq => 'equals';

  @override
  String get wizardOpNeq => 'does not equal';

  @override
  String get wizardOpContains => 'contains';

  @override
  String get wizardOpLike => 'matches (% wildcard)';

  @override
  String get wizardOpGt => 'greater than';

  @override
  String get wizardOpGte => 'at least';

  @override
  String get wizardOpLt => 'less than';

  @override
  String get wizardOpLte => 'at most';

  @override
  String get wizardOpNull => 'is empty';

  @override
  String get wizardOpNotNull => 'is not empty';

  @override
  String get wizardGroupBy => 'Split by';

  @override
  String get wizardAddGroupBy => 'Add a split';

  @override
  String get wizardGroupByHint => 'One row per value, for example per service.';

  @override
  String get wizardLimit => 'Top';

  @override
  String get wizardTimeseries => 'Show over time';

  @override
  String get wizardRun => 'Run the query';

  @override
  String get wizardReset => 'Start over';

  @override
  String get wizardMissingAttribute => 'Choose the field to measure.';

  @override
  String get wizardMissingMetric => 'Choose a metric.';

  @override
  String get wizardNoOptions => 'Nothing to show for this range.';

  @override
  String get queryProblems => 'Query problems';

  @override
  String queryProblem(int line, int column, String message) {
    return 'Line $line, column $column: $message';
  }

  @override
  String get queryError => 'Error';

  @override
  String get queryWarning => 'Warning';

  @override
  String get queryExamples => 'Examples';

  @override
  String get queryExamplesHint =>
      'Tap one to run it; you can edit it afterwards.';

  @override
  String get queryExampleLogsBySeverity => 'Log count by severity';

  @override
  String get queryExampleErrorsByService => 'Error logs per service';

  @override
  String get queryExampleSlowTransactions => 'Slowest transactions (p50, p95)';

  @override
  String get queryExampleCpuByHost => 'CPU usage per host';

  @override
  String get queryExampleDurationHistogram =>
      'Distribution of request durations';

  @override
  String get queryExampleTrafficVsYesterday =>
      'Traffic compared with yesterday';

  @override
  String get profileTabFlame => 'Flame graph';

  @override
  String get profileTabFunctions => 'Functions';

  @override
  String get flameEmpty => 'No samples in this range.';

  @override
  String get flameZoomHint =>
      'Tap a frame to zoom in; press and hold for its name.';

  @override
  String get flameBack => 'Back up one';

  @override
  String get flameZoom => 'zoom in';

  @override
  String flameShareOfAll(String share) {
    return '$share% of the profile';
  }

  @override
  String flameTooNarrow(int count) {
    return '$count frames are too narrow to draw at this width; tap the block above them to see them.';
  }

  @override
  String savedViewKept(String name) {
    return '“$name” saved';
  }

  @override
  String get k8sTabOverview => 'Overview';

  @override
  String get k8sTabWorkloads => 'Workloads';

  @override
  String get k8sTabPods => 'Pods';

  @override
  String get k8sTabNodes => 'Nodes';

  @override
  String get k8sCluster => 'Cluster';

  @override
  String get k8sAllClusters => 'All clusters';

  @override
  String get k8sAll => 'All';

  @override
  String get k8sEmpty => 'No cluster has sent anything yet.';

  @override
  String get k8sNotReporting => 'Not reporting';

  @override
  String get k8sNotReady => 'Not ready';

  @override
  String get k8sReady => 'Ready';

  @override
  String get k8sUnknown => 'Unknown';

  @override
  String get k8sUnschedulable => 'Unschedulable';

  @override
  String get k8sHealthy => 'Healthy';

  @override
  String get k8sDegraded => 'Degraded';

  @override
  String get k8sUnavailable => 'Unavailable';

  @override
  String get k8sNodesReady => 'Nodes ready';

  @override
  String get k8sPods => 'Pods';

  @override
  String get k8sPodsNotReady => 'Pods not ready';

  @override
  String get k8sPodsNotReadyHint => 'Running but not ready';

  @override
  String get k8sWorkloadsUnhealthy => 'Unhealthy workloads';

  @override
  String k8sOfTotal(int count) {
    return 'of $count';
  }

  @override
  String k8sRunning(int count) {
    return '$count running';
  }

  @override
  String get k8sCpu => 'CPU';

  @override
  String get k8sMemory => 'Memory';

  @override
  String k8sOfAllocatable(String value, int ratio) {
    return '$ratio% of $value';
  }

  @override
  String get k8sWorkloadsByKind => 'Workloads by kind';

  @override
  String get k8sNoWorkloads => 'No workloads in this range.';

  @override
  String k8sUnhealthyCount(int count) {
    return '$count unhealthy';
  }

  @override
  String get k8sWarningEvents => 'Warning events';

  @override
  String get k8sNoWarnings => 'No warning events in this range.';

  @override
  String k8sEventCount(int count) {
    return '×$count';
  }

  @override
  String get k8sNodes => 'Nodes';

  @override
  String get k8sAllNodes => 'All';

  @override
  String get k8sNoNodes => 'No nodes in this range.';

  @override
  String get k8sNamespace => 'Namespace';

  @override
  String get k8sKind => 'Kind';

  @override
  String get k8sHealth => 'Health';

  @override
  String get k8sPhase => 'Phase';

  @override
  String get k8sReplicas => 'Replicas';

  @override
  String get k8sRestarts => 'Restarts';

  @override
  String get k8sWorkloadSearch => 'Search workloads';

  @override
  String get k8sPodSearch => 'Search pods';

  @override
  String get k8sNodeSearch => 'Search nodes';

  @override
  String k8sShown(int shown, int total) {
    return '$shown of $total matches';
  }

  @override
  String get k8sCpuTrend => 'CPU';

  @override
  String get dbTabActivity => 'Activity';

  @override
  String get dbTabQueries => 'Queries';

  @override
  String get dbTabSessions => 'Sessions';

  @override
  String get dbActivityTitle => 'Average active sessions';

  @override
  String get dbActivityAbout =>
      'By wait type: whether the database is busy on CPU, on locks or on disk.';

  @override
  String get dbNoSamples => 'No session samples in this range.';

  @override
  String get dbWaits => 'Wait events';

  @override
  String get dbTopQueries => 'Most sampled statements';

  @override
  String get dbAas => 'avg active sessions';

  @override
  String get dbNoQueries => 'No statements in this range.';

  @override
  String get dbQuerySearch => 'Search statements';

  @override
  String get dbSortTime => 'Time';

  @override
  String get dbSortCalls => 'Calls';

  @override
  String get dbSortAvg => 'Average';

  @override
  String get dbSortRows => 'Rows';

  @override
  String get dbSortErrors => 'Errors';

  @override
  String get dbSortReads => 'Reads';

  @override
  String get dbShare => 'Share';

  @override
  String get dbThroughput => 'Throughput';

  @override
  String get dbAvg => 'Average';

  @override
  String get dbRowsPerCall => 'Rows per call';

  @override
  String get dbErrors => 'Errors';

  @override
  String dbPerSecond(String value) {
    return '$value/s';
  }

  @override
  String get dbNoSessions => 'No open sessions right now.';

  @override
  String dbSampledAt(String when) {
    return 'Sampled $when';
  }

  @override
  String get dbBlocking => 'Blocking sessions';

  @override
  String get dbSessions => 'Sessions';

  @override
  String dbBlocks(int count) {
    return 'blocks $count sessions';
  }

  @override
  String get dbQueryTitle => 'Statement';

  @override
  String get dbQueryCost => 'Cost';

  @override
  String get dbCalls => 'Calls';

  @override
  String get dbTotalTime => 'Total time';

  @override
  String get dbRows => 'Rows';

  @override
  String get dbNoIndex => 'No index';

  @override
  String get dbCacheHit => 'Cache hit';

  @override
  String get dbAvgTrend => 'Average time';

  @override
  String get dbPlans => 'Plans';

  @override
  String get dbCurrentPlan => 'current';

  @override
  String get dbPlanChanged => 'plan changed';

  @override
  String get dbPlanCost => 'cost';

  @override
  String get dbCallers => 'Calling services';

  @override
  String get dbSourceApplications => 'From applications';

  @override
  String get dbSourceServers => 'From servers';

  @override
  String get dbAppHint =>
      'These durations are what the applications measured, so they include the network and waiting for a connection. Wait events and sessions need a connection to the server: see From servers.';

  @override
  String get dbAppSearch => 'Search statements';

  @override
  String get dbAppServices => 'Services';

  @override
  String get dbAppPlan => 'Execution plan';

  @override
  String get dbAppGeneric =>
      'Generic plan: made without the parameter values, so it can differ from what the slow call used.';

  @override
  String get dbAppNoPlan =>
      'No plan captured. Plans come from an agent with explaining turned on, such as WithExplain in the Go pgx package.';

  @override
  String get dbAppEmpty =>
      'No application sent a database call in this range. APM agents report them on their own, with no connection to the database.';

  @override
  String get dbServerView => 'Server view';

  @override
  String get dbNotMonitored => 'Not monitored on the database server';

  @override
  String get apmSortService => 'Service';

  @override
  String get apmSortEnvironment => 'Environment';

  @override
  String get apmSortThroughput => 'Throughput';

  @override
  String get apmSortErrorRate => 'Error rate';

  @override
  String get apmSortLastSeen => 'Last seen';

  @override
  String get apmSortTransaction => 'Transaction';

  @override
  String get apmSortStatement => 'Statement';

  @override
  String get apmSortDatabase => 'Database';

  @override
  String get apmSortInstance => 'Instance';

  @override
  String get apmSortHost => 'Host';

  @override
  String get apmSortCalls => 'Calls';

  @override
  String get apmSortAas => 'Avg active sessions';

  @override
  String get apmSortTopWait => 'Top wait';

  @override
  String get apmSortWaitType => 'Wait type';

  @override
  String get apmSortWaitEvent => 'Wait event';

  @override
  String get apmSortShare => 'Share of time';

  @override
  String get apmSortStart => 'Start';

  @override
  String get apmSortDuration => 'Duration';

  @override
  String get deploymentsWindowLabel => 'Window';

  @override
  String get deploymentsWindow15m => '15 minutes';

  @override
  String get deploymentsWindow30m => '30 minutes';

  @override
  String get deploymentsWindow1h => '1 hour';

  @override
  String get deploymentsWindow3h => '3 hours';

  @override
  String get deploymentsNoNewErrors => 'No new error groups.';

  @override
  String get txRelatedLogs => 'Related logs';

  @override
  String get txTraces => 'Traces of this transaction';

  @override
  String get txHistogram => 'Latency distribution';

  @override
  String get txLatency => 'Latency';

  @override
  String get txSlowest => 'Slowest traces';

  @override
  String get txNoTraces => 'No traces in this range.';

  @override
  String get containersHost => 'Host';

  @override
  String get containersAllHosts => 'All hosts';

  @override
  String get containersProject => 'Project';

  @override
  String get containersAllProjects => 'All projects';

  @override
  String get containersNoProject => 'No project';

  @override
  String get containersState => 'State';

  @override
  String get containersAllStates => 'All states';

  @override
  String get containersGroup => 'Group';

  @override
  String get containersUngrouped => 'Standalone';

  @override
  String containersRunning(int running, int count) {
    return '$running/$count running';
  }

  @override
  String containersShown(int shown, int total) {
    return '$shown of $total containers';
  }

  @override
  String get costsServices => 'Services';

  @override
  String get costsBuckets => 'Breakdown';

  @override
  String get costsBucketServices => 'Services';

  @override
  String get costsBucketServicesHelp => 'Containers linked to an APM service.';

  @override
  String get costsBucketUnallocated => 'Unallocated';

  @override
  String get costsBucketUnallocatedHelp => 'Containers with no linked service.';

  @override
  String get costsBucketUnattributed => 'Outside containers';

  @override
  String get costsBucketUnattributedHelp => 'Host usage no container explains.';

  @override
  String get costsBucketIdle => 'Idle';

  @override
  String get costsBucketIdleHelp =>
      'Capacity nobody used; never spread over the services.';

  @override
  String get costsTrend => 'Trend';

  @override
  String get costsTrendTotal => 'total';

  @override
  String get costsTrendIdle => 'idle';

  @override
  String get costsByService => 'By service';

  @override
  String costsContainers(int count) {
    return '$count containers';
  }

  @override
  String get cloudTitle => 'Cloud connections';

  @override
  String get cloudOpen => 'Cloud connections';

  @override
  String get cloudOpenHint => 'Metrics of managed services: AWS, Azure, GCP.';

  @override
  String get cloudEmpty => 'No cloud connections yet.';

  @override
  String get cloudNoSecretsKey =>
      'This installation has no OPENLOG_SECRETS_KEY, so credentials cannot be stored and no connection can exist.';

  @override
  String get cloudNoCredentials => 'No credentials';

  @override
  String get cloudStateOk => 'Running';

  @override
  String get cloudStatePartial => 'Partial';

  @override
  String get cloudStateError => 'Error';

  @override
  String get cloudStatePaused => 'Paused';

  @override
  String get cloudStateUnknown => 'Not yet';

  @override
  String get cloudNever => 'never';

  @override
  String get cloudCollected => 'Collected';

  @override
  String cloudCollectedN(int count) {
    return '$count data points';
  }

  @override
  String cloudApiCalls(int count) {
    return '$count API calls';
  }

  @override
  String cloudThrottled(int count) {
    return 'throttled $count times';
  }

  @override
  String cloudNext(String when) {
    return 'next $when';
  }

  @override
  String cloudConsecutiveErrors(int count) {
    return '$count failures in a row; the next poll is backed off.';
  }

  @override
  String cloudRegions(int count) {
    return '$count regions';
  }

  @override
  String cloudSubscriptions(int count) {
    return '$count subscriptions';
  }

  @override
  String cloudProjects(int count) {
    return '$count projects';
  }

  @override
  String cloudScopes(int count) {
    return '$count scopes';
  }

  @override
  String cloudServices(int count) {
    return '$count services';
  }

  @override
  String cloudEvery(int minutes) {
    return 'every $minutes minutes';
  }

  @override
  String cloudCaps(int metrics, int calls) {
    return 'at most $metrics metrics and $calls calls per poll';
  }

  @override
  String get cloudRuns => 'Recent polls';

  @override
  String get cloudNoRuns => 'No polls yet.';

  @override
  String get cloudCheckCredentials => 'Required for this provider.';

  @override
  String get cloudCheckInterval => 'Enter 60 to 86400 seconds.';

  @override
  String get cloudCheckMaxCalls => 'Enter 1 to 5000.';

  @override
  String get cloudCheckMaxMetrics => 'Enter 100 to 200000.';

  @override
  String get cloudCheckRequired => 'Required.';

  @override
  String get cloudCheckScopes =>
      'Enter at least one scope; letters, digits, \'-\', \'_\' and \'.\' only.';

  @override
  String get cloudCheckServices => 'Choose at least one service.';

  @override
  String get cloudCredentialAccessKeyId => 'Access key ID';

  @override
  String get cloudCredentialClientEmail => 'Service account e-mail';

  @override
  String get cloudCredentialClientId => 'Application (client) ID';

  @override
  String get cloudCredentialClientSecret => 'Client secret';

  @override
  String get cloudCredentialPrivateKey => 'Private key (PEM)';

  @override
  String get cloudCredentialSecretAccessKey => 'Secret access key';

  @override
  String get cloudCredentialSessionToken => 'Session token (optional)';

  @override
  String get cloudCredentialTenantId => 'Directory (tenant) ID';

  @override
  String get cloudCredentialTokenUri => 'Token URI (optional)';

  @override
  String cloudDeleteBody(String name) {
    return '“$name” is not polled any more, and its stored credentials are deleted.';
  }

  @override
  String get cloudDeleteTitle => 'Delete this connection?';

  @override
  String get cloudDetailAllScopes => 'All scopes';

  @override
  String get cloudDetailFilterScope => 'Scope';

  @override
  String get cloudFormCreate => 'Create connection';

  @override
  String get cloudFormCreateTitle => 'New cloud connection';

  @override
  String get cloudFormCredentialsKept =>
      'Credentials are stored. Leave the fields empty to keep them, or enter new ones to replace them.';

  @override
  String get cloudFormCredentialsNever =>
      'Credentials are stored encrypted and are never shown again.';

  @override
  String get cloudFormCredentialsTitle => 'Credentials';

  @override
  String get cloudFormEditTitle => 'Edit cloud connection';

  @override
  String get cloudFormEnabled => 'Enabled';

  @override
  String get cloudFormEnabledHint =>
      'A paused connection keeps its settings but is not polled.';

  @override
  String get cloudFormInterval => 'Poll interval';

  @override
  String get cloudFormIntervalHint =>
      '1 minute to 1 day; every scope is polled on its own schedule';

  @override
  String get cloudFormLimitsTitle => 'Schedule and limits';

  @override
  String get cloudFormMaxCalls => 'Provider requests per poll';

  @override
  String get cloudFormMaxCallsHint =>
      '1–5000; these APIs are billed per request';

  @override
  String get cloudFormMaxMetrics => 'Data points per poll';

  @override
  String get cloudFormMaxMetricsHint =>
      '100–200000; reaching it makes the poll partial';

  @override
  String get cloudFormName => 'Name';

  @override
  String get cloudFormProvider => 'Provider';

  @override
  String get cloudFormSave => 'Save';

  @override
  String get cloudFormScopesHint => 'One per line, for example eu-central-1';

  @override
  String get cloudFormServices => 'Services';

  @override
  String get cloudFormServicesHint => 'What to collect from this account';

  @override
  String get cloudFormTest => 'Test connection';

  @override
  String cloudFormTestOk(String scope) {
    return 'The credentials can read metrics of this $scope.';
  }

  @override
  String get cloudFormTesting => 'Testing…';

  @override
  String get cloudNew => 'New connection';

  @override
  String get cloudReadOnly =>
      'Your role can see cloud connections but not change them.';

  @override
  String get cloudScopeManyProject => 'Projects';

  @override
  String get cloudScopeManyRegion => 'Regions';

  @override
  String get cloudScopeManyScope => 'Scopes';

  @override
  String get cloudScopeManySubscription => 'Subscriptions';

  @override
  String get cloudScopeOneProject => 'Project';

  @override
  String get cloudScopeOneRegion => 'Region';

  @override
  String get cloudScopeOneScope => 'Scope';

  @override
  String get cloudScopeOneSubscription => 'Subscription';

  @override
  String get cloudServiceAzureCosmos => 'Cosmos DB';

  @override
  String get cloudServiceAzureFunctions => 'Functions';

  @override
  String get cloudServiceAzureSql => 'Azure SQL';

  @override
  String get cloudServiceAzureStorage => 'Storage accounts';

  @override
  String get cloudServiceAzureVm => 'Virtual machines';

  @override
  String get cloudServiceCloudFunctions => 'Cloud Functions';

  @override
  String get cloudServiceCloudSql => 'Cloud SQL';

  @override
  String get cloudServiceDynamodb => 'DynamoDB';

  @override
  String get cloudServiceElasticache => 'ElastiCache';

  @override
  String get cloudServiceElb => 'Load balancers';

  @override
  String get cloudServiceGce => 'Compute Engine';

  @override
  String get cloudServiceGcs => 'Cloud Storage';

  @override
  String get cloudServiceLambda => 'Lambda';

  @override
  String get cloudServicePubsub => 'Pub/Sub';

  @override
  String get cloudServiceRds => 'RDS';

  @override
  String get cloudServiceS3 => 'S3';

  @override
  String get cloudServiceSqs => 'SQS';

  @override
  String get fleetRollout => 'Rollout';

  @override
  String get fleetNoRollout => 'No rollout is running.';

  @override
  String get fleetPause => 'Pause';

  @override
  String get fleetConfirmPause => 'Pause';

  @override
  String get fleetResume => 'Resume';

  @override
  String get fleetConfirmResume => 'Resume';

  @override
  String get fleetDeployNow => 'Deploy to all';

  @override
  String get fleetConfirmDeployNow => 'Go to the last wave';

  @override
  String fleetRollback(String version) {
    return 'Roll back to $version';
  }

  @override
  String get fleetConfirmRollback => 'Roll back';

  @override
  String get fleetHistory => 'Earlier rollouts';

  @override
  String get fleetRolloutPatch => 'Patch rollout';

  @override
  String fleetRolloutUpgrade(String version) {
    return 'Upgrade to $version';
  }

  @override
  String fleetRolloutRollback(String version) {
    return 'Rollback to $version';
  }

  @override
  String get fleetRolloutActive => 'Running';

  @override
  String get fleetRolloutPaused => 'Paused';

  @override
  String get fleetRolloutHalted => 'Halted';

  @override
  String get fleetRolloutCompleted => 'Completed';

  @override
  String get fleetRolloutSuperseded => 'Superseded';

  @override
  String fleetWave(int wave, int total, int percent) {
    return 'wave $wave of $total · $percent% of the fleet';
  }

  @override
  String fleetSucceeded(int count) {
    return '$count succeeded';
  }

  @override
  String fleetFailedCount(int count) {
    return '$count failed';
  }

  @override
  String fleetPending(int count) {
    return '$count pending';
  }

  @override
  String fleetNextWave(String when) {
    return 'next wave $when';
  }

  @override
  String get fleetPolicy => 'Update policy';

  @override
  String get fleetPolicyEdit => 'Edit the policy';

  @override
  String get fleetModeOff => 'Off';

  @override
  String get fleetModeNotify => 'Notify';

  @override
  String get fleetModeAuto => 'Automatic';

  @override
  String fleetPinned(String version) {
    return 'pinned to $version';
  }

  @override
  String fleetWaves(String waves) {
    return 'waves: $waves%';
  }

  @override
  String fleetSoak(int minutes) {
    return '$minutes min soak';
  }

  @override
  String fleetHalt(int percent) {
    return 'halts at $percent% failures';
  }

  @override
  String fleetWindows(int count) {
    return '$count maintenance windows';
  }

  @override
  String get fleetPolicyDescription =>
      'Applies to every agent of this organization. Agents pick up changes on their next sync.';

  @override
  String get fleetPolicyMode => 'Mode';

  @override
  String get fleetPolicyModesOff => 'Off';

  @override
  String get fleetPolicyModesNotify => 'Notify only';

  @override
  String get fleetPolicyModesAuto => 'Automatic';

  @override
  String get fleetPolicyModeHelpOff => 'Agents are never updated.';

  @override
  String get fleetPolicyModeHelpNotify =>
      'Show available updates, change nothing.';

  @override
  String get fleetPolicyModeHelpAuto => 'Roll out new versions in waves.';

  @override
  String get fleetPolicyChannel => 'Channel';

  @override
  String get fleetPolicyChannelsStable => 'Stable';

  @override
  String get fleetPolicyChannelsBeta => 'Beta (includes stable)';

  @override
  String get fleetPolicyTarget => 'Target';

  @override
  String get fleetPolicyTargetsLatest => 'Latest release';

  @override
  String get fleetPolicyTargetsPatch => 'Latest patch of the running minor';

  @override
  String get fleetPolicyTargetsPinned => 'Pinned version';

  @override
  String get fleetPolicyPinnedVersion => 'Pinned version';

  @override
  String get fleetPolicyPinnedError => 'Enter a version such as 0.4.0.';

  @override
  String get fleetPolicyWaves => 'Waves (%)';

  @override
  String get fleetPolicyWavesHelp =>
      'Share of agents per wave, e.g. 10, 50, 100.';

  @override
  String get fleetPolicyWavesErrorsEmpty => 'Enter at least one wave.';

  @override
  String get fleetPolicyWavesErrorsInvalid =>
      'Waves are whole percentages from 1 to 100 (at most 20).';

  @override
  String get fleetPolicyWavesErrorsOrder =>
      'Each wave must be larger than the previous one.';

  @override
  String get fleetPolicyWavesErrorsLast => 'The last wave must be 100.';

  @override
  String get fleetPolicySoak => 'Wave soak time (minutes)';

  @override
  String get fleetPolicySoakHelp =>
      'How long a wave runs before the next one may start.';

  @override
  String get fleetPolicySoakError => 'Enter minutes from 0 to 43200.';

  @override
  String get fleetPolicyHaltRate => 'Halt at failure rate (%)';

  @override
  String get fleetPolicyHaltRateHelp =>
      'Stops the rollout when this share of attempted updates fails (evaluated after 3 attempts; before that, only when every attempt failed).';

  @override
  String get fleetPolicyHaltRateError => 'Enter a percentage from 0 to 100.';

  @override
  String get fleetPolicyWindows => 'Maintenance windows (UTC)';

  @override
  String get fleetPolicyWindowsHelp =>
      'Updates start only inside a window. No window means any time.';

  @override
  String fleetPolicyWindowLabel(String n) {
    return 'Window $n';
  }

  @override
  String get fleetPolicyAddWindow => 'Add window';

  @override
  String fleetPolicyRemoveWindow(String n) {
    return 'Remove window $n';
  }

  @override
  String get fleetPolicyEveryDay => 'No day selected: every day';

  @override
  String get fleetPolicyStart => 'Start';

  @override
  String get fleetPolicyEnd => 'End';

  @override
  String get fleetPolicyWeekdaysMon => 'Mon';

  @override
  String get fleetPolicyWeekdaysTue => 'Tue';

  @override
  String get fleetPolicyWeekdaysWed => 'Wed';

  @override
  String get fleetPolicyWeekdaysThu => 'Thu';

  @override
  String get fleetPolicyWeekdaysFri => 'Fri';

  @override
  String get fleetPolicyWeekdaysSat => 'Sat';

  @override
  String get fleetPolicyWeekdaysSun => 'Sun';

  @override
  String get fleetPolicyWindowErrorsClock => 'Use HH:MM (00:00–24:00).';

  @override
  String get fleetPolicyWindowErrorsEqual => 'Start and end must differ.';

  @override
  String get fleetPolicySave => 'Save policy';

  @override
  String get fleetPolicyDefault => 'Default policy (not saved yet)';

  @override
  String fleetPolicyUpdatedBy(String email) {
    return 'Last changed by $email';
  }

  @override
  String get fleetPolicyPhpTitle => 'PHP agent';

  @override
  String get fleetPolicyPhpDescription =>
      'The infra agent installs, upgrades and removes the PHP agent on hosts that run PHP (PHP-FPM, Apache mod_php, CLI). Installations from packages or by hand are never changed.';

  @override
  String get fleetPolicyPhpMode => 'PHP agent mode';

  @override
  String get fleetPolicyPhpModesOff => 'Off';

  @override
  String get fleetPolicyPhpModesManual => 'Manual';

  @override
  String get fleetPolicyPhpModesAuto => 'Automatic';

  @override
  String get fleetPolicyPhpModeHelpOff =>
      'Remove installations made by the fleet.';

  @override
  String get fleetPolicyPhpModeHelpManual => 'Only report PHP runtimes.';

  @override
  String get fleetPolicyPhpModeHelpAuto =>
      'Install where a supported PHP runtime is found, in the waves above.';

  @override
  String get fleetPolicyPhpVersion => 'PHP agent version';

  @override
  String get fleetPolicyPhpVersionHelp =>
      'agent = the version of each host\'s infra agent, or a version such as 0.9.1.';

  @override
  String get fleetPolicyPhpVersionError =>
      'Enter agent or a version such as 0.9.1.';

  @override
  String get fleetPolicyPhpReload => 'After a change';

  @override
  String get fleetPolicyPhpReloadsNone =>
      'No reload (PHP-FPM loads it at its next reload)';

  @override
  String get fleetPolicyPhpReloadsGraceful =>
      'Reload PHP-FPM and Apache gracefully';

  @override
  String get fleetPolicyPhpExcludeBins => 'Excluded PHP binaries';

  @override
  String get fleetPolicyPhpExcludeBinsHelp =>
      'One glob per line, e.g. /usr/bin/php7.4. These binaries are never enabled.';

  @override
  String get fleetPolicyPhpExcludeBinsError => 'At most 50 globs.';

  @override
  String get fleetPolicyJavaTitle => 'Java agent';

  @override
  String get fleetPolicyJavaDescription =>
      'The infra agent keeps /opt/openlog/openlog-javaagent.jar current for applications started with -javaagent:/opt/openlog/openlog-javaagent.jar. Running applications keep their version until they are restarted; a jar copied there by hand is never changed.';

  @override
  String get fleetPolicyJavaMode => 'Java agent mode';

  @override
  String get fleetPolicyJavaModesOff => 'Off';

  @override
  String get fleetPolicyJavaModesManual => 'Manual';

  @override
  String get fleetPolicyJavaModesAuto => 'Automatic';

  @override
  String get fleetPolicyJavaModeHelpOff =>
      'Remove the managed jar once no application uses it.';

  @override
  String get fleetPolicyJavaModeHelpManual => 'Only report JVMs.';

  @override
  String get fleetPolicyJavaModeHelpAuto =>
      'Install and upgrade the jar, in the waves above.';

  @override
  String get fleetPolicyJavaVersion => 'Java agent version';

  @override
  String get fleetPolicyJavaVersionHelp =>
      'agent = the version of each host\'s infra agent, or a version such as 0.9.1 (an older version rolls back).';

  @override
  String get fleetPolicyJavaVersionError =>
      'Enter agent or a version such as 0.9.1.';

  @override
  String get fleetForbidden => 'Managing the fleet needs an admin.';

  @override
  String get integConfigure => 'Configure';

  @override
  String get integPasswordsIdentityOff =>
      'Settings with a password are not sent to this host: host identity is off. An admin can switch it to observe in the web console, on the Fleet page.';

  @override
  String get integPasswordsNoKey =>
      'Settings with a password are not sent to this host: its agent does not sign. Update the agent, or remove host.identity: off from its config.yaml.';

  @override
  String get integPasswordsNotApproved =>
      'Settings with a password are not sent to this host yet. An admin approves it in the web console, on the host\'s Overview tab.';

  @override
  String get integApplySent => 'Sent; the agent picks it up at its next sync.';

  @override
  String get integApplyAwaiting => 'The agent has it; waiting for the result.';

  @override
  String get integRemoteOff =>
      'Remote configuration is off on this agent, so a setting saved here is not applied.';

  @override
  String get integAllHosts => 'All hosts';

  @override
  String get integCollectAny => 'Collect metrics';

  @override
  String get integDeleteBody =>
      'The agent goes back to what it discovers, and a stored password is deleted.';

  @override
  String get integDeleteTitle => 'Delete this setting?';

  @override
  String get integMatchContainer => 'Container';

  @override
  String get integMatchEndpoint => 'Discovered endpoint';

  @override
  String get integMatchHint => 'Leave all of it empty for every instance.';

  @override
  String get integMatchInstance => 'Instance';

  @override
  String get integMatchPort => 'Port';

  @override
  String get integMatchTitle => 'Only for';

  @override
  String get integPanelConfigClearPassword => 'Remove the saved password';

  @override
  String get integPanelConfigDatabase => 'Database';

  @override
  String get integPanelConfigDatabasePlaceholder => 'postgres';

  @override
  String get integPanelConfigEnabled => 'Collect metrics from this instance';

  @override
  String get integPanelConfigEndpoint => 'Endpoint';

  @override
  String get integPanelConfigEndpointHelp =>
      'host:port or unix:/path. Leave empty to use the discovered endpoint.';

  @override
  String get integPanelConfigEndpointHelpMssql =>
      'host:port of the SQL Server, which can also be a remote server. Leave empty to use the discovered endpoint.';

  @override
  String get integPanelConfigEndpointHelpNginx =>
      'URL of the stub_status page. Leave empty to let the agent find it.';

  @override
  String get integPanelConfigErrorsHostPort =>
      'Enter host:port or unix:/absolute/path.';

  @override
  String get integPanelConfigErrorsUrl => 'Enter an http:// or https:// URL.';

  @override
  String integPanelConfigHostToggle(String name) {
    return 'Collect $name metrics on this host';
  }

  @override
  String integPanelConfigHostToggleHelp(String name, String host) {
    return 'Turning this off disables the $name integration for every instance on $host.';
  }

  @override
  String integPanelConfigIntro(String host) {
    return 'Saved settings are sent to the agent on $host with its next check-in (within a few minutes). No SSH or restart is needed.';
  }

  @override
  String get integPanelConfigNoKey =>
      'The server has no OPENLOG_SECRETS_KEY, so passwords cannot be saved.';

  @override
  String get integPanelConfigNoSettings =>
      'No configuration needed: this integration has no settings. If the problem persists, check the service and the agent log.';

  @override
  String get integPanelConfigPassword => 'Password';

  @override
  String get integPanelConfigPasswordAgain =>
      'The endpoint changed. Enter the password again: a saved password is not sent to a new place.';

  @override
  String get integPanelConfigPasswordSet =>
      'A password is saved. Leave empty to keep it.';

  @override
  String get integPanelConfigReadOnly =>
      'Only admins and owners can change integration settings.';

  @override
  String get integPanelConfigSave => 'Save and send to agent';

  @override
  String get integPanelConfigUsername => 'Username';

  @override
  String integPanelManualIntro(String path, String host) {
    return 'Alternatively, add this to $path on $host and restart the agent:';
  }

  @override
  String get integPanelManualTitle => 'Manual configuration (config.yaml)';

  @override
  String get integSettingHost => 'For';

  @override
  String get integSettingIntegration => 'Integration';

  @override
  String get integSettingTitle => 'Integration setting';

  @override
  String get integSettingsEmpty =>
      'No settings yet: the agents use what they discover.';

  @override
  String get integSettingsHint =>
      'A setting for all hosts is the default. One for a host comes after it, and the most specific one wins.';

  @override
  String get integSettingsNew => 'New setting';

  @override
  String get integSettingsOpenHint =>
      'Endpoints and credentials for all hosts or for one.';

  @override
  String get integSettingsTitle => 'Integration settings';

  @override
  String integrationConflict(String message) {
    return 'A setting for this scope already exists: $message';
  }

  @override
  String storageShedOn(int start, int stop) {
    return 'Old data is deleted to make room: starts above $start%, stops below $stop%.';
  }

  @override
  String get storageShedOff => 'No data is deleted to make room.';

  @override
  String storageConfiguredBy(String who, String when) {
    return '$who set these levels ($when).';
  }

  @override
  String get storageLevelsOnWeb => 'The levels are changed on the web.';

  @override
  String get diskRemoteNote =>
      'Only local disks are measured. Object storage and the cache in front of it report a placeholder size, so a percentage there would mean nothing.';

  @override
  String get diskSettingsWarnPercent => 'Warning level';

  @override
  String get diskSettingsHighPercent => 'Critical level';

  @override
  String get diskSettingsHysteresis => 'Recovery margin';

  @override
  String get diskSourcesDefault => 'Built-in';

  @override
  String get diskSourcesConfigured => 'Set here';

  @override
  String diskBuiltIn(String value) {
    return 'Built-in: $value';
  }

  @override
  String get diskUseDefault => 'Built-in';

  @override
  String get diskSave => 'Save';

  @override
  String get diskReset => 'Use the built-in levels';

  @override
  String diskSaved(String seconds) {
    return 'Saved. It applies within $seconds s, at the next check.';
  }

  @override
  String get diskInvalid => 'Enter whole numbers.';

  @override
  String get diskOrder =>
      'The warning level has to stay below the critical level.';

  @override
  String get diskAlertsTitle => 'Reporting levels';

  @override
  String get diskAlertsDescription =>
      'When a disk is called filling or critical. These delete nothing.';

  @override
  String get diskShedTitle => 'Automatic deletion';

  @override
  String get diskShedDescription =>
      'What openlog gives up when a disk fills anyway.';

  @override
  String get diskShedWarning =>
      'This deletes telemetry permanently and cannot be undone. Retention keeps data for a fixed number of days, which cannot keep a disk from filling when traffic grows; with this on, openlog gives up the oldest day instead of running out of space.';

  @override
  String get diskShedEnable =>
      'Delete the oldest day when a disk passes the level below';

  @override
  String get diskShedCurrentlyOff => 'currently off';

  @override
  String get diskShedSettingsShedStartPercent => 'Start deleting at';

  @override
  String get diskShedSettingsShedStopPercent => 'Stop deleting at';

  @override
  String get diskShedSettingsShedMinPartitions => 'Days always kept, per table';

  @override
  String get diskShedSettingsShedMaxDropsPerRun =>
      'Days deleted per check, at most';

  @override
  String get diskShedStopOrder =>
      'The level deletion stops at has to be below the level it starts at.';

  @override
  String diskShedBelowHigh(String high) {
    return 'Deletion cannot start below the critical level ($high%): data must not disappear while the disk is still reported as healthy.';
  }

  @override
  String get diskShedOrderTitle => 'What is given up, in order:';

  @override
  String get diskShedOrderProfiles => 'Profiles';

  @override
  String get diskShedOrderExemplars => 'Metric exemplars';

  @override
  String get diskShedOrderTraces =>
      'Traces: spans and the trace index together';

  @override
  String get diskShedOrderSessionSamples => 'Database session samples';

  @override
  String get diskShedOrderLogs => 'Logs';

  @override
  String get diskShedOrderQueryStats => 'Database query statistics and plans';

  @override
  String get diskShedOrderRawMetrics => 'Raw metrics';

  @override
  String get diskShedNever =>
      'Never deleted: the minute-resolution metric rollup, usage and billing, the APM rollups, and every inventory, alert and vulnerability table.';

  @override
  String get diskHint =>
      'A disk is reported once when it reaches a level, and not again until it has fallen the recovery margin below it. Retention is set per signal and bounds how old the data gets, not how much of it there is.';

  @override
  String get diskChange => 'Change the levels';

  @override
  String get diskResetBody =>
      'Every level goes back to its built-in value, and automatic deletion is off.';

  @override
  String get diskShedConfirmTitle => 'Let openlog delete telemetry?';

  @override
  String get savedViewNothingToApply =>
      'This view carries nothing this screen can apply.';

  @override
  String get rangeTitle => 'Time range';

  @override
  String get range15m => 'Last 15 minutes';

  @override
  String get range1h => 'Last hour';

  @override
  String get range6h => 'Last 6 hours';

  @override
  String get range24h => 'Last 24 hours';

  @override
  String get range7d => 'Last 7 days';

  @override
  String get rangeCustom => 'Custom range';

  @override
  String get rangeFrom => 'From';

  @override
  String get rangeTo => 'To';

  @override
  String get rangeInvalid => 'From must be before to.';

  @override
  String get rangeApply => 'Apply';

  @override
  String get range15mShort => '15m';

  @override
  String get range1hShort => '1h';

  @override
  String get range6hShort => '6h';

  @override
  String get range24hShort => '24h';

  @override
  String get range7dShort => '7d';

  @override
  String get refreshNow => 'Refresh now';

  @override
  String get refreshAuto => 'Auto refresh';

  @override
  String get refreshAutoFixedWindow => 'Auto refresh is off for a fixed window';

  @override
  String get refreshOff => 'Off';

  @override
  String get logDetailTitle => 'Log details';

  @override
  String get logDetailFields => 'Fields';

  @override
  String get logDetailJson => 'JSON';

  @override
  String get logDetailSearch => 'Filter fields…';

  @override
  String get logDetailNoFields => 'No matching field';

  @override
  String get logDetailBody => 'Message';

  @override
  String get logDetailFilterIn => 'Filter for this value';

  @override
  String get logDetailFilterOut => 'Exclude this value';

  @override
  String get logDetailCopy => 'Copy value';

  @override
  String get logDetailCopied => 'Copied';

  @override
  String get logDetailCopyBody => 'Copy the message';

  @override
  String get logDetailCopyJson => 'Copy the record';

  @override
  String logDetailFilterAdded(String label) {
    return 'Condition added: $label';
  }

  @override
  String get logDetailValueTooLong =>
      'A value longer than 1024 bytes cannot be used in a filter.';

  @override
  String get logOpenTrace => 'Open the trace';

  @override
  String get logOpenSpan => 'Open the span';

  @override
  String get logsNoSeverity => 'no severity';

  @override
  String get logColumns => 'Columns';

  @override
  String get logColumnsPick => 'Add or remove a column';

  @override
  String get logColumnsReset => 'Reset';

  @override
  String get logColumnsApply => 'Apply';

  @override
  String get logOrderNewest => 'Newest';

  @override
  String get logOrderOldest => 'Oldest';

  @override
  String get logDetailAddColumn => 'Add as a column';

  @override
  String get logDetailRemoveColumn => 'Remove the column';

  @override
  String logDetailColumnAdded(String key) {
    return 'Column added: $key';
  }

  @override
  String logDetailColumnRemoved(String key) {
    return 'Column removed: $key';
  }

  @override
  String get traceSpanFromLog => 'the log\'s span';

  @override
  String logDetailPosition(int index, int total) {
    return '$index / $total';
  }

  @override
  String get logDetailPrev => 'Previous record';

  @override
  String get logDetailNext => 'Next record';

  @override
  String get rumTabOverview => 'Overview';

  @override
  String get rumTabPages => 'Pages';

  @override
  String get rumTabSessions => 'Sessions';

  @override
  String get rumTabReleases => 'Releases';

  @override
  String get rumTabFunnel => 'Funnel';

  @override
  String get rumTabCrashes => 'Crashes';

  @override
  String get rumTabAnalytics => 'Analytics';

  @override
  String get rumServerTooOld =>
      'This server\'s openlog is too old for this. Update the server to see it here.';

  @override
  String get rumCrashesEmpty =>
      'No crashes in this range. Crash capture is off by default in the SDKs.';

  @override
  String rumCrashesSummary(String sessions, String version, String when) {
    return '$sessions sessions · last on $version · $when';
  }

  @override
  String get rumCrashesStack => 'Stack';

  @override
  String rumCrashesMissingSymbols(String what) {
    return 'No symbols uploaded for: $what';
  }

  @override
  String get rumCrashKindUncaught => 'Uncaught exception';

  @override
  String get rumCrashKindSignal => 'Signal';

  @override
  String get rumCrashKindAnr => 'Not responding';

  @override
  String get rumCrashKindOom => 'Out of memory';

  @override
  String get rumSortApp => 'Application';

  @override
  String get rumSortEnvironment => 'Environment';

  @override
  String get rumSortLastSeen => 'Last seen';

  @override
  String get rumSortFirstSeen => 'First seen';

  @override
  String get rumSortVersion => 'Version';

  @override
  String get rumSortCrashFree => 'Crash-free';

  @override
  String get rumReleaseNoVersions =>
      'No version carried sessions in this range.';

  @override
  String get rumReleaseNoDeployments => 'No deployment was seen in this range.';

  @override
  String get rumReleaseNoCrashCapture => 'This version cannot report crashes.';

  @override
  String get analyticsPeriodLabel => 'Period';

  @override
  String analyticsLastDays(int days) {
    return 'Last $days days';
  }

  @override
  String analyticsComparedWith(String from, String to) {
    return 'Compared with $from to $to. Complete days, in UTC.';
  }

  @override
  String get analyticsPreviousPartial =>
      'This application has no data from the start of the previous period, so a rise may only mean it started reporting since.';

  @override
  String get analyticsNoChange => 'No change';

  @override
  String get analyticsFromNothing => '(new)';

  @override
  String get analyticsNewUsers => 'New users';

  @override
  String get analyticsAvgDailyUsers => 'Average daily users';

  @override
  String get analyticsPageViews => 'Page views';

  @override
  String get analyticsDau => 'DAU';

  @override
  String get analyticsWau => 'WAU';

  @override
  String get analyticsMau => 'MAU';

  @override
  String get analyticsStickiness => 'DAU / MAU';

  @override
  String get analyticsActivityChart => 'Active users';

  @override
  String get analyticsRetention => 'Retention';

  @override
  String get analyticsCohort => 'First seen';

  @override
  String get analyticsSize => 'People';

  @override
  String get analyticsGrainLabel => 'Per';

  @override
  String get analyticsGrainDay => 'Day';

  @override
  String get analyticsGrainWeek => 'Week';

  @override
  String get analyticsGrainMonth => 'Month';

  @override
  String analyticsPeriodDay(int n) {
    return 'Day $n';
  }

  @override
  String analyticsPeriodWeek(int n) {
    return 'Week $n';
  }

  @override
  String analyticsPeriodMonth(int n) {
    return 'Month $n';
  }

  @override
  String get analyticsEvents => 'Events';

  @override
  String get analyticsEventName => 'Event';

  @override
  String get analyticsCount => 'Count';

  @override
  String get analyticsSessions => 'Sessions';

  @override
  String get analyticsUsers => 'Users';

  @override
  String get analyticsAcquisition => 'Traffic sources';

  @override
  String get analyticsBy => 'By';

  @override
  String get analyticsAudience => 'Audience';

  @override
  String get analyticsAudienceCountry => 'Country';

  @override
  String get analyticsAudienceDevice => 'Device type';

  @override
  String get analyticsAudienceModel => 'Device model';

  @override
  String get analyticsAudienceOs => 'Operating system';

  @override
  String get analyticsAudienceBrowser => 'Browser';

  @override
  String get analyticsAudienceVersion => 'App version';

  @override
  String get analyticsUnknown => '(unknown)';

  @override
  String get analyticsNoCountry =>
      'This server records no country yet. Set OPENLOG_RUM_GEOIP_DB or OPENLOG_RUM_GEO_HEADER: see the product analytics guide.';

  @override
  String get analyticsSourceReferrer => 'Referrer';

  @override
  String get analyticsSourceSource => 'Source';

  @override
  String get analyticsSourceMedium => 'Medium';

  @override
  String get analyticsSourceCampaign => 'Campaign';

  @override
  String get analyticsDirect => '(direct)';

  @override
  String get analyticsNoRows => 'Nothing in the last 30 days.';

  @override
  String get analyticsSamplingChanged =>
      'The key\'s sampling rate changed in this range, so part of the drop is people leaving the sample rather than the product.';

  @override
  String get analyticsNotCollecting =>
      'No visitors are being recognised for this application. Set Analytics to \"Visitors\" on its key under Settings → Browser keys, and use an SDK version that supports it.';

  @override
  String get rumPagesEmpty => 'No page views in this range.';

  @override
  String get rumPageViews => 'Views';

  @override
  String get rumPageMax => 'Slowest';

  @override
  String get rumPageTtfb => 'TTFB';

  @override
  String get rumPageSort => 'Sort';

  @override
  String get rumPageSortViews => 'Most viewed';

  @override
  String get rumPageSortSlowest => 'Most time consuming';

  @override
  String get rumPageSortAvg => 'Slowest on average';

  @override
  String get rumPageTitle => 'Page';

  @override
  String get rumPageLoad => 'Load time';

  @override
  String get rumPageVitals => 'Core Web Vitals of this page';

  @override
  String rumVitalThresholds(String good, String poor) {
    return 'Good ≤ $good · poor > $poor';
  }

  @override
  String rumVitalHeadroom(String amount) {
    return '$amount of headroom';
  }

  @override
  String rumVitalOver(String amount) {
    return '$amount over the threshold';
  }

  @override
  String rumVitalCount(int count) {
    return '$count measurements';
  }

  @override
  String get rumSessionsEmpty => 'No sessions in this range.';

  @override
  String get rumSessionTitle => 'Session';

  @override
  String get rumSessionStarted => 'Started';

  @override
  String get rumSessionDuration => 'Duration';

  @override
  String get rumSessionPageViews => 'Page views';

  @override
  String get rumSessionEntry => 'Entry route';

  @override
  String get rumSessionExit => 'Exit route';

  @override
  String get rumSessionDevice => 'Device';

  @override
  String get rumSessionUser => 'User';

  @override
  String get rumSessionCountry => 'Country';

  @override
  String get rumSessionTimeline => 'Timeline';

  @override
  String get rumSessionTimelineEmpty =>
      'The events of this session went with the 7-day trace retention; its summary and trace link remain.';

  @override
  String get rumSessionOpenTrace => 'Open the session\'s newest trace';

  @override
  String get rumEventPageView => 'page view';

  @override
  String get rumEventVital => 'vital';

  @override
  String get rumEventError => 'error';

  @override
  String get rumEventResource => 'resource';

  @override
  String get rumReleasesEmpty => 'No versions or deployments in this range.';

  @override
  String get rumReleaseVersions => 'Versions';

  @override
  String get rumReleaseDeployments => 'Deployments';

  @override
  String get rumReleaseCrashFree => 'Error-free';

  @override
  String get rumReleaseSessions => 'Sessions';

  @override
  String get rumReleaseErrorSessions => 'With errors';

  @override
  String get rumReleaseNoSessions => 'no sessions';

  @override
  String get rumReleaseNoVersion => '(no version)';

  @override
  String get rumReleaseInitial => 'initial';

  @override
  String get rumReleaseRollback => 'rollback';

  @override
  String get rumReleaseRetention =>
      'Deployments reach back 30 days while sessions stop at the 7-day trace retention: an older version is listed with no sessions.';

  @override
  String get rumFunnelSteps => 'Steps (in order, comma separated)';

  @override
  String get rumFunnelHint =>
      'Steps are custom events your application sends itself. Between two and six, in the order you expect them.';

  @override
  String get rumFunnelWindow => 'Within';

  @override
  String get rumFunnelApply => 'Apply';

  @override
  String get rumFunnelNeedSteps =>
      'Enter at least two steps to see the funnel.';

  @override
  String rumFunnelSessions(String count) {
    return '$count sessions';
  }

  @override
  String rumFunnelDropped(int share) {
    return '$share% lost';
  }

  @override
  String rumFunnelCompletion(int share, String count, String window) {
    return '$share% of the $count sessions that did the first step reached the last one within $window.';
  }

  @override
  String get updateMsgModeOff =>
      'updates are disabled (OPENLOG_UPDATER_MODE=off)';

  @override
  String get updateMsgUpdateAvailable =>
      '%version% is available on channel %channel%';

  @override
  String get updateMsgUpdateAvailableNotify =>
      '%version% is available on channel %channel% (notify mode: nothing is installed)';

  @override
  String get updateMsgWaitingForWindow =>
      'waiting for the maintenance window to install %version%';

  @override
  String get updateMsgUpdated => 'updated %from% → %to%';

  @override
  String get updateMsgRolledBack =>
      'update to %to% failed and was rolled back to %from%';

  @override
  String get updateMsgRollbackFailed =>
      'update to %to% failed and the rollback to %from% failed: manual action required';

  @override
  String get updateMsgFailedBeforeChange =>
      'update to %to% failed before services were changed';

  @override
  String get updateMsgUpToDateNewest =>
      '%version% is the newest release on channel %channel%';

  @override
  String get updateMsgUpToDateNoEligible =>
      'no eligible release newer than %version%: %details%';

  @override
  String get updateMsgRequestModeOff =>
      'updates are disabled (OPENLOG_UPDATER_MODE=off)';

  @override
  String get updateMsgRequestNotInstallable =>
      '%version% is not installable: %reason%';

  @override
  String get updateMsgRequestTargetChanged =>
      'the release to install is now %version%, not the requested %requested%: check again and confirm the new version';

  @override
  String get updateMsgRequestOutsideWindow =>
      'outside the maintenance window: confirm installing outside the window to update now';

  @override
  String get updateMsgRequestInterrupted =>
      'interrupted: openlog-updater restarted while handling the request';

  @override
  String get updateMsgRequestExpired =>
      'not picked up by openlog-updater within 15m (is an updater with request support running?)';

  @override
  String get updateFixRun => 'Run this on the server that openlog runs on:';

  @override
  String get updateFixKeeps =>
      'Your settings, passwords and data stay as they are. The compose files are replaced by those of the newest version.';

  @override
  String get updateFixRestarts =>
      'Containers whose definition changed are recreated. For a few minutes, longer on a slow disk, openlog may not answer; agents keep what they collected and send it afterwards.';

  @override
  String updateFixRestartsSome(String services) {
    return 'These containers are recreated: $services. For a few minutes, longer on a slow disk, openlog does not answer; agents keep what they collected and send it afterwards.';
  }

  @override
  String get updateFixOtherDirectory =>
      'If openlog is not installed in /opt/openlog-server, add \"-s -- --dir YOUR_DIRECTORY\" at the end.';

  @override
  String get updateFixInDirectory =>
      'Run it in the directory that holds docker-compose.yml.';

  @override
  String get updateFixGone => 'This notice goes away at the next check.';

  @override
  String get updateMsgComposeOutdated =>
      'the compose files (%files_version%) are older than the running version %running_version%: settings and volumes added since then do not reach the containers';

  @override
  String get updateMsgComposeOutdatedBundle =>
      'the compose files (%files_version%) are older than the running version %running_version%: settings and volumes added since then do not reach the containers';

  @override
  String get updateMsgComposeChangesPending =>
      'the compose files of %version% change %services% (volumes, ports, limits, mounted files), and the running containers do not have that yet. In automatic mode the updater applies it in the maintenance window, except to itself';

  @override
  String get updateMsgComposeApplyFailed =>
      'the compose files of %version% change %services%. This could not be applied, and the previous compose files are back: %reason%';

  @override
  String get updateMsgUpdaterOutdated =>
      'openlog-updater %updater_version% is older than the running version %running_version%: its improvements do not apply until its container is recreated';

  @override
  String get updateMsgUpdaterOutdatedBundle =>
      'openlog-updater %updater_version% is older than the running version %running_version%: re-run install-server.sh to recreate it';

  @override
  String get updateMsgUpdaterOutdatedKubernetes =>
      'the openlog-updater CronJob %updater_version% is older than the running version %running_version%: upgrade the Helm release with image.tag=%running_version%';

  @override
  String get updateMsgUpdaterSelfUpdateFailed =>
      'openlog-updater could not replace itself with %version% and keeps running its previous version: %reason%';

  @override
  String get settingsTabVersion => 'Version';

  @override
  String get versionRunning => 'Running';

  @override
  String get versionBuilt => 'built';

  @override
  String get versionCheck => 'Update check';

  @override
  String get versionCheckEnabled => 'enabled';

  @override
  String get versionCheckDisabled => 'disabled';

  @override
  String get versionCheckFailed => 'failed';

  @override
  String get versionLatest => 'Latest release';

  @override
  String get versionUpToDate => 'Up to date';

  @override
  String get versionChecked => 'checked';

  @override
  String get versionUpdater => 'Updater';

  @override
  String get versionNoUpdater => 'No updater reports to this installation.';

  @override
  String get versionMode => 'mode';

  @override
  String get versionTarget => 'target';

  @override
  String get versionSteps => 'Steps';

  @override
  String get versionFinished => 'finished';

  @override
  String versionFrom(String version) {
    return 'from $version';
  }

  @override
  String get versionWindow => 'Maintenance window';

  @override
  String get versionWindowAnyTime => 'any time';

  @override
  String get versionWindowOpen => 'open now';

  @override
  String get versionWindowNext => 'next opening';

  @override
  String get versionRequest => 'Last request';

  @override
  String versionRequestApply(String version) {
    return 'install $version';
  }

  @override
  String get versionRequestCheck => 'check';

  @override
  String versionRequestedBy(String email) {
    return 'by $email';
  }

  @override
  String get versionCheckNow => 'Check now';

  @override
  String get versionUpdateNow => 'Update now';

  @override
  String versionConfirmTitle(String version) {
    return 'Install $version?';
  }

  @override
  String get versionConfirmBody =>
      'The updater backs up, pulls the images and recreates the containers. The API is unavailable for a moment while it does.';

  @override
  String get versionIgnoreWindow => 'Install outside the maintenance window';

  @override
  String get versionConfirm => 'Install';

  @override
  String get versionQueued =>
      'Request queued; follow it in the updater\'s state.';

  @override
  String get updateForbidden => 'Your role may not ask for updates.';

  @override
  String get updateStateOff => 'Off';

  @override
  String get updateStateError => 'Error';

  @override
  String get updateStateUpToDate => 'Up to date';

  @override
  String get updateStateAvailable => 'Update available';

  @override
  String get updateStateWaitingForWindow => 'Waiting for the window';

  @override
  String get updateStateUpdating => 'Updating';

  @override
  String get updateStateSucceeded => 'Succeeded';

  @override
  String get updateStateFailed => 'Failed';

  @override
  String get updateStateRolledBack => 'Rolled back';

  @override
  String get updateStateRollbackFailed => 'Rollback failed';

  @override
  String get updateStepSelfUpdate => 'Updater self-update';

  @override
  String get updateStepBackup => 'Backup';

  @override
  String get updateStepPull => 'Pull images';

  @override
  String get updateStepComposeBundle => 'Compose files';

  @override
  String get updateStepMigrate => 'Migration';

  @override
  String get updateStepRecreate => 'Recreate';

  @override
  String get updateStepRollout => 'Rollout';

  @override
  String get updateStepHealth => 'Health check';

  @override
  String get updateStepRollback => 'Rollback';

  @override
  String get updateStepCleanup => 'Cleanup';

  @override
  String get updateStepFollowers => 'Helpers';

  @override
  String get updateStepContractMigrate => 'Contract migration';

  @override
  String get updateStepComposeApply => 'Apply compose changes';

  @override
  String get versionRequestPending => 'Queued';

  @override
  String get versionRequestExpired => 'Expired';

  @override
  String get rumSessionsNote =>
      'A session is a visit, not a person: the id is random, per tab, and expires with it.';

  @override
  String get limitsTitle => 'Query limits';

  @override
  String get limitsDescription =>
      'ClickHouse limits applied to every query and alert evaluation of this organization. Queries over a limit fail with a clear error instead of slowing down everyone.';

  @override
  String get limitsSettingsMaxMemoryUsage => 'Memory per query';

  @override
  String get limitsSettingsMaxRowsToRead => 'Rows read per query';

  @override
  String get limitsSettingsMaxBytesToRead => 'Bytes read per query';

  @override
  String get limitsSourcesDefault => 'Server default';

  @override
  String get limitsSourcesPlan => 'Plan';

  @override
  String get limitsSourcesOrganization => 'Organization';

  @override
  String get limitsSourcesEnvironment => 'Server override';

  @override
  String limitsLayers(String defaults, String plan) {
    return 'Server default $defaults · plan $plan';
  }

  @override
  String get limitsUnlimited => 'Not limited';

  @override
  String get limitsInherit => 'Inherit (empty)';

  @override
  String get limitsSave => 'Save limits';

  @override
  String get limitsReset => 'Use plan and server defaults';

  @override
  String limitsSaved(String seconds) {
    return 'Saved. All servers apply it within $seconds s.';
  }

  @override
  String get limitsInvalid =>
      'Enter whole numbers of 0 or more (bytes or rows), or leave a field empty to inherit.';

  @override
  String get limitsReadOnly =>
      'Only organization owners (or openlog operators in SaaS mode) can change these limits.';

  @override
  String get limitsEnvironmentNote =>
      'The server configuration (OPENLOG_QUERY_TENANT_LIMITS) overrides the limits of this organization, so changes here have no effect until it is removed.';

  @override
  String get limitsHint =>
      'Order: server default < plan < organization < server override. 0 means openlog does not set the limit.';

  @override
  String get limitsChange => 'Change the limits';

  @override
  String get limitsResetBody => 'The limits of this organization are removed.';

  @override
  String get planTitle => 'Plan assignment (operator)';

  @override
  String get planDescription =>
      'Visible to openlog operators (OPENLOG_SUPERADMIN_EMAILS). Assigns a plan and organization-specific limits; the change is written to the audit log.';

  @override
  String get planPlan => 'Plan';

  @override
  String get planNote => 'Note';

  @override
  String get planOverrides => 'Overrides (JSON)';

  @override
  String get planSave => 'Save plan';

  @override
  String get planSaved => 'Plan saved.';

  @override
  String get planInvalidJson => 'Overrides must be a JSON object.';

  @override
  String get planOverridesHint =>
      'A value that is not in it stays as the plan has it. Names as in the plan: hosts, users, ingest_gb_month, retention_days.';

  @override
  String get planAssign => 'Plan assignment';

  @override
  String get planDefault => 'default';

  @override
  String planUpdatedBy(String who, String when) {
    return 'Last changed by $who, $when';
  }

  @override
  String get usageExportCsv => 'Export CSV';

  @override
  String get usageExportJson => 'Export JSON';

  @override
  String get usageQueryCpu => 'Query CPU';

  @override
  String get usageExportTitle => 'Export';

  @override
  String get saasSuspended =>
      'This organization is suspended: it is read-only and new data is rejected. You can still sign in and export your data. Contact openlog support.';

  @override
  String saasTrial(String plan, String date) {
    return 'Your $plan trial ends $date.';
  }

  @override
  String get usageDailyTitle => 'Day by day';

  @override
  String get usageDailyEmpty => 'No usage recorded in this period yet.';

  @override
  String get usageDailyPeak => 'busiest day';

  @override
  String get usageDailyAverage => 'daily average';

  @override
  String get usageTopTitle => 'Storing the most';

  @override
  String get usageTopByService => 'Services';

  @override
  String get usageTopByHost => 'Hosts';

  @override
  String get usageTopEmpty => 'Nothing stored in this period.';

  @override
  String get usageQuotaTitle => 'Quota';

  @override
  String get usageQuotaBlocked => 'Ingest is blocked: the quota is full.';

  @override
  String usageQuotaEvaluated(String when) {
    return 'evaluated $when';
  }

  @override
  String get usageQuotaNotEvaluated => 'Not evaluated yet.';

  @override
  String get usageLimitsTitle => 'Query limits';

  @override
  String get usageLimitsMemory => 'Memory per query';

  @override
  String get usageLimitsRows => 'Rows read';

  @override
  String get usageLimitsBytes => 'Bytes read';

  @override
  String get usageLimitsSeconds => 'Seconds';

  @override
  String get usageLimitsResult => 'Result rows';

  @override
  String get usageLimitsConcurrent => 'Concurrent queries';

  @override
  String usageLimitsFrom(String layer) {
    return 'from $layer';
  }

  @override
  String get vulnCatalogTitle => 'Advisory catalog';

  @override
  String get vulnCatalogNever =>
      'The advisory feed has never synced: an empty list here means nothing was checked, not that nothing was found.';

  @override
  String vulnCatalogSynced(String count, int ecosystems, String when) {
    return '$count advisories, $ecosystems ecosystems · synced $when';
  }

  @override
  String get vulnCatalogUnavailable =>
      'This installation does not keep an advisory catalog.';

  @override
  String vulnCatalogSourceError(String source, String error) {
    return '$source: $error';
  }

  @override
  String get settingsTabStatus => 'Status';

  @override
  String get incidentsIncidentStatusInvestigating => 'Investigating';

  @override
  String get incidentsIncidentStatusIdentified => 'Identified';

  @override
  String get incidentsIncidentStatusMonitoring => 'Monitoring';

  @override
  String get incidentsIncidentStatusResolved => 'Resolved';

  @override
  String get incidentsIncidentStatusScheduled => 'Scheduled';

  @override
  String get incidentsIncidentStatusInProgress => 'In progress';

  @override
  String get incidentsIncidentStatusCompleted => 'Completed';

  @override
  String get incidentsImpactNone => 'No impact';

  @override
  String get incidentsImpactMinor => 'Minor impact';

  @override
  String get incidentsImpactMajor => 'Major impact';

  @override
  String get incidentsImpactCritical => 'Critical impact';

  @override
  String get incidentsKindIncident => 'Incident';

  @override
  String get incidentsKindMaintenance => 'Maintenance';

  @override
  String get incidentsAdminTitle => 'Status page incidents';

  @override
  String get incidentsAdminDescription =>
      'Publish incidents and maintenance windows on the public status page. Component health and uptime come from automatic checks.';

  @override
  String get incidentsFieldKind => 'Type';

  @override
  String get incidentsFieldTitle => 'Title';

  @override
  String get incidentsFieldStatus => 'Status';

  @override
  String get incidentsFieldImpact => 'Impact';

  @override
  String get incidentsFieldComponents => 'Affected components';

  @override
  String get incidentsFieldMessage => 'Message';

  @override
  String get incidentsCreate => 'Publish';

  @override
  String get incidentsPostUpdate => 'Post update';

  @override
  String get incidentsDelete => 'Delete';

  @override
  String get incidentsEmpty => 'No incidents or maintenance windows yet.';

  @override
  String get incidentsFieldStart => 'Starts';

  @override
  String get incidentsFieldEnd => 'Ends (maintenance)';

  @override
  String get incidentsNow => 'Now';

  @override
  String get incidentsNoEnd => 'Not set';

  @override
  String get incidentsNew => 'New incident or maintenance';

  @override
  String get incidentsManage => 'Manage incidents';

  @override
  String get incidentsDeleteBody =>
      'It disappears from the public status page, with all its updates.';

  @override
  String get incidentsClear => 'Clear';

  @override
  String get orgDelTitle => 'Organization deletion';

  @override
  String get orgDelDescription =>
      'Soft-deletes the organization: members lose access and license keys stop working at once; all data is deleted permanently when the grace period ends. Written to the installation audit log.';

  @override
  String get orgDelSchedule => 'Schedule deletion';

  @override
  String orgDelWarning(String name) {
    return '$name will be deleted permanently after the grace period. The owners are notified by e-mail.';
  }

  @override
  String get orgDelImmediate => 'Delete immediately (skip the grace period)';

  @override
  String get orgDelImmediateWarning =>
      'The deletion job starts at its next run; the deletion can no longer be cancelled once it has started.';

  @override
  String orgDelConfirmTenant(String tenant) {
    return 'Type the tenant id ($tenant) to confirm';
  }

  @override
  String get orgDelConfirmSchedule => 'Schedule deletion';

  @override
  String get orgDelConfirmImmediate => 'Delete immediately';

  @override
  String get orgDelScheduled =>
      'Scheduled for deletion; permanent deletion after';

  @override
  String get orgDelDeleting =>
      'Deletion in progress since the grace period ended';

  @override
  String get orgDelInitiator => 'Requested by';

  @override
  String get orgDelInitiatorsOwner => 'Owner';

  @override
  String get orgDelInitiatorsOperator => 'Operator';

  @override
  String get orgDelInitiatorsSelf => 'Account holder';

  @override
  String get orgDelRequested => 'Requested';

  @override
  String get orgDelReasonLabel => 'Reason';

  @override
  String get orgDelLastError => 'Last error';

  @override
  String get orgDelCancel => 'Cancel deletion';

  @override
  String get orgDelConfirmCancel => 'Confirm cancellation';

  @override
  String get orgDelNotCancellable =>
      'The deletion has started and can no longer be cancelled.';

  @override
  String get orgDelHistory => 'Earlier deletion requests';

  @override
  String get orgDelStatusScheduled => 'Scheduled';

  @override
  String get orgDelStatusCancelled => 'Cancelled';

  @override
  String get orgDelStatusDeleting => 'Deleting';

  @override
  String get orgDelStatusCompleted => 'Completed';

  @override
  String get orgDelCertificates => 'Deletion certificates';

  @override
  String get orgDelNoCertificates =>
      'No deletion certificates for this tenant.';

  @override
  String get orgDelVerified => 'verified';

  @override
  String get orgDelUnverified => 'not verified';

  @override
  String orgDelRows(String postgres, String clickhouse) {
    return '$postgres PostgreSQL rows · $clickhouse ClickHouse rows';
  }

  @override
  String get orgDelReason =>
      'Reason (written to the organization\'s audit log)';

  @override
  String get orgDelReasonShort => 'At least 3 characters.';

  @override
  String get statusOverall => 'Overall';

  @override
  String get statusComponents => 'Components';

  @override
  String get statusIncidents => 'Incidents';

  @override
  String get statusMaintenance => 'Maintenance';

  @override
  String get statusNoIncidents => 'No incidents in the recorded history.';

  @override
  String statusUptime(String value) {
    return '$value% in 90 days';
  }

  @override
  String statusCheckedAt(String when) {
    return 'checked $when';
  }

  @override
  String get statusUnavailable =>
      'This installation does not publish a status page.';

  @override
  String get statusOperational => 'Operational';

  @override
  String get statusDegraded => 'Degraded';

  @override
  String get statusPartial => 'Partial outage';

  @override
  String get statusMajor => 'Major outage';

  @override
  String get statusUnknown => 'Unknown';

  @override
  String get statusComponentIngest => 'Ingest';

  @override
  String get statusComponentQueryApi => 'Query API';

  @override
  String get statusComponentAlerting => 'Alerting';

  @override
  String get statusComponentProcessing => 'Processing';

  @override
  String get dashboardsAddWidget => 'Add widget';

  @override
  String get dashboardsColumnsActions => 'Actions';

  @override
  String get dashboardsColumnsName => 'Name';

  @override
  String get dashboardsColumnsOwner => 'Created by';

  @override
  String get dashboardsColumnsUpdated => 'Updated';

  @override
  String get dashboardsColumnsVisibility => 'Visibility';

  @override
  String get dashboardsColumnsWidgets => 'Content';

  @override
  String get dashboardsConflict =>
      'This dashboard was changed meanwhile. Reload it to see the latest version (your last change is discarded).';

  @override
  String get dashboardsCopySuffix => '(copy)';

  @override
  String get dashboardsCreate => 'New dashboard';

  @override
  String get dashboardsCreateTitle => 'New dashboard';

  @override
  String get dashboardsDefaultPage => 'Page 1';

  @override
  String get dashboardsDelete => 'Delete';

  @override
  String get dashboardsDeleteBody =>
      'Its widgets, versions, share links and reports are deleted with it. This cannot be undone.';

  @override
  String dashboardsDeleteTitle(String name) {
    return 'Delete $name?';
  }

  @override
  String get dashboardsDoneEditing => 'Done';

  @override
  String get dashboardsDuplicate => 'Duplicate';

  @override
  String get dashboardsEdit => 'Edit';

  @override
  String get dashboardsEmptyPage => 'This page has no widgets yet.';

  @override
  String get dashboardsExport => 'Export';

  @override
  String get dashboardsFieldsDescription => 'Description';

  @override
  String get dashboardsFieldsName => 'Name';

  @override
  String get dashboardsFieldsVisibility => 'Visibility';

  @override
  String dashboardsFiltersAdd(String value) {
    return 'Filter the dashboard by $value';
  }

  @override
  String get dashboardsFiltersClear => 'Clear filters';

  @override
  String dashboardsFiltersIgnored(String attributes) {
    return 'Filters not applied to this widget: $attributes';
  }

  @override
  String dashboardsFiltersRemove(String attribute, String value) {
    return 'Remove filter $attribute = $value';
  }

  @override
  String get dashboardsHistoryChanges => 'Changes in this version';

  @override
  String dashboardsHistoryConfirmRestore(int version) {
    return 'Save version $version as a new version';
  }

  @override
  String get dashboardsHistoryCurrent => 'Current';

  @override
  String get dashboardsHistoryDiffDescription => 'Description changed';

  @override
  String get dashboardsHistoryDiffName => 'Name changed';

  @override
  String get dashboardsHistoryDiffNone => 'No differences.';

  @override
  String dashboardsHistoryDiffPagesAdded(String names) {
    return 'Pages added: $names';
  }

  @override
  String dashboardsHistoryDiffPagesRemoved(String names) {
    return 'Pages removed: $names';
  }

  @override
  String dashboardsHistoryDiffPagesRenamed(String names) {
    return 'Pages renamed: $names';
  }

  @override
  String get dashboardsHistoryDiffVariables => 'Variables changed';

  @override
  String get dashboardsHistoryDiffVisibility => 'Visibility changed';

  @override
  String dashboardsHistoryDiffWidgetChanged(String name, String fields) {
    return '$name changed: $fields';
  }

  @override
  String dashboardsHistoryDiffWidgetsAdded(int count, String names) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count widgets added: $names',
      one: '$count widget added: $names',
    );
    return '$_temp0';
  }

  @override
  String dashboardsHistoryDiffWidgetsRemoved(int count, String names) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count widgets removed: $names',
      one: '$count widget removed: $names',
    );
    return '$_temp0';
  }

  @override
  String get dashboardsHistoryFieldsLayout => 'position or size';

  @override
  String get dashboardsHistoryFieldsMarkdown => 'text';

  @override
  String get dashboardsHistoryFieldsOptions => 'options';

  @override
  String get dashboardsHistoryFieldsPage => 'page';

  @override
  String get dashboardsHistoryFieldsQuery => 'query';

  @override
  String get dashboardsHistoryFieldsThresholds => 'thresholds';

  @override
  String get dashboardsHistoryFieldsTitle => 'title';

  @override
  String get dashboardsHistoryFieldsUnit => 'unit';

  @override
  String get dashboardsHistoryFieldsVisualization => 'visualization';

  @override
  String get dashboardsHistoryFirstVersion =>
      'This is the oldest kept version: there is nothing to compare it with.';

  @override
  String dashboardsHistoryHint(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count saved versions (the last 50 are kept). Select a version to see what changed.',
      one:
          '$count saved version (the last 50 are kept). Select a version to see what changed.',
    );
    return '$_temp0';
  }

  @override
  String get dashboardsHistoryRestore => 'Restore this version';

  @override
  String get dashboardsHistoryRestoreAction => 'Restore';

  @override
  String get dashboardsHistoryRestoreEffect =>
      'Restoring it changes the current dashboard:';

  @override
  String dashboardsHistoryRestoredFrom(int version) {
    return 'Restored from version $version';
  }

  @override
  String get dashboardsHistoryTitle => 'Version history';

  @override
  String get dashboardsHistoryUnknownAuthor => 'unknown user';

  @override
  String dashboardsHistoryVersion(int version) {
    return 'Version $version';
  }

  @override
  String get dashboardsImport => 'Import';

  @override
  String get dashboardsImportErrorsFormat =>
      'This is not an openlog dashboard export.';

  @override
  String get dashboardsImportErrorsJson => 'This is not valid JSON.';

  @override
  String get dashboardsImportFile => 'File';

  @override
  String get dashboardsImportHint =>
      'Paste an exported dashboard (JSON) or choose a file.';

  @override
  String get dashboardsImportJson => 'Dashboard JSON';

  @override
  String get dashboardsImportTitle => 'Import dashboard';

  @override
  String get dashboardsImportTooLarge => 'That file is larger than 4 MB.';

  @override
  String get dashboardsNoMatches => 'No dashboards match the search.';

  @override
  String get dashboardsPhoneEditHint =>
      'The arrows change the reading order; \"Size\" changes width and height on the web. Changes are saved automatically.';

  @override
  String get dashboardsReload => 'Reload';

  @override
  String get dashboardsReportsCreate => 'New report';

  @override
  String get dashboardsReportsDaily => 'Daily';

  @override
  String get dashboardsReportsDelete => 'Delete';

  @override
  String get dashboardsReportsDeleteBody =>
      'It is not sent any more. This cannot be undone.';

  @override
  String dashboardsReportsDeleteTitle(String name) {
    return 'Delete the report $name?';
  }

  @override
  String get dashboardsReportsDomains => 'Allowed report domains';

  @override
  String get dashboardsReportsDomainsHint =>
      'Reports may also be sent to addresses in these domains (admins and owners change this list).';

  @override
  String get dashboardsReportsEdit => 'Edit';

  @override
  String get dashboardsReportsEditTitle => 'Edit report';

  @override
  String get dashboardsReportsEnabled => 'Send this report';

  @override
  String get dashboardsReportsFrequency => 'Frequency';

  @override
  String get dashboardsReportsHint =>
      'E-mail summaries of this dashboard: widget values as tables and a link to the dashboard. Charts are not included.';

  @override
  String get dashboardsReportsLanguage => 'Language';

  @override
  String get dashboardsReportsLockVariables =>
      'Use the current variable selections';

  @override
  String get dashboardsReportsName => 'Name';

  @override
  String dashboardsReportsNext(String time) {
    return 'next $time';
  }

  @override
  String get dashboardsReportsNone => 'No scheduled reports yet.';

  @override
  String get dashboardsReportsPaused => 'Paused';

  @override
  String get dashboardsReportsRange => 'Data range';

  @override
  String dashboardsReportsRangeOf(String range) {
    return 'last $range';
  }

  @override
  String get dashboardsReportsRecipients => 'Recipients';

  @override
  String get dashboardsReportsRecipientsHint =>
      'Members of the organization or addresses in its allowed report domains, separated by commas.';

  @override
  String get dashboardsReportsRecipientsPrivate =>
      'Reports of a private dashboard can only be sent to its creator.';

  @override
  String get dashboardsReportsSave => 'Save report';

  @override
  String get dashboardsReportsSaveDomains => 'Save domains';

  @override
  String dashboardsReportsScheduleDaily(String time, String timezone) {
    return 'Daily at $time ($timezone)';
  }

  @override
  String dashboardsReportsScheduleWeekly(
    String day,
    String time,
    String timezone,
  ) {
    return 'Every $day at $time ($timezone)';
  }

  @override
  String get dashboardsReportsStatusFailed => 'Failed';

  @override
  String get dashboardsReportsStatusPartial => 'Partly sent';

  @override
  String get dashboardsReportsStatusRunning => 'Sending';

  @override
  String get dashboardsReportsStatusSent => 'Sent';

  @override
  String get dashboardsReportsStatusSkipped => 'Skipped';

  @override
  String get dashboardsReportsTime => 'Time';

  @override
  String get dashboardsReportsTimezone => 'Time zone';

  @override
  String get dashboardsReportsTitle => 'Scheduled reports';

  @override
  String get dashboardsReportsWeekday => 'Day';

  @override
  String get dashboardsReportsWeekly => 'Weekly';

  @override
  String get dashboardsSaving => 'Saving…';

  @override
  String get dashboardsSettingsAddPage => 'Add page';

  @override
  String dashboardsSettingsMoveDown(String name) {
    return 'Move $name down';
  }

  @override
  String dashboardsSettingsMoveUp(String name) {
    return 'Move $name up';
  }

  @override
  String dashboardsSettingsNewPage(int n) {
    return 'Page $n';
  }

  @override
  String dashboardsSettingsPageName(int n) {
    return 'Page $n name';
  }

  @override
  String dashboardsSettingsPageWidgets(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count widgets (deleted with the page)',
      one: '$count widget (deleted with the page)',
    );
    return '$_temp0';
  }

  @override
  String get dashboardsSettingsPages => 'Pages';

  @override
  String dashboardsSettingsRemovePage(String name) {
    return 'Remove $name';
  }

  @override
  String get dashboardsSettingsSave => 'Save settings';

  @override
  String get dashboardsSettingsTitle => 'Dashboard settings';

  @override
  String get dashboardsShareAskAdmin => 'An admin or owner can enable them.';

  @override
  String get dashboardsShareCopyOnce =>
      'Copy the link now: it is shown only once.';

  @override
  String get dashboardsShareCreate => 'New share link';

  @override
  String get dashboardsShareCreateButton => 'Create link';

  @override
  String get dashboardsShareCreated => 'Share link';

  @override
  String dashboardsShareDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count days',
      one: '$count day',
    );
    return '$_temp0';
  }

  @override
  String get dashboardsShareDisable =>
      'Disable share links for the organization';

  @override
  String get dashboardsShareDisableAction => 'Disable';

  @override
  String get dashboardsShareDisableHint =>
      'Disabling stops every share link of the organization immediately. They work again when re-enabled, unless they expired or were revoked.';

  @override
  String get dashboardsShareDisabled =>
      'Share links are disabled for this organization.';

  @override
  String get dashboardsShareEnable => 'Enable share links';

  @override
  String dashboardsShareExpires(String time) {
    return 'expires $time';
  }

  @override
  String get dashboardsShareExpiry => 'Expires after';

  @override
  String get dashboardsShareHint =>
      'Read-only links that anyone with the link can open without signing in. Widget queries run on your organization\'s data with its limits.';

  @override
  String get dashboardsShareLabel => 'Label';

  @override
  String get dashboardsShareLabelPlaceholder => 'e.g. Office TV';

  @override
  String dashboardsShareLastUsed(String time) {
    return 'last used $time';
  }

  @override
  String get dashboardsShareLinks => 'Links';

  @override
  String dashboardsShareLockedVariables(String variables) {
    return 'Locked variables: $variables';
  }

  @override
  String get dashboardsShareModeFixed => 'Fixed (the current range)';

  @override
  String get dashboardsShareModeRelative => 'Relative (moves with time)';

  @override
  String get dashboardsShareNeverUsed => 'never used';

  @override
  String get dashboardsShareNoVariables =>
      'No variable values are locked (All).';

  @override
  String get dashboardsShareNone => 'No share links yet.';

  @override
  String get dashboardsShareRange => 'Time range';

  @override
  String dashboardsShareRangeFixed(String from, String to) {
    return '$from – $to';
  }

  @override
  String dashboardsShareRangeRelative(String range) {
    return 'Last $range';
  }

  @override
  String get dashboardsShareRelativeRange => 'Relative range';

  @override
  String get dashboardsShareRevoke => 'Revoke';

  @override
  String get dashboardsShareRevokeBody =>
      'The link stops working immediately, also for people who have it open. This cannot be undone.';

  @override
  String dashboardsShareRevokeNamed(String name) {
    return 'Revoke $name';
  }

  @override
  String get dashboardsShareStatusActive => 'Active';

  @override
  String get dashboardsShareStatusExpired => 'Expired';

  @override
  String get dashboardsShareStatusRevoked => 'Revoked';

  @override
  String get dashboardsShareTitle => 'Share links';

  @override
  String get dashboardsShareUnnamed => 'Unnamed link';

  @override
  String get dashboardsSharedAll => 'All';

  @override
  String dashboardsSizeColumns(int columns) {
    return '$columns of 12 columns';
  }

  @override
  String get dashboardsSizeFull => 'Full width';

  @override
  String get dashboardsSizeHalf => 'Half';

  @override
  String get dashboardsSizeHeight => 'Height on the web';

  @override
  String get dashboardsSizeHint =>
      'A phone shows every widget in one column. Where another widget is in the way, that one moves down.';

  @override
  String get dashboardsSizeQuarter => 'A quarter';

  @override
  String dashboardsSizeRows(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count rows',
      one: '$count row',
    );
    return '$_temp0';
  }

  @override
  String get dashboardsSizeSave => 'Apply size';

  @override
  String get dashboardsSizeThird => 'A third';

  @override
  String get dashboardsSizeThreeQuarters => 'Three quarters';

  @override
  String get dashboardsSizeTitle => 'Size';

  @override
  String get dashboardsSizeTwoThirds => 'Two thirds';

  @override
  String get dashboardsSizeWidth => 'Width on the web';

  @override
  String get dashboardsUnavailable =>
      'Dashboards are not available on this server (they need OPENLOG_AUTH_MODE=postgres).';

  @override
  String get dashboardsUnitsAuto => 'Automatic';

  @override
  String get dashboardsUnitsBytes => 'Bytes';

  @override
  String get dashboardsUnitsBytesPerSec => 'Bytes per second';

  @override
  String get dashboardsUnitsMs => 'Milliseconds';

  @override
  String get dashboardsUnitsNumber => 'Number';

  @override
  String get dashboardsUnitsPercent => 'Percent (0–1)';

  @override
  String get dashboardsUnitsS => 'Seconds';

  @override
  String get dashboardsValidationName => 'Enter a name (1–200 characters).';

  @override
  String get dashboardsValidationPageName => 'Enter a page name.';

  @override
  String get dashboardsValidationVariableDuplicate =>
      'Variable names must be unique.';

  @override
  String get dashboardsValidationVariableName =>
      'Use letters, digits and _, not starting with a digit.';

  @override
  String get dashboardsVariablesAdd => 'Add variable';

  @override
  String get dashboardsVariablesDefault => 'Default (comma-separated)';

  @override
  String dashboardsVariablesHint(String syntax, String example) {
    return 'Use a variable in widget queries as $syntax, for example $example.';
  }

  @override
  String get dashboardsVariablesIncludeAll => 'Offer “All”';

  @override
  String get dashboardsVariablesLabel => 'Label';

  @override
  String get dashboardsVariablesMulti => 'Allow several values';

  @override
  String get dashboardsVariablesName => 'Name';

  @override
  String get dashboardsVariablesQuery => 'Values query';

  @override
  String dashboardsVariablesRemove(String name) {
    return 'Remove $name';
  }

  @override
  String dashboardsVariablesSelected(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count selected',
      one: '$count selected',
    );
    return '$_temp0';
  }

  @override
  String get dashboardsVariablesTitle => 'Variables';

  @override
  String get dashboardsVariablesType => 'Type';

  @override
  String get dashboardsVariablesTypesList => 'List of values';

  @override
  String get dashboardsVariablesTypesQuery => 'Query (first FACET value)';

  @override
  String get dashboardsVariablesTypesText => 'Free text';

  @override
  String get dashboardsVariablesValue => 'Value';

  @override
  String get dashboardsVariablesValues => 'Values (comma-separated)';

  @override
  String get dashboardsVisibilityOrg => 'Organization';

  @override
  String get dashboardsVisibilityPrivate => 'Private';

  @override
  String get dashboardsVisualizationsArea => 'Area';

  @override
  String get dashboardsVisualizationsBar => 'Bar';

  @override
  String get dashboardsVisualizationsBillboard => 'Billboard';

  @override
  String get dashboardsVisualizationsHeatmap => 'Heatmap';

  @override
  String get dashboardsVisualizationsLine => 'Line';

  @override
  String get dashboardsVisualizationsMarkdown => 'Text (Markdown)';

  @override
  String get dashboardsVisualizationsPie => 'Pie';

  @override
  String get dashboardsVisualizationsTable => 'Table';

  @override
  String get dashboardsWidgetAddThreshold => 'Add threshold';

  @override
  String get dashboardsWidgetAddTitle => 'Add widget';

  @override
  String get dashboardsWidgetDelete => 'Delete';

  @override
  String get dashboardsWidgetDeleteBody =>
      'The version history keeps the dashboard as it was.';

  @override
  String dashboardsWidgetDeleteTitle(String title) {
    return 'Delete $title?';
  }

  @override
  String get dashboardsWidgetDuplicate => 'Duplicate';

  @override
  String get dashboardsWidgetEdit => 'Edit';

  @override
  String get dashboardsWidgetEditTitle => 'Edit widget';

  @override
  String get dashboardsWidgetLegend => 'Show legend';

  @override
  String get dashboardsWidgetMarkdown => 'Text (Markdown)';

  @override
  String get dashboardsWidgetMarkdownHint =>
      'Headings (#), **bold**, *italic*, `code`, lists and http(s) links.';

  @override
  String dashboardsWidgetMenu(String title) {
    return 'Actions for $title';
  }

  @override
  String dashboardsWidgetMoveDown(String title) {
    return 'Move $title down';
  }

  @override
  String dashboardsWidgetMoveUp(String title) {
    return 'Move $title up';
  }

  @override
  String get dashboardsWidgetPreview => 'Preview';

  @override
  String get dashboardsWidgetQuery => 'Query';

  @override
  String dashboardsWidgetRemoveThreshold(int n) {
    return 'Remove threshold $n';
  }

  @override
  String get dashboardsWidgetSave => 'Save widget';

  @override
  String get dashboardsWidgetStacked => 'Stacked';

  @override
  String dashboardsWidgetThresholdSeverity(int n) {
    return 'Threshold $n severity';
  }

  @override
  String dashboardsWidgetThresholdValue(int n) {
    return 'Threshold $n value';
  }

  @override
  String get dashboardsWidgetThresholds => 'Thresholds';

  @override
  String get dashboardsWidgetThresholdsHint =>
      'Values at or above a threshold are highlighted; when critical is below warning, lower values are worse.';

  @override
  String get dashboardsWidgetTitle => 'Title';

  @override
  String get dashboardsWidgetUnit => 'Unit';

  @override
  String get dashboardsWidgetUntitled => 'Untitled widget';

  @override
  String get dashboardsWidgetVisualization => 'Visualization';

  @override
  String get explorerOqlUnsupportedKey =>
      'A filter or group-by key has no OQL equivalent (e.g. timestamps or JSON body fields)';

  @override
  String get explorerOqlUnsupportedRegex =>
      'Regular expression filters have no OQL equivalent';

  @override
  String get logsExplorerVolumeTitle => 'Log volume';

  @override
  String get metricsExplorerOqlUnsupportedAggregation =>
      'This aggregation has no OQL equivalent for this metric type';

  @override
  String oqlAddToDashboardAdded(String name) {
    return 'Added to $name.';
  }

  @override
  String get oqlAddToDashboardButton => 'Add to dashboard';

  @override
  String get oqlAddToDashboardDashboard => 'Dashboard';

  @override
  String get oqlAddToDashboardExisting => 'An existing dashboard';

  @override
  String get oqlAddToDashboardNew => 'A new dashboard';

  @override
  String get oqlAddToDashboardOpen => 'Open dashboard';

  @override
  String get oqlAddToDashboardPage => 'Page';

  @override
  String get oqlAddToDashboardSubmit => 'Add widget';

  @override
  String get oqlAddToDashboardTarget => 'Add to';

  @override
  String get oqlAddToDashboardTitle => 'Add to dashboard';

  @override
  String get oqlResultBucket => 'Bucket';

  @override
  String get oqlResultDelta => 'Change';

  @override
  String get oqlResultEmpty => 'No data for this query in the selected range';

  @override
  String get oqlResultEmptyValue => '(empty)';

  @override
  String get oqlResultOther => 'Other';

  @override
  String get oqlResultPrevious => 'previous';

  @override
  String oqlResultPreviousColumn(String name) {
    return '$name (previous)';
  }

  @override
  String oqlResultPreviousValue(String value) {
    return 'previous: $value';
  }

  @override
  String oqlResultShowAll(int count) {
    return 'Show all $count';
  }

  @override
  String get oqlResultThresholdCritical => 'Critical';

  @override
  String get oqlResultThresholdWarning => 'Warning';

  @override
  String get tracesExplorerChartsCount => 'Span count';

  @override
  String get tracesExplorerChartsLatency => 'Span duration';

  @override
  String get dashboardsFileNotSaved => 'The file could not be saved.';

  @override
  String get dashboardSharing => 'Dashboard sharing';

  @override
  String get dashboardSharingOn => 'Share links are allowed.';

  @override
  String get dashboardSharingOff => 'Share links are turned off.';

  @override
  String get dashboardReportDomains => 'Report domains';

  @override
  String get rumFacetDevice => 'Device';

  @override
  String get rumFacetBrowser => 'Browser';

  @override
  String get rumFacetAllDevices => 'All devices';

  @override
  String get rumFacetAllBrowsers => 'All browsers';

  @override
  String get rumDeviceDesktop => 'Desktop';

  @override
  String get rumDeviceMobile => 'Phone';

  @override
  String get rumDeviceTablet => 'Tablet';

  @override
  String get rumVitalsNoBrowser =>
      'Vitals cannot be split by browser: this summary is kept by route and device. The numbers below cover every browser of the selected device.';

  @override
  String get rumUserSessions => 'Sessions of this user';

  @override
  String rumUserFiltered(String id) {
    return 'Sessions of $id';
  }

  @override
  String get rumUserNone => 'No session of this identity in this range.';

  @override
  String get rumUserClear => 'All sessions';

  @override
  String get listSortAscending => 'Sorted ascending';

  @override
  String get listSortDescending => 'Sorted descending';

  @override
  String get listLoadMore => 'Load more';

  @override
  String get listLoadMoreRetry => 'Could not load, try again';

  @override
  String get rumPageSortTtfb => 'Time to first byte';

  @override
  String get rumPageSortRoute => 'Route';

  @override
  String get hostTabChanges => 'Changes';

  @override
  String get ruleTypeInventoryChange => 'Inventory change';

  @override
  String get ruleTypeSuddenChange => 'Sudden change (automatic)';

  @override
  String get invContainer => 'Containers';

  @override
  String get infraSortPriority => 'Priority';

  @override
  String get infraSortEpss => 'EPSS';

  @override
  String get infraSortTime => 'Time';

  @override
  String get infraSortCategory => 'Category';

  @override
  String get infraSortItem => 'Item';

  @override
  String get changesHint =>
      'Differences between consecutive inventory snapshots, kept for 90 days. What only runs is left out, and a package upgrade is one row.';

  @override
  String get changesEmpty => 'No changes in this range.';

  @override
  String get changesEmptyHint =>
      'The first snapshot of a host is where its history starts, so a new host shows nothing until something changes.';

  @override
  String get changeAdded => 'Added';

  @override
  String get changeRemoved => 'Removed';

  @override
  String get changeChanged => 'Changed';

  @override
  String get changeDeployment => 'Deployment';

  @override
  String get changesSearch => 'Item contains';

  @override
  String get changesAnyCategory => 'Any category';

  @override
  String get changesAnyKind => 'Any change';

  @override
  String get changesHidePackages => 'Hide package changes';

  @override
  String changesLastDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Last $count days',
      one: 'Last day',
    );
    return '$_temp0';
  }

  @override
  String changeByPackage(String name) {
    return 'Explained by the package $name';
  }

  @override
  String changeRelated(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count more parts of this upgrade',
      one: '1 more part of this upgrade',
    );
    return '$_temp0';
  }

  @override
  String get vulnPriorityHint =>
      'What to fix first is on top: exploited in the wild (CISA KEV), then running on the host, then listening beyond the host itself, then severity. EPSS, the probability of exploitation within 30 days, decides between equals. “Unknown” is not “no”: it ranks between the two.';

  @override
  String get vulnExploitedYes => 'Exploited';

  @override
  String get vulnExploitedNo => 'Not known exploited';

  @override
  String get vulnExploitedUnknown => 'Exploited: unknown';

  @override
  String get vulnRansomware => 'Used by ransomware';

  @override
  String get vulnRunningYes => 'Running';

  @override
  String get vulnRunningNo => 'Not running';

  @override
  String get vulnRunningUnknown => 'Running: unknown';

  @override
  String get vulnExposedYes => 'Open to the network';

  @override
  String get vulnExposedNo => 'No network port';

  @override
  String get vulnExposedUnknown => 'Network port: unknown';

  @override
  String get vulnFeedKev => 'Exploited (KEV)';

  @override
  String get vulnFeedEpss => 'EPSS';

  @override
  String vulnFeedSynced(String name, int count, String when) {
    return '$name: $count entries, synced $when';
  }

  @override
  String vulnFeedNever(String name) {
    return '$name: never synced, so its answers are unknown';
  }

  @override
  String vulnFeedFailed(String error) {
    return 'last attempt failed: $error';
  }

  @override
  String get navSecurity => 'Security';

  @override
  String get securityGroupFindings => 'Findings';

  @override
  String get securityGroupOverview => 'Overview';

  @override
  String get securityGroupWatching => 'Monitoring';

  @override
  String get securityGroupRules => 'Rules';

  @override
  String get securityTabFindings => 'Findings';

  @override
  String get securityTabExceptions => 'Accepted risks';

  @override
  String get securityTabRules => 'Rules';

  @override
  String get securityTabScans => 'Scans';

  @override
  String get securityTabBlocks => 'Blocked addresses';

  @override
  String get securityBlocksHint =>
      'Addresses blocked at your firewall. Blocking one and renewing a block ask for your password.';

  @override
  String get securityBlocksActive => 'Active';

  @override
  String get securityBlocksEnded => 'Past';

  @override
  String get securityBlocksEmpty => 'No address is blocked.';

  @override
  String get securityBlocksEmptyEnded => 'No block has ended yet.';

  @override
  String securityBlockBy(String email) {
    return 'Blocked by $email';
  }

  @override
  String securityBlockUntil(String when) {
    return 'Until $when';
  }

  @override
  String securityBlockEndedOn(String when) {
    return 'Ended $when';
  }

  @override
  String get securityUnblock => 'Unblock';

  @override
  String securityUnblockTitle(String address) {
    return 'Unblock $address?';
  }

  @override
  String get securityUnblockBody =>
      'The firewall lets the address through again.';

  @override
  String get securityBlockExpired => 'Time was over';

  @override
  String get securityBlockUnblocked => 'Unblocked';

  @override
  String get securityBlockRenewed => 'Renewed';

  @override
  String get securityBlockProtected => 'Now protected';

  @override
  String get securityBlockPending => 'Being blocked';

  @override
  String get securityBlockApplied => 'Blocked';

  @override
  String get securityBlockForeign => 'Blocked by hand there';

  @override
  String get securityBlockGone => 'Removed at the firewall';

  @override
  String get securityBlockRemoving => 'Being unblocked';

  @override
  String get securityBlockRemoved => 'Unblocked';

  @override
  String get securityBlockAbandoned => 'Left behind';

  @override
  String get securityBlockFeedPending => 'Waits for the next fetch';

  @override
  String get securityBlockFeedApplied => 'Fetched';

  @override
  String get securityBlockFeedRemoving => 'Until the next fetch';

  @override
  String get securityHistoryBlocked => 'Address blocked';

  @override
  String get securityHistoryUnblocked => 'Address unblocked';

  @override
  String get securityHistoryBlockExpired => 'Block expired';

  @override
  String get securityTabCompliance => 'Compliance';

  @override
  String get securityComplianceHint =>
      'What openlog watches of each control, and what it found. This is no assessment and no certification: a control also asks for processes and evidence that openlog cannot see.';

  @override
  String securityComplianceListed(int listed, int total) {
    return '$listed of $total controls have a check in openlog. All others are not monitored.';
  }

  @override
  String securityComplianceUnmapped(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count open findings belong to none of these controls.',
      one: '1 open finding belongs to none of these controls.',
    );
    return '$_temp0';
  }

  @override
  String get securityComplianceCovered => 'Watched, nothing open';

  @override
  String securityComplianceOpen(int count) {
    return '$count open';
  }

  @override
  String securityComplianceAccepted(int count) {
    return '$count accepted';
  }

  @override
  String get securityComplianceNotMonitored => 'Not monitored';

  @override
  String get securityComplianceWatching => 'Watching';

  @override
  String get securityComplianceDisabled => 'Switched off';

  @override
  String get securityComplianceNoData => 'No data arrives';

  @override
  String get securityComplianceFailing => 'Does not run';

  @override
  String get securityComplianceOutdated => 'Last result is too old';

  @override
  String get securitySearch => 'Title, item, rule or subject';

  @override
  String get securityEmpty => 'No finding matches these filters.';

  @override
  String get securityNotLoaded => 'This could not be loaded.';

  @override
  String get securityConflict =>
      'This changed in the meantime. Refresh to see how it is now.';

  @override
  String get securityNotChanged =>
      'Nothing was changed: the finding is no longer in a status that allows this. Refresh to see how it is now.';

  @override
  String securityExpiryLimit(int days) {
    return 'The end must be in the future and at most $days days away.';
  }

  @override
  String get securityFilters => 'Filters';

  @override
  String get securityFiltersApply => 'Apply';

  @override
  String get securityFiltersReset => 'Reset';

  @override
  String get securityFilterStatus => 'Status';

  @override
  String get securityFilterSource => 'Source';

  @override
  String get securityFilterKind => 'Kind';

  @override
  String get securityFilterOverdue => 'Only past their fix target';

  @override
  String get securityAll => 'All';

  @override
  String get securityAllStatuses => 'All statuses';

  @override
  String get securityStatusOpen => 'Open';

  @override
  String get securityStatusAcknowledged => 'Acknowledged';

  @override
  String get securityStatusAccepted => 'Risk accepted';

  @override
  String get securityStatusResolved => 'Resolved';

  @override
  String get securityKindEvent => 'Event';

  @override
  String get securityKindState => 'State';

  @override
  String get securitySourceRules => 'Log rules';

  @override
  String get securitySourceOpenlog => 'Scan health';

  @override
  String get securitySeverityInfo => 'Info';

  @override
  String get securityOverdue => 'Overdue';

  @override
  String securityOverdueCount(int count) {
    return 'Overdue: $count';
  }

  @override
  String securityMatching(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count findings match',
      one: '$count finding matches',
    );
    return '$_temp0';
  }

  @override
  String get securitySortSeverity => 'Severity';

  @override
  String get securitySortLastSeen => 'Last seen';

  @override
  String get securitySortFirstSeen => 'First seen';

  @override
  String get securitySortDue => 'Fix target';

  @override
  String get securitySortTitle => 'Title';

  @override
  String get securitySortSubject => 'Subject';

  @override
  String securitySelected(int count) {
    return '$count selected';
  }

  @override
  String get securitySelect => 'Select finding';

  @override
  String securitySelectLimit(int count) {
    return 'At most $count findings can be changed at once.';
  }

  @override
  String get securityClearSelection => 'Clear selection';

  @override
  String get securityAcknowledge => 'Acknowledge';

  @override
  String get securityResolve => 'Resolve';

  @override
  String get securityReopen => 'Reopen';

  @override
  String securityBulkResolveTitle(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Resolve $count findings?',
      one: 'Resolve $count finding?',
    );
    return '$_temp0';
  }

  @override
  String get securityBulkResolveBody =>
      'They leave the open list. A finding that is seen again opens again.';

  @override
  String securityBulkDone(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count findings changed.',
      one: '$count finding changed.',
    );
    return '$_temp0';
  }

  @override
  String securityBulkSkipped(int changed, int skipped) {
    return '$changed changed, $skipped skipped: their status does not allow this change or they no longer exist.';
  }

  @override
  String get securityStale =>
      'Your change is saved. The history and the fix target below are from before it.';

  @override
  String get securityAuditNote =>
      'Opening a finding is recorded in the audit log, so this page does not refresh by itself.';

  @override
  String get securityAssign => 'Assign';

  @override
  String get securityAssignTitle => 'Assign to';

  @override
  String get securityUnassign => 'Nobody';

  @override
  String get securityAddNote => 'Add note';

  @override
  String get securityNote => 'Note';

  @override
  String get securitySave => 'Save';

  @override
  String get securityAccept => 'Accept the risk';

  @override
  String get securityAcceptHint =>
      'The finding stays out of the open list until the end date, then it is open again. There are no permanent exceptions.';

  @override
  String get securityReason => 'Reason';

  @override
  String get securityOwner => 'Owner of the risk';

  @override
  String get securityExpiry => 'Accepted for';

  @override
  String securityDays(int count) {
    return '$count days';
  }

  @override
  String get securityPickDate => 'Pick a date';

  @override
  String securityExpiresOn(String when) {
    return 'Ends $when';
  }

  @override
  String securityEndedOn(String when) {
    return 'Ended $when';
  }

  @override
  String get securityEndExpired => 'Expired';

  @override
  String get securityEndRevoked => 'Revoked';

  @override
  String get securityEndReplaced => 'Replaced by a newer one';

  @override
  String securityOwnerIs(String email) {
    return 'Owner: $email';
  }

  @override
  String get securityOwnerGone => 'account deleted';

  @override
  String get securityRevoke => 'Revoke';

  @override
  String get securityRevokeTitle => 'Revoke this exception?';

  @override
  String get securityRevokeBody => 'The finding is open again right away.';

  @override
  String get securityExceptionsActive => 'Active';

  @override
  String get securityExceptionsEnded => 'Ended';

  @override
  String get securityExceptionsEmpty => 'No exception here.';

  @override
  String get securityOpenFinding => 'Open finding';

  @override
  String get securityFinding => 'Finding';

  @override
  String get securityOpenHost => 'Open host';

  @override
  String get securitySubject => 'Subject';

  @override
  String get securityItem => 'Item';

  @override
  String get securityRule => 'Rule';

  @override
  String get securityScope => 'Scope';

  @override
  String get securityAssignee => 'Assignee';

  @override
  String get securityNobody => 'nobody';

  @override
  String get securityOccurrences => 'Seen';

  @override
  String get securityReopened => 'Reopened';

  @override
  String get securityHostIdentity => 'Host identity';

  @override
  String get securityHostVerified => 'verified';

  @override
  String get securityHostNotVerified => 'not verified';

  @override
  String get securityHostNotChecked => 'not checked';

  @override
  String get securityNoTarget => 'none';

  @override
  String get securityAcknowledgedBy => 'Acknowledged by';

  @override
  String get securityResolvedBy => 'Resolved';

  @override
  String get securityResolvedFixed => 'a complete scan no longer saw it';

  @override
  String get securityDescription => 'Description';

  @override
  String get securityRemediation => 'Remediation';

  @override
  String get securityReferences => 'References';

  @override
  String get securityEvidence => 'Evidence';

  @override
  String get securityHistory => 'History';

  @override
  String get securityLinkFailed => 'The link could not be opened.';

  @override
  String get securityByOpenlog => 'openlog';

  @override
  String get securityHistoryOpened => 'Opened';

  @override
  String get securityHistoryReopened => 'Reopened';

  @override
  String get securityHistoryExpired => 'Exception expired';

  @override
  String get securityHistoryRevoked => 'Exception revoked';

  @override
  String get securityHistoryAssigned => 'Assignment changed';

  @override
  String get securityHistoryNotified => 'Notification sent';

  @override
  String get reviewTitle => 'Review with AI';

  @override
  String get reviewHint =>
      'An AI looks at what openlog knows around this finding and gives an opinion. It can only read, and it never changes the finding.';

  @override
  String get reviewOff =>
      'Reviews with AI are switched off. An admin can switch them on in Security > Settings.';

  @override
  String get reviewAsk => 'Review with AI';

  @override
  String get reviewAgain => 'Review again';

  @override
  String get reviewQueued => 'Waiting to start…';

  @override
  String get reviewFailed => 'The review failed.';

  @override
  String get reviewReasons => 'Why';

  @override
  String get reviewUnsupported => 'no check behind this';

  @override
  String get reviewTodo => 'To do';

  @override
  String get reviewSuggested => 'Suggested note for later reviews';

  @override
  String get reviewAddNote => 'Add this note';

  @override
  String get reviewKnown => 'Known facts that a review is given';

  @override
  String get reviewByItself => 'Started by itself';

  @override
  String get reviewSomebody => 'an API key or a deleted account';

  @override
  String get reviewShowSent => 'Show what was sent';

  @override
  String get reviewSentGone => 'What was sent is kept for 90 days.';

  @override
  String get reviewAutomaticHint =>
      'The verdict follows the finding as one message to the channels that got it, except PagerDuty and Opsgenie.';

  @override
  String get reviewVerdictAttack => 'Attack';

  @override
  String get reviewVerdictSuspicious => 'Suspicious';

  @override
  String get reviewVerdictLikelyAuthorized => 'Likely authorized';

  @override
  String get reviewVerdictFalsePositive => 'False positive';

  @override
  String get reviewVerdictUnclear => 'Unclear';

  @override
  String get reviewWarningUnsupportedReasons =>
      'Some reasons name no check that was made. The confidence is lower for it.';

  @override
  String get reviewWarningHarmlessUnsupported =>
      'The AI called this harmless without looking it up, so the verdict is unclear.';

  @override
  String get reviewWarningInstructionsInData =>
      'The data holds text that tries to instruct a reviewer. That can be part of an attack.';

  @override
  String get reviewWarningMissingData =>
      'Some data could not be read, so the picture may be incomplete.';

  @override
  String get reviewWarningLimitReached =>
      'The AI wanted to check more than one review may.';

  @override
  String get reviewErrorSwitchedOff => 'Reviews were switched off.';

  @override
  String get reviewErrorKeyUnreadable =>
      'The stored API key cannot be read. Enter it again in Security > Settings.';

  @override
  String get reviewErrorInterrupted =>
      'openlog was restarted while it ran. Ask again.';

  @override
  String get reviewErrorAuth =>
      'Anthropic does not accept the API key. Enter a valid one in Security > Settings.';

  @override
  String get reviewErrorPermission => 'The API key may not do this.';

  @override
  String get reviewErrorBilling => 'The Anthropic account has no credit.';

  @override
  String get reviewErrorModel =>
      'The Anthropic account cannot use this model. Choose another one in Security > Settings.';

  @override
  String get reviewErrorRejected =>
      'Anthropic refused the request. An account without data retention cannot use every model.';

  @override
  String get reviewErrorRateLimited =>
      'Anthropic\'s rate limit was reached. Try again later.';

  @override
  String get reviewErrorOverloaded =>
      'Anthropic has a problem at the moment. Try again later.';

  @override
  String get reviewErrorNetwork =>
      'Anthropic could not be reached from the openlog server.';

  @override
  String get reviewErrorTimeout => 'There was no answer in time.';

  @override
  String get reviewErrorRefused =>
      'A safety filter of Anthropic stopped the answer. That happens with text about attacks.';

  @override
  String get reviewErrorInvalidAnswer => 'The answer could not be read.';

  @override
  String get reviewErrorLimit =>
      'It needed more than one review or question may use.';

  @override
  String get reviewErrorInternal =>
      'openlog could not prepare the review. Its log says why.';

  @override
  String get reviewErrorNoReviewer => 'No reviewer is connected.';

  @override
  String get reviewErrorReviewerGone =>
      'The reviewer stopped while it worked. Ask again.';

  @override
  String get reviewErrorReviewerBusy =>
      'The server was too busy for an hour, so the reviewer did not start.';

  @override
  String get reviewErrorSignedOut =>
      'Nobody is signed in to the tool of the reviewer. Security > Settings has the command.';

  @override
  String get reviewErrorToolLimit =>
      'The tool of the reviewer has reached its usage limit, or its provider has a problem. Try again later.';

  @override
  String get reviewErrorToolFailed =>
      'The tool of the reviewer failed. The log of openlog-reviewer on the server says why.';

  @override
  String get reviewerStateReady => 'Ready';

  @override
  String get reviewerStateIdle => 'Waiting to be chosen';

  @override
  String get reviewerStateBusyMachine =>
      'Waits until the server has less to do';

  @override
  String get reviewerStateNotInstalled => 'Claude Code is not installed yet';

  @override
  String get reviewerStateInstalling => 'Claude Code is being installed';

  @override
  String get reviewerStateInstallFailed =>
      'Claude Code could not be installed. The log of openlog-reviewer on the server says why; it tries again every ten minutes.';

  @override
  String get reviewerStateSignedOut => 'Nobody is signed in';

  @override
  String get reviewerStateToolFailed => 'The tool does not start';

  @override
  String get reviewNoReviewer => 'A review cannot be asked for now.';

  @override
  String get reviewStateOwn => 'On, with a reviewer on the server of openlog';

  @override
  String get reviewToolFinding => 'The finding';

  @override
  String get reviewToolTimeline => 'Timeline';

  @override
  String get reviewToolSearchLogs => 'Logs';

  @override
  String get reviewToolSensorEvents => 'Programs and connections';

  @override
  String get reviewToolHostChanges => 'Changes on the host';

  @override
  String get reviewToolSeenElsewhere => 'Seen on other hosts';

  @override
  String get reviewToolEarlierDecisions => 'Earlier decisions';

  @override
  String get reviewToolOpenlogActivity => 'What openlog itself did';

  @override
  String get reviewToolAllowedHere => 'What is allowed on the host';

  @override
  String reviewUsed(int used, int limit) {
    return '$used of $limit reviews used in the last 24 hours';
  }

  @override
  String reviewLimited(int limit) {
    return 'The limit of $limit reviews in 24 hours is reached.';
  }

  @override
  String reviewRunning(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Looking at the data… $count checks made',
      one: 'Looking at the data… $count check made',
    );
    return '$_temp0';
  }

  @override
  String reviewConfidence(int percent) {
    return 'Confidence $percent%';
  }

  @override
  String reviewChecks(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count checks made',
      one: '$count check made',
    );
    return '$_temp0';
  }

  @override
  String reviewFromChecks(String list) {
    return '(check $list)';
  }

  @override
  String reviewStated(String verdict, int percent) {
    return 'The AI had said: $verdict, $percent%.';
  }

  @override
  String reviewOlder(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count earlier reviews',
      one: '$count earlier review',
    );
    return '$_temp0';
  }

  @override
  String reviewAskedBy(String who) {
    return 'Asked for by $who';
  }

  @override
  String reviewTokens(String input, String cached, String output) {
    return '$input tokens read ($cached from the cache), $output written';
  }

  @override
  String get reviewNoteAdded => 'The note was added.';

  @override
  String get reviewNoteTitle => 'Add this note?';

  @override
  String reviewStateOn(String model) {
    return 'On. Model: $model';
  }

  @override
  String get reviewStateAutomatic =>
      'Critical and high events are reviewed by themselves.';

  @override
  String get reviewStateManual =>
      'A review starts only when somebody asks for it.';

  @override
  String reviewStateConsent(String email) {
    return 'Agreed by $email';
  }

  @override
  String get reviewStateWeb =>
      'Reviews and their notes are set up under Settings.';

  @override
  String get reviewStateQuestions => 'Questions from Telegram are answered.';

  @override
  String get reviewStateNoQuestions =>
      'Questions from Telegram are not answered.';

  @override
  String get questionsTitle => 'Questions from Telegram';

  @override
  String get questionsHint =>
      'What people asked the AI with /ask, and what it answered. Kept for 90 days.';

  @override
  String get questionsEmpty => 'Nobody has asked anything yet.';

  @override
  String get questionsFailed => 'There was no answer.';

  @override
  String get questionsShow => 'Show what was sent';

  @override
  String get reviewToolQuestion => 'The question';

  @override
  String get reviewToolListHosts => 'Hosts';

  @override
  String get reviewToolSearchFindings => 'Findings';

  @override
  String get reviewToolGetFinding => 'One finding';

  @override
  String get reviewToolLogins => 'Logins';

  @override
  String get reviewHistoryAsked => 'Review with AI requested';

  @override
  String get reviewHistoryDone => 'Reviewed with AI';

  @override
  String get reviewHistoryFailed => 'Review with AI failed';

  @override
  String get securityRulesHint =>
      'Rules read the logs your hosts send and what the security sensor reports. A built-in rule can be switched off but not changed.';

  @override
  String get securityRulesEmpty => 'There are no rules.';

  @override
  String get securityRuleOn => 'On';

  @override
  String get securityRuleOff => 'Off';

  @override
  String get securityRuleBuiltin => 'Built-in';

  @override
  String get securityRuleError => 'Not evaluated';

  @override
  String securityRuleOpen(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count open findings',
      one: '$count open finding',
    );
    return '$_temp0';
  }

  @override
  String get securityEvaluation => 'Evaluation';

  @override
  String get securityStreamBuiltin => 'Built-in rules';

  @override
  String get securityStreamCustom => 'Your own rules';

  @override
  String securityEvaluatedTo(String when) {
    return 'logs read up to $when';
  }

  @override
  String get securityNotEvaluated => 'not evaluated yet';

  @override
  String get securityScansHint =>
      'The latest run of every external scanner. A scope that is not listed has never been scanned.';

  @override
  String get securityScansEmpty => 'No scanner has sent results yet.';

  @override
  String get securityScanComplete => 'Complete';

  @override
  String get securityScanPartial => 'Partial';

  @override
  String get securityScanFailed => 'Failed';

  @override
  String get securityScanReceiving => 'First run is being received';

  @override
  String get securityScanLastRun => 'Last run';

  @override
  String get securityScanLastComplete => 'Last complete run';

  @override
  String get securityScanNext => 'Next run expected';

  @override
  String get securityNever => 'never';

  @override
  String get roleFindingsWriter => 'Findings writer';

  @override
  String get roleFindingsWriterHint => 'Can only send scanner results.';

  @override
  String get ruleTypeSecurityFinding => 'Security finding';

  @override
  String get ruleTypeSecurityDigest => 'Security digest';

  @override
  String get ruleTypeSystem => 'openlog itself';

  @override
  String get deliveryKindOpened => 'opened';

  @override
  String get deliveryKindAcknowledged => 'acknowledged';

  @override
  String get deliveryKindResolved => 'resolved';

  @override
  String get deliveryKindRenotify => 're-notify';

  @override
  String get deliveryKindTest => 'test';

  @override
  String get deliveryKindFinding => 'security finding';

  @override
  String get deliveryKindDigest => 'security digest';

  @override
  String get securityTabSensors => 'Sensors';

  @override
  String get securityTabOutbound => 'Outbound connections';

  @override
  String get hostTabSecurity => 'Security';

  @override
  String securityOnlySubject(String subject) {
    return 'Only findings on $subject';
  }

  @override
  String securityRuleReads(String what) {
    return 'Reads: $what';
  }

  @override
  String get securityRuleProcesses => 'sensor, processes';

  @override
  String get securityRuleConnections => 'sensor, connections';

  @override
  String get securityRuleFiles => 'sensor, files';

  @override
  String get securityRuleSignIn => 'sign-in to openlog';

  @override
  String get securityTabChecks => 'Custom checks';

  @override
  String get securityRuleDatabase => 'the log of a watched database';

  @override
  String get securityRuleChecks => 'custom checks themselves';

  @override
  String get securityChecksEmpty => 'There is no custom check yet.';

  @override
  String get securityCheckOk => 'Clean';

  @override
  String get securityCheckViolated => 'Found something';

  @override
  String get securityCheckError => 'Does not run';

  @override
  String get securityCheckSilent => 'Silent';

  @override
  String get securityCheckWaiting => 'No result yet';

  @override
  String get securityCheckNoLog => 'No log arrives';

  @override
  String get securityCheckWatch => 'Database watch';

  @override
  String get securityCheckOnHost => 'Defined on the host';

  @override
  String securityCheckRows(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count rows',
      one: '$count row',
    );
    return '$_temp0';
  }

  @override
  String securityCheckMoreRows(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'more than $count rows',
      one: 'more than $count row',
    );
    return '$_temp0';
  }

  @override
  String securityCheckLastRun(String at) {
    return 'Last run: $at';
  }

  @override
  String securityCheckLastLine(String at) {
    return 'Last line of the database\'s log: $at';
  }

  @override
  String get securityCheckHistory => 'Results';

  @override
  String get securityCheckNoHistory => 'It has not run yet.';

  @override
  String securityCheckRuns(int count, String from, String to) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count runs',
      one: '$count run',
    );
    return '$_temp0, $from – $to';
  }

  @override
  String get securityCheckOffTitle => 'Switch this check off?';

  @override
  String get securityCheckOffBody =>
      'Nobody is told any more when it would find something.';

  @override
  String get securityCheckOffConfirm => 'Switch off';

  @override
  String get securityRulePosture => 'sensor, setup of the host';

  @override
  String get securityRuleHost => 'the host itself';

  @override
  String get sensorIntro =>
      'Hosts that run the security sensor. It watches the files that decide who may do what, the programs that are started and the connections they open.';

  @override
  String get sensorSearch => 'Host name or id';

  @override
  String get sensorEmpty => 'No host runs the security sensor yet.';

  @override
  String get sensorEmptyHint =>
      'The sensor is an optional agent, installed next to the infrastructure agent. It reports changes to important files, the programs a host starts and its outgoing connections, and rules turn what is suspicious into findings.';

  @override
  String get sensorDocs => 'Install the security sensor';

  @override
  String get sensorEmptyFiltered => 'No host with a sensor matches the search.';

  @override
  String sensorTotal(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count hosts',
      one: '$count host',
    );
    return '$_temp0';
  }

  @override
  String get sensorStateOk => 'Working';

  @override
  String get sensorStateSilent => 'Silent';

  @override
  String get sensorStateDegraded => 'Degraded';

  @override
  String get sensorLastContact => 'Last contact';

  @override
  String get sensorVersion => 'Version';

  @override
  String sensorLearningUdp(String when) {
    return 'Learning outgoing UDP until $when';
  }

  @override
  String sensorUdpGap(String reason) {
    return 'Outgoing UDP: $reason';
  }

  @override
  String sensorLearning(String when) {
    return 'Learning outgoing connections until $when';
  }

  @override
  String sensorLost(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count events lost',
      one: '$count event lost',
    );
    return '$_temp0';
  }

  @override
  String sensorQueue(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count events waiting on the host',
      one: '$count event waiting on the host',
    );
    return '$_temp0';
  }

  @override
  String get sensorRemove => 'Remove sensor';

  @override
  String get sensorRemoveHint =>
      'For a sensor that was uninstalled on purpose. What is known of the host\'s files and connections is deleted; its findings stay. A sensor that reports again starts over.';

  @override
  String get sensorRemoveConfirm => 'Remove the sensor';

  @override
  String get sensorBaseline => 'Take current files as new baseline';

  @override
  String get sensorBaselineHint =>
      'For a host that was reinstalled. The next complete report becomes the new baseline, without findings. It comes within 6 hours or when the sensor is restarted; changes until then are not reported.';

  @override
  String get sensorBaselineConfirm => 'Take the new baseline';

  @override
  String get sensorBaselineDone =>
      'The next complete report becomes the baseline.';

  @override
  String get sensorTitle => 'Security sensor';

  @override
  String sensorNotWatched(String what) {
    return 'Not watched: $what';
  }

  @override
  String get sensorWatchFiles => 'files';

  @override
  String get sensorWatchProcesses => 'processes';

  @override
  String get sensorWatchConnections => 'connections';

  @override
  String get sensorFiles => 'Watched files';

  @override
  String get sensorNoFiles =>
      'The sensor has not sent a complete report of the files yet.';

  @override
  String sensorFileCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count files',
      one: '$count file',
    );
    return '$_temp0';
  }

  @override
  String sensorBaselineAt(String when) {
    return 'Baseline taken: $when';
  }

  @override
  String get sensorCategorySshd => 'SSH server';

  @override
  String get sensorCategoryPam => 'PAM';

  @override
  String get sensorCategorySudoers => 'sudo rules';

  @override
  String get sensorCategoryCron => 'Scheduled jobs (cron)';

  @override
  String get sensorCategorySystemd => 'systemd units';

  @override
  String get sensorCategoryPreload => 'Library preloading';

  @override
  String get sensorCategoryKeys => 'SSH keys';

  @override
  String get sensorCategorySuid => 'setuid programs';

  @override
  String get sensorChecks => 'Setup checks';

  @override
  String get sensorChecksHint =>
      'How this host is set up, checked every hour, and every 6 hours where much has to be read. What is wrong is a finding and closes by itself when it is fixed. A check that did not run closes nothing.';

  @override
  String get sensorChecksNone =>
      'The sensor has sent no checks yet. They start a minute after the sensor; an older version of the sensor has none.';

  @override
  String get sensorCheckFine => 'Nothing found';

  @override
  String get sensorCheckNotRun => 'Did not run';

  @override
  String get sensorCheckDatabasesName => 'Databases without a password';

  @override
  String get sensorCheckSshName => 'SSH server';

  @override
  String get sensorCheckSudoName => 'sudo without a password';

  @override
  String get sensorCheckSecretsName => 'Secrets in program arguments';

  @override
  String get sensorCheckPackagesName => 'System programs and sign-in modules';

  @override
  String get sensorCheckKernelName => 'Kernel modules';

  @override
  String get sensorCheckContainerCodeName => 'Code added to containers';

  @override
  String get sensorCheckWebshellsName => 'Web shells';

  @override
  String get sensorCheckBackupsName => 'Backups';

  @override
  String get sensorCheckServicesName => 'Services that keep restarting';

  @override
  String get sensorCheckRebootName => 'Updates waiting for a restart';

  @override
  String get sensorCheckDecoysName => 'Decoy files';

  @override
  String get hardeningTitle => 'Hardening';

  @override
  String get hardeningHint =>
      'Settings that make the host harder to break, after the CIS benchmarks. Most are advice. Only those that every distribution comes with are a finding when somebody switched them off.';

  @override
  String hardeningScore(int right, int total) {
    return '$right of $total settings are right';
  }

  @override
  String hardeningMissing(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count settings to look at',
      one: '$count setting to look at',
    );
    return '$_temp0';
  }

  @override
  String hardeningRight(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count settings are right',
      one: '$count setting is right',
    );
    return '$_temp0';
  }

  @override
  String get sensorCheckOpenServicesName => 'Services without a password';

  @override
  String get sensorCheckContainersName => 'Containers with rights on the host';

  @override
  String get sensorCheckAccountsName => 'Root accounts and missing passwords';

  @override
  String get sensorCheckPreloadName =>
      'Libraries and programs loaded into others';

  @override
  String get sensorCheckGuardedName => 'Guarded files';

  @override
  String get sensorCategoryAccounts => 'Accounts and groups';

  @override
  String get sensorCategoryProfile => 'Login and boot scripts';

  @override
  String get sensorCategoryWatched => 'Files you named';

  @override
  String get sensorCategoryPrograms => 'Programs without a package';

  @override
  String get securityRuleInbound => 'sensor, connections from the internet';

  @override
  String get securityRuleProcessAccess => 'sensor, access to processes';

  @override
  String get evidenceTitle => 'The host at that moment';

  @override
  String get evidenceHint =>
      'Written down by the sensor when it saw something critical, before anybody could tidy up. Kept for 30 days. Secrets are masked; contents of files are not in it.';

  @override
  String get evidenceTruncated => 'Something was left out to keep it small.';

  @override
  String get evidenceTriggerSocket => 'A shell on a network connection';

  @override
  String get evidenceTriggerDeleted => 'A program without a file';

  @override
  String get evidenceTriggerGained => 'A process became root';

  @override
  String get evidenceTriggerWebShell => 'A web server started a shell';

  @override
  String get evidenceTriggerShell => 'A shell connected to the internet';

  @override
  String get evidenceTriggerCommand => 'A suspicious command';

  @override
  String get evidenceTriggerDecoy => 'A decoy file was opened';

  @override
  String get evidenceTriggerGuarded => 'A guarded file was opened';

  @override
  String get evidenceTriggerPreload => 'Library preloading changed';

  @override
  String get evidenceTriggerPam => 'PAM changed';

  @override
  String get evidenceProcess => 'The process';

  @override
  String get evidenceTree => 'All processes';

  @override
  String get evidenceConnections => 'Network connections';

  @override
  String get evidenceLogins => 'Last logins';

  @override
  String get evidenceFiles => 'Files changed in the last hour';

  @override
  String get evidenceContainers => 'Containers';

  @override
  String get inboundTitle => 'Connections from the internet';

  @override
  String get inboundHint =>
      'For hosts that are meant to be reached through a proxy or CDN only. Say which addresses are expected, and openlog reports every other public address that connects to a host directly. Needs the security sensor.';

  @override
  String get inboundAlerts =>
      'Report connections from addresses that are not expected';

  @override
  String get inboundExpected => 'Expected addresses';

  @override
  String get inboundExpectedHint =>
      'One on each line: an address, a network or any, then a port and a host if it is only for them. Examples: the networks of your CDN; any 25; any 443 mail-1.';

  @override
  String get inboundSave => 'Save';

  @override
  String get inboundSaved => 'Saved.';

  @override
  String get inboundSeen => 'What connected in the last 24 hours';

  @override
  String get inboundNone =>
      'No sensor has reported a connection from the internet.';

  @override
  String get inboundAllExpected => 'all expected';

  @override
  String inboundAddresses(int count, String list) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count not expected, among them $list',
      one: '$count not expected: $list',
    );
    return '$_temp0';
  }

  @override
  String sensorCheckFindings(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count open findings',
      one: '$count open finding',
    );
    return '$_temp0';
  }

  @override
  String get sensorChanged => 'Recently changed files';

  @override
  String get sensorChangedHint =>
      'Changes since the baseline, at most 20, the latest first.';

  @override
  String get sensorNoChanged =>
      'No watched file has changed since the baseline.';

  @override
  String get sensorPristine => 'as shipped';

  @override
  String get sensorNotPristine => 'differs from the package';

  @override
  String get sensorNoPackage => 'No package';

  @override
  String get sensorEvents => 'Programs and connections';

  @override
  String get sensorEventsHint =>
      'What the host started and connected to in the chosen time range, newest first. Kept for 30 days.';

  @override
  String get sensorEventSearch => 'Command, program, user or address';

  @override
  String get sensorKindProcess => 'Program';

  @override
  String get sensorKindConnection => 'Connection';

  @override
  String sensorStartedBy(String parent) {
    return 'started by $parent';
  }

  @override
  String sensorLoginUser(String user) {
    return 'signed in as $user';
  }

  @override
  String get sensorInContainer => 'in a container';

  @override
  String sensorTimes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count times',
      one: '$count time',
    );
    return '$_temp0';
  }

  @override
  String get sensorNoEvents => 'Nothing matches in this time range.';

  @override
  String sensorShowMore(int count) {
    return 'Show up to $count';
  }

  @override
  String sensorMoreExist(int count) {
    return 'Only the newest $count are shown. Choose a shorter time range or search to see others.';
  }

  @override
  String get dmarcIntro =>
      'Who sends e-mail in the name of your domains. Receivers such as mail providers report this every day to the address in the rua= part of a domain\'s DMARC record; openlog reads those reports.';

  @override
  String get dmarcDomains => 'Domains';

  @override
  String get dmarcDomainsHint =>
      'The domains you have proven, over the last 30 days. Reports about other domains are not used.';

  @override
  String get dmarcNoDomains => 'No domain is proven yet, so no report is used.';

  @override
  String get dmarcPolicy => 'Policy';

  @override
  String get dmarcMessages => 'Messages';

  @override
  String get dmarcPassed => 'Passed DMARC';

  @override
  String get dmarcSources => 'Senders';

  @override
  String get dmarcSourcesHint =>
      'Addresses that sent e-mail with this domain in From, those that need a decision first. SPF and DKIM count when they passed for this domain. A report is a claim of whoever sent it.';

  @override
  String get dmarcLastReport => 'Last report';

  @override
  String get dmarcNoReports => 'No report in 30 days';

  @override
  String get dmarcNotCurrent =>
      'no report for 3 days, findings stay as they are';

  @override
  String get dmarcReady => 'Ready for p=reject';

  @override
  String get dmarcLastSeen => 'Last seen';

  @override
  String get dmarcAllow => 'Allow';

  @override
  String get dmarcAllowed => 'Allowed';

  @override
  String get dmarcAllowedHint =>
      'Forwarders and mailing lists that fail for a good reason. They are never reported as unknown, and a stricter policy is not proposed while they fail.';

  @override
  String get dmarcNoAllowed => 'None.';

  @override
  String get dmarcNetwork => 'Address or network';

  @override
  String get dmarcNetworkHint => 'At most a /16, or a /32 for IPv6.';

  @override
  String get dmarcMailbox => 'Mailbox with the reports';

  @override
  String get dmarcMailboxHint =>
      'Read once an hour over IMAP with TLS on port 993. openlog opens the folder read-only: no e-mail is marked, moved or deleted. Use a mailbox that receives nothing else.';

  @override
  String get dmarcNoSecretsKey =>
      'No password can be stored, because OPENLOG_SECRETS_KEY is not set on the server. Reports can still be uploaded.';

  @override
  String get dmarcLastRead => 'Last tried';

  @override
  String get dmarcReadNow => 'Read now';

  @override
  String get dmarcReadAgain => 'Read from the start';

  @override
  String get dmarcReadAgainConfirm => 'Read every e-mail again';

  @override
  String get dmarcReadRequested => 'It is read within a minute.';

  @override
  String get dmarcAddress => 'Address';

  @override
  String get dmarcConfirmDelete => 'Delete the permission';

  @override
  String dmarcUnproven(String domains) {
    return 'Left out, because these domains are not proven: $domains.';
  }

  @override
  String dmarcPercent(String percent) {
    return 'for $percent of messages';
  }

  @override
  String get dmarcStateOk => 'Read';

  @override
  String get dmarcStateFailed => 'Cannot be read';

  @override
  String get dmarcStateWaiting => 'Not read yet';

  @override
  String get dmarcSourceUnauthorized => 'Unknown sender';

  @override
  String get dmarcSourceAllowed => 'Allowed';

  @override
  String get dmarcSourcePasses => 'Passes';

  @override
  String get dmarcSourcePartly => 'Passes partly';

  @override
  String get dmarcSourceFails => 'Fails';

  @override
  String get dmarcFormHost => 'Mail server';

  @override
  String get dmarcFormHostHint =>
      'Name without a port. Empty: no mailbox is read.';

  @override
  String get dmarcFormUsername => 'User name';

  @override
  String get dmarcFormPassword => 'Password';

  @override
  String get dmarcFormPasswordHint =>
      'Many mail services need an app password. It is stored encrypted and never shown again.';

  @override
  String get dmarcFormPasswordKept => 'Empty keeps the stored one.';

  @override
  String get dmarcFormFolder => 'Folder';

  @override
  String get dmarcFormMin => 'Report a sender from this many messages';

  @override
  String get dmarcFormMinHint =>
      'More than this in 7 days, none of which ever passed.';

  @override
  String get dmarcFormRemove => 'Remove the mailbox';

  @override
  String get dmarcFormRemoveConfirm => 'Remove mailbox and password';

  @override
  String get originIntro =>
      'Does what runs on your hosts come from your CI? The CI says what it built, the security sensor and the infrastructure agent say what runs, and openlog compares the two.';

  @override
  String get originHosts => 'Hosts';

  @override
  String get originBuildCount => 'Builds';

  @override
  String get originLastBuild => 'Last build';

  @override
  String get originNoBuilds =>
      'The CI has not sent a build yet. Add the step below to your pipeline.';

  @override
  String get originBuildsSilent =>
      'The CI has sent nothing for 30 days. What is open stays open until it does.';

  @override
  String get originPrograms => 'What runs';

  @override
  String get originProgramsHint =>
      'Programs that services run, without those of distribution packages, and the images of containers that the settings name.';

  @override
  String get originUsedBy => 'Run by';

  @override
  String get originFrom => 'Comes from';

  @override
  String get originSince => 'Since';

  @override
  String get originSearchPlaceholder => 'Path, image, service';

  @override
  String get originNotCompared => 'Not compared';

  @override
  String originBefore(String build) {
    return 'Before: $build';
  }

  @override
  String originAcceptedBy(String who, String reason) {
    return 'Accepted by $who: $reason';
  }

  @override
  String get originNoHosts =>
      'No host has said yet what runs on it. Programs need the security sensor, images need image names in the settings.';

  @override
  String get originNoPrograms => 'Nothing matches.';

  @override
  String get originScope =>
      'Services that run on Python, Node.js, Java or another interpreter are not checked, because their code is not one file. Ship them as an image to have them checked.';

  @override
  String get originHostTitle => 'Programs and where they come from';

  @override
  String get originHostNone =>
      'Nothing is known about this host\'s programs yet.';

  @override
  String get originBuilds => 'Builds';

  @override
  String get originBuildsHint =>
      'The last 10 that arrived. They are kept for 400 days, and as long as something from them runs.';

  @override
  String get originVerdict => 'Result';

  @override
  String get originStateOff => 'Off';

  @override
  String get originHintOff => 'Nothing is compared.';

  @override
  String get originStatePreview => 'Preview';

  @override
  String get originHintPreview =>
      'Everything is compared and shown here, and nothing is reported.';

  @override
  String get originStateOn => 'On';

  @override
  String get originHintOn => 'What no build produced becomes a finding.';

  @override
  String get originVerdictChanged => 'Changed without a build';

  @override
  String get originVerdictUnknown => 'In no build';

  @override
  String get originVerdictWaiting => 'New, waiting for the build';

  @override
  String get originVerdictUnchecked => 'Cannot be checked';

  @override
  String get originVerdictMatch => 'From a build';

  @override
  String get originVerdictOutside => 'Not covered';

  @override
  String get originSkippedInterpreter =>
      'Runs on an interpreter: its code is not one file';

  @override
  String get originSkippedTooLarge => 'Larger than 512 MB';

  @override
  String get originSkippedUnreadable => 'The sensor could not read it';

  @override
  String get originSkippedNoDigest =>
      'The agent of this host does not report digests; update it';

  @override
  String get originAcceptReason => 'Accept what runs now';

  @override
  String get originAcceptHint =>
      'For the start, when everything was built before the CI reported. Each program is accepted exactly as it is; the next version is checked like any other.';

  @override
  String get originAcceptPlaceholder =>
      'Reason, such as: built before the CI reported';

  @override
  String get originAcceptConfirm => 'Accept them for good';

  @override
  String get originFormTitle => 'What has to come from the CI';

  @override
  String get originFormPaths => 'Programs';

  @override
  String get originFormPathsHint =>
      'One path per line. * is one name, /** at the end is everything below.';

  @override
  String get originFormImages => 'Images';

  @override
  String get originFormImagesHint =>
      'One per line: how the names of your own images begin.';

  @override
  String get originFormState => 'Findings';

  @override
  String get originFormConfirm => 'Switch on and open them';

  @override
  String get originFormSaved => 'Saved. The result is there within a minute.';

  @override
  String dmarcUnauthorizedCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count unknown senders',
      one: '$count unknown sender',
    );
    return '$_temp0';
  }

  @override
  String dmarcResultAdded(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count new reports',
      one: '$count new report',
    );
    return '$_temp0';
  }

  @override
  String originWouldReport(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count programs or images would be findings',
      one: '$count program or image would be a finding',
    );
    return '$_temp0';
  }

  @override
  String originSilentHosts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count hosts have not said for 3 hours what runs on them. What is open there stays open.',
      one:
          '$count host has not said for 3 hours what runs on it. What is open there stays open.',
    );
    return '$_temp0';
  }

  @override
  String originAcceptAction(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Accept $count',
      one: 'Accept $count',
    );
    return '$_temp0';
  }

  @override
  String originAcceptDone(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count accepted.',
      one: '$count accepted.',
    );
    return '$_temp0';
  }

  @override
  String originOpens(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          'This opens $count findings now. Accept programs that are deployed by hand there, with a reason and a date.',
      one:
          'This opens $count finding now. Accept a program that is deployed by hand there, with a reason and a date.',
    );
    return '$_temp0';
  }

  @override
  String originArtifacts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count artifacts',
      one: '$count artifact',
    );
    return '$_temp0';
  }

  @override
  String dmarcResultDuplicate(int count) {
    return '$count known already';
  }

  @override
  String dmarcResultOld(int count) {
    return '$count older than 30 days';
  }

  @override
  String dmarcResultNoReport(int count) {
    return '$count without a report';
  }

  @override
  String dmarcResultFull(int count) {
    return '$count left out, the storage is full';
  }

  @override
  String dmarcResultUnproven(int count) {
    return '$count about other domains';
  }

  @override
  String get securityTabOrigin => 'Program origin';

  @override
  String get securityTabDmarc => 'E-mail senders';

  @override
  String get roleBuildWriter => 'Build writer';

  @override
  String get roleBuildWriterHint => 'Only says what a CI built. Reads nothing.';

  @override
  String get dmarcProveHint =>
      'Add and prove a domain on the web, on the scanner page.';

  @override
  String dmarcSummary(int reports, int reporters) {
    return '$reports reports from $reporters receivers';
  }

  @override
  String get dmarcUploadHint =>
      'XML, gzip, zip or a saved e-mail, up to 16 MB.';

  @override
  String get originStepHint =>
      'The guide has the step for GitHub Actions, GitLab CI and Jenkins.';

  @override
  String get originGuide => 'Open the guide';

  @override
  String get dmarcSettings => 'Mailbox settings';

  @override
  String get originSettingsOpen => 'Settings';

  @override
  String get outboundIntro =>
      'Which programs may connect where. A host is watched for 7 days first; what its programs connected to is then listed here, and you decide whether it stays allowed.';

  @override
  String get outboundAlerts => 'Alert on connections outside the allowlist';

  @override
  String get outboundAlertsHint =>
      'When this is on, a connection that no rule allows becomes a finding. Hosts that are still learning are left out.';

  @override
  String get outboundLearning => 'Hosts still learning';

  @override
  String get outboundLearningUdp => 'Hosts still learning UDP';

  @override
  String get outboundLearned => 'Hosts that have learned (7 days)';

  @override
  String get outboundProposed => 'Proposed';

  @override
  String get outboundProposedHint =>
      'Connections seen while the hosts were learning that no rule covers.';

  @override
  String get outboundNoProposals => 'Nothing is waiting for a decision.';

  @override
  String outboundSelectAll(int count) {
    return 'Select all ($count)';
  }

  @override
  String get outboundAllowSelected => 'Allow selected';

  @override
  String get outboundRejectSelected => 'Reject selected';

  @override
  String get outboundSingle => 'Decide one by one';

  @override
  String get outboundSingleHint =>
      'What these programs did while learning says little about what is normal, so they are never selected together with the others.';

  @override
  String get outboundToolReason => 'connects to whatever it is told to';

  @override
  String get outboundToolShell => 'Shell';

  @override
  String get outboundToolInterpreter => 'Interpreter';

  @override
  String get outboundToolDownload => 'Download tool';

  @override
  String get outboundAllow => 'Allow';

  @override
  String get outboundReject => 'Reject';

  @override
  String get outboundAllowed => 'Allowed';

  @override
  String get outboundRejected => 'Rejected';

  @override
  String get outboundRules => 'Rules';

  @override
  String get outboundRulesHint =>
      'A rejected connection is not proposed again. It is still outside the allowlist.';

  @override
  String get outboundNoRules => 'Nothing has been decided yet.';

  @override
  String get outboundDelete => 'Delete';

  @override
  String get outboundDeleteTitle => 'Delete this rule?';

  @override
  String get outboundDeleteBody => 'What it covered is proposed again.';

  @override
  String get outboundDeleteConfirm => 'Delete the rule';

  @override
  String get outboundAllHosts => 'All hosts';

  @override
  String outboundSeenOn(int count) {
    return 'seen on $count';
  }

  @override
  String get outboundAnyPort => 'Any port';

  @override
  String get outboundInternal => 'Own network';

  @override
  String get outboundAnywhere => 'Any address';

  @override
  String get outboundProgram => 'Program';

  @override
  String get outboundDestination => 'Destination';

  @override
  String get outboundPort => 'Port';

  @override
  String get outboundProtocol => 'Protocol';

  @override
  String get outboundBothProtocols => 'TCP and UDP';

  @override
  String get outboundOnlyUdp => 'UDP only';

  @override
  String get outboundHost => 'Host';

  @override
  String get outboundDecision => 'Decision';

  @override
  String get outboundShowMore => 'Show more';

  @override
  String get outboundFormTitle => 'Add a rule';

  @override
  String get outboundProgramHint => 'Full path of the program.';

  @override
  String get outboundDestinationHint =>
      'An address, a network, internal (own network) or any (any address).';

  @override
  String get outboundPortHint => '0 is any port.';

  @override
  String get outboundHostHint =>
      'Name or id of a host with a sensor. Empty is all hosts.';

  @override
  String get outboundUnknownHost =>
      'No host with a sensor has this name or id, or several share the name.';

  @override
  String get outboundAdd => 'Add rule';

  @override
  String get securityTabLearning => 'Learning';

  @override
  String get learningIntro =>
      'Some rules report what is new. They first learn what is normal on a host and stay silent about it meanwhile.';

  @override
  String learningNotice(int count, String until, String rules) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count rules are still learning what is normal and report nothing new yet, until $until: $rules.',
      one:
          '1 rule is still learning what is normal and reports nothing new yet, until $until: $rules.',
    );
    return '$_temp0';
  }

  @override
  String learningImmediate(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count rules report from the start',
      one: '1 rule reports from the start',
    );
    return '$_temp0';
  }

  @override
  String get coverageTitle => 'What is watched';

  @override
  String get coverageHint =>
      'Nothing found can mean two things: nothing happened, or nobody looked. This page tells the two apart.';

  @override
  String get coverageNoChannel => 'Nobody is told when something is found';

  @override
  String get coverageNoChannelHint =>
      'No channel gets security messages, so a break-in would only be visible here. Add a channel, such as e-mail, Slack or Telegram, or choose one you have.';

  @override
  String get coverageAddChannel => 'Add a channel';

  @override
  String get coverageChooseChannel => 'Choose a channel';

  @override
  String coverageGroupsTodo(int count) {
    return 'Needs something from you ($count)';
  }

  @override
  String coverageGroupsOptional(int count) {
    return 'Extra protection you can add ($count)';
  }

  @override
  String coverageGroupsOn(int count) {
    return 'Watched ($count)';
  }

  @override
  String get coverageStatesOn => 'On';

  @override
  String get coverageStatesWaiting => 'Waiting';

  @override
  String get coverageStatesOff => 'Off';

  @override
  String coverageOfHosts(int on, int total) {
    return '$on of $total hosts';
  }

  @override
  String get coverageSetUp => 'Set up';

  @override
  String get coverageEvaluatedAt => 'As of';

  @override
  String get coverageAreasChannelsName => 'Messages';

  @override
  String get coverageAreasChannelsAbout =>
      'Where findings are sent at once: e-mail, Slack, Telegram and others.';

  @override
  String get coverageAreasSensorsName => 'Security sensor';

  @override
  String get coverageAreasSensorsAbout =>
      'A small program on a host that sees changed files, started programs and connections.';

  @override
  String get coverageAreasSystemLogName => 'System log';

  @override
  String get coverageAreasSystemLogAbout =>
      'Logins, sudo and accounts. Without it, nobody sees who signs in.';

  @override
  String get coverageAreasProcessesName => 'Started programs';

  @override
  String get coverageAreasProcessesAbout =>
      'Programs that should not start, such as a shell opened by the web server.';

  @override
  String get coverageAreasConnectionsName => 'Outbound connections';

  @override
  String get coverageAreasConnectionsAbout =>
      'Connections to addresses a program never talked to before.';

  @override
  String get coverageAreasPortsName => 'New listening ports';

  @override
  String get coverageAreasPortsAbout =>
      'A program that other machines can suddenly reach.';

  @override
  String get coverageAreasSetupName => 'Settings of the hosts';

  @override
  String get coverageAreasSetupAbout =>
      'Weak settings, such as SSH that accepts passwords.';

  @override
  String get coverageAreasBackupsName => 'Backups';

  @override
  String get coverageAreasBackupsAbout =>
      'Whether backups are still made and can be read.';

  @override
  String get coverageAreasDecoyFilesName => 'Decoy files';

  @override
  String get coverageAreasDecoyFilesAbout =>
      'Files nobody needs. Whoever opens one is looking for something.';

  @override
  String get coverageAreasDecoySshName => 'Decoy SSH accounts';

  @override
  String get coverageAreasDecoySshAbout =>
      'Account names that exist nowhere. Whoever tries one found the name where only an intruder would look.';

  @override
  String get coverageAreasVulnerabilitiesName => 'Vulnerable packages';

  @override
  String get coverageAreasVulnerabilitiesAbout =>
      'Installed software with known security holes.';

  @override
  String get coverageAreasDatabasesName => 'Databases';

  @override
  String get coverageAreasDatabasesAbout =>
      'Changes in databases that should not happen, such as a new administrator.';

  @override
  String get coverageAreasCustomChecksName => 'Your own checks';

  @override
  String get coverageAreasCustomChecksAbout =>
      'Questions to your databases that only you can write.';

  @override
  String get coverageAreasScanNetworkName => 'Network scan';

  @override
  String get coverageAreasScanNetworkAbout =>
      'Looks at your servers from outside, like an attacker would.';

  @override
  String get coverageAreasScanWebName => 'Website scan';

  @override
  String get coverageAreasScanWebAbout =>
      'Looks for known holes in your websites.';

  @override
  String get coverageAreasScanGithubName => 'GitHub';

  @override
  String get coverageAreasScanGithubAbout =>
      'Secrets, settings and permissions of your repositories.';

  @override
  String get coverageAreasScanImageName => 'Container images';

  @override
  String get coverageAreasScanImageAbout =>
      'Known holes in the images you run.';

  @override
  String get coverageAreasCodeScansName => 'Code scans';

  @override
  String get coverageAreasCodeScansAbout =>
      'Results of scanners that run in your CI.';

  @override
  String get coverageAreasOutsideName => 'Ports that the internet reaches';

  @override
  String get coverageAreasOutsideAbout =>
      'What a public index of open ports says about your addresses. Your addresses go to that index, so it is off until you switch it on.';

  @override
  String get coverageAreasInboundName => 'Who reaches hosts from the internet';

  @override
  String get coverageAreasInboundAbout =>
      'Hosts behind a proxy or CDN: says when another public address connects directly. You say who is expected.';

  @override
  String get coverageAreasDmarcName => 'E-mail senders';

  @override
  String get coverageAreasDmarcAbout =>
      'Who sends e-mail in the name of your domains.';

  @override
  String get coverageAreasProgramOriginName => 'Program origin';

  @override
  String get coverageAreasProgramOriginAbout =>
      'Whether what runs was built by your CI.';

  @override
  String get coverageAreasMachinesName => 'Unknown machines';

  @override
  String get coverageAreasMachinesAbout => 'New machines in your network.';

  @override
  String get coverageAreasReviewName => 'Reviews with AI';

  @override
  String get coverageAreasReviewAbout =>
      'Claude looks at a finding and says what it thinks.';

  @override
  String get coverageAreasBlockingName => 'Blocking addresses';

  @override
  String get coverageAreasBlockingAbout =>
      'Shutting an address out at your firewall from a finding.';

  @override
  String get coverageAreasHostIdentityName => 'Host identity';

  @override
  String get coverageAreasHostIdentityAbout =>
      'Keeps somebody else from sending data in the name of a host.';

  @override
  String get coverageReasonsNoChannel => 'No channel gets security messages.';

  @override
  String get coverageReasonsNoHosts => 'No Linux host reports yet.';

  @override
  String get coverageReasonsSomeHosts =>
      'Not every host has it. The list below shows which ones.';

  @override
  String get coverageReasonsNotInstalled =>
      'The security sensor is not installed on any host.';

  @override
  String get coverageReasonsNotSet => 'Not set up yet.';

  @override
  String get coverageReasonsSwitchedOff => 'Somebody switched it off.';

  @override
  String get coverageReasonsNoData => 'No data has arrived yet.';

  @override
  String get coverageReasonsNoScanner =>
      'Scans are switched off, or there is no scanner.';

  @override
  String get coverageReasonsNoTarget =>
      'The scanner has nothing to look at yet. Add a target.';

  @override
  String get coverageReasonsObserve => 'It only watches and refuses nothing.';

  @override
  String get coverageHosts => 'Hosts';

  @override
  String get coverageHostsHint =>
      'What is seen of each Linux host. Those with the most missing come first.';

  @override
  String coverageAllHosts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Show all $count hosts',
      one: 'Show $count host',
    );
    return '$_temp0';
  }

  @override
  String get coveragePartsSensor => 'Sensor';

  @override
  String get coveragePartsSystemLog => 'System log';

  @override
  String get coveragePartsFiles => 'Files';

  @override
  String get coveragePartsProcesses => 'Programs';

  @override
  String get coveragePartsConnections => 'Connections';

  @override
  String get coveragePartsDecoyFiles => 'Decoy files';

  @override
  String get coverageSensorStatesOk => 'Running';

  @override
  String get coverageSensorStatesSilent => 'Silent';

  @override
  String get coverageSensorStatesDegraded => 'Sees only a part';

  @override
  String get coverageSensorStatesNone => 'Not installed';

  @override
  String get coverageYes => 'Yes';

  @override
  String get coverageNo => 'No';

  @override
  String get coverageAttack => 'Ways of attacking (MITRE ATT&CK)';

  @override
  String get coverageAttackHint =>
      'ATT&CK is a public list of what attackers do. openlog cannot see everything on it; here is what its rules look for.';

  @override
  String coverageAttackCount(int on, int total) {
    return '$on of the $total techniques that openlog has rules for are watched now.';
  }

  @override
  String coverageTechniques(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count techniques',
      one: '$count technique',
    );
    return '$_temp0';
  }

  @override
  String coverageQuietRules(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count rules find nothing at the moment, whatever happens',
      one: '$count rule finds nothing at the moment, whatever happens',
    );
    return '$_temp0';
  }

  @override
  String get coverageRuleReasonsDisabled => 'Switched off.';

  @override
  String get coverageRuleReasonsNoData => 'The data it reads does not arrive.';

  @override
  String get coverageRuleReasonsFailing => 'It cannot be evaluated.';

  @override
  String get coverageRuleReasonsOutdated => 'Its last result is too old.';

  @override
  String get systemLogTitle => 'Switch on the system log';

  @override
  String systemLogMissing(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count hosts send no system log. Nobody sees logins, sudo or new accounts there.',
      one:
          '$count host sends no system log. Nobody sees logins, sudo or new accounts there.',
    );
    return '$_temp0';
  }

  @override
  String get systemLogHow =>
      'Run this on the host. It lets the openlog agent read the system log:';

  @override
  String get systemLogAfter =>
      'It takes a minute until the first lines arrive. Needs a current openlog agent on the host.';

  @override
  String get protectionTitle => 'Changes that weaken the protection';

  @override
  String get protectionHint =>
      'Whoever breaks into an account switches the alarm off first. So every such change is listed here and told to your channels, whoever made it. If it was not you, undo it and look at the account.';

  @override
  String get protectionEmpty => 'Nobody has weakened the protection.';

  @override
  String get protectionEveryRule => 'every rule';

  @override
  String protectionTold(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count channels were told.',
      one: '$count channel was told.',
    );
    return '$_temp0';
  }

  @override
  String get protectionToldNobody => 'Nobody was told.';

  @override
  String get protectionUndo => 'Undo';

  @override
  String get protectionConfirmUndo => 'Yes, restore it';

  @override
  String get protectionUndone => 'Undone';

  @override
  String get protectionByHand => 'Cannot be undone here';

  @override
  String get protectionIdentityModesOff => 'off';

  @override
  String get protectionIdentityModesObserve => 'observe only';

  @override
  String get protectionIdentityModesEnforce => 'enforced';

  @override
  String get protectionKindsRuleOff => 'Rule switched off';

  @override
  String get protectionKindsRuleDeleted => 'Rule deleted';

  @override
  String get protectionKindsRuleLowered => 'Severity of a rule lowered';

  @override
  String get protectionKindsChannelRemoved =>
      'Channel gets no security messages any more';

  @override
  String get protectionKindsChannelChanged =>
      'Channel now sends to another place';

  @override
  String get protectionKindsThresholdRaised =>
      'Fewer findings are sent at once, only from this severity on';

  @override
  String get protectionKindsDigestOff => 'Daily digest switched off';

  @override
  String get protectionKindsDecoysRemoved => 'Decoy SSH accounts removed';

  @override
  String get protectionKindsLogKeepShortened =>
      'Logs about logins are kept for fewer days';

  @override
  String get protectionKindsMute => 'All messages muted';

  @override
  String get protectionKindsLearningEnded => 'Learning ended early';

  @override
  String get protectionKindsStrictOff => 'Strict mode switched off';

  @override
  String get protectionKindsExceptionWide =>
      'Exception for many findings at once';

  @override
  String get protectionKindsOutboundOff =>
      'New outbound connections are not reported any more';

  @override
  String get protectionKindsInboundOff =>
      'Connections from the internet are not reported any more';

  @override
  String get protectionKindsSensorRemoved => 'Security sensor removed';

  @override
  String get protectionKindsBaselineReset =>
      'All files of a host count as normal from now on';

  @override
  String get protectionKindsScannerOff => 'Scans switched off';

  @override
  String get protectionKindsScannerRemoved => 'Scanner removed';

  @override
  String get protectionKindsScanTargetOff => 'No longer scanned';

  @override
  String get protectionKindsFirewallOff =>
      'Firewall for blocking switched off or removed';

  @override
  String get protectionKindsReviewOff => 'Reviews with AI switched off';

  @override
  String get protectionKindsOriginOff =>
      'Program origin is not checked any more';

  @override
  String get protectionKindsCheckOff => 'Custom check switched off';

  @override
  String get protectionKindsCheckDeleted => 'Custom check deleted';

  @override
  String get protectionKindsIdentityMode => 'Host identity lowered';

  @override
  String get protectionKindsTwoFactorOff =>
      'Two-factor sign-in is not required any more';

  @override
  String get protectionKindsBackupOff => 'openlog\'s own backups switched off';

  @override
  String get protectionKindsBackupTestOff =>
      'Restore test of openlog\'s own backups switched off';

  @override
  String get protectionKindsBackupKeyChanged =>
      'Encryption key of openlog\'s own backups changed or removed';

  @override
  String get securityLogIntro =>
      'Log lines about logins, sudo and accounts. They are kept longer than other logs, because a break-in is often noticed weeks later.';

  @override
  String securityLogKeep(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Kept for $count days; change that under Settings.',
      one: 'Kept for $count day; change that under Settings.',
    );
    return '$_temp0';
  }

  @override
  String get securityLogSearch => 'Search';

  @override
  String get securityLogSearchPlaceholder => 'User, address or program';

  @override
  String get securityLogRange => 'Time';

  @override
  String securityLogLastDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Last $count days',
      one: 'Last 24 hours',
    );
    return '$_temp0';
  }

  @override
  String get securityLogSubmit => 'Search';

  @override
  String get securityLogEmpty =>
      'No line matches. A host that sends no system log is missing here; the coverage page shows which ones.';

  @override
  String get securityLogNewer => 'Newer';

  @override
  String get securityLogOlder => 'Older';

  @override
  String get allowPort =>
      'You say that this program may listen on this port. It is not reported again, and open findings about it are closed.';

  @override
  String get allowOutbound =>
      'You say that this program may connect there. It is not reported again, and open findings about it are closed.';

  @override
  String get allowWhere => 'Where does this hold?';

  @override
  String allowThisHost(String host) {
    return 'Only on $host';
  }

  @override
  String get allowEveryHost => 'On every host';

  @override
  String get allowNote => 'Note (optional)';

  @override
  String get exceptionPatternsTitle => 'Exceptions for several findings';

  @override
  String get exceptionPatternsHint =>
      'One decision for the same expected thing on many hosts. What it covers is accepted, now and later, until it ends. Nobody is told about it in that time.';

  @override
  String get exceptionPatternsFromFinding => 'Accept on every host…';

  @override
  String get exceptionPatternsAdd => 'Add an exception';

  @override
  String exceptionPatternsFormIntro(int count) {
    return 'Say what is expected and where. There is no exception without an end; it lasts $count days at most.';
  }

  @override
  String get exceptionPatternsRuleHint =>
      'Choose a rule. * stands for any text.';

  @override
  String get exceptionPatternsRuleShort =>
      'Name a rule; * alone is not enough.';

  @override
  String get exceptionPatternsItem => 'What it is about';

  @override
  String get exceptionPatternsItemHint =>
      'As it is written in the finding. * stands for any text, and empty is everything the rule finds.';

  @override
  String get exceptionPatternsAnything => 'everything the rule finds';

  @override
  String exceptionPatternsPreview(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count open findings would be accepted.',
      one: '$count open finding would be accepted.',
    );
    return '$_temp0';
  }

  @override
  String get exceptionPatternsWide =>
      'This comes close to switching a rule off: a real attack would be accepted as well. Say more precisely what is expected, if you can. Your channels are told about this exception.';

  @override
  String get exceptionPatternsSave => 'Accept';

  @override
  String exceptionPatternsAccepted(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Saved. $count open findings were accepted.',
      one: 'Saved. $count open finding was accepted.',
    );
    return '$_temp0';
  }

  @override
  String get exceptionPatternsEmpty => 'No exception of this kind.';

  @override
  String get exceptionPatternsEmptyEnded =>
      'No exception of this kind has ended yet.';

  @override
  String exceptionPatternsCovers(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'covers $count findings',
      one: 'covers $count finding',
    );
    return '$_temp0';
  }

  @override
  String get exceptionPatternsLastUsed => 'Last used';

  @override
  String get exceptionPatternsEnd => 'End';

  @override
  String get exceptionPatternsConfirmEnd => 'End it and reopen its findings';

  @override
  String get portsTitle => 'Known listening ports';

  @override
  String get portsHint =>
      'Ports that other machines can reach and that raise nothing: a host had them in its first 7 days, or somebody said that they are expected. Remove what does not belong here.';

  @override
  String get portsState => 'State';

  @override
  String get portsAll => 'All';

  @override
  String get portsStatesExpected => 'Expected';

  @override
  String get portsStatesLearned => 'Learned';

  @override
  String get portsStatesReported => 'Reported';

  @override
  String get portsSearch => 'Port, program or host';

  @override
  String get portsAdd => 'Add an expected port';

  @override
  String get portsPort => 'Port';

  @override
  String get portsPortHint => '0 is every port above 32767 of this program.';

  @override
  String get portsProtocol => 'Protocol';

  @override
  String get portsProgram => 'Program';

  @override
  String get portsProgramHint =>
      'The full path, or image:name for a container.';

  @override
  String get portsUnknownProgram => 'unknown program';

  @override
  String get portsEmpty => 'No port here yet.';

  @override
  String get portsRemove => 'Remove';

  @override
  String get portsConfirmRemove => 'Remove; it becomes a finding';

  @override
  String get portsConfirmRemoveAll => 'Remove; hosts that learned it keep it';

  @override
  String get securityImportTitle => 'Import from another tool';

  @override
  String get securityImportHint =>
      'Takes over exceptions, expected logins, connections and ports, decoy accounts and notes from one JSON file. First you see what would happen, and nothing is saved until you say so.';

  @override
  String get securityImportExample => 'What the file looks like';

  @override
  String get securityImportExampleHint =>
      'Every list may be left out. host is the name of a host; without it the entry holds for every host. An exception lasts 90 days at most.';

  @override
  String get securityImportFile => 'File';

  @override
  String get securityImportText => 'Or paste it here';

  @override
  String get securityImportProblemsNotJson => 'This is not valid JSON.';

  @override
  String get securityImportProblemsOtherFormat =>
      'This is not an openlog import file: format must be openlog-security-import.';

  @override
  String get securityImportCheck => 'Check the file';

  @override
  String get securityImportSave => 'Save these entries';

  @override
  String get securityImportPreview =>
      'Nothing is saved yet. These entries would be taken:';

  @override
  String get securityImportSaved => 'Saved:';

  @override
  String get securityImportNothing =>
      'There is nothing in the file that can be taken.';

  @override
  String get securityImportListsExceptions => 'Exceptions';

  @override
  String get securityImportListsExpected => 'Expected logins and sudo';

  @override
  String get securityImportListsOutbound => 'Allowed connections';

  @override
  String get securityImportListsPorts => 'Expected ports';

  @override
  String get securityImportListsDecoyUsers => 'Decoy SSH accounts';

  @override
  String get securityImportListsNotes => 'Notes for reviews';

  @override
  String securityImportWouldAccept(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count open findings would be accepted.',
      one: '$count open finding would be accepted.',
    );
    return '$_temp0';
  }

  @override
  String securityImportAccepted(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count open findings were accepted.',
      one: '$count open finding was accepted.',
    );
    return '$_temp0';
  }

  @override
  String securityImportWrong(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count entries are wrong and are left out:',
      one: '$count entry is wrong and is left out:',
    );
    return '$_temp0';
  }

  @override
  String securityImportEntry(String list, int number) {
    return '$list, entry $number';
  }

  @override
  String get findingSettingsDigestDaily => 'Send it also when nothing is new';

  @override
  String get findingSettingsDigestDailyHint =>
      'Then a day without the digest tells you that something is wrong with openlog or the channel.';

  @override
  String get findingSettingsLanguage => 'Language of the messages';

  @override
  String get findingSettingsLanguageHint =>
      'Of security messages and the answers of the Telegram bot. A channel can have its own; set that in the channel.';

  @override
  String get findingSettingsLanguageLabel => 'Language';

  @override
  String get findingSettingsLanguageOrg => 'As the organization';

  @override
  String get findingSettingsDecoys => 'Decoy SSH accounts';

  @override
  String get findingSettingsDecoysHint =>
      'Think of an account name that exists on no host, and leave it where only an intruder would read it: in an old ~/.ssh/config or a script. Whoever tries to log in with it is reported at once. Do not create the account. It needs the system log of the hosts.';

  @override
  String get findingSettingsDecoyNames => 'Account names';

  @override
  String get findingSettingsDecoyNamesHint =>
      'One per line, at most 20. Names that everybody tries, such as admin or backup, are refused.';

  @override
  String get findingSettingsLogKeep => 'How long logs about logins are kept';

  @override
  String get findingSettingsLogKeepHint =>
      'Lines about logins, sudo and accounts are kept apart from other logs. You find them under Security log.';

  @override
  String get findingSettingsLogKeepDays => 'Days';

  @override
  String get findingSettingsLogKeepDaysHint =>
      '14 to 365. With fewer days, older lines are deleted for good.';

  @override
  String get findingSettingsFixTargets => 'Fix targets';

  @override
  String get findingSettingsFixTargetsHint =>
      'How many days a finding may stay open before it is overdue. Info findings have no target.';

  @override
  String get findingSettingsChannels => 'Notification channels';

  @override
  String get findingSettingsChannelsHint =>
      'Alert routing rules come first: when one matches a finding, its channels are used. The channels chosen here are used only when no routing rule matches.';

  @override
  String get findingSettingsNoChannels =>
      'There is no notification channel yet. Create one under Alerts, Channels.';

  @override
  String get findingSettingsNoneChosen =>
      'No channel is chosen: when no routing rule matches either, nothing is sent.';

  @override
  String get findingSettingsDigest => 'Daily digest';

  @override
  String get findingSettingsDigestHint =>
      'What is not sent at once waits for the digest, and is not sent when the digest is off. In the first week the digest also says which rules still learn.';

  @override
  String get findingSettingsDigestEnabled => 'Send a daily digest';

  @override
  String get findingSettingsDigestHour => 'Hour';

  @override
  String get findingSettingsTimezone => 'Time zone';

  @override
  String get findingSettingsTimezoneHint =>
      'Also of the times in every security message.';

  @override
  String get outboundLearnedCounts =>
      'What a host connected to in its first 7 days counts as allowed';

  @override
  String get outboundLearnedCountsHint =>
      'Switch this off to allow only what you allowed yourself. Expect many findings until the list is complete.';

  @override
  String get securityTabCoverage => 'Coverage';

  @override
  String get securityTabLog => 'Security log';

  @override
  String get settingsUnsaved => 'You have changes that are not saved.';

  @override
  String get unsavedStay => 'Keep editing';

  @override
  String get unsavedLeaveTitle => 'Leave without saving?';

  @override
  String get unsavedLeaveBody => 'What you changed here is lost.';

  @override
  String get unsavedLeave => 'Leave';

  @override
  String get findingSettingsTitle => 'Messages and deadlines';

  @override
  String get findingSettingsIntro =>
      'Who is told, when and in which language; decoy accounts, how long logs about logins are kept, and by when a finding should be fixed.';

  @override
  String findingSettingsDaysFor(String severity) {
    return '$severity (days)';
  }

  @override
  String get coverageMissing => 'Missing';

  @override
  String channelLanguage(String language) {
    return 'Messages in $language';
  }

  @override
  String learningWithoutLog(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count hosts with an agent send no system log. Nobody can see logins or sudo there.',
      one:
          '1 host with an agent sends no system log. Nobody can see logins or sudo there.',
    );
    return '$_temp0';
  }

  @override
  String get learningOpen => 'See what is learned';

  @override
  String get learningHostWithoutLog =>
      'This host sends no system log, so logins and sudo are neither learned nor reported.';

  @override
  String learningUntil(String time) {
    return 'until $time';
  }

  @override
  String learningSince(String time) {
    return 'done since $time';
  }

  @override
  String learningEndedAt(String time) {
    return 'ended by a person on $time';
  }

  @override
  String learningOnHosts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'on $count hosts',
      one: 'on 1 host',
    );
    return '$_temp0';
  }

  @override
  String get learningStateStrict => 'Strict';

  @override
  String get learningStateSilent => 'Reports nothing';

  @override
  String get learningStateLearning => 'Learning';

  @override
  String get learningStateLearned => 'Active';

  @override
  String get learningStateWaiting => 'Waiting';

  @override
  String get learningStrictHint => 'Reports everything that is not expected.';

  @override
  String get learningSilentHint => 'Alerts for the allowlist are off.';

  @override
  String get learningLearnedHint => 'Reports what is new on every host.';

  @override
  String get learningWaitingHint =>
      'No host has sent what this rule reads yet.';

  @override
  String get learningEndRule => 'End learning now';

  @override
  String get learningEndAll => 'End learning for all rules';

  @override
  String get learningEndHost => 'End learning here';

  @override
  String get learningEndTitle => 'End learning?';

  @override
  String get learningEndBody =>
      'What was seen until now counts as normal, also what somebody did who was already inside. Everything new is reported from now on. Look at what was learned first.';

  @override
  String get learningEndConfirm => 'Report everything new';

  @override
  String get learningStrict => 'Strict mode';

  @override
  String learningHosts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count hosts are learning',
      one: '1 host is learning',
    );
    return '$_temp0';
  }

  @override
  String get learningLearned => 'What was learned';

  @override
  String get learningLearnedIntro =>
      'What the rule knows and does not report. Remove what does not belong here: it is reported the next time it is seen.';

  @override
  String get learningNoLearned => 'Nothing has been learned here yet.';

  @override
  String get learningSearch => 'User, address, program or host';

  @override
  String get learningUnknownUser => 'user not recorded';

  @override
  String get learningWasReported => 'Reported when it was new';

  @override
  String get learningIsExpected => 'Expected';

  @override
  String learningSeen(String first, String last) {
    return '$first to $last';
  }

  @override
  String learningTimes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count times',
      one: '1 time',
    );
    return '$_temp0';
  }

  @override
  String get learningRemove => 'Remove';

  @override
  String get learningRemoveTitle => 'Report it again?';

  @override
  String get learningRemoveBody => 'The next time it is seen, it is reported.';

  @override
  String get expectedTitle => 'What you expect';

  @override
  String get expectedIntro =>
      'These are never reported as new or unexpected. Every other rule still looks at them.';

  @override
  String get expectedEmpty => 'No entries.';

  @override
  String get expectedActive => 'In force';

  @override
  String get expectedEnded => 'Ended';

  @override
  String get expectedNoEnd => 'No end';

  @override
  String get expectedAddLogin => 'Add a login';

  @override
  String get expectedAddSudo => 'Add a use of sudo';

  @override
  String get expectedThis => 'This is expected';

  @override
  String get expectedMark => 'Mark as expected';

  @override
  String get expectedFormIntro =>
      'Say how far this goes. What you enter is no longer reported, and open findings it covers are closed.';

  @override
  String get expectedUser => 'User';

  @override
  String get expectedNetwork => 'Address or network';

  @override
  String get expectedNetworkHint =>
      'Such as 192.0.2.7 or 192.0.2.0/24. Empty means any.';

  @override
  String get expectedAnyHint => 'Empty means any.';

  @override
  String get expectedTarget => 'Runs as';

  @override
  String get expectedCommand => 'Command';

  @override
  String get expectedCommandHint =>
      'The whole command with its path, such as /usr/bin/apt-get *. * is any text. Empty means every command.';

  @override
  String expectedWider(String network) {
    return 'Use $network';
  }

  @override
  String get expectedEveryCommand => 'Every command';

  @override
  String get expectedHost => 'Host';

  @override
  String get expectedAllHosts => 'All hosts';

  @override
  String get expectedUntil => 'Until';

  @override
  String get vulnCovered => 'Checked.';

  @override
  String get vulnPartlyCovered => 'Checked in part.';

  @override
  String get vulnNotCovered => 'Not covered.';

  @override
  String vulnFixedOnly(String release) {
    return 'The feed for $release lists only flaws that have a fix. Those without one do not appear here.';
  }

  @override
  String get vulnUnnamedOs => 'unknown system';

  @override
  String vulnCoverageSummary(int all, int not, int partial) {
    return 'Of $all hosts, $not are not covered and $partial are checked in part';
  }

  @override
  String vulnCoverageHosts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count hosts',
      one: '1 host',
    );
    return '$_temp0';
  }

  @override
  String get vulnReasonNotChecked =>
      'This host has not been checked yet. The next match run will do it.';

  @override
  String get vulnReasonNoPackages =>
      'Its latest inventory snapshot has no package list, so nothing could be compared.';

  @override
  String get vulnReasonUnknownOs =>
      'The host does not report which operating system it runs.';

  @override
  String vulnReasonUnsupportedOs(String os) {
    return 'The feed has no advisories for $os. Its packages may have known flaws that openlog cannot see.';
  }

  @override
  String vulnReasonNoAdvisories(String release) {
    return 'No advisories are stored for $release. The feed was never read, or does not have this release.';
  }

  @override
  String vulnReasonIncompleteFeed(String release) {
    return 'The feed for $release lacks part of the distribution\'s advisories, so some flaws are missing here.';
  }

  @override
  String get vulnReasonOldAgent =>
      'The agent on this host is too old to report source packages, which advisories name. Only packages with the same name as their source are checked; update the agent.';

  @override
  String vulnFixSubscription(String name, String version) {
    return 'Fixed in $version for $name subscribers only';
  }

  @override
  String get vulnFixWont => 'The distribution will not fix it';

  @override
  String get vulnFixNone => 'No fix published';

  @override
  String vulnNeedsSubscription(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count hosts can only get the fix with a subscription.',
      one: '1 host can only get the fix with a subscription.',
    );
    return '$_temp0';
  }

  @override
  String get securityScannerTitle => 'openlog-scanner';

  @override
  String get securityScannerOff =>
      'Scanning is switched off. Switch it on and add targets under Settings.';

  @override
  String get securityScannerNone =>
      'No scanner yet. Set one up under Settings.';

  @override
  String get securityScannerStarting => 'Starting';

  @override
  String get securityScannerRevoked => 'Key revoked';

  @override
  String get securityScannerRevokedHint =>
      'It can no longer ask for work. Remove it under Settings.';

  @override
  String securityScannerPending(String time) {
    return 'A code for a new scanner is waiting, valid until $time.';
  }

  @override
  String securityScannerScansOff(String names) {
    return 'Switched off: $names';
  }

  @override
  String securityScannerToken(String email) {
    return 'GitHub token stored by $email';
  }

  @override
  String get securityScannerTokenUnreadable =>
      'openlog can no longer read the stored GitHub token. Enter it again under Settings.';

  @override
  String securityScannerEnvironment(String names) {
    return 'From its environment, before the console: $names';
  }

  @override
  String securityScannerWindow(String end, String start, String zone) {
    return 'Scans between $start and $end ($zone)';
  }

  @override
  String get securityScannerReady => 'Ready';

  @override
  String get securityScannerPaused => 'Paused';

  @override
  String get securityScannerAway => 'Silent';

  @override
  String securityScannerNotReady(String names) {
    return 'Not ready: $names';
  }

  @override
  String get securityScannerNoEngine =>
      'Cannot start: no connected scanner can do this. OpenVAS is installed separately.';

  @override
  String get securityScannerTargets => 'Targets';

  @override
  String get securityScannerNoTargets =>
      'No targets yet. Add them under Settings.';

  @override
  String get securityScannerUnproven => 'Domain not proven';

  @override
  String get securityScannerTargetOff => 'Off';

  @override
  String get securityScannerNeverRan => 'Not scanned yet';

  @override
  String get securityScannerJobs => 'Last runs';

  @override
  String get securityScannerNoJobs => 'Nothing was scanned yet.';

  @override
  String get securityScannerMore => 'Show more runs';

  @override
  String securityScannerRunning(int percent) {
    return 'Running, $percent%';
  }

  @override
  String securityScannerFindings(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count findings',
      one: '$count finding',
    );
    return '$_temp0';
  }

  @override
  String get securityScannerStop => 'Stop';

  @override
  String get securityScannerStopTitle => 'Stop this scan?';

  @override
  String get securityScannerStopBody =>
      'What was found until now is kept. A stopped scan is partial and closes no finding.';

  @override
  String get securityScannerStopping => 'Stopping';

  @override
  String securityScannerSuppressed(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count log lines of its own',
      one: '$count log line of its own',
    );
    return '$_temp0';
  }

  @override
  String get securityScannerSuppressedHint =>
      'Lines in the host\'s log that this scan caused and that are therefore not reported as findings. A login that succeeded is always reported.';

  @override
  String get securityScanOpenvas => 'Network services (OpenVAS)';

  @override
  String get securityScanNuclei => 'Web exposure (Nuclei)';

  @override
  String get securityScanDomain => 'Mail and certificate records';

  @override
  String get securityScanTrivy => 'Image packages (Trivy)';

  @override
  String get securityScanGithub => 'GitHub audit';

  @override
  String get exposureTitle => 'Ports that the internet reaches';

  @override
  String exposureHint(String url) {
    return 'openlog asks a public index ($url) once a day about each public address of your hosts. Only the address is sent, and openlog itself connects to nothing.';
  }

  @override
  String get exposureNone =>
      'None of your hosts has reported a public address yet. Hosts behind a router only know their private one; enter the public one below.';

  @override
  String get exposureEntered => 'Entered by hand';

  @override
  String get exposureNotYet => 'Not asked yet';

  @override
  String get exposureClosed => 'No open port seen';

  @override
  String get exposureCdn => 'Behind a CDN: the ports are the CDN\'s';

  @override
  String exposureAnswered(String time) {
    return 'Answer of $time';
  }

  @override
  String get exposureSettings => 'Settings';

  @override
  String get exposureEnabled => 'Ask about the public addresses of my hosts';

  @override
  String get exposureNotAllowed =>
      'Switched off for this server (OPENLOG_SECURITY_EXPOSURE_URL or OPENLOG_SECURITY_ADDRESS_LOOKUPS).';

  @override
  String get exposureAllowedPorts => 'Allowed ports';

  @override
  String get exposureAllowedPortsHint =>
      'Ports that are meant to be open. Every other open port is a finding.';

  @override
  String get exposureBadPorts =>
      'Enter ports between 1 and 65535, separated by commas.';

  @override
  String get exposureAddresses => 'Further public addresses';

  @override
  String get exposureAddressesHint =>
      'Such as that of a router in front of your servers. Only your own.';

  @override
  String get exposureSave => 'Save';

  @override
  String get exposureSaved => 'Saved.';

  @override
  String get exposureNotSaved => 'This could not be saved. Try again.';

  @override
  String get securityScannerTemplatesOff =>
      'Newer Nuclei templates are not fetched.';

  @override
  String get securityScannerOthers => 'Latest run per scanner and scope';

  @override
  String get roleSecurityReader => 'Security reader';

  @override
  String get roleSecurityReaderHint =>
      'Reads what a viewer reads and the security findings, and changes nothing.';

  @override
  String get roleScanner => 'Scanner';

  @override
  String get roleScannerHint =>
      'Only for openlog-scanner: takes the scan that is due and sends its results.';

  @override
  String get changesUnusualFirst => 'Unusual first';

  @override
  String get changeDuringDeployment => 'During a deployment';

  @override
  String get changeDuringDeploymentHint =>
      'A release usually changes this and there was one near it, so it is sorted after the others. That is not proof: whoever can send traces can make a deployment appear.';

  @override
  String get securityDeploymentHint =>
      'Every change this finding reports happened next to a deployment. It is sorted after others of the same severity; its severity, fix target and notifications are the same. A deployment is what the traces say, not proof.';

  @override
  String get attacksTitle => 'Attacks';

  @override
  String get attackOne => 'Attack';

  @override
  String get attacksIntro =>
      'Findings that belong together: they share a public address or a file, or a user or program on one host, each within two hours of the next.';

  @override
  String get attacksEmpty => 'No attack. A finding on its own is not one.';

  @override
  String get attacksNotLoaded => 'The attacks could not be loaded.';

  @override
  String get attacksAll => 'Show resolved ones too';

  @override
  String get attackPartOf => 'This finding is part of an attack.';

  @override
  String get attackOpen => 'Open the attack';

  @override
  String attackOpenOf(int open, int total) {
    return '$open of $total open';
  }

  @override
  String attackRaised(String reasons) {
    return 'One step more severe than its worst finding: $reasons.';
  }

  @override
  String get attackRaisedHosts => 'it is on several hosts';

  @override
  String get attackRaisedPhases => 'it combines access, execution or network';

  @override
  String get attackAcknowledge => 'Acknowledge all';

  @override
  String get attackResolve => 'Resolve all';

  @override
  String get attackResolveTitle => 'Resolve every finding of this attack?';

  @override
  String get attackReopen => 'Reopen all';

  @override
  String get attackTimeline => 'Timeline';

  @override
  String get attackTimelineHint =>
      'The samples its findings kept, oldest first. A finding keeps at most 10, so this is not everything that happened.';

  @override
  String get attackPhaseAccess => 'Access';

  @override
  String get attackPhaseExecution => 'Execution';

  @override
  String get attackPhaseNetwork => 'Network';

  @override
  String get contextTitle => 'When it opened';

  @override
  String get contextSomeContainer => 'Yes, which one is not known';

  @override
  String get contextProcess => 'Program';

  @override
  String get contextCommand => 'Command';

  @override
  String get contextParent => 'Started by';

  @override
  String get contextKnownExploited => 'Used in attacks (CISA KEV)';

  @override
  String get contextChain => 'Program and its parents';

  @override
  String get contextPid => 'Process ID';

  @override
  String get contextParentPid => 'Parent process ID';

  @override
  String get contextDirectory => 'Directory';

  @override
  String get contextUser => 'User';

  @override
  String get contextTargetUser => 'Ran as';

  @override
  String get contextLoginUser => 'Logged in as';

  @override
  String get contextLoginMethod => 'Login method';

  @override
  String get contextLoginAddress => 'Last SSH login from';

  @override
  String get contextLoginAt => 'Last SSH login at';

  @override
  String get contextLoginOthers => 'Same user also from';

  @override
  String get contextContainer => 'Container';

  @override
  String get contextImage => 'Image';

  @override
  String get contextUnit => 'systemd unit';

  @override
  String get contextRemoteAddress => 'Remote address';

  @override
  String get contextRemotePort => 'Remote port';

  @override
  String get contextFile => 'File';

  @override
  String get contextFileOwner => 'File owner';

  @override
  String get contextPackage => 'Package';

  @override
  String get addressTitle => 'Addresses';

  @override
  String get addressKindC2 => 'Controls malware';

  @override
  String get addressKindHijacked => 'Criminal network';

  @override
  String get addressKindTor => 'Tor exit';

  @override
  String get addressNotPublic => 'Not a public address';

  @override
  String addressOwnHost(String name) {
    return 'One of your hosts: $name';
  }

  @override
  String addressReport(int score, int reports) {
    return 'AbuseIPDB score $score of 100, $reports reports in 90 days';
  }

  @override
  String get addressNothing =>
      'Nothing is known about it, or it was not looked up.';

  @override
  String get timelineTitle => 'Around this finding';

  @override
  String get timelineHint =>
      'What openlog knows about the same host, service or address in the time around it. Opening it is written to the audit log.';

  @override
  String get timelineShow => 'Show the timeline';

  @override
  String get timelineWindow => 'Before and after';

  @override
  String get timelineWindow15m => '15 minutes';

  @override
  String get timelineWindow1h => '1 hour';

  @override
  String get timelineWindow6h => '6 hours';

  @override
  String get timelineWindow24h => '24 hours';

  @override
  String get timelineCorrelation =>
      'These events are close in time. That is correlation: nothing here says that one caused another.';

  @override
  String timelineAddresses(String addresses) {
    return 'Also looked for: $addresses';
  }

  @override
  String timelineFailed(String source, String message) {
    return '$source could not be read, so events may be missing: $message';
  }

  @override
  String timelineCut(String sources) {
    return 'Only part is shown, because there was too much: $sources';
  }

  @override
  String timelineMissing(String sources) {
    return 'Not recorded here: $sources';
  }

  @override
  String get timelineTruncated =>
      'Only the events closest to the finding are shown.';

  @override
  String get timelineEmpty =>
      'Nothing was recorded in this time. Traces, logs and changes are only kept for a while.';

  @override
  String timelineBetween(String from, String to) {
    return 'Between $from and $to';
  }

  @override
  String timelineTimes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count times',
      one: '$count time',
    );
    return '$_temp0';
  }

  @override
  String timelineService(String name) {
    return 'Service $name';
  }

  @override
  String timelineAddress(String address) {
    return 'from $address';
  }

  @override
  String get timelineNewError => 'New';

  @override
  String get timelineOpenTrace => 'Open the trace';

  @override
  String get timelineOpenFinding => 'Open the finding';

  @override
  String get timelineSourceFindings => 'Findings';

  @override
  String get timelineSourceRequests => 'Requests';

  @override
  String get timelineSourceErrors => 'Errors';

  @override
  String get timelineSourceLogins => 'Logins';

  @override
  String get timelineSourceChanges => 'Changes';

  @override
  String get timelineSourceDeployments => 'Deployments';

  @override
  String get timelineSourceHostEvents => 'Processes and connections';

  @override
  String get timelineRelationThis => 'This finding';

  @override
  String get timelineRelationSubject => 'Same subject';

  @override
  String get timelineRelationHost => 'Same host';

  @override
  String get timelineRelationService => 'Same service';

  @override
  String get timelineRelationAddress => 'Same address';

  @override
  String get timelineTypeFinding => 'Finding';

  @override
  String get timelineTypeFindingOpened => 'Finding opened';

  @override
  String get timelineTypeFindingResolved => 'Finding resolved';

  @override
  String get timelineTypeProbe => 'Probing requests';

  @override
  String get timelineTypeStatusBurst => 'Many refused or failed requests';

  @override
  String get timelineTypeNewRoute => 'Route not used in the week before';

  @override
  String get timelineTypeAddressRequests => 'Requests from the address';

  @override
  String get timelineTypeError => 'Error';

  @override
  String get timelineTypeLoginOk => 'SSH login';

  @override
  String get timelineTypeLoginFailed => 'Failed SSH logins';

  @override
  String get timelineTypeInventoryChange => 'Inventory change';

  @override
  String get timelineTypeDeployment => 'Deployment';

  @override
  String get timelineTypeProcess => 'Process started';

  @override
  String get timelineTypeConnection => 'Connection opened';

  @override
  String get timelineTypeFile => 'File changed';

  @override
  String get timelineDetailRule => 'Rule';

  @override
  String get timelineDetailSource => 'Source';

  @override
  String get timelineDetailStatus => 'Status';

  @override
  String get timelineDetailAnswered => 'Answered with success';

  @override
  String get timelineDetailTool => 'Tool';

  @override
  String get timelineDetailRefused => 'Refused or failed';

  @override
  String get timelineDetailErrorType => 'Error type';

  @override
  String get timelineDetailUser => 'User';

  @override
  String get timelineDetailCategory => 'Category';

  @override
  String get timelineDetailKind => 'Change';

  @override
  String get timelineDetailPackage => 'Package';

  @override
  String get timelineDetailPrevious => 'Before';

  @override
  String get timelineDetailEnvironment => 'Environment';

  @override
  String get serviceTabLibraries => 'Libraries';

  @override
  String get appVulnsTitle => 'Libraries of applications';

  @override
  String get appVulnsHint =>
      'What to fix first is on top: exploited in the wild, then in use, then severity. “Installed” means that no agent saw it in use, not that it is unused.';

  @override
  String get appVulnsLoaded => 'In use';

  @override
  String get appVulnsInstalled => 'Installed';

  @override
  String get appVulnsNoFix => 'No fixed version is known.';

  @override
  String get appVulnsEmpty => 'No vulnerable library found.';

  @override
  String get appVulnsEmptyHint =>
      'That says something only for applications whose openlog agent reports its libraries: Node.js, Go, PHP (Composer) and Python.';

  @override
  String get librariesVulnerable => 'Vulnerable';

  @override
  String get librariesAll => 'All libraries';

  @override
  String librariesReported(int count, String when) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'From $count reports, the newest $when',
      one: 'From $count report, the newest $when',
    );
    return '$_temp0';
  }

  @override
  String get librariesTruncated =>
      'A list was longer than is taken, so some libraries are missing here and were not checked.';

  @override
  String librariesUnmatched(String ecosystems) {
    return 'openlog has no advisories for $ecosystems, so these libraries were not checked.';
  }

  @override
  String get librariesNone => 'This service has not reported its libraries.';

  @override
  String get librariesNoneHint =>
      'The openlog agents for Node.js, Go, PHP (Composer) and Python send them once per start; update the agent and restart the application.';

  @override
  String get librariesSearch => 'Library contains';

  @override
  String get librariesNoMatch => 'No library matches.';

  @override
  String librariesHosts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count hosts',
      one: '$count host',
    );
    return '$_temp0';
  }

  @override
  String vulnWorkCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count things to do now',
      one: '$count thing to do now',
    );
    return '$_temp0';
  }

  @override
  String get vulnWorkNone => 'Nothing to do now';

  @override
  String get vulnWorkNoneChecked =>
      'Nothing to do on the hosts that were checked';

  @override
  String get vulnWorkUnknown => 'Nobody has looked yet';

  @override
  String vulnWorkNoneHint(String n) {
    return '$n vulnerabilities are waiting for a fix.';
  }

  @override
  String vulnWorkChecked(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count hosts checked',
      one: '$count host checked',
    );
    return '$_temp0';
  }

  @override
  String vulnWorkVulns(String n) {
    return '$n CVE';
  }

  @override
  String get vulnWorkWaiting => 'Not work for now';

  @override
  String get vulnWaitingNoFix => 'No fix yet';

  @override
  String get vulnWaitingSubscription => 'Subscription only';

  @override
  String get vulnWaitingOldKernels => 'Old kernels';

  @override
  String get vulnWaitingLow => 'Medium and low';

  @override
  String get vulnWaitingNoFixHint =>
      'The distribution has published no fix. It becomes work here as soon as there is one.';

  @override
  String get vulnWaitingSubscriptionHint =>
      'The fix exists and only subscribers get it, such as with Ubuntu Pro.';

  @override
  String get vulnWaitingOldKernelsHint =>
      'Kernels that are installed and not running. Removing them frees disk space too.';

  @override
  String get vulnWaitingLowHint =>
      'There is a fix, and none of the flaws is critical, high, exploited or open to the network. An ordinary update closes them.';

  @override
  String vulnActionUpdate(String package) {
    return 'Update $package';
  }

  @override
  String get vulnActionReboot => 'Reboot';

  @override
  String get vulnActionUpdateReboot => 'Update the kernel and reboot';

  @override
  String get vulnActionRemoveKernel => 'Remove old kernels';

  @override
  String vulnActionSubscription(String package, String subscription) {
    return '$package: needs $subscription';
  }

  @override
  String vulnActionNoFix(String package) {
    return '$package: no fix, limit access to it';
  }

  @override
  String vulnExplainUpdate(String to) {
    return 'Installing $to closes everything listed here.';
  }

  @override
  String vulnExplainReboot(String to, String from) {
    return 'The fixed kernel $to is installed, and $from is still running. Only the reboot is missing.';
  }

  @override
  String vulnExplainUpdateReboot(String from) {
    return 'The running kernel $from has a fix that is not installed yet. It takes effect with the reboot.';
  }

  @override
  String get vulnExplainRemoveKernel =>
      'Only kernels that are not running have these flaws. Nobody can use them until the host boots one of them.';

  @override
  String vulnExplainSubscription(
    String to,
    String subscription,
    String package,
  ) {
    return 'The fix $to is only for subscribers of $subscription. Until then, limit who can reach $package, or accept the risk.';
  }

  @override
  String vulnExplainNoFix(String package) {
    return 'The distribution has no fix for $package. Limit who can reach it, turn it off where nobody needs it, or accept the risk.';
  }

  @override
  String vulnActionRemove(String packages) {
    return 'Remove $packages';
  }

  @override
  String vulnExplainRemove(
    String package,
    String to,
    String packages,
    String from,
  ) {
    return 'The distribution builds $package $to without $packages, so the installed $from never gets an update. The first command only shows what would go. Stop when something you need is in its list, otherwise run the second.';
  }

  @override
  String vulnNoteHeld(String packages) {
    return '$packages: on hold. apt asks before it changes a held package, and an ordinary upgrade skips it. Find out why somebody put it on hold before you say yes.';
  }

  @override
  String vulnNoteNotOffered(String packages) {
    return '$packages: the repositories did not have the fix when the host last read them. If the command finds nothing either, the security repository is missing there or its mirror is behind.';
  }

  @override
  String vulnNoteNotOfferedVersion(String packages, String version) {
    return '$packages: the repositories had only $version when the host last read them. If the command finds nothing newer, the security repository is missing there or its mirror is behind.';
  }

  @override
  String vulnNoteOthersFixed(String packages, String package) {
    return '$packages: other packages of $package already have the fix. Either the last update left this one out, and the command above brings it, or the distribution no longer builds it. Run the first command below: when it shows no newer version, remove the package. The second only shows what would go. Stop when something you need is in its list.';
  }

  @override
  String vulnNoteDropped(String packages) {
    return '$packages: the distribution no longer builds it, so the command above leaves it out. The first command below only shows what would go. Stop when something you need is in its list, otherwise run the second.';
  }

  @override
  String get vulnNoteCheck =>
      'If nothing is upgraded, this shows what the host\'s repositories have. No newer version: the fix has not reached them, or the distribution no longer builds the package. A newer one: the package is on hold or pinned.';

  @override
  String get vulnNoteKeptBack =>
      'If apt leaves the kernel out: “kept back” mostly means a package on hold, and this lists those. “Deferred due to phasing” means that Ubuntu hands the update out step by step, and it comes by itself within days.';

  @override
  String get vulnBlockedHeld => 'On hold';

  @override
  String get vulnBlockedNotOffered => 'Not in the host\'s repositories';

  @override
  String vulnBlockedNotOfferedVersion(String version) {
    return 'The host\'s repositories only have $version';
  }

  @override
  String get vulnBlockedOthersFixed => 'Other packages of it have the fix';

  @override
  String get vulnBlockedDropped =>
      'No longer built by the distribution: remove it';

  @override
  String vulnActionOther(String package) {
    return '$package: see the commands';
  }

  @override
  String get vulnExplainOther =>
      'This version of the app does not know this kind of work yet. The commands come from the server; read what they do before you run them.';

  @override
  String vulnNoteHosts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'On $count hosts',
      one: 'On $count host',
    );
    return '$_temp0';
  }

  @override
  String get vulnWorkNeverRuns =>
      'openlog only reads. Run the command on the host yourself.';

  @override
  String get vulnWorkCopy => 'Copy the command';

  @override
  String get vulnWorkGone => 'Nothing is open here any more.';

  @override
  String get vulnAllCves => 'Every CVE';

  @override
  String get vulnSearch => 'Package or CVE';

  @override
  String get navGroupInfrastructure => 'Infrastructure';

  @override
  String get navGroupApplications => 'Applications';

  @override
  String get navGroupExplore => 'Explore';

  @override
  String get navGroupChecks => 'Checks';

  @override
  String get navGroupSecurity => 'Security';

  @override
  String get navGroupManage => 'Administration';

  @override
  String get navAlertRules => 'Alert settings';

  @override
  String get navFindings => 'Findings';

  @override
  String navOpenIncidents(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count open incidents',
      one: '1 open incident',
    );
    return '$_temp0';
  }

  @override
  String incidentTitleAbove(String metric, String value, String limit) {
    return '$metric $value (limit $limit)';
  }

  @override
  String incidentTitleChange(String signal, String value, String normal) {
    return '$signal $value ($normal)';
  }

  @override
  String get incidentWhatChanged => 'See the curve';

  @override
  String incidentTitleBelow(String metric, String value, String limit) {
    return '$metric $value (at least $limit)';
  }

  @override
  String get incidentMetricCpu => 'CPU';

  @override
  String get incidentMetricMemory => 'memory';

  @override
  String get incidentMetricDisk => 'disk';

  @override
  String get incidentMetricErrorRate => 'error rate';

  @override
  String get incidentMetricThroughput => 'throughput';

  @override
  String get incidentMetricErrors => 'errors';

  @override
  String get incidentMetricAvg => 'average duration';

  @override
  String get incidentMetricP95 => 'p95 duration';

  @override
  String get incidentMetricP99 => 'p99 duration';

  @override
  String incidentChart(String metric) {
    return '$metric and its limit';
  }

  @override
  String get incidentChartNone => 'No evaluations are kept for this time.';

  @override
  String get incidentOpenHost => 'Open the host';

  @override
  String get incidentLogsThen => 'Logs at that moment';

  @override
  String get incidentChangesThen => 'Changes before it';

  @override
  String get securityBulkUndo => 'Undo';

  @override
  String securityBulkUndone(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count findings are as they were.',
      one: '1 finding is as it was.',
    );
    return '$_temp0';
  }

  @override
  String get hostFindings => 'Open findings';

  @override
  String get hostNoFindings => 'No open finding on this host.';

  @override
  String hostAllFindings(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count open findings',
      one: '1 open finding',
    );
    return '$_temp0';
  }

  @override
  String get hostNoSensor =>
      'The security sensor is not installed on this host.';

  @override
  String get hostNoSensorHint =>
      'The findings above come from the system log and from scans. The sensor also sees changed SSH keys, sudo rules, services and cron jobs, the programs that start, and where they connect. Install it with the command under Add data in the web console.';

  @override
  String get invNetworkNeighbor => 'Network neighbours';

  @override
  String get securityScanDiscovery => 'Who is on a network';

  @override
  String get machinesTitle => 'Machines without an agent';

  @override
  String get machinesIntro =>
      'Your hosts already know these machines: they are in a neighbour table or at the other end of a connection. An entry closes by itself when its agent reports.';

  @override
  String machinesReporting(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count hosts reported their neighbours in the last 24 hours.',
      one: '$count host reported its neighbours in the last 24 hours.',
    );
    return '$_temp0';
  }

  @override
  String get machinesSearch => 'Address, name or hardware address';

  @override
  String get machinesEmpty => 'Every machine your hosts know has an agent.';

  @override
  String get machinesEmptyFiltered => 'No machine matches.';

  @override
  String get machinesNobodyLooks =>
      'No host reports its neighbours yet. It needs an up-to-date infra agent on Linux.';

  @override
  String get machinesAlertNew => 'Report new machines as findings';

  @override
  String get machinesAlertNewHint =>
      'Medium severity. What turns up in the first 7 days is not reported.';

  @override
  String machinesLearning(String time) {
    return 'Learning until $time';
  }

  @override
  String machinesWithoutSensor(int count, int total) {
    return '$count of $total Linux hosts have no security sensor';
  }

  @override
  String get machineStateAll => 'All';

  @override
  String get machineStateNew => 'New';

  @override
  String get machineStateInstall => 'Install an agent';

  @override
  String get machineStateCannotInstall => 'Cannot have one';

  @override
  String get machineStateNotOurs => 'Not ours';

  @override
  String get machineStateIgnored => 'Ignored';

  @override
  String get machineStateClosed => 'Has an agent now';

  @override
  String get machineDecideCannotInstall => 'Cannot have an agent';

  @override
  String get machineDecideIgnore => 'Ignore until a date';

  @override
  String get machineDecideNew => 'Take the decision back';

  @override
  String machineDecide(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'What happens with $count machines?',
      one: 'What happens with $count machine?',
    );
    return '$_temp0';
  }

  @override
  String get machineChooseDate => 'Choose a date';

  @override
  String get machineReason => 'Note (optional)';

  @override
  String get machineReasonRequired => 'Why it cannot have one';

  @override
  String get machineApply => 'Apply';

  @override
  String get machineSystemNetworkDevice => 'Network device';

  @override
  String get machineSystemPrinter => 'Printer';

  @override
  String machineGuessPossible(String system) {
    return 'Possibly $system';
  }

  @override
  String get machineGuessUnknown => 'Kind of system not known';

  @override
  String machineReasonSsh(String detail) {
    return 'SSH says: $detail';
  }

  @override
  String machineReasonTitle(String detail) {
    return 'Its page is called: $detail';
  }

  @override
  String machineReasonPorts(String detail) {
    return 'Open ports: $detail';
  }

  @override
  String get machineReasonGateway => 'A host sends its traffic through it';

  @override
  String machinePageTitle(String title) {
    return 'Page title: $title';
  }

  @override
  String machineCertificate(String names) {
    return 'Certificate for $names';
  }

  @override
  String machineAlsoAt(String addresses) {
    return 'Also seen at $addresses';
  }

  @override
  String get machineRandomMac => 'made up, as phones and containers do';

  @override
  String machineSeenBy(String who) {
    return 'Seen by $who';
  }

  @override
  String machineScannerIn(String network) {
    return 'the scanner in $network';
  }

  @override
  String machineMore(int count) {
    return 'and $count more';
  }

  @override
  String get machineViaNeighbor => 'on its network';

  @override
  String get machineViaConnection => 'connected';

  @override
  String get machineViaProbe => 'scan';

  @override
  String get machineSortAddress => 'Address';

  @override
  String get machineSortName => 'Name';

  @override
  String get machineSortFirstSeen => 'First seen';

  @override
  String get machineSortLastSeen => 'Last seen';

  @override
  String machineIgnoredUntil(String time) {
    return 'Ignored until $time';
  }

  @override
  String get machineInstallCommand =>
      'Show the install command in the web console';

  @override
  String get machineNoAgent =>
      'There is no openlog agent for this kind of system.';

  @override
  String get machineOpenHost => 'Open the host';

  @override
  String get blockingTitle => 'Block an address';

  @override
  String get blockingBlockAddress => 'Block address';

  @override
  String get blockingBlock => 'Block';

  @override
  String get blockingRenew => 'Renew';

  @override
  String get blockingIntro =>
      'A block takes effect at your firewall, never on a host. It ends by itself.';

  @override
  String get blockingAddress => 'Address';

  @override
  String get blockingDuration => 'For';

  @override
  String get blockingWhere => 'Firewalls';

  @override
  String get blockingKindsFeed => 'Fetched list';

  @override
  String get blockingKindsPfsense => 'pfSense';

  @override
  String get blockingKindsCloudflare => 'Cloudflare';

  @override
  String get blockingFeedWaits =>
      'A fetched list: the block starts, and ends, when the firewall fetches the list the next time.';

  @override
  String get blockingCode => 'Two-factor code';

  @override
  String get blockingNoFirewall =>
      'No firewall is set up, so nothing can be blocked.';

  @override
  String get blockingSetUp => 'Set one up';

  @override
  String get blockingRefusedInvalid => 'This is not an IP address.';

  @override
  String get blockingRefusedRange =>
      'Only a single address can be blocked, not a range or a list.';

  @override
  String get blockingRefusedPrivate =>
      'This is a private address. A block is for addresses on the internet.';

  @override
  String get blockingRefusedReserved =>
      'This address is reserved for special use.';

  @override
  String get blockingRefusedProxy =>
      'This address belongs to a proxy that many visitors share. Blocking it would shut out all of them.';

  @override
  String get blockingRefusedDns =>
      'This is a public DNS server. Blocking it breaks name resolution.';

  @override
  String get blockingRefusedOwnHost =>
      'This address belongs to one of your hosts.';

  @override
  String get blockingRefusedOwnDomain =>
      'One of your domains points to this address.';

  @override
  String get blockingRefusedOpenlog => 'This is an address of openlog itself.';

  @override
  String get blockingRefusedScanner => 'This is the address of your scanner.';

  @override
  String get blockingRefusedFirewall =>
      'This is the address of the firewall itself.';

  @override
  String get blockingRefusedYourself =>
      'You are connected from this address and would lock yourself out.';

  @override
  String get blockingRefusedProtected =>
      'This address is in your list of protected addresses.';

  @override
  String blockingHours(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count hours',
      one: '$count hour',
    );
    return '$_temp0';
  }

  @override
  String blockingDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count days',
      one: '$count day',
    );
    return '$_temp0';
  }

  @override
  String get firewallsTitle => 'Firewalls';

  @override
  String get firewallsDescription =>
      'Where you can block an address from a finding. openlog blocks nothing by itself and changes only the one list you name here.';

  @override
  String get firewallsNone => 'None yet. Blocking is off.';

  @override
  String get firewallsAddKindFeed => 'Add a list to fetch';

  @override
  String get firewallsAddKindPfsense => 'Add pfSense';

  @override
  String get firewallsAddKindCloudflare => 'Add Cloudflare';

  @override
  String get firewallsAboutFeed =>
      'openlog offers the blocked addresses at a secret address, one per line, and your firewall fetches them. openlog gets no access to the firewall. Works with pfBlockerNG, OPNsense, nftables scripts and others.';

  @override
  String get firewallsAboutPfsense =>
      'openlog changes the addresses of one alias through the REST API package (version 2). Create the alias and its block rule on pfSense first.';

  @override
  String get firewallsAboutCloudflare =>
      'For sites behind Cloudflare, where your own firewall does not see the real address of a visitor. openlog changes one IP list of your account. Create the list and the rule that uses it first.';

  @override
  String get firewallsGuide =>
      'Read the guide first, so that you do not lock yourself out.';

  @override
  String get firewallsName => 'Name';

  @override
  String get firewallsUrl => 'Address of pfSense';

  @override
  String get firewallsAlias => 'Alias';

  @override
  String get firewallsAliasHint => 'Type Host(s). Entries made by hand stay.';

  @override
  String get firewallsCa => 'CA certificate (optional)';

  @override
  String get firewallsCaHint =>
      'PEM. Needed when the firewall has a certificate of its own.';

  @override
  String get firewallsKey => 'API key';

  @override
  String get firewallsToken => 'API token';

  @override
  String get firewallsKeyHintPfsense =>
      'Of a user that may only read and change aliases and apply.';

  @override
  String get firewallsKeyHintCloudflare =>
      'Permission: Account Filter Lists, Edit. Nothing else.';

  @override
  String get firewallsKeyStored => 'Stored. Leave empty to keep it.';

  @override
  String get firewallsKeyUnreadable =>
      'The stored key cannot be read any more (OPENLOG_SECRETS_KEY was changed). Enter it again.';

  @override
  String get firewallsAccount => 'Account ID';

  @override
  String get firewallsList => 'List';

  @override
  String get firewallsListHint => 'An IP list. Entries made by hand stay.';

  @override
  String get firewallsFetchMinutes => 'Fetched every (minutes)';

  @override
  String get firewallsFetchMinutesHint =>
      'As set at the firewall. openlog warns when it takes longer.';

  @override
  String get firewallsEnabled => 'On';

  @override
  String get firewallsEnabledHint =>
      'Switching it off takes its blocked addresses out.';

  @override
  String get firewallsSave => 'Save';

  @override
  String get firewallsEdit => 'Edit';

  @override
  String get firewallsOff => 'Off';

  @override
  String get firewallsFailing => 'Cannot be updated';

  @override
  String firewallsLastFetch(String address) {
    return 'Last fetched by $address';
  }

  @override
  String get firewallsNeverFetched => 'Never fetched yet.';

  @override
  String get firewallsNextFetch => 'A block starts and ends at the next fetch.';

  @override
  String get firewallsNoAddress =>
      'The list has no address, so no firewall can fetch it.';

  @override
  String get firewallsLastOk => 'Last up to date';

  @override
  String firewallsCounts(String active, String removing) {
    return '$active blocked, $removing being unblocked';
  }

  @override
  String get firewallsNewAddress => 'New address';

  @override
  String get firewallsConfirmNewAddress => 'Replace: the old one stops working';

  @override
  String get firewallsRevoke => 'Revoke address';

  @override
  String get firewallsConfirmRevoke =>
      'Revoke: the firewall may keep its last list';

  @override
  String get firewallsCheck => 'Test connection';

  @override
  String get firewallsCheckOk => 'The firewall answers and the list is there.';

  @override
  String get firewallsRemove => 'Remove';

  @override
  String get firewallsConfirmRemoveInUse =>
      'Remove, and leave addresses blocked there';

  @override
  String firewallsLeftBehind(String name) {
    return '$name was removed. Take these addresses out at the firewall yourself:';
  }

  @override
  String get firewallsFeedOnce =>
      'Give this address to your firewall. It is shown only now, and whoever has it can read the list.';

  @override
  String get firewallsFeedOptions =>
      'Add ?family=4 or ?family=6 for one kind of address, and ?empty=placeholder if your firewall ignores an empty file.';

  @override
  String get firewallsProtected => 'Protected addresses';

  @override
  String get firewallsProtectedHint =>
      'Never blocked, whoever asks: your offices, VPN, monitoring and partners. Addresses of your hosts, domains, openlog, the firewalls and of big proxies are protected anyway.';

  @override
  String get firewallsProtectedLabel => 'Addresses and ranges, one per line';

  @override
  String get telegramTitle => 'Telegram buttons';

  @override
  String get telegramHint =>
      'People who link their Telegram account can acknowledge findings from the chat, and ask with /status and /findings. openlog never does anything on a host from there.';

  @override
  String get telegramNoChannels =>
      'No Telegram channel has buttons. Switch them on in the channel first.';

  @override
  String get telegramListening => 'Reading the bot';

  @override
  String get telegramNotListening => 'Not reading the bot';

  @override
  String get telegramYou => 'You';

  @override
  String get telegramNotAllowed => 'May not change findings';

  @override
  String get telegramUnlink => 'Unlink';

  @override
  String get telegramConfirmUnlink => 'Unlink this account';

  @override
  String get telegramChannel => 'Channel';

  @override
  String get telegramLink => 'Link my Telegram account';

  @override
  String get telegramLinkAgain => 'Link another account of mine';

  @override
  String telegramSend(String bot) {
    return 'Send this to $bot, in a private chat or in the channel\'s chat:';
  }

  @override
  String get telegramTheBot => 'the bot';

  @override
  String get telegramUntil => 'It works once, until';

  @override
  String get telegramLinked => 'Your Telegram account is linked.';

  @override
  String telegramIgnored(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count messages or button presses were ignored: wrong chat, or nobody who is linked.',
      one:
          '$count message or button press was ignored: wrong chat, or nobody who is linked.',
    );
    return '$_temp0';
  }

  @override
  String get addressSettingsSave => 'Save';

  @override
  String get addressSettingsTitle => 'Addresses in findings';

  @override
  String get addressSettingsHint =>
      'openlog says whose a public address is. Only the address is sent, never a private one, and never anything about your hosts.';

  @override
  String get addressSettingsLookups =>
      'Look up public addresses in the DNS: their name, network and country';

  @override
  String get addressSettingsNotAllowed =>
      'Lookups are switched off for this server (OPENLOG_SECURITY_ADDRESS_LOOKUPS).';

  @override
  String get addressSettingsKey => 'AbuseIPDB key (optional)';

  @override
  String get addressSettingsKeyHint =>
      'With a key, openlog also asks AbuseIPDB for reports about the address, at most 800 times a day.';

  @override
  String get addressSettingsKeyStored =>
      'Stored. Enter a new one to replace it';

  @override
  String get addressSettingsKeyRemove => 'Remove the stored key';

  @override
  String addressSettingsKeySetBy(String email) {
    return 'Set by $email';
  }

  @override
  String get addressSettingsKeyUnreadable =>
      'The stored key cannot be read, because OPENLOG_SECRETS_KEY has changed. Enter it again.';

  @override
  String get addressSettingsNoSecretsKey =>
      'A key can only be stored encrypted. Set OPENLOG_SECRETS_KEY on the server first.';

  @override
  String get addressSettingsLists => 'Lists of bad addresses';

  @override
  String get addressSettingsListsHint =>
      'The server downloads these lists and compares addresses itself. A login from a listed address, or a connection to one, is a finding.';

  @override
  String get addressSettingsListOff => 'Off';

  @override
  String get addressSettingsNotSynced => 'not downloaded yet';

  @override
  String addressSettingsListError(String error) {
    return 'The last download failed, the stored list stays in use: $error';
  }

  @override
  String addressSettingsUsedToday(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count requests today',
      one: '$count request today',
    );
    return '$_temp0';
  }

  @override
  String addressSettingsEntries(int count, String n) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$n entries',
      one: '$n entry',
    );
    return '$_temp0';
  }

  @override
  String get reviewSettingsTitle => 'Review with AI';

  @override
  String get reviewSettingsDescription =>
      'An AI such as Claude can look at a finding and say whether it is an attack, why, and what to do. Nothing is sent while this is off.';

  @override
  String get reviewSettingsEnabled => 'Allow reviews with AI';

  @override
  String get reviewSettingsAutomatic =>
      'Review critical and high events by themselves';

  @override
  String get reviewSettingsAutomaticHint =>
      'The verdict follows the finding as one message to the channels that got it, except PagerDuty and Opsgenie.';

  @override
  String get reviewSettingsQuestions => 'Answer questions from Telegram';

  @override
  String get reviewSettingsQuestionsHint =>
      'People who linked their Telegram account can ask in the chat of a channel with buttons: /ask who logged in to web-1 last night? One question at a time. Questions count towards the limit below.';

  @override
  String get reviewSettingsKey => 'Anthropic API key';

  @override
  String get reviewSettingsKeyHint =>
      'An ordinary API key from the Claude Console. It is stored encrypted and never shown again.';

  @override
  String get reviewSettingsKeyStored => 'Stored. Enter a new one to replace it';

  @override
  String reviewSettingsKeySetBy(String email) {
    return 'Entered by $email,';
  }

  @override
  String get reviewSettingsKeyRemove => 'Remove the key and switch reviews off';

  @override
  String get reviewSettingsKeyUnreadable =>
      'The stored key cannot be read, because OPENLOG_SECRETS_KEY has changed. Enter it again.';

  @override
  String get reviewSettingsNoSecretsKey =>
      'The key can only be stored encrypted. Set OPENLOG_SECRETS_KEY on the server first.';

  @override
  String get reviewSettingsModel => 'Model';

  @override
  String get reviewSettingsModelHint =>
      'Claude Opus 5.6 keeps requests for 30 days at Anthropic. An account with zero data retention uses Claude Opus 5.5.';

  @override
  String get reviewSettingsLimit =>
      'Reviews and questions in 24 hours, at most';

  @override
  String reviewSettingsLimitHint(int count) {
    return '$count used in the last 24 hours. Automatic reviews use at most three quarters of it. One review can read a few hundred thousand tokens.';
  }

  @override
  String get reviewSettingsLanguage => 'Language of the answers';

  @override
  String get reviewSettingsSave => 'Save review settings';

  @override
  String get reviewSettingsSaved => 'Saved.';

  @override
  String get reviewSettingsBlockedNoKey =>
      'To save: enter the API key of an Anthropic account, or choose the reviewer on your own machine above.';

  @override
  String get reviewSettingsBlockedNotSetUp =>
      'To save: run the command above on the server first. It adds the reviewer.';

  @override
  String get reviewSettingsBlockedNotAllowed =>
      'To save: the operator of this openlog has to allow the reviewer for your organization.';

  @override
  String get reviewSettingsBlockedConsent =>
      'To save: read what is sent and tick the box under it.';

  @override
  String get reviewSettingsTest => 'Test the connection';

  @override
  String get reviewSettingsTestHint =>
      'The test sends one short sentence with the stored key and nothing about your organization.';

  @override
  String reviewSettingsTestOk(String model, String seconds) {
    return 'It works: $model answered in $seconds seconds.';
  }

  @override
  String get reviewConsentTitle => 'What is sent to Anthropic';

  @override
  String get reviewConsentWhat =>
      'For each review: the finding with its evidence, and what Claude asks for around it: log lines, command lines, user names, addresses, connections and changes of the host, where an address appears on other hosts, earlier decisions and your notes.';

  @override
  String get reviewConsentQuestions =>
      'When questions from Telegram are switched on: what people ask, the answers before it, and the same kinds of data about any host and finding of the organization. The answer is written into the chat, where everybody in it can read it.';

  @override
  String get reviewConsentMasking =>
      'Passwords, tokens, keys, card numbers, bank accounts and e-mail addresses are masked first. A secret that looks like an ordinary word cannot be recognised.';

  @override
  String get reviewConsentWhere =>
      'It goes to api.anthropic.com and is handled under your own agreement with Anthropic, including how long it is kept.';

  @override
  String get reviewConsentCost =>
      'Your Anthropic account pays for it. The limit below bounds the number of reviews, not their price.';

  @override
  String get reviewConsentOpinion =>
      'The verdict is an opinion and can be wrong. It never closes, accepts or changes a finding.';

  @override
  String get reviewConsentGateway =>
      'The operator of this openlog sends the requests through an address of their own.';

  @override
  String get reviewConsentAgree =>
      'I understand this and may send this data to Anthropic for my organization.';

  @override
  String get reviewSettingsProvider => 'Who makes the reviews';

  @override
  String get reviewSettingsProviderApi => 'openlog, with an Anthropic API key';

  @override
  String get reviewSettingsProviderApiHint =>
      'The right choice when other people use this openlog. Your organization\'s key pays.';

  @override
  String get reviewSettingsProviderOwn => 'A reviewer on your own machine';

  @override
  String get reviewSettingsProviderOwnHint =>
      'openlog-reviewer, which runs next to openlog, starts a tool that the operator of this server signed in to, such as Claude Code. openlog needs no key. For your own use, under your own agreement with the provider of the tool.';

  @override
  String get ownReviewerNotSetUp =>
      'This openlog was installed before it came with a reviewer. Run the installer again on the server: it adds the container and keeps your data and settings.';

  @override
  String get ownReviewerNotConnected =>
      'The reviewer is not connected, so its container does not run. Look at it on the server, or run the installer again:';

  @override
  String get ownReviewerInstallerHint =>
      'With the option --dir when openlog is not in /opt/openlog-server. On Kubernetes, set reviewer.enabled in the values of the chart.';

  @override
  String get ownReviewerNotAllowed =>
      'The reviewer works with an account of the operator of this openlog. Because there are several organizations, or anybody can sign up, the operator allows it for each organization in the operator console.';

  @override
  String get ownReviewerCommand => 'Command for the server';

  @override
  String get ownReviewerNotInstalled => 'not installed';

  @override
  String get ownReviewerSignedIn => 'Signed in';

  @override
  String get ownReviewerYes => 'yes';

  @override
  String get ownReviewerNo => 'no';

  @override
  String get ownReviewerLastJob => 'Last review';

  @override
  String get ownReviewerNever => 'none yet';

  @override
  String get ownReviewerIdle =>
      'It does nothing until you save this choice. Then it gets Claude Code from Anthropic (about 300 MB); openlog does not contain it.';

  @override
  String get ownReviewerSignIn =>
      'Sign in to Claude Code in a terminal on the server:';

  @override
  String get ownReviewerSignInHint =>
      'The command installs Claude Code when it is missing and starts its own sign-in. That is between you and Anthropic: openlog never sees or stores what you enter and only learns whether somebody is signed in. This page updates by itself.';

  @override
  String get ownReviewerNoCommand =>
      'Run openlog-reviewer sign-in in the container of the reviewer.';

  @override
  String get ownReviewerTest => 'Test the reviewer';

  @override
  String get ownReviewerTesting => 'The test runs…';

  @override
  String get ownReviewerTestHint =>
      'The test sends one short sentence through the tool and nothing about your organization.';

  @override
  String get reviewOwnConsentTitle => 'What your own reviewer gets';

  @override
  String get reviewOwnConsentWhat =>
      'For each review: the finding with its evidence, and what the tool asks for around it: log lines, command lines, user names, addresses, connections and changes of the host, where an address appears on other hosts, earlier decisions and your notes.';

  @override
  String get reviewOwnConsentQuestions =>
      'When questions from Telegram are switched on: what people ask, the answers before it, and the same kinds of data about any host and finding of the organization. The answer is written into the chat, where everybody in it can read it.';

  @override
  String get reviewOwnConsentMasking =>
      'Passwords, tokens, keys, card numbers, bank accounts and e-mail addresses are masked first. A secret that looks like an ordinary word cannot be recognised.';

  @override
  String get reviewOwnConsentWhere =>
      'It goes to openlog-reviewer on this server, and from there to whatever service the tool uses: Anthropic with Claude Code. There it is handled under the agreement of whoever signed in to the tool.';

  @override
  String get reviewOwnConsentUse =>
      'It is for your own use, and you have to follow the terms of the tool\'s provider. When other people use this openlog, choose the API key.';

  @override
  String get reviewOwnConsentOpinion =>
      'The verdict is an opinion and can be wrong. It never closes, accepts or changes a finding.';

  @override
  String get reviewOwnConsentTerms =>
      'Anthropic\'s page about sign-ins and terms of Claude Code';

  @override
  String get reviewOwnConsentAgree =>
      'I understand this and may send this data there for my organization.';

  @override
  String reviewConsentGiven(String email) {
    return 'Agreed by $email,';
  }

  @override
  String get reviewNotesTitle => 'Notes for reviews';

  @override
  String get reviewNotesDescription =>
      'Facts that a review is given as known, such as \"the rsync at 03:00 is the backup job\". Claude can suggest one, but only a person adds it.';

  @override
  String get reviewNotesEmpty => 'No note yet.';

  @override
  String get reviewNotesAdd => 'Add a note';

  @override
  String get reviewNotesEdit => 'Edit';

  @override
  String get reviewNotesDelete => 'Delete';

  @override
  String get reviewNotesConfirmDelete => 'Delete the note';

  @override
  String get reviewNotesSave => 'Save note';

  @override
  String get reviewNotesText => 'Fact';

  @override
  String get reviewNotesTextHint =>
      'One or two sentences. Do not write passwords: the note is sent to Anthropic.';

  @override
  String get reviewNotesScope => 'About';

  @override
  String get reviewNotesScopesOrganization => 'Everything';

  @override
  String get reviewNotesScopesHost => 'A host';

  @override
  String get reviewNotesScopesRule => 'A rule';

  @override
  String get reviewNotesScopesAddress => 'An address';

  @override
  String get reviewNotesValuesHost => 'Host id';

  @override
  String get reviewNotesValuesRule => 'Rule id';

  @override
  String get reviewNotesValuesAddress => 'Address or network';

  @override
  String get reviewNotesSuggested => 'Suggested by a review';

  @override
  String get scannerInstallStart => 'Set up a scanner';

  @override
  String get scannerInstallAnother => 'Set up another scanner';

  @override
  String scannerInstallPending(String email) {
    return 'A code of $email is waiting for its scanner. It was shown once; a new one replaces it. Valid until';
  }

  @override
  String get scannerInstallDrop => 'Discard the code';

  @override
  String get scannerInstallWhere => 'Where should it run?';

  @override
  String get scannerInstallHere => 'On the machine that runs openlog.';

  @override
  String get scannerInstallHereHint =>
      'For an installation made with install-server.sh.';

  @override
  String get scannerInstallElsewhere => 'On another machine with Docker.';

  @override
  String get scannerInstallElsewhereHint =>
      'Choose this when openlog\'s machine cannot reach your hosts, or to keep the load away from it.';

  @override
  String get scannerInstallOpenvas =>
      'Also scan network services with OpenVAS.';

  @override
  String get scannerInstallOpenvasHint =>
      'Greenbone\'s engine runs beside the scanner; about 5 GB are downloaded.';

  @override
  String get scannerInstallMemoryHere =>
      'Plan at least 16 GB of memory and an SSD when openlog runs on the same machine. The command checks the memory first and changes nothing when it is too little.';

  @override
  String get scannerInstallMemoryElsewhere =>
      'Plan at least 8 GB of memory. The command checks it first and changes nothing when it is too little.';

  @override
  String scannerInstallPlainHttp(String url) {
    return '$url is not HTTPS. The scanner\'s key and the GitHub token would cross the network unencrypted.';
  }

  @override
  String get scannerInstallRun =>
      'Run this on the machine, as root. It changes nothing but the scanner and can be run again.';

  @override
  String get scannerInstallOnce => 'The code works once, until';

  @override
  String get scannerInstallDir =>
      'If openlog is not in /opt/openlog-server, add --dir and its directory.';

  @override
  String get scannerInstallWaiting => 'Waiting for the scanner…';

  @override
  String get scannerInstallGone =>
      'This code can no longer be used: it expired, or another one replaced it.';

  @override
  String get scannerInstallAgain => 'Create a new code';

  @override
  String scannerInstallNoCommand(String url) {
    return 'No command can be made for the address $url. The operations guide has the steps.';
  }

  @override
  String get scannerInstallMaintain => 'Update the scanner or add OpenVAS';

  @override
  String get scannerInstallUpdate =>
      'When openlog updates itself, a scanner on the same machine is updated with it. This does it by hand; on another machine add --api-url and openlog\'s address:';

  @override
  String get scannerInstallAddOpenvas => 'And this adds OpenVAS to it:';

  @override
  String get scannerOptionsTitle => 'What the scanner does';

  @override
  String get scannerOptionsDescription =>
      'For all scanners of the organization. What a scanner\'s environment sets wins over this page.';

  @override
  String get scannerOptionsNoEngine =>
      'No scanner has this engine; the command above adds it.';

  @override
  String get scannerOptionsRate => 'Requests per second (Nuclei, networks)';

  @override
  String get scannerOptionsRateHint =>
      '1 to 500. Fewer are gentler to your servers and take longer.';

  @override
  String get scannerOptionsCt => 'Certificate log search';

  @override
  String get scannerOptionsCtHint => 'It learns the names of your domains.';

  @override
  String get scannerOptionsCertificates =>
      'Look for certificates of the domains';

  @override
  String get scannerOptionsToken => 'GitHub token';

  @override
  String get scannerOptionsTokenHint =>
      'Fine-grained and read-only. Stored encrypted, given only to scanners that were set up here, and not shown again.';

  @override
  String get scannerOptionsTokenStored => 'Stored. Enter another to replace it';

  @override
  String scannerOptionsTokenSetBy(String email) {
    return 'Stored by $email,';
  }

  @override
  String get scannerOptionsTokenRemove => 'Remove the stored token';

  @override
  String get scannerOptionsTokenUnreadable =>
      'openlog can no longer read the stored token because OPENLOG_SECRETS_KEY changed. Enter it again.';

  @override
  String scannerOptionsTokenMoved(String url) {
    return 'The stored token is for $url only. Enter the token for the new address, or remove it.';
  }

  @override
  String get scannerOptionsNoSecretsKey =>
      'Set OPENLOG_SECRETS_KEY to store a token.';

  @override
  String get scannerOptionsGithubUrl => 'GitHub API';

  @override
  String get scannerOptionsGithubUrlHint =>
      'Change it for a GitHub Enterprise Server: https://<host>/api/v3';

  @override
  String scannerOptionsEnvironment(String name) {
    return '$name has this from its environment.';
  }

  @override
  String scannerOptionsEnvironmentValue(String name, String value) {
    return '$name has this from its environment: $value';
  }

  @override
  String get scannerOptionsSave => 'Save';

  @override
  String get scannerOptionsSaved =>
      'Saved. Scanners take it over within a minute.';

  @override
  String get scannerStatusTitle => 'Scanner';

  @override
  String get scannerStatusDescription =>
      'openlog-scanner is a container of its own that asks openlog for work. It is off until you set it up; openlog itself starts nothing.';

  @override
  String get scannerStatusNone => 'No scanner yet.';

  @override
  String get scannerStatusRevoked => 'Key revoked';

  @override
  String get scannerStatusRevokedHint =>
      'It can no longer ask for work. Remove it, and set it up again with a new code if you need it.';

  @override
  String get scannerStatusOwnKey =>
      'Uses an API key that somebody created, so it does not get the GitHub token below.';

  @override
  String get scannerStatusRemove => 'Remove';

  @override
  String get scannerSettingsTitle => 'When scans run';

  @override
  String get scannerSettingsDescription =>
      'One target is scanned at a time, inside this time window. A scan that the window or the limit ends counts as partial and closes no finding.';

  @override
  String get scannerSettingsEnabled => 'Scan the targets below';

  @override
  String get scannerSettingsStart => 'From';

  @override
  String get scannerSettingsEnd => 'Until';

  @override
  String get scannerSettingsNextDay => 'On the next day';

  @override
  String get scannerSettingsDays => 'Days on which the window starts';

  @override
  String get scannerSettingsTimezone => 'Time zone';

  @override
  String get scannerSettingsSaved => 'Saved.';

  @override
  String get scannerSettingsMaxMinutes => 'Longest scan (minutes)';

  @override
  String get scannerSettingsMinQod => 'Quality of detection (%)';

  @override
  String get scannerSettingsMinQodHint =>
      'OpenVAS results below this are left out. 70 hides what was only guessed from a version number.';

  @override
  String get scannerSettingsSources => 'Scanner addresses';

  @override
  String get scannerSettingsSourcesHint =>
      'The addresses your hosts see the scanner come from, at most 4. Its failed logins during a scan are then recorded with the scan and not reported.';

  @override
  String get scannerConsentTitle => 'What a scan does to a target';

  @override
  String get scannerConsentCommands =>
      'Checks can run commands on the target. To prove a hole, a check uses it, for example to run the program id.';

  @override
  String get scannerConsentTraffic =>
      'Checks send thousands of requests, many of which look like an attack, and connect to every port.';

  @override
  String get scannerConsentLoad =>
      'A weak or old service can become slow, or stop. Checks that are meant to stop a service, and password guessing, are off.';

  @override
  String get scannerConsentLogs =>
      'Logs and other security tools on the target will show the scan.';

  @override
  String get scannerConsentAgree =>
      'I understand this and am allowed to have these systems scanned.';

  @override
  String scannerConsentGiven(String email) {
    return 'Agreed by $email,';
  }

  @override
  String get scannerProofIntro =>
      'Prove that the domain is yours: publish the value in one of the two places, then check.';

  @override
  String get scannerProofDns => 'TXT record:';

  @override
  String get scannerProofWeb => 'Or a page with nothing else:';

  @override
  String get scannerProofValue => 'Value:';

  @override
  String get scannerProofCheck => 'Check proof';

  @override
  String get scannerTargetsTitle => 'Targets';

  @override
  String scannerTargetsDescription(String max) {
    return 'Only what is listed here is scanned, at most $max targets. Each is checked again before every scan.';
  }

  @override
  String get scannerTargetsEmpty => 'No targets yet.';

  @override
  String get scannerTargetsAdd => 'Add target';

  @override
  String get scannerTargetsKind => 'Kind';

  @override
  String get scannerTargetsEvery => 'Every';

  @override
  String scannerTargetsDays(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count days',
      one: '$count day',
    );
    return '$_temp0';
  }

  @override
  String get scannerTargetsNext => 'due';

  @override
  String get scannerTargetsRequested => 'starts next';

  @override
  String get scannerTargetsSixHours => 'every 6 hours';

  @override
  String get scannerTargetsSixHoursDomain =>
      'The records and certificates of the domain are read every 6 hours.';

  @override
  String get scannerTargetsNoEngine =>
      'cannot start: no connected scanner can do this. See Scanners above; OpenVAS is installed separately.';

  @override
  String get scannerTargetsOff => 'Off';

  @override
  String get scannerTargetsRun => 'Scan now';

  @override
  String get scannerTargetsEnable => 'Switch on';

  @override
  String get scannerTargetsDisable => 'Switch off';

  @override
  String get scannerTargetsRemove => 'Remove';

  @override
  String scannerTargetsRemoveTitle(String name) {
    return 'Remove $name?';
  }

  @override
  String get scannerTargetsRemoveBody =>
      'It is not scanned any more. Its findings stay.';

  @override
  String get scannerTargetsEdit => 'Edit';

  @override
  String get scannerTargetsEditTitle => 'Change target';

  @override
  String get scannerAddHost => 'Host and address';

  @override
  String get scannerAddHostHint =>
      'Private addresses the host itself reported in the last 24 hours and no other host has.';

  @override
  String get scannerAddNoHosts =>
      'No host has reported a private address of its own in the last 24 hours.';

  @override
  String get scannerAddDomain => 'Domain';

  @override
  String get scannerAddDomainHint =>
      'You prove it in the next step. Subdomains are targets of their own. The scanner asks crt.sh about its certificates.';

  @override
  String get scannerAddDomainExample => 'example.com';

  @override
  String get scannerAddImage => 'Image';

  @override
  String get scannerAddImageHint => 'Read from its registry without a login.';

  @override
  String get scannerAddImageExample => 'ghcr.io/acme/shop:1.4';

  @override
  String get scannerAddGithub => 'Account or repository';

  @override
  String get scannerAddGithubHint =>
      'With the read-only token the scanner was given.';

  @override
  String get scannerAddGithubExample => 'acme or acme/shop';

  @override
  String get scannerAddNetwork => 'Network';

  @override
  String get scannerAddNetworkHint =>
      'Looks for machines without an agent, and for no holes. A private network of at most /22 that one of your hosts is in.';

  @override
  String get scannerAddNetworkExample => '10.0.4.0/24';

  @override
  String scannerAddNetworkHosts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count hosts',
      one: '$count host',
    );
    return '$_temp0';
  }

  @override
  String get scannerAddDays => 'Scan every (days)';

  @override
  String get scannerAddIssuers => 'Expected certificate authorities';

  @override
  String get scannerAddIssuersHint =>
      'Separated by commas. Certificates of others are then reported as high.';

  @override
  String get scannerAddDkim => 'DKIM selectors';

  @override
  String get scannerAddDkimHint =>
      'Separated by commas. They have to exist; common ones are looked up anyway.';

  @override
  String get scannerKindsHost => 'Host';

  @override
  String get scannerKindsDomain => 'Domain';

  @override
  String get scannerKindsImage => 'Container image';

  @override
  String get scannerKindsGithub => 'GitHub account';

  @override
  String get scannerKindsNetwork => 'Private network';

  @override
  String get checksIntro =>
      'Rules of your own about your own data: a query that a host runs on its database, or a watch over who uses a database. openlog never changes a database. What a query may read is decided in the configuration of the host and by the rights of its database account.';

  @override
  String get checksGuide => 'How to set it up';

  @override
  String get checksNewQuery => 'New query';

  @override
  String get checksNewWatch => 'New database watch';

  @override
  String get checksEmptyHint =>
      'Start from a template, such as a balance that does not match its transactions. First let a host offer a database: custom_checks in the configuration of the infra agent.';

  @override
  String get checksSqlOnHost =>
      'The query is in a file on the host and is not sent to openlog.';

  @override
  String get checksVersions => 'Versions';

  @override
  String checksVersion(String n) {
    return 'Version $n';
  }

  @override
  String checksRestoredFrom(String n) {
    return 'restored from version $n';
  }

  @override
  String get checksRestore => 'Restore';

  @override
  String get checksConfirmRestore => 'Make this the newest version';

  @override
  String get checksKindsRows => 'Rows that should not exist';

  @override
  String get checksKindsNumber => 'A number against a limit';

  @override
  String get checksKindsEvents => 'New events';

  @override
  String get checksKindHintsRows =>
      'Every row the query returns is a problem. The finding closes when the query returns nothing again.';

  @override
  String get checksKindHintsNumber =>
      'The query returns one row, and its first column is compared with the limit. The finding closes when the number is fine again.';

  @override
  String checksKindHintsEvents(String since) {
    return 'Every row is something that happened and is reported once. Limit the query to new rows with $since, such as created_at > \'$since\' (UTC).';
  }

  @override
  String get checksColumnHintsRows =>
      'Only these columns leave the host, as evidence. Without any, only the number of rows does.';

  @override
  String get checksColumnHintsNumber =>
      'The first column is the number. Only these columns leave the host.';

  @override
  String get checksColumnHintsEvents =>
      'The first column identifies the row, such as its id. Only these columns leave the host.';

  @override
  String get checksMasksNone => 'Show';

  @override
  String get checksMasksPartial => 'Last four characters';

  @override
  String get checksMasksHash => 'Hash';

  @override
  String get checksTestRun => 'Test now';

  @override
  String get checksTestRunning => 'The host is running it…';

  @override
  String get checksTestTitle => 'Result of the test';

  @override
  String get checksTestHint =>
      'No finding is opened. Who tested which query is in the audit log.';

  @override
  String get checksTestExpired =>
      'The host did not answer. Is its infra agent running?';

  @override
  String get checksFormName => 'Name';

  @override
  String get checksFormNameHint => 'It becomes the title of the findings.';

  @override
  String get checksFormId => 'Id';

  @override
  String get checksFormIdHint => 'Cannot be changed later.';

  @override
  String get checksFormTemplate => 'Start from a template';

  @override
  String get checksFormTemplateHint =>
      'The tables are those of an invented shop. Put in your own.';

  @override
  String get checksFormNoTemplate => 'No template';

  @override
  String get checksFormDatabase => 'Database';

  @override
  String get checksFormDatabaseHint =>
      'The databases that hosts offer in their own configuration.';

  @override
  String get checksFormNoHosts =>
      'No host offers a database yet. Add custom_checks to the configuration of an infra agent, and approve the host in openlog.';

  @override
  String checksFormNotAllowed(String name) {
    return '$name (the host does not allow queries from openlog)';
  }

  @override
  String get checksFormKind => 'Kind';

  @override
  String get checksFormSql => 'Query';

  @override
  String get checksFormSqlHint =>
      'One SELECT. It runs in a read-only transaction with a time limit, as the account the host chose.';

  @override
  String get checksFormColumns => 'Columns';

  @override
  String checksFormColumnName(String n) {
    return 'Column $n';
  }

  @override
  String checksFormRemoveColumn(String n) {
    return 'Remove column $n';
  }

  @override
  String get checksFormAddColumn => 'Add a column';

  @override
  String get checksFormAllowedRows => 'Accepted rows';

  @override
  String get checksFormAllowedRowsHint => 'Known rows that are no problem.';

  @override
  String get checksFormOperator => 'Comparison';

  @override
  String get checksFormThreshold => 'Report when the number is';

  @override
  String get checksFormInterval => 'Every (minutes)';

  @override
  String get checksFormTimeout => 'Time limit (seconds)';

  @override
  String get checksFormRemediationHint => 'Shown with the finding.';

  @override
  String get checksFormCreate => 'Create';

  @override
  String get checksFormSave => 'Save';

  @override
  String get checksWatchIntro =>
      'Reads the audit log of the database, which has to reach openlog. Writes to sensitive tables by anybody else, changes of the schema or of rights, unexpected clients and any touch of a decoy are reported at once. The guide has the settings to copy.';

  @override
  String get checksWatchHost => 'Host';

  @override
  String get checksWatchEngine => 'Database';

  @override
  String get checksWatchDatabase => 'Name of the database';

  @override
  String get checksWatchDatabaseHint => 'As its log writes it.';

  @override
  String get checksWatchContainer => 'Container';

  @override
  String get checksWatchContainerHint =>
      'Only when the database logs to the output of a container.';

  @override
  String get checksWatchInspect => 'Look at the audit settings';

  @override
  String get checksWatchInspectHint =>
      'The agent checks every five minutes that the audit is still on, through this entry of custom_checks.';

  @override
  String get checksWatchNoInspect => 'No';

  @override
  String get checksWatchQuiet => 'Report silence after (minutes)';

  @override
  String get checksWatchQuietHint => '0 = never.';

  @override
  String get checksWatchTables => 'Sensitive tables';

  @override
  String get checksWatchTablesHint =>
      'One per line, with or without the schema.';

  @override
  String get checksWatchWriters => 'Who may write';

  @override
  String get checksWatchWritersHint =>
      'role@client, one per line. They may also change the schema. The client is an address, a network, local or *.';

  @override
  String get checksWatchClients => 'Who may only connect';

  @override
  String get checksWatchClientsHint =>
      'role@client, such as backups and the account of the checks.';

  @override
  String get checksWatchDecoyRoles => 'Decoy accounts';

  @override
  String get checksWatchDecoyRolesHint =>
      'Accounts that exist only as bait and have no rights.';

  @override
  String get checksWatchDecoyTables => 'Decoy tables';

  @override
  String get checksWatchDecoyTablesHint =>
      'A table per line, followed by who is expected to read it.';

  @override
  String get operatorActionsAllowScanner => 'Allow scanning';

  @override
  String get operatorActionsAllowScannerHint =>
      'The organization\'s admins can then install a scanner and choose what it scans. Allow it only to organizations you trust: run a scanner in your network only for your own.';

  @override
  String get operatorActionsDenyScanner => 'Stop allowing scanning';

  @override
  String get operatorActionsAllowReviewer => 'Allow the reviewer';

  @override
  String get operatorActionsAllowReviewerHint =>
      'The organization can then have its findings reviewed by the openlog-reviewer of this installation, which works with the account that you signed in to on the server. Allow it only for your own organizations: for others an API key of theirs is the right choice.';

  @override
  String get operatorActionsDenyReviewer => 'Stop allowing the reviewer';

  @override
  String get stepUpTitle => 'Confirm that it is you';

  @override
  String get stepUpBody =>
      'This change needs your password again. After that it works for 10 minutes, on this device and in this organization only.';

  @override
  String get stepUpOnceTitle => 'Confirm this change';

  @override
  String get stepUpOnceBody =>
      'It stays in force after today, so your password is asked for every time, also while sensitive changes are open. You get an e-mail about it if the server sends any.';

  @override
  String get stepUpCodeHint =>
      'From your authenticator app, or a recovery code. A code works once.';

  @override
  String get stepUpConfirm => 'Confirm';

  @override
  String get stepUpWrongPassword => 'That is not your password.';

  @override
  String get stepUpNeedsCode =>
      'Your account has two-factor sign-in. Enter a code as well.';

  @override
  String get stepUpTooMany =>
      'Too many wrong tries. Wait a while, or use the web console.';

  @override
  String get stepUpCancelled => 'Not confirmed, so nothing was changed.';

  @override
  String get stepUpOlderServer =>
      'This server does not let the app make these changes yet. Update openlog, or use the web console.';

  @override
  String get stepUpNoPassword =>
      'Your account has no password, because you sign in with single sign-on. The app cannot confirm that it is you, so make these changes in the web console.';

  @override
  String stepUpActive(String time) {
    return 'Sensitive changes are open on this device until $time.';
  }

  @override
  String get stepUpEnd => 'Close them now';

  @override
  String get copy => 'Copy';

  @override
  String get copied => 'Copied';

  @override
  String get share => 'Share';

  @override
  String get close => 'Close';

  @override
  String get setupSaved => 'Saved.';

  @override
  String get securityRequired => 'Required.';

  @override
  String get securityTabSettings => 'Settings';

  @override
  String get securitySettingsHint =>
      'What is set up once. Most changes ask for your password.';

  @override
  String firewallsRemoveTitle(String name) {
    return 'Remove $name?';
  }

  @override
  String get firewallsRemoveBody =>
      'openlog can no longer block addresses there.';

  @override
  String get firewallsUnprotectTitle => 'These can then be blocked. Save?';

  @override
  String get reviewSettingsKeyRemoveBody =>
      'No finding is reviewed any more, and the key has to be entered again to go on.';

  @override
  String get scannerUnavailable =>
      'Scanning is not switched on for this organization. This installation is open to others, so its operator allows it per organization: Operator, the organization, Allow scanning.';

  @override
  String scannerConnected(String name) {
    return '$name is connected. Now switch scanning on and add targets below.';
  }

  @override
  String scannerLoopback(String url) {
    return 'The app uses $url, which another machine cannot reach. Connect the app to the address that it can, and create the code there.';
  }

  @override
  String scannerStatusRemoveTitle(String name) {
    return 'Remove $name?';
  }

  @override
  String get scannerStatusRemoveBody =>
      'Its key is revoked, and a scan it is running ends. To use it again, set it up with a new code.';

  @override
  String get scannerOptionsTokenRemoveBody =>
      'GitHub is no longer scanned until a token is entered again.';

  @override
  String get addressSettingsKeyRemoveBody =>
      'AbuseIPDB is no longer asked until a key is entered again.';

  @override
  String get telegramOpen => 'Open the chat';

  @override
  String get checksDeleteTitle => 'Delete this check?';

  @override
  String get checksDeleteBody =>
      'Its versions and results are deleted. Its findings stay.';

  @override
  String get checksSwitchOn => 'Switch on';

  @override
  String get checksColumnLeaves => 'Leaves the host as';

  @override
  String get dmarcUpload => 'Upload a report';

  @override
  String get dmarcFileTooLarge => 'The file is larger than 16 MB.';

  @override
  String get scannerPermissionTitle =>
      'Who may use the scanner and the reviewer';

  @override
  String get scannerPermissionHint =>
      'For the operator: which organizations of this installation may use the scanner and the reviewer.';

  @override
  String get scannerPermissionSearch => 'Search organizations';

  @override
  String get scannerPermissionEmpty => 'No organization matches.';

  @override
  String get scannerPermissionAllowed => 'May scan';

  @override
  String get scannerPermissionReviewerAllowed => 'May use the reviewer';

  @override
  String get operatorActionsDone => 'Done.';

  @override
  String get operatorActionsExtendTrial => 'Extend trial';

  @override
  String get operatorActionsForceLogout => 'Force logout members';

  @override
  String get operatorActionsNoTrialPlans =>
      'No plan of the catalog defines trial_days.';

  @override
  String get operatorActionsResendVerification =>
      'Resend verification to owners';

  @override
  String get operatorActionsResetNotifications => 'Reset quota notifications';

  @override
  String get operatorActionsSupport => 'Open support view';

  @override
  String get operatorActionsSupportUnavailable =>
      'The organization has not granted support access.';

  @override
  String get operatorActionsSuspend => 'Suspend';

  @override
  String get operatorActionsTitle => 'Actions';

  @override
  String get operatorActionsTrial => 'Start trial';

  @override
  String get operatorActionsTrialDays => 'Days';

  @override
  String get operatorActionsTrialDaysDefault => 'plan default';

  @override
  String get operatorActionsTrialPlan => 'Trial plan';

  @override
  String operatorActionsTrialPlanOption(int count, String name) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$name ($count days)',
      one: '$name ($count day)',
    );
    return '$_temp0';
  }

  @override
  String get operatorActionsUnsuspend => 'Unsuspend';

  @override
  String get operatorColumnsHosts => 'Hosts';

  @override
  String get operatorColumnsIngest => 'Ingest (period)';

  @override
  String get operatorColumnsLastIngest => 'Last ingest';

  @override
  String get operatorColumnsMembers => 'Members';

  @override
  String get operatorDetailAudit => 'Recent audit log';

  @override
  String get operatorDetailCreated => 'Created';

  @override
  String get operatorDetailDisabled => 'disabled';

  @override
  String get operatorDetailDomains => 'Verified domains';

  @override
  String get operatorDetailFlags => 'Flags';

  @override
  String get operatorDetailInvitations => 'Pending invitations';

  @override
  String get operatorDetailKeys => 'Credentials';

  @override
  String operatorDetailKeysValue(int license, int revoked, int api, int scim) {
    return '$license license keys ($revoked revoked) · $api API keys · $scim SCIM tokens';
  }

  @override
  String get operatorDetailLastIngest => 'Last ingest';

  @override
  String get operatorDetailMembers => 'Members';

  @override
  String get operatorDetailNoQuota => 'Not evaluated yet.';

  @override
  String get operatorDetailNoSso => 'No SSO connections.';

  @override
  String get operatorDetailNoSupportSessions => 'No support sessions.';

  @override
  String get operatorDetailOverview => 'Overview';

  @override
  String get operatorDetailPlan => 'Plan';

  @override
  String get operatorDetailQuota => 'Quota status';

  @override
  String get operatorDetailSso => 'Single sign-on';

  @override
  String get operatorDetailSsoEnabled => 'enabled';

  @override
  String get operatorDetailSsoEnforced => 'enforced';

  @override
  String get operatorDetailSsoJit => 'JIT';

  @override
  String get operatorDetailSupportAccess => 'Support access until';

  @override
  String get operatorDetailSupportSessions => 'Support sessions';

  @override
  String get operatorDetailTenant => 'Tenant';

  @override
  String get operatorDetailTrialEnds => 'Trial ends';

  @override
  String get operatorDetailUnverified => 'unverified';

  @override
  String get operatorDetailUsage => 'Ingest this period';

  @override
  String get operatorDetailUsageUnavailable =>
      'Usage data is unavailable right now.';

  @override
  String get operatorEmpty => 'No organizations match.';

  @override
  String get operatorFiltersAny => 'Any';

  @override
  String get operatorFiltersPlan => 'Plan';

  @override
  String get operatorFiltersSearchPlaceholder =>
      'Name, tenant, id or member e-mail';

  @override
  String get operatorFiltersState => 'State';

  @override
  String get operatorFlagsActioned => 'Mark actioned';

  @override
  String get operatorFlagsAutoSuspended => 'Suspended automatically';

  @override
  String get operatorFlagsDismiss => 'Dismiss';

  @override
  String get operatorFlagsEmpty => 'No open flags.';

  @override
  String get operatorFlagsKindsIngestSourceIps => 'Many source addresses';

  @override
  String get operatorFlagsKindsIngestSpike => 'Ingest spike';

  @override
  String get operatorFlagsKindsNewOrgHosts =>
      'Many hosts in a new organization';

  @override
  String get operatorFlagsLastSeen => 'Last seen';

  @override
  String get operatorFlagsNote => 'Note';

  @override
  String operatorFlagsOccurrences(int count) {
    return 'Seen $count times';
  }

  @override
  String get operatorFlagsStatusActioned => 'actioned';

  @override
  String get operatorFlagsStatusDismissed => 'dismissed';

  @override
  String get operatorFlagsStatusOpen => 'open';

  @override
  String get operatorForceLogoutHint =>
      'Every member is signed out, in browsers and on phones.';

  @override
  String get operatorSaasModeOff =>
      'OPENLOG_SAAS_MODE is off: suspension, limits, trials and abuse detection are not enforced.';

  @override
  String get operatorSortCreated => 'Newest';

  @override
  String get operatorSortIngest => 'Ingest this period';

  @override
  String get operatorSortLastIngest => 'Last ingest';

  @override
  String get operatorSortMembers => 'Members';

  @override
  String get operatorSortName => 'Name';

  @override
  String get operatorStatesActive => 'Active';

  @override
  String get operatorStatesFlagged => 'Flagged';

  @override
  String get operatorStatesSuspended => 'Suspended';

  @override
  String get operatorStatesTrial => 'Trial';

  @override
  String get operatorSupportHint =>
      'You see the organization read-only. Every page you open is recorded in its audit log.';

  @override
  String get operatorSuspendHint =>
      'The organization becomes read-only and its new data is rejected.';

  @override
  String get operatorTabsFlagged => 'Flagged';

  @override
  String get operatorTabsOrganizations => 'Organizations';

  @override
  String get operatorTitle => 'Operator console';

  @override
  String operatorTotal(int count) {
    return '$count organizations';
  }

  @override
  String saasSupportBanner(String org, String date) {
    return 'Support view of $org (read-only). Every page you open is recorded in the organization\'s audit log. Ends $date.';
  }

  @override
  String get saasSupportEnded => 'The support view has ended.';

  @override
  String get saasSupportExit => 'Exit support view';

  @override
  String get scannerPermissionReasonHint =>
      'At least 3 characters. The organization sees it in its audit log.';

  @override
  String get telegramSharedBot =>
      'Another program reads this bot too. Telegram gives each message to one of them only, so commands and pressed buttons get lost. Give openlog a bot of its own, or stop the other program.';

  @override
  String get telegramOwnBotCreate =>
      'In Telegram, write /newbot to @BotFather and copy the token it gives you.';

  @override
  String get telegramOwnBotAdd =>
      'Add the new bot to the group that gets the notifications. In a private chat, write /start to it.';

  @override
  String get telegramOwnBotToken =>
      'Edit the channel, replace the token with the one of the new bot, then link your account here.';

  @override
  String get expectedImport => 'Import logins';

  @override
  String get expectedImportTooLarge => 'The file is larger than 256 KB.';

  @override
  String get expectedImportLines => 'Lines of user, network and host';

  @override
  String get expectedImportLinesHint =>
      'Separated by commas, semicolons, tabs or spaces. * is any. A host is named by its name or id. # begins a comment.';

  @override
  String get expectedImportFile => 'Or choose a file';

  @override
  String get expectedImportCheck => 'Check the lines';

  @override
  String get expectedImportSave => 'Save them';

  @override
  String expectedImportLine(String line) {
    return 'Line $line';
  }

  @override
  String get expectedImportEmpty => 'There is no line to import.';

  @override
  String expectedImportErrors(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count lines cannot be used. Nothing was saved.',
      one: '$count line cannot be used. Nothing was saved.',
    );
    return '$_temp0';
  }

  @override
  String expectedImportPreview(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count entries will be saved:',
      one: '$count entry will be saved:',
    );
    return '$_temp0';
  }

  @override
  String get notifyTitle => 'Sent at once';

  @override
  String get notifyHint =>
      'How severe an event has to be to be sent within a minute. What is milder waits for the daily digest. A state, such as a setting a scan found, waits for the digest unless it has just become dangerous.';

  @override
  String get notifyFrom => 'Send at once';

  @override
  String get notifyCritical => 'Critical only';

  @override
  String get notifyHigh => 'Critical and high';

  @override
  String get notifyMedium => 'Critical, high and medium';

  @override
  String get notifyLow => 'Everything except info';

  @override
  String get profilerTitle => 'Whole-host profiler';

  @override
  String get profilerVersionUnknown => 'Version not reported';

  @override
  String get profilerRunning => 'Running';

  @override
  String get profilerNotRunning => 'Not running';

  @override
  String profilerBehind(String version) {
    return 'Older than the infra agent ($version)';
  }

  @override
  String get profilerSoon => 'The infra agent updates it within a few minutes.';

  @override
  String profilerRolledBack(String version) {
    return '$version did not run on this host, so the version before it is back. The next release is tried again.';
  }

  @override
  String profilerFailed(String version) {
    return 'The update to $version did not work.';
  }

  @override
  String securityReportHeading(String organization) {
    return 'Security report: $organization';
  }

  @override
  String get securityReportLimits =>
      'This report says what openlog saw and what was decided in it. It is no audit and no certification. What it does not cover is at the end.';

  @override
  String get securityReportPeriod => 'Period';

  @override
  String get securityReportPeriodsD30 => 'last 30 days';

  @override
  String get securityReportPeriodsD90 => 'last 90 days';

  @override
  String get securityReportPeriodsD365 => 'last year';

  @override
  String get securityReportCreatedAt => 'Created at';

  @override
  String get securityReportCreatedBy => 'Created by';

  @override
  String securityReportByKey(String name) {
    return 'API key $name';
  }

  @override
  String get securityReportTilesOpen => 'Open findings';

  @override
  String get securityReportTilesOverdue => 'Overdue';

  @override
  String get securityReportTilesAttacks => 'Attacks in the period';

  @override
  String get securityReportTilesMedian => 'Median time to fix';

  @override
  String get securityReportTilesOnTime => 'Fixed on time';

  @override
  String get securityReportTilesAccepted => 'Accepted risks';

  @override
  String get securityReportOpen => 'Open findings';

  @override
  String get securityReportOpenHint =>
      'Open and acknowledged ones as of now, the most severe first.';

  @override
  String get securityReportNoneOpen => 'No finding is open.';

  @override
  String get securityReportOpenSince => 'open since';

  @override
  String get securityReportOverdue => 'Overdue';

  @override
  String get securityReportOverdueHint =>
      'Open findings that are past their fix target, the longest overdue first.';

  @override
  String get securityReportNoneOverdue => 'Nothing is overdue.';

  @override
  String get securityReportFix => 'How fast findings are fixed';

  @override
  String get securityReportFixHint =>
      'Findings of the period by severity. The time runs from when a finding last became open.';

  @override
  String get securityReportFixColumnsTarget => 'Target';

  @override
  String get securityReportFixColumnsOpened => 'Opened';

  @override
  String get securityReportFixColumnsClosed => 'Closed';

  @override
  String get securityReportFixColumnsFixed => 'Fixed';

  @override
  String get securityReportFixColumnsMedian => 'Median time to fix';

  @override
  String get securityReportFixColumnsOnTime => 'Fixed on time';

  @override
  String get securityReportFixColumnsHandled => 'Closed by a person (median)';

  @override
  String get securityReportFixColumnsOverdue => 'Overdue now';

  @override
  String get securityReportAll => 'All';

  @override
  String get securityReportFixNotesFixed =>
      'Fixed: openlog looked again and the problem was gone.';

  @override
  String get securityReportFixNotesHandled =>
      'Closed by a person: somebody said it is settled, such as an event that was looked into. openlog did not check that, so it does not count as fixed.';

  @override
  String get securityReportFixNotesAccepted =>
      'An accepted risk is not fixed. If it is fixed later, the time during which it was accepted counts too.';

  @override
  String get securityReportFixNotesReopened =>
      'A finding that came back counts as open and not as fixed. Closed also includes findings that ended because openlog sees something again, such as a sensor that was silent.';

  @override
  String get securityReportAttacks => 'Attacks';

  @override
  String get securityReportAttacksHint =>
      'Findings that belong together, with activity in the period. The most severe first.';

  @override
  String get securityReportNoAttacks => 'No attack was seen in the period.';

  @override
  String get securityReportAccepted => 'Accepted risks';

  @override
  String get securityReportAcceptedHint =>
      'What is not being fixed for now, why, who answers for it and until when.';

  @override
  String get securityReportNoneAccepted => 'No risk is accepted.';

  @override
  String get securityReportPatterns => 'For everything that matches';

  @override
  String get securityReportEveryHost => 'every host';

  @override
  String securityReportCovers(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'covers $count findings',
      one: 'covers $count finding',
    );
    return '$_temp0';
  }

  @override
  String get securityReportUntil => 'until';

  @override
  String get securityReportBlocks => 'Blocked addresses';

  @override
  String get securityReportBlocksHint =>
      'Addresses that are blocked at the firewall now.';

  @override
  String get securityReportNoBlocks => 'No address is blocked.';

  @override
  String get securityReportCoverage => 'What is watched';

  @override
  String get securityReportCoverageHint =>
      'No finding can mean that nothing happened or that nobody looked.';

  @override
  String securityReportHostsSeen(int seen, int total) {
    return '$seen of $total Linux hosts are seen in full: sensor, system log, files, programs and connections.';
  }

  @override
  String securityReportRulesOn(int on, int total) {
    return '$on of $total rules can find something now.';
  }

  @override
  String get securityReportAreasTodo => 'Not watched, or only in part';

  @override
  String get securityReportAreasOptional =>
      'Extra protection that is not in use';

  @override
  String get securityReportAreasOn => 'Watched';

  @override
  String get securityReportCompliance => 'Compliance';

  @override
  String get securityReportComplianceHint =>
      'How many controls of each framework openlog watches a part of. This is a map and not an assessment.';

  @override
  String get securityReportControls => 'Controls';

  @override
  String get securityReportWithOpen => 'With open findings';

  @override
  String get securityReportWithoutOpen => 'Watched, nothing open';

  @override
  String get securityReportNotMonitored => 'Not monitored';

  @override
  String get securityReportBackup => 'Backup of openlog';

  @override
  String get securityReportLastBackup => 'Last backup';

  @override
  String get securityReportLastTest => 'Last restored as a test';

  @override
  String get securityReportBackupProblem => 'Problem';

  @override
  String get securityReportNoBackup =>
      'Not known here: openlog makes no backups on this server, or your account may not see the settings of the server.';

  @override
  String get securityReportNotCovered => 'What this report does not cover';

  @override
  String get securityReportNotCoveredItemsWatched =>
      'Everything that is listed above as not watched, and systems openlog knows nothing of.';

  @override
  String get securityReportNotCoveredItemsAssessment =>
      'Processes, contracts and training. openlog cannot see them, and no number here says that a requirement is met.';

  @override
  String get securityReportNotCoveredItemsNow =>
      'How things looked in the past. Open findings, severities, fix targets and coverage are those of the moment the report was made. Resolved findings are deleted after 400 days.';

  @override
  String get securityReportNotCoveredItemsDelay =>
      'The exact moment of a fix. openlog notices it with its next look, which for a scan can be days later.';

  @override
  String get securityReportNotCoveredItemsGone =>
      'Whether a problem was solved or went away. An image that no longer runs counts as fixed.';

  @override
  String get securityReportNotCoveredItemsBackups =>
      'Backups of your own systems. Only the backup of openlog itself is shown.';

  @override
  String securityReportMore(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count more are not shown here.',
      one: '$count more is not shown here.',
    );
    return '$_temp0';
  }

  @override
  String get securityTabReport => 'Report';

  @override
  String get securityReportPrint => 'Print or save as PDF on the web';

  @override
  String securityReportMinutes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count minutes',
      one: '$count minute',
    );
    return '$_temp0';
  }

  @override
  String securityReportHours(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count hours',
      one: '$count hour',
    );
    return '$_temp0';
  }

  @override
  String get securityReportOneDay => '1 day';

  @override
  String securityReportDays(String value) {
    return '$value days';
  }

  @override
  String get securityRuleFormNewTitle => 'New rule';

  @override
  String get ruleFormCopyTitle => 'Copy of a built-in rule';

  @override
  String get ruleFormCopy => 'Copy as my own rule';

  @override
  String get ruleFormNotCopied =>
      'Only openlog itself can make the events of this rule, so it cannot be copied.';

  @override
  String get ruleFormStartTitle => 'Where do you want to start?';

  @override
  String get ruleFormStartLine => 'From a line in the log';

  @override
  String get ruleFormStartLineHint =>
      'Find a line that interests you. openlog proposes the rest.';

  @override
  String get ruleFormStartEmpty => 'Empty rule';

  @override
  String get ruleFormStartEmptyHint => 'Describe everything yourself.';

  @override
  String get ruleFormStartAgain => 'Start with something else';

  @override
  String get ruleFormStartSearch => 'Text in the line';

  @override
  String get ruleFormStartProgram => 'Program';

  @override
  String get ruleFormStartPeriod => 'Period';

  @override
  String ruleFormStartSimilar(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count lines like this',
      one: '$count line like this',
    );
    return '$_temp0';
  }

  @override
  String get ruleFormStartNone =>
      'No line found. Rules read the system log; applications and containers are not in it.';

  @override
  String get ruleFormHoursH1 => 'Last hour';

  @override
  String get ruleFormHoursH24 => 'Last 24 hours';

  @override
  String get ruleFormHoursH168 => 'Last 7 days';

  @override
  String get ruleFormInHoursH1 => 'In the last hour';

  @override
  String get ruleFormInHoursH24 => 'In the last 24 hours';

  @override
  String get ruleFormInHoursH168 => 'In the last 7 days';

  @override
  String get ruleFormStep1 => 'What should be noticed';

  @override
  String get ruleFormStep2 => 'What the finding says';

  @override
  String get ruleFormStep3 => 'Try it';

  @override
  String get ruleFormSource => 'Where to look';

  @override
  String get ruleFormSourcesSsh => 'SSH logins';

  @override
  String get ruleFormSourcesSudo => 'Commands with sudo';

  @override
  String get ruleFormSourcesProgram => 'The log of one program';

  @override
  String get ruleFormSourcesAnyProgram => 'The system log, any program';

  @override
  String get ruleFormSourcesProcessCreation => 'Started programs (sensor)';

  @override
  String get ruleFormSourcesNetworkConnection =>
      'Connections of programs (sensor)';

  @override
  String get ruleFormSourcesFileEvent => 'Changed files (sensor)';

  @override
  String get ruleFormSourcesDatabaseActivity => 'A watched database';

  @override
  String get ruleFormProgramName => 'Name of the program';

  @override
  String get ruleFormProgramHint =>
      'As it stands in the log, such as nginx or backup.';

  @override
  String get ruleFormGroupsAll => 'All of these';

  @override
  String get ruleFormGroupsAny => 'At least one of these';

  @override
  String get ruleFormGroupsExcept => 'Except when';

  @override
  String get ruleFormAddAll => 'Condition';

  @override
  String get ruleFormAddAny => 'Or this';

  @override
  String get ruleFormAddExcept => 'Exception';

  @override
  String get ruleFormAddGroupAny => 'Add \"at least one of these\"';

  @override
  String get ruleFormAddGroupExcept => 'Add an exception';

  @override
  String get ruleFormAddAnd => 'and also';

  @override
  String get ruleFormAddValue => 'or another value';

  @override
  String get ruleFormField => 'What to compare';

  @override
  String get ruleFormComparison => 'How';

  @override
  String get ruleFormValue => 'Value';

  @override
  String get ruleFormRemove => 'Remove';

  @override
  String get ruleFormNot => 'not';

  @override
  String get ruleFormOr => 'or';

  @override
  String get ruleFormIs => 'Is';

  @override
  String get ruleFormIsNot => 'Is not';

  @override
  String get ruleFormComparisonsEquals => 'is exactly';

  @override
  String get ruleFormComparisonsContains => 'contains';

  @override
  String get ruleFormComparisonsStartsWith => 'starts with';

  @override
  String get ruleFormComparisonsEndsWith => 'ends with';

  @override
  String get ruleFormComparisonsRegex => 'matches the pattern';

  @override
  String get ruleFormComparisonsRegexIgnoreCase =>
      'matches the pattern (any case)';

  @override
  String get ruleFormFieldsLogMessage => 'The line';

  @override
  String get ruleFormFieldsLogProgram => 'Program';

  @override
  String get ruleFormFieldsLogHostName => 'Host';

  @override
  String get ruleFormFieldsLogUnit => 'systemd unit';

  @override
  String get ruleFormFieldsLogCommand => 'Process';

  @override
  String get ruleFormFieldsLogFilePath => 'Log file';

  @override
  String get ruleFormFieldsLogSyslogHost => 'Host in the line';

  @override
  String get ruleFormFieldsLogSource => 'journald or file';

  @override
  String get ruleFormFieldsLogPid => 'Process id';

  @override
  String get ruleFormFieldsLogSrcIp => 'address';

  @override
  String get ruleFormFieldsLogDstIp => 'second address';

  @override
  String get ruleFormFieldsLogSrcNet => 'address or /64 network';

  @override
  String get ruleFormFieldsLogSrcListed => 'public list of the address';

  @override
  String get ruleFormFieldsLogUser => 'user';

  @override
  String get ruleFormFieldsLogPath => 'path';

  @override
  String get ruleFormFieldsLogNumber => 'number';

  @override
  String get ruleFormFieldsImage => 'Program';

  @override
  String get ruleFormFieldsCommandLine => 'Command line';

  @override
  String get ruleFormFieldsParentImage => 'Started by program';

  @override
  String get ruleFormFieldsUser => 'User';

  @override
  String get ruleFormFieldsLogonUser => 'Logged in as';

  @override
  String get ruleFormFieldsStartedBy => 'Started by';

  @override
  String get ruleFormFieldsCurrentDirectory => 'Directory';

  @override
  String get ruleFormFieldsTool => 'Kind of program';

  @override
  String get ruleFormFieldsRoot => 'Runs as root';

  @override
  String get ruleFormFieldsContainer => 'In a container';

  @override
  String get ruleFormFieldsDeleted => 'Program file deleted';

  @override
  String get ruleFormFieldsSocket => 'Input and output are a connection';

  @override
  String get ruleFormFieldsNewProgram => 'New for this person';

  @override
  String get ruleFormFieldsSetuid => 'Setuid program';

  @override
  String get ruleFormFieldsDestination => 'Destination';

  @override
  String get ruleFormFieldsDestinationIp => 'Address';

  @override
  String get ruleFormFieldsDestinationPort => 'Port';

  @override
  String get ruleFormFieldsDestinationService => 'Port and protocol';

  @override
  String get ruleFormFieldsProtocol => 'Protocol';

  @override
  String get ruleFormFieldsDestinationScope => 'Where to';

  @override
  String get ruleFormFieldsListed => 'On a public list';

  @override
  String get ruleFormFieldsAllowed => 'On the allowlist';

  @override
  String get ruleFormFieldsTargetFilename => 'File';

  @override
  String get ruleFormFieldsChange => 'What happened';

  @override
  String get ruleFormFieldsFileCategory => 'Kind of file';

  @override
  String get ruleFormFieldsDetail => 'Detail';

  @override
  String get ruleFormFieldsPackage => 'Package';

  @override
  String get ruleFormFieldsOwner => 'Owner';

  @override
  String get ruleFormFieldsMode => 'Permissions';

  @override
  String get ruleFormFieldsAccount => 'Account';

  @override
  String get ruleFormFieldsOperation => 'What was done';

  @override
  String get ruleFormFieldsCommand => 'Command';

  @override
  String get ruleFormFieldsRole => 'Database user';

  @override
  String get ruleFormFieldsClient => 'Client address';

  @override
  String get ruleFormFieldsDatabase => 'Database';

  @override
  String get ruleFormFieldsTable => 'Table';

  @override
  String get ruleFormFieldsObject => 'Object';

  @override
  String get ruleFormFieldsEngine => 'Database system';

  @override
  String get ruleFormFieldsWatch => 'Watch';

  @override
  String get ruleFormFieldsSensitive => 'Table is being watched';

  @override
  String get ruleFormFieldsDecoy => 'Decoy';

  @override
  String get ruleFormValuesTrue => 'yes';

  @override
  String get ruleFormValuesFalse => 'no';

  @override
  String get ruleFormValuesShell => 'a shell';

  @override
  String get ruleFormValuesInterpreter => 'a script interpreter';

  @override
  String get ruleFormValuesDownload => 'a download tool';

  @override
  String get ruleFormValuesPerson => 'a person';

  @override
  String get ruleFormValuesJob => 'a scheduled job';

  @override
  String get ruleFormValuesPackage => 'a package manager';

  @override
  String get ruleFormValuesTcp => 'TCP';

  @override
  String get ruleFormValuesUdp => 'UDP';

  @override
  String get ruleFormValuesExternal => 'the internet';

  @override
  String get ruleFormValuesInternal => 'the own network';

  @override
  String get ruleFormValuesLoopback => 'the host itself';

  @override
  String get ruleFormValuesC2 => 'malware control server';

  @override
  String get ruleFormValuesHijacked => 'criminal network';

  @override
  String get ruleFormValuesTor => 'Tor';

  @override
  String get ruleFormValuesAdded => 'added';

  @override
  String get ruleFormValuesModified => 'changed';

  @override
  String get ruleFormValuesRemoved => 'deleted';

  @override
  String get ruleFormValuesKeyAdded => 'SSH key added';

  @override
  String get ruleFormValuesKeyChanged => 'SSH key options changed';

  @override
  String get ruleFormValuesKeyRemoved => 'SSH key removed';

  @override
  String get ruleFormValuesAccountShell => 'account got a shell';

  @override
  String get ruleFormValuesAccountGroup => 'account joined a privileged group';

  @override
  String get ruleFormValuesSshd => 'SSH server settings';

  @override
  String get ruleFormValuesPam => 'sign-in settings (PAM)';

  @override
  String get ruleFormValuesSudoers => 'sudo rights';

  @override
  String get ruleFormValuesCron => 'scheduled jobs';

  @override
  String get ruleFormValuesSystemd => 'services';

  @override
  String get ruleFormValuesPreload => 'preloaded libraries';

  @override
  String get ruleFormValuesAuthorizedKeys => 'SSH keys';

  @override
  String get ruleFormValuesSuid => 'setuid programs';

  @override
  String get ruleFormValuesAccounts => 'accounts and groups';

  @override
  String get ruleFormValuesProfile => 'shell start files';

  @override
  String get ruleFormValuesWatched => 'directories you added';

  @override
  String get ruleFormValuesPrograms => 'installed programs';

  @override
  String get ruleFormValuesWrite => 'wrote';

  @override
  String get ruleFormValuesRead => 'read';

  @override
  String get ruleFormValuesSchema => 'changed tables';

  @override
  String get ruleFormValuesPrivilege => 'changed rights';

  @override
  String get ruleFormValuesConnect => 'connected';

  @override
  String get ruleFormValuesRefused => 'was refused';

  @override
  String get ruleFormValuesSettings => 'changed audit settings';

  @override
  String get ruleFormRepeatOn => 'Only when it happens several times';

  @override
  String get ruleFormRepeatAtLeast => 'At least';

  @override
  String get ruleFormRepeatTimes => 'times within';

  @override
  String get ruleFormRepeatMinutes => 'minutes, each time with the same';

  @override
  String get ruleFormRepeatSameEvents => 'Count the same event';

  @override
  String get ruleFormRepeatOtherEvents =>
      'Count other events that come before it';

  @override
  String get ruleFormRepeatOtherHint => 'Which events have to come first?';

  @override
  String get ruleFormRepeatNeedValue =>
      'Take a value out of the line below first, such as the address. It says which events belong together.';

  @override
  String get ruleFormRepeatOtherValue =>
      'The same value in those earlier lines';

  @override
  String get ruleFormRepeatOtherLine =>
      'Paste one of the earlier lines and select the value in it.';

  @override
  String get ruleFormLearnOn => 'Only what is new on a host';

  @override
  String get ruleFormLearnValue => 'New means a new';

  @override
  String get ruleFormLearnDays => 'Days to learn first';

  @override
  String get ruleFormLearnHint =>
      'openlog first learns what is normal and says nothing about it. After that it reports what it has not seen before.';

  @override
  String get securityRuleFormName => 'Name of the rule';

  @override
  String get ruleFormNamePlaceholder => 'What is it about?';

  @override
  String get securityRuleFormSeverity => 'How bad is it?';

  @override
  String get ruleFormFindingTitle => 'Title of the finding';

  @override
  String get ruleFormFindingTitleHint => 'Empty: the name of the rule.';

  @override
  String get ruleFormItem => 'One finding for each';

  @override
  String get ruleFormItemHint =>
      'Events with the same value are one finding that counts them. Empty: one finding per host.';

  @override
  String get ruleFormRemediation => 'What to do then';

  @override
  String get ruleFormRemediationPlaceholder =>
      'For whoever gets the message at night.';

  @override
  String get ruleFormInsert => 'Insert:';

  @override
  String ruleFormInsertField(String field) {
    return 'Insert $field';
  }

  @override
  String get ruleFormExtractHint =>
      'Select a part of the line that changes, such as a user name, and give it a name. Then it can stand in the title.';

  @override
  String get ruleFormExtractNoLine =>
      'Here appears a line to take values from, as soon as one matches or you paste one under \"Try it\".';

  @override
  String get ruleFormExtractLine => 'Line to take values from';

  @override
  String get ruleFormExtractOther => 'Another line';

  @override
  String get ruleFormExtractFound => 'Found in this line:';

  @override
  String get ruleFormExtractTaken => 'In use:';

  @override
  String ruleFormExtractDrop(String name) {
    return 'Stop using $name';
  }

  @override
  String ruleFormExtractNameLabel(String text) {
    return 'Name for \"$text\"';
  }

  @override
  String get ruleFormExtractNamePlaceholder => 'for example customer';

  @override
  String get ruleFormExtractAdd => 'Use it';

  @override
  String get ruleFormExtractPatterns => 'Patterns behind it';

  @override
  String get ruleFormMore => 'More details';

  @override
  String get ruleFormId => 'Id';

  @override
  String get ruleFormIdHint =>
      'Made from the name. It cannot change later, because findings are kept by it.';

  @override
  String get securityRuleFormDescription => 'Description';

  @override
  String get ruleFormReferences => 'Links, one per line';

  @override
  String get ruleFormFalsePositives => 'Known false alarms, one per line';

  @override
  String get ruleFormTags => 'Tags, one per line';

  @override
  String get ruleFormTryAgain => 'Try again';

  @override
  String get ruleFormTryRunning => 'Trying...';

  @override
  String get ruleFormTryPeriod => 'Try it with';

  @override
  String ruleFormTryFinding(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count findings',
      one: '$count finding',
    );
    return '$_temp0';
  }

  @override
  String ruleFormTryLine(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count log lines',
      one: '$count log line',
    );
    return '$_temp0';
  }

  @override
  String ruleFormTryEvent(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count events',
      one: '$count event',
    );
    return '$_temp0';
  }

  @override
  String ruleFormTryFine(String findings, String lines, String period) {
    return '$period this would have made $findings from $lines.';
  }

  @override
  String ruleFormTryLearning(int count, String period) {
    return '$period this would have learned $count different values and reported nothing. Later, a new one becomes a finding like this.';
  }

  @override
  String ruleFormTryNothing(String period) {
    return '$period nothing matched. That can be right; try it with a line of your own.';
  }

  @override
  String ruleFormTryNothingRepeat(String lines, String period) {
    return '$period $lines matched, but never often enough.';
  }

  @override
  String ruleFormTryTooMany(String findings) {
    return 'This would make about $findings a day. That is too many: make it more precise.';
  }

  @override
  String get ruleFormTryNoEvents => 'There is nothing to try it with.';

  @override
  String get ruleFormTryBroken => 'Not ready yet. Still missing:';

  @override
  String ruleFormTryPartial(String from, String to) {
    return 'There is too much to read in one go. This is only $from to $to.';
  }

  @override
  String ruleFormTryNotesLearning(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          'The first $count days are for learning. During them the rule is silent.',
      one: 'The first day is for learning. During it the rule is silent.',
    );
    return '$_temp0';
  }

  @override
  String ruleFormTryNotesScans(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count events were left out because openlog\'s own scanner caused them.',
      one:
          '$count event was left out because openlog\'s own scanner caused it.',
    );
    return '$_temp0';
  }

  @override
  String get ruleFormTryNotesRepeatExcept =>
      'The exceptions do not apply to the earlier events that are counted.';

  @override
  String get ruleFormTryNotesNoSystemLog =>
      'No host sends its system log. Switch on log collection in the infra agent first.';

  @override
  String get ruleFormTryNotesNoSensor =>
      'No security sensor reported in this period.';

  @override
  String get ruleFormTryNotesNoWatch =>
      'No database is watched yet. Set one up under custom checks.';

  @override
  String ruleFormTryNotesFilesUnknown(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$count reports are not counted, because it is not known what the files were like before.',
      one:
          '$count report is not counted, because it is not known what the files were like before.',
    );
    return '$_temp0';
  }

  @override
  String get ruleFormTryNotesNewProgram =>
      'Whether a program is new for a person is known only when the rule runs, so it cannot be shown here.';

  @override
  String get ruleFormTryNotesAllowedUnknown =>
      'Whether a connection is on the allowlist is not known yet, so it cannot be shown here.';

  @override
  String get ruleFormTryChart => 'When it would have been reported';

  @override
  String get ruleFormTryFindingCard => 'The finding';

  @override
  String get ruleFormTryMessage => 'The message';

  @override
  String ruleFormTryTimes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count times',
      one: '$count time',
    );
    return '$_temp0';
  }

  @override
  String ruleFormTryMore(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'and $count more findings',
      one: 'and $count more finding',
    );
    return '$_temp0';
  }

  @override
  String get ruleFormTryMatches => 'Lines that match';

  @override
  String get ruleFormTryMissed => 'Lines that were looked at and do not match';

  @override
  String ruleFormTryShowAll(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Show $count more',
      one: 'Show $count more',
    );
    return '$_temp0';
  }

  @override
  String get ruleFormTryShouldMatch => 'Should match';

  @override
  String get ruleFormTryShouldNot => 'Should not match';

  @override
  String get ruleFormTryOwn => 'Try a line of your own';

  @override
  String get ruleFormTryOwnHint =>
      'Paste a line from a log. Nothing of it is stored.';

  @override
  String get ruleFormTryYes => 'This line matches.';

  @override
  String ruleFormTryYesCounts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          'This line counts. It becomes a finding when $count others came before.',
      one:
          'This line counts. It becomes a finding when $count other came before.',
    );
    return '$_temp0';
  }

  @override
  String get ruleFormTryNo => 'This line does not match:';

  @override
  String get ruleFormTrySamples => 'Saved with the rule';

  @override
  String get ruleFormTrySamplesHint =>
      'Examples that keep the rule honest: it cannot be saved when one comes out wrong. If you choose none, openlog takes two from the lines above.';

  @override
  String get ruleFormTrySampleMatch => 'should match';

  @override
  String get ruleFormTrySampleClean => 'should not match';

  @override
  String get ruleFormTrySampleOk => 'right';

  @override
  String get ruleFormTrySampleWrong => 'comes out wrong';

  @override
  String ruleFormReasonsProgram(String got, String want) {
    return 'It is from the program $got, and the rule looks at $want.';
  }

  @override
  String ruleFormReasonsProgramNone(String want) {
    return 'No program name was found in it; the rule looks at $want.';
  }

  @override
  String get ruleFormReasonsExtract =>
      'The values (such as the address) were not found in it.';

  @override
  String ruleFormReasonsCondition(
    String comparison,
    String field,
    String values,
  ) {
    return '$field $comparison $values: not true here.';
  }

  @override
  String ruleFormReasonsExcept(String comparison, String field, String values) {
    return 'An exception applies: $field $comparison $values.';
  }

  @override
  String get ruleFormReasonsProtocol =>
      'It is about UDP. Add a condition for the protocol if you want that.';

  @override
  String ruleFormReasonsKnown(String got) {
    return 'The value $got is known already.';
  }

  @override
  String get ruleFormProblemsTitle => 'A name for the rule';

  @override
  String get ruleFormProblemsConditions => 'At least one condition';

  @override
  String get ruleFormProblemsValue => 'A value for a condition';

  @override
  String get ruleFormProblemsFieldUnknown =>
      'A condition compares something these events do not have';

  @override
  String get ruleFormProblemsNeedsText =>
      'A condition on the text of the line, with at least 4 letters. Otherwise every log line would have to be read';

  @override
  String get ruleFormProblemsPattern => 'A pattern that is written correctly';

  @override
  String get ruleFormProblemsWildcard =>
      'No * or ? in a value. Use \"contains\", \"starts with\" or \"ends with\"';

  @override
  String get ruleFormProblemsPlaceholderUnknown =>
      'The title, \"one finding for each\" or \"new\" uses a value that is not taken from the line';

  @override
  String get ruleFormProblemsPlaceholderChanges =>
      'A value in the title or in \"one finding for each\" is different in every event';

  @override
  String get ruleFormProblemsLearnValue => 'What has to be new';

  @override
  String get ruleFormProblemsLearnDays => '1 to 30 days of learning';

  @override
  String get ruleFormProblemsRepeatSame =>
      'Which value has to be the same in the repeated events';

  @override
  String get ruleFormProblemsRepeatField =>
      'The same value taken from the earlier lines too';

  @override
  String get ruleFormProblemsRepeatCount => 'Between 2 and 100 times';

  @override
  String get ruleFormProblemsRepeatWithin => 'At most 60 minutes';

  @override
  String get ruleFormProblemsRepeatConditions =>
      'Simpler conditions for the events that are counted';

  @override
  String get ruleFormProblemsMarkUnclear =>
      'A whole value selected in the line, not half of one';

  @override
  String get ruleFormProblemsMarkName =>
      'Another name for a value: only letters, and not one openlog uses itself';

  @override
  String get ruleFormProblemsMarkRange => 'A value selected in the line';

  @override
  String get ruleFormProblemsMarkTwice =>
      'Different names for the values of a line';

  @override
  String get ruleFormProblemsMarkOverlap =>
      'Selected values that do not overlap';

  @override
  String get ruleFormProblemsTests =>
      'An example comes out wrong; see \"Saved with the rule\"';

  @override
  String get ruleFormProblemsId =>
      'An id of small letters, digits, dots and dashes';

  @override
  String get ruleFormProblemsIdReserved =>
      'An id that does not start with openlog.';

  @override
  String ruleFormProblemsYaml(String message) {
    return 'Correct YAML: $message';
  }

  @override
  String get ruleFormProblemsTooManyValues => 'At most 200 values';

  @override
  String get ruleFormYamlShow => 'Advanced: YAML';

  @override
  String get ruleFormYamlHide => 'Back to the form';

  @override
  String get ruleFormYamlLabel => 'The rule as YAML';

  @override
  String get ruleFormYamlHint =>
      'Sigma format, with a block of openlog\'s own. Changes here show up in the form and the other way round.';

  @override
  String get ruleFormYamlComments =>
      'Comments are kept as long as you change the rule here. A change in the form writes the YAML anew, without them.';

  @override
  String get ruleFormYamlReasonsBroken =>
      'The form cannot open this rule because it has a mistake. Correct it here.';

  @override
  String get ruleFormYamlReasonsNested =>
      'The form cannot show this rule: it has conditions inside conditions. You can change it here, and nothing of it is lost.';

  @override
  String get ruleFormYamlReasonsExpected =>
      'The form cannot show a rule with expected entries. You can change it here.';

  @override
  String get ruleFormYamlReasonsBuiltinSource =>
      'Only built-in rules can read this source.';

  @override
  String get ruleFormYamlReasonsOther =>
      'The form cannot show everything in this rule. You can change it here, and nothing of it is lost.';

  @override
  String get ruleFormSaveCreate => 'Create rule';

  @override
  String get ruleFormSaveUpdate => 'Save rule';

  @override
  String get ruleFormSaveAnyway => 'It matched nothing. Save it anyway';

  @override
  String get ruleFormSaveWait =>
      'Waiting for the preview of what you just changed.';

  @override
  String get ruleFormSaveNotReady =>
      'It can be saved as soon as nothing is missing.';

  @override
  String get ruleFormSaveReady => 'Ready to save.';

  @override
  String get ruleFormSaveUnchanged => 'Nothing has changed.';

  @override
  String get ruleFormLeave => 'Discard the changes';

  @override
  String get securityRuleFormSaved => 'The rule is saved.';

  @override
  String ruleFormDeleteQuestion(String rule) {
    return 'Delete the rule $rule? Its findings stay.';
  }

  @override
  String get ruleFormNew => 'New rule';

  @override
  String get ruleFormEdit => 'Edit';

  @override
  String get ruleFormDelete => 'Delete';

  @override
  String ruleFormToggle(String rule) {
    return 'Rule on: $rule';
  }

  @override
  String get ruleFormOlder =>
      'This server cannot write rules with a form yet. Update it, or use the web console.';

  @override
  String get ruleFormLeaveQuestion => 'The rule is not saved.';

  @override
  String get ruleFormStay => 'Keep writing';
}
