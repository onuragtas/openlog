// The same cases as web/src/lib/update-commands.test.ts.
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/update_commands.dart';

void main() {
  const url =
      'https://github.com/onuragtas/openlog/releases/latest/download/install-server.sh';
  String? command(String code, [Map<String, String>? params]) =>
      noticeCommand(code, params)?.command;

  test('re-runs the installer where it was used', () {
    expect(
      noticeCommand('compose_apply_failed', {'directory': '/srv/apm'})!.command,
      endsWith(' -s -- --dir /srv/apm'),
    );
    final c = noticeCommand('compose_changes_pending', {
      'directory': '/opt/openlog-server',
      'project': 'openlog',
    })!;
    expect(c.command, 'curl -fsSL $url | sudo sh');
    expect(c.directoryUnknown, isFalse);
    expect(
      command('compose_outdated_bundle', {
        'directory': '/srv/apm',
        'project': 'apm',
      }),
      'curl -fsSL $url | sudo sh -s -- --dir /srv/apm --project apm',
    );
    expect(
      noticeCommand('updater_outdated_bundle', null)!.directoryUnknown,
      isTrue,
    );
  });

  test('uses docker compose for files that a person keeps', () {
    expect(
      command('compose_outdated', {
        'directory': '/srv/openlog/deploy/compose',
        'running_version': '1.2.3',
      }),
      'cd /srv/openlog/deploy/compose && git fetch --tags && git checkout v1.2.3 && docker compose up -d',
    );
  });

  test('never puts in what a shell reads differently', () {
    expect(
      command('compose_changes_pending', {
        'directory': '/srv/x; rm -rf /',
        'project': r'$(id)',
      }),
      'curl -fsSL $url | sudo sh',
    );
    expect(
      command('compose_outdated', {'running_version': '1.2.3; id'}),
      isNull,
    );
    expect(command('updater_outdated_kubernetes'), isNull);
  });
}
