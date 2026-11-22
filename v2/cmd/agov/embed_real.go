//go:build embedded

package main

import _ "embed"

// sdkZip 是真身 SDK 的压缩包（构建时由 deploy/ide/build-agov.ps1 生成并嵌入）。
// 只在 -tags embedded 构建时存在；普通 go build 走 embed_stub.go。
//
//go:embed assets/sdk.zip
var sdkZip []byte
