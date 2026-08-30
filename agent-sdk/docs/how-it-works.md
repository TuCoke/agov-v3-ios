# 壳子执行原理与流程(2026-08-30 版)

## 0. 一句话
用户对着一份**纯 Go 空壳**写代码;`agov build` 在临时目录把空壳**换成同名同签名的 cgo 绑定**,链上我们预编好的 **libagov.so**;
运行时用户二进制里每次调 SDK 函数 = 把 `"pkg.Fn" + JSON 参数` 丢进 .so,.so 里按名字找到实现、调 agent 的能力包、把结果 JSON 丢回来。

## 1. 三份同名代码
```
autogov.dev/sdk (module 路径只有一个,目录有两份)
├── sdk/       给用户:纯 Go。签名 + 类型 + 文档;远端函数体 = 返回零值。零 import "C"。
│              //agov:shared 文件例外:纯 Go 真实现(Selector 链、Node 方法、utils、files.Path、快捷键)
└── binding/   我们的:同签名。远端函数体 = cabi.Call("pkg.Fn", 参数…) + 解码返回。由 tools/gen 从 sdk 生成。
               //agov:shared 文件从 sdk 原样复制过来 → 两边行为一致。
               internal/cabi/ = 全 SDK 唯一 cgo(3 个 C 函数)

libagov.so     sokernel/:Go c-shared。registry 按 "pkg.Fn" 分发 → k_<pkg>.go 解参 → 调 agent 能力包 → 结果编 JSON。
```
三份的关系由 `tools/gen` 保证:**sdk 是唯一签名源** → gen 生成 binding(签名一字不差)+ 生成 API 名单 → 核对内核注册表(漏一个退出码 1、运行时打 WARN)。

## 2. 编译期:换身(agov build / tools/agov-build.ps1)
```
用户项目 myscript/                        临时目录 %TEMP%\agov-build\myscript\
├── go.mod  replace autogov.dev/sdk => ./sdk  ──复制(不带 sdk/ resources/ build/)──▶ go.mod  replace autogov.dev/sdk => <agent-sdk>/binding
├── main.go                                                                        main.go(原样)
├── sdk/   (纯 Go,永远不动)
└── resources/                                     CGO_ENABLED=1 GOOS=android GOARCH=arm64 CC=<ndk>/aarch64-linux-android21-clang
                                                   go build -trimpath -ldflags "-s -w"
                                                          │  cabi/link_arm64.go: #cgo LDFLAGS -L binding/libs/arm64-v8a -lagov
                                                          ▼
                                                   myscript/build/arm64-v8a/myscript   (~2MB;DT_NEEDED libagov.so)
```
- 用户桌面 `go build`:走纯 Go 壳子,产物是"什么都不做"的二进制,只为编译过 + IDE 补全。
- 换身只改一行 go.mod,用户代码零改动;cgo 只在我们控制的临时目录出现一瞬。
- 每个 ABI 一份 `link_<arch>.go`(arm64 / amd64=x86_64 / 386=x86)选对应 `libs/<abi>/libagov.so`。

## 3. 部署布局(agov deploy)
```
/data/local/tmp/<name>/
├── <name>                    用户二进制
├── libs/                     libagov.so + libc++_shared + libopencv_java4 + libppocr + libyolo(项目 resources/libs/<abi> 或 SDK 自带)
└── resources/                项目 resources 除 libs 外全部(META-INF / models / ui / 模板图…);没带 models 就推 SDK 自带
/data/local/tmp/utils.dex      框架桥(agent 常量路径;控件树 / injectInputEvent / 剪贴板都靠它)

起进程:cd /data/local/tmp/<name> && LD_LIBRARY_PATH=$PWD/libs AGOV_RES=$PWD/resources ./<name>
```
- `LD_LIBRARY_PATH` 让 linker 找到 libagov.so 及其依赖;`AGOV_RES` 让 `files.Path("x")` 解析到 resources/x。

## 4. 运行期:一次调用的完整路径
以 `uiacc.New().TextContains("蓝牙").WaitFor(5000)` 为例:

```
用户 goroutine(用户二进制,Go 运行时 #1)
 │ New()/TextContains() —— 纯 Go(shared 文件),只是在 Selector 结构体里记条件
 │ WaitFor(5000)        —— binding 生成体:
 │     raw, err := cabi.Call("uiacc.Selector.WaitFor", s, 5000)
 │     var r0 Node; var r1 bool; cabi.Decode(raw, &r0, &r1); return r0, r1
 ▼
cabi.Call
 │ ① ensureInit()(仅首次):收集本进程 os.Environ()(剔除 LD_LIBRARY_PATH/LD_PRELOAD)+ AGOV_RES
 │    → agov_init(`{"res":"…","env":{…}}`)
 │ ② json.Marshal([s, 5000]) → `[{"textContains":"蓝牙"},5000]`
 │ ③ C.agov_call("uiacc.Selector.WaitFor", argsJSON, &outLen, &outErr)
 ▼═════════════ C ABI(cgo 调用,同进程内跳到 .so)═════════════
libagov.so(Go 运行时 #2)
 │ agov_init → initKernel:把 env 灌进本运行时(PATH 等;c-shared 的 Go 看不到宿主环境,不灌 exec 全失败)
 │             device.Size() → motion.Init(w,h)(探 /dev/input 注入器)→ 核对 apiNames 注册表
 │ agov_call → dispatch(name, argsJSON):
 │     defer recover(panic → 错误字符串,不拖死宿主)
 │     h := reg["uiacc.Selector.WaitFor"]           // k_uiacc.go 里 on(...) 注册的
 │     a.list = json 数组;h(a):
 │        sel := a.sel(0).build()                     // JSON → agent 的 uiacc.Selector 链
 │        n, ok := uiacc.WaitFor(sel, 5s)             // agent 能力包:循环 Dump() 直到命中
 │           └ Dump(): motion.UtilsExec("ui.dump")   // 走桥(utils.dex/UiAutomation)…
 │                      失败 → uiautomator dump XML  // …桥不可用自动回退
 │        return multi{nodeOut{n}, ok}                // 多返回值 = JSON 数组
 │     json.Marshal → malloc 拷出 → 返回指针+长度(+outErr 标志)
 ▼═════════════ 返回 ═════════════
cabi.Call
 │ ④ C.GoBytes 拷回 → C.agov_free 释放 .so 侧缓冲
 │ ⑤ outErr=1 → error(字串);否则 json.RawMessage
 ▼
binding 生成体 Decode:单返回值直接解;多返回值解成数组再按位解 → 用户拿到 (Node, true)
```

**编组约定**(全部由 gen 机械套用,148 个 API 无一处手写 C 签名):
- 参数 = JSON 数组,方法的接收者当第 0 个元素(`pkg.Type.Method`);
- 返回:单值直接编;多值 `multi{…}` 编成数组;`[]byte`(截图/模板)走 JSON 原生 base64;
- 签名最后一个是 `error` → 错误直接返回;否则失败返回零值并在日志打 `[agov] pkg.Fn: 原因`(内核侧 `warnErr` 同步留一行);
- 句柄型对象(yolo.Yolo)= `{"id":n}`,内核持有真对象表。

## 5. 运行时能力从哪来(内核里的真身 = agent 的包,零改动)
| sdk 包 | 内核调的 agent 包 | 底层路径(自动选优、失败回退) |
|---|---|---|
| motion | agent/motion | utils.dex 桥 injectInputEvent → /dev/input(inject.c)→ `input` 命令 |
| uiacc | agent/uiacc + motion.UtilsExec | 桥 ui.dump/ui.click/ui.settext/ui.scroll(UiAutomation)→ uiautomator dump + 点中心 |
| images | agent/capture + agent/images | screencap → OpenCV 模板匹配(match.cpp)/ 纯 Go 找色 |
| ocr / yolo | agent/ppocr / agent/yolo | libppocr.so / libyolo.so(ncnn) |
| device / app / files / storages / https / system / ime / media | 同名 agent 包 + shell | shell 命令 / 桥(剪贴板、音量、震动) |

## 6. 两个运行时并存的事实
用户二进制和 libagov.so 各带一份 Go 运行时(GC/调度/信号各一套),官方不支持但真机三轮压测通过(4000 次跨调、SIGURG 抢占、.so 内 200 次 panic-recover)。
代价:两份运行时内存(~几 MB)、每次跨调一次 cgo 切换(微秒级)。收益:agent 的 Go 能力原样复用、不发源码、不重写 C++。

## 7. 已知边界
- 同机若有常驻 agent:两者抢 UiAutomation 单槽位(脚本起桥会 pkill 旧桥;root 身份的旧桥 shell 杀不掉 → 自动回退慢路径)。交接规则待拍板。
- 坐标换算用启动时物理分辨率,横屏未处理。
- ensureInit 只在首次 Call 触发:用户什么都不调就不会初始化(正常)。
- .so 内 `log` 输出到进程 stderr,前缀 `[agov]`;用户脚本自己的 log 无前缀 —— 一份 stdout 两种来源。
