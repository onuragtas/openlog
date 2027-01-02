import AuthenticationServices
import Flutter
import UIKit

@main
@objc class AppDelegate: FlutterAppDelegate, FlutterImplicitEngineDelegate {
  override func application(
    _ application: UIApplication,
    didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]?
  ) -> Bool {
    return super.application(application, didFinishLaunchingWithOptions: launchOptions)
  }

  func didInitializeImplicitFlutterEngine(_ engineBridge: FlutterImplicitEngineBridge) {
    GeneratedPluginRegistrant.register(with: engineBridge.pluginRegistry)
    SecretScreen.shared.listen(engineBridge.applicationRegistrar.messenger())
    AuthBrowser.shared.listen(engineBridge.applicationRegistrar.messenger())
    listenDevice(engineBridge.applicationRegistrar.messenger())
    FileSaver.shared.listen(engineBridge.applicationRegistrar.messenger())
  }
}

/// What lib/src/secrets.dart asks of the platform: covering a screen that shows or takes a secret when the app leaves the front, so that the
/// picture in the app switcher does not hold it, copying one without handing it to other devices or keeping it, and the share sheet.
final class SecretScreen {
  static let shared = SecretScreen()

  private var secure = false
  private var covers: [UIView] = []

  func listen(_ messenger: FlutterBinaryMessenger) {
    FlutterMethodChannel(name: "openlog/secrets", binaryMessenger: messenger).setMethodCallHandler { [weak self] call, result in
      switch call.method {
      case "secure":
        self?.secure = call.arguments as? Bool ?? false
        result(nil)
      case "copy":
        // Only on this device (no Universal Clipboard), and gone after two minutes.
        UIPasteboard.general.setItems(
          [["public.utf8-plain-text": call.arguments as? String ?? ""]],
          options: [.localOnly: true, .expirationDate: Date().addingTimeInterval(120)])
        result(nil)
      case "share":
        result(self?.share(call.arguments as? String ?? "") ?? false)
      default:
        result(FlutterMethodNotImplemented)
      }
    }
    let center = NotificationCenter.default
    center.addObserver(self, selector: #selector(cover), name: UIScene.willDeactivateNotification, object: nil)
    center.addObserver(self, selector: #selector(uncover), name: UIScene.didActivateNotification, object: nil)
  }

  private var windows: [UIWindow] {
    UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.flatMap { $0.windows }
  }

  @objc private func cover() {
    guard secure, covers.isEmpty else { return }
    for window in windows {
      let view = UIView(frame: window.bounds)
      view.backgroundColor = .systemBackground
      view.autoresizingMask = [.flexibleWidth, .flexibleHeight]
      window.addSubview(view)
      covers.append(view)
    }
  }

  @objc private func uncover() {
    covers.forEach { $0.removeFromSuperview() }
    covers = []
  }

  private func share(_ text: String) -> Bool {
    guard let top = frontController() else { return false }
    let sheet = UIActivityViewController(activityItems: [text], applicationActivities: nil)
    // An iPad shows it as a popover, which has to come from somewhere.
    sheet.popoverPresentationController?.sourceView = top.view
    sheet.popoverPresentationController?.sourceRect = CGRect(x: top.view.bounds.midX, y: top.view.bounds.midY, width: 0, height: 0)
    top.present(sheet, animated: true)
    return true
  }
}

/// What lib/src/auth_browser.dart asks of the platform: the system's browser for signing in. The app sees nothing of what happens in it, and
/// the system hands the address that ends it to this app alone, so the scheme is not registered in Info.plist.
final class AuthBrowser: NSObject, ASWebAuthenticationPresentationContextProviding {
  static let shared = AuthBrowser()

  private var session: ASWebAuthenticationSession?

  func listen(_ messenger: FlutterBinaryMessenger) {
    FlutterMethodChannel(name: "openlog/auth_browser", binaryMessenger: messenger).setMethodCallHandler { [weak self] call, result in
      switch call.method {
      case "open":
        self?.open(call.arguments as? String ?? "", result)
      default:
        result(FlutterMethodNotImplemented)
      }
    }
  }

  private func open(_ address: String, _ result: @escaping FlutterResult) {
    guard session == nil, let url = URL(string: address), ["https", "http"].contains(url.scheme?.lowercased() ?? "") else {
      result(FlutterError(code: "unavailable", message: nil, details: nil))
      return
    }
    let session = ASWebAuthenticationSession(url: url, callbackURLScheme: "openlog") { [weak self] back, error in
      self?.session = nil
      if let back {
        result(back.absoluteString)
      } else if (error as? ASWebAuthenticationSessionError)?.code == .canceledLogin {
        result(nil)
      } else {
        result(FlutterError(code: "unavailable", message: error?.localizedDescription, details: nil))
      }
    }
    session.presentationContextProvider = self
    self.session = session
    if !session.start() {
      // The handler above is not called for a session that did not start.
      self.session = nil
      result(FlutterError(code: "unavailable", message: nil, details: nil))
    }
  }

  func presentationAnchor(for session: ASWebAuthenticationSession) -> ASPresentationAnchor {
    let windows = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.flatMap { $0.windows }
    return windows.first(where: { $0.isKeyWindow }) ?? windows.first ?? ASPresentationAnchor()
  }
}
/// What lib/src/device.dart asks of the platform: the name of the time zone.
private func listenDevice(_ messenger: FlutterBinaryMessenger) {
  FlutterMethodChannel(name: "openlog/device", binaryMessenger: messenger).setMethodCallHandler { call, result in
    result(call.method == "timeZone" ? TimeZone.current.identifier : FlutterMethodNotImplemented)
  }
}

/// What lib/src/files.dart asks of the platform: the system's own dialog for where a file goes. The app keeps no copy.
final class FileSaver: NSObject, UIDocumentPickerDelegate {
  static let shared = FileSaver()

  private var waiting: FlutterResult?

  func listen(_ messenger: FlutterBinaryMessenger) {
    FlutterMethodChannel(name: "openlog/files", binaryMessenger: messenger).setMethodCallHandler { [weak self] call, result in
      guard call.method == "save" else { return result(FlutterMethodNotImplemented) }
      let path = (call.arguments as? [String: Any])?["path"] as? String ?? ""
      guard let self, self.waiting == nil, let top = frontController() else {
        return result(FlutterError(code: "unavailable", message: "no window to ask in, or a file is being saved", details: nil))
      }
      self.waiting = result
      let picker = UIDocumentPickerViewController(forExporting: [URL(fileURLWithPath: path)], asCopy: true)
      picker.delegate = self
      top.present(picker, animated: true)
    }
  }

  func documentPicker(_ controller: UIDocumentPickerViewController, didPickDocumentsAt urls: [URL]) { answer(!urls.isEmpty) }
  func documentPickerWasCancelled(_ controller: UIDocumentPickerViewController) { answer(false) }

  private func answer(_ saved: Bool) {
    waiting?(saved)
    waiting = nil
  }
}

/// Whatever is shown on top of everything else.
private func frontController() -> UIViewController? {
  let windows = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.flatMap { $0.windows }
  var top = windows.first(where: { $0.isKeyWindow })?.rootViewController
  while let next = top?.presentedViewController { top = next }
  return top
}
