# Magisk 免刷机自启(已 root 手机用这个)

对比刷 ROM:同样是开机 root 自启,但不用改 system、不用刷机、可删、零砖机风险。
灰产 ROM 的 init 服务 seclabel=u:r:su:s0 就是 Magisk 的 su 域,所以本方案与其等价。

## 部署(手机已装 Magisk)
    /data/adb/agov/                 agent.bin + 同 ABI 的 .so(arm64 真机)
    /data/adb/service.d/agov.sh     开机脚本(本文件;Magisk 开机 root 执行)
    chmod 755 /data/adb/service.d/agov.sh

## 验证
重启 → Magisk 开机以 root 跑 agov.sh → 拉起 agent → 看 /data/adb/agov/agent.log
