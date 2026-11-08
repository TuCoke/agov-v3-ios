# -*- coding: utf-8 -*-
"""demo-device —— 一个脚本工程。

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
