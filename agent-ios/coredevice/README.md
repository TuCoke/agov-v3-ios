# coredevice — CoreDevice HID 后端(不用证书,iOS 17+)

**不装 app、无横幅、不用证书**。点击/滑动/键盘经 iOS 17+ 的 CoreDevice `dtuhidd` 守护注入原始 HID 报文;截图/起 App 经 CoreDevice 对应服务。控件树没有(走视觉),`DumpTree` 返回 `ErrNotSupported`。

## 已实现(字节级,可直接用)

- `hid.go` —— HID 报文构造:
  - `buildTouchscreenReport`(58 字节,rid 0x09,CONTACT 0xC2 / RELEASE 0x02)
  - `buildDigitizerReport`(19 字节,rid 0x13,动光标)
  - `buildKeyboardReport`(39 字节,rid 0x01,240 位用途位图)
  - 表面 `_ServiceID`:主触摸屏 257、手势 1281
- `keymap.go` —— ASCII→HID 键码(含 Shift);非 ASCII(中文等)`InputText` 明确报错,后续走剪贴板。
- `driver.go` —— Tap=CONTACT+RELEASE;Swipe=沿途多帧 CONTACT+末尾 RELEASE;LongPress=保持 CONTACT;文字=键盘位图按/放;按键=Indigo。

字节格式参考 pymobiledevice3 `remote/core_device/hid_service.py` 的实测标注,**我们用标准库自己实现**。

## 待自研:RemoteXPC 传输(`Conn` 的真实现)

`conn.go` 定义了 driver 依赖的最小接口 `Conn`;现在是 `Unconnected` 占位(调用返回 `ErrNotImplemented`)。要真机跑起来,需自研这条链(参考 pymobiledevice3 `remote/`):

```
usbmux → lockdown → RSD(Remote Service Discovery) → QUIC 隧道(RemoteXPC) → 调服务
  发 HID:   com.apple.coredevice.hid.universalhidservice   (SendHIDReport)
  发按键:   com.apple.coredevice.hid.indigo                (SendButton)
  截图:     com.apple.coredevice.screencaptureservice      (CaptureScreenshot)
  起 App:   com.apple.coredevice.appservice                (LaunchApp)
```

实现后把它传给 `coredevice.New(conn)` 即可。

## 关键坑:触摸鉴权门

pymobiledevice3 实测:不开一路 media stream,backboardd 会**静默丢弃**每个触摸。故 `Conn.OpenTouchGate` 预留了这个门。**但 MirrorUE 走 usbmux peer 时不需要**——所以设计成可选:传输若判断无需鉴权门,`OpenTouchGate` 返回 no-op Closer 即可。真机联调时先按需要鉴权门实现,跑通后再试去掉。

## 成熟度提醒

CoreDevice HID 是逆向态(hid_service.py 作者标注:dtuhidd 偶发 `Resetting gesture state then canceling`)。建议先用 pymobiledevice3(Python)在目标机型上验稳,再照它把传输移植到我们这套 Go `Conn`。
