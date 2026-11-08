#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""server.py —— 脚本工作台（可行性原型）

它验证一件事：**页面里写脚本 → 后端真的执行 → 日志实时回到页面**。

三种脚本形态在这里都能看到：
  1. Python 脚本：后端子进程执行，可 import 我们已有的 agov 客户端直接调 MCP。
  2. JavaScript：在浏览器里执行，通过本服务的 /api/mcp 代理调 MCP
     （关键点：token 不出后端。浏览器只带本服务的会话，代理替它加 Bearer）。
  3. 工程文件：每个脚本一个目录（scripts/<名字>/），入口 entry.py，可带 assets。

为什么要一个代理而不是让浏览器直连 MCP：
  · token 不能下发到浏览器（XSS 一次就泄露）
  · 跨域：MCP 在 frpc.api-y.cn，页面在别处，CORS 不通
  · 审计：所有调用都能在后端记一条

只依赖标准库，直接用系统 Python 跑。
    python server.py            → http://127.0.0.1:8690
"""

import json
import os
import queue
import re
import subprocess
import sys
import threading
import time
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import urlparse, parse_qs, unquote

HERE = os.path.dirname(os.path.abspath(__file__))
SCRIPTS = os.path.join(HERE, "scripts")
WEB = os.path.join(HERE, "web")
TOOLS = os.path.dirname(HERE)          # tools/ —— 让脚本能 import agov_shim

TOKEN = os.environ.get("AGOV_TOKEN", "")
MCP_URL = os.environ.get("AGOV_BASE", "https://frpc.api-y.cn") + "/mcp"

RUN_TIMEOUT = int(os.environ.get("AGOV_SCRIPT_TIMEOUT", "60"))
MAX_LOG = 4000                          # 日志条数上限，防刷爆内存

_state_lock = threading.Lock()
_proc = {"p": None, "name": None, "started": 0.0}
_logs = []                              # [(ts, level, text, seq)]
_seq = 0
_cond = threading.Condition()


def log(level, text):
    global _seq
    with _cond:
        _seq += 1
        _logs.append((time.strftime("%H:%M:%S"), level, text, _seq))
        if len(_logs) > MAX_LOG:
            del _logs[:1000]
        _cond.notify_all()


# ------------------------------------------------------------------ 脚本工程
def safe_name(name):
    """只允许字母数字下划线中划线 —— 防止 ../../etc 这类路径穿越。"""
    return re.sub(r"[^0-9A-Za-z_\-\u4e00-\u9fa5]", "", name or "")[:48]


def script_dir(name):
    n = safe_name(name)
    if not n:
        return None
    return os.path.join(SCRIPTS, n)


def list_scripts():
    if not os.path.isdir(SCRIPTS):
        return []
    out = []
    for n in sorted(os.listdir(SCRIPTS)):
        d = os.path.join(SCRIPTS, n)
        if not os.path.isdir(d):
            continue
        entry = os.path.join(d, "entry.py")
        out.append({
            "name": n,
            "files": sorted(os.listdir(d)),
            "size": os.path.getsize(entry) if os.path.exists(entry) else 0,
            "mtime": int(os.path.getmtime(entry)) if os.path.exists(entry) else 0,
        })
    return out


ENTRY_TPL = '''# -*- coding: utf-8 -*-
"""{name} —— 一个脚本工程。

约定：本文件是入口，同目录下可以放素材（图片/配置），运行时工作目录就是这里。
能力都走 MCP，和网页控制台用的是同一套（83 个工具）。可直接 import 现成客户端：
"""
import os
import sys

sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "..", ".."))
import agov_shim as A          # noqa: E402  MCP 客户端（零依赖）


def main():
    dev = A.resolve_device()          # 唯一在线设备；也可写死设备 id
    print("设备:", dev)

    info = A.mcp.call("device_info", device_id=dev)
    print("机型: %s  电量: %s%%  亮屏: %s" % (
        info.get("model"), info.get("battery"), info.get("screenOn")))

    # 想做什么就写什么 —— 下面这些等价于控制台上的操作
    # boxes = A.mcp.call("ocr", device_id=dev)
    # for b in boxes[:5]: print(b["text"], b["cx"], b["cy"])
    # A.mcp.call("tap", device_id=dev, x=0.5, y=0.5)
    print("脚本跑通了")


if __name__ == "__main__":
    main()
'''


# ------------------------------------------------------------------ Python 执行
def run_python(name, args):
    d = script_dir(name)
    if not d or not os.path.isdir(d):
        return False, "脚本工程不存在"
    entry = os.path.join(d, "entry.py")
    if not os.path.exists(entry):
        return False, "缺 entry.py"

    with _state_lock:
        if _proc["p"] and _proc["p"].poll() is None:
            return False, "已有脚本在跑（先停止）"

    env = dict(os.environ)
    env["AGOV_TOKEN"] = TOKEN
    env["PYTHONUNBUFFERED"] = "1"          # 关键：否则日志要等进程结束才出来
    env["PYTHONIOENCODING"] = "utf-8"
    env["PYTHONPATH"] = TOOLS + (os.pathsep + env["PYTHONPATH"] if env.get("PYTHONPATH") else "")

    cmd = [sys.executable, "-u", entry] + list(args or [])
    log("info", "▶ 运行 %s" % name)
    log("dim", "$ " + os.path.basename(sys.executable) + " -u entry.py " + " ".join(args or []))

    try:
        p = subprocess.Popen(
            cmd, cwd=d, env=env,
            stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
            text=True, encoding="utf-8", errors="replace", bufsize=1,
        )
    except Exception as e:
        log("err", "启动失败: %s" % e)
        return False, str(e)

    with _state_lock:
        _proc.update({"p": p, "name": name, "started": time.time()})

    def pump():
        try:
            for line in p.stdout:
                line = line.rstrip("\n")
                bad = ("Traceback" in line) or ("Error" in line) or line.startswith("  File ")
                level = "err" if bad else "info"
                log(level, line)
        finally:
            rc = p.wait()
            log("ok" if rc == 0 else "err", "■ 结束 %s (退出码 %s, 用时 %.1fs)"
                % (name, rc, time.time() - _proc["started"]))
            with _state_lock:
                _proc.update({"p": None, "name": None, "started": 0.0})

    threading.Thread(target=pump, daemon=True).start()

    # 看门狗：超时就杀，避免脚本把机器占死
    def watchdog():
        deadline = time.time() + RUN_TIMEOUT
        while time.time() < deadline:
            if p.poll() is not None:
                return
            time.sleep(0.5)
        if p.poll() is None:
            log("err", "⏱ 超时 %d 秒，强制结束" % RUN_TIMEOUT)
            try:
                p.kill()
            except Exception:
                pass

    threading.Thread(target=watchdog, daemon=True).start()
    return True, "started"


def stop_python():
    with _state_lock:
        p = _proc["p"]
    if not p or p.poll() is not None:
        return False, "没有在跑的脚本"
    log("warn", "用户手动停止")
    try:
        p.kill()
    except Exception as e:
        return False, str(e)
    return True, "killed"


# ------------------------------------------------------------------ MCP 代理
def mcp_proxy(payload):
    """浏览器 → 本服务 → MCP。token 只在后端出现。"""
    if not TOKEN:
        return 500, {"error": "服务端没配 AGOV_TOKEN"}
    req = urllib.request.Request(MCP_URL, data=json.dumps(payload).encode(), method="POST")
    req.add_header("Authorization", "Bearer " + TOKEN)
    req.add_header("Content-Type", "application/json")
    req.add_header("Accept", "application/json, text/event-stream")
    try:
        with urllib.request.urlopen(req, timeout=60) as r:
            raw = r.read().decode("utf-8", "replace")
    except urllib.error.HTTPError as e:
        return e.code, {"error": e.read().decode("utf-8", "replace")[:500]}
    except Exception as e:
        return 502, {"error": str(e)}
    for line in raw.splitlines():          # 服务端可能以 SSE 返回
        if line.startswith("data: "):
            raw = line[6:]
            break
    try:
        return 200, json.loads(raw)
    except Exception:
        return 200, {"raw": raw[:2000]}


# ------------------------------------------------------------------ HTTP
class H(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, *a):
        pass

    def _send(self, code, body, ctype="application/json; charset=utf-8"):
        if isinstance(body, str):
            body = body.encode("utf-8")
        self.send_response(code)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Cache-Control", "no-store")
        self.end_headers()
        try:
            self.wfile.write(body)
        except Exception:
            pass

    def _json(self, obj, code=200):
        self._send(code, json.dumps(obj, ensure_ascii=False))

    def _body(self):
        n = int(self.headers.get("Content-Length") or 0)
        if n <= 0:
            return {}
        try:
            return json.loads(self.rfile.read(n).decode("utf-8"))
        except Exception:
            return {}

    # ---------------- GET
    def do_GET(self):
        u = urlparse(self.path)
        q = parse_qs(u.query)
        if u.path in ("/", "/index.html"):
            p = os.path.join(WEB, "index.html")
            if not os.path.exists(p):
                return self._send(500, "缺 web/index.html", "text/plain; charset=utf-8")
            with open(p, "rb") as f:
                return self._send(200, f.read(), "text/html; charset=utf-8")
        if u.path == "/api/scripts":
            return self._json({"scripts": list_scripts()})
        if u.path == "/api/script":
            name = (q.get("name") or [""])[0]
            d = script_dir(unquote(name))
            if not d:
                return self._json({"error": "名字不合法"}, 400)
            entry = os.path.join(d, "entry.py")
            if not os.path.exists(entry):
                return self._json({"error": "不存在"}, 404)
            with open(entry, "r", encoding="utf-8") as f:
                return self._json({"name": safe_name(name), "content": f.read()})
        if u.path == "/api/state":
            with _state_lock:
                running = bool(_proc["p"] and _proc["p"].poll() is None)
                name = _proc["name"]
                started = _proc["started"]
            return self._json({"running": running, "name": name,
                               "elapsed": int(time.time() - started) if running else 0,
                               "timeout": RUN_TIMEOUT})
        if u.path == "/api/logs":
            return self._sse()
        return self._send(404, "not found", "text/plain; charset=utf-8")

    # ---------------- POST
    def do_POST(self):
        u = urlparse(self.path)
        b = self._body()
        if u.path == "/api/script":
            name = safe_name(b.get("name"))
            if not name:
                return self._json({"error": "名字不合法"}, 400)
            d = os.path.join(SCRIPTS, name)
            os.makedirs(d, exist_ok=True)
            with open(os.path.join(d, "entry.py"), "w", encoding="utf-8") as f:
                f.write(b.get("content") or "")
            log("info", "已保存脚本 %s" % name)
            return self._json({"ok": True, "name": name})
        if u.path == "/api/new":
            name = safe_name(b.get("name"))
            if not name:
                return self._json({"error": "名字不合法"}, 400)
            d = os.path.join(SCRIPTS, name)
            if os.path.exists(d):
                return self._json({"error": "同名工程已存在"}, 400)
            os.makedirs(d, exist_ok=True)
            with open(os.path.join(d, "entry.py"), "w", encoding="utf-8") as f:
                f.write(ENTRY_TPL.format(name=name))
            return self._json({"ok": True, "name": name})
        if u.path == "/api/run":
            ok, msg = run_python(b.get("name"), b.get("args") or [])
            return self._json({"ok": ok, "msg": msg})
        if u.path == "/api/stop":
            ok, msg = stop_python()
            return self._json({"ok": ok, "msg": msg})
        if u.path == "/api/mcp":
            code, obj = mcp_proxy(b)
            return self._json(obj, code)
        return self._send(404, "not found", "text/plain; charset=utf-8")

    # ---------------- SSE
    def _sse(self):
        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream; charset=utf-8")
        self.send_header("Cache-Control", "no-store")
        self.send_header("Connection", "keep-alive")
        self.end_headers()
        last = 0
        with _cond:
            backlog = list(_logs[-200:])
        try:
            for ts, lv, tx, sq in backlog:
                self.wfile.write(("data: %s\n\n" % json.dumps(
                    {"ts": ts, "level": lv, "text": tx, "seq": sq}, ensure_ascii=False)).encode())
                last = sq
            self.wfile.flush()
        except Exception:
            return
        while True:
            with _cond:
                _cond.wait(timeout=15)
                new = [x for x in _logs if x[3] > last]
            try:
                if not new:
                    self.wfile.write(b": ping\n\n")
                for ts, lv, tx, sq in new:
                    self.wfile.write(("data: %s\n\n" % json.dumps(
                        {"ts": ts, "level": lv, "text": tx, "seq": sq}, ensure_ascii=False)).encode())
                    last = sq
                self.wfile.flush()
            except Exception:
                return


def main():
    port = int(os.environ.get("AGOV_PAD_PORT", "8690"))
    os.makedirs(SCRIPTS, exist_ok=True)
    if not TOKEN:
        print("!! 没设 AGOV_TOKEN，Python 脚本和 JS 代理都会失败")
    print("脚本工作台: http://127.0.0.1:%d" % port)
    print("脚本目录  : %s" % SCRIPTS)
    print("MCP       : %s" % MCP_URL)
    ThreadingHTTPServer(("127.0.0.1", port), H).serve_forever()


if __name__ == "__main__":
    main()
