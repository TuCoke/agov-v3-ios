#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""server.py —— 抢福袋本地控制台（零依赖，只用标准库）。

启动：  python server.py
打开：  http://127.0.0.1:8688

它做四件事：
  1. 提供本地 HTML 页面（web/index.html）
  2. 把页面上的按钮转成引擎动作（开始/停止/读状态/上传模板）
  3. 用 SSE 把引擎日志实时推给页面（不轮询、不刷新）
  4. 配置读写 config.json（评论文案、区域、阈值、关键词）

为什么不用它们的 Tkinter 界面：那套要在电脑上装 Python + 一堆依赖，
而且日志只能滚动在本地窗口里。这里浏览器打开就能看，手机在另一个城市也一样。
"""

import json
import os
import sys
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import urlparse

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.dirname(HERE))  # tools/
import agov_shim as A          # noqa: E402
import engine as E             # noqa: E402

WEB = os.path.join(HERE, "web")
TPL_DIR = os.path.join(HERE, "templates")
CFG_PATH = os.path.join(HERE, "config.json")

DEFAULT_CFG = {
    "device": "",
    "templates": [],
    "region": [0.0, 0.08, 0.30, 0.22],
    # 默认 0.8：真机实测"同款但不同直播间"的福袋图标，分数落在 0.82~0.84；
    # 0.85 会把它们全挡在门外（看着像"找不到"，其实是阈值卡太紧）。
    # 真误匹配要防的话，靠"限定左上角区域"比提阈值有效得多。
    "thresh": 0.8,
    "every_ms": 200,
    "find_timeout_sec": 20,
    "idle_gap_sec": 2,
    "max_rounds": 0,
    "do_comment": True,
    "do_fans": False,
    "comments": ["主播加油", "来看看", "支持一下"],
    "want_keywords": [],
    "skip_keywords": ["券", "优惠", "红包", "钻石", "抖币", "会员", "积分"],
}

_state_lock = threading.Lock()
_state = {"running": False, "engine": None, "thread": None}
_logs = []            # [(ts, level, text)]
_log_seq = 0
_log_cond = threading.Condition()


def load_cfg():
    cfg = dict(DEFAULT_CFG)
    if os.path.exists(CFG_PATH):
        try:
            with open(CFG_PATH, "r", encoding="utf-8") as f:
                cfg.update(json.load(f) or {})
        except Exception:
            pass
    return cfg


def save_cfg(cfg):
    with open(CFG_PATH, "w", encoding="utf-8") as f:
        json.dump(cfg, f, ensure_ascii=False, indent=2)


def log(level, text):
    global _log_seq
    with _log_cond:
        _log_seq += 1
        _logs.append((time.strftime("%H:%M:%S"), level, text, _log_seq))
        if len(_logs) > 2000:
            del _logs[:500]
        _log_cond.notify_all()


def list_templates():
    if not os.path.isdir(TPL_DIR):
        return []
    out = []
    for n in sorted(os.listdir(TPL_DIR)):
        if n.lower().endswith((".png", ".jpg", ".jpeg")):
            p = os.path.join(TPL_DIR, n)
            out.append({"name": n, "size": os.path.getsize(p)})
    return out


class Handler(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, *a):
        pass  # 静音：默认会把每个请求打到控制台，太吵

    # ---------------- helpers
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

    def _read_json(self):
        n = int(self.headers.get("Content-Length") or 0)
        if n <= 0:
            return {}
        try:
            return json.loads(self.rfile.read(n).decode("utf-8"))
        except Exception:
            return {}

    # ---------------- routes
    def do_GET(self):
        path = urlparse(self.path).path
        if path in ("/", "/index.html"):
            p = os.path.join(WEB, "index.html")
            if not os.path.exists(p):
                return self._send(500, "缺少 web/index.html", "text/plain; charset=utf-8")
            with open(p, "rb") as f:
                return self._send(200, f.read(), "text/html; charset=utf-8")

        if path == "/api/config":
            return self._json(load_cfg())

        if path == "/api/templates":
            return self._json({"templates": list_templates()})

        if path == "/api/devices":
            try:
                devs = A.mcp.call("list_devices")
            except Exception as e:
                return self._json({"ok": False, "error": str(e), "devices": []})
            return self._json({"ok": True, "devices": devs if isinstance(devs, list) else []})

        if path == "/api/status":
            with _state_lock:
                eng = _state["engine"]
                running = _state["running"]
            st = {}
            if eng is not None:
                s = eng.stats
                st = {"found": s.found, "participated": s.participated, "already": s.already,
                      "unable": s.unable, "unknown": s.unknown, "skipped": s.skipped,
                      "rounds": s.rounds, "rewards": s.rewards,
                      "elapsed": int(time.time() - s.started_at) if s.started_at else 0}
            return self._json({"running": running, "stats": st})

        if path == "/api/events":
            return self._sse()

        return self._send(404, "not found", "text/plain; charset=utf-8")

    def do_POST(self):
        path = urlparse(self.path).path
        body = self._read_json()

        if path == "/api/config":
            cfg = load_cfg()
            cfg.update(body or {})
            save_cfg(cfg)
            return self._json({"ok": True})

        if path == "/api/template":
            # 页面传 base64 PNG，落到 templates/
            name = (body.get("name") or "").strip() or ("tpl-%d.png" % int(time.time()))
            if not name.lower().endswith((".png", ".jpg", ".jpeg")):
                name += ".png"
            raw = body.get("b64") or ""
            import base64
            try:
                data = base64.b64decode(raw)
            except Exception:
                return self._json({"ok": False, "error": "图片不是合法 base64"})
            os.makedirs(TPL_DIR, exist_ok=True)
            with open(os.path.join(TPL_DIR, name), "wb") as f:
                f.write(data)
            log("info", "已保存模板 %s（%d KB）" % (name, len(data) // 1024))
            return self._json({"ok": True, "name": name})

        if path == "/api/capture_screen":
            # 抓一张整屏给页面框选用（不落盘，直接回 base64）
            try:
                dev = (body.get("device") or load_cfg().get("device") or "").strip()
                dev = dev or A.resolve_device()
                img = A.mcp.call("screenshot", device_id=dev).get("image") or b""
                if not img:
                    return self._json({"ok": False, "error": "设备没返回图像"})
                import base64
                from PIL import Image
                import io
                im = Image.open(io.BytesIO(img))
                return self._json({"ok": True, "img": base64.b64encode(img).decode(),
                                   "w": im.width, "h": im.height})
            except Exception as e:
                return self._json({"ok": False, "error": str(e)})

        if path == "/api/crop_template":
            # 页面框选出来的区域 → 存成模板。
            #
            # 【关键】不能用预览图裁：预览是 720 宽的缩图，而设备匹配跑在 1080x2400 的原始帧上，
            # 从缩图裁出来的模板尺寸对不上，直接掉到 0.5 分（实测）。所以这里用
            # screenshot_region 让【设备自己按归一化区域裁原生分辨率】再存。
            # 预览图只用来"看和拖框"。
            try:
                import base64, io
                from PIL import Image
                box = body.get("box") or []
                if len(box) != 4:
                    return self._json({"ok": False, "error": "缺少框选区域"})
                pw, ph = float(body.get("imgW") or 1080), float(body.get("imgH") or 2400)
                x1, y1, x2, y2 = [float(v) for v in box]
                nx1, ny1 = x1 / pw, y1 / ph
                nx2, ny2 = x2 / pw, y2 / ph
                if nx2 - nx1 < 0.005 or ny2 - ny1 < 0.005:
                    return self._json({"ok": False, "error": "框太小了"})
                dev = (body.get("device") or load_cfg().get("device") or "").strip()
                dev = dev or A.resolve_device()
                img = A.mcp.call("screenshot_region", device_id=dev,
                                 x1=nx1, y1=ny1, x2=nx2, y2=ny2).get("image") or b""
                if not img:
                    # 兜底：退回用预览图裁（精度差一点，但至少能用）
                    raw = base64.b64decode(body.get("img") or "")
                    im = Image.open(io.BytesIO(raw)).convert("RGB")
                    img = None
                    crop = im.crop((int(x1), int(y1), int(x2), int(y2)))
                else:
                    crop = Image.open(io.BytesIO(img)).convert("RGB")
                if crop.width < 8 or crop.height < 8:
                    return self._json({"ok": False, "error": "框太小了（至少 8x8）"})
                if crop.width > 512 or crop.height > 512:
                    return self._json({"ok": False, "error": "框太大了（模板应 ≤512x512）"})
                name = (body.get("name") or "").strip() or ("tpl-%s.png" % time.strftime("%H%M%S"))
                if not name.lower().endswith(".png"):
                    name += ".png"
                os.makedirs(TPL_DIR, exist_ok=True)
                crop.save(os.path.join(TPL_DIR, name))
                log("ok", "模板已保存 %s（%dx%d，原生分辨率）" % (name, crop.width, crop.height))
                return self._json({"ok": True, "name": name, "w": crop.width, "h": crop.height})
            except Exception as e:
                return self._json({"ok": False, "error": str(e)})

        if path == "/api/crop_template_old":
            # 页面框选出来的区域 → 裁成模板存盘。
            #
            # 【为什么要框选】模板必须只包含"图标本身"：带上倒计时/背景，画面一变就匹配不上
            # （真机实测：只裁袋子 0.99；带倒计时永远 0.5 左右）。页面默认给"左上角图标区"
            # 的框，用户微调两下就行，不用精确到像素。
            try:
                import base64, io
                from PIL import Image
                raw = base64.b64decode(body.get("img") or "")
                box = body.get("box") or []
                if len(box) != 4:
                    return self._json({"ok": False, "error": "缺少框选区域"})
                im = Image.open(io.BytesIO(raw)).convert("RGB")
                x1, y1, x2, y2 = [int(round(float(v))) for v in box]
                # 夹紧，防止框超出图片
                x1 = max(0, min(x1, im.width - 1)); x2 = max(x1 + 1, min(x2, im.width))
                y1 = max(0, min(y1, im.height - 1)); y2 = max(y1 + 1, min(y2, im.height))
                crop = im.crop((x1, y1, x2, y2))
                if crop.width < 8 or crop.height < 8:
                    return self._json({"ok": False, "error": "框太小了（至少 8x8）"})
                if crop.width > 512 or crop.height > 512:
                    return self._json({"ok": False, "error": "框太大了（模板应 ≤512x512）"})
                name = (body.get("name") or "").strip() or ("tpl-%s.png" % time.strftime("%H%M%S"))
                if not name.lower().endswith(".png"):
                    name += ".png"
                os.makedirs(TPL_DIR, exist_ok=True)
                crop.save(os.path.join(TPL_DIR, name))
                log("ok", "模板已保存 %s（%dx%d）" % (name, crop.width, crop.height))
                return self._json({"ok": True, "name": name, "w": crop.width, "h": crop.height})
            except Exception as e:
                return self._json({"ok": False, "error": str(e)})

        if path == "/api/capture_template":
            # 从设备当前屏幕直接抓一张当模板（整屏，用户后面可在页面里裁剪）
            try:
                dev = (body.get("device") or load_cfg().get("device") or "").strip()
                dev = dev or A.resolve_device()
                img = A.mcp.call("screenshot", device_id=dev).get("image") or b""
                if not img:
                    return self._json({"ok": False, "error": "设备没返回图像"})
                name = "screen-%s.jpg" % time.strftime("%H%M%S")
                os.makedirs(TPL_DIR, exist_ok=True)
                with open(os.path.join(TPL_DIR, name), "wb") as f:
                    f.write(img)
                log("info", "已从设备抓取整屏为模板 %s（%d KB）" % (name, len(img) // 1024))
                return self._json({"ok": True, "name": name})
            except Exception as e:
                return self._json({"ok": False, "error": str(e)})

        if path == "/api/start":
            return self._start(body)

        if path == "/api/stop":
            return self._stop()

        if path == "/api/test_ocr":
            # 读一次当前屏幕文字（调试用：确认认得出按钮/倒计时）
            try:
                dev = (body.get("device") or load_cfg().get("device") or "").strip()
                dev = dev or A.resolve_device()
                boxes = A.mcp.call("ocr", device_id=dev)
                if isinstance(boxes, dict):
                    boxes = boxes.get("text") or boxes.get("boxes") or []
                texts = [b.get("label", "") for b in boxes if isinstance(boxes, list)]
                return self._json({"ok": True, "texts": texts})
            except Exception as e:
                return self._json({"ok": False, "error": str(e)})

        return self._send(404, "not found", "text/plain; charset=utf-8")

    # ---------------- engine control
    def _start(self, body):
        with _state_lock:
            if _state["running"]:
                return self._json({"ok": False, "error": "已经在跑了，先停止"})
            cfg = load_cfg()
            if body:
                cfg.update({k: v for k, v in body.items() if v is not None})
                save_cfg(cfg)
            dev = (cfg.get("device") or "").strip()
            try:
                dev = dev or A.resolve_device()
            except Exception as e:
                return self._json({"ok": False, "error": "没有可用设备: %s" % e})
            eng = E.Engine(A.mcp, dev, cfg, log)
            th = threading.Thread(target=self._run_engine, args=(eng,), daemon=True)
            _state.update({"running": True, "engine": eng, "thread": th})
        th.start()
        log("ok", "启动（设备 %s）" % dev)
        return self._json({"ok": True})

    @staticmethod
    def _run_engine(eng):
        try:
            eng.run()
        except Exception as e:
            log("err", "引擎异常: %s" % e)
        finally:
            with _state_lock:
                _state["running"] = False
            log("info", "已停止")

    def _stop(self):
        with _state_lock:
            eng = _state["engine"]
            running = _state["running"]
        if not running or eng is None:
            return self._json({"ok": True, "note": "本来就没在跑"})
        eng.stop()
        return self._json({"ok": True})

    # ---------------- SSE
    def _sse(self):
        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream; charset=utf-8")
        self.send_header("Cache-Control", "no-store")
        self.send_header("Connection", "keep-alive")
        self.end_headers()
        last = 0
        # 先补发最近的日志，页面一打开就能看到历史
        with _log_cond:
            backlog = list(_logs[-80:])
        try:
            for ts, level, text, seq in backlog:
                self.wfile.write(("data: %s\n\n" % json.dumps(
                    {"ts": ts, "level": level, "text": text, "seq": seq}, ensure_ascii=False)).encode())
                last = seq
            self.wfile.flush()
        except Exception:
            return
        while True:
            with _log_cond:
                _log_cond.wait(timeout=15)
                new = [x for x in _logs if x[3] > last]
            try:
                if not new:
                    self.wfile.write(b": ping\n\n")   # 心跳，防中间层掐断
                for ts, level, text, seq in new:
                    self.wfile.write(("data: %s\n\n" % json.dumps(
                        {"ts": ts, "level": level, "text": text, "seq": seq}, ensure_ascii=False)).encode())
                    last = seq
                self.wfile.flush()
            except Exception:
                return


def main():
    port = int(os.environ.get("AGOV_UI_PORT", "8688"))
    os.makedirs(TPL_DIR, exist_ok=True)
    srv = ThreadingHTTPServer(("127.0.0.1", port), Handler)
    print("抢福袋控制台: http://127.0.0.1:%d" % port)
    print("设备: 用 AGOV_DEVICE 指定，或在页面里选；卡密: AGOV_TOKEN")
    try:
        srv.serve_forever()
    except KeyboardInterrupt:
        print("\n已退出")


if __name__ == "__main__":
    main()
