---
name: xianyu-click-detection
description: 闲鱼(阿里)如何检测自动化点击致退出登录——反编译取证的三层机制+反检测方向
metadata: 
  node_type: memory
  type: reference
  originSessionId: 86e6a2e3-845f-4a98-ba75-eacd21503a4f
  modified: 2026-09-05T16:26:47.807Z
---

对 F:\dow\闲鱼7.14.50 反编译(jadx,证据在 classes.dex/4/6)得出:闲鱼不是"单次点击异常就退",而是三层联动累积风险分→服务端判→会话失效表现为"被退出"。

**第1层 每次触摸物理指纹(最致命,单值可判)**：`a.a.a.b.f.c.d.c`(=MotionEventCollector,View.OnTouchListener)采样每个DOWN/MOVE/UP存进 `com.alibaba.security.realidentity.service.sensor.model.MotionEventData`,字段=判据:deviceId(真≥0/注入常-1)、**toolType(真FINGER=1/注入UNKNOWN=0 ← 单字段就能判)**、pressure(真0.1~1抖/注入恒1或0)、size(真>0/注入0)、eventTime/downTime(真微秒抖/注入等间隔)、x/y(真从不命中同像素/硬编码坐标重合)。实人认证SDK验证时挂View采100~300点。

**第2层 always-on 反机器人签名 WUA**：`com.ali.user.open.securityguard.SecurityGuardWrapper` 用 `ISecurityBodyComponent.getSecurityBodyDataEx(...)`+UMID 生成 WUA,挂在敏感 mtop 请求上。native=libsgsecuritybodyso-6.6.231102.so(加壳无明文),含 `IRootDetectComponent.isRoot()`→**root/adb/Shizuku 环境本身是风控因子**。打包设备指纹+root/hook/模拟器+行为→服务端判。

**第3层 端智能行为模型 BehaviX**：`WADataCollectorSqliteCustomBase` 写 `dai_native_behavix_user_behavior`(MNN libMNN.so/libwalle_base.so),采语义行为序列(点哪个控件/停留/滑动节奏/跳转路径)。确定性回放"无停顿+路径直+节奏固定"极显眼。

**触发退出链**：信号→服务端风控→mtop返 `FAIL_SYS_USER_VALIDATE`(证据UmbrellaTracker)→弹nc滑块;高风险→token失效→强制重登。

**进度**：一档 Stage A【已实现+雷电实测通过 2026-09-06】。改 `agent/utils/Utils.java`：`probeTouchDevice()` 启动探真触摸屏 InputDevice id + 是否有压力/尺寸轴;`build()` 把 obtain 的 deviceId 从写死 0 换成真 id、`modelPressure/modelSize` 逐帧仿真(capability-gated:仅设备有该轴才加方差,无轴保持恒定不伪造)。**默认开启无开关**(焊进 build(),每次 injectInputEvent 都走)。加了 `inj.diag` 常驻诊断命令。雷电 TouchProbe 实测:dev 0→4、pressure 死平1.0→[0.48,0.52,0.59,0.62,0.55,0.74,0.62,抬起0.32]、size 因该机无轴正确保持1.0。utils.dex 已 go:embed,下次 build agent 自动带上;部署走正常 agent 构建(勿在生产机63dfa249验证)。**Stage B 也已完成+雷电实测通过 2026-09-06**：`inject.c` 加 g_pmax/g_mmax + raw_pressure()/raw_major()(仅设备声明该轴才 emit ABS_MT_PRESSURE/TOUCH_MAJOR;srand 每进程不同种子);`injector.go` findTouchDevice 扩成 5 返回值(+pmax+mmax,按块累积 finalize);`motion.go` inj_open 5 参+日志。实测(test_inject 独立harness,NDK x86_64 编 inject.c+main):路径② dev=4/FINGER/TOUCHSCREEN、pressure 0.5↔1.0 跳变(雷电 pmax=2 是1bit硬件上限,真机pmax255+则平滑)、size=0 因无TOUCH_MAJOR轴正确不发。cgo 交叉编译 motion 包(android/amd64)通过。**一档(触摸字段级)整条完成**。注:agent-sdk 下有 inject.c/motion.go 副本(SDK空壳),未同步、按需再说。验证工具留 scratchpad/touchprobe(TouchProbe APK)+test_inject.c。部署=正常 build+推 agent(dex已go:embed),勿碰生产机63dfa249。

**反检测方向(按性价比)**：①改 inject.c 补 ABS_MT_PRESSURE/TOUCH_MAJOR/TRACKING_ID 且写自建 uinput 虚拟触摸屏(让内核给 FINGER+非零pressure/正确deviceId)挡第1层 [[motion-inject-c-32bit]] ②坐标±3~8px抖+时间非等距抖 ③滑动走贝塞尔曲线非直线 ④能免root就免root(第2层读isRoot)[[injection-no-root-needed]] ⑤别逆WUA/UMID(native加壳,改了必判篡改),方向是让输入像真人而非伪造签名。备注:闲鱼是Flutter(libapp.so 43MB)+mtop。
