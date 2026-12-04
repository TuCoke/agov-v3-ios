"""Run workstation checks: python test_ios_debug.py. No iPhone is required."""
import argparse
import base64
import json
import secrets
import sys
import time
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
            elif "sdk-trace-" not in str(args):
                self.assertIn("tmp/sdk-" + self.request["run"] + ".json", args)
                Path(args[-1]).write_text(json.dumps({"case":"h264","status":"PASS"}))
            return subprocess.CompletedProcess(args, 0, "", "")
        with patch.dict(ns, pmd=command), patch.object(ns["live"],"evidence",side_effect=[b'{"case":"h264","status":"PASS"}',b"log"]):
            self.assertTrue(ns["probe_request"]("probe", self.request)["started"])
            self.assertEqual(ns["probe_request"]("result", self.request)["status"], "PASS")

    def test_no_device_result_is_pending(self):
        with patch.object(ns["live"],"evidence",return_value=None):
            self.assertTrue(ns["probe_request"]("result", self.request)["pending"])

    def test_resigned_app_and_denied_container(self):
        reply=subprocess.CompletedProcess([],0,json.dumps({"new.bundle":{"CFBundleExecutable":"AGScript"}}),"")
        with patch.dict(ns,pmd=lambda *a,**kw:reply):
            self.assertEqual(ns["resolve_install"]("12345678","dev.gomaton.script"),"new.bundle")
        for case in ns["CASES"]:
            reply=json.dumps(dict(case=case,status="FAIL",error="fixture failure")).encode()
            state=dict(error="",count=0,done=True)
            with patch.dict(ns["live"].sessions,{self.request["run"]:state}), patch.object(ns["live"],"evidence",side_effect=[reply,b"trace"]), patch.dict(ns,pmd=lambda *a,**kw:self.fail("unexpected container read")):
                result=ns["probe_request"]("result",dict(self.request,case=case))
                self.assertEqual(result["status"],"FAIL")
                self.assertEqual(result["log"],"trace")

    def test_interactive_usb_commands(self):
        import socket
        import threading
        sender, receiver = socket.socketpair()
        state = dict(uid=self.request["udid"], interactive=True, done=False, sock=sender, lock=threading.Lock())
        run = self.request["run"]
        with sender, receiver, receiver.makefile("rb") as wire, patch.dict(ns["live"].sessions, {run:state}):
            for phase in ("down", "move", "up", "stop"):
                args = dict(self.request,phase=phase,x=.25,y=.75,width=720,height=400)
                self.assertTrue(ns["probe_request"]("control",args)["sent"])
                event = json.loads(wire.readline())
                self.assertEqual(event["Phase"],phase)
                if phase != "stop":
                    self.assertEqual((event["X"],event["Y"],event["Width"],event["Height"]),(.25,.75,720,400))
            for bad in (dict(x=2),dict(udid="deadbeef"),dict(phase="unknown")):
                with self.assertRaises(ValueError):
                    ns["probe_request"]("control",dict(args,**({"phase":"down"}|bad)))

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


def device_suite():
    parser = argparse.ArgumentParser(description="Windows USB iPhone SDK 验收")
    parser.add_argument("--device", action="store_true")
    parser.add_argument("--udid")
    parser.add_argument("--bundle", default="dev.gomaton.script")
    parser.add_argument("--output", type=Path, default=Path("ios-evidence"))
    parser.add_argument("--case",choices=ns["CASES"])
    parser.add_argument("--target",default="")
    parser.add_argument("--process",default="")
    parser.add_argument("--marker",default="")
    args = parser.parse_args()
    devices = ns["devices"]()
    targets = [d for d in devices if not args.udid or d["udid"] == args.udid]
    if len(targets) != 1:
        parser.error("请连接一台已信任的 iPhone，或通过 --udid 选择设备")
    device = targets[0]
    args.bundle=ns["resolve_install"](device["udid"],args.bundle)
    print("验收 App:",args.bundle,flush=True)
    out = args.output / (time.strftime("%Y%m%d-%H%M%S") + "-" + secrets.token_hex(3))
    out.mkdir(parents=True)
    report = {"model":device["model"], "ios":device["version"], "bundle":args.bundle,
              "results":[{"case":name, "status":"NOT RUN"} for name in ([args.case] if args.case else ns["CASES"])]}
    for row in report["results"]:
        case = row["case"]
        params = dict(udid=device["udid"], bundle=args.bundle, case=case,target=args.target,process=args.process,marker=args.marker, run=secrets.token_hex(16))
        row["run"]=params["run"]
        try:
            ns["probe_request"]("probe",params)
            print("Running",case,flush=True)
            deadline = time.monotonic()+75
            while True:
                if case=="live-h264":
                    view=ns["probe_request"]("live",params)
                    if view["jpeg"]:(out/"live-latest.jpg").write_bytes(base64.b64decode(view["jpeg"]))
                result = ns["probe_request"]("result",params)
                if not result.get("pending"):
                    row.update(result)
                    if row.get("log"):(out/(case+".log")).write_text(row["log"],encoding="utf8")
                    break
                if time.monotonic() >= deadline:
                    raise TimeoutError("没有设备结果，请检查验收 IPA 和 USB 回执端口。"+result["detail"])
                time.sleep(2)
            if case in ("h264","live-h264") and row["status"]=="PASS":
                clip=ns["probe_request"]("record" if case=="live-h264" else "clip",params)
                if "video" not in clip:
                    raise ValueError("设备录像未取回")
                (out / ("sdk.mp4" if clip["mime"]=="video/mp4" else case+".h264")).write_bytes(base64.b64decode(clip["video"]))
        except (ImportError, ValueError, OSError, RuntimeError, subprocess.SubprocessError) as exc:
            row.update(status="ERROR", error=str(exc))
            if isinstance(exc,PermissionError):break
        finally:
            (out/"report.json").write_text(json.dumps(report,ensure_ascii=False,indent=2),encoding="utf-8")
            print(case,row["status"],row.get("error",""),flush=True)

    try:
        coverage=ns["coverage_report"](dict(udid=device["udid"],bundle=args.bundle,runs=[r["run"] for r in report["results"] if "run" in r]))
        (out/"sdk-api-coverage.csv").write_text(coverage["csv"],encoding="utf-8-sig")
        report["missingCoverage"]=coverage["missingRuns"]
    except (ValueError,OSError,subprocess.SubprocessError) as exc:
        report["coverageError"]=str(exc)
    (out/"report.json").write_text(json.dumps(report,ensure_ascii=False,indent=2),encoding="utf-8")
    print(out.resolve())
    return int(any(r["status"]!="PASS" for r in report["results"]))


if __name__ == "__main__":
    if "--device" in sys.argv:
        sys.exit(device_suite())
    unittest.main()
