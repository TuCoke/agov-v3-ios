---
name: ailin-apk-teardown
description: "拆 com.ailin 的 APK(F:\\dow\\Ailin (2),已解包):16.6MB 的壳=无线配对提权+Shizuku式Binder+dex热更新,业务全在云端 ailin.dex;三个可抄点和两个安全洞"
metadata:
  node_type: memory
  type: reference
---

2026-08-16 拆包。样本在 `F:\dow\Ailin (2)`(**已解包目录,不是 .apk**)。包名 **`com.ailin`**,不是 AutoGo。

## 为什么它只有 16.6MB(我们 149MB)

| | com.ailin | 我们 |
|---|---|---|
| 业务代码 | **运行时下载 `ailin.dex`** | 编译进 APK |
| 内核二进制 | 无 | agent.bin arm64 10.5MB + x86 10.7MB 塞 assets |
| 视觉 so | **零**(dex 里 opencv/ncnn/yolo/paddle 命中数全是 0) | libopencv_java4 + libyolo + libppocr + libc++_shared × 2 ABI |
| 模型 | 无 | YOLO + OCR ≈ 10MB+ |
| ABI | 只 arm64-v8a | arm64 + x86 |
| .so | 只有 2 个:`libconscrypt_jni.so`(2MB,TLS)+ `libspake2.so`(28KB,配对) | 一堆 |
| assets | **26KB**(run.sh / shell.dex / run) | 内核 + 模型 |

而且 12.6MB 的 dex 里**绝大多数类是 BouncyCastle**(jcajce/crypto/asn1/pqc 加起来 4800+ 类引用)——
自己的代码只有 **12 个类**:`MainActivity` `ActivationManager` `Shell` `Utils` `Constants` `BootReceiver` + R/databinding。

**一句话:他们的 APK 是钥匙 + 下载器,我们的 APK 是钥匙 + 整个工具箱。**

## 整体架构(拆出来的实物)

```
com.ailin(壳)
├ 提权两条路
│   ├ io.github.muntashirakon(libadb-android:纯 Java adb 客户端)+ spake2 + BouncyCastle + conscrypt
│   │   → 手机自己跟自己做【无线调试配对】,不用电脑
│   └ com.topjohnwu.superuser(libsu)→ root 机走这条
├ assets/run.sh(216B,明文):
│     pkill -f com.activator.Main
│     cp shell.dex /data/local/tmp/
│     nohup app_process -Djava.class.path=/data/local/tmp/shell.dex / com.activator.Main &
├ assets/shell.dex(12.7KB)= 【Shizuku 式常驻特权服务】
│     com.activator.Main$MyShellService implements IMyShellService(AIDL)
│     ServiceManager.addService + GLOBAL_BINDER + BinderContainer(把 Binder 包成 Parcelable)
│     Binder 落盘到 /sdcard/Android/data/….binder → App 侧捡起来
│     暴露 TRANSACTION_exec / TRANSACTION_shellWithErrorOnly
│     ⇒ 激活一次之后,App 走 Binder IPC 拿特权,不再依赖 adb 通道
└ assets/run(13KB,其实是个完整小 APK,com.run.Main)= 【热更新下载器】
      三个源:jgw.52ailin.com:7001/files/AilinV3.0/ailin.dex
              1823847070.v.123pan.cn/…/AilinV3.0/ailin.dex        (123 网盘)
              yunkong-1257133387.cos.ap-shanghai.myqcloud.com/…    (腾讯云 COS)
      USB_PROXY_URL = http://127.0.0.1:9092/proxy?url=…&method=HEAD
              → 手机没网时借电脑的网下载(adb reverse)
      [vpn_bypass] ip rule … UID 0-2000 prio 12500 2>/dev/null
              → 绕开 VPN 走直连
      最后:app_process -Djava.class.path=…/ailin.dex com.ailin.Main
      ⇒ 真正的业务代码也是【以 shell 身份跑】,不是普通 App 代码
```

## 三个值得抄的点

1. **Shizuku 式 Binder 常驻服务**。我们现在是 `utils.dex` + abstract socket `@autogov-bridge`,而且桥随 agent 生死([[utils-bridge-lifecycle]])。他们走 `ServiceManager.addService` + AIDL:系统托管、App 侧就是普通 IPC,**激活后彻底不依赖 adb**。
2. **业务 dex 云端热更新 + 三源容灾 + 版本目录**(`AilinV3.0/`)。换版本 = 换目录,APK 不动。这正是 [[apk-size-hotupdate]] 的方案 B 和 [[agent-hot-update]] 的待办,人家做完了。
3. **USB 代理下载**:手机无网时通过 `127.0.0.1:9092/proxy` 借电脑的网。我们装机时也有 adb reverse,这招可以直接用。
   (注意端口撞车:我们 UDP 9092 是设备自动发现,[[agent-connection-robustness]]。)

顺带:`libadb-android` 是我们 [[wireless-activation-notif]] 那条待办的现成轮子。

## 两个安全洞(抄的时候别抄这个)

1. **下载的 dex 没有任何完整性校验** —— dex 里 `sha256`/`md5`/`signature` 命中数全是 **0**。
2. **疑似关掉了 TLS 校验** —— 有 `X509TrustManager` + `checkClientTrusted/checkServerTrusted` + `HostnameVerifier`,是"信任所有证书"的经典写法。

两条叠加:**中间人可以把 `ailin.dex` 换掉,而那个 dex 是以 app_process(shell 身份)执行的**。我们做热更新时必须有 sha256 + 签名 + 不关证书校验(这条 [[agent-hot-update]] 里已经写过)。

## 还没做的

`ailin.dex`(真正的业务)**没下载、没分析**,URL 是公开的但没动 —— 要不要拉下来看,等拍板。

## 2026-08-16 实测更正:Binder 常驻非 root 到底行不行(探针实证)

真机 63dfa249(A14 / `ro.build.type=user` 生产严策略 / shell uid 2000)跑了个 dex 探针(app_process 起),结论**推翻此前"Binder 常驻=死路"的说法**:
- `ServiceManager.addService(全局)` → **SELinux denied**(shell 域没权限)。这一下确实要 root。
- `ServiceManager.getService(input/package/activity)` → **全 OK**。**shell 本来就握得到系统服务 binder、能代理调隐藏 API**(injectInputEvent/pm…),特权是有的。

**所以整套 Binder 模型非 root 可行 —— 关键不在"注册到全局 SM"(不需要),而在【把 shell 进程的 binder 旁路递给 APK】**(Ailin 落盘 /sdcard、Shizuku 绑定回传,都不经全局 SM)。之前"死路"只该指 addService,说窄了。
- 未做:PoC(AIDL + shell 助手 dex 暴露 binder + 旁路递交给 APK + APK 接收调用)。核心可行性已证,剩"我们这套具体递通"。
- 取舍:我们 socket 桥(`@autogov-bridge`)已非 root 给 **Go agent** 特权、够用;Binder 常驻的增量价值=**让 APK(Java)本身握特权 + 激活一次长期可复得**,只有想把能力放进 APK 才划算。探针源码在 scratchpad/binderprobe。

**决定(2026-08-16,用户拍板):不上 Binder,保持 socket。** 理由:Binder 唯一比 socket 强的是 `app→shell`(SELinux 拦 app 连 shell 的 socket、放行 binder_call),但这优势**只在"APK 当干活主力"时才用得上**;而我们是 [[apkless-mode]] **无 APK 主力**(dex 给能力/内核给逻辑/APK 只给存活、甚至不装)。把特权 actor 放进 APK 直接违背这条红线。我们的 actor 是 Go agent,走 shell↔shell 的 socket 不踩坑,且 Go 当不了 Binder 端。Ailin/Shizuku 用 Binder 是因为它们天生 App-centric,我们不是,不抄。

相关 [[autogo-reference]] [[apk-shell-plan]] [[apkless-mode]] [[injection-no-root-needed]]
