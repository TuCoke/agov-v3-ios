#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""抢福袋实战演练：用 agov_shim 的 MCP 通道，在真机上跑"盯图 → 命中即点"。

它演示的就是给 Python 项目用的那套调用方式：
  1. 截图（存本地，供它原来的 OCR/找图用）
  2. 端上找图（区域 + 多模板 + 阈值），命中即点
  3. 循环 N 次，统计每轮耗时

用法：
  set AGOV_TOKEN=...
  python agov_shim_demo.py [轮数]
"""

import base64
import os
import sys
import time

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import agov_shim as A

TPL_DIR = r"E:\Code\autogov1\v2\business\workflows\assets\douyin"
TPL_NAMES = ["super_fudai_template.png", "super_fudai_template1.png",
             "super_fudai_template2.png", "fudai_template_new.png"]

# 只盯左上角那一块（福袋挂件常在右上/左上图标行附近；按实际直播间再调）
REGION = (0.0, 0.0, 0.6, 0.45)
THRESH = 0.68


def main():
    rounds = int(sys.argv[1]) if len(sys.argv) > 1 else 8
    dev = A.resolve_device()
    print("设备:", dev)

    tpls = []
    for n in TPL_NAMES:
        p = os.path.join(TPL_DIR, n)
        if os.path.exists(p):
            tpls.append((n, base64.b64encode(open(p, "rb").read()).decode()))
    print("模板:", len(tpls), "张 | 区域:", REGION, "| 阈值:", THRESH)
    print()

    # 先截一张，确认链路（顺便给它的 OCR 用）
    t0 = time.time()
    shot = A.mcp.call("screenshot", device_id=dev)
    img = shot.get("image") or b""
    print("截图  %d KB  %.0f ms" % (len(img) // 1024, (time.time() - t0) * 1000))
    out = os.path.join(os.environ.get("TEMP", "."), "agov_demo_shot.jpg")
    open(out, "wb").write(img)
    print("      存到", out)
    print()

    hit = None
    times = []
    for i in range(rounds):
        t0 = time.time()
        best = None
        for name, b64 in tpls:
            try:
                r = A.mcp.call("find_image", device_id=dev, template=b64, thresh=THRESH,
                               x1=REGION[0], y1=REGION[1], x2=REGION[2], y2=REGION[3])
            except Exception as e:
                print("  第%d轮 %-26s 异常: %s" % (i + 1, name, str(e)[:70]))
                continue
            if r.get("found") and (best is None or r.get("score", 0) > best[1]):
                best = (name, r.get("score", 0), r.get("cx"), r.get("cy"))
        dt = (time.time() - t0) * 1000
        times.append(dt)
        if best:
            print("  第%d轮 命中 %-26s score=%.3f (%.3f,%.3f)  本轮 %.0f ms"
                  % (i + 1, best[0], best[1], best[2], best[3], dt))
            hit = best
            break
        print("  第%d轮 未命中                                       本轮 %.0f ms" % (i + 1, dt))
        time.sleep(0.1)

    print()
    if hit:
        name, score, cx, cy = hit
        t0 = time.time()
        A.mcp.call("tap", device_id=dev, x=cx, y=cy)
        print("命中即点：tap(%.3f, %.3f)  %.0f ms" % (cx, cy, (time.time() - t0) * 1000))
    else:
        print("这一屏没找到福袋（正常：现在可能不在直播间，或模板与画面样式不同）")

    if times:
        print("单轮找图耗时：平均 %.0f ms，最快 %.0f ms，最慢 %.0f ms（%d 张模板/轮）"
              % (sum(times) / len(times), min(times), max(times), len(tpls)))


if __name__ == "__main__":
    main()
