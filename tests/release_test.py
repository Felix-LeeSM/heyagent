"""Exercise release gates and host recovery without a registry or SSH server."""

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
        self.tool("flock", 'test -z "$BUSY"')
        self.tool("ss", 'echo "$PORTS"')
        self.tool("sleep", "exit 0")
        self.tool("docker", """
if [ "$1" = ps ]; then exit 0; fi
while [ "$1" != -f ]; do shift; done
dir=$(dirname "$2")
case "$3" in
    pull) test -z "$PULL_FAIL" ;;
    up) cat "$dir/revision" > "$ROOT/live" ;;
    down) rm -f "$ROOT/live" ;;
    config) exit 0 ;;
    *) exit 1 ;;
esac
""")
        self.tool("curl", """
sha=$(cat "$ROOT/live")
if [ "$sha" = "$BAD" ]; then sha=wrong; fi
case "$*" in
    *healthz*) printf '%s:%s' "${STATUS:-200}" "$sha" ;;
    *) printf '<h1>Hey Agent</h1>\n200' ;;
esac
""")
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

    def rollout(self, sha, **overrides):
        path = self.root / "releases" / f"release.{sha}"
        path.mkdir(parents=True, exist_ok=True)
        (path / ".env").touch()
        (path / "revision").write_text(sha + "\n")
        return subprocess.run(
            ["bash", SCRIPTS / "rollout.sh"], cwd=path,
            env={**self.env, **overrides}, capture_output=True, timeout=10
        ).returncode

    def test_promotion_requires_current_main_and_tag(self):
        for tag, main, valid in [(A, A, True), (A, B, False), (B, A, False)]:
            result = subprocess.run(
                ["bash", SCRIPTS / "check-release.sh", "v1.2.3"],
                env={**self.env, "TAG_SHA": tag, "MAIN_SHA": main,
                     "GITHUB_REPOSITORY": "example/app", "GITHUB_SHA": A},
                capture_output=True, timeout=10
            )
            self.assertEqual(result.returncode == 0, valid)

    def test_connection_probe_never_sends_release_or_credentials(self):
        self.tool("ssh", """
case "$*" in
  *StrictHostKeyChecking=yes*deploy@192.0.2.1*) ;;
  *) exit 2 ;;
esac
test -z "$DEPLOY_SSH_KEY$DEPLOY_KNOWN_HOSTS"
test -z "$(cat)"
case "$*" in *rollout.sh*|*synthetic-key*) exit 2 ;; esac
exit "$RESULT"
""")
        env = {**self.env, "DEPLOY_USER": "deploy", "DEPLOY_HOST": "192.0.2.1",
               "DEPLOY_SSH_KEY": "synthetic-key", "DEPLOY_KNOWN_HOSTS": "synthetic-pin"}
        for code in ("0", "255"):
            result = subprocess.run(
                ["bash", SCRIPTS / "deploy.sh", "--check"],
                env={**env, "RESULT": code}, input=b"", capture_output=True, timeout=10
            )
            self.assertEqual(result.returncode, int(code))
            self.assertNotIn(b"synthetic-", result.stdout + result.stderr)

    def test_readiness_checks_runtime_dns_and_first_deployment_ports(self):
        self.tool("ssh", """
for command do :; done
cd "$ROOT"
printf '%s' "$command" | sed 's|cd /opt/heyagent|cd .|' | sh
""")
        self.tool("uname", "echo aarch64")
        self.tool("docker", 'if [ "$1" = compose ]; then echo --wait-timeout; fi')
        self.tool("curl", 'echo "curl ${VERSION:-7.84.0} test"')
        self.tool("dig", 'echo "${DNS:-192.0.2.1}"')
        env = {**self.env, "DEPLOY_USER": "deploy", "DEPLOY_HOST": "192.0.2.1",
               "DEPLOY_SSH_KEY": "synthetic-key", "DEPLOY_KNOWN_HOSTS": "synthetic-pin"}

        def ready(**overrides):
            return subprocess.run(
                ["bash", SCRIPTS / "deploy.sh", "--ready"],
                env={**env, **overrides}, capture_output=True, timeout=10
            ).returncode == 0

        self.assertTrue(ready())
        self.assertFalse(ready(VERSION="7.81.0"))
        self.assertFalse(ready(DNS="192.0.2.2"))
        self.assertFalse(ready(PORTS="occupied"))
        (self.root / "current").write_text("existing")
        self.assertTrue(ready(PORTS="occupied", VERSION="8.5.0"))

    def test_first_deployment_fails_closed(self):
        for env in ({"PORTS": "occupied"}, {"BUSY": "1"}, {"BAD": A}, {"STATUS": "302"}):
            self.assertNotEqual(self.rollout(A, **env), 0)
            self.assertFalse((self.root / "live").exists())
            self.assertFalse((self.root / "current").exists())

    def test_failed_update_preserves_last_success(self):
        self.assertEqual(self.rollout(A), 0)
        current = self.root / "current"
        first = current.read_text()
        for env in ({"PULL_FAIL": "1"}, {"BAD": B}):
            self.assertNotEqual(self.rollout(B, **env), 0)
            self.assertEqual((self.root / "live").read_text().strip(), A)
            self.assertEqual(current.read_text(), first)
            self.assertFalse((self.root / "pending").exists())
        self.assertEqual(self.rollout(B), 0)
        self.assertEqual((self.root / "live").read_text().strip(), B)

    def test_failed_recovery_blocks_next_update(self):
        self.assertEqual(self.rollout(A), 0)
        self.assertNotEqual(self.rollout(B, STATUS="503"), 0)
        self.assertTrue((self.root / "pending").exists())
        self.assertNotEqual(self.rollout(B), 0)


if __name__ == "__main__":
    unittest.main()
