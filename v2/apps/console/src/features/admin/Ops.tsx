import { useEffect, useMemo, useRef, useState } from 'react'
import { Button } from '@mantine/core'

// 运营看板（仅平台管理员）。
//
// 数据接口：GET /api/admin/stats?days=7|14|30
// 权限：后端用 perm.PlatformAdmin 注册路由，租户管理员拿到 URL 也是 403；
//       菜单项同样只在 is_platform_admin 时下发，所以普通账号连入口都看不到。
//
// 【图表为什么手写 canvas】控制台现有依赖里没有图表库（Mantine 只提供 UI 组件）。
// 为一个看板引入 chart.js/recharts 会让产物体积和依赖面都变大；
// 这里只有折线和柱状两种，几十行 canvas 就够，且不依赖任何 CDN。

type Point = { day: string; n: number }

type Login = {
  username: string
  tenantId: string
  lastLoginAt: number
  createdAt: number
  platformAdmin: boolean
  status: string
  daysSince: number // -1 = 从未登录
}

type Device = {
  id: string
  tenantId: string
  model: string
  name: string
  updatedAt: number
}

type Stats = {
  generatedAt: number
  days: number
  tenants: number
  trialTenants: number
  users: number
  usersLogged7d: number
  devicesTotal: number
  devicesActive24h: number
  devicesActive7d: number
  events24h: number
  events7d: number
  runsTotal: number
  sessionsActive: number
  // 在线（此刻，5 分钟窗口）/ 今日活跃（去重）/ 日活曲线
  onlineUsers: number
  activeToday: number
  dau: Point[]
  newTenants: Point[]
  newUsers: Point[]
  newDevices: Point[]
  events: Point[]
  sessionsPerDay: Point[]
  logins: Login[]
  devices: Device[]
}

const fmt = (n: number) => new Intl.NumberFormat('zh-CN').format(n)
const dayLabel = (d: string) => d.slice(5) // 2026-11-13 -> 11-13

// ---------- 画布图表 ----------
function useCanvas(draw: (ctx: CanvasRenderingContext2D, w: number, h: number) => void, deps: unknown[]) {
  const ref = useRef<HTMLCanvasElement | null>(null)

  useEffect(() => {
    const cv = ref.current
    if (!cv) return
    const paint = () => {
      const dpr = window.devicePixelRatio || 1
      const w = cv.clientWidth || 600
      const h = cv.clientHeight || 200
      cv.width = Math.round(w * dpr)
      cv.height = Math.round(h * dpr)
      const ctx = cv.getContext('2d')
      if (!ctx) return
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
      draw(ctx, w, h)
    }
    paint()
    const ro = new ResizeObserver(paint)
    ro.observe(cv)
    return () => ro.disconnect()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, deps)

  return ref
}

function niceMax(v: number) {
  const base = v <= 0 ? 1 : v
  const p = Math.pow(10, Math.floor(Math.log10(base)))
  return Math.ceil(base / p) * p
}

function axes(ctx: CanvasRenderingContext2D, w: number, h: number, labels: string[], max: number) {
  const P = { l: 34, r: 10, t: 10, b: 22 }
  ctx.clearRect(0, 0, w, h)
  ctx.strokeStyle = 'rgba(148,163,184,.18)'
  ctx.fillStyle = 'rgba(148,163,184,.85)'
  ctx.font = '10px system-ui, -apple-system, "Segoe UI", sans-serif'
  ctx.lineWidth = 1
  for (let i = 0; i <= 4; i++) {
    const y = P.t + ((h - P.t - P.b) * i) / 4
    ctx.beginPath()
    ctx.moveTo(P.l, y)
    ctx.lineTo(w - P.r, y)
    ctx.stroke()
    ctx.textAlign = 'right'
    ctx.textBaseline = 'middle'
    ctx.fillText(String(Math.round((max * (4 - i)) / 4)), P.l - 6, y)
  }
  const step = Math.max(1, Math.ceil(labels.length / 7))
  ctx.textAlign = 'center'
  ctx.textBaseline = 'top'
  labels.forEach((lb, i) => {
    if (i % step !== 0 && i !== labels.length - 1) return
    const x = P.l + ((w - P.l - P.r) * (labels.length === 1 ? 0.5 : i / (labels.length - 1)))
    ctx.fillText(lb, x, h - P.b + 5)
  })
  return P
}

function LineChart({ points, color }: { points: Point[]; color: string }) {
  const labels = points.map((p) => dayLabel(p.day))
  const max = useMemo(() => niceMax(Math.max(1, ...points.map((p) => p.n))), [points])
  const ref = useCanvas(
    (ctx, w, h) => {
      const P = axes(ctx, w, h, labels, max)
      const X = (i: number) => P.l + ((w - P.l - P.r) * (points.length === 1 ? 0.5 : i / (points.length - 1)))
      const Y = (v: number) => P.t + (h - P.t - P.b) * (1 - v / max)
      ctx.beginPath()
      ctx.moveTo(P.l, h - P.b)
      points.forEach((p, i) => ctx.lineTo(X(i), Y(p.n)))
      ctx.lineTo(w - P.r, h - P.b)
      ctx.closePath()
      ctx.fillStyle = color + '22'
      ctx.fill()
      ctx.beginPath()
      points.forEach((p, i) => (i ? ctx.lineTo(X(i), Y(p.n)) : ctx.moveTo(X(i), Y(p.n))))
      ctx.strokeStyle = color
      ctx.lineWidth = 2
      ctx.lineJoin = 'round'
      ctx.stroke()
      ctx.fillStyle = color
      points.forEach((p, i) => {
        ctx.beginPath()
        ctx.arc(X(i), Y(p.n), 2.2, 0, Math.PI * 2)
        ctx.fill()
      })
    },
    [points, max, color],
  )
  return <canvas ref={ref} style={{ width: '100%', height: 190, display: 'block' }} />
}

function BarChart({ points, color }: { points: Point[]; color: string }) {
  const labels = points.map((p) => dayLabel(p.day))
  const max = useMemo(() => niceMax(Math.max(1, ...points.map((p) => p.n))), [points])
  const ref = useCanvas(
    (ctx, w, h) => {
      const P = axes(ctx, w, h, labels, max)
      const n = points.length
      const gap = (w - P.l - P.r) / n
      const bw = Math.max(2, gap * 0.55)
      points.forEach((p, i) => {
        const bh = (h - P.t - P.b) * (p.n / max)
        const x = P.l + gap * i + (gap - bw) / 2
        ctx.fillStyle = color
        ctx.fillRect(x, h - P.b - bh, bw, Math.max(0, bh))
      })
    },
    [points, max, color],
  )
  return <canvas ref={ref} style={{ width: '100%', height: 190, display: 'block' }} />
}

// ---------- 页面 ----------
export function Ops() {
  const [days, setDays] = useState(14)
  const [data, setData] = useState<Stats | null>(null)
  const [err, setErr] = useState('')
  const [loading, setLoading] = useState(false)
  const [hideInternal, setHideInternal] = useState(false)

  const load = (d: number) => {
    setLoading(true)
    return fetch('/api/admin/stats?days=' + d)
      .then((r) => {
        if (r.status === 403) throw new Error('无权访问：运营看板只对平台管理员开放')
        if (!r.ok) throw new Error('HTTP ' + r.status)
        return r.json()
      })
      .then((v: Stats) => {
        setData(v)
        setErr('')
      })
      .catch((e) => setErr(String(e.message || e)))
      .finally(() => setLoading(false))
  }

  useEffect(() => {
    void load(days)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [days])

  const logins = (data?.logins || []).filter((l) => !hideInternal || !l.platformAdmin)
  const updated = data ? new Date(data.generatedAt * 1000).toLocaleString('zh-CN') : ''

  const kpis = data
    ? [
        { k: '租户', v: data.tenants, d: `含 ${data.trialTenants} 个试用` },
        { k: '用户', v: data.users, d: `近 7 天登录 ${data.usersLogged7d}` },
        { k: '有效设备', v: data.devicesTotal, d: `近 24h 活跃 ${data.devicesActive24h}` },
        { k: '在线用户', v: data.onlineUsers, d: `今日活跃 ${data.activeToday}` },
        { k: '近 24h 事件', v: data.events24h, d: `近 7 天 ${data.events7d}` },
        { k: '累计任务', v: data.runsTotal, d: `未过期会话 ${data.sessionsActive}` },
      ]
    : []

  return (
    <div className="page">
      <div className="page-head">
        <div>
          <h2 className="page-title">运营看板</h2>
          <p className="page-sub">
            平台级统计（仅管理员可见）{updated ? ` · 数据截至 ${updated}` : ''}
          </p>
        </div>
        <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
          {[7, 14, 30].map((d) => (
            <Button
              key={d}
              size="xs"
              variant={days === d ? 'filled' : 'default'}
              onClick={() => setDays(d)}
            >
              {d} 天
            </Button>
          ))}
          <Button size="xs" variant="default" loading={loading} onClick={() => void load(days)}>
            刷新
          </Button>
        </div>
      </div>

      {err && <div className="page-err">{err}</div>}

      {data && (
        <>
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(150px, 1fr))', gap: 12, margin: '14px 0 18px' }}>
            {kpis.map((x) => (
              <div key={x.k} style={{ border: '1px solid var(--line)', borderRadius: 8, background: 'var(--panel)', padding: '12px 14px' }}>
                <div style={{ color: 'var(--dim)', fontSize: 12 }}>{x.k}</div>
                <div style={{ fontSize: 24, fontWeight: 650, marginTop: 3 }}>{fmt(x.v)}</div>
                <div style={{ color: 'var(--dim)', fontSize: 11, marginTop: 2 }}>{x.d}</div>
              </div>
            ))}
          </div>

          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(360px, 1fr))', gap: 14 }}>
            <div style={{ border: '1px solid var(--line)', borderRadius: 8, background: 'var(--panel)', padding: 14 }}>
              <div style={{ fontSize: 13, fontWeight: 600 }}>用户增长</div>
              <div style={{ color: 'var(--dim)', fontSize: 11, margin: '2px 0 8px' }}>每日新增用户（累计总数见上方卡片）</div>
              <BarChart points={data.newUsers} color="rgba(167,139,250,.55)" />
            </div>
            <div style={{ border: '1px solid var(--line)', borderRadius: 8, background: 'var(--panel)', padding: 14 }}>
              <div style={{ fontSize: 13, fontWeight: 600 }}>会话 / 对话数</div>
              <div style={{ color: 'var(--dim)', fontSize: 11, margin: '2px 0 8px' }}>每日新建登录会话，反映真实使用</div>
              <LineChart points={data.sessionsPerDay} color="#34d399" />
            </div>
            <div style={{ border: '1px solid var(--line)', borderRadius: 8, background: 'var(--panel)', padding: 14 }}>
              <div style={{ fontSize: 13, fontWeight: 600 }}>日活用户（DAU）</div>
              <div style={{ color: 'var(--dim)', fontSize: 11, margin: '2px 0 8px' }}>每天有实际操作的用户数（去重）</div>
              <LineChart points={data.dau || []} color="#a78bfa" />
            </div>
            <div style={{ border: '1px solid var(--line)', borderRadius: 8, background: 'var(--panel)', padding: 14 }}>
              <div style={{ fontSize: 13, fontWeight: 600 }}>新增设备</div>
              <div style={{ color: 'var(--dim)', fontSize: 11, margin: '2px 0 8px' }}>每日接入的设备数</div>
              <BarChart points={data.newDevices} color="rgba(34,211,238,.55)" />
            </div>
            <div style={{ border: '1px solid var(--line)', borderRadius: 8, background: 'var(--panel)', padding: 14 }}>
              <div style={{ fontSize: 13, fontWeight: 600 }}>交互事件量</div>
              <div style={{ color: 'var(--dim)', fontSize: 11, margin: '2px 0 8px' }}>点击/滑动/识别等操作次数</div>
              <BarChart points={data.events} color="rgba(34,211,238,.45)" />
            </div>
          </div>

          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', margin: '20px 0 8px' }}>
            <div style={{ fontSize: 13, fontWeight: 600 }}>用户登录情况</div>
            <Button size="xs" variant="default" onClick={() => setHideInternal((v) => !v)}>
              {hideInternal ? '显示内部账号' : '隐藏内部/测试账号'}
            </Button>
          </div>
          <div className="tablewrap">
            <table className="dtable">
              <thead>
                <tr>
                  <th style={{ width: 150 }}>用户</th>
                  <th style={{ width: 190 }}>租户</th>
                  <th>最后登录</th>
                  <th style={{ width: 110 }}>距今</th>
                </tr>
              </thead>
              <tbody>
                {logins.map((l) => (
                  <tr key={l.username + l.tenantId} style={l.platformAdmin ? { color: 'var(--dim)' } : undefined}>
                    <td>{l.username}</td>
                    <td className="dim">{l.tenantId}</td>
                    <td>{l.lastLoginAt ? new Date(l.lastLoginAt * 1000).toLocaleString('zh-CN') : '从未登录'}</td>
                    <td>{l.daysSince < 0 ? '从未' : l.daysSince === 0 ? '今天' : l.daysSince + ' 天'}</td>
                  </tr>
                ))}
                {!logins.length && (
                  <tr>
                    <td colSpan={4} className="dim">
                      没有数据
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>

          <div style={{ fontSize: 13, fontWeight: 600, margin: '20px 0 8px' }}>设备最近活跃</div>
          <div className="tablewrap">
            <table className="dtable">
              <thead>
                <tr>
                  <th style={{ width: 210 }}>设备</th>
                  <th style={{ width: 190 }}>租户</th>
                  <th>型号</th>
                  <th style={{ width: 170 }}>最后上报</th>
                </tr>
              </thead>
              <tbody>
                {data.devices.map((d) => (
                  <tr key={d.id}>
                    <td title={d.name || d.id}>{d.id}</td>
                    <td className="dim">{d.tenantId}</td>
                    <td>{d.model || '—'}</td>
                    <td>{new Date(d.updatedAt * 1000).toLocaleString('zh-CN')}</td>
                  </tr>
                ))}
                {!data.devices.length && (
                  <tr>
                    <td colSpan={4} className="dim">
                      没有数据
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>

          <p className="page-note">
            <b>口径说明：</b>「有效设备」= 未被移除的设备；「活跃设备」= 该时段内有交互事件的设备去重；
            设备最后上报时间来自 devices.updated_at，它是状态变化时间而不是心跳，因此长时间待机的设备会显示较早。「在线用户」= 最近 5 分钟内有请求的登录账号；「日活」= 当天有过请求的用户去重（用户表里没有账号的试用租户不计入）。
          </p>
        </>
      )}
    </div>
  )
}
