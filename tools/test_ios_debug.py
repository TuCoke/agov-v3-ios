"""Run workstation checks: python test_ios_debug.py. No iPhone is required."""
import json
from pathlib import Path
import subprocess
import unittest
from unittest.mock import patch

page = Path(__file__).with_name("ios-debug-pmd3.html")
ns = {"__name__": "debug_test"}
exec(compile(page.read_text(encoding="utf-8").split("\n", 1)[1], str(page), "exec"), ns)


class DebugPageTests(unittest.TestCase):
    def setUp(self):
        self.request = {"udid": "abcde-12345", "bundle": "dev.gomaton.script",
                        "case": "h264", "run": "1" * 32}

    def test_sdk_launch_and_result(self):
        def command(args, timeout):
            if args[0] == "developer":
                self.assertIn("AGOV_SDK_CASE=h264", args)
                self.assertIn("AGOV_DEVICE_RUN=" + self.request["run"], args)
            else:
                self.assertIn("tmp/sdk-" + self.request["run"] + ".json", args)
                Path(args[-1]).write_text(json.dumps({"case":"h264","status":"PASS"}))
            return subprocess.CompletedProcess(args, 0, "", "")
        with patch.dict(ns, pmd=command):
            self.assertTrue(ns["probe_request"]("probe", self.request)["started"])
            self.assertEqual(ns["probe_request"]("result", self.request)["status"], "PASS")

    def test_no_device_result_is_pending(self):
        with patch.dict(ns, pmd=lambda *args, **kwargs: subprocess.CompletedProcess([], 1, "", "missing")):
            self.assertTrue(ns["probe_request"]("result", self.request)["pending"])

    def test_invalid_run(self):
        with self.assertRaises(ValueError):
            ns["probe_request"]("result", dict(self.request, run="../old"))

    def test_preview(self):
        def screenshot(args, timeout):
            self.assertIn("screenshot", args)
            Path(args[-1]).write_bytes(b"png")
            return subprocess.CompletedProcess(args, 0, "", "")
        with patch.dict(ns, pmd=screenshot):
            self.assertEqual(ns["probe_request"]("screen", self.request)["png"], "cG5n")


if __name__ == "__main__":
    unittest.main()
