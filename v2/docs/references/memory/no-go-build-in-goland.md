---
name: no-go-build-in-goland
description: "E:\\Code\\goland 下的项目(go_luntan/go_spider)不要擅自跑 go build/go test,用户两次拒绝"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 2d367a6c-c4e9-48e1-805e-dddf48fdf65b
  modified: 2026-09-25T16:50:54.345Z
---

在 E:\Code\goland\go_luntan(爬虫项目)里,用户两次拒绝了 `go build`(2026-09-26),原因没说。

**Why:** 可能是不想在这台机器上拉依赖/编译耗时,或只想先看代码;原因未知。
**How to apply:** 这个项目里改完代码不要擅自跑 go build/go test/go get/go mod tidy;代码写仔细、自查,等用户说"编译一下"再跑(2026-09-26 用户主动要求后编译+测试一次通过)。也不要加需要 go get 的新依赖。
- go_spider 没有自己的 go.sum(上游 .gitignore 忽略),测试要在 go_luntan 目录下跑:`go test go_spider/core/...`
- 本机 Go = `C:\Program Files\Go\bin\go.exe`(1.25.1);无 gcc,`-race` 跑不了
- IDE 可能往文件里误输入字符(遇到过 spider.go 首行多了 `155`),编译报怪错先看文件头
