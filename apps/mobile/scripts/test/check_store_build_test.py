import os
import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).resolve().parent.parent / "check-store-build.sh"
TAG = "mobile-v0.1.0"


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

    def check(self, tag=TAG):
        return subprocess.run(
            ["bash", str(self.app / "scripts/check-store-build.sh"), tag],
            capture_output=True,
            text=True,
            check=False,
        )

    def assert_refused(self, text, tag=TAG):
        result = self.check(tag)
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


if __name__ == "__main__":
    unittest.main()
