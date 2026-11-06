import { useEffect, useRef, useState } from 'react'
import { Alert, Button, Menu, Modal, NumberInput, Select, TextInput, SegmentedControl } from '@mantine/core'
import { useMediaQuery } from '@mantine/hooks'
import { useStore } from '../../app/store'
import { ScriptTemplates } from './ScriptTemplates'
import { OutputSettings } from '../results/OutputSettings'
import { defaultDestination } from '../results/api'
import type { Flow, Step } from '../../shared/types'

// Agent 自动化 —— 流程编辑器。
//
// 形态:线性卡片流,条件/循环作为可折叠的块内嵌在流里,不用连线。
// 为什么不做 n8n 那种节点画布:手机自动化本质是一条时间线(开App→点→输入→滑),
// 节点画布是为"多输入多输出、数据在节点间流转"设计的,套在这里等于让用户先学一套
// 图形语法才能表达一件本来就是线性的事。业界对 n8n 的评价也是"对非开发者有学习曲线",
// 而 Coze 那种更接近线性的反而被评为"极易上手"。运营用得起来才有意义。
//
// 数据结构完全沿用现有 flow.json(中文 key),控制流是新增的可选字段,
// 老流程不用迁移、行为不变。

interface ActionDef {
  do: string
  icon: string
  label: string
  fields: ('值' | '变量' | 'xy' | 'xy2' | '秒' | '次数')[]
  block?: boolean // 是否带子步骤(条件/循环)
  hint?: string
}

// 动作面板。分组是给用户看的心智模型,不是技术分类。
const ACTION_GROUPS: { group: string; items: ActionDef[] }[] = [
  {
    group: '应用',
    items: [
      { do: '打开App', icon: '📱', label: '打开应用', fields: ['值'], hint: '应用名或包名,如 小红书' },
      { do: '强停App', icon: '⏹', label: '强制停止应用', fields: ['值'], hint: '冷启前先杀干净' },
    ],
  },
  {
    group: '操作',
    items: [
      { do: '找字点', icon: '🔍', label: '找文字并点击', fields: ['值'], hint: '认屏幕上写着的字,换机型也能用 —— 优先用它,别用坐标' },
      { do: '点坐标', icon: '👆', label: '点击坐标', fields: ['xy'], hint: '归一化 0~1。换分辨率可能失准' },
      { do: '滑动坐标', icon: '👋', label: '滑动', fields: ['xy2'] },
      { do: '按键', icon: '⎋', label: '按键', fields: ['值'], hint: 'back / home' },
      { do: '输入', icon: '⌨️', label: '输入文本', fields: ['值', '变量'] },
      { do: '输入中文', icon: '⌨️', label: '输入中文', fields: ['值', '变量'] },
      { do: '亮屏', icon: '💡', label: '亮屏', fields: [] },
      { do: '等', icon: '⏱', label: '等待', fields: ['秒'] },
    ],
  },
  {
    group: '控制',
    items: [
      { do: '如果找到', icon: '❓', label: '如果找到文字…', fields: ['值'], block: true, hint: '治弹窗:找到就做,没找到就跳过' },
      { do: '重复', icon: '🔁', label: '重复 N 次', fields: ['次数'], block: true, hint: '治刷列表' },
    ],
  },
]

const ALL_ACTIONS = ACTION_GROUPS.flatMap((g) => g.items)
const defOf = (d: string): ActionDef =>
  ALL_ACTIONS.find((a) => a.do === d) || { do: d, icon: '•', label: d, fields: ['值'] }

// ---------- 页面 ----------
export function Automation() {
  const [view, setView] = useState('templates')
  const [flows, setFlows] = useState<Flow[]>([])
  const [editing, setEditing] = useState<Flow | null>(null)
  const [running, setRunning] = useState<Flow | null>(null)
  const [err, setErr] = useState('')

  const load = () => {
    setErr('')
    fetch('/api/flows')
      .then((r) => r.json())
      .then((d) => setFlows(Array.isArray(d) ? d : []))
      .catch((e) => setErr(String(e)))
  }
  useEffect(load, [])

  const del = (name: string) => {
    if (!confirm(`删除自动化流程「${name}」?`)) return
    fetch('/api/flows?name=' + encodeURIComponent(name), { method: 'DELETE' }).then(load)
  }
  const create = () => {
    const name = prompt('新建流程,起个名字:')
    if (!name?.trim()) return
    setEditing({ 名称: name.trim(), 步骤: [], 变量: [] })
  }

  if (editing) {
    return <FlowEditor flow={editing} onClose={() => setEditing(null)} onSaved={() => { setEditing(null); load() }} />
  }

  return (
    <main>
      <div className="scripts">
        <div className="sc-head">
          <h3>Agent 自动化</h3>
          <SegmentedControl size="xs" value={view} onChange={setView} data={[{ value: 'templates', label: '内置脚本模板' }, { value: 'flows', label: '流程编辑器' }]} />
          <span className="spacer" />
          {view === 'flows' && <Button size="xs" variant="default" onClick={load}>刷新</Button>}
          {view === 'flows' && <Button size="xs" onClick={create}>+ 新建流程</Button>}
        </div>

        {view === 'templates' && <ScriptTemplates />}
        {view === 'flows' && err && <div className="empty">加载失败:{err}</div>}
        {view === 'flows' && !flows.length && !err && (
          <div className="empty">
            还没有流程。可以【新建流程】手动搭,或在手机上录制一遍自动生成。
          </div>
        )}

        <div className="flowgrid" style={{ display: view === 'flows' ? undefined : 'none' }}>
          {flows.map((f) => (
            <div key={f.名称} className="flowcard" onClick={() => setEditing(f)}>
              <div className="fc-name">{f.名称}</div>
              <div className="fc-meta">
                <span>{countSteps(f.步骤 || [])} 步</span>
                {f.应用 && <span className="dim">· {f.应用}</span>}
                {!!f.变量?.length && <span className="c-run">· 变量 {f.变量.join('/')}</span>}
              </div>
              <div className="fc-preview">
                {(f.步骤 || []).slice(0, 4).map((s, i) => (
                  <span key={i} className="fc-chip">{defOf(s.动作).icon} {s.动作}</span>
                ))}
                {(f.步骤?.length || 0) > 4 && <span className="dim">…</span>}
              </div>
              <div className="fc-ops" onClick={(e) => e.stopPropagation()}>
                <Button size="compact-xs" onClick={() => setRunning(f)}>▶ 运行</Button>
                <Button size="compact-xs" variant="default" onClick={() => setEditing(f)}>编辑</Button>
                <Button size="compact-xs" variant="default" color="red" onClick={() => del(f.名称)}>删除</Button>
              </div>
            </div>
          ))}
        </div>
      </div>
      {running && <RunDialog flow={running} onClose={() => setRunning(null)} />}
    </main>
  )
}

// 递归数步骤总数(含分支/循环体里的)
function countSteps(steps: Step[]): number {
  return steps.reduce((n, s) => n + 1 + countSteps(s.则 || []) + countSteps(s.否则 || []), 0)
}

// ---------- 编辑器 ----------
function FlowEditor({ flow, onClose, onSaved }: { flow: Flow; onClose: () => void; onSaved: () => void }) {
  const [steps, setSteps] = useState<Step[]>(() => JSON.parse(JSON.stringify(flow.步骤 || [])))
  const [name, setName] = useState(flow.名称)
  const [msg, setMsg] = useState('')
  const [showJson, setShowJson] = useState(false)
  const devices = useStore((s) => s.devices)
  const send = useStore((s) => s.send)

  // 变量槽自动从步骤里收集 —— 用户不用单独维护一份清单
  const vars = [...new Set(collectVars(steps))]

  const save = () => {
    const f: Flow = { ...flow, 名称: name.trim(), 步骤: steps, 变量: vars }
    fetch('/api/flows', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(f) })
      .then((r) => (r.ok ? r.json() : Promise.reject(r.statusText)))
      .then(() => { setMsg('✓ 已保存'); setTimeout(onSaved, 400) })
      .catch((e) => setMsg('保存失败:' + String(e)))
  }

  // 试跑:直接在一台设备上跑当前编辑中的内容(先保存再下发)
  const tryRun = () => {
    const dev = devices[0]
    if (!dev) { setMsg('没有在线设备'); return }
    const f: Flow = { ...flow, 名称: name.trim(), 步骤: steps, 变量: vars }
    fetch('/api/flows', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(f) })
      .then(() => {
        send({ type: 'flow_run', flow: f.名称, deviceId: dev.id, params: {} })
        setMsg(`▶ 已在「${dev.name || dev.id}」上试跑,看下方日志`)
      })
      .catch((e) => setMsg('试跑失败:' + String(e)))
  }

  return (
    <main>
      <div className="scripts">
        <div className="sc-head">
          <Button size="xs" variant="default" onClick={onClose}>← 返回</Button>
          <TextInput value={name} onChange={(e) => setName(e.currentTarget.value)} size="xs" style={{ width: 200 }} />
          <span className="hint">{countSteps(steps)} 步{vars.length ? ` · 变量 ${vars.join('/')}` : ''}</span>
          <span className="spacer" />
          {msg && <span className="hint">{msg}</span>}
          <Button size="xs" variant="default" onClick={() => setShowJson(true)}>JSON</Button>
          <Button size="xs" variant="default" onClick={tryRun}>▶ 试跑一台</Button>
          <Button size="xs" onClick={save}>💾 保存</Button>
        </div>

        <div className="stepflow">
          <StepList steps={steps} onChange={setSteps} path={[]} />
          {!steps.length && <div className="empty">空流程。点下面的「+ 添加步骤」开始。</div>}
          <AddStep onAdd={(s) => setSteps([...steps, s])} />
        </div>

        <div className="tip" style={{ marginTop: 14 }}>
          💡 优先用「找文字并点击」而不是「点击坐标」—— 认字的流程换个机型还能用,认坐标的换分辨率就废了。
        </div>
      </div>

      <Modal opened={showJson} onClose={() => setShowJson(false)} title="原始 JSON" size="lg" zIndex={90}>
        <textarea className="json-edit" readOnly rows={20} value={JSON.stringify({ ...flow, 名称: name, 步骤: steps, 变量: vars }, null, 2)} />
      </Modal>
    </main>
  )
}

function collectVars(steps: Step[]): string[] {
  const out: string[] = []
  for (const s of steps) {
    if (s.变量) out.push(s.变量)
    out.push(...collectVars(s.则 || []), ...collectVars(s.否则 || []))
  }
  return out
}

// ---------- 步骤列表(递归,支持嵌套块)----------
function StepList({ steps, onChange, path }: { steps: Step[]; onChange: (s: Step[]) => void; path: number[] }) {
  const upd = (i: number, s: Step) => onChange(steps.map((x, j) => (j === i ? s : x)))
  const del = (i: number) => onChange(steps.filter((_, j) => j !== i))
  const move = (i: number, d: number) => {
    const j = i + d
    if (j < 0 || j >= steps.length) return
    const n = [...steps]
    ;[n[i], n[j]] = [n[j], n[i]]
    onChange(n)
  }

  return (
    <>
      {steps.map((s, i) => (
        <StepCard
          key={i}
          step={s}
          index={[...path, i + 1].join('.')}
          onChange={(x) => upd(i, x)}
          onDelete={() => del(i)}
          onUp={() => move(i, -1)}
          onDown={() => move(i, 1)}
          path={[...path, i + 1]}
        />
      ))}
    </>
  )
}

function StepCard({
  step, index, onChange, onDelete, onUp, onDown, path,
}: {
  step: Step; index: string; onChange: (s: Step) => void
  onDelete: () => void; onUp: () => void; onDown: () => void; path: number[]
}) {
  const [open, setOpen] = useState(false)
  const d = defOf(step.动作)
  const isBlock = !!d.block

  return (
    <div className={'stepcard' + (isBlock ? ' blk' : '')}>
      <div className="sc-row" onClick={() => setOpen(!open)}>
        <span className="sc-idx">{index}</span>
        <span className="sc-ico">{d.icon}</span>
        <span className="sc-label">{d.label}</span>
        <span className="sc-arg">{summarize(step)}</span>
        {!!step.重试 && <span className="sc-tag">重试 {step.重试}</span>}
        {step.可选 && <span className="sc-tag">可选</span>}
        <span className="spacer" />
        <button className="sc-btn" title="上移" onClick={(e) => { e.stopPropagation(); onUp() }}>↑</button>
        <button className="sc-btn" title="下移" onClick={(e) => { e.stopPropagation(); onDown() }}>↓</button>
        <button className="sc-btn" title="删除" onClick={(e) => { e.stopPropagation(); onDelete() }}>✕</button>
      </div>

      {open && <StepFields step={step} def={d} onChange={onChange} />}

      {/* 条件/循环的子步骤:直接嵌在流里,靠缩进表达从属,不需要连线 */}
      {isBlock && (
        <div className="sc-body">
          <div className="sc-bodytitle">{step.动作 === '重复' ? '循环体' : '则执行'}</div>
          <StepList steps={step.则 || []} onChange={(x) => onChange({ ...step, 则: x })} path={path} />
          <AddStep small onAdd={(s) => onChange({ ...step, 则: [...(step.则 || []), s] })} />
        </div>
      )}
    </div>
  )
}

// 一步的人话摘要(卡片收起时显示)
function summarize(s: Step): string {
  if (s.变量) return `← 变量「${s.变量}」`
  if (s.动作 === '重复') return `${s.次数 || 0} 次`
  if (s.动作 === '等') return `${s.秒 || 0} 秒`
  if (s.动作 === '滑动坐标') return `(${f2(s.x)},${f2(s.y)}) → (${f2(s.x2)},${f2(s.y2)})`
  if (s.动作 === '点坐标') return `(${f2(s.x)}, ${f2(s.y)})`
  return s.值 ? `"${s.值}"` : ''
}
const f2 = (n?: number) => (n ?? 0).toFixed(2)

// ---------- 单步参数表单 ----------
function StepFields({ step, def, onChange }: { step: Step; def: ActionDef; onChange: (s: Step) => void }) {
  const set = (p: Partial<Step>) => onChange({ ...step, ...p })
  const useVar = !!step.变量

  return (
    <div className="sc-form">
      {def.hint && <div className="hint">{def.hint}</div>}

      {def.fields.includes('值') && !useVar && (
        <TextInput size="xs" label="内容" value={step.值 || ''} onChange={(e) => set({ 值: e.currentTarget.value })} />
      )}

      {/* 变量槽:把这一步的内容留空,运行时按设备注入不同内容(养号发帖的关键) */}
      {def.fields.includes('变量') && (
        <div className="sc-varrow">
          <label className="chk">
            <input type="checkbox" checked={useVar} onChange={(e) => set(e.target.checked ? { 变量: '正文', 值: undefined } : { 变量: undefined })} />
            用变量(每台设备内容不同)
          </label>
          {useVar && (
            <TextInput size="xs" placeholder="变量名,如 正文" value={step.变量 || ''} onChange={(e) => set({ 变量: e.currentTarget.value })} />
          )}
        </div>
      )}

      {def.fields.includes('xy') && (
        <div className="sc-inline">
          <NumberInput size="xs" label="x" step={0.01} min={0} max={1} decimalScale={3} value={step.x ?? 0.5} onChange={(v) => set({ x: Number(v) })} />
          <NumberInput size="xs" label="y" step={0.01} min={0} max={1} decimalScale={3} value={step.y ?? 0.5} onChange={(v) => set({ y: Number(v) })} />
        </div>
      )}
      {def.fields.includes('xy2') && (
        <div className="sc-inline">
          <NumberInput size="xs" label="起 x" step={0.01} min={0} max={1} decimalScale={2} value={step.x ?? 0.5} onChange={(v) => set({ x: Number(v) })} />
          <NumberInput size="xs" label="起 y" step={0.01} min={0} max={1} decimalScale={2} value={step.y ?? 0.8} onChange={(v) => set({ y: Number(v) })} />
          <NumberInput size="xs" label="止 x" step={0.01} min={0} max={1} decimalScale={2} value={step.x2 ?? 0.5} onChange={(v) => set({ x2: Number(v) })} />
          <NumberInput size="xs" label="止 y" step={0.01} min={0} max={1} decimalScale={2} value={step.y2 ?? 0.2} onChange={(v) => set({ y2: Number(v) })} />
        </div>
      )}
      {def.fields.includes('秒') && (
        <NumberInput size="xs" label="等待秒数" step={0.5} min={0} decimalScale={1} value={step.秒 ?? 1} onChange={(v) => set({ 秒: Number(v) })} />
      )}
      {def.fields.includes('次数') && (
        <NumberInput size="xs" label="重复次数" min={1} max={100} value={step.次数 ?? 3} onChange={(v) => set({ 次数: Number(v) })} />
      )}

      <div className="sc-inline">
        <NumberInput size="xs" label="失败重试" min={0} max={5} value={step.重试 ?? 0} onChange={(v) => set({ 重试: Number(v) })} style={{ width: 110 }} />
        <label className="chk" style={{ marginTop: 18 }}>
          <input type="checkbox" checked={!!step.可选} onChange={(e) => set({ 可选: e.target.checked })} />
          失败不中断
        </label>
      </div>
    </div>
  )
}

// ---------- 添加步骤 ----------
function AddStep({ onAdd, small }: { onAdd: (s: Step) => void; small?: boolean }) {
  const mk = (a: ActionDef): Step => {
    const s: Step = { 动作: a.do }
    if (a.do === '重复') s.次数 = 3
    if (a.do === '等') s.秒 = 1
    if (a.block) s.则 = []
    if (a.fields.includes('xy')) { s.x = 0.5; s.y = 0.5 }
    if (a.fields.includes('xy2')) { s.x = 0.5; s.y = 0.8; s.x2 = 0.5; s.y2 = 0.2 }
    return s
  }
  return (
    <Menu shadow="md" width={230} position="bottom-start">
      <Menu.Target>
        <button className={'addstep' + (small ? ' sm' : '')}>+ 添加步骤</button>
      </Menu.Target>
      <Menu.Dropdown>
        {ACTION_GROUPS.map((g) => (
          <div key={g.group}>
            <Menu.Label>{g.group}</Menu.Label>
            {g.items.map((a) => (
              <Menu.Item key={a.do} leftSection={<span>{a.icon}</span>} onClick={() => onAdd(mk(a))}>
                {a.label}
              </Menu.Item>
            ))}
          </div>
        ))}
      </Menu.Dropdown>
    </Menu>
  )
}

// ---------- 运行 ----------
function RunDialog({ flow, onClose }: { flow: Flow; onClose: () => void }) {
  const devices = useStore((s) => s.devices)
  const selected = useStore((s) => s.selected)
  const send = useStore((s) => s.send)
  const [params, setParams] = useState<Record<string, string>>({})
  const [picked, setPicked] = useState<Set<string>>(new Set(selected))
  const [destination, setDestination] = useState(defaultDestination)
  const [error, setError] = useState(''), [busy, setBusy] = useState(false)
  const submitKey = useRef('flow-results-' + crypto.randomUUID())
  const isMobile = useMediaQuery('(max-width: 720px)') ?? false

  const toggle = (id: string) =>
    { if (busy) return; submitKey.current = 'flow-results-' + crypto.randomUUID(); setPicked((p) => { const n = new Set(p); n.has(id) ? n.delete(id) : n.add(id); return n }) }

  const run = async () => {
    const ids = [...picked]
    if (!ids.length) { alert('先选至少一台设备'); return }
    if (busy) return
    if (destination.enabled) {
      if (!destination.categoryId) { setError('请选择归档分类'); return }
      const revision = (flow as Flow & { revision?: string }).revision
      if (!revision) { setError('此流程没有固定版本，请先保存并核验流程后再启用归档'); return }
      setBusy(true); setError('')
      try {
        const response = await fetch('/api/operations', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ capability: 'workflow.dispatch', target: { kind: 'function', id: 'workflow.dispatch' }, idempotencyKey: submitKey.current, input: { flow: flow.名称, revision, deviceIds: ids, params, results: destination } }) })
        if (!response.ok) throw new Error(await response.text())
        const value = await response.json()
        if (value.operation?.state !== 'succeeded' || !value.output?.batchId) throw new Error('流程未成功预约，请查看操作记录')
        onClose()
      } catch (e) { setError((e as Error).message) } finally { setBusy(false) }
      return
    }
    send({ type: 'flow_run', flow: flow.名称, deviceIds: ids, params })
    onClose()
  }

  return (
    <Modal opened onClose={() => { if (!busy) onClose() }} title={`运行「${flow.名称}」`} zIndex={90} fullScreen={isMobile} closeOnClickOutside={!busy} closeOnEscape={!busy} withCloseButton={!busy}>
      <div className="nj">
        {error && <Alert color="red">{error}</Alert>}
        {flow.变量?.length ? (
          <>
            <label>填写内容</label>
            {flow.变量.map((v) => (
              <TextInput key={v} size="xs" label={v} value={params[v] || ''} disabled={busy}
                onChange={(e) => { submitKey.current = 'flow-results-' + crypto.randomUUID(); setParams((p) => ({ ...p, [v]: e.currentTarget.value })) }} />
            ))}
          </>
        ) : (
          <div className="dim">此流程没有变量,直接跑。</div>
        )}
        <label style={{ marginTop: 12 }}>选设备({picked.size} 台)</label>
        <div className="dev-pick">
          {!devices.length && <span className="dim">无在线设备</span>}
          {devices.map((d) => (
            <span key={d.id} className={'chip' + (picked.has(d.id) ? ' on' : '')} onClick={() => toggle(d.id)}>
              {d.name || d.id}
            </span>
          ))}
        </div>
        <OutputSettings value={destination} disabled={busy} onChange={value => { setDestination(value); submitKey.current = 'flow-results-' + crypto.randomUUID() }} />
        <div className="njactions">
          <Button variant="default" disabled={busy} onClick={onClose}>取消</Button>
          <Button onClick={() => void run()} loading={busy} disabled={!picked.size}>运行 {picked.size} 台</Button>
        </div>
      </div>
    </Modal>
  )
}
