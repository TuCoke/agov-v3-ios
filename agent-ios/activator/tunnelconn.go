// tunnelconn.go:iOS 17+ 的 RemoteXPC 隧道接入。
//
// iOS 17+ 把 lockdown 服务藏到 QUIC 隧道后面,拉起 WDA(连 testmanagerd)前必须先有隧道。
// 隧道 agent 由 `ios tunnel start`(go-ios CLI,需【管理员】,建虚拟网卡 wintun)启动,默认在
// localhost:60105 提供隧道信息 HTTP API。本文件查询它,把隧道的 RSD 信息灌进 device——
// 照搬 go-ios 的 cli_device_resolution.go(resolveDevice)+ main.go(deviceWithRsdProvider)。
package main

import (
	"fmt"

	"github.com/danielpaulus/go-ios/ios"
	"github.com/danielpaulus/go-ios/ios/tunnel"
)

// enrichWithTunnel 从正在运行的隧道 agent 拿隧道信息并灌进 device(iOS 17+ 必需)。
func enrichWithTunnel(device ios.DeviceEntry, host string, port int) (ios.DeviceEntry, error) {
	udid := device.Properties.SerialNumber
	info, err := tunnel.TunnelInfoForDevice(udid, host, port)
	if err != nil {
		return device, fmt.Errorf("拿不到隧道信息(先以管理员跑 `ios tunnel start`?): %w", err)
	}
	device.UserspaceTUNPort = info.UserspaceTUNPort
	device.UserspaceTUN = info.UserspaceTUN

	// deviceWithRsdProvider 等价实现:连 RSD → 握手 → 拿带 RSD 的设备。
	rsdService, err := ios.NewWithAddrPortDevice(info.Address, info.RsdPort, device)
	if err != nil {
		return device, fmt.Errorf("连 RSD 失败 %s:%d: %w", info.Address, info.RsdPort, err)
	}
	defer rsdService.Close()
	rsdProvider, err := rsdService.Handshake()
	if err != nil {
		return device, fmt.Errorf("RSD 握手失败 %s:%d: %w", info.Address, info.RsdPort, err)
	}
	dev2, err := ios.GetDeviceWithAddress(udid, info.Address, rsdProvider)
	if err != nil {
		return device, err
	}
	dev2.UserspaceTUN = device.UserspaceTUN
	dev2.UserspaceTUNHost = device.UserspaceTUNHost
	dev2.UserspaceTUNPort = device.UserspaceTUNPort
	return dev2, nil
}
