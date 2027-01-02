// The command that settles a notice of openlog-updater. It is pasted into a
// shell on the server, so what comes from the server's status document goes in
// only when it cannot be read as anything but a name. The web has the same in
// web/src/lib/update-commands.ts.

const _installer =
    'https://github.com/onuragtas/openlog/releases/latest/download/install-server.sh';
const _defaultDir = '/opt/openlog-server';
const _defaultProject = 'openlog';

class NoticeCommand {
  const NoticeCommand({
    required this.installer,
    required this.command,
    required this.directoryUnknown,
  });

  /// Re-runs install-server.sh; false = docker compose in the directory.
  final bool installer;
  final String command;
  final bool directoryUnknown;
}

/// Null where there is no single command, as for Kubernetes.
NoticeCommand? noticeCommand(String? code, Map<String, String>? params) {
  String take(String key, RegExp allowed) {
    final v = params?[key] ?? '';
    return allowed.hasMatch(v) ? v : '';
  }

  final dir = take('directory', RegExp(r'^/[A-Za-z0-9._/-]+$'));
  final project = take('project', RegExp(r'^[a-z0-9][a-z0-9_-]*$'));
  final version = take(
    'running_version',
    RegExp(r'^\d+\.\d+\.\d+[0-9A-Za-z.+-]*$'),
  );
  final cd = dir.isEmpty ? '' : 'cd $dir && ';
  switch (code) {
    case 'compose_outdated_bundle':
    case 'compose_changes_pending':
    case 'compose_apply_failed':
    case 'updater_outdated_bundle':
      final args = [
        if (dir.isNotEmpty && dir != _defaultDir) '--dir $dir',
        if (project.isNotEmpty && project != _defaultProject)
          '--project $project',
      ];
      final tail = args.isEmpty ? '' : ' -s -- ${args.join(' ')}';
      return NoticeCommand(
        installer: true,
        command: 'curl -fsSL $_installer | sudo sh$tail',
        directoryUnknown: dir.isEmpty,
      );
    case 'compose_outdated' when version.isNotEmpty:
      return NoticeCommand(
        installer: false,
        command:
            '${cd}git fetch --tags && git checkout v$version && docker compose up -d',
        directoryUnknown: dir.isEmpty,
      );
    case 'updater_outdated':
      return NoticeCommand(
        installer: false,
        command: '${cd}docker compose --profile updater up -d openlog-updater',
        directoryUnknown: dir.isEmpty,
      );
  }
  return null;
}
