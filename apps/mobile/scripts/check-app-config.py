import plistlib
import sys
import xml.etree.ElementTree as ET
from pathlib import Path

APPLICATION_ID = "vn.aboutme.app"
HOST = "aboutme.vn"
CALLBACK = "/oauth/native/callback"
ANDROID = "{http://schemas.android.com/apk/res/android}"
REQUIRED_PERMISSIONS = {"android.permission.INTERNET"}
OPTIONAL_PERMISSIONS = {f"{APPLICATION_ID}.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION"}
ALLOWED_USAGE_KEYS = {"NSPhotoLibraryUsageDescription"}
COLLECTED_TYPES = {
    "NSPrivacyCollectedDataTypeName",
    "NSPrivacyCollectedDataTypeEmailAddress",
    "NSPrivacyCollectedDataTypePhoneNumber",
    "NSPrivacyCollectedDataTypePhysicalAddress",
    "NSPrivacyCollectedDataTypeUserID",
    "NSPrivacyCollectedDataTypePhotosorVideos",
    "NSPrivacyCollectedDataTypeOtherUserContent",
}
ASSOCIATED_DOMAINS = "com.apple.developer.associated-domains"
DATA_PROTECTION = "com.apple.developer.default-data-protection"
APP_FUNCTIONALITY = "NSPrivacyCollectedDataTypePurposeAppFunctionality"


def android_problems(manifest):
    root = ET.fromstring(manifest)
    problems = []
    if root.get("package") != APPLICATION_ID:
        problems.append(f"application ID is {root.get('package')}")
    permissions = {
        node.get(f"{ANDROID}name")
        for tag in ("uses-permission", "uses-permission-sdk-23")
        for node in root.iter(tag)
    }
    for name in sorted(REQUIRED_PERMISSIONS - permissions):
        problems.append(f"missing permission {name}")
    for name in sorted(permissions - REQUIRED_PERMISSIONS - OPTIONAL_PERMISSIONS):
        problems.append(f"unexpected permission {name}")
    application = root.find("application")
    if application is None:
        return problems + ["no application element"]
    if application.get(f"{ANDROID}usesCleartextTraffic") != "false":
        problems.append("usesCleartextTraffic is not false")
    if application.get(f"{ANDROID}networkSecurityConfig") is not None:
        problems.append("a network security configuration is set")
    if application.get(f"{ANDROID}allowBackup") != "false":
        problems.append("allowBackup is not false")
    claims = []
    for intent in application.iter("intent-filter"):
        data = intent.findall("data")

        def values(attribute):
            return sorted({d.get(f"{ANDROID}{attribute}") for d in data} - {None})

        schemes = values("scheme")
        if not schemes:
            continue
        if any(values(name) for name in ("pathPrefix", "pathPattern", "pathSuffix", "pathAdvancedPattern")):
            problems.append("a link filter claims a path pattern")
        claims.append(
            (schemes, values("host"), values("path"), intent.get(f"{ANDROID}autoVerify"))
        )
    expected = [(["https"], [HOST], [CALLBACK], "true")]
    if claims != expected:
        problems.append(f"claimed links are {claims}, want {expected}")
    return problems


def ios_problems(info, entitlements, privacy):
    problems = []
    if info.get("CFBundleIdentifier") != APPLICATION_ID:
        problems.append(f"bundle identifier is {info.get('CFBundleIdentifier')}")
    if info.get("MinimumOSVersion") != "17.4":
        problems.append(f"minimum iOS version is {info.get('MinimumOSVersion')}")
    transport = info.get("NSAppTransportSecurity", {})
    if any(value for key, value in transport.items() if key.startswith("NSAllows")):
        problems.append("App Transport Security is relaxed")
    if transport.get("NSExceptionDomains"):
        problems.append("App Transport Security has exception domains")
    for key in sorted(info):
        if key.endswith("UsageDescription") and key not in ALLOWED_USAGE_KEYS:
            problems.append(f"unexpected permission text {key}")
    for url_type in info.get("CFBundleURLTypes", []):
        for scheme in url_type.get("CFBundleURLSchemes", []):
            if scheme.startswith(APPLICATION_ID):
                problems.append(f"release build registers the scheme {scheme}")
    domains = entitlements.get(ASSOCIATED_DOMAINS)
    if domains != [f"webcredentials:{HOST}"]:
        problems.append(f"associated domains are {domains}")
    protection = entitlements.get(DATA_PROTECTION)
    if protection != "NSFileProtectionComplete":
        problems.append(f"default data protection is {protection}")
    for key in sorted(set(entitlements) - {ASSOCIATED_DOMAINS, DATA_PROTECTION}):
        problems.append(f"unexpected entitlement {key}")
    if privacy.get("NSPrivacyTracking") is not False:
        problems.append("privacy manifest does not declare that there is no tracking")
    if privacy.get("NSPrivacyTrackingDomains"):
        problems.append("privacy manifest lists tracking domains")
    collected = privacy.get("NSPrivacyCollectedDataTypes", [])
    names = sorted(item.get("NSPrivacyCollectedDataType", "") for item in collected)
    if names != sorted(COLLECTED_TYPES):
        problems.append(f"collected data types are {names}")
    for item in collected:
        name = item.get("NSPrivacyCollectedDataType")
        if item.get("NSPrivacyCollectedDataTypeLinked") is not True:
            problems.append(f"{name} is not declared as linked")
        if item.get("NSPrivacyCollectedDataTypeTracking") is not False:
            problems.append(f"{name} is declared as tracking")
        if item.get("NSPrivacyCollectedDataTypePurposes") != [APP_FUNCTIONALITY]:
            problems.append(f"{name} has a purpose beyond app functionality")
    return problems


def read_plist(path):
    with Path(path).open("rb") as handle:
        return plistlib.load(handle)


def main(arguments):
    if len(arguments) >= 2 and arguments[0] == "android":
        problems = [
            f"{path}: {problem}"
            for path in arguments[1:]
            for problem in android_problems(Path(path).read_bytes())
        ]
    elif len(arguments) == 3 and arguments[0] == "ios":
        app = Path(arguments[1])
        problems = ios_problems(
            read_plist(app / "Info.plist"),
            read_plist(arguments[2]),
            read_plist(app / "PrivacyInfo.xcprivacy"),
        )
    else:
        print(
            "usage: check-app-config.py android <manifest>... | ios <Runner.app> <entitlements>",
            file=sys.stderr,
        )
        return 2
    for problem in problems:
        print(f"check-app-config: {problem}", file=sys.stderr)
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
