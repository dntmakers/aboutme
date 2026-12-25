import Flutter
import UIKit

@main
@objc class AppDelegate: FlutterAppDelegate, FlutterImplicitEngineDelegate {
  override func application(
    _ application: UIApplication,
    didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]?
  ) -> Bool {
    protectLocalFiles()
    return super.application(application, didFinishLaunchingWithOptions: launchOptions)
  }

  func didInitializeImplicitFlutterEngine(_ engineBridge: FlutterImplicitEngineBridge) {
    GeneratedPluginRegistrant.register(with: engineBridge.pluginRegistry)
    guard let registrar = engineBridge.pluginRegistry.registrar(forPlugin: "vn.aboutme.app.platform")
    else { return }
    FlutterMethodChannel(
      name: "vn.aboutme.app/platform",
      binaryMessenger: registrar.messenger()
    ).setMethodCallHandler { call, result in
      switch call.method {
      case "systemVersion":
        result(UIDevice.current.systemVersion)
      default:
        result(FlutterMethodNotImplemented)
      }
    }
  }

  private func protectLocalFiles() {
    let files = FileManager.default
    let places: [FileManager.SearchPathDirectory] = [.applicationSupportDirectory, .cachesDirectory]
    for place in places {
      guard var directory = files.urls(for: place, in: .userDomainMask).first else { continue }
      try? files.createDirectory(at: directory, withIntermediateDirectories: true)
      try? files.setAttributes(
        [.protectionKey: FileProtectionType.complete],
        ofItemAtPath: directory.path
      )
      var values = URLResourceValues()
      values.isExcludedFromBackup = true
      try? directory.setResourceValues(values)
    }
  }
}
