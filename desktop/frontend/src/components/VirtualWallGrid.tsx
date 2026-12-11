import React, { useEffect, useRef, useState } from 'react'

interface VirtualWallGridProps<T> {
  items: T[]
  cardWidth: number
  landscape: boolean
  gap?: number
  renderItem: (item: T) => React.ReactNode
  renderTail?: () => React.ReactNode
}

// Virtualized flex-wrap grid: when item count exceeds threshold, only mounts visible rows (+1 overscan row)
// so 100-500 devices keep DOM nodes and active video streams bounded to ~20-40 cards.
// 屏幕墙虚拟滚动网格：设备数超过阈值时仅挂载可视区及上下各 1 行缓冲卡片，
// 确保 100~500 台设备同时在线时 DOM 节点和活跃视频流始终控制在 20~40 路以内。
export default function VirtualWallGrid<T>({
  items,
  cardWidth,
  landscape,
  gap = 12,
  renderItem,
  renderTail,
}: VirtualWallGridProps<T>) {
  const scrollRef = useRef<HTMLElement | null>(null)
  const [viewport, setViewport] = useState({ width: 1200, height: 800, scrollTop: 0 })

  useEffect(() => {
    const el = scrollRef.current
    if (!el) return
    const updateSize = () => {
      setViewport((v) =>
        v.width === el.clientWidth && v.height === el.clientHeight
          ? v
          : { ...v, width: el.clientWidth, height: el.clientHeight },
      )
    }
    updateSize()

    const ro = new ResizeObserver(updateSize)
    ro.observe(el)

    let rafId = 0
    const onScroll = () => {
      if (rafId) return
      rafId = requestAnimationFrame(() => {
        rafId = 0
        setViewport((v) => (v.scrollTop === el.scrollTop ? v : { ...v, scrollTop: el.scrollTop }))
      })
    }
    el.addEventListener('scroll', onScroll, { passive: true })
    return () => {
      ro.disconnect()
      el.removeEventListener('scroll', onScroll)
      if (rafId) cancelAnimationFrame(rafId)
    }
  }, [])

  const totalCount = items.length + (renderTail ? 1 : 0)
  // Small fleets (<=40 cards) render directly with zero virtualization overhead
  if (totalCount <= 40) {
    return (
      <section ref={scrollRef} className="ailin-canvas">
        <div className="wall-grid">
          {items.map((item) => renderItem(item))}
          {renderTail?.()}
        </div>
      </section>
    )
  }

  // Inner width excludes 14px left + 14px right padding of .ailin-canvas
  const innerWidth = Math.max(cardWidth, viewport.width - 28)
  const cols = Math.max(1, Math.floor((innerWidth + gap) / (cardWidth + gap)))
  // Estimate card height matching CSS (.card-head ~30px + screen-box aspect ratio + .card-foot ~24px)
  const cardHeight = Math.round(cardWidth * (landscape ? 0.62 : 2.15)) + 58
  const rowStride = cardHeight + gap
  const totalRows = Math.ceil(totalCount / cols)

  const overscan = 1
  const startRow = Math.max(0, Math.floor(viewport.scrollTop / rowStride) - overscan)
  const visibleRows = Math.ceil(viewport.height / rowStride) + overscan * 2 + 1
  const endRow = Math.min(totalRows, startRow + visibleRows)

  const startIdx = startRow * cols
  const endIdx = Math.min(items.length, endRow * cols)
  const showTail = Boolean(renderTail) && endRow >= totalRows

  const padTop = startRow * rowStride
  const padBottom = Math.max(0, (totalRows - endRow) * rowStride)

  return (
    <section ref={scrollRef} className="ailin-canvas">
      <div
        className="wall-grid"
        style={{
          paddingTop: padTop,
          paddingBottom: padBottom,
        }}
      >
        {items.slice(startIdx, endIdx).map((item) => renderItem(item))}
        {showTail ? renderTail?.() : null}
      </div>
    </section>
  )
}
