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
    listenDevice(engineBridge.applicationRegistrar.messenger())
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

  /// The share sheet with one thing in it.
  func share(_ item: Any) -> Bool {
    guard var top = windows.first(where: { $0.isKeyWindow })?.rootViewController else { return false }
    while let next = top.presentedViewController { top = next }
    let sheet = UIActivityViewController(activityItems: [item], applicationActivities: nil)
    // An iPad shows it as a popover, which has to come from somewhere.
    sheet.popoverPresentationController?.sourceView = top.view
    sheet.popoverPresentationController?.sourceRect = CGRect(x: top.view.bounds.midX, y: top.view.bounds.midY, width: 0, height: 0)
    top.present(sheet, animated: true)
    return true
  }
}

/// What lib/src/device.dart asks of the platform: a file for the person, and the name of the time zone.
private func listenDevice(_ messenger: FlutterBinaryMessenger) {
  FlutterMethodChannel(name: "openlog/device", binaryMessenger: messenger).setMethodCallHandler { call, result in
    switch call.method {
    case "timeZone":
      result(TimeZone.current.identifier)
    case "saveFile":
      let arguments = call.arguments as? [String: String] ?? [:]
      let name = (arguments["name"] ?? "openlog.json") as NSString
      // Only the last part: a name must not choose the directory.
      let file = FileManager.default.temporaryDirectory.appendingPathComponent(name.lastPathComponent)
      do {
        try (arguments["text"] ?? "").write(to: file, atomically: true, encoding: .utf8)
        result(SecretScreen.shared.share(file))
      } catch {
        result(FlutterError(code: "save_failed", message: error.localizedDescription, details: nil))
      }
    default:
      result(FlutterMethodNotImplemented)
    }
  }
}
