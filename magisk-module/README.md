# AutoGo Cloud Agent —— Magisk 模块(开机自启,root)

设备端 agent 以 **root 开机自启**,不依赖 AutoGo/GoLand 插件。root 下:
- 输入注入(`input`)直接生效,**绕过小米 INJECT_EVENTS 限制**;
- `screenrecord` 出 H.264 投屏;
- 开机自动上线,重启不丢,无需开发者选项。

## 内容

```
autogo-agent      纯 root 版 agent(arm64 二进制,root-agent/ 命令行编译产出)
module.prop       模块信息
service.sh        开机 late_start:root 拉起 agent(守护,崩溃重启)
customize.sh      安装时设权限
server.txt        服务端地址(农场部署改成服务端局域网IP)
META-INF/...      Magisk 安装入口
```

刷入包:上级目录的 `autogo-agent-magisk.zip`。

## 前置

- 设备已用 **Magisk root**(Nox 模拟器默认带 root,可直接用)。
- 一台跑着 WS 服务端(`server/`)的机器,agent 能访问到它。

## 安装(两种)

**A. Magisk 应用刷入(推荐)**
1. 先改 `server.txt` 为服务端地址(局域网:`ws://<服务端IP>:9091/agent`;USB 联调:保持 `ws://127.0.0.1:9091/agent` 并在 PC 上 `adb reverse tcp:9091 tcp:9091`),重新打包 zip。
2. 把 `autogo-agent-magisk.zip` 传到手机,Magisk 应用 → 模块 → 从本地安装 → 重启。

**B. adb 直接推(root adb)**
```bash
NOX="E:\Program Files\Nox\bin\adb.exe"
"$NOX" root                       # adbd 提权(模拟器/已root)
"$NOX" shell mkdir -p /data/adb/modules/autogo_agent
"$NOX" push autogo-agent service.sh module.prop server.txt /data/adb/modules/autogo_agent/
"$NOX" shell "chmod 0755 /data/adb/modules/autogo_agent/autogo-agent /data/adb/modules/autogo_agent/service.sh"
"$NOX" reboot
```

## 验证

重启后:
- 服务端日志出现 `设备上线`;
- 浏览器 `http://<服务端IP>:9091/` 看到设备,点开投屏、点击操控;
- agent 日志在设备 `/data/adb/modules/autogo_agent/agent.log`。

## 换服务端地址

改 `/data/adb/modules/autogo_agent/server.txt`,重启(或杀掉 agent 让守护重启)。

## 新设备量产

root + Magisk 后,装这一个模块即可,开机自动上线 —— 无需 GoLand 插件、无需每次手动激活。
