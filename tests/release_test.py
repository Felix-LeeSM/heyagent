"""Verify publishing requires a matching release tag and live main."""

import os
import subprocess
import tempfile
import unittest
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[1] / "scripts"
A, B = "a" * 40, "b" * 40


class ReleaseTest(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.root = Path(directory.name).resolve()
        self.env = {"PATH": f"{self.root}:/usr/bin:/bin:/opt/homebrew/bin:/usr/local/bin", "ROOT": str(self.root)}
        self.tool("gh", """
case "$2" in
    */tags/v*) printf '{"object":{"type":"commit","sha":"%s"}}' "$TAG_SHA" ;;
    */heads/main) echo "$MAIN_SHA" ;;
    *) exit 1 ;;
esac
""")

    def tool(self, name, body):
        path = self.root / name
        path.write_text("#!/bin/sh\nset -e\n" + body + "\n")
        path.chmod(0o700)

    def test_promotion_requires_current_main_and_tag(self):
        for tag, main, valid in [(A, A, True), (A, B, False), (B, A, False)]:
            result = subprocess.run(
                ["bash", SCRIPTS / "check-release.sh", "v1.2.3"],
                env={**self.env, "TAG_SHA": tag, "MAIN_SHA": main,
                     "GITHUB_REPOSITORY": "example/app", "GITHUB_SHA": A},
                capture_output=True, timeout=10
            )
            self.assertEqual(result.returncode == 0, valid)


if __name__ == "__main__":
    unittest.main()
