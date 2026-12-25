import copy
import importlib.util
import plistlib
import sys
import tempfile
import unittest
from pathlib import Path

sys.dont_write_bytecode = True
SPEC = importlib.util.spec_from_file_location(
    "check_app_config", Path(__file__).resolve().parents[1] / "check-app-config.py"
)
check = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(check)

MANIFEST = """<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="vn.aboutme.app">
  <uses-permission android:name="android.permission.INTERNET"/>
  <queries><intent><data android:scheme="https"/></intent></queries>
  <application android:usesCleartextTraffic="false" android:allowBackup="false">
    <activity android:name="Main">
      <intent-filter><action android:name="android.intent.action.MAIN"/></intent-filter>
    </activity>
    <activity android:name="Callback">
      <intent-filter android:autoVerify="true">
        <data android:scheme="https" android:host="aboutme.vn" android:path="/oauth/native/callback"/>
      </intent-filter>
    </activity>
  </application>
</manifest>"""

INFO = {"CFBundleIdentifier": "vn.aboutme.app", "MinimumOSVersion": "17.4"}
ENTITLEMENTS = {
    "com.apple.developer.associated-domains": ["webcredentials:aboutme.vn"],
    "com.apple.developer.default-data-protection": "NSFileProtectionComplete",
}
RUNNER = Path(__file__).resolve().parents[2] / "ios/Runner"
PRIVACY = {
    "NSPrivacyTracking": False,
    "NSPrivacyCollectedDataTypes": [
        {
            "NSPrivacyCollectedDataType": name,
            "NSPrivacyCollectedDataTypeLinked": True,
            "NSPrivacyCollectedDataTypeTracking": False,
            "NSPrivacyCollectedDataTypePurposes": [check.APP_FUNCTIONALITY],
        }
        for name in sorted(check.COLLECTED_TYPES)
    ],
}


class AndroidManifestTest(unittest.TestCase):
    def assert_refused(self, old, new, expected):
        self.assertIn(old, MANIFEST)
        problems = check.android_problems(MANIFEST.replace(old, new, 1))
        self.assertTrue(any(expected in problem for problem in problems), problems)

    def test_accepts_the_designed_manifest(self):
        self.assertEqual(check.android_problems(MANIFEST), [])

    def test_refuses_each_weakening(self):
        permission = '<uses-permission android:name="android.permission.INTERNET"/>'
        camera = '<uses-permission android:name="android.permission.CAMERA"/>'
        self.assert_refused(permission, permission + camera, "unexpected permission")
        self.assert_refused(permission, "", "missing permission")
        self.assert_refused('usesCleartextTraffic="false"', 'usesCleartextTraffic="true"', "Cleartext")
        self.assert_refused(' android:allowBackup="false"', "", "allowBackup")
        self.assert_refused('android:path="/oauth/native/callback"', 'android:pathPrefix="/"', "pattern")
        self.assert_refused('android:host="aboutme.vn"', 'android:host="example.test"', "claimed links")
        self.assert_refused(' android:autoVerify="true"', "", "claimed links")


class IosBuildTest(unittest.TestCase):
    def assert_refused(self, expected, info=INFO, entitlements=ENTITLEMENTS, privacy=PRIVACY):
        problems = check.ios_problems(info, entitlements, privacy)
        self.assertTrue(any(expected in problem for problem in problems), problems)

    def test_accepts_the_designed_build(self):
        self.assertEqual(check.ios_problems(INFO, ENTITLEMENTS, PRIVACY), [])

    def test_refuses_each_weakening(self):
        self.assert_refused("Transport", info={**INFO, "NSAppTransportSecurity": {"NSAllowsArbitraryLoads": True}})
        self.assert_refused("permission text", info={**INFO, "NSCameraUsageDescription": "x"})
        self.assert_refused("scheme", info={**INFO, "CFBundleURLTypes": [{"CFBundleURLSchemes": ["vn.aboutme.app.dev"]}]})
        self.assert_refused("associated domains", entitlements={})
        self.assert_refused("data protection", entitlements={})
        weaker = {"com.apple.developer.default-data-protection": "NSFileProtectionNone"}
        self.assert_refused("data protection", entitlements={**ENTITLEMENTS, **weaker})
        self.assert_refused("unexpected entitlement", entitlements={**ENTITLEMENTS, "aps-environment": "production"})
        self.assert_refused("tracking", privacy={**PRIVACY, "NSPrivacyTracking": True})
        extra = copy.deepcopy(PRIVACY)
        extra["NSPrivacyCollectedDataTypes"].pop()
        self.assert_refused("collected data types", privacy=extra)

    def test_accepts_the_files_of_the_app(self):
        entitlements = check.read_plist(RUNNER / "Runner.entitlements")
        privacy = check.read_plist(RUNNER / "PrivacyInfo.xcprivacy")
        self.assertEqual(check.ios_problems(INFO, entitlements, privacy), [])

    def test_command_reads_binary_property_lists(self):
        with tempfile.TemporaryDirectory() as directory:
            app = Path(directory)
            (app / "Info.plist").write_bytes(plistlib.dumps(INFO, fmt=plistlib.FMT_BINARY))
            (app / "PrivacyInfo.xcprivacy").write_bytes(plistlib.dumps(PRIVACY))
            (app / "entitlements").write_bytes(plistlib.dumps(ENTITLEMENTS))
            self.assertEqual(check.main(["ios", directory, str(app / "entitlements")]), 0)


if __name__ == "__main__":
    unittest.main()
