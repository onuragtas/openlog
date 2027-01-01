// The words of the coverage page, of changes that weaken the protection and of
// an import (docs/contracts/security-operations.md, D-185). A newer server may
// send more than these: then its own word is shown.
import '../../l10n/app_localizations.dart';
import 'severity.dart';

/// What an area is called.
String coverageAreaName(L l, String id) => switch (id) {
  'channels' => l.coverageAreasChannelsName,
  'sensors' => l.coverageAreasSensorsName,
  'system_log' => l.coverageAreasSystemLogName,
  'processes' => l.coverageAreasProcessesName,
  'connections' => l.coverageAreasConnectionsName,
  'ports' => l.coverageAreasPortsName,
  'setup' => l.coverageAreasSetupName,
  'backups' => l.coverageAreasBackupsName,
  'decoy_files' => l.coverageAreasDecoyFilesName,
  'decoy_ssh' => l.coverageAreasDecoySshName,
  'vulnerabilities' => l.coverageAreasVulnerabilitiesName,
  'databases' => l.coverageAreasDatabasesName,
  'custom_checks' => l.coverageAreasCustomChecksName,
  'scan_network' => l.coverageAreasScanNetworkName,
  'scan_web' => l.coverageAreasScanWebName,
  'scan_github' => l.coverageAreasScanGithubName,
  'scan_image' => l.coverageAreasScanImageName,
  'code_scans' => l.coverageAreasCodeScansName,
  'outside' => l.coverageAreasOutsideName,
  'inbound' => l.coverageAreasInboundName,
  'dmarc' => l.coverageAreasDmarcName,
  'program_origin' => l.coverageAreasProgramOriginName,
  'machines' => l.coverageAreasMachinesName,
  'review' => l.coverageAreasReviewName,
  'blocking' => l.coverageAreasBlockingName,
  'host_identity' => l.coverageAreasHostIdentityName,
  _ => id,
};

/// What it sees.
String coverageAreaAbout(L l, String id) => switch (id) {
  'channels' => l.coverageAreasChannelsAbout,
  'sensors' => l.coverageAreasSensorsAbout,
  'system_log' => l.coverageAreasSystemLogAbout,
  'processes' => l.coverageAreasProcessesAbout,
  'connections' => l.coverageAreasConnectionsAbout,
  'ports' => l.coverageAreasPortsAbout,
  'setup' => l.coverageAreasSetupAbout,
  'backups' => l.coverageAreasBackupsAbout,
  'decoy_files' => l.coverageAreasDecoyFilesAbout,
  'decoy_ssh' => l.coverageAreasDecoySshAbout,
  'vulnerabilities' => l.coverageAreasVulnerabilitiesAbout,
  'databases' => l.coverageAreasDatabasesAbout,
  'custom_checks' => l.coverageAreasCustomChecksAbout,
  'scan_network' => l.coverageAreasScanNetworkAbout,
  'scan_web' => l.coverageAreasScanWebAbout,
  'scan_github' => l.coverageAreasScanGithubAbout,
  'scan_image' => l.coverageAreasScanImageAbout,
  'code_scans' => l.coverageAreasCodeScansAbout,
  'outside' => l.coverageAreasOutsideAbout,
  'inbound' => l.coverageAreasInboundAbout,
  'dmarc' => l.coverageAreasDmarcAbout,
  'program_origin' => l.coverageAreasProgramOriginAbout,
  'machines' => l.coverageAreasMachinesAbout,
  'review' => l.coverageAreasReviewAbout,
  'blocking' => l.coverageAreasBlockingAbout,
  'host_identity' => l.coverageAreasHostIdentityAbout,
  _ => '',
};

/// Why it is not fully on.
String coverageReason(L l, String id) => switch (id) {
  'no_channel' => l.coverageReasonsNoChannel,
  'no_hosts' => l.coverageReasonsNoHosts,
  'some_hosts' => l.coverageReasonsSomeHosts,
  'not_installed' => l.coverageReasonsNotInstalled,
  'not_set' => l.coverageReasonsNotSet,
  'switched_off' => l.coverageReasonsSwitchedOff,
  'no_data' => l.coverageReasonsNoData,
  'no_scanner' => l.coverageReasonsNoScanner,
  'no_target' => l.coverageReasonsNoTarget,
  'observe' => l.coverageReasonsObserve,
  _ => id,
};

/// Why a rule finds nothing at the moment.
String coverageRuleReason(L l, String id) => switch (id) {
  'disabled' => l.coverageRuleReasonsDisabled,
  'no_data' => l.coverageRuleReasonsNoData,
  'failing' => l.coverageRuleReasonsFailing,
  'outdated' => l.coverageRuleReasonsOutdated,
  _ => id,
};

/// How the sensor of a host is.
String coverageSensorState(L l, String id) => switch (id) {
  'ok' => l.coverageSensorStatesOk,
  'silent' => l.coverageSensorStatesSilent,
  'degraded' => l.coverageSensorStatesDegraded,
  'none' => l.coverageSensorStatesNone,
  _ => id,
};

/// What was weakened.
String protectionKind(L l, String id) => switch (id) {
  'rule_off' => l.protectionKindsRuleOff,
  'rule_deleted' => l.protectionKindsRuleDeleted,
  'rule_lowered' => l.protectionKindsRuleLowered,
  'channel_removed' => l.protectionKindsChannelRemoved,
  'channel_changed' => l.protectionKindsChannelChanged,
  'threshold_raised' => l.protectionKindsThresholdRaised,
  'digest_off' => l.protectionKindsDigestOff,
  'decoys_removed' => l.protectionKindsDecoysRemoved,
  'log_keep_shortened' => l.protectionKindsLogKeepShortened,
  'mute' => l.protectionKindsMute,
  'learning_ended' => l.protectionKindsLearningEnded,
  'strict_off' => l.protectionKindsStrictOff,
  'exception_wide' => l.protectionKindsExceptionWide,
  'outbound_off' => l.protectionKindsOutboundOff,
  'inbound_off' => l.protectionKindsInboundOff,
  'sensor_removed' => l.protectionKindsSensorRemoved,
  'baseline_reset' => l.protectionKindsBaselineReset,
  'scanner_off' => l.protectionKindsScannerOff,
  'scanner_removed' => l.protectionKindsScannerRemoved,
  'scan_target_off' => l.protectionKindsScanTargetOff,
  'firewall_off' => l.protectionKindsFirewallOff,
  'review_off' => l.protectionKindsReviewOff,
  'origin_off' => l.protectionKindsOriginOff,
  'check_off' => l.protectionKindsCheckOff,
  'check_deleted' => l.protectionKindsCheckDeleted,
  'identity_mode' => l.protectionKindsIdentityMode,
  'two_factor_off' => l.protectionKindsTwoFactorOff,
  'backup_off' => l.protectionKindsBackupOff,
  'backup_test_off' => l.protectionKindsBackupTestOff,
  'backup_key_changed' => l.protectionKindsBackupKeyChanged,
  _ => id,
};

/// How strictly hosts prove who they are.
String identityModeLabel(L l, String id) => switch (id) {
  'off' => l.protectionIdentityModesOff,
  'observe' => l.protectionIdentityModesObserve,
  'enforce' => l.protectionIdentityModesEnforce,
  _ => id,
};

/// A list of an import file.
String importListName(L l, String id) => switch (id) {
  'exceptions' => l.securityImportListsExceptions,
  'expected' => l.securityImportListsExpected,
  'outbound' => l.securityImportListsOutbound,
  'ports' => l.securityImportListsPorts,
  'decoy_users' => l.securityImportListsDecoyUsers,
  'notes' => l.securityImportListsNotes,
  _ => id,
};

/// On, waiting or off, with its colour.
(String, SeverityLevel) coverageState(L l, String state) => switch (state) {
  'on' => (l.coverageStatesOn, SeverityLevel.good),
  'waiting' => (l.coverageStatesWaiting, SeverityLevel.warning),
  'off' => (l.coverageStatesOff, SeverityLevel.unknown),
  _ => (state, SeverityLevel.unknown),
};

/// Whether a person expects a port, or a host had it from the start.
(String, SeverityLevel) portState(L l, String state) => switch (state) {
  'expected' => (l.portsStatesExpected, SeverityLevel.good),
  'learned' => (l.portsStatesLearned, SeverityLevel.unknown),
  'reported' => (l.portsStatesReported, SeverityLevel.warning),
  _ => (state, SeverityLevel.unknown),
};
