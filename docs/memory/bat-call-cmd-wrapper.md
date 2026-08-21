---
name: bat-call-cmd-wrapper
description: ".bat 里调 .cmd(NDK clang 包装器)必须加 call,否则 call :label 帧被摧毁、errorlevel 检查静默失效"
metadata: 
  node_type: memory
  type: reference
  originSessionId: 53e474b6-b2dd-460f-8984-2225db44a644
  modified: 2026-08-18T07:34:38.683Z
---

NDK 的编译器是 **`.cmd` 包装脚本**(`aarch64-linux-android21-clang++.cmd`),不是 exe。

在 .bat 里写 `"%CXX%" ...` 直接调它 = 批处理调批处理【不加 call】= 控制权转走不返回。后果两条,都很难认:
1. 外层 `call :build` 的返回帧被摧毁 → 报 `The system cannot find the batch label specified - build`(而 `:build` 标签明明就在)
2. 后面的 `if errorlevel 1 (...) else (echo [OK])` **一行都不执行** → 编译根本没跑,却既不报错也不打 [OK],`libyolo.so` / `libppocr.so` 悄悄还是上次那份

修法:`call "%CXX%" ...`。已修 `agent/yolo/native/build.bat` 和 `agent/ppocr/native/build.bat`。

同类:**沙箱/某些宿主下 cmd 不做"当前目录"可执行文件查找**,`cmd /c "gradlew.bat ..."`(裸名字)报"不是内部或外部命令",而这行报错通常不匹配脚本里的输出过滤模式,日志上只剩一句"构建失败(退出码 1)"。**批处理/gradlew 一律用绝对路径调**,别依赖 cwd。

相关:[[bat-must-be-ascii]] [[all-platform-packaging]]
