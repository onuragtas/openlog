// The words for what an agent reports about its updates, and for why the server
// offers it none. Each list is the web's; a value that a newer server sends and
// this app does not know is shown as it is.
import '../../l10n/app_localizations.dart';
import 'severity.dart';

String fleetStatusLabel(L l, String v) => switch (v) {
  'offer' => l.fleetStatusOffer,
  'no_catalog' => l.fleetStatusNoCatalog,
  'mode_off' => l.fleetStatusModeOff,
  'notify_only' => l.fleetStatusNotifyOnly,
  'invalid_version' => l.fleetStatusInvalidVersion,
  'hold' => l.fleetStatusHold,
  'not_capable' => l.fleetStatusNotCapable,
  'no_rollout' => l.fleetStatusNoRollout,
  'rollout_paused' => l.fleetStatusRolloutPaused,
  'rollout_halted' => l.fleetStatusRolloutHalted,
  'rollout_outdated' => l.fleetStatusRolloutOutdated,
  'not_in_rollout' => l.fleetStatusNotInRollout,
  'up_to_date' => l.fleetStatusUpToDate,
  'not_in_wave' => l.fleetStatusNotInWave,
  'target_unavailable' => l.fleetStatusTargetUnavailable,
  'incompatible' => l.fleetStatusIncompatible,
  'already_failed' => l.fleetStatusAlreadyFailed,
  'no_artifact' => l.fleetStatusNoArtifact,
  'outside_window' => l.fleetStatusOutsideWindow,
  _ => v,
};

String fleetInstallLabel(L l, String v) => switch (v) {
  'tarball' => l.fleetInstallMethodsTarball,
  'deb' => l.fleetInstallMethodsDeb,
  'rpm' => l.fleetInstallMethodsRpm,
  'container' => l.fleetInstallMethodsContainer,
  'dev' => l.fleetInstallMethodsDev,
  'zip' => l.fleetInstallMethodsZip,
  'msi' => l.fleetInstallMethodsMsi,
  'unknown' => l.fleetInstallMethodsUnknown,
  _ => v,
};

String fleetPhpStatusLabel(L l, String v, String? version) => switch (v) {
  'offer' => l.fleetPhpStatusOffer(version ?? ''),
  'up_to_date' => l.fleetPhpStatusUpToDate,
  'mode_off' => l.fleetPhpStatusModeOff,
  'manual' => l.fleetPhpStatusManual,
  'not_reported' => l.fleetPhpStatusNotReported,
  'not_capable' => l.fleetPhpStatusNotCapable,
  'managed_elsewhere' => l.fleetPhpStatusManagedElsewhere,
  'no_php' => l.fleetPhpStatusNoPhp,
  'invalid_version' => l.fleetPhpStatusInvalidVersion,
  'no_catalog' => l.fleetPhpStatusNoCatalog,
  'target_unavailable' => l.fleetPhpStatusTargetUnavailable,
  'no_artifact' => l.fleetPhpStatusNoArtifact,
  'already_failed' => l.fleetPhpStatusAlreadyFailed,
  'not_in_wave' => l.fleetPhpStatusNotInWave,
  'outside_window' => l.fleetPhpStatusOutsideWindow,
  _ => v,
};

String fleetJavaStatusLabel(L l, String v, String? version) => switch (v) {
  'offer' => l.fleetJavaStatusOffer(version ?? ''),
  'up_to_date' => l.fleetJavaStatusUpToDate,
  'mode_off' => l.fleetJavaStatusModeOff,
  'manual' => l.fleetJavaStatusManual,
  'not_reported' => l.fleetJavaStatusNotReported,
  'not_capable' => l.fleetJavaStatusNotCapable,
  'invalid_version' => l.fleetJavaStatusInvalidVersion,
  'no_catalog' => l.fleetJavaStatusNoCatalog,
  'target_unavailable' => l.fleetJavaStatusTargetUnavailable,
  'no_artifact' => l.fleetJavaStatusNoArtifact,
  'already_failed' => l.fleetJavaStatusAlreadyFailed,
  'not_in_wave' => l.fleetJavaStatusNotInWave,
  'outside_window' => l.fleetJavaStatusOutsideWindow,
  _ => v,
};

String fleetPhpStateLabel(L l, String v) => switch (v) {
  'downloading' => l.fleetPhpStateDownloading,
  'restarting' => l.fleetPhpStateRestarting,
  'confirming' => l.fleetPhpStateConfirming,
  'applied' => l.fleetPhpStateApplied,
  'failed' => l.fleetPhpStateFailed,
  'rolled_back' => l.fleetPhpStateRolledBack,
  'uninstalled' => l.fleetPhpStateUninstalled,
  _ => v,
};

String fleetJavaStateLabel(L l, String v) => switch (v) {
  'installed' => l.fleetJavaStateInstalled,
  'staged' => l.fleetJavaStateStaged,
  'restart_pending' => l.fleetJavaStateRestartPending,
  'unmanaged' => l.fleetJavaStateUnmanaged,
  'error' => l.fleetJavaStateError,
  'not_found' => l.fleetJavaStateNotFound,
  _ => v,
};

SeverityLevel fleetStatusLevel(String status) => switch (status) {
  'up_to_date' => SeverityLevel.good,
  'offer' => SeverityLevel.info,
  'already_failed' ||
  'incompatible' ||
  'no_artifact' ||
  'rollout_halted' => SeverityLevel.critical,
  'invalid_version' ||
  'not_capable' ||
  'hold' ||
  'rollout_paused' ||
  'target_unavailable' => SeverityLevel.warning,
  _ => SeverityLevel.unknown,
};
