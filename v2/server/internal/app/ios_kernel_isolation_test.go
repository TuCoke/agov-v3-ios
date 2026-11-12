package app

import (
	"autogov1/v2/adapters/agentws"
	"autogov1/v2/protocol"
	"testing"
)

func TestIOSKernelIsolation(t *testing.T) {
	k := &protocol.KernelIdentity{Arch: "arm64", Version: "test"}
	if arch := kernelArchFor(&hub.Device{Platform: "ios", Kernel: k}); arch != "" {
		t.Fatal("iOS 被纳入安卓内核升级", arch)
	}
	if arch := kernelArchFor(&hub.Device{Platform: "android", Kernel: k}); arch != "arm64" {
		t.Fatal("安卓升级架构受到影响", arch)
	}
}
