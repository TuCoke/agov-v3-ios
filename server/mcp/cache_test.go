package mcp

import "testing"

func TestToolsetCacheKeyIsCanonical(t *testing.T) {
	if canonicalToolset("core,device") != canonicalToolset(" DEVICE, core,core ") {
		t.Fatal("重复、大小写和顺序导致重复缓存")
	}
	if canonicalToolset("unknown-a") != canonicalToolset("unknown-b") || canonicalToolset("") != canonicalToolset("full") {
		t.Fatal("无效工具集产生任意缓存键")
	}
}
