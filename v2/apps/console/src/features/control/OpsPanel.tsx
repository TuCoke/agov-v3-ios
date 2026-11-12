import { useEffect, useRef, useState } from 'react'
import { Menu, Popover } from '@mantine/core'
import { connMeta, onServerMsg, targets, useStore } from '../../app/store'
import type { Box } from '../../shared/types'
import { supportsCommand, supportsKey } from '../../shared/deviceCapabilities'

// 设备操控。两种形态,同一套逻辑/状态:
//   variant='rail'(桌面)—— 竖排图标条(仿艾琳),多控件的收进弹层;
//   variant='panel'(手机,默认)—— 底部抽屉里的宽面板,原样保留。
// 【为什么不拆两个组件】YOLO/OCR 的实时叠框 + 找图上传这些逻辑一份就够,拆开必然两处维护、迟早不一致。
//
// rail 里那几个【设备级】动作(置顶/文件/上一台下一台/档案移除)不属于操控本身,
// 由 DeviceDetail 传回调进来;没传就不显示对应图标。
export function OpsPanel({
  screenRef,
  yoloOverlayRef,
  isMobile,
  variant = 'panel',
  pinned = false,
  onPinToggle,
  onOpenFiles,
  onPrev,
  onNext,
  onEdit,
  onRemove,
}: {
  screenRef: React.RefObject<HTMLCanvasElement>
  yoloOverlayRef: React.RefObject<HTMLCanvasElement>
  isMobile?: boolean
  variant?: 'panel' | 'rail'
  pinned?: boolean
  onPinToggle?: () => void
  onOpenFiles?: () => void
  onPrev?: () => void
  onNext?: () => void
  onEdit?: () => void
  onRemove?: () => void
}) {
  const send = useStore((s) => s.send)
  const openId = useStore((s) => s.openId)
  const selected = useStore((s) => s.selected)
  const dev = useStore((s) => s.devices.find((d) => d.id === s.openId))
  const frpcUrl = useStore((s) => s.settings.frpcUrl)
  const setSettingsOpen = useStore((s) => s.setSettingsOpen)

  const [txt, setTxt] = useState('')
  const [appInput, setAppInput] = useState('')
  const [appBatch, setAppBatch] = useState(false)
  const [taskInput, setTaskInput] = useState('')
  const [taskResult, setTaskResult] = useState('')
  const [aiResult, setAiResult] = useState('')
  const [keepAlive, setKeepAlive] = useState(false)
  const [yoloResult, setYoloResult] = useState('实时检测:你操作屏幕,框会跟着刷新')
  const [yoloLive, setYoloLive] = useState(false)
  const [ocrResult, setOcrResult] = useState('实时 OCR:识别屏上文字,框+文字跟着刷新')
  const [ocrLive, setOcrLive] = useState(false)
  const [ftThresh, setFtThresh] = useState('0.65')
  const [ftBatch, setFtBatch] = useState(false)
  const [ftResult, setFtResult] = useState('')
  const ftFileRef = useRef<HTMLInputElement>(null)

  const yoloLiveRef = useRef(false)
  yoloLiveRef.current = yoloLive
  const ocrLiveRef = useRef(false)
  ocrLiveRef.current = ocrLive

  const sendCmd = (id: string, cmd: unknown) => send({ type: 'cmd', deviceId: id, cmd })
  const canKey = (key: number) => targets().length > 0 && targets().every((id) => supportsKey(useStore.getState().devices.find((d) => d.id === id), key))
  const canKeepAlive = targets().length > 0 && targets().every((id) => supportsCommand(useStore.getState().devices.find((d) => d.id === id), 'keepalive'))
  const allKey = (key: number) => { if (canKey(key)) targets().forEach((id) => sendCmd(id, { cmd: 'key', key })) }

  function drawYolo(boxes: Box[]) {
    const scr = screenRef.current
    const ov = yoloOverlayRef.current
    if (!scr || !ov) return
    const w = scr.clientWidth || scr.width
    const h = scr.clientHeight || scr.height
    ov.width = w; ov.height = h; ov.style.width = w + 'px'; ov.style.height = h + 'px'
    const ctx = ov.getContext('2d')!
    ctx.clearRect(0, 0, w, h)
    ctx.lineWidth = 2; ctx.font = '13px system-ui'; ctx.textBaseline = 'top'
    for (const b of boxes || []) {
      const x = b.x * w, y = b.y * h, bw = b.w * w, bh = b.h * h
      ctx.strokeStyle = '#22c55e'; ctx.strokeRect(x, y, bw, bh)
      const t = (b.label || '') + ' ' + Math.round((b.score || 0) * 100) + '%'
      const tw = ctx.measureText(t).width + 6
      ctx.fillStyle = '#22c55e'; ctx.fillRect(x, Math.max(0, y - 16), tw, 16)
      ctx.fillStyle = '#000'; ctx.fillText(t, x + 3, Math.max(0, y - 16) + 1)
    }
  }
  const clearYolo = () => {
    const ov = yoloOverlayRef.current
    if (ov) ov.getContext('2d')!.clearRect(0, 0, ov.width, ov.height)
  }
  const sendYolo = () => { if (openId) send({ type: 'yolo', deviceId: openId }) }
  const sendOcr = () => { if (openId) send({ type: 'ocr', deviceId: openId }) }

  useEffect(() => {
    const off = onServerMsg((m: any) => {
      const cur = useStore.getState().openId
      switch (m.type) {
        case 'task_result':
          setTaskResult((m.ok ? '✅ ' : '❌ ') + (m.msg || ''))
          break
        case 'agent_result':
          setAiResult((m.ok ? '✅ ' : '❌ ') + (m.msg || ''))
          break
        case 'findtap_result':
          setFtResult((r) => (m.ok ? '✅' : '❌') + ' ' + (m.deviceId || '') + ' ' + (m.msg || '') + '\n' + r)
          break
        case 'yolo_result':
          setYoloResult((m.ok ? '✅ ' : '❌ ') + (m.msg || ''))
          if (!m.deviceId || m.deviceId === cur) {
            drawYolo(m.boxes || [])
            if (yoloLiveRef.current && m.deviceId === cur) setTimeout(sendYolo, 400)
          }
          break
        case 'ocr_result':
          setOcrResult((m.ok ? '✅ ' : '❌ ') + (m.msg || ''))
          if (!m.deviceId || m.deviceId === cur) {
            drawYolo(m.boxes || [])
            if (ocrLiveRef.current && m.deviceId === cur) setTimeout(sendOcr, 200)
          }
          break
      }
    })
    return off
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  useEffect(() => {
    setYoloLive(false)
    setOcrLive(false)
    clearYolo()
    setKeepAlive(false)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [openId])

  const setLive = (on: boolean) => { setYoloLive(on); if (on) sendYolo() }
  const setLiveOcr = (on: boolean) => { setOcrLive(on); if (on) sendOcr() }
  const stopAllBrain = () => { send({ type: 'brain_stop_all' }); setAiResult('⏹ 已请求停止全部任务…') }

  const launchApp = () => {
    const v = appInput.trim()
    if (!v) return
    const msg: any = { type: 'launch', app: v }
    if (appBatch && selected.size) msg.deviceIds = [...selected]
    else if (openId) msg.deviceId = openId
    else return
    send(msg)
  }
  const toggleKeepAlive = () => {
    const on = !keepAlive
    setKeepAlive(on)
    targets().forEach((id) => sendCmd(id, { cmd: 'keepalive', action: on ? 1 : 0 }))
  }
  const switchConn = (to: string) => targets().forEach((id) => sendCmd(id, { cmd: 'switch_conn', text: to }))
  const switchPublic = () => {
    if (!frpcUrl) { if (confirm('还没配置公网地址,现在去设置?')) setSettingsOpen(true); return }
    switchConn(frpcUrl)
  }
  const sendText = () => { if (txt) targets().forEach((id) => sendCmd(id, { cmd: 'text', text: txt })) }

  const runFindtap = async () => {
    const f = ftFileRef.current?.files?.[0]
    if (!f) { alert('先选一张模板图(要找的图标/按钮的截图)'); return }
    const thresh = parseFloat(ftThresh) || 0.75
    let b64: string
    try { b64 = await fileToPngB64(f) } catch { alert('图片读取失败'); return }
    setFtResult('下发中…')
    if (ftBatch && selected.size) send({ type: 'findtap', deviceIds: [...selected], tpl: b64, thresh, tap: true })
    else if (openId) send({ type: 'findtap', deviceId: openId, tpl: b64, thresh, tap: true })
    else alert('先打开一台设备,或勾选批量')
  }

  // 识别/文本/开App/连接方式 这几组控件两种形态都要用,抽出来复用。
  const connBlock = !supportsCommand(dev, 'switch_conn') ? (<div className="hint">当前设备使用独立 iOS Agent；连接地址请在手机的 Agent 设置中修改，不使用 ADB。</div>) : (
    <div className="row">
      <button className="opbtn" title="改用 adb 隧道(USB/本机转发 127.0.0.1);需 USB 插着" onClick={() => switchConn('adb')}>切到 ADB</button>
      <button className="opbtn" title="改用局域网直连(WiFi);切过去后可拔 USB。不通会自动退回 ADB" onClick={() => switchConn('lan')}>切到 WiFi</button>
      <button className="opbtn" title={frpcUrl ? '经公网(frp)连接:' + frpcUrl : '未配置公网地址——点右上角 ⚙ 设置里填 frpc 地址'} onClick={switchPublic}>切到公网{frpcUrl ? '' : ' ⚙'}</button>
    </div>
  )
  const textBlock = (
    <div className="txt">
      <input value={txt} onChange={(e) => setTxt(e.target.value)} placeholder="输入文本…" onKeyDown={(e) => e.key === 'Enter' && sendText()} />
      <button className="opbtn" style={{ flex: '0 0 auto' }} onClick={sendText}>发送</button>
    </div>
  )
  const appBlock = (
    <div className="txt">
      <input value={appInput} onChange={(e) => setAppInput(e.target.value)} onKeyDown={(e) => e.key === 'Enter' && launchApp()} placeholder="应用名称、Android 包名或 iOS bundleId" />
      <label className="hint" style={{ flex: '0 0 auto', display: 'flex', alignItems: 'center', gap: 4 }}>
        <input type="checkbox" checked={appBatch} onChange={(e) => setAppBatch(e.target.checked)} />批量
      </label>
      <button className="opbtn" style={{ flex: '0 0 auto' }} onClick={launchApp}>打开</button>
    </div>
  )
  const toolsBlock = (
    <>
      <details className="acc">
        <summary>🔀 自动化(识别→点击)</summary>
        <div className="acc-body">
          <div className="txt">
            <input value={taskInput} onChange={(e) => setTaskInput(e.target.value)} placeholder="指令,如:点击设置" />
            <button className="opbtn" style={{ flex: '0 0 auto' }} onClick={() => {
              const ins = taskInput.trim(); if (!ins || !openId) return
              setTaskResult('识别中…'); send({ type: 'task', deviceId: openId, instruction: ins, recognizer: '', tap: true })
            }}>执行</button>
          </div>
          <div className="hint">{taskResult}</div>
        </div>
      </details>
      <details className="acc">
        <summary>🎯 YOLO 目标检测(端上 ncnn)</summary>
        <div className="acc-body">
          <div className="row">
            <button className="opbtn" disabled={!supportsCommand(dev, 'yolo')} onClick={() => { if (openId) { setYoloResult('检测中…'); sendYolo() } }}>检测一次</button>
            <button className={'opbtn' + (yoloLive ? ' on' : '')} disabled={!supportsCommand(dev, 'yolo')} onClick={() => { if (!openId) { alert('先打开一台设备'); return } setLive(!yoloLive) }}>{yoloLive ? '停止实时' : '开启实时'}</button>
            <button className="opbtn" onClick={() => { clearYolo(); setYoloResult('') }}>清框</button>
          </div>
          <div className="hint">{yoloResult}</div>
        </div>
      </details>
      <details className="acc">
        <summary>🔤 OCR 文字识别(端上 PP-OCRv5)</summary>
        <div className="acc-body">
          <div className="row">
            <button className="opbtn" disabled={!supportsCommand(dev, 'ocr')} onClick={() => { if (openId) { setOcrResult('识别中…'); sendOcr() } }}>识别一次</button>
            <button className={'opbtn' + (ocrLive ? ' on' : '')} disabled={!supportsCommand(dev, 'ocr')} onClick={() => { if (!openId) { alert('先打开一台设备'); return } setLiveOcr(!ocrLive) }}>{ocrLive ? '停止实时' : '开启实时'}</button>
            <button className="opbtn" onClick={() => { clearYolo(); setOcrResult('') }}>清框</button>
          </div>
          <div className="hint">{ocrResult}</div>
        </div>
      </details>
      <details className="acc">
        <summary>🔍 找图点击(上传图·端上 OpenCV)</summary>
        <div className="acc-body">
          <div className="txt"><input type="file" ref={ftFileRef} accept="image/*" style={{ flex: 1 }} /></div>
          <div className="txt">
            <input value={ftThresh} onChange={(e) => setFtThresh(e.target.value)} style={{ flex: 1 }} title="置信阈值 0-1(上传图有缩放损失,建议 0.6-0.7)" />
            <label className="hint" style={{ flex: '0 0 auto', display: 'flex', alignItems: 'center', gap: 4 }}>
              <input type="checkbox" checked={ftBatch} onChange={(e) => setFtBatch(e.target.checked)} />批量已选
            </label>
            <button className="opbtn" style={{ flex: '0 0 auto' }} onClick={runFindtap}>找并点</button>
          </div>
          <div className="hint" style={{ whiteSpace: 'pre-wrap' }}>{ftResult}</div>
        </div>
      </details>
    </>
  )

  // ============================ 桌面:竖排图标条 ============================
  if (variant === 'rail') {
    return (
      <div className="ops-rail">
        {onPinToggle && (
          <button className={'rbtn' + (pinned ? ' on' : '')} title="窗口置顶(常在最前)" onClick={onPinToggle} aria-label="窗口置顶">
            {ICO.pin}
          </button>
        )}
        {onOpenFiles && (
          <button className="rbtn file" title="文件管理(本地 ↔ 设备)" onClick={onOpenFiles} aria-label="文件管理">{ICO.folder}</button>
        )}

        {/* 连接方式拆成三个独立图标,当前所在的那个高亮(取代原来的弹层) */}
        <div className="rsep" />
        <button className={'rbtn' + (dev?.conn === 'adb' ? ' on' : '')} title="切到 ADB(USB/本机转发 127.0.0.1;需 USB 插着)" onClick={() => switchConn('adb')} aria-label="切到ADB">{ICO.usb}</button>
        <button className={'rbtn' + (dev?.conn === 'lan' ? ' on' : '')} title="切到 WiFi(局域网直连;切过去后可拔 USB,不通自动退回 ADB)" onClick={() => switchConn('lan')} aria-label="切到WiFi">{ICO.wifi}</button>
        <button className={'rbtn' + (dev?.conn === 'wan' ? ' on' : '')} title={frpcUrl ? '切到公网(frp):' + frpcUrl : '切到公网(未配置——点右上角 ⚙ 设置里填 frpc 地址)'} onClick={switchPublic} aria-label="切到公网">{ICO.globe}</button>

        {/* 电源组拆成三个独立图标(取代原来的弹层) */}
        <div className="rsep" />
        <button className="rbtn" title="电源键(锁屏/亮屏切换)" disabled={!canKey(26)} onClick={() => allKey(26)} aria-label="电源键">{ICO.power}</button>
        <button className="rbtn" title="亮屏" onClick={() => targets().forEach((id) => sendCmd(id, { cmd: 'wake' }))} aria-label="亮屏">{ICO.sun}</button>
        <button className={'rbtn' + (keepAlive ? ' on' : '')} title="息屏保活:CPU唤醒锁+关doze,息屏也在线可远程唤醒(费电)" disabled={!canKeepAlive} onClick={toggleKeepAlive} aria-label="息屏保活">{ICO.zap}</button>

        <div className="rsep" />
        <button className="rbtn" title="音量 +" disabled={!canKey(24)} onClick={() => allKey(24)} aria-label="音量+">{ICO.volUp}</button>
        <button className="rbtn" title="音量 −" disabled={!canKey(25)} onClick={() => allKey(25)} aria-label="音量-">{ICO.volDown}</button>
        <button className="rbtn" title="截屏刷新(刷新缩略图)" onClick={() => targets().forEach((id) => sendCmd(id, { cmd: 'snap' }))} aria-label="截屏">{ICO.camera}</button>

        <RailPop label="文本输入" icon={ICO.text}>
          <h4>文本输入</h4>
          {textBlock}
        </RailPop>
        <RailPop label="打开 App(免视觉)" icon={ICO.rocket}>
          <h4>🚀 打开 App</h4>
          {appBlock}
        </RailPop>
        <RailPop label="识别 · 自动化 · 找图" icon={ICO.scan} width={320}>
          {toolsBlock}
          <div className="row" style={{ marginTop: 6 }}>
            <span className="hint" style={{ flex: 1 }}>{aiResult || 'AI 指令与思考在中间会话里'}</span>
            <button className="opbtn" onClick={stopAllBrain} title="掐掉所有设备上正在跑的 AI 任务">全部停止</button>
          </div>
        </RailPop>

        {(onEdit || onRemove) && (
          <Menu shadow="md" width={170} position="left-start" withinPortal>
            <Menu.Target>
              <button className="rbtn" title="更多(重命名 / 移除)" aria-label="更多">{ICO.dots}</button>
            </Menu.Target>
            <Menu.Dropdown>
              {onEdit && <Menu.Item leftSection={<span>✏</span>} onClick={onEdit}>重命名 / 分组</Menu.Item>}
              {onRemove && <Menu.Item color="red" leftSection={<span>🗑</span>} onClick={onRemove}>移除AI员工</Menu.Item>}
            </Menu.Dropdown>
          </Menu>
        )}

        {(onPrev || onNext) && <div className="rsep" />}
        {onPrev && <button className="rbtn" title="上一台设备" onClick={onPrev} aria-label="上一台">{ICO.up}</button>}
        {onNext && <button className="rbtn" title="下一台设备" onClick={onNext} aria-label="下一台">{ICO.down}</button>}

        <div className="fill" />
        {/* 全部停止:急停放在常驻可见的底部组(原来被塞进「识别」弹层里,要点开才找得到 ——
            AI 会点错,急停必须一眼就够得着)。红色,和导航键区分开。 */}
        <button className="rbtn stop" title="全部停止:掐掉所有设备上正在跑的 AI 任务" onClick={stopAllBrain} aria-label="全部停止">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor"><rect x="5" y="5" width="14" height="14" rx="2" /></svg>
        </button>
        <button className="rbtn nav" title="返回" disabled={!canKey(4)} onClick={() => allKey(4)} aria-label="返回">{ICO.back}</button>
        <button className="rbtn nav" title="主页" disabled={!canKey(3)} onClick={() => allKey(3)} aria-label="主页">{ICO.home}</button>
        <button className="rbtn nav" title="多任务" disabled={!canKey(187)} onClick={() => allKey(187)} aria-label="多任务">{ICO.recents}</button>
      </div>
    )
  }

  // ============================ 手机:宽面板(抽屉里)============================
  return (
    <div className="ops" style={isMobile ? { width: '100%', maxHeight: 'none', overflow: 'visible' } : undefined}>
      <h4>导航</h4>
      <div className="row">
        <button className="opbtn" disabled={!canKey(4)} onClick={() => allKey(4)}>◁ 返回</button>
        <button className="opbtn" disabled={!canKey(3)} onClick={() => allKey(3)}>○ 主页</button>
        <button className="opbtn" disabled={!canKey(187)} onClick={() => allKey(187)}>▢ 多任务</button>
      </div>
      <h4>系统</h4>
      <div className="row">
        <button className="opbtn" disabled={!canKey(24)} onClick={() => allKey(24)}>音量+</button>
        <button className="opbtn" disabled={!canKey(25)} onClick={() => allKey(25)}>音量−</button>
        <button className="opbtn" disabled={!canKey(26)} onClick={() => allKey(26)}>电源</button>
      </div>
      <div className="row">
        <button className="opbtn" onClick={() => targets().forEach((id) => sendCmd(id, { cmd: 'wake' }))}>亮屏</button>
        <button className={'opbtn' + (keepAlive ? ' on' : '')} title="息屏保活:CPU唤醒锁+关doze,息屏也在线可远程唤醒(费电)" disabled={!canKeepAlive} onClick={toggleKeepAlive}>{keepAlive ? '保活开' : '息屏保活'}</button>
      </div>
      <h4>连接方式{dev?.conn ? <> · 当前 <span className={'cbadge ' + connMeta(dev.conn).cls}>{connMeta(dev.conn).label}</span></> : ''}</h4>
      {connBlock}
      <h4>文本输入</h4>
      {textBlock}
      <h4>🚀 打开 App(免视觉)</h4>
      {appBlock}
      <h4>🤖 AI 执行</h4>
      <div className="row">
        <span className="hint" style={{ flex: 1 }}>{aiResult || '指令和每一步的思考在中间的会话里'}</span>
        <button className="opbtn" onClick={stopAllBrain} title="掐掉所有设备上正在跑的 MCP 任务">全部停止</button>
      </div>
      {toolsBlock}
      <div className="tip">💡 画面里可直接点击/拖动操控手机。</div>
    </div>
  )
}

// 弹层图标按钮:点开一个 Mantine Popover,里面塞多控件(复用 .opbtn/.row/.txt/.acc)。
function RailPop({ label, icon, width = 260, children }: { label: string; icon: React.ReactNode; width?: number; children: React.ReactNode }) {
  return (
    <Popover position="left-start" withinPortal shadow="md" width={width} trapFocus>
      <Popover.Target>
        <button className="rbtn" title={label} aria-label={label}>{icon}</button>
      </Popover.Target>
      <Popover.Dropdown>
        <div className="rail-pop">{children}</div>
      </Popover.Dropdown>
    </Popover>
  )
}

function fileToPngB64(f: File): Promise<string> {
  return new Promise((res, rej) => {
    const img = new Image()
    img.onload = () => {
      const c = document.createElement('canvas')
      c.width = img.naturalWidth; c.height = img.naturalHeight
      c.getContext('2d')!.drawImage(img, 0, 0)
      const s = c.toDataURL('image/png')
      URL.revokeObjectURL(img.src)
      res(s.slice(s.indexOf(',') + 1))
    }
    img.onerror = rej
    img.src = URL.createObjectURL(f)
  })
}

// 竖排图标条用的图标(线性,和 styles.css 的 .rbtn svg 配套)。
const ICO = {
  pin: (<svg viewBox="0 0 24 24"><path d="M12 3v7" /><path d="M8 10h8l1.5 4h-11L8 10z" /><path d="M12 14v7" /></svg>),
  folder: (<svg viewBox="0 0 24 24"><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" /></svg>),
  link: (<svg viewBox="0 0 24 24"><path d="M9 15l6-6" /><path d="M10.5 6.5l1-1a3.5 3.5 0 0 1 5 5l-1 1" /><path d="M13.5 17.5l-1 1a3.5 3.5 0 0 1-5-5l1-1" /></svg>),
  power: (<svg viewBox="0 0 24 24"><path d="M12 3v9" /><path d="M6.6 6.6a8 8 0 1 0 10.8 0" /></svg>),
  sun: (<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="4" /><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" /></svg>),
  zap: (<svg viewBox="0 0 24 24"><path d="M13 2L4 14h6l-1 8 9-12h-6l1-8z" /></svg>),
  usb: (<svg viewBox="0 0 24 24"><circle cx="12" cy="21" r="1.3" /><path d="M12 21V4" /><path d="M9.5 6.5L12 4l2.5 2.5" /><path d="M12 13l4-2.2" /><circle cx="16.4" cy="10.2" r="1.1" /><path d="M12 16l-3.6-2v-2.3" /><rect x="6.9" y="9.4" width="3" height="2.3" rx="0.4" /></svg>),
  wifi: (<svg viewBox="0 0 24 24"><path d="M2.5 9a15 15 0 0 1 19 0" /><path d="M5.5 12.5a10 10 0 0 1 13 0" /><path d="M8.5 16a5 5 0 0 1 7 0" /><circle cx="12" cy="19.5" r="1" /></svg>),
  globe: (<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="8" /><path d="M4 12h16" /><path d="M12 4a12 12 0 0 1 0 16 12 12 0 0 1 0-16z" /></svg>),
  volUp: (<svg viewBox="0 0 24 24"><path d="M4 9v6h4l5 4V5L8 9H4z" /><path d="M16 8a5 5 0 0 1 0 8" /><path d="M18.5 5.5a9 9 0 0 1 0 13" /></svg>),
  volDown: (<svg viewBox="0 0 24 24"><path d="M4 9v6h4l5 4V5L8 9H4z" /><path d="M16 8a5 5 0 0 1 0 8" /></svg>),
  camera: (<svg viewBox="0 0 24 24"><path d="M4 8V6a2 2 0 0 1 2-2h2" /><path d="M16 4h2a2 2 0 0 1 2 2v2" /><path d="M20 16v2a2 2 0 0 1-2 2h-2" /><path d="M8 20H6a2 2 0 0 1-2-2v-2" /><circle cx="12" cy="12" r="3" /></svg>),
  text: (<svg viewBox="0 0 24 24"><path d="M5 7h14" /><path d="M12 7v11" /><path d="M9 18h6" /></svg>),
  rocket: (<svg viewBox="0 0 24 24"><path d="M5 15c-1.5 1.5-2 5-2 5s3.5-.5 5-2" /><path d="M9 12a12 12 0 0 1 8-8 12 12 0 0 1-8 8z" /><path d="M15 9a2 2 0 1 0 0-4" /></svg>),
  scan: (<svg viewBox="0 0 24 24"><path d="M4 8V5h3" /><path d="M20 8V5h-3" /><path d="M4 16v3h3" /><path d="M20 16v3h-3" /><circle cx="12" cy="12" r="2.5" /></svg>),
  dots: (<svg viewBox="0 0 24 24"><circle cx="5" cy="12" r="1.4" /><circle cx="12" cy="12" r="1.4" /><circle cx="19" cy="12" r="1.4" /></svg>),
  up: (<svg viewBox="0 0 24 24"><path d="M6 15l6-6 6 6" /></svg>),
  down: (<svg viewBox="0 0 24 24"><path d="M6 9l6 6 6-6" /></svg>),
  back: (<svg viewBox="0 0 24 24"><path d="M15 6l-6 6 6 6" /></svg>),
  home: (<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="7" /></svg>),
  recents: (<svg viewBox="0 0 24 24"><rect x="6" y="6" width="12" height="12" rx="2" /></svg>),
}
