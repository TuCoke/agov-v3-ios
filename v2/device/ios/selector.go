// Package agentios 是 iOS 被控端,统一在 driver.Driver 接口下提供三种后端。
//
// 【定档策略(2026-09-03)】按 iOS 版本两条主力腿:
//   - iOS 17+     → 主攻 wda / XCTest(激活器见 activator/;17+ 无 TrollStore,这是正解)。
//   - iOS ≤16.6.1 → 主攻 trollstore(TrollStore 装自研 cgo agent,无横幅、系统级、扛重启)。
//   - coredevice(17+ CoreDevice HID)= 观察项/备选,默认不选(逆向态不稳)。
//   - wda 全 iOS 版本可用,同时兼作旧机型没装 TrollStore 时的兜底。
//
// Pick 按设备 iOS 版本 + 可用条件自动挑。三者都实现同一 driver.Driver,上层不感知。
package agentios

import (
	"fmt"
	"strconv"
	"strings"

	"autogov1/v2/device/ios/coredevice"
	"autogov1/v2/device/ios/driver"
	"autogov1/v2/device/ios/trollstore"
	"autogov1/v2/device/ios/wda"
)

// Options 是挑后端所需的可用资源。给了哪个就说明哪条腿可用。
type Options struct {
	// WDABaseURL:已拉起并转发到本机的 WDA 地址(如 http://127.0.0.1:8100)。为空表示 WDA 不可用。
	WDABaseURL string
	// CoreDeviceConn:CoreDevice 的 RemoteXPC 传输(可传 coredevice.Unconnected 占位)。为 nil 表示不可用。
	CoreDeviceConn coredevice.Conn
	// TrollStoreBaseURL:设备上 TrollStore agent 的地址(经 Wi-Fi/转发)。为空表示 TrollStore 不可用。
	TrollStoreBaseURL string
	// PreferNoCert:保留字段。当前定档策略按 iOS 版本挑腿(≤16.6.1→TrollStore、17+→WDA),
	// 版本策略优先,本字段暂不影响 Pick 结果。
	PreferNoCert bool
}

// maxTrollStoreVersion 是 TrollStore 覆盖的最高 iOS 版本(含)。
const maxTrollStoreVersion = "16.6.1"

// Pick 按定档策略挑后端:iOS ≤16.6.1 主攻 TrollStore,iOS 17+ 主攻 WDA/XCTest。
func Pick(info driver.DeviceInfo, opt Options) (driver.Driver, error) {
	trollOK := opt.TrollStoreBaseURL != "" && compareVersion(info.IOSFull, maxTrollStoreVersion) <= 0
	coreOK := opt.CoreDeviceConn != nil && info.IOSMajor >= 17
	wdaOK := opt.WDABaseURL != ""
	isOld := compareVersion(info.IOSFull, maxTrollStoreVersion) <= 0

	if isOld {
		// ≤16.6.1:主攻 TrollStore,没装 agent 时用 WDA 兜底。
		if trollOK {
			return trollstore.New(opt.TrollStoreBaseURL), nil
		}
		if wdaOK {
			return wda.New(opt.WDABaseURL, info), nil
		}
	} else {
		// 17+:主攻 WDA/XCTest(无 TrollStore);CoreDevice 仅在显式给了传输时作备选。
		if wdaOK {
			return wda.New(opt.WDABaseURL, info), nil
		}
		if coreOK {
			return coredevice.New(opt.CoreDeviceConn), nil
		}
	}

	// 通用兜底:WDA 全版本可用。
	if wdaOK {
		return wda.New(opt.WDABaseURL, info), nil
	}
	if trollOK {
		return trollstore.New(opt.TrollStoreBaseURL), nil
	}
	if coreOK {
		return coredevice.New(opt.CoreDeviceConn), nil
	}
	return nil, fmt.Errorf("agentios: 没有可用后端(iOS %s):trollOK=%v coreOK=%v wdaOK=%v", info.IOSFull, trollOK, coreOK, wdaOK)
}

// compareVersion 比较点分版本号,返回 -1/0/1(a<b/a==b/a>b)。缺位按 0 补。
func compareVersion(a, b string) int {
	as := strings.Split(a, ".")
	bs := strings.Split(b, ".")
	n := len(as)
	if len(bs) > n {
		n = len(bs)
	}
	for i := 0; i < n; i++ {
		ai, bi := 0, 0
		if i < len(as) {
			ai, _ = strconv.Atoi(as[i])
		}
		if i < len(bs) {
			bi, _ = strconv.Atoi(bs[i])
		}
		if ai != bi {
			if ai < bi {
				return -1
			}
			return 1
		}
	}
	return 0
}
