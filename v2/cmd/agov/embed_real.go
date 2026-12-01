//go:build embedded

package main

import _ "embed"

// sdkPayload 是 AES-256-GCM 加密后的真身 SDK（nonce || ciphertext，
// 明文是 zip）。由 deploy/ide/build-agov.ps1 调 cmd/sdkpack 生成；
// 密钥在同一次构建生成的 sdkkey_gen.go 里。
//
//go:embed assets/sdk.bin
var sdkPayload []byte

//go:embed assets/stub.bin
var stubPayload []byte
