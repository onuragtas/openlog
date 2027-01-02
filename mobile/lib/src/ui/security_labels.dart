// What the security screens call things, once.
import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart' as launcher;

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../security_sensor.dart';
import 'severity.dart';

/// In the browser and never inside the app, where a page could pass for part
/// of it.
Future<bool> openInBrowser(Uri uri) =>
    launcher.launchUrl(uri, mode: launcher.LaunchMode.externalApplication);

/// A severity by its wire value, since the rules and the exceptions carry it as
/// a plain string. One this build has never heard of reads as the server
/// spells it.
(String, SeverityLevel) securitySeverityLabel(L l, String severity) =>
    switch (severity) {
      'critical' => (l.vulnSeverityCritical, SeverityLevel.critical),
      'high' => (l.vulnSeverityHigh, SeverityLevel.critical),
      'medium' => (l.vulnSeverityMedium, SeverityLevel.warning),
      'low' => (l.vulnSeverityLow, SeverityLevel.unknown),
      'info' => (l.securitySeverityInfo, SeverityLevel.unknown),
      '' => (l.severityUnknown, SeverityLevel.unknown),
      _ => (severity, SeverityLevel.unknown),
    };

String securityStatusLabel(L l, String status) => switch (status) {
  'open' => l.securityStatusOpen,
  'acknowledged' => l.securityStatusAcknowledged,
  'accepted' => l.securityStatusAccepted,
  'resolved' => l.securityStatusResolved,
  _ => l.deliveryUnknown,
};

String securityKindLabel(L l, String kind) => switch (kind) {
  'event' => l.securityKindEvent,
  'state' => l.securityKindState,
  _ => kind,
};

/// openlog's two own sources, or the scanner by its own name.
String securitySourceLabel(L l, String source) => switch (source) {
  'rules' => l.securitySourceRules,
  'openlog' => l.securitySourceOpenlog,
  'openlog-checks' => l.securityTabChecks,
  _ => source,
};

String securitySortLabel(L l, String sort) => switch (sort) {
  'last_seen' => l.securitySortLastSeen,
  'first_seen' => l.securitySortFirstSeen,
  'due' => l.securitySortDue,
  'title' => l.securitySortTitle,
  'subject' => l.securitySortSubject,
  _ => l.securitySortSeverity,
};

/// What a rule reads when it is not the log; the raw name for a category this
/// build has never heard of.
String securityRuleCategoryLabel(L l, String category) => switch (category) {
  'process_creation' => l.securityRuleProcesses,
  'network_connection' => l.securityRuleConnections,
  'file_event' => l.securityRuleFiles,
  'posture' => l.securityRulePosture,
  'inbound_connection' => l.securityRuleInbound,
  'process_access' => l.securityRuleProcessAccess,
  'host_state' => l.securityRuleHost,
  'sign_in' => l.securityRuleSignIn,
  'database_activity' => l.securityRuleDatabase,
  'check_state' => l.securityRuleChecks,
  _ => category,
};

(String, SeverityLevel) sensorStateLabel(L l, String state) => switch (state) {
  'ok' => (l.sensorStateOk, SeverityLevel.good),
  'silent' => (l.sensorStateSilent, SeverityLevel.critical),
  'degraded' => (l.sensorStateDegraded, SeverityLevel.warning),
  _ => (state, SeverityLevel.unknown),
};

String sensorCategoryLabel(L l, String category) => switch (category) {
  'sshd' => l.sensorCategorySshd,
  'pam' => l.sensorCategoryPam,
  'sudoers' => l.sensorCategorySudoers,
  'cron' => l.sensorCategoryCron,
  'systemd' => l.sensorCategorySystemd,
  'preload' => l.sensorCategoryPreload,
  'authorized_keys' => l.sensorCategoryKeys,
  'suid' => l.sensorCategorySuid,
  'accounts' => l.sensorCategoryAccounts,
  'profile' => l.sensorCategoryProfile,
  'watched' => l.sensorCategoryWatched,
  'programs' => l.sensorCategoryPrograms,
  _ => category,
};

String sensorCheckLabel(L l, String check) => switch (check) {
  'databases' => l.sensorCheckDatabasesName,
  'ssh' => l.sensorCheckSshName,
  'sudo' => l.sensorCheckSudoName,
  'secrets' => l.sensorCheckSecretsName,
  'packages' => l.sensorCheckPackagesName,
  'kernel' => l.sensorCheckKernelName,
  'container_code' => l.sensorCheckContainerCodeName,
  'webshells' => l.sensorCheckWebshellsName,
  'backups' => l.sensorCheckBackupsName,
  'services' => l.sensorCheckServicesName,
  'reboot' => l.sensorCheckRebootName,
  'decoys' => l.sensorCheckDecoysName,
  'open_services' => l.sensorCheckOpenServicesName,
  'containers' => l.sensorCheckContainersName,
  'accounts' => l.sensorCheckAccountsName,
  'preload' => l.sensorCheckPreloadName,
  'hardening' => l.hardeningTitle,
  'guarded' => l.sensorCheckGuardedName,
  _ => check,
};

String evidenceTriggerLabel(L l, String trigger) => switch (trigger) {
  'socket' => l.evidenceTriggerSocket,
  'deleted' => l.evidenceTriggerDeleted,
  'gained' => l.evidenceTriggerGained,
  'web_shell' => l.evidenceTriggerWebShell,
  'shell_connection' => l.evidenceTriggerShell,
  'command' => l.evidenceTriggerCommand,
  'decoy_read' => l.evidenceTriggerDecoy,
  'guarded_read' => l.evidenceTriggerGuarded,
  'preload' => l.evidenceTriggerPreload,
  'pam' => l.evidenceTriggerPam,
  _ => trigger,
};

String evidenceSectionLabel(L l, String name) => switch (name) {
  'process' => l.evidenceProcess,
  'tree' => l.evidenceTree,
  'connections' => l.evidenceConnections,
  'logins' => l.evidenceLogins,
  'files' => l.evidenceFiles,
  'containers' => l.evidenceContainers,
  _ => name,
};

String sensorEventKindLabel(L l, String kind) => switch (kind) {
  'process' => l.sensorKindProcess,
  'connection' => l.sensorKindConnection,
  _ => kind,
};

String outboundDestinationLabel(L l, String destination) =>
    switch (destination) {
      'internal' => l.outboundInternal,
      'any' => l.outboundAnywhere,
      _ => destination,
    };

String outboundPortLabel(L l, int port, String? protocol) =>
    withProtocol(port == 0 ? l.outboundAnyPort : '$port', protocol);

String outboundToolLabel(L l, String tool) => switch (tool) {
  'shell' => l.outboundToolShell,
  'interpreter' => l.outboundToolInterpreter,
  'download' => l.outboundToolDownload,
  _ => tool,
};

/// The name of a part of a finding's context; its own name when this build has
/// never heard of it.
String contextKeyLabel(L l, String key) => switch (key) {
  'known_exploited' => l.contextKnownExploited,
  'process' => l.contextProcess,
  'command_line' => l.contextCommand,
  'parent' => l.contextParent,
  'process_chain' => l.contextChain,
  'pid' => l.contextPid,
  'parent_pid' => l.contextParentPid,
  'directory' => l.contextDirectory,
  'user' => l.contextUser,
  'target_user' => l.contextTargetUser,
  'login_user' => l.contextLoginUser,
  'login_method' => l.contextLoginMethod,
  'login_address' => l.contextLoginAddress,
  'login_at' => l.contextLoginAt,
  'login_other_addresses' => l.contextLoginOthers,
  'container' => l.contextContainer,
  'image' => l.contextImage,
  'systemd_unit' => l.contextUnit,
  'remote_address' => l.contextRemoteAddress,
  'remote_port' => l.contextRemotePort,
  'file' => l.contextFile,
  'file_owner' => l.contextFileOwner,
  'package' => l.contextPackage,
  'sha256' => 'SHA-256',
  _ => key,
};

/// What it means to be on a public list.
String addressKindLabel(L l, String kind) => switch (kind) {
  'c2' => l.addressKindC2,
  'hijacked' => l.addressKindHijacked,
  'tor' => l.addressKindTor,
  _ => kind,
};

/// The publishers' own names, which are not translated.
String addressListName(String list) => switch (list) {
  'feodo' => 'abuse.ch Feodo Tracker',
  'spamhaus-drop' => 'Spamhaus DROP',
  'spamhaus-drop-v6' => 'Spamhaus DROPv6',
  'tor-exits' => 'Tor Project',
  _ => list,
};

String attackPhaseLabel(L l, String phase) => switch (phase) {
  'access' => l.attackPhaseAccess,
  'execution' => l.attackPhaseExecution,
  'network' => l.attackPhaseNetwork,
  _ => phase,
};

/// "web-1" for a host, "image: acme/shop:1.2" for anything else, as on the web.
String subjectName(SecuritySubject s) {
  final name = (s.name ?? '').isEmpty ? s.id : s.name!;
  return s.type == 'host' ? name : '${s.type}: $name';
}

/// A moment on this phone's clock, to the minute.
String securityMoment(DateTime at) =>
    at.toLocal().toString().substring(0, 'yyyy-mm-dd hh:mm'.length);

Future<bool> confirmSecurity(
  BuildContext context, {
  required String title,
  required String body,
  required String action,
}) async {
  final ok = await showDialog<bool>(
    context: context,
    builder: (context) => AlertDialog(
      title: Text(title),
      content: Text(body),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(false),
          child: Text(L.of(context).cancel),
        ),
        FilledButton(
          key: const Key('security-confirm'),
          onPressed: () => Navigator.of(context).pop(true),
          child: Text(action),
        ),
      ],
    ),
  );
  return ok ?? false;
}

Future<bool> confirmRevokeException(BuildContext context) {
  final l = L.of(context);
  return confirmSecurity(
    context,
    title: l.securityRevokeTitle,
    body: l.securityRevokeBody,
    action: l.securityRevoke,
  );
}
