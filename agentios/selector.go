// Package agentios 是 iOS 被控端,统一在 driver.Driver 接口下提供三种后端:
//   - wda:        【要证书·正式】WebDriverAgent,全 iOS 版本,现成、稳,有横幅。
//   - coredevice: 【不用证书】iOS 17+ CoreDevice HID,不装 app、无横幅,需真机联调 transport。
//   - trollstore: 【不用证书】iOS 14–16.6.1,TrollStore 装自研 cgo agent,无横幅、系统级。
//
// 本文件提供 Pick:按设备 iOS 版本 + 可用条件自动挑一个后端。三者都实现同一 driver.Driver,
// 上层(hub/MCP/flow/brain)不感知用的是哪个。
package agentios

import (
	"fmt"
	"strconv"
	"strings"

	"autogov1/agentios/coredevice"
	"autogov1/agentios/driver"
	"autogov1/agentios/trollstore"
	"autogov1/agentios/wda"
)

// Options 是挑后端所需的可用资源。给了哪个就说明哪条腿可用。
type Options struct {
	// WDABaseURL:已拉起并转发到本机的 WDA 地址(如 http://127.0.0.1:8100)。为空表示 WDA 不可用。
	WDABaseURL string
	// CoreDeviceConn:CoreDevice 的 RemoteXPC 传输(可传 coredevice.Unconnected 占位)。为 nil 表示不可用。
	CoreDeviceConn coredevice.Conn
	// TrollStoreBaseURL:设备上 TrollStore agent 的地址(经 Wi-Fi/转发)。为空表示 TrollStore 不可用。
	TrollStoreBaseURL string
	// PreferNoCert:true 时优先零证书后端(TrollStore/CoreDevice),WDA 仅兜底。默认 true。
	PreferNoCert bool
}

// maxTrollStoreVersion 是 TrollStore 覆盖的最高 iOS 版本(含)。
const maxTrollStoreVersion = "16.6.1"

// Pick 按设备版本与可用资源挑一个后端。
func Pick(info driver.DeviceInfo, opt Options) (driver.Driver, error) {
	trollOK := opt.TrollStoreBaseURL != "" && compareVersion(info.IOSFull, maxTrollStoreVersion) <= 0
	coreOK := opt.CoreDeviceConn != nil && info.IOSMajor >= 17
	wdaOK := opt.WDABaseURL != ""

	// 零证书优先:旧机 TrollStore,新机 CoreDevice。
	if opt.PreferNoCert || (!wdaOK) {
		if trollOK {
			return trollstore.New(opt.TrollStoreBaseURL), nil
		}
		if coreOK {
			return coredevice.New(opt.CoreDeviceConn), nil
		}
	}
	// 要证书/兜底:WDA。
	if wdaOK {
		return wda.New(opt.WDABaseURL, info), nil
	}
	// 非零证书优先且零证书腿也在,再挑一次。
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
