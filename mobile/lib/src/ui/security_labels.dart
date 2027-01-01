// What the security screens call things, once.
import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart' as launcher;

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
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
  _ => category,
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

String outboundPortLabel(L l, int port) =>
    port == 0 ? l.outboundAnyPort : '$port';

String outboundToolLabel(L l, String tool) => switch (tool) {
  'shell' => l.outboundToolShell,
  'interpreter' => l.outboundToolInterpreter,
  'download' => l.outboundToolDownload,
  _ => tool,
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
