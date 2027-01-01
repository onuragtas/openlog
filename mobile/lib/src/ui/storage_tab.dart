// How full the ClickHouse disks are.
//
// The web's Depolama tab: one row per disk of each replica, the levels
// they are reported at, whether openlog is allowed to delete old data to
// make room, and when the last measurement was taken.
//
// Read-only. The web lets an owner move the levels; that form carries a
// switch which, once on, lets the server delete telemetry -- five number
// fields with three ordering rules between them is not a thing to get
// right on a phone, and the screen says where it is done instead.
import 'package:flutter/material.dart';

import '../../l10n/app_localizations.dart';
import '../api/schema.g.dart';
import '../percent.dart';
import '../session.dart';
import '../usage.dart';
import 'failure_text.dart';
import 'list_scaffold.dart' show relativeTimeOf;
import 'severity.dart';

class StorageTab extends StatelessWidget {
  const StorageTab({
    super.key,
    required this.session,
    required this.controller,
  });

  final SessionController session;
  final StorageController controller;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final c = controller;

    return ListenableBuilder(
      listenable: c,
      builder: (context, _) {
        if (c.loading) {
          return const Center(child: CircularProgressIndicator());
        }
        final space = c.space;
        return RefreshIndicator(
          onRefresh: c.load,
          child: ListView(
            padding: const EdgeInsets.all(16),
            children: [
              FailureBanner(failure: c.failure, baseUrl: session.baseUrl ?? ''),
              if (space != null) ...[
                if (space.checkedAt.isEmpty)
                  Text(
                    // Nothing has been measured yet, which is a different
                    // thing from disks that are empty.
                    l.storageNotMeasured,
                    key: const Key('storage-not-measured'),
                    style: theme.textTheme.bodyMedium?.copyWith(
                      color: theme.colorScheme.onSurfaceVariant,
                    ),
                  )
                else ...[
                  Text(
                    l.storageLevels(
                      space.effective.warnPercent,
                      space.effective.highPercent,
                    ),
                    style: theme.textTheme.bodySmall?.copyWith(
                      color: theme.colorScheme.onSurfaceVariant,
                    ),
                  ),
                  Text(
                    // Whether old data is deleted to make room, and
                    // between which levels. Off is the default and the
                    // safe answer, so it is worth saying either way.
                    space.effective.shedEnabled
                        ? l.storageShedOn(
                            space.effective.shedStartPercent,
                            space.effective.shedStopPercent,
                          )
                        : l.storageShedOff,
                    key: const Key('storage-shedding'),
                    style: theme.textTheme.bodySmall?.copyWith(
                      color: space.effective.shedEnabled
                          ? severityTextColor(context, SeverityLevel.warning)
                          : theme.colorScheme.onSurfaceVariant,
                    ),
                  ),
                  if (space.configured != null)
                    Text(
                      // Somebody set these; the built-in levels are
                      // different and it matters which is in force.
                      l.storageConfiguredBy(
                        space.configured!.updatedBy,
                        relativeTimeOf(l, space.configured!.updatedAt),
                      ),
                      style: theme.textTheme.bodySmall?.copyWith(
                        color: theme.colorScheme.onSurfaceVariant,
                      ),
                    ),
                  Text(
                    l.storageLevelsOnWeb,
                    style: theme.textTheme.bodySmall?.copyWith(
                      color: theme.colorScheme.onSurfaceVariant,
                    ),
                  ),
                  const SizedBox(height: 10),
                  for (final d in space.disks) _Disk(disk: d, space: space),
                ],
              ],
              if (c.server != null) _Server(server: c.server!),
            ],
          ),
        );
      },
    );
  }
}

class _Disk extends StatelessWidget {
  const _Disk({required this.disk, required this.space});

  final DiskStatus disk;
  final DiskSpace space;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    // The level the server reported it at, not a threshold this app
    // re-derives: the two could disagree after a configuration change.
    final level = disk.broken
        ? SeverityLevel.critical
        : disk.level >= 2
        ? SeverityLevel.critical
        : disk.level == 1
        ? SeverityLevel.warning
        : SeverityLevel.good;

    return Card(
      key: Key('disk-${disk.host}-${disk.disk}'),
      margin: const EdgeInsets.symmetric(vertical: 4),
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    '${disk.host} · ${disk.disk}',
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: theme.textTheme.bodyMedium,
                  ),
                ),
                Text(
                  percentText('${disk.usedPercent.round()}'),
                  style: theme.textTheme.bodyMedium?.copyWith(
                    color: severityTextColor(context, level),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 4),
            ClipRRect(
              borderRadius: BorderRadius.circular(4),
              child: LinearProgressIndicator(
                value: (disk.usedPercent / 100).clamp(0, 1),
                minHeight: 6,
                backgroundColor: theme.colorScheme.surfaceContainerHighest,
                color: severityTextColor(context, level),
              ),
            ),
            const SizedBox(height: 4),
            Text(
              disk.broken
                  ? l.storageBroken
                  : l.storageFree(
                      formatBytes(disk.freeBytes),
                      formatBytes(disk.totalBytes),
                    ),
              style: theme.textTheme.bodySmall?.copyWith(
                color: disk.broken
                    ? severityTextColor(context, SeverityLevel.critical)
                    : theme.colorScheme.onSurfaceVariant,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// The state of the server itself. Read-only: the settings hold secrets and
/// take a browser session to change.
class _Server extends StatelessWidget {
  const _Server({required this.server});

  final InstallationSettings server;

  @override
  Widget build(BuildContext context) {
    final l = L.of(context);
    final theme = Theme.of(context);
    final h = server.heartbeat;
    final b = server.backup;
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final bad = theme.textTheme.bodySmall?.copyWith(
      color: severityTextColor(context, SeverityLevel.critical),
    );
    String when(DateTime? at) =>
        at == null ? l.installationNever : relativeTimeOf(l, at);
    return Card(
      key: const Key('server-status'),
      margin: const EdgeInsets.only(top: 16),
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(l.installationTitle, style: theme.textTheme.titleSmall),
            const SizedBox(height: 8),
            Text(
              h.set
                  ? l.installationHeartbeatOn(h.host, when(h.lastSuccessAt))
                  : l.installationHeartbeatOff,
            ),
            if (h.problem.isNotEmpty) Text(h.problem, style: bad),
            if (h.set && h.error.isNotEmpty) Text(h.error, style: bad),
            const SizedBox(height: 8),
            Text(
              !b.available
                  ? l.installationBackupNone
                  : !b.enabled
                  ? l.installationBackupOff
                  : l.installationBackupLast(when(b.lastSuccessAt)),
            ),
            if (b.s3 != null)
              Text(
                l.installationBackupCopy(when(b.copyLastSuccessAt)),
                style: muted,
              ),
            // Missing from older servers.
            if (b.recipients case final keys?)
              Text(
                keys.isEmpty
                    ? l.installationBackupPlain
                    : l.installationBackupEncrypted,
                style: muted,
              ),
            if (b.restoreTest case final test? when test.enabled)
              Text(
                l.installationRestoreTest(when(test.lastSuccessAt)),
                style: muted,
              ),
            if (b.securityLogs case final logs? when logs.enabled)
              Text(
                l.installationSecurityLogs(when(logs.lastSuccessAt)),
                style: muted,
              ),
            if (b.encryptionWarning case final w? when w.isNotEmpty)
              Text(w, style: bad),
            if (b.restoreTest case final test?
                when test.warning.isNotEmpty || test.error.isNotEmpty)
              Text(
                test.warning.isNotEmpty ? test.warning : test.error,
                style: bad,
              ),
            if (b.securityLogs case final logs? when logs.error.isNotEmpty)
              Text(logs.error, style: bad),
            if (b.warning.isNotEmpty)
              Text(b.warning, style: bad)
            else if (b.error.isNotEmpty || b.copyError.isNotEmpty)
              Text(b.error.isNotEmpty ? b.error : b.copyError, style: bad),
            const SizedBox(height: 8),
            Text(
              server.notices.organizationName.isEmpty
                  ? l.installationNoticesNobody
                  : l.installationNotices(server.notices.organizationName),
            ),
            const SizedBox(height: 8),
            Text(
              server.signup.open
                  ? l.installationSignupOpen
                  : l.installationSignupClosed,
            ),
            const SizedBox(height: 8),
            Text(l.installationOnWeb, style: muted),
          ],
        ),
      ),
    );
  }
}
