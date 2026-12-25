import base64
import os
import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).resolve().parent.parent / "check-store-build.sh"
TAG = "mobile-v0.1.0"
CONFIG = """    origin: const String.fromEnvironment(
      'ABOUTME_ORIGIN',
      defaultValue: '%s',
    ),
"""


def generated(*defines):
    values = [base64.b64encode(define.encode()).decode() for define in defines]
    return "FLUTTER_TARGET=lib/main.dart\nDART_DEFINES=" + ",".join(values) + "\n"


class CheckStoreBuildTest(unittest.TestCase):
    def setUp(self):
        self.root = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, self.root)
        self.app = self.root / "apps/mobile"
        self.write("scripts/check-store-build.sh", SCRIPT.read_text())
        self.write("pubspec.yaml", "name: aboutme\nversion: 0.1.0+3\n")
        self.write(
            "android/app/build.gradle.kts",
            '        applicationId = "vn.aboutme.app"\n',
        )
        self.write(
            "ios/Runner.xcodeproj/project.pbxproj",
            "PRODUCT_BUNDLE_IDENTIFIER = vn.aboutme.app;\n",
        )
        self.write("lib/app/config.dart", CONFIG % "https://aboutme.vn")
        self.write(".gitignore", "ios/Flutter/Generated.xcconfig\n")
        self.git("init", "--quiet")
        self.commit()
        self.git("tag", TAG)

    def write(self, name, text):
        path = self.app / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text)

    def git(self, *arguments):
        subprocess.run(
            [
                "git",
                "-c",
                "user.name=test",
                "-c",
                "user.email=test@example.com",
                "-c",
                "commit.gpgsign=false",
                "-c",
                "tag.gpgsign=false",
                *arguments,
            ],
            cwd=self.root,
            check=True,
            capture_output=True,
            env={**os.environ, "GIT_CONFIG_GLOBAL": "/dev/null"},
        )

    def commit(self):
        self.git("add", "--all")
        self.git("commit", "--quiet", "--message", "change")

    def check(self, tag=TAG, *arguments):
        return subprocess.run(
            [
                "bash",
                str(self.app / "scripts/check-store-build.sh"),
                tag,
                *arguments,
            ],
            capture_output=True,
            text=True,
            check=False,
        )

    def assert_refused(self, text, tag=TAG, *arguments):
        result = self.check(tag, *arguments)
        self.assertEqual(result.returncode, 1)
        self.assertIn(text, result.stderr)

    def test_accepts_the_clean_tag(self):
        result = self.check()
        self.assertEqual((result.returncode, result.stderr), (0, ""))

    def test_refuses_a_server_tag(self):
        self.assertEqual(self.check("v0.1.0").returncode, 2)

    def test_refuses_another_version(self):
        self.git("tag", "mobile-v0.2.0")
        self.assert_refused("does not match", "mobile-v0.2.0")

    def test_refuses_a_changed_tree(self):
        self.write("notes.txt", "local")
        self.assert_refused("the working tree has changes")

    def test_refuses_a_commit_after_the_tag(self):
        self.write("notes.txt", "later")
        self.commit()
        self.assert_refused("HEAD is not the commit")

    def test_refuses_another_application_id(self):
        self.write(
            "android/app/build.gradle.kts",
            '        applicationId = "vn.aboutme.other"\n',
        )
        self.assert_refused("the Android application ID is")

    def test_refuses_a_tracked_key(self):
        self.write("android/upload.jks", "key")
        self.commit()
        self.assert_refused("key files are tracked")

    def test_accepts_build_arguments_that_keep_the_origin(self):
        self.write("ios/Flutter/Generated.xcconfig", generated("FLAG=1"))
        for arguments in [
            ["--obfuscate"],
            ["--dart-define=ABOUTME_ORIGIN=https://aboutme.vn"],
            ["--dart-define", "ABOUTME_ORIGIN=https://aboutme.vn"],
        ]:
            result = self.check(TAG, *arguments)
            self.assertEqual((result.returncode, result.stderr), (0, ""))

    def test_refuses_another_default_origin(self):
        self.write("lib/app/config.dart", CONFIG % "https://staging.example.com")
        self.assert_refused("sets ABOUTME_ORIGIN to 'https://staging.example.com'")

    def test_refuses_an_origin_that_cannot_be_read(self):
        self.write("lib/app/config.dart", "")
        self.assert_refused("sets ABOUTME_ORIGIN to ''")

    def test_refuses_another_origin_in_the_build_arguments(self):
        for arguments in [
            ["--dart-define=ABOUTME_ORIGIN=http://127.0.0.1:8080"],
            ["--dart-define", "ABOUTME_ORIGIN=http://127.0.0.1:8080"],
        ]:
            self.assert_refused("a build argument sets", TAG, *arguments)

    def test_refuses_a_file_of_defines(self):
        self.assert_refused("not a file", TAG, "--dart-define-from-file=a.json")

    def test_refuses_another_origin_left_for_xcode(self):
        self.write(
            "ios/Flutter/Generated.xcconfig",
            generated("FLAG=1", "ABOUTME_ORIGIN=https://staging.example.com"),
        )
        self.assert_refused("ios/Flutter/Generated.xcconfig sets")


if __name__ == "__main__":
    unittest.main()
