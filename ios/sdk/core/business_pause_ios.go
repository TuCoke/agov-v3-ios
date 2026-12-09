//go:build ios

package core

// WaitIfPaused 保留共用检查点接口；iOS 沿用原有行为，不接入 Android 业务暂停协议。
func WaitIfPaused() {}
