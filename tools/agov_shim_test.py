#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""agov_shim 自测：截图 / 端上找图 / 点击 三条链路，全部只读或无害操作。"""

import os
import sys
import time

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import agov_shim as A

TT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "v2", "business", "workflows", "assets", "douyin")
TPL = [os.path.join(TT, f) for f in (
    "super_fudai_template.png", "super_fudai_template1.png",
    "super_fudai_template2.png", "fudai_template_new.png")]


def main():
    dev = A.resolve_device()
    print("设备:", dev)

    # 1) 截图
    t0 = time.time()
    r = A.mcp.call("screenshot", device_id=dev)
    img = r.get("image") or b""
    dt = (time.time() - t0) * 1000
    print("1) screenshot  %d KB  %.0f ms  mime=%s" % (len(img) // 1024, dt, r.get("mime")))
    out = os.path.join(os.environ.get("TEMP", "."), "agov_shot.jpg")
    with open(out, "wb") as f:
        f.write(img)
    print("   已存:", out)

    # 2) 端上找图（4 张福袋模板，不点击）
    for p in TPL:
        if not os.path.exists(p):
            print("   跳过(缺模板):", os.path.basename(p))
            continue
        b64 = A.base64.b64encode(open(p, "rb").read()).decode()
        t0 = time.time()
        try:
            res = A.mcp.call("find_image", device_id=dev, template=b64, thresh=0.68, tap=False)
        except Exception as e:
            print("2) find_image %-28s 失败: %s" % (os.path.basename(p), e))
            continue
        dt = (time.time() - t0) * 1000
        print("2) find_image %-28s found=%-5s score=%.3f  (%.3f,%.3f)  %.0f ms" % (
            os.path.basename(p), res.get("found"), res.get("score", 0),
            res.get("cx", 0), res.get("cy", 0), dt))

    # 3) 点击（点在屏幕正上方状态栏区域，无害）
    t0 = time.time()
    A.mcp.call("tap", device_id=dev, x=0.5, y=0.02)
    print("3) tap(0.5, 0.02)  %.0f ms  ✅" % ((time.time() - t0) * 1000))

    # 4) 设备信息（它拿分辨率和电量走这里）
    info = A.mcp.call("device_info", device_id=dev)
    print("4) device_info  分辨率=%sx%s  电量=%s  屏幕亮=%s" % (
        info.get("width"), info.get("height"), info.get("battery"), info.get("screenOn")))


if __name__ == "__main__":
    main()
