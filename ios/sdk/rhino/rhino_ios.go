//go:build ios

// Package rhino 仅支持 Android，iOS 不初始化 Java 或加载 DEX。
package rhino

func Eval(contextId, script string) string { return "" }
