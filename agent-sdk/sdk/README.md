# autogov SDK —— 给用户的壳子(纯 Go,零 C/cgo)

用户 import 它写脚本。**这里面只有纯 Go:函数签名、类型、常量、文档,函数体是空的。**
- 桌面 `go build`/`go vet`/IDE 补全:直接对着这份纯 Go 壳子,**不需要 NDK、不掺和任何 C**。
- 真机行为:`agov build` 时把本包(replace)悄悄换成我们这边带 cgo 的 `binding/`(链接 libagov.so),
  在临时目录完成,**用户项目里的 sdk/ 永远是纯 Go**。

照 AutoGo:项目里放纯 Go 空壳,`ag build` 换真身。C 全在我们这边,用户看不到。
