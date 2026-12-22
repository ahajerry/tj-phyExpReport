import json
import os
import tempfile
import unittest
from unittest.mock import patch

import pull


class Deployment(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.addCleanup(os.chdir, os.getcwd())
        os.chdir(tmp.name)

    def test_digest(self):
        sha = "a" * 40
        digest = "sha256:" + "b" * 64
        run = {"id": 2, "head_sha": sha, "head_branch": "main", "event": "push", "conclusion": "success"}
        jobs = {"jobs": [{"name": "deploy " + digest, "conclusion": "success"}]}
        with patch.object(pull, "api", side_effect=[{"workflow_runs": [run]}, jobs]):
            self.assertEqual(pull.candidate(sha, 2), pull.IMAGE + "@" + digest)
        with patch.object(pull, "api", return_value={"workflow_runs": [run]}):
            self.assertIsNone(pull.candidate(sha, 3))
        for change in ({"head_sha": "c" * 40}, {"event": "pull_request"}, {"conclusion": "failure"}):
            with patch.object(pull, "api", return_value={"workflow_runs": [run | change]}):
                self.assertIsNone(pull.candidate(sha))
        jobs["jobs"][0]["name"] = "deploy latest"
        with patch.object(pull, "api", side_effect=[{"workflow_runs": [run]}, jobs]):
            with self.assertRaises(RuntimeError):
                pull.candidate(sha)

    def test_notification(self):
        sha = "a" * 40
        self.assertEqual(pull.notification(f"deploy {sha} 42"), (sha, 42))
        for cmd in ("", "bash", f"deploy {sha} 0", f"deploy {sha} 42\n", f"deploy {sha} 42; ls",
                    "deploy main 42", f"deploy {sha} 1 extra"):
            with self.assertRaises(ValueError):
                pull.notification(cmd)
        with patch.object(pull, "head", return_value="b" * 40), patch.object(pull, "current") as current:
            pull.deploy(sha, 42)
            current.assert_not_called()
        with patch.object(pull, "head", return_value=sha), patch.object(pull, "current"), \
             patch.object(pull, "revision", return_value="old"), patch.object(pull, "candidate", return_value=None):
            with self.assertRaisesRegex(RuntimeError, "no matching"):
                pull.deploy(sha, 42)
        pull.PENDING.touch()
        with self.assertRaisesRegex(RuntimeError, "recover"):
            pull.deploy(sha, 42)

    def test_switch(self):
        for case in ("advanced", "busy", "rollback", "success"):
            with self.subTest(case=case), patch.multiple(
                pull, current=lambda: "old", revision=lambda _: "prior",
                inspect=lambda *_: "previous", candidate=lambda *_: "new",
                preflight=lambda *_: None, base=lambda _: "url",
                api=lambda _: {"status": "ahead"}, drain=lambda *_: None,
                queue_empty=lambda _: case != "busy",
            ), patch.object(pull, "head", side_effect=["sha", "next" if case == "advanced" else "sha"]), \
                 patch.object(pull, "probe", side_effect=["open", "ready"]), \
                 patch.object(pull, "reopen") as reopen, patch.object(pull, "switch") as switch:
                pull.PAUSE.unlink(missing_ok=True)
                if case == "rollback":
                    switch.side_effect = [RuntimeError("unhealthy"), None]
                if case in ("rollback", "busy"):
                    with self.assertRaises(RuntimeError):
                        pull.deploy()
                else:
                    pull.deploy()
                self.assertTrue(reopen.called)
                self.assertFalse(pull.PENDING.exists())
                self.assertEqual(pull.PAUSE.exists(), case == "rollback")
                if case == "rollback":
                    self.assertEqual(switch.call_count, 2)
                    switch.assert_called_with("previous", "open")
                elif case == "success":
                    switch.assert_called_once_with("new", "open")
                    self.assertEqual(json.loads(pull.Path("cd.previous").read_text())["ref"], "previous")
                else:
                    switch.assert_not_called()

    def test_wait_for_inflight_and_queue(self):
        with patch.object(pull, "base"), patch.object(pull, "docker"), patch.object(pull.time, "sleep"), \
             patch.object(pull, "probe", side_effect=["waiting", "ready", "ready"]) as probe, \
             patch.object(pull, "queue_empty", side_effect=[False, True]) as empty:
            pull.drain("old", False)
            self.assertEqual((probe.call_count, empty.call_count), (3, 2))
