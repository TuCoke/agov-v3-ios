#!/usr/bin/env python3
"""只读采集线上投屏诊断，不重启服务、不修改运行参数。"""
import argparse
import datetime
import hashlib
import json
import pathlib
import re
import subprocess
import time
import urllib.request


def run(args):
    try:
        result = subprocess.run(args, capture_output=True, text=True, timeout=6)
        return result.stdout + result.stderr
    except Exception as exc:
        return "采集失败: " + str(exc)


def sanitize(value):
    # 不保存启动令牌、授权头、连接串等敏感信息。
    value = re.sub(r"(?i)(authorization|password|passwd|secret|token|dsn)(\s*[:=]\s*)\S+", r"\1\2[REDACTED]", value)
    value = re.sub(r"(?i)Bearer\s+\S+", "Bearer [REDACTED]", value)
    return value


def fetch(url):
    try:
        started = time.monotonic()
        with urllib.request.urlopen(url, timeout=4) as response:
            return response.status, round((time.monotonic() - started) * 1000, 2), response.read(8 * 1024 * 1024).decode("utf-8", "replace")
    except Exception as exc:
        return None, None, str(exc)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--duration", type=int, default=180)
    parser.add_argument("--interval", type=int, default=5)
    parser.add_argument("--service", default="autogo-server.service")
    parser.add_argument("--output", required=True)
    args = parser.parse_args()
    if not 5 <= args.duration <= 900 or not 2 <= args.interval <= 60:
        parser.error("duration 需要在 5~900 秒；interval 需要在 2~60 秒")
    out = pathlib.Path(args.output)
    out.mkdir(mode=0o700, parents=True, exist_ok=False)
    since = datetime.datetime.now(datetime.timezone.utc) - datetime.timedelta(minutes=5)
    metadata = run(["systemctl", "show", args.service, "--property=MainPID,ActiveState,SubState,NRestarts,ExecMainStartTimestamp"])
    metadata += "\nserver_time_utc=" + datetime.datetime.now(datetime.timezone.utc).isoformat() + "\n"
    pid_match = re.search(r"(?m)^MainPID=(\d+)$", metadata)
    if pid_match and pid_match.group(1) != "0":
        try:
            binary = pathlib.Path("/proc") / pid_match.group(1) / "exe"
            metadata += "binary_sha256=" + hashlib.sha256(binary.read_bytes()).hexdigest() + "\n"
        except OSError as exc:
            metadata += "binary_sha256_error=" + str(exc) + "\n"
    (out / "service.txt").write_text(metadata, encoding="utf-8")
    # 保存真正被引用的前端资源指纹，不能根据文件名断定版本相同。
    entry = pathlib.Path("/opt/autogo-server/web/console/index.html")
    assets = {}
    if entry.exists():
        for ref in re.findall(r'(?:src|href)="([^"]+)"', entry.read_text()):
            path = pathlib.Path("/opt/autogo-server/web") / ref.lstrip("/")
            if path.is_file():
                assets[ref] = {"sha256": hashlib.sha256(path.read_bytes()).hexdigest(), "bytes": path.stat().st_size}
    (out / "assets.json").write_text(json.dumps(assets, ensure_ascii=False, indent=2), encoding="utf-8")
    started = time.monotonic()
    index = 0
    with (out / "samples.jsonl").open("w", encoding="utf-8", buffering=1) as stream:
        while time.monotonic() - started < args.duration:
            stamp = datetime.datetime.now(datetime.timezone.utc).isoformat()
            pid = run(["systemctl", "show", args.service, "--property=MainPID", "--value"]).strip()
            _, _, stacks = fetch("http://127.0.0.1:9099/debug/pprof/goroutine?debug=2")
            blocks = stacks.split("\n\n")
            counts = {
                "goroutines": sum(b.startswith("goroutine ") for b in blocks),
                "turn_tcp_write": sum("STUNConn).WriteTo" in b and ("rwlock" in b or "IO wait" in b) for b in blocks),
                "nack_resend": sum("resendPackets" in b for b in blocks),
                "media_rtp_read": sum("HandleAgentOffer.func" in b and "ReadRTP" in b for b in blocks),
                "media_rtp_write": sum("HandleAgentOffer.func" in b and "WriteRTP" in b for b in blocks),
                "input_db_wait": sum("SendInput" in b and "sqlstore.(*DB).OwnerOf" in b for b in blocks),
            }
            status, elapsed, _ = fetch("http://127.0.0.1:9091/healthz")
            sample = {"time_utc": stamp, "elapsed_s": round(time.monotonic() - started, 2), "pid": pid, "health_status": status, "health_ms": elapsed, **counts}
            stream.write(json.dumps(sample, ensure_ascii=False) + "\n")
            details = [json.dumps(sample), "\n--- goroutines ---\n", stacks,
                       "\n--- service TCP queues ---\n", run(["ss", "-tinp"]),
                       "\n--- process ---\n", run(["ps", "-p", pid, "-o", "pid,etimes,pcpu,pmem,rss,nlwp,stat"]),
                       "\n--- memory ---\n", run(["cat", "/proc/meminfo"]),
                       "\n--- host counters ---\n", run(["cat", "/proc/stat", "/proc/vmstat", "/proc/net/dev"])]
            (out / ("sample-%04d.txt" % index)).write_text(sanitize("".join(details)), encoding="utf-8")
            print(json.dumps(sample), flush=True)
            index += 1
            remaining = args.duration - (time.monotonic() - started)
            if remaining > 0:
                time.sleep(min(args.interval, remaining))
    journal = run(["journalctl", "-u", args.service, "--since", since.strftime("%Y-%m-%d %H:%M:%S UTC"), "--no-pager", "-o", "short-iso-precise"])
    # 只保存诊断主题，排除可能带有完整业务参数的普通日志。
    lines = [line for line in journal.splitlines() if re.search(r"webrtc|rtp|ice |turn|video|投屏|连接|timeout|i/o timeout|panic|断开|转发速率|下发 触摸|下发 按键", line, re.I)]
    (out / "service-media.log").write_text(sanitize("\n".join(lines)), encoding="utf-8")
    (out / "README.txt").write_text("时间为 UTC。goroutine 快照中的等待可能正常；TCP 队列需连续增长才能作为拥塞证据。RTP 包数不是帧数。服务端采样不能证明浏览器解码、绘制延迟，也不包含手机触摸到浏览器显示的端到端延迟。process pcpu 是进程生命周期平均值；区间负载请比较原始主机计数器。\n", encoding="utf-8")
    print("DONE " + str(out), flush=True)


if __name__ == "__main__":
    main()
