// What only the phone itself can tell the app: the name of its time zone.
import 'package:flutter/services.dart';

const _platform = MethodChannel('openlog/device');

/// The IANA name, such as `Europe/Istanbul`. UTC where it cannot be told.
Future<String> deviceTimeZone() async {
  try {
    return await _platform.invokeMethod<String>('timeZone') ?? 'UTC';
  } on MissingPluginException {
    return 'UTC';
  } on PlatformException {
    return 'UTC';
  }
}
