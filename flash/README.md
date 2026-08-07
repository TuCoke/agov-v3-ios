# 烧录包(给没有开发环境的人用)

把手机变成受控设备,对方只需双击一个文件——不用装 Android SDK,不用配 adb,不用命令行。

## 我们这边:生成烧录包

```powershell
# 默认服务端(公网)
.\flash\make-kit.ps1

# 指定服务端 / token(对方拿到后直接回车即可,不用自己填)
.\flash\make-kit.ps1 -Server 1.2.3.4:9091 -Token xx123

# 顺便打成 zip
.\flash\make-kit.ps1 -Zip
```

产物在 `flash/dist/AutoAgent-烧录包/`(约 176 MB),整个文件夹发给对方即可。

`-Server` 支持简写,`1.2.3.4:9091`、`ws://1.2.3.4:9091` 都会自动补成 `ws://1.2.3.4:9091/agent`。

## 对方那边:烧录

双击 **一键烧录.bat**,按提示走完。全程约 1~2 分钟,主要时间花在装 170MB 的 APK 上。

批量部署可以跳过所有提问:

```
一键烧录.bat -Server 1.2.3.4:9091 -Name shop -Yes
```

多台手机同时插着时会让你选烧哪台,或者选"全部烧录"（`-Name shop` 会自动编号成 `shop-1`、`shop-2`…）。

## 烧录做了什么

1. 装 `AutoAgent.apk`（被 ROM 拦时,有 root 会自动改走 `su pm install`）
2. 开权限：悬浮窗、写系统设置、通知、后台运行、电池白名单、保持活跃
3. 一条 `am start` 带 extras 把服务端地址/token/设备名写进 App 并启动
4. 轮询 `ps` 确认 agent 真的跑起来了

agent 二进制和模型都在 APK 的 assets 里，装完由 App 自己释放，所以烧录包不需要单独带 agent。

## 目录

```
flash/
├── make-kit.ps1          组装脚本（我们用）
├── src/                  烧录包的源文件
│   ├── 一键烧录.bat       启动器
│   ├── flash.ps1         全部逻辑
│   └── 使用说明.txt       给对方看的
└── dist/                 产物（gitignored）
```

## 两个编码上的坑（改脚本前必读）

**`一键烧录.bat` 必须全 ASCII。** cmd 按当前代码页逐字节解析 .bat，中文一旦编码对不上就会被拆成乱码**当命令执行**。所以启动器里一个中文都不能有，中文提示全部放在 `flash.ps1`。`make-kit.ps1` 打包时会扫描并在发现非 ASCII 字符时直接报错退出——这个检查真的拦下过一次。

**`.ps1` / `.txt` 必须是 UTF-8 带 BOM。** Windows PowerShell 5.1 和记事本都靠 BOM 认 UTF-8，没 BOM 会按 GBK 解释，中文全变乱码。打包时会自动加 BOM，直接编辑 `src/` 下的文件不用管。
