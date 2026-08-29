# sokernel —— 编出 libagov.so(真身;c-shared Go .so)

**真机已验(2026-08-30,小米5X)**:我们的 Go 编成 `-buildmode=c-shared` .so,用户 Go 二进制 cgo 链接,
双 Go 运行时共存(goroutine/GC/cgo/信号/panic-recover 全过)。故 **能力逻辑继续用现成 agent 的 Go,不重写 C++**。

    sokernel/
    ├── go.mod           import 复用的 agent 能力包(motion/images/uiacc/…),replace 指向 ../../agent 或迁入的 sdk-impl
    ├── export/          //export 扁 C-ABI 包装:C 扁参数 → 解回 Go 富类型 → 调 agent 能力 → 结果编回(gen 生成)
    │                    main 包 + //export 函数(c-shared 只能导出 C 函数);富类型走 cabi 约定(句柄/字节/JSON)
    ├── native/          本就是 C 的原语:inject/(agent/motion/inject.c 迁来)、capture C 侧;第三方 libyolo/ppocr/opencv 沿用现有构建
    ├── license/         (可选)运行时授权校验,失败则导出函数拒绝工作
    ├── include/agov.h   导出 C 头 → 复制到 ../sdk/internal/cabi/agov.h
    └── build.{bat,sh}   NDK r27c 三 ABI c-shared → libagov.so → 复制到 ../sdk/libs/<abi>/

**闭源**:只发编译好的 libagov.so(无源码);value 都在这。开发者拿到的 sdk/ 只是壳子。
