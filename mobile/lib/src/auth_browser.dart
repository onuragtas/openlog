// The system's browser for signing in: ASWebAuthenticationSession on iOS, a
// Custom Tab on Android. The app sees nothing of what happens in it, and only
// gets the address that ends it, openlog://sso?...
import 'package:flutter/services.dart';

const _platform = MethodChannel('openlog/auth_browser');

/// Opens an address and answers with the one that led back to the app, or null
/// when the person closed the browser.
typedef AuthBrowser = Future<Uri?> Function(Uri address);

/// The phone has no browser that could do it.
class AuthBrowserUnavailable implements Exception {
  const AuthBrowserUnavailable();
}

Future<Uri?> openAuthBrowser(Uri address) async {
  // The address comes from the server, and nothing but a page belongs here.
  if (!address.isScheme('https') && !address.isScheme('http')) {
    throw const AuthBrowserUnavailable();
  }
  try {
    final back = await _platform.invokeMethod<String>('open', '$address');
    final uri = back == null ? null : Uri.tryParse(back);
    return uri != null && uri.isScheme('openlog') && uri.host == 'sso'
        ? uri
        : null;
  } on MissingPluginException {
    throw const AuthBrowserUnavailable();
  } on PlatformException {
    throw const AuthBrowserUnavailable();
  }
}
