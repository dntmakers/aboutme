import Flutter
import UIKit

@main
@objc class AppDelegate: FlutterAppDelegate, FlutterImplicitEngineDelegate {
  private var saving: FileSave?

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
    ).setMethodCallHandler { [weak self] call, result in
      switch call.method {
      case "systemVersion":
        result(UIDevice.current.systemVersion)
      case "saveFile":
        guard let self, let path = (call.arguments as? [String: Any])?["path"] as? String,
          let screen = registrar.viewController
        else {
          result(FlutterError(code: "unavailable", message: nil, details: nil))
          return
        }
        guard self.saving == nil else {
          result(FlutterError(code: "busy", message: nil, details: nil))
          return
        }
        let saving = FileSave { isSaved in
          self.saving = nil
          result(isSaved)
        }
        self.saving = saving
        saving.start(URL(fileURLWithPath: path), over: screen)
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

private final class FileSave: NSObject, UIDocumentPickerDelegate {
  private let finish: (Bool) -> Void

  init(finish: @escaping (Bool) -> Void) {
    self.finish = finish
  }

  func start(_ file: URL, over screen: UIViewController) {
    let picker = UIDocumentPickerViewController(forExporting: [file], asCopy: true)
    picker.delegate = self
    var top = screen
    while let next = top.presentedViewController { top = next }
    top.present(picker, animated: true)
  }

  func documentPicker(_ picker: UIDocumentPickerViewController, didPickDocumentsAt urls: [URL]) {
    finish(!urls.isEmpty)
  }

  func documentPickerWasCancelled(_ picker: UIDocumentPickerViewController) {
    finish(false)
  }
}
