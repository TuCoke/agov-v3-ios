#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""盯图循环（watch）演示：一次请求，手机自己反复找图。

对比两种方式：
  A) 老的"电脑循环"：每轮 4 次 HTTP（4 张模板各一次），实测 4.8 秒/轮
  B) 新的 watch    ：一次 HTTP，手机内部每 200ms 截一次图、4 张模板比同一帧

用法：
  set AGOV_TOKEN=...
  python agov_watch_demo.py [秒数]
"""

import os
import sys
import time

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import agov_shim as A

TPL_DIR = r"E:\Code\autogov1\v2\business\workflows\assets\douyin"
TPL_NAMES = ["super_fudai_template.png", "super_fudai_template1.png",
             "super_fudai_template2.png", "fudai_template_new.png"]
REGION = (0.0, 0.0, 0.6, 0.45)


def main():
    seconds = int(sys.argv[1]) if len(sys.argv) > 1 else 30
    dev = A.resolve_device()
    tpls = [os.path.join(TPL_DIR, n) for n in TPL_NAMES if os.path.exists(os.path.join(TPL_DIR, n))]
    print("设备:", dev, "| 模板:", len(tpls), "张 | 区域:", REGION, "| 时长:", seconds, "秒")
    print()

    t0 = time.time()
    r = A.mcp.watch(device_id=dev, templates=tpls, region=REGION, thresh=0.68,
                    every_ms=200, timeout_ms=seconds * 1000, tap=False,
                    report_every_ms=5000)
    wall = (time.time() - t0) * 1000
    print("结果:", r)
    print("墙钟: %.0f ms（含首次传图/建连）" % wall)
    if r.get("tries"):
        print("设备内轮次: %d 次，等效 %.0f ms/轮" % (r["tries"], r.get("ms", 0) / max(1, r["tries"])))

    # 第二次：模板已缓存，只传 sha1，看墙钟差多少
    t1 = time.time()
    r2 = A.mcp.watch(device_id=dev, templates=tpls, region=REGION, thresh=0.68,
                     every_ms=200, timeout_ms=3000, tap=False)
    print()
    print("第二次(只传指纹): %s" % r2)
    print("墙钟: %.0f ms" % ((time.time() - t1) * 1000))


if __name__ == "__main__":
    main()
