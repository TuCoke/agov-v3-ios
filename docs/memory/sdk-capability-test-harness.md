---
name: sdk-capability-test-harness
description: testdemoSDK 的逐能力测试台 + 雷电真机验证结果与两个 bug
metadata: 
  node_type: memory
  type: project
  originSessionId: 45300582-603a-4e25-b141-59d08740fe1c
  modified: 2026-09-01T07:51:57.985Z
---

在 `agent-sdk/testdemoSDK/demo/` 建了逐能力测试台:每个 SDK 包一个子包 `testXxx`(各有 `Run()`)+ `tk` 日志助手([V]读/[A]动作/[-]备注)+ 根 main.go 按参数分发(`./testdemoSDK device app` 只跑指定;无参跑全部;runOne 里 recover 隔离 panic)。加能力只加一个 test 子包 + 注册进 main 的 map/order。

**跑法**(雷电 x86_64,Android 9,有 root):agov-build 编 `-Abi x86_64 -Deploy`,然后 adb 直接带参跑:
`adb -s 127.0.0.1:5555 shell "cd /data/local/tmp/testdemoSDK && LD_LIBRARY_PATH=./libs AGOV_RES=./resources ./testdemoSDK <包名...>"`。
雷电经 ldconsole 启动(E:\leidian\LDPlayer9\ldconsole.exe launch --index 0),我们 tools/adb v41 connect 127.0.0.1:5555 命令 18ms 正常(不用像 Nox 那样换 adb)。雷电伪装成三星 SM-N9860。

**2026-09-01 真机结果**:11 个包全绿——utils/system/files/storages(纯Go)、device(读全+亮度/音量读回原值写回/震动走桥)、app(启动/查询/List/Intent)、images(**FindImage 自身块闭环 score=1.000**)、uiacc(61节点/找控件/滚动)、ime(剪贴板往返一致;InputText/PasteText 无焦点框返回false属正常)、media、https(Get/Download 204)、motion(全手势 injector=true)。

**两个 bug**:
1. **yolo 包编译不过 + New 抄歪**:`undefined: cocoLabels`(已修:`sdk/yolo/labels.go` 加 COCO80)。更根本的是 sdk/yolo 与 agent/yolo 是两份分叉手写:agent 版 New 好、sdk 版差(version/cpuThreadNum 是死参数、labels 逗号串、targetSize/conf/nms 写死、不返错)。**已一步到位对齐**:sdk New 改成和 agent 一致 `New(paramPath, binPath, labelsPath string, targetSize int, conf, nms float32) (*Yolo, error)`(labelsPath 传文件按行读/空用COCO80、失败返 error、加 loadLabels)。未动 agent(它已对且唯一调用者 agent/commands/vision_cmds.go:98 在用)。stubgen 重生成(`cd tools/stubgen && go run . -src ../../sdk -dst ../../stub`,agent-sdk 根无 go.mod 必须进 tools/stubgen 跑)+ 拷进 testdemoSDK/sdk。**自带模型链路真机验证**:模型放 `resources/models/yolo/`(.param/.bin/labels.txt)→agov-build 递归推到设备→files.Path 解析;推假模型跑 New 干净返 `rc=-1` error 不崩。默认 yolov8n 就在 `agent/resources/models/yolo/`,**Detect 真机已验证跑通**(设置页无 COCO 目标故检出 0 个、无崩溃)。

**顺带修了 agov 的模型供给(init 不友好 + 空项目拿不到模型)**:①`agov init` 现在 scaffold `resources/models/`(README 讲布局 + `yolo/.gitkeep`),IDE 一眼看到模型放哪;`.gitignore` 只忽略 .param/.bin 二进制、保留 README/.gitkeep。②deploy 从 all-or-nothing 改成**"内嵌默认打底 + 项目覆盖"**(per-model):先推 base(ocr+yolov8n)再推项目 resources/models 覆盖,scaffold 出的空目录不再顶掉默认 OCR。③base 源 `resolveModelsBase`:home/models 优先(插件分发 `agov-jetbrains/src/main/resources/home/models` 带 ocr+yolo),dev 回退同级 `agent/resources/models`(原来指向不存在的 agent-sdk/models 是 bug)。agov.exe 和 tools/agov-build.ps1 两条路径都已对齐。改的是 `agov/main.go`(initProject scaffold + modelsReadme + resolveModelsBase + deploy 段)。
2. **ocr detect 段错误(未修)**:Load/Loaded/Screen/Region 能用但反复调 `detect` 非确定性 SIGSEGV。tombstone 定位:`PPOCRv5::detect`→`cv::setNumThreads`→`tbb::task_arena terminate` 空指针解引用(fault 0x168)。根因=这版 libopencv_java4.so 的 TBB 后端 task_arena 崩;detect 每次都 setNumThreads。修在 C 侧(detect 别每次设线程数/OpenCV 换并行后端/setNumThreads 只 init 一次)。关联 [[yolo-ncnn-own-so]]、[[sdk-docs-site]]。
