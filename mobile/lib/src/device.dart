// What only the phone itself can do for the app: giving a file to the person,
// and the name of the time zone it is in.
import 'package:flutter/services.dart';

import 'secrets.dart' show shareText;

const _platform = MethodChannel('openlog/device');

/// Hands over [text] as a file named [name]: the share sheet on iOS, where
/// "Save to Files" is one of the choices, and the system's "save as" on
/// Android. As plain text where the platform has neither. False when the file
/// could not be written.
Future<bool> saveTextFile(String name, String text) async {
  try {
    await _platform.invokeMethod<bool>('saveFile', {
      'name': name,
      'text': text,
    });
  } on MissingPluginException {
    await shareText(text);
  } on PlatformException {
    return false;
  }
  return true;
}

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
