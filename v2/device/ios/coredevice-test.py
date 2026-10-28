#!/usr/bin/env python3
"""CoreDevice HID 触摸验证 —— 不装 App、不签名、不要 Apple ID(iOS 17.0+)。

原理:iOS 17+ 系统自带的 dtuhidd 守护进程接受 RemoteXPC 送来的 HID 报文。
     点击 = 往 mainTouchscreen(_ServiceID=257)发 CONTACT + RELEASE 两个 58 字节报文。
     ⚠️ 必须有一路 media stream 在跑当【鉴权门】,否则 backboardd 会静默丢弃所有触摸事件
        —— touch_session 已封装好(它开 Xcode 投屏那条视频流,RTP 画面直接丢掉)。

用法:  python coredevice-test.py <UDID> [x] [y]
前置:  管理员另开一个窗口跑   pymobiledevice3 remote tunneld
"""
import asyncio
import sys

from pymobiledevice3.tunneld.api import get_tunneld_device_by_udid
from pymobiledevice3.remote.core_device.hid_service import (
    touch_session,
    TOUCHSCREEN_STATE_CONTACT,
    TOUCHSCREEN_STATE_RELEASE,
)


async def main() -> int:
    if len(sys.argv) < 2:
        print("用法: python coredevice-test.py <UDID> [x] [y]")
        return 2
    udid = sys.argv[1]
    x = int(sys.argv[2]) if len(sys.argv) > 2 else 200
    y = int(sys.argv[3]) if len(sys.argv) > 3 else 400

    print(f"[1] 从 tunneld 取隧道 (udid={udid}) ...")
    try:
        rsd = await get_tunneld_device_by_udid(udid)
    except Exception as e:
        print(f"    连不上 tunneld: {e}")
        print("    -> 先用【管理员】另开窗口跑:  pymobiledevice3 remote tunneld")
        return 1
    if rsd is None:
        print("    tunneld 里没有这台设备的隧道(线插好了吗?等几秒再试)")
        return 1
    print(f"    RSD ok: {rsd.service.address}")

    print("[2] 开 media stream 鉴权门 + 取 HID 服务 ...")
    async with touch_session(rsd) as svc:
        print("    鉴权门已开(没有它,事件会被系统静默丢掉)")
        print(f"[3] 点击 ({x}, {y}) ...")
        await svc.send_touchscreen(TOUCHSCREEN_STATE_CONTACT, x, y)
        await asyncio.sleep(0.06)
        await svc.send_touchscreen(TOUCHSCREEN_STATE_RELEASE, x, y)
        print("    已发送 CONTACT + RELEASE")
        await asyncio.sleep(0.3)
    print("[4] 完成 —— 看手机屏幕有没有响应")
    return 0


if __name__ == "__main__":
    sys.exit(asyncio.run(main()))
