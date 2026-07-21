import { useEffect, useRef } from 'react'
import { targets, useStore } from '../store'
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

  useEffect(() => {
    if (!openId) return
    reset()
    setVideoSink(feed)
    return () => setVideoSink(null)
  }, [openId, feed, reset, setVideoSink])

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
