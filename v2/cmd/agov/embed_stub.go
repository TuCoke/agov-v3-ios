//go:build !embedded

package main

// sdkZip 为 nil：这个构建没有内嵌真身 SDK，必须用 -real 或 toolchains/agov/real。
var sdkZip []byte
