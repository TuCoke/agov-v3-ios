# Android SDK 对外 API 与升级验收

范围是 v3 的 android/sdk、android/java、android/native 和正式构建器 tools/build_android.py。参考样本构建器 build_android_smoke.py 只用于对照。当前正式构建目标是 arm64-v8a、最低 API 28。

## 1. 对外合同与覆盖清单

在 v3 根目录运行以下命令。第一项检查现有差距没有扩大，第二项列出距完全一致还差什么。严格模式的失败应逐项保存。
```powershell
$env:GO111MODULE='off'
go test ./android/tests/api -count=1
go test ./android/tests/api -count=1 -args -strict
Remove-Item Env:GO111MODULE
```
用 android/examples/v3-services/ANDROID_API.md 和 android/tests/api/signature-gaps.tsv 作为已知差距基线。按包、接收者、方法、参数、返回值建立逐项记录，另外核对导出类型、字段、常量、回调签名和构建标签。每项记录版本、用例、设备、执行身份、预期、实测证据及状态。状态分为缺失、签名差异、可链接、行为通过、权限受限、未测。基线跳过项不能计入行为覆盖。

## 2. 干净构建与外部项目验证

在干净检出目录从一个新的 Go 模块导入公开 SDK。保留上个版本的消费方源码原样编译，再编译使用新增接口的用例。固定 Go、JDK、NDK、Android SDK、D8 与第三方库版本，记录哈希。先构建基本脚本，再分别构建使用 OpenCV、OCR、YOLO、ImGui 的脚本。记录 ELF 架构、动态依赖、JNI 符号、DEX 入口和最终启动命令。逐一移除所需库或换成错误 ABI，要求构建或启动失败时明确指出哪项依赖缺失。预览 JNI 必须由 android/native/preview/window.cpp 重新编译。确认预览入口和输入处理类随 classes.dex 从 Java 源码生成；单独核验旧版 libimgui.so、Rhino 和外部推理库的来源、版本及对应的源码构建路径；未能复建的依赖单列。

正式构建命令示例（预先配置 ANDROID_NDK_HOME、JAVA_HOME、ANDROID_JAR 和 D8_JAR）：
```powershell
python tools/build_android.py android/examples/v3-display --output out/v3-display
python tools/build_android.py android/examples/v3-browser --output out/v3-browser
python android/tests/run_sdk_tests.py --serial 2b93586 --ndk "$env:ANDROID_NDK_HOME"
```
需要外部库的脚本构建时传 --libs。测试运行器的 --libs 只启用其已接入的原生用例，不能据此判定所有模型可推理。

## 3. 真机行为用例

| 包或能力 | 操作与通过判据 |
|---|---|
| app、device、system、apkctl、core | 查询设备，与 adb 输出交叉核对。启动专用测试 App，核对包名、进程、前台和停止结果。覆盖冷启动、热启动、无效包名及宿主会话断开。重启等破坏性动作仅在可重置测试机执行。 |
| vdisplay、motion、ime、uiacc | 主、副屏各开带点击计数和滚动位置的测试页。对指定 displayId 点击、长按、拖动、按键、输入并查节点。目标计数和位置变化，另一屏计数、滚动位置和前台包保持原值。销毁后用旧 ID 再调用应失败。 |
| 副屏 ImGui 预览 | 检查首帧、真实分辨率和标题；旋转、全屏、还原连续 30 次。触摸工具栏与内容边缘，核对命中区域。连续滑动跟手，松手后停止；退出后核对窗口、输入进程、副屏和临时目录已释放。 |
| images、opencv、dotocr、resource | 用固定 PNG、RC 字库和点阵测试已知坐标、边界、旋转、空区域和不匹配。分别验证截图像素、找色、比色、模板结果和字形位置；零坐标也要能被判定为命中。 |
| ocr、ppocr、yolo | 固定模型版本和图片标注，两套实例分别加载、推理和释放。OCR 核对文本与框，YOLO 核对类别、置信度和框重叠率。加入空图、坏模型及反复释放。保存基准图和阈值。 |
| media、H.264 | 连续采集并实际解码，核对首个可解码关键帧、画面变化、宽高和旋转。测试停止、重开、回调中停止和消费者过慢。保存码流及解码帧数。 |
| imgui、hud、console、webui | 实绘文字、颜色、纹理，读回像素；点击控件并校验回调。覆盖创建、隐藏、显示、销毁、多实例与宿主退出。 |
| files、storages、resource、https | 在独立目录和本地测试服务验证读写、事务回滚、资源覆盖、超时、取消、缺文件和无效证书。比较内容与错误返回值。 |
| js、rhino、plugin、utils | 执行有确定返回值的脚本，覆盖异常、独立上下文、重复装卸、回调顺序、日志行号和超时。用最小测试插件核对 ABI。 |

每个公开操作至少一个成功用例和一个适用的失败或边界用例；同类封装允许共用夹具，须分别调用并记录结果。针对 void 方法用外部可观察状态断言，提交请求成功不能代替动作生效。

## 4. 兼容性、故障恢复与升级

在 API 28、30、33 及当前支持的最高 API 的 ARM64 环境验证构建和运行；MIUI 2b93586 与可用的 AOSP、其他厂商真机分别记账。shell、普通应用宿主、已授权 root 的数据分别统计。拒绝输入权限时应返回可定位的错误，同时主屏不应收到误发事件。

运行中拔 USB、停止桥、销毁副屏、拒绝权限、替换不匹配的原生库，再恢复连接。记录恢复时间和是否出现重复输入或泄漏。在同一设备跑 100 次创建/销毁及 30 分钟连续采集，记录前后进程、FD、内存、帧率和延迟，与上个可用版本同条件比较。

发布前用上一版 IDE 项目执行构建、部署、运行、停止，再切回旧版工具链验证回滚。每次升级分别归档源码版本、工具链和外部库清单、逐 API 结果、设备日志和遗留差距。对外声称支持的组合必须通过运行验收；缺设备、缺权限、只有签名或只有链接证据的项保持各自状态。


### 从源码构建 Android 原生库

Windows ARM64 目标使用 NDK r27c、解压的 ncnn-20250503-android（内含 arm64-v8a/include/ncnn 和 arm64-v8a/lib/libncnn.a）和 OpenCV 4.11 Android 库目录（内含 arm64-v8a/libopencv_java4.so）。OpenCV 头文件已随 SDK 提供。在仓库根目录运行：

```powershell
./tools/build_android_native.ps1 -Ndk $ndk -Ncnn $ncnn -OpenCvLibs $opencvLibs -Output ./out/source-native
```

将生成的 `out/source-native/arm64-v8a` 目录作为 `tools/build_android.py --libs` 的参数，分别编译 `android/examples/v3-browser` 和 `android/examples/v3-native`。前者覆盖预览脚本打包，后者链接 PPOCR、YOLO、ImGui 和 OpenCV。模型结果、窗口显示与触摸回调另行真机验收。
