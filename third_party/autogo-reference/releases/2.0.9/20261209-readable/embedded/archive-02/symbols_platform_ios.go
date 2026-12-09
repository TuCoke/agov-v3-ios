//go:build ios

package main

import (
	"github.com/Dasongzi1366/AutoGo/core"
	"reflect"
)

func getPlatformSymbols() map[string]map[string]reflect.Value {
	return map[string]map[string]reflect.Value{
		"github.com/Dasongzi1366/AutoGo/core/core": {

			// 函数
			"AppLaunch":             reflect.ValueOf(core.AppLaunch),
			"AppSelfBundleID":       reflect.ValueOf(core.AppSelfBundleID),
			"MainCaptureState":      reflect.ValueOf(core.MainCaptureState),
			"MainScreenState":       reflect.ValueOf((*core.MainScreenState)(nil)),
			"NotifyPost":            reflect.ValueOf(core.NotifyPost),
			"H264StreamSetCallback": reflect.ValueOf(core.H264StreamSetCallback),
			"SetEncoderParams":      reflect.ValueOf(core.SetEncoderParams),
			"StartEncoding":         reflect.ValueOf(core.StartEncoding),
			"StopEncoding":          reflect.ValueOf(core.StopEncoding),
		},
	}
}
