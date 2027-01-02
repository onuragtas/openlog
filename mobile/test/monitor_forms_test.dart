// What the forms of SLOs, job monitors, synthetic checks and cloud connections
// send and refuse.
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/monitor_forms.dart';

void main() {
  test('an SLO names its service, and a threshold only for latency', () {
    final d = SloDraft();
    expect(d.errors(), {'name': 'required', 'service': 'required'});
    d
      ..name = ' Checkout '
      ..service = 'checkout'
      ..objective = '99,95';
    expect(d.errors(), isEmpty);
    expect(d.toInput(), {
      'name': 'Checkout',
      'description': '',
      'service_name': 'checkout',
      'service_namespace': null,
      'environment': null,
      'sli_type': 'availability',
      'objective': 99.95,
      'window_days': 28,
    });
    d.sli = 'latency';
    expect(d.toInput()['latency_threshold_ms'], 300);
    d
      ..latencyMs = '0'
      ..objective = '100';
    expect(d.errors(), {'objective': 'objective', 'latency': 'latency'});
  });

  test('the cron grammar is the one of the server', () {
    for (final ok in [
      ...cronExamples, '0 3 * * mon-fri', '5,10 1-3 */2 jan,feb ?', //
      '0 0 1 * 7',
    ]) {
      expect(cronValid(ok), isTrue, reason: ok);
    }
    for (final bad in [
      '', '* * * *', '60 * * * *', '* 24 * * *', '* * 0 * *', '* * * 13 *', //
      '* * * * 8', '*/0 * * * *', '5-1 * * * *', 'a * * * *', '@often', '1-',
    ]) {
      expect(cronValid(bad), isFalse, reason: bad);
    }
  });

  test('a job sends the fields of its kind', () {
    final d = JobDraft()
      ..name = 'backup'
      ..timeZone = 'Europe/Istanbul'
      ..tags = 'nightly, db';
    expect(d.errors(), isEmpty);
    expect(d.toInput(), {
      'name': 'backup',
      'description': '',
      'kind': 'cron',
      'enabled': true,
      'grace_seconds': 300,
      'tags': ['nightly', 'db'],
      'cron': '0 3 * * *',
      'time_zone': 'Europe/Istanbul',
      'interval_seconds': 0,
    });
    d
      ..kind = 'interval'
      ..cron = 'nonsense';
    expect(d.errors(), isEmpty);
    expect(d.toInput()['cron'], '');
    expect(d.toInput()['interval_seconds'], 3600);
    d.interval = 30;
    expect(d.errors(), {'interval': 'interval'});
  });

  test('the commands report whether the job worked', () {
    expect(
      pingCommand('https://x/ping/t'),
      r'curl -fsS -m 10 --retry 3 "https://x/ping/t/$?" >/dev/null',
    );
    expect(pingCommandWithStart('https://x/ping/t'), contains('/start"'));
  });

  test('a check is refused for what its kind needs', () {
    SyntheticDraft check(String kind) => SyntheticDraft()
      ..name = 'c'
      ..kind = kind;
    expect(check('http').errors(), {'url': 'required'});
    expect((check('http')..url = 'https://u:p@x/').errors(), {'url': 'url'});
    expect((check('http')..url = 'ftp://x').errors(), {'url': 'url'});
    expect(
      (check('http')
            ..url = 'https://shop.example.com/health'
            ..expectedStatus = '200, 99'
            ..headers = 'no colon'
            ..assertion = 'json_path'
            ..assertionPath = '.a')
          .errors(),
      {
        'expectedStatus': 'expectedStatus',
        'headers': 'headers',
        'assertionPath': 'assertionPath',
      },
    );
    expect(
      (check('http')
            ..url = 'https://x'
            ..assertion = 'contains')
          .errors(),
      {'assertionValue': 'assertionValue'},
    );
    expect((check('tcp')..target = 'shop').errors(), {'target': 'hostPort'});
    expect((check('tcp')..target = '[::1]:443').errors(), isEmpty);
    expect(
      (check('tls')
            ..target = 'shop:443'
            ..tlsDays = '400')
          .errors(),
      {'tlsDays': 'warningDays'},
    );
    expect((check('dns')..target = 'a b').errors(), {'target': 'hostname'});
    expect((check('dns')..target = 'shop.example.com.').errors(), isEmpty);
    // A timeout cannot be longer than the interval.
    expect(
      (check('tcp')
            ..target = 'x:1'
            ..interval = 5)
          .errors(),
      {'timeout': 'timeout'},
    );
  });

  test('a check sends the fields of its kind', () {
    final d = SyntheticDraft()
      ..name = 'health'
      ..url = 'https://shop.example.com/health'
      ..method = 'POST'
      ..body = '{}'
      ..headers = 'X-Api-Version: 2\n\nAuthorization: Bearer a:b'
      ..expectedStatus = '204, 200';
    expect(d.toInput(), {
      'name': 'health',
      'type': 'http',
      'enabled': true,
      'timeout_ms': 10000,
      'interval_seconds': 300,
      'url': 'https://shop.example.com/health',
      'method': 'POST',
      'target': '',
      'tls_warning_days': 0,
      'headers': {'X-Api-Version': '2', 'Authorization': 'Bearer a:b'},
      'secret_headers': <String>[],
      'body': '{}',
      'expected_status': [200, 204],
      'assertion_type': 'none',
      'assertion_path': '',
      'assertion_value': '',
    });
    d.method = 'GET';
    expect(d.toInput()['body'], '');
    // An address that was typed for another kind does not go along.
    d
      ..kind = 'dns'
      ..target = 'shop.example.com'
      ..dnsExpected = '203.0.113.10, 203.0.113.11';
    final dns = d.toInput();
    expect(dns['url'], '');
    expect(dns.containsKey('headers'), isFalse);
    expect(dns['dns_expected'], ['203.0.113.10', '203.0.113.11']);
  });

  test('a cloud connection names scopes and services', () {
    final d = CloudDraft()..name = 'prod';
    expect(d.errors(), {'scopes': 'scopes', 'services': 'services'});
    d
      ..scopes = 'eu-central-1\n eu-central-1 \nus-east-1'
      ..services = ['rds'];
    expect(d.errors(), isEmpty);
    final input = d.toInput(null);
    expect(input['scopes'], ['eu-central-1', 'us-east-1']);
    expect(input['credentials'], isNull);
    d.scopes = 'a/b';
    expect(d.errors(), {'scopes': 'scopes'});
  });
}
