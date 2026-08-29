# autogov SDK —— 给用户的壳子(操作手机的 Go API)

用户 import 它写脚本。每个包三个文件:
- `<pkg>.go`          富 Go API 的类型/常量/签名 + 文档(两端共用,无逻辑)
- `<pkg>_android.go`  //go:build android —— 薄 cgo 绑定:把参数编组成 C 扁类型,调 libagov.so 的导出函数,再解回 Go 富类型
- `<pkg>_stub.go`     //go:build !android —— 零值空壳:桌面 IDE 补全、`go build`/`go vet` 秒过(不需 NDK/.so)

**里面没有能力逻辑**(逻辑在 libagov.so 里),给用户看到也不泄露 IP。
三个文件全由 `../tools/gen` 从签名表生成,与 .so 导出层永远对齐。
`agov init` 把本目录释放到用户项目;`agov build`(GOOS=android)走 _android.go 链 libagov.so。
