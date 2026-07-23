import { useEffect, useRef, useState } from 'react'
import { connMeta, onServerMsg, targets, useStore } from '../store'
import type { Box, BrainState } from '../types'

// 右侧操控面板:导航/系统/文本/打开App/MCP执行/YOLO实时/找图。移植自 legacy 的 .ops。
export function OpsPanel({
  screenRef,
  yoloOverlayRef,
  isMobile,
}: {
  screenRef: React.RefObject<HTMLCanvasElement>
  yoloOverlayRef: React.RefObject<HTMLCanvasElement>
  isMobile?: boolean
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
  const [aiInput, setAiInput] = useState('')
  const [aiResult, setAiResult] = useState('Ctrl+Enter 执行;每步看左侧「本机日志」')
  const [periodic, setPeriodic] = useState(false)
  const [brainState, setBrainState] = useState<BrainState>('idle')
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

  // 订阅服务端结果消息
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
        case 'brain_result':
          setAiResult((m.ok ? '✅ ' : /停止/.test(m.msg || '') ? '⏹ ' : '❌ ') + (m.msg || ''))
          if (m.deviceId === cur) setBrainState('idle')
          break
        case 'brain_state':
          if (m.deviceId === cur) setBrainState(m.msg === 'paused' ? 'paused' : 'running')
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
            drawYolo(m.boxes || []) // 复用同一叠框画布(label=文字,score=置信度)
            if (ocrLiveRef.current && m.deviceId === cur) setTimeout(sendOcr, 200)
          }
          break
      }
    })
    return off
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  // 切换设备时,复位实时检测与框
  useEffect(() => {
    setYoloLive(false)
    setOcrLive(false)
    clearYolo()
    setBrainState('idle')
    setKeepAlive(false)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [openId])

  const setLive = (on: boolean) => { setYoloLive(on); if (on) sendYolo() }
  const setLiveOcr = (on: boolean) => { setOcrLive(on); if (on) sendOcr() }

  const runBrain = () => {
    const g = aiInput.trim()
    if (!g) return
    if (!openId) { alert('先打开一台设备'); return }
    setAiResult('🧠 执行中…' + (periodic ? ' 周期模式' : '') + '(看左侧本机日志)')
    send({ type: 'brain', deviceId: openId, instruction: g, periodic })
    setBrainState('running')
  }
  const pauseResume = () => {
    if (!openId) return
    if (brainState === 'running') { send({ type: 'brain_pause', deviceId: openId }); setBrainState('paused') }
    else if (brainState === 'paused') { send({ type: 'brain_resume', deviceId: openId }); setBrainState('running') }
  }
  const stopBrain = () => { if (openId) { send({ type: 'brain_stop', deviceId: openId }); setAiResult('⏹ 正在停止…') } }

  const launchApp = () => {
    const v = appInput.trim()
    if (!v) return
    const msg: any = { type: 'launch', app: v }
    if (appBatch && selected.size) msg.deviceIds = [...selected]
    else if (openId) msg.deviceId = openId
    else return
    send(msg)
  }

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

  return (
    <div className="ops" style={isMobile ? { width: '100%', maxHeight: 'none', overflow: 'visible' } : undefined}>
      {/* 常用 */}
      <h4>导航</h4>
      <div className="row">
        <button className="opbtn" onClick={() => targets().forEach((id) => sendCmd(id, { cmd: 'key', key: 4 }))}>◁ 返回</button>
        <button className="opbtn" onClick={() => targets().forEach((id) => sendCmd(id, { cmd: 'key', key: 3 }))}>○ 主页</button>
        <button className="opbtn" onClick={() => targets().forEach((id) => sendCmd(id, { cmd: 'key', key: 187 }))}>▢ 多任务</button>
      </div>
      <h4>系统</h4>
      <div className="row">
        <button className="opbtn" onClick={() => targets().forEach((id) => sendCmd(id, { cmd: 'key', key: 24 }))}>音量+</button>
        <button className="opbtn" onClick={() => targets().forEach((id) => sendCmd(id, { cmd: 'key', key: 25 }))}>音量−</button>
        <button className="opbtn" onClick={() => targets().forEach((id) => sendCmd(id, { cmd: 'key', key: 26 }))}>电源</button>
      </div>
      <div className="row">
        <button className="opbtn" onClick={() => targets().forEach((id) => sendCmd(id, { cmd: 'wake' }))}>亮屏</button>
        <button
          className={'opbtn' + (keepAlive ? ' on' : '')}
          title="息屏保活:CPU唤醒锁+关doze,息屏也在线可远程唤醒(费电)"
          onClick={() => {
            const on = !keepAlive
            setKeepAlive(on)
            targets().forEach((id) => sendCmd(id, { cmd: 'keepalive', action: on ? 1 : 0 }))
          }}
        >
          {keepAlive ? '保活开' : '息屏保活'}
        </button>
      </div>
      <h4>连接方式{dev?.conn ? <> · 当前 <span className={'cbadge ' + connMeta(dev.conn).cls}>{connMeta(dev.conn).label}</span></> : ''}</h4>
      <div className="row">
        <button className="opbtn" title="改用 adb 隧道(USB/本机转发 127.0.0.1);需 USB 插着"
          onClick={() => targets().forEach((id) => sendCmd(id, { cmd: 'switch_conn', text: 'adb' }))}>切到 ADB</button>
        <button className="opbtn" title="改用局域网直连(WiFi,连 PC 的 LAN IP);切过去后即可拔 USB。若 LAN 不通会自动退回 ADB"
          onClick={() => targets().forEach((id) => sendCmd(id, { cmd: 'switch_conn', text: 'lan' }))}>切到 WiFi</button>
        <button className="opbtn" title={frpcUrl ? '经公网(frp)连接:' + frpcUrl : '未配置公网地址——点右上角 ⚙ 设置里填 frpc 地址'}
          onClick={() => {
            if (!frpcUrl) { if (confirm('还没配置公网地址,现在去设置?')) setSettingsOpen(true); return }
            targets().forEach((id) => sendCmd(id, { cmd: 'switch_conn', text: frpcUrl }))
          }}>切到公网{frpcUrl ? '' : ' ⚙'}</button>
      </div>
      <h4>文本输入</h4>
      <div className="txt">
        <input value={txt} onChange={(e) => setTxt(e.target.value)} placeholder="输入文本…" />
        <button className="opbtn" style={{ flex: '0 0 auto' }} onClick={() => { if (txt) targets().forEach((id) => sendCmd(id, { cmd: 'text', text: txt })) }}>发送</button>
      </div>
      <h4>🚀 打开 App(免视觉)</h4>
      <div className="txt">
        <input value={appInput} onChange={(e) => setAppInput(e.target.value)} onKeyDown={(e) => e.key === 'Enter' && launchApp()} placeholder="如:微信 / 设置 / com.tencent.mm" />
        <label className="hint" style={{ flex: '0 0 auto', display: 'flex', alignItems: 'center', gap: 4 }}>
          <input type="checkbox" checked={appBatch} onChange={(e) => setAppBatch(e.target.checked)} />批量
        </label>
        <button className="opbtn" style={{ flex: '0 0 auto' }} onClick={launchApp}>打开</button>
      </div>

      {/* 高级折叠 */}
      <details className="acc" open>
        <summary>🤖 AI 执行(MCP·多步)</summary>
        <div className="acc-body">
          <textarea className="ta" rows={3} value={aiInput} onChange={(e) => setAiInput(e.target.value)}
            onKeyDown={(e) => { if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) { e.preventDefault(); runBrain() } }}
            placeholder="用一句或一段话描述要做的事,例如:&#10;打开设置,进入 WiFi 页面并把 WiFi 关掉" />
          <label className="hint" style={{ display: 'flex', alignItems: 'center', gap: 6, cursor: 'pointer' }}>
            <input type="checkbox" checked={periodic} onChange={(e) => setPeriodic(e.target.checked)} /> 周期/持续模式(重复动作不中止,手动停止)
          </label>
          <div className="row">
            <button className="opbtn" disabled={brainState !== 'idle'} onClick={runBrain}>执行</button>
            <button className="opbtn" disabled={brainState === 'idle'} onClick={pauseResume}>{brainState === 'paused' ? '继续' : '暂停'}</button>
            <button className="opbtn" disabled={brainState === 'idle'} onClick={stopBrain}>停止</button>
          </div>
          <div className="hint" dangerouslySetInnerHTML={{ __html: aiResult }} />
        </div>
      </details>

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
            <button className="opbtn" onClick={() => { if (openId) { setYoloResult('检测中…'); sendYolo() } }}>检测一次</button>
            <button className={'opbtn' + (yoloLive ? ' on' : '')} onClick={() => { if (!openId) { alert('先打开一台设备'); return } setLive(!yoloLive) }}>{yoloLive ? '停止实时' : '开启实时'}</button>
            <button className="opbtn" onClick={() => { clearYolo(); setYoloResult('') }}>清框</button>
          </div>
          <div className="hint">{yoloResult}</div>
        </div>
      </details>

      <details className="acc">
        <summary>🔤 OCR 文字识别(端上 PP-OCRv5)</summary>
        <div className="acc-body">
          <div className="row">
            <button className="opbtn" onClick={() => { if (openId) { setOcrResult('识别中…'); sendOcr() } }}>识别一次</button>
            <button className={'opbtn' + (ocrLive ? ' on' : '')} onClick={() => { if (!openId) { alert('先打开一台设备'); return } setLiveOcr(!ocrLive) }}>{ocrLive ? '停止实时' : '开启实时'}</button>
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

      <div className="tip">💡 画面里可直接点击/拖动操控手机。</div>
    </div>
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
