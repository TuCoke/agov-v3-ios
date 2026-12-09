package main

import "reflect"

func getPackageVariables() map[string]map[string]bool {
	result := getSDKVariables()
	extra := map[string]map[string]bool{
		"github.com/eclipse/paho.mqtt.golang": {
			"CRITICAL":                   true,
			"DEBUG":                      true,
			"ERROR":                      true,
			"ErrInvalidQos":              true,
			"ErrInvalidTopicEmptyString": true,
			"ErrInvalidTopicMultilevel":  true,
			"ErrNotConnected":            true,
			"TimedOut":                   true,
			"WARN":                       true,
		},
		"github.com/gin-gonic/gin": {
			"DebugPrintFunc":      true,
			"DebugPrintRouteFunc": true,
			"DefaultErrorWriter":  true,
			"DefaultWriter":       true,
		},
		"github.com/liyue201/goqr": {
			"ErrDataEcc":         true,
			"ErrDataOverflow":    true,
			"ErrDataUnderflow":   true,
			"ErrFormatEcc":       true,
			"ErrInvalidGridSize": true,
			"ErrInvalidVersion":  true,
			"ErrNoQRCode":        true,
			"ErrOutOfRange":      true,
			"ErrUnknownDataType": true,
		},
		"github.com/tidwall/gjson": {
			"DisableEscapeHTML": true,
			"DisableModifiers":  true,
		},
	}
	for k, v := range extra {
		result[k] = v
	}
	return result
}

func getAllSymbols() map[string]map[string]reflect.Value {
	result := map[string]map[string]reflect.Value{}
	for k, v := range getPlatformSymbols() {
		result[k] = v
	}
	for k, v := range getSDKSymbols() {
		result[k] = v
	}
	for k, v := range getEmbedCompatSymbols() {
		result[k] = v
	}
	for k, v := range getGinSymbols() {
		result[k] = v
	}
	for k, v := range getWebsocketSymbols() {
		result[k] = v
	}
	for k, v := range getGjsonSymbols() {
		result[k] = v
	}
	for k, v := range getGoqrSymbols() {
		result[k] = v
	}
	for k, v := range getPahoMQTTSymbols() {
		result[k] = v
	}
	return result
}
