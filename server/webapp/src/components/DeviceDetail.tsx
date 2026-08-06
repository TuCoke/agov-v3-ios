import { useEffect, useRef, useState } from 'react'
import { Button } from '@mantine/core'
import { useMediaQuery } from '@mantine/hooks'
import { connMeta, targets, useStore } from '../store'
import { useH264 } from '../useH264'
import { OpsPanel } from './OpsPanel'
import { LogLine } from './LogLine'

// 设备详情浮层:本机日志 + 视频(H.264 解码 + 触控)+ 操控面板。
// 响应式:桌面三栏横排;手机(useMediaQuery)竖排铺满、画面在上、操控其次、日志最后。
export function DeviceDetail() {
  const openId = useStore((s) => s.openId)
  const devices = useStore((s) => s.devices)
  const devLogs = useStore((s) => s.devLogs)
  const openDetail = useStore((s) => s.openDetail)
  const setVideoSink = useStore((s) => s.setVideoSink)
  const send = useStore((s) => s.send)
  const isMobile = useMediaQuery('(max-width: 720px)') ?? false

  const [showDevLog, setShowDevLog] = useState<boolean>(() => localStorage.getItem('autogov.showdevlog') === '1')
  const toggleDevLog = (v: boolean) => {
    setShowDevLog(v)
    try {
      localStorage.setItem('autogov.showdevlog', v ? '1' : '0')
    } catch {
      /* ignore */
    }
  }
  const screenRef = useRef<HTMLCanvasElement>(null)
  const yoloOverlayRef = useRef<HTMLCanvasElement>(null)
  const devLogRef = useRef<HTMLDivElement>(null)
  const pressing = useRef(false)
  const { feed, reset, hint } = useH264(screenRef)
  const curAddr = useStore((s) => s.devices.find((x) => x.id === s.openId)?.addr)

  useEffect(() => {
    if (!openId) return
    reset()
    setVideoSink(feed)
    return () => setVideoSink(null)
  }, [openId, curAddr, feed, reset, setVideoSink])

  useEffect(() => {
    if (!showDevLog) return
    const el = devLogRef.current
    if (el) el.scrollTop = el.scrollHeight
  }, [devLogs, showDevLog])

  if (!openId) return null
  const d = devices.find((x) => x.id === openId)

  const relXY = (cx: number, cy: number) => {
    const r = screenRef.current!.getBoundingClientRect()
    return {
      x: Math.min(1, Math.max(0, (cx - r.left) / r.width)),
      y: Math.min(1, Math.max(0, (cy - r.top) / r.height)),
    }
  }
  const emit = (action: number, x: number, y: number) => {
    targets().forEach((id) => send({ type: 'cmd', deviceId: id, cmd: { cmd: 'touch', x, y, action } }))
  }
  const mouse = (action: number, e: React.MouseEvent) => { const p = relXY(e.clientX, e.clientY); emit(action, p.x, p.y) }
  // 触摸(手机端):同一套 touch 命令。action=1(抬起)取 changedTouches;preventDefault 防页面滚动/缩放抢手势。
  const touchEv = (action: number, e: React.TouchEvent) => {
    e.preventDefault()
    const t = action === 1 ? e.changedTouches[0] : e.touches[0]
    if (!t) return
    const p = relXY(t.clientX, t.clientY); emit(action, p.x, p.y)
  }

  return (
    <div
      className="overlay"
      style={isMobile ? { alignItems: 'stretch' } : undefined}
      onMouseUp={(e) => {
        if (pressing.current) { pressing.current = false; mouse(1, e) }
      }}
    >
      <div
        className="detail"
        style={isMobile ? { flexDirection: 'column', width: '100vw', height: '100%', maxHeight: '100vh', borderRadius: 0, overflowY: 'auto', padding: 8 } : undefined}
        onClick={(e) => e.stopPropagation()}
      >
        <div className="devlog" style={isMobile ? { order: 3, width: '100%', maxHeight: showDevLog ? '30vh' : undefined } : undefined}>
          <div className="dlbar">
            <span>📄 本机日志</span>
            <label className="chk" style={{ marginLeft: 8 }}>
              <input type="checkbox" checked={showDevLog} onChange={(e) => toggleDevLog(e.target.checked)} />
              显示
            </label>
            <span className="spacer" />
          </div>
          {showDevLog && (
            <div className="devloglist" ref={devLogRef}>
              {devLogs.length === 0 && <div className="empty2">该设备暂无动作日志</div>}
              {devLogs.slice(-15).map((e, i) => (
                <LogLine key={i} e={e} />
              ))}
            </div>
          )}
        </div>

        <div className="screenwrap" style={isMobile ? { order: 1 } : undefined}>
          <div className="bar">
            <span className="title">{d ? d.name || d.id : openId}</span>
            <span className="hint" dangerouslySetInnerHTML={{ __html: hint }} />
            <Button size="xs" variant="default" onClick={() => openDetail(null)}>关闭</Button>
          </div>
          {d && (
            <div className="devinfo">
              <span className={'cbadge ' + connMeta(d.conn).cls} title={connMeta(d.conn).title}>🔌 {connMeta(d.conn).label}</span>
              {d.addr && <span className="kv">地址 <span className="ip">{d.addr}</span></span>}
              <span className="kv">🔋 <b>{d.battery ? d.battery + '%' : '--'}</b></span>
              <span className="kv">📐 <b>{d.w}×{d.h}</b></span>
              {d.model && <span className="kv">📱 <b>{d.model}</b></span>}
              {d.androidVer && <span className="kv">Android <b>{d.androidVer}</b></span>}
              {d.fgApp && <span className="kv">前台 <b>{d.fgApp}</b></span>}
              <span className="kv">ID <span className="ip">{d.id}</span></span>
            </div>
          )}
          <div className="screenstage">
            <canvas
              id="screen"
              ref={screenRef}
              width={300}
              height={640}
              onMouseDown={(e) => { pressing.current = true; mouse(0, e) }}
              onMouseMove={(e) => { if (pressing.current) mouse(2, e) }}
              onTouchStart={(e) => touchEv(0, e)}
              onTouchMove={(e) => touchEv(2, e)}
              onTouchEnd={(e) => touchEv(1, e)}
              onTouchCancel={(e) => touchEv(1, e)}
            />
            <canvas id="yoloOverlay" ref={yoloOverlayRef} />
          </div>
        </div>

        <div style={isMobile ? { order: 2, width: '100%' } : undefined}>
          <OpsPanel screenRef={screenRef} yoloOverlayRef={yoloOverlayRef} isMobile={isMobile} />
        </div>
      </div>
    </div>
  )
}
