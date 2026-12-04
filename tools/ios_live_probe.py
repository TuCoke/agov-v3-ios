"""Bounded USB video receiver for the AGScript acceptance IPA."""
import asyncio
import base64
import io
import json
import struct
import threading
import time

sessions = {}


def prepare():
    import av
    from PIL import Image
    if any(not s["done"] for s in sessions.values()):
        raise ValueError("A live H.264 test is already running")


def start(uid, run, interactive=False):
    state = dict(count=0, jpeg="", raw=bytearray(), done=False, error="", interactive=interactive, sock=None, lock=threading.Lock(), uid=uid)
    sessions.clear()
    sessions[run] = state
    threading.Thread(target=receive, args=(uid, run, state), daemon=True).start()


def receive(uid, run, state):
    import av
    from pymobiledevice3.usbmux import select_device

    async def connect():
        dev = await select_device(uid, connection_type="USB")
        if dev is None:
            raise RuntimeError("USB device disconnected")
        return await dev.connect(48657)

    try:
        deadline = time.monotonic() + 18
        while True:
            try:
                sock = asyncio.run(asyncio.wait_for(connect(), 3))
                break
            except Exception:
                if time.monotonic() >= deadline:
                    raise
                time.sleep(.35)
        with sock:
            sock.settimeout(9)
            sock.sendall((run + "\n").encode())
            codec = av.CodecContext.create("h264", "r")
            state["sock"] = sock
            last = 0
            with sock.makefile("rb") as stream:
                while True:
                    header = stream.read(4)
                    if not header:
                        break
                    size, = struct.unpack(">I", header)
                    if not 0 < size <= 4*1024*1024:
                        raise ValueError("Invalid access-unit length")
                    data = stream.read(size)
                    if len(data) != size or (not state["interactive"] and len(state["raw"])+size > 16*1024*1024):
                        raise ValueError("Incomplete or oversized video")
                    if not state["interactive"]:
                        state["raw"].extend(data)
                    for frame in codec.decode(av.Packet(data)):
                        state["count"] += 1
                        if time.monotonic()-last > (.065 if state["interactive"] else .15):
                            jpg = io.BytesIO()
                            frame.to_image().save(jpg, format="JPEG", quality=75)
                            state["jpeg"] = base64.b64encode(jpg.getvalue()).decode()
                            last = time.monotonic()
    except Exception as exc:
        state["error"] = str(exc)
    finally:
        state["done"] = True

def control(uid, run, data):
    state = sessions.get(run)
    if not state or state["uid"] != uid or not state["interactive"] or state["done"]:
        raise ValueError("投屏会话已结束")
    phase = data.get("phase")
    if phase not in ("ping","stop","down","move","up"):
        raise ValueError("未知操作")
    message = {"Phase":phase}
    if phase in ("down","move","up"):
        for key in ("x","y"):
            n = data.get(key)
            if type(n) not in (int,float) or not 0 <= n <= 1:
                raise ValueError("触点超出画面")
            message[key.upper()] = n
        for key in ("width","height"):
            n = data.get(key)
            if type(n) is not int or not 0 < n <= 8192:
                raise ValueError("无效画面尺寸")
            message[key.title()] = n
    with state["lock"]:
        if state["sock"] is None:
            if phase == "ping": return
            raise ValueError("视频通道尚未连接")
        state["sock"].sendall(json.dumps(message).encode()+b"\n")


def evidence(uid, run, kind):
    """Fetch one probe-owned artifact over the paired USB device connection."""
    import http.client
    from pymobiledevice3.usbmux import select_device

    async def connect():
        device = await select_device(uid, connection_type="USB")
        if device is None:
            raise ConnectionError("USB device disconnected")
        return await device.connect(48658)

    try:
        sock = asyncio.run(asyncio.wait_for(connect(), 4))
    except Exception as exc:
        raise ConnectionError("验收 App 的 USB 回执端口未连接，请核对新版 IPA 并保持前台：" + str(exc)) from exc
    with sock:
        sock.settimeout(20)
        sock.sendall(f"GET /{kind} HTTP/1.1\r\nHost: localhost\r\nAuthorization: Bearer {run}\r\nConnection: close\r\n\r\n".encode("ascii"))
        with http.client.HTTPResponse(sock) as response:
            response.begin()
            if response.status == 404:
                return None
            if response.status != 200:
                raise OSError(f"USB 回执服务返回 HTTP {response.status}")
            payload = response.read(32*1024*1024+1)
            if len(payload)>32*1024*1024:
                raise ValueError("USB 验收文件超出大小限制")
            return payload
