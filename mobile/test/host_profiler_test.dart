// The same examples as web/src/components/fleet/ProfilerPanel.test.tsx.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/l10n/app_localizations.dart';
import 'package:openlog_mobile/src/api/schema.g.dart';
import 'package:openlog_mobile/src/ui/host_profiler_view.dart';

Future<void> _show(WidgetTester tester, Map<String, dynamic> change) =>
    tester.pumpWidget(
      MaterialApp(
        locale: const Locale('en'),
        localizationsDelegates: L.localizationsDelegates,
        supportedLocales: L.supportedLocales,
        home: Scaffold(
          body: HostProfilerView(
            agentVersion: '0.1.177',
            profiler: FleetHostProfiler.fromJson({
              'version': '0.1.177',
              'behind': false,
              'managed': 'fleet',
              'mode': 'update',
              'active': true,
              'state': 'installed',
              'detail': '',
              'update': null,
              ...change,
            }),
          ),
        ),
      ),
    );

void main() {
  testWidgets('the version, and nothing more while all is well', (t) async {
    await _show(t, {});
    expect(find.text('0.1.177'), findsOneWidget);
    expect(find.text('Running'), findsOneWidget);
    expect(find.textContaining('Older than'), findsNothing);
  });

  testWidgets('behind, and why', (t) async {
    await _show(t, {
      'version': '0.1.164',
      'behind': true,
      'active': false,
      'state': 'held',
      'detail': 'the service is disabled on this host',
    });
    expect(find.text('Older than the infra agent (0.1.177)'), findsOneWidget);
    expect(find.text('Not running'), findsOneWidget);
    expect(find.textContaining('is disabled on this host'), findsOneWidget);
    expect(find.textContaining('within a few minutes'), findsNothing);

    await _show(t, {'version': '0.1.164', 'behind': true});
    expect(find.textContaining('within a few minutes'), findsOneWidget);
  });

  testWidgets('a version that was taken back, and one that failed', (t) async {
    await _show(t, {
      'version': '0.1.176',
      'behind': true,
      'update': {
        'operation': 'rollback',
        'version': '0.1.177',
        'state': 'rolled_back',
        'error': 'the service is not running',
        'changed_at': '',
      },
    });
    expect(find.textContaining('0.1.177 did not run'), findsOneWidget);
    expect(find.textContaining('the service is not running'), findsOneWidget);

    await _show(t, {
      'behind': true,
      'state': 'error',
      'detail': 'no space left',
      'update': {
        'operation': 'upgrade',
        'version': '0.1.177',
        'state': 'failed',
        'error': 'no space left',
        'changed_at': '',
      },
    });
    expect(find.text('The update to 0.1.177 did not work.'), findsOneWidget);
    expect(find.text('no space left'), findsOneWidget);
  });

  testWidgets('an older infra agent does not say the version', (t) async {
    await _show(t, {
      'version': null,
      'managed': 'package',
      'state': 'unmanaged',
    });
    expect(find.text('Version not reported'), findsOneWidget);
  });
}
