#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
agov_shim.py —— 让"抖音抢福袋"那套 Python 代码直接跑在我们的云控内核上。

【怎么用（它的源码一个字节都不用改）】

    cd E:\\Code\\autogov1\\...\\grab-fortune-bags-on-tiktok     # 它原来的目录
    pip install requests
    set AGOV_TOKEN=838cccccb57ae0ff7f95d6c29172458f            # 你的卡密
    python -c "import agov_shim; agov_shim.patch(); import runpy; runpy.run_path('console_app.py', run_name='__main__')"

    # 命令行版(它的老入口)同理：
    python -c "import agov_shim; agov_shim.patch(); import runpy; runpy.run_path('douyin_guaji.py', run_name='__main__')"

【它做的事】
把 Underlying_Operations.Underlying_Operations 里"调 adb 的那几个方法"换成调我们的 MCP 服务：
    adb shell screencap + pull   →  MCP screenshot（直接回 JPEG，不再走 adb）
    adb shell input tap x y      →  MCP tap（像素 → 归一化）
    adb shell input swipe ...    →  MCP swipe
    adb shell input text         →  MCP input_text（中文走 ADBKeyboard，和人打字同一条路径）
    adb shell input keyevent N   →  MCP press_key
    adb devices / getprop / wm size / dumpsys battery / dumpsys power
                                 →  MCP list_devices / device_info

【不动的东西】
它的 OCR（PaddleOCR）、找图（OpenCV）、远程大模型、界面、业务逻辑全部原样 ——
因为那些都只读 pic/screenshot.png 这个本地文件，而截图我们照样写到那个路径。

【坐标】
它的代码里到处是 1080x2400 的硬编码坐标，所以默认按 1080x2400 换算成归一化；
设备真实分辨率不同也不影响（我们的 tap 吃归一化，天然吸收分辨率差异）。
"""

import base64
import hashlib
import json
import os
import sys
import time
import types
import urllib.error
import urllib.request

# ---------------------------------------------------------------- 配置

BASE = os.environ.get("AGOV_BASE", "https://frpc.api-y.cn").rstrip("/")
TOKEN = os.environ.get("AGOV_TOKEN", "")
# 它代码里的坐标基准（跟它的硬编码保持一致，不要改）
BASE_W = int(os.environ.get("AGOV_BASE_W", "1080"))
BASE_H = int(os.environ.get("AGOV_BASE_H", "2400"))
# adb serial → 我们的设备 id。留空时自动用"唯一在线设备"。
DEVICE_MAP = {}
_raw_map = os.environ.get("AGOV_DEVICE_MAP", "")
for _pair in _raw_map.split(","):
    if "=" in _pair:
        _k, _v = _pair.split("=", 1)
        DEVICE_MAP[_k.strip()] = _v.strip()
# 强制指定设备（多设备时省掉自动挑选）
FORCE_DEVICE = os.environ.get("AGOV_DEVICE", "").strip()

# keycode 常量（和他们代码里用的数字一一对应）
KEY_ENTER = 66
KEY_BACK = 4
KEY_WAKEUP = 224
KEY_MENU = 82


# ---------------------------------------------------------------- MCP 客户端

class Mcp:
    """极简 MCP 客户端：JSON-RPC over HTTP，一次 tools/call 一个请求。

    【为什么用 urllib 而不是 requests】它那套代码的运行环境里不一定装了 requests，
    而 pip 装依赖是这类"顺手用一下"的工具最容易卡住的一步。stdlib 零依赖，拿来就跑。
    """

    def __init__(self, base=BASE, token=TOKEN, timeout=30):
        if not token:
            raise SystemExit("缺少卡密：请设置环境变量 AGOV_TOKEN（或用 AGOV_DEVICE/AGOV_BASE 覆盖默认值）")
        self.url = base + "/mcp"
        self.token = token
        self.timeout = timeout
        self._id = 0

    def call(self, tool, _timeout=None, **args):
        """调一个工具，返回解析后的结果。

        返回约定：
          - 文本结果 → 尽量 json 解析成 dict；解析不了就返回 {"text": ...}
          - 图片结果 → {"image": <bytes>, "mime": "image/jpeg"}

        _timeout：单独指定本次请求的超时秒数（watch 要盯几分钟，不能沿用默认 30 秒）。
        """
        self._id += 1
        payload = {
            "jsonrpc": "2.0", "id": self._id, "method": "tools/call",
            "params": {"name": tool, "arguments": args},
        }
        data = json.dumps(payload).encode("utf-8")
        req = urllib.request.Request(self.url, data=data, method="POST")
        req.add_header("Authorization", "Bearer " + self.token)
        req.add_header("Content-Type", "application/json")
        req.add_header("Accept", "application/json, text/event-stream")
        try:
            with urllib.request.urlopen(req, timeout=_timeout or self.timeout) as resp:
                raw = resp.read()
        except urllib.error.HTTPError as e:
            raise RuntimeError("MCP %s 失败 HTTP %d: %s" % (tool, e.code, e.read()[:200]))
        body = json.loads(raw.decode("utf-8"))
        if "error" in body:
            raise RuntimeError("MCP %s 报错: %s" % (tool, body["error"]))
        result = body.get("result", {})
        content = result.get("content") or []
        if result.get("isError"):
            msg = content[0].get("text", "") if content else "工具返回错误"
            raise RuntimeError("MCP %s: %s" % (tool, msg))
        if not content:
            return {}
        # 【注意】MCP 的图片结果有两个 content 项：[0] 是标题文本，[1] 才是 image。
        # 只取 content[0] 的话会拿到一句"当前屏幕"，图片数据直接丢 —— 表现为"截图 0 KB"。
        for item in content:
            if item.get("type") == "image":
                return {"image": base64.b64decode(item.get("data", "")), "mime": item.get("mimeType", "image/jpeg")}
        first = content[0]
        text = first.get("text", "")
        try:
            return json.loads(text)
        except Exception:
            return {"text": text}

    # ------------------------------------------------------------ 盯图循环

    def watch(self, device_id="", templates=(), region=None, thresh=0.68,
              every_ms=200, timeout_ms=300000, tap=True, cooldown_ms=3000,
              max_hits=1, report_every_ms=0):
        """设备端盯图循环：一次请求，手机自己反复截图找图，命中即点。

        templates：模板图片路径（或 bytes）列表。第一次会带图上传（手机按 sha1 存住），
                   之后同一个文件只传 40 字节指纹 —— 这点由本地 sent 缓存决定。

        返回：{"hit": bool, "x":.., "y":.., "score":.., "tpl":.., "ms":.., "tries":..}
        """
        dev = device_id or resolve_device()
        items, sent = [], _load_sent()
        for t in templates:
            if isinstance(t, bytes):
                raw = t
            else:
                raw = open(t, "rb").read()
            sha = hashlib.sha1(raw).hexdigest()
            if sha in sent:
                items.append({"sha1": sha})                       # 已传过：只给指纹
            else:
                items.append({"sha1": sha, "b64": base64.b64encode(raw).decode()})
                sent.add(sha)
        if not items:
            raise RuntimeError("templates 不能为空")
        args = dict(device_id=dev, templates=json.dumps(items), thresh=thresh,
                    every_ms=every_ms, timeout_ms=timeout_ms, tap=tap,
                    cooldown_ms=cooldown_ms, max_hits=max_hits,
                    report_every_ms=report_every_ms)
        if region:
            args.update(x1=region[0], y1=region[1], x2=region[2], y2=region[3])
        # 请求超时 = 盯图时长 + 余量：否则设备还在盯，客户端先断，结果就丢了。
        res = self.call("watch", _timeout=(timeout_ms / 1000.0) + 30, **args)
        _save_sent(sent)
        return res


mcp = Mcp()


# ---------------------------------------------------------------- 设备解析

_dev_cache = {"adb": None, "our": None, "ts": 0}


def resolve_device(adb_id=""):
    """把它的 adb serial 映射成我们的设备 id。

    优先级：环境变量指定 > 映射表 > 同名（我们的 id 可能就叫这个）> 唯一在线设备。
    """
    if FORCE_DEVICE:
        return FORCE_DEVICE
    if adb_id and adb_id in DEVICE_MAP:
        return DEVICE_MAP[adb_id]
    if adb_id:
        return adb_id  # 我们的 id 形如 mgk-2b93586；它传 2b93586 时映射表要配，否则原样试
    # 没传就挑唯一在线设备
    now = time.time()
    if now - _dev_cache["ts"] > 30:
        devices = mcp.call("list_devices")
        if isinstance(devices, list):
            _dev_cache["our"] = [d.get("id") for d in devices if d.get("id")]
            _dev_cache["ts"] = now
    ids = _dev_cache["our"] or []
    if len(ids) == 1:
        return ids[0]
    if not ids:
        raise RuntimeError("没有在线设备（检查设备是否连上服务器）")
    raise RuntimeError("有多台在线设备，请设 AGOV_DEVICE 指定一台: %s" % ", ".join(ids))


def _norm(x, y):
    """像素 → 归一化（按它代码里的 1080x2400 基准换算）。"""
    return round(float(x) / BASE_W, 4), round(float(y) / BASE_H, 4)


# ---------------------------------------------------------------- 被替换的方法

def select_device(self):
    """对应它的 select_device：返回设备标识（这里返回我们平台的设备 id）。"""
    if FORCE_DEVICE:
        print("使用指定设备: %s" % FORCE_DEVICE)
        return FORCE_DEVICE
    devices = mcp.call("list_devices")
    if not isinstance(devices, list) or not devices:
        print("当前无设备在线，请检查设备是否连上服务器!")
        return False
    if len(devices) == 1:
        d = devices[0]
        print("当前有一台设备在线，编号:%s（%s）" % (d.get("id"), d.get("model", "")))
        return d.get("id")
    print("当前存在多台设备在线! 输入数字选择对应设备:")
    table = {}
    for i, d in enumerate(devices, 1):
        print("%s:%s---%s" % (i, d.get("id"), d.get("model", "")))
        table[i] = d.get("id")
    try:
        num = int(input())
    except Exception:
        num = 1
    while num not in table:
        print("输入不正确，请重新输入：")
        num = int(input())
    return table[num]


def get_screenshot(self, device_id, path="pic"):
    """对应它的 get_screenshot：截一张图，写到它期望的 pic/screenshot.png。

    它后面所有识别（cut_pic / analyse_pic_word / 远程大模型）都只读这个文件，
    所以这里只要保证"文件存在且是当前屏幕"就够了。
    """
    base = os.path.dirname(os.path.abspath(self.__class__.__module__ and sys.modules[self.__class__.__module__].__file__ or "."))
    if path == "pic":
        out_dir = os.path.join(base, "pic")
        out_file = os.path.join(out_dir, "screenshot.png")
    else:
        out_dir = os.path.join(base, "target_pic")
        out_file = os.path.join(out_dir, "screenshot.png")
    os.makedirs(out_dir, exist_ok=True)

    dev = resolve_device(device_id)
    t0 = time.time()
    res = mcp.call("screenshot", device_id=dev)
    data = res.get("image")
    if not data:
        print("截图失败：没有拿到图像数据")
        return False
    # MCP 回的是 JPEG；它的下游按 png 后缀读不重要（OpenCV/PIL 都按内容识别），
    # 但为了万一有按扩展名判断的地方，这里统一存成 png 名字 + JPEG 内容也能读。
    with open(out_file, "wb") as f:
        f.write(data)
    print("%s 获取屏幕截图（%.0f ms, %d KB）" % (
        time.strftime("%H:%M:%S"), (time.time() - t0) * 1000, len(data) // 1024))
    return True


def _rm_device_file(self, device_id, remote_path):
    """它用来清理手机上的临时截图；我们截图不落设备，无需清理。"""
    return None


def click(self, device_id, x=500, y=500):
    dev = resolve_device(device_id)
    nx, ny = _norm(x, y)
    mcp.call("tap", device_id=dev, x=nx, y=ny)


def swipe(self, device_id, left_up_x=0, left_up_y=0, right_down_x=1080, right_down_y=1500, steps=200):
    dev = resolve_device(device_id)
    x1, y1 = _norm(left_up_x, left_up_y)
    x2, y2 = _norm(right_down_x, right_down_y)
    # steps 在它那里是"滑动步数/时长"，我们按毫秒传（200 步 ≈ 300ms）
    dur = max(100, int(steps) if steps else 300)
    mcp.call("swipe", device_id=dev, x=x1, y=y1, x2=x2, y2=y2, dur=dur)


def input_text(self, device_id, text):
    dev = resolve_device(device_id)
    mcp.call("input_text", device_id=dev, text=text)


def click_confirm(self, device_id):
    mcp.call("press_key", device_id=resolve_device(device_id), key=KEY_ENTER)
    print("点击确认键")


def click_back(self, device_id):
    mcp.call("press_key", device_id=resolve_device(device_id), key=KEY_BACK)
    print("点击返回键")


def wake_screen(self, device_id):
    dev = resolve_device(device_id)
    try:
        mcp.call("press_key", device_id=dev, key=KEY_WAKEUP)
        time.sleep(1)
        mcp.call("press_key", device_id=dev, key=KEY_MENU)  # 解简单锁屏
        time.sleep(1)
        return True
    except Exception as e:
        print("唤醒屏幕失败: %s" % e)
        return False


def is_screen_off(self, device_id):
    try:
        info = mcp.call("device_info", device_id=resolve_device(device_id))
        if "screenOn" in info:
            return not bool(info["screenOn"])
        return False
    except Exception:
        return False


def get_ballery_level(self, device_id):
    info = mcp.call("device_info", device_id=resolve_device(device_id))
    level = int(info.get("battery", 0))
    print("设备当前电量为{}".format(level))
    return level


def get_device_resolution(self, device_id):
    info = mcp.call("device_info", device_id=resolve_device(device_id))
    w, h = int(info.get("width", 0)), int(info.get("height", 0))
    if w <= 0 or h <= 0:
        raise ValueError("拿不到设备分辨率: %s" % json.dumps(info, ensure_ascii=False)[:200])
    print("设备分辨率为：{}*{}".format(w, h))
    return w, h


def save_reward_pic(self, device_id):
    """对应它的 save_reward_pic：中奖截图存到 pic/<时间>.png。"""
    mod = sys.modules.get(self.__class__.__module__)
    base = os.path.dirname(os.path.abspath(mod.__file__)) if mod and mod.__file__ else "."
    out_dir = os.path.join(base, "pic")
    os.makedirs(out_dir, exist_ok=True)
    name = time.strftime("%Y-%m-%d-%H-%M-%S")
    res = mcp.call("screenshot", device_id=resolve_device(device_id))
    data = res.get("image")
    if data:
        with open(os.path.join(out_dir, name + ".png"), "wb") as f:
            f.write(data)
        print("中奖了，点击领奖，保存中奖图片{}.png".format(name))


def get_douyin_package_name(self, device_id):
    return "com.ss.android.ugc.aweme"


def get_douyin_activity_name(self, device_id, package_name="com.ss.android.ugc.aweme"):
    return "com.ss.android.ugc.aweme/.splash.SplashActivity"


def start_douyin_app(self, device_id):
    mcp.call("launch_app", device_id=resolve_device(device_id), package="com.ss.android.ugc.aweme")
    print("启动抖音")


def stop_douyin_app(self, device_id):
    try:
        mcp.call("stop_app", device_id=resolve_device(device_id), package="com.ss.android.ugc.aweme")
        print("停止抖音")
    except Exception as e:
        print("停止抖音失败: %s" % e)


# ---------------------------------------------------------------- patch

_REPLACED = [
    ("select_device", select_device),
    ("get_screenshot", get_screenshot),
    ("_rm_device_file", _rm_device_file),
    ("click", click),
    ("swipe", swipe),
    ("input_text", input_text),
    ("click_confirm", click_confirm),
    ("click_back", click_back),
    ("wake_screen", wake_screen),
    ("is_screen_off", is_screen_off),
    ("get_ballery_level", get_ballery_level),
    ("get_device_resolution", get_device_resolution),
    ("save_reward_pic", save_reward_pic),
    ("get_douyin_package_name", get_douyin_package_name),
    ("get_douyin_activity_name", get_douyin_activity_name),
    ("start_douyin_app", start_douyin_app),
    ("stop_douyin_app", stop_douyin_app),
]


def patch():
    """把 Underlying_Operations.Underlying_Operations 的设备方法换成走 MCP。

    只替换列出来的方法；它的 __init__（PaddleOCR）、cut_pic、analyse_pic_word、
    extract_ocr_content、check_countdown、load_config 等全部保持原样。
    """
    try:
        import Underlying_Operations as uo
    except Exception as e:
        raise SystemExit("找不到 Underlying_Operations.py（请在它原来的目录里运行）: %s" % e)

    cls = uo.Underlying_Operations
    for name, fn in _REPLACED:
        setattr(cls, name, fn)

    # 顺手把 adb 常量置空，防止还有漏网的 ADB 调用去打 adb
    if hasattr(uo, "ADB"):
        uo.ADB = "echo [agov-shim] 已拦截 adb 调用:"

    # 启动时先探一下服务，让用户立刻知道 token/网络对不对
    try:
        devs = mcp.call("list_devices")
        n = len(devs) if isinstance(devs, list) else 0
        print("[agov-shim] 已接管设备层 → %s，在线设备 %d 台%s" % (
            BASE, n,
            ("：" + ", ".join(d.get("id", "?") for d in devs[:5])) if n else ""))
    except Exception as e:
        print("[agov-shim] 警告：连不上服务（%s）。配置检查：AGOV_TOKEN / AGOV_BASE" % e)
    return True


# 允许直接 `python agov_shim.py` 自检
if __name__ == "__main__":
    print("MCP:", BASE, "| token:", (TOKEN[:6] + "…") if TOKEN else "(未设置)")
    if not TOKEN:
        print("先设置 AGOV_TOKEN 再看设备列表")
        sys.exit(1)
    try:
        ds = mcp.call("list_devices")
        print(json.dumps(ds, ensure_ascii=False, indent=2)[:800])
    except Exception as e:
        print("失败:", e)
        sys.exit(1)

# ---------------------------------------------------------------- 模板"已上传"记录

# 记哪些模板的指纹已经传过设备：传过就只发指纹（40 字节），省得每次都塞几十 KB。
# 存本地文件而不是内存，是为了跨进程/重启也记得（这类脚本经常一跑一停）。
_SENT_FILE = os.path.join(os.path.dirname(os.path.abspath(__file__)), "agov_tpl_sent.json")


def _load_sent():
    try:
        with open(_SENT_FILE, "r", encoding="utf-8") as f:
            return set(json.load(f))
    except Exception:
        return set()


def _save_sent(sent):
    try:
        with open(_SENT_FILE, "w", encoding="utf-8") as f:
            json.dump(sorted(sent), f)
    except Exception:
        pass  # 写不了就算了：下次多传一次图，不影响正确性