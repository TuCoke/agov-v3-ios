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
  // AI 执行的输入、周期开关、运行状态都搬到 ChatPanel 了(见下面 h4「AI 执行」处的注释)。
  // 这里留的 aiResult 只服务两件事:旧版 agent 执行的回执(agent_result)、
  // 以及「全部停止」点下去之后的一句反馈。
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
        // brain_result / brain_state / brain_running 现在由 ChatPanel 消费(它显示运行状态)。
        // 【这里不能也订阅一份】—— 两个组件各存一份运行状态,迟早出现一边显示"执行中"、
        // 另一边显示"空闲",而用户不知道该信哪个。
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
    setKeepAlive(false)
    // AI 任务的运行状态由 ChatPanel 负责(它换设备时会问一次 brain_running)。
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [openId])

  const setLive = (on: boolean) => { setYoloLive(on); if (on) sendYolo() }
  const setLiveOcr = (on: boolean) => { setOcrLive(on); if (on) sendOcr() }

  // 全局急停:不带 deviceId,服务端自己查谁在跑。刷新过 / 换标签页 / 不知道哪台在跑时靠它兜底。
  // 【留在这里而不是搬进会话面板】它是跨设备的,不属于任何一台设备的对话。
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

      {/* 【「AI 执行」已经搬到详情中间那栏的会话面板(ChatPanel)】。
          这里【不留第二个入口】—— 同一件事两个地方能发,迟早出现"在这儿点了执行、
          去那边看不到状态"的错位,而且两处的暂停/停止按钮会互相打脸。
          留在这里的只有一个全局急停,理由见下。 */}
      <h4>🤖 AI 执行</h4>
      <div className="row">
        <span className="hint" style={{ flex: 1 }}>{aiResult || '指令和每一步的思考在中间的会话里'}</span>
        {/* 全局急停:不带 deviceId,由服务端查"现在有谁在跑"再一律掐掉。
            刷新过、换了标签页、根本不知道哪台在跑时,靠这个兜底 ——
            所以它【不能】只待在某台设备的会话面板里。 */}
        <button className="opbtn" onClick={stopAllBrain} title="掐掉所有设备上正在跑的 MCP 任务">全部停止</button>
      </div>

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
