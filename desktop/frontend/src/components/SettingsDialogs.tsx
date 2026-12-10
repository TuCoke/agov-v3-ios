import React, { useState } from 'react'
import { api, DEFAULT_GLOBAL_SETTINGS, GlobalSettings, ScanDeviceResult } from '../api'

export function GlobalSettingsDialog({
  settings,
  onSave,
  onClose,
}: {
  settings: GlobalSettings
  onSave: (next: GlobalSettings) => Promise<void>
  onClose: () => void
}) {
  const [form, setForm] = useState<GlobalSettings>({ ...settings })
  const [saving, setSaving] = useState(false)

  const set = <K extends keyof GlobalSettings>(k: K, v: GlobalSettings[K]) =>
    setForm((f) => ({ ...f, [k]: v }))

  const submit = async () => {
    setSaving(true)
    try {
      await onSave(form)
      onClose()
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-panel" style={{ width: 640, maxHeight: '86vh' }} onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <div className="modal-title">全局设置</div>
          <button className="btn btn-sm" onClick={onClose}>关闭</button>
        </div>
        <div className="modal-body settings-grid">
          <div className="settings-sec">
            <div className="settings-sec-title">小屏画面设置（省带宽图片流）</div>
            <div className="form-row">
              <label className="field-inline">帧率 <input type="number" className="input" value={form.wallFps} onChange={(e) => set('wallFps', Number(e.target.value) || 8)} /></label>
              <label className="field-inline">分辨率 <input type="number" className="input" value={form.wallRes} onChange={(e) => set('wallRes', Number(e.target.value) || 360)} /></label>
              <label className="field-inline">画质 <input type="number" className="input" value={form.wallQuality} onChange={(e) => set('wallQuality', Number(e.target.value) || 50)} /></label>
            </div>
          </div>

          <div className="settings-sec">
            <div className="settings-sec-title">大屏画面设置（v4 SDK 硬件 H.264 + AAC 音频）</div>
            <div className="form-row">
              <label className="field-inline">帧率 <input type="number" className="input" value={form.controlFps} onChange={(e) => set('controlFps', Number(e.target.value) || 30)} /></label>
              <label className="field-inline">长边分辨率 <input type="number" className="input" value={form.controlRes} onChange={(e) => set('controlRes', Number(e.target.value) || 1280)} /></label>
              <label className="field-inline">窗口高度 <input type="number" className="input" value={form.controlHeight} onChange={(e) => set('controlHeight', Number(e.target.value) || 740)} /></label>
            </div>
            <div className="form-row" style={{ flexWrap: 'wrap', marginTop: 8 }}>
              <label className="chk-label"><input type="checkbox" checked={form.controlAutoTop} onChange={(e) => set('controlAutoTop', e.target.checked)} /> 打开时自动置顶</label>
              <label className="chk-label"><input type="checkbox" checked={form.controlRememberPos} onChange={(e) => set('controlRememberPos', e.target.checked)} /> 记住窗口位置</label>
              <label className="chk-label"><input type="checkbox" checked={form.controlMultiOpen} onChange={(e) => set('controlMultiOpen', e.target.checked)} /> 允许大屏多开</label>
              <label className="chk-label"><input type="checkbox" checked={form.controlAudio} onChange={(e) => set('controlAudio', e.target.checked)} /> 播放音频（安卓 11+）</label>
            </div>
          </div>

          <div className="settings-sec">
            <div className="settings-sec-title">同步操作防风控设置</div>
            <div className="form-row">
              <label className="field-inline">随机落点偏移(px) <input type="number" className="input" value={form.syncOffsetPx} onChange={(e) => set('syncOffsetPx', Number(e.target.value) || 0)} /></label>
              <label className="field-inline">最小延时(ms) <input type="number" className="input" value={form.syncDelayMinMs} onChange={(e) => set('syncDelayMinMs', Number(e.target.value) || 0)} /></label>
              <label className="field-inline">最大延时(ms) <input type="number" className="input" value={form.syncDelayMaxMs} onChange={(e) => set('syncDelayMaxMs', Number(e.target.value) || 0)} /></label>
            </div>
          </div>

          <div className="settings-sec">
            <div className="settings-sec-title">设备、传输与快捷键</div>
            <div className="form-row" style={{ flexWrap: 'wrap', marginBottom: 8 }}>
              <label className="chk-label"><input type="checkbox" checked={form.keepScreenOn} onChange={(e) => set('keepScreenOn', e.target.checked)} /> 保持手机始终亮屏</label>
              <label className="chk-label"><input type="checkbox" checked={form.screenshotPerDevice} onChange={(e) => set('screenshotPerDevice', e.target.checked)} /> 每台设备单独截图目录</label>
              <label className="field-inline">上传并发数 <input type="number" className="input" style={{ width: 64 }} value={form.uploadThreads} onChange={(e) => set('uploadThreads', Number(e.target.value) || 4)} /></label>
            </div>
            <div className="form-row">
              <label className="field-inline">上一台快捷键 <input className="input" style={{ width: 64 }} value={form.shortcutPrev} onChange={(e) => set('shortcutPrev', e.target.value.slice(0, 4))} /></label>
              <label className="field-inline">下一台快捷键 <input className="input" style={{ width: 64 }} value={form.shortcutNext} onChange={(e) => set('shortcutNext', e.target.value.slice(0, 4))} /></label>
              <label className="field-inline">开关映射 <input className="input" style={{ width: 64 }} value={form.shortcutKeymap} onChange={(e) => set('shortcutKeymap', e.target.value.slice(0, 4))} /></label>
            </div>
          </div>
        </div>
        <div className="modal-footer">
          <button className="btn" onClick={() => setForm({ ...DEFAULT_GLOBAL_SETTINGS })}>恢复默认</button>
          <div className="form-row">
            <button className="btn" onClick={onClose}>取消</button>
            <button className="btn btn-primary" disabled={saving} onClick={submit}>
              {saving ? '保存中…' : '保存设置'}
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}

const NETWORK_MODES: { id: GlobalSettings['networkMode']; title: string; desc: string }[] = [
  { id: 'usb', title: 'USB 直连', desc: '仅通过 USB 数据线连接安卓设备，延迟最低、最稳定' },
  { id: 'lan', title: '局域网模式', desc: '支持 USB + 拔线 Wi-Fi 局域网自动无缝切换（推荐）' },
  { id: 'ipv4', title: 'IPv4 公网直连', desc: '路由器端口转发后，跨网直连远程手机群' },
  { id: 'ipv6', title: 'IPv6 直连', desc: '家庭宽带公网 IPv6 免中转直连，不花带宽费' },
  { id: 'frp', title: 'FRP 内网穿透', desc: '自建 frps 服务器，通过加密隧道远程控机' },
  { id: 'cloud', title: 'AGOV 云转发', desc: '接入 AGOV Server 自动签发中转凭证，零配置开箱即用' },
]

export function NetworkSettingsDialog({
  settings,
  onSave,
  onOpenCloud,
  onClose,
}: {
  settings: GlobalSettings
  onSave: (next: GlobalSettings) => Promise<void>
  onOpenCloud: () => void
  onClose: () => void
}) {
  const [mode, setMode] = useState<GlobalSettings['networkMode']>(settings.networkMode)
  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-panel" style={{ width: 580 }} onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <div className="modal-title">网络设置 — 选择设备连接方式</div>
          <button className="btn btn-sm" onClick={onClose}>关闭</button>
        </div>
        <div className="modal-body" style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10 }}>
          {NETWORK_MODES.map((m) => (
            <div
              key={m.id}
              className={`net-mode-card ${mode === m.id ? 'active' : ''}`}
              onClick={() => setMode(m.id)}
            >
              <div className="net-mode-title">{m.title}</div>
              <div className="muted" style={{ fontSize: 12, marginTop: 4 }}>{m.desc}</div>
            </div>
          ))}
        </div>
        <div className="modal-footer">
          <button className="btn" onClick={() => { onClose(); onOpenCloud() }}>配置云转 / FRP 服务器</button>
          <div className="form-row">
            <button className="btn" onClick={onClose}>取消</button>
            <button
              className="btn btn-primary"
              onClick={async () => {
                await onSave({ ...settings, networkMode: mode })
                onClose()
              }}
            >
              确定
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}

export function ScanDevicesDialog({
  onClose,
  onRefresh,
  onToast,
}: {
  onClose: () => void
  onRefresh: () => void
  onToast: (msg: string) => void
}) {
  const [startIp, setStartIp] = useState('192.168.10.1')
  const [endIp, setEndIp] = useState('192.168.10.254')
  const [port, setPort] = useState(18821)
  const [scanning, setScanning] = useState(false)
  const [results, setResults] = useState<ScanDeviceResult[]>([])
  const [iosHost, setIosHost] = useState('192.168.10.165:8820')
  const [iosAlias, setIosAlias] = useState('iPhone')

  const scan = async () => {
    setScanning(true)
    try {
      const list = await api.scanLAN(startIp, endIp, port)
      setResults(list)
      onToast(`扫描完成：发现 ${list.length} 台在线设备`)
    } catch (e) {
      onToast((e as Error).message)
    } finally {
      setScanning(false)
    }
  }

  const addScanned = async (r: ScanDeviceResult) => {
    try {
      if (r.platform === 'ios') {
        await api.addIOS(`${r.ip}:${r.port}`, '', r.model)
      } else {
        onToast(`已发现 ${r.ip}:${r.port}，请保持同一局域网并刷新列表`)
      }
      onRefresh()
    } catch (e) {
      onToast((e as Error).message)
    }
  }

  const addIOSManual = async () => {
    try {
      await api.addIOS(iosHost.trim(), '', iosAlias.trim() || 'iPhone')
      onRefresh()
      onToast('已添加 iOS 设备')
      onClose()
    } catch (e) {
      onToast((e as Error).message)
    }
  }

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-panel" style={{ width: 660 }} onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <div className="modal-title">扫描局域网设备 & 添加 iOS</div>
          <button className="btn btn-sm" onClick={onClose}>关闭</button>
        </div>
        <div className="modal-body" style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
          <div className="settings-sec">
            <div className="settings-sec-title">局域网 IP 段扫描</div>
            <div className="form-row">
              <input className="input" value={startIp} onChange={(e) => setStartIp(e.target.value)} placeholder="起始 IP" />
              <span className="muted">~</span>
              <input className="input" value={endIp} onChange={(e) => setEndIp(e.target.value)} placeholder="结束 IP" />
              <select className="input" style={{ width: 170 }} value={port} onChange={(e) => setPort(Number(e.target.value))}>
                <option value={18821}>Android Agent (18821)</option>
                <option value={8820}>iOS AGScript (8820)</option>
                <option value={5555}>网络 ADB (5555)</option>
              </select>
              <button className="btn btn-primary" disabled={scanning} onClick={scan}>
                {scanning ? '扫描中…' : '开始扫描'}
              </button>
            </div>
            {results.length > 0 && (
              <div className="table-scroll" style={{ maxHeight: 180, marginTop: 10 }}>
                <table className="data-table">
                  <thead>
                    <tr>
                      <th>IP 地址</th>
                      <th>端口</th>
                      <th>识别类型</th>
                      <th>操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    {results.map((r) => (
                      <tr key={`${r.ip}:${r.port}`}>
                        <td className="mono">{r.ip}</td>
                        <td>{r.port}</td>
                        <td>{r.model}</td>
                        <td><button className="btn btn-sm btn-primary" onClick={() => addScanned(r)}>添加</button></td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>

          <div className="settings-sec">
            <div className="settings-sec-title">快速添加 iPhone（AGScript:8820）</div>
            <div className="form-row">
              <input className="input" value={iosHost} onChange={(e) => setIosHost(e.target.value)} placeholder="192.168.x.x:8820" />
              <input className="input" style={{ width: 140 }} value={iosAlias} onChange={(e) => setIosAlias(e.target.value)} placeholder="备注名" />
              <button className="btn btn-primary" onClick={addIOSManual}>添加 iOS</button>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
