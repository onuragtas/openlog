// Keeping what must not be seen from being seen: the picture of the app that
// the phone keeps for its app switcher, screenshots where the platform allows
// refusing them, and the clipboard history.
import 'dart:async';

import 'package:flutter/services.dart';

const _platform = MethodChannel('openlog/secrets');

Future<T?> _call<T>(String method, Object? argument) async {
  try {
    return await _platform.invokeMethod<T>(method, argument);
  } on MissingPluginException {
    return null; // a test, or a platform without it
  } on PlatformException {
    return null;
  }
}

int _showing = 0;

/// A secret is on the screen from here on. Each call needs its
/// [secretHidden]: several fields can be open at once.
void secretShown() {
  if (_showing++ == 0) unawaited(_call<void>('secure', true));
}

void secretHidden() {
  if (--_showing == 0) unawaited(_call<void>('secure', false));
}

/// Copies [text] marked as sensitive: Android leaves it out of previews and of
/// the clipboard history, and iOS keeps it on this device for two minutes.
Future<void> copySecret(String text) => _call<void>('copy', text);

/// Opens the phone's share sheet. Nothing is sent before the person picks
/// somebody there.
Future<void> shareText(String text) => _call<bool>('share', text);

/// The time zone this phone is in, as `Europe/Istanbul`. Dart knows only an
/// abbreviation, which no server can read back.
Future<String> deviceTimeZone() async =>
    await _call<String>('timeZone', null) ?? 'UTC';
