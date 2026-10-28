#!/usr/bin/env python3
"""pmd3-win.py —— 在 Windows 上跑 pymobiledevice3 的兼容启动器。

【为什么必须有它】
Apple 的 Windows usbmuxd(AppleMobileDeviceService)【不接受】第三方写配对记录
(SavePairRecord),配对最后一步必抛 MuxException {'Number': 5}。而 pmd3 的
PlistUsbmuxLockdownClient.save_pair_record 顺序是:

    await super().save_pair_record()   # ① 先写本地文件 ~/.pymobiledevice3/<udid>.plist —— 成功
    await client.save_pair_record(...) # ② 再写 usbmux —— 在 Windows 上必失败并抛异常

于是产生两种现象:
  * 普通命令:看着像整条命令失败,其实①已经把记录存下来了 —— 【重跑一次就好】(假故障);
  * tunneld :它的 usbmux 监控把 MuxException 列在"except … continue"里 → 每轮
    【静默跳过】这台设备,永远建不出隧道,日志只留一句 "Creating host key & certificate"。
    这是最坑的一个,查了两个会话。

本启动器把②降级为无操作(只保留①写本地文件),其余参数原样透传给 pmd3 的 CLI。

用法(参数和 pymobiledevice3 完全一致):
    python pmd3-win.py remote tunneld
    python pmd3-win.py mounter auto-mount --udid <UDID>
"""
import sys

from pymobiledevice3 import lockdown as _ld

_Plist = _ld.PlistUsbmuxLockdownClient
_Base = _ld.LockdownClient


async def _save_pair_record_local_only(self) -> None:
    """只把配对记录写进本地缓存目录,跳过 Windows 上注定失败的 usbmux 写入。"""
    await _Base.save_pair_record(self)


_Plist.save_pair_record = _save_pair_record_local_only

from pymobiledevice3.__main__ import main  # noqa: E402  (必须在打补丁之后导入)

if __name__ == "__main__":
    sys.argv = ["pymobiledevice3"] + sys.argv[1:]
    sys.exit(main())
