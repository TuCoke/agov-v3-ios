# device - 设备
---
device 模块提供与设备相关的信息与操作，例如屏幕参数、电量、内存、网络地址、亮度、唤醒与重启等。

以下是 `device` 包中定义的设备信息变量：

| **变量名** | **类型**   | **说明** |
|-----------|-----------|---------|
| `Model`   | `string`  | 设备机型标识。 |
| `Release` | `string`  | 系统版本，如 `"16.5"`。 |
| `Serial`  | `string`  | 设备序列号。 |

## GetDisplayInfo
<hr style="margin: 0;">

获取主屏幕的分辨率信息。

**返回** `width` {int} 逻辑宽度，`height` {int} 逻辑高度，`scale` {float64} 屏幕缩放因子，`rotation` {int} 旋转角度。

```go
width, height, scale, rotation := device.GetDisplayInfo()
fmt.Printf("屏幕: %dx%d, scale: %v, rotation: %d\n", width, height, scale, rotation)
```

## VpnStatus
<hr style="margin: 0;">

获取VPN状态(开启或关闭)

```go
status := device.VpnStatus()
```

## SetVPNEnabled
<hr style="margin: 0;">

设置VPN开关状态

- `enabled` {bool} 是否打开。

```go
device.SetVPNEnabled(true)
```

## SetWiFiEnabled
<hr style="margin: 0;">

设置WIFI开关状态

- `enabled` {bool} 是否打开。

```go
device.SetWiFiEnabled(true)
```

## GetBattery
<hr style="margin: 0;">

获取当前电量百分比。

```go
battery := device.GetBattery()
```

## GetBatteryStatus
<hr style="margin: 0;">

获取电池状态：`0` 未知，`1` 未充电，`2` 充电中，`3` 已充满。

```go
status := device.GetBatteryStatus()
```

## IsScreenOn
<hr style="margin: 0;">

判断屏幕是否点亮。

```go
isOn := device.IsScreenOn()
```

## IsScreenUnlock
<hr style="margin: 0;">

判断屏幕是否已解锁（未处于锁屏状态）。

```go
isUnlock := device.IsScreenUnlock()
```

## GetBrightness
<hr style="margin: 0;">

获取当前屏幕亮度，范围为 0~255。

```go
brightness := device.GetBrightness()
```

## GetTotalMem
<hr style="margin: 0;">

获取设备总内存，单位 KB。

```go
totalMem := device.GetTotalMem()
```

## GetAvailMem
<hr style="margin: 0;">

获取设备当前可用内存，单位 KB。

```go
availMem := device.GetAvailMem()
```

## WakeUp
<hr style="margin: 0;">

唤醒设备（点亮屏幕等）。

```go
device.WakeUp()
```

## KeepScreenOn
<hr style="margin: 0;">

保持屏幕常亮。

```go
device.KeepScreenOn()
```

## GetIp
<hr style="margin: 0;">

获取设备局域网 IPv4 地址（优先返回私有网段地址）。

```go
ip := device.GetIp()
```

## GetWifiMac
<hr style="margin: 0;">

获取 Wi‑Fi 网卡 MAC 地址（常见为 `en0` 接口）。

```go
wifiMac := device.GetWifiMac()
```

## Reboot
<hr style="margin: 0;">

重启设备。

```go
device.Reboot()
```
