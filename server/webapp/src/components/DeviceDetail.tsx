import { useEffect, useRef } from 'react'
import { connMeta, targets, useStore } from '../store'
import { useH264 } from '../useH264'
import { OpsPanel } from './OpsPanel'
import { LogLine } from './LogLine'

// 设备详情浮层:本机日志 + 视频(H.264 解码 + 触控)+ 操控面板。
export function DeviceDetail() {
  const openId = useStore((s) => s.openId)
  const devices = useStore((s) => s.devices)
  const devLogs = useStore((s) => s.devLogs)
  const openDetail = useStore((s) => s.openDetail)
  const setVideoSink = useStore((s) => s.setVideoSink)
  const send = useStore((s) => s.send)

  const screenRef = useRef<HTMLCanvasElement>(null)
  const yoloOverlayRef = useRef<HTMLCanvasElement>(null)
  const devLogRef = useRef<HTMLDivElement>(null)
  const pressing = useRef(false)
  const { feed, reset, hint } = useH264(screenRef)
  // curAddr 变化 = 设备换了新连接(重连/切换连接方式)。此时旧解码器可能停在最后一帧或错误态,
  // 需复位,等服务端补发的新关键帧重建画面(否则出现"点击生效但画面冻结")。
  const curAddr = useStore((s) => s.devices.find((x) => x.id === s.openId)?.addr)

  useEffect(() => {
    if (!openId) return
    reset()
    setVideoSink(feed)
    return () => setVideoSink(null)
  }, [openId, curAddr, feed, reset, setVideoSink])

  useEffect(() => {
    const el = devLogRef.current
    if (el) el.scrollTop = el.scrollHeight
  }, [devLogs])

  if (!openId) return null
  const d = devices.find((x) => x.id === openId)

  const relXY = (e: React.MouseEvent) => {
    const r = screenRef.current!.getBoundingClientRect()
    return {
      x: Math.min(1, Math.max(0, (e.clientX - r.left) / r.width)),
      y: Math.min(1, Math.max(0, (e.clientY - r.top) / r.height)),
    }
  }
  const touch = (action: number, e: React.MouseEvent) => {
    const { x, y } = relXY(e)
    targets().forEach((id) => send({ type: 'cmd', deviceId: id, cmd: { cmd: 'touch', x, y, action } }))
  }

  return (
    <div
      className="overlay"
      onMouseUp={(e) => {
        if (pressing.current) { pressing.current = false; touch(1, e) }
      }}
    >
      <div className="detail" onClick={(e) => e.stopPropagation()}>
        <div className="devlog">
          <div className="dlbar">
            <span>📄 本机日志</span>
            <span className="spacer" />
          </div>
          <div className="devloglist" ref={devLogRef}>
            {devLogs.length === 0 && <div className="empty2">该设备暂无动作日志</div>}
            {devLogs.map((e, i) => (
              <LogLine key={i} e={e} />
            ))}
          </div>
        </div>

        <div className="screenwrap">
          <div className="bar">
            <span className="title">{d ? d.name || d.id : openId}</span>
            <span className="hint" dangerouslySetInnerHTML={{ __html: hint }} />
            <button className="btn" onClick={() => openDetail(null)}>关闭</button>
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
              onMouseDown={(e) => { pressing.current = true; touch(0, e) }}
              onMouseMove={(e) => { if (pressing.current) touch(2, e) }}
            />
            <canvas id="yoloOverlay" ref={yoloOverlayRef} />
          </div>
        </div>

        <OpsPanel screenRef={screenRef} yoloOverlayRef={yoloOverlayRef} />
      </div>
    </div>
  )
}
