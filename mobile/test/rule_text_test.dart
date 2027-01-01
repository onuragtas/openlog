// The same values as web/src/lib/rule-text.test.ts.
import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:openlog_mobile/src/rule_text.dart';
import 'package:openlog_mobile/src/rule_texts.g.dart';

void main() {
  test('what the rule found goes into the translated title', () {
    String tr(String? id, String title) =>
        findingTitle(title, 'tr', ruleId: id);
    expect(
      tr('openlog.account-created', 'Account created: mallory'),
      'Hesap oluşturuldu: mallory',
    );
    expect(
      tr(
        'openlog.ssh-login-new-source',
        'SSH login from a new source: ada from 192.0.2.7',
      ),
      'Yeni bir kaynaktan SSH girişi: ada, kaynak 192.0.2.7',
    );
    expect(
      tr(
        'openlog.ssh-login-new-source',
        'SSH login that is not expected: ada from 192.0.2.7',
      ),
      'Beklenmeyen SSH girişi: ada, kaynak 192.0.2.7',
    );
    expect(
      tr('openlog.sensor-cron', 'Scheduled job modified: /etc/cron.d/x'),
      'Zamanlanmış iş değişti: /etc/cron.d/x',
    );
    // A value is text, whatever it looks like.
    expect(
      tr('openlog.account-created', r'Account created: $& {user}'),
      r'Hesap oluşturuldu: $& {user}',
    );
    // The list of exceptions does not say which rule it was.
    expect(
      tr(null, 'Shell connected to 192.0.2.7:443 as www-data'),
      'Kabuk 192.0.2.7:443 adresine bağlandı, kullanıcı www-data',
    );
    expect(
      findingTitle(
        'Account created: mallory',
        'en',
        ruleId: 'openlog.account-created',
      ),
      'Account created: mallory',
    );
    expect(
      tr('acme.own', 'Account created: mallory'),
      'Account created: mallory',
    );
    expect(
      tr('openlog.account-created', 'An account appeared'),
      'An account appeared',
    );
  });

  test('the texts are those of the web (dart run tool/gen_rules.dart)', () {
    final web =
        jsonDecode(File('../web/src/i18n/rules.tr.json').readAsStringSync())
            as Map<String, dynamic>;
    expect(ruleTextsTr, {
      for (final e in web.entries)
        e.key: {
          for (final f in (e.value as Map<String, dynamic>).entries)
            if (f.value is String) f.key: f.value,
        },
    });
  });
}
