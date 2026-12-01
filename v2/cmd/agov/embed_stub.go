//go:build !embedded

package main

// sdkPayload / sdkKey 为空：这个构建没有内嵌真身 SDK，必须用 -real 或 toolchains/agov/real。
var sdkPayload []byte

var sdkKey []byte

var stubPayload []byte
