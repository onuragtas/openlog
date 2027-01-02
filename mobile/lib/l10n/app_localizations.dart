import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:intl/intl.dart' as intl;

import 'app_localizations_en.dart';
import 'app_localizations_tr.dart';

// ignore_for_file: type=lint

/// Callers can lookup localized strings with an instance of L
/// returned by `L.of(context)`.
///
/// Applications need to include `L.delegate()` in their app's
/// `localizationDelegates` list, and the locales they support in the app's
/// `supportedLocales` list. For example:
///
/// ```dart
/// import 'l10n/app_localizations.dart';
///
/// return MaterialApp(
///   localizationsDelegates: L.localizationsDelegates,
///   supportedLocales: L.supportedLocales,
///   home: MyApplicationHome(),
/// );
/// ```
///
/// ## Update pubspec.yaml
///
/// Please make sure to update your pubspec.yaml to include the following
/// packages:
///
/// ```yaml
/// dependencies:
///   # Internationalization support.
///   flutter_localizations:
///     sdk: flutter
///   intl: any # Use the pinned version from flutter_localizations
///
///   # Rest of dependencies
/// ```
///
/// ## iOS Applications
///
/// iOS applications define key application metadata, including supported
/// locales, in an Info.plist file that is built into the application bundle.
/// To configure the locales supported by your app, you’ll need to edit this
/// file.
///
/// First, open your project’s ios/Runner.xcworkspace Xcode workspace file.
/// Then, in the Project Navigator, open the Info.plist file under the Runner
/// project’s Runner folder.
///
/// Next, select the Information Property List item, select Add Item from the
/// Editor menu, then select Localizations from the pop-up menu.
///
/// Select and expand the newly-created Localizations item then, for each
/// locale your application supports, add a new item and select the locale
/// you wish to add from the pop-up menu in the Value field. This list should
/// be consistent with the languages listed in the L.supportedLocales
/// property.
abstract class L {
  L(String locale)
    : localeName = intl.Intl.canonicalizedLocale(locale.toString());

  final String localeName;

  static L of(BuildContext context) {
    return Localizations.of<L>(context, L)!;
  }

  static const LocalizationsDelegate<L> delegate = _LDelegate();

  /// A list of this localizations delegate along with the default localizations
  /// delegates.
  ///
  /// Returns a list of localizations delegates containing this delegate along with
  /// GlobalMaterialLocalizations.delegate, GlobalCupertinoLocalizations.delegate,
  /// and GlobalWidgetsLocalizations.delegate.
  ///
  /// Additional delegates can be added by appending to this list in
  /// MaterialApp. This list does not have to be used at all if a custom list
  /// of delegates is preferred or required.
  static const List<LocalizationsDelegate<dynamic>> localizationsDelegates =
      <LocalizationsDelegate<dynamic>>[
        delegate,
        GlobalMaterialLocalizations.delegate,
        GlobalCupertinoLocalizations.delegate,
        GlobalWidgetsLocalizations.delegate,
      ];

  /// A list of this localizations delegate's supported locales.
  static const List<Locale> supportedLocales = <Locale>[
    Locale('en'),
    Locale('tr'),
  ];

  /// No description provided for @appTitle.
  ///
  /// In en, this message translates to:
  /// **'openlog'**
  String get appTitle;

  /// No description provided for @serverNotOffered.
  ///
  /// In en, this message translates to:
  /// **'This server does not offer this yet. It comes with a newer openlog on the server.'**
  String get serverNotOffered;

  /// No description provided for @infraSortName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get infraSortName;

  /// No description provided for @infraSortOs.
  ///
  /// In en, this message translates to:
  /// **'Operating system'**
  String get infraSortOs;

  /// No description provided for @infraSortCpu.
  ///
  /// In en, this message translates to:
  /// **'CPU'**
  String get infraSortCpu;

  /// No description provided for @infraSortMemory.
  ///
  /// In en, this message translates to:
  /// **'Memory'**
  String get infraSortMemory;

  /// No description provided for @infraSortDisk.
  ///
  /// In en, this message translates to:
  /// **'Disk'**
  String get infraSortDisk;

  /// No description provided for @infraSortLoad.
  ///
  /// In en, this message translates to:
  /// **'Load'**
  String get infraSortLoad;

  /// No description provided for @infraSortAgent.
  ///
  /// In en, this message translates to:
  /// **'Agent'**
  String get infraSortAgent;

  /// No description provided for @infraSortLastSeen.
  ///
  /// In en, this message translates to:
  /// **'Last seen'**
  String get infraSortLastSeen;

  /// No description provided for @infraSortState.
  ///
  /// In en, this message translates to:
  /// **'State'**
  String get infraSortState;

  /// No description provided for @infraSortImage.
  ///
  /// In en, this message translates to:
  /// **'Image'**
  String get infraSortImage;

  /// No description provided for @infraSortCompose.
  ///
  /// In en, this message translates to:
  /// **'Compose'**
  String get infraSortCompose;

  /// No description provided for @infraSortHost.
  ///
  /// In en, this message translates to:
  /// **'Host'**
  String get infraSortHost;

  /// No description provided for @infraSortStatus.
  ///
  /// In en, this message translates to:
  /// **'Status'**
  String get infraSortStatus;

  /// No description provided for @infraSortRestarts.
  ///
  /// In en, this message translates to:
  /// **'Restarts'**
  String get infraSortRestarts;

  /// No description provided for @infraSortWorkload.
  ///
  /// In en, this message translates to:
  /// **'Workload'**
  String get infraSortWorkload;

  /// No description provided for @infraSortNode.
  ///
  /// In en, this message translates to:
  /// **'Node'**
  String get infraSortNode;

  /// No description provided for @infraSortIp.
  ///
  /// In en, this message translates to:
  /// **'IP'**
  String get infraSortIp;

  /// No description provided for @infraSortAge.
  ///
  /// In en, this message translates to:
  /// **'Age'**
  String get infraSortAge;

  /// No description provided for @infraSortCluster.
  ///
  /// In en, this message translates to:
  /// **'Cluster'**
  String get infraSortCluster;

  /// No description provided for @infraSortKind.
  ///
  /// In en, this message translates to:
  /// **'Kind'**
  String get infraSortKind;

  /// No description provided for @infraSortHealth.
  ///
  /// In en, this message translates to:
  /// **'Health'**
  String get infraSortHealth;

  /// No description provided for @infraSortReplicas.
  ///
  /// In en, this message translates to:
  /// **'Replicas'**
  String get infraSortReplicas;

  /// No description provided for @infraSortKubelet.
  ///
  /// In en, this message translates to:
  /// **'Kubelet'**
  String get infraSortKubelet;

  /// No description provided for @infraSortInstance.
  ///
  /// In en, this message translates to:
  /// **'Instance'**
  String get infraSortInstance;

  /// No description provided for @infraSortCost.
  ///
  /// In en, this message translates to:
  /// **'Cost'**
  String get infraSortCost;

  /// No description provided for @infraSortIdle.
  ///
  /// In en, this message translates to:
  /// **'Idle'**
  String get infraSortIdle;

  /// No description provided for @infraSortService.
  ///
  /// In en, this message translates to:
  /// **'Service'**
  String get infraSortService;

  /// No description provided for @infraSortEnvironment.
  ///
  /// In en, this message translates to:
  /// **'Environment'**
  String get infraSortEnvironment;

  /// No description provided for @infraSortContainers.
  ///
  /// In en, this message translates to:
  /// **'Containers'**
  String get infraSortContainers;

  /// No description provided for @infraSortType.
  ///
  /// In en, this message translates to:
  /// **'Type'**
  String get infraSortType;

  /// No description provided for @infraSortTotal.
  ///
  /// In en, this message translates to:
  /// **'Total'**
  String get infraSortTotal;

  /// No description provided for @infraSortSamples.
  ///
  /// In en, this message translates to:
  /// **'Samples'**
  String get infraSortSamples;

  /// No description provided for @infraSortAdvisory.
  ///
  /// In en, this message translates to:
  /// **'Advisory'**
  String get infraSortAdvisory;

  /// No description provided for @infraSortSeverity.
  ///
  /// In en, this message translates to:
  /// **'Severity'**
  String get infraSortSeverity;

  /// No description provided for @infraSortScore.
  ///
  /// In en, this message translates to:
  /// **'CVSS'**
  String get infraSortScore;

  /// No description provided for @infraSortHosts.
  ///
  /// In en, this message translates to:
  /// **'Hosts'**
  String get infraSortHosts;

  /// No description provided for @infraSortPackage.
  ///
  /// In en, this message translates to:
  /// **'Package'**
  String get infraSortPackage;

  /// No description provided for @infraSortVersion.
  ///
  /// In en, this message translates to:
  /// **'Installed → fixed'**
  String get infraSortVersion;

  /// No description provided for @infraSortEcosystem.
  ///
  /// In en, this message translates to:
  /// **'Release'**
  String get infraSortEcosystem;

  /// No description provided for @sloStatusHealthy.
  ///
  /// In en, this message translates to:
  /// **'Healthy'**
  String get sloStatusHealthy;

  /// No description provided for @sloStatusWarning.
  ///
  /// In en, this message translates to:
  /// **'Budget low'**
  String get sloStatusWarning;

  /// No description provided for @sloStatusExhausted.
  ///
  /// In en, this message translates to:
  /// **'Budget exhausted'**
  String get sloStatusExhausted;

  /// No description provided for @sloStatusNone.
  ///
  /// In en, this message translates to:
  /// **'No data'**
  String get sloStatusNone;

  /// No description provided for @sloWindowDays.
  ///
  /// In en, this message translates to:
  /// **'{count} d'**
  String sloWindowDays(int count);

  /// No description provided for @sloSliAvailability.
  ///
  /// In en, this message translates to:
  /// **'Availability'**
  String get sloSliAvailability;

  /// No description provided for @sloSliLatency.
  ///
  /// In en, this message translates to:
  /// **'Latency'**
  String get sloSliLatency;

  /// No description provided for @sloObjective.
  ///
  /// In en, this message translates to:
  /// **'Target'**
  String get sloObjective;

  /// No description provided for @sloRemaining.
  ///
  /// In en, this message translates to:
  /// **'Budget left'**
  String get sloRemaining;

  /// No description provided for @sloBurnRate.
  ///
  /// In en, this message translates to:
  /// **'Burn rate'**
  String get sloBurnRate;

  /// No description provided for @sloRequests.
  ///
  /// In en, this message translates to:
  /// **'Requests'**
  String get sloRequests;

  /// No description provided for @sloBad.
  ///
  /// In en, this message translates to:
  /// **'Bad requests'**
  String get sloBad;

  /// No description provided for @sloBudgetTitle.
  ///
  /// In en, this message translates to:
  /// **'Error budget'**
  String get sloBudgetTitle;

  /// No description provided for @sloSeriesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No requests in this window yet.'**
  String get sloSeriesEmpty;

  /// No description provided for @sloBudgetFull.
  ///
  /// In en, this message translates to:
  /// **'Full budget'**
  String get sloBudgetFull;

  /// No description provided for @sloBudgetEmpty.
  ///
  /// In en, this message translates to:
  /// **'Exhausted'**
  String get sloBudgetEmpty;

  /// No description provided for @sloBurnTitle.
  ///
  /// In en, this message translates to:
  /// **'Burn rate windows'**
  String get sloBurnTitle;

  /// No description provided for @sloBurnHint.
  ///
  /// In en, this message translates to:
  /// **'A window alerts when the budget burns at least this many times too fast over both its long and its short window.'**
  String get sloBurnHint;

  /// No description provided for @sloBurnFast.
  ///
  /// In en, this message translates to:
  /// **'Fast (1 h / 5 m)'**
  String get sloBurnFast;

  /// No description provided for @sloBurnSlow.
  ///
  /// In en, this message translates to:
  /// **'Slow (6 h / 30 m)'**
  String get sloBurnSlow;

  /// No description provided for @sloBurnBreaching.
  ///
  /// In en, this message translates to:
  /// **'Burning'**
  String get sloBurnBreaching;

  /// No description provided for @sloBurnOk.
  ///
  /// In en, this message translates to:
  /// **'Within budget'**
  String get sloBurnOk;

  /// No description provided for @sloBurnThreshold.
  ///
  /// In en, this message translates to:
  /// **'Alerts at'**
  String get sloBurnThreshold;

  /// No description provided for @sloBurnLong.
  ///
  /// In en, this message translates to:
  /// **'Long window'**
  String get sloBurnLong;

  /// No description provided for @sloBurnShort.
  ///
  /// In en, this message translates to:
  /// **'Short window'**
  String get sloBurnShort;

  /// No description provided for @sloCheckLatency.
  ///
  /// In en, this message translates to:
  /// **'Enter a whole number of milliseconds between 1 and 600000.'**
  String get sloCheckLatency;

  /// No description provided for @sloCheckObjective.
  ///
  /// In en, this message translates to:
  /// **'Enter a percentage of at least 50 and below 100.'**
  String get sloCheckObjective;

  /// No description provided for @sloCheckRequired.
  ///
  /// In en, this message translates to:
  /// **'Required.'**
  String get sloCheckRequired;

  /// No description provided for @sloDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'“{name}” and its error budget are gone. Burn rate rules that watch it stop working.'**
  String sloDeleteBody(String name);

  /// No description provided for @sloDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete this SLO?'**
  String get sloDeleteTitle;

  /// No description provided for @sloFormCreate.
  ///
  /// In en, this message translates to:
  /// **'Create SLO'**
  String get sloFormCreate;

  /// No description provided for @sloFormCreateTitle.
  ///
  /// In en, this message translates to:
  /// **'New SLO'**
  String get sloFormCreateTitle;

  /// No description provided for @sloFormDescription.
  ///
  /// In en, this message translates to:
  /// **'Description'**
  String get sloFormDescription;

  /// No description provided for @sloFormEditTitle.
  ///
  /// In en, this message translates to:
  /// **'Edit SLO'**
  String get sloFormEditTitle;

  /// No description provided for @sloFormEnvironment.
  ///
  /// In en, this message translates to:
  /// **'Environment'**
  String get sloFormEnvironment;

  /// No description provided for @sloFormEnvironmentHint.
  ///
  /// In en, this message translates to:
  /// **'Empty = every environment'**
  String get sloFormEnvironmentHint;

  /// No description provided for @sloFormLatencyThreshold.
  ///
  /// In en, this message translates to:
  /// **'Latency threshold (ms)'**
  String get sloFormLatencyThreshold;

  /// No description provided for @sloFormName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get sloFormName;

  /// No description provided for @sloFormNamespace.
  ///
  /// In en, this message translates to:
  /// **'Namespace'**
  String get sloFormNamespace;

  /// No description provided for @sloFormNamespaceHint.
  ///
  /// In en, this message translates to:
  /// **'Empty = every namespace'**
  String get sloFormNamespaceHint;

  /// No description provided for @sloFormObjective.
  ///
  /// In en, this message translates to:
  /// **'Objective (%)'**
  String get sloFormObjective;

  /// No description provided for @sloFormObjectiveHint.
  ///
  /// In en, this message translates to:
  /// **'At least 50 and below 100, for example 99.9'**
  String get sloFormObjectiveHint;

  /// No description provided for @sloFormSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get sloFormSave;

  /// No description provided for @sloFormService.
  ///
  /// In en, this message translates to:
  /// **'Service'**
  String get sloFormService;

  /// No description provided for @sloFormSliType.
  ///
  /// In en, this message translates to:
  /// **'SLI'**
  String get sloFormSliType;

  /// No description provided for @sloFormWindow.
  ///
  /// In en, this message translates to:
  /// **'Rolling window'**
  String get sloFormWindow;

  /// No description provided for @sloHintAvailability.
  ///
  /// In en, this message translates to:
  /// **'Good = requests that did not fail.'**
  String get sloHintAvailability;

  /// No description provided for @sloHintLatency.
  ///
  /// In en, this message translates to:
  /// **'Good = requests at or below the threshold, counted from the stored duration histogram.'**
  String get sloHintLatency;

  /// No description provided for @sloNew.
  ///
  /// In en, this message translates to:
  /// **'New SLO'**
  String get sloNew;

  /// No description provided for @jobStateOk.
  ///
  /// In en, this message translates to:
  /// **'OK'**
  String get jobStateOk;

  /// No description provided for @jobStateLate.
  ///
  /// In en, this message translates to:
  /// **'Late'**
  String get jobStateLate;

  /// No description provided for @jobStateFailing.
  ///
  /// In en, this message translates to:
  /// **'Failing'**
  String get jobStateFailing;

  /// No description provided for @jobStateRunning.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get jobStateRunning;

  /// No description provided for @jobStatePaused.
  ///
  /// In en, this message translates to:
  /// **'Paused'**
  String get jobStatePaused;

  /// No description provided for @jobStateUnknown.
  ///
  /// In en, this message translates to:
  /// **'No data'**
  String get jobStateUnknown;

  /// No description provided for @jobRunSuccess.
  ///
  /// In en, this message translates to:
  /// **'Success'**
  String get jobRunSuccess;

  /// No description provided for @jobRunFailure.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get jobRunFailure;

  /// No description provided for @jobRunMissed.
  ///
  /// In en, this message translates to:
  /// **'Missed'**
  String get jobRunMissed;

  /// No description provided for @jobRunOverrun.
  ///
  /// In en, this message translates to:
  /// **'Overrun'**
  String get jobRunOverrun;

  /// No description provided for @jobRunRunning.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get jobRunRunning;

  /// No description provided for @jobEvery.
  ///
  /// In en, this message translates to:
  /// **'every {interval}'**
  String jobEvery(String interval);

  /// No description provided for @jobRuns.
  ///
  /// In en, this message translates to:
  /// **'Runs (7 d)'**
  String get jobRuns;

  /// No description provided for @jobFailures.
  ///
  /// In en, this message translates to:
  /// **'Failures'**
  String get jobFailures;

  /// No description provided for @jobMissed.
  ///
  /// In en, this message translates to:
  /// **'Missed'**
  String get jobMissed;

  /// No description provided for @jobAvg.
  ///
  /// In en, this message translates to:
  /// **'Average'**
  String get jobAvg;

  /// No description provided for @jobMax.
  ///
  /// In en, this message translates to:
  /// **'Longest'**
  String get jobMax;

  /// No description provided for @jobNextRun.
  ///
  /// In en, this message translates to:
  /// **'Next due'**
  String get jobNextRun;

  /// No description provided for @jobPingUrl.
  ///
  /// In en, this message translates to:
  /// **'Ping URL'**
  String get jobPingUrl;

  /// No description provided for @jobLastOutput.
  ///
  /// In en, this message translates to:
  /// **'Last output'**
  String get jobLastOutput;

  /// No description provided for @jobRunsTitle.
  ///
  /// In en, this message translates to:
  /// **'Runs'**
  String get jobRunsTitle;

  /// No description provided for @jobRunsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No run in this range yet.'**
  String get jobRunsEmpty;

  /// No description provided for @jobDuration.
  ///
  /// In en, this message translates to:
  /// **'Duration'**
  String get jobDuration;

  /// No description provided for @jobLate.
  ///
  /// In en, this message translates to:
  /// **'Late'**
  String get jobLate;

  /// No description provided for @jobExit.
  ///
  /// In en, this message translates to:
  /// **'Exit'**
  String get jobExit;

  /// No description provided for @jobCheckCron.
  ///
  /// In en, this message translates to:
  /// **'Enter five fields (minute hour day month weekday) or a macro such as @daily.'**
  String get jobCheckCron;

  /// No description provided for @jobCheckGrace.
  ///
  /// In en, this message translates to:
  /// **'Enter a number of seconds between 0 and 86400.'**
  String get jobCheckGrace;

  /// No description provided for @jobCheckInterval.
  ///
  /// In en, this message translates to:
  /// **'Enter a number of seconds between 60 and 7776000.'**
  String get jobCheckInterval;

  /// No description provided for @jobCheckRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter a name.'**
  String get jobCheckRequired;

  /// No description provided for @jobCheckTimeZone.
  ///
  /// In en, this message translates to:
  /// **'Enter an IANA time zone such as Europe/Istanbul.'**
  String get jobCheckTimeZone;

  /// No description provided for @jobDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'The ping URL of “{name}” stops working, and a missed run is not noticed any more.'**
  String jobDeleteBody(String name);

  /// No description provided for @jobDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete this monitor?'**
  String get jobDeleteTitle;

  /// No description provided for @jobDetailCommand.
  ///
  /// In en, this message translates to:
  /// **'Command'**
  String get jobDetailCommand;

  /// No description provided for @jobDetailPingHint.
  ///
  /// In en, this message translates to:
  /// **'Put this at the end of the crontab line. \$? is the exit status of the command before it, so one line reports both that the job ran and whether it worked.'**
  String get jobDetailPingHint;

  /// No description provided for @jobDetailPingTitle.
  ///
  /// In en, this message translates to:
  /// **'How the job reports'**
  String get jobDetailPingTitle;

  /// No description provided for @jobDetailRotate.
  ///
  /// In en, this message translates to:
  /// **'New ping URL'**
  String get jobDetailRotate;

  /// No description provided for @jobDetailSimpleCommand.
  ///
  /// In en, this message translates to:
  /// **'Show the one-line version'**
  String get jobDetailSimpleCommand;

  /// No description provided for @jobDetailStartCommand.
  ///
  /// In en, this message translates to:
  /// **'Also report the start'**
  String get jobDetailStartCommand;

  /// No description provided for @jobDetailStartHint.
  ///
  /// In en, this message translates to:
  /// **'Reporting the start makes an overrun visible: a run that began and never reported an end is not the same as a run that never began.'**
  String get jobDetailStartHint;

  /// No description provided for @jobDetailTokenNote.
  ///
  /// In en, this message translates to:
  /// **'The URL is public by construction — it lives in a crontab. What it authorizes is this monitor\'s own status; if it leaks, replace it with “New ping URL”.'**
  String get jobDetailTokenNote;

  /// No description provided for @jobFormCreate.
  ///
  /// In en, this message translates to:
  /// **'Create monitor'**
  String get jobFormCreate;

  /// No description provided for @jobFormCreateTitle.
  ///
  /// In en, this message translates to:
  /// **'New job monitor'**
  String get jobFormCreateTitle;

  /// No description provided for @jobFormCron.
  ///
  /// In en, this message translates to:
  /// **'Cron expression'**
  String get jobFormCron;

  /// No description provided for @jobFormCronHint.
  ///
  /// In en, this message translates to:
  /// **'Five fields (minute hour day month weekday) or a macro such as @daily. The same line as the crontab that runs the job.'**
  String get jobFormCronHint;

  /// No description provided for @jobFormDescription.
  ///
  /// In en, this message translates to:
  /// **'Description'**
  String get jobFormDescription;

  /// No description provided for @jobFormDescriptionHint.
  ///
  /// In en, this message translates to:
  /// **'What the job does, shown next to an alert about it.'**
  String get jobFormDescriptionHint;

  /// No description provided for @jobFormEditTitle.
  ///
  /// In en, this message translates to:
  /// **'Edit monitor'**
  String get jobFormEditTitle;

  /// No description provided for @jobFormEnabled.
  ///
  /// In en, this message translates to:
  /// **'Expect this job to report'**
  String get jobFormEnabled;

  /// No description provided for @jobFormEnabledHint.
  ///
  /// In en, this message translates to:
  /// **'Turning this off stops the missed-run checks; the ping URL keeps working.'**
  String get jobFormEnabledHint;

  /// No description provided for @jobFormGrace.
  ///
  /// In en, this message translates to:
  /// **'Grace period'**
  String get jobFormGrace;

  /// No description provided for @jobFormGraceHint.
  ///
  /// In en, this message translates to:
  /// **'How long after the expected time a report may still arrive before the run counts as missed.'**
  String get jobFormGraceHint;

  /// No description provided for @jobFormInterval.
  ///
  /// In en, this message translates to:
  /// **'Report at least every'**
  String get jobFormInterval;

  /// No description provided for @jobFormIntervalHint.
  ///
  /// In en, this message translates to:
  /// **'60 seconds to 90 days. Measured from the last report, not from a fixed grid.'**
  String get jobFormIntervalHint;

  /// No description provided for @jobFormKind.
  ///
  /// In en, this message translates to:
  /// **'Schedule type'**
  String get jobFormKind;

  /// No description provided for @jobFormName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get jobFormName;

  /// No description provided for @jobFormSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get jobFormSave;

  /// No description provided for @jobFormTags.
  ///
  /// In en, this message translates to:
  /// **'Tags'**
  String get jobFormTags;

  /// No description provided for @jobFormTagsHint.
  ///
  /// In en, this message translates to:
  /// **'Comma separated; they group the monitors in the list.'**
  String get jobFormTagsHint;

  /// No description provided for @jobFormTimeZone.
  ///
  /// In en, this message translates to:
  /// **'Time zone'**
  String get jobFormTimeZone;

  /// No description provided for @jobFormTimeZoneHint.
  ///
  /// In en, this message translates to:
  /// **'The zone the expression is read in, so a nightly job keeps its local hour across a daylight-saving change.'**
  String get jobFormTimeZoneHint;

  /// No description provided for @jobKindCron.
  ///
  /// In en, this message translates to:
  /// **'Cron schedule'**
  String get jobKindCron;

  /// No description provided for @jobKindHintCron.
  ///
  /// In en, this message translates to:
  /// **'The crontab expression that starts the job; openlog expects a report at each occurrence.'**
  String get jobKindHintCron;

  /// No description provided for @jobKindHintInterval.
  ///
  /// In en, this message translates to:
  /// **'The job reports at least this often, whenever it runs — what a daemon\'s heartbeat is.'**
  String get jobKindHintInterval;

  /// No description provided for @jobKindInterval.
  ///
  /// In en, this message translates to:
  /// **'Heartbeat'**
  String get jobKindInterval;

  /// No description provided for @jobNew.
  ///
  /// In en, this message translates to:
  /// **'New monitor'**
  String get jobNew;

  /// No description provided for @jobRotateBody.
  ///
  /// In en, this message translates to:
  /// **'The old address stops working at once. Put the new one into the crontab, or the runs count as missed.'**
  String get jobRotateBody;

  /// No description provided for @jobRotateTitle.
  ///
  /// In en, this message translates to:
  /// **'Replace the ping URL?'**
  String get jobRotateTitle;

  /// No description provided for @vulnSeverityCritical.
  ///
  /// In en, this message translates to:
  /// **'Critical'**
  String get vulnSeverityCritical;

  /// No description provided for @vulnSeverityHigh.
  ///
  /// In en, this message translates to:
  /// **'High'**
  String get vulnSeverityHigh;

  /// No description provided for @vulnSeverityMedium.
  ///
  /// In en, this message translates to:
  /// **'Medium'**
  String get vulnSeverityMedium;

  /// No description provided for @vulnSeverityLow.
  ///
  /// In en, this message translates to:
  /// **'Low'**
  String get vulnSeverityLow;

  /// No description provided for @vulnSeverityNone.
  ///
  /// In en, this message translates to:
  /// **'Unrated'**
  String get vulnSeverityNone;

  /// No description provided for @vulnFilterAll.
  ///
  /// In en, this message translates to:
  /// **'All ({count})'**
  String vulnFilterAll(int count);

  /// No description provided for @vulnNoFindings.
  ///
  /// In en, this message translates to:
  /// **'No open findings of this advisory.'**
  String get vulnNoFindings;

  /// No description provided for @vulnNoFix.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} host runs a version the advisory has no fix for yet; upgrading will not resolve it.} other{{count} hosts run a version the advisory has no fix for yet; upgrading will not resolve it.}}'**
  String vulnNoFix(int count);

  /// No description provided for @vulnHostEmpty.
  ///
  /// In en, this message translates to:
  /// **'No vulnerable package on this host.'**
  String get vulnHostEmpty;

  /// No description provided for @vulnHostEmptyHint.
  ///
  /// In en, this message translates to:
  /// **'Every package of its latest inventory snapshot was compared with the advisories of its release.'**
  String get vulnHostEmptyHint;

  /// No description provided for @hostTabMetrics.
  ///
  /// In en, this message translates to:
  /// **'Metrics'**
  String get hostTabMetrics;

  /// No description provided for @hostTabInventory.
  ///
  /// In en, this message translates to:
  /// **'Inventory'**
  String get hostTabInventory;

  /// No description provided for @hostTabVulns.
  ///
  /// In en, this message translates to:
  /// **'Vulnerabilities'**
  String get hostTabVulns;

  /// No description provided for @hostChartCpu.
  ///
  /// In en, this message translates to:
  /// **'CPU utilization by mode'**
  String get hostChartCpu;

  /// No description provided for @hostChartLoad.
  ///
  /// In en, this message translates to:
  /// **'Load average'**
  String get hostChartLoad;

  /// No description provided for @hostChartMemory.
  ///
  /// In en, this message translates to:
  /// **'Memory usage by state'**
  String get hostChartMemory;

  /// No description provided for @hostChartFilesystem.
  ///
  /// In en, this message translates to:
  /// **'Filesystem utilization by mountpoint'**
  String get hostChartFilesystem;

  /// No description provided for @hostChartDisk.
  ///
  /// In en, this message translates to:
  /// **'Disk I/O'**
  String get hostChartDisk;

  /// No description provided for @hostChartNetwork.
  ///
  /// In en, this message translates to:
  /// **'Network I/O'**
  String get hostChartNetwork;

  /// No description provided for @hostChartBusy.
  ///
  /// In en, this message translates to:
  /// **'Busy'**
  String get hostChartBusy;

  /// No description provided for @hostInvNoSnapshot.
  ///
  /// In en, this message translates to:
  /// **'This host has not sent a complete inventory snapshot yet.'**
  String get hostInvNoSnapshot;

  /// No description provided for @hostInvEmpty.
  ///
  /// In en, this message translates to:
  /// **'No inventory items.'**
  String get hostInvEmpty;

  /// No description provided for @hostInvAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get hostInvAll;

  /// No description provided for @hostInvSearch.
  ///
  /// In en, this message translates to:
  /// **'Filter by key or value…'**
  String get hostInvSearch;

  /// No description provided for @hostInvCount.
  ///
  /// In en, this message translates to:
  /// **'{shown} of {total}'**
  String hostInvCount(int shown, int total);

  /// No description provided for @hostInvNoMatch.
  ///
  /// In en, this message translates to:
  /// **'No items match the filter.'**
  String get hostInvNoMatch;

  /// No description provided for @costHostTitle.
  ///
  /// In en, this message translates to:
  /// **'Cost'**
  String get costHostTitle;

  /// No description provided for @costHostPerHour.
  ///
  /// In en, this message translates to:
  /// **'{value} per hour'**
  String costHostPerHour(String value);

  /// No description provided for @costHostIdleShare.
  ///
  /// In en, this message translates to:
  /// **'{percent}% idle'**
  String costHostIdleShare(int percent);

  /// No description provided for @costHostNotPriced.
  ///
  /// In en, this message translates to:
  /// **'openlog could not price this host: it reported no cloud instance type and no CPU or memory capacity.'**
  String get costHostNotPriced;

  /// No description provided for @costHostFallback.
  ///
  /// In en, this message translates to:
  /// **'Estimated from vCPU and memory'**
  String get costHostFallback;

  /// No description provided for @costHostOversubscribed.
  ///
  /// In en, this message translates to:
  /// **'Its containers added up to more than the host used, so their shares were scaled down.'**
  String get costHostOversubscribed;

  /// No description provided for @costHostServices.
  ///
  /// In en, this message translates to:
  /// **'Services on this host'**
  String get costHostServices;

  /// No description provided for @costHostContainers.
  ///
  /// In en, this message translates to:
  /// **'Containers on this host'**
  String get costHostContainers;

  /// No description provided for @costHostShare.
  ///
  /// In en, this message translates to:
  /// **'{percent}% of the host'**
  String costHostShare(int percent);

  /// No description provided for @workloadReplicas.
  ///
  /// In en, this message translates to:
  /// **'Ready / desired'**
  String get workloadReplicas;

  /// No description provided for @workloadAvailable.
  ///
  /// In en, this message translates to:
  /// **'Available'**
  String get workloadAvailable;

  /// No description provided for @workloadUpdated.
  ///
  /// In en, this message translates to:
  /// **'Up to date'**
  String get workloadUpdated;

  /// No description provided for @workloadSucceeded.
  ///
  /// In en, this message translates to:
  /// **'Succeeded'**
  String get workloadSucceeded;

  /// No description provided for @workloadFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get workloadFailed;

  /// No description provided for @workloadHpa.
  ///
  /// In en, this message translates to:
  /// **'Autoscaler'**
  String get workloadHpa;

  /// No description provided for @workloadHpaValue.
  ///
  /// In en, this message translates to:
  /// **'{name}: {current} → {desired} (min {min}, max {max})'**
  String workloadHpaValue(
    String name,
    String current,
    String desired,
    String min,
    String max,
  );

  /// No description provided for @workloadPods.
  ///
  /// In en, this message translates to:
  /// **'Pods'**
  String get workloadPods;

  /// No description provided for @workloadPodsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No pods of this workload in this time range.'**
  String get workloadPodsEmpty;

  /// No description provided for @workloadAllPods.
  ///
  /// In en, this message translates to:
  /// **'Open in pod list'**
  String get workloadAllPods;

  /// No description provided for @workloadEvents.
  ///
  /// In en, this message translates to:
  /// **'Events'**
  String get workloadEvents;

  /// No description provided for @workloadEventsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No events of this workload in this time range.'**
  String get workloadEventsEmpty;

  /// No description provided for @containerServicesTitle.
  ///
  /// In en, this message translates to:
  /// **'APM services'**
  String get containerServicesTitle;

  /// No description provided for @containerServicesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No APM service reported from this container in this range.'**
  String get containerServicesEmpty;

  /// No description provided for @ruleTypeMetricThreshold.
  ///
  /// In en, this message translates to:
  /// **'Metric threshold'**
  String get ruleTypeMetricThreshold;

  /// No description provided for @ruleTypeLogMatch.
  ///
  /// In en, this message translates to:
  /// **'Log match count'**
  String get ruleTypeLogMatch;

  /// No description provided for @ruleTypeNoData.
  ///
  /// In en, this message translates to:
  /// **'No data'**
  String get ruleTypeNoData;

  /// No description provided for @ruleTypeDiscovery.
  ///
  /// In en, this message translates to:
  /// **'Discovery event'**
  String get ruleTypeDiscovery;

  /// No description provided for @ruleTypeApm.
  ///
  /// In en, this message translates to:
  /// **'APM'**
  String get ruleTypeApm;

  /// No description provided for @ruleTypeApmNoData.
  ///
  /// In en, this message translates to:
  /// **'APM service silent'**
  String get ruleTypeApmNoData;

  /// No description provided for @ruleTypeApmError.
  ///
  /// In en, this message translates to:
  /// **'APM error group'**
  String get ruleTypeApmError;

  /// No description provided for @ruleTypeOql.
  ///
  /// In en, this message translates to:
  /// **'OQL query'**
  String get ruleTypeOql;

  /// No description provided for @ruleTypeSloBurn.
  ///
  /// In en, this message translates to:
  /// **'SLO burn rate'**
  String get ruleTypeSloBurn;

  /// No description provided for @ruleTypeAnomaly.
  ///
  /// In en, this message translates to:
  /// **'Baseline (anomaly)'**
  String get ruleTypeAnomaly;

  /// No description provided for @ruleLastEvaluated.
  ///
  /// In en, this message translates to:
  /// **'Last evaluated'**
  String get ruleLastEvaluated;

  /// No description provided for @ruleNotEvaluated.
  ///
  /// In en, this message translates to:
  /// **'not yet'**
  String get ruleNotEvaluated;

  /// No description provided for @ruleNextEvaluation.
  ///
  /// In en, this message translates to:
  /// **'Next evaluation'**
  String get ruleNextEvaluation;

  /// No description provided for @ruleConditionTitle.
  ///
  /// In en, this message translates to:
  /// **'Condition'**
  String get ruleConditionTitle;

  /// No description provided for @ruleSeriesTitle.
  ///
  /// In en, this message translates to:
  /// **'Series'**
  String get ruleSeriesTitle;

  /// No description provided for @ruleSeriesEmpty.
  ///
  /// In en, this message translates to:
  /// **'It is not watching any series yet.'**
  String get ruleSeriesEmpty;

  /// No description provided for @ruleChannels.
  ///
  /// In en, this message translates to:
  /// **'Channels'**
  String get ruleChannels;

  /// No description provided for @ruleLabels.
  ///
  /// In en, this message translates to:
  /// **'Labels'**
  String get ruleLabels;

  /// No description provided for @ruleRunbook.
  ///
  /// In en, this message translates to:
  /// **'Runbook'**
  String get ruleRunbook;

  /// No description provided for @ruleHistoryTitle.
  ///
  /// In en, this message translates to:
  /// **'Evaluation history'**
  String get ruleHistoryTitle;

  /// No description provided for @ruleHistoryHours.
  ///
  /// In en, this message translates to:
  /// **'{hours} h'**
  String ruleHistoryHours(int hours);

  /// No description provided for @ruleHistoryEmpty.
  ///
  /// In en, this message translates to:
  /// **'No evaluations recorded in this range yet.'**
  String get ruleHistoryEmpty;

  /// No description provided for @ruleHistorySummary.
  ///
  /// In en, this message translates to:
  /// **'{count} evaluations, {errors} errors; the last one took {ms} ms.'**
  String ruleHistorySummary(int count, int errors, int ms);

  /// No description provided for @ruleHistoryTruncated.
  ///
  /// In en, this message translates to:
  /// **'Only part of the series is shown.'**
  String get ruleHistoryTruncated;

  /// No description provided for @muteDayMon.
  ///
  /// In en, this message translates to:
  /// **'Mon'**
  String get muteDayMon;

  /// No description provided for @muteDayTue.
  ///
  /// In en, this message translates to:
  /// **'Tue'**
  String get muteDayTue;

  /// No description provided for @muteDayWed.
  ///
  /// In en, this message translates to:
  /// **'Wed'**
  String get muteDayWed;

  /// No description provided for @muteDayThu.
  ///
  /// In en, this message translates to:
  /// **'Thu'**
  String get muteDayThu;

  /// No description provided for @muteDayFri.
  ///
  /// In en, this message translates to:
  /// **'Fri'**
  String get muteDayFri;

  /// No description provided for @muteDaySat.
  ///
  /// In en, this message translates to:
  /// **'Sat'**
  String get muteDaySat;

  /// No description provided for @muteDaySun.
  ///
  /// In en, this message translates to:
  /// **'Sun'**
  String get muteDaySun;

  /// No description provided for @muteOrdinalFirst.
  ///
  /// In en, this message translates to:
  /// **'First'**
  String get muteOrdinalFirst;

  /// No description provided for @muteOrdinalSecond.
  ///
  /// In en, this message translates to:
  /// **'Second'**
  String get muteOrdinalSecond;

  /// No description provided for @muteOrdinalThird.
  ///
  /// In en, this message translates to:
  /// **'Third'**
  String get muteOrdinalThird;

  /// No description provided for @muteOrdinalFourth.
  ///
  /// In en, this message translates to:
  /// **'Fourth'**
  String get muteOrdinalFourth;

  /// No description provided for @muteOrdinalLast.
  ///
  /// In en, this message translates to:
  /// **'Last'**
  String get muteOrdinalLast;

  /// No description provided for @muteOpEq.
  ///
  /// In en, this message translates to:
  /// **'equals'**
  String get muteOpEq;

  /// No description provided for @muteOpNeq.
  ///
  /// In en, this message translates to:
  /// **'not equals'**
  String get muteOpNeq;

  /// No description provided for @muteOpContains.
  ///
  /// In en, this message translates to:
  /// **'contains'**
  String get muteOpContains;

  /// No description provided for @muteSummaryMonthday.
  ///
  /// In en, this message translates to:
  /// **'Monthly on day {days}'**
  String muteSummaryMonthday(String days);

  /// No description provided for @muteSummaryNthDay.
  ///
  /// In en, this message translates to:
  /// **'{ordinal} {day} of the month'**
  String muteSummaryNthDay(String ordinal, String day);

  /// No description provided for @muteSummaryNthWeekday.
  ///
  /// In en, this message translates to:
  /// **'{ordinal} weekday of the month'**
  String muteSummaryNthWeekday(String ordinal);

  /// No description provided for @muteExceptionsSummary.
  ///
  /// In en, this message translates to:
  /// **'Exceptions: {dates} dates, {calendars} calendars'**
  String muteExceptionsSummary(int dates, int calendars);

  /// No description provided for @muteEditTitle.
  ///
  /// In en, this message translates to:
  /// **'Edit mute'**
  String get muteEditTitle;

  /// No description provided for @muteName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get muteName;

  /// No description provided for @muteComment.
  ///
  /// In en, this message translates to:
  /// **'Comment'**
  String get muteComment;

  /// No description provided for @muteRecurringToggle.
  ///
  /// In en, this message translates to:
  /// **'Repeat on selected days'**
  String get muteRecurringToggle;

  /// No description provided for @muteCreate.
  ///
  /// In en, this message translates to:
  /// **'Create mute'**
  String get muteCreate;

  /// No description provided for @muteSave.
  ///
  /// In en, this message translates to:
  /// **'Save mute'**
  String get muteSave;

  /// No description provided for @muteCreatedBy.
  ///
  /// In en, this message translates to:
  /// **'Created by {email}'**
  String muteCreatedBy(String email);

  /// No description provided for @muteStarts.
  ///
  /// In en, this message translates to:
  /// **'Starts'**
  String get muteStarts;

  /// No description provided for @muteEnds.
  ///
  /// In en, this message translates to:
  /// **'Ends'**
  String get muteEnds;

  /// No description provided for @muteWeekly.
  ///
  /// In en, this message translates to:
  /// **'Weekly'**
  String get muteWeekly;

  /// No description provided for @muteMonthly.
  ///
  /// In en, this message translates to:
  /// **'Monthly'**
  String get muteMonthly;

  /// No description provided for @muteTimezone.
  ///
  /// In en, this message translates to:
  /// **'Time zone'**
  String get muteTimezone;

  /// No description provided for @muteStartTime.
  ///
  /// In en, this message translates to:
  /// **'From (local time)'**
  String get muteStartTime;

  /// No description provided for @muteEndTime.
  ///
  /// In en, this message translates to:
  /// **'To (local time)'**
  String get muteEndTime;

  /// No description provided for @muteEndTimeHint.
  ///
  /// In en, this message translates to:
  /// **'Earlier than the start = next day.'**
  String get muteEndTimeHint;

  /// No description provided for @muteModeMonthday.
  ///
  /// In en, this message translates to:
  /// **'Day of the month'**
  String get muteModeMonthday;

  /// No description provided for @muteModeWeekday.
  ///
  /// In en, this message translates to:
  /// **'Weekday of the month'**
  String get muteModeWeekday;

  /// No description provided for @muteCustomRule.
  ///
  /// In en, this message translates to:
  /// **'Custom rule'**
  String get muteCustomRule;

  /// No description provided for @muteMonthDays.
  ///
  /// In en, this message translates to:
  /// **'Days of the month'**
  String get muteMonthDays;

  /// No description provided for @muteMonthDaysHint.
  ///
  /// In en, this message translates to:
  /// **'Comma-separated, 1–31; -1 is the last day.'**
  String get muteMonthDaysHint;

  /// No description provided for @muteMonthDaysInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter days between 1 and 31 or -1 … -31.'**
  String get muteMonthDaysInvalid;

  /// No description provided for @muteAnyWeekday.
  ///
  /// In en, this message translates to:
  /// **'Weekday (Mon–Fri)'**
  String get muteAnyWeekday;

  /// No description provided for @muteExceptions.
  ///
  /// In en, this message translates to:
  /// **'Exceptions'**
  String get muteExceptions;

  /// No description provided for @muteExceptionsHint.
  ///
  /// In en, this message translates to:
  /// **'No occurrence starts on these local dates or on the dates of the selected holiday calendars.'**
  String get muteExceptionsHint;

  /// No description provided for @muteAddException.
  ///
  /// In en, this message translates to:
  /// **'Add date'**
  String get muteAddException;

  /// No description provided for @muteUpcoming.
  ///
  /// In en, this message translates to:
  /// **'Next occurrences'**
  String get muteUpcoming;

  /// No description provided for @muteUpcomingInvalid.
  ///
  /// In en, this message translates to:
  /// **'Complete the schedule to see its next occurrences.'**
  String get muteUpcomingInvalid;

  /// No description provided for @muteUpcomingNone.
  ///
  /// In en, this message translates to:
  /// **'No further occurrences.'**
  String get muteUpcomingNone;

  /// No description provided for @muteRules.
  ///
  /// In en, this message translates to:
  /// **'Rules'**
  String get muteRules;

  /// No description provided for @muteRulesHint.
  ///
  /// In en, this message translates to:
  /// **'None selected = all rules.'**
  String get muteRulesHint;

  /// No description provided for @muteMatchers.
  ///
  /// In en, this message translates to:
  /// **'Label matchers'**
  String get muteMatchers;

  /// No description provided for @muteAddMatcher.
  ///
  /// In en, this message translates to:
  /// **'Add matcher'**
  String get muteAddMatcher;

  /// No description provided for @muteRemoveMatcher.
  ///
  /// In en, this message translates to:
  /// **'Remove matcher'**
  String get muteRemoveMatcher;

  /// No description provided for @mutesEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get mutesEdit;

  /// No description provided for @mutesDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get mutesDelete;

  /// No description provided for @mutesDetailed.
  ///
  /// In en, this message translates to:
  /// **'New mute, with every option'**
  String get mutesDetailed;

  /// No description provided for @mutesStatusScheduled.
  ///
  /// In en, this message translates to:
  /// **'scheduled'**
  String get mutesStatusScheduled;

  /// No description provided for @mutesStatusEnded.
  ///
  /// In en, this message translates to:
  /// **'ended'**
  String get mutesStatusEnded;

  /// No description provided for @serverTitle.
  ///
  /// In en, this message translates to:
  /// **'Connect to openlog'**
  String get serverTitle;

  /// No description provided for @serverDescription.
  ///
  /// In en, this message translates to:
  /// **'openlog runs on your own server. The address below is the hosted one — replace it with yours if you run your own.'**
  String get serverDescription;

  /// No description provided for @serverAddressLabel.
  ///
  /// In en, this message translates to:
  /// **'Server address'**
  String get serverAddressLabel;

  /// No description provided for @serverContinue.
  ///
  /// In en, this message translates to:
  /// **'Continue'**
  String get serverContinue;

  /// No description provided for @serverChecking.
  ///
  /// In en, this message translates to:
  /// **'Checking…'**
  String get serverChecking;

  /// No description provided for @serverInvalidAddress.
  ///
  /// In en, this message translates to:
  /// **'That does not look like an address.'**
  String get serverInvalidAddress;

  /// No description provided for @serverUnreachable.
  ///
  /// In en, this message translates to:
  /// **'Cannot reach {address}. Check the address and your connection.'**
  String serverUnreachable(String address);

  /// No description provided for @serverNotOpenlog.
  ///
  /// In en, this message translates to:
  /// **'That address answered, but not like an openlog server.'**
  String get serverNotOpenlog;

  /// No description provided for @serverChange.
  ///
  /// In en, this message translates to:
  /// **'Change server'**
  String get serverChange;

  /// No description provided for @signInTitle.
  ///
  /// In en, this message translates to:
  /// **'Sign in to openlog'**
  String get signInTitle;

  /// No description provided for @signInDescription.
  ///
  /// In en, this message translates to:
  /// **'Use the e-mail address and password of your openlog account.'**
  String get signInDescription;

  /// No description provided for @emailLabel.
  ///
  /// In en, this message translates to:
  /// **'E-mail'**
  String get emailLabel;

  /// No description provided for @emailHint.
  ///
  /// In en, this message translates to:
  /// **'you@example.com'**
  String get emailHint;

  /// No description provided for @passwordLabel.
  ///
  /// In en, this message translates to:
  /// **'Password'**
  String get passwordLabel;

  /// No description provided for @signInSubmit.
  ///
  /// In en, this message translates to:
  /// **'Sign in'**
  String get signInSubmit;

  /// No description provided for @signInChecking.
  ///
  /// In en, this message translates to:
  /// **'Signing in…'**
  String get signInChecking;

  /// No description provided for @signInInvalid.
  ///
  /// In en, this message translates to:
  /// **'Wrong e-mail address or password.'**
  String get signInInvalid;

  /// No description provided for @signInCode.
  ///
  /// In en, this message translates to:
  /// **'Code'**
  String get signInCode;

  /// No description provided for @signInCodeHint.
  ///
  /// In en, this message translates to:
  /// **'Six digits, or one of your recovery codes.'**
  String get signInCodeHint;

  /// No description provided for @signInCodeDescription.
  ///
  /// In en, this message translates to:
  /// **'The password is right. Enter the code of your authenticator app.'**
  String get signInCodeDescription;

  /// No description provided for @signInCodeBack.
  ///
  /// In en, this message translates to:
  /// **'Back'**
  String get signInCodeBack;

  /// No description provided for @signInCodeWrong.
  ///
  /// In en, this message translates to:
  /// **'Wrong code. Each code works once: wait for the next one and try again.'**
  String get signInCodeWrong;

  /// No description provided for @signInCodeExpired.
  ///
  /// In en, this message translates to:
  /// **'This sign-in took too long or had too many wrong codes. Enter your password again.'**
  String get signInCodeExpired;

  /// No description provided for @twoFactorTitle.
  ///
  /// In en, this message translates to:
  /// **'Two-factor sign-in'**
  String get twoFactorTitle;

  /// No description provided for @twoFactorOn.
  ///
  /// In en, this message translates to:
  /// **'Two-factor sign-in on'**
  String get twoFactorOn;

  /// No description provided for @twoFactorOff.
  ///
  /// In en, this message translates to:
  /// **'Two-factor sign-in off'**
  String get twoFactorOff;

  /// No description provided for @twoFactorStateOn.
  ///
  /// In en, this message translates to:
  /// **'On'**
  String get twoFactorStateOn;

  /// No description provided for @twoFactorStateOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get twoFactorStateOff;

  /// No description provided for @twoFactorRequired.
  ///
  /// In en, this message translates to:
  /// **'Two-factor sign-in required'**
  String get twoFactorRequired;

  /// No description provided for @twoFactorRetry.
  ///
  /// In en, this message translates to:
  /// **'I have set it up'**
  String get twoFactorRetry;

  /// No description provided for @twoFactorDescription.
  ///
  /// In en, this message translates to:
  /// **'After the password, openlog asks for a code of an authenticator app on your phone. A guessed or leaked password is then not enough to sign in.'**
  String get twoFactorDescription;

  /// No description provided for @twoFactorSetUp.
  ///
  /// In en, this message translates to:
  /// **'Set up two-factor sign-in'**
  String get twoFactorSetUp;

  /// No description provided for @twoFactorUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Not available for this account. It needs a password (with single sign-on, the identity provider asks for the second factor) and OPENLOG_SECRETS_KEY on the server.'**
  String get twoFactorUnavailable;

  /// No description provided for @twoFactorScan.
  ///
  /// In en, this message translates to:
  /// **'Scan this code with your authenticator app, then enter the six digits it shows.'**
  String get twoFactorScan;

  /// No description provided for @twoFactorQrLabel.
  ///
  /// In en, this message translates to:
  /// **'QR code for the authenticator app'**
  String get twoFactorQrLabel;

  /// No description provided for @twoFactorManual.
  ///
  /// In en, this message translates to:
  /// **'Or type this key into the app:'**
  String get twoFactorManual;

  /// No description provided for @twoFactorOpenApp.
  ///
  /// In en, this message translates to:
  /// **'Open an authenticator app on this phone'**
  String get twoFactorOpenApp;

  /// No description provided for @twoFactorNoApp.
  ///
  /// In en, this message translates to:
  /// **'No app on this phone takes the key. Type it into your authenticator app.'**
  String get twoFactorNoApp;

  /// No description provided for @twoFactorTurnOffBody.
  ///
  /// In en, this message translates to:
  /// **'A password alone signs you in after that.'**
  String get twoFactorTurnOffBody;

  /// No description provided for @twoFactorNewCodesBody.
  ///
  /// In en, this message translates to:
  /// **'The codes you have now stop working.'**
  String get twoFactorNewCodesBody;

  /// No description provided for @twoFactorResetTitle.
  ///
  /// In en, this message translates to:
  /// **'Remove the second factor?'**
  String get twoFactorResetTitle;

  /// No description provided for @twoFactorResetBody.
  ///
  /// In en, this message translates to:
  /// **'{email} signs in with the password alone until they set it up again.'**
  String twoFactorResetBody(String email);

  /// No description provided for @twoFactorCodesLeave.
  ///
  /// In en, this message translates to:
  /// **'These codes are shown only now. Close only when you have saved them.'**
  String get twoFactorCodesLeave;

  /// No description provided for @twoFactorCode.
  ///
  /// In en, this message translates to:
  /// **'Code from the app'**
  String get twoFactorCode;

  /// No description provided for @twoFactorTurnOn.
  ///
  /// In en, this message translates to:
  /// **'Turn on'**
  String get twoFactorTurnOn;

  /// No description provided for @twoFactorTurnOff.
  ///
  /// In en, this message translates to:
  /// **'Turn off'**
  String get twoFactorTurnOff;

  /// No description provided for @twoFactorNewCodes.
  ///
  /// In en, this message translates to:
  /// **'New recovery codes'**
  String get twoFactorNewCodes;

  /// No description provided for @twoFactorCodesLeft.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} recovery code left} other{{count} recovery codes left}}'**
  String twoFactorCodesLeft(int count);

  /// No description provided for @twoFactorRecoveryTitle.
  ///
  /// In en, this message translates to:
  /// **'Your recovery codes'**
  String get twoFactorRecoveryTitle;

  /// No description provided for @twoFactorRecoveryNote.
  ///
  /// In en, this message translates to:
  /// **'Each signs you in once if you lose your phone. They are shown only now: keep them somewhere safe, but not on that phone.'**
  String get twoFactorRecoveryNote;

  /// No description provided for @twoFactorSaved.
  ///
  /// In en, this message translates to:
  /// **'I have saved them'**
  String get twoFactorSaved;

  /// No description provided for @twoFactorReset.
  ///
  /// In en, this message translates to:
  /// **'Reset'**
  String get twoFactorReset;

  /// No description provided for @twoFactorGate.
  ///
  /// In en, this message translates to:
  /// **'{org} requires two-factor sign-in. Set it up here, or in a browser at {url} under Settings → Security, then come back.'**
  String twoFactorGate(String org, String url);

  /// No description provided for @signInRateLimited.
  ///
  /// In en, this message translates to:
  /// **'Too many failed attempts. Wait a few minutes and try again.'**
  String get signInRateLimited;

  /// No description provided for @signInRequired.
  ///
  /// In en, this message translates to:
  /// **'E-mail address and password are required.'**
  String get signInRequired;

  /// No description provided for @signInStaticMode.
  ///
  /// In en, this message translates to:
  /// **'This server runs with OPENLOG_AUTH_MODE=static and has no user accounts.'**
  String get signInStaticMode;

  /// No description provided for @deviceNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Device name'**
  String get deviceNameLabel;

  /// No description provided for @deviceNameHelp.
  ///
  /// In en, this message translates to:
  /// **'Shown in your session list, so you can tell this device from your others and sign it out.'**
  String get deviceNameHelp;

  /// No description provided for @deviceNameRequired.
  ///
  /// In en, this message translates to:
  /// **'A device name is required.'**
  String get deviceNameRequired;

  /// No description provided for @signUpPrompt.
  ///
  /// In en, this message translates to:
  /// **'No account?'**
  String get signUpPrompt;

  /// No description provided for @signUpLink.
  ///
  /// In en, this message translates to:
  /// **'Create an account'**
  String get signUpLink;

  /// No description provided for @signUpTitle.
  ///
  /// In en, this message translates to:
  /// **'Create your openlog account'**
  String get signUpTitle;

  /// No description provided for @signUpDescription.
  ///
  /// In en, this message translates to:
  /// **'Start a new organization. You become its owner and can invite your team.'**
  String get signUpDescription;

  /// No description provided for @nameLabel.
  ///
  /// In en, this message translates to:
  /// **'Your name'**
  String get nameLabel;

  /// No description provided for @orgLabel.
  ///
  /// In en, this message translates to:
  /// **'Organization name'**
  String get orgLabel;

  /// No description provided for @orgHint.
  ///
  /// In en, this message translates to:
  /// **'e.g. Acme Inc.'**
  String get orgHint;

  /// No description provided for @passwordHintMin.
  ///
  /// In en, this message translates to:
  /// **'At least {min} characters, and not your e-mail address.'**
  String passwordHintMin(int min);

  /// No description provided for @signUpSubmit.
  ///
  /// In en, this message translates to:
  /// **'Create account'**
  String get signUpSubmit;

  /// No description provided for @signUpSubmitting.
  ///
  /// In en, this message translates to:
  /// **'Creating the account…'**
  String get signUpSubmitting;

  /// No description provided for @signUpRequired.
  ///
  /// In en, this message translates to:
  /// **'Organization name, e-mail address and password are required.'**
  String get signUpRequired;

  /// No description provided for @signUpDisabled.
  ///
  /// In en, this message translates to:
  /// **'Sign-up is closed on this server. Ask an administrator of your organization for an invitation.'**
  String get signUpDisabled;

  /// No description provided for @signUpEmailTaken.
  ///
  /// In en, this message translates to:
  /// **'An account with this e-mail address already exists. Sign in instead.'**
  String get signUpEmailTaken;

  /// No description provided for @signUpRateLimited.
  ///
  /// In en, this message translates to:
  /// **'Too many sign-up attempts. Try again later.'**
  String get signUpRateLimited;

  /// No description provided for @signUpOnWeb.
  ///
  /// In en, this message translates to:
  /// **'This server asks for a CAPTCHA when signing up, which this app cannot show. Create the account at {address} in a browser, then sign in here.'**
  String signUpOnWeb(String address);

  /// No description provided for @signUpVerificationNote.
  ///
  /// In en, this message translates to:
  /// **'We will e-mail you a link to confirm your address.'**
  String get signUpVerificationNote;

  /// No description provided for @haveAccount.
  ///
  /// In en, this message translates to:
  /// **'Already have an account?'**
  String get haveAccount;

  /// No description provided for @toSignIn.
  ///
  /// In en, this message translates to:
  /// **'Sign in'**
  String get toSignIn;

  /// No description provided for @homeSignedInAs.
  ///
  /// In en, this message translates to:
  /// **'Signed in as {email}'**
  String homeSignedInAs(String email);

  /// No description provided for @homeOrganization.
  ///
  /// In en, this message translates to:
  /// **'Organization'**
  String get homeOrganization;

  /// No description provided for @homeRole.
  ///
  /// In en, this message translates to:
  /// **'Role'**
  String get homeRole;

  /// No description provided for @homeSignOut.
  ///
  /// In en, this message translates to:
  /// **'Sign out'**
  String get homeSignOut;

  /// No description provided for @homeNextPhase.
  ///
  /// In en, this message translates to:
  /// **'Alerts, services and logs arrive in the next phase.'**
  String get homeNextPhase;

  /// No description provided for @homeSwitchOrganization.
  ///
  /// In en, this message translates to:
  /// **'Switch organization'**
  String get homeSwitchOrganization;

  /// No description provided for @roleOwner.
  ///
  /// In en, this message translates to:
  /// **'Owner'**
  String get roleOwner;

  /// No description provided for @roleAdmin.
  ///
  /// In en, this message translates to:
  /// **'Admin'**
  String get roleAdmin;

  /// No description provided for @roleMember.
  ///
  /// In en, this message translates to:
  /// **'Member'**
  String get roleMember;

  /// No description provided for @roleViewer.
  ///
  /// In en, this message translates to:
  /// **'Viewer'**
  String get roleViewer;

  /// No description provided for @roleUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown role'**
  String get roleUnknown;

  /// No description provided for @retry.
  ///
  /// In en, this message translates to:
  /// **'Try again'**
  String get retry;

  /// No description provided for @cancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get cancel;

  /// No description provided for @editDiscardBody.
  ///
  /// In en, this message translates to:
  /// **'What you changed here is lost.'**
  String get editDiscardBody;

  /// No description provided for @editDiscardKeep.
  ///
  /// In en, this message translates to:
  /// **'Keep editing'**
  String get editDiscardKeep;

  /// No description provided for @editDiscardLeave.
  ///
  /// In en, this message translates to:
  /// **'Leave'**
  String get editDiscardLeave;

  /// No description provided for @editDiscardTitle.
  ///
  /// In en, this message translates to:
  /// **'Leave without saving?'**
  String get editDiscardTitle;

  /// No description provided for @editPickFromList.
  ///
  /// In en, this message translates to:
  /// **'Pick from a list'**
  String get editPickFromList;

  /// No description provided for @editUnit.
  ///
  /// In en, this message translates to:
  /// **'Unit'**
  String get editUnit;

  /// No description provided for @recordCopyOf.
  ///
  /// In en, this message translates to:
  /// **'{name} (copy)'**
  String recordCopyOf(String name);

  /// No description provided for @recordDuplicate.
  ///
  /// In en, this message translates to:
  /// **'Duplicate'**
  String get recordDuplicate;

  /// No description provided for @recordRetry.
  ///
  /// In en, this message translates to:
  /// **'Try again'**
  String get recordRetry;

  /// No description provided for @errorUnexpected.
  ///
  /// In en, this message translates to:
  /// **'Something went wrong: {detail}'**
  String errorUnexpected(String detail);

  /// No description provided for @alertsTitle.
  ///
  /// In en, this message translates to:
  /// **'Alerts'**
  String get alertsTitle;

  /// No description provided for @alertsEmpty.
  ///
  /// In en, this message translates to:
  /// **'Nothing is firing.'**
  String get alertsEmpty;

  /// No description provided for @alertsEmptyHint.
  ///
  /// In en, this message translates to:
  /// **'Open alerts show up here the moment a rule fires.'**
  String get alertsEmptyHint;

  /// No description provided for @alertsForbidden.
  ///
  /// In en, this message translates to:
  /// **'Your role does not allow reading alerts.'**
  String get alertsForbidden;

  /// No description provided for @alertsAlreadyResolved.
  ///
  /// In en, this message translates to:
  /// **'That alert resolved before it could be acknowledged.'**
  String get alertsAlreadyResolved;

  /// No description provided for @alertsAcknowledge.
  ///
  /// In en, this message translates to:
  /// **'Acknowledge'**
  String get alertsAcknowledge;

  /// No description provided for @alertsAcknowledgedBy.
  ///
  /// In en, this message translates to:
  /// **'Acknowledged by {email}'**
  String alertsAcknowledgedBy(String email);

  /// No description provided for @alertsAcknowledgedUnknown.
  ///
  /// In en, this message translates to:
  /// **'Acknowledged'**
  String get alertsAcknowledgedUnknown;

  /// No description provided for @alertsCounts.
  ///
  /// In en, this message translates to:
  /// **'{open} open, {acknowledged} acknowledged'**
  String alertsCounts(int open, int acknowledged);

  /// No description provided for @alertsResolvedRecently.
  ///
  /// In en, this message translates to:
  /// **'{count} resolved in the last 7 days'**
  String alertsResolvedRecently(int count);

  /// No description provided for @alertsMuted.
  ///
  /// In en, this message translates to:
  /// **'Muted'**
  String get alertsMuted;

  /// No description provided for @alertsFlapping.
  ///
  /// In en, this message translates to:
  /// **'Flapping'**
  String get alertsFlapping;

  /// No description provided for @alertsOpened.
  ///
  /// In en, this message translates to:
  /// **'Opened {when}'**
  String alertsOpened(String when);

  /// No description provided for @severityCritical.
  ///
  /// In en, this message translates to:
  /// **'Critical'**
  String get severityCritical;

  /// No description provided for @severityWarning.
  ///
  /// In en, this message translates to:
  /// **'Warning'**
  String get severityWarning;

  /// No description provided for @severityInfo.
  ///
  /// In en, this message translates to:
  /// **'Info'**
  String get severityInfo;

  /// No description provided for @severityUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown severity'**
  String get severityUnknown;

  /// No description provided for @refresh.
  ///
  /// In en, this message translates to:
  /// **'Refresh'**
  String get refresh;

  /// No description provided for @justNow.
  ///
  /// In en, this message translates to:
  /// **'just now'**
  String get justNow;

  /// No description provided for @minutesAgo.
  ///
  /// In en, this message translates to:
  /// **'{count}m ago'**
  String minutesAgo(int count);

  /// No description provided for @hoursAgo.
  ///
  /// In en, this message translates to:
  /// **'{count}h ago'**
  String hoursAgo(int count);

  /// No description provided for @daysAgo.
  ///
  /// In en, this message translates to:
  /// **'{count}d ago'**
  String daysAgo(int count);

  /// No description provided for @navAlerts.
  ///
  /// In en, this message translates to:
  /// **'Alerts'**
  String get navAlerts;

  /// No description provided for @navLogs.
  ///
  /// In en, this message translates to:
  /// **'Logs'**
  String get navLogs;

  /// No description provided for @servicesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No service has reported in the last hour.'**
  String get servicesEmpty;

  /// No description provided for @servicesSearch.
  ///
  /// In en, this message translates to:
  /// **'Search services'**
  String get servicesSearch;

  /// No description provided for @servicesForbidden.
  ///
  /// In en, this message translates to:
  /// **'Your role does not allow reading services.'**
  String get servicesForbidden;

  /// No description provided for @svcThroughput.
  ///
  /// In en, this message translates to:
  /// **'rpm'**
  String get svcThroughput;

  /// No description provided for @svcErrorRate.
  ///
  /// In en, this message translates to:
  /// **'errors'**
  String get svcErrorRate;

  /// No description provided for @svcP95.
  ///
  /// In en, this message translates to:
  /// **'p95'**
  String get svcP95;

  /// No description provided for @svcApdex.
  ///
  /// In en, this message translates to:
  /// **'Apdex'**
  String get svcApdex;

  /// No description provided for @svcNoData.
  ///
  /// In en, this message translates to:
  /// **'—'**
  String get svcNoData;

  /// No description provided for @logsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No log records match.'**
  String get logsEmpty;

  /// No description provided for @logsSearch.
  ///
  /// In en, this message translates to:
  /// **'Search in the message'**
  String get logsSearch;

  /// No description provided for @logsForbidden.
  ///
  /// In en, this message translates to:
  /// **'Your role does not allow reading logs.'**
  String get logsForbidden;

  /// No description provided for @logsSeverity.
  ///
  /// In en, this message translates to:
  /// **'Severity'**
  String get logsSeverity;

  /// No description provided for @logsSeverityAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get logsSeverityAll;

  /// No description provided for @logsNoService.
  ///
  /// In en, this message translates to:
  /// **'no service'**
  String get logsNoService;

  /// No description provided for @navDashboards.
  ///
  /// In en, this message translates to:
  /// **'Dashboards'**
  String get navDashboards;

  /// No description provided for @dashboardsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No dashboard yet.'**
  String get dashboardsEmpty;

  /// No description provided for @dashboardsSearch.
  ///
  /// In en, this message translates to:
  /// **'Search dashboards'**
  String get dashboardsSearch;

  /// No description provided for @dashboardsForbidden.
  ///
  /// In en, this message translates to:
  /// **'Your role does not allow reading dashboards.'**
  String get dashboardsForbidden;

  /// No description provided for @dashboardWidgets.
  ///
  /// In en, this message translates to:
  /// **'{count} widgets on {pages} pages'**
  String dashboardWidgets(int count, int pages);

  /// No description provided for @dashboardNoQuery.
  ///
  /// In en, this message translates to:
  /// **'Nothing to run'**
  String get dashboardNoQuery;

  /// No description provided for @dashboardWidgetFailed.
  ///
  /// In en, this message translates to:
  /// **'This widget\'s query did not answer.'**
  String get dashboardWidgetFailed;

  /// No description provided for @dashboardLoading.
  ///
  /// In en, this message translates to:
  /// **'Running the queries…'**
  String get dashboardLoading;

  /// No description provided for @navApm.
  ///
  /// In en, this message translates to:
  /// **'APM'**
  String get navApm;

  /// No description provided for @navSettings.
  ///
  /// In en, this message translates to:
  /// **'Settings'**
  String get navSettings;

  /// No description provided for @navMain.
  ///
  /// In en, this message translates to:
  /// **'Main navigation'**
  String get navMain;

  /// No description provided for @settingsAccount.
  ///
  /// In en, this message translates to:
  /// **'Account'**
  String get settingsAccount;

  /// No description provided for @closeMenu.
  ///
  /// In en, this message translates to:
  /// **'Close menu'**
  String get closeMenu;

  /// No description provided for @navHosts.
  ///
  /// In en, this message translates to:
  /// **'Hosts'**
  String get navHosts;

  /// No description provided for @navContainers.
  ///
  /// In en, this message translates to:
  /// **'Containers'**
  String get navContainers;

  /// No description provided for @navKubernetes.
  ///
  /// In en, this message translates to:
  /// **'Kubernetes'**
  String get navKubernetes;

  /// No description provided for @navDatabases.
  ///
  /// In en, this message translates to:
  /// **'Databases'**
  String get navDatabases;

  /// No description provided for @navSlos.
  ///
  /// In en, this message translates to:
  /// **'SLOs'**
  String get navSlos;

  /// No description provided for @navSynthetics.
  ///
  /// In en, this message translates to:
  /// **'Synthetics'**
  String get navSynthetics;

  /// No description provided for @navJobs.
  ///
  /// In en, this message translates to:
  /// **'Job monitoring'**
  String get navJobs;

  /// No description provided for @navVulnerabilities.
  ///
  /// In en, this message translates to:
  /// **'Vulnerabilities'**
  String get navVulnerabilities;

  /// No description provided for @sectionForbidden.
  ///
  /// In en, this message translates to:
  /// **'Your role does not allow reading this section.'**
  String get sectionForbidden;

  /// No description provided for @sectionSearch.
  ///
  /// In en, this message translates to:
  /// **'Search'**
  String get sectionSearch;

  /// No description provided for @hostsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No host is reporting.'**
  String get hostsEmpty;

  /// No description provided for @containersEmpty.
  ///
  /// In en, this message translates to:
  /// **'No container is reporting.'**
  String get containersEmpty;

  /// No description provided for @podsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No pod found.'**
  String get podsEmpty;

  /// No description provided for @databasesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No database sends query statistics yet. Enable query monitoring on the infra agent of the database host (config.yaml) and restart it:\nintegrations.postgresql.query_stats.enabled: true'**
  String get databasesEmpty;

  /// No description provided for @slosEmpty.
  ///
  /// In en, this message translates to:
  /// **'No SLO defined.'**
  String get slosEmpty;

  /// No description provided for @syntheticsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No synthetic check defined.'**
  String get syntheticsEmpty;

  /// No description provided for @jobsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No job monitor defined.'**
  String get jobsEmpty;

  /// No description provided for @vulnerabilitiesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No vulnerability found.'**
  String get vulnerabilitiesEmpty;

  /// No description provided for @statCpu.
  ///
  /// In en, this message translates to:
  /// **'CPU'**
  String get statCpu;

  /// No description provided for @statMemory.
  ///
  /// In en, this message translates to:
  /// **'Memory'**
  String get statMemory;

  /// No description provided for @statDisk.
  ///
  /// In en, this message translates to:
  /// **'Disk'**
  String get statDisk;

  /// No description provided for @statRestarts.
  ///
  /// In en, this message translates to:
  /// **'restarts'**
  String get statRestarts;

  /// No description provided for @statUptime.
  ///
  /// In en, this message translates to:
  /// **'uptime'**
  String get statUptime;

  /// No description provided for @statRuns.
  ///
  /// In en, this message translates to:
  /// **'runs'**
  String get statRuns;

  /// No description provided for @statFailures.
  ///
  /// In en, this message translates to:
  /// **'failures'**
  String get statFailures;

  /// No description provided for @statBudget.
  ///
  /// In en, this message translates to:
  /// **'budget left'**
  String get statBudget;

  /// No description provided for @statObjective.
  ///
  /// In en, this message translates to:
  /// **'objective'**
  String get statObjective;

  /// No description provided for @statScore.
  ///
  /// In en, this message translates to:
  /// **'score'**
  String get statScore;

  /// No description provided for @statHosts.
  ///
  /// In en, this message translates to:
  /// **'hosts'**
  String get statHosts;

  /// No description provided for @statCalls.
  ///
  /// In en, this message translates to:
  /// **'calls'**
  String get statCalls;

  /// No description provided for @stateDisabled.
  ///
  /// In en, this message translates to:
  /// **'Disabled'**
  String get stateDisabled;

  /// No description provided for @stateNotReporting.
  ///
  /// In en, this message translates to:
  /// **'Not reporting'**
  String get stateNotReporting;

  /// No description provided for @stateReady.
  ///
  /// In en, this message translates to:
  /// **'Ready'**
  String get stateReady;

  /// No description provided for @sloMet.
  ///
  /// In en, this message translates to:
  /// **'Met'**
  String get sloMet;

  /// No description provided for @sloBreached.
  ///
  /// In en, this message translates to:
  /// **'Breached'**
  String get sloBreached;

  /// No description provided for @detailGone.
  ///
  /// In en, this message translates to:
  /// **'That is no longer on the server.'**
  String get detailGone;

  /// No description provided for @incidentTimeline.
  ///
  /// In en, this message translates to:
  /// **'Timeline'**
  String get incidentTimeline;

  /// No description provided for @incidentNoEvents.
  ///
  /// In en, this message translates to:
  /// **'Nothing has happened to this incident yet.'**
  String get incidentNoEvents;

  /// No description provided for @incidentDeliveries.
  ///
  /// In en, this message translates to:
  /// **'Notifications'**
  String get incidentDeliveries;

  /// No description provided for @incidentNoDeliveries.
  ///
  /// In en, this message translates to:
  /// **'Nothing was sent for this incident.'**
  String get incidentNoDeliveries;

  /// No description provided for @incidentLabels.
  ///
  /// In en, this message translates to:
  /// **'Labels'**
  String get incidentLabels;

  /// No description provided for @incidentValue.
  ///
  /// In en, this message translates to:
  /// **'Value'**
  String get incidentValue;

  /// No description provided for @incidentThreshold.
  ///
  /// In en, this message translates to:
  /// **'Threshold'**
  String get incidentThreshold;

  /// No description provided for @incidentOpenService.
  ///
  /// In en, this message translates to:
  /// **'Open {name}'**
  String incidentOpenService(String name);

  /// No description provided for @incidentResolve.
  ///
  /// In en, this message translates to:
  /// **'Resolve'**
  String get incidentResolve;

  /// No description provided for @incidentResolveHint.
  ///
  /// In en, this message translates to:
  /// **'A series that is still breaching opens a new incident, so this does not silence anything.'**
  String get incidentResolveHint;

  /// No description provided for @incidentResolvedBy.
  ///
  /// In en, this message translates to:
  /// **'Resolved by {email}'**
  String incidentResolvedBy(String email);

  /// No description provided for @incidentResolved.
  ///
  /// In en, this message translates to:
  /// **'Resolved {when}'**
  String incidentResolved(String when);

  /// No description provided for @incidentNote.
  ///
  /// In en, this message translates to:
  /// **'Add a note'**
  String get incidentNote;

  /// No description provided for @incidentNoteHint.
  ///
  /// In en, this message translates to:
  /// **'What you found'**
  String get incidentNoteHint;

  /// No description provided for @incidentNoteSend.
  ///
  /// In en, this message translates to:
  /// **'Send'**
  String get incidentNoteSend;

  /// No description provided for @incidentEventOpened.
  ///
  /// In en, this message translates to:
  /// **'Opened'**
  String get incidentEventOpened;

  /// No description provided for @incidentEventFlapping.
  ///
  /// In en, this message translates to:
  /// **'Flapping'**
  String get incidentEventFlapping;

  /// No description provided for @incidentEventAcknowledged.
  ///
  /// In en, this message translates to:
  /// **'Acknowledged'**
  String get incidentEventAcknowledged;

  /// No description provided for @incidentEventNote.
  ///
  /// In en, this message translates to:
  /// **'Note'**
  String get incidentEventNote;

  /// No description provided for @incidentEventRenotified.
  ///
  /// In en, this message translates to:
  /// **'Re-notified'**
  String get incidentEventRenotified;

  /// No description provided for @incidentEventResolved.
  ///
  /// In en, this message translates to:
  /// **'Resolved'**
  String get incidentEventResolved;

  /// No description provided for @incidentEventDelivered.
  ///
  /// In en, this message translates to:
  /// **'Notification delivered'**
  String get incidentEventDelivered;

  /// No description provided for @incidentEventFailed.
  ///
  /// In en, this message translates to:
  /// **'Notification failed'**
  String get incidentEventFailed;

  /// No description provided for @incidentEventSuppressed.
  ///
  /// In en, this message translates to:
  /// **'Notification suppressed'**
  String get incidentEventSuppressed;

  /// No description provided for @incidentEventMuted.
  ///
  /// In en, this message translates to:
  /// **'Notification muted'**
  String get incidentEventMuted;

  /// No description provided for @incidentEventUnknown.
  ///
  /// In en, this message translates to:
  /// **'Event this app does not know'**
  String get incidentEventUnknown;

  /// No description provided for @serviceSignals.
  ///
  /// In en, this message translates to:
  /// **'Golden signals'**
  String get serviceSignals;

  /// No description provided for @serviceRequests.
  ///
  /// In en, this message translates to:
  /// **'Requests'**
  String get serviceRequests;

  /// No description provided for @serviceErrors.
  ///
  /// In en, this message translates to:
  /// **'Errors'**
  String get serviceErrors;

  /// No description provided for @serviceLatency.
  ///
  /// In en, this message translates to:
  /// **'Latency'**
  String get serviceLatency;

  /// No description provided for @serviceNoData.
  ///
  /// In en, this message translates to:
  /// **'This service has not reported in the window.'**
  String get serviceNoData;

  /// No description provided for @serviceThroughputChart.
  ///
  /// In en, this message translates to:
  /// **'Requests per minute'**
  String get serviceThroughputChart;

  /// No description provided for @serviceErrorRateChart.
  ///
  /// In en, this message translates to:
  /// **'Error rate'**
  String get serviceErrorRateChart;

  /// No description provided for @deliveryPending.
  ///
  /// In en, this message translates to:
  /// **'Pending'**
  String get deliveryPending;

  /// No description provided for @deliverySending.
  ///
  /// In en, this message translates to:
  /// **'Sending'**
  String get deliverySending;

  /// No description provided for @deliveryDelivered.
  ///
  /// In en, this message translates to:
  /// **'Delivered'**
  String get deliveryDelivered;

  /// No description provided for @deliveryFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get deliveryFailed;

  /// No description provided for @deliverySuppressed.
  ///
  /// In en, this message translates to:
  /// **'Suppressed'**
  String get deliverySuppressed;

  /// No description provided for @deliveryUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown state'**
  String get deliveryUnknown;

  /// No description provided for @deliveryAttempts.
  ///
  /// In en, this message translates to:
  /// **'{count} attempts'**
  String deliveryAttempts(int count);

  /// No description provided for @serviceTabOverview.
  ///
  /// In en, this message translates to:
  /// **'Overview'**
  String get serviceTabOverview;

  /// No description provided for @serviceTabErrors.
  ///
  /// In en, this message translates to:
  /// **'Errors'**
  String get serviceTabErrors;

  /// No description provided for @errorsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No errors with this filter.'**
  String get errorsEmpty;

  /// No description provided for @errorsOccurrences.
  ///
  /// In en, this message translates to:
  /// **'{count} times'**
  String errorsOccurrences(int count);

  /// No description provided for @errorsLastSeen.
  ///
  /// In en, this message translates to:
  /// **'last {when}'**
  String errorsLastSeen(String when);

  /// No description provided for @errorStatusUnresolved.
  ///
  /// In en, this message translates to:
  /// **'Unresolved'**
  String get errorStatusUnresolved;

  /// No description provided for @errorStatusResolved.
  ///
  /// In en, this message translates to:
  /// **'Resolved'**
  String get errorStatusResolved;

  /// No description provided for @errorStatusIgnored.
  ///
  /// In en, this message translates to:
  /// **'Ignored'**
  String get errorStatusIgnored;

  /// No description provided for @errorStatusUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown state'**
  String get errorStatusUnknown;

  /// No description provided for @errorsNoTrace.
  ///
  /// In en, this message translates to:
  /// **'No trace was kept for this error.'**
  String get errorsNoTrace;

  /// No description provided for @errorsTruncated.
  ///
  /// In en, this message translates to:
  /// **'Not every matching group; narrow the filter.'**
  String get errorsTruncated;

  /// No description provided for @traceTitle.
  ///
  /// In en, this message translates to:
  /// **'Trace'**
  String get traceTitle;

  /// No description provided for @traceSpans.
  ///
  /// In en, this message translates to:
  /// **'{count} spans'**
  String traceSpans(int count);

  /// No description provided for @traceEmpty.
  ///
  /// In en, this message translates to:
  /// **'This trace has no spans.'**
  String get traceEmpty;

  /// No description provided for @traceRoot.
  ///
  /// In en, this message translates to:
  /// **'root'**
  String get traceRoot;

  /// No description provided for @navQuery.
  ///
  /// In en, this message translates to:
  /// **'Query'**
  String get navQuery;

  /// No description provided for @queryHint.
  ///
  /// In en, this message translates to:
  /// **'SELECT count(*) FROM logs SINCE 1 hour ago'**
  String get queryHint;

  /// No description provided for @queryRun.
  ///
  /// In en, this message translates to:
  /// **'Run'**
  String get queryRun;

  /// No description provided for @queryEmpty.
  ///
  /// In en, this message translates to:
  /// **'Write a query and press Run.'**
  String get queryEmpty;

  /// No description provided for @queryForbidden.
  ///
  /// In en, this message translates to:
  /// **'Your role does not allow running queries.'**
  String get queryForbidden;

  /// No description provided for @queryRejected.
  ///
  /// In en, this message translates to:
  /// **'The server would not run that: {detail}'**
  String queryRejected(String detail);

  /// No description provided for @queryMeta.
  ///
  /// In en, this message translates to:
  /// **'{rows} rows read in {ms} ms'**
  String queryMeta(int rows, int ms);

  /// No description provided for @queryRecent.
  ///
  /// In en, this message translates to:
  /// **'Recent'**
  String get queryRecent;

  /// No description provided for @queryTruncated.
  ///
  /// In en, this message translates to:
  /// **'The answer was cut short by the server\'s limit.'**
  String get queryTruncated;

  /// No description provided for @navTraces.
  ///
  /// In en, this message translates to:
  /// **'Traces'**
  String get navTraces;

  /// No description provided for @tracesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No request has been traced in the window.'**
  String get tracesEmpty;

  /// No description provided for @tracesNewest.
  ///
  /// In en, this message translates to:
  /// **'Newest'**
  String get tracesNewest;

  /// No description provided for @tracesSlowest.
  ///
  /// In en, this message translates to:
  /// **'Slowest'**
  String get tracesSlowest;

  /// No description provided for @tracesError.
  ///
  /// In en, this message translates to:
  /// **'error'**
  String get tracesError;

  /// No description provided for @navMetrics.
  ///
  /// In en, this message translates to:
  /// **'Metrics'**
  String get navMetrics;

  /// No description provided for @metricsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No metric has reported in the window.'**
  String get metricsEmpty;

  /// No description provided for @metricSeriesCount.
  ///
  /// In en, this message translates to:
  /// **'{count} series'**
  String metricSeriesCount(int count);

  /// No description provided for @metricNoChart.
  ///
  /// In en, this message translates to:
  /// **'No series could be drawn: {detail}'**
  String metricNoChart(String detail);

  /// No description provided for @metricNoPoints.
  ///
  /// In en, this message translates to:
  /// **'This metric has no points in the window.'**
  String get metricNoPoints;

  /// No description provided for @metricAttributes.
  ///
  /// In en, this message translates to:
  /// **'Attributes'**
  String get metricAttributes;

  /// No description provided for @metricResourceKeys.
  ///
  /// In en, this message translates to:
  /// **'Resource keys'**
  String get metricResourceKeys;

  /// No description provided for @metricTruncated.
  ///
  /// In en, this message translates to:
  /// **'More series than the chart shows.'**
  String get metricTruncated;

  /// No description provided for @metricOneSeries.
  ///
  /// In en, this message translates to:
  /// **'One of {count} series.'**
  String metricOneSeries(int count);

  /// No description provided for @navRum.
  ///
  /// In en, this message translates to:
  /// **'Web (RUM)'**
  String get navRum;

  /// No description provided for @rumEmpty.
  ///
  /// In en, this message translates to:
  /// **'No browser application has reported in the window.'**
  String get rumEmpty;

  /// No description provided for @rumViews.
  ///
  /// In en, this message translates to:
  /// **'Page views'**
  String get rumViews;

  /// No description provided for @rumSessions.
  ///
  /// In en, this message translates to:
  /// **'Sessions'**
  String get rumSessions;

  /// No description provided for @rumErrors.
  ///
  /// In en, this message translates to:
  /// **'Errors'**
  String get rumErrors;

  /// No description provided for @rumAvgLoad.
  ///
  /// In en, this message translates to:
  /// **'Average load'**
  String get rumAvgLoad;

  /// No description provided for @rumVitals.
  ///
  /// In en, this message translates to:
  /// **'Core Web Vitals'**
  String get rumVitals;

  /// No description provided for @rumVitalGood.
  ///
  /// In en, this message translates to:
  /// **'good'**
  String get rumVitalGood;

  /// No description provided for @rumVitalNeedsImprovement.
  ///
  /// In en, this message translates to:
  /// **'needs work'**
  String get rumVitalNeedsImprovement;

  /// No description provided for @rumVitalPoor.
  ///
  /// In en, this message translates to:
  /// **'poor'**
  String get rumVitalPoor;

  /// No description provided for @rumVitalNoData.
  ///
  /// In en, this message translates to:
  /// **'no measurements'**
  String get rumVitalNoData;

  /// No description provided for @rumVitalShare.
  ///
  /// In en, this message translates to:
  /// **'{percent}% good'**
  String rumVitalShare(int percent);

  /// No description provided for @rumNoPoints.
  ///
  /// In en, this message translates to:
  /// **'No page view in the window.'**
  String get rumNoPoints;

  /// No description provided for @navCosts.
  ///
  /// In en, this message translates to:
  /// **'Costs'**
  String get navCosts;

  /// No description provided for @costsOff.
  ///
  /// In en, this message translates to:
  /// **'This installation does not estimate cost.'**
  String get costsOff;

  /// No description provided for @costsTotal.
  ///
  /// In en, this message translates to:
  /// **'Total'**
  String get costsTotal;

  /// No description provided for @costsPerHour.
  ///
  /// In en, this message translates to:
  /// **'Per hour'**
  String get costsPerHour;

  /// No description provided for @costsIdle.
  ///
  /// In en, this message translates to:
  /// **'Idle'**
  String get costsIdle;

  /// No description provided for @costsHosts.
  ///
  /// In en, this message translates to:
  /// **'Hosts'**
  String get costsHosts;

  /// No description provided for @costsEstimate.
  ///
  /// In en, this message translates to:
  /// **'An estimate from a price table, not a bill. Prices collected {updated}. {note}'**
  String costsEstimate(String updated, String note);

  /// No description provided for @costsUnpriced.
  ///
  /// In en, this message translates to:
  /// **'{count} hosts have no price.'**
  String costsUnpriced(int count);

  /// No description provided for @costsHostsTitle.
  ///
  /// In en, this message translates to:
  /// **'Most expensive hosts'**
  String get costsHostsTitle;

  /// No description provided for @costsUsed.
  ///
  /// In en, this message translates to:
  /// **'{percent}% used'**
  String costsUsed(int percent);

  /// No description provided for @costsNoPrice.
  ///
  /// In en, this message translates to:
  /// **'no price'**
  String get costsNoPrice;

  /// No description provided for @costsMoreHosts.
  ///
  /// In en, this message translates to:
  /// **'and {count} more'**
  String costsMoreHosts(int count);

  /// No description provided for @navInventory.
  ///
  /// In en, this message translates to:
  /// **'Inventory search'**
  String get navInventory;

  /// No description provided for @inventoryEmpty.
  ///
  /// In en, this message translates to:
  /// **'Nothing matches in this category.'**
  String get inventoryEmpty;

  /// No description provided for @inventoryHint.
  ///
  /// In en, this message translates to:
  /// **'Find items across all hosts — e.g. which hosts have openssl?'**
  String get inventoryHint;

  /// No description provided for @inventoryCategory.
  ///
  /// In en, this message translates to:
  /// **'Category'**
  String get inventoryCategory;

  /// No description provided for @inventorySearch.
  ///
  /// In en, this message translates to:
  /// **'Key contains'**
  String get inventorySearch;

  /// No description provided for @invOs.
  ///
  /// In en, this message translates to:
  /// **'OS'**
  String get invOs;

  /// No description provided for @invHardware.
  ///
  /// In en, this message translates to:
  /// **'Hardware'**
  String get invHardware;

  /// No description provided for @invPackage.
  ///
  /// In en, this message translates to:
  /// **'Packages'**
  String get invPackage;

  /// No description provided for @invProcess.
  ///
  /// In en, this message translates to:
  /// **'Processes'**
  String get invProcess;

  /// No description provided for @invListeningPort.
  ///
  /// In en, this message translates to:
  /// **'Listening ports'**
  String get invListeningPort;

  /// No description provided for @invSystemdUnit.
  ///
  /// In en, this message translates to:
  /// **'systemd units'**
  String get invSystemdUnit;

  /// No description provided for @invKernelModule.
  ///
  /// In en, this message translates to:
  /// **'Kernel modules'**
  String get invKernelModule;

  /// No description provided for @invNetworkInterface.
  ///
  /// In en, this message translates to:
  /// **'Network interfaces'**
  String get invNetworkInterface;

  /// No description provided for @invMount.
  ///
  /// In en, this message translates to:
  /// **'Mounts'**
  String get invMount;

  /// No description provided for @invUser.
  ///
  /// In en, this message translates to:
  /// **'Users'**
  String get invUser;

  /// No description provided for @invLaunchdService.
  ///
  /// In en, this message translates to:
  /// **'launchd services'**
  String get invLaunchdService;

  /// No description provided for @invWindowsService.
  ///
  /// In en, this message translates to:
  /// **'Windows services'**
  String get invWindowsService;

  /// No description provided for @invDiscoveredService.
  ///
  /// In en, this message translates to:
  /// **'Discovered services'**
  String get invDiscoveredService;

  /// No description provided for @navFleet.
  ///
  /// In en, this message translates to:
  /// **'Fleet'**
  String get navFleet;

  /// No description provided for @fleetEmpty.
  ///
  /// In en, this message translates to:
  /// **'No agent has reported.'**
  String get fleetEmpty;

  /// No description provided for @fleetAgents.
  ///
  /// In en, this message translates to:
  /// **'Agents'**
  String get fleetAgents;

  /// No description provided for @fleetOutdated.
  ///
  /// In en, this message translates to:
  /// **'Outdated'**
  String get fleetOutdated;

  /// No description provided for @fleetInProgress.
  ///
  /// In en, this message translates to:
  /// **'Updating'**
  String get fleetInProgress;

  /// No description provided for @fleetFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get fleetFailed;

  /// No description provided for @fleetLatest.
  ///
  /// In en, this message translates to:
  /// **'Latest {version}'**
  String fleetLatest(String version);

  /// No description provided for @identityTitle.
  ///
  /// In en, this message translates to:
  /// **'Host identity'**
  String get identityTitle;

  /// No description provided for @identityModeOff.
  ///
  /// In en, this message translates to:
  /// **'Off: signatures are not checked.'**
  String get identityModeOff;

  /// No description provided for @identityModeObserve.
  ///
  /// In en, this message translates to:
  /// **'Observe: signatures are checked and counted, nothing is refused.'**
  String get identityModeObserve;

  /// No description provided for @identityModeEnforce.
  ///
  /// In en, this message translates to:
  /// **'Enforce: host data of a host with a key needs its signature.'**
  String get identityModeEnforce;

  /// No description provided for @identityWaitingShort.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} host has a key waiting for a decision} other{{count} hosts have a key waiting for a decision}}'**
  String identityWaitingShort(int count);

  /// No description provided for @identityActive.
  ///
  /// In en, this message translates to:
  /// **'With a key'**
  String get identityActive;

  /// No description provided for @identityPending.
  ///
  /// In en, this message translates to:
  /// **'Waiting'**
  String get identityPending;

  /// No description provided for @identityFailing.
  ///
  /// In en, this message translates to:
  /// **'Failed checks'**
  String get identityFailing;

  /// No description provided for @identityRevoked.
  ///
  /// In en, this message translates to:
  /// **'Revoked'**
  String get identityRevoked;

  /// No description provided for @identityUnapproved.
  ///
  /// In en, this message translates to:
  /// **'Without passwords'**
  String get identityUnapproved;

  /// No description provided for @identityPasswordsSent.
  ///
  /// In en, this message translates to:
  /// **'Integration passwords are sent to this host.'**
  String get identityPasswordsSent;

  /// No description provided for @identityPasswordsWithheld.
  ///
  /// In en, this message translates to:
  /// **'Not sent: somebody has to approve this host first. Run sudo openlog-infra-agent -identity on the machine and compare the fingerprint.'**
  String get identityPasswordsWithheld;

  /// No description provided for @identityUnenrolled.
  ///
  /// In en, this message translates to:
  /// **'Without a key'**
  String get identityUnenrolled;

  /// No description provided for @identityAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get identityAll;

  /// No description provided for @identityDescription.
  ///
  /// In en, this message translates to:
  /// **'Each infra agent signs what it sends with a key that never leaves the machine. openlog binds a host to the first key it sees, so a stolen license key is not enough to speak for it.'**
  String get identityDescription;

  /// No description provided for @identityMode.
  ///
  /// In en, this message translates to:
  /// **'Mode'**
  String get identityMode;

  /// No description provided for @identityModesOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get identityModesOff;

  /// No description provided for @identityModesObserve.
  ///
  /// In en, this message translates to:
  /// **'Observe'**
  String get identityModesObserve;

  /// No description provided for @identityModesEnforce.
  ///
  /// In en, this message translates to:
  /// **'Enforce'**
  String get identityModesEnforce;

  /// No description provided for @identityModeHelpOff.
  ///
  /// In en, this message translates to:
  /// **'Signatures are not checked and new hosts get no key.'**
  String get identityModeHelpOff;

  /// No description provided for @identityModeHelpObserve.
  ///
  /// In en, this message translates to:
  /// **'Signatures are checked and problems are counted below. Nothing is refused.'**
  String get identityModeHelpObserve;

  /// No description provided for @identityModeHelpEnforce.
  ///
  /// In en, this message translates to:
  /// **'Host metrics, inventory and logs of a host with a key are accepted only with its signature. Application traces, metrics and logs are not affected.'**
  String get identityModeHelpEnforce;

  /// No description provided for @identitySaveMode.
  ///
  /// In en, this message translates to:
  /// **'Change mode'**
  String get identitySaveMode;

  /// No description provided for @identitySaveModeConfirmOff.
  ///
  /// In en, this message translates to:
  /// **'Turn it off'**
  String get identitySaveModeConfirmOff;

  /// No description provided for @identitySaveModeConfirmObserve.
  ///
  /// In en, this message translates to:
  /// **'Observe'**
  String get identitySaveModeConfirmObserve;

  /// No description provided for @identitySaveModeConfirmEnforce.
  ///
  /// In en, this message translates to:
  /// **'Enforce now'**
  String get identitySaveModeConfirmEnforce;

  /// No description provided for @identityEnforceWarning.
  ///
  /// In en, this message translates to:
  /// **'Hosts with a failed check in the last 24 hours: {failing}. Hosts with a key waiting for a decision: {pending}. Data like theirs is refused from the moment you enforce; look at them first.'**
  String identityEnforceWarning(String failing, String pending);

  /// No description provided for @identityBound.
  ///
  /// In en, this message translates to:
  /// **'Bound'**
  String get identityBound;

  /// No description provided for @identityFirstUse.
  ///
  /// In en, this message translates to:
  /// **'on first use'**
  String get identityFirstUse;

  /// No description provided for @identityApprovedBy.
  ///
  /// In en, this message translates to:
  /// **'approved by {email}'**
  String identityApprovedBy(String email);

  /// No description provided for @identityRevokedAt.
  ///
  /// In en, this message translates to:
  /// **'Revoked'**
  String get identityRevokedAt;

  /// No description provided for @identityOtherKeysHint.
  ///
  /// In en, this message translates to:
  /// **'On the machine, run sudo openlog-infra-agent -identity and compare the fingerprint. Approve only a match.'**
  String get identityOtherKeysHint;

  /// No description provided for @identityApprove.
  ///
  /// In en, this message translates to:
  /// **'Approve'**
  String get identityApprove;

  /// No description provided for @identityApproveHost.
  ///
  /// In en, this message translates to:
  /// **'Approve host'**
  String get identityApproveHost;

  /// No description provided for @identityApproveConfirm.
  ///
  /// In en, this message translates to:
  /// **'Fingerprint matches, approve'**
  String get identityApproveConfirm;

  /// No description provided for @identityReject.
  ///
  /// In en, this message translates to:
  /// **'Reject'**
  String get identityReject;

  /// No description provided for @identityRejectConfirm.
  ///
  /// In en, this message translates to:
  /// **'Reject this key'**
  String get identityRejectConfirm;

  /// No description provided for @identityRevoke.
  ///
  /// In en, this message translates to:
  /// **'Revoke key'**
  String get identityRevoke;

  /// No description provided for @identityRevokeConfirm.
  ///
  /// In en, this message translates to:
  /// **'Stop accepting this key'**
  String get identityRevokeConfirm;

  /// No description provided for @identityForget.
  ///
  /// In en, this message translates to:
  /// **'Forget host'**
  String get identityForget;

  /// No description provided for @identityForgetConfirm.
  ///
  /// In en, this message translates to:
  /// **'Forget: the next key is bound'**
  String get identityForgetConfirm;

  /// No description provided for @identityEmpty.
  ///
  /// In en, this message translates to:
  /// **'No hosts match.'**
  String get identityEmpty;

  /// No description provided for @identityEmptyPending.
  ///
  /// In en, this message translates to:
  /// **'No key is waiting for a decision.'**
  String get identityEmptyPending;

  /// No description provided for @identitySearch.
  ///
  /// In en, this message translates to:
  /// **'Host name or id'**
  String get identitySearch;

  /// No description provided for @identityVerdictOff.
  ///
  /// In en, this message translates to:
  /// **'Not checked'**
  String get identityVerdictOff;

  /// No description provided for @identityVerdictNone.
  ///
  /// In en, this message translates to:
  /// **'Not verified'**
  String get identityVerdictNone;

  /// No description provided for @identityVerdictPending.
  ///
  /// In en, this message translates to:
  /// **'Key waiting'**
  String get identityVerdictPending;

  /// No description provided for @identityVerdictRevoked.
  ///
  /// In en, this message translates to:
  /// **'Key revoked'**
  String get identityVerdictRevoked;

  /// No description provided for @identityVerdictFailing.
  ///
  /// In en, this message translates to:
  /// **'Failed checks'**
  String get identityVerdictFailing;

  /// No description provided for @identityVerdictVerified.
  ///
  /// In en, this message translates to:
  /// **'Verified'**
  String get identityVerdictVerified;

  /// No description provided for @identityVerdictWaiting.
  ///
  /// In en, this message translates to:
  /// **'Not seen yet'**
  String get identityVerdictWaiting;

  /// No description provided for @identityExplainOff.
  ///
  /// In en, this message translates to:
  /// **'Host identity is off for this organization.'**
  String get identityExplainOff;

  /// No description provided for @identityExplainNone.
  ///
  /// In en, this message translates to:
  /// **'No key is bound to this host. Its agent is older, or host.identity is off in its configuration.'**
  String get identityExplainNone;

  /// No description provided for @identityExplainPending.
  ///
  /// In en, this message translates to:
  /// **'Another key signs for this host id. That is a reinstalled machine, a clone, or somebody else: compare the fingerprint before you approve it.'**
  String get identityExplainPending;

  /// No description provided for @identityExplainRevoked.
  ///
  /// In en, this message translates to:
  /// **'The key of this host was revoked. Another key needs an approval.'**
  String get identityExplainRevoked;

  /// No description provided for @identityExplainFailing.
  ///
  /// In en, this message translates to:
  /// **'Some data that names this host failed a check in the last 24 hours.'**
  String get identityExplainFailing;

  /// No description provided for @identityExplainVerified.
  ///
  /// In en, this message translates to:
  /// **'This host\'s agent signs its data, and the signatures match its key.'**
  String get identityExplainVerified;

  /// No description provided for @identityExplainWaiting.
  ///
  /// In en, this message translates to:
  /// **'The key is accepted and has not been used since.'**
  String get identityExplainWaiting;

  /// No description provided for @identityFingerprint.
  ///
  /// In en, this message translates to:
  /// **'Key fingerprint'**
  String get identityFingerprint;

  /// No description provided for @identityLastVerified.
  ///
  /// In en, this message translates to:
  /// **'Last verified {when}'**
  String identityLastVerified(String when);

  /// No description provided for @identityNeverVerified.
  ///
  /// In en, this message translates to:
  /// **'Never verified'**
  String get identityNeverVerified;

  /// No description provided for @identityOtherKeys.
  ///
  /// In en, this message translates to:
  /// **'Other keys that signed for this host'**
  String get identityOtherKeys;

  /// No description provided for @identityKeyPending.
  ///
  /// In en, this message translates to:
  /// **'Waiting'**
  String get identityKeyPending;

  /// No description provided for @identityKeyRejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected'**
  String get identityKeyRejected;

  /// No description provided for @identityKeyReplaced.
  ///
  /// In en, this message translates to:
  /// **'Previous key'**
  String get identityKeyReplaced;

  /// No description provided for @identityFailures.
  ///
  /// In en, this message translates to:
  /// **'Failed checks'**
  String get identityFailures;

  /// No description provided for @identityRequests.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} request} other{{count} requests}}'**
  String identityRequests(int count);

  /// No description provided for @identityReasonUnsigned.
  ///
  /// In en, this message translates to:
  /// **'Host data without a signature'**
  String get identityReasonUnsigned;

  /// No description provided for @identityReasonKeyMismatch.
  ///
  /// In en, this message translates to:
  /// **'Signed with another key'**
  String get identityReasonKeyMismatch;

  /// No description provided for @identityReasonRevoked.
  ///
  /// In en, this message translates to:
  /// **'Signed with the revoked key'**
  String get identityReasonRevoked;

  /// No description provided for @identityReasonBadSignature.
  ///
  /// In en, this message translates to:
  /// **'Signature does not match the request'**
  String get identityReasonBadSignature;

  /// No description provided for @identityReasonReplay.
  ///
  /// In en, this message translates to:
  /// **'Request received twice'**
  String get identityReasonReplay;

  /// No description provided for @identityReasonClockSkew.
  ///
  /// In en, this message translates to:
  /// **'The host\'s clock is more than 5 minutes off'**
  String get identityReasonClockSkew;

  /// No description provided for @identityReasonPayloadMismatch.
  ///
  /// In en, this message translates to:
  /// **'The data names another host than the signature'**
  String get identityReasonPayloadMismatch;

  /// No description provided for @fleetNoCatalog.
  ///
  /// In en, this message translates to:
  /// **'No release catalogue; the server cannot tell what is latest.'**
  String get fleetNoCatalog;

  /// No description provided for @fleetUnsupported.
  ///
  /// In en, this message translates to:
  /// **'unsupported'**
  String get fleetUnsupported;

  /// No description provided for @fleetStatePrefix.
  ///
  /// In en, this message translates to:
  /// **'update {state}'**
  String fleetStatePrefix(String state);

  /// No description provided for @fleetStateIdle.
  ///
  /// In en, this message translates to:
  /// **'idle'**
  String get fleetStateIdle;

  /// No description provided for @fleetStateDownloading.
  ///
  /// In en, this message translates to:
  /// **'downloading'**
  String get fleetStateDownloading;

  /// No description provided for @fleetStateVerifying.
  ///
  /// In en, this message translates to:
  /// **'verifying'**
  String get fleetStateVerifying;

  /// No description provided for @fleetStateStaged.
  ///
  /// In en, this message translates to:
  /// **'staged'**
  String get fleetStateStaged;

  /// No description provided for @fleetStateRestarting.
  ///
  /// In en, this message translates to:
  /// **'restarting'**
  String get fleetStateRestarting;

  /// No description provided for @fleetStateConfirming.
  ///
  /// In en, this message translates to:
  /// **'confirming'**
  String get fleetStateConfirming;

  /// No description provided for @fleetStateSucceeded.
  ///
  /// In en, this message translates to:
  /// **'succeeded'**
  String get fleetStateSucceeded;

  /// No description provided for @fleetStateFailed.
  ///
  /// In en, this message translates to:
  /// **'failed'**
  String get fleetStateFailed;

  /// No description provided for @fleetStateRolledBack.
  ///
  /// In en, this message translates to:
  /// **'rolled back'**
  String get fleetStateRolledBack;

  /// No description provided for @fleetHostsVersion.
  ///
  /// In en, this message translates to:
  /// **'Version'**
  String get fleetHostsVersion;

  /// No description provided for @fleetHostsAllVersions.
  ///
  /// In en, this message translates to:
  /// **'All versions'**
  String get fleetHostsAllVersions;

  /// No description provided for @fleetHostsState.
  ///
  /// In en, this message translates to:
  /// **'Update state'**
  String get fleetHostsState;

  /// No description provided for @fleetHostsAllStates.
  ///
  /// In en, this message translates to:
  /// **'All states'**
  String get fleetHostsAllStates;

  /// No description provided for @fleetHostsColumnsInstall.
  ///
  /// In en, this message translates to:
  /// **'Install'**
  String get fleetHostsColumnsInstall;

  /// No description provided for @fleetHostsColumnsStatus.
  ///
  /// In en, this message translates to:
  /// **'Next update'**
  String get fleetHostsColumnsStatus;

  /// No description provided for @fleetHostsColumnsOverride.
  ///
  /// In en, this message translates to:
  /// **'Exception'**
  String get fleetHostsColumnsOverride;

  /// No description provided for @fleetHostsColumnsLastSync.
  ///
  /// In en, this message translates to:
  /// **'Last sync'**
  String get fleetHostsColumnsLastSync;

  /// No description provided for @fleetHostsNotCapable.
  ///
  /// In en, this message translates to:
  /// **'Manual update'**
  String get fleetHostsNotCapable;

  /// No description provided for @fleetHostsHold.
  ///
  /// In en, this message translates to:
  /// **'Hold'**
  String get fleetHostsHold;

  /// No description provided for @fleetHostsPin.
  ///
  /// In en, this message translates to:
  /// **'Pin'**
  String get fleetHostsPin;

  /// No description provided for @fleetPinTitle.
  ///
  /// In en, this message translates to:
  /// **'Version to pin this host to'**
  String get fleetPinTitle;

  /// No description provided for @fleetHostsPinSave.
  ///
  /// In en, this message translates to:
  /// **'Pin'**
  String get fleetHostsPinSave;

  /// No description provided for @fleetHostsClear.
  ///
  /// In en, this message translates to:
  /// **'Remove exception'**
  String get fleetHostsClear;

  /// No description provided for @fleetHostsHeld.
  ///
  /// In en, this message translates to:
  /// **'Held'**
  String get fleetHostsHeld;

  /// No description provided for @fleetHostsPinnedTo.
  ///
  /// In en, this message translates to:
  /// **'Pinned to {version}'**
  String fleetHostsPinnedTo(String version);

  /// No description provided for @fleetHostsError.
  ///
  /// In en, this message translates to:
  /// **'Error: {message}'**
  String fleetHostsError(String message);

  /// No description provided for @fleetHostsPhpNone.
  ///
  /// In en, this message translates to:
  /// **'No PHP found'**
  String get fleetHostsPhpNone;

  /// No description provided for @fleetHostsPhpNotReported.
  ///
  /// In en, this message translates to:
  /// **'Not reported by this agent version'**
  String get fleetHostsPhpNotReported;

  /// No description provided for @fleetHostsPhpRuntime.
  ///
  /// In en, this message translates to:
  /// **'{bin}: PHP {version}'**
  String fleetHostsPhpRuntime(String bin, String version);

  /// No description provided for @fleetHostsPhpLoaded.
  ///
  /// In en, this message translates to:
  /// **'openlog loaded'**
  String get fleetHostsPhpLoaded;

  /// No description provided for @fleetHostsPhpNotLoaded.
  ///
  /// In en, this message translates to:
  /// **'not loaded'**
  String get fleetHostsPhpNotLoaded;

  /// No description provided for @fleetHostsPhpUnsupported.
  ///
  /// In en, this message translates to:
  /// **'no module'**
  String get fleetHostsPhpUnsupported;

  /// No description provided for @fleetHostsPhpExcluded.
  ///
  /// In en, this message translates to:
  /// **'excluded'**
  String get fleetHostsPhpExcluded;

  /// No description provided for @fleetHostsPhpInstalled.
  ///
  /// In en, this message translates to:
  /// **'PHP agent {version}'**
  String fleetHostsPhpInstalled(String version);

  /// No description provided for @fleetHostsPhpFollowPolicy.
  ///
  /// In en, this message translates to:
  /// **'Follow the policy'**
  String get fleetHostsPhpFollowPolicy;

  /// No description provided for @fleetHostsPhpForceAuto.
  ///
  /// In en, this message translates to:
  /// **'Enable on this host'**
  String get fleetHostsPhpForceAuto;

  /// No description provided for @fleetHostsPhpForceManual.
  ///
  /// In en, this message translates to:
  /// **'Manual on this host'**
  String get fleetHostsPhpForceManual;

  /// No description provided for @fleetHostsPhpForceOff.
  ///
  /// In en, this message translates to:
  /// **'Disable on this host'**
  String get fleetHostsPhpForceOff;

  /// No description provided for @fleetHostsJavaNotReported.
  ///
  /// In en, this message translates to:
  /// **'Not reported by this agent version'**
  String get fleetHostsJavaNotReported;

  /// No description provided for @fleetHostsJavaNoJvms.
  ///
  /// In en, this message translates to:
  /// **'No JVMs'**
  String get fleetHostsJavaNoJvms;

  /// No description provided for @fleetHostsJavaInstalled.
  ///
  /// In en, this message translates to:
  /// **'Java agent {version}'**
  String fleetHostsJavaInstalled(String version);

  /// No description provided for @fleetHostsJavaRestartPending.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} restart pending} other{{count} restarts pending}}'**
  String fleetHostsJavaRestartPending(int count);

  /// No description provided for @fleetHostsJavaFollowPolicy.
  ///
  /// In en, this message translates to:
  /// **'Follow the policy'**
  String get fleetHostsJavaFollowPolicy;

  /// No description provided for @fleetHostsJavaForceAuto.
  ///
  /// In en, this message translates to:
  /// **'Update on this host'**
  String get fleetHostsJavaForceAuto;

  /// No description provided for @fleetHostsJavaForceManual.
  ///
  /// In en, this message translates to:
  /// **'Manual on this host'**
  String get fleetHostsJavaForceManual;

  /// No description provided for @fleetHostsJavaForceOff.
  ///
  /// In en, this message translates to:
  /// **'Remove on this host'**
  String get fleetHostsJavaForceOff;

  /// No description provided for @fleetPhpStatusOffer.
  ///
  /// In en, this message translates to:
  /// **'Installing {version}'**
  String fleetPhpStatusOffer(String version);

  /// No description provided for @fleetPhpStatusUpToDate.
  ///
  /// In en, this message translates to:
  /// **'Up to date'**
  String get fleetPhpStatusUpToDate;

  /// No description provided for @fleetPhpStatusModeOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get fleetPhpStatusModeOff;

  /// No description provided for @fleetPhpStatusManual.
  ///
  /// In en, this message translates to:
  /// **'Manual'**
  String get fleetPhpStatusManual;

  /// No description provided for @fleetPhpStatusNotReported.
  ///
  /// In en, this message translates to:
  /// **'Not reported'**
  String get fleetPhpStatusNotReported;

  /// No description provided for @fleetPhpStatusNotCapable.
  ///
  /// In en, this message translates to:
  /// **'Cannot install'**
  String get fleetPhpStatusNotCapable;

  /// No description provided for @fleetPhpStatusManagedElsewhere.
  ///
  /// In en, this message translates to:
  /// **'Installed by a package'**
  String get fleetPhpStatusManagedElsewhere;

  /// No description provided for @fleetPhpStatusNoPhp.
  ///
  /// In en, this message translates to:
  /// **'No supported PHP'**
  String get fleetPhpStatusNoPhp;

  /// No description provided for @fleetPhpStatusInvalidVersion.
  ///
  /// In en, this message translates to:
  /// **'Unknown agent version'**
  String get fleetPhpStatusInvalidVersion;

  /// No description provided for @fleetPhpStatusNoCatalog.
  ///
  /// In en, this message translates to:
  /// **'No release catalog'**
  String get fleetPhpStatusNoCatalog;

  /// No description provided for @fleetPhpStatusTargetUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Version unavailable'**
  String get fleetPhpStatusTargetUnavailable;

  /// No description provided for @fleetPhpStatusNoArtifact.
  ///
  /// In en, this message translates to:
  /// **'No build for platform'**
  String get fleetPhpStatusNoArtifact;

  /// No description provided for @fleetPhpStatusAlreadyFailed.
  ///
  /// In en, this message translates to:
  /// **'Rolled back'**
  String get fleetPhpStatusAlreadyFailed;

  /// No description provided for @fleetPhpStatusNotInWave.
  ///
  /// In en, this message translates to:
  /// **'Later wave'**
  String get fleetPhpStatusNotInWave;

  /// No description provided for @fleetPhpStatusOutsideWindow.
  ///
  /// In en, this message translates to:
  /// **'Outside maintenance window'**
  String get fleetPhpStatusOutsideWindow;

  /// No description provided for @fleetPhpStateDownloading.
  ///
  /// In en, this message translates to:
  /// **'Downloading'**
  String get fleetPhpStateDownloading;

  /// No description provided for @fleetPhpStateRestarting.
  ///
  /// In en, this message translates to:
  /// **'Installing'**
  String get fleetPhpStateRestarting;

  /// No description provided for @fleetPhpStateConfirming.
  ///
  /// In en, this message translates to:
  /// **'Health check'**
  String get fleetPhpStateConfirming;

  /// No description provided for @fleetPhpStateApplied.
  ///
  /// In en, this message translates to:
  /// **'Installed'**
  String get fleetPhpStateApplied;

  /// No description provided for @fleetPhpStateFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get fleetPhpStateFailed;

  /// No description provided for @fleetPhpStateRolledBack.
  ///
  /// In en, this message translates to:
  /// **'Rolled back'**
  String get fleetPhpStateRolledBack;

  /// No description provided for @fleetPhpStateUninstalled.
  ///
  /// In en, this message translates to:
  /// **'Removed'**
  String get fleetPhpStateUninstalled;

  /// No description provided for @fleetJavaStatusOffer.
  ///
  /// In en, this message translates to:
  /// **'Installing {version}'**
  String fleetJavaStatusOffer(String version);

  /// No description provided for @fleetJavaStatusUpToDate.
  ///
  /// In en, this message translates to:
  /// **'Up to date'**
  String get fleetJavaStatusUpToDate;

  /// No description provided for @fleetJavaStatusModeOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get fleetJavaStatusModeOff;

  /// No description provided for @fleetJavaStatusManual.
  ///
  /// In en, this message translates to:
  /// **'Manual'**
  String get fleetJavaStatusManual;

  /// No description provided for @fleetJavaStatusNotReported.
  ///
  /// In en, this message translates to:
  /// **'Not reported'**
  String get fleetJavaStatusNotReported;

  /// No description provided for @fleetJavaStatusNotCapable.
  ///
  /// In en, this message translates to:
  /// **'Cannot install'**
  String get fleetJavaStatusNotCapable;

  /// No description provided for @fleetJavaStatusInvalidVersion.
  ///
  /// In en, this message translates to:
  /// **'Unknown agent version'**
  String get fleetJavaStatusInvalidVersion;

  /// No description provided for @fleetJavaStatusNoCatalog.
  ///
  /// In en, this message translates to:
  /// **'No release catalog'**
  String get fleetJavaStatusNoCatalog;

  /// No description provided for @fleetJavaStatusTargetUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Version unavailable'**
  String get fleetJavaStatusTargetUnavailable;

  /// No description provided for @fleetJavaStatusNoArtifact.
  ///
  /// In en, this message translates to:
  /// **'No jar in the release'**
  String get fleetJavaStatusNoArtifact;

  /// No description provided for @fleetJavaStatusAlreadyFailed.
  ///
  /// In en, this message translates to:
  /// **'Rolled back'**
  String get fleetJavaStatusAlreadyFailed;

  /// No description provided for @fleetJavaStatusNotInWave.
  ///
  /// In en, this message translates to:
  /// **'Later wave'**
  String get fleetJavaStatusNotInWave;

  /// No description provided for @fleetJavaStatusOutsideWindow.
  ///
  /// In en, this message translates to:
  /// **'Outside maintenance window'**
  String get fleetJavaStatusOutsideWindow;

  /// No description provided for @fleetJavaStateInstalled.
  ///
  /// In en, this message translates to:
  /// **'Installed'**
  String get fleetJavaStateInstalled;

  /// No description provided for @fleetJavaStateStaged.
  ///
  /// In en, this message translates to:
  /// **'Installing'**
  String get fleetJavaStateStaged;

  /// No description provided for @fleetJavaStateRestartPending.
  ///
  /// In en, this message translates to:
  /// **'Restart pending'**
  String get fleetJavaStateRestartPending;

  /// No description provided for @fleetJavaStateUnmanaged.
  ///
  /// In en, this message translates to:
  /// **'Not managed'**
  String get fleetJavaStateUnmanaged;

  /// No description provided for @fleetJavaStateError.
  ///
  /// In en, this message translates to:
  /// **'Error'**
  String get fleetJavaStateError;

  /// No description provided for @fleetJavaStateNotFound.
  ///
  /// In en, this message translates to:
  /// **'Not installed'**
  String get fleetJavaStateNotFound;

  /// No description provided for @fleetStatusOffer.
  ///
  /// In en, this message translates to:
  /// **'Update offered'**
  String get fleetStatusOffer;

  /// No description provided for @fleetStatusNoCatalog.
  ///
  /// In en, this message translates to:
  /// **'No release catalog'**
  String get fleetStatusNoCatalog;

  /// No description provided for @fleetStatusModeOff.
  ///
  /// In en, this message translates to:
  /// **'Updates off'**
  String get fleetStatusModeOff;

  /// No description provided for @fleetStatusNotifyOnly.
  ///
  /// In en, this message translates to:
  /// **'Notify only'**
  String get fleetStatusNotifyOnly;

  /// No description provided for @fleetStatusInvalidVersion.
  ///
  /// In en, this message translates to:
  /// **'Unknown version'**
  String get fleetStatusInvalidVersion;

  /// No description provided for @fleetStatusHold.
  ///
  /// In en, this message translates to:
  /// **'On hold'**
  String get fleetStatusHold;

  /// No description provided for @fleetStatusNotCapable.
  ///
  /// In en, this message translates to:
  /// **'Cannot self-update'**
  String get fleetStatusNotCapable;

  /// No description provided for @fleetStatusNoRollout.
  ///
  /// In en, this message translates to:
  /// **'No rollout'**
  String get fleetStatusNoRollout;

  /// No description provided for @fleetStatusRolloutPaused.
  ///
  /// In en, this message translates to:
  /// **'Rollout paused'**
  String get fleetStatusRolloutPaused;

  /// No description provided for @fleetStatusRolloutHalted.
  ///
  /// In en, this message translates to:
  /// **'Rollout halted'**
  String get fleetStatusRolloutHalted;

  /// No description provided for @fleetStatusRolloutOutdated.
  ///
  /// In en, this message translates to:
  /// **'Waiting for a new rollout'**
  String get fleetStatusRolloutOutdated;

  /// No description provided for @fleetStatusNotInRollout.
  ///
  /// In en, this message translates to:
  /// **'Not in rollout'**
  String get fleetStatusNotInRollout;

  /// No description provided for @fleetStatusUpToDate.
  ///
  /// In en, this message translates to:
  /// **'Up to date'**
  String get fleetStatusUpToDate;

  /// No description provided for @fleetStatusNotInWave.
  ///
  /// In en, this message translates to:
  /// **'Later wave'**
  String get fleetStatusNotInWave;

  /// No description provided for @fleetStatusTargetUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Target unavailable'**
  String get fleetStatusTargetUnavailable;

  /// No description provided for @fleetStatusIncompatible.
  ///
  /// In en, this message translates to:
  /// **'No upgrade path'**
  String get fleetStatusIncompatible;

  /// No description provided for @fleetStatusAlreadyFailed.
  ///
  /// In en, this message translates to:
  /// **'Update failed'**
  String get fleetStatusAlreadyFailed;

  /// No description provided for @fleetStatusNoArtifact.
  ///
  /// In en, this message translates to:
  /// **'No build for platform'**
  String get fleetStatusNoArtifact;

  /// No description provided for @fleetStatusOutsideWindow.
  ///
  /// In en, this message translates to:
  /// **'Outside maintenance window'**
  String get fleetStatusOutsideWindow;

  /// No description provided for @fleetInstallMethodsTarball.
  ///
  /// In en, this message translates to:
  /// **'Tarball'**
  String get fleetInstallMethodsTarball;

  /// No description provided for @fleetInstallMethodsDeb.
  ///
  /// In en, this message translates to:
  /// **'deb package'**
  String get fleetInstallMethodsDeb;

  /// No description provided for @fleetInstallMethodsRpm.
  ///
  /// In en, this message translates to:
  /// **'rpm package'**
  String get fleetInstallMethodsRpm;

  /// No description provided for @fleetInstallMethodsContainer.
  ///
  /// In en, this message translates to:
  /// **'Container'**
  String get fleetInstallMethodsContainer;

  /// No description provided for @fleetInstallMethodsDev.
  ///
  /// In en, this message translates to:
  /// **'Development build'**
  String get fleetInstallMethodsDev;

  /// No description provided for @fleetInstallMethodsZip.
  ///
  /// In en, this message translates to:
  /// **'Zip archive (install.ps1)'**
  String get fleetInstallMethodsZip;

  /// No description provided for @fleetInstallMethodsMsi.
  ///
  /// In en, this message translates to:
  /// **'MSI package'**
  String get fleetInstallMethodsMsi;

  /// No description provided for @fleetInstallMethodsUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get fleetInstallMethodsUnknown;

  /// No description provided for @fleetJavaRestartHint.
  ///
  /// In en, this message translates to:
  /// **'Restart these applications to load Java agent {version}. The infra agent never restarts them; until then they keep running the version they started with.'**
  String fleetJavaRestartHint(String version);

  /// No description provided for @fleetJavaContainer.
  ///
  /// In en, this message translates to:
  /// **'Container'**
  String get fleetJavaContainer;

  /// No description provided for @fleetJavaNotManaged.
  ///
  /// In en, this message translates to:
  /// **'Not managed'**
  String get fleetJavaNotManaged;

  /// No description provided for @fleetJavaRestart.
  ///
  /// In en, this message translates to:
  /// **'Restart pending'**
  String get fleetJavaRestart;

  /// No description provided for @fleetJavaCurrent.
  ///
  /// In en, this message translates to:
  /// **'Current'**
  String get fleetJavaCurrent;

  /// No description provided for @fleetJavaUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get fleetJavaUnknown;

  /// No description provided for @fleetSummaryActive.
  ///
  /// In en, this message translates to:
  /// **'{active} active of {total}'**
  String fleetSummaryActive(String active, String total);

  /// No description provided for @fleetSummaryCapable.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} agent can update itself} other{{count} agents can update themselves}}'**
  String fleetSummaryCapable(int count);

  /// No description provided for @fleetSummaryNotCapable.
  ///
  /// In en, this message translates to:
  /// **'Not update-capable'**
  String get fleetSummaryNotCapable;

  /// No description provided for @fleetSummaryVersions.
  ///
  /// In en, this message translates to:
  /// **'Versions'**
  String get fleetSummaryVersions;

  /// No description provided for @fleetSummaryHostsCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} agent} other{{count} agents}}'**
  String fleetSummaryHostsCount(int count);

  /// No description provided for @fleetSummaryLatest.
  ///
  /// In en, this message translates to:
  /// **'latest'**
  String get fleetSummaryLatest;

  /// No description provided for @fleetSummaryOutdated.
  ///
  /// In en, this message translates to:
  /// **'outdated'**
  String get fleetSummaryOutdated;

  /// No description provided for @fleetSummaryUnsupportedCount.
  ///
  /// In en, this message translates to:
  /// **'Unsupported'**
  String get fleetSummaryUnsupportedCount;

  /// No description provided for @fleetSummaryHeld.
  ///
  /// In en, this message translates to:
  /// **'On hold'**
  String get fleetSummaryHeld;

  /// No description provided for @fleetSummaryPinned.
  ///
  /// In en, this message translates to:
  /// **'Pinned'**
  String get fleetSummaryPinned;

  /// No description provided for @fleetSummaryReleases.
  ///
  /// In en, this message translates to:
  /// **'Releases'**
  String get fleetSummaryReleases;

  /// No description provided for @fleetSummaryStable.
  ///
  /// In en, this message translates to:
  /// **'Stable'**
  String get fleetSummaryStable;

  /// No description provided for @fleetSummaryBeta.
  ///
  /// In en, this message translates to:
  /// **'Beta'**
  String get fleetSummaryBeta;

  /// No description provided for @fleetSummaryNone.
  ///
  /// In en, this message translates to:
  /// **'No release'**
  String get fleetSummaryNone;

  /// No description provided for @fleetSummaryTarget.
  ///
  /// In en, this message translates to:
  /// **'Policy target'**
  String get fleetSummaryTarget;

  /// No description provided for @fleetSummaryTargetPatch.
  ///
  /// In en, this message translates to:
  /// **'Newest patch per minor'**
  String get fleetSummaryTargetPatch;

  /// No description provided for @fleetSummaryNotes.
  ///
  /// In en, this message translates to:
  /// **'Notes'**
  String get fleetSummaryNotes;

  /// No description provided for @fleetSummaryCatalog.
  ///
  /// In en, this message translates to:
  /// **'Release catalog'**
  String get fleetSummaryCatalog;

  /// No description provided for @fleetSummaryCatalogStatusOk.
  ///
  /// In en, this message translates to:
  /// **'Verified'**
  String get fleetSummaryCatalogStatusOk;

  /// No description provided for @fleetSummaryCatalogStatusPending.
  ///
  /// In en, this message translates to:
  /// **'Loading'**
  String get fleetSummaryCatalogStatusPending;

  /// No description provided for @fleetSummaryCatalogStatusError.
  ///
  /// In en, this message translates to:
  /// **'Error'**
  String get fleetSummaryCatalogStatusError;

  /// No description provided for @fleetSummaryCatalogStatusDisabled.
  ///
  /// In en, this message translates to:
  /// **'Disabled'**
  String get fleetSummaryCatalogStatusDisabled;

  /// No description provided for @fleetSummaryOldestSupported.
  ///
  /// In en, this message translates to:
  /// **'Oldest supported agent: {version}'**
  String fleetSummaryOldestSupported(String version);

  /// No description provided for @fleetSummaryUpdateAvailable.
  ///
  /// In en, this message translates to:
  /// **'Update available: {count} agents are behind {version}.'**
  String fleetSummaryUpdateAvailable(String count, String version);

  /// No description provided for @fleetSummaryUpdateAvailableNotify.
  ///
  /// In en, this message translates to:
  /// **'The policy only notifies; choose Automatic to roll it out.'**
  String get fleetSummaryUpdateAvailableNotify;

  /// No description provided for @navIntegrations.
  ///
  /// In en, this message translates to:
  /// **'Integrations'**
  String get navIntegrations;

  /// No description provided for @integrationsEmpty.
  ///
  /// In en, this message translates to:
  /// **'The agents have not discovered an integration.'**
  String get integrationsEmpty;

  /// No description provided for @integrationsSearch.
  ///
  /// In en, this message translates to:
  /// **'Search integrations'**
  String get integrationsSearch;

  /// No description provided for @integEnabled.
  ///
  /// In en, this message translates to:
  /// **'collecting'**
  String get integEnabled;

  /// No description provided for @integNeedsConfig.
  ///
  /// In en, this message translates to:
  /// **'needs configuration'**
  String get integNeedsConfig;

  /// No description provided for @integError.
  ///
  /// In en, this message translates to:
  /// **'error'**
  String get integError;

  /// No description provided for @integNotAvailable.
  ///
  /// In en, this message translates to:
  /// **'not available'**
  String get integNotAvailable;

  /// No description provided for @integCounts.
  ///
  /// In en, this message translates to:
  /// **'{enabled} collecting, {needs} need configuration, {error} failing'**
  String integCounts(int enabled, int needs, int error);

  /// No description provided for @navProfiles.
  ///
  /// In en, this message translates to:
  /// **'Profiling'**
  String get navProfiles;

  /// No description provided for @profilesEmpty.
  ///
  /// In en, this message translates to:
  /// **'Nothing has been profiled in the window.'**
  String get profilesEmpty;

  /// No description provided for @profilesSearch.
  ///
  /// In en, this message translates to:
  /// **'Search services and types'**
  String get profilesSearch;

  /// No description provided for @profileSamples.
  ///
  /// In en, this message translates to:
  /// **'{count} samples'**
  String profileSamples(int count);

  /// No description provided for @profileFunctions.
  ///
  /// In en, this message translates to:
  /// **'By self time'**
  String get profileFunctions;

  /// No description provided for @profileNoFunctions.
  ///
  /// In en, this message translates to:
  /// **'No function carries any of this profile.'**
  String get profileNoFunctions;

  /// No description provided for @profileShare.
  ///
  /// In en, this message translates to:
  /// **'{percent}%'**
  String profileShare(String percent);

  /// No description provided for @profileOfShown.
  ///
  /// In en, this message translates to:
  /// **'Shares are of the rows shown, not of the whole window.'**
  String get profileOfShown;

  /// No description provided for @navAddData.
  ///
  /// In en, this message translates to:
  /// **'Add data'**
  String get navAddData;

  /// No description provided for @addDataOtlpHttp.
  ///
  /// In en, this message translates to:
  /// **'OTLP over HTTP'**
  String get addDataOtlpHttp;

  /// No description provided for @addDataOtlpGrpc.
  ///
  /// In en, this message translates to:
  /// **'OTLP over gRPC'**
  String get addDataOtlpGrpc;

  /// No description provided for @addDataCopied.
  ///
  /// In en, this message translates to:
  /// **'Copied'**
  String get addDataCopied;

  /// No description provided for @addDataVersions.
  ///
  /// In en, this message translates to:
  /// **'Versions'**
  String get addDataVersions;

  /// No description provided for @addDataServer.
  ///
  /// In en, this message translates to:
  /// **'Server {version}'**
  String addDataServer(String version);

  /// No description provided for @addDataAgent.
  ///
  /// In en, this message translates to:
  /// **'Agents pinned to {version} ({channel})'**
  String addDataAgent(String version, String channel);

  /// No description provided for @addDataAgentDev.
  ///
  /// In en, this message translates to:
  /// **'A development build; the commands pin nothing.'**
  String get addDataAgentDev;

  /// No description provided for @addDataBrowser.
  ///
  /// In en, this message translates to:
  /// **'Browser data'**
  String get addDataBrowser;

  /// No description provided for @addDataCorsOn.
  ///
  /// In en, this message translates to:
  /// **'Allowed from: {origins}'**
  String addDataCorsOn(String origins);

  /// No description provided for @addDataCorsOff.
  ///
  /// In en, this message translates to:
  /// **'Not configured, so a browser cannot send to this server.'**
  String get addDataCorsOff;

  /// No description provided for @addDataSourcesOnWeb.
  ///
  /// In en, this message translates to:
  /// **'The data sources and their install commands are on the web; this screen has what you need to point something at this server.'**
  String get addDataSourcesOnWeb;

  /// No description provided for @addDataEndpointDerived.
  ///
  /// In en, this message translates to:
  /// **'Derived, not configured — check it is reachable from outside.'**
  String get addDataEndpointDerived;

  /// No description provided for @onboardingForbidden.
  ///
  /// In en, this message translates to:
  /// **'Your role does not allow reading this.'**
  String get onboardingForbidden;

  /// No description provided for @hostRuns.
  ///
  /// In en, this message translates to:
  /// **'Running here'**
  String get hostRuns;

  /// No description provided for @hostNoServices.
  ///
  /// In en, this message translates to:
  /// **'The agent has not reported a snapshot for this host yet.'**
  String get hostNoServices;

  /// No description provided for @hostServicesFailed.
  ///
  /// In en, this message translates to:
  /// **'What runs here could not be read: {detail}'**
  String hostServicesFailed(String detail);

  /// No description provided for @hostNothingFound.
  ///
  /// In en, this message translates to:
  /// **'The agent found nothing it recognises.'**
  String get hostNothingFound;

  /// No description provided for @hostCpu.
  ///
  /// In en, this message translates to:
  /// **'CPU'**
  String get hostCpu;

  /// No description provided for @hostMemory.
  ///
  /// In en, this message translates to:
  /// **'Memory'**
  String get hostMemory;

  /// No description provided for @hostDisk.
  ///
  /// In en, this message translates to:
  /// **'Disk'**
  String get hostDisk;

  /// No description provided for @hostLoad.
  ///
  /// In en, this message translates to:
  /// **'Load'**
  String get hostLoad;

  /// No description provided for @hostAgent.
  ///
  /// In en, this message translates to:
  /// **'Agent {version}'**
  String hostAgent(String version);

  /// No description provided for @hostAttributes.
  ///
  /// In en, this message translates to:
  /// **'Resource attributes'**
  String get hostAttributes;

  /// No description provided for @containerCpu.
  ///
  /// In en, this message translates to:
  /// **'CPU'**
  String get containerCpu;

  /// No description provided for @containerMemory.
  ///
  /// In en, this message translates to:
  /// **'Memory'**
  String get containerMemory;

  /// No description provided for @containerNetwork.
  ///
  /// In en, this message translates to:
  /// **'Network'**
  String get containerNetwork;

  /// No description provided for @containerDisk.
  ///
  /// In en, this message translates to:
  /// **'Block I/O'**
  String get containerDisk;

  /// No description provided for @containerNoSeries.
  ///
  /// In en, this message translates to:
  /// **'Nothing was sampled in the window.'**
  String get containerNoSeries;

  /// No description provided for @containerSeriesFailed.
  ///
  /// In en, this message translates to:
  /// **'The charts could not be read: {detail}'**
  String containerSeriesFailed(String detail);

  /// No description provided for @containerNoLimit.
  ///
  /// In en, this message translates to:
  /// **'No memory limit, so there is no share to show.'**
  String get containerNoLimit;

  /// No description provided for @containerRestarts.
  ///
  /// In en, this message translates to:
  /// **'{count} restarts'**
  String containerRestarts(int count);

  /// No description provided for @containerImage.
  ///
  /// In en, this message translates to:
  /// **'Image'**
  String get containerImage;

  /// No description provided for @containerAttributes.
  ///
  /// In en, this message translates to:
  /// **'Attributes'**
  String get containerAttributes;

  /// No description provided for @containerOn.
  ///
  /// In en, this message translates to:
  /// **'on {host}'**
  String containerOn(String host);

  /// No description provided for @containerRxTx.
  ///
  /// In en, this message translates to:
  /// **'in / out'**
  String get containerRxTx;

  /// No description provided for @containerReadWrite.
  ///
  /// In en, this message translates to:
  /// **'read / write'**
  String get containerReadWrite;

  /// No description provided for @podContainers.
  ///
  /// In en, this message translates to:
  /// **'Containers'**
  String get podContainers;

  /// No description provided for @podEvents.
  ///
  /// In en, this message translates to:
  /// **'Events'**
  String get podEvents;

  /// No description provided for @podNoEvents.
  ///
  /// In en, this message translates to:
  /// **'No event about this pod.'**
  String get podNoEvents;

  /// No description provided for @podEventsFailed.
  ///
  /// In en, this message translates to:
  /// **'The events could not be read: {detail}'**
  String podEventsFailed(String detail);

  /// No description provided for @podLabels.
  ///
  /// In en, this message translates to:
  /// **'Labels'**
  String get podLabels;

  /// No description provided for @podServices.
  ///
  /// In en, this message translates to:
  /// **'Services'**
  String get podServices;

  /// No description provided for @podRestartsLabel.
  ///
  /// In en, this message translates to:
  /// **'Restarts'**
  String get podRestartsLabel;

  /// No description provided for @podNode.
  ///
  /// In en, this message translates to:
  /// **'Node'**
  String get podNode;

  /// No description provided for @podReady.
  ///
  /// In en, this message translates to:
  /// **'ready'**
  String get podReady;

  /// No description provided for @podNotReady.
  ///
  /// In en, this message translates to:
  /// **'not ready'**
  String get podNotReady;

  /// No description provided for @podEventCount.
  ///
  /// In en, this message translates to:
  /// **'{count}×'**
  String podEventCount(int count);

  /// No description provided for @podCpu.
  ///
  /// In en, this message translates to:
  /// **'CPU'**
  String get podCpu;

  /// No description provided for @podMemory.
  ///
  /// In en, this message translates to:
  /// **'Working set'**
  String get podMemory;

  /// No description provided for @navRules.
  ///
  /// In en, this message translates to:
  /// **'Rules'**
  String get navRules;

  /// No description provided for @rulesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No alert rule.'**
  String get rulesEmpty;

  /// No description provided for @rulesSearch.
  ///
  /// In en, this message translates to:
  /// **'Search rules'**
  String get rulesSearch;

  /// No description provided for @ruleFiring.
  ///
  /// In en, this message translates to:
  /// **'firing'**
  String get ruleFiring;

  /// No description provided for @rulePending.
  ///
  /// In en, this message translates to:
  /// **'pending'**
  String get rulePending;

  /// No description provided for @ruleOk.
  ///
  /// In en, this message translates to:
  /// **'ok'**
  String get ruleOk;

  /// No description provided for @ruleError.
  ///
  /// In en, this message translates to:
  /// **'error'**
  String get ruleError;

  /// No description provided for @ruleDisabled.
  ///
  /// In en, this message translates to:
  /// **'off'**
  String get ruleDisabled;

  /// No description provided for @ruleOpenIncidents.
  ///
  /// In en, this message translates to:
  /// **'{count} open'**
  String ruleOpenIncidents(int count);

  /// No description provided for @ruleEvery.
  ///
  /// In en, this message translates to:
  /// **'every {seconds}s'**
  String ruleEvery(int seconds);

  /// No description provided for @ruleDisableTitle.
  ///
  /// In en, this message translates to:
  /// **'Turn this rule off?'**
  String get ruleDisableTitle;

  /// No description provided for @ruleDisableBody.
  ///
  /// In en, this message translates to:
  /// **'It will stop evaluating, and its {count} open incidents are resolved as well. Anything it is paging about now stops being tracked.'**
  String ruleDisableBody(int count);

  /// No description provided for @ruleDisableBodyNone.
  ///
  /// In en, this message translates to:
  /// **'It will stop evaluating until someone turns it back on.'**
  String get ruleDisableBodyNone;

  /// No description provided for @ruleDisableConfirm.
  ///
  /// In en, this message translates to:
  /// **'Turn off'**
  String get ruleDisableConfirm;

  /// No description provided for @ruleEnableTitle.
  ///
  /// In en, this message translates to:
  /// **'Turn this rule back on?'**
  String get ruleEnableTitle;

  /// No description provided for @ruleEnableConfirm.
  ///
  /// In en, this message translates to:
  /// **'Turn on'**
  String get ruleEnableConfirm;

  /// No description provided for @ruleCancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get ruleCancel;

  /// No description provided for @ruleCheckAnomalySamples.
  ///
  /// In en, this message translates to:
  /// **'This lookback gives only {count} baseline samples.'**
  String ruleCheckAnomalySamples(int count);

  /// No description provided for @ruleCheckAnomalySeason.
  ///
  /// In en, this message translates to:
  /// **'The window must divide the season evenly (an hour, a day or a week).'**
  String get ruleCheckAnomalySeason;

  /// No description provided for @ruleCheckFilterValues.
  ///
  /// In en, this message translates to:
  /// **'Enter at least one value.'**
  String get ruleCheckFilterValues;

  /// No description provided for @ruleCheckLabelKey.
  ///
  /// In en, this message translates to:
  /// **'Use letters, digits, dots, dashes and underscores.'**
  String get ruleCheckLabelKey;

  /// No description provided for @ruleCheckNumber.
  ///
  /// In en, this message translates to:
  /// **'Enter a number.'**
  String get ruleCheckNumber;

  /// No description provided for @ruleCheckOqlQuery.
  ///
  /// In en, this message translates to:
  /// **'This query cannot be used in an alert rule (see below).'**
  String get ruleCheckOqlQuery;

  /// No description provided for @ruleCheckRange.
  ///
  /// In en, this message translates to:
  /// **'Must be between {min} and {max}.'**
  String ruleCheckRange(String min, String max);

  /// No description provided for @ruleCheckRecoverySide.
  ///
  /// In en, this message translates to:
  /// **'Must not be on the breaching side of the threshold.'**
  String get ruleCheckRecoverySide;

  /// No description provided for @ruleCheckRenotify.
  ///
  /// In en, this message translates to:
  /// **'0 (never) or between 5 minutes and 7 days.'**
  String get ruleCheckRenotify;

  /// No description provided for @ruleCheckRequired.
  ///
  /// In en, this message translates to:
  /// **'Required.'**
  String get ruleCheckRequired;

  /// No description provided for @ruleCheckUrl.
  ///
  /// In en, this message translates to:
  /// **'Enter an http(s) URL.'**
  String get ruleCheckUrl;

  /// No description provided for @ruleDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'“{name}” stops evaluating for good, and its open incidents are resolved.'**
  String ruleDeleteBody(String name);

  /// No description provided for @ruleDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete this rule?'**
  String get ruleDeleteTitle;

  /// No description provided for @ruleFormAddChannel.
  ///
  /// In en, this message translates to:
  /// **'Add a channel'**
  String get ruleFormAddChannel;

  /// No description provided for @ruleFormAddFilter.
  ///
  /// In en, this message translates to:
  /// **'Add filter'**
  String get ruleFormAddFilter;

  /// No description provided for @ruleFormAddLabel.
  ///
  /// In en, this message translates to:
  /// **'Add label'**
  String get ruleFormAddLabel;

  /// No description provided for @ruleFormAggregation.
  ///
  /// In en, this message translates to:
  /// **'Aggregation'**
  String get ruleFormAggregation;

  /// No description provided for @ruleFormAggregationsAvg.
  ///
  /// In en, this message translates to:
  /// **'average'**
  String get ruleFormAggregationsAvg;

  /// No description provided for @ruleFormAggregationsCount.
  ///
  /// In en, this message translates to:
  /// **'count'**
  String get ruleFormAggregationsCount;

  /// No description provided for @ruleFormAggregationsLast.
  ///
  /// In en, this message translates to:
  /// **'last'**
  String get ruleFormAggregationsLast;

  /// No description provided for @ruleFormAggregationsMax.
  ///
  /// In en, this message translates to:
  /// **'maximum'**
  String get ruleFormAggregationsMax;

  /// No description provided for @ruleFormAggregationsMin.
  ///
  /// In en, this message translates to:
  /// **'minimum'**
  String get ruleFormAggregationsMin;

  /// No description provided for @ruleFormAggregationsP50.
  ///
  /// In en, this message translates to:
  /// **'p50'**
  String get ruleFormAggregationsP50;

  /// No description provided for @ruleFormAggregationsP95.
  ///
  /// In en, this message translates to:
  /// **'p95'**
  String get ruleFormAggregationsP95;

  /// No description provided for @ruleFormAggregationsP99.
  ///
  /// In en, this message translates to:
  /// **'p99'**
  String get ruleFormAggregationsP99;

  /// No description provided for @ruleFormAggregationsRate.
  ///
  /// In en, this message translates to:
  /// **'rate per second'**
  String get ruleFormAggregationsRate;

  /// No description provided for @ruleFormAggregationsSum.
  ///
  /// In en, this message translates to:
  /// **'sum'**
  String get ruleFormAggregationsSum;

  /// No description provided for @ruleFormAnomalyHint.
  ///
  /// In en, this message translates to:
  /// **'The baseline is the median of the same seasonal slot over the lookback. The value is the deviation divided by the band, so the rule fires at 1 — exactly the sensitivity in standard deviations away from normal.'**
  String get ruleFormAnomalyHint;

  /// No description provided for @ruleFormAnomalyPreviewHint.
  ///
  /// In en, this message translates to:
  /// **'The chart shows the deviation, not the raw signal: the line at 1 is the edge of the baseline band.'**
  String get ruleFormAnomalyPreviewHint;

  /// No description provided for @ruleFormAnomalySignalsApm.
  ///
  /// In en, this message translates to:
  /// **'APM service'**
  String get ruleFormAnomalySignalsApm;

  /// No description provided for @ruleFormAnomalySignalsMetric.
  ///
  /// In en, this message translates to:
  /// **'metric'**
  String get ruleFormAnomalySignalsMetric;

  /// No description provided for @ruleFormAnySeverity.
  ///
  /// In en, this message translates to:
  /// **'any'**
  String get ruleFormAnySeverity;

  /// No description provided for @ruleFormApmMetric.
  ///
  /// In en, this message translates to:
  /// **'APM metric'**
  String get ruleFormApmMetric;

  /// No description provided for @ruleFormApmMetricsApdex.
  ///
  /// In en, this message translates to:
  /// **'Apdex'**
  String get ruleFormApmMetricsApdex;

  /// No description provided for @ruleFormApmMetricsAvgMs.
  ///
  /// In en, this message translates to:
  /// **'average latency (ms)'**
  String get ruleFormApmMetricsAvgMs;

  /// No description provided for @ruleFormApmMetricsErrorRate.
  ///
  /// In en, this message translates to:
  /// **'error rate'**
  String get ruleFormApmMetricsErrorRate;

  /// No description provided for @ruleFormApmMetricsErrors.
  ///
  /// In en, this message translates to:
  /// **'errors'**
  String get ruleFormApmMetricsErrors;

  /// No description provided for @ruleFormApmMetricsP50Ms.
  ///
  /// In en, this message translates to:
  /// **'p50 latency (ms)'**
  String get ruleFormApmMetricsP50Ms;

  /// No description provided for @ruleFormApmMetricsP95Ms.
  ///
  /// In en, this message translates to:
  /// **'p95 latency (ms)'**
  String get ruleFormApmMetricsP95Ms;

  /// No description provided for @ruleFormApmMetricsP99Ms.
  ///
  /// In en, this message translates to:
  /// **'p99 latency (ms)'**
  String get ruleFormApmMetricsP99Ms;

  /// No description provided for @ruleFormApmMetricsThroughput.
  ///
  /// In en, this message translates to:
  /// **'throughput (requests/min)'**
  String get ruleFormApmMetricsThroughput;

  /// No description provided for @ruleFormAuto.
  ///
  /// In en, this message translates to:
  /// **'automatic'**
  String get ruleFormAuto;

  /// No description provided for @ruleFormChangeCategory.
  ///
  /// In en, this message translates to:
  /// **'What to watch'**
  String get ruleFormChangeCategory;

  /// No description provided for @ruleFormChangeHint.
  ///
  /// In en, this message translates to:
  /// **'Fires once for each change the comparison of two inventory snapshots records, and resolves when it leaves the window. The agent takes a snapshot every hour and when ports, packages or units change.'**
  String get ruleFormChangeHint;

  /// No description provided for @ruleFormChangeKinds.
  ///
  /// In en, this message translates to:
  /// **'Kinds of change'**
  String get ruleFormChangeKinds;

  /// No description provided for @ruleFormChannelDisabled.
  ///
  /// In en, this message translates to:
  /// **'disabled'**
  String get ruleFormChannelDisabled;

  /// No description provided for @ruleFormChannels.
  ///
  /// In en, this message translates to:
  /// **'Notification channels'**
  String get ruleFormChannels;

  /// No description provided for @ruleFormCreate.
  ///
  /// In en, this message translates to:
  /// **'Create rule'**
  String get ruleFormCreate;

  /// No description provided for @ruleFormDescription.
  ///
  /// In en, this message translates to:
  /// **'Description'**
  String get ruleFormDescription;

  /// No description provided for @ruleFormDimensions.
  ///
  /// In en, this message translates to:
  /// **'Attribute dimensions'**
  String get ruleFormDimensions;

  /// No description provided for @ruleFormDimensionsHint.
  ///
  /// In en, this message translates to:
  /// **'Comma-separated, e.g. attr.cpu.mode, resource.env'**
  String get ruleFormDimensionsHint;

  /// No description provided for @ruleFormDirection.
  ///
  /// In en, this message translates to:
  /// **'Alert when the signal is'**
  String get ruleFormDirection;

  /// No description provided for @ruleFormDirectionsBoth.
  ///
  /// In en, this message translates to:
  /// **'outside the band'**
  String get ruleFormDirectionsBoth;

  /// No description provided for @ruleFormDirectionsLower.
  ///
  /// In en, this message translates to:
  /// **'below the band'**
  String get ruleFormDirectionsLower;

  /// No description provided for @ruleFormDirectionsUpper.
  ///
  /// In en, this message translates to:
  /// **'above the band'**
  String get ruleFormDirectionsUpper;

  /// No description provided for @ruleFormEditTitle.
  ///
  /// In en, this message translates to:
  /// **'Edit alert rule'**
  String get ruleFormEditTitle;

  /// No description provided for @ruleFormEnabled.
  ///
  /// In en, this message translates to:
  /// **'Enabled'**
  String get ruleFormEnabled;

  /// No description provided for @ruleFormEnvironment.
  ///
  /// In en, this message translates to:
  /// **'Environment'**
  String get ruleFormEnvironment;

  /// No description provided for @ruleFormEnvironmentHint.
  ///
  /// In en, this message translates to:
  /// **'Empty = all environments'**
  String get ruleFormEnvironmentHint;

  /// No description provided for @ruleFormErrorEventHint.
  ///
  /// In en, this message translates to:
  /// **'An incident opens per error group when the event is detected; \"for at least\" does not apply.'**
  String get ruleFormErrorEventHint;

  /// No description provided for @ruleFormErrorMatch.
  ///
  /// In en, this message translates to:
  /// **'Error type or message contains'**
  String get ruleFormErrorMatch;

  /// No description provided for @ruleFormEvent.
  ///
  /// In en, this message translates to:
  /// **'Event'**
  String get ruleFormEvent;

  /// No description provided for @ruleFormEventHint.
  ///
  /// In en, this message translates to:
  /// **'Event rules open an incident when the change is detected; \"for at least\" does not apply.'**
  String get ruleFormEventHint;

  /// No description provided for @ruleFormEventsNewGroup.
  ///
  /// In en, this message translates to:
  /// **'a new error group appeared'**
  String get ruleFormEventsNewGroup;

  /// No description provided for @ruleFormEventsPortOpened.
  ///
  /// In en, this message translates to:
  /// **'a new listening port opened'**
  String get ruleFormEventsPortOpened;

  /// No description provided for @ruleFormEventsRegressed.
  ///
  /// In en, this message translates to:
  /// **'a resolved error group regressed'**
  String get ruleFormEventsRegressed;

  /// No description provided for @ruleFormEventsServiceDisappeared.
  ///
  /// In en, this message translates to:
  /// **'a discovered service disappeared'**
  String get ruleFormEventsServiceDisappeared;

  /// No description provided for @ruleFormFieldsAttr.
  ///
  /// In en, this message translates to:
  /// **'attribute'**
  String get ruleFormFieldsAttr;

  /// No description provided for @ruleFormFieldsHostId.
  ///
  /// In en, this message translates to:
  /// **'host id'**
  String get ruleFormFieldsHostId;

  /// No description provided for @ruleFormFieldsHostName.
  ///
  /// In en, this message translates to:
  /// **'host name'**
  String get ruleFormFieldsHostName;

  /// No description provided for @ruleFormFieldsResource.
  ///
  /// In en, this message translates to:
  /// **'resource attribute'**
  String get ruleFormFieldsResource;

  /// No description provided for @ruleFormFieldsServiceName.
  ///
  /// In en, this message translates to:
  /// **'service name'**
  String get ruleFormFieldsServiceName;

  /// No description provided for @ruleFormFilterField.
  ///
  /// In en, this message translates to:
  /// **'Field'**
  String get ruleFormFilterField;

  /// No description provided for @ruleFormFilterKey.
  ///
  /// In en, this message translates to:
  /// **'Attribute key'**
  String get ruleFormFilterKey;

  /// No description provided for @ruleFormFilterOp.
  ///
  /// In en, this message translates to:
  /// **'Operator'**
  String get ruleFormFilterOp;

  /// No description provided for @ruleFormFilterValues.
  ///
  /// In en, this message translates to:
  /// **'Values'**
  String get ruleFormFilterValues;

  /// No description provided for @ruleFormFilterValuesHint.
  ///
  /// In en, this message translates to:
  /// **'Comma-separated for in / not in'**
  String get ruleFormFilterValuesHint;

  /// No description provided for @ruleFormFilters.
  ///
  /// In en, this message translates to:
  /// **'Filters'**
  String get ruleFormFilters;

  /// No description provided for @ruleFormFixErrors.
  ///
  /// In en, this message translates to:
  /// **'Fix the highlighted fields.'**
  String get ruleFormFixErrors;

  /// No description provided for @ruleFormFlapping.
  ///
  /// In en, this message translates to:
  /// **'Flapping protection'**
  String get ruleFormFlapping;

  /// No description provided for @ruleFormFlappingHint.
  ///
  /// In en, this message translates to:
  /// **'A signal that fires this often keeps its incident open until it has been calm for the hold time'**
  String get ruleFormFlappingHint;

  /// No description provided for @ruleFormFlappingHold.
  ///
  /// In en, this message translates to:
  /// **'Hold recovery'**
  String get ruleFormFlappingHold;

  /// No description provided for @ruleFormFlappingTransitions.
  ///
  /// In en, this message translates to:
  /// **'Openings'**
  String get ruleFormFlappingTransitions;

  /// No description provided for @ruleFormFlappingWindow.
  ///
  /// In en, this message translates to:
  /// **'Within'**
  String get ruleFormFlappingWindow;

  /// No description provided for @ruleFormFor.
  ///
  /// In en, this message translates to:
  /// **'For at least'**
  String get ruleFormFor;

  /// No description provided for @ruleFormForHint.
  ///
  /// In en, this message translates to:
  /// **'The condition must hold this long before an incident opens'**
  String get ruleFormForHint;

  /// No description provided for @ruleFormGroupBy.
  ///
  /// In en, this message translates to:
  /// **'One series per'**
  String get ruleFormGroupBy;

  /// No description provided for @ruleFormGroupEnvironment.
  ///
  /// In en, this message translates to:
  /// **'environment'**
  String get ruleFormGroupEnvironment;

  /// No description provided for @ruleFormGroupHost.
  ///
  /// In en, this message translates to:
  /// **'host'**
  String get ruleFormGroupHost;

  /// No description provided for @ruleFormGroupNamespace.
  ///
  /// In en, this message translates to:
  /// **'namespace'**
  String get ruleFormGroupNamespace;

  /// No description provided for @ruleFormGroupService.
  ///
  /// In en, this message translates to:
  /// **'service'**
  String get ruleFormGroupService;

  /// No description provided for @ruleFormGroupTransaction.
  ///
  /// In en, this message translates to:
  /// **'transaction'**
  String get ruleFormGroupTransaction;

  /// No description provided for @ruleFormInterval.
  ///
  /// In en, this message translates to:
  /// **'Evaluate every'**
  String get ruleFormInterval;

  /// No description provided for @ruleFormKeyPattern.
  ///
  /// In en, this message translates to:
  /// **'Item key'**
  String get ruleFormKeyPattern;

  /// No description provided for @ruleFormKeyPatternHint.
  ///
  /// In en, this message translates to:
  /// **'Text in the key, for example ssh. With * for any text it has to match the whole key. Empty is every item.'**
  String get ruleFormKeyPatternHint;

  /// No description provided for @ruleFormLabelKey.
  ///
  /// In en, this message translates to:
  /// **'Label key {n}'**
  String ruleFormLabelKey(String n);

  /// No description provided for @ruleFormLabelValue.
  ///
  /// In en, this message translates to:
  /// **'Label value {n}'**
  String ruleFormLabelValue(String n);

  /// No description provided for @ruleFormLabels.
  ///
  /// In en, this message translates to:
  /// **'Labels'**
  String get ruleFormLabels;

  /// No description provided for @ruleFormLookback.
  ///
  /// In en, this message translates to:
  /// **'Expected within'**
  String get ruleFormLookback;

  /// No description provided for @ruleFormLookbackDays.
  ///
  /// In en, this message translates to:
  /// **'Baseline lookback (days)'**
  String get ruleFormLookbackDays;

  /// No description provided for @ruleFormMatch.
  ///
  /// In en, this message translates to:
  /// **'Item key contains'**
  String get ruleFormMatch;

  /// No description provided for @ruleFormMetric.
  ///
  /// In en, this message translates to:
  /// **'Metric'**
  String get ruleFormMetric;

  /// No description provided for @ruleFormMetricPick.
  ///
  /// In en, this message translates to:
  /// **'Type a name, or pick one of the metrics reported in the last 24 hours'**
  String get ruleFormMetricPick;

  /// No description provided for @ruleFormMinCount.
  ///
  /// In en, this message translates to:
  /// **'Minimum occurrences in the window'**
  String get ruleFormMinCount;

  /// No description provided for @ruleFormMinDeviation.
  ///
  /// In en, this message translates to:
  /// **'Minimum deviation'**
  String get ruleFormMinDeviation;

  /// No description provided for @ruleFormMinDeviationHint.
  ///
  /// In en, this message translates to:
  /// **'Absolute change below which nothing alerts (0 = off)'**
  String get ruleFormMinDeviationHint;

  /// No description provided for @ruleFormMinRequests.
  ///
  /// In en, this message translates to:
  /// **'Minimum requests in the window'**
  String get ruleFormMinRequests;

  /// No description provided for @ruleFormMinSamples.
  ///
  /// In en, this message translates to:
  /// **'Minimum baseline samples'**
  String get ruleFormMinSamples;

  /// No description provided for @ruleFormMissingBreach.
  ///
  /// In en, this message translates to:
  /// **'treat as breaching'**
  String get ruleFormMissingBreach;

  /// No description provided for @ruleFormMissingData.
  ///
  /// In en, this message translates to:
  /// **'When data is missing'**
  String get ruleFormMissingData;

  /// No description provided for @ruleFormMissingKeep.
  ///
  /// In en, this message translates to:
  /// **'keep the current state'**
  String get ruleFormMissingKeep;

  /// No description provided for @ruleFormMissingOk.
  ///
  /// In en, this message translates to:
  /// **'treat as recovered'**
  String get ruleFormMissingOk;

  /// No description provided for @ruleFormName.
  ///
  /// In en, this message translates to:
  /// **'Name of the rule'**
  String get ruleFormName;

  /// No description provided for @ruleFormNewTitle.
  ///
  /// In en, this message translates to:
  /// **'New rule'**
  String get ruleFormNewTitle;

  /// No description provided for @ruleFormNoChannels.
  ///
  /// In en, this message translates to:
  /// **'No channels yet. Admins create them under Channels.'**
  String get ruleFormNoChannels;

  /// No description provided for @ruleFormNoChannelsYet.
  ///
  /// In en, this message translates to:
  /// **'No channels yet. Add one here; the rule stays as it is.'**
  String get ruleFormNoChannelsYet;

  /// No description provided for @ruleFormOperator.
  ///
  /// In en, this message translates to:
  /// **'Alert when value is'**
  String get ruleFormOperator;

  /// No description provided for @ruleFormOperatorsGt.
  ///
  /// In en, this message translates to:
  /// **'above'**
  String get ruleFormOperatorsGt;

  /// No description provided for @ruleFormOperatorsGte.
  ///
  /// In en, this message translates to:
  /// **'at or above'**
  String get ruleFormOperatorsGte;

  /// No description provided for @ruleFormOperatorsLt.
  ///
  /// In en, this message translates to:
  /// **'below'**
  String get ruleFormOperatorsLt;

  /// No description provided for @ruleFormOperatorsLte.
  ///
  /// In en, this message translates to:
  /// **'at or below'**
  String get ruleFormOperatorsLte;

  /// No description provided for @ruleFormOpsContains.
  ///
  /// In en, this message translates to:
  /// **'contains'**
  String get ruleFormOpsContains;

  /// No description provided for @ruleFormOpsEq.
  ///
  /// In en, this message translates to:
  /// **'equals'**
  String get ruleFormOpsEq;

  /// No description provided for @ruleFormOpsIn.
  ///
  /// In en, this message translates to:
  /// **'in'**
  String get ruleFormOpsIn;

  /// No description provided for @ruleFormOpsNeq.
  ///
  /// In en, this message translates to:
  /// **'not equals'**
  String get ruleFormOpsNeq;

  /// No description provided for @ruleFormOpsNotIn.
  ///
  /// In en, this message translates to:
  /// **'not in'**
  String get ruleFormOpsNotIn;

  /// No description provided for @ruleFormOqlQuery.
  ///
  /// In en, this message translates to:
  /// **'OQL query'**
  String get ruleFormOqlQuery;

  /// No description provided for @ruleFormOqlQueryHint.
  ///
  /// In en, this message translates to:
  /// **'Exactly one column; FACET attributes become series. The window replaces SINCE/UNTIL.'**
  String get ruleFormOqlQueryHint;

  /// No description provided for @ruleFormQuery.
  ///
  /// In en, this message translates to:
  /// **'Log text contains'**
  String get ruleFormQuery;

  /// No description provided for @ruleFormRecoveryFor.
  ///
  /// In en, this message translates to:
  /// **'Recovered for at least'**
  String get ruleFormRecoveryFor;

  /// No description provided for @ruleFormRecoveryHint.
  ///
  /// In en, this message translates to:
  /// **'Empty = the threshold (hysteresis off)'**
  String get ruleFormRecoveryHint;

  /// No description provided for @ruleFormRecoveryThreshold.
  ///
  /// In en, this message translates to:
  /// **'Recovery threshold'**
  String get ruleFormRecoveryThreshold;

  /// No description provided for @ruleFormRemoveFilter.
  ///
  /// In en, this message translates to:
  /// **'Remove filter {n}'**
  String ruleFormRemoveFilter(String n);

  /// No description provided for @ruleFormRemoveLabel.
  ///
  /// In en, this message translates to:
  /// **'Remove label {n}'**
  String ruleFormRemoveLabel(String n);

  /// No description provided for @ruleFormRenotify.
  ///
  /// In en, this message translates to:
  /// **'Re-notify every'**
  String get ruleFormRenotify;

  /// No description provided for @ruleFormRenotifyHint.
  ///
  /// In en, this message translates to:
  /// **'0 = never; stops when acknowledged'**
  String get ruleFormRenotifyHint;

  /// No description provided for @ruleFormRunbook.
  ///
  /// In en, this message translates to:
  /// **'Runbook URL'**
  String get ruleFormRunbook;

  /// No description provided for @ruleFormSave.
  ///
  /// In en, this message translates to:
  /// **'Save rule'**
  String get ruleFormSave;

  /// No description provided for @ruleFormSaved.
  ///
  /// In en, this message translates to:
  /// **'The rule is saved.'**
  String get ruleFormSaved;

  /// No description provided for @ruleFormSeasonalitiesDaily.
  ///
  /// In en, this message translates to:
  /// **'daily'**
  String get ruleFormSeasonalitiesDaily;

  /// No description provided for @ruleFormSeasonalitiesHourly.
  ///
  /// In en, this message translates to:
  /// **'hourly'**
  String get ruleFormSeasonalitiesHourly;

  /// No description provided for @ruleFormSeasonalitiesNone.
  ///
  /// In en, this message translates to:
  /// **'none (recent history)'**
  String get ruleFormSeasonalitiesNone;

  /// No description provided for @ruleFormSeasonalitiesWeekly.
  ///
  /// In en, this message translates to:
  /// **'weekly'**
  String get ruleFormSeasonalitiesWeekly;

  /// No description provided for @ruleFormSeasonality.
  ///
  /// In en, this message translates to:
  /// **'Seasonality'**
  String get ruleFormSeasonality;

  /// No description provided for @ruleFormSectionsCondition.
  ///
  /// In en, this message translates to:
  /// **'Condition'**
  String get ruleFormSectionsCondition;

  /// No description provided for @ruleFormSectionsEvaluation.
  ///
  /// In en, this message translates to:
  /// **'Evaluation'**
  String get ruleFormSectionsEvaluation;

  /// No description provided for @ruleFormSectionsNotifications.
  ///
  /// In en, this message translates to:
  /// **'Notifications'**
  String get ruleFormSectionsNotifications;

  /// No description provided for @ruleFormSensitivity.
  ///
  /// In en, this message translates to:
  /// **'Sensitivity (σ)'**
  String get ruleFormSensitivity;

  /// No description provided for @ruleFormSensitivityHint.
  ///
  /// In en, this message translates to:
  /// **'Half the band width in standard deviations; 3 is a good start'**
  String get ruleFormSensitivityHint;

  /// No description provided for @ruleFormSeriesAggregation.
  ///
  /// In en, this message translates to:
  /// **'Across series'**
  String get ruleFormSeriesAggregation;

  /// No description provided for @ruleFormSeriesAggregationsAvg.
  ///
  /// In en, this message translates to:
  /// **'average'**
  String get ruleFormSeriesAggregationsAvg;

  /// No description provided for @ruleFormSeriesAggregationsMax.
  ///
  /// In en, this message translates to:
  /// **'maximum'**
  String get ruleFormSeriesAggregationsMax;

  /// No description provided for @ruleFormSeriesAggregationsMin.
  ///
  /// In en, this message translates to:
  /// **'minimum'**
  String get ruleFormSeriesAggregationsMin;

  /// No description provided for @ruleFormSeriesAggregationsSum.
  ///
  /// In en, this message translates to:
  /// **'sum'**
  String get ruleFormSeriesAggregationsSum;

  /// No description provided for @ruleFormServiceName.
  ///
  /// In en, this message translates to:
  /// **'Service'**
  String get ruleFormServiceName;

  /// No description provided for @ruleFormServiceNameAllHint.
  ///
  /// In en, this message translates to:
  /// **'Empty = every service'**
  String get ruleFormServiceNameAllHint;

  /// No description provided for @ruleFormSeverity.
  ///
  /// In en, this message translates to:
  /// **'How bad is it?'**
  String get ruleFormSeverity;

  /// No description provided for @ruleFormSeverityMin.
  ///
  /// In en, this message translates to:
  /// **'Minimum severity'**
  String get ruleFormSeverityMin;

  /// No description provided for @ruleFormSignal.
  ///
  /// In en, this message translates to:
  /// **'Signal'**
  String get ruleFormSignal;

  /// No description provided for @ruleFormSignalsHost.
  ///
  /// In en, this message translates to:
  /// **'host (any telemetry)'**
  String get ruleFormSignalsHost;

  /// No description provided for @ruleFormSignalsLog.
  ///
  /// In en, this message translates to:
  /// **'logs'**
  String get ruleFormSignalsLog;

  /// No description provided for @ruleFormSignalsMetric.
  ///
  /// In en, this message translates to:
  /// **'metric'**
  String get ruleFormSignalsMetric;

  /// No description provided for @ruleFormThreshold.
  ///
  /// In en, this message translates to:
  /// **'Threshold'**
  String get ruleFormThreshold;

  /// No description provided for @ruleFormTransactionHint.
  ///
  /// In en, this message translates to:
  /// **'Empty = all transactions'**
  String get ruleFormTransactionHint;

  /// No description provided for @ruleFormTransactionName.
  ///
  /// In en, this message translates to:
  /// **'Transaction'**
  String get ruleFormTransactionName;

  /// No description provided for @ruleFormType.
  ///
  /// In en, this message translates to:
  /// **'Rule type'**
  String get ruleFormType;

  /// No description provided for @ruleFormUnexplainedOnly.
  ///
  /// In en, this message translates to:
  /// **'Leave out what a package installation, upgrade or removal explains'**
  String get ruleFormUnexplainedOnly;

  /// No description provided for @ruleFormUnitsD.
  ///
  /// In en, this message translates to:
  /// **'days'**
  String get ruleFormUnitsD;

  /// No description provided for @ruleFormUnitsH.
  ///
  /// In en, this message translates to:
  /// **'hours'**
  String get ruleFormUnitsH;

  /// No description provided for @ruleFormUnitsM.
  ///
  /// In en, this message translates to:
  /// **'minutes'**
  String get ruleFormUnitsM;

  /// No description provided for @ruleFormUnitsS.
  ///
  /// In en, this message translates to:
  /// **'seconds'**
  String get ruleFormUnitsS;

  /// No description provided for @ruleFormUseQuery.
  ///
  /// In en, this message translates to:
  /// **'Use this query'**
  String get ruleFormUseQuery;

  /// No description provided for @ruleFormWindow.
  ///
  /// In en, this message translates to:
  /// **'Window'**
  String get ruleFormWindow;

  /// No description provided for @ruleOqlColumns.
  ///
  /// In en, this message translates to:
  /// **'The query must return exactly one column.'**
  String get ruleOqlColumns;

  /// No description provided for @ruleOqlCompare.
  ///
  /// In en, this message translates to:
  /// **'COMPARE WITH is not supported in alert rules.'**
  String get ruleOqlCompare;

  /// No description provided for @ruleOqlHistogram.
  ///
  /// In en, this message translates to:
  /// **'histogram() is not supported in alert rules.'**
  String get ruleOqlHistogram;

  /// No description provided for @ruleOqlSince.
  ///
  /// In en, this message translates to:
  /// **'Remove SINCE: the window sets the range.'**
  String get ruleOqlSince;

  /// No description provided for @ruleOqlTimeseries.
  ///
  /// In en, this message translates to:
  /// **'Remove TIMESERIES: the rule evaluates its own window.'**
  String get ruleOqlTimeseries;

  /// No description provided for @ruleOqlUntil.
  ///
  /// In en, this message translates to:
  /// **'Remove UNTIL: the window sets the range.'**
  String get ruleOqlUntil;

  /// No description provided for @ruleOqlVariables.
  ///
  /// In en, this message translates to:
  /// **'Dashboard variables are not supported in alert rules.'**
  String get ruleOqlVariables;

  /// No description provided for @rulePreviewApproximate.
  ///
  /// In en, this message translates to:
  /// **'Values are approximate: the preview step is coarser than the evaluation.'**
  String get rulePreviewApproximate;

  /// No description provided for @rulePreviewChartTitle.
  ///
  /// In en, this message translates to:
  /// **'Preview of the rule condition with threshold and would-fire periods'**
  String get rulePreviewChartTitle;

  /// No description provided for @rulePreviewHoursOption.
  ///
  /// In en, this message translates to:
  /// **'last {count} h'**
  String rulePreviewHoursOption(int count);

  /// No description provided for @rulePreviewInvalid.
  ///
  /// In en, this message translates to:
  /// **'Complete the condition to see a preview.'**
  String get rulePreviewInvalid;

  /// No description provided for @rulePreviewLoading.
  ///
  /// In en, this message translates to:
  /// **'Evaluating the rule…'**
  String get rulePreviewLoading;

  /// No description provided for @rulePreviewMoreSeries.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{+{count} more series not shown} other{+{count} more series not shown}}'**
  String rulePreviewMoreSeries(int count);

  /// No description provided for @rulePreviewNoSeries.
  ///
  /// In en, this message translates to:
  /// **'No data matches this condition in the range.'**
  String get rulePreviewNoSeries;

  /// No description provided for @rulePreviewRecoveryLine.
  ///
  /// In en, this message translates to:
  /// **'recovery {value}'**
  String rulePreviewRecoveryLine(String value);

  /// No description provided for @rulePreviewSeries.
  ///
  /// In en, this message translates to:
  /// **'value'**
  String get rulePreviewSeries;

  /// No description provided for @rulePreviewThresholdLine.
  ///
  /// In en, this message translates to:
  /// **'threshold {value}'**
  String rulePreviewThresholdLine(String value);

  /// No description provided for @rulePreviewTitle.
  ///
  /// In en, this message translates to:
  /// **'Preview'**
  String get rulePreviewTitle;

  /// No description provided for @rulePreviewTruncated.
  ///
  /// In en, this message translates to:
  /// **'More series match than are shown.'**
  String get rulePreviewTruncated;

  /// No description provided for @rulePreviewWouldFire.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{Would have opened {count} incident in this range.} other{Would have opened {count} incidents in this range.}}'**
  String rulePreviewWouldFire(int count);

  /// No description provided for @rulePreviewWouldFireBand.
  ///
  /// In en, this message translates to:
  /// **'would be firing'**
  String get rulePreviewWouldFireBand;

  /// No description provided for @ruleSloFactor.
  ///
  /// In en, this message translates to:
  /// **'Factor (×)'**
  String get ruleSloFactor;

  /// No description provided for @ruleSloFast.
  ///
  /// In en, this message translates to:
  /// **'Fast window'**
  String get ruleSloFast;

  /// No description provided for @ruleSloLong.
  ///
  /// In en, this message translates to:
  /// **'Long window'**
  String get ruleSloLong;

  /// No description provided for @ruleSloNoSlos.
  ///
  /// In en, this message translates to:
  /// **'No SLOs yet: create one on the SLOs page first.'**
  String get ruleSloNoSlos;

  /// No description provided for @ruleSloShort.
  ///
  /// In en, this message translates to:
  /// **'Short window'**
  String get ruleSloShort;

  /// No description provided for @ruleSloSlo.
  ///
  /// In en, this message translates to:
  /// **'SLO'**
  String get ruleSloSlo;

  /// No description provided for @ruleSloSloHint.
  ///
  /// In en, this message translates to:
  /// **'The objective whose error budget this rule watches.'**
  String get ruleSloSloHint;

  /// No description provided for @ruleSloSlow.
  ///
  /// In en, this message translates to:
  /// **'Slow window'**
  String get ruleSloSlow;

  /// No description provided for @ruleSloWindowsHint.
  ///
  /// In en, this message translates to:
  /// **'A window alerts when the budget burns at least `factor` times too fast over both windows.'**
  String get ruleSloWindowsHint;

  /// No description provided for @ruleTypeHelpAnomaly.
  ///
  /// In en, this message translates to:
  /// **'Alert when a signal leaves the band of its own recent history instead of a fixed threshold.'**
  String get ruleTypeHelpAnomaly;

  /// No description provided for @ruleTypeHelpApm.
  ///
  /// In en, this message translates to:
  /// **'Error rate, latency or Apdex of a service.'**
  String get ruleTypeHelpApm;

  /// No description provided for @ruleTypeHelpApmError.
  ///
  /// In en, this message translates to:
  /// **'Alert when a new error group appears or a resolved group regresses.'**
  String get ruleTypeHelpApmError;

  /// No description provided for @ruleTypeHelpApmNoData.
  ///
  /// In en, this message translates to:
  /// **'Alert when a service stops reporting transactions.'**
  String get ruleTypeHelpApmNoData;

  /// No description provided for @ruleTypeHelpDiscovery.
  ///
  /// In en, this message translates to:
  /// **'Alert when a discovered service disappears or a new port opens.'**
  String get ruleTypeHelpDiscovery;

  /// No description provided for @ruleTypeHelpInventoryChange.
  ///
  /// In en, this message translates to:
  /// **'Alert when a port, user, package, service or another inventory item is added, removed or changed on a host.'**
  String get ruleTypeHelpInventoryChange;

  /// No description provided for @ruleTypeHelpLogMatch.
  ///
  /// In en, this message translates to:
  /// **'Count log records that match text and severity.'**
  String get ruleTypeHelpLogMatch;

  /// No description provided for @ruleTypeHelpMetricThreshold.
  ///
  /// In en, this message translates to:
  /// **'Aggregate a metric over a window and compare it with a threshold.'**
  String get ruleTypeHelpMetricThreshold;

  /// No description provided for @ruleTypeHelpNoData.
  ///
  /// In en, this message translates to:
  /// **'Alert when a host, metric or log stream stops reporting.'**
  String get ruleTypeHelpNoData;

  /// No description provided for @ruleTypeHelpOql.
  ///
  /// In en, this message translates to:
  /// **'Compare the single value of an OQL query with a threshold, one series per FACET group.'**
  String get ruleTypeHelpOql;

  /// No description provided for @ruleTypeHelpSloBurn.
  ///
  /// In en, this message translates to:
  /// **'Alert when an SLO\'s error budget burns too fast over two windows at once.'**
  String get ruleTypeHelpSloBurn;

  /// No description provided for @ruleTypeUnavailable.
  ///
  /// In en, this message translates to:
  /// **'coming soon'**
  String get ruleTypeUnavailable;

  /// No description provided for @navChannels.
  ///
  /// In en, this message translates to:
  /// **'Channels'**
  String get navChannels;

  /// No description provided for @channelsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No notification channel.'**
  String get channelsEmpty;

  /// No description provided for @channelsSearch.
  ///
  /// In en, this message translates to:
  /// **'Search channels'**
  String get channelsSearch;

  /// No description provided for @channelsNoSecrets.
  ///
  /// In en, this message translates to:
  /// **'This installation has no secrets key, so channels cannot be stored or tested.'**
  String get channelsNoSecrets;

  /// No description provided for @channelTest.
  ///
  /// In en, this message translates to:
  /// **'Send a test'**
  String get channelTest;

  /// No description provided for @channelTestOk.
  ///
  /// In en, this message translates to:
  /// **'Reached in {ms} ms'**
  String channelTestOk(int ms);

  /// No description provided for @channelTestFailedCode.
  ///
  /// In en, this message translates to:
  /// **'Refused with {code}: {error}'**
  String channelTestFailedCode(int code, String error);

  /// No description provided for @channelTestFailed.
  ///
  /// In en, this message translates to:
  /// **'Did not get through: {error}'**
  String channelTestFailed(String error);

  /// No description provided for @channelLastDelivery.
  ///
  /// In en, this message translates to:
  /// **'last {when}'**
  String channelLastDelivery(String when);

  /// No description provided for @channelTelegramTopic.
  ///
  /// In en, this message translates to:
  /// **'{chat} · topic {topic}'**
  String channelTelegramTopic(String chat, String topic);

  /// No description provided for @channelOff.
  ///
  /// In en, this message translates to:
  /// **'off'**
  String get channelOff;

  /// No description provided for @channelDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'Nothing is sent to “{name}” any more, also not by the rules that name it.'**
  String channelDeleteBody(String name);

  /// No description provided for @channelDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete this channel?'**
  String get channelDeleteTitle;

  /// No description provided for @channelFormApiKey.
  ///
  /// In en, this message translates to:
  /// **'API key'**
  String get channelFormApiKey;

  /// No description provided for @channelFormApiKeyHint.
  ///
  /// In en, this message translates to:
  /// **'Opsgenie API key with alert create permission'**
  String get channelFormApiKeyHint;

  /// No description provided for @channelFormBotToken.
  ///
  /// In en, this message translates to:
  /// **'Bot token'**
  String get channelFormBotToken;

  /// No description provided for @channelFormBotTokenHint.
  ///
  /// In en, this message translates to:
  /// **'The token @BotFather gives when you create a bot'**
  String get channelFormBotTokenHint;

  /// No description provided for @channelFormButtons.
  ///
  /// In en, this message translates to:
  /// **'Buttons under security findings'**
  String get channelFormButtons;

  /// No description provided for @channelFormButtonsHint.
  ///
  /// In en, this message translates to:
  /// **'Lets people acknowledge findings from the chat. openlog then reads the messages of this bot, and no other program may read them at the same time, so use a bot of its own. Who may press a button is set under Security → Settings.'**
  String get channelFormButtonsHint;

  /// No description provided for @channelFormChatId.
  ///
  /// In en, this message translates to:
  /// **'Chat ID'**
  String get channelFormChatId;

  /// No description provided for @channelFormChatIdHelpDocs.
  ///
  /// In en, this message translates to:
  /// **'The whole guide'**
  String get channelFormChatIdHelpDocs;

  /// No description provided for @channelFormChatIdHelpLink.
  ///
  /// In en, this message translates to:
  /// **'In a private group or channel, copy the link of a message. In https://t.me/c/1234567890/57 the ID is -1001234567890: -100 and the first number.'**
  String get channelFormChatIdHelpLink;

  /// No description provided for @channelFormChatIdHelpStart.
  ///
  /// In en, this message translates to:
  /// **'Let the bot in: press Start in a private chat, add it to the group, or make it an administrator of the channel. A public channel or group needs no number, only its @name.'**
  String get channelFormChatIdHelpStart;

  /// No description provided for @channelFormChatIdHelpTitle.
  ///
  /// In en, this message translates to:
  /// **'How do I find the chat ID?'**
  String get channelFormChatIdHelpTitle;

  /// No description provided for @channelFormChatIdHelpUpdates.
  ///
  /// In en, this message translates to:
  /// **'Anywhere else, write to the bot and ask Telegram what it saw, with the command in the guide: it keeps the token out of your history. The ID is chat.id, with its minus sign.'**
  String get channelFormChatIdHelpUpdates;

  /// No description provided for @channelFormChatIdHint.
  ///
  /// In en, this message translates to:
  /// **'A number, negative for groups and channels, or @name of a public channel. Add the bot to the chat first.'**
  String get channelFormChatIdHint;

  /// No description provided for @channelFormCreate.
  ///
  /// In en, this message translates to:
  /// **'Create channel'**
  String get channelFormCreate;

  /// No description provided for @channelFormDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get channelFormDelete;

  /// No description provided for @channelFormEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get channelFormEdit;

  /// No description provided for @channelFormEnabled.
  ///
  /// In en, this message translates to:
  /// **'Enabled'**
  String get channelFormEnabled;

  /// No description provided for @channelFormGeneratedSecret.
  ///
  /// In en, this message translates to:
  /// **'HMAC secret for verifying X-Openlog-Signature'**
  String get channelFormGeneratedSecret;

  /// No description provided for @channelFormHmacHint.
  ///
  /// In en, this message translates to:
  /// **'Leave empty to generate one'**
  String get channelFormHmacHint;

  /// No description provided for @channelFormHmacSecret.
  ///
  /// In en, this message translates to:
  /// **'HMAC secret'**
  String get channelFormHmacSecret;

  /// No description provided for @channelFormLanguage.
  ///
  /// In en, this message translates to:
  /// **'Language of its messages'**
  String get channelFormLanguage;

  /// No description provided for @channelFormLanguageDefault.
  ///
  /// In en, this message translates to:
  /// **'As set for the organization'**
  String get channelFormLanguageDefault;

  /// No description provided for @channelFormLanguageHint.
  ///
  /// In en, this message translates to:
  /// **'For security messages without a choice: the language set under Security, Settings. Other alerts are in English then.'**
  String get channelFormLanguageHint;

  /// No description provided for @channelFormName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get channelFormName;

  /// No description provided for @channelFormNew.
  ///
  /// In en, this message translates to:
  /// **'New channel'**
  String get channelFormNew;

  /// No description provided for @channelFormPriority.
  ///
  /// In en, this message translates to:
  /// **'Priority'**
  String get channelFormPriority;

  /// No description provided for @channelFormPriorityAuto.
  ///
  /// In en, this message translates to:
  /// **'From the severity (P1/P3/P5)'**
  String get channelFormPriorityAuto;

  /// No description provided for @channelFormReadOnly.
  ///
  /// In en, this message translates to:
  /// **'Only admins can create, change or test channels.'**
  String get channelFormReadOnly;

  /// No description provided for @channelFormRegion.
  ///
  /// In en, this message translates to:
  /// **'Region'**
  String get channelFormRegion;

  /// No description provided for @channelFormResponderTeam.
  ///
  /// In en, this message translates to:
  /// **'Responder team'**
  String get channelFormResponderTeam;

  /// No description provided for @channelFormRoutingKey.
  ///
  /// In en, this message translates to:
  /// **'Integration key'**
  String get channelFormRoutingKey;

  /// No description provided for @channelFormRoutingKeyHint.
  ///
  /// In en, this message translates to:
  /// **'Events API v2 integration key of the PagerDuty service'**
  String get channelFormRoutingKeyHint;

  /// No description provided for @channelFormSave.
  ///
  /// In en, this message translates to:
  /// **'Save channel'**
  String get channelFormSave;

  /// No description provided for @channelFormSaveAndTest.
  ///
  /// In en, this message translates to:
  /// **'Save and send a test'**
  String get channelFormSaveAndTest;

  /// No description provided for @channelFormSmtpFrom.
  ///
  /// In en, this message translates to:
  /// **'From address'**
  String get channelFormSmtpFrom;

  /// No description provided for @channelFormSmtpHost.
  ///
  /// In en, this message translates to:
  /// **'SMTP host'**
  String get channelFormSmtpHost;

  /// No description provided for @channelFormSmtpOverride.
  ///
  /// In en, this message translates to:
  /// **'Use a different SMTP server'**
  String get channelFormSmtpOverride;

  /// No description provided for @channelFormSmtpPassword.
  ///
  /// In en, this message translates to:
  /// **'SMTP password'**
  String get channelFormSmtpPassword;

  /// No description provided for @channelFormSmtpPort.
  ///
  /// In en, this message translates to:
  /// **'SMTP port'**
  String get channelFormSmtpPort;

  /// No description provided for @channelFormSmtpTls.
  ///
  /// In en, this message translates to:
  /// **'TLS'**
  String get channelFormSmtpTls;

  /// No description provided for @channelFormSmtpUsername.
  ///
  /// In en, this message translates to:
  /// **'SMTP username'**
  String get channelFormSmtpUsername;

  /// No description provided for @channelFormTags.
  ///
  /// In en, this message translates to:
  /// **'Tags'**
  String get channelFormTags;

  /// No description provided for @channelFormTagsHint.
  ///
  /// In en, this message translates to:
  /// **'Comma-separated; openlog always adds openlog and severity:<level>.'**
  String get channelFormTagsHint;

  /// No description provided for @channelFormTesting.
  ///
  /// In en, this message translates to:
  /// **'Saving and sending a test…'**
  String get channelFormTesting;

  /// No description provided for @channelFormThreadId.
  ///
  /// In en, this message translates to:
  /// **'Topic ID'**
  String get channelFormThreadId;

  /// No description provided for @channelFormThreadIdHint.
  ///
  /// In en, this message translates to:
  /// **'Optional: a topic of a group with topics'**
  String get channelFormThreadIdHint;

  /// No description provided for @channelFormTo.
  ///
  /// In en, this message translates to:
  /// **'Recipients'**
  String get channelFormTo;

  /// No description provided for @channelFormToHint.
  ///
  /// In en, this message translates to:
  /// **'Comma-separated e-mail addresses'**
  String get channelFormToHint;

  /// No description provided for @channelFormType.
  ///
  /// In en, this message translates to:
  /// **'Type'**
  String get channelFormType;

  /// No description provided for @channelFormTypesEmail.
  ///
  /// In en, this message translates to:
  /// **'E-mail'**
  String get channelFormTypesEmail;

  /// No description provided for @channelFormTypesOpsgenie.
  ///
  /// In en, this message translates to:
  /// **'Opsgenie'**
  String get channelFormTypesOpsgenie;

  /// No description provided for @channelFormTypesPagerduty.
  ///
  /// In en, this message translates to:
  /// **'PagerDuty'**
  String get channelFormTypesPagerduty;

  /// No description provided for @channelFormTypesSlack.
  ///
  /// In en, this message translates to:
  /// **'Slack'**
  String get channelFormTypesSlack;

  /// No description provided for @channelFormTypesTeams.
  ///
  /// In en, this message translates to:
  /// **'Microsoft Teams'**
  String get channelFormTypesTeams;

  /// No description provided for @channelFormTypesTelegram.
  ///
  /// In en, this message translates to:
  /// **'Telegram'**
  String get channelFormTypesTelegram;

  /// No description provided for @channelFormTypesWebhook.
  ///
  /// In en, this message translates to:
  /// **'Webhook'**
  String get channelFormTypesWebhook;

  /// No description provided for @channelFormUrl.
  ///
  /// In en, this message translates to:
  /// **'Webhook URL'**
  String get channelFormUrl;

  /// No description provided for @channelFormUrlKeep.
  ///
  /// In en, this message translates to:
  /// **'Stored: {hint}. Leave empty to keep it.'**
  String channelFormUrlKeep(String hint);

  /// No description provided for @sessionsTitle.
  ///
  /// In en, this message translates to:
  /// **'Signed in on'**
  String get sessionsTitle;

  /// No description provided for @sessionsThisDevice.
  ///
  /// In en, this message translates to:
  /// **'this device'**
  String get sessionsThisDevice;

  /// No description provided for @sessionsBrowser.
  ///
  /// In en, this message translates to:
  /// **'browser'**
  String get sessionsBrowser;

  /// No description provided for @sessionsLastSeen.
  ///
  /// In en, this message translates to:
  /// **'last used {when}'**
  String sessionsLastSeen(String when);

  /// No description provided for @sessionsExpires.
  ///
  /// In en, this message translates to:
  /// **'expires {when}'**
  String sessionsExpires(String when);

  /// No description provided for @sessionsEnd.
  ///
  /// In en, this message translates to:
  /// **'End'**
  String get sessionsEnd;

  /// No description provided for @sessionsEndTitle.
  ///
  /// In en, this message translates to:
  /// **'End this session?'**
  String get sessionsEndTitle;

  /// No description provided for @sessionsEndBody.
  ///
  /// In en, this message translates to:
  /// **'Whatever is signed in there is signed out. If it is a device you no longer have, this is the thing to do.'**
  String get sessionsEndBody;

  /// No description provided for @sessionsNone.
  ///
  /// In en, this message translates to:
  /// **'No other session.'**
  String get sessionsNone;

  /// No description provided for @sessionsFailed.
  ///
  /// In en, this message translates to:
  /// **'The sessions could not be read: {detail}'**
  String sessionsFailed(String detail);

  /// No description provided for @logsService.
  ///
  /// In en, this message translates to:
  /// **'Service'**
  String get logsService;

  /// No description provided for @logsScopedTrace.
  ///
  /// In en, this message translates to:
  /// **'Logs of this request'**
  String get logsScopedTrace;

  /// No description provided for @logsScopedPod.
  ///
  /// In en, this message translates to:
  /// **'Logs of this pod'**
  String get logsScopedPod;

  /// No description provided for @logsScopedContainer.
  ///
  /// In en, this message translates to:
  /// **'Logs of this container'**
  String get logsScopedContainer;

  /// No description provided for @logsScopedAll.
  ///
  /// In en, this message translates to:
  /// **'Every level, because a request\'s logs are all of them.'**
  String get logsScopedAll;

  /// No description provided for @logsOpenForTrace.
  ///
  /// In en, this message translates to:
  /// **'Logs'**
  String get logsOpenForTrace;

  /// No description provided for @logsEmptyScoped.
  ///
  /// In en, this message translates to:
  /// **'Nothing was logged for this.'**
  String get logsEmptyScoped;

  /// No description provided for @navMutes.
  ///
  /// In en, this message translates to:
  /// **'Mutes'**
  String get navMutes;

  /// No description provided for @mutesEmpty.
  ///
  /// In en, this message translates to:
  /// **'Nothing is silenced.'**
  String get mutesEmpty;

  /// No description provided for @mutesSearch.
  ///
  /// In en, this message translates to:
  /// **'Search mutes'**
  String get mutesSearch;

  /// No description provided for @mutesActive.
  ///
  /// In en, this message translates to:
  /// **'silencing now'**
  String get mutesActive;

  /// No description provided for @mutesUpcoming.
  ///
  /// In en, this message translates to:
  /// **'starts {when}'**
  String mutesUpcoming(String when);

  /// No description provided for @mutesUntil.
  ///
  /// In en, this message translates to:
  /// **'until {when}'**
  String mutesUntil(String when);

  /// No description provided for @mutesEnd.
  ///
  /// In en, this message translates to:
  /// **'End now'**
  String get mutesEnd;

  /// No description provided for @mutesEndTitle.
  ///
  /// In en, this message translates to:
  /// **'End this mute?'**
  String get mutesEndTitle;

  /// No description provided for @mutesEndBody.
  ///
  /// In en, this message translates to:
  /// **'Alerting starts again immediately for whatever this was silencing.'**
  String get mutesEndBody;

  /// No description provided for @mutesNew.
  ///
  /// In en, this message translates to:
  /// **'Silence alerting'**
  String get mutesNew;

  /// No description provided for @mutesNewName.
  ///
  /// In en, this message translates to:
  /// **'Why'**
  String get mutesNewName;

  /// No description provided for @mutesNewNameHint.
  ///
  /// In en, this message translates to:
  /// **'e.g. deploying checkout'**
  String get mutesNewNameHint;

  /// No description provided for @mutesFor.
  ///
  /// In en, this message translates to:
  /// **'for'**
  String get mutesFor;

  /// No description provided for @mutesCreate.
  ///
  /// In en, this message translates to:
  /// **'Silence'**
  String get mutesCreate;

  /// No description provided for @mutesAllRules.
  ///
  /// In en, this message translates to:
  /// **'every rule'**
  String get mutesAllRules;

  /// No description provided for @mutesSomeRules.
  ///
  /// In en, this message translates to:
  /// **'{count} rules'**
  String mutesSomeRules(int count);

  /// No description provided for @mutesRecurring.
  ///
  /// In en, this message translates to:
  /// **'recurring'**
  String get mutesRecurring;

  /// No description provided for @mutesDuration30m.
  ///
  /// In en, this message translates to:
  /// **'30 min'**
  String get mutesDuration30m;

  /// No description provided for @mutesDuration1h.
  ///
  /// In en, this message translates to:
  /// **'1 hour'**
  String get mutesDuration1h;

  /// No description provided for @mutesDuration2h.
  ///
  /// In en, this message translates to:
  /// **'2 hours'**
  String get mutesDuration2h;

  /// No description provided for @mutesDuration4h.
  ///
  /// In en, this message translates to:
  /// **'4 hours'**
  String get mutesDuration4h;

  /// No description provided for @rightNow.
  ///
  /// In en, this message translates to:
  /// **'any moment'**
  String get rightNow;

  /// No description provided for @inMinutes.
  ///
  /// In en, this message translates to:
  /// **'in {count} min'**
  String inMinutes(int count);

  /// No description provided for @inHours.
  ///
  /// In en, this message translates to:
  /// **'in {count} h'**
  String inHours(int count);

  /// No description provided for @inDays.
  ///
  /// In en, this message translates to:
  /// **'in {count} days'**
  String inDays(int count);

  /// No description provided for @navRoutes.
  ///
  /// In en, this message translates to:
  /// **'Routing'**
  String get navRoutes;

  /// No description provided for @routesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No routing rule; every incident goes to the rule\'s own channels.'**
  String get routesEmpty;

  /// No description provided for @routesOrder.
  ///
  /// In en, this message translates to:
  /// **'Tried in this order; the first match wins. Drag to reorder.'**
  String get routesOrder;

  /// No description provided for @routesDefault.
  ///
  /// In en, this message translates to:
  /// **'default'**
  String get routesDefault;

  /// No description provided for @routesOff.
  ///
  /// In en, this message translates to:
  /// **'off'**
  String get routesOff;

  /// No description provided for @routesChannels.
  ///
  /// In en, this message translates to:
  /// **'{count} channels'**
  String routesChannels(int count);

  /// No description provided for @routesMatchAll.
  ///
  /// In en, this message translates to:
  /// **'matches everything'**
  String get routesMatchAll;

  /// No description provided for @routesSeverities.
  ///
  /// In en, this message translates to:
  /// **'severity {list}'**
  String routesSeverities(String list);

  /// No description provided for @routesServices.
  ///
  /// In en, this message translates to:
  /// **'service {list}'**
  String routesServices(String list);

  /// No description provided for @routesTypes.
  ///
  /// In en, this message translates to:
  /// **'type {list}'**
  String routesTypes(String list);

  /// No description provided for @routesLabels.
  ///
  /// In en, this message translates to:
  /// **'{count} label conditions'**
  String routesLabels(int count);

  /// No description provided for @routesWindow.
  ///
  /// In en, this message translates to:
  /// **'{start}–{end} {tz}'**
  String routesWindow(String start, String end, String tz);

  /// No description provided for @routeDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'Incidents that matched “{name}” go on to the next rule.'**
  String routeDeleteBody(String name);

  /// No description provided for @routeDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete this routing rule?'**
  String get routeDeleteTitle;

  /// No description provided for @routeFormAddLabel.
  ///
  /// In en, this message translates to:
  /// **'Add matcher'**
  String get routeFormAddLabel;

  /// No description provided for @routeFormAddService.
  ///
  /// In en, this message translates to:
  /// **'Add a service from the list'**
  String get routeFormAddService;

  /// No description provided for @routeFormChannels.
  ///
  /// In en, this message translates to:
  /// **'Channels'**
  String get routeFormChannels;

  /// No description provided for @routeFormChannelsHint.
  ///
  /// In en, this message translates to:
  /// **'Create a notification channel first.'**
  String get routeFormChannelsHint;

  /// No description provided for @routeFormConditions.
  ///
  /// In en, this message translates to:
  /// **'Conditions'**
  String get routeFormConditions;

  /// No description provided for @routeFormCreate.
  ///
  /// In en, this message translates to:
  /// **'Create routing rule'**
  String get routeFormCreate;

  /// No description provided for @routeFormDays.
  ///
  /// In en, this message translates to:
  /// **'Days'**
  String get routeFormDays;

  /// No description provided for @routeFormDescription.
  ///
  /// In en, this message translates to:
  /// **'The first matching rule decides which channels an incident reaches. Without a match the channels of the alert rule are notified.'**
  String get routeFormDescription;

  /// No description provided for @routeFormEnabled.
  ///
  /// In en, this message translates to:
  /// **'Enabled'**
  String get routeFormEnabled;

  /// No description provided for @routeFormEndTime.
  ///
  /// In en, this message translates to:
  /// **'To (local time)'**
  String get routeFormEndTime;

  /// No description provided for @routeFormEndTimeHint.
  ///
  /// In en, this message translates to:
  /// **'Earlier than the start = next day.'**
  String get routeFormEndTimeHint;

  /// No description provided for @routeFormIsDefault.
  ///
  /// In en, this message translates to:
  /// **'Default route (matches every incident)'**
  String get routeFormIsDefault;

  /// No description provided for @routeFormLabelName.
  ///
  /// In en, this message translates to:
  /// **'Label {n}'**
  String routeFormLabelName(String n);

  /// No description provided for @routeFormLabelOp.
  ///
  /// In en, this message translates to:
  /// **'Operator {n}'**
  String routeFormLabelOp(String n);

  /// No description provided for @routeFormLabelValue.
  ///
  /// In en, this message translates to:
  /// **'Value {n}'**
  String routeFormLabelValue(String n);

  /// No description provided for @routeFormLabels.
  ///
  /// In en, this message translates to:
  /// **'Label matchers'**
  String get routeFormLabels;

  /// No description provided for @routeFormName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get routeFormName;

  /// No description provided for @routeFormNew.
  ///
  /// In en, this message translates to:
  /// **'New routing rule'**
  String get routeFormNew;

  /// No description provided for @routeFormReadOnly.
  ///
  /// In en, this message translates to:
  /// **'Only admins can create, change or reorder routing rules.'**
  String get routeFormReadOnly;

  /// No description provided for @routeFormRemoveLabel.
  ///
  /// In en, this message translates to:
  /// **'Remove matcher {n}'**
  String routeFormRemoveLabel(String n);

  /// No description provided for @routeFormRuleTypes.
  ///
  /// In en, this message translates to:
  /// **'Rule types'**
  String get routeFormRuleTypes;

  /// No description provided for @routeFormSave.
  ///
  /// In en, this message translates to:
  /// **'Save routing rule'**
  String get routeFormSave;

  /// No description provided for @routeFormServices.
  ///
  /// In en, this message translates to:
  /// **'Services'**
  String get routeFormServices;

  /// No description provided for @routeFormServicesHint.
  ///
  /// In en, this message translates to:
  /// **'Comma-separated service names; empty = any service.'**
  String get routeFormServicesHint;

  /// No description provided for @routeFormSeverities.
  ///
  /// In en, this message translates to:
  /// **'Severities'**
  String get routeFormSeverities;

  /// No description provided for @routeFormStartTime.
  ///
  /// In en, this message translates to:
  /// **'From (local time)'**
  String get routeFormStartTime;

  /// No description provided for @routeFormTimeWindowToggle.
  ///
  /// In en, this message translates to:
  /// **'Only inside a time window'**
  String get routeFormTimeWindowToggle;

  /// No description provided for @routeFormTimezone.
  ///
  /// In en, this message translates to:
  /// **'Time zone'**
  String get routeFormTimezone;

  /// No description provided for @calendarsTitle.
  ///
  /// In en, this message translates to:
  /// **'Holiday calendars'**
  String get calendarsTitle;

  /// No description provided for @calendarsAbout.
  ///
  /// In en, this message translates to:
  /// **'Named lists of dates a recurring mute skips, such as public holidays.'**
  String get calendarsAbout;

  /// No description provided for @calendarsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No holiday calendars.'**
  String get calendarsEmpty;

  /// No description provided for @calendarsNew.
  ///
  /// In en, this message translates to:
  /// **'New holiday calendar'**
  String get calendarsNew;

  /// No description provided for @calendarsName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get calendarsName;

  /// No description provided for @calendarsDescription.
  ///
  /// In en, this message translates to:
  /// **'Description'**
  String get calendarsDescription;

  /// No description provided for @calendarsDates.
  ///
  /// In en, this message translates to:
  /// **'Dates'**
  String get calendarsDates;

  /// No description provided for @calendarsDatesHint.
  ///
  /// In en, this message translates to:
  /// **'One per line: YYYY-MM-DD for one date, MM-DD for every year.'**
  String get calendarsDatesHint;

  /// No description provided for @calendarsInvalid.
  ///
  /// In en, this message translates to:
  /// **'Invalid dates: {list}'**
  String calendarsInvalid(String list);

  /// No description provided for @calendarsCount.
  ///
  /// In en, this message translates to:
  /// **'{count} dates'**
  String calendarsCount(int count);

  /// No description provided for @calendarsSummary.
  ///
  /// In en, this message translates to:
  /// **'{count} dates, used by {mutes} mutes'**
  String calendarsSummary(int count, int mutes);

  /// No description provided for @calendarsCreate.
  ///
  /// In en, this message translates to:
  /// **'Create'**
  String get calendarsCreate;

  /// No description provided for @calendarsSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get calendarsSave;

  /// No description provided for @calendarsEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get calendarsEdit;

  /// No description provided for @calendarsDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get calendarsDelete;

  /// No description provided for @calendarsDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete {name}?'**
  String calendarsDeleteTitle(String name);

  /// No description provided for @calendarsDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'The calendar goes; no mute uses it.'**
  String get calendarsDeleteBody;

  /// No description provided for @calendarsDeleteInUse.
  ///
  /// In en, this message translates to:
  /// **'{count} mutes use this calendar; the server refuses to delete it while they do.'**
  String calendarsDeleteInUse(int count);

  /// No description provided for @mutesCalendars.
  ///
  /// In en, this message translates to:
  /// **'Holiday calendars'**
  String get mutesCalendars;

  /// No description provided for @deliveriesTitle.
  ///
  /// In en, this message translates to:
  /// **'Delivery log'**
  String get deliveriesTitle;

  /// No description provided for @deliveriesFor.
  ///
  /// In en, this message translates to:
  /// **'{channel} deliveries'**
  String deliveriesFor(String channel);

  /// No description provided for @deliveriesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No deliveries with this filter.'**
  String get deliveriesEmpty;

  /// No description provided for @deliveriesAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get deliveriesAll;

  /// No description provided for @deliveriesOpen.
  ///
  /// In en, this message translates to:
  /// **'Delivery log'**
  String get deliveriesOpen;

  /// No description provided for @deliveryForRule.
  ///
  /// In en, this message translates to:
  /// **'rule: {rule}'**
  String deliveryForRule(String rule);

  /// No description provided for @deliveryAttempt.
  ///
  /// In en, this message translates to:
  /// **'Attempt {attempt}: {status}, {ms} ms'**
  String deliveryAttempt(int attempt, String status, int ms);

  /// No description provided for @deliveryAttemptOk.
  ///
  /// In en, this message translates to:
  /// **'succeeded'**
  String get deliveryAttemptOk;

  /// No description provided for @deliveryAttemptFailed.
  ///
  /// In en, this message translates to:
  /// **'failed'**
  String get deliveryAttemptFailed;

  /// No description provided for @templatesTitle.
  ///
  /// In en, this message translates to:
  /// **'New rule'**
  String get templatesTitle;

  /// No description provided for @templatesAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get templatesAll;

  /// No description provided for @templatesHosts.
  ///
  /// In en, this message translates to:
  /// **'Hosts'**
  String get templatesHosts;

  /// No description provided for @templatesContainers.
  ///
  /// In en, this message translates to:
  /// **'Containers'**
  String get templatesContainers;

  /// No description provided for @templatesApm.
  ///
  /// In en, this message translates to:
  /// **'APM'**
  String get templatesApm;

  /// No description provided for @templatesIntegrations.
  ///
  /// In en, this message translates to:
  /// **'Integrations'**
  String get templatesIntegrations;

  /// No description provided for @templatesKubernetes.
  ///
  /// In en, this message translates to:
  /// **'Kubernetes'**
  String get templatesKubernetes;

  /// No description provided for @templatesSynthetics.
  ///
  /// In en, this message translates to:
  /// **'Synthetic checks'**
  String get templatesSynthetics;

  /// No description provided for @syntheticCreateAlert.
  ///
  /// In en, this message translates to:
  /// **'Create alert'**
  String get syntheticCreateAlert;

  /// No description provided for @syntheticSummaryTitle.
  ///
  /// In en, this message translates to:
  /// **'Uptime and latency'**
  String get syntheticSummaryTitle;

  /// No description provided for @syntheticSeriesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No run in this period yet.'**
  String get syntheticSeriesEmpty;

  /// No description provided for @syntheticLocationsTitle.
  ///
  /// In en, this message translates to:
  /// **'Locations'**
  String get syntheticLocationsTitle;

  /// No description provided for @syntheticFailuresTitle.
  ///
  /// In en, this message translates to:
  /// **'Recent failures'**
  String get syntheticFailuresTitle;

  /// No description provided for @syntheticFailuresEmpty.
  ///
  /// In en, this message translates to:
  /// **'No failed run in this period.'**
  String get syntheticFailuresEmpty;

  /// No description provided for @syntheticLastRun.
  ///
  /// In en, this message translates to:
  /// **'Last run'**
  String get syntheticLastRun;

  /// No description provided for @syntheticNextRun.
  ///
  /// In en, this message translates to:
  /// **'Next run'**
  String get syntheticNextRun;

  /// No description provided for @syntheticNever.
  ///
  /// In en, this message translates to:
  /// **'never'**
  String get syntheticNever;

  /// No description provided for @syntheticInterval.
  ///
  /// In en, this message translates to:
  /// **'Interval'**
  String get syntheticInterval;

  /// No description provided for @syntheticSecretHeaders.
  ///
  /// In en, this message translates to:
  /// **'Headers with a hidden value'**
  String get syntheticSecretHeaders;

  /// No description provided for @syntheticTimeout.
  ///
  /// In en, this message translates to:
  /// **'Timeout'**
  String get syntheticTimeout;

  /// No description provided for @syntheticUptime.
  ///
  /// In en, this message translates to:
  /// **'Uptime'**
  String get syntheticUptime;

  /// No description provided for @syntheticRuns.
  ///
  /// In en, this message translates to:
  /// **'Runs'**
  String get syntheticRuns;

  /// No description provided for @syntheticFailureCount.
  ///
  /// In en, this message translates to:
  /// **'Failures'**
  String get syntheticFailureCount;

  /// No description provided for @syntheticAvg.
  ///
  /// In en, this message translates to:
  /// **'Average'**
  String get syntheticAvg;

  /// No description provided for @syntheticP95.
  ///
  /// In en, this message translates to:
  /// **'p95'**
  String get syntheticP95;

  /// No description provided for @syntheticP99.
  ///
  /// In en, this message translates to:
  /// **'p99'**
  String get syntheticP99;

  /// No description provided for @syntheticStateUp.
  ///
  /// In en, this message translates to:
  /// **'Up'**
  String get syntheticStateUp;

  /// No description provided for @syntheticStateDown.
  ///
  /// In en, this message translates to:
  /// **'Down'**
  String get syntheticStateDown;

  /// No description provided for @syntheticStateUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get syntheticStateUnknown;

  /// No description provided for @syntheticAssertionContains.
  ///
  /// In en, this message translates to:
  /// **'Body contains'**
  String get syntheticAssertionContains;

  /// No description provided for @syntheticAssertionJsonPath.
  ///
  /// In en, this message translates to:
  /// **'JSON path equals'**
  String get syntheticAssertionJsonPath;

  /// No description provided for @syntheticAssertionNone.
  ///
  /// In en, this message translates to:
  /// **'None'**
  String get syntheticAssertionNone;

  /// No description provided for @syntheticAssertionNotContains.
  ///
  /// In en, this message translates to:
  /// **'Body does not contain'**
  String get syntheticAssertionNotContains;

  /// No description provided for @syntheticCheckAssertionPath.
  ///
  /// In en, this message translates to:
  /// **'Enter a dotted path such as data.items.0.status.'**
  String get syntheticCheckAssertionPath;

  /// No description provided for @syntheticCheckAssertionValue.
  ///
  /// In en, this message translates to:
  /// **'Required for this assertion.'**
  String get syntheticCheckAssertionValue;

  /// No description provided for @syntheticCheckExpectedStatus.
  ///
  /// In en, this message translates to:
  /// **'Enter up to 10 status codes between 100 and 599.'**
  String get syntheticCheckExpectedStatus;

  /// No description provided for @syntheticCheckHeaders.
  ///
  /// In en, this message translates to:
  /// **'Enter one header per line, as Name: value.'**
  String get syntheticCheckHeaders;

  /// No description provided for @syntheticCheckHostPort.
  ///
  /// In en, this message translates to:
  /// **'Enter host:port, e.g. shop.example.com:443.'**
  String get syntheticCheckHostPort;

  /// No description provided for @syntheticCheckHostname.
  ///
  /// In en, this message translates to:
  /// **'Enter a name such as shop.example.com.'**
  String get syntheticCheckHostname;

  /// No description provided for @syntheticCheckInterval.
  ///
  /// In en, this message translates to:
  /// **'Enter 5 to 86400 seconds.'**
  String get syntheticCheckInterval;

  /// No description provided for @syntheticCheckRequired.
  ///
  /// In en, this message translates to:
  /// **'Required.'**
  String get syntheticCheckRequired;

  /// No description provided for @syntheticCheckTimeout.
  ///
  /// In en, this message translates to:
  /// **'Enter 500 to 60000 milliseconds, not longer than the interval.'**
  String get syntheticCheckTimeout;

  /// No description provided for @syntheticCheckUrl.
  ///
  /// In en, this message translates to:
  /// **'Enter an http or https URL without credentials.'**
  String get syntheticCheckUrl;

  /// No description provided for @syntheticCheckWarningDays.
  ///
  /// In en, this message translates to:
  /// **'Enter a whole number of days between 0 and 365.'**
  String get syntheticCheckWarningDays;

  /// No description provided for @syntheticDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'“{name}” is not run any more.'**
  String syntheticDeleteBody(String name);

  /// No description provided for @syntheticDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete this check?'**
  String get syntheticDeleteTitle;

  /// No description provided for @syntheticFormAssertionPath.
  ///
  /// In en, this message translates to:
  /// **'JSON path'**
  String get syntheticFormAssertionPath;

  /// No description provided for @syntheticFormAssertionPathHint.
  ///
  /// In en, this message translates to:
  /// **'For example data.items.0.status'**
  String get syntheticFormAssertionPathHint;

  /// No description provided for @syntheticFormAssertionType.
  ///
  /// In en, this message translates to:
  /// **'Body assertion'**
  String get syntheticFormAssertionType;

  /// No description provided for @syntheticFormAssertionValue.
  ///
  /// In en, this message translates to:
  /// **'Expected value'**
  String get syntheticFormAssertionValue;

  /// No description provided for @syntheticFormAssertionValueHint.
  ///
  /// In en, this message translates to:
  /// **'Empty with a JSON path: the path only has to exist'**
  String get syntheticFormAssertionValueHint;

  /// No description provided for @syntheticFormBody.
  ///
  /// In en, this message translates to:
  /// **'Request body'**
  String get syntheticFormBody;

  /// No description provided for @syntheticFormCreate.
  ///
  /// In en, this message translates to:
  /// **'Create check'**
  String get syntheticFormCreate;

  /// No description provided for @syntheticFormCreateTitle.
  ///
  /// In en, this message translates to:
  /// **'New check'**
  String get syntheticFormCreateTitle;

  /// No description provided for @syntheticFormDnsExpected.
  ///
  /// In en, this message translates to:
  /// **'Expected answers'**
  String get syntheticFormDnsExpected;

  /// No description provided for @syntheticFormDnsExpectedHint.
  ///
  /// In en, this message translates to:
  /// **'Comma separated. Empty means any answer counts; otherwise every listed answer must be resolved.'**
  String get syntheticFormDnsExpectedHint;

  /// No description provided for @syntheticFormEditTitle.
  ///
  /// In en, this message translates to:
  /// **'Edit check'**
  String get syntheticFormEditTitle;

  /// No description provided for @syntheticFormEnabled.
  ///
  /// In en, this message translates to:
  /// **'Enabled'**
  String get syntheticFormEnabled;

  /// No description provided for @syntheticFormEnabledHint.
  ///
  /// In en, this message translates to:
  /// **'A paused check keeps its history but is not run.'**
  String get syntheticFormEnabledHint;

  /// No description provided for @syntheticFormExpectedStatus.
  ///
  /// In en, this message translates to:
  /// **'Expected status codes'**
  String get syntheticFormExpectedStatus;

  /// No description provided for @syntheticFormExpectedStatusHint.
  ///
  /// In en, this message translates to:
  /// **'Comma separated; the run fails on any other code'**
  String get syntheticFormExpectedStatusHint;

  /// No description provided for @syntheticFormHeaders.
  ///
  /// In en, this message translates to:
  /// **'Request headers'**
  String get syntheticFormHeaders;

  /// No description provided for @syntheticFormHeadersHint.
  ///
  /// In en, this message translates to:
  /// **'One per line, as Name: value. Values such as tokens are stored and never shown again; enter a header again to change it.'**
  String get syntheticFormHeadersHint;

  /// No description provided for @syntheticFormHostPort.
  ///
  /// In en, this message translates to:
  /// **'Host and port'**
  String get syntheticFormHostPort;

  /// No description provided for @syntheticFormHostPortHint.
  ///
  /// In en, this message translates to:
  /// **'host:port — the port is explicit, so the check means what you wrote (e.g. shop.example.com:443).'**
  String get syntheticFormHostPortHint;

  /// No description provided for @syntheticFormHostname.
  ///
  /// In en, this message translates to:
  /// **'Hostname'**
  String get syntheticFormHostname;

  /// No description provided for @syntheticFormHostnameHint.
  ///
  /// In en, this message translates to:
  /// **'The name to resolve, without a scheme or a path.'**
  String get syntheticFormHostnameHint;

  /// No description provided for @syntheticFormInterval.
  ///
  /// In en, this message translates to:
  /// **'Interval'**
  String get syntheticFormInterval;

  /// No description provided for @syntheticFormIntervalHint.
  ///
  /// In en, this message translates to:
  /// **'5 seconds to 1 day'**
  String get syntheticFormIntervalHint;

  /// No description provided for @syntheticFormMethod.
  ///
  /// In en, this message translates to:
  /// **'Method'**
  String get syntheticFormMethod;

  /// No description provided for @syntheticFormName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get syntheticFormName;

  /// No description provided for @syntheticFormRecordType.
  ///
  /// In en, this message translates to:
  /// **'Record'**
  String get syntheticFormRecordType;

  /// No description provided for @syntheticFormSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get syntheticFormSave;

  /// No description provided for @syntheticFormSecretHeaderRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get syntheticFormSecretHeaderRemove;

  /// No description provided for @syntheticFormSecretHeaderRemoveLabel.
  ///
  /// In en, this message translates to:
  /// **'Remove the header {name}'**
  String syntheticFormSecretHeaderRemoveLabel(String name);

  /// No description provided for @syntheticFormSecretHeaderSet.
  ///
  /// In en, this message translates to:
  /// **'set, value not shown'**
  String get syntheticFormSecretHeaderSet;

  /// No description provided for @syntheticFormTimeout.
  ///
  /// In en, this message translates to:
  /// **'Timeout (ms)'**
  String get syntheticFormTimeout;

  /// No description provided for @syntheticFormTimeoutHint.
  ///
  /// In en, this message translates to:
  /// **'500–60000, and not longer than the interval'**
  String get syntheticFormTimeoutHint;

  /// No description provided for @syntheticFormType.
  ///
  /// In en, this message translates to:
  /// **'Check type'**
  String get syntheticFormType;

  /// No description provided for @syntheticFormUrl.
  ///
  /// In en, this message translates to:
  /// **'URL'**
  String get syntheticFormUrl;

  /// No description provided for @syntheticFormWarningDays.
  ///
  /// In en, this message translates to:
  /// **'Warn before (days)'**
  String get syntheticFormWarningDays;

  /// No description provided for @syntheticFormWarningDaysHint.
  ///
  /// In en, this message translates to:
  /// **'The check fails while the certificate expires within this many days, so the alert arrives before the outage. 0 = only an expired certificate fails.'**
  String get syntheticFormWarningDaysHint;

  /// No description provided for @syntheticKindDns.
  ///
  /// In en, this message translates to:
  /// **'DNS record'**
  String get syntheticKindDns;

  /// No description provided for @syntheticKindHintDns.
  ///
  /// In en, this message translates to:
  /// **'Resolves a name and compares the answer with what you expect.'**
  String get syntheticKindHintDns;

  /// No description provided for @syntheticKindHintHttp.
  ///
  /// In en, this message translates to:
  /// **'Requests a URL and checks the status code, the body and how long it took.'**
  String get syntheticKindHintHttp;

  /// No description provided for @syntheticKindHintTcp.
  ///
  /// In en, this message translates to:
  /// **'Opens a connection to a port and closes it again; nothing is written to the socket.'**
  String get syntheticKindHintTcp;

  /// No description provided for @syntheticKindHintTls.
  ///
  /// In en, this message translates to:
  /// **'Completes the handshake and fails while the certificate is expired, untrusted, or expiring soon.'**
  String get syntheticKindHintTls;

  /// No description provided for @syntheticKindHttp.
  ///
  /// In en, this message translates to:
  /// **'HTTP request'**
  String get syntheticKindHttp;

  /// No description provided for @syntheticKindTcp.
  ///
  /// In en, this message translates to:
  /// **'TCP port'**
  String get syntheticKindTcp;

  /// No description provided for @syntheticKindTls.
  ///
  /// In en, this message translates to:
  /// **'TLS certificate'**
  String get syntheticKindTls;

  /// No description provided for @syntheticNew.
  ///
  /// In en, this message translates to:
  /// **'New check'**
  String get syntheticNew;

  /// No description provided for @templatesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No ready-made rules in this category.'**
  String get templatesEmpty;

  /// No description provided for @templatesSetUp.
  ///
  /// In en, this message translates to:
  /// **'Set up'**
  String get templatesSetUp;

  /// No description provided for @templatesPreview.
  ///
  /// In en, this message translates to:
  /// **'Preview'**
  String get templatesPreview;

  /// No description provided for @templatesCreate.
  ///
  /// In en, this message translates to:
  /// **'Create rule'**
  String get templatesCreate;

  /// No description provided for @templatesCustomize.
  ///
  /// In en, this message translates to:
  /// **'Customize in editor'**
  String get templatesCustomize;

  /// No description provided for @templatesCreated.
  ///
  /// In en, this message translates to:
  /// **'{name} created.'**
  String templatesCreated(String name);

  /// No description provided for @templatesWouldFire.
  ///
  /// In en, this message translates to:
  /// **'Would have fired {count} times in the last 6 hours.'**
  String templatesWouldFire(int count);

  /// No description provided for @templatesNoData.
  ///
  /// In en, this message translates to:
  /// **'No data for this rule to look at in the last 6 hours.'**
  String get templatesNoData;

  /// No description provided for @templatesThreshold.
  ///
  /// In en, this message translates to:
  /// **'Threshold: {value}'**
  String templatesThreshold(String value);

  /// No description provided for @templatesOneSeries.
  ///
  /// In en, this message translates to:
  /// **'The busiest of {count} series is drawn.'**
  String templatesOneSeries(int count);

  /// No description provided for @templatesReference.
  ///
  /// In en, this message translates to:
  /// **'{metric} is {value} now; the threshold is a ratio of it.'**
  String templatesReference(String metric, String value);

  /// No description provided for @templatesRequired.
  ///
  /// In en, this message translates to:
  /// **'Required.'**
  String get templatesRequired;

  /// No description provided for @templatesNumber.
  ///
  /// In en, this message translates to:
  /// **'Enter a number.'**
  String get templatesNumber;

  /// No description provided for @templatesRange.
  ///
  /// In en, this message translates to:
  /// **'Must be between {min} and {max}.'**
  String templatesRange(String min, String max);

  /// No description provided for @templatesSeconds.
  ///
  /// In en, this message translates to:
  /// **'s'**
  String get templatesSeconds;

  /// No description provided for @templatesPerSecond.
  ///
  /// In en, this message translates to:
  /// **'/s'**
  String get templatesPerSecond;

  /// No description provided for @rulesNew.
  ///
  /// In en, this message translates to:
  /// **'New rule'**
  String get rulesNew;

  /// No description provided for @templatesUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Rule types this installation cannot use: {list}'**
  String templatesUnavailable(String list);

  /// No description provided for @templatesPercent.
  ///
  /// In en, this message translates to:
  /// **'{value}%'**
  String templatesPercent(String value);

  /// No description provided for @navErrors.
  ///
  /// In en, this message translates to:
  /// **'Errors'**
  String get navErrors;

  /// No description provided for @errorsSearch.
  ///
  /// In en, this message translates to:
  /// **'Search errors'**
  String get errorsSearch;

  /// No description provided for @errorsSort.
  ///
  /// In en, this message translates to:
  /// **'Sort'**
  String get errorsSort;

  /// No description provided for @errorsSortCount.
  ///
  /// In en, this message translates to:
  /// **'By count'**
  String get errorsSortCount;

  /// No description provided for @errorsSortLastSeen.
  ///
  /// In en, this message translates to:
  /// **'By last seen'**
  String get errorsSortLastSeen;

  /// No description provided for @errorsSortFirstSeen.
  ///
  /// In en, this message translates to:
  /// **'By first seen'**
  String get errorsSortFirstSeen;

  /// No description provided for @errorsAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get errorsAll;

  /// No description provided for @errorsUnresolved.
  ///
  /// In en, this message translates to:
  /// **'Unresolved'**
  String get errorsUnresolved;

  /// No description provided for @errorsResolved.
  ///
  /// In en, this message translates to:
  /// **'Resolved'**
  String get errorsResolved;

  /// No description provided for @errorsIgnored.
  ///
  /// In en, this message translates to:
  /// **'Ignored'**
  String get errorsIgnored;

  /// No description provided for @errorsRegressed.
  ///
  /// In en, this message translates to:
  /// **'Regressed'**
  String get errorsRegressed;

  /// No description provided for @errorsNoWorkflow.
  ///
  /// In en, this message translates to:
  /// **'This installation has no error workflow (it needs PostgreSQL); every group reads as unresolved.'**
  String get errorsNoWorkflow;

  /// No description provided for @errorsCount.
  ///
  /// In en, this message translates to:
  /// **'{count} times'**
  String errorsCount(int count);

  /// No description provided for @errorsCountOfTotal.
  ///
  /// In en, this message translates to:
  /// **'{count} in this range, {total} within retention'**
  String errorsCountOfTotal(int count, int total);

  /// No description provided for @errorsFirstSeen.
  ///
  /// In en, this message translates to:
  /// **'first {when}'**
  String errorsFirstSeen(String when);

  /// No description provided for @errorsResolvedIn.
  ///
  /// In en, this message translates to:
  /// **'resolved in {version}'**
  String errorsResolvedIn(String version);

  /// No description provided for @errorsRegressions.
  ///
  /// In en, this message translates to:
  /// **'came back {count} times'**
  String errorsRegressions(int count);

  /// No description provided for @errorsLastTrace.
  ///
  /// In en, this message translates to:
  /// **'Open the last trace'**
  String get errorsLastTrace;

  /// No description provided for @errorsResolve.
  ///
  /// In en, this message translates to:
  /// **'Resolve'**
  String get errorsResolve;

  /// No description provided for @errorsResolveInVersion.
  ///
  /// In en, this message translates to:
  /// **'Resolve in version…'**
  String get errorsResolveInVersion;

  /// No description provided for @errorsVersion.
  ///
  /// In en, this message translates to:
  /// **'Version'**
  String get errorsVersion;

  /// No description provided for @errorsVersionHint.
  ///
  /// In en, this message translates to:
  /// **'Seen again after this version and the group reopens by itself.'**
  String get errorsVersionHint;

  /// No description provided for @errorsIgnore.
  ///
  /// In en, this message translates to:
  /// **'Ignore'**
  String get errorsIgnore;

  /// No description provided for @errorsReopen.
  ///
  /// In en, this message translates to:
  /// **'Reopen'**
  String get errorsReopen;

  /// No description provided for @errorsComments.
  ///
  /// In en, this message translates to:
  /// **'Comments'**
  String get errorsComments;

  /// No description provided for @errorsNoComments.
  ///
  /// In en, this message translates to:
  /// **'No comments.'**
  String get errorsNoComments;

  /// No description provided for @errorsComment.
  ///
  /// In en, this message translates to:
  /// **'Comment'**
  String get errorsComment;

  /// No description provided for @errorsCommentTooLong.
  ///
  /// In en, this message translates to:
  /// **'The comment is too long.'**
  String get errorsCommentTooLong;

  /// No description provided for @errorsSend.
  ///
  /// In en, this message translates to:
  /// **'Send'**
  String get errorsSend;

  /// No description provided for @errorsDeleteComment.
  ///
  /// In en, this message translates to:
  /// **'Delete the comment'**
  String get errorsDeleteComment;

  /// No description provided for @agentsTitle.
  ///
  /// In en, this message translates to:
  /// **'Agent versions'**
  String get agentsTitle;

  /// No description provided for @agentsSearch.
  ///
  /// In en, this message translates to:
  /// **'Search service, agent or version'**
  String get agentsSearch;

  /// No description provided for @agentsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No agents with this filter.'**
  String get agentsEmpty;

  /// No description provided for @agentsOutdatedOnly.
  ///
  /// In en, this message translates to:
  /// **'Behind only'**
  String get agentsOutdatedOnly;

  /// No description provided for @agentsLatest.
  ///
  /// In en, this message translates to:
  /// **'Latest release {version} ({channel})'**
  String agentsLatest(String version, String channel);

  /// No description provided for @agentsNoCatalog.
  ///
  /// In en, this message translates to:
  /// **'The release catalog could not be read; statuses are unknown.'**
  String get agentsNoCatalog;

  /// No description provided for @agentsOk.
  ///
  /// In en, this message translates to:
  /// **'current'**
  String get agentsOk;

  /// No description provided for @agentsOutdated.
  ///
  /// In en, this message translates to:
  /// **'outdated'**
  String get agentsOutdated;

  /// No description provided for @agentsUnsupported.
  ///
  /// In en, this message translates to:
  /// **'unsupported'**
  String get agentsUnsupported;

  /// No description provided for @agentsThirdParty.
  ///
  /// In en, this message translates to:
  /// **'third party'**
  String get agentsThirdParty;

  /// No description provided for @agentsUnknown.
  ///
  /// In en, this message translates to:
  /// **'unknown'**
  String get agentsUnknown;

  /// No description provided for @agentsInstances.
  ///
  /// In en, this message translates to:
  /// **'{count} instances'**
  String agentsInstances(int count);

  /// No description provided for @servicesAgents.
  ///
  /// In en, this message translates to:
  /// **'Agent versions'**
  String get servicesAgents;

  /// No description provided for @tracesFilters.
  ///
  /// In en, this message translates to:
  /// **'Filters'**
  String get tracesFilters;

  /// No description provided for @tracesTransaction.
  ///
  /// In en, this message translates to:
  /// **'Transaction'**
  String get tracesTransaction;

  /// No description provided for @tracesMinMs.
  ///
  /// In en, this message translates to:
  /// **'Min ms'**
  String get tracesMinMs;

  /// No description provided for @tracesMaxMs.
  ///
  /// In en, this message translates to:
  /// **'Max ms'**
  String get tracesMaxMs;

  /// No description provided for @tracesAttributes.
  ///
  /// In en, this message translates to:
  /// **'Attributes'**
  String get tracesAttributes;

  /// No description provided for @tracesAttributesHint.
  ///
  /// In en, this message translates to:
  /// **'key=value, separated by spaces; at most 10.'**
  String get tracesAttributesHint;

  /// No description provided for @tracesErrorsOnly.
  ///
  /// In en, this message translates to:
  /// **'Errors only'**
  String get tracesErrorsOnly;

  /// No description provided for @tracesSearch.
  ///
  /// In en, this message translates to:
  /// **'Search'**
  String get tracesSearch;

  /// No description provided for @serviceTabTraces.
  ///
  /// In en, this message translates to:
  /// **'Traces'**
  String get serviceTabTraces;

  /// No description provided for @samplingTitle.
  ///
  /// In en, this message translates to:
  /// **'Sampling'**
  String get samplingTitle;

  /// No description provided for @samplingOffHere.
  ///
  /// In en, this message translates to:
  /// **'Tail sampling is off on this server; the policy is stored but not applied.'**
  String get samplingOffHere;

  /// No description provided for @samplingDefault.
  ///
  /// In en, this message translates to:
  /// **'No policy is stored; the server\'s default is shown.'**
  String get samplingDefault;

  /// No description provided for @samplingUpdated.
  ///
  /// In en, this message translates to:
  /// **'updated {when} by {email}'**
  String samplingUpdated(String when, String email);

  /// No description provided for @samplingEnabled.
  ///
  /// In en, this message translates to:
  /// **'Policy active'**
  String get samplingEnabled;

  /// No description provided for @samplingEnabledHint.
  ///
  /// In en, this message translates to:
  /// **'Off keeps every trace; the policy stays but drops nothing.'**
  String get samplingEnabledHint;

  /// No description provided for @samplingBaseline.
  ///
  /// In en, this message translates to:
  /// **'Baseline ratio'**
  String get samplingBaseline;

  /// No description provided for @samplingBaselineHint.
  ///
  /// In en, this message translates to:
  /// **'The share kept of traces that match no rule.'**
  String get samplingBaselineHint;

  /// No description provided for @samplingMaxSpans.
  ///
  /// In en, this message translates to:
  /// **'Max spans per second'**
  String get samplingMaxSpans;

  /// No description provided for @samplingMaxSpansHint.
  ///
  /// In en, this message translates to:
  /// **'Per sampler instance; 0 means unlimited.'**
  String get samplingMaxSpansHint;

  /// No description provided for @samplingPercentRange.
  ///
  /// In en, this message translates to:
  /// **'Enter a percentage between 0 and 100.'**
  String get samplingPercentRange;

  /// No description provided for @samplingRules.
  ///
  /// In en, this message translates to:
  /// **'Rules'**
  String get samplingRules;

  /// No description provided for @samplingOrder.
  ///
  /// In en, this message translates to:
  /// **'Tried in order; the first matching rule decides the ratio. Drag to reorder.'**
  String get samplingOrder;

  /// No description provided for @samplingNoRules.
  ///
  /// In en, this message translates to:
  /// **'No rules; every trace falls to the baseline.'**
  String get samplingNoRules;

  /// No description provided for @samplingAddRule.
  ///
  /// In en, this message translates to:
  /// **'Add rule'**
  String get samplingAddRule;

  /// No description provided for @samplingEditRule.
  ///
  /// In en, this message translates to:
  /// **'Edit rule'**
  String get samplingEditRule;

  /// No description provided for @samplingRuleName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get samplingRuleName;

  /// No description provided for @samplingRuleType.
  ///
  /// In en, this message translates to:
  /// **'Type'**
  String get samplingRuleType;

  /// No description provided for @samplingRuleRatio.
  ///
  /// In en, this message translates to:
  /// **'Keep ratio'**
  String get samplingRuleRatio;

  /// No description provided for @samplingRuleThreshold.
  ///
  /// In en, this message translates to:
  /// **'Threshold (ms)'**
  String get samplingRuleThreshold;

  /// No description provided for @samplingRuleServices.
  ///
  /// In en, this message translates to:
  /// **'Services'**
  String get samplingRuleServices;

  /// No description provided for @samplingRuleServicesHint.
  ///
  /// In en, this message translates to:
  /// **'Comma separated.'**
  String get samplingRuleServicesHint;

  /// No description provided for @samplingRuleService.
  ///
  /// In en, this message translates to:
  /// **'Service (optional)'**
  String get samplingRuleService;

  /// No description provided for @samplingRuleServiceHint.
  ///
  /// In en, this message translates to:
  /// **'Filled in, the rule looks only at this service\'s spans.'**
  String get samplingRuleServiceHint;

  /// No description provided for @samplingRuleRoute.
  ///
  /// In en, this message translates to:
  /// **'Route'**
  String get samplingRuleRoute;

  /// No description provided for @samplingRuleRouteHint.
  ///
  /// In en, this message translates to:
  /// **'Glob on http.route; a trailing * is a prefix match.'**
  String get samplingRuleRouteHint;

  /// No description provided for @samplingRuleKey.
  ///
  /// In en, this message translates to:
  /// **'Attribute key'**
  String get samplingRuleKey;

  /// No description provided for @samplingRuleValue.
  ///
  /// In en, this message translates to:
  /// **'Value (optional)'**
  String get samplingRuleValue;

  /// No description provided for @samplingRuleValueHint.
  ///
  /// In en, this message translates to:
  /// **'Left empty, the key only has to be present.'**
  String get samplingRuleValueHint;

  /// No description provided for @samplingTypeError.
  ///
  /// In en, this message translates to:
  /// **'failed traces'**
  String get samplingTypeError;

  /// No description provided for @samplingTypeLatency.
  ///
  /// In en, this message translates to:
  /// **'slow traces'**
  String get samplingTypeLatency;

  /// No description provided for @samplingTypeService.
  ///
  /// In en, this message translates to:
  /// **'by service'**
  String get samplingTypeService;

  /// No description provided for @samplingTypeRoute.
  ///
  /// In en, this message translates to:
  /// **'by route'**
  String get samplingTypeRoute;

  /// No description provided for @samplingTypeAttribute.
  ///
  /// In en, this message translates to:
  /// **'by attribute'**
  String get samplingTypeAttribute;

  /// No description provided for @samplingOverMs.
  ///
  /// In en, this message translates to:
  /// **'over {ms} ms'**
  String samplingOverMs(int ms);

  /// No description provided for @samplingKeepRatio.
  ///
  /// In en, this message translates to:
  /// **'keeps {percent}%'**
  String samplingKeepRatio(String percent);

  /// No description provided for @samplingMatched.
  ///
  /// In en, this message translates to:
  /// **'matched {percent}% of traces in the last estimate'**
  String samplingMatched(String percent);

  /// No description provided for @samplingEstimate.
  ///
  /// In en, this message translates to:
  /// **'Estimate'**
  String get samplingEstimate;

  /// No description provided for @samplingSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get samplingSave;

  /// No description provided for @samplingKeeps.
  ///
  /// In en, this message translates to:
  /// **'{traces}% of traces and {spans}% of spans would be kept.'**
  String samplingKeeps(String traces, String spans);

  /// No description provided for @samplingExamined.
  ///
  /// In en, this message translates to:
  /// **'{count} traces in the last {minutes} minutes were examined.'**
  String samplingExamined(int count, int minutes);

  /// No description provided for @samplingNoRateLimit.
  ///
  /// In en, this message translates to:
  /// **'The rate limit is not part of this estimate.'**
  String get samplingNoRateLimit;

  /// No description provided for @samplingConflict.
  ///
  /// In en, this message translates to:
  /// **'Somebody else saved while you were editing; reload and try again.'**
  String get samplingConflict;

  /// No description provided for @samplingUnavailable.
  ///
  /// In en, this message translates to:
  /// **'This installation cannot store a sampling policy.'**
  String get samplingUnavailable;

  /// No description provided for @serviceTabMap.
  ///
  /// In en, this message translates to:
  /// **'Map'**
  String get serviceTabMap;

  /// No description provided for @mapEmpty.
  ///
  /// In en, this message translates to:
  /// **'No calls into or out of this service in this range.'**
  String get mapEmpty;

  /// No description provided for @mapIncoming.
  ///
  /// In en, this message translates to:
  /// **'Callers'**
  String get mapIncoming;

  /// No description provided for @mapIncomingHint.
  ///
  /// In en, this message translates to:
  /// **'Services that send requests to this one.'**
  String get mapIncomingHint;

  /// No description provided for @mapOutgoing.
  ///
  /// In en, this message translates to:
  /// **'Dependencies'**
  String get mapOutgoing;

  /// No description provided for @mapOutgoingHint.
  ///
  /// In en, this message translates to:
  /// **'Services, databases and external addresses this one depends on.'**
  String get mapOutgoingHint;

  /// No description provided for @mapKindDb.
  ///
  /// In en, this message translates to:
  /// **'database'**
  String get mapKindDb;

  /// No description provided for @mapKindExternal.
  ///
  /// In en, this message translates to:
  /// **'external'**
  String get mapKindExternal;

  /// No description provided for @mapKindMessaging.
  ///
  /// In en, this message translates to:
  /// **'queue'**
  String get mapKindMessaging;

  /// No description provided for @mapCalls.
  ///
  /// In en, this message translates to:
  /// **'{count} calls'**
  String mapCalls(int count);

  /// No description provided for @mapErrorRate.
  ///
  /// In en, this message translates to:
  /// **'{percent}% errors'**
  String mapErrorRate(String percent);

  /// No description provided for @mapP95.
  ///
  /// In en, this message translates to:
  /// **'p95 {ms} ms'**
  String mapP95(String ms);

  /// No description provided for @mapAvg.
  ///
  /// In en, this message translates to:
  /// **'avg {ms} ms'**
  String mapAvg(String ms);

  /// No description provided for @mapOnPath.
  ///
  /// In en, this message translates to:
  /// **'on this path'**
  String get mapOnPath;

  /// No description provided for @mapPathOf.
  ///
  /// In en, this message translates to:
  /// **'The dependencies {count} traces of {transaction} go through are marked.'**
  String mapPathOf(String transaction, int count);

  /// No description provided for @mapPathClear.
  ///
  /// In en, this message translates to:
  /// **'Clear the transaction'**
  String get mapPathClear;

  /// No description provided for @mapShowPath.
  ///
  /// In en, this message translates to:
  /// **'Show this transaction\'s path'**
  String get mapShowPath;

  /// No description provided for @navTemplates.
  ///
  /// In en, this message translates to:
  /// **'Templates'**
  String get navTemplates;

  /// No description provided for @navIncidents.
  ///
  /// In en, this message translates to:
  /// **'Incidents'**
  String get navIncidents;

  /// No description provided for @serviceTabTransactions.
  ///
  /// In en, this message translates to:
  /// **'Transactions'**
  String get serviceTabTransactions;

  /// No description provided for @serviceTabDatabases.
  ///
  /// In en, this message translates to:
  /// **'Databases'**
  String get serviceTabDatabases;

  /// No description provided for @transactionsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No transactions in this range.'**
  String get transactionsEmpty;

  /// No description provided for @serviceDatabasesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No database queries in this range.'**
  String get serviceDatabasesEmpty;

  /// No description provided for @transactionsShare.
  ///
  /// In en, this message translates to:
  /// **'{percent}% of the time'**
  String transactionsShare(String percent);

  /// No description provided for @sortTimeConsumed.
  ///
  /// In en, this message translates to:
  /// **'Time consumed'**
  String get sortTimeConsumed;

  /// No description provided for @sortThroughput.
  ///
  /// In en, this message translates to:
  /// **'Throughput'**
  String get sortThroughput;

  /// No description provided for @sortCalls.
  ///
  /// In en, this message translates to:
  /// **'Calls'**
  String get sortCalls;

  /// No description provided for @sortSlowest.
  ///
  /// In en, this message translates to:
  /// **'Slowest'**
  String get sortSlowest;

  /// No description provided for @sortErrors.
  ///
  /// In en, this message translates to:
  /// **'Errors'**
  String get sortErrors;

  /// No description provided for @deploymentsTitle.
  ///
  /// In en, this message translates to:
  /// **'Deployments'**
  String get deploymentsTitle;

  /// No description provided for @deploymentsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No version changes in this range.'**
  String get deploymentsEmpty;

  /// No description provided for @deploymentsRollback.
  ///
  /// In en, this message translates to:
  /// **'rollback'**
  String get deploymentsRollback;

  /// No description provided for @deploymentsFirst.
  ///
  /// In en, this message translates to:
  /// **'first version'**
  String get deploymentsFirst;

  /// No description provided for @deploymentsWindow.
  ///
  /// In en, this message translates to:
  /// **'{minutes} minutes before and after'**
  String deploymentsWindow(int minutes);

  /// No description provided for @deploymentsNewErrors.
  ///
  /// In en, this message translates to:
  /// **'{count} error groups first seen after this deployment'**
  String deploymentsNewErrors(int count);

  /// No description provided for @serviceLatencyChart.
  ///
  /// In en, this message translates to:
  /// **'Latency (p95)'**
  String get serviceLatencyChart;

  /// No description provided for @serviceApdexChart.
  ///
  /// In en, this message translates to:
  /// **'Apdex'**
  String get serviceApdexChart;

  /// No description provided for @serviceTopTransactions.
  ///
  /// In en, this message translates to:
  /// **'Top transactions by time consumed'**
  String get serviceTopTransactions;

  /// No description provided for @serviceAllTransactions.
  ///
  /// In en, this message translates to:
  /// **'All transactions'**
  String get serviceAllTransactions;

  /// No description provided for @serviceHosts.
  ///
  /// In en, this message translates to:
  /// **'Hosts'**
  String get serviceHosts;

  /// No description provided for @serviceContainers.
  ///
  /// In en, this message translates to:
  /// **'Containers'**
  String get serviceContainers;

  /// No description provided for @servicePods.
  ///
  /// In en, this message translates to:
  /// **'Pods'**
  String get servicePods;

  /// No description provided for @apdexTitle.
  ///
  /// In en, this message translates to:
  /// **'Apdex threshold'**
  String get apdexTitle;

  /// No description provided for @apdexExplain.
  ///
  /// In en, this message translates to:
  /// **'Requests up to this duration count as satisfied; up to four times it, half satisfied.'**
  String get apdexExplain;

  /// No description provided for @apdexThreshold.
  ///
  /// In en, this message translates to:
  /// **'Milliseconds'**
  String get apdexThreshold;

  /// No description provided for @apdexDefault.
  ///
  /// In en, this message translates to:
  /// **'Apdex {ms} ms (default)'**
  String apdexDefault(int ms);

  /// No description provided for @apdexSet.
  ///
  /// In en, this message translates to:
  /// **'Apdex {ms} ms'**
  String apdexSet(int ms);

  /// No description provided for @apdexUnavailable.
  ///
  /// In en, this message translates to:
  /// **'This installation cannot store service settings.'**
  String get apdexUnavailable;

  /// No description provided for @serviceUnknownHost.
  ///
  /// In en, this message translates to:
  /// **'No agent data for this one; there is no page to open.'**
  String get serviceUnknownHost;

  /// No description provided for @errorsLastMessage.
  ///
  /// In en, this message translates to:
  /// **'Last message'**
  String get errorsLastMessage;

  /// No description provided for @errorsStacktrace.
  ///
  /// In en, this message translates to:
  /// **'Stack trace'**
  String get errorsStacktrace;

  /// No description provided for @errorsNoStack.
  ///
  /// In en, this message translates to:
  /// **'No stack trace for this group.'**
  String get errorsNoStack;

  /// No description provided for @errorsSymbolicated.
  ///
  /// In en, this message translates to:
  /// **'{count} frames resolved with a source map.'**
  String errorsSymbolicated(int count);

  /// No description provided for @errorsAffected.
  ///
  /// In en, this message translates to:
  /// **'Affected'**
  String get errorsAffected;

  /// No description provided for @errorsAffectedVersions.
  ///
  /// In en, this message translates to:
  /// **'Versions'**
  String get errorsAffectedVersions;

  /// No description provided for @errorsAffectedHosts.
  ///
  /// In en, this message translates to:
  /// **'Hosts'**
  String get errorsAffectedHosts;

  /// No description provided for @errorsAffectedContainers.
  ///
  /// In en, this message translates to:
  /// **'Containers'**
  String get errorsAffectedContainers;

  /// No description provided for @errorsAffectedTransactions.
  ///
  /// In en, this message translates to:
  /// **'Transactions'**
  String get errorsAffectedTransactions;

  /// No description provided for @errorsSamples.
  ///
  /// In en, this message translates to:
  /// **'Sample requests'**
  String get errorsSamples;

  /// No description provided for @errorsNoSamples.
  ///
  /// In en, this message translates to:
  /// **'No sample requests were kept.'**
  String get errorsNoSamples;

  /// No description provided for @errorsActivity.
  ///
  /// In en, this message translates to:
  /// **'History'**
  String get errorsActivity;

  /// No description provided for @hostApmServices.
  ///
  /// In en, this message translates to:
  /// **'Services sending traces'**
  String get hostApmServices;

  /// No description provided for @settingsProfile.
  ///
  /// In en, this message translates to:
  /// **'Profile'**
  String get settingsProfile;

  /// No description provided for @settingsSecurity.
  ///
  /// In en, this message translates to:
  /// **'Security'**
  String get settingsSecurity;

  /// No description provided for @profileLanguage.
  ///
  /// In en, this message translates to:
  /// **'Language'**
  String get profileLanguage;

  /// No description provided for @profileLanguageHint.
  ///
  /// In en, this message translates to:
  /// **'Of this app, the web console and the e-mails to you. Automatic: the organization\'s language, without one the phone\'s.'**
  String get profileLanguageHint;

  /// No description provided for @profileLanguageAuto.
  ///
  /// In en, this message translates to:
  /// **'Automatic'**
  String get profileLanguageAuto;

  /// No description provided for @securityPassword.
  ///
  /// In en, this message translates to:
  /// **'Password'**
  String get securityPassword;

  /// No description provided for @securityPasswordHint.
  ///
  /// In en, this message translates to:
  /// **'Changing the password ends your other sessions; this device stays signed in.'**
  String get securityPasswordHint;

  /// No description provided for @securityCurrentPassword.
  ///
  /// In en, this message translates to:
  /// **'Current password'**
  String get securityCurrentPassword;

  /// No description provided for @securityNewPassword.
  ///
  /// In en, this message translates to:
  /// **'New password'**
  String get securityNewPassword;

  /// No description provided for @securityConfirmPassword.
  ///
  /// In en, this message translates to:
  /// **'Repeat new password'**
  String get securityConfirmPassword;

  /// No description provided for @securityMismatch.
  ///
  /// In en, this message translates to:
  /// **'The new passwords do not match.'**
  String get securityMismatch;

  /// No description provided for @securityMinLength.
  ///
  /// In en, this message translates to:
  /// **'At least {count} characters.'**
  String securityMinLength(int count);

  /// No description provided for @securityChangePassword.
  ///
  /// In en, this message translates to:
  /// **'Change password'**
  String get securityChangePassword;

  /// No description provided for @securityPasswordChanged.
  ///
  /// In en, this message translates to:
  /// **'The password changed; the other sessions were ended.'**
  String get securityPasswordChanged;

  /// No description provided for @settingsMembers.
  ///
  /// In en, this message translates to:
  /// **'Members'**
  String get settingsMembers;

  /// No description provided for @membersTitle.
  ///
  /// In en, this message translates to:
  /// **'Members'**
  String get membersTitle;

  /// No description provided for @membersRole.
  ///
  /// In en, this message translates to:
  /// **'Role'**
  String get membersRole;

  /// No description provided for @membersYou.
  ///
  /// In en, this message translates to:
  /// **'you'**
  String get membersYou;

  /// No description provided for @membersJoined.
  ///
  /// In en, this message translates to:
  /// **'joined {when}'**
  String membersJoined(String when);

  /// No description provided for @membersKeysRevoked.
  ///
  /// In en, this message translates to:
  /// **'API keys revoked, because the new role may not have them: {keys}'**
  String membersKeysRevoked(String keys);

  /// No description provided for @membersRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get membersRemove;

  /// No description provided for @membersRemoveTitle.
  ///
  /// In en, this message translates to:
  /// **'Remove the member?'**
  String get membersRemoveTitle;

  /// No description provided for @membersRemoveBody.
  ///
  /// In en, this message translates to:
  /// **'{email} loses access to this organization.'**
  String membersRemoveBody(String email);

  /// No description provided for @membersLeave.
  ///
  /// In en, this message translates to:
  /// **'Leave'**
  String get membersLeave;

  /// No description provided for @membersLeaveTitle.
  ///
  /// In en, this message translates to:
  /// **'Leave the organization?'**
  String get membersLeaveTitle;

  /// No description provided for @membersLeaveBody.
  ///
  /// In en, this message translates to:
  /// **'You lose access to {org}; getting back in takes a new invitation.'**
  String membersLeaveBody(String org);

  /// No description provided for @membersForbidden.
  ///
  /// In en, this message translates to:
  /// **'Your role does not allow managing members.'**
  String get membersForbidden;

  /// No description provided for @invitationsTitle.
  ///
  /// In en, this message translates to:
  /// **'Invitations'**
  String get invitationsTitle;

  /// No description provided for @invitationsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No pending invitations.'**
  String get invitationsEmpty;

  /// No description provided for @invitationsNew.
  ///
  /// In en, this message translates to:
  /// **'New invitation'**
  String get invitationsNew;

  /// No description provided for @invitationsEmail.
  ///
  /// In en, this message translates to:
  /// **'E-mail'**
  String get invitationsEmail;

  /// No description provided for @invitationsSend.
  ///
  /// In en, this message translates to:
  /// **'Send invitation'**
  String get invitationsSend;

  /// No description provided for @invitationsResend.
  ///
  /// In en, this message translates to:
  /// **'Renew'**
  String get invitationsResend;

  /// No description provided for @invitationsRevoke.
  ///
  /// In en, this message translates to:
  /// **'Revoke the invitation'**
  String get invitationsRevoke;

  /// No description provided for @invitationsExpired.
  ///
  /// In en, this message translates to:
  /// **'expired'**
  String get invitationsExpired;

  /// No description provided for @invitationsExpires.
  ///
  /// In en, this message translates to:
  /// **'expires {when}'**
  String invitationsExpires(String when);

  /// No description provided for @invitationsSentTo.
  ///
  /// In en, this message translates to:
  /// **'An invitation e-mail went to {email}.'**
  String invitationsSentTo(String email);

  /// No description provided for @invitationsNotSent.
  ///
  /// In en, this message translates to:
  /// **'The invitation for {email} was created but no e-mail could be sent; pass the link on yourself.'**
  String invitationsNotSent(String email);

  /// No description provided for @invitationsDone.
  ///
  /// In en, this message translates to:
  /// **'Done'**
  String get invitationsDone;

  /// No description provided for @invitationsExpiredAt.
  ///
  /// In en, this message translates to:
  /// **'ended {when}'**
  String invitationsExpiredAt(String when);

  /// No description provided for @invitationsBy.
  ///
  /// In en, this message translates to:
  /// **'by {email}'**
  String invitationsBy(String email);

  /// No description provided for @invitationsSentAt.
  ///
  /// In en, this message translates to:
  /// **'e-mail sent {when}'**
  String invitationsSentAt(String when);

  /// No description provided for @invitationsNotMailed.
  ///
  /// In en, this message translates to:
  /// **'no e-mail sent'**
  String get invitationsNotMailed;

  /// No description provided for @invitationsRevokeBody.
  ///
  /// In en, this message translates to:
  /// **'The link that {email} got stops working.'**
  String invitationsRevokeBody(String email);

  /// No description provided for @invitationsDescription.
  ///
  /// In en, this message translates to:
  /// **'Invitations are not emailed yet: send the link to the person you invite. It expires after 7 days.'**
  String get invitationsDescription;

  /// No description provided for @invitationsDescriptionEmail.
  ///
  /// In en, this message translates to:
  /// **'The invited person gets an e-mail with a link to join. Links expire after 7 days; resend to renew.'**
  String get invitationsDescriptionEmail;

  /// No description provided for @invitationsLinkNote.
  ///
  /// In en, this message translates to:
  /// **'Anyone with this link can join with the invited role until it expires. It is shown only once.'**
  String get invitationsLinkNote;

  /// No description provided for @settingsLicenseKeys.
  ///
  /// In en, this message translates to:
  /// **'License keys'**
  String get settingsLicenseKeys;

  /// No description provided for @settingsApiKeys.
  ///
  /// In en, this message translates to:
  /// **'API keys'**
  String get settingsApiKeys;

  /// No description provided for @settingsBrowserKeys.
  ///
  /// In en, this message translates to:
  /// **'Browser keys'**
  String get settingsBrowserKeys;

  /// No description provided for @keysName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get keysName;

  /// No description provided for @keysCreate.
  ///
  /// In en, this message translates to:
  /// **'Create'**
  String get keysCreate;

  /// No description provided for @keysSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get keysSave;

  /// No description provided for @keysCreated.
  ///
  /// In en, this message translates to:
  /// **'{name} was created.'**
  String keysCreated(String name);

  /// No description provided for @keysShownOnce.
  ///
  /// In en, this message translates to:
  /// **'This value is shown only once.'**
  String get keysShownOnce;

  /// No description provided for @keysImported.
  ///
  /// In en, this message translates to:
  /// **'The value was supplied from outside, so there is nothing to show.'**
  String get keysImported;

  /// No description provided for @keysRevoke.
  ///
  /// In en, this message translates to:
  /// **'Revoke'**
  String get keysRevoke;

  /// No description provided for @keysRevoked.
  ///
  /// In en, this message translates to:
  /// **'revoked'**
  String get keysRevoked;

  /// No description provided for @keysRevokeTitle.
  ///
  /// In en, this message translates to:
  /// **'Revoke {name}?'**
  String keysRevokeTitle(String name);

  /// No description provided for @keysLastUsed.
  ///
  /// In en, this message translates to:
  /// **'last used {when}'**
  String keysLastUsed(String when);

  /// No description provided for @keysNeverUsed.
  ///
  /// In en, this message translates to:
  /// **'never used'**
  String get keysNeverUsed;

  /// No description provided for @keysExpires.
  ///
  /// In en, this message translates to:
  /// **'expires {when}'**
  String keysExpires(String when);

  /// No description provided for @keysExpired.
  ///
  /// In en, this message translates to:
  /// **'expired'**
  String get keysExpired;

  /// No description provided for @keysCreatedBy.
  ///
  /// In en, this message translates to:
  /// **'created by {email}'**
  String keysCreatedBy(String email);

  /// No description provided for @keysForbidden.
  ///
  /// In en, this message translates to:
  /// **'Your role does not allow managing these keys.'**
  String get keysForbidden;

  /// No description provided for @licenseKeysEmpty.
  ///
  /// In en, this message translates to:
  /// **'No license keys.'**
  String get licenseKeysEmpty;

  /// No description provided for @licenseKeysNew.
  ///
  /// In en, this message translates to:
  /// **'New license key'**
  String get licenseKeysNew;

  /// No description provided for @licenseKeysRevokeBody.
  ///
  /// In en, this message translates to:
  /// **'Agents sending data with this key stop. The server may keep accepting it for a short while, until its auth cache expires.'**
  String get licenseKeysRevokeBody;

  /// No description provided for @licenseKeysUseOwn.
  ///
  /// In en, this message translates to:
  /// **'Use my own key value'**
  String get licenseKeysUseOwn;

  /// No description provided for @licenseKeysValue.
  ///
  /// In en, this message translates to:
  /// **'Key value'**
  String get licenseKeysValue;

  /// No description provided for @licenseKeysValueHelp.
  ///
  /// In en, this message translates to:
  /// **'Use this to keep an existing key from another backend; the value is stored only as a hash and can\'t be shown again.'**
  String get licenseKeysValueHelp;

  /// No description provided for @licenseKeysValueChars.
  ///
  /// In en, this message translates to:
  /// **'Use printable ASCII characters only — no spaces, quotes or backslashes.'**
  String get licenseKeysValueChars;

  /// No description provided for @licenseKeysValueLength.
  ///
  /// In en, this message translates to:
  /// **'Must be {min}–{max} characters ({count} now).'**
  String licenseKeysValueLength(String min, String max, String count);

  /// No description provided for @licenseKeysCustom.
  ///
  /// In en, this message translates to:
  /// **'custom'**
  String get licenseKeysCustom;

  /// No description provided for @licenseKeysUsage.
  ///
  /// In en, this message translates to:
  /// **'Send it as the openlog-license-key header (or Authorization: Bearer). It is shown only once.'**
  String get licenseKeysUsage;

  /// No description provided for @apiKeysEmpty.
  ///
  /// In en, this message translates to:
  /// **'No API keys.'**
  String get apiKeysEmpty;

  /// No description provided for @apiKeysNew.
  ///
  /// In en, this message translates to:
  /// **'New API key'**
  String get apiKeysNew;

  /// No description provided for @apiKeysViewerOnly.
  ///
  /// In en, this message translates to:
  /// **'Only admins can create a key that writes.'**
  String get apiKeysViewerOnly;

  /// No description provided for @apiKeysRevokeBody.
  ///
  /// In en, this message translates to:
  /// **'Scripts using this key stop working immediately.'**
  String get apiKeysRevokeBody;

  /// No description provided for @apiKeysExpiry.
  ///
  /// In en, this message translates to:
  /// **'Expires'**
  String get apiKeysExpiry;

  /// No description provided for @apiKeysExpiryOptionsNever.
  ///
  /// In en, this message translates to:
  /// **'Never'**
  String get apiKeysExpiryOptionsNever;

  /// No description provided for @apiKeysExpiryOptionsD30.
  ///
  /// In en, this message translates to:
  /// **'In 30 days'**
  String get apiKeysExpiryOptionsD30;

  /// No description provided for @apiKeysExpiryOptionsD90.
  ///
  /// In en, this message translates to:
  /// **'In 90 days'**
  String get apiKeysExpiryOptionsD90;

  /// No description provided for @apiKeysExpiryOptionsD365.
  ///
  /// In en, this message translates to:
  /// **'In 1 year'**
  String get apiKeysExpiryOptionsD365;

  /// No description provided for @apiKeysUsageRead.
  ///
  /// In en, this message translates to:
  /// **'Send it as Authorization: Bearer <key>. It can only read data and is shown only once.'**
  String get apiKeysUsageRead;

  /// No description provided for @apiKeysUsageWriting.
  ///
  /// In en, this message translates to:
  /// **'Send it as Authorization: Bearer <key>. It can read data and change configuration, and is shown only once.'**
  String get apiKeysUsageWriting;

  /// No description provided for @apiKeysUsageFindings.
  ///
  /// In en, this message translates to:
  /// **'Send it as Authorization: Bearer <key>. It can only send scanner results and read nothing, and is shown only once.'**
  String get apiKeysUsageFindings;

  /// No description provided for @apiKeysUsageScanner.
  ///
  /// In en, this message translates to:
  /// **'Set it as OPENLOG_SCANNER_API_KEY of openlog-scanner. It can only take the scan that is due and send its results, and is shown only once.'**
  String get apiKeysUsageScanner;

  /// No description provided for @apiKeysUsageSecurityReader.
  ///
  /// In en, this message translates to:
  /// **'Send it as Authorization: Bearer <key>, or set it as OPENLOG_MCP_API_KEY of openlog-mcp. It reads what a viewer reads and the security findings, changes nothing, and is shown only once.'**
  String get apiKeysUsageSecurityReader;

  /// No description provided for @apiKeysUsageBuilds.
  ///
  /// In en, this message translates to:
  /// **'Send it as Authorization: Bearer <key> from your CI. It can only say what was built and read nothing, and is shown only once.'**
  String get apiKeysUsageBuilds;

  /// No description provided for @browserKeysEmpty.
  ///
  /// In en, this message translates to:
  /// **'No browser keys.'**
  String get browserKeysEmpty;

  /// No description provided for @browserKeysNew.
  ///
  /// In en, this message translates to:
  /// **'New browser key'**
  String get browserKeysNew;

  /// No description provided for @browserKeysService.
  ///
  /// In en, this message translates to:
  /// **'Service name'**
  String get browserKeysService;

  /// No description provided for @browserKeysKindBrowser.
  ///
  /// In en, this message translates to:
  /// **'Browser'**
  String get browserKeysKindBrowser;

  /// No description provided for @browserKeysKindMobile.
  ///
  /// In en, this message translates to:
  /// **'Mobile'**
  String get browserKeysKindMobile;

  /// No description provided for @browserKeysOriginsLabel.
  ///
  /// In en, this message translates to:
  /// **'Allowed origins'**
  String get browserKeysOriginsLabel;

  /// No description provided for @browserKeysAppIds.
  ///
  /// In en, this message translates to:
  /// **'Allowed app ids'**
  String get browserKeysAppIds;

  /// No description provided for @browserKeysRevokeBody.
  ///
  /// In en, this message translates to:
  /// **'Pages and apps sending data with this key stop.'**
  String get browserKeysRevokeBody;

  /// No description provided for @browserKeysEnvironment.
  ///
  /// In en, this message translates to:
  /// **'Environment'**
  String get browserKeysEnvironment;

  /// No description provided for @browserKeysRateLimit.
  ///
  /// In en, this message translates to:
  /// **'Events/min'**
  String get browserKeysRateLimit;

  /// No description provided for @browserKeysRateLimitHelp.
  ///
  /// In en, this message translates to:
  /// **'Between {min} and {max} events per minute.'**
  String browserKeysRateLimitHelp(String min, String max);

  /// No description provided for @browserKeysSampleRate.
  ///
  /// In en, this message translates to:
  /// **'Sampling'**
  String get browserKeysSampleRate;

  /// No description provided for @browserKeysSampleRateHelp.
  ///
  /// In en, this message translates to:
  /// **'A fraction above 0 and at most 1 (1 keeps every event).'**
  String get browserKeysSampleRateHelp;

  /// No description provided for @browserKeysAnalyticsMode.
  ///
  /// In en, this message translates to:
  /// **'Analytics'**
  String get browserKeysAnalyticsMode;

  /// No description provided for @browserKeysAnalyticsModesOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get browserKeysAnalyticsModesOff;

  /// No description provided for @browserKeysAnalyticsModesSessions.
  ///
  /// In en, this message translates to:
  /// **'Sessions'**
  String get browserKeysAnalyticsModesSessions;

  /// No description provided for @browserKeysAnalyticsModesVisitors.
  ///
  /// In en, this message translates to:
  /// **'Visitors'**
  String get browserKeysAnalyticsModesVisitors;

  /// No description provided for @browserKeysAnalyticsModeHelp.
  ///
  /// In en, this message translates to:
  /// **'Visitors keeps a persistent id on each device for DAU, MAU and retention, which may need your visitors\' consent.'**
  String get browserKeysAnalyticsModeHelp;

  /// No description provided for @browserKeysKindHelp.
  ///
  /// In en, this message translates to:
  /// **'A browser key is scoped by origins, which the browser sets and a page cannot forge. A mobile app has no origin, so it declares its own application id instead — a weaker check, because anything can claim any id.'**
  String get browserKeysKindHelp;

  /// No description provided for @browserKeysOriginsHelp.
  ///
  /// In en, this message translates to:
  /// **'Exact origins or subdomain wildcards, separated by commas. An empty list is refused: a blank field must not be the unsafe setting.'**
  String get browserKeysOriginsHelp;

  /// No description provided for @browserKeysAppIdsHelp.
  ///
  /// In en, this message translates to:
  /// **'Android package names and iOS bundle identifiers, separated by commas. This narrows casual reuse of a copied key; it does not stop a program from claiming your app id.'**
  String get browserKeysAppIdsHelp;

  /// No description provided for @browserKeysEditTitle.
  ///
  /// In en, this message translates to:
  /// **'Change key'**
  String get browserKeysEditTitle;

  /// No description provided for @browserKeysEditDescription.
  ///
  /// In en, this message translates to:
  /// **'Origins, sampling and the rate limit take effect on the next cache refresh, without touching the site.'**
  String get browserKeysEditDescription;

  /// No description provided for @browserKeysEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get browserKeysEdit;

  /// No description provided for @browserKeysUsage.
  ///
  /// In en, this message translates to:
  /// **'Give this value to the SDK in the page or app. A lost key is replaced, not looked up.'**
  String get browserKeysUsage;

  /// No description provided for @settingsSourceMaps.
  ///
  /// In en, this message translates to:
  /// **'Source maps'**
  String get settingsSourceMaps;

  /// No description provided for @settingsAuditLog.
  ///
  /// In en, this message translates to:
  /// **'Audit log'**
  String get settingsAuditLog;

  /// No description provided for @sourceMapsDescription.
  ///
  /// In en, this message translates to:
  /// **'A source map turns a minified browser stack back into your own files, so an error reads at greet (src/app.ts:5:3) instead of at n (main.3f2a1b9c.js:1:842). Maps are matched by file name, so each deploy uploads the maps of its new bundles.'**
  String get sourceMapsDescription;

  /// No description provided for @sourceMapsApplication.
  ///
  /// In en, this message translates to:
  /// **'Application'**
  String get sourceMapsApplication;

  /// No description provided for @sourceMapsUpload.
  ///
  /// In en, this message translates to:
  /// **'Upload'**
  String get sourceMapsUpload;

  /// No description provided for @sourceMapsHint.
  ///
  /// In en, this message translates to:
  /// **'Pick the .map file your build produced; it is stored under the script it belongs to.'**
  String get sourceMapsHint;

  /// No description provided for @sourceMapsWillStoreAs.
  ///
  /// In en, this message translates to:
  /// **'Stored for {script}'**
  String sourceMapsWillStoreAs(String script);

  /// No description provided for @sourceMapsTooLarge.
  ///
  /// In en, this message translates to:
  /// **'The file is larger than {size}.'**
  String sourceMapsTooLarge(String size);

  /// No description provided for @sourceMapsEmptyHint.
  ///
  /// In en, this message translates to:
  /// **'Browser stacks stay minified until the maps of their bundles are uploaded here.'**
  String get sourceMapsEmptyHint;

  /// No description provided for @sourceMapsNote.
  ///
  /// In en, this message translates to:
  /// **'Uploading a script again replaces the map held for it. Maps are never served back; they are read only to un-minify a stack.'**
  String get sourceMapsNote;

  /// No description provided for @sourceMapsNoFile.
  ///
  /// In en, this message translates to:
  /// **'No file picked'**
  String get sourceMapsNoFile;

  /// No description provided for @sourceMapsPick.
  ///
  /// In en, this message translates to:
  /// **'Pick a file'**
  String get sourceMapsPick;

  /// No description provided for @sourceMapsBy.
  ///
  /// In en, this message translates to:
  /// **'by {who}'**
  String sourceMapsBy(String who);

  /// No description provided for @sourceMapsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No source maps stored.'**
  String get sourceMapsEmpty;

  /// No description provided for @sourceMapsSize.
  ///
  /// In en, this message translates to:
  /// **'{kb} KB'**
  String sourceMapsSize(String kb);

  /// No description provided for @sourceMapsDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'Browser stacks of the build this file belongs to stop being un-minified.'**
  String get sourceMapsDeleteBody;

  /// No description provided for @auditActor.
  ///
  /// In en, this message translates to:
  /// **'Who'**
  String get auditActor;

  /// No description provided for @auditAction.
  ///
  /// In en, this message translates to:
  /// **'Action'**
  String get auditAction;

  /// No description provided for @auditActionHint.
  ///
  /// In en, this message translates to:
  /// **'A prefix: member. or member.remove'**
  String get auditActionHint;

  /// No description provided for @auditEmpty.
  ///
  /// In en, this message translates to:
  /// **'No entries with this filter.'**
  String get auditEmpty;

  /// No description provided for @auditMore.
  ///
  /// In en, this message translates to:
  /// **'Older'**
  String get auditMore;

  /// No description provided for @auditEnd.
  ///
  /// In en, this message translates to:
  /// **'End of the log.'**
  String get auditEnd;

  /// No description provided for @auditUnknownActor.
  ///
  /// In en, this message translates to:
  /// **'unknown'**
  String get auditUnknownActor;

  /// No description provided for @auditWithKey.
  ///
  /// In en, this message translates to:
  /// **'with an API key'**
  String get auditWithKey;

  /// No description provided for @auditForbidden.
  ///
  /// In en, this message translates to:
  /// **'Your role does not allow reading the audit log.'**
  String get auditForbidden;

  /// No description provided for @settingsOrganization.
  ///
  /// In en, this message translates to:
  /// **'Organization'**
  String get settingsOrganization;

  /// No description provided for @orgName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get orgName;

  /// No description provided for @orgRename.
  ///
  /// In en, this message translates to:
  /// **'Rename'**
  String get orgRename;

  /// No description provided for @orgCreated.
  ///
  /// In en, this message translates to:
  /// **'Created'**
  String get orgCreated;

  /// No description provided for @orgTenantId.
  ///
  /// In en, this message translates to:
  /// **'Tenant id'**
  String get orgTenantId;

  /// No description provided for @orgId.
  ///
  /// In en, this message translates to:
  /// **'Organization id'**
  String get orgId;

  /// No description provided for @orgLanguage.
  ///
  /// In en, this message translates to:
  /// **'Organization language'**
  String get orgLanguage;

  /// No description provided for @orgLanguageHint.
  ///
  /// In en, this message translates to:
  /// **'For people who have not chosen one: their e-mails, and this app on their phones.'**
  String get orgLanguageHint;

  /// No description provided for @orgLanguageNone.
  ///
  /// In en, this message translates to:
  /// **'Not chosen'**
  String get orgLanguageNone;

  /// No description provided for @orgForbidden.
  ///
  /// In en, this message translates to:
  /// **'Your role does not allow changing the organization.'**
  String get orgForbidden;

  /// No description provided for @settingsSampling.
  ///
  /// In en, this message translates to:
  /// **'APM sampling'**
  String get settingsSampling;

  /// No description provided for @settingsUsage.
  ///
  /// In en, this message translates to:
  /// **'Usage and plan'**
  String get settingsUsage;

  /// No description provided for @usagePeriod.
  ///
  /// In en, this message translates to:
  /// **'Period'**
  String get usagePeriod;

  /// No description provided for @usageCurrent.
  ///
  /// In en, this message translates to:
  /// **'This period'**
  String get usageCurrent;

  /// No description provided for @usagePrevious.
  ///
  /// In en, this message translates to:
  /// **'Previous period'**
  String get usagePrevious;

  /// No description provided for @usageSaas.
  ///
  /// In en, this message translates to:
  /// **'SaaS'**
  String get usageSaas;

  /// No description provided for @usageSelfHosted.
  ///
  /// In en, this message translates to:
  /// **'Self-hosted'**
  String get usageSelfHosted;

  /// No description provided for @usagePlanDefault.
  ///
  /// In en, this message translates to:
  /// **'No plan assigned; the catalog default applies.'**
  String get usagePlanDefault;

  /// No description provided for @usageBlocked.
  ///
  /// In en, this message translates to:
  /// **'Ingest is blocked: the plan limit was exceeded.'**
  String get usageBlocked;

  /// No description provided for @usageIngest.
  ///
  /// In en, this message translates to:
  /// **'Ingest'**
  String get usageIngest;

  /// No description provided for @usageHosts.
  ///
  /// In en, this message translates to:
  /// **'Hosts'**
  String get usageHosts;

  /// No description provided for @usageUsers.
  ///
  /// In en, this message translates to:
  /// **'Users'**
  String get usageUsers;

  /// No description provided for @usageContainers.
  ///
  /// In en, this message translates to:
  /// **'Containers'**
  String get usageContainers;

  /// No description provided for @usageServices.
  ///
  /// In en, this message translates to:
  /// **'Services'**
  String get usageServices;

  /// No description provided for @usageQueries.
  ///
  /// In en, this message translates to:
  /// **'Queries'**
  String get usageQueries;

  /// No description provided for @usageStored.
  ///
  /// In en, this message translates to:
  /// **'Stored (compressed)'**
  String get usageStored;

  /// No description provided for @usageUnlimited.
  ///
  /// In en, this message translates to:
  /// **'Unlimited'**
  String get usageUnlimited;

  /// No description provided for @usageProjected.
  ///
  /// In en, this message translates to:
  /// **'Projected at period end: {value}'**
  String usageProjected(String value);

  /// No description provided for @usageProjectedPercent.
  ///
  /// In en, this message translates to:
  /// **'Projected at period end: {value} ({percent}% of the limit)'**
  String usageProjectedPercent(String value, int percent);

  /// No description provided for @usageBySignal.
  ///
  /// In en, this message translates to:
  /// **'By signal'**
  String get usageBySignal;

  /// No description provided for @usageRetention.
  ///
  /// In en, this message translates to:
  /// **'Retention'**
  String get usageRetention;

  /// No description provided for @usageDays.
  ///
  /// In en, this message translates to:
  /// **'{count} days'**
  String usageDays(int count);

  /// No description provided for @usageForbidden.
  ///
  /// In en, this message translates to:
  /// **'Your role does not allow seeing usage.'**
  String get usageForbidden;

  /// No description provided for @settingsStorage.
  ///
  /// In en, this message translates to:
  /// **'Storage'**
  String get settingsStorage;

  /// No description provided for @storageNotMeasured.
  ///
  /// In en, this message translates to:
  /// **'The disks have not been measured yet.'**
  String get storageNotMeasured;

  /// No description provided for @storageLevels.
  ///
  /// In en, this message translates to:
  /// **'Warning at {warn}%, high at {high}%.'**
  String storageLevels(int warn, int high);

  /// No description provided for @storageFree.
  ///
  /// In en, this message translates to:
  /// **'{free} free of {total}'**
  String storageFree(String free, String total);

  /// No description provided for @installationHeartbeatOff.
  ///
  /// In en, this message translates to:
  /// **'No heartbeat is set up: nobody is told when openlog itself stops.'**
  String get installationHeartbeatOff;

  /// No description provided for @installationBackupOff.
  ///
  /// In en, this message translates to:
  /// **'Daily backups are off.'**
  String get installationBackupOff;

  /// No description provided for @installationOnWeb.
  ///
  /// In en, this message translates to:
  /// **'These settings are changed on the web.'**
  String get installationOnWeb;

  /// No description provided for @srvFixed.
  ///
  /// In en, this message translates to:
  /// **'Set by {name} on the server, which wins over the app. Remove it there to change the value here.'**
  String srvFixed(String name);

  /// No description provided for @srvSaved.
  ///
  /// In en, this message translates to:
  /// **'Saved. It applies within a minute, without a restart.'**
  String get srvSaved;

  /// No description provided for @srvSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get srvSave;

  /// No description provided for @srvRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get srvRemove;

  /// No description provided for @srvNoSecretsKey.
  ///
  /// In en, this message translates to:
  /// **'OPENLOG_SECRETS_KEY is not set on the server, so secrets cannot be stored.'**
  String get srvNoSecretsKey;

  /// No description provided for @srvHeartbeatTitle.
  ///
  /// In en, this message translates to:
  /// **'Heartbeat'**
  String get srvHeartbeatTitle;

  /// No description provided for @srvHeartbeatDescription.
  ///
  /// In en, this message translates to:
  /// **'While openlog works and stores data, it requests an address of an outside service every minute. When the requests stop, that service tells you. openlog cannot tell you itself that it is down.'**
  String get srvHeartbeatDescription;

  /// No description provided for @srvHeartbeatOn.
  ///
  /// In en, this message translates to:
  /// **'Sent'**
  String get srvHeartbeatOn;

  /// No description provided for @srvHeartbeatOff.
  ///
  /// In en, this message translates to:
  /// **'Not set up'**
  String get srvHeartbeatOff;

  /// No description provided for @srvHeartbeatFailing.
  ///
  /// In en, this message translates to:
  /// **'Not sent'**
  String get srvHeartbeatFailing;

  /// No description provided for @srvHeartbeatLast.
  ///
  /// In en, this message translates to:
  /// **'Last answer:'**
  String get srvHeartbeatLast;

  /// No description provided for @srvHeartbeatProblem.
  ///
  /// In en, this message translates to:
  /// **'No request is made, because openlog does not work: {reason}'**
  String srvHeartbeatProblem(String reason);

  /// No description provided for @srvHeartbeatUrl.
  ///
  /// In en, this message translates to:
  /// **'Address'**
  String get srvHeartbeatUrl;

  /// No description provided for @srvHeartbeatUrlHelp.
  ///
  /// In en, this message translates to:
  /// **'Create a check with a period of 1 minute at healthchecks.io or a similar service and paste its ping address. It is stored encrypted and not shown again.'**
  String get srvHeartbeatUrlHelp;

  /// No description provided for @srvHeartbeatUrlReplace.
  ///
  /// In en, this message translates to:
  /// **'An address is set and is not shown again. Enter another one to replace it.'**
  String get srvHeartbeatUrlReplace;

  /// No description provided for @srvHeartbeatTest.
  ///
  /// In en, this message translates to:
  /// **'Test now'**
  String get srvHeartbeatTest;

  /// No description provided for @srvHeartbeatTestOk.
  ///
  /// In en, this message translates to:
  /// **'The service answered.'**
  String get srvHeartbeatTestOk;

  /// No description provided for @srvHeartbeatTestHeldBack.
  ///
  /// In en, this message translates to:
  /// **'The regular requests are held back at the moment, because openlog does not work.'**
  String get srvHeartbeatTestHeldBack;

  /// No description provided for @srvSignupTitle.
  ///
  /// In en, this message translates to:
  /// **'Sign-up'**
  String get srvSignupTitle;

  /// No description provided for @srvSignupDescription.
  ///
  /// In en, this message translates to:
  /// **'Whether anybody who reaches this server can create an account and an organization.'**
  String get srvSignupDescription;

  /// No description provided for @srvSignupOpen.
  ///
  /// In en, this message translates to:
  /// **'Open to everybody'**
  String get srvSignupOpen;

  /// No description provided for @srvSignupClosed.
  ///
  /// In en, this message translates to:
  /// **'Closed'**
  String get srvSignupClosed;

  /// No description provided for @srvSignupClose.
  ///
  /// In en, this message translates to:
  /// **'Close sign-up'**
  String get srvSignupClose;

  /// No description provided for @srvSignupReopen.
  ///
  /// In en, this message translates to:
  /// **'Open sign-up again'**
  String get srvSignupReopen;

  /// No description provided for @srvSignupConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Open sign-up to everybody?'**
  String get srvSignupConfirmTitle;

  /// No description provided for @srvSignupConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'Anybody who can reach this server will be able to create an account and an organization of their own.'**
  String get srvSignupConfirmBody;

  /// No description provided for @srvSignupConfirm.
  ///
  /// In en, this message translates to:
  /// **'Open sign-up'**
  String get srvSignupConfirm;

  /// No description provided for @srvSignupNote.
  ///
  /// In en, this message translates to:
  /// **'Closing does not touch existing accounts and organizations. Invitations and single sign-on into an existing organization keep working, and who has signed up already can still confirm the e-mail address.'**
  String get srvSignupNote;

  /// No description provided for @srvSignupNotAllowed.
  ///
  /// In en, this message translates to:
  /// **'This server does not run with OPENLOG_SIGNUP_ENABLED=true. Sign-up can be opened there only, because that setting also decides who may manage the server and which networks checks may reach.'**
  String get srvSignupNotAllowed;

  /// No description provided for @srvNoticesTitle.
  ///
  /// In en, this message translates to:
  /// **'Who is told about problems of openlog'**
  String get srvNoticesTitle;

  /// No description provided for @srvNoticesDescription.
  ///
  /// In en, this message translates to:
  /// **'A disk that fills, data that cannot be stored, a backup that is too old: openlog sends one message when it begins and one when it is over. In an installation with several organizations, only one of them is told.'**
  String get srvNoticesDescription;

  /// No description provided for @srvNoticesHere.
  ///
  /// In en, this message translates to:
  /// **'This organization is told.'**
  String get srvNoticesHere;

  /// No description provided for @srvNoticesElsewhere.
  ///
  /// In en, this message translates to:
  /// **'The organization {name} is told.'**
  String srvNoticesElsewhere(String name);

  /// No description provided for @srvNoticesNobody.
  ///
  /// In en, this message translates to:
  /// **'Nobody is told. Save this form to tell this organization.'**
  String get srvNoticesNobody;

  /// No description provided for @srvNoticesChannels.
  ///
  /// In en, this message translates to:
  /// **'Channels'**
  String get srvNoticesChannels;

  /// No description provided for @srvNoticesNone.
  ///
  /// In en, this message translates to:
  /// **'With no channel selected, the routing rules decide, and without a matching rule every channel gets the message. PagerDuty and Opsgenie then get only critical ones.'**
  String get srvNoticesNone;

  /// No description provided for @srvNoticesNoChannels.
  ///
  /// In en, this message translates to:
  /// **'This organization has no notification channel yet. Add one under Alerts, Channels.'**
  String get srvNoticesNoChannels;

  /// No description provided for @srvNoticesDisabled.
  ///
  /// In en, this message translates to:
  /// **'Disabled'**
  String get srvNoticesDisabled;

  /// No description provided for @srvNoticesTakeOver.
  ///
  /// In en, this message translates to:
  /// **'Tell this organization instead'**
  String get srvNoticesTakeOver;

  /// No description provided for @srvNoticesLevels.
  ///
  /// In en, this message translates to:
  /// **'From which percentage a disk is reported is set under Storage.'**
  String get srvNoticesLevels;

  /// No description provided for @srvBackupTitle.
  ///
  /// In en, this message translates to:
  /// **'Backups'**
  String get srvBackupTitle;

  /// No description provided for @srvBackupDescription.
  ///
  /// In en, this message translates to:
  /// **'A daily copy of the PostgreSQL database: users, organizations, keys, rules and dashboards.'**
  String get srvBackupDescription;

  /// No description provided for @srvBackupLast.
  ///
  /// In en, this message translates to:
  /// **'Last good backup'**
  String get srvBackupLast;

  /// No description provided for @srvBackupLastCopy.
  ///
  /// In en, this message translates to:
  /// **'Last copy to S3'**
  String get srvBackupLastCopy;

  /// No description provided for @srvBackupOld.
  ///
  /// In en, this message translates to:
  /// **'The last good backup is too old.'**
  String get srvBackupOld;

  /// No description provided for @srvBackupUnavailable.
  ///
  /// In en, this message translates to:
  /// **'openlog-updater makes the backups, and none is running here. On Kubernetes, back PostgreSQL up with its operator or your provider.'**
  String get srvBackupUnavailable;

  /// No description provided for @srvBackupEnabled.
  ///
  /// In en, this message translates to:
  /// **'Back up every day'**
  String get srvBackupEnabled;

  /// No description provided for @srvBackupAt.
  ///
  /// In en, this message translates to:
  /// **'Time (UTC)'**
  String get srvBackupAt;

  /// No description provided for @srvBackupKeep.
  ///
  /// In en, this message translates to:
  /// **'Keep for (days)'**
  String get srvBackupKeep;

  /// No description provided for @srvBackupCopy.
  ///
  /// In en, this message translates to:
  /// **'Copy each backup to S3-compatible storage'**
  String get srvBackupCopy;

  /// No description provided for @srvBackupCopyTo.
  ///
  /// In en, this message translates to:
  /// **'Each backup is copied to {url}.'**
  String srvBackupCopyTo(String url);

  /// No description provided for @srvBackupS3Url.
  ///
  /// In en, this message translates to:
  /// **'Bucket address'**
  String get srvBackupS3Url;

  /// No description provided for @srvBackupS3UrlHelp.
  ///
  /// In en, this message translates to:
  /// **'With a prefix, ending with /. openlog does not delete there: set an expiry rule on the bucket.'**
  String get srvBackupS3UrlHelp;

  /// No description provided for @srvBackupS3Region.
  ///
  /// In en, this message translates to:
  /// **'Region'**
  String get srvBackupS3Region;

  /// No description provided for @srvBackupS3Key.
  ///
  /// In en, this message translates to:
  /// **'Access key'**
  String get srvBackupS3Key;

  /// No description provided for @srvBackupS3KeyHelp.
  ///
  /// In en, this message translates to:
  /// **'Empty: the server\'s own AWS role.'**
  String get srvBackupS3KeyHelp;

  /// No description provided for @srvBackupS3Secret.
  ///
  /// In en, this message translates to:
  /// **'Secret key'**
  String get srvBackupS3Secret;

  /// No description provided for @srvBackupS3SecretNeeded.
  ///
  /// In en, this message translates to:
  /// **'Stored encrypted and not shown again. It is needed again when the address or the access key changes.'**
  String get srvBackupS3SecretNeeded;

  /// No description provided for @srvBackupS3SecretKept.
  ///
  /// In en, this message translates to:
  /// **'A secret key is stored. Leave empty to keep it.'**
  String get srvBackupS3SecretKept;

  /// No description provided for @srvBackupLastTest.
  ///
  /// In en, this message translates to:
  /// **'Last restore test'**
  String get srvBackupLastTest;

  /// No description provided for @srvBackupTestResult.
  ///
  /// In en, this message translates to:
  /// **'{tables} tables, {rows} rows, {seconds} s'**
  String srvBackupTestResult(String tables, String rows, String seconds);

  /// No description provided for @srvBackupLastLogs.
  ///
  /// In en, this message translates to:
  /// **'Last copy of the security logs'**
  String get srvBackupLastLogs;

  /// No description provided for @srvBackupTest.
  ///
  /// In en, this message translates to:
  /// **'Restore the newest backup once a week as a test'**
  String get srvBackupTest;

  /// No description provided for @srvBackupTestHelp.
  ///
  /// In en, this message translates to:
  /// **'Into a database that is thrown away afterwards, away from the running one. It needs some free disk space for a few minutes, and half a processor.'**
  String get srvBackupTestHelp;

  /// No description provided for @srvBackupTestNow.
  ///
  /// In en, this message translates to:
  /// **'Test a restore now'**
  String get srvBackupTestNow;

  /// No description provided for @srvBackupLogs.
  ///
  /// In en, this message translates to:
  /// **'Also copy the security logs, every 15 minutes'**
  String get srvBackupLogs;

  /// No description provided for @srvBackupLogsHelp.
  ///
  /// In en, this message translates to:
  /// **'Sign-ins, sudo, accounts, cron, the events of the sensor, findings and the audit log. If the server is destroyed, these show what happened before.'**
  String get srvBackupLogsHelp;

  /// No description provided for @srvBackupNotIn.
  ///
  /// In en, this message translates to:
  /// **'What is not in a backup'**
  String get srvBackupNotIn;

  /// No description provided for @srvBackupNotInTelemetry.
  ///
  /// In en, this message translates to:
  /// **'Logs, metrics, traces and the events of the sensor. If the server is lost, they are lost, except what the copy of the security logs holds.'**
  String get srvBackupNotInTelemetry;

  /// No description provided for @srvBackupEnvNotIn.
  ///
  /// In en, this message translates to:
  /// **'The file .env, because the backups are not encrypted. Without OPENLOG_SECRETS_KEY from .env stored passwords cannot be read: keep a copy in a password manager.'**
  String get srvBackupEnvNotIn;

  /// No description provided for @srvBackupNotInFiles.
  ///
  /// In en, this message translates to:
  /// **'Files you put on the server yourself, such as certificates.'**
  String get srvBackupNotInFiles;

  /// No description provided for @srvBackupEncryptionTitle.
  ///
  /// In en, this message translates to:
  /// **'Encryption'**
  String get srvBackupEncryptionTitle;

  /// No description provided for @srvBackupEncryptionOn.
  ///
  /// In en, this message translates to:
  /// **'Encrypted'**
  String get srvBackupEncryptionOn;

  /// No description provided for @srvBackupEncryptionOff.
  ///
  /// In en, this message translates to:
  /// **'Not encrypted'**
  String get srvBackupEncryptionOff;

  /// No description provided for @srvBackupEncryptionDescription.
  ///
  /// In en, this message translates to:
  /// **'Backups are encrypted with a public key. Only the private key opens them, and you keep it outside the server. Without it nobody can restore a backup, you included.'**
  String get srvBackupEncryptionDescription;

  /// No description provided for @srvBackupEncryptionFromNext.
  ///
  /// In en, this message translates to:
  /// **'The next backup will be encrypted. Earlier ones stay as they are until their time is over.'**
  String get srvBackupEncryptionFromNext;

  /// No description provided for @srvBackupEncryptionMake.
  ///
  /// In en, this message translates to:
  /// **'Make a key'**
  String get srvBackupEncryptionMake;

  /// No description provided for @srvBackupEncryptionMakeAnother.
  ///
  /// In en, this message translates to:
  /// **'Add another key'**
  String get srvBackupEncryptionMakeAnother;

  /// No description provided for @srvBackupEncryptionOwn.
  ///
  /// In en, this message translates to:
  /// **'Use my own public key'**
  String get srvBackupEncryptionOwn;

  /// No description provided for @srvBackupEncryptionOwnLabel.
  ///
  /// In en, this message translates to:
  /// **'Public key (age)'**
  String get srvBackupEncryptionOwnLabel;

  /// No description provided for @srvBackupEncryptionOwnHelp.
  ///
  /// In en, this message translates to:
  /// **'Begins with age1. Made with age-keygen, for example. Never enter the private key here.'**
  String get srvBackupEncryptionOwnHelp;

  /// No description provided for @srvBackupEncryptionKeep.
  ///
  /// In en, this message translates to:
  /// **'Put this into a password manager now. It is shown once and not stored on the server.'**
  String get srvBackupEncryptionKeep;

  /// No description provided for @srvBackupEncryptionPaste.
  ///
  /// In en, this message translates to:
  /// **'Enter the private key from where you put it'**
  String get srvBackupEncryptionPaste;

  /// No description provided for @srvBackupEncryptionPasteHelp.
  ///
  /// In en, this message translates to:
  /// **'This shows that you have it. It is compared on this phone and not sent.'**
  String get srvBackupEncryptionPasteHelp;

  /// No description provided for @srvBackupEncryptionDifferent.
  ///
  /// In en, this message translates to:
  /// **'This is not the private key above.'**
  String get srvBackupEncryptionDifferent;

  /// No description provided for @srvBackupEncryptionUse.
  ///
  /// In en, this message translates to:
  /// **'Encrypt the backups with this key'**
  String get srvBackupEncryptionUse;

  /// No description provided for @srvBackupEncryptionRemoveOne.
  ///
  /// In en, this message translates to:
  /// **'Backups from now on cannot be opened with this key. Remove it?'**
  String get srvBackupEncryptionRemoveOne;

  /// No description provided for @srvBackupEncryptionRemoveLast.
  ///
  /// In en, this message translates to:
  /// **'This is the last key: backups will not be encrypted any more, and .env will not be in them. Remove it?'**
  String get srvBackupEncryptionRemoveLast;

  /// No description provided for @srvBackupEncryptionRemoveConfirm.
  ///
  /// In en, this message translates to:
  /// **'Remove the key'**
  String get srvBackupEncryptionRemoveConfirm;

  /// No description provided for @srvBackupRun.
  ///
  /// In en, this message translates to:
  /// **'Back up now'**
  String get srvBackupRun;

  /// No description provided for @srvBackupRunning.
  ///
  /// In en, this message translates to:
  /// **'Backing up…'**
  String get srvBackupRunning;

  /// No description provided for @srvBackupRequestDone.
  ///
  /// In en, this message translates to:
  /// **'Backup written:'**
  String get srvBackupRequestDone;

  /// No description provided for @srvBackupRequestFailed.
  ///
  /// In en, this message translates to:
  /// **'The backup failed:'**
  String get srvBackupRequestFailed;

  /// No description provided for @srvUpdaterTitle.
  ///
  /// In en, this message translates to:
  /// **'Update schedule'**
  String get srvUpdaterTitle;

  /// No description provided for @srvUpdaterDescription.
  ///
  /// In en, this message translates to:
  /// **'When openlog-updater looks for new versions, and when it may install them.'**
  String get srvUpdaterDescription;

  /// No description provided for @srvUpdaterNone.
  ///
  /// In en, this message translates to:
  /// **'No openlog-updater runs that reads these settings.'**
  String get srvUpdaterNone;

  /// No description provided for @srvUpdaterInterval.
  ///
  /// In en, this message translates to:
  /// **'Check every'**
  String get srvUpdaterInterval;

  /// No description provided for @srvUpdaterIntervalHelp.
  ///
  /// In en, this message translates to:
  /// **'From 5m to 168h. Empty: every hour. On Kubernetes the schedule of the CronJob decides.'**
  String get srvUpdaterIntervalHelp;

  /// No description provided for @srvUpdaterWindow.
  ///
  /// In en, this message translates to:
  /// **'Maintenance window (UTC)'**
  String get srvUpdaterWindow;

  /// No description provided for @srvUpdaterWindowHelp.
  ///
  /// In en, this message translates to:
  /// **'For example sat,sun 02:00-05:00; mon-fri 03:00-04:00. Empty: any time.'**
  String get srvUpdaterWindowHelp;

  /// No description provided for @srvTab.
  ///
  /// In en, this message translates to:
  /// **'Server'**
  String get srvTab;

  /// No description provided for @srvChange.
  ///
  /// In en, this message translates to:
  /// **'Change'**
  String get srvChange;

  /// No description provided for @srvForbidden.
  ///
  /// In en, this message translates to:
  /// **'Only who may update the server sees its settings.'**
  String get srvForbidden;

  /// No description provided for @srvKeyPickFile.
  ///
  /// In en, this message translates to:
  /// **'Pick the saved file'**
  String get srvKeyPickFile;

  /// No description provided for @srvKeySaveFile.
  ///
  /// In en, this message translates to:
  /// **'Save as a file'**
  String get srvKeySaveFile;

  /// No description provided for @srvKeyFromFile.
  ///
  /// In en, this message translates to:
  /// **'The file holds the key.'**
  String get srvKeyFromFile;

  /// No description provided for @srvKeyLeave.
  ///
  /// In en, this message translates to:
  /// **'The new key is not in use yet. If you leave, it is gone.'**
  String get srvKeyLeave;

  /// No description provided for @srvNever.
  ///
  /// In en, this message translates to:
  /// **'never'**
  String get srvNever;

  /// No description provided for @srvKeepInvalid.
  ///
  /// In en, this message translates to:
  /// **'A whole number from 1 to 365.'**
  String get srvKeepInvalid;

  /// No description provided for @fieldRequired.
  ///
  /// In en, this message translates to:
  /// **'Required.'**
  String get fieldRequired;

  /// No description provided for @editLeaveTitle.
  ///
  /// In en, this message translates to:
  /// **'Leave without saving?'**
  String get editLeaveTitle;

  /// No description provided for @editLeaveBody.
  ///
  /// In en, this message translates to:
  /// **'What you changed here is lost.'**
  String get editLeaveBody;

  /// No description provided for @editLeaveStay.
  ///
  /// In en, this message translates to:
  /// **'Keep editing'**
  String get editLeaveStay;

  /// No description provided for @editLeaveDiscard.
  ///
  /// In en, this message translates to:
  /// **'Discard'**
  String get editLeaveDiscard;

  /// No description provided for @fileSaved.
  ///
  /// In en, this message translates to:
  /// **'Saved.'**
  String get fileSaved;

  /// No description provided for @fileNotSaved.
  ///
  /// In en, this message translates to:
  /// **'The file could not be saved on this phone.'**
  String get fileNotSaved;

  /// No description provided for @storageBroken.
  ///
  /// In en, this message translates to:
  /// **'The disk cannot be read.'**
  String get storageBroken;

  /// No description provided for @storageForbidden.
  ///
  /// In en, this message translates to:
  /// **'Your role does not allow seeing disk status.'**
  String get storageForbidden;

  /// No description provided for @settingsSso.
  ///
  /// In en, this message translates to:
  /// **'SSO'**
  String get settingsSso;

  /// No description provided for @ssoUnavailable.
  ///
  /// In en, this message translates to:
  /// **'SSO cannot be used: the server\'s public URL (OPENLOG_PUBLIC_URL) is not set.'**
  String get ssoUnavailable;

  /// No description provided for @ssoSecretsPlain.
  ///
  /// In en, this message translates to:
  /// **'Secrets are stored unencrypted; set a key on the server.'**
  String get ssoSecretsPlain;

  /// No description provided for @ssoConnections.
  ///
  /// In en, this message translates to:
  /// **'Connections'**
  String get ssoConnections;

  /// No description provided for @ssoNoConnections.
  ///
  /// In en, this message translates to:
  /// **'No SSO connections.'**
  String get ssoNoConnections;

  /// No description provided for @ssoEditOnWeb.
  ///
  /// In en, this message translates to:
  /// **'Creating and editing a connection is on the web: it means pasting a metadata URL, a client secret and a certificate.'**
  String get ssoEditOnWeb;

  /// No description provided for @ssoTestOk.
  ///
  /// In en, this message translates to:
  /// **'The server-side checks passed.'**
  String get ssoTestOk;

  /// No description provided for @ssoTestFailed.
  ///
  /// In en, this message translates to:
  /// **'Checks that failed: {checks}'**
  String ssoTestFailed(String checks);

  /// No description provided for @ssoEnforce.
  ///
  /// In en, this message translates to:
  /// **'SSO required'**
  String get ssoEnforce;

  /// No description provided for @ssoEnforceHint.
  ///
  /// In en, this message translates to:
  /// **'On, everybody signs in through the identity provider.'**
  String get ssoEnforceHint;

  /// No description provided for @ssoBreakGlass.
  ///
  /// In en, this message translates to:
  /// **'{count} people can still sign in with a password.'**
  String ssoBreakGlass(int count);

  /// No description provided for @ssoNoBreakGlass.
  ///
  /// In en, this message translates to:
  /// **'Nobody is allowed to sign in with a password.'**
  String get ssoNoBreakGlass;

  /// No description provided for @ssoDomains.
  ///
  /// In en, this message translates to:
  /// **'Domains'**
  String get ssoDomains;

  /// No description provided for @ssoDomainsHint.
  ///
  /// In en, this message translates to:
  /// **'E-mail addresses in these domains sign in through SSO.'**
  String get ssoDomainsHint;

  /// No description provided for @ssoDomainAdd.
  ///
  /// In en, this message translates to:
  /// **'Add a domain'**
  String get ssoDomainAdd;

  /// No description provided for @ssoVerified.
  ///
  /// In en, this message translates to:
  /// **'verified'**
  String get ssoVerified;

  /// No description provided for @ssoUnverified.
  ///
  /// In en, this message translates to:
  /// **'unverified'**
  String get ssoUnverified;

  /// No description provided for @ssoVerifyDns.
  ///
  /// In en, this message translates to:
  /// **'Verify by DNS'**
  String get ssoVerifyDns;

  /// No description provided for @ssoVerifyEmail.
  ///
  /// In en, this message translates to:
  /// **'Verify by e-mail'**
  String get ssoVerifyEmail;

  /// No description provided for @ssoRoleMappings.
  ///
  /// In en, this message translates to:
  /// **'Group mappings'**
  String get ssoRoleMappings;

  /// No description provided for @ssoRoleMappingsHint.
  ///
  /// In en, this message translates to:
  /// **'A group at the identity provider becomes a role here. Owner is not given by a mapping.'**
  String get ssoRoleMappingsHint;

  /// No description provided for @ssoGroup.
  ///
  /// In en, this message translates to:
  /// **'Group'**
  String get ssoGroup;

  /// No description provided for @ssoScimTokens.
  ///
  /// In en, this message translates to:
  /// **'SCIM tokens'**
  String get ssoScimTokens;

  /// No description provided for @ssoNoScimTokens.
  ///
  /// In en, this message translates to:
  /// **'No SCIM tokens.'**
  String get ssoNoScimTokens;

  /// No description provided for @ssoForbidden.
  ///
  /// In en, this message translates to:
  /// **'Your role does not allow seeing the SSO settings.'**
  String get ssoForbidden;

  /// No description provided for @ssoTest.
  ///
  /// In en, this message translates to:
  /// **'Test the connection'**
  String get ssoTest;

  /// No description provided for @ssoHealthOk.
  ///
  /// In en, this message translates to:
  /// **'Healthy'**
  String get ssoHealthOk;

  /// No description provided for @ssoHealthWarning.
  ///
  /// In en, this message translates to:
  /// **'Warning'**
  String get ssoHealthWarning;

  /// No description provided for @ssoHealthError.
  ///
  /// In en, this message translates to:
  /// **'Error'**
  String get ssoHealthError;

  /// No description provided for @ssoHealthUnknown.
  ///
  /// In en, this message translates to:
  /// **'Not checked yet'**
  String get ssoHealthUnknown;

  /// No description provided for @privacySsoReauth.
  ///
  /// In en, this message translates to:
  /// **'This account has no password; the server wants a recent single sign-on instead.'**
  String get privacySsoReauth;

  /// No description provided for @privacyDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get privacyDelete;

  /// No description provided for @privacyUnverified.
  ///
  /// In en, this message translates to:
  /// **'{email} is not verified.'**
  String privacyUnverified(String email);

  /// No description provided for @privacyResend.
  ///
  /// In en, this message translates to:
  /// **'Send the verification e-mail again'**
  String get privacyResend;

  /// No description provided for @privacyVerificationSent.
  ///
  /// In en, this message translates to:
  /// **'The verification e-mail went out.'**
  String get privacyVerificationSent;

  /// No description provided for @exportsExportTitle.
  ///
  /// In en, this message translates to:
  /// **'Data export'**
  String get exportsExportTitle;

  /// No description provided for @exportsExportDescription.
  ///
  /// In en, this message translates to:
  /// **'Download the organization\'s data: members, invitations, key metadata, dashboards, alerts, single sign-on settings and the audit log as JSON, and optionally the telemetry of a time range. Secrets are never included. The archive is e-mailed to you as an expiring link.'**
  String get exportsExportDescription;

  /// No description provided for @exportsSignals.
  ///
  /// In en, this message translates to:
  /// **'Telemetry'**
  String get exportsSignals;

  /// No description provided for @exportsSignalLogs.
  ///
  /// In en, this message translates to:
  /// **'Logs'**
  String get exportsSignalLogs;

  /// No description provided for @exportsSignalTraces.
  ///
  /// In en, this message translates to:
  /// **'Traces'**
  String get exportsSignalTraces;

  /// No description provided for @exportsSignalMetrics.
  ///
  /// In en, this message translates to:
  /// **'Metrics'**
  String get exportsSignalMetrics;

  /// No description provided for @exportsFrom.
  ///
  /// In en, this message translates to:
  /// **'From'**
  String get exportsFrom;

  /// No description provided for @exportsTo.
  ///
  /// In en, this message translates to:
  /// **'To'**
  String get exportsTo;

  /// No description provided for @exportsNoTelemetry.
  ///
  /// In en, this message translates to:
  /// **'Without telemetry only the organization\'s settings and records are exported.'**
  String get exportsNoTelemetry;

  /// No description provided for @exportsRequest.
  ///
  /// In en, this message translates to:
  /// **'Request export'**
  String get exportsRequest;

  /// No description provided for @exportsRequested.
  ///
  /// In en, this message translates to:
  /// **'Export queued. You get an e-mail with a download link when it is ready.'**
  String get exportsRequested;

  /// No description provided for @exportsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No exports yet.'**
  String get exportsEmpty;

  /// No description provided for @exportsStatusPending.
  ///
  /// In en, this message translates to:
  /// **'Queued'**
  String get exportsStatusPending;

  /// No description provided for @exportsStatusRunning.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get exportsStatusRunning;

  /// No description provided for @exportsStatusCompleted.
  ///
  /// In en, this message translates to:
  /// **'Ready'**
  String get exportsStatusCompleted;

  /// No description provided for @exportsStatusFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get exportsStatusFailed;

  /// No description provided for @exportsStatusExpired.
  ///
  /// In en, this message translates to:
  /// **'Expired'**
  String get exportsStatusExpired;

  /// No description provided for @exportsCreated.
  ///
  /// In en, this message translates to:
  /// **'Requested'**
  String get exportsCreated;

  /// No description provided for @exportsExpires.
  ///
  /// In en, this message translates to:
  /// **'Available until'**
  String get exportsExpires;

  /// No description provided for @exportsTruncated.
  ///
  /// In en, this message translates to:
  /// **'Incomplete: a size or row limit was reached (see manifest.json)'**
  String get exportsTruncated;

  /// No description provided for @exportsDownload.
  ///
  /// In en, this message translates to:
  /// **'Download'**
  String get exportsDownload;

  /// No description provided for @exportsRangeInvalid.
  ///
  /// In en, this message translates to:
  /// **'The end has to be after the start.'**
  String get exportsRangeInvalid;

  /// No description provided for @exportsDisabled.
  ///
  /// In en, this message translates to:
  /// **'Data exports are switched off on this server.'**
  String get exportsDisabled;

  /// No description provided for @supportTitle.
  ///
  /// In en, this message translates to:
  /// **'openlog support access'**
  String get supportTitle;

  /// No description provided for @supportDescription.
  ///
  /// In en, this message translates to:
  /// **'Allow openlog support to open a read-only view of this organization for a limited time. Every page support opens is recorded in the audit log.'**
  String get supportDescription;

  /// No description provided for @supportActive.
  ///
  /// In en, this message translates to:
  /// **'Support access is allowed until {date}.'**
  String supportActive(String date);

  /// No description provided for @supportInactive.
  ///
  /// In en, this message translates to:
  /// **'Support access is not allowed.'**
  String get supportInactive;

  /// No description provided for @supportGrant24h.
  ///
  /// In en, this message translates to:
  /// **'Allow for 24 hours'**
  String get supportGrant24h;

  /// No description provided for @supportGrant7d.
  ///
  /// In en, this message translates to:
  /// **'Allow for 7 days'**
  String get supportGrant7d;

  /// No description provided for @supportRevoke.
  ///
  /// In en, this message translates to:
  /// **'Revoke access'**
  String get supportRevoke;

  /// No description provided for @supportOwnersOnly.
  ///
  /// In en, this message translates to:
  /// **'Only owners can change support access.'**
  String get supportOwnersOnly;

  /// No description provided for @supportRevokeBody.
  ///
  /// In en, this message translates to:
  /// **'openlog support can no longer open this organization.'**
  String get supportRevokeBody;

  /// No description provided for @privacyExport.
  ///
  /// In en, this message translates to:
  /// **'A copy of my data'**
  String get privacyExport;

  /// No description provided for @privacyExportHint.
  ///
  /// In en, this message translates to:
  /// **'Profile, memberships, sessions, keys and the audit entries about you, as an archive.'**
  String get privacyExportHint;

  /// No description provided for @privacyExportRequest.
  ///
  /// In en, this message translates to:
  /// **'Request a copy'**
  String get privacyExportRequest;

  /// No description provided for @privacyExportQueued.
  ///
  /// In en, this message translates to:
  /// **'Requested; an e-mail arrives when it is ready.'**
  String get privacyExportQueued;

  /// No description provided for @privacyOrgDeletion.
  ///
  /// In en, this message translates to:
  /// **'{org} is scheduled for deletion: it goes permanently {when}.'**
  String privacyOrgDeletion(String org, String when);

  /// No description provided for @privacyCancelDeletion.
  ///
  /// In en, this message translates to:
  /// **'Cancel the deletion'**
  String get privacyCancelDeletion;

  /// No description provided for @privacyDangerous.
  ///
  /// In en, this message translates to:
  /// **'Cannot be undone'**
  String get privacyDangerous;

  /// No description provided for @privacyDeleteOrg.
  ///
  /// In en, this message translates to:
  /// **'Delete the organization'**
  String get privacyDeleteOrg;

  /// No description provided for @privacyDeleteOrgTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete the organization'**
  String get privacyDeleteOrgTitle;

  /// No description provided for @privacyDeleteOrgBody.
  ///
  /// In en, this message translates to:
  /// **'{org} and everything in it is deleted permanently after {days} days. You can cancel until then. Type its name to confirm.'**
  String privacyDeleteOrgBody(String org, int days);

  /// No description provided for @privacyDeleteAccount.
  ///
  /// In en, this message translates to:
  /// **'Delete my account'**
  String get privacyDeleteAccount;

  /// No description provided for @privacyDeleteAccountTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete the account'**
  String get privacyDeleteAccountTitle;

  /// No description provided for @privacyDeleteAccountBody.
  ///
  /// In en, this message translates to:
  /// **'Your account and your personal data are deleted. Type your e-mail address to confirm.'**
  String get privacyDeleteAccountBody;

  /// No description provided for @alreadyVerified.
  ///
  /// In en, this message translates to:
  /// **'This address is already verified.'**
  String get alreadyVerified;

  /// No description provided for @reauthNeeded.
  ///
  /// In en, this message translates to:
  /// **'Prove it is you: the password was wrong, or the single sign-on is too old.'**
  String get reauthNeeded;

  /// No description provided for @filterAdd.
  ///
  /// In en, this message translates to:
  /// **'Filter'**
  String get filterAdd;

  /// No description provided for @filterPickKey.
  ///
  /// In en, this message translates to:
  /// **'Pick a field'**
  String get filterPickKey;

  /// No description provided for @filterSearchKey.
  ///
  /// In en, this message translates to:
  /// **'Search fields'**
  String get filterSearchKey;

  /// No description provided for @filterSearchValue.
  ///
  /// In en, this message translates to:
  /// **'Search values'**
  String get filterSearchValue;

  /// No description provided for @filterBack.
  ///
  /// In en, this message translates to:
  /// **'Back to the fields'**
  String get filterBack;

  /// No description provided for @filterExists.
  ///
  /// In en, this message translates to:
  /// **'Only where it exists'**
  String get filterExists;

  /// No description provided for @filterApply.
  ///
  /// In en, this message translates to:
  /// **'Apply'**
  String get filterApply;

  /// No description provided for @filterRecords.
  ///
  /// In en, this message translates to:
  /// **'{count} records'**
  String filterRecords(int count);

  /// No description provided for @filterDistinct.
  ///
  /// In en, this message translates to:
  /// **'{count} distinct values'**
  String filterDistinct(int count);

  /// No description provided for @filterEmptyValue.
  ///
  /// In en, this message translates to:
  /// **'(empty)'**
  String get filterEmptyValue;

  /// No description provided for @filterSampled.
  ///
  /// In en, this message translates to:
  /// **'Counted from a sample; the most frequent are listed.'**
  String get filterSampled;

  /// No description provided for @logsTabRecords.
  ///
  /// In en, this message translates to:
  /// **'Records'**
  String get logsTabRecords;

  /// No description provided for @logsTabPatterns.
  ///
  /// In en, this message translates to:
  /// **'Patterns'**
  String get logsTabPatterns;

  /// No description provided for @patternsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No patterns with this filter.'**
  String get patternsEmpty;

  /// No description provided for @patternsTotal.
  ///
  /// In en, this message translates to:
  /// **'{count} records'**
  String patternsTotal(int count);

  /// No description provided for @patternsUnclassified.
  ///
  /// In en, this message translates to:
  /// **'{count} without a pattern'**
  String patternsUnclassified(int count);

  /// No description provided for @patternsRollup.
  ///
  /// In en, this message translates to:
  /// **'from the hourly rollup'**
  String get patternsRollup;

  /// No description provided for @patternsTruncated.
  ///
  /// In en, this message translates to:
  /// **'Not every pattern; narrow the filter.'**
  String get patternsTruncated;

  /// No description provided for @patternsErrors.
  ///
  /// In en, this message translates to:
  /// **'{count} errors'**
  String patternsErrors(int count);

  /// No description provided for @volumeTotal.
  ///
  /// In en, this message translates to:
  /// **'{count} records · {step} buckets'**
  String volumeTotal(int count, String step);

  /// No description provided for @volumeP95.
  ///
  /// In en, this message translates to:
  /// **'p95 {ms} ms'**
  String volumeP95(String ms);

  /// No description provided for @metricExemplars.
  ///
  /// In en, this message translates to:
  /// **'Sample traces'**
  String get metricExemplars;

  /// No description provided for @metricExemplarsLoad.
  ///
  /// In en, this message translates to:
  /// **'Fetch the traces behind this metric'**
  String get metricExemplarsLoad;

  /// No description provided for @metricExemplarsFailed.
  ///
  /// In en, this message translates to:
  /// **'The sample traces could not be read: {message}'**
  String metricExemplarsFailed(String message);

  /// No description provided for @metricExemplarsTruncated.
  ///
  /// In en, this message translates to:
  /// **'Not all of them; the range holds more.'**
  String get metricExemplarsTruncated;

  /// No description provided for @correlationsTitle.
  ///
  /// In en, this message translates to:
  /// **'What else changed'**
  String get correlationsTitle;

  /// No description provided for @correlationsAbout.
  ///
  /// In en, this message translates to:
  /// **'Series that behaved differently during the incident\'s window than before it.'**
  String get correlationsAbout;

  /// No description provided for @correlationsLoad.
  ///
  /// In en, this message translates to:
  /// **'Compute'**
  String get correlationsLoad;

  /// No description provided for @correlationsFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not be computed: {message}'**
  String correlationsFailed(String message);

  /// No description provided for @correlationsNoRatio.
  ///
  /// In en, this message translates to:
  /// **'no ratio'**
  String get correlationsNoRatio;

  /// No description provided for @correlationsMeans.
  ///
  /// In en, this message translates to:
  /// **'before {baseline} → after {window} · score {score}'**
  String correlationsMeans(String baseline, String window, String score);

  /// No description provided for @savedViewsButton.
  ///
  /// In en, this message translates to:
  /// **'Views'**
  String get savedViewsButton;

  /// No description provided for @savedViewsTitle.
  ///
  /// In en, this message translates to:
  /// **'Saved views'**
  String get savedViewsTitle;

  /// No description provided for @savedViewsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No saved views yet. Give the filters on screen a name below and keep them.'**
  String get savedViewsEmpty;

  /// No description provided for @savedViewsAbout.
  ///
  /// In en, this message translates to:
  /// **'Filters kept under a name; the same view opens in a browser.'**
  String get savedViewsAbout;

  /// No description provided for @savedViewPrivate.
  ///
  /// In en, this message translates to:
  /// **'Private'**
  String get savedViewPrivate;

  /// No description provided for @savedViewOrg.
  ///
  /// In en, this message translates to:
  /// **'Organization'**
  String get savedViewOrg;

  /// No description provided for @savedViewVisibility.
  ///
  /// In en, this message translates to:
  /// **'Who can see it'**
  String get savedViewVisibility;

  /// No description provided for @savedViewName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get savedViewName;

  /// No description provided for @savedViewNameHint.
  ///
  /// In en, this message translates to:
  /// **'e.g. Checkout errors'**
  String get savedViewNameHint;

  /// No description provided for @savedViewSave.
  ///
  /// In en, this message translates to:
  /// **'Save view'**
  String get savedViewSave;

  /// No description provided for @savedViewOverwrite.
  ///
  /// In en, this message translates to:
  /// **'Overwrite'**
  String get savedViewOverwrite;

  /// No description provided for @savedViewOverwriteHint.
  ///
  /// In en, this message translates to:
  /// **'Save what is on screen into {name}'**
  String savedViewOverwriteHint(String name);

  /// No description provided for @savedViewDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get savedViewDelete;

  /// No description provided for @savedViewDeleteConfirm.
  ///
  /// In en, this message translates to:
  /// **'Delete it?'**
  String get savedViewDeleteConfirm;

  /// No description provided for @savedViewApplied.
  ///
  /// In en, this message translates to:
  /// **'{name} applied'**
  String savedViewApplied(String name);

  /// No description provided for @savedViewGroupsIgnored.
  ///
  /// In en, this message translates to:
  /// **'This view has {count} OR groups the phone cannot show; the list was filtered by its AND conditions only.'**
  String savedViewGroupsIgnored(int count);

  /// No description provided for @savedViewAllSpans.
  ///
  /// In en, this message translates to:
  /// **'This view asks for every span; the phone lists only the root span of each trace.'**
  String get savedViewAllSpans;

  /// No description provided for @viewsFull.
  ///
  /// In en, this message translates to:
  /// **'The organization is at its limit of saved views (500). Delete one before saving another.'**
  String get viewsFull;

  /// No description provided for @viewGone.
  ///
  /// In en, this message translates to:
  /// **'That view is gone; reload the list.'**
  String get viewGone;

  /// No description provided for @wizardTitle.
  ///
  /// In en, this message translates to:
  /// **'Build a query'**
  String get wizardTitle;

  /// No description provided for @wizardSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Pick what you want to look at; the OQL is written for you.'**
  String get wizardSubtitle;

  /// No description provided for @wizardDataType.
  ///
  /// In en, this message translates to:
  /// **'Look at'**
  String get wizardDataType;

  /// No description provided for @wizardTypeLog.
  ///
  /// In en, this message translates to:
  /// **'Logs'**
  String get wizardTypeLog;

  /// No description provided for @wizardTypeSpan.
  ///
  /// In en, this message translates to:
  /// **'Spans (every trace step)'**
  String get wizardTypeSpan;

  /// No description provided for @wizardTypeTransaction.
  ///
  /// In en, this message translates to:
  /// **'Transactions (requests)'**
  String get wizardTypeTransaction;

  /// No description provided for @wizardTypeMetric.
  ///
  /// In en, this message translates to:
  /// **'Metrics'**
  String get wizardTypeMetric;

  /// No description provided for @wizardTypeHost.
  ///
  /// In en, this message translates to:
  /// **'Hosts'**
  String get wizardTypeHost;

  /// No description provided for @wizardTypeContainer.
  ///
  /// In en, this message translates to:
  /// **'Containers'**
  String get wizardTypeContainer;

  /// No description provided for @wizardMeasure.
  ///
  /// In en, this message translates to:
  /// **'Show'**
  String get wizardMeasure;

  /// No description provided for @wizardMeasureCount.
  ///
  /// In en, this message translates to:
  /// **'How many'**
  String get wizardMeasureCount;

  /// No description provided for @wizardMeasureAverage.
  ///
  /// In en, this message translates to:
  /// **'Average of'**
  String get wizardMeasureAverage;

  /// No description provided for @wizardMeasureSum.
  ///
  /// In en, this message translates to:
  /// **'Sum of'**
  String get wizardMeasureSum;

  /// No description provided for @wizardMeasureMin.
  ///
  /// In en, this message translates to:
  /// **'Smallest'**
  String get wizardMeasureMin;

  /// No description provided for @wizardMeasureMax.
  ///
  /// In en, this message translates to:
  /// **'Largest'**
  String get wizardMeasureMax;

  /// No description provided for @wizardMeasureUnique.
  ///
  /// In en, this message translates to:
  /// **'Distinct values'**
  String get wizardMeasureUnique;

  /// No description provided for @wizardMeasureMedian.
  ///
  /// In en, this message translates to:
  /// **'Median of'**
  String get wizardMeasureMedian;

  /// No description provided for @wizardMeasurePercentile.
  ///
  /// In en, this message translates to:
  /// **'Percentiles (50, 95, 99)'**
  String get wizardMeasurePercentile;

  /// No description provided for @wizardMeasureLatest.
  ///
  /// In en, this message translates to:
  /// **'Latest value'**
  String get wizardMeasureLatest;

  /// No description provided for @wizardAttribute.
  ///
  /// In en, this message translates to:
  /// **'Field'**
  String get wizardAttribute;

  /// No description provided for @wizardChooseAttribute.
  ///
  /// In en, this message translates to:
  /// **'Choose a field'**
  String get wizardChooseAttribute;

  /// No description provided for @wizardMetric.
  ///
  /// In en, this message translates to:
  /// **'Metric'**
  String get wizardMetric;

  /// No description provided for @wizardChooseMetric.
  ///
  /// In en, this message translates to:
  /// **'Choose a metric'**
  String get wizardChooseMetric;

  /// No description provided for @wizardFilters.
  ///
  /// In en, this message translates to:
  /// **'Only when'**
  String get wizardFilters;

  /// No description provided for @wizardAddFilter.
  ///
  /// In en, this message translates to:
  /// **'Add a condition'**
  String get wizardAddFilter;

  /// No description provided for @wizardRemoveFilter.
  ///
  /// In en, this message translates to:
  /// **'Remove the condition'**
  String get wizardRemoveFilter;

  /// No description provided for @wizardFilterKey.
  ///
  /// In en, this message translates to:
  /// **'Field'**
  String get wizardFilterKey;

  /// No description provided for @wizardFilterOp.
  ///
  /// In en, this message translates to:
  /// **'Condition'**
  String get wizardFilterOp;

  /// No description provided for @wizardFilterValue.
  ///
  /// In en, this message translates to:
  /// **'Value'**
  String get wizardFilterValue;

  /// No description provided for @wizardOpEq.
  ///
  /// In en, this message translates to:
  /// **'equals'**
  String get wizardOpEq;

  /// No description provided for @wizardOpNeq.
  ///
  /// In en, this message translates to:
  /// **'does not equal'**
  String get wizardOpNeq;

  /// No description provided for @wizardOpContains.
  ///
  /// In en, this message translates to:
  /// **'contains'**
  String get wizardOpContains;

  /// No description provided for @wizardOpLike.
  ///
  /// In en, this message translates to:
  /// **'matches (% wildcard)'**
  String get wizardOpLike;

  /// No description provided for @wizardOpGt.
  ///
  /// In en, this message translates to:
  /// **'greater than'**
  String get wizardOpGt;

  /// No description provided for @wizardOpGte.
  ///
  /// In en, this message translates to:
  /// **'at least'**
  String get wizardOpGte;

  /// No description provided for @wizardOpLt.
  ///
  /// In en, this message translates to:
  /// **'less than'**
  String get wizardOpLt;

  /// No description provided for @wizardOpLte.
  ///
  /// In en, this message translates to:
  /// **'at most'**
  String get wizardOpLte;

  /// No description provided for @wizardOpNull.
  ///
  /// In en, this message translates to:
  /// **'is empty'**
  String get wizardOpNull;

  /// No description provided for @wizardOpNotNull.
  ///
  /// In en, this message translates to:
  /// **'is not empty'**
  String get wizardOpNotNull;

  /// No description provided for @wizardGroupBy.
  ///
  /// In en, this message translates to:
  /// **'Split by'**
  String get wizardGroupBy;

  /// No description provided for @wizardAddGroupBy.
  ///
  /// In en, this message translates to:
  /// **'Add a split'**
  String get wizardAddGroupBy;

  /// No description provided for @wizardGroupByHint.
  ///
  /// In en, this message translates to:
  /// **'One row per value, for example per service.'**
  String get wizardGroupByHint;

  /// No description provided for @wizardLimit.
  ///
  /// In en, this message translates to:
  /// **'Top'**
  String get wizardLimit;

  /// No description provided for @wizardTimeseries.
  ///
  /// In en, this message translates to:
  /// **'Show over time'**
  String get wizardTimeseries;

  /// No description provided for @wizardRun.
  ///
  /// In en, this message translates to:
  /// **'Run the query'**
  String get wizardRun;

  /// No description provided for @wizardReset.
  ///
  /// In en, this message translates to:
  /// **'Start over'**
  String get wizardReset;

  /// No description provided for @wizardMissingAttribute.
  ///
  /// In en, this message translates to:
  /// **'Choose the field to measure.'**
  String get wizardMissingAttribute;

  /// No description provided for @wizardMissingMetric.
  ///
  /// In en, this message translates to:
  /// **'Choose a metric.'**
  String get wizardMissingMetric;

  /// No description provided for @wizardNoOptions.
  ///
  /// In en, this message translates to:
  /// **'Nothing to show for this range.'**
  String get wizardNoOptions;

  /// No description provided for @queryProblems.
  ///
  /// In en, this message translates to:
  /// **'Query problems'**
  String get queryProblems;

  /// No description provided for @queryProblem.
  ///
  /// In en, this message translates to:
  /// **'Line {line}, column {column}: {message}'**
  String queryProblem(int line, int column, String message);

  /// No description provided for @queryError.
  ///
  /// In en, this message translates to:
  /// **'Error'**
  String get queryError;

  /// No description provided for @queryWarning.
  ///
  /// In en, this message translates to:
  /// **'Warning'**
  String get queryWarning;

  /// No description provided for @queryExamples.
  ///
  /// In en, this message translates to:
  /// **'Examples'**
  String get queryExamples;

  /// No description provided for @queryExamplesHint.
  ///
  /// In en, this message translates to:
  /// **'Tap one to run it; you can edit it afterwards.'**
  String get queryExamplesHint;

  /// No description provided for @queryExampleLogsBySeverity.
  ///
  /// In en, this message translates to:
  /// **'Log count by severity'**
  String get queryExampleLogsBySeverity;

  /// No description provided for @queryExampleErrorsByService.
  ///
  /// In en, this message translates to:
  /// **'Error logs per service'**
  String get queryExampleErrorsByService;

  /// No description provided for @queryExampleSlowTransactions.
  ///
  /// In en, this message translates to:
  /// **'Slowest transactions (p50, p95)'**
  String get queryExampleSlowTransactions;

  /// No description provided for @queryExampleCpuByHost.
  ///
  /// In en, this message translates to:
  /// **'CPU usage per host'**
  String get queryExampleCpuByHost;

  /// No description provided for @queryExampleDurationHistogram.
  ///
  /// In en, this message translates to:
  /// **'Distribution of request durations'**
  String get queryExampleDurationHistogram;

  /// No description provided for @queryExampleTrafficVsYesterday.
  ///
  /// In en, this message translates to:
  /// **'Traffic compared with yesterday'**
  String get queryExampleTrafficVsYesterday;

  /// No description provided for @profileTabFlame.
  ///
  /// In en, this message translates to:
  /// **'Flame graph'**
  String get profileTabFlame;

  /// No description provided for @profileTabFunctions.
  ///
  /// In en, this message translates to:
  /// **'Functions'**
  String get profileTabFunctions;

  /// No description provided for @flameEmpty.
  ///
  /// In en, this message translates to:
  /// **'No samples in this range.'**
  String get flameEmpty;

  /// No description provided for @flameZoomHint.
  ///
  /// In en, this message translates to:
  /// **'Tap a frame to zoom in; press and hold for its name.'**
  String get flameZoomHint;

  /// No description provided for @flameBack.
  ///
  /// In en, this message translates to:
  /// **'Back up one'**
  String get flameBack;

  /// No description provided for @flameZoom.
  ///
  /// In en, this message translates to:
  /// **'zoom in'**
  String get flameZoom;

  /// No description provided for @flameShareOfAll.
  ///
  /// In en, this message translates to:
  /// **'{share}% of the profile'**
  String flameShareOfAll(String share);

  /// No description provided for @flameTooNarrow.
  ///
  /// In en, this message translates to:
  /// **'{count} frames are too narrow to draw at this width; tap the block above them to see them.'**
  String flameTooNarrow(int count);

  /// No description provided for @savedViewKept.
  ///
  /// In en, this message translates to:
  /// **'“{name}” saved'**
  String savedViewKept(String name);

  /// No description provided for @k8sTabOverview.
  ///
  /// In en, this message translates to:
  /// **'Overview'**
  String get k8sTabOverview;

  /// No description provided for @k8sTabWorkloads.
  ///
  /// In en, this message translates to:
  /// **'Workloads'**
  String get k8sTabWorkloads;

  /// No description provided for @k8sTabPods.
  ///
  /// In en, this message translates to:
  /// **'Pods'**
  String get k8sTabPods;

  /// No description provided for @k8sTabNodes.
  ///
  /// In en, this message translates to:
  /// **'Nodes'**
  String get k8sTabNodes;

  /// No description provided for @k8sCluster.
  ///
  /// In en, this message translates to:
  /// **'Cluster'**
  String get k8sCluster;

  /// No description provided for @k8sAllClusters.
  ///
  /// In en, this message translates to:
  /// **'All clusters'**
  String get k8sAllClusters;

  /// No description provided for @k8sAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get k8sAll;

  /// No description provided for @k8sEmpty.
  ///
  /// In en, this message translates to:
  /// **'No cluster has sent anything yet.'**
  String get k8sEmpty;

  /// No description provided for @k8sNotReporting.
  ///
  /// In en, this message translates to:
  /// **'Not reporting'**
  String get k8sNotReporting;

  /// No description provided for @k8sNotReady.
  ///
  /// In en, this message translates to:
  /// **'Not ready'**
  String get k8sNotReady;

  /// No description provided for @k8sReady.
  ///
  /// In en, this message translates to:
  /// **'Ready'**
  String get k8sReady;

  /// No description provided for @k8sUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get k8sUnknown;

  /// No description provided for @k8sUnschedulable.
  ///
  /// In en, this message translates to:
  /// **'Unschedulable'**
  String get k8sUnschedulable;

  /// No description provided for @k8sHealthy.
  ///
  /// In en, this message translates to:
  /// **'Healthy'**
  String get k8sHealthy;

  /// No description provided for @k8sDegraded.
  ///
  /// In en, this message translates to:
  /// **'Degraded'**
  String get k8sDegraded;

  /// No description provided for @k8sUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Unavailable'**
  String get k8sUnavailable;

  /// No description provided for @k8sNodesReady.
  ///
  /// In en, this message translates to:
  /// **'Nodes ready'**
  String get k8sNodesReady;

  /// No description provided for @k8sPods.
  ///
  /// In en, this message translates to:
  /// **'Pods'**
  String get k8sPods;

  /// No description provided for @k8sPodsNotReady.
  ///
  /// In en, this message translates to:
  /// **'Pods not ready'**
  String get k8sPodsNotReady;

  /// No description provided for @k8sPodsNotReadyHint.
  ///
  /// In en, this message translates to:
  /// **'Running but not ready'**
  String get k8sPodsNotReadyHint;

  /// No description provided for @k8sWorkloadsUnhealthy.
  ///
  /// In en, this message translates to:
  /// **'Unhealthy workloads'**
  String get k8sWorkloadsUnhealthy;

  /// No description provided for @k8sOfTotal.
  ///
  /// In en, this message translates to:
  /// **'of {count}'**
  String k8sOfTotal(int count);

  /// No description provided for @k8sRunning.
  ///
  /// In en, this message translates to:
  /// **'{count} running'**
  String k8sRunning(int count);

  /// No description provided for @k8sCpu.
  ///
  /// In en, this message translates to:
  /// **'CPU'**
  String get k8sCpu;

  /// No description provided for @k8sMemory.
  ///
  /// In en, this message translates to:
  /// **'Memory'**
  String get k8sMemory;

  /// No description provided for @k8sOfAllocatable.
  ///
  /// In en, this message translates to:
  /// **'{ratio}% of {value}'**
  String k8sOfAllocatable(String value, int ratio);

  /// No description provided for @k8sWorkloadsByKind.
  ///
  /// In en, this message translates to:
  /// **'Workloads by kind'**
  String get k8sWorkloadsByKind;

  /// No description provided for @k8sNoWorkloads.
  ///
  /// In en, this message translates to:
  /// **'No workloads in this range.'**
  String get k8sNoWorkloads;

  /// No description provided for @k8sUnhealthyCount.
  ///
  /// In en, this message translates to:
  /// **'{count} unhealthy'**
  String k8sUnhealthyCount(int count);

  /// No description provided for @k8sWarningEvents.
  ///
  /// In en, this message translates to:
  /// **'Warning events'**
  String get k8sWarningEvents;

  /// No description provided for @k8sNoWarnings.
  ///
  /// In en, this message translates to:
  /// **'No warning events in this range.'**
  String get k8sNoWarnings;

  /// No description provided for @k8sEventCount.
  ///
  /// In en, this message translates to:
  /// **'×{count}'**
  String k8sEventCount(int count);

  /// No description provided for @k8sNodes.
  ///
  /// In en, this message translates to:
  /// **'Nodes'**
  String get k8sNodes;

  /// No description provided for @k8sAllNodes.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get k8sAllNodes;

  /// No description provided for @k8sNoNodes.
  ///
  /// In en, this message translates to:
  /// **'No nodes in this range.'**
  String get k8sNoNodes;

  /// No description provided for @k8sNamespace.
  ///
  /// In en, this message translates to:
  /// **'Namespace'**
  String get k8sNamespace;

  /// No description provided for @k8sKind.
  ///
  /// In en, this message translates to:
  /// **'Kind'**
  String get k8sKind;

  /// No description provided for @k8sHealth.
  ///
  /// In en, this message translates to:
  /// **'Health'**
  String get k8sHealth;

  /// No description provided for @k8sPhase.
  ///
  /// In en, this message translates to:
  /// **'Phase'**
  String get k8sPhase;

  /// No description provided for @k8sReplicas.
  ///
  /// In en, this message translates to:
  /// **'Replicas'**
  String get k8sReplicas;

  /// No description provided for @k8sRestarts.
  ///
  /// In en, this message translates to:
  /// **'Restarts'**
  String get k8sRestarts;

  /// No description provided for @k8sWorkloadSearch.
  ///
  /// In en, this message translates to:
  /// **'Search workloads'**
  String get k8sWorkloadSearch;

  /// No description provided for @k8sPodSearch.
  ///
  /// In en, this message translates to:
  /// **'Search pods'**
  String get k8sPodSearch;

  /// No description provided for @k8sNodeSearch.
  ///
  /// In en, this message translates to:
  /// **'Search nodes'**
  String get k8sNodeSearch;

  /// No description provided for @k8sShown.
  ///
  /// In en, this message translates to:
  /// **'{shown} of {total} matches'**
  String k8sShown(int shown, int total);

  /// No description provided for @k8sCpuTrend.
  ///
  /// In en, this message translates to:
  /// **'CPU'**
  String get k8sCpuTrend;

  /// No description provided for @dbTabActivity.
  ///
  /// In en, this message translates to:
  /// **'Activity'**
  String get dbTabActivity;

  /// No description provided for @dbTabQueries.
  ///
  /// In en, this message translates to:
  /// **'Queries'**
  String get dbTabQueries;

  /// No description provided for @dbTabSessions.
  ///
  /// In en, this message translates to:
  /// **'Sessions'**
  String get dbTabSessions;

  /// No description provided for @dbActivityTitle.
  ///
  /// In en, this message translates to:
  /// **'Average active sessions'**
  String get dbActivityTitle;

  /// No description provided for @dbActivityAbout.
  ///
  /// In en, this message translates to:
  /// **'By wait type: whether the database is busy on CPU, on locks or on disk.'**
  String get dbActivityAbout;

  /// No description provided for @dbNoSamples.
  ///
  /// In en, this message translates to:
  /// **'No session samples in this range.'**
  String get dbNoSamples;

  /// No description provided for @dbWaits.
  ///
  /// In en, this message translates to:
  /// **'Wait events'**
  String get dbWaits;

  /// No description provided for @dbTopQueries.
  ///
  /// In en, this message translates to:
  /// **'Most sampled statements'**
  String get dbTopQueries;

  /// No description provided for @dbAas.
  ///
  /// In en, this message translates to:
  /// **'avg active sessions'**
  String get dbAas;

  /// No description provided for @dbNoQueries.
  ///
  /// In en, this message translates to:
  /// **'No statements in this range.'**
  String get dbNoQueries;

  /// No description provided for @dbQuerySearch.
  ///
  /// In en, this message translates to:
  /// **'Search statements'**
  String get dbQuerySearch;

  /// No description provided for @dbSortTime.
  ///
  /// In en, this message translates to:
  /// **'Time'**
  String get dbSortTime;

  /// No description provided for @dbSortCalls.
  ///
  /// In en, this message translates to:
  /// **'Calls'**
  String get dbSortCalls;

  /// No description provided for @dbSortAvg.
  ///
  /// In en, this message translates to:
  /// **'Average'**
  String get dbSortAvg;

  /// No description provided for @dbSortRows.
  ///
  /// In en, this message translates to:
  /// **'Rows'**
  String get dbSortRows;

  /// No description provided for @dbSortErrors.
  ///
  /// In en, this message translates to:
  /// **'Errors'**
  String get dbSortErrors;

  /// No description provided for @dbSortReads.
  ///
  /// In en, this message translates to:
  /// **'Reads'**
  String get dbSortReads;

  /// No description provided for @dbShare.
  ///
  /// In en, this message translates to:
  /// **'Share'**
  String get dbShare;

  /// No description provided for @dbThroughput.
  ///
  /// In en, this message translates to:
  /// **'Throughput'**
  String get dbThroughput;

  /// No description provided for @dbAvg.
  ///
  /// In en, this message translates to:
  /// **'Average'**
  String get dbAvg;

  /// No description provided for @dbRowsPerCall.
  ///
  /// In en, this message translates to:
  /// **'Rows per call'**
  String get dbRowsPerCall;

  /// No description provided for @dbErrors.
  ///
  /// In en, this message translates to:
  /// **'Errors'**
  String get dbErrors;

  /// No description provided for @dbPerSecond.
  ///
  /// In en, this message translates to:
  /// **'{value}/s'**
  String dbPerSecond(String value);

  /// No description provided for @dbNoSessions.
  ///
  /// In en, this message translates to:
  /// **'No open sessions right now.'**
  String get dbNoSessions;

  /// No description provided for @dbSampledAt.
  ///
  /// In en, this message translates to:
  /// **'Sampled {when}'**
  String dbSampledAt(String when);

  /// No description provided for @dbBlocking.
  ///
  /// In en, this message translates to:
  /// **'Blocking sessions'**
  String get dbBlocking;

  /// No description provided for @dbSessions.
  ///
  /// In en, this message translates to:
  /// **'Sessions'**
  String get dbSessions;

  /// No description provided for @dbBlocks.
  ///
  /// In en, this message translates to:
  /// **'blocks {count} sessions'**
  String dbBlocks(int count);

  /// No description provided for @dbQueryTitle.
  ///
  /// In en, this message translates to:
  /// **'Statement'**
  String get dbQueryTitle;

  /// No description provided for @dbQueryCost.
  ///
  /// In en, this message translates to:
  /// **'Cost'**
  String get dbQueryCost;

  /// No description provided for @dbCalls.
  ///
  /// In en, this message translates to:
  /// **'Calls'**
  String get dbCalls;

  /// No description provided for @dbTotalTime.
  ///
  /// In en, this message translates to:
  /// **'Total time'**
  String get dbTotalTime;

  /// No description provided for @dbRows.
  ///
  /// In en, this message translates to:
  /// **'Rows'**
  String get dbRows;

  /// No description provided for @dbNoIndex.
  ///
  /// In en, this message translates to:
  /// **'No index'**
  String get dbNoIndex;

  /// No description provided for @dbCacheHit.
  ///
  /// In en, this message translates to:
  /// **'Cache hit'**
  String get dbCacheHit;

  /// No description provided for @dbAvgTrend.
  ///
  /// In en, this message translates to:
  /// **'Average time'**
  String get dbAvgTrend;

  /// No description provided for @dbPlans.
  ///
  /// In en, this message translates to:
  /// **'Plans'**
  String get dbPlans;

  /// No description provided for @dbCurrentPlan.
  ///
  /// In en, this message translates to:
  /// **'current'**
  String get dbCurrentPlan;

  /// No description provided for @dbPlanChanged.
  ///
  /// In en, this message translates to:
  /// **'plan changed'**
  String get dbPlanChanged;

  /// No description provided for @dbPlanCost.
  ///
  /// In en, this message translates to:
  /// **'cost'**
  String get dbPlanCost;

  /// No description provided for @dbCallers.
  ///
  /// In en, this message translates to:
  /// **'Calling services'**
  String get dbCallers;

  /// No description provided for @dbSourceApplications.
  ///
  /// In en, this message translates to:
  /// **'From applications'**
  String get dbSourceApplications;

  /// No description provided for @dbSourceServers.
  ///
  /// In en, this message translates to:
  /// **'From servers'**
  String get dbSourceServers;

  /// No description provided for @dbAppHint.
  ///
  /// In en, this message translates to:
  /// **'These durations are what the applications measured, so they include the network and waiting for a connection. Wait events and sessions need a connection to the server: see From servers.'**
  String get dbAppHint;

  /// No description provided for @dbAppSearch.
  ///
  /// In en, this message translates to:
  /// **'Search statements'**
  String get dbAppSearch;

  /// No description provided for @dbAppServices.
  ///
  /// In en, this message translates to:
  /// **'Services'**
  String get dbAppServices;

  /// No description provided for @dbAppPlan.
  ///
  /// In en, this message translates to:
  /// **'Execution plan'**
  String get dbAppPlan;

  /// No description provided for @dbAppGeneric.
  ///
  /// In en, this message translates to:
  /// **'Generic plan: made without the parameter values, so it can differ from what the slow call used.'**
  String get dbAppGeneric;

  /// No description provided for @dbAppNoPlan.
  ///
  /// In en, this message translates to:
  /// **'No plan captured. Plans come from an agent with explaining turned on, such as WithExplain in the Go pgx package.'**
  String get dbAppNoPlan;

  /// No description provided for @dbAppEmpty.
  ///
  /// In en, this message translates to:
  /// **'No application sent a database call in this range. APM agents report them on their own, with no connection to the database.'**
  String get dbAppEmpty;

  /// No description provided for @dbServerView.
  ///
  /// In en, this message translates to:
  /// **'Server view'**
  String get dbServerView;

  /// No description provided for @dbNotMonitored.
  ///
  /// In en, this message translates to:
  /// **'Not monitored on the database server'**
  String get dbNotMonitored;

  /// No description provided for @apmSortService.
  ///
  /// In en, this message translates to:
  /// **'Service'**
  String get apmSortService;

  /// No description provided for @apmSortEnvironment.
  ///
  /// In en, this message translates to:
  /// **'Environment'**
  String get apmSortEnvironment;

  /// No description provided for @apmSortThroughput.
  ///
  /// In en, this message translates to:
  /// **'Throughput'**
  String get apmSortThroughput;

  /// No description provided for @apmSortErrorRate.
  ///
  /// In en, this message translates to:
  /// **'Error rate'**
  String get apmSortErrorRate;

  /// No description provided for @apmSortLastSeen.
  ///
  /// In en, this message translates to:
  /// **'Last seen'**
  String get apmSortLastSeen;

  /// No description provided for @apmSortTransaction.
  ///
  /// In en, this message translates to:
  /// **'Transaction'**
  String get apmSortTransaction;

  /// No description provided for @apmSortStatement.
  ///
  /// In en, this message translates to:
  /// **'Statement'**
  String get apmSortStatement;

  /// No description provided for @apmSortDatabase.
  ///
  /// In en, this message translates to:
  /// **'Database'**
  String get apmSortDatabase;

  /// No description provided for @apmSortInstance.
  ///
  /// In en, this message translates to:
  /// **'Instance'**
  String get apmSortInstance;

  /// No description provided for @apmSortHost.
  ///
  /// In en, this message translates to:
  /// **'Host'**
  String get apmSortHost;

  /// No description provided for @apmSortCalls.
  ///
  /// In en, this message translates to:
  /// **'Calls'**
  String get apmSortCalls;

  /// No description provided for @apmSortAas.
  ///
  /// In en, this message translates to:
  /// **'Avg active sessions'**
  String get apmSortAas;

  /// No description provided for @apmSortTopWait.
  ///
  /// In en, this message translates to:
  /// **'Top wait'**
  String get apmSortTopWait;

  /// No description provided for @apmSortWaitType.
  ///
  /// In en, this message translates to:
  /// **'Wait type'**
  String get apmSortWaitType;

  /// No description provided for @apmSortWaitEvent.
  ///
  /// In en, this message translates to:
  /// **'Wait event'**
  String get apmSortWaitEvent;

  /// No description provided for @apmSortShare.
  ///
  /// In en, this message translates to:
  /// **'Share of time'**
  String get apmSortShare;

  /// No description provided for @apmSortStart.
  ///
  /// In en, this message translates to:
  /// **'Start'**
  String get apmSortStart;

  /// No description provided for @apmSortDuration.
  ///
  /// In en, this message translates to:
  /// **'Duration'**
  String get apmSortDuration;

  /// No description provided for @deploymentsWindowLabel.
  ///
  /// In en, this message translates to:
  /// **'Window'**
  String get deploymentsWindowLabel;

  /// No description provided for @deploymentsWindow15m.
  ///
  /// In en, this message translates to:
  /// **'15 minutes'**
  String get deploymentsWindow15m;

  /// No description provided for @deploymentsWindow30m.
  ///
  /// In en, this message translates to:
  /// **'30 minutes'**
  String get deploymentsWindow30m;

  /// No description provided for @deploymentsWindow1h.
  ///
  /// In en, this message translates to:
  /// **'1 hour'**
  String get deploymentsWindow1h;

  /// No description provided for @deploymentsWindow3h.
  ///
  /// In en, this message translates to:
  /// **'3 hours'**
  String get deploymentsWindow3h;

  /// No description provided for @deploymentsNoNewErrors.
  ///
  /// In en, this message translates to:
  /// **'No new error groups.'**
  String get deploymentsNoNewErrors;

  /// No description provided for @txRelatedLogs.
  ///
  /// In en, this message translates to:
  /// **'Related logs'**
  String get txRelatedLogs;

  /// No description provided for @txTraces.
  ///
  /// In en, this message translates to:
  /// **'Traces of this transaction'**
  String get txTraces;

  /// No description provided for @txHistogram.
  ///
  /// In en, this message translates to:
  /// **'Latency distribution'**
  String get txHistogram;

  /// No description provided for @txLatency.
  ///
  /// In en, this message translates to:
  /// **'Latency'**
  String get txLatency;

  /// No description provided for @txSlowest.
  ///
  /// In en, this message translates to:
  /// **'Slowest traces'**
  String get txSlowest;

  /// No description provided for @txNoTraces.
  ///
  /// In en, this message translates to:
  /// **'No traces in this range.'**
  String get txNoTraces;

  /// No description provided for @containersHost.
  ///
  /// In en, this message translates to:
  /// **'Host'**
  String get containersHost;

  /// No description provided for @containersAllHosts.
  ///
  /// In en, this message translates to:
  /// **'All hosts'**
  String get containersAllHosts;

  /// No description provided for @containersProject.
  ///
  /// In en, this message translates to:
  /// **'Project'**
  String get containersProject;

  /// No description provided for @containersAllProjects.
  ///
  /// In en, this message translates to:
  /// **'All projects'**
  String get containersAllProjects;

  /// No description provided for @containersNoProject.
  ///
  /// In en, this message translates to:
  /// **'No project'**
  String get containersNoProject;

  /// No description provided for @containersState.
  ///
  /// In en, this message translates to:
  /// **'State'**
  String get containersState;

  /// No description provided for @containersAllStates.
  ///
  /// In en, this message translates to:
  /// **'All states'**
  String get containersAllStates;

  /// No description provided for @containersGroup.
  ///
  /// In en, this message translates to:
  /// **'Group'**
  String get containersGroup;

  /// No description provided for @containersUngrouped.
  ///
  /// In en, this message translates to:
  /// **'Standalone'**
  String get containersUngrouped;

  /// No description provided for @containersRunning.
  ///
  /// In en, this message translates to:
  /// **'{running}/{count} running'**
  String containersRunning(int running, int count);

  /// No description provided for @containersShown.
  ///
  /// In en, this message translates to:
  /// **'{shown} of {total} containers'**
  String containersShown(int shown, int total);

  /// No description provided for @costsServices.
  ///
  /// In en, this message translates to:
  /// **'Services'**
  String get costsServices;

  /// No description provided for @costsBuckets.
  ///
  /// In en, this message translates to:
  /// **'Breakdown'**
  String get costsBuckets;

  /// No description provided for @costsBucketServices.
  ///
  /// In en, this message translates to:
  /// **'Services'**
  String get costsBucketServices;

  /// No description provided for @costsBucketServicesHelp.
  ///
  /// In en, this message translates to:
  /// **'Containers linked to an APM service.'**
  String get costsBucketServicesHelp;

  /// No description provided for @costsBucketUnallocated.
  ///
  /// In en, this message translates to:
  /// **'Unallocated'**
  String get costsBucketUnallocated;

  /// No description provided for @costsBucketUnallocatedHelp.
  ///
  /// In en, this message translates to:
  /// **'Containers with no linked service.'**
  String get costsBucketUnallocatedHelp;

  /// No description provided for @costsBucketUnattributed.
  ///
  /// In en, this message translates to:
  /// **'Outside containers'**
  String get costsBucketUnattributed;

  /// No description provided for @costsBucketUnattributedHelp.
  ///
  /// In en, this message translates to:
  /// **'Host usage no container explains.'**
  String get costsBucketUnattributedHelp;

  /// No description provided for @costsBucketIdle.
  ///
  /// In en, this message translates to:
  /// **'Idle'**
  String get costsBucketIdle;

  /// No description provided for @costsBucketIdleHelp.
  ///
  /// In en, this message translates to:
  /// **'Capacity nobody used; never spread over the services.'**
  String get costsBucketIdleHelp;

  /// No description provided for @costsTrend.
  ///
  /// In en, this message translates to:
  /// **'Trend'**
  String get costsTrend;

  /// No description provided for @costsTrendTotal.
  ///
  /// In en, this message translates to:
  /// **'total'**
  String get costsTrendTotal;

  /// No description provided for @costsTrendIdle.
  ///
  /// In en, this message translates to:
  /// **'idle'**
  String get costsTrendIdle;

  /// No description provided for @costsByService.
  ///
  /// In en, this message translates to:
  /// **'By service'**
  String get costsByService;

  /// No description provided for @costsContainers.
  ///
  /// In en, this message translates to:
  /// **'{count} containers'**
  String costsContainers(int count);

  /// No description provided for @cloudTitle.
  ///
  /// In en, this message translates to:
  /// **'Cloud connections'**
  String get cloudTitle;

  /// No description provided for @cloudOpen.
  ///
  /// In en, this message translates to:
  /// **'Cloud connections'**
  String get cloudOpen;

  /// No description provided for @cloudOpenHint.
  ///
  /// In en, this message translates to:
  /// **'Metrics of managed services: AWS, Azure, GCP.'**
  String get cloudOpenHint;

  /// No description provided for @cloudEmpty.
  ///
  /// In en, this message translates to:
  /// **'No cloud connections yet.'**
  String get cloudEmpty;

  /// No description provided for @cloudNoSecretsKey.
  ///
  /// In en, this message translates to:
  /// **'This installation has no OPENLOG_SECRETS_KEY, so credentials cannot be stored and no connection can exist.'**
  String get cloudNoSecretsKey;

  /// No description provided for @cloudNoCredentials.
  ///
  /// In en, this message translates to:
  /// **'No credentials'**
  String get cloudNoCredentials;

  /// No description provided for @cloudStateOk.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get cloudStateOk;

  /// No description provided for @cloudStatePartial.
  ///
  /// In en, this message translates to:
  /// **'Partial'**
  String get cloudStatePartial;

  /// No description provided for @cloudStateError.
  ///
  /// In en, this message translates to:
  /// **'Error'**
  String get cloudStateError;

  /// No description provided for @cloudStatePaused.
  ///
  /// In en, this message translates to:
  /// **'Paused'**
  String get cloudStatePaused;

  /// No description provided for @cloudStateUnknown.
  ///
  /// In en, this message translates to:
  /// **'Not yet'**
  String get cloudStateUnknown;

  /// No description provided for @cloudNever.
  ///
  /// In en, this message translates to:
  /// **'never'**
  String get cloudNever;

  /// No description provided for @cloudCollected.
  ///
  /// In en, this message translates to:
  /// **'Collected'**
  String get cloudCollected;

  /// No description provided for @cloudCollectedN.
  ///
  /// In en, this message translates to:
  /// **'{count} data points'**
  String cloudCollectedN(int count);

  /// No description provided for @cloudApiCalls.
  ///
  /// In en, this message translates to:
  /// **'{count} API calls'**
  String cloudApiCalls(int count);

  /// No description provided for @cloudThrottled.
  ///
  /// In en, this message translates to:
  /// **'throttled {count} times'**
  String cloudThrottled(int count);

  /// No description provided for @cloudNext.
  ///
  /// In en, this message translates to:
  /// **'next {when}'**
  String cloudNext(String when);

  /// No description provided for @cloudConsecutiveErrors.
  ///
  /// In en, this message translates to:
  /// **'{count} failures in a row; the next poll is backed off.'**
  String cloudConsecutiveErrors(int count);

  /// No description provided for @cloudRegions.
  ///
  /// In en, this message translates to:
  /// **'{count} regions'**
  String cloudRegions(int count);

  /// No description provided for @cloudSubscriptions.
  ///
  /// In en, this message translates to:
  /// **'{count} subscriptions'**
  String cloudSubscriptions(int count);

  /// No description provided for @cloudProjects.
  ///
  /// In en, this message translates to:
  /// **'{count} projects'**
  String cloudProjects(int count);

  /// No description provided for @cloudScopes.
  ///
  /// In en, this message translates to:
  /// **'{count} scopes'**
  String cloudScopes(int count);

  /// No description provided for @cloudServices.
  ///
  /// In en, this message translates to:
  /// **'{count} services'**
  String cloudServices(int count);

  /// No description provided for @cloudEvery.
  ///
  /// In en, this message translates to:
  /// **'every {minutes} minutes'**
  String cloudEvery(int minutes);

  /// No description provided for @cloudCaps.
  ///
  /// In en, this message translates to:
  /// **'at most {metrics} metrics and {calls} calls per poll'**
  String cloudCaps(int metrics, int calls);

  /// No description provided for @cloudRuns.
  ///
  /// In en, this message translates to:
  /// **'Recent polls'**
  String get cloudRuns;

  /// No description provided for @cloudNoRuns.
  ///
  /// In en, this message translates to:
  /// **'No polls yet.'**
  String get cloudNoRuns;

  /// No description provided for @cloudCheckCredentials.
  ///
  /// In en, this message translates to:
  /// **'Required for this provider.'**
  String get cloudCheckCredentials;

  /// No description provided for @cloudCheckInterval.
  ///
  /// In en, this message translates to:
  /// **'Enter 60 to 86400 seconds.'**
  String get cloudCheckInterval;

  /// No description provided for @cloudCheckMaxCalls.
  ///
  /// In en, this message translates to:
  /// **'Enter 1 to 5000.'**
  String get cloudCheckMaxCalls;

  /// No description provided for @cloudCheckMaxMetrics.
  ///
  /// In en, this message translates to:
  /// **'Enter 100 to 200000.'**
  String get cloudCheckMaxMetrics;

  /// No description provided for @cloudCheckRequired.
  ///
  /// In en, this message translates to:
  /// **'Required.'**
  String get cloudCheckRequired;

  /// No description provided for @cloudCheckScopes.
  ///
  /// In en, this message translates to:
  /// **'Enter at least one scope; letters, digits, \'-\', \'_\' and \'.\' only.'**
  String get cloudCheckScopes;

  /// No description provided for @cloudCheckServices.
  ///
  /// In en, this message translates to:
  /// **'Choose at least one service.'**
  String get cloudCheckServices;

  /// No description provided for @cloudCredentialAccessKeyId.
  ///
  /// In en, this message translates to:
  /// **'Access key ID'**
  String get cloudCredentialAccessKeyId;

  /// No description provided for @cloudCredentialClientEmail.
  ///
  /// In en, this message translates to:
  /// **'Service account e-mail'**
  String get cloudCredentialClientEmail;

  /// No description provided for @cloudCredentialClientId.
  ///
  /// In en, this message translates to:
  /// **'Application (client) ID'**
  String get cloudCredentialClientId;

  /// No description provided for @cloudCredentialClientSecret.
  ///
  /// In en, this message translates to:
  /// **'Client secret'**
  String get cloudCredentialClientSecret;

  /// No description provided for @cloudCredentialPrivateKey.
  ///
  /// In en, this message translates to:
  /// **'Private key (PEM)'**
  String get cloudCredentialPrivateKey;

  /// No description provided for @cloudCredentialSecretAccessKey.
  ///
  /// In en, this message translates to:
  /// **'Secret access key'**
  String get cloudCredentialSecretAccessKey;

  /// No description provided for @cloudCredentialSessionToken.
  ///
  /// In en, this message translates to:
  /// **'Session token (optional)'**
  String get cloudCredentialSessionToken;

  /// No description provided for @cloudCredentialTenantId.
  ///
  /// In en, this message translates to:
  /// **'Directory (tenant) ID'**
  String get cloudCredentialTenantId;

  /// No description provided for @cloudCredentialTokenUri.
  ///
  /// In en, this message translates to:
  /// **'Token URI (optional)'**
  String get cloudCredentialTokenUri;

  /// No description provided for @cloudDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'“{name}” is not polled any more, and its stored credentials are deleted.'**
  String cloudDeleteBody(String name);

  /// No description provided for @cloudDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete this connection?'**
  String get cloudDeleteTitle;

  /// No description provided for @cloudDetailAllScopes.
  ///
  /// In en, this message translates to:
  /// **'All scopes'**
  String get cloudDetailAllScopes;

  /// No description provided for @cloudDetailFilterScope.
  ///
  /// In en, this message translates to:
  /// **'Scope'**
  String get cloudDetailFilterScope;

  /// No description provided for @cloudFormCreate.
  ///
  /// In en, this message translates to:
  /// **'Create connection'**
  String get cloudFormCreate;

  /// No description provided for @cloudFormCreateTitle.
  ///
  /// In en, this message translates to:
  /// **'New cloud connection'**
  String get cloudFormCreateTitle;

  /// No description provided for @cloudFormCredentialsKept.
  ///
  /// In en, this message translates to:
  /// **'Credentials are stored. Leave the fields empty to keep them, or enter new ones to replace them.'**
  String get cloudFormCredentialsKept;

  /// No description provided for @cloudFormCredentialsNever.
  ///
  /// In en, this message translates to:
  /// **'Credentials are stored encrypted and are never shown again.'**
  String get cloudFormCredentialsNever;

  /// No description provided for @cloudFormCredentialsTitle.
  ///
  /// In en, this message translates to:
  /// **'Credentials'**
  String get cloudFormCredentialsTitle;

  /// No description provided for @cloudFormEditTitle.
  ///
  /// In en, this message translates to:
  /// **'Edit cloud connection'**
  String get cloudFormEditTitle;

  /// No description provided for @cloudFormEnabled.
  ///
  /// In en, this message translates to:
  /// **'Enabled'**
  String get cloudFormEnabled;

  /// No description provided for @cloudFormEnabledHint.
  ///
  /// In en, this message translates to:
  /// **'A paused connection keeps its settings but is not polled.'**
  String get cloudFormEnabledHint;

  /// No description provided for @cloudFormInterval.
  ///
  /// In en, this message translates to:
  /// **'Poll interval'**
  String get cloudFormInterval;

  /// No description provided for @cloudFormIntervalHint.
  ///
  /// In en, this message translates to:
  /// **'1 minute to 1 day; every scope is polled on its own schedule'**
  String get cloudFormIntervalHint;

  /// No description provided for @cloudFormLimitsTitle.
  ///
  /// In en, this message translates to:
  /// **'Schedule and limits'**
  String get cloudFormLimitsTitle;

  /// No description provided for @cloudFormMaxCalls.
  ///
  /// In en, this message translates to:
  /// **'Provider requests per poll'**
  String get cloudFormMaxCalls;

  /// No description provided for @cloudFormMaxCallsHint.
  ///
  /// In en, this message translates to:
  /// **'1–5000; these APIs are billed per request'**
  String get cloudFormMaxCallsHint;

  /// No description provided for @cloudFormMaxMetrics.
  ///
  /// In en, this message translates to:
  /// **'Data points per poll'**
  String get cloudFormMaxMetrics;

  /// No description provided for @cloudFormMaxMetricsHint.
  ///
  /// In en, this message translates to:
  /// **'100–200000; reaching it makes the poll partial'**
  String get cloudFormMaxMetricsHint;

  /// No description provided for @cloudFormName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get cloudFormName;

  /// No description provided for @cloudFormProvider.
  ///
  /// In en, this message translates to:
  /// **'Provider'**
  String get cloudFormProvider;

  /// No description provided for @cloudFormSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get cloudFormSave;

  /// No description provided for @cloudFormScopesHint.
  ///
  /// In en, this message translates to:
  /// **'One per line, for example eu-central-1'**
  String get cloudFormScopesHint;

  /// No description provided for @cloudFormServices.
  ///
  /// In en, this message translates to:
  /// **'Services'**
  String get cloudFormServices;

  /// No description provided for @cloudFormServicesHint.
  ///
  /// In en, this message translates to:
  /// **'What to collect from this account'**
  String get cloudFormServicesHint;

  /// No description provided for @cloudFormTest.
  ///
  /// In en, this message translates to:
  /// **'Test connection'**
  String get cloudFormTest;

  /// No description provided for @cloudFormTestOk.
  ///
  /// In en, this message translates to:
  /// **'The credentials can read metrics of this {scope}.'**
  String cloudFormTestOk(String scope);

  /// No description provided for @cloudFormTesting.
  ///
  /// In en, this message translates to:
  /// **'Testing…'**
  String get cloudFormTesting;

  /// No description provided for @cloudNew.
  ///
  /// In en, this message translates to:
  /// **'New connection'**
  String get cloudNew;

  /// No description provided for @cloudReadOnly.
  ///
  /// In en, this message translates to:
  /// **'Your role can see cloud connections but not change them.'**
  String get cloudReadOnly;

  /// No description provided for @cloudScopeManyProject.
  ///
  /// In en, this message translates to:
  /// **'Projects'**
  String get cloudScopeManyProject;

  /// No description provided for @cloudScopeManyRegion.
  ///
  /// In en, this message translates to:
  /// **'Regions'**
  String get cloudScopeManyRegion;

  /// No description provided for @cloudScopeManyScope.
  ///
  /// In en, this message translates to:
  /// **'Scopes'**
  String get cloudScopeManyScope;

  /// No description provided for @cloudScopeManySubscription.
  ///
  /// In en, this message translates to:
  /// **'Subscriptions'**
  String get cloudScopeManySubscription;

  /// No description provided for @cloudScopeOneProject.
  ///
  /// In en, this message translates to:
  /// **'Project'**
  String get cloudScopeOneProject;

  /// No description provided for @cloudScopeOneRegion.
  ///
  /// In en, this message translates to:
  /// **'Region'**
  String get cloudScopeOneRegion;

  /// No description provided for @cloudScopeOneScope.
  ///
  /// In en, this message translates to:
  /// **'Scope'**
  String get cloudScopeOneScope;

  /// No description provided for @cloudScopeOneSubscription.
  ///
  /// In en, this message translates to:
  /// **'Subscription'**
  String get cloudScopeOneSubscription;

  /// No description provided for @cloudServiceAzureCosmos.
  ///
  /// In en, this message translates to:
  /// **'Cosmos DB'**
  String get cloudServiceAzureCosmos;

  /// No description provided for @cloudServiceAzureFunctions.
  ///
  /// In en, this message translates to:
  /// **'Functions'**
  String get cloudServiceAzureFunctions;

  /// No description provided for @cloudServiceAzureSql.
  ///
  /// In en, this message translates to:
  /// **'Azure SQL'**
  String get cloudServiceAzureSql;

  /// No description provided for @cloudServiceAzureStorage.
  ///
  /// In en, this message translates to:
  /// **'Storage accounts'**
  String get cloudServiceAzureStorage;

  /// No description provided for @cloudServiceAzureVm.
  ///
  /// In en, this message translates to:
  /// **'Virtual machines'**
  String get cloudServiceAzureVm;

  /// No description provided for @cloudServiceCloudFunctions.
  ///
  /// In en, this message translates to:
  /// **'Cloud Functions'**
  String get cloudServiceCloudFunctions;

  /// No description provided for @cloudServiceCloudSql.
  ///
  /// In en, this message translates to:
  /// **'Cloud SQL'**
  String get cloudServiceCloudSql;

  /// No description provided for @cloudServiceDynamodb.
  ///
  /// In en, this message translates to:
  /// **'DynamoDB'**
  String get cloudServiceDynamodb;

  /// No description provided for @cloudServiceElasticache.
  ///
  /// In en, this message translates to:
  /// **'ElastiCache'**
  String get cloudServiceElasticache;

  /// No description provided for @cloudServiceElb.
  ///
  /// In en, this message translates to:
  /// **'Load balancers'**
  String get cloudServiceElb;

  /// No description provided for @cloudServiceGce.
  ///
  /// In en, this message translates to:
  /// **'Compute Engine'**
  String get cloudServiceGce;

  /// No description provided for @cloudServiceGcs.
  ///
  /// In en, this message translates to:
  /// **'Cloud Storage'**
  String get cloudServiceGcs;

  /// No description provided for @cloudServiceLambda.
  ///
  /// In en, this message translates to:
  /// **'Lambda'**
  String get cloudServiceLambda;

  /// No description provided for @cloudServicePubsub.
  ///
  /// In en, this message translates to:
  /// **'Pub/Sub'**
  String get cloudServicePubsub;

  /// No description provided for @cloudServiceRds.
  ///
  /// In en, this message translates to:
  /// **'RDS'**
  String get cloudServiceRds;

  /// No description provided for @cloudServiceS3.
  ///
  /// In en, this message translates to:
  /// **'S3'**
  String get cloudServiceS3;

  /// No description provided for @cloudServiceSqs.
  ///
  /// In en, this message translates to:
  /// **'SQS'**
  String get cloudServiceSqs;

  /// No description provided for @fleetRollout.
  ///
  /// In en, this message translates to:
  /// **'Rollout'**
  String get fleetRollout;

  /// No description provided for @fleetNoRollout.
  ///
  /// In en, this message translates to:
  /// **'No rollout is running.'**
  String get fleetNoRollout;

  /// No description provided for @fleetPause.
  ///
  /// In en, this message translates to:
  /// **'Pause'**
  String get fleetPause;

  /// No description provided for @fleetConfirmPause.
  ///
  /// In en, this message translates to:
  /// **'Pause'**
  String get fleetConfirmPause;

  /// No description provided for @fleetResume.
  ///
  /// In en, this message translates to:
  /// **'Resume'**
  String get fleetResume;

  /// No description provided for @fleetConfirmResume.
  ///
  /// In en, this message translates to:
  /// **'Resume'**
  String get fleetConfirmResume;

  /// No description provided for @fleetDeployNow.
  ///
  /// In en, this message translates to:
  /// **'Deploy to all'**
  String get fleetDeployNow;

  /// No description provided for @fleetConfirmDeployNow.
  ///
  /// In en, this message translates to:
  /// **'Go to the last wave'**
  String get fleetConfirmDeployNow;

  /// No description provided for @fleetRollback.
  ///
  /// In en, this message translates to:
  /// **'Roll back to {version}'**
  String fleetRollback(String version);

  /// No description provided for @fleetConfirmRollback.
  ///
  /// In en, this message translates to:
  /// **'Roll back'**
  String get fleetConfirmRollback;

  /// No description provided for @fleetHistory.
  ///
  /// In en, this message translates to:
  /// **'Earlier rollouts'**
  String get fleetHistory;

  /// No description provided for @fleetRolloutPatch.
  ///
  /// In en, this message translates to:
  /// **'Patch rollout'**
  String get fleetRolloutPatch;

  /// No description provided for @fleetRolloutUpgrade.
  ///
  /// In en, this message translates to:
  /// **'Upgrade to {version}'**
  String fleetRolloutUpgrade(String version);

  /// No description provided for @fleetRolloutRollback.
  ///
  /// In en, this message translates to:
  /// **'Rollback to {version}'**
  String fleetRolloutRollback(String version);

  /// No description provided for @fleetRolloutActive.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get fleetRolloutActive;

  /// No description provided for @fleetRolloutPaused.
  ///
  /// In en, this message translates to:
  /// **'Paused'**
  String get fleetRolloutPaused;

  /// No description provided for @fleetRolloutHalted.
  ///
  /// In en, this message translates to:
  /// **'Halted'**
  String get fleetRolloutHalted;

  /// No description provided for @fleetRolloutCompleted.
  ///
  /// In en, this message translates to:
  /// **'Completed'**
  String get fleetRolloutCompleted;

  /// No description provided for @fleetRolloutSuperseded.
  ///
  /// In en, this message translates to:
  /// **'Superseded'**
  String get fleetRolloutSuperseded;

  /// No description provided for @fleetWave.
  ///
  /// In en, this message translates to:
  /// **'wave {wave} of {total} · {percent}% of the fleet'**
  String fleetWave(int wave, int total, int percent);

  /// No description provided for @fleetSucceeded.
  ///
  /// In en, this message translates to:
  /// **'{count} succeeded'**
  String fleetSucceeded(int count);

  /// No description provided for @fleetFailedCount.
  ///
  /// In en, this message translates to:
  /// **'{count} failed'**
  String fleetFailedCount(int count);

  /// No description provided for @fleetPending.
  ///
  /// In en, this message translates to:
  /// **'{count} pending'**
  String fleetPending(int count);

  /// No description provided for @fleetNextWave.
  ///
  /// In en, this message translates to:
  /// **'next wave {when}'**
  String fleetNextWave(String when);

  /// No description provided for @fleetPolicy.
  ///
  /// In en, this message translates to:
  /// **'Update policy'**
  String get fleetPolicy;

  /// No description provided for @fleetPolicyEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit the policy'**
  String get fleetPolicyEdit;

  /// No description provided for @fleetModeOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get fleetModeOff;

  /// No description provided for @fleetModeNotify.
  ///
  /// In en, this message translates to:
  /// **'Notify'**
  String get fleetModeNotify;

  /// No description provided for @fleetModeAuto.
  ///
  /// In en, this message translates to:
  /// **'Automatic'**
  String get fleetModeAuto;

  /// No description provided for @fleetPinned.
  ///
  /// In en, this message translates to:
  /// **'pinned to {version}'**
  String fleetPinned(String version);

  /// No description provided for @fleetWaves.
  ///
  /// In en, this message translates to:
  /// **'waves: {waves}%'**
  String fleetWaves(String waves);

  /// No description provided for @fleetSoak.
  ///
  /// In en, this message translates to:
  /// **'{minutes} min soak'**
  String fleetSoak(int minutes);

  /// No description provided for @fleetHalt.
  ///
  /// In en, this message translates to:
  /// **'halts at {percent}% failures'**
  String fleetHalt(int percent);

  /// No description provided for @fleetWindows.
  ///
  /// In en, this message translates to:
  /// **'{count} maintenance windows'**
  String fleetWindows(int count);

  /// No description provided for @fleetPolicyDescription.
  ///
  /// In en, this message translates to:
  /// **'Applies to every agent of this organization. Agents pick up changes on their next sync.'**
  String get fleetPolicyDescription;

  /// No description provided for @fleetPolicyMode.
  ///
  /// In en, this message translates to:
  /// **'Mode'**
  String get fleetPolicyMode;

  /// No description provided for @fleetPolicyModesOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get fleetPolicyModesOff;

  /// No description provided for @fleetPolicyModesNotify.
  ///
  /// In en, this message translates to:
  /// **'Notify only'**
  String get fleetPolicyModesNotify;

  /// No description provided for @fleetPolicyModesAuto.
  ///
  /// In en, this message translates to:
  /// **'Automatic'**
  String get fleetPolicyModesAuto;

  /// No description provided for @fleetPolicyModeHelpOff.
  ///
  /// In en, this message translates to:
  /// **'Agents are never updated.'**
  String get fleetPolicyModeHelpOff;

  /// No description provided for @fleetPolicyModeHelpNotify.
  ///
  /// In en, this message translates to:
  /// **'Show available updates, change nothing.'**
  String get fleetPolicyModeHelpNotify;

  /// No description provided for @fleetPolicyModeHelpAuto.
  ///
  /// In en, this message translates to:
  /// **'Roll out new versions in waves.'**
  String get fleetPolicyModeHelpAuto;

  /// No description provided for @fleetPolicyChannel.
  ///
  /// In en, this message translates to:
  /// **'Channel'**
  String get fleetPolicyChannel;

  /// No description provided for @fleetPolicyChannelsStable.
  ///
  /// In en, this message translates to:
  /// **'Stable'**
  String get fleetPolicyChannelsStable;

  /// No description provided for @fleetPolicyChannelsBeta.
  ///
  /// In en, this message translates to:
  /// **'Beta (includes stable)'**
  String get fleetPolicyChannelsBeta;

  /// No description provided for @fleetPolicyTarget.
  ///
  /// In en, this message translates to:
  /// **'Target'**
  String get fleetPolicyTarget;

  /// No description provided for @fleetPolicyTargetsLatest.
  ///
  /// In en, this message translates to:
  /// **'Latest release'**
  String get fleetPolicyTargetsLatest;

  /// No description provided for @fleetPolicyTargetsPatch.
  ///
  /// In en, this message translates to:
  /// **'Latest patch of the running minor'**
  String get fleetPolicyTargetsPatch;

  /// No description provided for @fleetPolicyTargetsPinned.
  ///
  /// In en, this message translates to:
  /// **'Pinned version'**
  String get fleetPolicyTargetsPinned;

  /// No description provided for @fleetPolicyPinnedVersion.
  ///
  /// In en, this message translates to:
  /// **'Pinned version'**
  String get fleetPolicyPinnedVersion;

  /// No description provided for @fleetPolicyPinnedError.
  ///
  /// In en, this message translates to:
  /// **'Enter a version such as 0.4.0.'**
  String get fleetPolicyPinnedError;

  /// No description provided for @fleetPolicyWaves.
  ///
  /// In en, this message translates to:
  /// **'Waves (%)'**
  String get fleetPolicyWaves;

  /// No description provided for @fleetPolicyWavesHelp.
  ///
  /// In en, this message translates to:
  /// **'Share of agents per wave, e.g. 10, 50, 100.'**
  String get fleetPolicyWavesHelp;

  /// No description provided for @fleetPolicyWavesErrorsEmpty.
  ///
  /// In en, this message translates to:
  /// **'Enter at least one wave.'**
  String get fleetPolicyWavesErrorsEmpty;

  /// No description provided for @fleetPolicyWavesErrorsInvalid.
  ///
  /// In en, this message translates to:
  /// **'Waves are whole percentages from 1 to 100 (at most 20).'**
  String get fleetPolicyWavesErrorsInvalid;

  /// No description provided for @fleetPolicyWavesErrorsOrder.
  ///
  /// In en, this message translates to:
  /// **'Each wave must be larger than the previous one.'**
  String get fleetPolicyWavesErrorsOrder;

  /// No description provided for @fleetPolicyWavesErrorsLast.
  ///
  /// In en, this message translates to:
  /// **'The last wave must be 100.'**
  String get fleetPolicyWavesErrorsLast;

  /// No description provided for @fleetPolicySoak.
  ///
  /// In en, this message translates to:
  /// **'Wave soak time (minutes)'**
  String get fleetPolicySoak;

  /// No description provided for @fleetPolicySoakHelp.
  ///
  /// In en, this message translates to:
  /// **'How long a wave runs before the next one may start.'**
  String get fleetPolicySoakHelp;

  /// No description provided for @fleetPolicySoakError.
  ///
  /// In en, this message translates to:
  /// **'Enter minutes from 0 to 43200.'**
  String get fleetPolicySoakError;

  /// No description provided for @fleetPolicyHaltRate.
  ///
  /// In en, this message translates to:
  /// **'Halt at failure rate (%)'**
  String get fleetPolicyHaltRate;

  /// No description provided for @fleetPolicyHaltRateHelp.
  ///
  /// In en, this message translates to:
  /// **'Stops the rollout when this share of attempted updates fails (evaluated after 3 attempts; before that, only when every attempt failed).'**
  String get fleetPolicyHaltRateHelp;

  /// No description provided for @fleetPolicyHaltRateError.
  ///
  /// In en, this message translates to:
  /// **'Enter a percentage from 0 to 100.'**
  String get fleetPolicyHaltRateError;

  /// No description provided for @fleetPolicyWindows.
  ///
  /// In en, this message translates to:
  /// **'Maintenance windows (UTC)'**
  String get fleetPolicyWindows;

  /// No description provided for @fleetPolicyWindowsHelp.
  ///
  /// In en, this message translates to:
  /// **'Updates start only inside a window. No window means any time.'**
  String get fleetPolicyWindowsHelp;

  /// No description provided for @fleetPolicyWindowLabel.
  ///
  /// In en, this message translates to:
  /// **'Window {n}'**
  String fleetPolicyWindowLabel(String n);

  /// No description provided for @fleetPolicyAddWindow.
  ///
  /// In en, this message translates to:
  /// **'Add window'**
  String get fleetPolicyAddWindow;

  /// No description provided for @fleetPolicyRemoveWindow.
  ///
  /// In en, this message translates to:
  /// **'Remove window {n}'**
  String fleetPolicyRemoveWindow(String n);

  /// No description provided for @fleetPolicyEveryDay.
  ///
  /// In en, this message translates to:
  /// **'No day selected: every day'**
  String get fleetPolicyEveryDay;

  /// No description provided for @fleetPolicyStart.
  ///
  /// In en, this message translates to:
  /// **'Start'**
  String get fleetPolicyStart;

  /// No description provided for @fleetPolicyEnd.
  ///
  /// In en, this message translates to:
  /// **'End'**
  String get fleetPolicyEnd;

  /// No description provided for @fleetPolicyWeekdaysMon.
  ///
  /// In en, this message translates to:
  /// **'Mon'**
  String get fleetPolicyWeekdaysMon;

  /// No description provided for @fleetPolicyWeekdaysTue.
  ///
  /// In en, this message translates to:
  /// **'Tue'**
  String get fleetPolicyWeekdaysTue;

  /// No description provided for @fleetPolicyWeekdaysWed.
  ///
  /// In en, this message translates to:
  /// **'Wed'**
  String get fleetPolicyWeekdaysWed;

  /// No description provided for @fleetPolicyWeekdaysThu.
  ///
  /// In en, this message translates to:
  /// **'Thu'**
  String get fleetPolicyWeekdaysThu;

  /// No description provided for @fleetPolicyWeekdaysFri.
  ///
  /// In en, this message translates to:
  /// **'Fri'**
  String get fleetPolicyWeekdaysFri;

  /// No description provided for @fleetPolicyWeekdaysSat.
  ///
  /// In en, this message translates to:
  /// **'Sat'**
  String get fleetPolicyWeekdaysSat;

  /// No description provided for @fleetPolicyWeekdaysSun.
  ///
  /// In en, this message translates to:
  /// **'Sun'**
  String get fleetPolicyWeekdaysSun;

  /// No description provided for @fleetPolicyWindowErrorsClock.
  ///
  /// In en, this message translates to:
  /// **'Use HH:MM (00:00–24:00).'**
  String get fleetPolicyWindowErrorsClock;

  /// No description provided for @fleetPolicyWindowErrorsEqual.
  ///
  /// In en, this message translates to:
  /// **'Start and end must differ.'**
  String get fleetPolicyWindowErrorsEqual;

  /// No description provided for @fleetPolicySave.
  ///
  /// In en, this message translates to:
  /// **'Save policy'**
  String get fleetPolicySave;

  /// No description provided for @fleetPolicyDefault.
  ///
  /// In en, this message translates to:
  /// **'Default policy (not saved yet)'**
  String get fleetPolicyDefault;

  /// No description provided for @fleetPolicyUpdatedBy.
  ///
  /// In en, this message translates to:
  /// **'Last changed by {email}'**
  String fleetPolicyUpdatedBy(String email);

  /// No description provided for @fleetPolicyPhpTitle.
  ///
  /// In en, this message translates to:
  /// **'PHP agent'**
  String get fleetPolicyPhpTitle;

  /// No description provided for @fleetPolicyPhpDescription.
  ///
  /// In en, this message translates to:
  /// **'The infra agent installs, upgrades and removes the PHP agent on hosts that run PHP (PHP-FPM, Apache mod_php, CLI). Installations from packages or by hand are never changed.'**
  String get fleetPolicyPhpDescription;

  /// No description provided for @fleetPolicyPhpMode.
  ///
  /// In en, this message translates to:
  /// **'PHP agent mode'**
  String get fleetPolicyPhpMode;

  /// No description provided for @fleetPolicyPhpModesOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get fleetPolicyPhpModesOff;

  /// No description provided for @fleetPolicyPhpModesManual.
  ///
  /// In en, this message translates to:
  /// **'Manual'**
  String get fleetPolicyPhpModesManual;

  /// No description provided for @fleetPolicyPhpModesAuto.
  ///
  /// In en, this message translates to:
  /// **'Automatic'**
  String get fleetPolicyPhpModesAuto;

  /// No description provided for @fleetPolicyPhpModeHelpOff.
  ///
  /// In en, this message translates to:
  /// **'Remove installations made by the fleet.'**
  String get fleetPolicyPhpModeHelpOff;

  /// No description provided for @fleetPolicyPhpModeHelpManual.
  ///
  /// In en, this message translates to:
  /// **'Only report PHP runtimes.'**
  String get fleetPolicyPhpModeHelpManual;

  /// No description provided for @fleetPolicyPhpModeHelpAuto.
  ///
  /// In en, this message translates to:
  /// **'Install where a supported PHP runtime is found, in the waves above.'**
  String get fleetPolicyPhpModeHelpAuto;

  /// No description provided for @fleetPolicyPhpVersion.
  ///
  /// In en, this message translates to:
  /// **'PHP agent version'**
  String get fleetPolicyPhpVersion;

  /// No description provided for @fleetPolicyPhpVersionHelp.
  ///
  /// In en, this message translates to:
  /// **'agent = the version of each host\'s infra agent, or a version such as 0.9.1.'**
  String get fleetPolicyPhpVersionHelp;

  /// No description provided for @fleetPolicyPhpVersionError.
  ///
  /// In en, this message translates to:
  /// **'Enter agent or a version such as 0.9.1.'**
  String get fleetPolicyPhpVersionError;

  /// No description provided for @fleetPolicyPhpReload.
  ///
  /// In en, this message translates to:
  /// **'After a change'**
  String get fleetPolicyPhpReload;

  /// No description provided for @fleetPolicyPhpReloadsNone.
  ///
  /// In en, this message translates to:
  /// **'No reload (PHP-FPM loads it at its next reload)'**
  String get fleetPolicyPhpReloadsNone;

  /// No description provided for @fleetPolicyPhpReloadsGraceful.
  ///
  /// In en, this message translates to:
  /// **'Reload PHP-FPM and Apache gracefully'**
  String get fleetPolicyPhpReloadsGraceful;

  /// No description provided for @fleetPolicyPhpExcludeBins.
  ///
  /// In en, this message translates to:
  /// **'Excluded PHP binaries'**
  String get fleetPolicyPhpExcludeBins;

  /// No description provided for @fleetPolicyPhpExcludeBinsHelp.
  ///
  /// In en, this message translates to:
  /// **'One glob per line, e.g. /usr/bin/php7.4. These binaries are never enabled.'**
  String get fleetPolicyPhpExcludeBinsHelp;

  /// No description provided for @fleetPolicyPhpExcludeBinsError.
  ///
  /// In en, this message translates to:
  /// **'At most 50 globs.'**
  String get fleetPolicyPhpExcludeBinsError;

  /// No description provided for @fleetPolicyJavaTitle.
  ///
  /// In en, this message translates to:
  /// **'Java agent'**
  String get fleetPolicyJavaTitle;

  /// No description provided for @fleetPolicyJavaDescription.
  ///
  /// In en, this message translates to:
  /// **'The infra agent keeps /opt/openlog/openlog-javaagent.jar current for applications started with -javaagent:/opt/openlog/openlog-javaagent.jar. Running applications keep their version until they are restarted; a jar copied there by hand is never changed.'**
  String get fleetPolicyJavaDescription;

  /// No description provided for @fleetPolicyJavaMode.
  ///
  /// In en, this message translates to:
  /// **'Java agent mode'**
  String get fleetPolicyJavaMode;

  /// No description provided for @fleetPolicyJavaModesOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get fleetPolicyJavaModesOff;

  /// No description provided for @fleetPolicyJavaModesManual.
  ///
  /// In en, this message translates to:
  /// **'Manual'**
  String get fleetPolicyJavaModesManual;

  /// No description provided for @fleetPolicyJavaModesAuto.
  ///
  /// In en, this message translates to:
  /// **'Automatic'**
  String get fleetPolicyJavaModesAuto;

  /// No description provided for @fleetPolicyJavaModeHelpOff.
  ///
  /// In en, this message translates to:
  /// **'Remove the managed jar once no application uses it.'**
  String get fleetPolicyJavaModeHelpOff;

  /// No description provided for @fleetPolicyJavaModeHelpManual.
  ///
  /// In en, this message translates to:
  /// **'Only report JVMs.'**
  String get fleetPolicyJavaModeHelpManual;

  /// No description provided for @fleetPolicyJavaModeHelpAuto.
  ///
  /// In en, this message translates to:
  /// **'Install and upgrade the jar, in the waves above.'**
  String get fleetPolicyJavaModeHelpAuto;

  /// No description provided for @fleetPolicyJavaVersion.
  ///
  /// In en, this message translates to:
  /// **'Java agent version'**
  String get fleetPolicyJavaVersion;

  /// No description provided for @fleetPolicyJavaVersionHelp.
  ///
  /// In en, this message translates to:
  /// **'agent = the version of each host\'s infra agent, or a version such as 0.9.1 (an older version rolls back).'**
  String get fleetPolicyJavaVersionHelp;

  /// No description provided for @fleetPolicyJavaVersionError.
  ///
  /// In en, this message translates to:
  /// **'Enter agent or a version such as 0.9.1.'**
  String get fleetPolicyJavaVersionError;

  /// No description provided for @fleetForbidden.
  ///
  /// In en, this message translates to:
  /// **'Managing the fleet needs an admin.'**
  String get fleetForbidden;

  /// No description provided for @integConfigure.
  ///
  /// In en, this message translates to:
  /// **'Configure'**
  String get integConfigure;

  /// No description provided for @integPasswordsIdentityOff.
  ///
  /// In en, this message translates to:
  /// **'Settings with a password are not sent to this host: host identity is off. An admin can switch it to observe in the web console, on the Fleet page.'**
  String get integPasswordsIdentityOff;

  /// No description provided for @integPasswordsNoKey.
  ///
  /// In en, this message translates to:
  /// **'Settings with a password are not sent to this host: its agent does not sign. Update the agent, or remove host.identity: off from its config.yaml.'**
  String get integPasswordsNoKey;

  /// No description provided for @integPasswordsNotApproved.
  ///
  /// In en, this message translates to:
  /// **'Settings with a password are not sent to this host yet. An admin approves it in the web console, on the host\'s Overview tab.'**
  String get integPasswordsNotApproved;

  /// No description provided for @integApplySent.
  ///
  /// In en, this message translates to:
  /// **'Sent; the agent picks it up at its next sync.'**
  String get integApplySent;

  /// No description provided for @integApplyAwaiting.
  ///
  /// In en, this message translates to:
  /// **'The agent has it; waiting for the result.'**
  String get integApplyAwaiting;

  /// No description provided for @integRemoteOff.
  ///
  /// In en, this message translates to:
  /// **'Remote configuration is off on this agent, so a setting saved here is not applied.'**
  String get integRemoteOff;

  /// No description provided for @integAllHosts.
  ///
  /// In en, this message translates to:
  /// **'All hosts'**
  String get integAllHosts;

  /// No description provided for @integCollectAny.
  ///
  /// In en, this message translates to:
  /// **'Collect metrics'**
  String get integCollectAny;

  /// No description provided for @integDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'The agent goes back to what it discovers, and a stored password is deleted.'**
  String get integDeleteBody;

  /// No description provided for @integDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete this setting?'**
  String get integDeleteTitle;

  /// No description provided for @integMatchContainer.
  ///
  /// In en, this message translates to:
  /// **'Container'**
  String get integMatchContainer;

  /// No description provided for @integMatchEndpoint.
  ///
  /// In en, this message translates to:
  /// **'Discovered endpoint'**
  String get integMatchEndpoint;

  /// No description provided for @integMatchHint.
  ///
  /// In en, this message translates to:
  /// **'Leave all of it empty for every instance.'**
  String get integMatchHint;

  /// No description provided for @integMatchInstance.
  ///
  /// In en, this message translates to:
  /// **'Instance'**
  String get integMatchInstance;

  /// No description provided for @integMatchPort.
  ///
  /// In en, this message translates to:
  /// **'Port'**
  String get integMatchPort;

  /// No description provided for @integMatchTitle.
  ///
  /// In en, this message translates to:
  /// **'Only for'**
  String get integMatchTitle;

  /// No description provided for @integPanelConfigClearPassword.
  ///
  /// In en, this message translates to:
  /// **'Remove the saved password'**
  String get integPanelConfigClearPassword;

  /// No description provided for @integPanelConfigDatabase.
  ///
  /// In en, this message translates to:
  /// **'Database'**
  String get integPanelConfigDatabase;

  /// No description provided for @integPanelConfigDatabasePlaceholder.
  ///
  /// In en, this message translates to:
  /// **'postgres'**
  String get integPanelConfigDatabasePlaceholder;

  /// No description provided for @integPanelConfigEnabled.
  ///
  /// In en, this message translates to:
  /// **'Collect metrics from this instance'**
  String get integPanelConfigEnabled;

  /// No description provided for @integPanelConfigEndpoint.
  ///
  /// In en, this message translates to:
  /// **'Endpoint'**
  String get integPanelConfigEndpoint;

  /// No description provided for @integPanelConfigEndpointHelp.
  ///
  /// In en, this message translates to:
  /// **'host:port or unix:/path. Leave empty to use the discovered endpoint.'**
  String get integPanelConfigEndpointHelp;

  /// No description provided for @integPanelConfigEndpointHelpMssql.
  ///
  /// In en, this message translates to:
  /// **'host:port of the SQL Server, which can also be a remote server. Leave empty to use the discovered endpoint.'**
  String get integPanelConfigEndpointHelpMssql;

  /// No description provided for @integPanelConfigEndpointHelpNginx.
  ///
  /// In en, this message translates to:
  /// **'URL of the stub_status page. Leave empty to let the agent find it.'**
  String get integPanelConfigEndpointHelpNginx;

  /// No description provided for @integPanelConfigErrorsHostPort.
  ///
  /// In en, this message translates to:
  /// **'Enter host:port or unix:/absolute/path.'**
  String get integPanelConfigErrorsHostPort;

  /// No description provided for @integPanelConfigErrorsUrl.
  ///
  /// In en, this message translates to:
  /// **'Enter an http:// or https:// URL.'**
  String get integPanelConfigErrorsUrl;

  /// No description provided for @integPanelConfigHostToggle.
  ///
  /// In en, this message translates to:
  /// **'Collect {name} metrics on this host'**
  String integPanelConfigHostToggle(String name);

  /// No description provided for @integPanelConfigHostToggleHelp.
  ///
  /// In en, this message translates to:
  /// **'Turning this off disables the {name} integration for every instance on {host}.'**
  String integPanelConfigHostToggleHelp(String name, String host);

  /// No description provided for @integPanelConfigIntro.
  ///
  /// In en, this message translates to:
  /// **'Saved settings are sent to the agent on {host} with its next check-in (within a few minutes). No SSH or restart is needed.'**
  String integPanelConfigIntro(String host);

  /// No description provided for @integPanelConfigNoKey.
  ///
  /// In en, this message translates to:
  /// **'The server has no OPENLOG_SECRETS_KEY, so passwords cannot be saved.'**
  String get integPanelConfigNoKey;

  /// No description provided for @integPanelConfigNoSettings.
  ///
  /// In en, this message translates to:
  /// **'No configuration needed: this integration has no settings. If the problem persists, check the service and the agent log.'**
  String get integPanelConfigNoSettings;

  /// No description provided for @integPanelConfigPassword.
  ///
  /// In en, this message translates to:
  /// **'Password'**
  String get integPanelConfigPassword;

  /// No description provided for @integPanelConfigPasswordAgain.
  ///
  /// In en, this message translates to:
  /// **'The endpoint changed. Enter the password again: a saved password is not sent to a new place.'**
  String get integPanelConfigPasswordAgain;

  /// No description provided for @integPanelConfigPasswordSet.
  ///
  /// In en, this message translates to:
  /// **'A password is saved. Leave empty to keep it.'**
  String get integPanelConfigPasswordSet;

  /// No description provided for @integPanelConfigReadOnly.
  ///
  /// In en, this message translates to:
  /// **'Only admins and owners can change integration settings.'**
  String get integPanelConfigReadOnly;

  /// No description provided for @integPanelConfigSave.
  ///
  /// In en, this message translates to:
  /// **'Save and send to agent'**
  String get integPanelConfigSave;

  /// No description provided for @integPanelConfigUsername.
  ///
  /// In en, this message translates to:
  /// **'Username'**
  String get integPanelConfigUsername;

  /// No description provided for @integPanelManualIntro.
  ///
  /// In en, this message translates to:
  /// **'Alternatively, add this to {path} on {host} and restart the agent:'**
  String integPanelManualIntro(String path, String host);

  /// No description provided for @integPanelManualTitle.
  ///
  /// In en, this message translates to:
  /// **'Manual configuration (config.yaml)'**
  String get integPanelManualTitle;

  /// No description provided for @integSettingHost.
  ///
  /// In en, this message translates to:
  /// **'For'**
  String get integSettingHost;

  /// No description provided for @integSettingIntegration.
  ///
  /// In en, this message translates to:
  /// **'Integration'**
  String get integSettingIntegration;

  /// No description provided for @integSettingTitle.
  ///
  /// In en, this message translates to:
  /// **'Integration setting'**
  String get integSettingTitle;

  /// No description provided for @integSettingsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No settings yet: the agents use what they discover.'**
  String get integSettingsEmpty;

  /// No description provided for @integSettingsHint.
  ///
  /// In en, this message translates to:
  /// **'A setting for all hosts is the default. One for a host comes after it, and the most specific one wins.'**
  String get integSettingsHint;

  /// No description provided for @integSettingsNew.
  ///
  /// In en, this message translates to:
  /// **'New setting'**
  String get integSettingsNew;

  /// No description provided for @integSettingsOpenHint.
  ///
  /// In en, this message translates to:
  /// **'Endpoints and credentials for all hosts or for one.'**
  String get integSettingsOpenHint;

  /// No description provided for @integSettingsTitle.
  ///
  /// In en, this message translates to:
  /// **'Integration settings'**
  String get integSettingsTitle;

  /// No description provided for @integrationConflict.
  ///
  /// In en, this message translates to:
  /// **'A setting for this scope already exists: {message}'**
  String integrationConflict(String message);

  /// No description provided for @storageShedOn.
  ///
  /// In en, this message translates to:
  /// **'Old data is deleted to make room: starts above {start}%, stops below {stop}%.'**
  String storageShedOn(int start, int stop);

  /// No description provided for @storageShedOff.
  ///
  /// In en, this message translates to:
  /// **'No data is deleted to make room.'**
  String get storageShedOff;

  /// No description provided for @storageConfiguredBy.
  ///
  /// In en, this message translates to:
  /// **'{who} set these levels ({when}).'**
  String storageConfiguredBy(String who, String when);

  /// No description provided for @storageLevelsOnWeb.
  ///
  /// In en, this message translates to:
  /// **'The levels are changed on the web.'**
  String get storageLevelsOnWeb;

  /// No description provided for @diskRemoteNote.
  ///
  /// In en, this message translates to:
  /// **'Only local disks are measured. Object storage and the cache in front of it report a placeholder size, so a percentage there would mean nothing.'**
  String get diskRemoteNote;

  /// No description provided for @diskSettingsWarnPercent.
  ///
  /// In en, this message translates to:
  /// **'Warning level'**
  String get diskSettingsWarnPercent;

  /// No description provided for @diskSettingsHighPercent.
  ///
  /// In en, this message translates to:
  /// **'Critical level'**
  String get diskSettingsHighPercent;

  /// No description provided for @diskSettingsHysteresis.
  ///
  /// In en, this message translates to:
  /// **'Recovery margin'**
  String get diskSettingsHysteresis;

  /// No description provided for @diskSourcesDefault.
  ///
  /// In en, this message translates to:
  /// **'Built-in'**
  String get diskSourcesDefault;

  /// No description provided for @diskSourcesConfigured.
  ///
  /// In en, this message translates to:
  /// **'Set here'**
  String get diskSourcesConfigured;

  /// No description provided for @diskBuiltIn.
  ///
  /// In en, this message translates to:
  /// **'Built-in: {value}'**
  String diskBuiltIn(String value);

  /// No description provided for @diskUseDefault.
  ///
  /// In en, this message translates to:
  /// **'Built-in'**
  String get diskUseDefault;

  /// No description provided for @diskSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get diskSave;

  /// No description provided for @diskReset.
  ///
  /// In en, this message translates to:
  /// **'Use the built-in levels'**
  String get diskReset;

  /// No description provided for @diskSaved.
  ///
  /// In en, this message translates to:
  /// **'Saved. It applies within {seconds} s, at the next check.'**
  String diskSaved(String seconds);

  /// No description provided for @diskInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter whole numbers.'**
  String get diskInvalid;

  /// No description provided for @diskOrder.
  ///
  /// In en, this message translates to:
  /// **'The warning level has to stay below the critical level.'**
  String get diskOrder;

  /// No description provided for @diskAlertsTitle.
  ///
  /// In en, this message translates to:
  /// **'Reporting levels'**
  String get diskAlertsTitle;

  /// No description provided for @diskAlertsDescription.
  ///
  /// In en, this message translates to:
  /// **'When a disk is called filling or critical. These delete nothing.'**
  String get diskAlertsDescription;

  /// No description provided for @diskShedTitle.
  ///
  /// In en, this message translates to:
  /// **'Automatic deletion'**
  String get diskShedTitle;

  /// No description provided for @diskShedDescription.
  ///
  /// In en, this message translates to:
  /// **'What openlog gives up when a disk fills anyway.'**
  String get diskShedDescription;

  /// No description provided for @diskShedWarning.
  ///
  /// In en, this message translates to:
  /// **'This deletes telemetry permanently and cannot be undone. Retention keeps data for a fixed number of days, which cannot keep a disk from filling when traffic grows; with this on, openlog gives up the oldest day instead of running out of space.'**
  String get diskShedWarning;

  /// No description provided for @diskShedEnable.
  ///
  /// In en, this message translates to:
  /// **'Delete the oldest day when a disk passes the level below'**
  String get diskShedEnable;

  /// No description provided for @diskShedCurrentlyOff.
  ///
  /// In en, this message translates to:
  /// **'currently off'**
  String get diskShedCurrentlyOff;

  /// No description provided for @diskShedSettingsShedStartPercent.
  ///
  /// In en, this message translates to:
  /// **'Start deleting at'**
  String get diskShedSettingsShedStartPercent;

  /// No description provided for @diskShedSettingsShedStopPercent.
  ///
  /// In en, this message translates to:
  /// **'Stop deleting at'**
  String get diskShedSettingsShedStopPercent;

  /// No description provided for @diskShedSettingsShedMinPartitions.
  ///
  /// In en, this message translates to:
  /// **'Days always kept, per table'**
  String get diskShedSettingsShedMinPartitions;

  /// No description provided for @diskShedSettingsShedMaxDropsPerRun.
  ///
  /// In en, this message translates to:
  /// **'Days deleted per check, at most'**
  String get diskShedSettingsShedMaxDropsPerRun;

  /// No description provided for @diskShedStopOrder.
  ///
  /// In en, this message translates to:
  /// **'The level deletion stops at has to be below the level it starts at.'**
  String get diskShedStopOrder;

  /// No description provided for @diskShedBelowHigh.
  ///
  /// In en, this message translates to:
  /// **'Deletion cannot start below the critical level ({high}%): data must not disappear while the disk is still reported as healthy.'**
  String diskShedBelowHigh(String high);

  /// No description provided for @diskShedOrderTitle.
  ///
  /// In en, this message translates to:
  /// **'What is given up, in order:'**
  String get diskShedOrderTitle;

  /// No description provided for @diskShedOrderProfiles.
  ///
  /// In en, this message translates to:
  /// **'Profiles'**
  String get diskShedOrderProfiles;

  /// No description provided for @diskShedOrderExemplars.
  ///
  /// In en, this message translates to:
  /// **'Metric exemplars'**
  String get diskShedOrderExemplars;

  /// No description provided for @diskShedOrderTraces.
  ///
  /// In en, this message translates to:
  /// **'Traces: spans and the trace index together'**
  String get diskShedOrderTraces;

  /// No description provided for @diskShedOrderSessionSamples.
  ///
  /// In en, this message translates to:
  /// **'Database session samples'**
  String get diskShedOrderSessionSamples;

  /// No description provided for @diskShedOrderLogs.
  ///
  /// In en, this message translates to:
  /// **'Logs'**
  String get diskShedOrderLogs;

  /// No description provided for @diskShedOrderQueryStats.
  ///
  /// In en, this message translates to:
  /// **'Database query statistics and plans'**
  String get diskShedOrderQueryStats;

  /// No description provided for @diskShedOrderRawMetrics.
  ///
  /// In en, this message translates to:
  /// **'Raw metrics'**
  String get diskShedOrderRawMetrics;

  /// No description provided for @diskShedNever.
  ///
  /// In en, this message translates to:
  /// **'Never deleted: the minute-resolution metric rollup, usage and billing, the APM rollups, and every inventory, alert and vulnerability table.'**
  String get diskShedNever;

  /// No description provided for @diskHint.
  ///
  /// In en, this message translates to:
  /// **'A disk is reported once when it reaches a level, and not again until it has fallen the recovery margin below it. Retention is set per signal and bounds how old the data gets, not how much of it there is.'**
  String get diskHint;

  /// No description provided for @diskChange.
  ///
  /// In en, this message translates to:
  /// **'Change the levels'**
  String get diskChange;

  /// No description provided for @diskResetBody.
  ///
  /// In en, this message translates to:
  /// **'Every level goes back to its built-in value, and automatic deletion is off.'**
  String get diskResetBody;

  /// No description provided for @diskShedConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Let openlog delete telemetry?'**
  String get diskShedConfirmTitle;

  /// No description provided for @savedViewNothingToApply.
  ///
  /// In en, this message translates to:
  /// **'This view carries nothing this screen can apply.'**
  String get savedViewNothingToApply;

  /// No description provided for @rangeTitle.
  ///
  /// In en, this message translates to:
  /// **'Time range'**
  String get rangeTitle;

  /// No description provided for @range15m.
  ///
  /// In en, this message translates to:
  /// **'Last 15 minutes'**
  String get range15m;

  /// No description provided for @range1h.
  ///
  /// In en, this message translates to:
  /// **'Last hour'**
  String get range1h;

  /// No description provided for @range6h.
  ///
  /// In en, this message translates to:
  /// **'Last 6 hours'**
  String get range6h;

  /// No description provided for @range24h.
  ///
  /// In en, this message translates to:
  /// **'Last 24 hours'**
  String get range24h;

  /// No description provided for @range7d.
  ///
  /// In en, this message translates to:
  /// **'Last 7 days'**
  String get range7d;

  /// No description provided for @rangeCustom.
  ///
  /// In en, this message translates to:
  /// **'Custom range'**
  String get rangeCustom;

  /// No description provided for @rangeFrom.
  ///
  /// In en, this message translates to:
  /// **'From'**
  String get rangeFrom;

  /// No description provided for @rangeTo.
  ///
  /// In en, this message translates to:
  /// **'To'**
  String get rangeTo;

  /// No description provided for @rangeInvalid.
  ///
  /// In en, this message translates to:
  /// **'From must be before to.'**
  String get rangeInvalid;

  /// No description provided for @rangeApply.
  ///
  /// In en, this message translates to:
  /// **'Apply'**
  String get rangeApply;

  /// No description provided for @range15mShort.
  ///
  /// In en, this message translates to:
  /// **'15m'**
  String get range15mShort;

  /// No description provided for @range1hShort.
  ///
  /// In en, this message translates to:
  /// **'1h'**
  String get range1hShort;

  /// No description provided for @range6hShort.
  ///
  /// In en, this message translates to:
  /// **'6h'**
  String get range6hShort;

  /// No description provided for @range24hShort.
  ///
  /// In en, this message translates to:
  /// **'24h'**
  String get range24hShort;

  /// No description provided for @range7dShort.
  ///
  /// In en, this message translates to:
  /// **'7d'**
  String get range7dShort;

  /// No description provided for @refreshNow.
  ///
  /// In en, this message translates to:
  /// **'Refresh now'**
  String get refreshNow;

  /// No description provided for @refreshAuto.
  ///
  /// In en, this message translates to:
  /// **'Auto refresh'**
  String get refreshAuto;

  /// No description provided for @refreshAutoFixedWindow.
  ///
  /// In en, this message translates to:
  /// **'Auto refresh is off for a fixed window'**
  String get refreshAutoFixedWindow;

  /// No description provided for @refreshOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get refreshOff;

  /// No description provided for @logDetailTitle.
  ///
  /// In en, this message translates to:
  /// **'Log details'**
  String get logDetailTitle;

  /// No description provided for @logDetailFields.
  ///
  /// In en, this message translates to:
  /// **'Fields'**
  String get logDetailFields;

  /// No description provided for @logDetailJson.
  ///
  /// In en, this message translates to:
  /// **'JSON'**
  String get logDetailJson;

  /// No description provided for @logDetailSearch.
  ///
  /// In en, this message translates to:
  /// **'Filter fields…'**
  String get logDetailSearch;

  /// No description provided for @logDetailNoFields.
  ///
  /// In en, this message translates to:
  /// **'No matching field'**
  String get logDetailNoFields;

  /// No description provided for @logDetailBody.
  ///
  /// In en, this message translates to:
  /// **'Message'**
  String get logDetailBody;

  /// No description provided for @logDetailFilterIn.
  ///
  /// In en, this message translates to:
  /// **'Filter for this value'**
  String get logDetailFilterIn;

  /// No description provided for @logDetailFilterOut.
  ///
  /// In en, this message translates to:
  /// **'Exclude this value'**
  String get logDetailFilterOut;

  /// No description provided for @logDetailCopy.
  ///
  /// In en, this message translates to:
  /// **'Copy value'**
  String get logDetailCopy;

  /// No description provided for @logDetailCopied.
  ///
  /// In en, this message translates to:
  /// **'Copied'**
  String get logDetailCopied;

  /// No description provided for @logDetailCopyBody.
  ///
  /// In en, this message translates to:
  /// **'Copy the message'**
  String get logDetailCopyBody;

  /// No description provided for @logDetailCopyJson.
  ///
  /// In en, this message translates to:
  /// **'Copy the record'**
  String get logDetailCopyJson;

  /// No description provided for @logDetailFilterAdded.
  ///
  /// In en, this message translates to:
  /// **'Condition added: {label}'**
  String logDetailFilterAdded(String label);

  /// No description provided for @logDetailValueTooLong.
  ///
  /// In en, this message translates to:
  /// **'A value longer than 1024 bytes cannot be used in a filter.'**
  String get logDetailValueTooLong;

  /// No description provided for @logOpenTrace.
  ///
  /// In en, this message translates to:
  /// **'Open the trace'**
  String get logOpenTrace;

  /// No description provided for @logOpenSpan.
  ///
  /// In en, this message translates to:
  /// **'Open the span'**
  String get logOpenSpan;

  /// No description provided for @logsNoSeverity.
  ///
  /// In en, this message translates to:
  /// **'no severity'**
  String get logsNoSeverity;

  /// No description provided for @logColumns.
  ///
  /// In en, this message translates to:
  /// **'Columns'**
  String get logColumns;

  /// No description provided for @logColumnsPick.
  ///
  /// In en, this message translates to:
  /// **'Add or remove a column'**
  String get logColumnsPick;

  /// No description provided for @logColumnsReset.
  ///
  /// In en, this message translates to:
  /// **'Reset'**
  String get logColumnsReset;

  /// No description provided for @logColumnsApply.
  ///
  /// In en, this message translates to:
  /// **'Apply'**
  String get logColumnsApply;

  /// No description provided for @logOrderNewest.
  ///
  /// In en, this message translates to:
  /// **'Newest'**
  String get logOrderNewest;

  /// No description provided for @logOrderOldest.
  ///
  /// In en, this message translates to:
  /// **'Oldest'**
  String get logOrderOldest;

  /// No description provided for @logDetailAddColumn.
  ///
  /// In en, this message translates to:
  /// **'Add as a column'**
  String get logDetailAddColumn;

  /// No description provided for @logDetailRemoveColumn.
  ///
  /// In en, this message translates to:
  /// **'Remove the column'**
  String get logDetailRemoveColumn;

  /// No description provided for @logDetailColumnAdded.
  ///
  /// In en, this message translates to:
  /// **'Column added: {key}'**
  String logDetailColumnAdded(String key);

  /// No description provided for @logDetailColumnRemoved.
  ///
  /// In en, this message translates to:
  /// **'Column removed: {key}'**
  String logDetailColumnRemoved(String key);

  /// No description provided for @traceSpanFromLog.
  ///
  /// In en, this message translates to:
  /// **'the log\'s span'**
  String get traceSpanFromLog;

  /// No description provided for @logDetailPosition.
  ///
  /// In en, this message translates to:
  /// **'{index} / {total}'**
  String logDetailPosition(int index, int total);

  /// No description provided for @logDetailPrev.
  ///
  /// In en, this message translates to:
  /// **'Previous record'**
  String get logDetailPrev;

  /// No description provided for @logDetailNext.
  ///
  /// In en, this message translates to:
  /// **'Next record'**
  String get logDetailNext;

  /// No description provided for @rumTabOverview.
  ///
  /// In en, this message translates to:
  /// **'Overview'**
  String get rumTabOverview;

  /// No description provided for @rumTabPages.
  ///
  /// In en, this message translates to:
  /// **'Pages'**
  String get rumTabPages;

  /// No description provided for @rumTabSessions.
  ///
  /// In en, this message translates to:
  /// **'Sessions'**
  String get rumTabSessions;

  /// No description provided for @rumTabReleases.
  ///
  /// In en, this message translates to:
  /// **'Releases'**
  String get rumTabReleases;

  /// No description provided for @rumTabFunnel.
  ///
  /// In en, this message translates to:
  /// **'Funnel'**
  String get rumTabFunnel;

  /// No description provided for @rumTabCrashes.
  ///
  /// In en, this message translates to:
  /// **'Crashes'**
  String get rumTabCrashes;

  /// No description provided for @rumTabAnalytics.
  ///
  /// In en, this message translates to:
  /// **'Analytics'**
  String get rumTabAnalytics;

  /// No description provided for @rumServerTooOld.
  ///
  /// In en, this message translates to:
  /// **'This server\'s openlog is too old for this. Update the server to see it here.'**
  String get rumServerTooOld;

  /// No description provided for @rumCrashesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No crashes in this range. Crash capture is off by default in the SDKs.'**
  String get rumCrashesEmpty;

  /// No description provided for @rumCrashesSummary.
  ///
  /// In en, this message translates to:
  /// **'{sessions} sessions · last on {version} · {when}'**
  String rumCrashesSummary(String sessions, String version, String when);

  /// No description provided for @rumCrashesStack.
  ///
  /// In en, this message translates to:
  /// **'Stack'**
  String get rumCrashesStack;

  /// No description provided for @rumCrashesMissingSymbols.
  ///
  /// In en, this message translates to:
  /// **'No symbols uploaded for: {what}'**
  String rumCrashesMissingSymbols(String what);

  /// No description provided for @rumCrashKindUncaught.
  ///
  /// In en, this message translates to:
  /// **'Uncaught exception'**
  String get rumCrashKindUncaught;

  /// No description provided for @rumCrashKindSignal.
  ///
  /// In en, this message translates to:
  /// **'Signal'**
  String get rumCrashKindSignal;

  /// No description provided for @rumCrashKindAnr.
  ///
  /// In en, this message translates to:
  /// **'Not responding'**
  String get rumCrashKindAnr;

  /// No description provided for @rumCrashKindOom.
  ///
  /// In en, this message translates to:
  /// **'Out of memory'**
  String get rumCrashKindOom;

  /// No description provided for @rumSortApp.
  ///
  /// In en, this message translates to:
  /// **'Application'**
  String get rumSortApp;

  /// No description provided for @rumSortEnvironment.
  ///
  /// In en, this message translates to:
  /// **'Environment'**
  String get rumSortEnvironment;

  /// No description provided for @rumSortLastSeen.
  ///
  /// In en, this message translates to:
  /// **'Last seen'**
  String get rumSortLastSeen;

  /// No description provided for @rumSortFirstSeen.
  ///
  /// In en, this message translates to:
  /// **'First seen'**
  String get rumSortFirstSeen;

  /// No description provided for @rumSortVersion.
  ///
  /// In en, this message translates to:
  /// **'Version'**
  String get rumSortVersion;

  /// No description provided for @rumSortCrashFree.
  ///
  /// In en, this message translates to:
  /// **'Crash-free'**
  String get rumSortCrashFree;

  /// No description provided for @rumReleaseNoVersions.
  ///
  /// In en, this message translates to:
  /// **'No version carried sessions in this range.'**
  String get rumReleaseNoVersions;

  /// No description provided for @rumReleaseNoDeployments.
  ///
  /// In en, this message translates to:
  /// **'No deployment was seen in this range.'**
  String get rumReleaseNoDeployments;

  /// No description provided for @rumReleaseNoCrashCapture.
  ///
  /// In en, this message translates to:
  /// **'This version cannot report crashes.'**
  String get rumReleaseNoCrashCapture;

  /// No description provided for @analyticsPeriodLabel.
  ///
  /// In en, this message translates to:
  /// **'Period'**
  String get analyticsPeriodLabel;

  /// No description provided for @analyticsLastDays.
  ///
  /// In en, this message translates to:
  /// **'Last {days} days'**
  String analyticsLastDays(int days);

  /// No description provided for @analyticsComparedWith.
  ///
  /// In en, this message translates to:
  /// **'Compared with {from} to {to}. Complete days, in UTC.'**
  String analyticsComparedWith(String from, String to);

  /// No description provided for @analyticsPreviousPartial.
  ///
  /// In en, this message translates to:
  /// **'This application has no data from the start of the previous period, so a rise may only mean it started reporting since.'**
  String get analyticsPreviousPartial;

  /// No description provided for @analyticsNoChange.
  ///
  /// In en, this message translates to:
  /// **'No change'**
  String get analyticsNoChange;

  /// No description provided for @analyticsFromNothing.
  ///
  /// In en, this message translates to:
  /// **'(new)'**
  String get analyticsFromNothing;

  /// No description provided for @analyticsNewUsers.
  ///
  /// In en, this message translates to:
  /// **'New users'**
  String get analyticsNewUsers;

  /// No description provided for @analyticsAvgDailyUsers.
  ///
  /// In en, this message translates to:
  /// **'Average daily users'**
  String get analyticsAvgDailyUsers;

  /// No description provided for @analyticsPageViews.
  ///
  /// In en, this message translates to:
  /// **'Page views'**
  String get analyticsPageViews;

  /// No description provided for @analyticsDau.
  ///
  /// In en, this message translates to:
  /// **'DAU'**
  String get analyticsDau;

  /// No description provided for @analyticsWau.
  ///
  /// In en, this message translates to:
  /// **'WAU'**
  String get analyticsWau;

  /// No description provided for @analyticsMau.
  ///
  /// In en, this message translates to:
  /// **'MAU'**
  String get analyticsMau;

  /// No description provided for @analyticsStickiness.
  ///
  /// In en, this message translates to:
  /// **'DAU / MAU'**
  String get analyticsStickiness;

  /// No description provided for @analyticsActivityChart.
  ///
  /// In en, this message translates to:
  /// **'Active users'**
  String get analyticsActivityChart;

  /// No description provided for @analyticsRetention.
  ///
  /// In en, this message translates to:
  /// **'Retention'**
  String get analyticsRetention;

  /// No description provided for @analyticsCohort.
  ///
  /// In en, this message translates to:
  /// **'First seen'**
  String get analyticsCohort;

  /// No description provided for @analyticsSize.
  ///
  /// In en, this message translates to:
  /// **'People'**
  String get analyticsSize;

  /// No description provided for @analyticsGrainLabel.
  ///
  /// In en, this message translates to:
  /// **'Per'**
  String get analyticsGrainLabel;

  /// No description provided for @analyticsGrainDay.
  ///
  /// In en, this message translates to:
  /// **'Day'**
  String get analyticsGrainDay;

  /// No description provided for @analyticsGrainWeek.
  ///
  /// In en, this message translates to:
  /// **'Week'**
  String get analyticsGrainWeek;

  /// No description provided for @analyticsGrainMonth.
  ///
  /// In en, this message translates to:
  /// **'Month'**
  String get analyticsGrainMonth;

  /// No description provided for @analyticsPeriodDay.
  ///
  /// In en, this message translates to:
  /// **'Day {n}'**
  String analyticsPeriodDay(int n);

  /// No description provided for @analyticsPeriodWeek.
  ///
  /// In en, this message translates to:
  /// **'Week {n}'**
  String analyticsPeriodWeek(int n);

  /// No description provided for @analyticsPeriodMonth.
  ///
  /// In en, this message translates to:
  /// **'Month {n}'**
  String analyticsPeriodMonth(int n);

  /// No description provided for @analyticsEvents.
  ///
  /// In en, this message translates to:
  /// **'Events'**
  String get analyticsEvents;

  /// No description provided for @analyticsEventName.
  ///
  /// In en, this message translates to:
  /// **'Event'**
  String get analyticsEventName;

  /// No description provided for @analyticsCount.
  ///
  /// In en, this message translates to:
  /// **'Count'**
  String get analyticsCount;

  /// No description provided for @analyticsSessions.
  ///
  /// In en, this message translates to:
  /// **'Sessions'**
  String get analyticsSessions;

  /// No description provided for @analyticsUsers.
  ///
  /// In en, this message translates to:
  /// **'Users'**
  String get analyticsUsers;

  /// No description provided for @analyticsAcquisition.
  ///
  /// In en, this message translates to:
  /// **'Traffic sources'**
  String get analyticsAcquisition;

  /// No description provided for @analyticsBy.
  ///
  /// In en, this message translates to:
  /// **'By'**
  String get analyticsBy;

  /// No description provided for @analyticsAudience.
  ///
  /// In en, this message translates to:
  /// **'Audience'**
  String get analyticsAudience;

  /// No description provided for @analyticsAudienceCountry.
  ///
  /// In en, this message translates to:
  /// **'Country'**
  String get analyticsAudienceCountry;

  /// No description provided for @analyticsAudienceDevice.
  ///
  /// In en, this message translates to:
  /// **'Device type'**
  String get analyticsAudienceDevice;

  /// No description provided for @analyticsAudienceModel.
  ///
  /// In en, this message translates to:
  /// **'Device model'**
  String get analyticsAudienceModel;

  /// No description provided for @analyticsAudienceOs.
  ///
  /// In en, this message translates to:
  /// **'Operating system'**
  String get analyticsAudienceOs;

  /// No description provided for @analyticsAudienceBrowser.
  ///
  /// In en, this message translates to:
  /// **'Browser'**
  String get analyticsAudienceBrowser;

  /// No description provided for @analyticsAudienceVersion.
  ///
  /// In en, this message translates to:
  /// **'App version'**
  String get analyticsAudienceVersion;

  /// No description provided for @analyticsUnknown.
  ///
  /// In en, this message translates to:
  /// **'(unknown)'**
  String get analyticsUnknown;

  /// No description provided for @analyticsNoCountry.
  ///
  /// In en, this message translates to:
  /// **'This server records no country yet. Set OPENLOG_RUM_GEOIP_DB or OPENLOG_RUM_GEO_HEADER: see the product analytics guide.'**
  String get analyticsNoCountry;

  /// No description provided for @analyticsSourceReferrer.
  ///
  /// In en, this message translates to:
  /// **'Referrer'**
  String get analyticsSourceReferrer;

  /// No description provided for @analyticsSourceSource.
  ///
  /// In en, this message translates to:
  /// **'Source'**
  String get analyticsSourceSource;

  /// No description provided for @analyticsSourceMedium.
  ///
  /// In en, this message translates to:
  /// **'Medium'**
  String get analyticsSourceMedium;

  /// No description provided for @analyticsSourceCampaign.
  ///
  /// In en, this message translates to:
  /// **'Campaign'**
  String get analyticsSourceCampaign;

  /// No description provided for @analyticsDirect.
  ///
  /// In en, this message translates to:
  /// **'(direct)'**
  String get analyticsDirect;

  /// No description provided for @analyticsNoRows.
  ///
  /// In en, this message translates to:
  /// **'Nothing in the last 30 days.'**
  String get analyticsNoRows;

  /// No description provided for @analyticsSamplingChanged.
  ///
  /// In en, this message translates to:
  /// **'The key\'s sampling rate changed in this range, so part of the drop is people leaving the sample rather than the product.'**
  String get analyticsSamplingChanged;

  /// No description provided for @analyticsNotCollecting.
  ///
  /// In en, this message translates to:
  /// **'No visitors are being recognised for this application. Set Analytics to \"Visitors\" on its key under Settings → Browser keys, and use an SDK version that supports it.'**
  String get analyticsNotCollecting;

  /// No description provided for @rumPagesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No page views in this range.'**
  String get rumPagesEmpty;

  /// No description provided for @rumPageViews.
  ///
  /// In en, this message translates to:
  /// **'Views'**
  String get rumPageViews;

  /// No description provided for @rumPageMax.
  ///
  /// In en, this message translates to:
  /// **'Slowest'**
  String get rumPageMax;

  /// No description provided for @rumPageTtfb.
  ///
  /// In en, this message translates to:
  /// **'TTFB'**
  String get rumPageTtfb;

  /// No description provided for @rumPageSort.
  ///
  /// In en, this message translates to:
  /// **'Sort'**
  String get rumPageSort;

  /// No description provided for @rumPageSortViews.
  ///
  /// In en, this message translates to:
  /// **'Most viewed'**
  String get rumPageSortViews;

  /// No description provided for @rumPageSortSlowest.
  ///
  /// In en, this message translates to:
  /// **'Most time consuming'**
  String get rumPageSortSlowest;

  /// No description provided for @rumPageSortAvg.
  ///
  /// In en, this message translates to:
  /// **'Slowest on average'**
  String get rumPageSortAvg;

  /// No description provided for @rumPageTitle.
  ///
  /// In en, this message translates to:
  /// **'Page'**
  String get rumPageTitle;

  /// No description provided for @rumPageLoad.
  ///
  /// In en, this message translates to:
  /// **'Load time'**
  String get rumPageLoad;

  /// No description provided for @rumPageVitals.
  ///
  /// In en, this message translates to:
  /// **'Core Web Vitals of this page'**
  String get rumPageVitals;

  /// No description provided for @rumVitalThresholds.
  ///
  /// In en, this message translates to:
  /// **'Good ≤ {good} · poor > {poor}'**
  String rumVitalThresholds(String good, String poor);

  /// No description provided for @rumVitalHeadroom.
  ///
  /// In en, this message translates to:
  /// **'{amount} of headroom'**
  String rumVitalHeadroom(String amount);

  /// No description provided for @rumVitalOver.
  ///
  /// In en, this message translates to:
  /// **'{amount} over the threshold'**
  String rumVitalOver(String amount);

  /// No description provided for @rumVitalCount.
  ///
  /// In en, this message translates to:
  /// **'{count} measurements'**
  String rumVitalCount(int count);

  /// No description provided for @rumSessionsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No sessions in this range.'**
  String get rumSessionsEmpty;

  /// No description provided for @rumSessionTitle.
  ///
  /// In en, this message translates to:
  /// **'Session'**
  String get rumSessionTitle;

  /// No description provided for @rumSessionStarted.
  ///
  /// In en, this message translates to:
  /// **'Started'**
  String get rumSessionStarted;

  /// No description provided for @rumSessionDuration.
  ///
  /// In en, this message translates to:
  /// **'Duration'**
  String get rumSessionDuration;

  /// No description provided for @rumSessionPageViews.
  ///
  /// In en, this message translates to:
  /// **'Page views'**
  String get rumSessionPageViews;

  /// No description provided for @rumSessionEntry.
  ///
  /// In en, this message translates to:
  /// **'Entry route'**
  String get rumSessionEntry;

  /// No description provided for @rumSessionExit.
  ///
  /// In en, this message translates to:
  /// **'Exit route'**
  String get rumSessionExit;

  /// No description provided for @rumSessionDevice.
  ///
  /// In en, this message translates to:
  /// **'Device'**
  String get rumSessionDevice;

  /// No description provided for @rumSessionUser.
  ///
  /// In en, this message translates to:
  /// **'User'**
  String get rumSessionUser;

  /// No description provided for @rumSessionCountry.
  ///
  /// In en, this message translates to:
  /// **'Country'**
  String get rumSessionCountry;

  /// No description provided for @rumSessionTimeline.
  ///
  /// In en, this message translates to:
  /// **'Timeline'**
  String get rumSessionTimeline;

  /// No description provided for @rumSessionTimelineEmpty.
  ///
  /// In en, this message translates to:
  /// **'The events of this session went with the 7-day trace retention; its summary and trace link remain.'**
  String get rumSessionTimelineEmpty;

  /// No description provided for @rumSessionOpenTrace.
  ///
  /// In en, this message translates to:
  /// **'Open the session\'s newest trace'**
  String get rumSessionOpenTrace;

  /// No description provided for @rumEventPageView.
  ///
  /// In en, this message translates to:
  /// **'page view'**
  String get rumEventPageView;

  /// No description provided for @rumEventVital.
  ///
  /// In en, this message translates to:
  /// **'vital'**
  String get rumEventVital;

  /// No description provided for @rumEventError.
  ///
  /// In en, this message translates to:
  /// **'error'**
  String get rumEventError;

  /// No description provided for @rumEventResource.
  ///
  /// In en, this message translates to:
  /// **'resource'**
  String get rumEventResource;

  /// No description provided for @rumReleasesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No versions or deployments in this range.'**
  String get rumReleasesEmpty;

  /// No description provided for @rumReleaseVersions.
  ///
  /// In en, this message translates to:
  /// **'Versions'**
  String get rumReleaseVersions;

  /// No description provided for @rumReleaseDeployments.
  ///
  /// In en, this message translates to:
  /// **'Deployments'**
  String get rumReleaseDeployments;

  /// No description provided for @rumReleaseCrashFree.
  ///
  /// In en, this message translates to:
  /// **'Error-free'**
  String get rumReleaseCrashFree;

  /// No description provided for @rumReleaseSessions.
  ///
  /// In en, this message translates to:
  /// **'Sessions'**
  String get rumReleaseSessions;

  /// No description provided for @rumReleaseErrorSessions.
  ///
  /// In en, this message translates to:
  /// **'With errors'**
  String get rumReleaseErrorSessions;

  /// No description provided for @rumReleaseNoSessions.
  ///
  /// In en, this message translates to:
  /// **'no sessions'**
  String get rumReleaseNoSessions;

  /// No description provided for @rumReleaseNoVersion.
  ///
  /// In en, this message translates to:
  /// **'(no version)'**
  String get rumReleaseNoVersion;

  /// No description provided for @rumReleaseInitial.
  ///
  /// In en, this message translates to:
  /// **'initial'**
  String get rumReleaseInitial;

  /// No description provided for @rumReleaseRollback.
  ///
  /// In en, this message translates to:
  /// **'rollback'**
  String get rumReleaseRollback;

  /// No description provided for @rumReleaseRetention.
  ///
  /// In en, this message translates to:
  /// **'Deployments reach back 30 days while sessions stop at the 7-day trace retention: an older version is listed with no sessions.'**
  String get rumReleaseRetention;

  /// No description provided for @rumFunnelSteps.
  ///
  /// In en, this message translates to:
  /// **'Steps (in order, comma separated)'**
  String get rumFunnelSteps;

  /// No description provided for @rumFunnelHint.
  ///
  /// In en, this message translates to:
  /// **'Steps are custom events your application sends itself. Between two and six, in the order you expect them.'**
  String get rumFunnelHint;

  /// No description provided for @rumFunnelWindow.
  ///
  /// In en, this message translates to:
  /// **'Within'**
  String get rumFunnelWindow;

  /// No description provided for @rumFunnelApply.
  ///
  /// In en, this message translates to:
  /// **'Apply'**
  String get rumFunnelApply;

  /// No description provided for @rumFunnelNeedSteps.
  ///
  /// In en, this message translates to:
  /// **'Enter at least two steps to see the funnel.'**
  String get rumFunnelNeedSteps;

  /// No description provided for @rumFunnelSessions.
  ///
  /// In en, this message translates to:
  /// **'{count} sessions'**
  String rumFunnelSessions(String count);

  /// No description provided for @rumFunnelDropped.
  ///
  /// In en, this message translates to:
  /// **'{share}% lost'**
  String rumFunnelDropped(int share);

  /// No description provided for @rumFunnelCompletion.
  ///
  /// In en, this message translates to:
  /// **'{share}% of the {count} sessions that did the first step reached the last one within {window}.'**
  String rumFunnelCompletion(int share, String count, String window);

  /// No description provided for @updateMsgModeOff.
  ///
  /// In en, this message translates to:
  /// **'updates are disabled (OPENLOG_UPDATER_MODE=off)'**
  String get updateMsgModeOff;

  /// No description provided for @updateMsgUpdateAvailable.
  ///
  /// In en, this message translates to:
  /// **'%version% is available on channel %channel%'**
  String get updateMsgUpdateAvailable;

  /// No description provided for @updateMsgUpdateAvailableNotify.
  ///
  /// In en, this message translates to:
  /// **'%version% is available on channel %channel% (notify mode: nothing is installed)'**
  String get updateMsgUpdateAvailableNotify;

  /// No description provided for @updateMsgWaitingForWindow.
  ///
  /// In en, this message translates to:
  /// **'waiting for the maintenance window to install %version%'**
  String get updateMsgWaitingForWindow;

  /// No description provided for @updateMsgUpdated.
  ///
  /// In en, this message translates to:
  /// **'updated %from% → %to%'**
  String get updateMsgUpdated;

  /// No description provided for @updateMsgRolledBack.
  ///
  /// In en, this message translates to:
  /// **'update to %to% failed and was rolled back to %from%'**
  String get updateMsgRolledBack;

  /// No description provided for @updateMsgRollbackFailed.
  ///
  /// In en, this message translates to:
  /// **'update to %to% failed and the rollback to %from% failed: manual action required'**
  String get updateMsgRollbackFailed;

  /// No description provided for @updateMsgFailedBeforeChange.
  ///
  /// In en, this message translates to:
  /// **'update to %to% failed before services were changed'**
  String get updateMsgFailedBeforeChange;

  /// No description provided for @updateMsgUpToDateNewest.
  ///
  /// In en, this message translates to:
  /// **'%version% is the newest release on channel %channel%'**
  String get updateMsgUpToDateNewest;

  /// No description provided for @updateMsgUpToDateNoEligible.
  ///
  /// In en, this message translates to:
  /// **'no eligible release newer than %version%: %details%'**
  String get updateMsgUpToDateNoEligible;

  /// No description provided for @updateMsgRequestModeOff.
  ///
  /// In en, this message translates to:
  /// **'updates are disabled (OPENLOG_UPDATER_MODE=off)'**
  String get updateMsgRequestModeOff;

  /// No description provided for @updateMsgRequestNotInstallable.
  ///
  /// In en, this message translates to:
  /// **'%version% is not installable: %reason%'**
  String get updateMsgRequestNotInstallable;

  /// No description provided for @updateMsgRequestTargetChanged.
  ///
  /// In en, this message translates to:
  /// **'the release to install is now %version%, not the requested %requested%: check again and confirm the new version'**
  String get updateMsgRequestTargetChanged;

  /// No description provided for @updateMsgRequestOutsideWindow.
  ///
  /// In en, this message translates to:
  /// **'outside the maintenance window: confirm installing outside the window to update now'**
  String get updateMsgRequestOutsideWindow;

  /// No description provided for @updateMsgRequestInterrupted.
  ///
  /// In en, this message translates to:
  /// **'interrupted: openlog-updater restarted while handling the request'**
  String get updateMsgRequestInterrupted;

  /// No description provided for @updateMsgRequestExpired.
  ///
  /// In en, this message translates to:
  /// **'not picked up by openlog-updater within 15m (is an updater with request support running?)'**
  String get updateMsgRequestExpired;

  /// No description provided for @updateFixRun.
  ///
  /// In en, this message translates to:
  /// **'Run this on the server that openlog runs on:'**
  String get updateFixRun;

  /// No description provided for @updateFixKeeps.
  ///
  /// In en, this message translates to:
  /// **'Your settings, passwords and data stay as they are. The compose files are replaced by those of the newest version.'**
  String get updateFixKeeps;

  /// No description provided for @updateFixRestarts.
  ///
  /// In en, this message translates to:
  /// **'Containers whose definition changed are recreated. For a few minutes, longer on a slow disk, openlog may not answer; agents keep what they collected and send it afterwards.'**
  String get updateFixRestarts;

  /// No description provided for @updateFixRestartsSome.
  ///
  /// In en, this message translates to:
  /// **'These containers are recreated: {services}. For a few minutes, longer on a slow disk, openlog does not answer; agents keep what they collected and send it afterwards.'**
  String updateFixRestartsSome(String services);

  /// No description provided for @updateFixOtherDirectory.
  ///
  /// In en, this message translates to:
  /// **'If openlog is not installed in /opt/openlog-server, add \"-s -- --dir YOUR_DIRECTORY\" at the end.'**
  String get updateFixOtherDirectory;

  /// No description provided for @updateFixInDirectory.
  ///
  /// In en, this message translates to:
  /// **'Run it in the directory that holds docker-compose.yml.'**
  String get updateFixInDirectory;

  /// No description provided for @updateFixGone.
  ///
  /// In en, this message translates to:
  /// **'This notice goes away at the next check.'**
  String get updateFixGone;

  /// No description provided for @updateMsgComposeOutdated.
  ///
  /// In en, this message translates to:
  /// **'the compose files (%files_version%) are older than the running version %running_version%: settings and volumes added since then do not reach the containers'**
  String get updateMsgComposeOutdated;

  /// No description provided for @updateMsgComposeOutdatedBundle.
  ///
  /// In en, this message translates to:
  /// **'the compose files (%files_version%) are older than the running version %running_version%: settings and volumes added since then do not reach the containers'**
  String get updateMsgComposeOutdatedBundle;

  /// No description provided for @updateMsgComposeChangesPending.
  ///
  /// In en, this message translates to:
  /// **'the compose files of %version% change %services% (volumes, ports, limits, mounted files), and the running containers do not have that yet. In automatic mode the updater applies it in the maintenance window, except to itself'**
  String get updateMsgComposeChangesPending;

  /// No description provided for @updateMsgComposeApplyFailed.
  ///
  /// In en, this message translates to:
  /// **'the compose files of %version% change %services%. This could not be applied, and the previous compose files are back: %reason%'**
  String get updateMsgComposeApplyFailed;

  /// No description provided for @updateMsgUpdaterOutdated.
  ///
  /// In en, this message translates to:
  /// **'openlog-updater %updater_version% is older than the running version %running_version%: its improvements do not apply until its container is recreated'**
  String get updateMsgUpdaterOutdated;

  /// No description provided for @updateMsgUpdaterOutdatedBundle.
  ///
  /// In en, this message translates to:
  /// **'openlog-updater %updater_version% is older than the running version %running_version%: re-run install-server.sh to recreate it'**
  String get updateMsgUpdaterOutdatedBundle;

  /// No description provided for @updateMsgUpdaterOutdatedKubernetes.
  ///
  /// In en, this message translates to:
  /// **'the openlog-updater CronJob %updater_version% is older than the running version %running_version%: upgrade the Helm release with image.tag=%running_version%'**
  String get updateMsgUpdaterOutdatedKubernetes;

  /// No description provided for @updateMsgUpdaterSelfUpdateFailed.
  ///
  /// In en, this message translates to:
  /// **'openlog-updater could not replace itself with %version% and keeps running its previous version: %reason%'**
  String get updateMsgUpdaterSelfUpdateFailed;

  /// No description provided for @settingsTabVersion.
  ///
  /// In en, this message translates to:
  /// **'Version'**
  String get settingsTabVersion;

  /// No description provided for @versionRunning.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get versionRunning;

  /// No description provided for @versionBuilt.
  ///
  /// In en, this message translates to:
  /// **'built'**
  String get versionBuilt;

  /// No description provided for @versionCheck.
  ///
  /// In en, this message translates to:
  /// **'Update check'**
  String get versionCheck;

  /// No description provided for @versionCheckEnabled.
  ///
  /// In en, this message translates to:
  /// **'enabled'**
  String get versionCheckEnabled;

  /// No description provided for @versionCheckDisabled.
  ///
  /// In en, this message translates to:
  /// **'disabled'**
  String get versionCheckDisabled;

  /// No description provided for @versionCheckFailed.
  ///
  /// In en, this message translates to:
  /// **'failed'**
  String get versionCheckFailed;

  /// No description provided for @versionLatest.
  ///
  /// In en, this message translates to:
  /// **'Latest release'**
  String get versionLatest;

  /// No description provided for @versionUpToDate.
  ///
  /// In en, this message translates to:
  /// **'Up to date'**
  String get versionUpToDate;

  /// No description provided for @versionChecked.
  ///
  /// In en, this message translates to:
  /// **'checked'**
  String get versionChecked;

  /// No description provided for @versionUpdater.
  ///
  /// In en, this message translates to:
  /// **'Updater'**
  String get versionUpdater;

  /// No description provided for @versionNoUpdater.
  ///
  /// In en, this message translates to:
  /// **'No updater reports to this installation.'**
  String get versionNoUpdater;

  /// No description provided for @versionMode.
  ///
  /// In en, this message translates to:
  /// **'mode'**
  String get versionMode;

  /// No description provided for @versionTarget.
  ///
  /// In en, this message translates to:
  /// **'target'**
  String get versionTarget;

  /// No description provided for @versionSteps.
  ///
  /// In en, this message translates to:
  /// **'Steps'**
  String get versionSteps;

  /// No description provided for @versionFinished.
  ///
  /// In en, this message translates to:
  /// **'finished'**
  String get versionFinished;

  /// No description provided for @versionFrom.
  ///
  /// In en, this message translates to:
  /// **'from {version}'**
  String versionFrom(String version);

  /// No description provided for @versionWindow.
  ///
  /// In en, this message translates to:
  /// **'Maintenance window'**
  String get versionWindow;

  /// No description provided for @versionWindowAnyTime.
  ///
  /// In en, this message translates to:
  /// **'any time'**
  String get versionWindowAnyTime;

  /// No description provided for @versionWindowOpen.
  ///
  /// In en, this message translates to:
  /// **'open now'**
  String get versionWindowOpen;

  /// No description provided for @versionWindowNext.
  ///
  /// In en, this message translates to:
  /// **'next opening'**
  String get versionWindowNext;

  /// No description provided for @versionRequest.
  ///
  /// In en, this message translates to:
  /// **'Last request'**
  String get versionRequest;

  /// No description provided for @versionRequestApply.
  ///
  /// In en, this message translates to:
  /// **'install {version}'**
  String versionRequestApply(String version);

  /// No description provided for @versionRequestCheck.
  ///
  /// In en, this message translates to:
  /// **'check'**
  String get versionRequestCheck;

  /// No description provided for @versionRequestedBy.
  ///
  /// In en, this message translates to:
  /// **'by {email}'**
  String versionRequestedBy(String email);

  /// No description provided for @versionCheckNow.
  ///
  /// In en, this message translates to:
  /// **'Check now'**
  String get versionCheckNow;

  /// No description provided for @versionUpdateNow.
  ///
  /// In en, this message translates to:
  /// **'Update now'**
  String get versionUpdateNow;

  /// No description provided for @versionConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Install {version}?'**
  String versionConfirmTitle(String version);

  /// No description provided for @versionConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'The updater backs up, pulls the images and recreates the containers. The API is unavailable for a moment while it does.'**
  String get versionConfirmBody;

  /// No description provided for @versionIgnoreWindow.
  ///
  /// In en, this message translates to:
  /// **'Install outside the maintenance window'**
  String get versionIgnoreWindow;

  /// No description provided for @versionConfirm.
  ///
  /// In en, this message translates to:
  /// **'Install'**
  String get versionConfirm;

  /// No description provided for @versionQueued.
  ///
  /// In en, this message translates to:
  /// **'Request queued; follow it in the updater\'s state.'**
  String get versionQueued;

  /// No description provided for @updateForbidden.
  ///
  /// In en, this message translates to:
  /// **'Your role may not ask for updates.'**
  String get updateForbidden;

  /// No description provided for @updateStateOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get updateStateOff;

  /// No description provided for @updateStateError.
  ///
  /// In en, this message translates to:
  /// **'Error'**
  String get updateStateError;

  /// No description provided for @updateStateUpToDate.
  ///
  /// In en, this message translates to:
  /// **'Up to date'**
  String get updateStateUpToDate;

  /// No description provided for @updateStateAvailable.
  ///
  /// In en, this message translates to:
  /// **'Update available'**
  String get updateStateAvailable;

  /// No description provided for @updateStateWaitingForWindow.
  ///
  /// In en, this message translates to:
  /// **'Waiting for the window'**
  String get updateStateWaitingForWindow;

  /// No description provided for @updateStateUpdating.
  ///
  /// In en, this message translates to:
  /// **'Updating'**
  String get updateStateUpdating;

  /// No description provided for @updateStateSucceeded.
  ///
  /// In en, this message translates to:
  /// **'Succeeded'**
  String get updateStateSucceeded;

  /// No description provided for @updateStateFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get updateStateFailed;

  /// No description provided for @updateStateRolledBack.
  ///
  /// In en, this message translates to:
  /// **'Rolled back'**
  String get updateStateRolledBack;

  /// No description provided for @updateStateRollbackFailed.
  ///
  /// In en, this message translates to:
  /// **'Rollback failed'**
  String get updateStateRollbackFailed;

  /// No description provided for @updateStepSelfUpdate.
  ///
  /// In en, this message translates to:
  /// **'Updater self-update'**
  String get updateStepSelfUpdate;

  /// No description provided for @updateStepBackup.
  ///
  /// In en, this message translates to:
  /// **'Backup'**
  String get updateStepBackup;

  /// No description provided for @updateStepPull.
  ///
  /// In en, this message translates to:
  /// **'Pull images'**
  String get updateStepPull;

  /// No description provided for @updateStepComposeBundle.
  ///
  /// In en, this message translates to:
  /// **'Compose files'**
  String get updateStepComposeBundle;

  /// No description provided for @updateStepMigrate.
  ///
  /// In en, this message translates to:
  /// **'Migration'**
  String get updateStepMigrate;

  /// No description provided for @updateStepRecreate.
  ///
  /// In en, this message translates to:
  /// **'Recreate'**
  String get updateStepRecreate;

  /// No description provided for @updateStepRollout.
  ///
  /// In en, this message translates to:
  /// **'Rollout'**
  String get updateStepRollout;

  /// No description provided for @updateStepHealth.
  ///
  /// In en, this message translates to:
  /// **'Health check'**
  String get updateStepHealth;

  /// No description provided for @updateStepRollback.
  ///
  /// In en, this message translates to:
  /// **'Rollback'**
  String get updateStepRollback;

  /// No description provided for @updateStepCleanup.
  ///
  /// In en, this message translates to:
  /// **'Cleanup'**
  String get updateStepCleanup;

  /// No description provided for @updateStepFollowers.
  ///
  /// In en, this message translates to:
  /// **'Helpers'**
  String get updateStepFollowers;

  /// No description provided for @updateStepContractMigrate.
  ///
  /// In en, this message translates to:
  /// **'Contract migration'**
  String get updateStepContractMigrate;

  /// No description provided for @updateStepComposeApply.
  ///
  /// In en, this message translates to:
  /// **'Apply compose changes'**
  String get updateStepComposeApply;

  /// No description provided for @versionRequestPending.
  ///
  /// In en, this message translates to:
  /// **'Queued'**
  String get versionRequestPending;

  /// No description provided for @versionRequestExpired.
  ///
  /// In en, this message translates to:
  /// **'Expired'**
  String get versionRequestExpired;

  /// No description provided for @rumSessionsNote.
  ///
  /// In en, this message translates to:
  /// **'A session is a visit, not a person: the id is random, per tab, and expires with it.'**
  String get rumSessionsNote;

  /// No description provided for @limitsTitle.
  ///
  /// In en, this message translates to:
  /// **'Query limits'**
  String get limitsTitle;

  /// No description provided for @limitsDescription.
  ///
  /// In en, this message translates to:
  /// **'ClickHouse limits applied to every query and alert evaluation of this organization. Queries over a limit fail with a clear error instead of slowing down everyone.'**
  String get limitsDescription;

  /// No description provided for @limitsSettingsMaxMemoryUsage.
  ///
  /// In en, this message translates to:
  /// **'Memory per query'**
  String get limitsSettingsMaxMemoryUsage;

  /// No description provided for @limitsSettingsMaxRowsToRead.
  ///
  /// In en, this message translates to:
  /// **'Rows read per query'**
  String get limitsSettingsMaxRowsToRead;

  /// No description provided for @limitsSettingsMaxBytesToRead.
  ///
  /// In en, this message translates to:
  /// **'Bytes read per query'**
  String get limitsSettingsMaxBytesToRead;

  /// No description provided for @limitsSourcesDefault.
  ///
  /// In en, this message translates to:
  /// **'Server default'**
  String get limitsSourcesDefault;

  /// No description provided for @limitsSourcesPlan.
  ///
  /// In en, this message translates to:
  /// **'Plan'**
  String get limitsSourcesPlan;

  /// No description provided for @limitsSourcesOrganization.
  ///
  /// In en, this message translates to:
  /// **'Organization'**
  String get limitsSourcesOrganization;

  /// No description provided for @limitsSourcesEnvironment.
  ///
  /// In en, this message translates to:
  /// **'Server override'**
  String get limitsSourcesEnvironment;

  /// No description provided for @limitsLayers.
  ///
  /// In en, this message translates to:
  /// **'Server default {defaults} · plan {plan}'**
  String limitsLayers(String defaults, String plan);

  /// No description provided for @limitsUnlimited.
  ///
  /// In en, this message translates to:
  /// **'Not limited'**
  String get limitsUnlimited;

  /// No description provided for @limitsInherit.
  ///
  /// In en, this message translates to:
  /// **'Inherit (empty)'**
  String get limitsInherit;

  /// No description provided for @limitsSave.
  ///
  /// In en, this message translates to:
  /// **'Save limits'**
  String get limitsSave;

  /// No description provided for @limitsReset.
  ///
  /// In en, this message translates to:
  /// **'Use plan and server defaults'**
  String get limitsReset;

  /// No description provided for @limitsSaved.
  ///
  /// In en, this message translates to:
  /// **'Saved. All servers apply it within {seconds} s.'**
  String limitsSaved(String seconds);

  /// No description provided for @limitsInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter whole numbers of 0 or more (bytes or rows), or leave a field empty to inherit.'**
  String get limitsInvalid;

  /// No description provided for @limitsReadOnly.
  ///
  /// In en, this message translates to:
  /// **'Only organization owners (or openlog operators in SaaS mode) can change these limits.'**
  String get limitsReadOnly;

  /// No description provided for @limitsEnvironmentNote.
  ///
  /// In en, this message translates to:
  /// **'The server configuration (OPENLOG_QUERY_TENANT_LIMITS) overrides the limits of this organization, so changes here have no effect until it is removed.'**
  String get limitsEnvironmentNote;

  /// No description provided for @limitsHint.
  ///
  /// In en, this message translates to:
  /// **'Order: server default < plan < organization < server override. 0 means openlog does not set the limit.'**
  String get limitsHint;

  /// No description provided for @limitsChange.
  ///
  /// In en, this message translates to:
  /// **'Change the limits'**
  String get limitsChange;

  /// No description provided for @limitsResetBody.
  ///
  /// In en, this message translates to:
  /// **'The limits of this organization are removed.'**
  String get limitsResetBody;

  /// No description provided for @planTitle.
  ///
  /// In en, this message translates to:
  /// **'Plan assignment (operator)'**
  String get planTitle;

  /// No description provided for @planDescription.
  ///
  /// In en, this message translates to:
  /// **'Visible to openlog operators (OPENLOG_SUPERADMIN_EMAILS). Assigns a plan and organization-specific limits; the change is written to the audit log.'**
  String get planDescription;

  /// No description provided for @planPlan.
  ///
  /// In en, this message translates to:
  /// **'Plan'**
  String get planPlan;

  /// No description provided for @planNote.
  ///
  /// In en, this message translates to:
  /// **'Note'**
  String get planNote;

  /// No description provided for @planOverrides.
  ///
  /// In en, this message translates to:
  /// **'Overrides (JSON)'**
  String get planOverrides;

  /// No description provided for @planSave.
  ///
  /// In en, this message translates to:
  /// **'Save plan'**
  String get planSave;

  /// No description provided for @planSaved.
  ///
  /// In en, this message translates to:
  /// **'Plan saved.'**
  String get planSaved;

  /// No description provided for @planInvalidJson.
  ///
  /// In en, this message translates to:
  /// **'Overrides must be a JSON object.'**
  String get planInvalidJson;

  /// No description provided for @planOverridesHint.
  ///
  /// In en, this message translates to:
  /// **'A value that is not in it stays as the plan has it. Names as in the plan: hosts, users, ingest_gb_month, retention_days.'**
  String get planOverridesHint;

  /// No description provided for @planAssign.
  ///
  /// In en, this message translates to:
  /// **'Plan assignment'**
  String get planAssign;

  /// No description provided for @planDefault.
  ///
  /// In en, this message translates to:
  /// **'default'**
  String get planDefault;

  /// No description provided for @planUpdatedBy.
  ///
  /// In en, this message translates to:
  /// **'Last changed by {who}, {when}'**
  String planUpdatedBy(String who, String when);

  /// No description provided for @usageExportCsv.
  ///
  /// In en, this message translates to:
  /// **'Export CSV'**
  String get usageExportCsv;

  /// No description provided for @usageExportJson.
  ///
  /// In en, this message translates to:
  /// **'Export JSON'**
  String get usageExportJson;

  /// No description provided for @usageQueryCpu.
  ///
  /// In en, this message translates to:
  /// **'Query CPU'**
  String get usageQueryCpu;

  /// No description provided for @usageExportTitle.
  ///
  /// In en, this message translates to:
  /// **'Export'**
  String get usageExportTitle;

  /// No description provided for @saasSuspended.
  ///
  /// In en, this message translates to:
  /// **'This organization is suspended: it is read-only and new data is rejected. You can still sign in and export your data. Contact openlog support.'**
  String get saasSuspended;

  /// No description provided for @saasTrial.
  ///
  /// In en, this message translates to:
  /// **'Your {plan} trial ends {date}.'**
  String saasTrial(String plan, String date);

  /// No description provided for @usageDailyTitle.
  ///
  /// In en, this message translates to:
  /// **'Day by day'**
  String get usageDailyTitle;

  /// No description provided for @usageDailyEmpty.
  ///
  /// In en, this message translates to:
  /// **'No usage recorded in this period yet.'**
  String get usageDailyEmpty;

  /// No description provided for @usageDailyPeak.
  ///
  /// In en, this message translates to:
  /// **'busiest day'**
  String get usageDailyPeak;

  /// No description provided for @usageDailyAverage.
  ///
  /// In en, this message translates to:
  /// **'daily average'**
  String get usageDailyAverage;

  /// No description provided for @usageTopTitle.
  ///
  /// In en, this message translates to:
  /// **'Storing the most'**
  String get usageTopTitle;

  /// No description provided for @usageTopByService.
  ///
  /// In en, this message translates to:
  /// **'Services'**
  String get usageTopByService;

  /// No description provided for @usageTopByHost.
  ///
  /// In en, this message translates to:
  /// **'Hosts'**
  String get usageTopByHost;

  /// No description provided for @usageTopEmpty.
  ///
  /// In en, this message translates to:
  /// **'Nothing stored in this period.'**
  String get usageTopEmpty;

  /// No description provided for @usageQuotaTitle.
  ///
  /// In en, this message translates to:
  /// **'Quota'**
  String get usageQuotaTitle;

  /// No description provided for @usageQuotaBlocked.
  ///
  /// In en, this message translates to:
  /// **'Ingest is blocked: the quota is full.'**
  String get usageQuotaBlocked;

  /// No description provided for @usageQuotaEvaluated.
  ///
  /// In en, this message translates to:
  /// **'evaluated {when}'**
  String usageQuotaEvaluated(String when);

  /// No description provided for @usageQuotaNotEvaluated.
  ///
  /// In en, this message translates to:
  /// **'Not evaluated yet.'**
  String get usageQuotaNotEvaluated;

  /// No description provided for @usageLimitsTitle.
  ///
  /// In en, this message translates to:
  /// **'Query limits'**
  String get usageLimitsTitle;

  /// No description provided for @usageLimitsMemory.
  ///
  /// In en, this message translates to:
  /// **'Memory per query'**
  String get usageLimitsMemory;

  /// No description provided for @usageLimitsRows.
  ///
  /// In en, this message translates to:
  /// **'Rows read'**
  String get usageLimitsRows;

  /// No description provided for @usageLimitsBytes.
  ///
  /// In en, this message translates to:
  /// **'Bytes read'**
  String get usageLimitsBytes;

  /// No description provided for @usageLimitsSeconds.
  ///
  /// In en, this message translates to:
  /// **'Seconds'**
  String get usageLimitsSeconds;

  /// No description provided for @usageLimitsResult.
  ///
  /// In en, this message translates to:
  /// **'Result rows'**
  String get usageLimitsResult;

  /// No description provided for @usageLimitsConcurrent.
  ///
  /// In en, this message translates to:
  /// **'Concurrent queries'**
  String get usageLimitsConcurrent;

  /// No description provided for @usageLimitsFrom.
  ///
  /// In en, this message translates to:
  /// **'from {layer}'**
  String usageLimitsFrom(String layer);

  /// No description provided for @vulnCatalogTitle.
  ///
  /// In en, this message translates to:
  /// **'Advisory catalog'**
  String get vulnCatalogTitle;

  /// No description provided for @vulnCatalogNever.
  ///
  /// In en, this message translates to:
  /// **'The advisory feed has never synced: an empty list here means nothing was checked, not that nothing was found.'**
  String get vulnCatalogNever;

  /// No description provided for @vulnCatalogSynced.
  ///
  /// In en, this message translates to:
  /// **'{count} advisories, {ecosystems} ecosystems · synced {when}'**
  String vulnCatalogSynced(String count, int ecosystems, String when);

  /// No description provided for @vulnCatalogUnavailable.
  ///
  /// In en, this message translates to:
  /// **'This installation does not keep an advisory catalog.'**
  String get vulnCatalogUnavailable;

  /// No description provided for @vulnCatalogSourceError.
  ///
  /// In en, this message translates to:
  /// **'{source}: {error}'**
  String vulnCatalogSourceError(String source, String error);

  /// No description provided for @settingsTabStatus.
  ///
  /// In en, this message translates to:
  /// **'Status'**
  String get settingsTabStatus;

  /// No description provided for @incidentsIncidentStatusInvestigating.
  ///
  /// In en, this message translates to:
  /// **'Investigating'**
  String get incidentsIncidentStatusInvestigating;

  /// No description provided for @incidentsIncidentStatusIdentified.
  ///
  /// In en, this message translates to:
  /// **'Identified'**
  String get incidentsIncidentStatusIdentified;

  /// No description provided for @incidentsIncidentStatusMonitoring.
  ///
  /// In en, this message translates to:
  /// **'Monitoring'**
  String get incidentsIncidentStatusMonitoring;

  /// No description provided for @incidentsIncidentStatusResolved.
  ///
  /// In en, this message translates to:
  /// **'Resolved'**
  String get incidentsIncidentStatusResolved;

  /// No description provided for @incidentsIncidentStatusScheduled.
  ///
  /// In en, this message translates to:
  /// **'Scheduled'**
  String get incidentsIncidentStatusScheduled;

  /// No description provided for @incidentsIncidentStatusInProgress.
  ///
  /// In en, this message translates to:
  /// **'In progress'**
  String get incidentsIncidentStatusInProgress;

  /// No description provided for @incidentsIncidentStatusCompleted.
  ///
  /// In en, this message translates to:
  /// **'Completed'**
  String get incidentsIncidentStatusCompleted;

  /// No description provided for @incidentsImpactNone.
  ///
  /// In en, this message translates to:
  /// **'No impact'**
  String get incidentsImpactNone;

  /// No description provided for @incidentsImpactMinor.
  ///
  /// In en, this message translates to:
  /// **'Minor impact'**
  String get incidentsImpactMinor;

  /// No description provided for @incidentsImpactMajor.
  ///
  /// In en, this message translates to:
  /// **'Major impact'**
  String get incidentsImpactMajor;

  /// No description provided for @incidentsImpactCritical.
  ///
  /// In en, this message translates to:
  /// **'Critical impact'**
  String get incidentsImpactCritical;

  /// No description provided for @incidentsKindIncident.
  ///
  /// In en, this message translates to:
  /// **'Incident'**
  String get incidentsKindIncident;

  /// No description provided for @incidentsKindMaintenance.
  ///
  /// In en, this message translates to:
  /// **'Maintenance'**
  String get incidentsKindMaintenance;

  /// No description provided for @incidentsAdminTitle.
  ///
  /// In en, this message translates to:
  /// **'Status page incidents'**
  String get incidentsAdminTitle;

  /// No description provided for @incidentsAdminDescription.
  ///
  /// In en, this message translates to:
  /// **'Publish incidents and maintenance windows on the public status page. Component health and uptime come from automatic checks.'**
  String get incidentsAdminDescription;

  /// No description provided for @incidentsFieldKind.
  ///
  /// In en, this message translates to:
  /// **'Type'**
  String get incidentsFieldKind;

  /// No description provided for @incidentsFieldTitle.
  ///
  /// In en, this message translates to:
  /// **'Title'**
  String get incidentsFieldTitle;

  /// No description provided for @incidentsFieldStatus.
  ///
  /// In en, this message translates to:
  /// **'Status'**
  String get incidentsFieldStatus;

  /// No description provided for @incidentsFieldImpact.
  ///
  /// In en, this message translates to:
  /// **'Impact'**
  String get incidentsFieldImpact;

  /// No description provided for @incidentsFieldComponents.
  ///
  /// In en, this message translates to:
  /// **'Affected components'**
  String get incidentsFieldComponents;

  /// No description provided for @incidentsFieldMessage.
  ///
  /// In en, this message translates to:
  /// **'Message'**
  String get incidentsFieldMessage;

  /// No description provided for @incidentsCreate.
  ///
  /// In en, this message translates to:
  /// **'Publish'**
  String get incidentsCreate;

  /// No description provided for @incidentsPostUpdate.
  ///
  /// In en, this message translates to:
  /// **'Post update'**
  String get incidentsPostUpdate;

  /// No description provided for @incidentsDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get incidentsDelete;

  /// No description provided for @incidentsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No incidents or maintenance windows yet.'**
  String get incidentsEmpty;

  /// No description provided for @incidentsFieldStart.
  ///
  /// In en, this message translates to:
  /// **'Starts'**
  String get incidentsFieldStart;

  /// No description provided for @incidentsFieldEnd.
  ///
  /// In en, this message translates to:
  /// **'Ends (maintenance)'**
  String get incidentsFieldEnd;

  /// No description provided for @incidentsNow.
  ///
  /// In en, this message translates to:
  /// **'Now'**
  String get incidentsNow;

  /// No description provided for @incidentsNoEnd.
  ///
  /// In en, this message translates to:
  /// **'Not set'**
  String get incidentsNoEnd;

  /// No description provided for @incidentsNew.
  ///
  /// In en, this message translates to:
  /// **'New incident or maintenance'**
  String get incidentsNew;

  /// No description provided for @incidentsManage.
  ///
  /// In en, this message translates to:
  /// **'Manage incidents'**
  String get incidentsManage;

  /// No description provided for @incidentsDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'It disappears from the public status page, with all its updates.'**
  String get incidentsDeleteBody;

  /// No description provided for @incidentsClear.
  ///
  /// In en, this message translates to:
  /// **'Clear'**
  String get incidentsClear;

  /// No description provided for @orgDelTitle.
  ///
  /// In en, this message translates to:
  /// **'Organization deletion'**
  String get orgDelTitle;

  /// No description provided for @orgDelDescription.
  ///
  /// In en, this message translates to:
  /// **'Soft-deletes the organization: members lose access and license keys stop working at once; all data is deleted permanently when the grace period ends. Written to the installation audit log.'**
  String get orgDelDescription;

  /// No description provided for @orgDelSchedule.
  ///
  /// In en, this message translates to:
  /// **'Schedule deletion'**
  String get orgDelSchedule;

  /// No description provided for @orgDelWarning.
  ///
  /// In en, this message translates to:
  /// **'{name} will be deleted permanently after the grace period. The owners are notified by e-mail.'**
  String orgDelWarning(String name);

  /// No description provided for @orgDelImmediate.
  ///
  /// In en, this message translates to:
  /// **'Delete immediately (skip the grace period)'**
  String get orgDelImmediate;

  /// No description provided for @orgDelImmediateWarning.
  ///
  /// In en, this message translates to:
  /// **'The deletion job starts at its next run; the deletion can no longer be cancelled once it has started.'**
  String get orgDelImmediateWarning;

  /// No description provided for @orgDelConfirmTenant.
  ///
  /// In en, this message translates to:
  /// **'Type the tenant id ({tenant}) to confirm'**
  String orgDelConfirmTenant(String tenant);

  /// No description provided for @orgDelConfirmSchedule.
  ///
  /// In en, this message translates to:
  /// **'Schedule deletion'**
  String get orgDelConfirmSchedule;

  /// No description provided for @orgDelConfirmImmediate.
  ///
  /// In en, this message translates to:
  /// **'Delete immediately'**
  String get orgDelConfirmImmediate;

  /// No description provided for @orgDelScheduled.
  ///
  /// In en, this message translates to:
  /// **'Scheduled for deletion; permanent deletion after'**
  String get orgDelScheduled;

  /// No description provided for @orgDelDeleting.
  ///
  /// In en, this message translates to:
  /// **'Deletion in progress since the grace period ended'**
  String get orgDelDeleting;

  /// No description provided for @orgDelInitiator.
  ///
  /// In en, this message translates to:
  /// **'Requested by'**
  String get orgDelInitiator;

  /// No description provided for @orgDelInitiatorsOwner.
  ///
  /// In en, this message translates to:
  /// **'Owner'**
  String get orgDelInitiatorsOwner;

  /// No description provided for @orgDelInitiatorsOperator.
  ///
  /// In en, this message translates to:
  /// **'Operator'**
  String get orgDelInitiatorsOperator;

  /// No description provided for @orgDelInitiatorsSelf.
  ///
  /// In en, this message translates to:
  /// **'Account holder'**
  String get orgDelInitiatorsSelf;

  /// No description provided for @orgDelRequested.
  ///
  /// In en, this message translates to:
  /// **'Requested'**
  String get orgDelRequested;

  /// No description provided for @orgDelReasonLabel.
  ///
  /// In en, this message translates to:
  /// **'Reason'**
  String get orgDelReasonLabel;

  /// No description provided for @orgDelLastError.
  ///
  /// In en, this message translates to:
  /// **'Last error'**
  String get orgDelLastError;

  /// No description provided for @orgDelCancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel deletion'**
  String get orgDelCancel;

  /// No description provided for @orgDelConfirmCancel.
  ///
  /// In en, this message translates to:
  /// **'Confirm cancellation'**
  String get orgDelConfirmCancel;

  /// No description provided for @orgDelNotCancellable.
  ///
  /// In en, this message translates to:
  /// **'The deletion has started and can no longer be cancelled.'**
  String get orgDelNotCancellable;

  /// No description provided for @orgDelHistory.
  ///
  /// In en, this message translates to:
  /// **'Earlier deletion requests'**
  String get orgDelHistory;

  /// No description provided for @orgDelStatusScheduled.
  ///
  /// In en, this message translates to:
  /// **'Scheduled'**
  String get orgDelStatusScheduled;

  /// No description provided for @orgDelStatusCancelled.
  ///
  /// In en, this message translates to:
  /// **'Cancelled'**
  String get orgDelStatusCancelled;

  /// No description provided for @orgDelStatusDeleting.
  ///
  /// In en, this message translates to:
  /// **'Deleting'**
  String get orgDelStatusDeleting;

  /// No description provided for @orgDelStatusCompleted.
  ///
  /// In en, this message translates to:
  /// **'Completed'**
  String get orgDelStatusCompleted;

  /// No description provided for @orgDelCertificates.
  ///
  /// In en, this message translates to:
  /// **'Deletion certificates'**
  String get orgDelCertificates;

  /// No description provided for @orgDelNoCertificates.
  ///
  /// In en, this message translates to:
  /// **'No deletion certificates for this tenant.'**
  String get orgDelNoCertificates;

  /// No description provided for @orgDelVerified.
  ///
  /// In en, this message translates to:
  /// **'verified'**
  String get orgDelVerified;

  /// No description provided for @orgDelUnverified.
  ///
  /// In en, this message translates to:
  /// **'not verified'**
  String get orgDelUnverified;

  /// No description provided for @orgDelRows.
  ///
  /// In en, this message translates to:
  /// **'{postgres} PostgreSQL rows · {clickhouse} ClickHouse rows'**
  String orgDelRows(String postgres, String clickhouse);

  /// No description provided for @orgDelReason.
  ///
  /// In en, this message translates to:
  /// **'Reason (written to the organization\'s audit log)'**
  String get orgDelReason;

  /// No description provided for @orgDelReasonShort.
  ///
  /// In en, this message translates to:
  /// **'At least 3 characters.'**
  String get orgDelReasonShort;

  /// No description provided for @orgAdminTitle.
  ///
  /// In en, this message translates to:
  /// **'Organizations'**
  String get orgAdminTitle;

  /// No description provided for @orgAdminHint.
  ///
  /// In en, this message translates to:
  /// **'Plan, deletion and deletion certificates of every organization. For openlog operators.'**
  String get orgAdminHint;

  /// No description provided for @orgAdminSearch.
  ///
  /// In en, this message translates to:
  /// **'Name or tenant id'**
  String get orgAdminSearch;

  /// No description provided for @orgAdminEmpty.
  ///
  /// In en, this message translates to:
  /// **'No organization matches.'**
  String get orgAdminEmpty;

  /// No description provided for @statusOverall.
  ///
  /// In en, this message translates to:
  /// **'Overall'**
  String get statusOverall;

  /// No description provided for @statusComponents.
  ///
  /// In en, this message translates to:
  /// **'Components'**
  String get statusComponents;

  /// No description provided for @statusIncidents.
  ///
  /// In en, this message translates to:
  /// **'Incidents'**
  String get statusIncidents;

  /// No description provided for @statusMaintenance.
  ///
  /// In en, this message translates to:
  /// **'Maintenance'**
  String get statusMaintenance;

  /// No description provided for @statusNoIncidents.
  ///
  /// In en, this message translates to:
  /// **'No incidents in the recorded history.'**
  String get statusNoIncidents;

  /// No description provided for @statusUptime.
  ///
  /// In en, this message translates to:
  /// **'{value}% in 90 days'**
  String statusUptime(String value);

  /// No description provided for @statusCheckedAt.
  ///
  /// In en, this message translates to:
  /// **'checked {when}'**
  String statusCheckedAt(String when);

  /// No description provided for @statusUnavailable.
  ///
  /// In en, this message translates to:
  /// **'This installation does not publish a status page.'**
  String get statusUnavailable;

  /// No description provided for @statusOperational.
  ///
  /// In en, this message translates to:
  /// **'Operational'**
  String get statusOperational;

  /// No description provided for @statusDegraded.
  ///
  /// In en, this message translates to:
  /// **'Degraded'**
  String get statusDegraded;

  /// No description provided for @statusPartial.
  ///
  /// In en, this message translates to:
  /// **'Partial outage'**
  String get statusPartial;

  /// No description provided for @statusMajor.
  ///
  /// In en, this message translates to:
  /// **'Major outage'**
  String get statusMajor;

  /// No description provided for @statusUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get statusUnknown;

  /// No description provided for @statusComponentIngest.
  ///
  /// In en, this message translates to:
  /// **'Ingest'**
  String get statusComponentIngest;

  /// No description provided for @statusComponentQueryApi.
  ///
  /// In en, this message translates to:
  /// **'Query API'**
  String get statusComponentQueryApi;

  /// No description provided for @statusComponentAlerting.
  ///
  /// In en, this message translates to:
  /// **'Alerting'**
  String get statusComponentAlerting;

  /// No description provided for @statusComponentProcessing.
  ///
  /// In en, this message translates to:
  /// **'Processing'**
  String get statusComponentProcessing;

  /// No description provided for @dashboardsAddWidget.
  ///
  /// In en, this message translates to:
  /// **'Add widget'**
  String get dashboardsAddWidget;

  /// No description provided for @dashboardsColumnsActions.
  ///
  /// In en, this message translates to:
  /// **'Actions'**
  String get dashboardsColumnsActions;

  /// No description provided for @dashboardsColumnsName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get dashboardsColumnsName;

  /// No description provided for @dashboardsColumnsOwner.
  ///
  /// In en, this message translates to:
  /// **'Created by'**
  String get dashboardsColumnsOwner;

  /// No description provided for @dashboardsColumnsUpdated.
  ///
  /// In en, this message translates to:
  /// **'Updated'**
  String get dashboardsColumnsUpdated;

  /// No description provided for @dashboardsColumnsVisibility.
  ///
  /// In en, this message translates to:
  /// **'Visibility'**
  String get dashboardsColumnsVisibility;

  /// No description provided for @dashboardsColumnsWidgets.
  ///
  /// In en, this message translates to:
  /// **'Content'**
  String get dashboardsColumnsWidgets;

  /// No description provided for @dashboardsConflict.
  ///
  /// In en, this message translates to:
  /// **'This dashboard was changed meanwhile. Reload it to see the latest version (your last change is discarded).'**
  String get dashboardsConflict;

  /// No description provided for @dashboardsCopySuffix.
  ///
  /// In en, this message translates to:
  /// **'(copy)'**
  String get dashboardsCopySuffix;

  /// No description provided for @dashboardsCreate.
  ///
  /// In en, this message translates to:
  /// **'New dashboard'**
  String get dashboardsCreate;

  /// No description provided for @dashboardsCreateTitle.
  ///
  /// In en, this message translates to:
  /// **'New dashboard'**
  String get dashboardsCreateTitle;

  /// No description provided for @dashboardsDefaultPage.
  ///
  /// In en, this message translates to:
  /// **'Page 1'**
  String get dashboardsDefaultPage;

  /// No description provided for @dashboardsDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get dashboardsDelete;

  /// No description provided for @dashboardsDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'Its widgets, versions, share links and reports are deleted with it. This cannot be undone.'**
  String get dashboardsDeleteBody;

  /// No description provided for @dashboardsDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete {name}?'**
  String dashboardsDeleteTitle(String name);

  /// No description provided for @dashboardsDoneEditing.
  ///
  /// In en, this message translates to:
  /// **'Done'**
  String get dashboardsDoneEditing;

  /// No description provided for @dashboardsDuplicate.
  ///
  /// In en, this message translates to:
  /// **'Duplicate'**
  String get dashboardsDuplicate;

  /// No description provided for @dashboardsEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get dashboardsEdit;

  /// No description provided for @dashboardsEmptyPage.
  ///
  /// In en, this message translates to:
  /// **'This page has no widgets yet.'**
  String get dashboardsEmptyPage;

  /// No description provided for @dashboardsExport.
  ///
  /// In en, this message translates to:
  /// **'Export'**
  String get dashboardsExport;

  /// No description provided for @dashboardsFieldsDescription.
  ///
  /// In en, this message translates to:
  /// **'Description'**
  String get dashboardsFieldsDescription;

  /// No description provided for @dashboardsFieldsName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get dashboardsFieldsName;

  /// No description provided for @dashboardsFieldsVisibility.
  ///
  /// In en, this message translates to:
  /// **'Visibility'**
  String get dashboardsFieldsVisibility;

  /// No description provided for @dashboardsFiltersAdd.
  ///
  /// In en, this message translates to:
  /// **'Filter the dashboard by {value}'**
  String dashboardsFiltersAdd(String value);

  /// No description provided for @dashboardsFiltersClear.
  ///
  /// In en, this message translates to:
  /// **'Clear filters'**
  String get dashboardsFiltersClear;

  /// No description provided for @dashboardsFiltersIgnored.
  ///
  /// In en, this message translates to:
  /// **'Filters not applied to this widget: {attributes}'**
  String dashboardsFiltersIgnored(String attributes);

  /// No description provided for @dashboardsFiltersRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove filter {attribute} = {value}'**
  String dashboardsFiltersRemove(String attribute, String value);

  /// No description provided for @dashboardsHistoryChanges.
  ///
  /// In en, this message translates to:
  /// **'Changes in this version'**
  String get dashboardsHistoryChanges;

  /// No description provided for @dashboardsHistoryConfirmRestore.
  ///
  /// In en, this message translates to:
  /// **'Save version {version} as a new version'**
  String dashboardsHistoryConfirmRestore(int version);

  /// No description provided for @dashboardsHistoryCurrent.
  ///
  /// In en, this message translates to:
  /// **'Current'**
  String get dashboardsHistoryCurrent;

  /// No description provided for @dashboardsHistoryDiffDescription.
  ///
  /// In en, this message translates to:
  /// **'Description changed'**
  String get dashboardsHistoryDiffDescription;

  /// No description provided for @dashboardsHistoryDiffName.
  ///
  /// In en, this message translates to:
  /// **'Name changed'**
  String get dashboardsHistoryDiffName;

  /// No description provided for @dashboardsHistoryDiffNone.
  ///
  /// In en, this message translates to:
  /// **'No differences.'**
  String get dashboardsHistoryDiffNone;

  /// No description provided for @dashboardsHistoryDiffPagesAdded.
  ///
  /// In en, this message translates to:
  /// **'Pages added: {names}'**
  String dashboardsHistoryDiffPagesAdded(String names);

  /// No description provided for @dashboardsHistoryDiffPagesRemoved.
  ///
  /// In en, this message translates to:
  /// **'Pages removed: {names}'**
  String dashboardsHistoryDiffPagesRemoved(String names);

  /// No description provided for @dashboardsHistoryDiffPagesRenamed.
  ///
  /// In en, this message translates to:
  /// **'Pages renamed: {names}'**
  String dashboardsHistoryDiffPagesRenamed(String names);

  /// No description provided for @dashboardsHistoryDiffVariables.
  ///
  /// In en, this message translates to:
  /// **'Variables changed'**
  String get dashboardsHistoryDiffVariables;

  /// No description provided for @dashboardsHistoryDiffVisibility.
  ///
  /// In en, this message translates to:
  /// **'Visibility changed'**
  String get dashboardsHistoryDiffVisibility;

  /// No description provided for @dashboardsHistoryDiffWidgetChanged.
  ///
  /// In en, this message translates to:
  /// **'{name} changed: {fields}'**
  String dashboardsHistoryDiffWidgetChanged(String name, String fields);

  /// No description provided for @dashboardsHistoryDiffWidgetsAdded.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} widget added: {names}} other{{count} widgets added: {names}}}'**
  String dashboardsHistoryDiffWidgetsAdded(int count, String names);

  /// No description provided for @dashboardsHistoryDiffWidgetsRemoved.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} widget removed: {names}} other{{count} widgets removed: {names}}}'**
  String dashboardsHistoryDiffWidgetsRemoved(int count, String names);

  /// No description provided for @dashboardsHistoryFieldsLayout.
  ///
  /// In en, this message translates to:
  /// **'position or size'**
  String get dashboardsHistoryFieldsLayout;

  /// No description provided for @dashboardsHistoryFieldsMarkdown.
  ///
  /// In en, this message translates to:
  /// **'text'**
  String get dashboardsHistoryFieldsMarkdown;

  /// No description provided for @dashboardsHistoryFieldsOptions.
  ///
  /// In en, this message translates to:
  /// **'options'**
  String get dashboardsHistoryFieldsOptions;

  /// No description provided for @dashboardsHistoryFieldsPage.
  ///
  /// In en, this message translates to:
  /// **'page'**
  String get dashboardsHistoryFieldsPage;

  /// No description provided for @dashboardsHistoryFieldsQuery.
  ///
  /// In en, this message translates to:
  /// **'query'**
  String get dashboardsHistoryFieldsQuery;

  /// No description provided for @dashboardsHistoryFieldsThresholds.
  ///
  /// In en, this message translates to:
  /// **'thresholds'**
  String get dashboardsHistoryFieldsThresholds;

  /// No description provided for @dashboardsHistoryFieldsTitle.
  ///
  /// In en, this message translates to:
  /// **'title'**
  String get dashboardsHistoryFieldsTitle;

  /// No description provided for @dashboardsHistoryFieldsUnit.
  ///
  /// In en, this message translates to:
  /// **'unit'**
  String get dashboardsHistoryFieldsUnit;

  /// No description provided for @dashboardsHistoryFieldsVisualization.
  ///
  /// In en, this message translates to:
  /// **'visualization'**
  String get dashboardsHistoryFieldsVisualization;

  /// No description provided for @dashboardsHistoryFirstVersion.
  ///
  /// In en, this message translates to:
  /// **'This is the oldest kept version: there is nothing to compare it with.'**
  String get dashboardsHistoryFirstVersion;

  /// No description provided for @dashboardsHistoryHint.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} saved version (the last 50 are kept). Select a version to see what changed.} other{{count} saved versions (the last 50 are kept). Select a version to see what changed.}}'**
  String dashboardsHistoryHint(int count);

  /// No description provided for @dashboardsHistoryRestore.
  ///
  /// In en, this message translates to:
  /// **'Restore this version'**
  String get dashboardsHistoryRestore;

  /// No description provided for @dashboardsHistoryRestoreAction.
  ///
  /// In en, this message translates to:
  /// **'Restore'**
  String get dashboardsHistoryRestoreAction;

  /// No description provided for @dashboardsHistoryRestoreEffect.
  ///
  /// In en, this message translates to:
  /// **'Restoring it changes the current dashboard:'**
  String get dashboardsHistoryRestoreEffect;

  /// No description provided for @dashboardsHistoryRestoredFrom.
  ///
  /// In en, this message translates to:
  /// **'Restored from version {version}'**
  String dashboardsHistoryRestoredFrom(int version);

  /// No description provided for @dashboardsHistoryTitle.
  ///
  /// In en, this message translates to:
  /// **'Version history'**
  String get dashboardsHistoryTitle;

  /// No description provided for @dashboardsHistoryUnknownAuthor.
  ///
  /// In en, this message translates to:
  /// **'unknown user'**
  String get dashboardsHistoryUnknownAuthor;

  /// No description provided for @dashboardsHistoryVersion.
  ///
  /// In en, this message translates to:
  /// **'Version {version}'**
  String dashboardsHistoryVersion(int version);

  /// No description provided for @dashboardsImport.
  ///
  /// In en, this message translates to:
  /// **'Import'**
  String get dashboardsImport;

  /// No description provided for @dashboardsImportErrorsFormat.
  ///
  /// In en, this message translates to:
  /// **'This is not an openlog dashboard export.'**
  String get dashboardsImportErrorsFormat;

  /// No description provided for @dashboardsImportErrorsJson.
  ///
  /// In en, this message translates to:
  /// **'This is not valid JSON.'**
  String get dashboardsImportErrorsJson;

  /// No description provided for @dashboardsImportFile.
  ///
  /// In en, this message translates to:
  /// **'File'**
  String get dashboardsImportFile;

  /// No description provided for @dashboardsImportHint.
  ///
  /// In en, this message translates to:
  /// **'Paste an exported dashboard (JSON) or choose a file.'**
  String get dashboardsImportHint;

  /// No description provided for @dashboardsImportJson.
  ///
  /// In en, this message translates to:
  /// **'Dashboard JSON'**
  String get dashboardsImportJson;

  /// No description provided for @dashboardsImportTitle.
  ///
  /// In en, this message translates to:
  /// **'Import dashboard'**
  String get dashboardsImportTitle;

  /// No description provided for @dashboardsImportTooLarge.
  ///
  /// In en, this message translates to:
  /// **'That file is larger than 4 MB.'**
  String get dashboardsImportTooLarge;

  /// No description provided for @dashboardsNoMatches.
  ///
  /// In en, this message translates to:
  /// **'No dashboards match the search.'**
  String get dashboardsNoMatches;

  /// No description provided for @dashboardsPhoneEditHint.
  ///
  /// In en, this message translates to:
  /// **'The arrows change the reading order; \"Size\" changes width and height on the web. Changes are saved automatically.'**
  String get dashboardsPhoneEditHint;

  /// No description provided for @dashboardsReload.
  ///
  /// In en, this message translates to:
  /// **'Reload'**
  String get dashboardsReload;

  /// No description provided for @dashboardsReportsCreate.
  ///
  /// In en, this message translates to:
  /// **'New report'**
  String get dashboardsReportsCreate;

  /// No description provided for @dashboardsReportsDaily.
  ///
  /// In en, this message translates to:
  /// **'Daily'**
  String get dashboardsReportsDaily;

  /// No description provided for @dashboardsReportsDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get dashboardsReportsDelete;

  /// No description provided for @dashboardsReportsDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'It is not sent any more. This cannot be undone.'**
  String get dashboardsReportsDeleteBody;

  /// No description provided for @dashboardsReportsDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete the report {name}?'**
  String dashboardsReportsDeleteTitle(String name);

  /// No description provided for @dashboardsReportsDomains.
  ///
  /// In en, this message translates to:
  /// **'Allowed report domains'**
  String get dashboardsReportsDomains;

  /// No description provided for @dashboardsReportsDomainsHint.
  ///
  /// In en, this message translates to:
  /// **'Reports may also be sent to addresses in these domains (admins and owners change this list).'**
  String get dashboardsReportsDomainsHint;

  /// No description provided for @dashboardsReportsEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get dashboardsReportsEdit;

  /// No description provided for @dashboardsReportsEditTitle.
  ///
  /// In en, this message translates to:
  /// **'Edit report'**
  String get dashboardsReportsEditTitle;

  /// No description provided for @dashboardsReportsEnabled.
  ///
  /// In en, this message translates to:
  /// **'Send this report'**
  String get dashboardsReportsEnabled;

  /// No description provided for @dashboardsReportsFrequency.
  ///
  /// In en, this message translates to:
  /// **'Frequency'**
  String get dashboardsReportsFrequency;

  /// No description provided for @dashboardsReportsHint.
  ///
  /// In en, this message translates to:
  /// **'E-mail summaries of this dashboard: widget values as tables and a link to the dashboard. Charts are not included.'**
  String get dashboardsReportsHint;

  /// No description provided for @dashboardsReportsLanguage.
  ///
  /// In en, this message translates to:
  /// **'Language'**
  String get dashboardsReportsLanguage;

  /// No description provided for @dashboardsReportsLockVariables.
  ///
  /// In en, this message translates to:
  /// **'Use the current variable selections'**
  String get dashboardsReportsLockVariables;

  /// No description provided for @dashboardsReportsName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get dashboardsReportsName;

  /// No description provided for @dashboardsReportsNext.
  ///
  /// In en, this message translates to:
  /// **'next {time}'**
  String dashboardsReportsNext(String time);

  /// No description provided for @dashboardsReportsNone.
  ///
  /// In en, this message translates to:
  /// **'No scheduled reports yet.'**
  String get dashboardsReportsNone;

  /// No description provided for @dashboardsReportsPaused.
  ///
  /// In en, this message translates to:
  /// **'Paused'**
  String get dashboardsReportsPaused;

  /// No description provided for @dashboardsReportsRange.
  ///
  /// In en, this message translates to:
  /// **'Data range'**
  String get dashboardsReportsRange;

  /// No description provided for @dashboardsReportsRangeOf.
  ///
  /// In en, this message translates to:
  /// **'last {range}'**
  String dashboardsReportsRangeOf(String range);

  /// No description provided for @dashboardsReportsRecipients.
  ///
  /// In en, this message translates to:
  /// **'Recipients'**
  String get dashboardsReportsRecipients;

  /// No description provided for @dashboardsReportsRecipientsHint.
  ///
  /// In en, this message translates to:
  /// **'Members of the organization or addresses in its allowed report domains, separated by commas.'**
  String get dashboardsReportsRecipientsHint;

  /// No description provided for @dashboardsReportsRecipientsPrivate.
  ///
  /// In en, this message translates to:
  /// **'Reports of a private dashboard can only be sent to its creator.'**
  String get dashboardsReportsRecipientsPrivate;

  /// No description provided for @dashboardsReportsSave.
  ///
  /// In en, this message translates to:
  /// **'Save report'**
  String get dashboardsReportsSave;

  /// No description provided for @dashboardsReportsSaveDomains.
  ///
  /// In en, this message translates to:
  /// **'Save domains'**
  String get dashboardsReportsSaveDomains;

  /// No description provided for @dashboardsReportsScheduleDaily.
  ///
  /// In en, this message translates to:
  /// **'Daily at {time} ({timezone})'**
  String dashboardsReportsScheduleDaily(String time, String timezone);

  /// No description provided for @dashboardsReportsScheduleWeekly.
  ///
  /// In en, this message translates to:
  /// **'Every {day} at {time} ({timezone})'**
  String dashboardsReportsScheduleWeekly(
    String day,
    String time,
    String timezone,
  );

  /// No description provided for @dashboardsReportsStatusFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get dashboardsReportsStatusFailed;

  /// No description provided for @dashboardsReportsStatusPartial.
  ///
  /// In en, this message translates to:
  /// **'Partly sent'**
  String get dashboardsReportsStatusPartial;

  /// No description provided for @dashboardsReportsStatusRunning.
  ///
  /// In en, this message translates to:
  /// **'Sending'**
  String get dashboardsReportsStatusRunning;

  /// No description provided for @dashboardsReportsStatusSent.
  ///
  /// In en, this message translates to:
  /// **'Sent'**
  String get dashboardsReportsStatusSent;

  /// No description provided for @dashboardsReportsStatusSkipped.
  ///
  /// In en, this message translates to:
  /// **'Skipped'**
  String get dashboardsReportsStatusSkipped;

  /// No description provided for @dashboardsReportsTime.
  ///
  /// In en, this message translates to:
  /// **'Time'**
  String get dashboardsReportsTime;

  /// No description provided for @dashboardsReportsTimezone.
  ///
  /// In en, this message translates to:
  /// **'Time zone'**
  String get dashboardsReportsTimezone;

  /// No description provided for @dashboardsReportsTitle.
  ///
  /// In en, this message translates to:
  /// **'Scheduled reports'**
  String get dashboardsReportsTitle;

  /// No description provided for @dashboardsReportsWeekday.
  ///
  /// In en, this message translates to:
  /// **'Day'**
  String get dashboardsReportsWeekday;

  /// No description provided for @dashboardsReportsWeekly.
  ///
  /// In en, this message translates to:
  /// **'Weekly'**
  String get dashboardsReportsWeekly;

  /// No description provided for @dashboardsSaving.
  ///
  /// In en, this message translates to:
  /// **'Saving…'**
  String get dashboardsSaving;

  /// No description provided for @dashboardsSettingsAddPage.
  ///
  /// In en, this message translates to:
  /// **'Add page'**
  String get dashboardsSettingsAddPage;

  /// No description provided for @dashboardsSettingsMoveDown.
  ///
  /// In en, this message translates to:
  /// **'Move {name} down'**
  String dashboardsSettingsMoveDown(String name);

  /// No description provided for @dashboardsSettingsMoveUp.
  ///
  /// In en, this message translates to:
  /// **'Move {name} up'**
  String dashboardsSettingsMoveUp(String name);

  /// No description provided for @dashboardsSettingsNewPage.
  ///
  /// In en, this message translates to:
  /// **'Page {n}'**
  String dashboardsSettingsNewPage(int n);

  /// No description provided for @dashboardsSettingsPageName.
  ///
  /// In en, this message translates to:
  /// **'Page {n} name'**
  String dashboardsSettingsPageName(int n);

  /// No description provided for @dashboardsSettingsPageWidgets.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} widget (deleted with the page)} other{{count} widgets (deleted with the page)}}'**
  String dashboardsSettingsPageWidgets(int count);

  /// No description provided for @dashboardsSettingsPages.
  ///
  /// In en, this message translates to:
  /// **'Pages'**
  String get dashboardsSettingsPages;

  /// No description provided for @dashboardsSettingsRemovePage.
  ///
  /// In en, this message translates to:
  /// **'Remove {name}'**
  String dashboardsSettingsRemovePage(String name);

  /// No description provided for @dashboardsSettingsSave.
  ///
  /// In en, this message translates to:
  /// **'Save settings'**
  String get dashboardsSettingsSave;

  /// No description provided for @dashboardsSettingsTitle.
  ///
  /// In en, this message translates to:
  /// **'Dashboard settings'**
  String get dashboardsSettingsTitle;

  /// No description provided for @dashboardsShareAskAdmin.
  ///
  /// In en, this message translates to:
  /// **'An admin or owner can enable them.'**
  String get dashboardsShareAskAdmin;

  /// No description provided for @dashboardsShareCopyOnce.
  ///
  /// In en, this message translates to:
  /// **'Copy the link now: it is shown only once.'**
  String get dashboardsShareCopyOnce;

  /// No description provided for @dashboardsShareCreate.
  ///
  /// In en, this message translates to:
  /// **'New share link'**
  String get dashboardsShareCreate;

  /// No description provided for @dashboardsShareCreateButton.
  ///
  /// In en, this message translates to:
  /// **'Create link'**
  String get dashboardsShareCreateButton;

  /// No description provided for @dashboardsShareCreated.
  ///
  /// In en, this message translates to:
  /// **'Share link'**
  String get dashboardsShareCreated;

  /// No description provided for @dashboardsShareDays.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} day} other{{count} days}}'**
  String dashboardsShareDays(int count);

  /// No description provided for @dashboardsShareDisable.
  ///
  /// In en, this message translates to:
  /// **'Disable share links for the organization'**
  String get dashboardsShareDisable;

  /// No description provided for @dashboardsShareDisableAction.
  ///
  /// In en, this message translates to:
  /// **'Disable'**
  String get dashboardsShareDisableAction;

  /// No description provided for @dashboardsShareDisableHint.
  ///
  /// In en, this message translates to:
  /// **'Disabling stops every share link of the organization immediately. They work again when re-enabled, unless they expired or were revoked.'**
  String get dashboardsShareDisableHint;

  /// No description provided for @dashboardsShareDisabled.
  ///
  /// In en, this message translates to:
  /// **'Share links are disabled for this organization.'**
  String get dashboardsShareDisabled;

  /// No description provided for @dashboardsShareEnable.
  ///
  /// In en, this message translates to:
  /// **'Enable share links'**
  String get dashboardsShareEnable;

  /// No description provided for @dashboardsShareExpires.
  ///
  /// In en, this message translates to:
  /// **'expires {time}'**
  String dashboardsShareExpires(String time);

  /// No description provided for @dashboardsShareExpiry.
  ///
  /// In en, this message translates to:
  /// **'Expires after'**
  String get dashboardsShareExpiry;

  /// No description provided for @dashboardsShareHint.
  ///
  /// In en, this message translates to:
  /// **'Read-only links that anyone with the link can open without signing in. Widget queries run on your organization\'s data with its limits.'**
  String get dashboardsShareHint;

  /// No description provided for @dashboardsShareLabel.
  ///
  /// In en, this message translates to:
  /// **'Label'**
  String get dashboardsShareLabel;

  /// No description provided for @dashboardsShareLabelPlaceholder.
  ///
  /// In en, this message translates to:
  /// **'e.g. Office TV'**
  String get dashboardsShareLabelPlaceholder;

  /// No description provided for @dashboardsShareLastUsed.
  ///
  /// In en, this message translates to:
  /// **'last used {time}'**
  String dashboardsShareLastUsed(String time);

  /// No description provided for @dashboardsShareLinks.
  ///
  /// In en, this message translates to:
  /// **'Links'**
  String get dashboardsShareLinks;

  /// No description provided for @dashboardsShareLockedVariables.
  ///
  /// In en, this message translates to:
  /// **'Locked variables: {variables}'**
  String dashboardsShareLockedVariables(String variables);

  /// No description provided for @dashboardsShareModeFixed.
  ///
  /// In en, this message translates to:
  /// **'Fixed (the current range)'**
  String get dashboardsShareModeFixed;

  /// No description provided for @dashboardsShareModeRelative.
  ///
  /// In en, this message translates to:
  /// **'Relative (moves with time)'**
  String get dashboardsShareModeRelative;

  /// No description provided for @dashboardsShareNeverUsed.
  ///
  /// In en, this message translates to:
  /// **'never used'**
  String get dashboardsShareNeverUsed;

  /// No description provided for @dashboardsShareNoVariables.
  ///
  /// In en, this message translates to:
  /// **'No variable values are locked (All).'**
  String get dashboardsShareNoVariables;

  /// No description provided for @dashboardsShareNone.
  ///
  /// In en, this message translates to:
  /// **'No share links yet.'**
  String get dashboardsShareNone;

  /// No description provided for @dashboardsShareRange.
  ///
  /// In en, this message translates to:
  /// **'Time range'**
  String get dashboardsShareRange;

  /// No description provided for @dashboardsShareRangeFixed.
  ///
  /// In en, this message translates to:
  /// **'{from} – {to}'**
  String dashboardsShareRangeFixed(String from, String to);

  /// No description provided for @dashboardsShareRangeRelative.
  ///
  /// In en, this message translates to:
  /// **'Last {range}'**
  String dashboardsShareRangeRelative(String range);

  /// No description provided for @dashboardsShareRelativeRange.
  ///
  /// In en, this message translates to:
  /// **'Relative range'**
  String get dashboardsShareRelativeRange;

  /// No description provided for @dashboardsShareRevoke.
  ///
  /// In en, this message translates to:
  /// **'Revoke'**
  String get dashboardsShareRevoke;

  /// No description provided for @dashboardsShareRevokeBody.
  ///
  /// In en, this message translates to:
  /// **'The link stops working immediately, also for people who have it open. This cannot be undone.'**
  String get dashboardsShareRevokeBody;

  /// No description provided for @dashboardsShareRevokeNamed.
  ///
  /// In en, this message translates to:
  /// **'Revoke {name}'**
  String dashboardsShareRevokeNamed(String name);

  /// No description provided for @dashboardsShareStatusActive.
  ///
  /// In en, this message translates to:
  /// **'Active'**
  String get dashboardsShareStatusActive;

  /// No description provided for @dashboardsShareStatusExpired.
  ///
  /// In en, this message translates to:
  /// **'Expired'**
  String get dashboardsShareStatusExpired;

  /// No description provided for @dashboardsShareStatusRevoked.
  ///
  /// In en, this message translates to:
  /// **'Revoked'**
  String get dashboardsShareStatusRevoked;

  /// No description provided for @dashboardsShareTitle.
  ///
  /// In en, this message translates to:
  /// **'Share links'**
  String get dashboardsShareTitle;

  /// No description provided for @dashboardsShareUnnamed.
  ///
  /// In en, this message translates to:
  /// **'Unnamed link'**
  String get dashboardsShareUnnamed;

  /// No description provided for @dashboardsSharedAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get dashboardsSharedAll;

  /// No description provided for @dashboardsSizeColumns.
  ///
  /// In en, this message translates to:
  /// **'{columns} of 12 columns'**
  String dashboardsSizeColumns(int columns);

  /// No description provided for @dashboardsSizeFull.
  ///
  /// In en, this message translates to:
  /// **'Full width'**
  String get dashboardsSizeFull;

  /// No description provided for @dashboardsSizeHalf.
  ///
  /// In en, this message translates to:
  /// **'Half'**
  String get dashboardsSizeHalf;

  /// No description provided for @dashboardsSizeHeight.
  ///
  /// In en, this message translates to:
  /// **'Height on the web'**
  String get dashboardsSizeHeight;

  /// No description provided for @dashboardsSizeHint.
  ///
  /// In en, this message translates to:
  /// **'A phone shows every widget in one column. Where another widget is in the way, that one moves down.'**
  String get dashboardsSizeHint;

  /// No description provided for @dashboardsSizeQuarter.
  ///
  /// In en, this message translates to:
  /// **'A quarter'**
  String get dashboardsSizeQuarter;

  /// No description provided for @dashboardsSizeRows.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} row} other{{count} rows}}'**
  String dashboardsSizeRows(int count);

  /// No description provided for @dashboardsSizeSave.
  ///
  /// In en, this message translates to:
  /// **'Apply size'**
  String get dashboardsSizeSave;

  /// No description provided for @dashboardsSizeThird.
  ///
  /// In en, this message translates to:
  /// **'A third'**
  String get dashboardsSizeThird;

  /// No description provided for @dashboardsSizeThreeQuarters.
  ///
  /// In en, this message translates to:
  /// **'Three quarters'**
  String get dashboardsSizeThreeQuarters;

  /// No description provided for @dashboardsSizeTitle.
  ///
  /// In en, this message translates to:
  /// **'Size'**
  String get dashboardsSizeTitle;

  /// No description provided for @dashboardsSizeTwoThirds.
  ///
  /// In en, this message translates to:
  /// **'Two thirds'**
  String get dashboardsSizeTwoThirds;

  /// No description provided for @dashboardsSizeWidth.
  ///
  /// In en, this message translates to:
  /// **'Width on the web'**
  String get dashboardsSizeWidth;

  /// No description provided for @dashboardsUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Dashboards are not available on this server (they need OPENLOG_AUTH_MODE=postgres).'**
  String get dashboardsUnavailable;

  /// No description provided for @dashboardsUnitsAuto.
  ///
  /// In en, this message translates to:
  /// **'Automatic'**
  String get dashboardsUnitsAuto;

  /// No description provided for @dashboardsUnitsBytes.
  ///
  /// In en, this message translates to:
  /// **'Bytes'**
  String get dashboardsUnitsBytes;

  /// No description provided for @dashboardsUnitsBytesPerSec.
  ///
  /// In en, this message translates to:
  /// **'Bytes per second'**
  String get dashboardsUnitsBytesPerSec;

  /// No description provided for @dashboardsUnitsMs.
  ///
  /// In en, this message translates to:
  /// **'Milliseconds'**
  String get dashboardsUnitsMs;

  /// No description provided for @dashboardsUnitsNumber.
  ///
  /// In en, this message translates to:
  /// **'Number'**
  String get dashboardsUnitsNumber;

  /// No description provided for @dashboardsUnitsPercent.
  ///
  /// In en, this message translates to:
  /// **'Percent (0–1)'**
  String get dashboardsUnitsPercent;

  /// No description provided for @dashboardsUnitsS.
  ///
  /// In en, this message translates to:
  /// **'Seconds'**
  String get dashboardsUnitsS;

  /// No description provided for @dashboardsValidationName.
  ///
  /// In en, this message translates to:
  /// **'Enter a name (1–200 characters).'**
  String get dashboardsValidationName;

  /// No description provided for @dashboardsValidationPageName.
  ///
  /// In en, this message translates to:
  /// **'Enter a page name.'**
  String get dashboardsValidationPageName;

  /// No description provided for @dashboardsValidationVariableDuplicate.
  ///
  /// In en, this message translates to:
  /// **'Variable names must be unique.'**
  String get dashboardsValidationVariableDuplicate;

  /// No description provided for @dashboardsValidationVariableName.
  ///
  /// In en, this message translates to:
  /// **'Use letters, digits and _, not starting with a digit.'**
  String get dashboardsValidationVariableName;

  /// No description provided for @dashboardsVariablesAdd.
  ///
  /// In en, this message translates to:
  /// **'Add variable'**
  String get dashboardsVariablesAdd;

  /// No description provided for @dashboardsVariablesDefault.
  ///
  /// In en, this message translates to:
  /// **'Default (comma-separated)'**
  String get dashboardsVariablesDefault;

  /// No description provided for @dashboardsVariablesHint.
  ///
  /// In en, this message translates to:
  /// **'Use a variable in widget queries as {syntax}, for example {example}.'**
  String dashboardsVariablesHint(String syntax, String example);

  /// No description provided for @dashboardsVariablesIncludeAll.
  ///
  /// In en, this message translates to:
  /// **'Offer “All”'**
  String get dashboardsVariablesIncludeAll;

  /// No description provided for @dashboardsVariablesLabel.
  ///
  /// In en, this message translates to:
  /// **'Label'**
  String get dashboardsVariablesLabel;

  /// No description provided for @dashboardsVariablesMulti.
  ///
  /// In en, this message translates to:
  /// **'Allow several values'**
  String get dashboardsVariablesMulti;

  /// No description provided for @dashboardsVariablesName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get dashboardsVariablesName;

  /// No description provided for @dashboardsVariablesQuery.
  ///
  /// In en, this message translates to:
  /// **'Values query'**
  String get dashboardsVariablesQuery;

  /// No description provided for @dashboardsVariablesRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove {name}'**
  String dashboardsVariablesRemove(String name);

  /// No description provided for @dashboardsVariablesSelected.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} selected} other{{count} selected}}'**
  String dashboardsVariablesSelected(int count);

  /// No description provided for @dashboardsVariablesTitle.
  ///
  /// In en, this message translates to:
  /// **'Variables'**
  String get dashboardsVariablesTitle;

  /// No description provided for @dashboardsVariablesType.
  ///
  /// In en, this message translates to:
  /// **'Type'**
  String get dashboardsVariablesType;

  /// No description provided for @dashboardsVariablesTypesList.
  ///
  /// In en, this message translates to:
  /// **'List of values'**
  String get dashboardsVariablesTypesList;

  /// No description provided for @dashboardsVariablesTypesQuery.
  ///
  /// In en, this message translates to:
  /// **'Query (first FACET value)'**
  String get dashboardsVariablesTypesQuery;

  /// No description provided for @dashboardsVariablesTypesText.
  ///
  /// In en, this message translates to:
  /// **'Free text'**
  String get dashboardsVariablesTypesText;

  /// No description provided for @dashboardsVariablesValue.
  ///
  /// In en, this message translates to:
  /// **'Value'**
  String get dashboardsVariablesValue;

  /// No description provided for @dashboardsVariablesValues.
  ///
  /// In en, this message translates to:
  /// **'Values (comma-separated)'**
  String get dashboardsVariablesValues;

  /// No description provided for @dashboardsVisibilityOrg.
  ///
  /// In en, this message translates to:
  /// **'Organization'**
  String get dashboardsVisibilityOrg;

  /// No description provided for @dashboardsVisibilityPrivate.
  ///
  /// In en, this message translates to:
  /// **'Private'**
  String get dashboardsVisibilityPrivate;

  /// No description provided for @dashboardsVisualizationsArea.
  ///
  /// In en, this message translates to:
  /// **'Area'**
  String get dashboardsVisualizationsArea;

  /// No description provided for @dashboardsVisualizationsBar.
  ///
  /// In en, this message translates to:
  /// **'Bar'**
  String get dashboardsVisualizationsBar;

  /// No description provided for @dashboardsVisualizationsBillboard.
  ///
  /// In en, this message translates to:
  /// **'Billboard'**
  String get dashboardsVisualizationsBillboard;

  /// No description provided for @dashboardsVisualizationsHeatmap.
  ///
  /// In en, this message translates to:
  /// **'Heatmap'**
  String get dashboardsVisualizationsHeatmap;

  /// No description provided for @dashboardsVisualizationsLine.
  ///
  /// In en, this message translates to:
  /// **'Line'**
  String get dashboardsVisualizationsLine;

  /// No description provided for @dashboardsVisualizationsMarkdown.
  ///
  /// In en, this message translates to:
  /// **'Text (Markdown)'**
  String get dashboardsVisualizationsMarkdown;

  /// No description provided for @dashboardsVisualizationsPie.
  ///
  /// In en, this message translates to:
  /// **'Pie'**
  String get dashboardsVisualizationsPie;

  /// No description provided for @dashboardsVisualizationsTable.
  ///
  /// In en, this message translates to:
  /// **'Table'**
  String get dashboardsVisualizationsTable;

  /// No description provided for @dashboardsWidgetAddThreshold.
  ///
  /// In en, this message translates to:
  /// **'Add threshold'**
  String get dashboardsWidgetAddThreshold;

  /// No description provided for @dashboardsWidgetAddTitle.
  ///
  /// In en, this message translates to:
  /// **'Add widget'**
  String get dashboardsWidgetAddTitle;

  /// No description provided for @dashboardsWidgetDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get dashboardsWidgetDelete;

  /// No description provided for @dashboardsWidgetDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'The version history keeps the dashboard as it was.'**
  String get dashboardsWidgetDeleteBody;

  /// No description provided for @dashboardsWidgetDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete {title}?'**
  String dashboardsWidgetDeleteTitle(String title);

  /// No description provided for @dashboardsWidgetDuplicate.
  ///
  /// In en, this message translates to:
  /// **'Duplicate'**
  String get dashboardsWidgetDuplicate;

  /// No description provided for @dashboardsWidgetEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get dashboardsWidgetEdit;

  /// No description provided for @dashboardsWidgetEditTitle.
  ///
  /// In en, this message translates to:
  /// **'Edit widget'**
  String get dashboardsWidgetEditTitle;

  /// No description provided for @dashboardsWidgetLegend.
  ///
  /// In en, this message translates to:
  /// **'Show legend'**
  String get dashboardsWidgetLegend;

  /// No description provided for @dashboardsWidgetMarkdown.
  ///
  /// In en, this message translates to:
  /// **'Text (Markdown)'**
  String get dashboardsWidgetMarkdown;

  /// No description provided for @dashboardsWidgetMarkdownHint.
  ///
  /// In en, this message translates to:
  /// **'Headings (#), **bold**, *italic*, `code`, lists and http(s) links.'**
  String get dashboardsWidgetMarkdownHint;

  /// No description provided for @dashboardsWidgetMenu.
  ///
  /// In en, this message translates to:
  /// **'Actions for {title}'**
  String dashboardsWidgetMenu(String title);

  /// No description provided for @dashboardsWidgetMoveDown.
  ///
  /// In en, this message translates to:
  /// **'Move {title} down'**
  String dashboardsWidgetMoveDown(String title);

  /// No description provided for @dashboardsWidgetMoveUp.
  ///
  /// In en, this message translates to:
  /// **'Move {title} up'**
  String dashboardsWidgetMoveUp(String title);

  /// No description provided for @dashboardsWidgetPreview.
  ///
  /// In en, this message translates to:
  /// **'Preview'**
  String get dashboardsWidgetPreview;

  /// No description provided for @dashboardsWidgetQuery.
  ///
  /// In en, this message translates to:
  /// **'Query'**
  String get dashboardsWidgetQuery;

  /// No description provided for @dashboardsWidgetRemoveThreshold.
  ///
  /// In en, this message translates to:
  /// **'Remove threshold {n}'**
  String dashboardsWidgetRemoveThreshold(int n);

  /// No description provided for @dashboardsWidgetSave.
  ///
  /// In en, this message translates to:
  /// **'Save widget'**
  String get dashboardsWidgetSave;

  /// No description provided for @dashboardsWidgetStacked.
  ///
  /// In en, this message translates to:
  /// **'Stacked'**
  String get dashboardsWidgetStacked;

  /// No description provided for @dashboardsWidgetThresholdSeverity.
  ///
  /// In en, this message translates to:
  /// **'Threshold {n} severity'**
  String dashboardsWidgetThresholdSeverity(int n);

  /// No description provided for @dashboardsWidgetThresholdValue.
  ///
  /// In en, this message translates to:
  /// **'Threshold {n} value'**
  String dashboardsWidgetThresholdValue(int n);

  /// No description provided for @dashboardsWidgetThresholds.
  ///
  /// In en, this message translates to:
  /// **'Thresholds'**
  String get dashboardsWidgetThresholds;

  /// No description provided for @dashboardsWidgetThresholdsHint.
  ///
  /// In en, this message translates to:
  /// **'Values at or above a threshold are highlighted; when critical is below warning, lower values are worse.'**
  String get dashboardsWidgetThresholdsHint;

  /// No description provided for @dashboardsWidgetTitle.
  ///
  /// In en, this message translates to:
  /// **'Title'**
  String get dashboardsWidgetTitle;

  /// No description provided for @dashboardsWidgetUnit.
  ///
  /// In en, this message translates to:
  /// **'Unit'**
  String get dashboardsWidgetUnit;

  /// No description provided for @dashboardsWidgetUntitled.
  ///
  /// In en, this message translates to:
  /// **'Untitled widget'**
  String get dashboardsWidgetUntitled;

  /// No description provided for @dashboardsWidgetVisualization.
  ///
  /// In en, this message translates to:
  /// **'Visualization'**
  String get dashboardsWidgetVisualization;

  /// No description provided for @explorerOqlUnsupportedKey.
  ///
  /// In en, this message translates to:
  /// **'A filter or group-by key has no OQL equivalent (e.g. timestamps or JSON body fields)'**
  String get explorerOqlUnsupportedKey;

  /// No description provided for @explorerOqlUnsupportedRegex.
  ///
  /// In en, this message translates to:
  /// **'Regular expression filters have no OQL equivalent'**
  String get explorerOqlUnsupportedRegex;

  /// No description provided for @logsExplorerVolumeTitle.
  ///
  /// In en, this message translates to:
  /// **'Log volume'**
  String get logsExplorerVolumeTitle;

  /// No description provided for @metricsExplorerOqlUnsupportedAggregation.
  ///
  /// In en, this message translates to:
  /// **'This aggregation has no OQL equivalent for this metric type'**
  String get metricsExplorerOqlUnsupportedAggregation;

  /// No description provided for @oqlAddToDashboardAdded.
  ///
  /// In en, this message translates to:
  /// **'Added to {name}.'**
  String oqlAddToDashboardAdded(String name);

  /// No description provided for @oqlAddToDashboardButton.
  ///
  /// In en, this message translates to:
  /// **'Add to dashboard'**
  String get oqlAddToDashboardButton;

  /// No description provided for @oqlAddToDashboardDashboard.
  ///
  /// In en, this message translates to:
  /// **'Dashboard'**
  String get oqlAddToDashboardDashboard;

  /// No description provided for @oqlAddToDashboardExisting.
  ///
  /// In en, this message translates to:
  /// **'An existing dashboard'**
  String get oqlAddToDashboardExisting;

  /// No description provided for @oqlAddToDashboardNew.
  ///
  /// In en, this message translates to:
  /// **'A new dashboard'**
  String get oqlAddToDashboardNew;

  /// No description provided for @oqlAddToDashboardOpen.
  ///
  /// In en, this message translates to:
  /// **'Open dashboard'**
  String get oqlAddToDashboardOpen;

  /// No description provided for @oqlAddToDashboardPage.
  ///
  /// In en, this message translates to:
  /// **'Page'**
  String get oqlAddToDashboardPage;

  /// No description provided for @oqlAddToDashboardSubmit.
  ///
  /// In en, this message translates to:
  /// **'Add widget'**
  String get oqlAddToDashboardSubmit;

  /// No description provided for @oqlAddToDashboardTarget.
  ///
  /// In en, this message translates to:
  /// **'Add to'**
  String get oqlAddToDashboardTarget;

  /// No description provided for @oqlAddToDashboardTitle.
  ///
  /// In en, this message translates to:
  /// **'Add to dashboard'**
  String get oqlAddToDashboardTitle;

  /// No description provided for @oqlResultBucket.
  ///
  /// In en, this message translates to:
  /// **'Bucket'**
  String get oqlResultBucket;

  /// No description provided for @oqlResultDelta.
  ///
  /// In en, this message translates to:
  /// **'Change'**
  String get oqlResultDelta;

  /// No description provided for @oqlResultEmpty.
  ///
  /// In en, this message translates to:
  /// **'No data for this query in the selected range'**
  String get oqlResultEmpty;

  /// No description provided for @oqlResultEmptyValue.
  ///
  /// In en, this message translates to:
  /// **'(empty)'**
  String get oqlResultEmptyValue;

  /// No description provided for @oqlResultOther.
  ///
  /// In en, this message translates to:
  /// **'Other'**
  String get oqlResultOther;

  /// No description provided for @oqlResultPrevious.
  ///
  /// In en, this message translates to:
  /// **'previous'**
  String get oqlResultPrevious;

  /// No description provided for @oqlResultPreviousColumn.
  ///
  /// In en, this message translates to:
  /// **'{name} (previous)'**
  String oqlResultPreviousColumn(String name);

  /// No description provided for @oqlResultPreviousValue.
  ///
  /// In en, this message translates to:
  /// **'previous: {value}'**
  String oqlResultPreviousValue(String value);

  /// No description provided for @oqlResultShowAll.
  ///
  /// In en, this message translates to:
  /// **'Show all {count}'**
  String oqlResultShowAll(int count);

  /// No description provided for @oqlResultThresholdCritical.
  ///
  /// In en, this message translates to:
  /// **'Critical'**
  String get oqlResultThresholdCritical;

  /// No description provided for @oqlResultThresholdWarning.
  ///
  /// In en, this message translates to:
  /// **'Warning'**
  String get oqlResultThresholdWarning;

  /// No description provided for @tracesExplorerChartsCount.
  ///
  /// In en, this message translates to:
  /// **'Span count'**
  String get tracesExplorerChartsCount;

  /// No description provided for @tracesExplorerChartsLatency.
  ///
  /// In en, this message translates to:
  /// **'Span duration'**
  String get tracesExplorerChartsLatency;

  /// No description provided for @dashboardsFileNotSaved.
  ///
  /// In en, this message translates to:
  /// **'The file could not be saved.'**
  String get dashboardsFileNotSaved;

  /// No description provided for @dashboardSharing.
  ///
  /// In en, this message translates to:
  /// **'Dashboard sharing'**
  String get dashboardSharing;

  /// No description provided for @dashboardSharingOn.
  ///
  /// In en, this message translates to:
  /// **'Share links are allowed.'**
  String get dashboardSharingOn;

  /// No description provided for @dashboardSharingOff.
  ///
  /// In en, this message translates to:
  /// **'Share links are turned off.'**
  String get dashboardSharingOff;

  /// No description provided for @dashboardReportDomains.
  ///
  /// In en, this message translates to:
  /// **'Report domains'**
  String get dashboardReportDomains;

  /// No description provided for @rumFacetDevice.
  ///
  /// In en, this message translates to:
  /// **'Device'**
  String get rumFacetDevice;

  /// No description provided for @rumFacetBrowser.
  ///
  /// In en, this message translates to:
  /// **'Browser'**
  String get rumFacetBrowser;

  /// No description provided for @rumFacetAllDevices.
  ///
  /// In en, this message translates to:
  /// **'All devices'**
  String get rumFacetAllDevices;

  /// No description provided for @rumFacetAllBrowsers.
  ///
  /// In en, this message translates to:
  /// **'All browsers'**
  String get rumFacetAllBrowsers;

  /// No description provided for @rumDeviceDesktop.
  ///
  /// In en, this message translates to:
  /// **'Desktop'**
  String get rumDeviceDesktop;

  /// No description provided for @rumDeviceMobile.
  ///
  /// In en, this message translates to:
  /// **'Phone'**
  String get rumDeviceMobile;

  /// No description provided for @rumDeviceTablet.
  ///
  /// In en, this message translates to:
  /// **'Tablet'**
  String get rumDeviceTablet;

  /// No description provided for @rumVitalsNoBrowser.
  ///
  /// In en, this message translates to:
  /// **'Vitals cannot be split by browser: this summary is kept by route and device. The numbers below cover every browser of the selected device.'**
  String get rumVitalsNoBrowser;

  /// No description provided for @rumUserSessions.
  ///
  /// In en, this message translates to:
  /// **'Sessions of this user'**
  String get rumUserSessions;

  /// No description provided for @rumUserFiltered.
  ///
  /// In en, this message translates to:
  /// **'Sessions of {id}'**
  String rumUserFiltered(String id);

  /// No description provided for @rumUserNone.
  ///
  /// In en, this message translates to:
  /// **'No session of this identity in this range.'**
  String get rumUserNone;

  /// No description provided for @rumUserClear.
  ///
  /// In en, this message translates to:
  /// **'All sessions'**
  String get rumUserClear;

  /// No description provided for @listSortAscending.
  ///
  /// In en, this message translates to:
  /// **'Sorted ascending'**
  String get listSortAscending;

  /// No description provided for @listSortDescending.
  ///
  /// In en, this message translates to:
  /// **'Sorted descending'**
  String get listSortDescending;

  /// No description provided for @listLoadMore.
  ///
  /// In en, this message translates to:
  /// **'Load more'**
  String get listLoadMore;

  /// No description provided for @listLoadMoreRetry.
  ///
  /// In en, this message translates to:
  /// **'Could not load, try again'**
  String get listLoadMoreRetry;

  /// No description provided for @rumPageSortTtfb.
  ///
  /// In en, this message translates to:
  /// **'Time to first byte'**
  String get rumPageSortTtfb;

  /// No description provided for @rumPageSortRoute.
  ///
  /// In en, this message translates to:
  /// **'Route'**
  String get rumPageSortRoute;

  /// No description provided for @hostTabChanges.
  ///
  /// In en, this message translates to:
  /// **'Changes'**
  String get hostTabChanges;

  /// No description provided for @ruleTypeInventoryChange.
  ///
  /// In en, this message translates to:
  /// **'Inventory change'**
  String get ruleTypeInventoryChange;

  /// No description provided for @invContainer.
  ///
  /// In en, this message translates to:
  /// **'Containers'**
  String get invContainer;

  /// No description provided for @infraSortPriority.
  ///
  /// In en, this message translates to:
  /// **'Priority'**
  String get infraSortPriority;

  /// No description provided for @infraSortEpss.
  ///
  /// In en, this message translates to:
  /// **'EPSS'**
  String get infraSortEpss;

  /// No description provided for @infraSortTime.
  ///
  /// In en, this message translates to:
  /// **'Time'**
  String get infraSortTime;

  /// No description provided for @infraSortCategory.
  ///
  /// In en, this message translates to:
  /// **'Category'**
  String get infraSortCategory;

  /// No description provided for @infraSortItem.
  ///
  /// In en, this message translates to:
  /// **'Item'**
  String get infraSortItem;

  /// No description provided for @changesHint.
  ///
  /// In en, this message translates to:
  /// **'Differences between consecutive inventory snapshots, kept for 90 days. What only runs is left out, and a package upgrade is one row.'**
  String get changesHint;

  /// No description provided for @changesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No changes in this range.'**
  String get changesEmpty;

  /// No description provided for @changesEmptyHint.
  ///
  /// In en, this message translates to:
  /// **'The first snapshot of a host is where its history starts, so a new host shows nothing until something changes.'**
  String get changesEmptyHint;

  /// No description provided for @changeAdded.
  ///
  /// In en, this message translates to:
  /// **'Added'**
  String get changeAdded;

  /// No description provided for @changeRemoved.
  ///
  /// In en, this message translates to:
  /// **'Removed'**
  String get changeRemoved;

  /// No description provided for @changeChanged.
  ///
  /// In en, this message translates to:
  /// **'Changed'**
  String get changeChanged;

  /// No description provided for @changeDeployment.
  ///
  /// In en, this message translates to:
  /// **'Deployment'**
  String get changeDeployment;

  /// No description provided for @changesSearch.
  ///
  /// In en, this message translates to:
  /// **'Item contains'**
  String get changesSearch;

  /// No description provided for @changesAnyCategory.
  ///
  /// In en, this message translates to:
  /// **'Any category'**
  String get changesAnyCategory;

  /// No description provided for @changesAnyKind.
  ///
  /// In en, this message translates to:
  /// **'Any change'**
  String get changesAnyKind;

  /// No description provided for @changesHidePackages.
  ///
  /// In en, this message translates to:
  /// **'Hide package changes'**
  String get changesHidePackages;

  /// No description provided for @changesLastDays.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{Last day} other{Last {count} days}}'**
  String changesLastDays(int count);

  /// No description provided for @changeByPackage.
  ///
  /// In en, this message translates to:
  /// **'Explained by the package {name}'**
  String changeByPackage(String name);

  /// No description provided for @changeRelated.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 more part of this upgrade} other{{count} more parts of this upgrade}}'**
  String changeRelated(int count);

  /// No description provided for @vulnPriorityHint.
  ///
  /// In en, this message translates to:
  /// **'What to fix first is on top: exploited in the wild (CISA KEV), then running on the host, then listening beyond the host itself, then severity. EPSS, the probability of exploitation within 30 days, decides between equals. “Unknown” is not “no”: it ranks between the two.'**
  String get vulnPriorityHint;

  /// No description provided for @vulnExploitedYes.
  ///
  /// In en, this message translates to:
  /// **'Exploited'**
  String get vulnExploitedYes;

  /// No description provided for @vulnExploitedNo.
  ///
  /// In en, this message translates to:
  /// **'Not known exploited'**
  String get vulnExploitedNo;

  /// No description provided for @vulnExploitedUnknown.
  ///
  /// In en, this message translates to:
  /// **'Exploited: unknown'**
  String get vulnExploitedUnknown;

  /// No description provided for @vulnRansomware.
  ///
  /// In en, this message translates to:
  /// **'Used by ransomware'**
  String get vulnRansomware;

  /// No description provided for @vulnRunningYes.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get vulnRunningYes;

  /// No description provided for @vulnRunningNo.
  ///
  /// In en, this message translates to:
  /// **'Not running'**
  String get vulnRunningNo;

  /// No description provided for @vulnRunningUnknown.
  ///
  /// In en, this message translates to:
  /// **'Running: unknown'**
  String get vulnRunningUnknown;

  /// No description provided for @vulnExposedYes.
  ///
  /// In en, this message translates to:
  /// **'Open to the network'**
  String get vulnExposedYes;

  /// No description provided for @vulnExposedNo.
  ///
  /// In en, this message translates to:
  /// **'No network port'**
  String get vulnExposedNo;

  /// No description provided for @vulnExposedUnknown.
  ///
  /// In en, this message translates to:
  /// **'Network port: unknown'**
  String get vulnExposedUnknown;

  /// No description provided for @vulnFeedKev.
  ///
  /// In en, this message translates to:
  /// **'Exploited (KEV)'**
  String get vulnFeedKev;

  /// No description provided for @vulnFeedEpss.
  ///
  /// In en, this message translates to:
  /// **'EPSS'**
  String get vulnFeedEpss;

  /// No description provided for @vulnFeedSynced.
  ///
  /// In en, this message translates to:
  /// **'{name}: {count} entries, synced {when}'**
  String vulnFeedSynced(String name, int count, String when);

  /// No description provided for @vulnFeedNever.
  ///
  /// In en, this message translates to:
  /// **'{name}: never synced, so its answers are unknown'**
  String vulnFeedNever(String name);

  /// No description provided for @vulnFeedFailed.
  ///
  /// In en, this message translates to:
  /// **'last attempt failed: {error}'**
  String vulnFeedFailed(String error);

  /// No description provided for @navSecurity.
  ///
  /// In en, this message translates to:
  /// **'Security'**
  String get navSecurity;

  /// No description provided for @securityGroupFindings.
  ///
  /// In en, this message translates to:
  /// **'Findings'**
  String get securityGroupFindings;

  /// No description provided for @securityGroupOverview.
  ///
  /// In en, this message translates to:
  /// **'Overview'**
  String get securityGroupOverview;

  /// No description provided for @securityGroupWatching.
  ///
  /// In en, this message translates to:
  /// **'Monitoring'**
  String get securityGroupWatching;

  /// No description provided for @securityGroupRules.
  ///
  /// In en, this message translates to:
  /// **'Rules'**
  String get securityGroupRules;

  /// No description provided for @securityTabFindings.
  ///
  /// In en, this message translates to:
  /// **'Findings'**
  String get securityTabFindings;

  /// No description provided for @securityTabExceptions.
  ///
  /// In en, this message translates to:
  /// **'Accepted risks'**
  String get securityTabExceptions;

  /// No description provided for @securityTabRules.
  ///
  /// In en, this message translates to:
  /// **'Rules'**
  String get securityTabRules;

  /// No description provided for @securityTabScans.
  ///
  /// In en, this message translates to:
  /// **'Scans'**
  String get securityTabScans;

  /// No description provided for @securityTabBlocks.
  ///
  /// In en, this message translates to:
  /// **'Blocked addresses'**
  String get securityTabBlocks;

  /// No description provided for @securityBlocksHint.
  ///
  /// In en, this message translates to:
  /// **'Addresses blocked at your firewall. Blocking one and renewing a block ask for your password.'**
  String get securityBlocksHint;

  /// No description provided for @securityBlocksActive.
  ///
  /// In en, this message translates to:
  /// **'Active'**
  String get securityBlocksActive;

  /// No description provided for @securityBlocksEnded.
  ///
  /// In en, this message translates to:
  /// **'Past'**
  String get securityBlocksEnded;

  /// No description provided for @securityBlocksEmpty.
  ///
  /// In en, this message translates to:
  /// **'No address is blocked.'**
  String get securityBlocksEmpty;

  /// No description provided for @securityBlocksEmptyEnded.
  ///
  /// In en, this message translates to:
  /// **'No block has ended yet.'**
  String get securityBlocksEmptyEnded;

  /// No description provided for @securityBlockBy.
  ///
  /// In en, this message translates to:
  /// **'Blocked by {email}'**
  String securityBlockBy(String email);

  /// No description provided for @securityBlockUntil.
  ///
  /// In en, this message translates to:
  /// **'Until {when}'**
  String securityBlockUntil(String when);

  /// No description provided for @securityBlockEndedOn.
  ///
  /// In en, this message translates to:
  /// **'Ended {when}'**
  String securityBlockEndedOn(String when);

  /// No description provided for @securityUnblock.
  ///
  /// In en, this message translates to:
  /// **'Unblock'**
  String get securityUnblock;

  /// No description provided for @securityUnblockTitle.
  ///
  /// In en, this message translates to:
  /// **'Unblock {address}?'**
  String securityUnblockTitle(String address);

  /// No description provided for @securityUnblockBody.
  ///
  /// In en, this message translates to:
  /// **'The firewall lets the address through again.'**
  String get securityUnblockBody;

  /// No description provided for @securityBlockExpired.
  ///
  /// In en, this message translates to:
  /// **'Time was over'**
  String get securityBlockExpired;

  /// No description provided for @securityBlockUnblocked.
  ///
  /// In en, this message translates to:
  /// **'Unblocked'**
  String get securityBlockUnblocked;

  /// No description provided for @securityBlockRenewed.
  ///
  /// In en, this message translates to:
  /// **'Renewed'**
  String get securityBlockRenewed;

  /// No description provided for @securityBlockProtected.
  ///
  /// In en, this message translates to:
  /// **'Now protected'**
  String get securityBlockProtected;

  /// No description provided for @securityBlockPending.
  ///
  /// In en, this message translates to:
  /// **'Being blocked'**
  String get securityBlockPending;

  /// No description provided for @securityBlockApplied.
  ///
  /// In en, this message translates to:
  /// **'Blocked'**
  String get securityBlockApplied;

  /// No description provided for @securityBlockForeign.
  ///
  /// In en, this message translates to:
  /// **'Blocked by hand there'**
  String get securityBlockForeign;

  /// No description provided for @securityBlockGone.
  ///
  /// In en, this message translates to:
  /// **'Removed at the firewall'**
  String get securityBlockGone;

  /// No description provided for @securityBlockRemoving.
  ///
  /// In en, this message translates to:
  /// **'Being unblocked'**
  String get securityBlockRemoving;

  /// No description provided for @securityBlockRemoved.
  ///
  /// In en, this message translates to:
  /// **'Unblocked'**
  String get securityBlockRemoved;

  /// No description provided for @securityBlockAbandoned.
  ///
  /// In en, this message translates to:
  /// **'Left behind'**
  String get securityBlockAbandoned;

  /// No description provided for @securityBlockFeedPending.
  ///
  /// In en, this message translates to:
  /// **'Waits for the next fetch'**
  String get securityBlockFeedPending;

  /// No description provided for @securityBlockFeedApplied.
  ///
  /// In en, this message translates to:
  /// **'Fetched'**
  String get securityBlockFeedApplied;

  /// No description provided for @securityBlockFeedRemoving.
  ///
  /// In en, this message translates to:
  /// **'Until the next fetch'**
  String get securityBlockFeedRemoving;

  /// No description provided for @securityHistoryBlocked.
  ///
  /// In en, this message translates to:
  /// **'Address blocked'**
  String get securityHistoryBlocked;

  /// No description provided for @securityHistoryUnblocked.
  ///
  /// In en, this message translates to:
  /// **'Address unblocked'**
  String get securityHistoryUnblocked;

  /// No description provided for @securityHistoryBlockExpired.
  ///
  /// In en, this message translates to:
  /// **'Block expired'**
  String get securityHistoryBlockExpired;

  /// No description provided for @securityTabCompliance.
  ///
  /// In en, this message translates to:
  /// **'Compliance'**
  String get securityTabCompliance;

  /// No description provided for @securityComplianceHint.
  ///
  /// In en, this message translates to:
  /// **'What openlog watches of each control, and what it found. This is no assessment and no certification: a control also asks for processes and evidence that openlog cannot see.'**
  String get securityComplianceHint;

  /// No description provided for @securityComplianceListed.
  ///
  /// In en, this message translates to:
  /// **'{listed} of {total} controls have a check in openlog. All others are not monitored.'**
  String securityComplianceListed(int listed, int total);

  /// No description provided for @securityComplianceUnmapped.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 open finding belongs to none of these controls.} other{{count} open findings belong to none of these controls.}}'**
  String securityComplianceUnmapped(int count);

  /// No description provided for @securityComplianceCovered.
  ///
  /// In en, this message translates to:
  /// **'Watched, nothing open'**
  String get securityComplianceCovered;

  /// No description provided for @securityComplianceOpen.
  ///
  /// In en, this message translates to:
  /// **'{count} open'**
  String securityComplianceOpen(int count);

  /// No description provided for @securityComplianceAccepted.
  ///
  /// In en, this message translates to:
  /// **'{count} accepted'**
  String securityComplianceAccepted(int count);

  /// No description provided for @securityComplianceNotMonitored.
  ///
  /// In en, this message translates to:
  /// **'Not monitored'**
  String get securityComplianceNotMonitored;

  /// No description provided for @securityComplianceWatching.
  ///
  /// In en, this message translates to:
  /// **'Watching'**
  String get securityComplianceWatching;

  /// No description provided for @securityComplianceDisabled.
  ///
  /// In en, this message translates to:
  /// **'Switched off'**
  String get securityComplianceDisabled;

  /// No description provided for @securityComplianceNoData.
  ///
  /// In en, this message translates to:
  /// **'No data arrives'**
  String get securityComplianceNoData;

  /// No description provided for @securityComplianceFailing.
  ///
  /// In en, this message translates to:
  /// **'Does not run'**
  String get securityComplianceFailing;

  /// No description provided for @securityComplianceOutdated.
  ///
  /// In en, this message translates to:
  /// **'Last result is too old'**
  String get securityComplianceOutdated;

  /// No description provided for @securitySearch.
  ///
  /// In en, this message translates to:
  /// **'Title, item, rule or subject'**
  String get securitySearch;

  /// No description provided for @securityEmpty.
  ///
  /// In en, this message translates to:
  /// **'No finding matches these filters.'**
  String get securityEmpty;

  /// No description provided for @securityNotLoaded.
  ///
  /// In en, this message translates to:
  /// **'This could not be loaded.'**
  String get securityNotLoaded;

  /// No description provided for @securityConflict.
  ///
  /// In en, this message translates to:
  /// **'This changed in the meantime. Refresh to see how it is now.'**
  String get securityConflict;

  /// No description provided for @securityNotChanged.
  ///
  /// In en, this message translates to:
  /// **'Nothing was changed: the finding is no longer in a status that allows this. Refresh to see how it is now.'**
  String get securityNotChanged;

  /// No description provided for @securityExpiryLimit.
  ///
  /// In en, this message translates to:
  /// **'The end must be in the future and at most {days} days away.'**
  String securityExpiryLimit(int days);

  /// No description provided for @securityFilters.
  ///
  /// In en, this message translates to:
  /// **'Filters'**
  String get securityFilters;

  /// No description provided for @securityFiltersApply.
  ///
  /// In en, this message translates to:
  /// **'Apply'**
  String get securityFiltersApply;

  /// No description provided for @securityFiltersReset.
  ///
  /// In en, this message translates to:
  /// **'Reset'**
  String get securityFiltersReset;

  /// No description provided for @securityFilterStatus.
  ///
  /// In en, this message translates to:
  /// **'Status'**
  String get securityFilterStatus;

  /// No description provided for @securityFilterSource.
  ///
  /// In en, this message translates to:
  /// **'Source'**
  String get securityFilterSource;

  /// No description provided for @securityFilterKind.
  ///
  /// In en, this message translates to:
  /// **'Kind'**
  String get securityFilterKind;

  /// No description provided for @securityFilterOverdue.
  ///
  /// In en, this message translates to:
  /// **'Only past their fix target'**
  String get securityFilterOverdue;

  /// No description provided for @securityAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get securityAll;

  /// No description provided for @securityAllStatuses.
  ///
  /// In en, this message translates to:
  /// **'All statuses'**
  String get securityAllStatuses;

  /// No description provided for @securityStatusOpen.
  ///
  /// In en, this message translates to:
  /// **'Open'**
  String get securityStatusOpen;

  /// No description provided for @securityStatusAcknowledged.
  ///
  /// In en, this message translates to:
  /// **'Acknowledged'**
  String get securityStatusAcknowledged;

  /// No description provided for @securityStatusAccepted.
  ///
  /// In en, this message translates to:
  /// **'Risk accepted'**
  String get securityStatusAccepted;

  /// No description provided for @securityStatusResolved.
  ///
  /// In en, this message translates to:
  /// **'Resolved'**
  String get securityStatusResolved;

  /// No description provided for @securityKindEvent.
  ///
  /// In en, this message translates to:
  /// **'Event'**
  String get securityKindEvent;

  /// No description provided for @securityKindState.
  ///
  /// In en, this message translates to:
  /// **'State'**
  String get securityKindState;

  /// No description provided for @securitySourceRules.
  ///
  /// In en, this message translates to:
  /// **'Log rules'**
  String get securitySourceRules;

  /// No description provided for @securitySourceOpenlog.
  ///
  /// In en, this message translates to:
  /// **'Scan health'**
  String get securitySourceOpenlog;

  /// No description provided for @securitySeverityInfo.
  ///
  /// In en, this message translates to:
  /// **'Info'**
  String get securitySeverityInfo;

  /// No description provided for @securityOverdue.
  ///
  /// In en, this message translates to:
  /// **'Overdue'**
  String get securityOverdue;

  /// No description provided for @securityOverdueCount.
  ///
  /// In en, this message translates to:
  /// **'Overdue: {count}'**
  String securityOverdueCount(int count);

  /// No description provided for @securityMatching.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} finding matches} other{{count} findings match}}'**
  String securityMatching(int count);

  /// No description provided for @securitySortSeverity.
  ///
  /// In en, this message translates to:
  /// **'Severity'**
  String get securitySortSeverity;

  /// No description provided for @securitySortLastSeen.
  ///
  /// In en, this message translates to:
  /// **'Last seen'**
  String get securitySortLastSeen;

  /// No description provided for @securitySortFirstSeen.
  ///
  /// In en, this message translates to:
  /// **'First seen'**
  String get securitySortFirstSeen;

  /// No description provided for @securitySortDue.
  ///
  /// In en, this message translates to:
  /// **'Fix target'**
  String get securitySortDue;

  /// No description provided for @securitySortTitle.
  ///
  /// In en, this message translates to:
  /// **'Title'**
  String get securitySortTitle;

  /// No description provided for @securitySortSubject.
  ///
  /// In en, this message translates to:
  /// **'Subject'**
  String get securitySortSubject;

  /// No description provided for @securitySelected.
  ///
  /// In en, this message translates to:
  /// **'{count} selected'**
  String securitySelected(int count);

  /// No description provided for @securitySelect.
  ///
  /// In en, this message translates to:
  /// **'Select finding'**
  String get securitySelect;

  /// No description provided for @securitySelectLimit.
  ///
  /// In en, this message translates to:
  /// **'At most {count} findings can be changed at once.'**
  String securitySelectLimit(int count);

  /// No description provided for @securityClearSelection.
  ///
  /// In en, this message translates to:
  /// **'Clear selection'**
  String get securityClearSelection;

  /// No description provided for @securityAcknowledge.
  ///
  /// In en, this message translates to:
  /// **'Acknowledge'**
  String get securityAcknowledge;

  /// No description provided for @securityResolve.
  ///
  /// In en, this message translates to:
  /// **'Resolve'**
  String get securityResolve;

  /// No description provided for @securityReopen.
  ///
  /// In en, this message translates to:
  /// **'Reopen'**
  String get securityReopen;

  /// No description provided for @securityBulkResolveTitle.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{Resolve {count} finding?} other{Resolve {count} findings?}}'**
  String securityBulkResolveTitle(int count);

  /// No description provided for @securityBulkResolveBody.
  ///
  /// In en, this message translates to:
  /// **'They leave the open list. A finding that is seen again opens again.'**
  String get securityBulkResolveBody;

  /// No description provided for @securityBulkDone.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} finding changed.} other{{count} findings changed.}}'**
  String securityBulkDone(int count);

  /// No description provided for @securityBulkSkipped.
  ///
  /// In en, this message translates to:
  /// **'{changed} changed, {skipped} skipped: their status does not allow this change or they no longer exist.'**
  String securityBulkSkipped(int changed, int skipped);

  /// No description provided for @securityStale.
  ///
  /// In en, this message translates to:
  /// **'Your change is saved. The history and the fix target below are from before it.'**
  String get securityStale;

  /// No description provided for @securityAuditNote.
  ///
  /// In en, this message translates to:
  /// **'Opening a finding is recorded in the audit log, so this page does not refresh by itself.'**
  String get securityAuditNote;

  /// No description provided for @securityAssign.
  ///
  /// In en, this message translates to:
  /// **'Assign'**
  String get securityAssign;

  /// No description provided for @securityAssignTitle.
  ///
  /// In en, this message translates to:
  /// **'Assign to'**
  String get securityAssignTitle;

  /// No description provided for @securityUnassign.
  ///
  /// In en, this message translates to:
  /// **'Nobody'**
  String get securityUnassign;

  /// No description provided for @securityAddNote.
  ///
  /// In en, this message translates to:
  /// **'Add note'**
  String get securityAddNote;

  /// No description provided for @securityNote.
  ///
  /// In en, this message translates to:
  /// **'Note'**
  String get securityNote;

  /// No description provided for @securitySave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get securitySave;

  /// No description provided for @securityAccept.
  ///
  /// In en, this message translates to:
  /// **'Accept the risk'**
  String get securityAccept;

  /// No description provided for @securityAcceptHint.
  ///
  /// In en, this message translates to:
  /// **'The finding stays out of the open list until the end date, then it is open again. There are no permanent exceptions.'**
  String get securityAcceptHint;

  /// No description provided for @securityReason.
  ///
  /// In en, this message translates to:
  /// **'Reason'**
  String get securityReason;

  /// No description provided for @securityOwner.
  ///
  /// In en, this message translates to:
  /// **'Owner of the risk'**
  String get securityOwner;

  /// No description provided for @securityExpiry.
  ///
  /// In en, this message translates to:
  /// **'Accepted for'**
  String get securityExpiry;

  /// No description provided for @securityDays.
  ///
  /// In en, this message translates to:
  /// **'{count} days'**
  String securityDays(int count);

  /// No description provided for @securityPickDate.
  ///
  /// In en, this message translates to:
  /// **'Pick a date'**
  String get securityPickDate;

  /// No description provided for @securityExpiresOn.
  ///
  /// In en, this message translates to:
  /// **'Ends {when}'**
  String securityExpiresOn(String when);

  /// No description provided for @securityEndedOn.
  ///
  /// In en, this message translates to:
  /// **'Ended {when}'**
  String securityEndedOn(String when);

  /// No description provided for @securityEndExpired.
  ///
  /// In en, this message translates to:
  /// **'Expired'**
  String get securityEndExpired;

  /// No description provided for @securityEndRevoked.
  ///
  /// In en, this message translates to:
  /// **'Revoked'**
  String get securityEndRevoked;

  /// No description provided for @securityEndReplaced.
  ///
  /// In en, this message translates to:
  /// **'Replaced by a newer one'**
  String get securityEndReplaced;

  /// No description provided for @securityOwnerIs.
  ///
  /// In en, this message translates to:
  /// **'Owner: {email}'**
  String securityOwnerIs(String email);

  /// No description provided for @securityOwnerGone.
  ///
  /// In en, this message translates to:
  /// **'account deleted'**
  String get securityOwnerGone;

  /// No description provided for @securityRevoke.
  ///
  /// In en, this message translates to:
  /// **'Revoke'**
  String get securityRevoke;

  /// No description provided for @securityRevokeTitle.
  ///
  /// In en, this message translates to:
  /// **'Revoke this exception?'**
  String get securityRevokeTitle;

  /// No description provided for @securityRevokeBody.
  ///
  /// In en, this message translates to:
  /// **'The finding is open again right away.'**
  String get securityRevokeBody;

  /// No description provided for @securityExceptionsActive.
  ///
  /// In en, this message translates to:
  /// **'Active'**
  String get securityExceptionsActive;

  /// No description provided for @securityExceptionsEnded.
  ///
  /// In en, this message translates to:
  /// **'Ended'**
  String get securityExceptionsEnded;

  /// No description provided for @securityExceptionsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No exception here.'**
  String get securityExceptionsEmpty;

  /// No description provided for @securityOpenFinding.
  ///
  /// In en, this message translates to:
  /// **'Open finding'**
  String get securityOpenFinding;

  /// No description provided for @securityFinding.
  ///
  /// In en, this message translates to:
  /// **'Finding'**
  String get securityFinding;

  /// No description provided for @securityOpenHost.
  ///
  /// In en, this message translates to:
  /// **'Open host'**
  String get securityOpenHost;

  /// No description provided for @securitySubject.
  ///
  /// In en, this message translates to:
  /// **'Subject'**
  String get securitySubject;

  /// No description provided for @securityItem.
  ///
  /// In en, this message translates to:
  /// **'Item'**
  String get securityItem;

  /// No description provided for @securityRule.
  ///
  /// In en, this message translates to:
  /// **'Rule'**
  String get securityRule;

  /// No description provided for @securityScope.
  ///
  /// In en, this message translates to:
  /// **'Scope'**
  String get securityScope;

  /// No description provided for @securityAssignee.
  ///
  /// In en, this message translates to:
  /// **'Assignee'**
  String get securityAssignee;

  /// No description provided for @securityNobody.
  ///
  /// In en, this message translates to:
  /// **'nobody'**
  String get securityNobody;

  /// No description provided for @securityOccurrences.
  ///
  /// In en, this message translates to:
  /// **'Seen'**
  String get securityOccurrences;

  /// No description provided for @securityReopened.
  ///
  /// In en, this message translates to:
  /// **'Reopened'**
  String get securityReopened;

  /// No description provided for @securityHostIdentity.
  ///
  /// In en, this message translates to:
  /// **'Host identity'**
  String get securityHostIdentity;

  /// No description provided for @securityHostVerified.
  ///
  /// In en, this message translates to:
  /// **'verified'**
  String get securityHostVerified;

  /// No description provided for @securityHostNotVerified.
  ///
  /// In en, this message translates to:
  /// **'not verified'**
  String get securityHostNotVerified;

  /// No description provided for @securityHostNotChecked.
  ///
  /// In en, this message translates to:
  /// **'not checked'**
  String get securityHostNotChecked;

  /// No description provided for @securityNoTarget.
  ///
  /// In en, this message translates to:
  /// **'none'**
  String get securityNoTarget;

  /// No description provided for @securityAcknowledgedBy.
  ///
  /// In en, this message translates to:
  /// **'Acknowledged by'**
  String get securityAcknowledgedBy;

  /// No description provided for @securityResolvedBy.
  ///
  /// In en, this message translates to:
  /// **'Resolved'**
  String get securityResolvedBy;

  /// No description provided for @securityResolvedFixed.
  ///
  /// In en, this message translates to:
  /// **'a complete scan no longer saw it'**
  String get securityResolvedFixed;

  /// No description provided for @securityDescription.
  ///
  /// In en, this message translates to:
  /// **'Description'**
  String get securityDescription;

  /// No description provided for @securityRemediation.
  ///
  /// In en, this message translates to:
  /// **'Remediation'**
  String get securityRemediation;

  /// No description provided for @securityReferences.
  ///
  /// In en, this message translates to:
  /// **'References'**
  String get securityReferences;

  /// No description provided for @securityEvidence.
  ///
  /// In en, this message translates to:
  /// **'Evidence'**
  String get securityEvidence;

  /// No description provided for @securityHistory.
  ///
  /// In en, this message translates to:
  /// **'History'**
  String get securityHistory;

  /// No description provided for @securityLinkFailed.
  ///
  /// In en, this message translates to:
  /// **'The link could not be opened.'**
  String get securityLinkFailed;

  /// No description provided for @securityByOpenlog.
  ///
  /// In en, this message translates to:
  /// **'openlog'**
  String get securityByOpenlog;

  /// No description provided for @securityHistoryOpened.
  ///
  /// In en, this message translates to:
  /// **'Opened'**
  String get securityHistoryOpened;

  /// No description provided for @securityHistoryReopened.
  ///
  /// In en, this message translates to:
  /// **'Reopened'**
  String get securityHistoryReopened;

  /// No description provided for @securityHistoryExpired.
  ///
  /// In en, this message translates to:
  /// **'Exception expired'**
  String get securityHistoryExpired;

  /// No description provided for @securityHistoryRevoked.
  ///
  /// In en, this message translates to:
  /// **'Exception revoked'**
  String get securityHistoryRevoked;

  /// No description provided for @securityHistoryAssigned.
  ///
  /// In en, this message translates to:
  /// **'Assignment changed'**
  String get securityHistoryAssigned;

  /// No description provided for @securityHistoryNotified.
  ///
  /// In en, this message translates to:
  /// **'Notification sent'**
  String get securityHistoryNotified;

  /// No description provided for @reviewTitle.
  ///
  /// In en, this message translates to:
  /// **'Review with AI'**
  String get reviewTitle;

  /// No description provided for @reviewHint.
  ///
  /// In en, this message translates to:
  /// **'An AI looks at what openlog knows around this finding and gives an opinion. It can only read, and it never changes the finding.'**
  String get reviewHint;

  /// No description provided for @reviewOff.
  ///
  /// In en, this message translates to:
  /// **'Reviews with AI are switched off. An admin can switch them on in Security > Settings.'**
  String get reviewOff;

  /// No description provided for @reviewAsk.
  ///
  /// In en, this message translates to:
  /// **'Review with AI'**
  String get reviewAsk;

  /// No description provided for @reviewAgain.
  ///
  /// In en, this message translates to:
  /// **'Review again'**
  String get reviewAgain;

  /// No description provided for @reviewQueued.
  ///
  /// In en, this message translates to:
  /// **'Waiting to start…'**
  String get reviewQueued;

  /// No description provided for @reviewFailed.
  ///
  /// In en, this message translates to:
  /// **'The review failed.'**
  String get reviewFailed;

  /// No description provided for @reviewReasons.
  ///
  /// In en, this message translates to:
  /// **'Why'**
  String get reviewReasons;

  /// No description provided for @reviewUnsupported.
  ///
  /// In en, this message translates to:
  /// **'no check behind this'**
  String get reviewUnsupported;

  /// No description provided for @reviewTodo.
  ///
  /// In en, this message translates to:
  /// **'To do'**
  String get reviewTodo;

  /// No description provided for @reviewSuggested.
  ///
  /// In en, this message translates to:
  /// **'Suggested note for later reviews'**
  String get reviewSuggested;

  /// No description provided for @reviewAddNote.
  ///
  /// In en, this message translates to:
  /// **'Add this note'**
  String get reviewAddNote;

  /// No description provided for @reviewKnown.
  ///
  /// In en, this message translates to:
  /// **'Known facts that a review is given'**
  String get reviewKnown;

  /// No description provided for @reviewByItself.
  ///
  /// In en, this message translates to:
  /// **'Started by itself'**
  String get reviewByItself;

  /// No description provided for @reviewSomebody.
  ///
  /// In en, this message translates to:
  /// **'an API key or a deleted account'**
  String get reviewSomebody;

  /// No description provided for @reviewShowSent.
  ///
  /// In en, this message translates to:
  /// **'Show what was sent'**
  String get reviewShowSent;

  /// No description provided for @reviewSentGone.
  ///
  /// In en, this message translates to:
  /// **'What was sent is kept for 90 days.'**
  String get reviewSentGone;

  /// No description provided for @reviewAutomaticHint.
  ///
  /// In en, this message translates to:
  /// **'The verdict follows the finding as one message to the channels that got it, except PagerDuty and Opsgenie.'**
  String get reviewAutomaticHint;

  /// No description provided for @reviewVerdictAttack.
  ///
  /// In en, this message translates to:
  /// **'Attack'**
  String get reviewVerdictAttack;

  /// No description provided for @reviewVerdictSuspicious.
  ///
  /// In en, this message translates to:
  /// **'Suspicious'**
  String get reviewVerdictSuspicious;

  /// No description provided for @reviewVerdictLikelyAuthorized.
  ///
  /// In en, this message translates to:
  /// **'Likely authorized'**
  String get reviewVerdictLikelyAuthorized;

  /// No description provided for @reviewVerdictFalsePositive.
  ///
  /// In en, this message translates to:
  /// **'False positive'**
  String get reviewVerdictFalsePositive;

  /// No description provided for @reviewVerdictUnclear.
  ///
  /// In en, this message translates to:
  /// **'Unclear'**
  String get reviewVerdictUnclear;

  /// No description provided for @reviewWarningUnsupportedReasons.
  ///
  /// In en, this message translates to:
  /// **'Some reasons name no check that was made. The confidence is lower for it.'**
  String get reviewWarningUnsupportedReasons;

  /// No description provided for @reviewWarningHarmlessUnsupported.
  ///
  /// In en, this message translates to:
  /// **'The AI called this harmless without looking it up, so the verdict is unclear.'**
  String get reviewWarningHarmlessUnsupported;

  /// No description provided for @reviewWarningInstructionsInData.
  ///
  /// In en, this message translates to:
  /// **'The data holds text that tries to instruct a reviewer. That can be part of an attack.'**
  String get reviewWarningInstructionsInData;

  /// No description provided for @reviewWarningMissingData.
  ///
  /// In en, this message translates to:
  /// **'Some data could not be read, so the picture may be incomplete.'**
  String get reviewWarningMissingData;

  /// No description provided for @reviewWarningLimitReached.
  ///
  /// In en, this message translates to:
  /// **'The AI wanted to check more than one review may.'**
  String get reviewWarningLimitReached;

  /// No description provided for @reviewErrorSwitchedOff.
  ///
  /// In en, this message translates to:
  /// **'Reviews were switched off.'**
  String get reviewErrorSwitchedOff;

  /// No description provided for @reviewErrorKeyUnreadable.
  ///
  /// In en, this message translates to:
  /// **'The stored API key cannot be read. Enter it again in Security > Settings.'**
  String get reviewErrorKeyUnreadable;

  /// No description provided for @reviewErrorInterrupted.
  ///
  /// In en, this message translates to:
  /// **'openlog was restarted while it ran. Ask again.'**
  String get reviewErrorInterrupted;

  /// No description provided for @reviewErrorAuth.
  ///
  /// In en, this message translates to:
  /// **'Anthropic does not accept the API key. Enter a valid one in Security > Settings.'**
  String get reviewErrorAuth;

  /// No description provided for @reviewErrorPermission.
  ///
  /// In en, this message translates to:
  /// **'The API key may not do this.'**
  String get reviewErrorPermission;

  /// No description provided for @reviewErrorBilling.
  ///
  /// In en, this message translates to:
  /// **'The Anthropic account has no credit.'**
  String get reviewErrorBilling;

  /// No description provided for @reviewErrorModel.
  ///
  /// In en, this message translates to:
  /// **'The Anthropic account cannot use this model. Choose another one in Security > Settings.'**
  String get reviewErrorModel;

  /// No description provided for @reviewErrorRejected.
  ///
  /// In en, this message translates to:
  /// **'Anthropic refused the request. An account without data retention cannot use every model.'**
  String get reviewErrorRejected;

  /// No description provided for @reviewErrorRateLimited.
  ///
  /// In en, this message translates to:
  /// **'Anthropic\'s rate limit was reached. Try again later.'**
  String get reviewErrorRateLimited;

  /// No description provided for @reviewErrorOverloaded.
  ///
  /// In en, this message translates to:
  /// **'Anthropic has a problem at the moment. Try again later.'**
  String get reviewErrorOverloaded;

  /// No description provided for @reviewErrorNetwork.
  ///
  /// In en, this message translates to:
  /// **'Anthropic could not be reached from the openlog server.'**
  String get reviewErrorNetwork;

  /// No description provided for @reviewErrorTimeout.
  ///
  /// In en, this message translates to:
  /// **'There was no answer in time.'**
  String get reviewErrorTimeout;

  /// No description provided for @reviewErrorRefused.
  ///
  /// In en, this message translates to:
  /// **'A safety filter of Anthropic stopped the answer. That happens with text about attacks.'**
  String get reviewErrorRefused;

  /// No description provided for @reviewErrorInvalidAnswer.
  ///
  /// In en, this message translates to:
  /// **'The answer could not be read.'**
  String get reviewErrorInvalidAnswer;

  /// No description provided for @reviewErrorLimit.
  ///
  /// In en, this message translates to:
  /// **'It needed more than one review or question may use.'**
  String get reviewErrorLimit;

  /// No description provided for @reviewErrorInternal.
  ///
  /// In en, this message translates to:
  /// **'openlog could not prepare the review. Its log says why.'**
  String get reviewErrorInternal;

  /// No description provided for @reviewErrorNoReviewer.
  ///
  /// In en, this message translates to:
  /// **'No reviewer is connected.'**
  String get reviewErrorNoReviewer;

  /// No description provided for @reviewErrorReviewerGone.
  ///
  /// In en, this message translates to:
  /// **'The reviewer stopped while it worked. Ask again.'**
  String get reviewErrorReviewerGone;

  /// No description provided for @reviewErrorReviewerBusy.
  ///
  /// In en, this message translates to:
  /// **'The server was too busy for an hour, so the reviewer did not start.'**
  String get reviewErrorReviewerBusy;

  /// No description provided for @reviewErrorSignedOut.
  ///
  /// In en, this message translates to:
  /// **'Nobody is signed in to the tool of the reviewer. Security > Settings has the command.'**
  String get reviewErrorSignedOut;

  /// No description provided for @reviewErrorToolLimit.
  ///
  /// In en, this message translates to:
  /// **'The tool of the reviewer has reached its usage limit, or its provider has a problem. Try again later.'**
  String get reviewErrorToolLimit;

  /// No description provided for @reviewErrorToolFailed.
  ///
  /// In en, this message translates to:
  /// **'The tool of the reviewer failed. The log of openlog-reviewer on the server says why.'**
  String get reviewErrorToolFailed;

  /// No description provided for @reviewerStateReady.
  ///
  /// In en, this message translates to:
  /// **'Ready'**
  String get reviewerStateReady;

  /// No description provided for @reviewerStateIdle.
  ///
  /// In en, this message translates to:
  /// **'Waiting to be chosen'**
  String get reviewerStateIdle;

  /// No description provided for @reviewerStateBusyMachine.
  ///
  /// In en, this message translates to:
  /// **'Waits until the server has less to do'**
  String get reviewerStateBusyMachine;

  /// No description provided for @reviewerStateNotInstalled.
  ///
  /// In en, this message translates to:
  /// **'Claude Code is not installed yet'**
  String get reviewerStateNotInstalled;

  /// No description provided for @reviewerStateInstalling.
  ///
  /// In en, this message translates to:
  /// **'Claude Code is being installed'**
  String get reviewerStateInstalling;

  /// No description provided for @reviewerStateInstallFailed.
  ///
  /// In en, this message translates to:
  /// **'Claude Code could not be installed. The log of openlog-reviewer on the server says why; it tries again every ten minutes.'**
  String get reviewerStateInstallFailed;

  /// No description provided for @reviewerStateSignedOut.
  ///
  /// In en, this message translates to:
  /// **'Nobody is signed in'**
  String get reviewerStateSignedOut;

  /// No description provided for @reviewerStateToolFailed.
  ///
  /// In en, this message translates to:
  /// **'The tool does not start'**
  String get reviewerStateToolFailed;

  /// No description provided for @reviewNoReviewer.
  ///
  /// In en, this message translates to:
  /// **'A review cannot be asked for now.'**
  String get reviewNoReviewer;

  /// No description provided for @reviewStateOwn.
  ///
  /// In en, this message translates to:
  /// **'On, with a reviewer on the server of openlog'**
  String get reviewStateOwn;

  /// No description provided for @reviewToolFinding.
  ///
  /// In en, this message translates to:
  /// **'The finding'**
  String get reviewToolFinding;

  /// No description provided for @reviewToolTimeline.
  ///
  /// In en, this message translates to:
  /// **'Timeline'**
  String get reviewToolTimeline;

  /// No description provided for @reviewToolSearchLogs.
  ///
  /// In en, this message translates to:
  /// **'Logs'**
  String get reviewToolSearchLogs;

  /// No description provided for @reviewToolSensorEvents.
  ///
  /// In en, this message translates to:
  /// **'Programs and connections'**
  String get reviewToolSensorEvents;

  /// No description provided for @reviewToolHostChanges.
  ///
  /// In en, this message translates to:
  /// **'Changes on the host'**
  String get reviewToolHostChanges;

  /// No description provided for @reviewToolSeenElsewhere.
  ///
  /// In en, this message translates to:
  /// **'Seen on other hosts'**
  String get reviewToolSeenElsewhere;

  /// No description provided for @reviewToolEarlierDecisions.
  ///
  /// In en, this message translates to:
  /// **'Earlier decisions'**
  String get reviewToolEarlierDecisions;

  /// No description provided for @reviewToolOpenlogActivity.
  ///
  /// In en, this message translates to:
  /// **'What openlog itself did'**
  String get reviewToolOpenlogActivity;

  /// No description provided for @reviewToolAllowedHere.
  ///
  /// In en, this message translates to:
  /// **'What is allowed on the host'**
  String get reviewToolAllowedHere;

  /// No description provided for @reviewUsed.
  ///
  /// In en, this message translates to:
  /// **'{used} of {limit} reviews used in the last 24 hours'**
  String reviewUsed(int used, int limit);

  /// No description provided for @reviewLimited.
  ///
  /// In en, this message translates to:
  /// **'The limit of {limit} reviews in 24 hours is reached.'**
  String reviewLimited(int limit);

  /// No description provided for @reviewRunning.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{Looking at the data… {count} check made} other{Looking at the data… {count} checks made}}'**
  String reviewRunning(int count);

  /// No description provided for @reviewConfidence.
  ///
  /// In en, this message translates to:
  /// **'Confidence {percent}%'**
  String reviewConfidence(int percent);

  /// No description provided for @reviewChecks.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} check made} other{{count} checks made}}'**
  String reviewChecks(int count);

  /// No description provided for @reviewFromChecks.
  ///
  /// In en, this message translates to:
  /// **'(check {list})'**
  String reviewFromChecks(String list);

  /// No description provided for @reviewStated.
  ///
  /// In en, this message translates to:
  /// **'The AI had said: {verdict}, {percent}%.'**
  String reviewStated(String verdict, int percent);

  /// No description provided for @reviewOlder.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} earlier review} other{{count} earlier reviews}}'**
  String reviewOlder(int count);

  /// No description provided for @reviewAskedBy.
  ///
  /// In en, this message translates to:
  /// **'Asked for by {who}'**
  String reviewAskedBy(String who);

  /// No description provided for @reviewTokens.
  ///
  /// In en, this message translates to:
  /// **'{input} tokens read ({cached} from the cache), {output} written'**
  String reviewTokens(String input, String cached, String output);

  /// No description provided for @reviewNoteAdded.
  ///
  /// In en, this message translates to:
  /// **'The note was added.'**
  String get reviewNoteAdded;

  /// No description provided for @reviewNoteTitle.
  ///
  /// In en, this message translates to:
  /// **'Add this note?'**
  String get reviewNoteTitle;

  /// No description provided for @reviewStateOn.
  ///
  /// In en, this message translates to:
  /// **'On. Model: {model}'**
  String reviewStateOn(String model);

  /// No description provided for @reviewStateAutomatic.
  ///
  /// In en, this message translates to:
  /// **'Critical and high events are reviewed by themselves.'**
  String get reviewStateAutomatic;

  /// No description provided for @reviewStateManual.
  ///
  /// In en, this message translates to:
  /// **'A review starts only when somebody asks for it.'**
  String get reviewStateManual;

  /// No description provided for @reviewStateConsent.
  ///
  /// In en, this message translates to:
  /// **'Agreed by {email}'**
  String reviewStateConsent(String email);

  /// No description provided for @reviewStateWeb.
  ///
  /// In en, this message translates to:
  /// **'Reviews and their notes are set up under Settings.'**
  String get reviewStateWeb;

  /// No description provided for @reviewStateQuestions.
  ///
  /// In en, this message translates to:
  /// **'Questions from Telegram are answered.'**
  String get reviewStateQuestions;

  /// No description provided for @reviewStateNoQuestions.
  ///
  /// In en, this message translates to:
  /// **'Questions from Telegram are not answered.'**
  String get reviewStateNoQuestions;

  /// No description provided for @questionsTitle.
  ///
  /// In en, this message translates to:
  /// **'Questions from Telegram'**
  String get questionsTitle;

  /// No description provided for @questionsHint.
  ///
  /// In en, this message translates to:
  /// **'What people asked the AI with /ask, and what it answered. Kept for 90 days.'**
  String get questionsHint;

  /// No description provided for @questionsEmpty.
  ///
  /// In en, this message translates to:
  /// **'Nobody has asked anything yet.'**
  String get questionsEmpty;

  /// No description provided for @questionsFailed.
  ///
  /// In en, this message translates to:
  /// **'There was no answer.'**
  String get questionsFailed;

  /// No description provided for @questionsShow.
  ///
  /// In en, this message translates to:
  /// **'Show what was sent'**
  String get questionsShow;

  /// No description provided for @reviewToolQuestion.
  ///
  /// In en, this message translates to:
  /// **'The question'**
  String get reviewToolQuestion;

  /// No description provided for @reviewToolListHosts.
  ///
  /// In en, this message translates to:
  /// **'Hosts'**
  String get reviewToolListHosts;

  /// No description provided for @reviewToolSearchFindings.
  ///
  /// In en, this message translates to:
  /// **'Findings'**
  String get reviewToolSearchFindings;

  /// No description provided for @reviewToolGetFinding.
  ///
  /// In en, this message translates to:
  /// **'One finding'**
  String get reviewToolGetFinding;

  /// No description provided for @reviewToolLogins.
  ///
  /// In en, this message translates to:
  /// **'Logins'**
  String get reviewToolLogins;

  /// No description provided for @reviewHistoryAsked.
  ///
  /// In en, this message translates to:
  /// **'Review with AI requested'**
  String get reviewHistoryAsked;

  /// No description provided for @reviewHistoryDone.
  ///
  /// In en, this message translates to:
  /// **'Reviewed with AI'**
  String get reviewHistoryDone;

  /// No description provided for @reviewHistoryFailed.
  ///
  /// In en, this message translates to:
  /// **'Review with AI failed'**
  String get reviewHistoryFailed;

  /// No description provided for @securityRulesHint.
  ///
  /// In en, this message translates to:
  /// **'Rules read the logs your hosts send and what the security sensor reports. A built-in rule can be switched off but not changed.'**
  String get securityRulesHint;

  /// No description provided for @securityRulesEmpty.
  ///
  /// In en, this message translates to:
  /// **'There are no rules.'**
  String get securityRulesEmpty;

  /// No description provided for @securityRuleOn.
  ///
  /// In en, this message translates to:
  /// **'On'**
  String get securityRuleOn;

  /// No description provided for @securityRuleOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get securityRuleOff;

  /// No description provided for @securityRuleBuiltin.
  ///
  /// In en, this message translates to:
  /// **'Built-in'**
  String get securityRuleBuiltin;

  /// No description provided for @securityRuleError.
  ///
  /// In en, this message translates to:
  /// **'Not evaluated'**
  String get securityRuleError;

  /// No description provided for @securityRuleOpen.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} open finding} other{{count} open findings}}'**
  String securityRuleOpen(int count);

  /// No description provided for @securityEvaluation.
  ///
  /// In en, this message translates to:
  /// **'Evaluation'**
  String get securityEvaluation;

  /// No description provided for @securityStreamBuiltin.
  ///
  /// In en, this message translates to:
  /// **'Built-in rules'**
  String get securityStreamBuiltin;

  /// No description provided for @securityStreamCustom.
  ///
  /// In en, this message translates to:
  /// **'Your own rules'**
  String get securityStreamCustom;

  /// No description provided for @securityEvaluatedTo.
  ///
  /// In en, this message translates to:
  /// **'logs read up to {when}'**
  String securityEvaluatedTo(String when);

  /// No description provided for @securityNotEvaluated.
  ///
  /// In en, this message translates to:
  /// **'not evaluated yet'**
  String get securityNotEvaluated;

  /// No description provided for @securityScansHint.
  ///
  /// In en, this message translates to:
  /// **'The latest run of every external scanner. A scope that is not listed has never been scanned.'**
  String get securityScansHint;

  /// No description provided for @securityScansEmpty.
  ///
  /// In en, this message translates to:
  /// **'No scanner has sent results yet.'**
  String get securityScansEmpty;

  /// No description provided for @securityScanComplete.
  ///
  /// In en, this message translates to:
  /// **'Complete'**
  String get securityScanComplete;

  /// No description provided for @securityScanPartial.
  ///
  /// In en, this message translates to:
  /// **'Partial'**
  String get securityScanPartial;

  /// No description provided for @securityScanFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get securityScanFailed;

  /// No description provided for @securityScanReceiving.
  ///
  /// In en, this message translates to:
  /// **'First run is being received'**
  String get securityScanReceiving;

  /// No description provided for @securityScanLastRun.
  ///
  /// In en, this message translates to:
  /// **'Last run'**
  String get securityScanLastRun;

  /// No description provided for @securityScanLastComplete.
  ///
  /// In en, this message translates to:
  /// **'Last complete run'**
  String get securityScanLastComplete;

  /// No description provided for @securityScanNext.
  ///
  /// In en, this message translates to:
  /// **'Next run expected'**
  String get securityScanNext;

  /// No description provided for @securityNever.
  ///
  /// In en, this message translates to:
  /// **'never'**
  String get securityNever;

  /// No description provided for @roleFindingsWriter.
  ///
  /// In en, this message translates to:
  /// **'Findings writer'**
  String get roleFindingsWriter;

  /// No description provided for @roleFindingsWriterHint.
  ///
  /// In en, this message translates to:
  /// **'Can only send scanner results.'**
  String get roleFindingsWriterHint;

  /// No description provided for @ruleTypeSecurityFinding.
  ///
  /// In en, this message translates to:
  /// **'Security finding'**
  String get ruleTypeSecurityFinding;

  /// No description provided for @ruleTypeSecurityDigest.
  ///
  /// In en, this message translates to:
  /// **'Security digest'**
  String get ruleTypeSecurityDigest;

  /// No description provided for @ruleTypeSystem.
  ///
  /// In en, this message translates to:
  /// **'openlog itself'**
  String get ruleTypeSystem;

  /// No description provided for @deliveryKindOpened.
  ///
  /// In en, this message translates to:
  /// **'opened'**
  String get deliveryKindOpened;

  /// No description provided for @deliveryKindAcknowledged.
  ///
  /// In en, this message translates to:
  /// **'acknowledged'**
  String get deliveryKindAcknowledged;

  /// No description provided for @deliveryKindResolved.
  ///
  /// In en, this message translates to:
  /// **'resolved'**
  String get deliveryKindResolved;

  /// No description provided for @deliveryKindRenotify.
  ///
  /// In en, this message translates to:
  /// **'re-notify'**
  String get deliveryKindRenotify;

  /// No description provided for @deliveryKindTest.
  ///
  /// In en, this message translates to:
  /// **'test'**
  String get deliveryKindTest;

  /// No description provided for @deliveryKindFinding.
  ///
  /// In en, this message translates to:
  /// **'security finding'**
  String get deliveryKindFinding;

  /// No description provided for @deliveryKindDigest.
  ///
  /// In en, this message translates to:
  /// **'security digest'**
  String get deliveryKindDigest;

  /// No description provided for @securityTabSensors.
  ///
  /// In en, this message translates to:
  /// **'Sensors'**
  String get securityTabSensors;

  /// No description provided for @securityTabOutbound.
  ///
  /// In en, this message translates to:
  /// **'Outbound connections'**
  String get securityTabOutbound;

  /// No description provided for @hostTabSecurity.
  ///
  /// In en, this message translates to:
  /// **'Security'**
  String get hostTabSecurity;

  /// No description provided for @securityOnlySubject.
  ///
  /// In en, this message translates to:
  /// **'Only findings on {subject}'**
  String securityOnlySubject(String subject);

  /// No description provided for @securityRuleReads.
  ///
  /// In en, this message translates to:
  /// **'Reads: {what}'**
  String securityRuleReads(String what);

  /// No description provided for @securityRuleProcesses.
  ///
  /// In en, this message translates to:
  /// **'sensor, processes'**
  String get securityRuleProcesses;

  /// No description provided for @securityRuleConnections.
  ///
  /// In en, this message translates to:
  /// **'sensor, connections'**
  String get securityRuleConnections;

  /// No description provided for @securityRuleFiles.
  ///
  /// In en, this message translates to:
  /// **'sensor, files'**
  String get securityRuleFiles;

  /// No description provided for @securityRuleSignIn.
  ///
  /// In en, this message translates to:
  /// **'sign-in to openlog'**
  String get securityRuleSignIn;

  /// No description provided for @securityTabChecks.
  ///
  /// In en, this message translates to:
  /// **'Custom checks'**
  String get securityTabChecks;

  /// No description provided for @securityRuleDatabase.
  ///
  /// In en, this message translates to:
  /// **'the log of a watched database'**
  String get securityRuleDatabase;

  /// No description provided for @securityRuleChecks.
  ///
  /// In en, this message translates to:
  /// **'custom checks themselves'**
  String get securityRuleChecks;

  /// No description provided for @securityChecksEmpty.
  ///
  /// In en, this message translates to:
  /// **'There is no custom check yet.'**
  String get securityChecksEmpty;

  /// No description provided for @securityCheckOk.
  ///
  /// In en, this message translates to:
  /// **'Clean'**
  String get securityCheckOk;

  /// No description provided for @securityCheckViolated.
  ///
  /// In en, this message translates to:
  /// **'Found something'**
  String get securityCheckViolated;

  /// No description provided for @securityCheckError.
  ///
  /// In en, this message translates to:
  /// **'Does not run'**
  String get securityCheckError;

  /// No description provided for @securityCheckSilent.
  ///
  /// In en, this message translates to:
  /// **'Silent'**
  String get securityCheckSilent;

  /// No description provided for @securityCheckWaiting.
  ///
  /// In en, this message translates to:
  /// **'No result yet'**
  String get securityCheckWaiting;

  /// No description provided for @securityCheckNoLog.
  ///
  /// In en, this message translates to:
  /// **'No log arrives'**
  String get securityCheckNoLog;

  /// No description provided for @securityCheckWatch.
  ///
  /// In en, this message translates to:
  /// **'Database watch'**
  String get securityCheckWatch;

  /// No description provided for @securityCheckOnHost.
  ///
  /// In en, this message translates to:
  /// **'Defined on the host'**
  String get securityCheckOnHost;

  /// No description provided for @securityCheckRows.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} row} other{{count} rows}}'**
  String securityCheckRows(int count);

  /// No description provided for @securityCheckMoreRows.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{more than {count} row} other{more than {count} rows}}'**
  String securityCheckMoreRows(int count);

  /// No description provided for @securityCheckLastRun.
  ///
  /// In en, this message translates to:
  /// **'Last run: {at}'**
  String securityCheckLastRun(String at);

  /// No description provided for @securityCheckLastLine.
  ///
  /// In en, this message translates to:
  /// **'Last line of the database\'s log: {at}'**
  String securityCheckLastLine(String at);

  /// No description provided for @securityCheckHistory.
  ///
  /// In en, this message translates to:
  /// **'Results'**
  String get securityCheckHistory;

  /// No description provided for @securityCheckNoHistory.
  ///
  /// In en, this message translates to:
  /// **'It has not run yet.'**
  String get securityCheckNoHistory;

  /// No description provided for @securityCheckRuns.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} run} other{{count} runs}}, {from} – {to}'**
  String securityCheckRuns(int count, String from, String to);

  /// No description provided for @securityCheckOffTitle.
  ///
  /// In en, this message translates to:
  /// **'Switch this check off?'**
  String get securityCheckOffTitle;

  /// No description provided for @securityCheckOffBody.
  ///
  /// In en, this message translates to:
  /// **'Nobody is told any more when it would find something.'**
  String get securityCheckOffBody;

  /// No description provided for @securityCheckOffConfirm.
  ///
  /// In en, this message translates to:
  /// **'Switch off'**
  String get securityCheckOffConfirm;

  /// No description provided for @securityRulePosture.
  ///
  /// In en, this message translates to:
  /// **'sensor, setup of the host'**
  String get securityRulePosture;

  /// No description provided for @securityRuleHost.
  ///
  /// In en, this message translates to:
  /// **'the host itself'**
  String get securityRuleHost;

  /// No description provided for @sensorIntro.
  ///
  /// In en, this message translates to:
  /// **'Hosts that run the security sensor. It watches the files that decide who may do what, the programs that are started and the connections they open.'**
  String get sensorIntro;

  /// No description provided for @sensorSearch.
  ///
  /// In en, this message translates to:
  /// **'Host name or id'**
  String get sensorSearch;

  /// No description provided for @sensorEmpty.
  ///
  /// In en, this message translates to:
  /// **'No host runs the security sensor yet.'**
  String get sensorEmpty;

  /// No description provided for @sensorEmptyHint.
  ///
  /// In en, this message translates to:
  /// **'The sensor is an optional agent, installed next to the infrastructure agent. It reports changes to important files, the programs a host starts and its outgoing connections, and rules turn what is suspicious into findings.'**
  String get sensorEmptyHint;

  /// No description provided for @sensorDocs.
  ///
  /// In en, this message translates to:
  /// **'Install the security sensor'**
  String get sensorDocs;

  /// No description provided for @sensorEmptyFiltered.
  ///
  /// In en, this message translates to:
  /// **'No host with a sensor matches the search.'**
  String get sensorEmptyFiltered;

  /// No description provided for @sensorTotal.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} host} other{{count} hosts}}'**
  String sensorTotal(int count);

  /// No description provided for @sensorStateOk.
  ///
  /// In en, this message translates to:
  /// **'Working'**
  String get sensorStateOk;

  /// No description provided for @sensorStateSilent.
  ///
  /// In en, this message translates to:
  /// **'Silent'**
  String get sensorStateSilent;

  /// No description provided for @sensorStateDegraded.
  ///
  /// In en, this message translates to:
  /// **'Degraded'**
  String get sensorStateDegraded;

  /// No description provided for @sensorLastContact.
  ///
  /// In en, this message translates to:
  /// **'Last contact'**
  String get sensorLastContact;

  /// No description provided for @sensorVersion.
  ///
  /// In en, this message translates to:
  /// **'Version'**
  String get sensorVersion;

  /// No description provided for @sensorLearningUdp.
  ///
  /// In en, this message translates to:
  /// **'Learning outgoing UDP until {when}'**
  String sensorLearningUdp(String when);

  /// No description provided for @sensorUdpGap.
  ///
  /// In en, this message translates to:
  /// **'Outgoing UDP: {reason}'**
  String sensorUdpGap(String reason);

  /// No description provided for @sensorLearning.
  ///
  /// In en, this message translates to:
  /// **'Learning outgoing connections until {when}'**
  String sensorLearning(String when);

  /// No description provided for @sensorLost.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} event lost} other{{count} events lost}}'**
  String sensorLost(int count);

  /// No description provided for @sensorQueue.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} event waiting on the host} other{{count} events waiting on the host}}'**
  String sensorQueue(int count);

  /// No description provided for @sensorRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove sensor'**
  String get sensorRemove;

  /// No description provided for @sensorRemoveHint.
  ///
  /// In en, this message translates to:
  /// **'For a sensor that was uninstalled on purpose. What is known of the host\'s files and connections is deleted; its findings stay. A sensor that reports again starts over.'**
  String get sensorRemoveHint;

  /// No description provided for @sensorRemoveConfirm.
  ///
  /// In en, this message translates to:
  /// **'Remove the sensor'**
  String get sensorRemoveConfirm;

  /// No description provided for @sensorBaseline.
  ///
  /// In en, this message translates to:
  /// **'Take current files as new baseline'**
  String get sensorBaseline;

  /// No description provided for @sensorBaselineHint.
  ///
  /// In en, this message translates to:
  /// **'For a host that was reinstalled. The next complete report becomes the new baseline, without findings. It comes within 6 hours or when the sensor is restarted; changes until then are not reported.'**
  String get sensorBaselineHint;

  /// No description provided for @sensorBaselineConfirm.
  ///
  /// In en, this message translates to:
  /// **'Take the new baseline'**
  String get sensorBaselineConfirm;

  /// No description provided for @sensorBaselineDone.
  ///
  /// In en, this message translates to:
  /// **'The next complete report becomes the baseline.'**
  String get sensorBaselineDone;

  /// No description provided for @sensorTitle.
  ///
  /// In en, this message translates to:
  /// **'Security sensor'**
  String get sensorTitle;

  /// No description provided for @sensorNotWatched.
  ///
  /// In en, this message translates to:
  /// **'Not watched: {what}'**
  String sensorNotWatched(String what);

  /// No description provided for @sensorWatchFiles.
  ///
  /// In en, this message translates to:
  /// **'files'**
  String get sensorWatchFiles;

  /// No description provided for @sensorWatchProcesses.
  ///
  /// In en, this message translates to:
  /// **'processes'**
  String get sensorWatchProcesses;

  /// No description provided for @sensorWatchConnections.
  ///
  /// In en, this message translates to:
  /// **'connections'**
  String get sensorWatchConnections;

  /// No description provided for @sensorFiles.
  ///
  /// In en, this message translates to:
  /// **'Watched files'**
  String get sensorFiles;

  /// No description provided for @sensorNoFiles.
  ///
  /// In en, this message translates to:
  /// **'The sensor has not sent a complete report of the files yet.'**
  String get sensorNoFiles;

  /// No description provided for @sensorFileCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} file} other{{count} files}}'**
  String sensorFileCount(int count);

  /// No description provided for @sensorBaselineAt.
  ///
  /// In en, this message translates to:
  /// **'Baseline taken: {when}'**
  String sensorBaselineAt(String when);

  /// No description provided for @sensorCategorySshd.
  ///
  /// In en, this message translates to:
  /// **'SSH server'**
  String get sensorCategorySshd;

  /// No description provided for @sensorCategoryPam.
  ///
  /// In en, this message translates to:
  /// **'PAM'**
  String get sensorCategoryPam;

  /// No description provided for @sensorCategorySudoers.
  ///
  /// In en, this message translates to:
  /// **'sudo rules'**
  String get sensorCategorySudoers;

  /// No description provided for @sensorCategoryCron.
  ///
  /// In en, this message translates to:
  /// **'Scheduled jobs (cron)'**
  String get sensorCategoryCron;

  /// No description provided for @sensorCategorySystemd.
  ///
  /// In en, this message translates to:
  /// **'systemd units'**
  String get sensorCategorySystemd;

  /// No description provided for @sensorCategoryPreload.
  ///
  /// In en, this message translates to:
  /// **'Library preloading'**
  String get sensorCategoryPreload;

  /// No description provided for @sensorCategoryKeys.
  ///
  /// In en, this message translates to:
  /// **'SSH keys'**
  String get sensorCategoryKeys;

  /// No description provided for @sensorCategorySuid.
  ///
  /// In en, this message translates to:
  /// **'setuid programs'**
  String get sensorCategorySuid;

  /// No description provided for @sensorChecks.
  ///
  /// In en, this message translates to:
  /// **'Setup checks'**
  String get sensorChecks;

  /// No description provided for @sensorChecksHint.
  ///
  /// In en, this message translates to:
  /// **'How this host is set up, checked every hour, and every 6 hours where much has to be read. What is wrong is a finding and closes by itself when it is fixed. A check that did not run closes nothing.'**
  String get sensorChecksHint;

  /// No description provided for @sensorChecksNone.
  ///
  /// In en, this message translates to:
  /// **'The sensor has sent no checks yet. They start a minute after the sensor; an older version of the sensor has none.'**
  String get sensorChecksNone;

  /// No description provided for @sensorCheckFine.
  ///
  /// In en, this message translates to:
  /// **'Nothing found'**
  String get sensorCheckFine;

  /// No description provided for @sensorCheckNotRun.
  ///
  /// In en, this message translates to:
  /// **'Did not run'**
  String get sensorCheckNotRun;

  /// No description provided for @sensorCheckDatabasesName.
  ///
  /// In en, this message translates to:
  /// **'Databases without a password'**
  String get sensorCheckDatabasesName;

  /// No description provided for @sensorCheckSshName.
  ///
  /// In en, this message translates to:
  /// **'SSH server'**
  String get sensorCheckSshName;

  /// No description provided for @sensorCheckSudoName.
  ///
  /// In en, this message translates to:
  /// **'sudo without a password'**
  String get sensorCheckSudoName;

  /// No description provided for @sensorCheckSecretsName.
  ///
  /// In en, this message translates to:
  /// **'Secrets in program arguments'**
  String get sensorCheckSecretsName;

  /// No description provided for @sensorCheckPackagesName.
  ///
  /// In en, this message translates to:
  /// **'System programs and sign-in modules'**
  String get sensorCheckPackagesName;

  /// No description provided for @sensorCheckKernelName.
  ///
  /// In en, this message translates to:
  /// **'Kernel modules'**
  String get sensorCheckKernelName;

  /// No description provided for @sensorCheckContainerCodeName.
  ///
  /// In en, this message translates to:
  /// **'Code added to containers'**
  String get sensorCheckContainerCodeName;

  /// No description provided for @sensorCheckWebshellsName.
  ///
  /// In en, this message translates to:
  /// **'Web shells'**
  String get sensorCheckWebshellsName;

  /// No description provided for @sensorCheckBackupsName.
  ///
  /// In en, this message translates to:
  /// **'Backups'**
  String get sensorCheckBackupsName;

  /// No description provided for @sensorCheckServicesName.
  ///
  /// In en, this message translates to:
  /// **'Services that keep restarting'**
  String get sensorCheckServicesName;

  /// No description provided for @sensorCheckRebootName.
  ///
  /// In en, this message translates to:
  /// **'Updates waiting for a restart'**
  String get sensorCheckRebootName;

  /// No description provided for @sensorCheckDecoysName.
  ///
  /// In en, this message translates to:
  /// **'Decoy files'**
  String get sensorCheckDecoysName;

  /// No description provided for @hardeningTitle.
  ///
  /// In en, this message translates to:
  /// **'Hardening'**
  String get hardeningTitle;

  /// No description provided for @hardeningHint.
  ///
  /// In en, this message translates to:
  /// **'Settings that make the host harder to break, after the CIS benchmarks. Most are advice. Only those that every distribution comes with are a finding when somebody switched them off.'**
  String get hardeningHint;

  /// No description provided for @hardeningScore.
  ///
  /// In en, this message translates to:
  /// **'{right} of {total} settings are right'**
  String hardeningScore(int right, int total);

  /// No description provided for @hardeningMissing.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} setting to look at} other{{count} settings to look at}}'**
  String hardeningMissing(int count);

  /// No description provided for @hardeningRight.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} setting is right} other{{count} settings are right}}'**
  String hardeningRight(int count);

  /// No description provided for @sensorCheckOpenServicesName.
  ///
  /// In en, this message translates to:
  /// **'Services without a password'**
  String get sensorCheckOpenServicesName;

  /// No description provided for @sensorCheckContainersName.
  ///
  /// In en, this message translates to:
  /// **'Containers with rights on the host'**
  String get sensorCheckContainersName;

  /// No description provided for @sensorCheckAccountsName.
  ///
  /// In en, this message translates to:
  /// **'Root accounts and missing passwords'**
  String get sensorCheckAccountsName;

  /// No description provided for @sensorCheckPreloadName.
  ///
  /// In en, this message translates to:
  /// **'Libraries and programs loaded into others'**
  String get sensorCheckPreloadName;

  /// No description provided for @sensorCheckGuardedName.
  ///
  /// In en, this message translates to:
  /// **'Guarded files'**
  String get sensorCheckGuardedName;

  /// No description provided for @sensorCategoryAccounts.
  ///
  /// In en, this message translates to:
  /// **'Accounts and groups'**
  String get sensorCategoryAccounts;

  /// No description provided for @sensorCategoryProfile.
  ///
  /// In en, this message translates to:
  /// **'Login and boot scripts'**
  String get sensorCategoryProfile;

  /// No description provided for @sensorCategoryWatched.
  ///
  /// In en, this message translates to:
  /// **'Files you named'**
  String get sensorCategoryWatched;

  /// No description provided for @sensorCategoryPrograms.
  ///
  /// In en, this message translates to:
  /// **'Programs without a package'**
  String get sensorCategoryPrograms;

  /// No description provided for @securityRuleInbound.
  ///
  /// In en, this message translates to:
  /// **'sensor, connections from the internet'**
  String get securityRuleInbound;

  /// No description provided for @securityRuleProcessAccess.
  ///
  /// In en, this message translates to:
  /// **'sensor, access to processes'**
  String get securityRuleProcessAccess;

  /// No description provided for @evidenceTitle.
  ///
  /// In en, this message translates to:
  /// **'The host at that moment'**
  String get evidenceTitle;

  /// No description provided for @evidenceHint.
  ///
  /// In en, this message translates to:
  /// **'Written down by the sensor when it saw something critical, before anybody could tidy up. Kept for 30 days. Secrets are masked; contents of files are not in it.'**
  String get evidenceHint;

  /// No description provided for @evidenceTruncated.
  ///
  /// In en, this message translates to:
  /// **'Something was left out to keep it small.'**
  String get evidenceTruncated;

  /// No description provided for @evidenceTriggerSocket.
  ///
  /// In en, this message translates to:
  /// **'A shell on a network connection'**
  String get evidenceTriggerSocket;

  /// No description provided for @evidenceTriggerDeleted.
  ///
  /// In en, this message translates to:
  /// **'A program without a file'**
  String get evidenceTriggerDeleted;

  /// No description provided for @evidenceTriggerGained.
  ///
  /// In en, this message translates to:
  /// **'A process became root'**
  String get evidenceTriggerGained;

  /// No description provided for @evidenceTriggerWebShell.
  ///
  /// In en, this message translates to:
  /// **'A web server started a shell'**
  String get evidenceTriggerWebShell;

  /// No description provided for @evidenceTriggerShell.
  ///
  /// In en, this message translates to:
  /// **'A shell connected to the internet'**
  String get evidenceTriggerShell;

  /// No description provided for @evidenceTriggerCommand.
  ///
  /// In en, this message translates to:
  /// **'A suspicious command'**
  String get evidenceTriggerCommand;

  /// No description provided for @evidenceTriggerDecoy.
  ///
  /// In en, this message translates to:
  /// **'A decoy file was opened'**
  String get evidenceTriggerDecoy;

  /// No description provided for @evidenceTriggerGuarded.
  ///
  /// In en, this message translates to:
  /// **'A guarded file was opened'**
  String get evidenceTriggerGuarded;

  /// No description provided for @evidenceTriggerPreload.
  ///
  /// In en, this message translates to:
  /// **'Library preloading changed'**
  String get evidenceTriggerPreload;

  /// No description provided for @evidenceTriggerPam.
  ///
  /// In en, this message translates to:
  /// **'PAM changed'**
  String get evidenceTriggerPam;

  /// No description provided for @evidenceProcess.
  ///
  /// In en, this message translates to:
  /// **'The process'**
  String get evidenceProcess;

  /// No description provided for @evidenceTree.
  ///
  /// In en, this message translates to:
  /// **'All processes'**
  String get evidenceTree;

  /// No description provided for @evidenceConnections.
  ///
  /// In en, this message translates to:
  /// **'Network connections'**
  String get evidenceConnections;

  /// No description provided for @evidenceLogins.
  ///
  /// In en, this message translates to:
  /// **'Last logins'**
  String get evidenceLogins;

  /// No description provided for @evidenceFiles.
  ///
  /// In en, this message translates to:
  /// **'Files changed in the last hour'**
  String get evidenceFiles;

  /// No description provided for @evidenceContainers.
  ///
  /// In en, this message translates to:
  /// **'Containers'**
  String get evidenceContainers;

  /// No description provided for @inboundTitle.
  ///
  /// In en, this message translates to:
  /// **'Connections from the internet'**
  String get inboundTitle;

  /// No description provided for @inboundHint.
  ///
  /// In en, this message translates to:
  /// **'For hosts that are meant to be reached through a proxy or CDN only. Say which addresses are expected, and openlog reports every other public address that connects to a host directly. Needs the security sensor.'**
  String get inboundHint;

  /// No description provided for @inboundAlerts.
  ///
  /// In en, this message translates to:
  /// **'Report connections from addresses that are not expected'**
  String get inboundAlerts;

  /// No description provided for @inboundExpected.
  ///
  /// In en, this message translates to:
  /// **'Expected addresses'**
  String get inboundExpected;

  /// No description provided for @inboundExpectedHint.
  ///
  /// In en, this message translates to:
  /// **'One on each line: an address, a network or any, then a port and a host if it is only for them. Examples: the networks of your CDN; any 25; any 443 mail-1.'**
  String get inboundExpectedHint;

  /// No description provided for @inboundSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get inboundSave;

  /// No description provided for @inboundSaved.
  ///
  /// In en, this message translates to:
  /// **'Saved.'**
  String get inboundSaved;

  /// No description provided for @inboundSeen.
  ///
  /// In en, this message translates to:
  /// **'What connected in the last 24 hours'**
  String get inboundSeen;

  /// No description provided for @inboundNone.
  ///
  /// In en, this message translates to:
  /// **'No sensor has reported a connection from the internet.'**
  String get inboundNone;

  /// No description provided for @inboundAllExpected.
  ///
  /// In en, this message translates to:
  /// **'all expected'**
  String get inboundAllExpected;

  /// No description provided for @inboundAddresses.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} not expected: {list}} other{{count} not expected, among them {list}}}'**
  String inboundAddresses(int count, String list);

  /// No description provided for @sensorCheckFindings.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} open finding} other{{count} open findings}}'**
  String sensorCheckFindings(int count);

  /// No description provided for @sensorChanged.
  ///
  /// In en, this message translates to:
  /// **'Recently changed files'**
  String get sensorChanged;

  /// No description provided for @sensorChangedHint.
  ///
  /// In en, this message translates to:
  /// **'Changes since the baseline, at most 20, the latest first.'**
  String get sensorChangedHint;

  /// No description provided for @sensorNoChanged.
  ///
  /// In en, this message translates to:
  /// **'No watched file has changed since the baseline.'**
  String get sensorNoChanged;

  /// No description provided for @sensorPristine.
  ///
  /// In en, this message translates to:
  /// **'as shipped'**
  String get sensorPristine;

  /// No description provided for @sensorNotPristine.
  ///
  /// In en, this message translates to:
  /// **'differs from the package'**
  String get sensorNotPristine;

  /// No description provided for @sensorNoPackage.
  ///
  /// In en, this message translates to:
  /// **'No package'**
  String get sensorNoPackage;

  /// No description provided for @sensorEvents.
  ///
  /// In en, this message translates to:
  /// **'Programs and connections'**
  String get sensorEvents;

  /// No description provided for @sensorEventsHint.
  ///
  /// In en, this message translates to:
  /// **'What the host started and connected to in the chosen time range, newest first. Kept for 30 days.'**
  String get sensorEventsHint;

  /// No description provided for @sensorEventSearch.
  ///
  /// In en, this message translates to:
  /// **'Command, program, user or address'**
  String get sensorEventSearch;

  /// No description provided for @sensorKindProcess.
  ///
  /// In en, this message translates to:
  /// **'Program'**
  String get sensorKindProcess;

  /// No description provided for @sensorKindConnection.
  ///
  /// In en, this message translates to:
  /// **'Connection'**
  String get sensorKindConnection;

  /// No description provided for @sensorStartedBy.
  ///
  /// In en, this message translates to:
  /// **'started by {parent}'**
  String sensorStartedBy(String parent);

  /// No description provided for @sensorLoginUser.
  ///
  /// In en, this message translates to:
  /// **'signed in as {user}'**
  String sensorLoginUser(String user);

  /// No description provided for @sensorInContainer.
  ///
  /// In en, this message translates to:
  /// **'in a container'**
  String get sensorInContainer;

  /// No description provided for @sensorTimes.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} time} other{{count} times}}'**
  String sensorTimes(int count);

  /// No description provided for @sensorNoEvents.
  ///
  /// In en, this message translates to:
  /// **'Nothing matches in this time range.'**
  String get sensorNoEvents;

  /// No description provided for @sensorShowMore.
  ///
  /// In en, this message translates to:
  /// **'Show up to {count}'**
  String sensorShowMore(int count);

  /// No description provided for @sensorMoreExist.
  ///
  /// In en, this message translates to:
  /// **'Only the newest {count} are shown. Choose a shorter time range or search to see others.'**
  String sensorMoreExist(int count);

  /// No description provided for @dmarcIntro.
  ///
  /// In en, this message translates to:
  /// **'Who sends e-mail in the name of your domains. Receivers such as mail providers report this every day to the address in the rua= part of a domain\'s DMARC record; openlog reads those reports.'**
  String get dmarcIntro;

  /// No description provided for @dmarcDomains.
  ///
  /// In en, this message translates to:
  /// **'Domains'**
  String get dmarcDomains;

  /// No description provided for @dmarcDomainsHint.
  ///
  /// In en, this message translates to:
  /// **'The domains you have proven, over the last 30 days. Reports about other domains are not used.'**
  String get dmarcDomainsHint;

  /// No description provided for @dmarcNoDomains.
  ///
  /// In en, this message translates to:
  /// **'No domain is proven yet, so no report is used.'**
  String get dmarcNoDomains;

  /// No description provided for @dmarcPolicy.
  ///
  /// In en, this message translates to:
  /// **'Policy'**
  String get dmarcPolicy;

  /// No description provided for @dmarcMessages.
  ///
  /// In en, this message translates to:
  /// **'Messages'**
  String get dmarcMessages;

  /// No description provided for @dmarcPassed.
  ///
  /// In en, this message translates to:
  /// **'Passed DMARC'**
  String get dmarcPassed;

  /// No description provided for @dmarcSources.
  ///
  /// In en, this message translates to:
  /// **'Senders'**
  String get dmarcSources;

  /// No description provided for @dmarcSourcesHint.
  ///
  /// In en, this message translates to:
  /// **'Addresses that sent e-mail with this domain in From, those that need a decision first. SPF and DKIM count when they passed for this domain. A report is a claim of whoever sent it.'**
  String get dmarcSourcesHint;

  /// No description provided for @dmarcLastReport.
  ///
  /// In en, this message translates to:
  /// **'Last report'**
  String get dmarcLastReport;

  /// No description provided for @dmarcNoReports.
  ///
  /// In en, this message translates to:
  /// **'No report in 30 days'**
  String get dmarcNoReports;

  /// No description provided for @dmarcNotCurrent.
  ///
  /// In en, this message translates to:
  /// **'no report for 3 days, findings stay as they are'**
  String get dmarcNotCurrent;

  /// No description provided for @dmarcReady.
  ///
  /// In en, this message translates to:
  /// **'Ready for p=reject'**
  String get dmarcReady;

  /// No description provided for @dmarcLastSeen.
  ///
  /// In en, this message translates to:
  /// **'Last seen'**
  String get dmarcLastSeen;

  /// No description provided for @dmarcAllow.
  ///
  /// In en, this message translates to:
  /// **'Allow'**
  String get dmarcAllow;

  /// No description provided for @dmarcAllowed.
  ///
  /// In en, this message translates to:
  /// **'Allowed'**
  String get dmarcAllowed;

  /// No description provided for @dmarcAllowedHint.
  ///
  /// In en, this message translates to:
  /// **'Forwarders and mailing lists that fail for a good reason. They are never reported as unknown, and a stricter policy is not proposed while they fail.'**
  String get dmarcAllowedHint;

  /// No description provided for @dmarcNoAllowed.
  ///
  /// In en, this message translates to:
  /// **'None.'**
  String get dmarcNoAllowed;

  /// No description provided for @dmarcNetwork.
  ///
  /// In en, this message translates to:
  /// **'Address or network'**
  String get dmarcNetwork;

  /// No description provided for @dmarcNetworkHint.
  ///
  /// In en, this message translates to:
  /// **'At most a /16, or a /32 for IPv6.'**
  String get dmarcNetworkHint;

  /// No description provided for @dmarcMailbox.
  ///
  /// In en, this message translates to:
  /// **'Mailbox with the reports'**
  String get dmarcMailbox;

  /// No description provided for @dmarcMailboxHint.
  ///
  /// In en, this message translates to:
  /// **'Read once an hour over IMAP with TLS on port 993. openlog opens the folder read-only: no e-mail is marked, moved or deleted. Use a mailbox that receives nothing else.'**
  String get dmarcMailboxHint;

  /// No description provided for @dmarcNoSecretsKey.
  ///
  /// In en, this message translates to:
  /// **'No password can be stored, because OPENLOG_SECRETS_KEY is not set on the server. Reports can still be uploaded.'**
  String get dmarcNoSecretsKey;

  /// No description provided for @dmarcLastRead.
  ///
  /// In en, this message translates to:
  /// **'Last tried'**
  String get dmarcLastRead;

  /// No description provided for @dmarcReadNow.
  ///
  /// In en, this message translates to:
  /// **'Read now'**
  String get dmarcReadNow;

  /// No description provided for @dmarcReadAgain.
  ///
  /// In en, this message translates to:
  /// **'Read from the start'**
  String get dmarcReadAgain;

  /// No description provided for @dmarcReadAgainConfirm.
  ///
  /// In en, this message translates to:
  /// **'Read every e-mail again'**
  String get dmarcReadAgainConfirm;

  /// No description provided for @dmarcReadRequested.
  ///
  /// In en, this message translates to:
  /// **'It is read within a minute.'**
  String get dmarcReadRequested;

  /// No description provided for @dmarcAddress.
  ///
  /// In en, this message translates to:
  /// **'Address'**
  String get dmarcAddress;

  /// No description provided for @dmarcConfirmDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete the permission'**
  String get dmarcConfirmDelete;

  /// No description provided for @dmarcUnproven.
  ///
  /// In en, this message translates to:
  /// **'Left out, because these domains are not proven: {domains}.'**
  String dmarcUnproven(String domains);

  /// No description provided for @dmarcPercent.
  ///
  /// In en, this message translates to:
  /// **'for {percent} of messages'**
  String dmarcPercent(String percent);

  /// No description provided for @dmarcStateOk.
  ///
  /// In en, this message translates to:
  /// **'Read'**
  String get dmarcStateOk;

  /// No description provided for @dmarcStateFailed.
  ///
  /// In en, this message translates to:
  /// **'Cannot be read'**
  String get dmarcStateFailed;

  /// No description provided for @dmarcStateWaiting.
  ///
  /// In en, this message translates to:
  /// **'Not read yet'**
  String get dmarcStateWaiting;

  /// No description provided for @dmarcSourceUnauthorized.
  ///
  /// In en, this message translates to:
  /// **'Unknown sender'**
  String get dmarcSourceUnauthorized;

  /// No description provided for @dmarcSourceAllowed.
  ///
  /// In en, this message translates to:
  /// **'Allowed'**
  String get dmarcSourceAllowed;

  /// No description provided for @dmarcSourcePasses.
  ///
  /// In en, this message translates to:
  /// **'Passes'**
  String get dmarcSourcePasses;

  /// No description provided for @dmarcSourcePartly.
  ///
  /// In en, this message translates to:
  /// **'Passes partly'**
  String get dmarcSourcePartly;

  /// No description provided for @dmarcSourceFails.
  ///
  /// In en, this message translates to:
  /// **'Fails'**
  String get dmarcSourceFails;

  /// No description provided for @dmarcFormHost.
  ///
  /// In en, this message translates to:
  /// **'Mail server'**
  String get dmarcFormHost;

  /// No description provided for @dmarcFormHostHint.
  ///
  /// In en, this message translates to:
  /// **'Name without a port. Empty: no mailbox is read.'**
  String get dmarcFormHostHint;

  /// No description provided for @dmarcFormUsername.
  ///
  /// In en, this message translates to:
  /// **'User name'**
  String get dmarcFormUsername;

  /// No description provided for @dmarcFormPassword.
  ///
  /// In en, this message translates to:
  /// **'Password'**
  String get dmarcFormPassword;

  /// No description provided for @dmarcFormPasswordHint.
  ///
  /// In en, this message translates to:
  /// **'Many mail services need an app password. It is stored encrypted and never shown again.'**
  String get dmarcFormPasswordHint;

  /// No description provided for @dmarcFormPasswordKept.
  ///
  /// In en, this message translates to:
  /// **'Empty keeps the stored one.'**
  String get dmarcFormPasswordKept;

  /// No description provided for @dmarcFormFolder.
  ///
  /// In en, this message translates to:
  /// **'Folder'**
  String get dmarcFormFolder;

  /// No description provided for @dmarcFormMin.
  ///
  /// In en, this message translates to:
  /// **'Report a sender from this many messages'**
  String get dmarcFormMin;

  /// No description provided for @dmarcFormMinHint.
  ///
  /// In en, this message translates to:
  /// **'More than this in 7 days, none of which ever passed.'**
  String get dmarcFormMinHint;

  /// No description provided for @dmarcFormRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove the mailbox'**
  String get dmarcFormRemove;

  /// No description provided for @dmarcFormRemoveConfirm.
  ///
  /// In en, this message translates to:
  /// **'Remove mailbox and password'**
  String get dmarcFormRemoveConfirm;

  /// No description provided for @originIntro.
  ///
  /// In en, this message translates to:
  /// **'Does what runs on your hosts come from your CI? The CI says what it built, the security sensor and the infrastructure agent say what runs, and openlog compares the two.'**
  String get originIntro;

  /// No description provided for @originHosts.
  ///
  /// In en, this message translates to:
  /// **'Hosts'**
  String get originHosts;

  /// No description provided for @originBuildCount.
  ///
  /// In en, this message translates to:
  /// **'Builds'**
  String get originBuildCount;

  /// No description provided for @originLastBuild.
  ///
  /// In en, this message translates to:
  /// **'Last build'**
  String get originLastBuild;

  /// No description provided for @originNoBuilds.
  ///
  /// In en, this message translates to:
  /// **'The CI has not sent a build yet. Add the step below to your pipeline.'**
  String get originNoBuilds;

  /// No description provided for @originBuildsSilent.
  ///
  /// In en, this message translates to:
  /// **'The CI has sent nothing for 30 days. What is open stays open until it does.'**
  String get originBuildsSilent;

  /// No description provided for @originPrograms.
  ///
  /// In en, this message translates to:
  /// **'What runs'**
  String get originPrograms;

  /// No description provided for @originProgramsHint.
  ///
  /// In en, this message translates to:
  /// **'Programs that services run, without those of distribution packages, and the images of containers that the settings name.'**
  String get originProgramsHint;

  /// No description provided for @originUsedBy.
  ///
  /// In en, this message translates to:
  /// **'Run by'**
  String get originUsedBy;

  /// No description provided for @originFrom.
  ///
  /// In en, this message translates to:
  /// **'Comes from'**
  String get originFrom;

  /// No description provided for @originSince.
  ///
  /// In en, this message translates to:
  /// **'Since'**
  String get originSince;

  /// No description provided for @originSearchPlaceholder.
  ///
  /// In en, this message translates to:
  /// **'Path, image, service'**
  String get originSearchPlaceholder;

  /// No description provided for @originNotCompared.
  ///
  /// In en, this message translates to:
  /// **'Not compared'**
  String get originNotCompared;

  /// No description provided for @originBefore.
  ///
  /// In en, this message translates to:
  /// **'Before: {build}'**
  String originBefore(String build);

  /// No description provided for @originAcceptedBy.
  ///
  /// In en, this message translates to:
  /// **'Accepted by {who}: {reason}'**
  String originAcceptedBy(String who, String reason);

  /// No description provided for @originNoHosts.
  ///
  /// In en, this message translates to:
  /// **'No host has said yet what runs on it. Programs need the security sensor, images need image names in the settings.'**
  String get originNoHosts;

  /// No description provided for @originNoPrograms.
  ///
  /// In en, this message translates to:
  /// **'Nothing matches.'**
  String get originNoPrograms;

  /// No description provided for @originScope.
  ///
  /// In en, this message translates to:
  /// **'Services that run on Python, Node.js, Java or another interpreter are not checked, because their code is not one file. Ship them as an image to have them checked.'**
  String get originScope;

  /// No description provided for @originHostTitle.
  ///
  /// In en, this message translates to:
  /// **'Programs and where they come from'**
  String get originHostTitle;

  /// No description provided for @originHostNone.
  ///
  /// In en, this message translates to:
  /// **'Nothing is known about this host\'s programs yet.'**
  String get originHostNone;

  /// No description provided for @originBuilds.
  ///
  /// In en, this message translates to:
  /// **'Builds'**
  String get originBuilds;

  /// No description provided for @originBuildsHint.
  ///
  /// In en, this message translates to:
  /// **'The last 10 that arrived. They are kept for 400 days, and as long as something from them runs.'**
  String get originBuildsHint;

  /// No description provided for @originVerdict.
  ///
  /// In en, this message translates to:
  /// **'Result'**
  String get originVerdict;

  /// No description provided for @originStateOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get originStateOff;

  /// No description provided for @originHintOff.
  ///
  /// In en, this message translates to:
  /// **'Nothing is compared.'**
  String get originHintOff;

  /// No description provided for @originStatePreview.
  ///
  /// In en, this message translates to:
  /// **'Preview'**
  String get originStatePreview;

  /// No description provided for @originHintPreview.
  ///
  /// In en, this message translates to:
  /// **'Everything is compared and shown here, and nothing is reported.'**
  String get originHintPreview;

  /// No description provided for @originStateOn.
  ///
  /// In en, this message translates to:
  /// **'On'**
  String get originStateOn;

  /// No description provided for @originHintOn.
  ///
  /// In en, this message translates to:
  /// **'What no build produced becomes a finding.'**
  String get originHintOn;

  /// No description provided for @originVerdictChanged.
  ///
  /// In en, this message translates to:
  /// **'Changed without a build'**
  String get originVerdictChanged;

  /// No description provided for @originVerdictUnknown.
  ///
  /// In en, this message translates to:
  /// **'In no build'**
  String get originVerdictUnknown;

  /// No description provided for @originVerdictWaiting.
  ///
  /// In en, this message translates to:
  /// **'New, waiting for the build'**
  String get originVerdictWaiting;

  /// No description provided for @originVerdictUnchecked.
  ///
  /// In en, this message translates to:
  /// **'Cannot be checked'**
  String get originVerdictUnchecked;

  /// No description provided for @originVerdictMatch.
  ///
  /// In en, this message translates to:
  /// **'From a build'**
  String get originVerdictMatch;

  /// No description provided for @originVerdictOutside.
  ///
  /// In en, this message translates to:
  /// **'Not covered'**
  String get originVerdictOutside;

  /// No description provided for @originSkippedInterpreter.
  ///
  /// In en, this message translates to:
  /// **'Runs on an interpreter: its code is not one file'**
  String get originSkippedInterpreter;

  /// No description provided for @originSkippedTooLarge.
  ///
  /// In en, this message translates to:
  /// **'Larger than 512 MB'**
  String get originSkippedTooLarge;

  /// No description provided for @originSkippedUnreadable.
  ///
  /// In en, this message translates to:
  /// **'The sensor could not read it'**
  String get originSkippedUnreadable;

  /// No description provided for @originSkippedNoDigest.
  ///
  /// In en, this message translates to:
  /// **'The agent of this host does not report digests; update it'**
  String get originSkippedNoDigest;

  /// No description provided for @originAcceptReason.
  ///
  /// In en, this message translates to:
  /// **'Accept what runs now'**
  String get originAcceptReason;

  /// No description provided for @originAcceptHint.
  ///
  /// In en, this message translates to:
  /// **'For the start, when everything was built before the CI reported. Each program is accepted exactly as it is; the next version is checked like any other.'**
  String get originAcceptHint;

  /// No description provided for @originAcceptPlaceholder.
  ///
  /// In en, this message translates to:
  /// **'Reason, such as: built before the CI reported'**
  String get originAcceptPlaceholder;

  /// No description provided for @originAcceptConfirm.
  ///
  /// In en, this message translates to:
  /// **'Accept them for good'**
  String get originAcceptConfirm;

  /// No description provided for @originFormTitle.
  ///
  /// In en, this message translates to:
  /// **'What has to come from the CI'**
  String get originFormTitle;

  /// No description provided for @originFormPaths.
  ///
  /// In en, this message translates to:
  /// **'Programs'**
  String get originFormPaths;

  /// No description provided for @originFormPathsHint.
  ///
  /// In en, this message translates to:
  /// **'One path per line. * is one name, /** at the end is everything below.'**
  String get originFormPathsHint;

  /// No description provided for @originFormImages.
  ///
  /// In en, this message translates to:
  /// **'Images'**
  String get originFormImages;

  /// No description provided for @originFormImagesHint.
  ///
  /// In en, this message translates to:
  /// **'One per line: how the names of your own images begin.'**
  String get originFormImagesHint;

  /// No description provided for @originFormState.
  ///
  /// In en, this message translates to:
  /// **'Findings'**
  String get originFormState;

  /// No description provided for @originFormConfirm.
  ///
  /// In en, this message translates to:
  /// **'Switch on and open them'**
  String get originFormConfirm;

  /// No description provided for @originFormSaved.
  ///
  /// In en, this message translates to:
  /// **'Saved. The result is there within a minute.'**
  String get originFormSaved;

  /// No description provided for @dmarcUnauthorizedCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} unknown sender} other{{count} unknown senders}}'**
  String dmarcUnauthorizedCount(int count);

  /// No description provided for @dmarcResultAdded.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} new report} other{{count} new reports}}'**
  String dmarcResultAdded(int count);

  /// No description provided for @originWouldReport.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} program or image would be a finding} other{{count} programs or images would be findings}}'**
  String originWouldReport(int count);

  /// No description provided for @originSilentHosts.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} host has not said for 3 hours what runs on it. What is open there stays open.} other{{count} hosts have not said for 3 hours what runs on them. What is open there stays open.}}'**
  String originSilentHosts(int count);

  /// No description provided for @originAcceptAction.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{Accept {count}} other{Accept {count}}}'**
  String originAcceptAction(int count);

  /// No description provided for @originAcceptDone.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} accepted.} other{{count} accepted.}}'**
  String originAcceptDone(int count);

  /// No description provided for @originOpens.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{This opens {count} finding now. Accept a program that is deployed by hand there, with a reason and a date.} other{This opens {count} findings now. Accept programs that are deployed by hand there, with a reason and a date.}}'**
  String originOpens(int count);

  /// No description provided for @originArtifacts.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} artifact} other{{count} artifacts}}'**
  String originArtifacts(int count);

  /// No description provided for @dmarcResultDuplicate.
  ///
  /// In en, this message translates to:
  /// **'{count} known already'**
  String dmarcResultDuplicate(int count);

  /// No description provided for @dmarcResultOld.
  ///
  /// In en, this message translates to:
  /// **'{count} older than 30 days'**
  String dmarcResultOld(int count);

  /// No description provided for @dmarcResultNoReport.
  ///
  /// In en, this message translates to:
  /// **'{count} without a report'**
  String dmarcResultNoReport(int count);

  /// No description provided for @dmarcResultFull.
  ///
  /// In en, this message translates to:
  /// **'{count} left out, the storage is full'**
  String dmarcResultFull(int count);

  /// No description provided for @dmarcResultUnproven.
  ///
  /// In en, this message translates to:
  /// **'{count} about other domains'**
  String dmarcResultUnproven(int count);

  /// No description provided for @securityTabOrigin.
  ///
  /// In en, this message translates to:
  /// **'Program origin'**
  String get securityTabOrigin;

  /// No description provided for @securityTabDmarc.
  ///
  /// In en, this message translates to:
  /// **'E-mail senders'**
  String get securityTabDmarc;

  /// No description provided for @roleBuildWriter.
  ///
  /// In en, this message translates to:
  /// **'Build writer'**
  String get roleBuildWriter;

  /// No description provided for @roleBuildWriterHint.
  ///
  /// In en, this message translates to:
  /// **'Only says what a CI built. Reads nothing.'**
  String get roleBuildWriterHint;

  /// No description provided for @dmarcProveHint.
  ///
  /// In en, this message translates to:
  /// **'Add and prove a domain on the web, on the scanner page.'**
  String get dmarcProveHint;

  /// No description provided for @dmarcSummary.
  ///
  /// In en, this message translates to:
  /// **'{reports} reports from {reporters} receivers'**
  String dmarcSummary(int reports, int reporters);

  /// No description provided for @dmarcUploadHint.
  ///
  /// In en, this message translates to:
  /// **'XML, gzip, zip or a saved e-mail, up to 16 MB.'**
  String get dmarcUploadHint;

  /// No description provided for @originStepHint.
  ///
  /// In en, this message translates to:
  /// **'The guide has the step for GitHub Actions, GitLab CI and Jenkins.'**
  String get originStepHint;

  /// No description provided for @originGuide.
  ///
  /// In en, this message translates to:
  /// **'Open the guide'**
  String get originGuide;

  /// No description provided for @dmarcSettings.
  ///
  /// In en, this message translates to:
  /// **'Mailbox settings'**
  String get dmarcSettings;

  /// No description provided for @originSettingsOpen.
  ///
  /// In en, this message translates to:
  /// **'Settings'**
  String get originSettingsOpen;

  /// No description provided for @outboundIntro.
  ///
  /// In en, this message translates to:
  /// **'Which programs may connect where. A host is watched for 7 days first; what its programs connected to is then listed here, and you decide whether it stays allowed.'**
  String get outboundIntro;

  /// No description provided for @outboundAlerts.
  ///
  /// In en, this message translates to:
  /// **'Alert on connections outside the allowlist'**
  String get outboundAlerts;

  /// No description provided for @outboundAlertsHint.
  ///
  /// In en, this message translates to:
  /// **'When this is on, a connection that no rule allows becomes a finding. Hosts that are still learning are left out.'**
  String get outboundAlertsHint;

  /// No description provided for @outboundLearning.
  ///
  /// In en, this message translates to:
  /// **'Hosts still learning'**
  String get outboundLearning;

  /// No description provided for @outboundLearningUdp.
  ///
  /// In en, this message translates to:
  /// **'Hosts still learning UDP'**
  String get outboundLearningUdp;

  /// No description provided for @outboundLearned.
  ///
  /// In en, this message translates to:
  /// **'Hosts that have learned (7 days)'**
  String get outboundLearned;

  /// No description provided for @outboundProposed.
  ///
  /// In en, this message translates to:
  /// **'Proposed'**
  String get outboundProposed;

  /// No description provided for @outboundProposedHint.
  ///
  /// In en, this message translates to:
  /// **'Connections seen while the hosts were learning that no rule covers.'**
  String get outboundProposedHint;

  /// No description provided for @outboundNoProposals.
  ///
  /// In en, this message translates to:
  /// **'Nothing is waiting for a decision.'**
  String get outboundNoProposals;

  /// No description provided for @outboundSelectAll.
  ///
  /// In en, this message translates to:
  /// **'Select all ({count})'**
  String outboundSelectAll(int count);

  /// No description provided for @outboundAllowSelected.
  ///
  /// In en, this message translates to:
  /// **'Allow selected'**
  String get outboundAllowSelected;

  /// No description provided for @outboundRejectSelected.
  ///
  /// In en, this message translates to:
  /// **'Reject selected'**
  String get outboundRejectSelected;

  /// No description provided for @outboundSingle.
  ///
  /// In en, this message translates to:
  /// **'Decide one by one'**
  String get outboundSingle;

  /// No description provided for @outboundSingleHint.
  ///
  /// In en, this message translates to:
  /// **'What these programs did while learning says little about what is normal, so they are never selected together with the others.'**
  String get outboundSingleHint;

  /// No description provided for @outboundToolReason.
  ///
  /// In en, this message translates to:
  /// **'connects to whatever it is told to'**
  String get outboundToolReason;

  /// No description provided for @outboundToolShell.
  ///
  /// In en, this message translates to:
  /// **'Shell'**
  String get outboundToolShell;

  /// No description provided for @outboundToolInterpreter.
  ///
  /// In en, this message translates to:
  /// **'Interpreter'**
  String get outboundToolInterpreter;

  /// No description provided for @outboundToolDownload.
  ///
  /// In en, this message translates to:
  /// **'Download tool'**
  String get outboundToolDownload;

  /// No description provided for @outboundAllow.
  ///
  /// In en, this message translates to:
  /// **'Allow'**
  String get outboundAllow;

  /// No description provided for @outboundReject.
  ///
  /// In en, this message translates to:
  /// **'Reject'**
  String get outboundReject;

  /// No description provided for @outboundAllowed.
  ///
  /// In en, this message translates to:
  /// **'Allowed'**
  String get outboundAllowed;

  /// No description provided for @outboundRejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected'**
  String get outboundRejected;

  /// No description provided for @outboundRules.
  ///
  /// In en, this message translates to:
  /// **'Rules'**
  String get outboundRules;

  /// No description provided for @outboundRulesHint.
  ///
  /// In en, this message translates to:
  /// **'A rejected connection is not proposed again. It is still outside the allowlist.'**
  String get outboundRulesHint;

  /// No description provided for @outboundNoRules.
  ///
  /// In en, this message translates to:
  /// **'Nothing has been decided yet.'**
  String get outboundNoRules;

  /// No description provided for @outboundDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get outboundDelete;

  /// No description provided for @outboundDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete this rule?'**
  String get outboundDeleteTitle;

  /// No description provided for @outboundDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'What it covered is proposed again.'**
  String get outboundDeleteBody;

  /// No description provided for @outboundDeleteConfirm.
  ///
  /// In en, this message translates to:
  /// **'Delete the rule'**
  String get outboundDeleteConfirm;

  /// No description provided for @outboundAllHosts.
  ///
  /// In en, this message translates to:
  /// **'All hosts'**
  String get outboundAllHosts;

  /// No description provided for @outboundSeenOn.
  ///
  /// In en, this message translates to:
  /// **'seen on {count}'**
  String outboundSeenOn(int count);

  /// No description provided for @outboundAnyPort.
  ///
  /// In en, this message translates to:
  /// **'Any port'**
  String get outboundAnyPort;

  /// No description provided for @outboundInternal.
  ///
  /// In en, this message translates to:
  /// **'Own network'**
  String get outboundInternal;

  /// No description provided for @outboundAnywhere.
  ///
  /// In en, this message translates to:
  /// **'Any address'**
  String get outboundAnywhere;

  /// No description provided for @outboundProgram.
  ///
  /// In en, this message translates to:
  /// **'Program'**
  String get outboundProgram;

  /// No description provided for @outboundDestination.
  ///
  /// In en, this message translates to:
  /// **'Destination'**
  String get outboundDestination;

  /// No description provided for @outboundPort.
  ///
  /// In en, this message translates to:
  /// **'Port'**
  String get outboundPort;

  /// No description provided for @outboundProtocol.
  ///
  /// In en, this message translates to:
  /// **'Protocol'**
  String get outboundProtocol;

  /// No description provided for @outboundBothProtocols.
  ///
  /// In en, this message translates to:
  /// **'TCP and UDP'**
  String get outboundBothProtocols;

  /// No description provided for @outboundOnlyUdp.
  ///
  /// In en, this message translates to:
  /// **'UDP only'**
  String get outboundOnlyUdp;

  /// No description provided for @outboundHost.
  ///
  /// In en, this message translates to:
  /// **'Host'**
  String get outboundHost;

  /// No description provided for @outboundDecision.
  ///
  /// In en, this message translates to:
  /// **'Decision'**
  String get outboundDecision;

  /// No description provided for @outboundShowMore.
  ///
  /// In en, this message translates to:
  /// **'Show more'**
  String get outboundShowMore;

  /// No description provided for @outboundFormTitle.
  ///
  /// In en, this message translates to:
  /// **'Add a rule'**
  String get outboundFormTitle;

  /// No description provided for @outboundProgramHint.
  ///
  /// In en, this message translates to:
  /// **'Full path of the program.'**
  String get outboundProgramHint;

  /// No description provided for @outboundDestinationHint.
  ///
  /// In en, this message translates to:
  /// **'An address, a network, internal (own network) or any (any address).'**
  String get outboundDestinationHint;

  /// No description provided for @outboundPortHint.
  ///
  /// In en, this message translates to:
  /// **'0 is any port.'**
  String get outboundPortHint;

  /// No description provided for @outboundHostHint.
  ///
  /// In en, this message translates to:
  /// **'Name or id of a host with a sensor. Empty is all hosts.'**
  String get outboundHostHint;

  /// No description provided for @outboundUnknownHost.
  ///
  /// In en, this message translates to:
  /// **'No host with a sensor has this name or id, or several share the name.'**
  String get outboundUnknownHost;

  /// No description provided for @outboundAdd.
  ///
  /// In en, this message translates to:
  /// **'Add rule'**
  String get outboundAdd;

  /// No description provided for @securityTabLearning.
  ///
  /// In en, this message translates to:
  /// **'Learning'**
  String get securityTabLearning;

  /// No description provided for @learningIntro.
  ///
  /// In en, this message translates to:
  /// **'Some rules report what is new. They first learn what is normal on a host and stay silent about it meanwhile.'**
  String get learningIntro;

  /// No description provided for @learningNotice.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 rule is still learning what is normal and reports nothing new yet, until {until}: {rules}.} other{{count} rules are still learning what is normal and report nothing new yet, until {until}: {rules}.}}'**
  String learningNotice(int count, String until, String rules);

  /// No description provided for @learningImmediate.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 rule reports from the start} other{{count} rules report from the start}}'**
  String learningImmediate(int count);

  /// No description provided for @coverageTitle.
  ///
  /// In en, this message translates to:
  /// **'What is watched'**
  String get coverageTitle;

  /// No description provided for @coverageHint.
  ///
  /// In en, this message translates to:
  /// **'Nothing found can mean two things: nothing happened, or nobody looked. This page tells the two apart.'**
  String get coverageHint;

  /// No description provided for @coverageNoChannel.
  ///
  /// In en, this message translates to:
  /// **'Nobody is told when something is found'**
  String get coverageNoChannel;

  /// No description provided for @coverageNoChannelHint.
  ///
  /// In en, this message translates to:
  /// **'No channel gets security messages, so a break-in would only be visible here. Add a channel, such as e-mail, Slack or Telegram, or choose one you have.'**
  String get coverageNoChannelHint;

  /// No description provided for @coverageAddChannel.
  ///
  /// In en, this message translates to:
  /// **'Add a channel'**
  String get coverageAddChannel;

  /// No description provided for @coverageChooseChannel.
  ///
  /// In en, this message translates to:
  /// **'Choose a channel'**
  String get coverageChooseChannel;

  /// No description provided for @coverageGroupsTodo.
  ///
  /// In en, this message translates to:
  /// **'Needs something from you ({count})'**
  String coverageGroupsTodo(int count);

  /// No description provided for @coverageGroupsOptional.
  ///
  /// In en, this message translates to:
  /// **'Extra protection you can add ({count})'**
  String coverageGroupsOptional(int count);

  /// No description provided for @coverageGroupsOn.
  ///
  /// In en, this message translates to:
  /// **'Watched ({count})'**
  String coverageGroupsOn(int count);

  /// No description provided for @coverageStatesOn.
  ///
  /// In en, this message translates to:
  /// **'On'**
  String get coverageStatesOn;

  /// No description provided for @coverageStatesWaiting.
  ///
  /// In en, this message translates to:
  /// **'Waiting'**
  String get coverageStatesWaiting;

  /// No description provided for @coverageStatesOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get coverageStatesOff;

  /// No description provided for @coverageOfHosts.
  ///
  /// In en, this message translates to:
  /// **'{on} of {total} hosts'**
  String coverageOfHosts(int on, int total);

  /// No description provided for @coverageSetUp.
  ///
  /// In en, this message translates to:
  /// **'Set up'**
  String get coverageSetUp;

  /// No description provided for @coverageEvaluatedAt.
  ///
  /// In en, this message translates to:
  /// **'As of'**
  String get coverageEvaluatedAt;

  /// No description provided for @coverageAreasChannelsName.
  ///
  /// In en, this message translates to:
  /// **'Messages'**
  String get coverageAreasChannelsName;

  /// No description provided for @coverageAreasChannelsAbout.
  ///
  /// In en, this message translates to:
  /// **'Where findings are sent at once: e-mail, Slack, Telegram and others.'**
  String get coverageAreasChannelsAbout;

  /// No description provided for @coverageAreasSensorsName.
  ///
  /// In en, this message translates to:
  /// **'Security sensor'**
  String get coverageAreasSensorsName;

  /// No description provided for @coverageAreasSensorsAbout.
  ///
  /// In en, this message translates to:
  /// **'A small program on a host that sees changed files, started programs and connections.'**
  String get coverageAreasSensorsAbout;

  /// No description provided for @coverageAreasSystemLogName.
  ///
  /// In en, this message translates to:
  /// **'System log'**
  String get coverageAreasSystemLogName;

  /// No description provided for @coverageAreasSystemLogAbout.
  ///
  /// In en, this message translates to:
  /// **'Logins, sudo and accounts. Without it, nobody sees who signs in.'**
  String get coverageAreasSystemLogAbout;

  /// No description provided for @coverageAreasProcessesName.
  ///
  /// In en, this message translates to:
  /// **'Started programs'**
  String get coverageAreasProcessesName;

  /// No description provided for @coverageAreasProcessesAbout.
  ///
  /// In en, this message translates to:
  /// **'Programs that should not start, such as a shell opened by the web server.'**
  String get coverageAreasProcessesAbout;

  /// No description provided for @coverageAreasConnectionsName.
  ///
  /// In en, this message translates to:
  /// **'Outbound connections'**
  String get coverageAreasConnectionsName;

  /// No description provided for @coverageAreasConnectionsAbout.
  ///
  /// In en, this message translates to:
  /// **'Connections to addresses a program never talked to before.'**
  String get coverageAreasConnectionsAbout;

  /// No description provided for @coverageAreasPortsName.
  ///
  /// In en, this message translates to:
  /// **'New listening ports'**
  String get coverageAreasPortsName;

  /// No description provided for @coverageAreasPortsAbout.
  ///
  /// In en, this message translates to:
  /// **'A program that other machines can suddenly reach.'**
  String get coverageAreasPortsAbout;

  /// No description provided for @coverageAreasSetupName.
  ///
  /// In en, this message translates to:
  /// **'Settings of the hosts'**
  String get coverageAreasSetupName;

  /// No description provided for @coverageAreasSetupAbout.
  ///
  /// In en, this message translates to:
  /// **'Weak settings, such as SSH that accepts passwords.'**
  String get coverageAreasSetupAbout;

  /// No description provided for @coverageAreasBackupsName.
  ///
  /// In en, this message translates to:
  /// **'Backups'**
  String get coverageAreasBackupsName;

  /// No description provided for @coverageAreasBackupsAbout.
  ///
  /// In en, this message translates to:
  /// **'Whether backups are still made and can be read.'**
  String get coverageAreasBackupsAbout;

  /// No description provided for @coverageAreasDecoyFilesName.
  ///
  /// In en, this message translates to:
  /// **'Decoy files'**
  String get coverageAreasDecoyFilesName;

  /// No description provided for @coverageAreasDecoyFilesAbout.
  ///
  /// In en, this message translates to:
  /// **'Files nobody needs. Whoever opens one is looking for something.'**
  String get coverageAreasDecoyFilesAbout;

  /// No description provided for @coverageAreasDecoySshName.
  ///
  /// In en, this message translates to:
  /// **'Decoy SSH accounts'**
  String get coverageAreasDecoySshName;

  /// No description provided for @coverageAreasDecoySshAbout.
  ///
  /// In en, this message translates to:
  /// **'Account names that exist nowhere. Whoever tries one found the name where only an intruder would look.'**
  String get coverageAreasDecoySshAbout;

  /// No description provided for @coverageAreasVulnerabilitiesName.
  ///
  /// In en, this message translates to:
  /// **'Vulnerable packages'**
  String get coverageAreasVulnerabilitiesName;

  /// No description provided for @coverageAreasVulnerabilitiesAbout.
  ///
  /// In en, this message translates to:
  /// **'Installed software with known security holes.'**
  String get coverageAreasVulnerabilitiesAbout;

  /// No description provided for @coverageAreasDatabasesName.
  ///
  /// In en, this message translates to:
  /// **'Databases'**
  String get coverageAreasDatabasesName;

  /// No description provided for @coverageAreasDatabasesAbout.
  ///
  /// In en, this message translates to:
  /// **'Changes in databases that should not happen, such as a new administrator.'**
  String get coverageAreasDatabasesAbout;

  /// No description provided for @coverageAreasCustomChecksName.
  ///
  /// In en, this message translates to:
  /// **'Your own checks'**
  String get coverageAreasCustomChecksName;

  /// No description provided for @coverageAreasCustomChecksAbout.
  ///
  /// In en, this message translates to:
  /// **'Questions to your databases that only you can write.'**
  String get coverageAreasCustomChecksAbout;

  /// No description provided for @coverageAreasScanNetworkName.
  ///
  /// In en, this message translates to:
  /// **'Network scan'**
  String get coverageAreasScanNetworkName;

  /// No description provided for @coverageAreasScanNetworkAbout.
  ///
  /// In en, this message translates to:
  /// **'Looks at your servers from outside, like an attacker would.'**
  String get coverageAreasScanNetworkAbout;

  /// No description provided for @coverageAreasScanWebName.
  ///
  /// In en, this message translates to:
  /// **'Website scan'**
  String get coverageAreasScanWebName;

  /// No description provided for @coverageAreasScanWebAbout.
  ///
  /// In en, this message translates to:
  /// **'Looks for known holes in your websites.'**
  String get coverageAreasScanWebAbout;

  /// No description provided for @coverageAreasScanGithubName.
  ///
  /// In en, this message translates to:
  /// **'GitHub'**
  String get coverageAreasScanGithubName;

  /// No description provided for @coverageAreasScanGithubAbout.
  ///
  /// In en, this message translates to:
  /// **'Secrets, settings and permissions of your repositories.'**
  String get coverageAreasScanGithubAbout;

  /// No description provided for @coverageAreasScanImageName.
  ///
  /// In en, this message translates to:
  /// **'Container images'**
  String get coverageAreasScanImageName;

  /// No description provided for @coverageAreasScanImageAbout.
  ///
  /// In en, this message translates to:
  /// **'Known holes in the images you run.'**
  String get coverageAreasScanImageAbout;

  /// No description provided for @coverageAreasCodeScansName.
  ///
  /// In en, this message translates to:
  /// **'Code scans'**
  String get coverageAreasCodeScansName;

  /// No description provided for @coverageAreasCodeScansAbout.
  ///
  /// In en, this message translates to:
  /// **'Results of scanners that run in your CI.'**
  String get coverageAreasCodeScansAbout;

  /// No description provided for @coverageAreasOutsideName.
  ///
  /// In en, this message translates to:
  /// **'Ports that the internet reaches'**
  String get coverageAreasOutsideName;

  /// No description provided for @coverageAreasOutsideAbout.
  ///
  /// In en, this message translates to:
  /// **'What a public index of open ports says about your addresses. Your addresses go to that index, so it is off until you switch it on.'**
  String get coverageAreasOutsideAbout;

  /// No description provided for @coverageAreasInboundName.
  ///
  /// In en, this message translates to:
  /// **'Who reaches hosts from the internet'**
  String get coverageAreasInboundName;

  /// No description provided for @coverageAreasInboundAbout.
  ///
  /// In en, this message translates to:
  /// **'Hosts behind a proxy or CDN: says when another public address connects directly. You say who is expected.'**
  String get coverageAreasInboundAbout;

  /// No description provided for @coverageAreasDmarcName.
  ///
  /// In en, this message translates to:
  /// **'E-mail senders'**
  String get coverageAreasDmarcName;

  /// No description provided for @coverageAreasDmarcAbout.
  ///
  /// In en, this message translates to:
  /// **'Who sends e-mail in the name of your domains.'**
  String get coverageAreasDmarcAbout;

  /// No description provided for @coverageAreasProgramOriginName.
  ///
  /// In en, this message translates to:
  /// **'Program origin'**
  String get coverageAreasProgramOriginName;

  /// No description provided for @coverageAreasProgramOriginAbout.
  ///
  /// In en, this message translates to:
  /// **'Whether what runs was built by your CI.'**
  String get coverageAreasProgramOriginAbout;

  /// No description provided for @coverageAreasMachinesName.
  ///
  /// In en, this message translates to:
  /// **'Unknown machines'**
  String get coverageAreasMachinesName;

  /// No description provided for @coverageAreasMachinesAbout.
  ///
  /// In en, this message translates to:
  /// **'New machines in your network.'**
  String get coverageAreasMachinesAbout;

  /// No description provided for @coverageAreasReviewName.
  ///
  /// In en, this message translates to:
  /// **'Reviews with AI'**
  String get coverageAreasReviewName;

  /// No description provided for @coverageAreasReviewAbout.
  ///
  /// In en, this message translates to:
  /// **'Claude looks at a finding and says what it thinks.'**
  String get coverageAreasReviewAbout;

  /// No description provided for @coverageAreasBlockingName.
  ///
  /// In en, this message translates to:
  /// **'Blocking addresses'**
  String get coverageAreasBlockingName;

  /// No description provided for @coverageAreasBlockingAbout.
  ///
  /// In en, this message translates to:
  /// **'Shutting an address out at your firewall from a finding.'**
  String get coverageAreasBlockingAbout;

  /// No description provided for @coverageAreasHostIdentityName.
  ///
  /// In en, this message translates to:
  /// **'Host identity'**
  String get coverageAreasHostIdentityName;

  /// No description provided for @coverageAreasHostIdentityAbout.
  ///
  /// In en, this message translates to:
  /// **'Keeps somebody else from sending data in the name of a host.'**
  String get coverageAreasHostIdentityAbout;

  /// No description provided for @coverageReasonsNoChannel.
  ///
  /// In en, this message translates to:
  /// **'No channel gets security messages.'**
  String get coverageReasonsNoChannel;

  /// No description provided for @coverageReasonsNoHosts.
  ///
  /// In en, this message translates to:
  /// **'No Linux host reports yet.'**
  String get coverageReasonsNoHosts;

  /// No description provided for @coverageReasonsSomeHosts.
  ///
  /// In en, this message translates to:
  /// **'Not every host has it. The list below shows which ones.'**
  String get coverageReasonsSomeHosts;

  /// No description provided for @coverageReasonsNotInstalled.
  ///
  /// In en, this message translates to:
  /// **'The security sensor is not installed on any host.'**
  String get coverageReasonsNotInstalled;

  /// No description provided for @coverageReasonsNotSet.
  ///
  /// In en, this message translates to:
  /// **'Not set up yet.'**
  String get coverageReasonsNotSet;

  /// No description provided for @coverageReasonsSwitchedOff.
  ///
  /// In en, this message translates to:
  /// **'Somebody switched it off.'**
  String get coverageReasonsSwitchedOff;

  /// No description provided for @coverageReasonsNoData.
  ///
  /// In en, this message translates to:
  /// **'No data has arrived yet.'**
  String get coverageReasonsNoData;

  /// No description provided for @coverageReasonsNoScanner.
  ///
  /// In en, this message translates to:
  /// **'Scans are switched off, or there is no scanner.'**
  String get coverageReasonsNoScanner;

  /// No description provided for @coverageReasonsNoTarget.
  ///
  /// In en, this message translates to:
  /// **'The scanner has nothing to look at yet. Add a target.'**
  String get coverageReasonsNoTarget;

  /// No description provided for @coverageReasonsObserve.
  ///
  /// In en, this message translates to:
  /// **'It only watches and refuses nothing.'**
  String get coverageReasonsObserve;

  /// No description provided for @coverageHosts.
  ///
  /// In en, this message translates to:
  /// **'Hosts'**
  String get coverageHosts;

  /// No description provided for @coverageHostsHint.
  ///
  /// In en, this message translates to:
  /// **'What is seen of each Linux host. Those with the most missing come first.'**
  String get coverageHostsHint;

  /// No description provided for @coverageAllHosts.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{Show {count} host} other{Show all {count} hosts}}'**
  String coverageAllHosts(int count);

  /// No description provided for @coveragePartsSensor.
  ///
  /// In en, this message translates to:
  /// **'Sensor'**
  String get coveragePartsSensor;

  /// No description provided for @coveragePartsSystemLog.
  ///
  /// In en, this message translates to:
  /// **'System log'**
  String get coveragePartsSystemLog;

  /// No description provided for @coveragePartsFiles.
  ///
  /// In en, this message translates to:
  /// **'Files'**
  String get coveragePartsFiles;

  /// No description provided for @coveragePartsProcesses.
  ///
  /// In en, this message translates to:
  /// **'Programs'**
  String get coveragePartsProcesses;

  /// No description provided for @coveragePartsConnections.
  ///
  /// In en, this message translates to:
  /// **'Connections'**
  String get coveragePartsConnections;

  /// No description provided for @coveragePartsDecoyFiles.
  ///
  /// In en, this message translates to:
  /// **'Decoy files'**
  String get coveragePartsDecoyFiles;

  /// No description provided for @coverageSensorStatesOk.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get coverageSensorStatesOk;

  /// No description provided for @coverageSensorStatesSilent.
  ///
  /// In en, this message translates to:
  /// **'Silent'**
  String get coverageSensorStatesSilent;

  /// No description provided for @coverageSensorStatesDegraded.
  ///
  /// In en, this message translates to:
  /// **'Sees only a part'**
  String get coverageSensorStatesDegraded;

  /// No description provided for @coverageSensorStatesNone.
  ///
  /// In en, this message translates to:
  /// **'Not installed'**
  String get coverageSensorStatesNone;

  /// No description provided for @coverageYes.
  ///
  /// In en, this message translates to:
  /// **'Yes'**
  String get coverageYes;

  /// No description provided for @coverageNo.
  ///
  /// In en, this message translates to:
  /// **'No'**
  String get coverageNo;

  /// No description provided for @coverageAttack.
  ///
  /// In en, this message translates to:
  /// **'Ways of attacking (MITRE ATT&CK)'**
  String get coverageAttack;

  /// No description provided for @coverageAttackHint.
  ///
  /// In en, this message translates to:
  /// **'ATT&CK is a public list of what attackers do. openlog cannot see everything on it; here is what its rules look for.'**
  String get coverageAttackHint;

  /// No description provided for @coverageAttackCount.
  ///
  /// In en, this message translates to:
  /// **'{on} of the {total} techniques that openlog has rules for are watched now.'**
  String coverageAttackCount(int on, int total);

  /// No description provided for @coverageTechniques.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} technique} other{{count} techniques}}'**
  String coverageTechniques(int count);

  /// No description provided for @coverageQuietRules.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} rule finds nothing at the moment, whatever happens} other{{count} rules find nothing at the moment, whatever happens}}'**
  String coverageQuietRules(int count);

  /// No description provided for @coverageRuleReasonsDisabled.
  ///
  /// In en, this message translates to:
  /// **'Switched off.'**
  String get coverageRuleReasonsDisabled;

  /// No description provided for @coverageRuleReasonsNoData.
  ///
  /// In en, this message translates to:
  /// **'The data it reads does not arrive.'**
  String get coverageRuleReasonsNoData;

  /// No description provided for @coverageRuleReasonsFailing.
  ///
  /// In en, this message translates to:
  /// **'It cannot be evaluated.'**
  String get coverageRuleReasonsFailing;

  /// No description provided for @coverageRuleReasonsOutdated.
  ///
  /// In en, this message translates to:
  /// **'Its last result is too old.'**
  String get coverageRuleReasonsOutdated;

  /// No description provided for @systemLogTitle.
  ///
  /// In en, this message translates to:
  /// **'Switch on the system log'**
  String get systemLogTitle;

  /// No description provided for @systemLogMissing.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} host sends no system log. Nobody sees logins, sudo or new accounts there.} other{{count} hosts send no system log. Nobody sees logins, sudo or new accounts there.}}'**
  String systemLogMissing(int count);

  /// No description provided for @systemLogHow.
  ///
  /// In en, this message translates to:
  /// **'Run this on the host. It lets the openlog agent read the system log:'**
  String get systemLogHow;

  /// No description provided for @systemLogAfter.
  ///
  /// In en, this message translates to:
  /// **'It takes a minute until the first lines arrive. Needs a current openlog agent on the host.'**
  String get systemLogAfter;

  /// No description provided for @protectionTitle.
  ///
  /// In en, this message translates to:
  /// **'Changes that weaken the protection'**
  String get protectionTitle;

  /// No description provided for @protectionHint.
  ///
  /// In en, this message translates to:
  /// **'Whoever breaks into an account switches the alarm off first. So every such change is listed here and told to your channels, whoever made it. If it was not you, undo it and look at the account.'**
  String get protectionHint;

  /// No description provided for @protectionEmpty.
  ///
  /// In en, this message translates to:
  /// **'Nobody has weakened the protection.'**
  String get protectionEmpty;

  /// No description provided for @protectionEveryRule.
  ///
  /// In en, this message translates to:
  /// **'every rule'**
  String get protectionEveryRule;

  /// No description provided for @protectionTold.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} channel was told.} other{{count} channels were told.}}'**
  String protectionTold(int count);

  /// No description provided for @protectionToldNobody.
  ///
  /// In en, this message translates to:
  /// **'Nobody was told.'**
  String get protectionToldNobody;

  /// No description provided for @protectionUndo.
  ///
  /// In en, this message translates to:
  /// **'Undo'**
  String get protectionUndo;

  /// No description provided for @protectionConfirmUndo.
  ///
  /// In en, this message translates to:
  /// **'Yes, restore it'**
  String get protectionConfirmUndo;

  /// No description provided for @protectionUndone.
  ///
  /// In en, this message translates to:
  /// **'Undone'**
  String get protectionUndone;

  /// No description provided for @protectionByHand.
  ///
  /// In en, this message translates to:
  /// **'Cannot be undone here'**
  String get protectionByHand;

  /// No description provided for @protectionIdentityModesOff.
  ///
  /// In en, this message translates to:
  /// **'off'**
  String get protectionIdentityModesOff;

  /// No description provided for @protectionIdentityModesObserve.
  ///
  /// In en, this message translates to:
  /// **'observe only'**
  String get protectionIdentityModesObserve;

  /// No description provided for @protectionIdentityModesEnforce.
  ///
  /// In en, this message translates to:
  /// **'enforced'**
  String get protectionIdentityModesEnforce;

  /// No description provided for @protectionKindsRuleOff.
  ///
  /// In en, this message translates to:
  /// **'Rule switched off'**
  String get protectionKindsRuleOff;

  /// No description provided for @protectionKindsRuleDeleted.
  ///
  /// In en, this message translates to:
  /// **'Rule deleted'**
  String get protectionKindsRuleDeleted;

  /// No description provided for @protectionKindsRuleLowered.
  ///
  /// In en, this message translates to:
  /// **'Severity of a rule lowered'**
  String get protectionKindsRuleLowered;

  /// No description provided for @protectionKindsChannelRemoved.
  ///
  /// In en, this message translates to:
  /// **'Channel gets no security messages any more'**
  String get protectionKindsChannelRemoved;

  /// No description provided for @protectionKindsChannelChanged.
  ///
  /// In en, this message translates to:
  /// **'Channel now sends to another place'**
  String get protectionKindsChannelChanged;

  /// No description provided for @protectionKindsThresholdRaised.
  ///
  /// In en, this message translates to:
  /// **'Fewer findings are sent at once, only from this severity on'**
  String get protectionKindsThresholdRaised;

  /// No description provided for @protectionKindsDigestOff.
  ///
  /// In en, this message translates to:
  /// **'Daily digest switched off'**
  String get protectionKindsDigestOff;

  /// No description provided for @protectionKindsDecoysRemoved.
  ///
  /// In en, this message translates to:
  /// **'Decoy SSH accounts removed'**
  String get protectionKindsDecoysRemoved;

  /// No description provided for @protectionKindsLogKeepShortened.
  ///
  /// In en, this message translates to:
  /// **'Logs about logins are kept for fewer days'**
  String get protectionKindsLogKeepShortened;

  /// No description provided for @protectionKindsMute.
  ///
  /// In en, this message translates to:
  /// **'All messages muted'**
  String get protectionKindsMute;

  /// No description provided for @protectionKindsLearningEnded.
  ///
  /// In en, this message translates to:
  /// **'Learning ended early'**
  String get protectionKindsLearningEnded;

  /// No description provided for @protectionKindsStrictOff.
  ///
  /// In en, this message translates to:
  /// **'Strict mode switched off'**
  String get protectionKindsStrictOff;

  /// No description provided for @protectionKindsExceptionWide.
  ///
  /// In en, this message translates to:
  /// **'Exception for many findings at once'**
  String get protectionKindsExceptionWide;

  /// No description provided for @protectionKindsOutboundOff.
  ///
  /// In en, this message translates to:
  /// **'New outbound connections are not reported any more'**
  String get protectionKindsOutboundOff;

  /// No description provided for @protectionKindsInboundOff.
  ///
  /// In en, this message translates to:
  /// **'Connections from the internet are not reported any more'**
  String get protectionKindsInboundOff;

  /// No description provided for @protectionKindsSensorRemoved.
  ///
  /// In en, this message translates to:
  /// **'Security sensor removed'**
  String get protectionKindsSensorRemoved;

  /// No description provided for @protectionKindsBaselineReset.
  ///
  /// In en, this message translates to:
  /// **'All files of a host count as normal from now on'**
  String get protectionKindsBaselineReset;

  /// No description provided for @protectionKindsScannerOff.
  ///
  /// In en, this message translates to:
  /// **'Scans switched off'**
  String get protectionKindsScannerOff;

  /// No description provided for @protectionKindsScannerRemoved.
  ///
  /// In en, this message translates to:
  /// **'Scanner removed'**
  String get protectionKindsScannerRemoved;

  /// No description provided for @protectionKindsScanTargetOff.
  ///
  /// In en, this message translates to:
  /// **'No longer scanned'**
  String get protectionKindsScanTargetOff;

  /// No description provided for @protectionKindsFirewallOff.
  ///
  /// In en, this message translates to:
  /// **'Firewall for blocking switched off or removed'**
  String get protectionKindsFirewallOff;

  /// No description provided for @protectionKindsReviewOff.
  ///
  /// In en, this message translates to:
  /// **'Reviews with AI switched off'**
  String get protectionKindsReviewOff;

  /// No description provided for @protectionKindsOriginOff.
  ///
  /// In en, this message translates to:
  /// **'Program origin is not checked any more'**
  String get protectionKindsOriginOff;

  /// No description provided for @protectionKindsCheckOff.
  ///
  /// In en, this message translates to:
  /// **'Custom check switched off'**
  String get protectionKindsCheckOff;

  /// No description provided for @protectionKindsCheckDeleted.
  ///
  /// In en, this message translates to:
  /// **'Custom check deleted'**
  String get protectionKindsCheckDeleted;

  /// No description provided for @protectionKindsIdentityMode.
  ///
  /// In en, this message translates to:
  /// **'Host identity lowered'**
  String get protectionKindsIdentityMode;

  /// No description provided for @protectionKindsTwoFactorOff.
  ///
  /// In en, this message translates to:
  /// **'Two-factor sign-in is not required any more'**
  String get protectionKindsTwoFactorOff;

  /// No description provided for @protectionKindsBackupOff.
  ///
  /// In en, this message translates to:
  /// **'openlog\'s own backups switched off'**
  String get protectionKindsBackupOff;

  /// No description provided for @protectionKindsBackupTestOff.
  ///
  /// In en, this message translates to:
  /// **'Restore test of openlog\'s own backups switched off'**
  String get protectionKindsBackupTestOff;

  /// No description provided for @protectionKindsBackupKeyChanged.
  ///
  /// In en, this message translates to:
  /// **'Encryption key of openlog\'s own backups changed or removed'**
  String get protectionKindsBackupKeyChanged;

  /// No description provided for @securityLogIntro.
  ///
  /// In en, this message translates to:
  /// **'Log lines about logins, sudo and accounts. They are kept longer than other logs, because a break-in is often noticed weeks later.'**
  String get securityLogIntro;

  /// No description provided for @securityLogKeep.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{Kept for {count} day; change that under Settings.} other{Kept for {count} days; change that under Settings.}}'**
  String securityLogKeep(int count);

  /// No description provided for @securityLogSearch.
  ///
  /// In en, this message translates to:
  /// **'Search'**
  String get securityLogSearch;

  /// No description provided for @securityLogSearchPlaceholder.
  ///
  /// In en, this message translates to:
  /// **'User, address or program'**
  String get securityLogSearchPlaceholder;

  /// No description provided for @securityLogRange.
  ///
  /// In en, this message translates to:
  /// **'Time'**
  String get securityLogRange;

  /// No description provided for @securityLogLastDays.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{Last 24 hours} other{Last {count} days}}'**
  String securityLogLastDays(int count);

  /// No description provided for @securityLogSubmit.
  ///
  /// In en, this message translates to:
  /// **'Search'**
  String get securityLogSubmit;

  /// No description provided for @securityLogEmpty.
  ///
  /// In en, this message translates to:
  /// **'No line matches. A host that sends no system log is missing here; the coverage page shows which ones.'**
  String get securityLogEmpty;

  /// No description provided for @securityLogNewer.
  ///
  /// In en, this message translates to:
  /// **'Newer'**
  String get securityLogNewer;

  /// No description provided for @securityLogOlder.
  ///
  /// In en, this message translates to:
  /// **'Older'**
  String get securityLogOlder;

  /// No description provided for @allowPort.
  ///
  /// In en, this message translates to:
  /// **'You say that this program may listen on this port. It is not reported again, and open findings about it are closed.'**
  String get allowPort;

  /// No description provided for @allowOutbound.
  ///
  /// In en, this message translates to:
  /// **'You say that this program may connect there. It is not reported again, and open findings about it are closed.'**
  String get allowOutbound;

  /// No description provided for @allowWhere.
  ///
  /// In en, this message translates to:
  /// **'Where does this hold?'**
  String get allowWhere;

  /// No description provided for @allowThisHost.
  ///
  /// In en, this message translates to:
  /// **'Only on {host}'**
  String allowThisHost(String host);

  /// No description provided for @allowEveryHost.
  ///
  /// In en, this message translates to:
  /// **'On every host'**
  String get allowEveryHost;

  /// No description provided for @allowNote.
  ///
  /// In en, this message translates to:
  /// **'Note (optional)'**
  String get allowNote;

  /// No description provided for @exceptionPatternsTitle.
  ///
  /// In en, this message translates to:
  /// **'Exceptions for several findings'**
  String get exceptionPatternsTitle;

  /// No description provided for @exceptionPatternsHint.
  ///
  /// In en, this message translates to:
  /// **'One decision for the same expected thing on many hosts. What it covers is accepted, now and later, until it ends. Nobody is told about it in that time.'**
  String get exceptionPatternsHint;

  /// No description provided for @exceptionPatternsFromFinding.
  ///
  /// In en, this message translates to:
  /// **'Accept on every host…'**
  String get exceptionPatternsFromFinding;

  /// No description provided for @exceptionPatternsAdd.
  ///
  /// In en, this message translates to:
  /// **'Add an exception'**
  String get exceptionPatternsAdd;

  /// No description provided for @exceptionPatternsFormIntro.
  ///
  /// In en, this message translates to:
  /// **'Say what is expected and where. There is no exception without an end; it lasts {count} days at most.'**
  String exceptionPatternsFormIntro(int count);

  /// No description provided for @exceptionPatternsRuleHint.
  ///
  /// In en, this message translates to:
  /// **'Choose a rule. * stands for any text.'**
  String get exceptionPatternsRuleHint;

  /// No description provided for @exceptionPatternsRuleShort.
  ///
  /// In en, this message translates to:
  /// **'Name a rule; * alone is not enough.'**
  String get exceptionPatternsRuleShort;

  /// No description provided for @exceptionPatternsItem.
  ///
  /// In en, this message translates to:
  /// **'What it is about'**
  String get exceptionPatternsItem;

  /// No description provided for @exceptionPatternsItemHint.
  ///
  /// In en, this message translates to:
  /// **'As it is written in the finding. * stands for any text, and empty is everything the rule finds.'**
  String get exceptionPatternsItemHint;

  /// No description provided for @exceptionPatternsAnything.
  ///
  /// In en, this message translates to:
  /// **'everything the rule finds'**
  String get exceptionPatternsAnything;

  /// No description provided for @exceptionPatternsPreview.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} open finding would be accepted.} other{{count} open findings would be accepted.}}'**
  String exceptionPatternsPreview(int count);

  /// No description provided for @exceptionPatternsWide.
  ///
  /// In en, this message translates to:
  /// **'This comes close to switching a rule off: a real attack would be accepted as well. Say more precisely what is expected, if you can. Your channels are told about this exception.'**
  String get exceptionPatternsWide;

  /// No description provided for @exceptionPatternsSave.
  ///
  /// In en, this message translates to:
  /// **'Accept'**
  String get exceptionPatternsSave;

  /// No description provided for @exceptionPatternsAccepted.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{Saved. {count} open finding was accepted.} other{Saved. {count} open findings were accepted.}}'**
  String exceptionPatternsAccepted(int count);

  /// No description provided for @exceptionPatternsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No exception of this kind.'**
  String get exceptionPatternsEmpty;

  /// No description provided for @exceptionPatternsEmptyEnded.
  ///
  /// In en, this message translates to:
  /// **'No exception of this kind has ended yet.'**
  String get exceptionPatternsEmptyEnded;

  /// No description provided for @exceptionPatternsCovers.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{covers {count} finding} other{covers {count} findings}}'**
  String exceptionPatternsCovers(int count);

  /// No description provided for @exceptionPatternsLastUsed.
  ///
  /// In en, this message translates to:
  /// **'Last used'**
  String get exceptionPatternsLastUsed;

  /// No description provided for @exceptionPatternsEnd.
  ///
  /// In en, this message translates to:
  /// **'End'**
  String get exceptionPatternsEnd;

  /// No description provided for @exceptionPatternsConfirmEnd.
  ///
  /// In en, this message translates to:
  /// **'End it and reopen its findings'**
  String get exceptionPatternsConfirmEnd;

  /// No description provided for @portsTitle.
  ///
  /// In en, this message translates to:
  /// **'Known listening ports'**
  String get portsTitle;

  /// No description provided for @portsHint.
  ///
  /// In en, this message translates to:
  /// **'Ports that other machines can reach and that raise nothing: a host had them in its first 7 days, or somebody said that they are expected. Remove what does not belong here.'**
  String get portsHint;

  /// No description provided for @portsState.
  ///
  /// In en, this message translates to:
  /// **'State'**
  String get portsState;

  /// No description provided for @portsAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get portsAll;

  /// No description provided for @portsStatesExpected.
  ///
  /// In en, this message translates to:
  /// **'Expected'**
  String get portsStatesExpected;

  /// No description provided for @portsStatesLearned.
  ///
  /// In en, this message translates to:
  /// **'Learned'**
  String get portsStatesLearned;

  /// No description provided for @portsStatesReported.
  ///
  /// In en, this message translates to:
  /// **'Reported'**
  String get portsStatesReported;

  /// No description provided for @portsSearch.
  ///
  /// In en, this message translates to:
  /// **'Port, program or host'**
  String get portsSearch;

  /// No description provided for @portsAdd.
  ///
  /// In en, this message translates to:
  /// **'Add an expected port'**
  String get portsAdd;

  /// No description provided for @portsPort.
  ///
  /// In en, this message translates to:
  /// **'Port'**
  String get portsPort;

  /// No description provided for @portsPortHint.
  ///
  /// In en, this message translates to:
  /// **'0 is every port above 32767 of this program.'**
  String get portsPortHint;

  /// No description provided for @portsProtocol.
  ///
  /// In en, this message translates to:
  /// **'Protocol'**
  String get portsProtocol;

  /// No description provided for @portsProgram.
  ///
  /// In en, this message translates to:
  /// **'Program'**
  String get portsProgram;

  /// No description provided for @portsProgramHint.
  ///
  /// In en, this message translates to:
  /// **'The full path, or image:name for a container.'**
  String get portsProgramHint;

  /// No description provided for @portsUnknownProgram.
  ///
  /// In en, this message translates to:
  /// **'unknown program'**
  String get portsUnknownProgram;

  /// No description provided for @portsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No port here yet.'**
  String get portsEmpty;

  /// No description provided for @portsRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get portsRemove;

  /// No description provided for @portsConfirmRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove; it becomes a finding'**
  String get portsConfirmRemove;

  /// No description provided for @portsConfirmRemoveAll.
  ///
  /// In en, this message translates to:
  /// **'Remove; hosts that learned it keep it'**
  String get portsConfirmRemoveAll;

  /// No description provided for @securityImportTitle.
  ///
  /// In en, this message translates to:
  /// **'Import from another tool'**
  String get securityImportTitle;

  /// No description provided for @securityImportHint.
  ///
  /// In en, this message translates to:
  /// **'Takes over exceptions, expected logins, connections and ports, decoy accounts and notes from one JSON file. First you see what would happen, and nothing is saved until you say so.'**
  String get securityImportHint;

  /// No description provided for @securityImportExample.
  ///
  /// In en, this message translates to:
  /// **'What the file looks like'**
  String get securityImportExample;

  /// No description provided for @securityImportExampleHint.
  ///
  /// In en, this message translates to:
  /// **'Every list may be left out. host is the name of a host; without it the entry holds for every host. An exception lasts 90 days at most.'**
  String get securityImportExampleHint;

  /// No description provided for @securityImportFile.
  ///
  /// In en, this message translates to:
  /// **'File'**
  String get securityImportFile;

  /// No description provided for @securityImportText.
  ///
  /// In en, this message translates to:
  /// **'Or paste it here'**
  String get securityImportText;

  /// No description provided for @securityImportProblemsNotJson.
  ///
  /// In en, this message translates to:
  /// **'This is not valid JSON.'**
  String get securityImportProblemsNotJson;

  /// No description provided for @securityImportProblemsOtherFormat.
  ///
  /// In en, this message translates to:
  /// **'This is not an openlog import file: format must be openlog-security-import.'**
  String get securityImportProblemsOtherFormat;

  /// No description provided for @securityImportCheck.
  ///
  /// In en, this message translates to:
  /// **'Check the file'**
  String get securityImportCheck;

  /// No description provided for @securityImportSave.
  ///
  /// In en, this message translates to:
  /// **'Save these entries'**
  String get securityImportSave;

  /// No description provided for @securityImportPreview.
  ///
  /// In en, this message translates to:
  /// **'Nothing is saved yet. These entries would be taken:'**
  String get securityImportPreview;

  /// No description provided for @securityImportSaved.
  ///
  /// In en, this message translates to:
  /// **'Saved:'**
  String get securityImportSaved;

  /// No description provided for @securityImportNothing.
  ///
  /// In en, this message translates to:
  /// **'There is nothing in the file that can be taken.'**
  String get securityImportNothing;

  /// No description provided for @securityImportListsExceptions.
  ///
  /// In en, this message translates to:
  /// **'Exceptions'**
  String get securityImportListsExceptions;

  /// No description provided for @securityImportListsExpected.
  ///
  /// In en, this message translates to:
  /// **'Expected logins and sudo'**
  String get securityImportListsExpected;

  /// No description provided for @securityImportListsOutbound.
  ///
  /// In en, this message translates to:
  /// **'Allowed connections'**
  String get securityImportListsOutbound;

  /// No description provided for @securityImportListsPorts.
  ///
  /// In en, this message translates to:
  /// **'Expected ports'**
  String get securityImportListsPorts;

  /// No description provided for @securityImportListsDecoyUsers.
  ///
  /// In en, this message translates to:
  /// **'Decoy SSH accounts'**
  String get securityImportListsDecoyUsers;

  /// No description provided for @securityImportListsNotes.
  ///
  /// In en, this message translates to:
  /// **'Notes for reviews'**
  String get securityImportListsNotes;

  /// No description provided for @securityImportWouldAccept.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} open finding would be accepted.} other{{count} open findings would be accepted.}}'**
  String securityImportWouldAccept(int count);

  /// No description provided for @securityImportAccepted.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} open finding was accepted.} other{{count} open findings were accepted.}}'**
  String securityImportAccepted(int count);

  /// No description provided for @securityImportWrong.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} entry is wrong and is left out:} other{{count} entries are wrong and are left out:}}'**
  String securityImportWrong(int count);

  /// No description provided for @securityImportEntry.
  ///
  /// In en, this message translates to:
  /// **'{list}, entry {number}'**
  String securityImportEntry(String list, int number);

  /// No description provided for @findingSettingsDigestDaily.
  ///
  /// In en, this message translates to:
  /// **'Send it also when nothing is new'**
  String get findingSettingsDigestDaily;

  /// No description provided for @findingSettingsDigestDailyHint.
  ///
  /// In en, this message translates to:
  /// **'Then a day without the digest tells you that something is wrong with openlog or the channel.'**
  String get findingSettingsDigestDailyHint;

  /// No description provided for @findingSettingsLanguage.
  ///
  /// In en, this message translates to:
  /// **'Language of the messages'**
  String get findingSettingsLanguage;

  /// No description provided for @findingSettingsLanguageHint.
  ///
  /// In en, this message translates to:
  /// **'Of security messages and the answers of the Telegram bot. A channel can have its own; set that in the channel.'**
  String get findingSettingsLanguageHint;

  /// No description provided for @findingSettingsLanguageLabel.
  ///
  /// In en, this message translates to:
  /// **'Language'**
  String get findingSettingsLanguageLabel;

  /// No description provided for @findingSettingsLanguageOrg.
  ///
  /// In en, this message translates to:
  /// **'As the organization'**
  String get findingSettingsLanguageOrg;

  /// No description provided for @findingSettingsDecoys.
  ///
  /// In en, this message translates to:
  /// **'Decoy SSH accounts'**
  String get findingSettingsDecoys;

  /// No description provided for @findingSettingsDecoysHint.
  ///
  /// In en, this message translates to:
  /// **'Think of an account name that exists on no host, and leave it where only an intruder would read it: in an old ~/.ssh/config or a script. Whoever tries to log in with it is reported at once. Do not create the account. It needs the system log of the hosts.'**
  String get findingSettingsDecoysHint;

  /// No description provided for @findingSettingsDecoyNames.
  ///
  /// In en, this message translates to:
  /// **'Account names'**
  String get findingSettingsDecoyNames;

  /// No description provided for @findingSettingsDecoyNamesHint.
  ///
  /// In en, this message translates to:
  /// **'One per line, at most 20. Names that everybody tries, such as admin or backup, are refused.'**
  String get findingSettingsDecoyNamesHint;

  /// No description provided for @findingSettingsLogKeep.
  ///
  /// In en, this message translates to:
  /// **'How long logs about logins are kept'**
  String get findingSettingsLogKeep;

  /// No description provided for @findingSettingsLogKeepHint.
  ///
  /// In en, this message translates to:
  /// **'Lines about logins, sudo and accounts are kept apart from other logs. You find them under Security log.'**
  String get findingSettingsLogKeepHint;

  /// No description provided for @findingSettingsLogKeepDays.
  ///
  /// In en, this message translates to:
  /// **'Days'**
  String get findingSettingsLogKeepDays;

  /// No description provided for @findingSettingsLogKeepDaysHint.
  ///
  /// In en, this message translates to:
  /// **'14 to 365. With fewer days, older lines are deleted for good.'**
  String get findingSettingsLogKeepDaysHint;

  /// No description provided for @findingSettingsFixTargets.
  ///
  /// In en, this message translates to:
  /// **'Fix targets'**
  String get findingSettingsFixTargets;

  /// No description provided for @findingSettingsFixTargetsHint.
  ///
  /// In en, this message translates to:
  /// **'How many days a finding may stay open before it is overdue. Info findings have no target.'**
  String get findingSettingsFixTargetsHint;

  /// No description provided for @findingSettingsChannels.
  ///
  /// In en, this message translates to:
  /// **'Notification channels'**
  String get findingSettingsChannels;

  /// No description provided for @findingSettingsChannelsHint.
  ///
  /// In en, this message translates to:
  /// **'Alert routing rules come first: when one matches a finding, its channels are used. The channels chosen here are used only when no routing rule matches.'**
  String get findingSettingsChannelsHint;

  /// No description provided for @findingSettingsNoChannels.
  ///
  /// In en, this message translates to:
  /// **'There is no notification channel yet. Create one under Alerts, Channels.'**
  String get findingSettingsNoChannels;

  /// No description provided for @findingSettingsNoneChosen.
  ///
  /// In en, this message translates to:
  /// **'No channel is chosen: when no routing rule matches either, nothing is sent.'**
  String get findingSettingsNoneChosen;

  /// No description provided for @findingSettingsDigest.
  ///
  /// In en, this message translates to:
  /// **'Daily digest'**
  String get findingSettingsDigest;

  /// No description provided for @findingSettingsDigestHint.
  ///
  /// In en, this message translates to:
  /// **'What is not sent at once waits for the digest, and is not sent when the digest is off. In the first week the digest also says which rules still learn.'**
  String get findingSettingsDigestHint;

  /// No description provided for @findingSettingsDigestEnabled.
  ///
  /// In en, this message translates to:
  /// **'Send a daily digest'**
  String get findingSettingsDigestEnabled;

  /// No description provided for @findingSettingsDigestHour.
  ///
  /// In en, this message translates to:
  /// **'Hour'**
  String get findingSettingsDigestHour;

  /// No description provided for @findingSettingsTimezone.
  ///
  /// In en, this message translates to:
  /// **'Time zone'**
  String get findingSettingsTimezone;

  /// No description provided for @findingSettingsTimezoneHint.
  ///
  /// In en, this message translates to:
  /// **'Also of the times in every security message.'**
  String get findingSettingsTimezoneHint;

  /// No description provided for @outboundLearnedCounts.
  ///
  /// In en, this message translates to:
  /// **'What a host connected to in its first 7 days counts as allowed'**
  String get outboundLearnedCounts;

  /// No description provided for @outboundLearnedCountsHint.
  ///
  /// In en, this message translates to:
  /// **'Switch this off to allow only what you allowed yourself. Expect many findings until the list is complete.'**
  String get outboundLearnedCountsHint;

  /// No description provided for @securityTabCoverage.
  ///
  /// In en, this message translates to:
  /// **'Coverage'**
  String get securityTabCoverage;

  /// No description provided for @securityTabLog.
  ///
  /// In en, this message translates to:
  /// **'Security log'**
  String get securityTabLog;

  /// No description provided for @settingsUnsaved.
  ///
  /// In en, this message translates to:
  /// **'You have changes that are not saved.'**
  String get settingsUnsaved;

  /// No description provided for @unsavedLeaveTitle.
  ///
  /// In en, this message translates to:
  /// **'Leave without saving?'**
  String get unsavedLeaveTitle;

  /// No description provided for @unsavedLeaveBody.
  ///
  /// In en, this message translates to:
  /// **'What you changed here is lost.'**
  String get unsavedLeaveBody;

  /// No description provided for @unsavedLeave.
  ///
  /// In en, this message translates to:
  /// **'Leave'**
  String get unsavedLeave;

  /// No description provided for @findingSettingsTitle.
  ///
  /// In en, this message translates to:
  /// **'Messages and deadlines'**
  String get findingSettingsTitle;

  /// No description provided for @findingSettingsIntro.
  ///
  /// In en, this message translates to:
  /// **'Who is told, when and in which language; decoy accounts, how long logs about logins are kept, and by when a finding should be fixed.'**
  String get findingSettingsIntro;

  /// No description provided for @findingSettingsDaysFor.
  ///
  /// In en, this message translates to:
  /// **'{severity} (days)'**
  String findingSettingsDaysFor(String severity);

  /// No description provided for @coverageMissing.
  ///
  /// In en, this message translates to:
  /// **'Missing'**
  String get coverageMissing;

  /// No description provided for @channelLanguage.
  ///
  /// In en, this message translates to:
  /// **'Messages in {language}'**
  String channelLanguage(String language);

  /// No description provided for @learningWithoutLog.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 host with an agent sends no system log. Nobody can see logins or sudo there.} other{{count} hosts with an agent send no system log. Nobody can see logins or sudo there.}}'**
  String learningWithoutLog(int count);

  /// No description provided for @learningOpen.
  ///
  /// In en, this message translates to:
  /// **'See what is learned'**
  String get learningOpen;

  /// No description provided for @learningHostWithoutLog.
  ///
  /// In en, this message translates to:
  /// **'This host sends no system log, so logins and sudo are neither learned nor reported.'**
  String get learningHostWithoutLog;

  /// No description provided for @learningUntil.
  ///
  /// In en, this message translates to:
  /// **'until {time}'**
  String learningUntil(String time);

  /// No description provided for @learningSince.
  ///
  /// In en, this message translates to:
  /// **'done since {time}'**
  String learningSince(String time);

  /// No description provided for @learningEndedAt.
  ///
  /// In en, this message translates to:
  /// **'ended by a person on {time}'**
  String learningEndedAt(String time);

  /// No description provided for @learningOnHosts.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{on 1 host} other{on {count} hosts}}'**
  String learningOnHosts(int count);

  /// No description provided for @learningStateStrict.
  ///
  /// In en, this message translates to:
  /// **'Strict'**
  String get learningStateStrict;

  /// No description provided for @learningStateSilent.
  ///
  /// In en, this message translates to:
  /// **'Reports nothing'**
  String get learningStateSilent;

  /// No description provided for @learningStateLearning.
  ///
  /// In en, this message translates to:
  /// **'Learning'**
  String get learningStateLearning;

  /// No description provided for @learningStateLearned.
  ///
  /// In en, this message translates to:
  /// **'Active'**
  String get learningStateLearned;

  /// No description provided for @learningStateWaiting.
  ///
  /// In en, this message translates to:
  /// **'Waiting'**
  String get learningStateWaiting;

  /// No description provided for @learningStrictHint.
  ///
  /// In en, this message translates to:
  /// **'Reports everything that is not expected.'**
  String get learningStrictHint;

  /// No description provided for @learningSilentHint.
  ///
  /// In en, this message translates to:
  /// **'Alerts for the allowlist are off.'**
  String get learningSilentHint;

  /// No description provided for @learningLearnedHint.
  ///
  /// In en, this message translates to:
  /// **'Reports what is new on every host.'**
  String get learningLearnedHint;

  /// No description provided for @learningWaitingHint.
  ///
  /// In en, this message translates to:
  /// **'No host has sent what this rule reads yet.'**
  String get learningWaitingHint;

  /// No description provided for @learningEndRule.
  ///
  /// In en, this message translates to:
  /// **'End learning now'**
  String get learningEndRule;

  /// No description provided for @learningEndAll.
  ///
  /// In en, this message translates to:
  /// **'End learning for all rules'**
  String get learningEndAll;

  /// No description provided for @learningEndHost.
  ///
  /// In en, this message translates to:
  /// **'End learning here'**
  String get learningEndHost;

  /// No description provided for @learningEndTitle.
  ///
  /// In en, this message translates to:
  /// **'End learning?'**
  String get learningEndTitle;

  /// No description provided for @learningEndBody.
  ///
  /// In en, this message translates to:
  /// **'What was seen until now counts as normal, also what somebody did who was already inside. Everything new is reported from now on. Look at what was learned first.'**
  String get learningEndBody;

  /// No description provided for @learningEndConfirm.
  ///
  /// In en, this message translates to:
  /// **'Report everything new'**
  String get learningEndConfirm;

  /// No description provided for @learningStrict.
  ///
  /// In en, this message translates to:
  /// **'Strict mode'**
  String get learningStrict;

  /// No description provided for @learningHosts.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 host is learning} other{{count} hosts are learning}}'**
  String learningHosts(int count);

  /// No description provided for @learningLearned.
  ///
  /// In en, this message translates to:
  /// **'What was learned'**
  String get learningLearned;

  /// No description provided for @learningLearnedIntro.
  ///
  /// In en, this message translates to:
  /// **'What the rule knows and does not report. Remove what does not belong here: it is reported the next time it is seen.'**
  String get learningLearnedIntro;

  /// No description provided for @learningNoLearned.
  ///
  /// In en, this message translates to:
  /// **'Nothing has been learned here yet.'**
  String get learningNoLearned;

  /// No description provided for @learningSearch.
  ///
  /// In en, this message translates to:
  /// **'User, address, program or host'**
  String get learningSearch;

  /// No description provided for @learningUnknownUser.
  ///
  /// In en, this message translates to:
  /// **'user not recorded'**
  String get learningUnknownUser;

  /// No description provided for @learningWasReported.
  ///
  /// In en, this message translates to:
  /// **'Reported when it was new'**
  String get learningWasReported;

  /// No description provided for @learningIsExpected.
  ///
  /// In en, this message translates to:
  /// **'Expected'**
  String get learningIsExpected;

  /// No description provided for @learningSeen.
  ///
  /// In en, this message translates to:
  /// **'{first} to {last}'**
  String learningSeen(String first, String last);

  /// No description provided for @learningTimes.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 time} other{{count} times}}'**
  String learningTimes(int count);

  /// No description provided for @learningRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get learningRemove;

  /// No description provided for @learningRemoveTitle.
  ///
  /// In en, this message translates to:
  /// **'Report it again?'**
  String get learningRemoveTitle;

  /// No description provided for @learningRemoveBody.
  ///
  /// In en, this message translates to:
  /// **'The next time it is seen, it is reported.'**
  String get learningRemoveBody;

  /// No description provided for @expectedTitle.
  ///
  /// In en, this message translates to:
  /// **'What you expect'**
  String get expectedTitle;

  /// No description provided for @expectedIntro.
  ///
  /// In en, this message translates to:
  /// **'These are never reported as new or unexpected. Every other rule still looks at them.'**
  String get expectedIntro;

  /// No description provided for @expectedEmpty.
  ///
  /// In en, this message translates to:
  /// **'No entries.'**
  String get expectedEmpty;

  /// No description provided for @expectedActive.
  ///
  /// In en, this message translates to:
  /// **'In force'**
  String get expectedActive;

  /// No description provided for @expectedEnded.
  ///
  /// In en, this message translates to:
  /// **'Ended'**
  String get expectedEnded;

  /// No description provided for @expectedNoEnd.
  ///
  /// In en, this message translates to:
  /// **'No end'**
  String get expectedNoEnd;

  /// No description provided for @expectedAddLogin.
  ///
  /// In en, this message translates to:
  /// **'Add a login'**
  String get expectedAddLogin;

  /// No description provided for @expectedAddSudo.
  ///
  /// In en, this message translates to:
  /// **'Add a use of sudo'**
  String get expectedAddSudo;

  /// No description provided for @expectedThis.
  ///
  /// In en, this message translates to:
  /// **'This is expected'**
  String get expectedThis;

  /// No description provided for @expectedMark.
  ///
  /// In en, this message translates to:
  /// **'Mark as expected'**
  String get expectedMark;

  /// No description provided for @expectedFormIntro.
  ///
  /// In en, this message translates to:
  /// **'Say how far this goes. What you enter is no longer reported, and open findings it covers are closed.'**
  String get expectedFormIntro;

  /// No description provided for @expectedUser.
  ///
  /// In en, this message translates to:
  /// **'User'**
  String get expectedUser;

  /// No description provided for @expectedNetwork.
  ///
  /// In en, this message translates to:
  /// **'Address or network'**
  String get expectedNetwork;

  /// No description provided for @expectedNetworkHint.
  ///
  /// In en, this message translates to:
  /// **'Such as 192.0.2.7 or 192.0.2.0/24. Empty means any.'**
  String get expectedNetworkHint;

  /// No description provided for @expectedAnyHint.
  ///
  /// In en, this message translates to:
  /// **'Empty means any.'**
  String get expectedAnyHint;

  /// No description provided for @expectedTarget.
  ///
  /// In en, this message translates to:
  /// **'Runs as'**
  String get expectedTarget;

  /// No description provided for @expectedCommand.
  ///
  /// In en, this message translates to:
  /// **'Command'**
  String get expectedCommand;

  /// No description provided for @expectedCommandHint.
  ///
  /// In en, this message translates to:
  /// **'The whole command with its path, such as /usr/bin/apt-get *. * is any text. Empty means every command.'**
  String get expectedCommandHint;

  /// No description provided for @expectedWider.
  ///
  /// In en, this message translates to:
  /// **'Use {network}'**
  String expectedWider(String network);

  /// No description provided for @expectedEveryCommand.
  ///
  /// In en, this message translates to:
  /// **'Every command'**
  String get expectedEveryCommand;

  /// No description provided for @expectedHost.
  ///
  /// In en, this message translates to:
  /// **'Host'**
  String get expectedHost;

  /// No description provided for @expectedAllHosts.
  ///
  /// In en, this message translates to:
  /// **'All hosts'**
  String get expectedAllHosts;

  /// No description provided for @expectedUntil.
  ///
  /// In en, this message translates to:
  /// **'Until'**
  String get expectedUntil;

  /// No description provided for @vulnCovered.
  ///
  /// In en, this message translates to:
  /// **'Checked.'**
  String get vulnCovered;

  /// No description provided for @vulnPartlyCovered.
  ///
  /// In en, this message translates to:
  /// **'Checked in part.'**
  String get vulnPartlyCovered;

  /// No description provided for @vulnNotCovered.
  ///
  /// In en, this message translates to:
  /// **'Not covered.'**
  String get vulnNotCovered;

  /// No description provided for @vulnFixedOnly.
  ///
  /// In en, this message translates to:
  /// **'The feed for {release} lists only flaws that have a fix. Those without one do not appear here.'**
  String vulnFixedOnly(String release);

  /// No description provided for @vulnUnnamedOs.
  ///
  /// In en, this message translates to:
  /// **'unknown system'**
  String get vulnUnnamedOs;

  /// No description provided for @vulnCoverageSummary.
  ///
  /// In en, this message translates to:
  /// **'Of {all} hosts, {not} are not covered and {partial} are checked in part'**
  String vulnCoverageSummary(int all, int not, int partial);

  /// No description provided for @vulnCoverageHosts.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 host} other{{count} hosts}}'**
  String vulnCoverageHosts(int count);

  /// No description provided for @vulnReasonNotChecked.
  ///
  /// In en, this message translates to:
  /// **'This host has not been checked yet. The next match run will do it.'**
  String get vulnReasonNotChecked;

  /// No description provided for @vulnReasonNoPackages.
  ///
  /// In en, this message translates to:
  /// **'Its latest inventory snapshot has no package list, so nothing could be compared.'**
  String get vulnReasonNoPackages;

  /// No description provided for @vulnReasonUnknownOs.
  ///
  /// In en, this message translates to:
  /// **'The host does not report which operating system it runs.'**
  String get vulnReasonUnknownOs;

  /// No description provided for @vulnReasonUnsupportedOs.
  ///
  /// In en, this message translates to:
  /// **'The feed has no advisories for {os}. Its packages may have known flaws that openlog cannot see.'**
  String vulnReasonUnsupportedOs(String os);

  /// No description provided for @vulnReasonNoAdvisories.
  ///
  /// In en, this message translates to:
  /// **'No advisories are stored for {release}. The feed was never read, or does not have this release.'**
  String vulnReasonNoAdvisories(String release);

  /// No description provided for @vulnReasonIncompleteFeed.
  ///
  /// In en, this message translates to:
  /// **'The feed for {release} lacks part of the distribution\'s advisories, so some flaws are missing here.'**
  String vulnReasonIncompleteFeed(String release);

  /// No description provided for @vulnReasonOldAgent.
  ///
  /// In en, this message translates to:
  /// **'The agent on this host is too old to report source packages, which advisories name. Only packages with the same name as their source are checked; update the agent.'**
  String get vulnReasonOldAgent;

  /// No description provided for @vulnFixSubscription.
  ///
  /// In en, this message translates to:
  /// **'Fixed in {version} for {name} subscribers only'**
  String vulnFixSubscription(String name, String version);

  /// No description provided for @vulnFixWont.
  ///
  /// In en, this message translates to:
  /// **'The distribution will not fix it'**
  String get vulnFixWont;

  /// No description provided for @vulnFixNone.
  ///
  /// In en, this message translates to:
  /// **'No fix published'**
  String get vulnFixNone;

  /// No description provided for @vulnNeedsSubscription.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 host can only get the fix with a subscription.} other{{count} hosts can only get the fix with a subscription.}}'**
  String vulnNeedsSubscription(int count);

  /// No description provided for @securityScannerTitle.
  ///
  /// In en, this message translates to:
  /// **'openlog-scanner'**
  String get securityScannerTitle;

  /// No description provided for @securityScannerOff.
  ///
  /// In en, this message translates to:
  /// **'Scanning is switched off. Switch it on and add targets under Settings.'**
  String get securityScannerOff;

  /// No description provided for @securityScannerNone.
  ///
  /// In en, this message translates to:
  /// **'No scanner yet. Set one up under Settings.'**
  String get securityScannerNone;

  /// No description provided for @securityScannerStarting.
  ///
  /// In en, this message translates to:
  /// **'Starting'**
  String get securityScannerStarting;

  /// No description provided for @securityScannerRevoked.
  ///
  /// In en, this message translates to:
  /// **'Key revoked'**
  String get securityScannerRevoked;

  /// No description provided for @securityScannerRevokedHint.
  ///
  /// In en, this message translates to:
  /// **'It can no longer ask for work. Remove it under Settings.'**
  String get securityScannerRevokedHint;

  /// No description provided for @securityScannerPending.
  ///
  /// In en, this message translates to:
  /// **'A code for a new scanner is waiting, valid until {time}.'**
  String securityScannerPending(String time);

  /// No description provided for @securityScannerScansOff.
  ///
  /// In en, this message translates to:
  /// **'Switched off: {names}'**
  String securityScannerScansOff(String names);

  /// No description provided for @securityScannerToken.
  ///
  /// In en, this message translates to:
  /// **'GitHub token stored by {email}'**
  String securityScannerToken(String email);

  /// No description provided for @securityScannerTokenUnreadable.
  ///
  /// In en, this message translates to:
  /// **'openlog can no longer read the stored GitHub token. Enter it again under Settings.'**
  String get securityScannerTokenUnreadable;

  /// No description provided for @securityScannerEnvironment.
  ///
  /// In en, this message translates to:
  /// **'From its environment, before the console: {names}'**
  String securityScannerEnvironment(String names);

  /// No description provided for @securityScannerWindow.
  ///
  /// In en, this message translates to:
  /// **'Scans between {start} and {end} ({zone})'**
  String securityScannerWindow(String end, String start, String zone);

  /// No description provided for @securityScannerReady.
  ///
  /// In en, this message translates to:
  /// **'Ready'**
  String get securityScannerReady;

  /// No description provided for @securityScannerPaused.
  ///
  /// In en, this message translates to:
  /// **'Paused'**
  String get securityScannerPaused;

  /// No description provided for @securityScannerAway.
  ///
  /// In en, this message translates to:
  /// **'Silent'**
  String get securityScannerAway;

  /// No description provided for @securityScannerNotReady.
  ///
  /// In en, this message translates to:
  /// **'Not ready: {names}'**
  String securityScannerNotReady(String names);

  /// No description provided for @securityScannerNoEngine.
  ///
  /// In en, this message translates to:
  /// **'Cannot start: no connected scanner can do this. OpenVAS is installed separately.'**
  String get securityScannerNoEngine;

  /// No description provided for @securityScannerTargets.
  ///
  /// In en, this message translates to:
  /// **'Targets'**
  String get securityScannerTargets;

  /// No description provided for @securityScannerNoTargets.
  ///
  /// In en, this message translates to:
  /// **'No targets yet. Add them under Settings.'**
  String get securityScannerNoTargets;

  /// No description provided for @securityScannerUnproven.
  ///
  /// In en, this message translates to:
  /// **'Domain not proven'**
  String get securityScannerUnproven;

  /// No description provided for @securityScannerTargetOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get securityScannerTargetOff;

  /// No description provided for @securityScannerNeverRan.
  ///
  /// In en, this message translates to:
  /// **'Not scanned yet'**
  String get securityScannerNeverRan;

  /// No description provided for @securityScannerJobs.
  ///
  /// In en, this message translates to:
  /// **'Last runs'**
  String get securityScannerJobs;

  /// No description provided for @securityScannerNoJobs.
  ///
  /// In en, this message translates to:
  /// **'Nothing was scanned yet.'**
  String get securityScannerNoJobs;

  /// No description provided for @securityScannerMore.
  ///
  /// In en, this message translates to:
  /// **'Show more runs'**
  String get securityScannerMore;

  /// No description provided for @securityScannerRunning.
  ///
  /// In en, this message translates to:
  /// **'Running, {percent}%'**
  String securityScannerRunning(int percent);

  /// No description provided for @securityScannerFindings.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} finding} other{{count} findings}}'**
  String securityScannerFindings(int count);

  /// No description provided for @securityScannerStop.
  ///
  /// In en, this message translates to:
  /// **'Stop'**
  String get securityScannerStop;

  /// No description provided for @securityScannerStopTitle.
  ///
  /// In en, this message translates to:
  /// **'Stop this scan?'**
  String get securityScannerStopTitle;

  /// No description provided for @securityScannerStopBody.
  ///
  /// In en, this message translates to:
  /// **'What was found until now is kept. A stopped scan is partial and closes no finding.'**
  String get securityScannerStopBody;

  /// No description provided for @securityScannerStopping.
  ///
  /// In en, this message translates to:
  /// **'Stopping'**
  String get securityScannerStopping;

  /// No description provided for @securityScannerSuppressed.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} log line of its own} other{{count} log lines of its own}}'**
  String securityScannerSuppressed(int count);

  /// No description provided for @securityScannerSuppressedHint.
  ///
  /// In en, this message translates to:
  /// **'Lines in the host\'s log that this scan caused and that are therefore not reported as findings. A login that succeeded is always reported.'**
  String get securityScannerSuppressedHint;

  /// No description provided for @securityScanOpenvas.
  ///
  /// In en, this message translates to:
  /// **'Network services (OpenVAS)'**
  String get securityScanOpenvas;

  /// No description provided for @securityScanNuclei.
  ///
  /// In en, this message translates to:
  /// **'Web exposure (Nuclei)'**
  String get securityScanNuclei;

  /// No description provided for @securityScanDomain.
  ///
  /// In en, this message translates to:
  /// **'Mail and certificate records'**
  String get securityScanDomain;

  /// No description provided for @securityScanTrivy.
  ///
  /// In en, this message translates to:
  /// **'Image packages (Trivy)'**
  String get securityScanTrivy;

  /// No description provided for @securityScanGithub.
  ///
  /// In en, this message translates to:
  /// **'GitHub audit'**
  String get securityScanGithub;

  /// No description provided for @exposureTitle.
  ///
  /// In en, this message translates to:
  /// **'Ports that the internet reaches'**
  String get exposureTitle;

  /// No description provided for @exposureHint.
  ///
  /// In en, this message translates to:
  /// **'openlog asks a public index ({url}) once a day about each public address of your hosts. Only the address is sent, and openlog itself connects to nothing.'**
  String exposureHint(String url);

  /// No description provided for @exposureNone.
  ///
  /// In en, this message translates to:
  /// **'None of your hosts has reported a public address yet. Hosts behind a router only know their private one; enter the public one below.'**
  String get exposureNone;

  /// No description provided for @exposureEntered.
  ///
  /// In en, this message translates to:
  /// **'Entered by hand'**
  String get exposureEntered;

  /// No description provided for @exposureNotYet.
  ///
  /// In en, this message translates to:
  /// **'Not asked yet'**
  String get exposureNotYet;

  /// No description provided for @exposureClosed.
  ///
  /// In en, this message translates to:
  /// **'No open port seen'**
  String get exposureClosed;

  /// No description provided for @exposureCdn.
  ///
  /// In en, this message translates to:
  /// **'Behind a CDN: the ports are the CDN\'s'**
  String get exposureCdn;

  /// No description provided for @exposureAnswered.
  ///
  /// In en, this message translates to:
  /// **'Answer of {time}'**
  String exposureAnswered(String time);

  /// No description provided for @exposureSettings.
  ///
  /// In en, this message translates to:
  /// **'Settings'**
  String get exposureSettings;

  /// No description provided for @exposureEnabled.
  ///
  /// In en, this message translates to:
  /// **'Ask about the public addresses of my hosts'**
  String get exposureEnabled;

  /// No description provided for @exposureNotAllowed.
  ///
  /// In en, this message translates to:
  /// **'Switched off for this server (OPENLOG_SECURITY_EXPOSURE_URL or OPENLOG_SECURITY_ADDRESS_LOOKUPS).'**
  String get exposureNotAllowed;

  /// No description provided for @exposureAllowedPorts.
  ///
  /// In en, this message translates to:
  /// **'Allowed ports'**
  String get exposureAllowedPorts;

  /// No description provided for @exposureAllowedPortsHint.
  ///
  /// In en, this message translates to:
  /// **'Ports that are meant to be open. Every other open port is a finding.'**
  String get exposureAllowedPortsHint;

  /// No description provided for @exposureBadPorts.
  ///
  /// In en, this message translates to:
  /// **'Enter ports between 1 and 65535, separated by commas.'**
  String get exposureBadPorts;

  /// No description provided for @exposureAddresses.
  ///
  /// In en, this message translates to:
  /// **'Further public addresses'**
  String get exposureAddresses;

  /// No description provided for @exposureAddressesHint.
  ///
  /// In en, this message translates to:
  /// **'Such as that of a router in front of your servers. Only your own.'**
  String get exposureAddressesHint;

  /// No description provided for @exposureSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get exposureSave;

  /// No description provided for @exposureSaved.
  ///
  /// In en, this message translates to:
  /// **'Saved.'**
  String get exposureSaved;

  /// No description provided for @exposureNotSaved.
  ///
  /// In en, this message translates to:
  /// **'This could not be saved. Try again.'**
  String get exposureNotSaved;

  /// No description provided for @securityScannerTemplatesOff.
  ///
  /// In en, this message translates to:
  /// **'Newer Nuclei templates are not fetched.'**
  String get securityScannerTemplatesOff;

  /// No description provided for @securityScannerOthers.
  ///
  /// In en, this message translates to:
  /// **'Latest run per scanner and scope'**
  String get securityScannerOthers;

  /// No description provided for @roleSecurityReader.
  ///
  /// In en, this message translates to:
  /// **'Security reader'**
  String get roleSecurityReader;

  /// No description provided for @roleSecurityReaderHint.
  ///
  /// In en, this message translates to:
  /// **'Reads what a viewer reads and the security findings, and changes nothing.'**
  String get roleSecurityReaderHint;

  /// No description provided for @roleScanner.
  ///
  /// In en, this message translates to:
  /// **'Scanner'**
  String get roleScanner;

  /// No description provided for @roleScannerHint.
  ///
  /// In en, this message translates to:
  /// **'Only for openlog-scanner: takes the scan that is due and sends its results.'**
  String get roleScannerHint;

  /// No description provided for @changesUnusualFirst.
  ///
  /// In en, this message translates to:
  /// **'Unusual first'**
  String get changesUnusualFirst;

  /// No description provided for @changeDuringDeployment.
  ///
  /// In en, this message translates to:
  /// **'During a deployment'**
  String get changeDuringDeployment;

  /// No description provided for @changeDuringDeploymentHint.
  ///
  /// In en, this message translates to:
  /// **'A release usually changes this and there was one near it, so it is sorted after the others. That is not proof: whoever can send traces can make a deployment appear.'**
  String get changeDuringDeploymentHint;

  /// No description provided for @securityDeploymentHint.
  ///
  /// In en, this message translates to:
  /// **'Every change this finding reports happened next to a deployment. It is sorted after others of the same severity; its severity, fix target and notifications are the same. A deployment is what the traces say, not proof.'**
  String get securityDeploymentHint;

  /// No description provided for @attacksTitle.
  ///
  /// In en, this message translates to:
  /// **'Attacks'**
  String get attacksTitle;

  /// No description provided for @attackOne.
  ///
  /// In en, this message translates to:
  /// **'Attack'**
  String get attackOne;

  /// No description provided for @attacksIntro.
  ///
  /// In en, this message translates to:
  /// **'Findings that belong together: they share a public address or a file, or a user or program on one host, each within two hours of the next.'**
  String get attacksIntro;

  /// No description provided for @attacksEmpty.
  ///
  /// In en, this message translates to:
  /// **'No attack. A finding on its own is not one.'**
  String get attacksEmpty;

  /// No description provided for @attacksNotLoaded.
  ///
  /// In en, this message translates to:
  /// **'The attacks could not be loaded.'**
  String get attacksNotLoaded;

  /// No description provided for @attacksAll.
  ///
  /// In en, this message translates to:
  /// **'Show resolved ones too'**
  String get attacksAll;

  /// No description provided for @attackPartOf.
  ///
  /// In en, this message translates to:
  /// **'This finding is part of an attack.'**
  String get attackPartOf;

  /// No description provided for @attackOpen.
  ///
  /// In en, this message translates to:
  /// **'Open the attack'**
  String get attackOpen;

  /// No description provided for @attackOpenOf.
  ///
  /// In en, this message translates to:
  /// **'{open} of {total} open'**
  String attackOpenOf(int open, int total);

  /// No description provided for @attackRaised.
  ///
  /// In en, this message translates to:
  /// **'One step more severe than its worst finding: {reasons}.'**
  String attackRaised(String reasons);

  /// No description provided for @attackRaisedHosts.
  ///
  /// In en, this message translates to:
  /// **'it is on several hosts'**
  String get attackRaisedHosts;

  /// No description provided for @attackRaisedPhases.
  ///
  /// In en, this message translates to:
  /// **'it combines access, execution or network'**
  String get attackRaisedPhases;

  /// No description provided for @attackAcknowledge.
  ///
  /// In en, this message translates to:
  /// **'Acknowledge all'**
  String get attackAcknowledge;

  /// No description provided for @attackResolve.
  ///
  /// In en, this message translates to:
  /// **'Resolve all'**
  String get attackResolve;

  /// No description provided for @attackResolveTitle.
  ///
  /// In en, this message translates to:
  /// **'Resolve every finding of this attack?'**
  String get attackResolveTitle;

  /// No description provided for @attackReopen.
  ///
  /// In en, this message translates to:
  /// **'Reopen all'**
  String get attackReopen;

  /// No description provided for @attackTimeline.
  ///
  /// In en, this message translates to:
  /// **'Timeline'**
  String get attackTimeline;

  /// No description provided for @attackTimelineHint.
  ///
  /// In en, this message translates to:
  /// **'The samples its findings kept, oldest first. A finding keeps at most 10, so this is not everything that happened.'**
  String get attackTimelineHint;

  /// No description provided for @attackPhaseAccess.
  ///
  /// In en, this message translates to:
  /// **'Access'**
  String get attackPhaseAccess;

  /// No description provided for @attackPhaseExecution.
  ///
  /// In en, this message translates to:
  /// **'Execution'**
  String get attackPhaseExecution;

  /// No description provided for @attackPhaseNetwork.
  ///
  /// In en, this message translates to:
  /// **'Network'**
  String get attackPhaseNetwork;

  /// No description provided for @contextTitle.
  ///
  /// In en, this message translates to:
  /// **'When it opened'**
  String get contextTitle;

  /// No description provided for @contextSomeContainer.
  ///
  /// In en, this message translates to:
  /// **'Yes, which one is not known'**
  String get contextSomeContainer;

  /// No description provided for @contextProcess.
  ///
  /// In en, this message translates to:
  /// **'Program'**
  String get contextProcess;

  /// No description provided for @contextCommand.
  ///
  /// In en, this message translates to:
  /// **'Command'**
  String get contextCommand;

  /// No description provided for @contextParent.
  ///
  /// In en, this message translates to:
  /// **'Started by'**
  String get contextParent;

  /// No description provided for @contextKnownExploited.
  ///
  /// In en, this message translates to:
  /// **'Used in attacks (CISA KEV)'**
  String get contextKnownExploited;

  /// No description provided for @contextChain.
  ///
  /// In en, this message translates to:
  /// **'Program and its parents'**
  String get contextChain;

  /// No description provided for @contextPid.
  ///
  /// In en, this message translates to:
  /// **'Process ID'**
  String get contextPid;

  /// No description provided for @contextParentPid.
  ///
  /// In en, this message translates to:
  /// **'Parent process ID'**
  String get contextParentPid;

  /// No description provided for @contextDirectory.
  ///
  /// In en, this message translates to:
  /// **'Directory'**
  String get contextDirectory;

  /// No description provided for @contextUser.
  ///
  /// In en, this message translates to:
  /// **'User'**
  String get contextUser;

  /// No description provided for @contextTargetUser.
  ///
  /// In en, this message translates to:
  /// **'Ran as'**
  String get contextTargetUser;

  /// No description provided for @contextLoginUser.
  ///
  /// In en, this message translates to:
  /// **'Logged in as'**
  String get contextLoginUser;

  /// No description provided for @contextLoginMethod.
  ///
  /// In en, this message translates to:
  /// **'Login method'**
  String get contextLoginMethod;

  /// No description provided for @contextLoginAddress.
  ///
  /// In en, this message translates to:
  /// **'Last SSH login from'**
  String get contextLoginAddress;

  /// No description provided for @contextLoginAt.
  ///
  /// In en, this message translates to:
  /// **'Last SSH login at'**
  String get contextLoginAt;

  /// No description provided for @contextLoginOthers.
  ///
  /// In en, this message translates to:
  /// **'Same user also from'**
  String get contextLoginOthers;

  /// No description provided for @contextContainer.
  ///
  /// In en, this message translates to:
  /// **'Container'**
  String get contextContainer;

  /// No description provided for @contextImage.
  ///
  /// In en, this message translates to:
  /// **'Image'**
  String get contextImage;

  /// No description provided for @contextUnit.
  ///
  /// In en, this message translates to:
  /// **'systemd unit'**
  String get contextUnit;

  /// No description provided for @contextRemoteAddress.
  ///
  /// In en, this message translates to:
  /// **'Remote address'**
  String get contextRemoteAddress;

  /// No description provided for @contextRemotePort.
  ///
  /// In en, this message translates to:
  /// **'Remote port'**
  String get contextRemotePort;

  /// No description provided for @contextFile.
  ///
  /// In en, this message translates to:
  /// **'File'**
  String get contextFile;

  /// No description provided for @contextFileOwner.
  ///
  /// In en, this message translates to:
  /// **'File owner'**
  String get contextFileOwner;

  /// No description provided for @contextPackage.
  ///
  /// In en, this message translates to:
  /// **'Package'**
  String get contextPackage;

  /// No description provided for @addressTitle.
  ///
  /// In en, this message translates to:
  /// **'Addresses'**
  String get addressTitle;

  /// No description provided for @addressKindC2.
  ///
  /// In en, this message translates to:
  /// **'Controls malware'**
  String get addressKindC2;

  /// No description provided for @addressKindHijacked.
  ///
  /// In en, this message translates to:
  /// **'Criminal network'**
  String get addressKindHijacked;

  /// No description provided for @addressKindTor.
  ///
  /// In en, this message translates to:
  /// **'Tor exit'**
  String get addressKindTor;

  /// No description provided for @addressNotPublic.
  ///
  /// In en, this message translates to:
  /// **'Not a public address'**
  String get addressNotPublic;

  /// No description provided for @addressOwnHost.
  ///
  /// In en, this message translates to:
  /// **'One of your hosts: {name}'**
  String addressOwnHost(String name);

  /// No description provided for @addressReport.
  ///
  /// In en, this message translates to:
  /// **'AbuseIPDB score {score} of 100, {reports} reports in 90 days'**
  String addressReport(int score, int reports);

  /// No description provided for @addressNothing.
  ///
  /// In en, this message translates to:
  /// **'Nothing is known about it, or it was not looked up.'**
  String get addressNothing;

  /// No description provided for @timelineTitle.
  ///
  /// In en, this message translates to:
  /// **'Around this finding'**
  String get timelineTitle;

  /// No description provided for @timelineHint.
  ///
  /// In en, this message translates to:
  /// **'What openlog knows about the same host, service or address in the time around it. Opening it is written to the audit log.'**
  String get timelineHint;

  /// No description provided for @timelineShow.
  ///
  /// In en, this message translates to:
  /// **'Show the timeline'**
  String get timelineShow;

  /// No description provided for @timelineWindow.
  ///
  /// In en, this message translates to:
  /// **'Before and after'**
  String get timelineWindow;

  /// No description provided for @timelineWindow15m.
  ///
  /// In en, this message translates to:
  /// **'15 minutes'**
  String get timelineWindow15m;

  /// No description provided for @timelineWindow1h.
  ///
  /// In en, this message translates to:
  /// **'1 hour'**
  String get timelineWindow1h;

  /// No description provided for @timelineWindow6h.
  ///
  /// In en, this message translates to:
  /// **'6 hours'**
  String get timelineWindow6h;

  /// No description provided for @timelineWindow24h.
  ///
  /// In en, this message translates to:
  /// **'24 hours'**
  String get timelineWindow24h;

  /// No description provided for @timelineCorrelation.
  ///
  /// In en, this message translates to:
  /// **'These events are close in time. That is correlation: nothing here says that one caused another.'**
  String get timelineCorrelation;

  /// No description provided for @timelineAddresses.
  ///
  /// In en, this message translates to:
  /// **'Also looked for: {addresses}'**
  String timelineAddresses(String addresses);

  /// No description provided for @timelineFailed.
  ///
  /// In en, this message translates to:
  /// **'{source} could not be read, so events may be missing: {message}'**
  String timelineFailed(String source, String message);

  /// No description provided for @timelineCut.
  ///
  /// In en, this message translates to:
  /// **'Only part is shown, because there was too much: {sources}'**
  String timelineCut(String sources);

  /// No description provided for @timelineMissing.
  ///
  /// In en, this message translates to:
  /// **'Not recorded here: {sources}'**
  String timelineMissing(String sources);

  /// No description provided for @timelineTruncated.
  ///
  /// In en, this message translates to:
  /// **'Only the events closest to the finding are shown.'**
  String get timelineTruncated;

  /// No description provided for @timelineEmpty.
  ///
  /// In en, this message translates to:
  /// **'Nothing was recorded in this time. Traces, logs and changes are only kept for a while.'**
  String get timelineEmpty;

  /// No description provided for @timelineBetween.
  ///
  /// In en, this message translates to:
  /// **'Between {from} and {to}'**
  String timelineBetween(String from, String to);

  /// No description provided for @timelineTimes.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} time} other{{count} times}}'**
  String timelineTimes(int count);

  /// No description provided for @timelineService.
  ///
  /// In en, this message translates to:
  /// **'Service {name}'**
  String timelineService(String name);

  /// No description provided for @timelineAddress.
  ///
  /// In en, this message translates to:
  /// **'from {address}'**
  String timelineAddress(String address);

  /// No description provided for @timelineNewError.
  ///
  /// In en, this message translates to:
  /// **'New'**
  String get timelineNewError;

  /// No description provided for @timelineOpenTrace.
  ///
  /// In en, this message translates to:
  /// **'Open the trace'**
  String get timelineOpenTrace;

  /// No description provided for @timelineOpenFinding.
  ///
  /// In en, this message translates to:
  /// **'Open the finding'**
  String get timelineOpenFinding;

  /// No description provided for @timelineSourceFindings.
  ///
  /// In en, this message translates to:
  /// **'Findings'**
  String get timelineSourceFindings;

  /// No description provided for @timelineSourceRequests.
  ///
  /// In en, this message translates to:
  /// **'Requests'**
  String get timelineSourceRequests;

  /// No description provided for @timelineSourceErrors.
  ///
  /// In en, this message translates to:
  /// **'Errors'**
  String get timelineSourceErrors;

  /// No description provided for @timelineSourceLogins.
  ///
  /// In en, this message translates to:
  /// **'Logins'**
  String get timelineSourceLogins;

  /// No description provided for @timelineSourceChanges.
  ///
  /// In en, this message translates to:
  /// **'Changes'**
  String get timelineSourceChanges;

  /// No description provided for @timelineSourceDeployments.
  ///
  /// In en, this message translates to:
  /// **'Deployments'**
  String get timelineSourceDeployments;

  /// No description provided for @timelineSourceHostEvents.
  ///
  /// In en, this message translates to:
  /// **'Processes and connections'**
  String get timelineSourceHostEvents;

  /// No description provided for @timelineRelationThis.
  ///
  /// In en, this message translates to:
  /// **'This finding'**
  String get timelineRelationThis;

  /// No description provided for @timelineRelationSubject.
  ///
  /// In en, this message translates to:
  /// **'Same subject'**
  String get timelineRelationSubject;

  /// No description provided for @timelineRelationHost.
  ///
  /// In en, this message translates to:
  /// **'Same host'**
  String get timelineRelationHost;

  /// No description provided for @timelineRelationService.
  ///
  /// In en, this message translates to:
  /// **'Same service'**
  String get timelineRelationService;

  /// No description provided for @timelineRelationAddress.
  ///
  /// In en, this message translates to:
  /// **'Same address'**
  String get timelineRelationAddress;

  /// No description provided for @timelineTypeFinding.
  ///
  /// In en, this message translates to:
  /// **'Finding'**
  String get timelineTypeFinding;

  /// No description provided for @timelineTypeFindingOpened.
  ///
  /// In en, this message translates to:
  /// **'Finding opened'**
  String get timelineTypeFindingOpened;

  /// No description provided for @timelineTypeFindingResolved.
  ///
  /// In en, this message translates to:
  /// **'Finding resolved'**
  String get timelineTypeFindingResolved;

  /// No description provided for @timelineTypeProbe.
  ///
  /// In en, this message translates to:
  /// **'Probing requests'**
  String get timelineTypeProbe;

  /// No description provided for @timelineTypeStatusBurst.
  ///
  /// In en, this message translates to:
  /// **'Many refused or failed requests'**
  String get timelineTypeStatusBurst;

  /// No description provided for @timelineTypeNewRoute.
  ///
  /// In en, this message translates to:
  /// **'Route not used in the week before'**
  String get timelineTypeNewRoute;

  /// No description provided for @timelineTypeAddressRequests.
  ///
  /// In en, this message translates to:
  /// **'Requests from the address'**
  String get timelineTypeAddressRequests;

  /// No description provided for @timelineTypeError.
  ///
  /// In en, this message translates to:
  /// **'Error'**
  String get timelineTypeError;

  /// No description provided for @timelineTypeLoginOk.
  ///
  /// In en, this message translates to:
  /// **'SSH login'**
  String get timelineTypeLoginOk;

  /// No description provided for @timelineTypeLoginFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed SSH logins'**
  String get timelineTypeLoginFailed;

  /// No description provided for @timelineTypeInventoryChange.
  ///
  /// In en, this message translates to:
  /// **'Inventory change'**
  String get timelineTypeInventoryChange;

  /// No description provided for @timelineTypeDeployment.
  ///
  /// In en, this message translates to:
  /// **'Deployment'**
  String get timelineTypeDeployment;

  /// No description provided for @timelineTypeProcess.
  ///
  /// In en, this message translates to:
  /// **'Process started'**
  String get timelineTypeProcess;

  /// No description provided for @timelineTypeConnection.
  ///
  /// In en, this message translates to:
  /// **'Connection opened'**
  String get timelineTypeConnection;

  /// No description provided for @timelineTypeFile.
  ///
  /// In en, this message translates to:
  /// **'File changed'**
  String get timelineTypeFile;

  /// No description provided for @timelineDetailRule.
  ///
  /// In en, this message translates to:
  /// **'Rule'**
  String get timelineDetailRule;

  /// No description provided for @timelineDetailSource.
  ///
  /// In en, this message translates to:
  /// **'Source'**
  String get timelineDetailSource;

  /// No description provided for @timelineDetailStatus.
  ///
  /// In en, this message translates to:
  /// **'Status'**
  String get timelineDetailStatus;

  /// No description provided for @timelineDetailAnswered.
  ///
  /// In en, this message translates to:
  /// **'Answered with success'**
  String get timelineDetailAnswered;

  /// No description provided for @timelineDetailTool.
  ///
  /// In en, this message translates to:
  /// **'Tool'**
  String get timelineDetailTool;

  /// No description provided for @timelineDetailRefused.
  ///
  /// In en, this message translates to:
  /// **'Refused or failed'**
  String get timelineDetailRefused;

  /// No description provided for @timelineDetailErrorType.
  ///
  /// In en, this message translates to:
  /// **'Error type'**
  String get timelineDetailErrorType;

  /// No description provided for @timelineDetailUser.
  ///
  /// In en, this message translates to:
  /// **'User'**
  String get timelineDetailUser;

  /// No description provided for @timelineDetailCategory.
  ///
  /// In en, this message translates to:
  /// **'Category'**
  String get timelineDetailCategory;

  /// No description provided for @timelineDetailKind.
  ///
  /// In en, this message translates to:
  /// **'Change'**
  String get timelineDetailKind;

  /// No description provided for @timelineDetailPackage.
  ///
  /// In en, this message translates to:
  /// **'Package'**
  String get timelineDetailPackage;

  /// No description provided for @timelineDetailPrevious.
  ///
  /// In en, this message translates to:
  /// **'Before'**
  String get timelineDetailPrevious;

  /// No description provided for @timelineDetailEnvironment.
  ///
  /// In en, this message translates to:
  /// **'Environment'**
  String get timelineDetailEnvironment;

  /// No description provided for @serviceTabLibraries.
  ///
  /// In en, this message translates to:
  /// **'Libraries'**
  String get serviceTabLibraries;

  /// No description provided for @appVulnsTitle.
  ///
  /// In en, this message translates to:
  /// **'Libraries of applications'**
  String get appVulnsTitle;

  /// No description provided for @appVulnsHint.
  ///
  /// In en, this message translates to:
  /// **'What to fix first is on top: exploited in the wild, then in use, then severity. “Installed” means that no agent saw it in use, not that it is unused.'**
  String get appVulnsHint;

  /// No description provided for @appVulnsLoaded.
  ///
  /// In en, this message translates to:
  /// **'In use'**
  String get appVulnsLoaded;

  /// No description provided for @appVulnsInstalled.
  ///
  /// In en, this message translates to:
  /// **'Installed'**
  String get appVulnsInstalled;

  /// No description provided for @appVulnsNoFix.
  ///
  /// In en, this message translates to:
  /// **'No fixed version is known.'**
  String get appVulnsNoFix;

  /// No description provided for @appVulnsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No vulnerable library found.'**
  String get appVulnsEmpty;

  /// No description provided for @appVulnsEmptyHint.
  ///
  /// In en, this message translates to:
  /// **'That says something only for applications whose openlog agent reports its libraries: Node.js, Go, PHP (Composer) and Python.'**
  String get appVulnsEmptyHint;

  /// No description provided for @librariesVulnerable.
  ///
  /// In en, this message translates to:
  /// **'Vulnerable'**
  String get librariesVulnerable;

  /// No description provided for @librariesAll.
  ///
  /// In en, this message translates to:
  /// **'All libraries'**
  String get librariesAll;

  /// No description provided for @librariesReported.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{From {count} report, the newest {when}} other{From {count} reports, the newest {when}}}'**
  String librariesReported(int count, String when);

  /// No description provided for @librariesTruncated.
  ///
  /// In en, this message translates to:
  /// **'A list was longer than is taken, so some libraries are missing here and were not checked.'**
  String get librariesTruncated;

  /// No description provided for @librariesUnmatched.
  ///
  /// In en, this message translates to:
  /// **'openlog has no advisories for {ecosystems}, so these libraries were not checked.'**
  String librariesUnmatched(String ecosystems);

  /// No description provided for @librariesNone.
  ///
  /// In en, this message translates to:
  /// **'This service has not reported its libraries.'**
  String get librariesNone;

  /// No description provided for @librariesNoneHint.
  ///
  /// In en, this message translates to:
  /// **'The openlog agents for Node.js, Go, PHP (Composer) and Python send them once per start; update the agent and restart the application.'**
  String get librariesNoneHint;

  /// No description provided for @librariesSearch.
  ///
  /// In en, this message translates to:
  /// **'Library contains'**
  String get librariesSearch;

  /// No description provided for @librariesNoMatch.
  ///
  /// In en, this message translates to:
  /// **'No library matches.'**
  String get librariesNoMatch;

  /// No description provided for @librariesHosts.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} host} other{{count} hosts}}'**
  String librariesHosts(int count);

  /// No description provided for @vulnWorkCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} thing to do now} other{{count} things to do now}}'**
  String vulnWorkCount(int count);

  /// No description provided for @vulnWorkNone.
  ///
  /// In en, this message translates to:
  /// **'Nothing to do now'**
  String get vulnWorkNone;

  /// No description provided for @vulnWorkNoneChecked.
  ///
  /// In en, this message translates to:
  /// **'Nothing to do on the hosts that were checked'**
  String get vulnWorkNoneChecked;

  /// No description provided for @vulnWorkUnknown.
  ///
  /// In en, this message translates to:
  /// **'Nobody has looked yet'**
  String get vulnWorkUnknown;

  /// No description provided for @vulnWorkNoneHint.
  ///
  /// In en, this message translates to:
  /// **'{n} vulnerabilities are waiting for a fix.'**
  String vulnWorkNoneHint(String n);

  /// No description provided for @vulnWorkChecked.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{{count} host checked} other{{count} hosts checked}}'**
  String vulnWorkChecked(int count);

  /// No description provided for @vulnWorkVulns.
  ///
  /// In en, this message translates to:
  /// **'{n} CVE'**
  String vulnWorkVulns(String n);

  /// No description provided for @vulnWorkWaiting.
  ///
  /// In en, this message translates to:
  /// **'Not work for now'**
  String get vulnWorkWaiting;

  /// No description provided for @vulnWaitingNoFix.
  ///
  /// In en, this message translates to:
  /// **'No fix yet'**
  String get vulnWaitingNoFix;

  /// No description provided for @vulnWaitingSubscription.
  ///
  /// In en, this message translates to:
  /// **'Subscription only'**
  String get vulnWaitingSubscription;

  /// No description provided for @vulnWaitingOldKernels.
  ///
  /// In en, this message translates to:
  /// **'Old kernels'**
  String get vulnWaitingOldKernels;

  /// No description provided for @vulnWaitingLow.
  ///
  /// In en, this message translates to:
  /// **'Medium and low'**
  String get vulnWaitingLow;

  /// No description provided for @vulnWaitingNoFixHint.
  ///
  /// In en, this message translates to:
  /// **'The distribution has published no fix. It becomes work here as soon as there is one.'**
  String get vulnWaitingNoFixHint;

  /// No description provided for @vulnWaitingSubscriptionHint.
  ///
  /// In en, this message translates to:
  /// **'The fix exists and only subscribers get it, such as with Ubuntu Pro.'**
  String get vulnWaitingSubscriptionHint;

  /// No description provided for @vulnWaitingOldKernelsHint.
  ///
  /// In en, this message translates to:
  /// **'Kernels that are installed and not running. Removing them frees disk space too.'**
  String get vulnWaitingOldKernelsHint;

  /// No description provided for @vulnWaitingLowHint.
  ///
  /// In en, this message translates to:
  /// **'There is a fix, and none of the flaws is critical, high, exploited or open to the network. An ordinary update closes them.'**
  String get vulnWaitingLowHint;

  /// No description provided for @vulnActionUpdate.
  ///
  /// In en, this message translates to:
  /// **'Update {package}'**
  String vulnActionUpdate(String package);

  /// No description provided for @vulnActionReboot.
  ///
  /// In en, this message translates to:
  /// **'Reboot'**
  String get vulnActionReboot;

  /// No description provided for @vulnActionUpdateReboot.
  ///
  /// In en, this message translates to:
  /// **'Update the kernel and reboot'**
  String get vulnActionUpdateReboot;

  /// No description provided for @vulnActionRemoveKernel.
  ///
  /// In en, this message translates to:
  /// **'Remove old kernels'**
  String get vulnActionRemoveKernel;

  /// No description provided for @vulnActionSubscription.
  ///
  /// In en, this message translates to:
  /// **'{package}: needs {subscription}'**
  String vulnActionSubscription(String package, String subscription);

  /// No description provided for @vulnActionNoFix.
  ///
  /// In en, this message translates to:
  /// **'{package}: no fix, limit access to it'**
  String vulnActionNoFix(String package);

  /// No description provided for @vulnExplainUpdate.
  ///
  /// In en, this message translates to:
  /// **'Installing {to} closes everything listed here.'**
  String vulnExplainUpdate(String to);

  /// No description provided for @vulnExplainReboot.
  ///
  /// In en, this message translates to:
  /// **'The fixed kernel {to} is installed, and {from} is still running. Only the reboot is missing.'**
  String vulnExplainReboot(String to, String from);

  /// No description provided for @vulnExplainUpdateReboot.
  ///
  /// In en, this message translates to:
  /// **'The running kernel {from} has a fix that is not installed yet. It takes effect with the reboot.'**
  String vulnExplainUpdateReboot(String from);

  /// No description provided for @vulnExplainRemoveKernel.
  ///
  /// In en, this message translates to:
  /// **'Only kernels that are not running have these flaws. Nobody can use them until the host boots one of them.'**
  String get vulnExplainRemoveKernel;

  /// No description provided for @vulnExplainSubscription.
  ///
  /// In en, this message translates to:
  /// **'The fix {to} is only for subscribers of {subscription}. Until then, limit who can reach {package}, or accept the risk.'**
  String vulnExplainSubscription(
    String to,
    String subscription,
    String package,
  );

  /// No description provided for @vulnExplainNoFix.
  ///
  /// In en, this message translates to:
  /// **'The distribution has no fix for {package}. Limit who can reach it, turn it off where nobody needs it, or accept the risk.'**
  String vulnExplainNoFix(String package);

  /// No description provided for @vulnActionRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove {packages}'**
  String vulnActionRemove(String packages);

  /// No description provided for @vulnExplainRemove.
  ///
  /// In en, this message translates to:
  /// **'The distribution builds {package} {to} without {packages}, so the installed {from} never gets an update. The first command only shows what would go. Stop when something you need is in its list, otherwise run the second.'**
  String vulnExplainRemove(
    String package,
    String to,
    String packages,
    String from,
  );

  /// No description provided for @vulnNoteHeld.
  ///
  /// In en, this message translates to:
  /// **'{packages}: on hold. apt asks before it changes a held package, and an ordinary upgrade skips it. Find out why somebody put it on hold before you say yes.'**
  String vulnNoteHeld(String packages);

  /// No description provided for @vulnNoteNotOffered.
  ///
  /// In en, this message translates to:
  /// **'{packages}: the repositories did not have the fix when the host last read them. If the command finds nothing either, the security repository is missing there or its mirror is behind.'**
  String vulnNoteNotOffered(String packages);

  /// No description provided for @vulnNoteNotOfferedVersion.
  ///
  /// In en, this message translates to:
  /// **'{packages}: the repositories had only {version} when the host last read them. If the command finds nothing newer, the security repository is missing there or its mirror is behind.'**
  String vulnNoteNotOfferedVersion(String packages, String version);

  /// No description provided for @vulnNoteOthersFixed.
  ///
  /// In en, this message translates to:
  /// **'{packages}: other packages of {package} already have the fix. Either the last update left this one out, and the command above brings it, or the distribution no longer builds it. Run the first command below: when it shows no newer version, remove the package. The second only shows what would go. Stop when something you need is in its list.'**
  String vulnNoteOthersFixed(String packages, String package);

  /// No description provided for @vulnNoteDropped.
  ///
  /// In en, this message translates to:
  /// **'{packages}: the distribution no longer builds it, so the command above leaves it out. The first command below only shows what would go. Stop when something you need is in its list, otherwise run the second.'**
  String vulnNoteDropped(String packages);

  /// No description provided for @vulnNoteCheck.
  ///
  /// In en, this message translates to:
  /// **'If nothing is upgraded, this shows what the host\'s repositories have. No newer version: the fix has not reached them, or the distribution no longer builds the package. A newer one: the package is on hold or pinned.'**
  String get vulnNoteCheck;

  /// No description provided for @vulnNoteKeptBack.
  ///
  /// In en, this message translates to:
  /// **'If apt leaves the kernel out: “kept back” mostly means a package on hold, and this lists those. “Deferred due to phasing” means that Ubuntu hands the update out step by step, and it comes by itself within days.'**
  String get vulnNoteKeptBack;

  /// No description provided for @vulnBlockedHeld.
  ///
  /// In en, this message translates to:
  /// **'On hold'**
  String get vulnBlockedHeld;

  /// No description provided for @vulnBlockedNotOffered.
  ///
  /// In en, this message translates to:
  /// **'Not in the host\'s repositories'**
  String get vulnBlockedNotOffered;

  /// No description provided for @vulnBlockedNotOfferedVersion.
  ///
  /// In en, this message translates to:
  /// **'The host\'s repositories only have {version}'**
  String vulnBlockedNotOfferedVersion(String version);

  /// No description provided for @vulnBlockedOthersFixed.
  ///
  /// In en, this message translates to:
  /// **'Other packages of it have the fix'**
  String get vulnBlockedOthersFixed;

  /// No description provided for @vulnBlockedDropped.
  ///
  /// In en, this message translates to:
  /// **'No longer built by the distribution: remove it'**
  String get vulnBlockedDropped;

  /// No description provided for @vulnActionOther.
  ///
  /// In en, this message translates to:
  /// **'{package}: see the commands'**
  String vulnActionOther(String package);

  /// No description provided for @vulnExplainOther.
  ///
  /// In en, this message translates to:
  /// **'This version of the app does not know this kind of work yet. The commands come from the server; read what they do before you run them.'**
  String get vulnExplainOther;

  /// No description provided for @vulnNoteHosts.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{On {count} host} other{On {count} hosts}}'**
  String vulnNoteHosts(int count);

  /// No description provided for @vulnWorkNeverRuns.
  ///
  /// In en, this message translates to:
  /// **'openlog only reads. Run the command on the host yourself.'**
  String get vulnWorkNeverRuns;

  /// No description provided for @vulnWorkCopy.
  ///
  /// In en, this message translates to:
  /// **'Copy the command'**
  String get vulnWorkCopy;

  /// No description provided for @vulnWorkGone.
  ///
  /// In en, this message translates to:
  /// **'Nothing is open here any more.'**
  String get vulnWorkGone;

  /// No description provided for @vulnAllCves.
  ///
  /// In en, this message translates to:
  /// **'Every CVE'**
  String get vulnAllCves;

  /// No description provided for @vulnSearch.
  ///
  /// In en, this message translates to:
  /// **'Package or CVE'**
  String get vulnSearch;

  /// No description provided for @navGroupInfrastructure.
  ///
  /// In en, this message translates to:
  /// **'Infrastructure'**
  String get navGroupInfrastructure;

  /// No description provided for @navGroupApplications.
  ///
  /// In en, this message translates to:
  /// **'Applications'**
  String get navGroupApplications;

  /// No description provided for @navGroupExplore.
  ///
  /// In en, this message translates to:
  /// **'Explore'**
  String get navGroupExplore;

  /// No description provided for @navGroupChecks.
  ///
  /// In en, this message translates to:
  /// **'Checks'**
  String get navGroupChecks;

  /// No description provided for @navGroupSecurity.
  ///
  /// In en, this message translates to:
  /// **'Security'**
  String get navGroupSecurity;

  /// No description provided for @navGroupManage.
  ///
  /// In en, this message translates to:
  /// **'Administration'**
  String get navGroupManage;

  /// No description provided for @navAlertRules.
  ///
  /// In en, this message translates to:
  /// **'Alert settings'**
  String get navAlertRules;

  /// No description provided for @navFindings.
  ///
  /// In en, this message translates to:
  /// **'Findings'**
  String get navFindings;

  /// No description provided for @navOpenIncidents.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 open incident} other{{count} open incidents}}'**
  String navOpenIncidents(int count);

  /// No description provided for @incidentTitleAbove.
  ///
  /// In en, this message translates to:
  /// **'{metric} {value} (limit {limit})'**
  String incidentTitleAbove(String metric, String value, String limit);

  /// No description provided for @incidentTitleBelow.
  ///
  /// In en, this message translates to:
  /// **'{metric} {value} (at least {limit})'**
  String incidentTitleBelow(String metric, String value, String limit);

  /// No description provided for @incidentMetricCpu.
  ///
  /// In en, this message translates to:
  /// **'CPU'**
  String get incidentMetricCpu;

  /// No description provided for @incidentMetricMemory.
  ///
  /// In en, this message translates to:
  /// **'memory'**
  String get incidentMetricMemory;

  /// No description provided for @incidentMetricDisk.
  ///
  /// In en, this message translates to:
  /// **'disk'**
  String get incidentMetricDisk;

  /// No description provided for @incidentMetricErrorRate.
  ///
  /// In en, this message translates to:
  /// **'error rate'**
  String get incidentMetricErrorRate;

  /// No description provided for @incidentMetricThroughput.
  ///
  /// In en, this message translates to:
  /// **'throughput'**
  String get incidentMetricThroughput;

  /// No description provided for @incidentMetricErrors.
  ///
  /// In en, this message translates to:
  /// **'errors'**
  String get incidentMetricErrors;

  /// No description provided for @incidentMetricAvg.
  ///
  /// In en, this message translates to:
  /// **'average duration'**
  String get incidentMetricAvg;

  /// No description provided for @incidentMetricP95.
  ///
  /// In en, this message translates to:
  /// **'p95 duration'**
  String get incidentMetricP95;

  /// No description provided for @incidentMetricP99.
  ///
  /// In en, this message translates to:
  /// **'p99 duration'**
  String get incidentMetricP99;

  /// No description provided for @incidentChart.
  ///
  /// In en, this message translates to:
  /// **'{metric} and its limit'**
  String incidentChart(String metric);

  /// No description provided for @incidentChartNone.
  ///
  /// In en, this message translates to:
  /// **'No evaluations are kept for this time.'**
  String get incidentChartNone;

  /// No description provided for @incidentOpenHost.
  ///
  /// In en, this message translates to:
  /// **'Open the host'**
  String get incidentOpenHost;

  /// No description provided for @incidentLogsThen.
  ///
  /// In en, this message translates to:
  /// **'Logs at that moment'**
  String get incidentLogsThen;

  /// No description provided for @incidentChangesThen.
  ///
  /// In en, this message translates to:
  /// **'Changes before it'**
  String get incidentChangesThen;

  /// No description provided for @securityBulkUndo.
  ///
  /// In en, this message translates to:
  /// **'Undo'**
  String get securityBulkUndo;

  /// No description provided for @securityBulkUndone.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 finding is as it was.} other{{count} findings are as they were.}}'**
  String securityBulkUndone(int count);

  /// No description provided for @hostFindings.
  ///
  /// In en, this message translates to:
  /// **'Open findings'**
  String get hostFindings;

  /// No description provided for @hostNoFindings.
  ///
  /// In en, this message translates to:
  /// **'No open finding on this host.'**
  String get hostNoFindings;

  /// No description provided for @hostAllFindings.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 open finding} other{{count} open findings}}'**
  String hostAllFindings(int count);

  /// No description provided for @hostNoSensor.
  ///
  /// In en, this message translates to:
  /// **'The security sensor is not installed on this host.'**
  String get hostNoSensor;

  /// No description provided for @hostNoSensorHint.
  ///
  /// In en, this message translates to:
  /// **'The findings above come from the system log and from scans. The sensor also sees changed SSH keys, sudo rules, services and cron jobs, the programs that start, and where they connect. Install it with the command under Add data in the web console.'**
  String get hostNoSensorHint;

  /// No description provided for @invNetworkNeighbor.
  ///
  /// In en, this message translates to:
  /// **'Network neighbours'**
  String get invNetworkNeighbor;

  /// No description provided for @securityScanDiscovery.
  ///
  /// In en, this message translates to:
  /// **'Who is on a network'**
  String get securityScanDiscovery;

  /// No description provided for @machinesTitle.
  ///
  /// In en, this message translates to:
  /// **'Machines without an agent'**
  String get machinesTitle;

  /// No description provided for @machinesIntro.
  ///
  /// In en, this message translates to:
  /// **'Your hosts already know these machines: they are in a neighbour table or at the other end of a connection. An entry closes by itself when its agent reports.'**
  String get machinesIntro;

  /// No description provided for @machinesReporting.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} host reported its neighbours in the last 24 hours.} other{{count} hosts reported their neighbours in the last 24 hours.}}'**
  String machinesReporting(int count);

  /// No description provided for @machinesSearch.
  ///
  /// In en, this message translates to:
  /// **'Address, name or hardware address'**
  String get machinesSearch;

  /// No description provided for @machinesEmpty.
  ///
  /// In en, this message translates to:
  /// **'Every machine your hosts know has an agent.'**
  String get machinesEmpty;

  /// No description provided for @machinesEmptyFiltered.
  ///
  /// In en, this message translates to:
  /// **'No machine matches.'**
  String get machinesEmptyFiltered;

  /// No description provided for @machinesNobodyLooks.
  ///
  /// In en, this message translates to:
  /// **'No host reports its neighbours yet. It needs an up-to-date infra agent on Linux.'**
  String get machinesNobodyLooks;

  /// No description provided for @machinesAlertNew.
  ///
  /// In en, this message translates to:
  /// **'Report new machines as findings'**
  String get machinesAlertNew;

  /// No description provided for @machinesAlertNewHint.
  ///
  /// In en, this message translates to:
  /// **'Medium severity. What turns up in the first 7 days is not reported.'**
  String get machinesAlertNewHint;

  /// No description provided for @machinesLearning.
  ///
  /// In en, this message translates to:
  /// **'Learning until {time}'**
  String machinesLearning(String time);

  /// No description provided for @machinesWithoutSensor.
  ///
  /// In en, this message translates to:
  /// **'{count} of {total} Linux hosts have no security sensor'**
  String machinesWithoutSensor(int count, int total);

  /// No description provided for @machineStateAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get machineStateAll;

  /// No description provided for @machineStateNew.
  ///
  /// In en, this message translates to:
  /// **'New'**
  String get machineStateNew;

  /// No description provided for @machineStateInstall.
  ///
  /// In en, this message translates to:
  /// **'Install an agent'**
  String get machineStateInstall;

  /// No description provided for @machineStateCannotInstall.
  ///
  /// In en, this message translates to:
  /// **'Cannot have one'**
  String get machineStateCannotInstall;

  /// No description provided for @machineStateNotOurs.
  ///
  /// In en, this message translates to:
  /// **'Not ours'**
  String get machineStateNotOurs;

  /// No description provided for @machineStateIgnored.
  ///
  /// In en, this message translates to:
  /// **'Ignored'**
  String get machineStateIgnored;

  /// No description provided for @machineStateClosed.
  ///
  /// In en, this message translates to:
  /// **'Has an agent now'**
  String get machineStateClosed;

  /// No description provided for @machineDecideCannotInstall.
  ///
  /// In en, this message translates to:
  /// **'Cannot have an agent'**
  String get machineDecideCannotInstall;

  /// No description provided for @machineDecideIgnore.
  ///
  /// In en, this message translates to:
  /// **'Ignore until a date'**
  String get machineDecideIgnore;

  /// No description provided for @machineDecideNew.
  ///
  /// In en, this message translates to:
  /// **'Take the decision back'**
  String get machineDecideNew;

  /// No description provided for @machineDecide.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{What happens with {count} machine?} other{What happens with {count} machines?}}'**
  String machineDecide(int count);

  /// No description provided for @machineChooseDate.
  ///
  /// In en, this message translates to:
  /// **'Choose a date'**
  String get machineChooseDate;

  /// No description provided for @machineReason.
  ///
  /// In en, this message translates to:
  /// **'Note (optional)'**
  String get machineReason;

  /// No description provided for @machineReasonRequired.
  ///
  /// In en, this message translates to:
  /// **'Why it cannot have one'**
  String get machineReasonRequired;

  /// No description provided for @machineApply.
  ///
  /// In en, this message translates to:
  /// **'Apply'**
  String get machineApply;

  /// No description provided for @machineSystemNetworkDevice.
  ///
  /// In en, this message translates to:
  /// **'Network device'**
  String get machineSystemNetworkDevice;

  /// No description provided for @machineSystemPrinter.
  ///
  /// In en, this message translates to:
  /// **'Printer'**
  String get machineSystemPrinter;

  /// No description provided for @machineGuessPossible.
  ///
  /// In en, this message translates to:
  /// **'Possibly {system}'**
  String machineGuessPossible(String system);

  /// No description provided for @machineGuessUnknown.
  ///
  /// In en, this message translates to:
  /// **'Kind of system not known'**
  String get machineGuessUnknown;

  /// No description provided for @machineReasonSsh.
  ///
  /// In en, this message translates to:
  /// **'SSH says: {detail}'**
  String machineReasonSsh(String detail);

  /// No description provided for @machineReasonTitle.
  ///
  /// In en, this message translates to:
  /// **'Its page is called: {detail}'**
  String machineReasonTitle(String detail);

  /// No description provided for @machineReasonPorts.
  ///
  /// In en, this message translates to:
  /// **'Open ports: {detail}'**
  String machineReasonPorts(String detail);

  /// No description provided for @machineReasonGateway.
  ///
  /// In en, this message translates to:
  /// **'A host sends its traffic through it'**
  String get machineReasonGateway;

  /// No description provided for @machinePageTitle.
  ///
  /// In en, this message translates to:
  /// **'Page title: {title}'**
  String machinePageTitle(String title);

  /// No description provided for @machineCertificate.
  ///
  /// In en, this message translates to:
  /// **'Certificate for {names}'**
  String machineCertificate(String names);

  /// No description provided for @machineAlsoAt.
  ///
  /// In en, this message translates to:
  /// **'Also seen at {addresses}'**
  String machineAlsoAt(String addresses);

  /// No description provided for @machineRandomMac.
  ///
  /// In en, this message translates to:
  /// **'made up, as phones and containers do'**
  String get machineRandomMac;

  /// No description provided for @machineSeenBy.
  ///
  /// In en, this message translates to:
  /// **'Seen by {who}'**
  String machineSeenBy(String who);

  /// No description provided for @machineScannerIn.
  ///
  /// In en, this message translates to:
  /// **'the scanner in {network}'**
  String machineScannerIn(String network);

  /// No description provided for @machineMore.
  ///
  /// In en, this message translates to:
  /// **'and {count} more'**
  String machineMore(int count);

  /// No description provided for @machineViaNeighbor.
  ///
  /// In en, this message translates to:
  /// **'on its network'**
  String get machineViaNeighbor;

  /// No description provided for @machineViaConnection.
  ///
  /// In en, this message translates to:
  /// **'connected'**
  String get machineViaConnection;

  /// No description provided for @machineViaProbe.
  ///
  /// In en, this message translates to:
  /// **'scan'**
  String get machineViaProbe;

  /// No description provided for @machineSortAddress.
  ///
  /// In en, this message translates to:
  /// **'Address'**
  String get machineSortAddress;

  /// No description provided for @machineSortName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get machineSortName;

  /// No description provided for @machineSortFirstSeen.
  ///
  /// In en, this message translates to:
  /// **'First seen'**
  String get machineSortFirstSeen;

  /// No description provided for @machineSortLastSeen.
  ///
  /// In en, this message translates to:
  /// **'Last seen'**
  String get machineSortLastSeen;

  /// No description provided for @machineIgnoredUntil.
  ///
  /// In en, this message translates to:
  /// **'Ignored until {time}'**
  String machineIgnoredUntil(String time);

  /// No description provided for @machineInstallCommand.
  ///
  /// In en, this message translates to:
  /// **'Show the install command in the web console'**
  String get machineInstallCommand;

  /// No description provided for @machineNoAgent.
  ///
  /// In en, this message translates to:
  /// **'There is no openlog agent for this kind of system.'**
  String get machineNoAgent;

  /// No description provided for @machineOpenHost.
  ///
  /// In en, this message translates to:
  /// **'Open the host'**
  String get machineOpenHost;

  /// No description provided for @blockingTitle.
  ///
  /// In en, this message translates to:
  /// **'Block an address'**
  String get blockingTitle;

  /// No description provided for @blockingBlockAddress.
  ///
  /// In en, this message translates to:
  /// **'Block address'**
  String get blockingBlockAddress;

  /// No description provided for @blockingBlock.
  ///
  /// In en, this message translates to:
  /// **'Block'**
  String get blockingBlock;

  /// No description provided for @blockingRenew.
  ///
  /// In en, this message translates to:
  /// **'Renew'**
  String get blockingRenew;

  /// No description provided for @blockingIntro.
  ///
  /// In en, this message translates to:
  /// **'A block takes effect at your firewall, never on a host. It ends by itself.'**
  String get blockingIntro;

  /// No description provided for @blockingAddress.
  ///
  /// In en, this message translates to:
  /// **'Address'**
  String get blockingAddress;

  /// No description provided for @blockingDuration.
  ///
  /// In en, this message translates to:
  /// **'For'**
  String get blockingDuration;

  /// No description provided for @blockingWhere.
  ///
  /// In en, this message translates to:
  /// **'Firewalls'**
  String get blockingWhere;

  /// No description provided for @blockingKindsFeed.
  ///
  /// In en, this message translates to:
  /// **'Fetched list'**
  String get blockingKindsFeed;

  /// No description provided for @blockingKindsPfsense.
  ///
  /// In en, this message translates to:
  /// **'pfSense'**
  String get blockingKindsPfsense;

  /// No description provided for @blockingKindsCloudflare.
  ///
  /// In en, this message translates to:
  /// **'Cloudflare'**
  String get blockingKindsCloudflare;

  /// No description provided for @blockingFeedWaits.
  ///
  /// In en, this message translates to:
  /// **'A fetched list: the block starts, and ends, when the firewall fetches the list the next time.'**
  String get blockingFeedWaits;

  /// No description provided for @blockingCode.
  ///
  /// In en, this message translates to:
  /// **'Two-factor code'**
  String get blockingCode;

  /// No description provided for @blockingNoFirewall.
  ///
  /// In en, this message translates to:
  /// **'No firewall is set up, so nothing can be blocked.'**
  String get blockingNoFirewall;

  /// No description provided for @blockingSetUp.
  ///
  /// In en, this message translates to:
  /// **'Set one up'**
  String get blockingSetUp;

  /// No description provided for @blockingRefusedInvalid.
  ///
  /// In en, this message translates to:
  /// **'This is not an IP address.'**
  String get blockingRefusedInvalid;

  /// No description provided for @blockingRefusedRange.
  ///
  /// In en, this message translates to:
  /// **'Only a single address can be blocked, not a range or a list.'**
  String get blockingRefusedRange;

  /// No description provided for @blockingRefusedPrivate.
  ///
  /// In en, this message translates to:
  /// **'This is a private address. A block is for addresses on the internet.'**
  String get blockingRefusedPrivate;

  /// No description provided for @blockingRefusedReserved.
  ///
  /// In en, this message translates to:
  /// **'This address is reserved for special use.'**
  String get blockingRefusedReserved;

  /// No description provided for @blockingRefusedProxy.
  ///
  /// In en, this message translates to:
  /// **'This address belongs to a proxy that many visitors share. Blocking it would shut out all of them.'**
  String get blockingRefusedProxy;

  /// No description provided for @blockingRefusedDns.
  ///
  /// In en, this message translates to:
  /// **'This is a public DNS server. Blocking it breaks name resolution.'**
  String get blockingRefusedDns;

  /// No description provided for @blockingRefusedOwnHost.
  ///
  /// In en, this message translates to:
  /// **'This address belongs to one of your hosts.'**
  String get blockingRefusedOwnHost;

  /// No description provided for @blockingRefusedOwnDomain.
  ///
  /// In en, this message translates to:
  /// **'One of your domains points to this address.'**
  String get blockingRefusedOwnDomain;

  /// No description provided for @blockingRefusedOpenlog.
  ///
  /// In en, this message translates to:
  /// **'This is an address of openlog itself.'**
  String get blockingRefusedOpenlog;

  /// No description provided for @blockingRefusedScanner.
  ///
  /// In en, this message translates to:
  /// **'This is the address of your scanner.'**
  String get blockingRefusedScanner;

  /// No description provided for @blockingRefusedFirewall.
  ///
  /// In en, this message translates to:
  /// **'This is the address of the firewall itself.'**
  String get blockingRefusedFirewall;

  /// No description provided for @blockingRefusedYourself.
  ///
  /// In en, this message translates to:
  /// **'You are connected from this address and would lock yourself out.'**
  String get blockingRefusedYourself;

  /// No description provided for @blockingRefusedProtected.
  ///
  /// In en, this message translates to:
  /// **'This address is in your list of protected addresses.'**
  String get blockingRefusedProtected;

  /// No description provided for @blockingHours.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} hour} other{{count} hours}}'**
  String blockingHours(int count);

  /// No description provided for @blockingDays.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} day} other{{count} days}}'**
  String blockingDays(int count);

  /// No description provided for @firewallsTitle.
  ///
  /// In en, this message translates to:
  /// **'Firewalls'**
  String get firewallsTitle;

  /// No description provided for @firewallsDescription.
  ///
  /// In en, this message translates to:
  /// **'Where you can block an address from a finding. openlog blocks nothing by itself and changes only the one list you name here.'**
  String get firewallsDescription;

  /// No description provided for @firewallsNone.
  ///
  /// In en, this message translates to:
  /// **'None yet. Blocking is off.'**
  String get firewallsNone;

  /// No description provided for @firewallsAddKindFeed.
  ///
  /// In en, this message translates to:
  /// **'Add a list to fetch'**
  String get firewallsAddKindFeed;

  /// No description provided for @firewallsAddKindPfsense.
  ///
  /// In en, this message translates to:
  /// **'Add pfSense'**
  String get firewallsAddKindPfsense;

  /// No description provided for @firewallsAddKindCloudflare.
  ///
  /// In en, this message translates to:
  /// **'Add Cloudflare'**
  String get firewallsAddKindCloudflare;

  /// No description provided for @firewallsAboutFeed.
  ///
  /// In en, this message translates to:
  /// **'openlog offers the blocked addresses at a secret address, one per line, and your firewall fetches them. openlog gets no access to the firewall. Works with pfBlockerNG, OPNsense, nftables scripts and others.'**
  String get firewallsAboutFeed;

  /// No description provided for @firewallsAboutPfsense.
  ///
  /// In en, this message translates to:
  /// **'openlog changes the addresses of one alias through the REST API package (version 2). Create the alias and its block rule on pfSense first.'**
  String get firewallsAboutPfsense;

  /// No description provided for @firewallsAboutCloudflare.
  ///
  /// In en, this message translates to:
  /// **'For sites behind Cloudflare, where your own firewall does not see the real address of a visitor. openlog changes one IP list of your account. Create the list and the rule that uses it first.'**
  String get firewallsAboutCloudflare;

  /// No description provided for @firewallsGuide.
  ///
  /// In en, this message translates to:
  /// **'Read the guide first, so that you do not lock yourself out.'**
  String get firewallsGuide;

  /// No description provided for @firewallsName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get firewallsName;

  /// No description provided for @firewallsUrl.
  ///
  /// In en, this message translates to:
  /// **'Address of pfSense'**
  String get firewallsUrl;

  /// No description provided for @firewallsAlias.
  ///
  /// In en, this message translates to:
  /// **'Alias'**
  String get firewallsAlias;

  /// No description provided for @firewallsAliasHint.
  ///
  /// In en, this message translates to:
  /// **'Type Host(s). Entries made by hand stay.'**
  String get firewallsAliasHint;

  /// No description provided for @firewallsCa.
  ///
  /// In en, this message translates to:
  /// **'CA certificate (optional)'**
  String get firewallsCa;

  /// No description provided for @firewallsCaHint.
  ///
  /// In en, this message translates to:
  /// **'PEM. Needed when the firewall has a certificate of its own.'**
  String get firewallsCaHint;

  /// No description provided for @firewallsKey.
  ///
  /// In en, this message translates to:
  /// **'API key'**
  String get firewallsKey;

  /// No description provided for @firewallsToken.
  ///
  /// In en, this message translates to:
  /// **'API token'**
  String get firewallsToken;

  /// No description provided for @firewallsKeyHintPfsense.
  ///
  /// In en, this message translates to:
  /// **'Of a user that may only read and change aliases and apply.'**
  String get firewallsKeyHintPfsense;

  /// No description provided for @firewallsKeyHintCloudflare.
  ///
  /// In en, this message translates to:
  /// **'Permission: Account Filter Lists, Edit. Nothing else.'**
  String get firewallsKeyHintCloudflare;

  /// No description provided for @firewallsKeyStored.
  ///
  /// In en, this message translates to:
  /// **'Stored. Leave empty to keep it.'**
  String get firewallsKeyStored;

  /// No description provided for @firewallsKeyUnreadable.
  ///
  /// In en, this message translates to:
  /// **'The stored key cannot be read any more (OPENLOG_SECRETS_KEY was changed). Enter it again.'**
  String get firewallsKeyUnreadable;

  /// No description provided for @firewallsAccount.
  ///
  /// In en, this message translates to:
  /// **'Account ID'**
  String get firewallsAccount;

  /// No description provided for @firewallsList.
  ///
  /// In en, this message translates to:
  /// **'List'**
  String get firewallsList;

  /// No description provided for @firewallsListHint.
  ///
  /// In en, this message translates to:
  /// **'An IP list. Entries made by hand stay.'**
  String get firewallsListHint;

  /// No description provided for @firewallsFetchMinutes.
  ///
  /// In en, this message translates to:
  /// **'Fetched every (minutes)'**
  String get firewallsFetchMinutes;

  /// No description provided for @firewallsFetchMinutesHint.
  ///
  /// In en, this message translates to:
  /// **'As set at the firewall. openlog warns when it takes longer.'**
  String get firewallsFetchMinutesHint;

  /// No description provided for @firewallsEnabled.
  ///
  /// In en, this message translates to:
  /// **'On'**
  String get firewallsEnabled;

  /// No description provided for @firewallsEnabledHint.
  ///
  /// In en, this message translates to:
  /// **'Switching it off takes its blocked addresses out.'**
  String get firewallsEnabledHint;

  /// No description provided for @firewallsSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get firewallsSave;

  /// No description provided for @firewallsEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get firewallsEdit;

  /// No description provided for @firewallsOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get firewallsOff;

  /// No description provided for @firewallsFailing.
  ///
  /// In en, this message translates to:
  /// **'Cannot be updated'**
  String get firewallsFailing;

  /// No description provided for @firewallsLastFetch.
  ///
  /// In en, this message translates to:
  /// **'Last fetched by {address}'**
  String firewallsLastFetch(String address);

  /// No description provided for @firewallsNeverFetched.
  ///
  /// In en, this message translates to:
  /// **'Never fetched yet.'**
  String get firewallsNeverFetched;

  /// No description provided for @firewallsNextFetch.
  ///
  /// In en, this message translates to:
  /// **'A block starts and ends at the next fetch.'**
  String get firewallsNextFetch;

  /// No description provided for @firewallsNoAddress.
  ///
  /// In en, this message translates to:
  /// **'The list has no address, so no firewall can fetch it.'**
  String get firewallsNoAddress;

  /// No description provided for @firewallsLastOk.
  ///
  /// In en, this message translates to:
  /// **'Last up to date'**
  String get firewallsLastOk;

  /// No description provided for @firewallsCounts.
  ///
  /// In en, this message translates to:
  /// **'{active} blocked, {removing} being unblocked'**
  String firewallsCounts(String active, String removing);

  /// No description provided for @firewallsNewAddress.
  ///
  /// In en, this message translates to:
  /// **'New address'**
  String get firewallsNewAddress;

  /// No description provided for @firewallsConfirmNewAddress.
  ///
  /// In en, this message translates to:
  /// **'Replace: the old one stops working'**
  String get firewallsConfirmNewAddress;

  /// No description provided for @firewallsRevoke.
  ///
  /// In en, this message translates to:
  /// **'Revoke address'**
  String get firewallsRevoke;

  /// No description provided for @firewallsConfirmRevoke.
  ///
  /// In en, this message translates to:
  /// **'Revoke: the firewall may keep its last list'**
  String get firewallsConfirmRevoke;

  /// No description provided for @firewallsCheck.
  ///
  /// In en, this message translates to:
  /// **'Test connection'**
  String get firewallsCheck;

  /// No description provided for @firewallsCheckOk.
  ///
  /// In en, this message translates to:
  /// **'The firewall answers and the list is there.'**
  String get firewallsCheckOk;

  /// No description provided for @firewallsRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get firewallsRemove;

  /// No description provided for @firewallsConfirmRemoveInUse.
  ///
  /// In en, this message translates to:
  /// **'Remove, and leave addresses blocked there'**
  String get firewallsConfirmRemoveInUse;

  /// No description provided for @firewallsLeftBehind.
  ///
  /// In en, this message translates to:
  /// **'{name} was removed. Take these addresses out at the firewall yourself:'**
  String firewallsLeftBehind(String name);

  /// No description provided for @firewallsFeedOnce.
  ///
  /// In en, this message translates to:
  /// **'Give this address to your firewall. It is shown only now, and whoever has it can read the list.'**
  String get firewallsFeedOnce;

  /// No description provided for @firewallsFeedOptions.
  ///
  /// In en, this message translates to:
  /// **'Add ?family=4 or ?family=6 for one kind of address, and ?empty=placeholder if your firewall ignores an empty file.'**
  String get firewallsFeedOptions;

  /// No description provided for @firewallsProtected.
  ///
  /// In en, this message translates to:
  /// **'Protected addresses'**
  String get firewallsProtected;

  /// No description provided for @firewallsProtectedHint.
  ///
  /// In en, this message translates to:
  /// **'Never blocked, whoever asks: your offices, VPN, monitoring and partners. Addresses of your hosts, domains, openlog, the firewalls and of big proxies are protected anyway.'**
  String get firewallsProtectedHint;

  /// No description provided for @firewallsProtectedLabel.
  ///
  /// In en, this message translates to:
  /// **'Addresses and ranges, one per line'**
  String get firewallsProtectedLabel;

  /// No description provided for @telegramTitle.
  ///
  /// In en, this message translates to:
  /// **'Telegram buttons'**
  String get telegramTitle;

  /// No description provided for @telegramHint.
  ///
  /// In en, this message translates to:
  /// **'People who link their Telegram account can acknowledge findings from the chat, and ask with /status and /findings. openlog never does anything on a host from there.'**
  String get telegramHint;

  /// No description provided for @telegramNoChannels.
  ///
  /// In en, this message translates to:
  /// **'No Telegram channel has buttons. Switch them on in the channel first.'**
  String get telegramNoChannels;

  /// No description provided for @telegramListening.
  ///
  /// In en, this message translates to:
  /// **'Reading the bot'**
  String get telegramListening;

  /// No description provided for @telegramNotListening.
  ///
  /// In en, this message translates to:
  /// **'Not reading the bot'**
  String get telegramNotListening;

  /// No description provided for @telegramYou.
  ///
  /// In en, this message translates to:
  /// **'You'**
  String get telegramYou;

  /// No description provided for @telegramNotAllowed.
  ///
  /// In en, this message translates to:
  /// **'May not change findings'**
  String get telegramNotAllowed;

  /// No description provided for @telegramUnlink.
  ///
  /// In en, this message translates to:
  /// **'Unlink'**
  String get telegramUnlink;

  /// No description provided for @telegramConfirmUnlink.
  ///
  /// In en, this message translates to:
  /// **'Unlink this account'**
  String get telegramConfirmUnlink;

  /// No description provided for @telegramChannel.
  ///
  /// In en, this message translates to:
  /// **'Channel'**
  String get telegramChannel;

  /// No description provided for @telegramLink.
  ///
  /// In en, this message translates to:
  /// **'Link my Telegram account'**
  String get telegramLink;

  /// No description provided for @telegramLinkAgain.
  ///
  /// In en, this message translates to:
  /// **'Link another account of mine'**
  String get telegramLinkAgain;

  /// No description provided for @telegramSend.
  ///
  /// In en, this message translates to:
  /// **'Send this to {bot}, in a private chat or in the channel\'s chat:'**
  String telegramSend(String bot);

  /// No description provided for @telegramTheBot.
  ///
  /// In en, this message translates to:
  /// **'the bot'**
  String get telegramTheBot;

  /// No description provided for @telegramUntil.
  ///
  /// In en, this message translates to:
  /// **'It works once, until'**
  String get telegramUntil;

  /// No description provided for @telegramLinked.
  ///
  /// In en, this message translates to:
  /// **'Your Telegram account is linked.'**
  String get telegramLinked;

  /// No description provided for @telegramIgnored.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} message or button press was ignored: wrong chat, or nobody who is linked.} other{{count} messages or button presses were ignored: wrong chat, or nobody who is linked.}}'**
  String telegramIgnored(int count);

  /// No description provided for @addressSettingsSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get addressSettingsSave;

  /// No description provided for @addressSettingsTitle.
  ///
  /// In en, this message translates to:
  /// **'Addresses in findings'**
  String get addressSettingsTitle;

  /// No description provided for @addressSettingsHint.
  ///
  /// In en, this message translates to:
  /// **'openlog says whose a public address is. Only the address is sent, never a private one, and never anything about your hosts.'**
  String get addressSettingsHint;

  /// No description provided for @addressSettingsLookups.
  ///
  /// In en, this message translates to:
  /// **'Look up public addresses in the DNS: their name, network and country'**
  String get addressSettingsLookups;

  /// No description provided for @addressSettingsNotAllowed.
  ///
  /// In en, this message translates to:
  /// **'Lookups are switched off for this server (OPENLOG_SECURITY_ADDRESS_LOOKUPS).'**
  String get addressSettingsNotAllowed;

  /// No description provided for @addressSettingsKey.
  ///
  /// In en, this message translates to:
  /// **'AbuseIPDB key (optional)'**
  String get addressSettingsKey;

  /// No description provided for @addressSettingsKeyHint.
  ///
  /// In en, this message translates to:
  /// **'With a key, openlog also asks AbuseIPDB for reports about the address, at most 800 times a day.'**
  String get addressSettingsKeyHint;

  /// No description provided for @addressSettingsKeyStored.
  ///
  /// In en, this message translates to:
  /// **'Stored. Enter a new one to replace it'**
  String get addressSettingsKeyStored;

  /// No description provided for @addressSettingsKeyRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove the stored key'**
  String get addressSettingsKeyRemove;

  /// No description provided for @addressSettingsKeySetBy.
  ///
  /// In en, this message translates to:
  /// **'Set by {email}'**
  String addressSettingsKeySetBy(String email);

  /// No description provided for @addressSettingsKeyUnreadable.
  ///
  /// In en, this message translates to:
  /// **'The stored key cannot be read, because OPENLOG_SECRETS_KEY has changed. Enter it again.'**
  String get addressSettingsKeyUnreadable;

  /// No description provided for @addressSettingsNoSecretsKey.
  ///
  /// In en, this message translates to:
  /// **'A key can only be stored encrypted. Set OPENLOG_SECRETS_KEY on the server first.'**
  String get addressSettingsNoSecretsKey;

  /// No description provided for @addressSettingsLists.
  ///
  /// In en, this message translates to:
  /// **'Lists of bad addresses'**
  String get addressSettingsLists;

  /// No description provided for @addressSettingsListsHint.
  ///
  /// In en, this message translates to:
  /// **'The server downloads these lists and compares addresses itself. A login from a listed address, or a connection to one, is a finding.'**
  String get addressSettingsListsHint;

  /// No description provided for @addressSettingsListOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get addressSettingsListOff;

  /// No description provided for @addressSettingsNotSynced.
  ///
  /// In en, this message translates to:
  /// **'not downloaded yet'**
  String get addressSettingsNotSynced;

  /// No description provided for @addressSettingsListError.
  ///
  /// In en, this message translates to:
  /// **'The last download failed, the stored list stays in use: {error}'**
  String addressSettingsListError(String error);

  /// No description provided for @addressSettingsUsedToday.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} request today} other{{count} requests today}}'**
  String addressSettingsUsedToday(int count);

  /// No description provided for @addressSettingsEntries.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{n} entry} other{{n} entries}}'**
  String addressSettingsEntries(int count, String n);

  /// No description provided for @reviewSettingsTitle.
  ///
  /// In en, this message translates to:
  /// **'Review with AI'**
  String get reviewSettingsTitle;

  /// No description provided for @reviewSettingsDescription.
  ///
  /// In en, this message translates to:
  /// **'An AI such as Claude can look at a finding and say whether it is an attack, why, and what to do. Nothing is sent while this is off.'**
  String get reviewSettingsDescription;

  /// No description provided for @reviewSettingsEnabled.
  ///
  /// In en, this message translates to:
  /// **'Allow reviews with AI'**
  String get reviewSettingsEnabled;

  /// No description provided for @reviewSettingsAutomatic.
  ///
  /// In en, this message translates to:
  /// **'Review critical and high events by themselves'**
  String get reviewSettingsAutomatic;

  /// No description provided for @reviewSettingsAutomaticHint.
  ///
  /// In en, this message translates to:
  /// **'The verdict follows the finding as one message to the channels that got it, except PagerDuty and Opsgenie.'**
  String get reviewSettingsAutomaticHint;

  /// No description provided for @reviewSettingsQuestions.
  ///
  /// In en, this message translates to:
  /// **'Answer questions from Telegram'**
  String get reviewSettingsQuestions;

  /// No description provided for @reviewSettingsQuestionsHint.
  ///
  /// In en, this message translates to:
  /// **'People who linked their Telegram account can ask in the chat of a channel with buttons: /ask who logged in to web-1 last night? One question at a time. Questions count towards the limit below.'**
  String get reviewSettingsQuestionsHint;

  /// No description provided for @reviewSettingsKey.
  ///
  /// In en, this message translates to:
  /// **'Anthropic API key'**
  String get reviewSettingsKey;

  /// No description provided for @reviewSettingsKeyHint.
  ///
  /// In en, this message translates to:
  /// **'An ordinary API key from the Claude Console. It is stored encrypted and never shown again.'**
  String get reviewSettingsKeyHint;

  /// No description provided for @reviewSettingsKeyStored.
  ///
  /// In en, this message translates to:
  /// **'Stored. Enter a new one to replace it'**
  String get reviewSettingsKeyStored;

  /// No description provided for @reviewSettingsKeySetBy.
  ///
  /// In en, this message translates to:
  /// **'Entered by {email},'**
  String reviewSettingsKeySetBy(String email);

  /// No description provided for @reviewSettingsKeyRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove the key and switch reviews off'**
  String get reviewSettingsKeyRemove;

  /// No description provided for @reviewSettingsKeyUnreadable.
  ///
  /// In en, this message translates to:
  /// **'The stored key cannot be read, because OPENLOG_SECRETS_KEY has changed. Enter it again.'**
  String get reviewSettingsKeyUnreadable;

  /// No description provided for @reviewSettingsNoSecretsKey.
  ///
  /// In en, this message translates to:
  /// **'The key can only be stored encrypted. Set OPENLOG_SECRETS_KEY on the server first.'**
  String get reviewSettingsNoSecretsKey;

  /// No description provided for @reviewSettingsModel.
  ///
  /// In en, this message translates to:
  /// **'Model'**
  String get reviewSettingsModel;

  /// No description provided for @reviewSettingsModelHint.
  ///
  /// In en, this message translates to:
  /// **'Claude Opus 5.6 keeps requests for 30 days at Anthropic. An account with zero data retention uses Claude Opus 5.5.'**
  String get reviewSettingsModelHint;

  /// No description provided for @reviewSettingsLimit.
  ///
  /// In en, this message translates to:
  /// **'Reviews and questions in 24 hours, at most'**
  String get reviewSettingsLimit;

  /// No description provided for @reviewSettingsLimitHint.
  ///
  /// In en, this message translates to:
  /// **'{count} used in the last 24 hours. Automatic reviews use at most three quarters of it. One review can read a few hundred thousand tokens.'**
  String reviewSettingsLimitHint(int count);

  /// No description provided for @reviewSettingsLanguage.
  ///
  /// In en, this message translates to:
  /// **'Language of the answers'**
  String get reviewSettingsLanguage;

  /// No description provided for @reviewSettingsSave.
  ///
  /// In en, this message translates to:
  /// **'Save review settings'**
  String get reviewSettingsSave;

  /// No description provided for @reviewSettingsSaved.
  ///
  /// In en, this message translates to:
  /// **'Saved.'**
  String get reviewSettingsSaved;

  /// No description provided for @reviewSettingsBlockedNoKey.
  ///
  /// In en, this message translates to:
  /// **'To save: enter the API key of an Anthropic account, or choose the reviewer on your own machine above.'**
  String get reviewSettingsBlockedNoKey;

  /// No description provided for @reviewSettingsBlockedNotSetUp.
  ///
  /// In en, this message translates to:
  /// **'To save: run the command above on the server first. It adds the reviewer.'**
  String get reviewSettingsBlockedNotSetUp;

  /// No description provided for @reviewSettingsBlockedNotAllowed.
  ///
  /// In en, this message translates to:
  /// **'To save: the operator of this openlog has to allow the reviewer for your organization.'**
  String get reviewSettingsBlockedNotAllowed;

  /// No description provided for @reviewSettingsBlockedConsent.
  ///
  /// In en, this message translates to:
  /// **'To save: read what is sent and tick the box under it.'**
  String get reviewSettingsBlockedConsent;

  /// No description provided for @reviewSettingsTest.
  ///
  /// In en, this message translates to:
  /// **'Test the connection'**
  String get reviewSettingsTest;

  /// No description provided for @reviewSettingsTestHint.
  ///
  /// In en, this message translates to:
  /// **'The test sends one short sentence with the stored key and nothing about your organization.'**
  String get reviewSettingsTestHint;

  /// No description provided for @reviewSettingsTestOk.
  ///
  /// In en, this message translates to:
  /// **'It works: {model} answered in {seconds} seconds.'**
  String reviewSettingsTestOk(String model, String seconds);

  /// No description provided for @reviewConsentTitle.
  ///
  /// In en, this message translates to:
  /// **'What is sent to Anthropic'**
  String get reviewConsentTitle;

  /// No description provided for @reviewConsentWhat.
  ///
  /// In en, this message translates to:
  /// **'For each review: the finding with its evidence, and what Claude asks for around it: log lines, command lines, user names, addresses, connections and changes of the host, where an address appears on other hosts, earlier decisions and your notes.'**
  String get reviewConsentWhat;

  /// No description provided for @reviewConsentQuestions.
  ///
  /// In en, this message translates to:
  /// **'When questions from Telegram are switched on: what people ask, the answers before it, and the same kinds of data about any host and finding of the organization. The answer is written into the chat, where everybody in it can read it.'**
  String get reviewConsentQuestions;

  /// No description provided for @reviewConsentMasking.
  ///
  /// In en, this message translates to:
  /// **'Passwords, tokens, keys, card numbers, bank accounts and e-mail addresses are masked first. A secret that looks like an ordinary word cannot be recognised.'**
  String get reviewConsentMasking;

  /// No description provided for @reviewConsentWhere.
  ///
  /// In en, this message translates to:
  /// **'It goes to api.anthropic.com and is handled under your own agreement with Anthropic, including how long it is kept.'**
  String get reviewConsentWhere;

  /// No description provided for @reviewConsentCost.
  ///
  /// In en, this message translates to:
  /// **'Your Anthropic account pays for it. The limit below bounds the number of reviews, not their price.'**
  String get reviewConsentCost;

  /// No description provided for @reviewConsentOpinion.
  ///
  /// In en, this message translates to:
  /// **'The verdict is an opinion and can be wrong. It never closes, accepts or changes a finding.'**
  String get reviewConsentOpinion;

  /// No description provided for @reviewConsentGateway.
  ///
  /// In en, this message translates to:
  /// **'The operator of this openlog sends the requests through an address of their own.'**
  String get reviewConsentGateway;

  /// No description provided for @reviewConsentAgree.
  ///
  /// In en, this message translates to:
  /// **'I understand this and may send this data to Anthropic for my organization.'**
  String get reviewConsentAgree;

  /// No description provided for @reviewSettingsProvider.
  ///
  /// In en, this message translates to:
  /// **'Who makes the reviews'**
  String get reviewSettingsProvider;

  /// No description provided for @reviewSettingsProviderApi.
  ///
  /// In en, this message translates to:
  /// **'openlog, with an Anthropic API key'**
  String get reviewSettingsProviderApi;

  /// No description provided for @reviewSettingsProviderApiHint.
  ///
  /// In en, this message translates to:
  /// **'The right choice when other people use this openlog. Your organization\'s key pays.'**
  String get reviewSettingsProviderApiHint;

  /// No description provided for @reviewSettingsProviderOwn.
  ///
  /// In en, this message translates to:
  /// **'A reviewer on your own machine'**
  String get reviewSettingsProviderOwn;

  /// No description provided for @reviewSettingsProviderOwnHint.
  ///
  /// In en, this message translates to:
  /// **'openlog-reviewer, which runs next to openlog, starts a tool that the operator of this server signed in to, such as Claude Code. openlog needs no key. For your own use, under your own agreement with the provider of the tool.'**
  String get reviewSettingsProviderOwnHint;

  /// No description provided for @ownReviewerNotSetUp.
  ///
  /// In en, this message translates to:
  /// **'This openlog was installed before it came with a reviewer. Run the installer again on the server: it adds the container and keeps your data and settings.'**
  String get ownReviewerNotSetUp;

  /// No description provided for @ownReviewerNotConnected.
  ///
  /// In en, this message translates to:
  /// **'The reviewer is not connected, so its container does not run. Look at it on the server, or run the installer again:'**
  String get ownReviewerNotConnected;

  /// No description provided for @ownReviewerInstallerHint.
  ///
  /// In en, this message translates to:
  /// **'With the option --dir when openlog is not in /opt/openlog-server. On Kubernetes, set reviewer.enabled in the values of the chart.'**
  String get ownReviewerInstallerHint;

  /// No description provided for @ownReviewerNotAllowed.
  ///
  /// In en, this message translates to:
  /// **'The reviewer works with an account of the operator of this openlog. Because there are several organizations, or anybody can sign up, the operator allows it for each organization in the operator console.'**
  String get ownReviewerNotAllowed;

  /// No description provided for @ownReviewerCommand.
  ///
  /// In en, this message translates to:
  /// **'Command for the server'**
  String get ownReviewerCommand;

  /// No description provided for @ownReviewerNotInstalled.
  ///
  /// In en, this message translates to:
  /// **'not installed'**
  String get ownReviewerNotInstalled;

  /// No description provided for @ownReviewerSignedIn.
  ///
  /// In en, this message translates to:
  /// **'Signed in'**
  String get ownReviewerSignedIn;

  /// No description provided for @ownReviewerYes.
  ///
  /// In en, this message translates to:
  /// **'yes'**
  String get ownReviewerYes;

  /// No description provided for @ownReviewerNo.
  ///
  /// In en, this message translates to:
  /// **'no'**
  String get ownReviewerNo;

  /// No description provided for @ownReviewerLastJob.
  ///
  /// In en, this message translates to:
  /// **'Last review'**
  String get ownReviewerLastJob;

  /// No description provided for @ownReviewerNever.
  ///
  /// In en, this message translates to:
  /// **'none yet'**
  String get ownReviewerNever;

  /// No description provided for @ownReviewerIdle.
  ///
  /// In en, this message translates to:
  /// **'It does nothing until you save this choice. Then it gets Claude Code from Anthropic (about 300 MB); openlog does not contain it.'**
  String get ownReviewerIdle;

  /// No description provided for @ownReviewerSignIn.
  ///
  /// In en, this message translates to:
  /// **'Sign in to Claude Code in a terminal on the server:'**
  String get ownReviewerSignIn;

  /// No description provided for @ownReviewerSignInHint.
  ///
  /// In en, this message translates to:
  /// **'The command installs Claude Code when it is missing and starts its own sign-in. That is between you and Anthropic: openlog never sees or stores what you enter and only learns whether somebody is signed in. This page updates by itself.'**
  String get ownReviewerSignInHint;

  /// No description provided for @ownReviewerNoCommand.
  ///
  /// In en, this message translates to:
  /// **'Run openlog-reviewer sign-in in the container of the reviewer.'**
  String get ownReviewerNoCommand;

  /// No description provided for @ownReviewerTest.
  ///
  /// In en, this message translates to:
  /// **'Test the reviewer'**
  String get ownReviewerTest;

  /// No description provided for @ownReviewerTesting.
  ///
  /// In en, this message translates to:
  /// **'The test runs…'**
  String get ownReviewerTesting;

  /// No description provided for @ownReviewerTestHint.
  ///
  /// In en, this message translates to:
  /// **'The test sends one short sentence through the tool and nothing about your organization.'**
  String get ownReviewerTestHint;

  /// No description provided for @reviewOwnConsentTitle.
  ///
  /// In en, this message translates to:
  /// **'What your own reviewer gets'**
  String get reviewOwnConsentTitle;

  /// No description provided for @reviewOwnConsentWhat.
  ///
  /// In en, this message translates to:
  /// **'For each review: the finding with its evidence, and what the tool asks for around it: log lines, command lines, user names, addresses, connections and changes of the host, where an address appears on other hosts, earlier decisions and your notes.'**
  String get reviewOwnConsentWhat;

  /// No description provided for @reviewOwnConsentQuestions.
  ///
  /// In en, this message translates to:
  /// **'When questions from Telegram are switched on: what people ask, the answers before it, and the same kinds of data about any host and finding of the organization. The answer is written into the chat, where everybody in it can read it.'**
  String get reviewOwnConsentQuestions;

  /// No description provided for @reviewOwnConsentMasking.
  ///
  /// In en, this message translates to:
  /// **'Passwords, tokens, keys, card numbers, bank accounts and e-mail addresses are masked first. A secret that looks like an ordinary word cannot be recognised.'**
  String get reviewOwnConsentMasking;

  /// No description provided for @reviewOwnConsentWhere.
  ///
  /// In en, this message translates to:
  /// **'It goes to openlog-reviewer on this server, and from there to whatever service the tool uses: Anthropic with Claude Code. There it is handled under the agreement of whoever signed in to the tool.'**
  String get reviewOwnConsentWhere;

  /// No description provided for @reviewOwnConsentUse.
  ///
  /// In en, this message translates to:
  /// **'It is for your own use, and you have to follow the terms of the tool\'s provider. When other people use this openlog, choose the API key.'**
  String get reviewOwnConsentUse;

  /// No description provided for @reviewOwnConsentOpinion.
  ///
  /// In en, this message translates to:
  /// **'The verdict is an opinion and can be wrong. It never closes, accepts or changes a finding.'**
  String get reviewOwnConsentOpinion;

  /// No description provided for @reviewOwnConsentTerms.
  ///
  /// In en, this message translates to:
  /// **'Anthropic\'s page about sign-ins and terms of Claude Code'**
  String get reviewOwnConsentTerms;

  /// No description provided for @reviewOwnConsentAgree.
  ///
  /// In en, this message translates to:
  /// **'I understand this and may send this data there for my organization.'**
  String get reviewOwnConsentAgree;

  /// No description provided for @reviewConsentGiven.
  ///
  /// In en, this message translates to:
  /// **'Agreed by {email},'**
  String reviewConsentGiven(String email);

  /// No description provided for @reviewNotesTitle.
  ///
  /// In en, this message translates to:
  /// **'Notes for reviews'**
  String get reviewNotesTitle;

  /// No description provided for @reviewNotesDescription.
  ///
  /// In en, this message translates to:
  /// **'Facts that a review is given as known, such as \"the rsync at 03:00 is the backup job\". Claude can suggest one, but only a person adds it.'**
  String get reviewNotesDescription;

  /// No description provided for @reviewNotesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No note yet.'**
  String get reviewNotesEmpty;

  /// No description provided for @reviewNotesAdd.
  ///
  /// In en, this message translates to:
  /// **'Add a note'**
  String get reviewNotesAdd;

  /// No description provided for @reviewNotesEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get reviewNotesEdit;

  /// No description provided for @reviewNotesDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get reviewNotesDelete;

  /// No description provided for @reviewNotesConfirmDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete the note'**
  String get reviewNotesConfirmDelete;

  /// No description provided for @reviewNotesSave.
  ///
  /// In en, this message translates to:
  /// **'Save note'**
  String get reviewNotesSave;

  /// No description provided for @reviewNotesText.
  ///
  /// In en, this message translates to:
  /// **'Fact'**
  String get reviewNotesText;

  /// No description provided for @reviewNotesTextHint.
  ///
  /// In en, this message translates to:
  /// **'One or two sentences. Do not write passwords: the note is sent to Anthropic.'**
  String get reviewNotesTextHint;

  /// No description provided for @reviewNotesScope.
  ///
  /// In en, this message translates to:
  /// **'About'**
  String get reviewNotesScope;

  /// No description provided for @reviewNotesScopesOrganization.
  ///
  /// In en, this message translates to:
  /// **'Everything'**
  String get reviewNotesScopesOrganization;

  /// No description provided for @reviewNotesScopesHost.
  ///
  /// In en, this message translates to:
  /// **'A host'**
  String get reviewNotesScopesHost;

  /// No description provided for @reviewNotesScopesRule.
  ///
  /// In en, this message translates to:
  /// **'A rule'**
  String get reviewNotesScopesRule;

  /// No description provided for @reviewNotesScopesAddress.
  ///
  /// In en, this message translates to:
  /// **'An address'**
  String get reviewNotesScopesAddress;

  /// No description provided for @reviewNotesValuesHost.
  ///
  /// In en, this message translates to:
  /// **'Host id'**
  String get reviewNotesValuesHost;

  /// No description provided for @reviewNotesValuesRule.
  ///
  /// In en, this message translates to:
  /// **'Rule id'**
  String get reviewNotesValuesRule;

  /// No description provided for @reviewNotesValuesAddress.
  ///
  /// In en, this message translates to:
  /// **'Address or network'**
  String get reviewNotesValuesAddress;

  /// No description provided for @reviewNotesSuggested.
  ///
  /// In en, this message translates to:
  /// **'Suggested by a review'**
  String get reviewNotesSuggested;

  /// No description provided for @scannerInstallStart.
  ///
  /// In en, this message translates to:
  /// **'Set up a scanner'**
  String get scannerInstallStart;

  /// No description provided for @scannerInstallAnother.
  ///
  /// In en, this message translates to:
  /// **'Set up another scanner'**
  String get scannerInstallAnother;

  /// No description provided for @scannerInstallPending.
  ///
  /// In en, this message translates to:
  /// **'A code of {email} is waiting for its scanner. It was shown once; a new one replaces it. Valid until'**
  String scannerInstallPending(String email);

  /// No description provided for @scannerInstallDrop.
  ///
  /// In en, this message translates to:
  /// **'Discard the code'**
  String get scannerInstallDrop;

  /// No description provided for @scannerInstallWhere.
  ///
  /// In en, this message translates to:
  /// **'Where should it run?'**
  String get scannerInstallWhere;

  /// No description provided for @scannerInstallHere.
  ///
  /// In en, this message translates to:
  /// **'On the machine that runs openlog.'**
  String get scannerInstallHere;

  /// No description provided for @scannerInstallHereHint.
  ///
  /// In en, this message translates to:
  /// **'For an installation made with install-server.sh.'**
  String get scannerInstallHereHint;

  /// No description provided for @scannerInstallElsewhere.
  ///
  /// In en, this message translates to:
  /// **'On another machine with Docker.'**
  String get scannerInstallElsewhere;

  /// No description provided for @scannerInstallElsewhereHint.
  ///
  /// In en, this message translates to:
  /// **'Choose this when openlog\'s machine cannot reach your hosts, or to keep the load away from it.'**
  String get scannerInstallElsewhereHint;

  /// No description provided for @scannerInstallOpenvas.
  ///
  /// In en, this message translates to:
  /// **'Also scan network services with OpenVAS.'**
  String get scannerInstallOpenvas;

  /// No description provided for @scannerInstallOpenvasHint.
  ///
  /// In en, this message translates to:
  /// **'Greenbone\'s engine runs beside the scanner; about 5 GB are downloaded.'**
  String get scannerInstallOpenvasHint;

  /// No description provided for @scannerInstallMemoryHere.
  ///
  /// In en, this message translates to:
  /// **'Plan at least 16 GB of memory and an SSD when openlog runs on the same machine. The command checks the memory first and changes nothing when it is too little.'**
  String get scannerInstallMemoryHere;

  /// No description provided for @scannerInstallMemoryElsewhere.
  ///
  /// In en, this message translates to:
  /// **'Plan at least 8 GB of memory. The command checks it first and changes nothing when it is too little.'**
  String get scannerInstallMemoryElsewhere;

  /// No description provided for @scannerInstallPlainHttp.
  ///
  /// In en, this message translates to:
  /// **'{url} is not HTTPS. The scanner\'s key and the GitHub token would cross the network unencrypted.'**
  String scannerInstallPlainHttp(String url);

  /// No description provided for @scannerInstallRun.
  ///
  /// In en, this message translates to:
  /// **'Run this on the machine, as root. It changes nothing but the scanner and can be run again.'**
  String get scannerInstallRun;

  /// No description provided for @scannerInstallOnce.
  ///
  /// In en, this message translates to:
  /// **'The code works once, until'**
  String get scannerInstallOnce;

  /// No description provided for @scannerInstallDir.
  ///
  /// In en, this message translates to:
  /// **'If openlog is not in /opt/openlog-server, add --dir and its directory.'**
  String get scannerInstallDir;

  /// No description provided for @scannerInstallWaiting.
  ///
  /// In en, this message translates to:
  /// **'Waiting for the scanner…'**
  String get scannerInstallWaiting;

  /// No description provided for @scannerInstallGone.
  ///
  /// In en, this message translates to:
  /// **'This code can no longer be used: it expired, or another one replaced it.'**
  String get scannerInstallGone;

  /// No description provided for @scannerInstallAgain.
  ///
  /// In en, this message translates to:
  /// **'Create a new code'**
  String get scannerInstallAgain;

  /// No description provided for @scannerInstallNoCommand.
  ///
  /// In en, this message translates to:
  /// **'No command can be made for the address {url}. The operations guide has the steps.'**
  String scannerInstallNoCommand(String url);

  /// No description provided for @scannerInstallMaintain.
  ///
  /// In en, this message translates to:
  /// **'Update the scanner or add OpenVAS'**
  String get scannerInstallMaintain;

  /// No description provided for @scannerInstallUpdate.
  ///
  /// In en, this message translates to:
  /// **'When openlog updates itself, a scanner on the same machine is updated with it. This does it by hand; on another machine add --api-url and openlog\'s address:'**
  String get scannerInstallUpdate;

  /// No description provided for @scannerInstallAddOpenvas.
  ///
  /// In en, this message translates to:
  /// **'And this adds OpenVAS to it:'**
  String get scannerInstallAddOpenvas;

  /// No description provided for @scannerOptionsTitle.
  ///
  /// In en, this message translates to:
  /// **'What the scanner does'**
  String get scannerOptionsTitle;

  /// No description provided for @scannerOptionsDescription.
  ///
  /// In en, this message translates to:
  /// **'For all scanners of the organization. What a scanner\'s environment sets wins over this page.'**
  String get scannerOptionsDescription;

  /// No description provided for @scannerOptionsNoEngine.
  ///
  /// In en, this message translates to:
  /// **'No scanner has this engine; the command above adds it.'**
  String get scannerOptionsNoEngine;

  /// No description provided for @scannerOptionsRate.
  ///
  /// In en, this message translates to:
  /// **'Requests per second (Nuclei, networks)'**
  String get scannerOptionsRate;

  /// No description provided for @scannerOptionsRateHint.
  ///
  /// In en, this message translates to:
  /// **'1 to 500. Fewer are gentler to your servers and take longer.'**
  String get scannerOptionsRateHint;

  /// No description provided for @scannerOptionsCt.
  ///
  /// In en, this message translates to:
  /// **'Certificate log search'**
  String get scannerOptionsCt;

  /// No description provided for @scannerOptionsCtHint.
  ///
  /// In en, this message translates to:
  /// **'It learns the names of your domains.'**
  String get scannerOptionsCtHint;

  /// No description provided for @scannerOptionsCertificates.
  ///
  /// In en, this message translates to:
  /// **'Look for certificates of the domains'**
  String get scannerOptionsCertificates;

  /// No description provided for @scannerOptionsToken.
  ///
  /// In en, this message translates to:
  /// **'GitHub token'**
  String get scannerOptionsToken;

  /// No description provided for @scannerOptionsTokenHint.
  ///
  /// In en, this message translates to:
  /// **'Fine-grained and read-only. Stored encrypted, given only to scanners that were set up here, and not shown again.'**
  String get scannerOptionsTokenHint;

  /// No description provided for @scannerOptionsTokenStored.
  ///
  /// In en, this message translates to:
  /// **'Stored. Enter another to replace it'**
  String get scannerOptionsTokenStored;

  /// No description provided for @scannerOptionsTokenSetBy.
  ///
  /// In en, this message translates to:
  /// **'Stored by {email},'**
  String scannerOptionsTokenSetBy(String email);

  /// No description provided for @scannerOptionsTokenRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove the stored token'**
  String get scannerOptionsTokenRemove;

  /// No description provided for @scannerOptionsTokenUnreadable.
  ///
  /// In en, this message translates to:
  /// **'openlog can no longer read the stored token because OPENLOG_SECRETS_KEY changed. Enter it again.'**
  String get scannerOptionsTokenUnreadable;

  /// No description provided for @scannerOptionsTokenMoved.
  ///
  /// In en, this message translates to:
  /// **'The stored token is for {url} only. Enter the token for the new address, or remove it.'**
  String scannerOptionsTokenMoved(String url);

  /// No description provided for @scannerOptionsNoSecretsKey.
  ///
  /// In en, this message translates to:
  /// **'Set OPENLOG_SECRETS_KEY to store a token.'**
  String get scannerOptionsNoSecretsKey;

  /// No description provided for @scannerOptionsGithubUrl.
  ///
  /// In en, this message translates to:
  /// **'GitHub API'**
  String get scannerOptionsGithubUrl;

  /// No description provided for @scannerOptionsGithubUrlHint.
  ///
  /// In en, this message translates to:
  /// **'Change it for a GitHub Enterprise Server: https://<host>/api/v3'**
  String get scannerOptionsGithubUrlHint;

  /// No description provided for @scannerOptionsEnvironment.
  ///
  /// In en, this message translates to:
  /// **'{name} has this from its environment.'**
  String scannerOptionsEnvironment(String name);

  /// No description provided for @scannerOptionsEnvironmentValue.
  ///
  /// In en, this message translates to:
  /// **'{name} has this from its environment: {value}'**
  String scannerOptionsEnvironmentValue(String name, String value);

  /// No description provided for @scannerOptionsSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get scannerOptionsSave;

  /// No description provided for @scannerOptionsSaved.
  ///
  /// In en, this message translates to:
  /// **'Saved. Scanners take it over within a minute.'**
  String get scannerOptionsSaved;

  /// No description provided for @scannerStatusTitle.
  ///
  /// In en, this message translates to:
  /// **'Scanner'**
  String get scannerStatusTitle;

  /// No description provided for @scannerStatusDescription.
  ///
  /// In en, this message translates to:
  /// **'openlog-scanner is a container of its own that asks openlog for work. It is off until you set it up; openlog itself starts nothing.'**
  String get scannerStatusDescription;

  /// No description provided for @scannerStatusNone.
  ///
  /// In en, this message translates to:
  /// **'No scanner yet.'**
  String get scannerStatusNone;

  /// No description provided for @scannerStatusRevoked.
  ///
  /// In en, this message translates to:
  /// **'Key revoked'**
  String get scannerStatusRevoked;

  /// No description provided for @scannerStatusRevokedHint.
  ///
  /// In en, this message translates to:
  /// **'It can no longer ask for work. Remove it, and set it up again with a new code if you need it.'**
  String get scannerStatusRevokedHint;

  /// No description provided for @scannerStatusOwnKey.
  ///
  /// In en, this message translates to:
  /// **'Uses an API key that somebody created, so it does not get the GitHub token below.'**
  String get scannerStatusOwnKey;

  /// No description provided for @scannerStatusRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get scannerStatusRemove;

  /// No description provided for @scannerSettingsTitle.
  ///
  /// In en, this message translates to:
  /// **'When scans run'**
  String get scannerSettingsTitle;

  /// No description provided for @scannerSettingsDescription.
  ///
  /// In en, this message translates to:
  /// **'One target is scanned at a time, inside this time window. A scan that the window or the limit ends counts as partial and closes no finding.'**
  String get scannerSettingsDescription;

  /// No description provided for @scannerSettingsEnabled.
  ///
  /// In en, this message translates to:
  /// **'Scan the targets below'**
  String get scannerSettingsEnabled;

  /// No description provided for @scannerSettingsStart.
  ///
  /// In en, this message translates to:
  /// **'From'**
  String get scannerSettingsStart;

  /// No description provided for @scannerSettingsEnd.
  ///
  /// In en, this message translates to:
  /// **'Until'**
  String get scannerSettingsEnd;

  /// No description provided for @scannerSettingsNextDay.
  ///
  /// In en, this message translates to:
  /// **'On the next day'**
  String get scannerSettingsNextDay;

  /// No description provided for @scannerSettingsDays.
  ///
  /// In en, this message translates to:
  /// **'Days on which the window starts'**
  String get scannerSettingsDays;

  /// No description provided for @scannerSettingsTimezone.
  ///
  /// In en, this message translates to:
  /// **'Time zone'**
  String get scannerSettingsTimezone;

  /// No description provided for @scannerSettingsSaved.
  ///
  /// In en, this message translates to:
  /// **'Saved.'**
  String get scannerSettingsSaved;

  /// No description provided for @scannerSettingsMaxMinutes.
  ///
  /// In en, this message translates to:
  /// **'Longest scan (minutes)'**
  String get scannerSettingsMaxMinutes;

  /// No description provided for @scannerSettingsMinQod.
  ///
  /// In en, this message translates to:
  /// **'Quality of detection (%)'**
  String get scannerSettingsMinQod;

  /// No description provided for @scannerSettingsMinQodHint.
  ///
  /// In en, this message translates to:
  /// **'OpenVAS results below this are left out. 70 hides what was only guessed from a version number.'**
  String get scannerSettingsMinQodHint;

  /// No description provided for @scannerSettingsSources.
  ///
  /// In en, this message translates to:
  /// **'Scanner addresses'**
  String get scannerSettingsSources;

  /// No description provided for @scannerSettingsSourcesHint.
  ///
  /// In en, this message translates to:
  /// **'The addresses your hosts see the scanner come from, at most 4. Its failed logins during a scan are then recorded with the scan and not reported.'**
  String get scannerSettingsSourcesHint;

  /// No description provided for @scannerConsentTitle.
  ///
  /// In en, this message translates to:
  /// **'What a scan does to a target'**
  String get scannerConsentTitle;

  /// No description provided for @scannerConsentCommands.
  ///
  /// In en, this message translates to:
  /// **'Checks can run commands on the target. To prove a hole, a check uses it, for example to run the program id.'**
  String get scannerConsentCommands;

  /// No description provided for @scannerConsentTraffic.
  ///
  /// In en, this message translates to:
  /// **'Checks send thousands of requests, many of which look like an attack, and connect to every port.'**
  String get scannerConsentTraffic;

  /// No description provided for @scannerConsentLoad.
  ///
  /// In en, this message translates to:
  /// **'A weak or old service can become slow, or stop. Checks that are meant to stop a service, and password guessing, are off.'**
  String get scannerConsentLoad;

  /// No description provided for @scannerConsentLogs.
  ///
  /// In en, this message translates to:
  /// **'Logs and other security tools on the target will show the scan.'**
  String get scannerConsentLogs;

  /// No description provided for @scannerConsentAgree.
  ///
  /// In en, this message translates to:
  /// **'I understand this and am allowed to have these systems scanned.'**
  String get scannerConsentAgree;

  /// No description provided for @scannerConsentGiven.
  ///
  /// In en, this message translates to:
  /// **'Agreed by {email},'**
  String scannerConsentGiven(String email);

  /// No description provided for @scannerProofIntro.
  ///
  /// In en, this message translates to:
  /// **'Prove that the domain is yours: publish the value in one of the two places, then check.'**
  String get scannerProofIntro;

  /// No description provided for @scannerProofDns.
  ///
  /// In en, this message translates to:
  /// **'TXT record:'**
  String get scannerProofDns;

  /// No description provided for @scannerProofWeb.
  ///
  /// In en, this message translates to:
  /// **'Or a page with nothing else:'**
  String get scannerProofWeb;

  /// No description provided for @scannerProofValue.
  ///
  /// In en, this message translates to:
  /// **'Value:'**
  String get scannerProofValue;

  /// No description provided for @scannerProofCheck.
  ///
  /// In en, this message translates to:
  /// **'Check proof'**
  String get scannerProofCheck;

  /// No description provided for @scannerTargetsTitle.
  ///
  /// In en, this message translates to:
  /// **'Targets'**
  String get scannerTargetsTitle;

  /// No description provided for @scannerTargetsDescription.
  ///
  /// In en, this message translates to:
  /// **'Only what is listed here is scanned, at most {max} targets. Each is checked again before every scan.'**
  String scannerTargetsDescription(String max);

  /// No description provided for @scannerTargetsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No targets yet.'**
  String get scannerTargetsEmpty;

  /// No description provided for @scannerTargetsAdd.
  ///
  /// In en, this message translates to:
  /// **'Add target'**
  String get scannerTargetsAdd;

  /// No description provided for @scannerTargetsKind.
  ///
  /// In en, this message translates to:
  /// **'Kind'**
  String get scannerTargetsKind;

  /// No description provided for @scannerTargetsEvery.
  ///
  /// In en, this message translates to:
  /// **'Every'**
  String get scannerTargetsEvery;

  /// No description provided for @scannerTargetsDays.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} day} other{{count} days}}'**
  String scannerTargetsDays(int count);

  /// No description provided for @scannerTargetsNext.
  ///
  /// In en, this message translates to:
  /// **'due'**
  String get scannerTargetsNext;

  /// No description provided for @scannerTargetsRequested.
  ///
  /// In en, this message translates to:
  /// **'starts next'**
  String get scannerTargetsRequested;

  /// No description provided for @scannerTargetsSixHours.
  ///
  /// In en, this message translates to:
  /// **'every 6 hours'**
  String get scannerTargetsSixHours;

  /// No description provided for @scannerTargetsSixHoursDomain.
  ///
  /// In en, this message translates to:
  /// **'The records and certificates of the domain are read every 6 hours.'**
  String get scannerTargetsSixHoursDomain;

  /// No description provided for @scannerTargetsNoEngine.
  ///
  /// In en, this message translates to:
  /// **'cannot start: no connected scanner can do this. See Scanners above; OpenVAS is installed separately.'**
  String get scannerTargetsNoEngine;

  /// No description provided for @scannerTargetsOff.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get scannerTargetsOff;

  /// No description provided for @scannerTargetsRun.
  ///
  /// In en, this message translates to:
  /// **'Scan now'**
  String get scannerTargetsRun;

  /// No description provided for @scannerTargetsEnable.
  ///
  /// In en, this message translates to:
  /// **'Switch on'**
  String get scannerTargetsEnable;

  /// No description provided for @scannerTargetsDisable.
  ///
  /// In en, this message translates to:
  /// **'Switch off'**
  String get scannerTargetsDisable;

  /// No description provided for @scannerTargetsRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get scannerTargetsRemove;

  /// No description provided for @scannerTargetsRemoveTitle.
  ///
  /// In en, this message translates to:
  /// **'Remove {name}?'**
  String scannerTargetsRemoveTitle(String name);

  /// No description provided for @scannerTargetsRemoveBody.
  ///
  /// In en, this message translates to:
  /// **'It is not scanned any more. Its findings stay.'**
  String get scannerTargetsRemoveBody;

  /// No description provided for @scannerTargetsEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get scannerTargetsEdit;

  /// No description provided for @scannerTargetsEditTitle.
  ///
  /// In en, this message translates to:
  /// **'Change target'**
  String get scannerTargetsEditTitle;

  /// No description provided for @scannerAddHost.
  ///
  /// In en, this message translates to:
  /// **'Host and address'**
  String get scannerAddHost;

  /// No description provided for @scannerAddHostHint.
  ///
  /// In en, this message translates to:
  /// **'Private addresses the host itself reported in the last 24 hours and no other host has.'**
  String get scannerAddHostHint;

  /// No description provided for @scannerAddNoHosts.
  ///
  /// In en, this message translates to:
  /// **'No host has reported a private address of its own in the last 24 hours.'**
  String get scannerAddNoHosts;

  /// No description provided for @scannerAddDomain.
  ///
  /// In en, this message translates to:
  /// **'Domain'**
  String get scannerAddDomain;

  /// No description provided for @scannerAddDomainHint.
  ///
  /// In en, this message translates to:
  /// **'You prove it in the next step. Subdomains are targets of their own. The scanner asks crt.sh about its certificates.'**
  String get scannerAddDomainHint;

  /// No description provided for @scannerAddDomainExample.
  ///
  /// In en, this message translates to:
  /// **'example.com'**
  String get scannerAddDomainExample;

  /// No description provided for @scannerAddImage.
  ///
  /// In en, this message translates to:
  /// **'Image'**
  String get scannerAddImage;

  /// No description provided for @scannerAddImageHint.
  ///
  /// In en, this message translates to:
  /// **'Read from its registry without a login.'**
  String get scannerAddImageHint;

  /// No description provided for @scannerAddImageExample.
  ///
  /// In en, this message translates to:
  /// **'ghcr.io/acme/shop:1.4'**
  String get scannerAddImageExample;

  /// No description provided for @scannerAddGithub.
  ///
  /// In en, this message translates to:
  /// **'Account or repository'**
  String get scannerAddGithub;

  /// No description provided for @scannerAddGithubHint.
  ///
  /// In en, this message translates to:
  /// **'With the read-only token the scanner was given.'**
  String get scannerAddGithubHint;

  /// No description provided for @scannerAddGithubExample.
  ///
  /// In en, this message translates to:
  /// **'acme or acme/shop'**
  String get scannerAddGithubExample;

  /// No description provided for @scannerAddNetwork.
  ///
  /// In en, this message translates to:
  /// **'Network'**
  String get scannerAddNetwork;

  /// No description provided for @scannerAddNetworkHint.
  ///
  /// In en, this message translates to:
  /// **'Looks for machines without an agent, and for no holes. A private network of at most /22 that one of your hosts is in.'**
  String get scannerAddNetworkHint;

  /// No description provided for @scannerAddNetworkExample.
  ///
  /// In en, this message translates to:
  /// **'10.0.4.0/24'**
  String get scannerAddNetworkExample;

  /// No description provided for @scannerAddNetworkHosts.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} host} other{{count} hosts}}'**
  String scannerAddNetworkHosts(int count);

  /// No description provided for @scannerAddDays.
  ///
  /// In en, this message translates to:
  /// **'Scan every (days)'**
  String get scannerAddDays;

  /// No description provided for @scannerAddIssuers.
  ///
  /// In en, this message translates to:
  /// **'Expected certificate authorities'**
  String get scannerAddIssuers;

  /// No description provided for @scannerAddIssuersHint.
  ///
  /// In en, this message translates to:
  /// **'Separated by commas. Certificates of others are then reported as high.'**
  String get scannerAddIssuersHint;

  /// No description provided for @scannerAddDkim.
  ///
  /// In en, this message translates to:
  /// **'DKIM selectors'**
  String get scannerAddDkim;

  /// No description provided for @scannerAddDkimHint.
  ///
  /// In en, this message translates to:
  /// **'Separated by commas. They have to exist; common ones are looked up anyway.'**
  String get scannerAddDkimHint;

  /// No description provided for @scannerKindsHost.
  ///
  /// In en, this message translates to:
  /// **'Host'**
  String get scannerKindsHost;

  /// No description provided for @scannerKindsDomain.
  ///
  /// In en, this message translates to:
  /// **'Domain'**
  String get scannerKindsDomain;

  /// No description provided for @scannerKindsImage.
  ///
  /// In en, this message translates to:
  /// **'Container image'**
  String get scannerKindsImage;

  /// No description provided for @scannerKindsGithub.
  ///
  /// In en, this message translates to:
  /// **'GitHub account'**
  String get scannerKindsGithub;

  /// No description provided for @scannerKindsNetwork.
  ///
  /// In en, this message translates to:
  /// **'Private network'**
  String get scannerKindsNetwork;

  /// No description provided for @checksIntro.
  ///
  /// In en, this message translates to:
  /// **'Rules of your own about your own data: a query that a host runs on its database, or a watch over who uses a database. openlog never changes a database. What a query may read is decided in the configuration of the host and by the rights of its database account.'**
  String get checksIntro;

  /// No description provided for @checksGuide.
  ///
  /// In en, this message translates to:
  /// **'How to set it up'**
  String get checksGuide;

  /// No description provided for @checksNewQuery.
  ///
  /// In en, this message translates to:
  /// **'New query'**
  String get checksNewQuery;

  /// No description provided for @checksNewWatch.
  ///
  /// In en, this message translates to:
  /// **'New database watch'**
  String get checksNewWatch;

  /// No description provided for @checksEmptyHint.
  ///
  /// In en, this message translates to:
  /// **'Start from a template, such as a balance that does not match its transactions. First let a host offer a database: custom_checks in the configuration of the infra agent.'**
  String get checksEmptyHint;

  /// No description provided for @checksSqlOnHost.
  ///
  /// In en, this message translates to:
  /// **'The query is in a file on the host and is not sent to openlog.'**
  String get checksSqlOnHost;

  /// No description provided for @checksVersions.
  ///
  /// In en, this message translates to:
  /// **'Versions'**
  String get checksVersions;

  /// No description provided for @checksVersion.
  ///
  /// In en, this message translates to:
  /// **'Version {n}'**
  String checksVersion(String n);

  /// No description provided for @checksRestoredFrom.
  ///
  /// In en, this message translates to:
  /// **'restored from version {n}'**
  String checksRestoredFrom(String n);

  /// No description provided for @checksRestore.
  ///
  /// In en, this message translates to:
  /// **'Restore'**
  String get checksRestore;

  /// No description provided for @checksConfirmRestore.
  ///
  /// In en, this message translates to:
  /// **'Make this the newest version'**
  String get checksConfirmRestore;

  /// No description provided for @checksKindsRows.
  ///
  /// In en, this message translates to:
  /// **'Rows that should not exist'**
  String get checksKindsRows;

  /// No description provided for @checksKindsNumber.
  ///
  /// In en, this message translates to:
  /// **'A number against a limit'**
  String get checksKindsNumber;

  /// No description provided for @checksKindsEvents.
  ///
  /// In en, this message translates to:
  /// **'New events'**
  String get checksKindsEvents;

  /// No description provided for @checksKindHintsRows.
  ///
  /// In en, this message translates to:
  /// **'Every row the query returns is a problem. The finding closes when the query returns nothing again.'**
  String get checksKindHintsRows;

  /// No description provided for @checksKindHintsNumber.
  ///
  /// In en, this message translates to:
  /// **'The query returns one row, and its first column is compared with the limit. The finding closes when the number is fine again.'**
  String get checksKindHintsNumber;

  /// No description provided for @checksKindHintsEvents.
  ///
  /// In en, this message translates to:
  /// **'Every row is something that happened and is reported once. Limit the query to new rows with {since}, such as created_at > \'{since}\' (UTC).'**
  String checksKindHintsEvents(String since);

  /// No description provided for @checksColumnHintsRows.
  ///
  /// In en, this message translates to:
  /// **'Only these columns leave the host, as evidence. Without any, only the number of rows does.'**
  String get checksColumnHintsRows;

  /// No description provided for @checksColumnHintsNumber.
  ///
  /// In en, this message translates to:
  /// **'The first column is the number. Only these columns leave the host.'**
  String get checksColumnHintsNumber;

  /// No description provided for @checksColumnHintsEvents.
  ///
  /// In en, this message translates to:
  /// **'The first column identifies the row, such as its id. Only these columns leave the host.'**
  String get checksColumnHintsEvents;

  /// No description provided for @checksMasksNone.
  ///
  /// In en, this message translates to:
  /// **'Show'**
  String get checksMasksNone;

  /// No description provided for @checksMasksPartial.
  ///
  /// In en, this message translates to:
  /// **'Last four characters'**
  String get checksMasksPartial;

  /// No description provided for @checksMasksHash.
  ///
  /// In en, this message translates to:
  /// **'Hash'**
  String get checksMasksHash;

  /// No description provided for @checksTestRun.
  ///
  /// In en, this message translates to:
  /// **'Test now'**
  String get checksTestRun;

  /// No description provided for @checksTestRunning.
  ///
  /// In en, this message translates to:
  /// **'The host is running it…'**
  String get checksTestRunning;

  /// No description provided for @checksTestTitle.
  ///
  /// In en, this message translates to:
  /// **'Result of the test'**
  String get checksTestTitle;

  /// No description provided for @checksTestHint.
  ///
  /// In en, this message translates to:
  /// **'No finding is opened. Who tested which query is in the audit log.'**
  String get checksTestHint;

  /// No description provided for @checksTestExpired.
  ///
  /// In en, this message translates to:
  /// **'The host did not answer. Is its infra agent running?'**
  String get checksTestExpired;

  /// No description provided for @checksFormName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get checksFormName;

  /// No description provided for @checksFormNameHint.
  ///
  /// In en, this message translates to:
  /// **'It becomes the title of the findings.'**
  String get checksFormNameHint;

  /// No description provided for @checksFormId.
  ///
  /// In en, this message translates to:
  /// **'Id'**
  String get checksFormId;

  /// No description provided for @checksFormIdHint.
  ///
  /// In en, this message translates to:
  /// **'Cannot be changed later.'**
  String get checksFormIdHint;

  /// No description provided for @checksFormTemplate.
  ///
  /// In en, this message translates to:
  /// **'Start from a template'**
  String get checksFormTemplate;

  /// No description provided for @checksFormTemplateHint.
  ///
  /// In en, this message translates to:
  /// **'The tables are those of an invented shop. Put in your own.'**
  String get checksFormTemplateHint;

  /// No description provided for @checksFormNoTemplate.
  ///
  /// In en, this message translates to:
  /// **'No template'**
  String get checksFormNoTemplate;

  /// No description provided for @checksFormDatabase.
  ///
  /// In en, this message translates to:
  /// **'Database'**
  String get checksFormDatabase;

  /// No description provided for @checksFormDatabaseHint.
  ///
  /// In en, this message translates to:
  /// **'The databases that hosts offer in their own configuration.'**
  String get checksFormDatabaseHint;

  /// No description provided for @checksFormNoHosts.
  ///
  /// In en, this message translates to:
  /// **'No host offers a database yet. Add custom_checks to the configuration of an infra agent, and approve the host in openlog.'**
  String get checksFormNoHosts;

  /// No description provided for @checksFormNotAllowed.
  ///
  /// In en, this message translates to:
  /// **'{name} (the host does not allow queries from openlog)'**
  String checksFormNotAllowed(String name);

  /// No description provided for @checksFormKind.
  ///
  /// In en, this message translates to:
  /// **'Kind'**
  String get checksFormKind;

  /// No description provided for @checksFormSql.
  ///
  /// In en, this message translates to:
  /// **'Query'**
  String get checksFormSql;

  /// No description provided for @checksFormSqlHint.
  ///
  /// In en, this message translates to:
  /// **'One SELECT. It runs in a read-only transaction with a time limit, as the account the host chose.'**
  String get checksFormSqlHint;

  /// No description provided for @checksFormColumns.
  ///
  /// In en, this message translates to:
  /// **'Columns'**
  String get checksFormColumns;

  /// No description provided for @checksFormColumnName.
  ///
  /// In en, this message translates to:
  /// **'Column {n}'**
  String checksFormColumnName(String n);

  /// No description provided for @checksFormRemoveColumn.
  ///
  /// In en, this message translates to:
  /// **'Remove column {n}'**
  String checksFormRemoveColumn(String n);

  /// No description provided for @checksFormAddColumn.
  ///
  /// In en, this message translates to:
  /// **'Add a column'**
  String get checksFormAddColumn;

  /// No description provided for @checksFormAllowedRows.
  ///
  /// In en, this message translates to:
  /// **'Accepted rows'**
  String get checksFormAllowedRows;

  /// No description provided for @checksFormAllowedRowsHint.
  ///
  /// In en, this message translates to:
  /// **'Known rows that are no problem.'**
  String get checksFormAllowedRowsHint;

  /// No description provided for @checksFormOperator.
  ///
  /// In en, this message translates to:
  /// **'Comparison'**
  String get checksFormOperator;

  /// No description provided for @checksFormThreshold.
  ///
  /// In en, this message translates to:
  /// **'Report when the number is'**
  String get checksFormThreshold;

  /// No description provided for @checksFormInterval.
  ///
  /// In en, this message translates to:
  /// **'Every (minutes)'**
  String get checksFormInterval;

  /// No description provided for @checksFormTimeout.
  ///
  /// In en, this message translates to:
  /// **'Time limit (seconds)'**
  String get checksFormTimeout;

  /// No description provided for @checksFormRemediationHint.
  ///
  /// In en, this message translates to:
  /// **'Shown with the finding.'**
  String get checksFormRemediationHint;

  /// No description provided for @checksFormCreate.
  ///
  /// In en, this message translates to:
  /// **'Create'**
  String get checksFormCreate;

  /// No description provided for @checksFormSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get checksFormSave;

  /// No description provided for @checksWatchIntro.
  ///
  /// In en, this message translates to:
  /// **'Reads the audit log of the database, which has to reach openlog. Writes to sensitive tables by anybody else, changes of the schema or of rights, unexpected clients and any touch of a decoy are reported at once. The guide has the settings to copy.'**
  String get checksWatchIntro;

  /// No description provided for @checksWatchHost.
  ///
  /// In en, this message translates to:
  /// **'Host'**
  String get checksWatchHost;

  /// No description provided for @checksWatchEngine.
  ///
  /// In en, this message translates to:
  /// **'Database'**
  String get checksWatchEngine;

  /// No description provided for @checksWatchDatabase.
  ///
  /// In en, this message translates to:
  /// **'Name of the database'**
  String get checksWatchDatabase;

  /// No description provided for @checksWatchDatabaseHint.
  ///
  /// In en, this message translates to:
  /// **'As its log writes it.'**
  String get checksWatchDatabaseHint;

  /// No description provided for @checksWatchContainer.
  ///
  /// In en, this message translates to:
  /// **'Container'**
  String get checksWatchContainer;

  /// No description provided for @checksWatchContainerHint.
  ///
  /// In en, this message translates to:
  /// **'Only when the database logs to the output of a container.'**
  String get checksWatchContainerHint;

  /// No description provided for @checksWatchInspect.
  ///
  /// In en, this message translates to:
  /// **'Look at the audit settings'**
  String get checksWatchInspect;

  /// No description provided for @checksWatchInspectHint.
  ///
  /// In en, this message translates to:
  /// **'The agent checks every five minutes that the audit is still on, through this entry of custom_checks.'**
  String get checksWatchInspectHint;

  /// No description provided for @checksWatchNoInspect.
  ///
  /// In en, this message translates to:
  /// **'No'**
  String get checksWatchNoInspect;

  /// No description provided for @checksWatchQuiet.
  ///
  /// In en, this message translates to:
  /// **'Report silence after (minutes)'**
  String get checksWatchQuiet;

  /// No description provided for @checksWatchQuietHint.
  ///
  /// In en, this message translates to:
  /// **'0 = never.'**
  String get checksWatchQuietHint;

  /// No description provided for @checksWatchTables.
  ///
  /// In en, this message translates to:
  /// **'Sensitive tables'**
  String get checksWatchTables;

  /// No description provided for @checksWatchTablesHint.
  ///
  /// In en, this message translates to:
  /// **'One per line, with or without the schema.'**
  String get checksWatchTablesHint;

  /// No description provided for @checksWatchWriters.
  ///
  /// In en, this message translates to:
  /// **'Who may write'**
  String get checksWatchWriters;

  /// No description provided for @checksWatchWritersHint.
  ///
  /// In en, this message translates to:
  /// **'role@client, one per line. They may also change the schema. The client is an address, a network, local or *.'**
  String get checksWatchWritersHint;

  /// No description provided for @checksWatchClients.
  ///
  /// In en, this message translates to:
  /// **'Who may only connect'**
  String get checksWatchClients;

  /// No description provided for @checksWatchClientsHint.
  ///
  /// In en, this message translates to:
  /// **'role@client, such as backups and the account of the checks.'**
  String get checksWatchClientsHint;

  /// No description provided for @checksWatchDecoyRoles.
  ///
  /// In en, this message translates to:
  /// **'Decoy accounts'**
  String get checksWatchDecoyRoles;

  /// No description provided for @checksWatchDecoyRolesHint.
  ///
  /// In en, this message translates to:
  /// **'Accounts that exist only as bait and have no rights.'**
  String get checksWatchDecoyRolesHint;

  /// No description provided for @checksWatchDecoyTables.
  ///
  /// In en, this message translates to:
  /// **'Decoy tables'**
  String get checksWatchDecoyTables;

  /// No description provided for @checksWatchDecoyTablesHint.
  ///
  /// In en, this message translates to:
  /// **'A table per line, followed by who is expected to read it.'**
  String get checksWatchDecoyTablesHint;

  /// No description provided for @operatorActionsAllowScanner.
  ///
  /// In en, this message translates to:
  /// **'Allow scanning'**
  String get operatorActionsAllowScanner;

  /// No description provided for @operatorActionsAllowScannerHint.
  ///
  /// In en, this message translates to:
  /// **'The organization\'s admins can then install a scanner and choose what it scans. Allow it only to organizations you trust: run a scanner in your network only for your own.'**
  String get operatorActionsAllowScannerHint;

  /// No description provided for @operatorActionsDenyScanner.
  ///
  /// In en, this message translates to:
  /// **'Stop allowing scanning'**
  String get operatorActionsDenyScanner;

  /// No description provided for @operatorActionsAllowReviewer.
  ///
  /// In en, this message translates to:
  /// **'Allow the reviewer'**
  String get operatorActionsAllowReviewer;

  /// No description provided for @operatorActionsAllowReviewerHint.
  ///
  /// In en, this message translates to:
  /// **'The organization can then have its findings reviewed by the openlog-reviewer of this installation, which works with the account that you signed in to on the server. Allow it only for your own organizations: for others an API key of theirs is the right choice.'**
  String get operatorActionsAllowReviewerHint;

  /// No description provided for @operatorActionsDenyReviewer.
  ///
  /// In en, this message translates to:
  /// **'Stop allowing the reviewer'**
  String get operatorActionsDenyReviewer;

  /// No description provided for @stepUpTitle.
  ///
  /// In en, this message translates to:
  /// **'Confirm that it is you'**
  String get stepUpTitle;

  /// No description provided for @stepUpBody.
  ///
  /// In en, this message translates to:
  /// **'This change needs your password again. After that it works for 10 minutes, on this device and in this organization only.'**
  String get stepUpBody;

  /// No description provided for @stepUpOnceTitle.
  ///
  /// In en, this message translates to:
  /// **'Confirm this change'**
  String get stepUpOnceTitle;

  /// No description provided for @stepUpOnceBody.
  ///
  /// In en, this message translates to:
  /// **'It stays in force after today, so your password is asked for every time, also while sensitive changes are open. You get an e-mail about it if the server sends any.'**
  String get stepUpOnceBody;

  /// No description provided for @stepUpCodeHint.
  ///
  /// In en, this message translates to:
  /// **'From your authenticator app, or a recovery code. A code works once.'**
  String get stepUpCodeHint;

  /// No description provided for @stepUpConfirm.
  ///
  /// In en, this message translates to:
  /// **'Confirm'**
  String get stepUpConfirm;

  /// No description provided for @stepUpWrongPassword.
  ///
  /// In en, this message translates to:
  /// **'That is not your password.'**
  String get stepUpWrongPassword;

  /// No description provided for @stepUpNeedsCode.
  ///
  /// In en, this message translates to:
  /// **'Your account has two-factor sign-in. Enter a code as well.'**
  String get stepUpNeedsCode;

  /// No description provided for @stepUpTooMany.
  ///
  /// In en, this message translates to:
  /// **'Too many wrong tries. Wait a while, or use the web console.'**
  String get stepUpTooMany;

  /// No description provided for @stepUpCancelled.
  ///
  /// In en, this message translates to:
  /// **'Not confirmed, so nothing was changed.'**
  String get stepUpCancelled;

  /// No description provided for @stepUpOlderServer.
  ///
  /// In en, this message translates to:
  /// **'This server does not let the app make these changes yet. Update openlog, or use the web console.'**
  String get stepUpOlderServer;

  /// No description provided for @stepUpNoPassword.
  ///
  /// In en, this message translates to:
  /// **'Your account has no password, because you sign in with single sign-on. The app cannot confirm that it is you, so make these changes in the web console.'**
  String get stepUpNoPassword;

  /// No description provided for @stepUpActive.
  ///
  /// In en, this message translates to:
  /// **'Sensitive changes are open on this device until {time}.'**
  String stepUpActive(String time);

  /// No description provided for @stepUpEnd.
  ///
  /// In en, this message translates to:
  /// **'Close them now'**
  String get stepUpEnd;

  /// No description provided for @copy.
  ///
  /// In en, this message translates to:
  /// **'Copy'**
  String get copy;

  /// No description provided for @copied.
  ///
  /// In en, this message translates to:
  /// **'Copied'**
  String get copied;

  /// No description provided for @share.
  ///
  /// In en, this message translates to:
  /// **'Share'**
  String get share;

  /// No description provided for @close.
  ///
  /// In en, this message translates to:
  /// **'Close'**
  String get close;

  /// No description provided for @setupSaved.
  ///
  /// In en, this message translates to:
  /// **'Saved.'**
  String get setupSaved;

  /// No description provided for @securityRequired.
  ///
  /// In en, this message translates to:
  /// **'Required.'**
  String get securityRequired;

  /// No description provided for @securityTabSettings.
  ///
  /// In en, this message translates to:
  /// **'Settings'**
  String get securityTabSettings;

  /// No description provided for @securitySettingsHint.
  ///
  /// In en, this message translates to:
  /// **'What is set up once. Most changes ask for your password.'**
  String get securitySettingsHint;

  /// No description provided for @firewallsRemoveTitle.
  ///
  /// In en, this message translates to:
  /// **'Remove {name}?'**
  String firewallsRemoveTitle(String name);

  /// No description provided for @firewallsRemoveBody.
  ///
  /// In en, this message translates to:
  /// **'openlog can no longer block addresses there.'**
  String get firewallsRemoveBody;

  /// No description provided for @firewallsUnprotectTitle.
  ///
  /// In en, this message translates to:
  /// **'These can then be blocked. Save?'**
  String get firewallsUnprotectTitle;

  /// No description provided for @reviewSettingsKeyRemoveBody.
  ///
  /// In en, this message translates to:
  /// **'No finding is reviewed any more, and the key has to be entered again to go on.'**
  String get reviewSettingsKeyRemoveBody;

  /// No description provided for @scannerUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Scanning is not switched on for this organization. This installation is open to others, so its operator allows it per organization: Operator, the organization, Allow scanning.'**
  String get scannerUnavailable;

  /// No description provided for @scannerConnected.
  ///
  /// In en, this message translates to:
  /// **'{name} is connected. Now switch scanning on and add targets below.'**
  String scannerConnected(String name);

  /// No description provided for @scannerLoopback.
  ///
  /// In en, this message translates to:
  /// **'The app uses {url}, which another machine cannot reach. Connect the app to the address that it can, and create the code there.'**
  String scannerLoopback(String url);

  /// No description provided for @scannerStatusRemoveTitle.
  ///
  /// In en, this message translates to:
  /// **'Remove {name}?'**
  String scannerStatusRemoveTitle(String name);

  /// No description provided for @scannerStatusRemoveBody.
  ///
  /// In en, this message translates to:
  /// **'Its key is revoked, and a scan it is running ends. To use it again, set it up with a new code.'**
  String get scannerStatusRemoveBody;

  /// No description provided for @scannerOptionsTokenRemoveBody.
  ///
  /// In en, this message translates to:
  /// **'GitHub is no longer scanned until a token is entered again.'**
  String get scannerOptionsTokenRemoveBody;

  /// No description provided for @addressSettingsKeyRemoveBody.
  ///
  /// In en, this message translates to:
  /// **'AbuseIPDB is no longer asked until a key is entered again.'**
  String get addressSettingsKeyRemoveBody;

  /// No description provided for @telegramOpen.
  ///
  /// In en, this message translates to:
  /// **'Open the chat'**
  String get telegramOpen;

  /// No description provided for @checksDeleteTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete this check?'**
  String get checksDeleteTitle;

  /// No description provided for @checksDeleteBody.
  ///
  /// In en, this message translates to:
  /// **'Its versions and results are deleted. Its findings stay.'**
  String get checksDeleteBody;

  /// No description provided for @checksSwitchOn.
  ///
  /// In en, this message translates to:
  /// **'Switch on'**
  String get checksSwitchOn;

  /// No description provided for @checksColumnLeaves.
  ///
  /// In en, this message translates to:
  /// **'Leaves the host as'**
  String get checksColumnLeaves;

  /// No description provided for @dmarcUpload.
  ///
  /// In en, this message translates to:
  /// **'Upload a report'**
  String get dmarcUpload;

  /// No description provided for @dmarcFileTooLarge.
  ///
  /// In en, this message translates to:
  /// **'The file is larger than 16 MB.'**
  String get dmarcFileTooLarge;

  /// No description provided for @scannerPermissionTitle.
  ///
  /// In en, this message translates to:
  /// **'Who may use the scanner and the reviewer'**
  String get scannerPermissionTitle;

  /// No description provided for @scannerPermissionHint.
  ///
  /// In en, this message translates to:
  /// **'For the operator: which organizations of this installation may use the scanner and the reviewer.'**
  String get scannerPermissionHint;

  /// No description provided for @scannerPermissionSearch.
  ///
  /// In en, this message translates to:
  /// **'Search organizations'**
  String get scannerPermissionSearch;

  /// No description provided for @scannerPermissionEmpty.
  ///
  /// In en, this message translates to:
  /// **'No organization matches.'**
  String get scannerPermissionEmpty;

  /// No description provided for @scannerPermissionAllowed.
  ///
  /// In en, this message translates to:
  /// **'May scan'**
  String get scannerPermissionAllowed;

  /// No description provided for @scannerPermissionReviewerAllowed.
  ///
  /// In en, this message translates to:
  /// **'May use the reviewer'**
  String get scannerPermissionReviewerAllowed;

  /// No description provided for @scannerPermissionReasonHint.
  ///
  /// In en, this message translates to:
  /// **'At least 3 characters. The organization sees it in its audit log.'**
  String get scannerPermissionReasonHint;

  /// No description provided for @telegramSharedBot.
  ///
  /// In en, this message translates to:
  /// **'Another program reads this bot too. Telegram gives each message to one of them only, so commands and pressed buttons get lost. Give openlog a bot of its own, or stop the other program.'**
  String get telegramSharedBot;

  /// No description provided for @telegramOwnBotCreate.
  ///
  /// In en, this message translates to:
  /// **'In Telegram, write /newbot to @BotFather and copy the token it gives you.'**
  String get telegramOwnBotCreate;

  /// No description provided for @telegramOwnBotAdd.
  ///
  /// In en, this message translates to:
  /// **'Add the new bot to the group that gets the notifications. In a private chat, write /start to it.'**
  String get telegramOwnBotAdd;

  /// No description provided for @telegramOwnBotToken.
  ///
  /// In en, this message translates to:
  /// **'Edit the channel, replace the token with the one of the new bot, then link your account here.'**
  String get telegramOwnBotToken;

  /// No description provided for @expectedImport.
  ///
  /// In en, this message translates to:
  /// **'Import logins'**
  String get expectedImport;

  /// No description provided for @expectedImportTooLarge.
  ///
  /// In en, this message translates to:
  /// **'The file is larger than 256 KB.'**
  String get expectedImportTooLarge;

  /// No description provided for @expectedImportLines.
  ///
  /// In en, this message translates to:
  /// **'Lines of user, network and host'**
  String get expectedImportLines;

  /// No description provided for @expectedImportLinesHint.
  ///
  /// In en, this message translates to:
  /// **'Separated by commas, semicolons, tabs or spaces. * is any. A host is named by its name or id. # begins a comment.'**
  String get expectedImportLinesHint;

  /// No description provided for @expectedImportFile.
  ///
  /// In en, this message translates to:
  /// **'Or choose a file'**
  String get expectedImportFile;

  /// No description provided for @expectedImportCheck.
  ///
  /// In en, this message translates to:
  /// **'Check the lines'**
  String get expectedImportCheck;

  /// No description provided for @expectedImportSave.
  ///
  /// In en, this message translates to:
  /// **'Save them'**
  String get expectedImportSave;

  /// No description provided for @expectedImportLine.
  ///
  /// In en, this message translates to:
  /// **'Line {line}'**
  String expectedImportLine(String line);

  /// No description provided for @expectedImportEmpty.
  ///
  /// In en, this message translates to:
  /// **'There is no line to import.'**
  String get expectedImportEmpty;

  /// No description provided for @expectedImportErrors.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} line cannot be used. Nothing was saved.} other{{count} lines cannot be used. Nothing was saved.}}'**
  String expectedImportErrors(int count);

  /// No description provided for @expectedImportPreview.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} entry will be saved:} other{{count} entries will be saved:}}'**
  String expectedImportPreview(int count);

  /// No description provided for @notifyTitle.
  ///
  /// In en, this message translates to:
  /// **'Sent at once'**
  String get notifyTitle;

  /// No description provided for @notifyHint.
  ///
  /// In en, this message translates to:
  /// **'How severe an event has to be to be sent within a minute. What is milder waits for the daily digest. A state, such as a setting a scan found, waits for the digest unless it has just become dangerous.'**
  String get notifyHint;

  /// No description provided for @notifyFrom.
  ///
  /// In en, this message translates to:
  /// **'Send at once'**
  String get notifyFrom;

  /// No description provided for @notifyCritical.
  ///
  /// In en, this message translates to:
  /// **'Critical only'**
  String get notifyCritical;

  /// No description provided for @notifyHigh.
  ///
  /// In en, this message translates to:
  /// **'Critical and high'**
  String get notifyHigh;

  /// No description provided for @notifyMedium.
  ///
  /// In en, this message translates to:
  /// **'Critical, high and medium'**
  String get notifyMedium;

  /// No description provided for @notifyLow.
  ///
  /// In en, this message translates to:
  /// **'Everything except info'**
  String get notifyLow;

  /// No description provided for @profilerTitle.
  ///
  /// In en, this message translates to:
  /// **'Whole-host profiler'**
  String get profilerTitle;

  /// No description provided for @profilerVersionUnknown.
  ///
  /// In en, this message translates to:
  /// **'Version not reported'**
  String get profilerVersionUnknown;

  /// No description provided for @profilerRunning.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get profilerRunning;

  /// No description provided for @profilerNotRunning.
  ///
  /// In en, this message translates to:
  /// **'Not running'**
  String get profilerNotRunning;

  /// No description provided for @profilerBehind.
  ///
  /// In en, this message translates to:
  /// **'Older than the infra agent ({version})'**
  String profilerBehind(String version);

  /// No description provided for @profilerSoon.
  ///
  /// In en, this message translates to:
  /// **'The infra agent updates it within a few minutes.'**
  String get profilerSoon;

  /// No description provided for @profilerRolledBack.
  ///
  /// In en, this message translates to:
  /// **'{version} did not run on this host, so the version before it is back. The next release is tried again.'**
  String profilerRolledBack(String version);

  /// No description provided for @profilerFailed.
  ///
  /// In en, this message translates to:
  /// **'The update to {version} did not work.'**
  String profilerFailed(String version);

  /// No description provided for @securityReportHeading.
  ///
  /// In en, this message translates to:
  /// **'Security report: {organization}'**
  String securityReportHeading(String organization);

  /// No description provided for @securityReportLimits.
  ///
  /// In en, this message translates to:
  /// **'This report says what openlog saw and what was decided in it. It is no audit and no certification. What it does not cover is at the end.'**
  String get securityReportLimits;

  /// No description provided for @securityReportPeriod.
  ///
  /// In en, this message translates to:
  /// **'Period'**
  String get securityReportPeriod;

  /// No description provided for @securityReportPeriodsD30.
  ///
  /// In en, this message translates to:
  /// **'last 30 days'**
  String get securityReportPeriodsD30;

  /// No description provided for @securityReportPeriodsD90.
  ///
  /// In en, this message translates to:
  /// **'last 90 days'**
  String get securityReportPeriodsD90;

  /// No description provided for @securityReportPeriodsD365.
  ///
  /// In en, this message translates to:
  /// **'last year'**
  String get securityReportPeriodsD365;

  /// No description provided for @securityReportCreatedAt.
  ///
  /// In en, this message translates to:
  /// **'Created at'**
  String get securityReportCreatedAt;

  /// No description provided for @securityReportCreatedBy.
  ///
  /// In en, this message translates to:
  /// **'Created by'**
  String get securityReportCreatedBy;

  /// No description provided for @securityReportByKey.
  ///
  /// In en, this message translates to:
  /// **'API key {name}'**
  String securityReportByKey(String name);

  /// No description provided for @securityReportTilesOpen.
  ///
  /// In en, this message translates to:
  /// **'Open findings'**
  String get securityReportTilesOpen;

  /// No description provided for @securityReportTilesOverdue.
  ///
  /// In en, this message translates to:
  /// **'Overdue'**
  String get securityReportTilesOverdue;

  /// No description provided for @securityReportTilesAttacks.
  ///
  /// In en, this message translates to:
  /// **'Attacks in the period'**
  String get securityReportTilesAttacks;

  /// No description provided for @securityReportTilesMedian.
  ///
  /// In en, this message translates to:
  /// **'Median time to fix'**
  String get securityReportTilesMedian;

  /// No description provided for @securityReportTilesOnTime.
  ///
  /// In en, this message translates to:
  /// **'Fixed on time'**
  String get securityReportTilesOnTime;

  /// No description provided for @securityReportTilesAccepted.
  ///
  /// In en, this message translates to:
  /// **'Accepted risks'**
  String get securityReportTilesAccepted;

  /// No description provided for @securityReportOpen.
  ///
  /// In en, this message translates to:
  /// **'Open findings'**
  String get securityReportOpen;

  /// No description provided for @securityReportOpenHint.
  ///
  /// In en, this message translates to:
  /// **'Open and acknowledged ones as of now, the most severe first.'**
  String get securityReportOpenHint;

  /// No description provided for @securityReportNoneOpen.
  ///
  /// In en, this message translates to:
  /// **'No finding is open.'**
  String get securityReportNoneOpen;

  /// No description provided for @securityReportOpenSince.
  ///
  /// In en, this message translates to:
  /// **'open since'**
  String get securityReportOpenSince;

  /// No description provided for @securityReportOverdue.
  ///
  /// In en, this message translates to:
  /// **'Overdue'**
  String get securityReportOverdue;

  /// No description provided for @securityReportOverdueHint.
  ///
  /// In en, this message translates to:
  /// **'Open findings that are past their fix target, the longest overdue first.'**
  String get securityReportOverdueHint;

  /// No description provided for @securityReportNoneOverdue.
  ///
  /// In en, this message translates to:
  /// **'Nothing is overdue.'**
  String get securityReportNoneOverdue;

  /// No description provided for @securityReportFix.
  ///
  /// In en, this message translates to:
  /// **'How fast findings are fixed'**
  String get securityReportFix;

  /// No description provided for @securityReportFixHint.
  ///
  /// In en, this message translates to:
  /// **'Findings of the period by severity. The time runs from when a finding last became open.'**
  String get securityReportFixHint;

  /// No description provided for @securityReportFixColumnsTarget.
  ///
  /// In en, this message translates to:
  /// **'Target'**
  String get securityReportFixColumnsTarget;

  /// No description provided for @securityReportFixColumnsOpened.
  ///
  /// In en, this message translates to:
  /// **'Opened'**
  String get securityReportFixColumnsOpened;

  /// No description provided for @securityReportFixColumnsClosed.
  ///
  /// In en, this message translates to:
  /// **'Closed'**
  String get securityReportFixColumnsClosed;

  /// No description provided for @securityReportFixColumnsFixed.
  ///
  /// In en, this message translates to:
  /// **'Fixed'**
  String get securityReportFixColumnsFixed;

  /// No description provided for @securityReportFixColumnsMedian.
  ///
  /// In en, this message translates to:
  /// **'Median time to fix'**
  String get securityReportFixColumnsMedian;

  /// No description provided for @securityReportFixColumnsOnTime.
  ///
  /// In en, this message translates to:
  /// **'Fixed on time'**
  String get securityReportFixColumnsOnTime;

  /// No description provided for @securityReportFixColumnsHandled.
  ///
  /// In en, this message translates to:
  /// **'Closed by a person (median)'**
  String get securityReportFixColumnsHandled;

  /// No description provided for @securityReportFixColumnsOverdue.
  ///
  /// In en, this message translates to:
  /// **'Overdue now'**
  String get securityReportFixColumnsOverdue;

  /// No description provided for @securityReportAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get securityReportAll;

  /// No description provided for @securityReportFixNotesFixed.
  ///
  /// In en, this message translates to:
  /// **'Fixed: openlog looked again and the problem was gone.'**
  String get securityReportFixNotesFixed;

  /// No description provided for @securityReportFixNotesHandled.
  ///
  /// In en, this message translates to:
  /// **'Closed by a person: somebody said it is settled, such as an event that was looked into. openlog did not check that, so it does not count as fixed.'**
  String get securityReportFixNotesHandled;

  /// No description provided for @securityReportFixNotesAccepted.
  ///
  /// In en, this message translates to:
  /// **'An accepted risk is not fixed. If it is fixed later, the time during which it was accepted counts too.'**
  String get securityReportFixNotesAccepted;

  /// No description provided for @securityReportFixNotesReopened.
  ///
  /// In en, this message translates to:
  /// **'A finding that came back counts as open and not as fixed. Closed also includes findings that ended because openlog sees something again, such as a sensor that was silent.'**
  String get securityReportFixNotesReopened;

  /// No description provided for @securityReportAttacks.
  ///
  /// In en, this message translates to:
  /// **'Attacks'**
  String get securityReportAttacks;

  /// No description provided for @securityReportAttacksHint.
  ///
  /// In en, this message translates to:
  /// **'Findings that belong together, with activity in the period. The most severe first.'**
  String get securityReportAttacksHint;

  /// No description provided for @securityReportNoAttacks.
  ///
  /// In en, this message translates to:
  /// **'No attack was seen in the period.'**
  String get securityReportNoAttacks;

  /// No description provided for @securityReportAccepted.
  ///
  /// In en, this message translates to:
  /// **'Accepted risks'**
  String get securityReportAccepted;

  /// No description provided for @securityReportAcceptedHint.
  ///
  /// In en, this message translates to:
  /// **'What is not being fixed for now, why, who answers for it and until when.'**
  String get securityReportAcceptedHint;

  /// No description provided for @securityReportNoneAccepted.
  ///
  /// In en, this message translates to:
  /// **'No risk is accepted.'**
  String get securityReportNoneAccepted;

  /// No description provided for @securityReportPatterns.
  ///
  /// In en, this message translates to:
  /// **'For everything that matches'**
  String get securityReportPatterns;

  /// No description provided for @securityReportEveryHost.
  ///
  /// In en, this message translates to:
  /// **'every host'**
  String get securityReportEveryHost;

  /// No description provided for @securityReportCovers.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{covers {count} finding} other{covers {count} findings}}'**
  String securityReportCovers(int count);

  /// No description provided for @securityReportUntil.
  ///
  /// In en, this message translates to:
  /// **'until'**
  String get securityReportUntil;

  /// No description provided for @securityReportBlocks.
  ///
  /// In en, this message translates to:
  /// **'Blocked addresses'**
  String get securityReportBlocks;

  /// No description provided for @securityReportBlocksHint.
  ///
  /// In en, this message translates to:
  /// **'Addresses that are blocked at the firewall now.'**
  String get securityReportBlocksHint;

  /// No description provided for @securityReportNoBlocks.
  ///
  /// In en, this message translates to:
  /// **'No address is blocked.'**
  String get securityReportNoBlocks;

  /// No description provided for @securityReportCoverage.
  ///
  /// In en, this message translates to:
  /// **'What is watched'**
  String get securityReportCoverage;

  /// No description provided for @securityReportCoverageHint.
  ///
  /// In en, this message translates to:
  /// **'No finding can mean that nothing happened or that nobody looked.'**
  String get securityReportCoverageHint;

  /// No description provided for @securityReportHostsSeen.
  ///
  /// In en, this message translates to:
  /// **'{seen} of {total} Linux hosts are seen in full: sensor, system log, files, programs and connections.'**
  String securityReportHostsSeen(int seen, int total);

  /// No description provided for @securityReportRulesOn.
  ///
  /// In en, this message translates to:
  /// **'{on} of {total} rules can find something now.'**
  String securityReportRulesOn(int on, int total);

  /// No description provided for @securityReportAreasTodo.
  ///
  /// In en, this message translates to:
  /// **'Not watched, or only in part'**
  String get securityReportAreasTodo;

  /// No description provided for @securityReportAreasOptional.
  ///
  /// In en, this message translates to:
  /// **'Extra protection that is not in use'**
  String get securityReportAreasOptional;

  /// No description provided for @securityReportAreasOn.
  ///
  /// In en, this message translates to:
  /// **'Watched'**
  String get securityReportAreasOn;

  /// No description provided for @securityReportCompliance.
  ///
  /// In en, this message translates to:
  /// **'Compliance'**
  String get securityReportCompliance;

  /// No description provided for @securityReportComplianceHint.
  ///
  /// In en, this message translates to:
  /// **'How many controls of each framework openlog watches a part of. This is a map and not an assessment.'**
  String get securityReportComplianceHint;

  /// No description provided for @securityReportControls.
  ///
  /// In en, this message translates to:
  /// **'Controls'**
  String get securityReportControls;

  /// No description provided for @securityReportWithOpen.
  ///
  /// In en, this message translates to:
  /// **'With open findings'**
  String get securityReportWithOpen;

  /// No description provided for @securityReportWithoutOpen.
  ///
  /// In en, this message translates to:
  /// **'Watched, nothing open'**
  String get securityReportWithoutOpen;

  /// No description provided for @securityReportNotMonitored.
  ///
  /// In en, this message translates to:
  /// **'Not monitored'**
  String get securityReportNotMonitored;

  /// No description provided for @securityReportBackup.
  ///
  /// In en, this message translates to:
  /// **'Backup of openlog'**
  String get securityReportBackup;

  /// No description provided for @securityReportLastBackup.
  ///
  /// In en, this message translates to:
  /// **'Last backup'**
  String get securityReportLastBackup;

  /// No description provided for @securityReportLastTest.
  ///
  /// In en, this message translates to:
  /// **'Last restored as a test'**
  String get securityReportLastTest;

  /// No description provided for @securityReportBackupProblem.
  ///
  /// In en, this message translates to:
  /// **'Problem'**
  String get securityReportBackupProblem;

  /// No description provided for @securityReportNoBackup.
  ///
  /// In en, this message translates to:
  /// **'Not known here: openlog makes no backups on this server, or your account may not see the settings of the server.'**
  String get securityReportNoBackup;

  /// No description provided for @securityReportNotCovered.
  ///
  /// In en, this message translates to:
  /// **'What this report does not cover'**
  String get securityReportNotCovered;

  /// No description provided for @securityReportNotCoveredItemsWatched.
  ///
  /// In en, this message translates to:
  /// **'Everything that is listed above as not watched, and systems openlog knows nothing of.'**
  String get securityReportNotCoveredItemsWatched;

  /// No description provided for @securityReportNotCoveredItemsAssessment.
  ///
  /// In en, this message translates to:
  /// **'Processes, contracts and training. openlog cannot see them, and no number here says that a requirement is met.'**
  String get securityReportNotCoveredItemsAssessment;

  /// No description provided for @securityReportNotCoveredItemsNow.
  ///
  /// In en, this message translates to:
  /// **'How things looked in the past. Open findings, severities, fix targets and coverage are those of the moment the report was made. Resolved findings are deleted after 400 days.'**
  String get securityReportNotCoveredItemsNow;

  /// No description provided for @securityReportNotCoveredItemsDelay.
  ///
  /// In en, this message translates to:
  /// **'The exact moment of a fix. openlog notices it with its next look, which for a scan can be days later.'**
  String get securityReportNotCoveredItemsDelay;

  /// No description provided for @securityReportNotCoveredItemsGone.
  ///
  /// In en, this message translates to:
  /// **'Whether a problem was solved or went away. An image that no longer runs counts as fixed.'**
  String get securityReportNotCoveredItemsGone;

  /// No description provided for @securityReportNotCoveredItemsBackups.
  ///
  /// In en, this message translates to:
  /// **'Backups of your own systems. Only the backup of openlog itself is shown.'**
  String get securityReportNotCoveredItemsBackups;

  /// No description provided for @securityReportMore.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} more is not shown here.} other{{count} more are not shown here.}}'**
  String securityReportMore(int count);

  /// No description provided for @securityTabReport.
  ///
  /// In en, this message translates to:
  /// **'Report'**
  String get securityTabReport;

  /// No description provided for @securityReportPrint.
  ///
  /// In en, this message translates to:
  /// **'Print or save as PDF on the web'**
  String get securityReportPrint;

  /// No description provided for @securityReportMinutes.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} minute} other{{count} minutes}}'**
  String securityReportMinutes(int count);

  /// No description provided for @securityReportHours.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} hour} other{{count} hours}}'**
  String securityReportHours(int count);

  /// No description provided for @securityReportOneDay.
  ///
  /// In en, this message translates to:
  /// **'1 day'**
  String get securityReportOneDay;

  /// No description provided for @securityReportDays.
  ///
  /// In en, this message translates to:
  /// **'{value} days'**
  String securityReportDays(String value);

  /// No description provided for @ruleFormCopyTitle.
  ///
  /// In en, this message translates to:
  /// **'Copy of a built-in rule'**
  String get ruleFormCopyTitle;

  /// No description provided for @ruleFormCopy.
  ///
  /// In en, this message translates to:
  /// **'Copy as my own rule'**
  String get ruleFormCopy;

  /// No description provided for @ruleFormNotCopied.
  ///
  /// In en, this message translates to:
  /// **'Only openlog itself can make the events of this rule, so it cannot be copied.'**
  String get ruleFormNotCopied;

  /// No description provided for @ruleFormStartTitle.
  ///
  /// In en, this message translates to:
  /// **'Where do you want to start?'**
  String get ruleFormStartTitle;

  /// No description provided for @ruleFormStartLine.
  ///
  /// In en, this message translates to:
  /// **'From a line in the log'**
  String get ruleFormStartLine;

  /// No description provided for @ruleFormStartLineHint.
  ///
  /// In en, this message translates to:
  /// **'Find a line that interests you. openlog proposes the rest.'**
  String get ruleFormStartLineHint;

  /// No description provided for @ruleFormStartEmpty.
  ///
  /// In en, this message translates to:
  /// **'Empty rule'**
  String get ruleFormStartEmpty;

  /// No description provided for @ruleFormStartEmptyHint.
  ///
  /// In en, this message translates to:
  /// **'Describe everything yourself.'**
  String get ruleFormStartEmptyHint;

  /// No description provided for @ruleFormStartAgain.
  ///
  /// In en, this message translates to:
  /// **'Start with something else'**
  String get ruleFormStartAgain;

  /// No description provided for @ruleFormStartSearch.
  ///
  /// In en, this message translates to:
  /// **'Text in the line'**
  String get ruleFormStartSearch;

  /// No description provided for @ruleFormStartProgram.
  ///
  /// In en, this message translates to:
  /// **'Program'**
  String get ruleFormStartProgram;

  /// No description provided for @ruleFormStartPeriod.
  ///
  /// In en, this message translates to:
  /// **'Period'**
  String get ruleFormStartPeriod;

  /// No description provided for @ruleFormStartSimilar.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} line like this} other{{count} lines like this}}'**
  String ruleFormStartSimilar(int count);

  /// No description provided for @ruleFormStartNone.
  ///
  /// In en, this message translates to:
  /// **'No line found. Rules read the system log; applications and containers are not in it.'**
  String get ruleFormStartNone;

  /// No description provided for @ruleFormHoursH1.
  ///
  /// In en, this message translates to:
  /// **'Last hour'**
  String get ruleFormHoursH1;

  /// No description provided for @ruleFormHoursH24.
  ///
  /// In en, this message translates to:
  /// **'Last 24 hours'**
  String get ruleFormHoursH24;

  /// No description provided for @ruleFormHoursH168.
  ///
  /// In en, this message translates to:
  /// **'Last 7 days'**
  String get ruleFormHoursH168;

  /// No description provided for @ruleFormInHoursH1.
  ///
  /// In en, this message translates to:
  /// **'In the last hour'**
  String get ruleFormInHoursH1;

  /// No description provided for @ruleFormInHoursH24.
  ///
  /// In en, this message translates to:
  /// **'In the last 24 hours'**
  String get ruleFormInHoursH24;

  /// No description provided for @ruleFormInHoursH168.
  ///
  /// In en, this message translates to:
  /// **'In the last 7 days'**
  String get ruleFormInHoursH168;

  /// No description provided for @ruleFormStep1.
  ///
  /// In en, this message translates to:
  /// **'What should be noticed'**
  String get ruleFormStep1;

  /// No description provided for @ruleFormStep2.
  ///
  /// In en, this message translates to:
  /// **'What the finding says'**
  String get ruleFormStep2;

  /// No description provided for @ruleFormStep3.
  ///
  /// In en, this message translates to:
  /// **'Try it'**
  String get ruleFormStep3;

  /// No description provided for @ruleFormSource.
  ///
  /// In en, this message translates to:
  /// **'Where to look'**
  String get ruleFormSource;

  /// No description provided for @ruleFormSourcesSsh.
  ///
  /// In en, this message translates to:
  /// **'SSH logins'**
  String get ruleFormSourcesSsh;

  /// No description provided for @ruleFormSourcesSudo.
  ///
  /// In en, this message translates to:
  /// **'Commands with sudo'**
  String get ruleFormSourcesSudo;

  /// No description provided for @ruleFormSourcesProgram.
  ///
  /// In en, this message translates to:
  /// **'The log of one program'**
  String get ruleFormSourcesProgram;

  /// No description provided for @ruleFormSourcesAnyProgram.
  ///
  /// In en, this message translates to:
  /// **'The system log, any program'**
  String get ruleFormSourcesAnyProgram;

  /// No description provided for @ruleFormSourcesProcessCreation.
  ///
  /// In en, this message translates to:
  /// **'Started programs (sensor)'**
  String get ruleFormSourcesProcessCreation;

  /// No description provided for @ruleFormSourcesNetworkConnection.
  ///
  /// In en, this message translates to:
  /// **'Connections of programs (sensor)'**
  String get ruleFormSourcesNetworkConnection;

  /// No description provided for @ruleFormSourcesFileEvent.
  ///
  /// In en, this message translates to:
  /// **'Changed files (sensor)'**
  String get ruleFormSourcesFileEvent;

  /// No description provided for @ruleFormSourcesDatabaseActivity.
  ///
  /// In en, this message translates to:
  /// **'A watched database'**
  String get ruleFormSourcesDatabaseActivity;

  /// No description provided for @ruleFormProgramName.
  ///
  /// In en, this message translates to:
  /// **'Name of the program'**
  String get ruleFormProgramName;

  /// No description provided for @ruleFormProgramHint.
  ///
  /// In en, this message translates to:
  /// **'As it stands in the log, such as nginx or backup.'**
  String get ruleFormProgramHint;

  /// No description provided for @ruleFormGroupsAll.
  ///
  /// In en, this message translates to:
  /// **'All of these'**
  String get ruleFormGroupsAll;

  /// No description provided for @ruleFormGroupsAny.
  ///
  /// In en, this message translates to:
  /// **'At least one of these'**
  String get ruleFormGroupsAny;

  /// No description provided for @ruleFormGroupsExcept.
  ///
  /// In en, this message translates to:
  /// **'Except when'**
  String get ruleFormGroupsExcept;

  /// No description provided for @ruleFormAddAll.
  ///
  /// In en, this message translates to:
  /// **'Condition'**
  String get ruleFormAddAll;

  /// No description provided for @ruleFormAddAny.
  ///
  /// In en, this message translates to:
  /// **'Or this'**
  String get ruleFormAddAny;

  /// No description provided for @ruleFormAddExcept.
  ///
  /// In en, this message translates to:
  /// **'Exception'**
  String get ruleFormAddExcept;

  /// No description provided for @ruleFormAddGroupAny.
  ///
  /// In en, this message translates to:
  /// **'Add \"at least one of these\"'**
  String get ruleFormAddGroupAny;

  /// No description provided for @ruleFormAddGroupExcept.
  ///
  /// In en, this message translates to:
  /// **'Add an exception'**
  String get ruleFormAddGroupExcept;

  /// No description provided for @ruleFormAddAnd.
  ///
  /// In en, this message translates to:
  /// **'and also'**
  String get ruleFormAddAnd;

  /// No description provided for @ruleFormAddValue.
  ///
  /// In en, this message translates to:
  /// **'or another value'**
  String get ruleFormAddValue;

  /// No description provided for @ruleFormField.
  ///
  /// In en, this message translates to:
  /// **'What to compare'**
  String get ruleFormField;

  /// No description provided for @ruleFormComparison.
  ///
  /// In en, this message translates to:
  /// **'How'**
  String get ruleFormComparison;

  /// No description provided for @ruleFormValue.
  ///
  /// In en, this message translates to:
  /// **'Value'**
  String get ruleFormValue;

  /// No description provided for @ruleFormRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get ruleFormRemove;

  /// No description provided for @ruleFormNot.
  ///
  /// In en, this message translates to:
  /// **'not'**
  String get ruleFormNot;

  /// No description provided for @ruleFormOr.
  ///
  /// In en, this message translates to:
  /// **'or'**
  String get ruleFormOr;

  /// No description provided for @ruleFormIs.
  ///
  /// In en, this message translates to:
  /// **'Is'**
  String get ruleFormIs;

  /// No description provided for @ruleFormIsNot.
  ///
  /// In en, this message translates to:
  /// **'Is not'**
  String get ruleFormIsNot;

  /// No description provided for @ruleFormComparisonsEquals.
  ///
  /// In en, this message translates to:
  /// **'is exactly'**
  String get ruleFormComparisonsEquals;

  /// No description provided for @ruleFormComparisonsContains.
  ///
  /// In en, this message translates to:
  /// **'contains'**
  String get ruleFormComparisonsContains;

  /// No description provided for @ruleFormComparisonsStartsWith.
  ///
  /// In en, this message translates to:
  /// **'starts with'**
  String get ruleFormComparisonsStartsWith;

  /// No description provided for @ruleFormComparisonsEndsWith.
  ///
  /// In en, this message translates to:
  /// **'ends with'**
  String get ruleFormComparisonsEndsWith;

  /// No description provided for @ruleFormComparisonsRegex.
  ///
  /// In en, this message translates to:
  /// **'matches the pattern'**
  String get ruleFormComparisonsRegex;

  /// No description provided for @ruleFormComparisonsRegexIgnoreCase.
  ///
  /// In en, this message translates to:
  /// **'matches the pattern (any case)'**
  String get ruleFormComparisonsRegexIgnoreCase;

  /// No description provided for @ruleFormFieldsLogMessage.
  ///
  /// In en, this message translates to:
  /// **'The line'**
  String get ruleFormFieldsLogMessage;

  /// No description provided for @ruleFormFieldsLogProgram.
  ///
  /// In en, this message translates to:
  /// **'Program'**
  String get ruleFormFieldsLogProgram;

  /// No description provided for @ruleFormFieldsLogHostName.
  ///
  /// In en, this message translates to:
  /// **'Host'**
  String get ruleFormFieldsLogHostName;

  /// No description provided for @ruleFormFieldsLogUnit.
  ///
  /// In en, this message translates to:
  /// **'systemd unit'**
  String get ruleFormFieldsLogUnit;

  /// No description provided for @ruleFormFieldsLogCommand.
  ///
  /// In en, this message translates to:
  /// **'Process'**
  String get ruleFormFieldsLogCommand;

  /// No description provided for @ruleFormFieldsLogFilePath.
  ///
  /// In en, this message translates to:
  /// **'Log file'**
  String get ruleFormFieldsLogFilePath;

  /// No description provided for @ruleFormFieldsLogSyslogHost.
  ///
  /// In en, this message translates to:
  /// **'Host in the line'**
  String get ruleFormFieldsLogSyslogHost;

  /// No description provided for @ruleFormFieldsLogSource.
  ///
  /// In en, this message translates to:
  /// **'journald or file'**
  String get ruleFormFieldsLogSource;

  /// No description provided for @ruleFormFieldsLogPid.
  ///
  /// In en, this message translates to:
  /// **'Process id'**
  String get ruleFormFieldsLogPid;

  /// No description provided for @ruleFormFieldsLogSrcIp.
  ///
  /// In en, this message translates to:
  /// **'address'**
  String get ruleFormFieldsLogSrcIp;

  /// No description provided for @ruleFormFieldsLogDstIp.
  ///
  /// In en, this message translates to:
  /// **'second address'**
  String get ruleFormFieldsLogDstIp;

  /// No description provided for @ruleFormFieldsLogSrcNet.
  ///
  /// In en, this message translates to:
  /// **'address or /64 network'**
  String get ruleFormFieldsLogSrcNet;

  /// No description provided for @ruleFormFieldsLogSrcListed.
  ///
  /// In en, this message translates to:
  /// **'public list of the address'**
  String get ruleFormFieldsLogSrcListed;

  /// No description provided for @ruleFormFieldsLogUser.
  ///
  /// In en, this message translates to:
  /// **'user'**
  String get ruleFormFieldsLogUser;

  /// No description provided for @ruleFormFieldsLogPath.
  ///
  /// In en, this message translates to:
  /// **'path'**
  String get ruleFormFieldsLogPath;

  /// No description provided for @ruleFormFieldsLogNumber.
  ///
  /// In en, this message translates to:
  /// **'number'**
  String get ruleFormFieldsLogNumber;

  /// No description provided for @ruleFormFieldsImage.
  ///
  /// In en, this message translates to:
  /// **'Program'**
  String get ruleFormFieldsImage;

  /// No description provided for @ruleFormFieldsCommandLine.
  ///
  /// In en, this message translates to:
  /// **'Command line'**
  String get ruleFormFieldsCommandLine;

  /// No description provided for @ruleFormFieldsParentImage.
  ///
  /// In en, this message translates to:
  /// **'Started by program'**
  String get ruleFormFieldsParentImage;

  /// No description provided for @ruleFormFieldsUser.
  ///
  /// In en, this message translates to:
  /// **'User'**
  String get ruleFormFieldsUser;

  /// No description provided for @ruleFormFieldsLogonUser.
  ///
  /// In en, this message translates to:
  /// **'Logged in as'**
  String get ruleFormFieldsLogonUser;

  /// No description provided for @ruleFormFieldsStartedBy.
  ///
  /// In en, this message translates to:
  /// **'Started by'**
  String get ruleFormFieldsStartedBy;

  /// No description provided for @ruleFormFieldsCurrentDirectory.
  ///
  /// In en, this message translates to:
  /// **'Directory'**
  String get ruleFormFieldsCurrentDirectory;

  /// No description provided for @ruleFormFieldsTool.
  ///
  /// In en, this message translates to:
  /// **'Kind of program'**
  String get ruleFormFieldsTool;

  /// No description provided for @ruleFormFieldsRoot.
  ///
  /// In en, this message translates to:
  /// **'Runs as root'**
  String get ruleFormFieldsRoot;

  /// No description provided for @ruleFormFieldsContainer.
  ///
  /// In en, this message translates to:
  /// **'In a container'**
  String get ruleFormFieldsContainer;

  /// No description provided for @ruleFormFieldsDeleted.
  ///
  /// In en, this message translates to:
  /// **'Program file deleted'**
  String get ruleFormFieldsDeleted;

  /// No description provided for @ruleFormFieldsSocket.
  ///
  /// In en, this message translates to:
  /// **'Input and output are a connection'**
  String get ruleFormFieldsSocket;

  /// No description provided for @ruleFormFieldsNewProgram.
  ///
  /// In en, this message translates to:
  /// **'New for this person'**
  String get ruleFormFieldsNewProgram;

  /// No description provided for @ruleFormFieldsSetuid.
  ///
  /// In en, this message translates to:
  /// **'Setuid program'**
  String get ruleFormFieldsSetuid;

  /// No description provided for @ruleFormFieldsDestination.
  ///
  /// In en, this message translates to:
  /// **'Destination'**
  String get ruleFormFieldsDestination;

  /// No description provided for @ruleFormFieldsDestinationIp.
  ///
  /// In en, this message translates to:
  /// **'Address'**
  String get ruleFormFieldsDestinationIp;

  /// No description provided for @ruleFormFieldsDestinationPort.
  ///
  /// In en, this message translates to:
  /// **'Port'**
  String get ruleFormFieldsDestinationPort;

  /// No description provided for @ruleFormFieldsDestinationService.
  ///
  /// In en, this message translates to:
  /// **'Port and protocol'**
  String get ruleFormFieldsDestinationService;

  /// No description provided for @ruleFormFieldsProtocol.
  ///
  /// In en, this message translates to:
  /// **'Protocol'**
  String get ruleFormFieldsProtocol;

  /// No description provided for @ruleFormFieldsDestinationScope.
  ///
  /// In en, this message translates to:
  /// **'Where to'**
  String get ruleFormFieldsDestinationScope;

  /// No description provided for @ruleFormFieldsListed.
  ///
  /// In en, this message translates to:
  /// **'On a public list'**
  String get ruleFormFieldsListed;

  /// No description provided for @ruleFormFieldsAllowed.
  ///
  /// In en, this message translates to:
  /// **'On the allowlist'**
  String get ruleFormFieldsAllowed;

  /// No description provided for @ruleFormFieldsTargetFilename.
  ///
  /// In en, this message translates to:
  /// **'File'**
  String get ruleFormFieldsTargetFilename;

  /// No description provided for @ruleFormFieldsChange.
  ///
  /// In en, this message translates to:
  /// **'What happened'**
  String get ruleFormFieldsChange;

  /// No description provided for @ruleFormFieldsFileCategory.
  ///
  /// In en, this message translates to:
  /// **'Kind of file'**
  String get ruleFormFieldsFileCategory;

  /// No description provided for @ruleFormFieldsDetail.
  ///
  /// In en, this message translates to:
  /// **'Detail'**
  String get ruleFormFieldsDetail;

  /// No description provided for @ruleFormFieldsPackage.
  ///
  /// In en, this message translates to:
  /// **'Package'**
  String get ruleFormFieldsPackage;

  /// No description provided for @ruleFormFieldsOwner.
  ///
  /// In en, this message translates to:
  /// **'Owner'**
  String get ruleFormFieldsOwner;

  /// No description provided for @ruleFormFieldsMode.
  ///
  /// In en, this message translates to:
  /// **'Permissions'**
  String get ruleFormFieldsMode;

  /// No description provided for @ruleFormFieldsAccount.
  ///
  /// In en, this message translates to:
  /// **'Account'**
  String get ruleFormFieldsAccount;

  /// No description provided for @ruleFormFieldsOperation.
  ///
  /// In en, this message translates to:
  /// **'What was done'**
  String get ruleFormFieldsOperation;

  /// No description provided for @ruleFormFieldsCommand.
  ///
  /// In en, this message translates to:
  /// **'Command'**
  String get ruleFormFieldsCommand;

  /// No description provided for @ruleFormFieldsRole.
  ///
  /// In en, this message translates to:
  /// **'Database user'**
  String get ruleFormFieldsRole;

  /// No description provided for @ruleFormFieldsClient.
  ///
  /// In en, this message translates to:
  /// **'Client address'**
  String get ruleFormFieldsClient;

  /// No description provided for @ruleFormFieldsDatabase.
  ///
  /// In en, this message translates to:
  /// **'Database'**
  String get ruleFormFieldsDatabase;

  /// No description provided for @ruleFormFieldsTable.
  ///
  /// In en, this message translates to:
  /// **'Table'**
  String get ruleFormFieldsTable;

  /// No description provided for @ruleFormFieldsObject.
  ///
  /// In en, this message translates to:
  /// **'Object'**
  String get ruleFormFieldsObject;

  /// No description provided for @ruleFormFieldsEngine.
  ///
  /// In en, this message translates to:
  /// **'Database system'**
  String get ruleFormFieldsEngine;

  /// No description provided for @ruleFormFieldsWatch.
  ///
  /// In en, this message translates to:
  /// **'Watch'**
  String get ruleFormFieldsWatch;

  /// No description provided for @ruleFormFieldsSensitive.
  ///
  /// In en, this message translates to:
  /// **'Table is being watched'**
  String get ruleFormFieldsSensitive;

  /// No description provided for @ruleFormFieldsDecoy.
  ///
  /// In en, this message translates to:
  /// **'Decoy'**
  String get ruleFormFieldsDecoy;

  /// No description provided for @ruleFormValuesTrue.
  ///
  /// In en, this message translates to:
  /// **'yes'**
  String get ruleFormValuesTrue;

  /// No description provided for @ruleFormValuesFalse.
  ///
  /// In en, this message translates to:
  /// **'no'**
  String get ruleFormValuesFalse;

  /// No description provided for @ruleFormValuesShell.
  ///
  /// In en, this message translates to:
  /// **'a shell'**
  String get ruleFormValuesShell;

  /// No description provided for @ruleFormValuesInterpreter.
  ///
  /// In en, this message translates to:
  /// **'a script interpreter'**
  String get ruleFormValuesInterpreter;

  /// No description provided for @ruleFormValuesDownload.
  ///
  /// In en, this message translates to:
  /// **'a download tool'**
  String get ruleFormValuesDownload;

  /// No description provided for @ruleFormValuesPerson.
  ///
  /// In en, this message translates to:
  /// **'a person'**
  String get ruleFormValuesPerson;

  /// No description provided for @ruleFormValuesJob.
  ///
  /// In en, this message translates to:
  /// **'a scheduled job'**
  String get ruleFormValuesJob;

  /// No description provided for @ruleFormValuesPackage.
  ///
  /// In en, this message translates to:
  /// **'a package manager'**
  String get ruleFormValuesPackage;

  /// No description provided for @ruleFormValuesTcp.
  ///
  /// In en, this message translates to:
  /// **'TCP'**
  String get ruleFormValuesTcp;

  /// No description provided for @ruleFormValuesUdp.
  ///
  /// In en, this message translates to:
  /// **'UDP'**
  String get ruleFormValuesUdp;

  /// No description provided for @ruleFormValuesExternal.
  ///
  /// In en, this message translates to:
  /// **'the internet'**
  String get ruleFormValuesExternal;

  /// No description provided for @ruleFormValuesInternal.
  ///
  /// In en, this message translates to:
  /// **'the own network'**
  String get ruleFormValuesInternal;

  /// No description provided for @ruleFormValuesLoopback.
  ///
  /// In en, this message translates to:
  /// **'the host itself'**
  String get ruleFormValuesLoopback;

  /// No description provided for @ruleFormValuesC2.
  ///
  /// In en, this message translates to:
  /// **'malware control server'**
  String get ruleFormValuesC2;

  /// No description provided for @ruleFormValuesHijacked.
  ///
  /// In en, this message translates to:
  /// **'criminal network'**
  String get ruleFormValuesHijacked;

  /// No description provided for @ruleFormValuesTor.
  ///
  /// In en, this message translates to:
  /// **'Tor'**
  String get ruleFormValuesTor;

  /// No description provided for @ruleFormValuesAdded.
  ///
  /// In en, this message translates to:
  /// **'added'**
  String get ruleFormValuesAdded;

  /// No description provided for @ruleFormValuesModified.
  ///
  /// In en, this message translates to:
  /// **'changed'**
  String get ruleFormValuesModified;

  /// No description provided for @ruleFormValuesRemoved.
  ///
  /// In en, this message translates to:
  /// **'deleted'**
  String get ruleFormValuesRemoved;

  /// No description provided for @ruleFormValuesKeyAdded.
  ///
  /// In en, this message translates to:
  /// **'SSH key added'**
  String get ruleFormValuesKeyAdded;

  /// No description provided for @ruleFormValuesKeyChanged.
  ///
  /// In en, this message translates to:
  /// **'SSH key options changed'**
  String get ruleFormValuesKeyChanged;

  /// No description provided for @ruleFormValuesKeyRemoved.
  ///
  /// In en, this message translates to:
  /// **'SSH key removed'**
  String get ruleFormValuesKeyRemoved;

  /// No description provided for @ruleFormValuesAccountShell.
  ///
  /// In en, this message translates to:
  /// **'account got a shell'**
  String get ruleFormValuesAccountShell;

  /// No description provided for @ruleFormValuesAccountGroup.
  ///
  /// In en, this message translates to:
  /// **'account joined a privileged group'**
  String get ruleFormValuesAccountGroup;

  /// No description provided for @ruleFormValuesSshd.
  ///
  /// In en, this message translates to:
  /// **'SSH server settings'**
  String get ruleFormValuesSshd;

  /// No description provided for @ruleFormValuesPam.
  ///
  /// In en, this message translates to:
  /// **'sign-in settings (PAM)'**
  String get ruleFormValuesPam;

  /// No description provided for @ruleFormValuesSudoers.
  ///
  /// In en, this message translates to:
  /// **'sudo rights'**
  String get ruleFormValuesSudoers;

  /// No description provided for @ruleFormValuesCron.
  ///
  /// In en, this message translates to:
  /// **'scheduled jobs'**
  String get ruleFormValuesCron;

  /// No description provided for @ruleFormValuesSystemd.
  ///
  /// In en, this message translates to:
  /// **'services'**
  String get ruleFormValuesSystemd;

  /// No description provided for @ruleFormValuesPreload.
  ///
  /// In en, this message translates to:
  /// **'preloaded libraries'**
  String get ruleFormValuesPreload;

  /// No description provided for @ruleFormValuesAuthorizedKeys.
  ///
  /// In en, this message translates to:
  /// **'SSH keys'**
  String get ruleFormValuesAuthorizedKeys;

  /// No description provided for @ruleFormValuesSuid.
  ///
  /// In en, this message translates to:
  /// **'setuid programs'**
  String get ruleFormValuesSuid;

  /// No description provided for @ruleFormValuesAccounts.
  ///
  /// In en, this message translates to:
  /// **'accounts and groups'**
  String get ruleFormValuesAccounts;

  /// No description provided for @ruleFormValuesProfile.
  ///
  /// In en, this message translates to:
  /// **'shell start files'**
  String get ruleFormValuesProfile;

  /// No description provided for @ruleFormValuesWatched.
  ///
  /// In en, this message translates to:
  /// **'directories you added'**
  String get ruleFormValuesWatched;

  /// No description provided for @ruleFormValuesPrograms.
  ///
  /// In en, this message translates to:
  /// **'installed programs'**
  String get ruleFormValuesPrograms;

  /// No description provided for @ruleFormValuesWrite.
  ///
  /// In en, this message translates to:
  /// **'wrote'**
  String get ruleFormValuesWrite;

  /// No description provided for @ruleFormValuesRead.
  ///
  /// In en, this message translates to:
  /// **'read'**
  String get ruleFormValuesRead;

  /// No description provided for @ruleFormValuesSchema.
  ///
  /// In en, this message translates to:
  /// **'changed tables'**
  String get ruleFormValuesSchema;

  /// No description provided for @ruleFormValuesPrivilege.
  ///
  /// In en, this message translates to:
  /// **'changed rights'**
  String get ruleFormValuesPrivilege;

  /// No description provided for @ruleFormValuesConnect.
  ///
  /// In en, this message translates to:
  /// **'connected'**
  String get ruleFormValuesConnect;

  /// No description provided for @ruleFormValuesRefused.
  ///
  /// In en, this message translates to:
  /// **'was refused'**
  String get ruleFormValuesRefused;

  /// No description provided for @ruleFormValuesSettings.
  ///
  /// In en, this message translates to:
  /// **'changed audit settings'**
  String get ruleFormValuesSettings;

  /// No description provided for @ruleFormRepeatOn.
  ///
  /// In en, this message translates to:
  /// **'Only when it happens several times'**
  String get ruleFormRepeatOn;

  /// No description provided for @ruleFormRepeatAtLeast.
  ///
  /// In en, this message translates to:
  /// **'At least'**
  String get ruleFormRepeatAtLeast;

  /// No description provided for @ruleFormRepeatTimes.
  ///
  /// In en, this message translates to:
  /// **'times within'**
  String get ruleFormRepeatTimes;

  /// No description provided for @ruleFormRepeatMinutes.
  ///
  /// In en, this message translates to:
  /// **'minutes, each time with the same'**
  String get ruleFormRepeatMinutes;

  /// No description provided for @ruleFormRepeatSameEvents.
  ///
  /// In en, this message translates to:
  /// **'Count the same event'**
  String get ruleFormRepeatSameEvents;

  /// No description provided for @ruleFormRepeatOtherEvents.
  ///
  /// In en, this message translates to:
  /// **'Count other events that come before it'**
  String get ruleFormRepeatOtherEvents;

  /// No description provided for @ruleFormRepeatOtherHint.
  ///
  /// In en, this message translates to:
  /// **'Which events have to come first?'**
  String get ruleFormRepeatOtherHint;

  /// No description provided for @ruleFormRepeatNeedValue.
  ///
  /// In en, this message translates to:
  /// **'Take a value out of the line below first, such as the address. It says which events belong together.'**
  String get ruleFormRepeatNeedValue;

  /// No description provided for @ruleFormRepeatOtherValue.
  ///
  /// In en, this message translates to:
  /// **'The same value in those earlier lines'**
  String get ruleFormRepeatOtherValue;

  /// No description provided for @ruleFormRepeatOtherLine.
  ///
  /// In en, this message translates to:
  /// **'Paste one of the earlier lines and select the value in it.'**
  String get ruleFormRepeatOtherLine;

  /// No description provided for @ruleFormLearnOn.
  ///
  /// In en, this message translates to:
  /// **'Only what is new on a host'**
  String get ruleFormLearnOn;

  /// No description provided for @ruleFormLearnValue.
  ///
  /// In en, this message translates to:
  /// **'New means a new'**
  String get ruleFormLearnValue;

  /// No description provided for @ruleFormLearnDays.
  ///
  /// In en, this message translates to:
  /// **'Days to learn first'**
  String get ruleFormLearnDays;

  /// No description provided for @ruleFormLearnHint.
  ///
  /// In en, this message translates to:
  /// **'openlog first learns what is normal and says nothing about it. After that it reports what it has not seen before.'**
  String get ruleFormLearnHint;

  /// No description provided for @ruleFormNamePlaceholder.
  ///
  /// In en, this message translates to:
  /// **'What is it about?'**
  String get ruleFormNamePlaceholder;

  /// No description provided for @ruleFormFindingTitle.
  ///
  /// In en, this message translates to:
  /// **'Title of the finding'**
  String get ruleFormFindingTitle;

  /// No description provided for @ruleFormFindingTitleHint.
  ///
  /// In en, this message translates to:
  /// **'Empty: the name of the rule.'**
  String get ruleFormFindingTitleHint;

  /// No description provided for @ruleFormItem.
  ///
  /// In en, this message translates to:
  /// **'One finding for each'**
  String get ruleFormItem;

  /// No description provided for @ruleFormItemHint.
  ///
  /// In en, this message translates to:
  /// **'Events with the same value are one finding that counts them. Empty: one finding per host.'**
  String get ruleFormItemHint;

  /// No description provided for @ruleFormRemediation.
  ///
  /// In en, this message translates to:
  /// **'What to do then'**
  String get ruleFormRemediation;

  /// No description provided for @ruleFormRemediationPlaceholder.
  ///
  /// In en, this message translates to:
  /// **'For whoever gets the message at night.'**
  String get ruleFormRemediationPlaceholder;

  /// No description provided for @ruleFormInsert.
  ///
  /// In en, this message translates to:
  /// **'Insert:'**
  String get ruleFormInsert;

  /// No description provided for @ruleFormInsertField.
  ///
  /// In en, this message translates to:
  /// **'Insert {field}'**
  String ruleFormInsertField(String field);

  /// No description provided for @ruleFormExtractHint.
  ///
  /// In en, this message translates to:
  /// **'Select a part of the line that changes, such as a user name, and give it a name. Then it can stand in the title.'**
  String get ruleFormExtractHint;

  /// No description provided for @ruleFormExtractNoLine.
  ///
  /// In en, this message translates to:
  /// **'Here appears a line to take values from, as soon as one matches or you paste one under \"Try it\".'**
  String get ruleFormExtractNoLine;

  /// No description provided for @ruleFormExtractLine.
  ///
  /// In en, this message translates to:
  /// **'Line to take values from'**
  String get ruleFormExtractLine;

  /// No description provided for @ruleFormExtractOther.
  ///
  /// In en, this message translates to:
  /// **'Another line'**
  String get ruleFormExtractOther;

  /// No description provided for @ruleFormExtractFound.
  ///
  /// In en, this message translates to:
  /// **'Found in this line:'**
  String get ruleFormExtractFound;

  /// No description provided for @ruleFormExtractTaken.
  ///
  /// In en, this message translates to:
  /// **'In use:'**
  String get ruleFormExtractTaken;

  /// No description provided for @ruleFormExtractDrop.
  ///
  /// In en, this message translates to:
  /// **'Stop using {name}'**
  String ruleFormExtractDrop(String name);

  /// No description provided for @ruleFormExtractNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Name for \"{text}\"'**
  String ruleFormExtractNameLabel(String text);

  /// No description provided for @ruleFormExtractNamePlaceholder.
  ///
  /// In en, this message translates to:
  /// **'for example customer'**
  String get ruleFormExtractNamePlaceholder;

  /// No description provided for @ruleFormExtractAdd.
  ///
  /// In en, this message translates to:
  /// **'Use it'**
  String get ruleFormExtractAdd;

  /// No description provided for @ruleFormExtractPatterns.
  ///
  /// In en, this message translates to:
  /// **'Patterns behind it'**
  String get ruleFormExtractPatterns;

  /// No description provided for @ruleFormMore.
  ///
  /// In en, this message translates to:
  /// **'More details'**
  String get ruleFormMore;

  /// No description provided for @ruleFormId.
  ///
  /// In en, this message translates to:
  /// **'Id'**
  String get ruleFormId;

  /// No description provided for @ruleFormIdHint.
  ///
  /// In en, this message translates to:
  /// **'Made from the name. It cannot change later, because findings are kept by it.'**
  String get ruleFormIdHint;

  /// No description provided for @ruleFormReferences.
  ///
  /// In en, this message translates to:
  /// **'Links, one per line'**
  String get ruleFormReferences;

  /// No description provided for @ruleFormFalsePositives.
  ///
  /// In en, this message translates to:
  /// **'Known false alarms, one per line'**
  String get ruleFormFalsePositives;

  /// No description provided for @ruleFormTags.
  ///
  /// In en, this message translates to:
  /// **'Tags, one per line'**
  String get ruleFormTags;

  /// No description provided for @ruleFormTryAgain.
  ///
  /// In en, this message translates to:
  /// **'Try again'**
  String get ruleFormTryAgain;

  /// No description provided for @ruleFormTryRunning.
  ///
  /// In en, this message translates to:
  /// **'Trying...'**
  String get ruleFormTryRunning;

  /// No description provided for @ruleFormTryPeriod.
  ///
  /// In en, this message translates to:
  /// **'Try it with'**
  String get ruleFormTryPeriod;

  /// No description provided for @ruleFormTryFinding.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} finding} other{{count} findings}}'**
  String ruleFormTryFinding(int count);

  /// No description provided for @ruleFormTryLine.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} log line} other{{count} log lines}}'**
  String ruleFormTryLine(int count);

  /// No description provided for @ruleFormTryEvent.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} event} other{{count} events}}'**
  String ruleFormTryEvent(int count);

  /// No description provided for @ruleFormTryFine.
  ///
  /// In en, this message translates to:
  /// **'{period} this would have made {findings} from {lines}.'**
  String ruleFormTryFine(String findings, String lines, String period);

  /// No description provided for @ruleFormTryLearning.
  ///
  /// In en, this message translates to:
  /// **'{period} this would have learned {count} different values and reported nothing. Later, a new one becomes a finding like this.'**
  String ruleFormTryLearning(int count, String period);

  /// No description provided for @ruleFormTryNothing.
  ///
  /// In en, this message translates to:
  /// **'{period} nothing matched. That can be right; try it with a line of your own.'**
  String ruleFormTryNothing(String period);

  /// No description provided for @ruleFormTryNothingRepeat.
  ///
  /// In en, this message translates to:
  /// **'{period} {lines} matched, but never often enough.'**
  String ruleFormTryNothingRepeat(String lines, String period);

  /// No description provided for @ruleFormTryTooMany.
  ///
  /// In en, this message translates to:
  /// **'This would make about {findings} a day. That is too many: make it more precise.'**
  String ruleFormTryTooMany(String findings);

  /// No description provided for @ruleFormTryNoEvents.
  ///
  /// In en, this message translates to:
  /// **'There is nothing to try it with.'**
  String get ruleFormTryNoEvents;

  /// No description provided for @ruleFormTryBroken.
  ///
  /// In en, this message translates to:
  /// **'Not ready yet. Still missing:'**
  String get ruleFormTryBroken;

  /// No description provided for @ruleFormTryPartial.
  ///
  /// In en, this message translates to:
  /// **'There is too much to read in one go. This is only {from} to {to}.'**
  String ruleFormTryPartial(String from, String to);

  /// No description provided for @ruleFormTryNotesLearning.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{The first day is for learning. During it the rule is silent.} other{The first {count} days are for learning. During them the rule is silent.}}'**
  String ruleFormTryNotesLearning(int count);

  /// No description provided for @ruleFormTryNotesScans.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} event was left out because openlog\'s own scanner caused it.} other{{count} events were left out because openlog\'s own scanner caused them.}}'**
  String ruleFormTryNotesScans(int count);

  /// No description provided for @ruleFormTryNotesRepeatExcept.
  ///
  /// In en, this message translates to:
  /// **'The exceptions do not apply to the earlier events that are counted.'**
  String get ruleFormTryNotesRepeatExcept;

  /// No description provided for @ruleFormTryNotesNoSystemLog.
  ///
  /// In en, this message translates to:
  /// **'No host sends its system log. Switch on log collection in the infra agent first.'**
  String get ruleFormTryNotesNoSystemLog;

  /// No description provided for @ruleFormTryNotesNoSensor.
  ///
  /// In en, this message translates to:
  /// **'No security sensor reported in this period.'**
  String get ruleFormTryNotesNoSensor;

  /// No description provided for @ruleFormTryNotesNoWatch.
  ///
  /// In en, this message translates to:
  /// **'No database is watched yet. Set one up under custom checks.'**
  String get ruleFormTryNotesNoWatch;

  /// No description provided for @ruleFormTryNotesFilesUnknown.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} report is not counted, because it is not known what the files were like before.} other{{count} reports are not counted, because it is not known what the files were like before.}}'**
  String ruleFormTryNotesFilesUnknown(int count);

  /// No description provided for @ruleFormTryNotesNewProgram.
  ///
  /// In en, this message translates to:
  /// **'Whether a program is new for a person is known only when the rule runs, so it cannot be shown here.'**
  String get ruleFormTryNotesNewProgram;

  /// No description provided for @ruleFormTryNotesAllowedUnknown.
  ///
  /// In en, this message translates to:
  /// **'Whether a connection is on the allowlist is not known yet, so it cannot be shown here.'**
  String get ruleFormTryNotesAllowedUnknown;

  /// No description provided for @ruleFormTryChart.
  ///
  /// In en, this message translates to:
  /// **'When it would have been reported'**
  String get ruleFormTryChart;

  /// No description provided for @ruleFormTryFindingCard.
  ///
  /// In en, this message translates to:
  /// **'The finding'**
  String get ruleFormTryFindingCard;

  /// No description provided for @ruleFormTryMessage.
  ///
  /// In en, this message translates to:
  /// **'The message'**
  String get ruleFormTryMessage;

  /// No description provided for @ruleFormTryTimes.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{{count} time} other{{count} times}}'**
  String ruleFormTryTimes(int count);

  /// No description provided for @ruleFormTryMore.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{and {count} more finding} other{and {count} more findings}}'**
  String ruleFormTryMore(int count);

  /// No description provided for @ruleFormTryMatches.
  ///
  /// In en, this message translates to:
  /// **'Lines that match'**
  String get ruleFormTryMatches;

  /// No description provided for @ruleFormTryMissed.
  ///
  /// In en, this message translates to:
  /// **'Lines that were looked at and do not match'**
  String get ruleFormTryMissed;

  /// No description provided for @ruleFormTryShowAll.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{Show {count} more} other{Show {count} more}}'**
  String ruleFormTryShowAll(int count);

  /// No description provided for @ruleFormTryShouldMatch.
  ///
  /// In en, this message translates to:
  /// **'Should match'**
  String get ruleFormTryShouldMatch;

  /// No description provided for @ruleFormTryShouldNot.
  ///
  /// In en, this message translates to:
  /// **'Should not match'**
  String get ruleFormTryShouldNot;

  /// No description provided for @ruleFormTryOwn.
  ///
  /// In en, this message translates to:
  /// **'Try a line of your own'**
  String get ruleFormTryOwn;

  /// No description provided for @ruleFormTryOwnHint.
  ///
  /// In en, this message translates to:
  /// **'Paste a line from a log. Nothing of it is stored.'**
  String get ruleFormTryOwnHint;

  /// No description provided for @ruleFormTryYes.
  ///
  /// In en, this message translates to:
  /// **'This line matches.'**
  String get ruleFormTryYes;

  /// No description provided for @ruleFormTryYesCounts.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, one{This line counts. It becomes a finding when {count} other came before.} other{This line counts. It becomes a finding when {count} others came before.}}'**
  String ruleFormTryYesCounts(int count);

  /// No description provided for @ruleFormTryNo.
  ///
  /// In en, this message translates to:
  /// **'This line does not match:'**
  String get ruleFormTryNo;

  /// No description provided for @ruleFormTrySamples.
  ///
  /// In en, this message translates to:
  /// **'Saved with the rule'**
  String get ruleFormTrySamples;

  /// No description provided for @ruleFormTrySamplesHint.
  ///
  /// In en, this message translates to:
  /// **'Examples that keep the rule honest: it cannot be saved when one comes out wrong. If you choose none, openlog takes two from the lines above.'**
  String get ruleFormTrySamplesHint;

  /// No description provided for @ruleFormTrySampleMatch.
  ///
  /// In en, this message translates to:
  /// **'should match'**
  String get ruleFormTrySampleMatch;

  /// No description provided for @ruleFormTrySampleClean.
  ///
  /// In en, this message translates to:
  /// **'should not match'**
  String get ruleFormTrySampleClean;

  /// No description provided for @ruleFormTrySampleOk.
  ///
  /// In en, this message translates to:
  /// **'right'**
  String get ruleFormTrySampleOk;

  /// No description provided for @ruleFormTrySampleWrong.
  ///
  /// In en, this message translates to:
  /// **'comes out wrong'**
  String get ruleFormTrySampleWrong;

  /// No description provided for @ruleFormReasonsProgram.
  ///
  /// In en, this message translates to:
  /// **'It is from the program {got}, and the rule looks at {want}.'**
  String ruleFormReasonsProgram(String got, String want);

  /// No description provided for @ruleFormReasonsProgramNone.
  ///
  /// In en, this message translates to:
  /// **'No program name was found in it; the rule looks at {want}.'**
  String ruleFormReasonsProgramNone(String want);

  /// No description provided for @ruleFormReasonsExtract.
  ///
  /// In en, this message translates to:
  /// **'The values (such as the address) were not found in it.'**
  String get ruleFormReasonsExtract;

  /// No description provided for @ruleFormReasonsCondition.
  ///
  /// In en, this message translates to:
  /// **'{field} {comparison} {values}: not true here.'**
  String ruleFormReasonsCondition(
    String comparison,
    String field,
    String values,
  );

  /// No description provided for @ruleFormReasonsExcept.
  ///
  /// In en, this message translates to:
  /// **'An exception applies: {field} {comparison} {values}.'**
  String ruleFormReasonsExcept(String comparison, String field, String values);

  /// No description provided for @ruleFormReasonsProtocol.
  ///
  /// In en, this message translates to:
  /// **'It is about UDP. Add a condition for the protocol if you want that.'**
  String get ruleFormReasonsProtocol;

  /// No description provided for @ruleFormReasonsKnown.
  ///
  /// In en, this message translates to:
  /// **'The value {got} is known already.'**
  String ruleFormReasonsKnown(String got);

  /// No description provided for @ruleFormProblemsTitle.
  ///
  /// In en, this message translates to:
  /// **'A name for the rule'**
  String get ruleFormProblemsTitle;

  /// No description provided for @ruleFormProblemsConditions.
  ///
  /// In en, this message translates to:
  /// **'At least one condition'**
  String get ruleFormProblemsConditions;

  /// No description provided for @ruleFormProblemsValue.
  ///
  /// In en, this message translates to:
  /// **'A value for a condition'**
  String get ruleFormProblemsValue;

  /// No description provided for @ruleFormProblemsFieldUnknown.
  ///
  /// In en, this message translates to:
  /// **'A condition compares something these events do not have'**
  String get ruleFormProblemsFieldUnknown;

  /// No description provided for @ruleFormProblemsNeedsText.
  ///
  /// In en, this message translates to:
  /// **'A condition on the text of the line, with at least 4 letters. Otherwise every log line would have to be read'**
  String get ruleFormProblemsNeedsText;

  /// No description provided for @ruleFormProblemsPattern.
  ///
  /// In en, this message translates to:
  /// **'A pattern that is written correctly'**
  String get ruleFormProblemsPattern;

  /// No description provided for @ruleFormProblemsWildcard.
  ///
  /// In en, this message translates to:
  /// **'No * or ? in a value. Use \"contains\", \"starts with\" or \"ends with\"'**
  String get ruleFormProblemsWildcard;

  /// No description provided for @ruleFormProblemsPlaceholderUnknown.
  ///
  /// In en, this message translates to:
  /// **'The title, \"one finding for each\" or \"new\" uses a value that is not taken from the line'**
  String get ruleFormProblemsPlaceholderUnknown;

  /// No description provided for @ruleFormProblemsPlaceholderChanges.
  ///
  /// In en, this message translates to:
  /// **'A value in the title or in \"one finding for each\" is different in every event'**
  String get ruleFormProblemsPlaceholderChanges;

  /// No description provided for @ruleFormProblemsLearnValue.
  ///
  /// In en, this message translates to:
  /// **'What has to be new'**
  String get ruleFormProblemsLearnValue;

  /// No description provided for @ruleFormProblemsLearnDays.
  ///
  /// In en, this message translates to:
  /// **'1 to 30 days of learning'**
  String get ruleFormProblemsLearnDays;

  /// No description provided for @ruleFormProblemsRepeatSame.
  ///
  /// In en, this message translates to:
  /// **'Which value has to be the same in the repeated events'**
  String get ruleFormProblemsRepeatSame;

  /// No description provided for @ruleFormProblemsRepeatField.
  ///
  /// In en, this message translates to:
  /// **'The same value taken from the earlier lines too'**
  String get ruleFormProblemsRepeatField;

  /// No description provided for @ruleFormProblemsRepeatCount.
  ///
  /// In en, this message translates to:
  /// **'Between 2 and 100 times'**
  String get ruleFormProblemsRepeatCount;

  /// No description provided for @ruleFormProblemsRepeatWithin.
  ///
  /// In en, this message translates to:
  /// **'At most 60 minutes'**
  String get ruleFormProblemsRepeatWithin;

  /// No description provided for @ruleFormProblemsRepeatConditions.
  ///
  /// In en, this message translates to:
  /// **'Simpler conditions for the events that are counted'**
  String get ruleFormProblemsRepeatConditions;

  /// No description provided for @ruleFormProblemsMarkUnclear.
  ///
  /// In en, this message translates to:
  /// **'A whole value selected in the line, not half of one'**
  String get ruleFormProblemsMarkUnclear;

  /// No description provided for @ruleFormProblemsMarkName.
  ///
  /// In en, this message translates to:
  /// **'Another name for a value: only letters, and not one openlog uses itself'**
  String get ruleFormProblemsMarkName;

  /// No description provided for @ruleFormProblemsMarkRange.
  ///
  /// In en, this message translates to:
  /// **'A value selected in the line'**
  String get ruleFormProblemsMarkRange;

  /// No description provided for @ruleFormProblemsMarkTwice.
  ///
  /// In en, this message translates to:
  /// **'Different names for the values of a line'**
  String get ruleFormProblemsMarkTwice;

  /// No description provided for @ruleFormProblemsMarkOverlap.
  ///
  /// In en, this message translates to:
  /// **'Selected values that do not overlap'**
  String get ruleFormProblemsMarkOverlap;

  /// No description provided for @ruleFormProblemsTests.
  ///
  /// In en, this message translates to:
  /// **'An example comes out wrong; see \"Saved with the rule\"'**
  String get ruleFormProblemsTests;

  /// No description provided for @ruleFormProblemsId.
  ///
  /// In en, this message translates to:
  /// **'An id of small letters, digits, dots and dashes'**
  String get ruleFormProblemsId;

  /// No description provided for @ruleFormProblemsIdReserved.
  ///
  /// In en, this message translates to:
  /// **'An id that does not start with openlog.'**
  String get ruleFormProblemsIdReserved;

  /// No description provided for @ruleFormProblemsYaml.
  ///
  /// In en, this message translates to:
  /// **'Correct YAML: {message}'**
  String ruleFormProblemsYaml(String message);

  /// No description provided for @ruleFormProblemsTooManyValues.
  ///
  /// In en, this message translates to:
  /// **'At most 200 values'**
  String get ruleFormProblemsTooManyValues;

  /// No description provided for @ruleFormYamlShow.
  ///
  /// In en, this message translates to:
  /// **'Advanced: YAML'**
  String get ruleFormYamlShow;

  /// No description provided for @ruleFormYamlHide.
  ///
  /// In en, this message translates to:
  /// **'Back to the form'**
  String get ruleFormYamlHide;

  /// No description provided for @ruleFormYamlLabel.
  ///
  /// In en, this message translates to:
  /// **'The rule as YAML'**
  String get ruleFormYamlLabel;

  /// No description provided for @ruleFormYamlHint.
  ///
  /// In en, this message translates to:
  /// **'Sigma format, with a block of openlog\'s own. Changes here show up in the form and the other way round.'**
  String get ruleFormYamlHint;

  /// No description provided for @ruleFormYamlComments.
  ///
  /// In en, this message translates to:
  /// **'Comments are kept as long as you change the rule here. A change in the form writes the YAML anew, without them.'**
  String get ruleFormYamlComments;

  /// No description provided for @ruleFormYamlReasonsBroken.
  ///
  /// In en, this message translates to:
  /// **'The form cannot open this rule because it has a mistake. Correct it here.'**
  String get ruleFormYamlReasonsBroken;

  /// No description provided for @ruleFormYamlReasonsNested.
  ///
  /// In en, this message translates to:
  /// **'The form cannot show this rule: it has conditions inside conditions. You can change it here, and nothing of it is lost.'**
  String get ruleFormYamlReasonsNested;

  /// No description provided for @ruleFormYamlReasonsExpected.
  ///
  /// In en, this message translates to:
  /// **'The form cannot show a rule with expected entries. You can change it here.'**
  String get ruleFormYamlReasonsExpected;

  /// No description provided for @ruleFormYamlReasonsBuiltinSource.
  ///
  /// In en, this message translates to:
  /// **'Only built-in rules can read this source.'**
  String get ruleFormYamlReasonsBuiltinSource;

  /// No description provided for @ruleFormYamlReasonsOther.
  ///
  /// In en, this message translates to:
  /// **'The form cannot show everything in this rule. You can change it here, and nothing of it is lost.'**
  String get ruleFormYamlReasonsOther;

  /// No description provided for @ruleFormSaveCreate.
  ///
  /// In en, this message translates to:
  /// **'Create rule'**
  String get ruleFormSaveCreate;

  /// No description provided for @ruleFormSaveUpdate.
  ///
  /// In en, this message translates to:
  /// **'Save rule'**
  String get ruleFormSaveUpdate;

  /// No description provided for @ruleFormSaveAnyway.
  ///
  /// In en, this message translates to:
  /// **'It matched nothing. Save it anyway'**
  String get ruleFormSaveAnyway;

  /// No description provided for @ruleFormSaveWait.
  ///
  /// In en, this message translates to:
  /// **'Waiting for the preview of what you just changed.'**
  String get ruleFormSaveWait;

  /// No description provided for @ruleFormSaveNotReady.
  ///
  /// In en, this message translates to:
  /// **'It can be saved as soon as nothing is missing.'**
  String get ruleFormSaveNotReady;

  /// No description provided for @ruleFormSaveReady.
  ///
  /// In en, this message translates to:
  /// **'Ready to save.'**
  String get ruleFormSaveReady;

  /// No description provided for @ruleFormSaveUnchanged.
  ///
  /// In en, this message translates to:
  /// **'Nothing has changed.'**
  String get ruleFormSaveUnchanged;

  /// No description provided for @ruleFormLeave.
  ///
  /// In en, this message translates to:
  /// **'Discard the changes'**
  String get ruleFormLeave;

  /// No description provided for @ruleFormDeleteQuestion.
  ///
  /// In en, this message translates to:
  /// **'Delete the rule {rule}? Its findings stay.'**
  String ruleFormDeleteQuestion(String rule);

  /// No description provided for @ruleFormNew.
  ///
  /// In en, this message translates to:
  /// **'New rule'**
  String get ruleFormNew;

  /// No description provided for @ruleFormEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get ruleFormEdit;

  /// No description provided for @ruleFormDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get ruleFormDelete;

  /// No description provided for @ruleFormToggle.
  ///
  /// In en, this message translates to:
  /// **'Rule on: {rule}'**
  String ruleFormToggle(String rule);

  /// No description provided for @ruleFormOlder.
  ///
  /// In en, this message translates to:
  /// **'This server cannot write rules with a form yet. Update it, or use the web console.'**
  String get ruleFormOlder;

  /// No description provided for @ruleFormLeaveQuestion.
  ///
  /// In en, this message translates to:
  /// **'The rule is not saved.'**
  String get ruleFormLeaveQuestion;

  /// No description provided for @ruleFormStay.
  ///
  /// In en, this message translates to:
  /// **'Keep writing'**
  String get ruleFormStay;
}

class _LDelegate extends LocalizationsDelegate<L> {
  const _LDelegate();

  @override
  Future<L> load(Locale locale) {
    return SynchronousFuture<L>(lookupL(locale));
  }

  @override
  bool isSupported(Locale locale) =>
      <String>['en', 'tr'].contains(locale.languageCode);

  @override
  bool shouldReload(_LDelegate old) => false;
}

L lookupL(Locale locale) {
  // Lookup logic when only language code is specified.
  switch (locale.languageCode) {
    case 'en':
      return LEn();
    case 'tr':
      return LTr();
  }

  throw FlutterError(
    'L.delegate failed to load unsupported locale "$locale". This is likely '
    'an issue with the localizations generation tool. Please file an issue '
    'on GitHub with a reproducible sample app and the gen-l10n configuration '
    'that was used.',
  );
}
