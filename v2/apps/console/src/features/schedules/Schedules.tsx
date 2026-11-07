import { useEffect, useMemo, useRef, useState } from 'react'
import {
  Accordion, Alert, Badge, Button, Card, Code, Collapse, Divider, Drawer, Group, Tooltip,
  Modal, MultiSelect, NumberInput, Paper, ScrollArea, SegmentedControl, Select, SimpleGrid, Switch,
  Skeleton, Stack, Table, Text, Textarea, TextInput, Timeline, UnstyledButton,
} from '@mantine/core'
import { usePerm, useStore } from '../../app/store'
import './schedules.css'
import { TemplateParameters, parameterDefaults, templateKey, validateParams, type ScriptTemplate, type TemplateCatalog } from '../workflows/TemplateParameters'
import { capabilityLabel, localDateTime, readTiming, type Repeat } from './form-values'
import { OutputSettings } from '../results/OutputSettings'
import { defaultDestination, type Destination } from '../results/api'

// 定时任务。
//
// 【这次重做的两个核心问题】
// ① 原来「执行什么」直接列 71 个能力（device.ui_setsel 这种），用户看不懂；
// ② 让人手写 cron（0 9 * * *），运营根本不会填。
//
// 所以加了一层「任务类型」：把能力翻译成人话（打开 App / 点屏幕上的字 / 输入文字…），
// 参数只问该问的那几个；触发时间做成"每天/每周/每月/间隔"选择，cron 由程序生成，
// 想手写的人再展开「高级」。
//
// 能力层没变，仍然是 operation.Request{capability,target,input} —— 只是不摊给用户看。

type Schedule = {
  id: string
  name: string
  enabled: boolean
  version: number
  nextAt: number
  everySeconds: number
  canManage: boolean
  cron?: string
  timeZone?: string
  capability?: string
  deviceIds?: string[]
}

type ScheduleDefinition = Schedule & {
  calendar?: { weekdays?: number[]; excludedDates?: string[] }
  request: { capability: string; target: { kind: string; id: string }; input: Record<string, unknown> }
}

type Occurrence = { id: string; dueAt: number; state: string; operationId?: string; batchId?: string }

type SchemaField = { type?: string; enum?: unknown[]; description?: string }
type Capability = {
  name: string
  version: string
  description: string
  targetKind: string
  targetId: string
  dynamicTarget?: boolean
  inputSchema: { properties?: Record<string, SchemaField>; required?: string[] }
}
type Flow = { 名称: string; revision: string }
type Device = { id: string; name: string; online: boolean; model?: string; battery?: number }
type ModelItem = { id: string; name: string; model: string; isDefault?: boolean }

const STATE_LABEL: Record<string, { label: string; color: string }> = {
  claimed: { label: '执行中', color: 'blue' },
  succeeded: { label: '成功', color: 'green' },
  failed: { label: '失败', color: 'red' },
  unknown: { label: '结果未知', color: 'orange' },
}

const HIDDEN_FIELDS = ['type', 'id', 'sessionId', 'requestId', 'deadlineAt', 'cmd', 'fence']

// ---- 任务类型：能力 → 人话
type Field = {
  key: string
  label: string
  hint?: string
  type: 'text' | 'textarea' | 'number' | 'select'
  options?: { value: string; label: string }[]
  placeholder?: string
  default?: string
  span?: 1 | 2
}
type TaskKind = {
  id: string
  icon: string
  label: string
  hint: string
  capability: string
  fields: Field[]
  // 把用户填的值拼成能力输入；deviceId 只有 function 类能力才用得上
  build: (values: Record<string, string>, ctx: { deviceId: string }) => Record<string, unknown>
}

const KEY_OPTIONS = [
  { value: '4', label: '返回' }, { value: '3', label: '主页' },
  { value: '26', label: '电源' }, { value: '66', label: '回车' },
  { value: '24', label: '音量 +' }, { value: '25', label: '音量 -' },
  { value: '187', label: '多任务' }, { value: '224', label: '唤醒' },
]

const TASK_KINDS: TaskKind[] = [
  {
    id: 'open-app', icon: '📱', label: '打开 App', hint: '定时把某个应用拉到前台',
    capability: 'device.open_app',
    fields: [{ key: 'pkg', label: '应用名或包名', type: 'text', placeholder: '抖音 或 com.ss.android.ugc.aweme', default: '抖音' }],
    build: (v) => ({ pkg: v.pkg }),
  },
  {
    id: 'click-text', icon: '🔍', label: '点屏幕上的字', hint: '找到这段文字并点一下（换机型也能用）',
    capability: 'device.find_text',
    fields: [{ key: 'val', label: '要点的文字', type: 'text', placeholder: '立即购买' }],
    build: (v) => ({ val: v.val, tap: true }),
  },
  {
    id: 'type-text', icon: '⌨️', label: '输入文字', hint: '往当前输入框里打字（支持中文）',
    capability: 'device.text',
    fields: [{ key: 'text', label: '输入内容', type: 'textarea', span: 2, placeholder: '番茄炒蛋' }],
    build: (v) => ({ text: v.text }),
  },
  {
    id: 'press-key', icon: '👆', label: '按一个键', hint: '返回 / 主页 / 电源 / 回车…',
    capability: 'device.key',
    fields: [{ key: 'key', label: '按键', type: 'select', options: KEY_OPTIONS, default: '4' }],
    build: (v) => ({ key: Number(v.key || 4) }),
  },
  {
    id: 'swipe', icon: '↔️', label: '滑动屏幕', hint: '上滑 / 下滑，坐标是 0~1 的比例',
    capability: 'device.swipe',
    fields: [
      { key: 'x', label: '起点 X', type: 'number', default: '0.5' },
      { key: 'y', label: '起点 Y', type: 'number', default: '0.8' },
      { key: 'x2', label: '终点 X', type: 'number', default: '0.5' },
      { key: 'y2', label: '终点 Y', type: 'number', default: '0.3' },
      { key: 'dur', label: '时长(毫秒)', type: 'number', default: '300' },
    ],
    build: (v) => ({ x: Number(v.x), y: Number(v.y), x2: Number(v.x2), y2: Number(v.y2), dur: Number(v.dur || 300) }),
  },
  {
    id: 'wake', icon: '💡', label: '点亮屏幕', hint: '把熄灭的屏幕唤醒（常配合其它任务用）',
    capability: 'device.wake', fields: [], build: () => ({}),
  },
  {
    id: 'run-flow', icon: '🧩', label: '跑一个流程', hint: '执行「工作流」里已经调好的流程',
    capability: 'workflow.dispatch',
    fields: [
      { key: 'flowName', label: '流程', type: 'select', options: [] },
      { key: 'revision', label: '版本号', type: 'text', hint: '选好流程后自动带出' },
    ],
    build: (v, ctx) => ({ flow: v.flowName, revision: v.revision, deviceIds: [ctx.deviceId] }),
  },
  {
    id: 'shell', icon: '🛠', label: '自定义脚本（高级）', hint: '直接下发一段 shell，跑在手机上',
    capability: 'device.shell',
    fields: [
      { key: 'text', label: '脚本内容', type: 'textarea', span: 2, placeholder: 'am start -a android.intent.action.VIEW -d "..."' },
      { key: 'value', label: '超时（秒，1~120）', type: 'number', default: '60' },
    ],
    build: (v) => ({ text: v.text, value: Number(v.value || 60) }),
  },
]

const WEEKDAYS = [
  { v: 1, label: '一' }, { v: 2, label: '二' }, { v: 3, label: '三' }, { v: 4, label: '四' },
  { v: 5, label: '五' }, { v: 6, label: '六' }, { v: 0, label: '日' },
]

function fmtTime(ms?: number) {
  if (!ms) return '—'
  return new Date(ms).toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}
function humanInterval(s?: number) {
  if (!s || s <= 0) return '单次'
  if (s % 3600 === 0) return `每 ${s / 3600} 小时`
  if (s % 60 === 0) return `每 ${s / 60} 分钟`
  return `每 ${s} 秒`
}

// 展示服务端保存的规则，不能把 everySeconds=0 的 Cron 任务当作单次任务。
function scheduleRule(item: Schedule) {
  if (!item.cron) return humanInterval(item.everySeconds)
  const [minute, hour, day, month, weekday] = item.cron.trim().split(/\s+/)
  const clock = `${hour?.padStart(2, '0')}:${minute?.padStart(2, '0')}`
  if (/^\d+$/.test(minute) && /^\d+$/.test(hour) && month === '*') {
    if (day === '*' && weekday === '*') return `每天 ${clock}`
    if (day === '*' && /^[0-7](,[0-7])*$/.test(weekday)) {
      return `每周${weekday.split(',').map(v => '日一二三四五六日'[Number(v)]).join('、')} ${clock}`
    }
    if (/^\d+$/.test(day) && weekday === '*') return `每月 ${day} 日 ${clock}`
  }
  return `Cron · ${item.cron}`
}

function ScheduleIcon() {
  return <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" aria-hidden="true">
    <rect x="3" y="5" width="18" height="16" rx="4" /><path d="M7 3v4M17 3v4M3 10h18M8 14h3M8 17h6" />
  </svg>
}
function relative(ms?: number) {
  if (!ms) return ''
  const diff = ms - Date.now()
  if (diff <= 0) return '即将触发'
  const min = Math.round(diff / 60000)
  if (min < 60) return `${min} 分钟后`
  const hour = Math.round(min / 60)
  if (hour < 24) return `${hour} 小时后`
  return `${Math.round(hour / 24)} 天后`
}

export function Schedules() {
  const allowed = usePerm('tool:view')
  const canCreate = usePerm('tool:invoke')

  const [items, setItems] = useState<Schedule[]>([])
  const [capabilities, setCapabilities] = useState<Capability[]>([])
  const [flows, setFlows] = useState<Flow[]>([])
  const [devices, setDevices] = useState<Device[]>([])
  const [deviceProfiles, setDeviceProfiles] = useState<Device[]>([])
  // 在线状态/电量来自 WS 推送（store.devices）；/api/devices 只有设备档案，没有 online
  const storeDevices = useStore((s) => s.devices)
  const [models, setModels] = useState<ModelItem[]>([])
  const [loading, setLoading] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [search, setSearch] = useState('')
  const [statusFilter, setStatusFilter] = useState('all')
  const [collapsed, setCollapsed] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<Schedule | null>(null)

  const [createOpen, setCreateOpen] = useState(false)
  const [detailId, setDetailId] = useState('')
  const [occurrences, setOccurrences] = useState<Occurrence[]>([])
  const [definition, setDefinition] = useState<ScheduleDefinition | null>(null)
  const [editing, setEditing] = useState<ScheduleDefinition | null>(null)
  const [formEnabled, setFormEnabled] = useState(true)
  const [calendar, setCalendar] = useState<ScheduleDefinition['calendar']>({})
  const [baseInput, setBaseInput] = useState<Record<string, unknown>>({})
  const [destination, setDestination] = useState(defaultDestination)
  const [deviceIds, setDeviceIds] = useState<string[]>([])
  const [onceAt, setOnceAt] = useState(() => localDateTime(Date.now() + 3600000))
  const [timeZone, setTimeZone] = useState('Asia/Shanghai')
  const [timeoutSec, setTimeoutSec] = useState<number | string>(240)
  // 创建重试复用同一幂等键，编辑则由服务端版本号防止覆盖。
  const creationKey = useRef('')
  const editRequest = useRef(0)
  const [confirmStop, setConfirmStop] = useState(false)
  const [confirmDelete, setConfirmDelete] = useState(false)

  // ---- 表单
  const [name, setName] = useState('')
  const [deviceId, setDeviceId] = useState('')
  const [mode, setMode] = useState<'ai' | 'script' | 'template'>('ai')
  const [templates, setTemplates] = useState<ScriptTemplate[]>([])
  const [templateId, setTemplateId] = useState('')
  const [templateParams, setTemplateParams] = useState<Record<string, unknown>>({})
  const selectedTemplate = templates.find(t => templateKey(t) === templateId)
  const [prompt, setPrompt] = useState('')
  const [modelId, setModelId] = useState('')
  const [maxSteps, setMaxSteps] = useState<number | string>(40)
  const [kindId, setKindId] = useState('open-app')
  const [values, setValues] = useState<Record<string, string>>({})
  // 时间
  const [repeat, setRepeat] = useState<Repeat>('daily')
  const [clock, setClock] = useState('08:00')
  const [weekdays, setWeekdays] = useState<number[]>([1])
  const [monthDay, setMonthDay] = useState<string>('1')
  const [intervalValue, setIntervalValue] = useState<number | string>(60)
  const [intervalUnit, setIntervalUnit] = useState<'min' | 'hour'>('min')
  // 高级：手写 cron / 任意能力
  const [advancedCron, setAdvancedCron] = useState('')
  const [advancedCapability, setAdvancedCapability] = useState('')
  const [advancedParams, setAdvancedParams] = useState<Record<string, string>>({})
  const [useAdvancedCapability, setUseAdvancedCapability] = useState(false)

  const kind = TASK_KINDS.find((k) => k.id === kindId) || TASK_KINDS[0]
  const capability = useMemo(() => capabilities.find((c) => c.name === kind.capability), [capabilities, kind.capability])
  const advancedCap = useMemo(
    () => capabilities.find((c) => c.name === advancedCapability),
    [capabilities, advancedCapability],
  )
  const advancedFields = useMemo(() => {
    const props = advancedCap?.inputSchema.properties || {}
    return Object.entries(props).filter(([k]) => !HIDDEN_FIELDS.includes(k))
  }, [advancedCap])
  const isWorkflow = mode === 'script' && !useAdvancedCapability && kindId === 'run-flow'
  const needsDevice = mode === 'ai' || mode === 'template' || (useAdvancedCapability ? advancedCap?.dynamicTarget : capability?.dynamicTarget)
  // 【设备下拉必须能一眼看出在线状态】
  //
  // 原来只在标签末尾拼"· 在线/· 离线"这几个字，一长串设备里扫过去根本认不出来，
  // 客户会挑到离线设备、任务建好之后必然失败（真机反馈：不知道哪台在线）。
  // 这里改成：在线排在前面 + 前面带一个绿点，离线置灰并标注。
  // 只改展示，不动可选项：离线设备仍然可选（有些机型是暂时断线，保存时服务端还会校验）。
  const deviceOptions = useMemo(() => {
    const options = devices.map(d => ({
      value: d.id,
      label: `${d.name || d.model || '未命名设备'} · ${d.id}${d.online ? ' · 在线' : ' · 离线'}`,
      online: Boolean(d.online),
    }))
    // 已选设备即使暂时不可见也必须显示出来，保存时再明确报错，不能自动换机。
    for (const id of [...deviceIds, deviceId].filter(Boolean)) {
      if (!options.some(option => option.value === id)) options.push({ value: id, label: `${id} · 当前不可见，请核对`, online: false })
    }
    // 在线优先，同状态内保持原有顺序（稳定排序）
    return options.sort((a, b) => Number(b.online) - Number(a.online))
  }, [devices, deviceIds, deviceId])

  const renderDeviceOption: Parameters<typeof MultiSelect>[0]['renderOption'] = ({ option }) => {
    const online = (option as { online?: boolean }).online
    return (
      <Group gap={8} wrap="nowrap">
        <span
          aria-hidden
          style={{
            width: 8, height: 8, borderRadius: 999, flex: '0 0 8px',
            background: online ? '#2f9e44' : '#868e96',
            boxShadow: online ? '0 0 0 2px rgba(47,158,68,.18)' : 'none',
          }}
        />
        <Text size="sm" c={online ? undefined : 'dimmed'} style={{ whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>
          {option.label}
        </Text>
      </Group>
    )
  }
  const deviceLabel = (id: string) => devices.find(device => device.id === id)?.name || id

  // 档案提供已登记的离线设备；在线状态只信 WS，不能把档案默认当在线。
  useEffect(() => {
    if (!allowed) return
    const merged = new Map(deviceProfiles.map(device => [device.id, { ...device, online: false }]))
    for (const device of (storeDevices || []) as Device[]) merged.set(device.id, { ...merged.get(device.id), ...device })
    setDevices([...merged.values()])
    // 设备断线或移出范围时保留原选择，不悄悄替换为另一台手机。
  }, [allowed, storeDevices, deviceProfiles])

  const load = () => {
    if (!allowed) return
    setLoading(true)
    fetch('/api/schedules')
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error('加载失败 ' + r.status))))
      .then((v: Schedule[]) => { setItems(v || []); setError('') })
      .catch((e) => setError(String(e.message || e)))
      .finally(() => setLoading(false))
  }
  useEffect(() => { load() }, [allowed])

  useEffect(() => {
    if (!allowed || !canCreate) return
    fetch('/api/capabilities').then((r) => (r.ok ? r.json() : []))
      .then((v: Capability[]) => setCapabilities(Array.isArray(v) ? v : [])).catch(() => {})
    fetch('/api/models').then((r) => (r.ok ? r.json() : { items: [] }))
      .then((v: { items?: ModelItem[] }) => setModels(v.items || [])).catch(() => {})
    fetch('/api/script-templates').then(r => r.ok ? r.json() : { items: [] })
      .then((v: TemplateCatalog) => setTemplates(v.items || [])).catch(() => {})
    fetch('/api/flows').then((r) => (r.ok ? r.json() : []))
      .then((v: Flow[]) => setFlows(Array.isArray(v) ? v : [])).catch(() => {})
    fetch('/api/devices').then(r => r.ok ? r.json() : [])
      .then((v: Device[]) => setDeviceProfiles(Array.isArray(v) ? v : [])).catch(() => {})
  }, [allowed, canCreate])

  useEffect(() => {
    setOccurrences([]); setDefinition(null); setConfirmStop(false); setConfirmDelete(false)
    if (!detailId) return
    let active = true
    const q = (extra: string) => fetch('/api/schedules?id=' + encodeURIComponent(detailId) + extra)
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error(String(r.status)))))
    q('&occurrences=1').then(v => { if (active) setOccurrences(v) }).catch(() => {})
    q('&definition=1').then(v => { if (active) setDefinition(v) }).catch(() => {})
    return () => { active = false }
  }, [detailId])

  const newTask = () => {
    editRequest.current++
    setEditing(null); setName(''); setFormEnabled(true); setCalendar({}); setBaseInput({})
    setDestination(defaultDestination())
    setTemplateId(''); setTemplateParams({})
    setMode('ai'); setPrompt(''); setModelId(''); setMaxSteps(40); setTimeoutSec(240)
    setKindId('open-app'); setValues({}); setDeviceId(''); setDeviceIds([])
    setRepeat('daily'); setClock('08:00'); setWeekdays([1]); setMonthDay('1')
    setIntervalValue(60); setIntervalUnit('min'); setAdvancedCron(''); setTimeZone('Asia/Shanghai')
    setOnceAt(localDateTime(Date.now() + 3600000))
    setUseAdvancedCapability(false); setAdvancedCapability(''); setAdvancedParams({})
    creationKey.current = 'schedule-' + crypto.randomUUID()
    setError(''); setCreateOpen(true)
  }

  const editTask = async (item: Schedule) => {
    const requestId = ++editRequest.current
    setBusy(true); setError('')
    try {
      const response = await fetch('/api/schedules?id=' + encodeURIComponent(item.id) + '&definition=1')
      if (!response.ok) throw new Error(await response.text())
      const saved: ScheduleDefinition = await response.json()
      if (requestId !== editRequest.current) return
      if (!saved.request || !saved.version) throw new Error('服务端没有返回完整的任务定义')
      const envelope = saved.request.capability === 'automation.dispatch' ? saved.request.input : null
      const effectiveRequest = envelope ? { ...saved.request, capability: String(envelope.capability), input: envelope.input as Record<string, unknown> } : saved.request
      const input = effectiveRequest.input || {}
      setDestination({ ...defaultDestination(), ...((envelope?.results || input.results || {}) as Partial<Destination>) })
      const timing = readTiming(saved)
      setEditing(saved); setFormEnabled(saved.enabled); setName(saved.name)
      setCalendar(saved.calendar || {}); setBaseInput(input)
      setRepeat(timing.repeat); setClock(timing.clock); setWeekdays(timing.weekdays)
      setMonthDay(timing.monthDay); setIntervalValue(timing.intervalValue); setIntervalUnit('min')
      setAdvancedCron(timing.advancedCron); setTimeZone(timing.timeZone); setOnceAt(timing.onceAt)
      setValues({}); setAdvancedParams({}); setAdvancedCapability(''); setUseAdvancedCapability(false)
      const selectedDevices = envelope && Array.isArray(envelope.deviceIds) ? envelope.deviceIds as string[] : Array.isArray(input.deviceIds) ? input.deviceIds as string[] : effectiveRequest.target.kind === 'device' ? [effectiveRequest.target.id] : input.device ? [String(input.device)] : []
      setDeviceIds(selectedDevices)
      setDeviceId(selectedDevices[0] || '')
      if (effectiveRequest.capability === 'script.dispatch') {
        setMode('template'); setTemplateId(`${String(input.templateId)}@${String(input.version)}`)
        setTemplateParams(input.params && typeof input.params === 'object' ? input.params as Record<string, unknown> : {})
      } else if (effectiveRequest.capability === 'ai.task') {
        setMode('ai'); setPrompt(String(input.prompt || '')); setModelId(String(input.model || ''))
        setMaxSteps(Number(input.maxSteps ?? 40)); setTimeoutSec(Number(input.timeoutSec ?? 240))
      } else {
        setMode('script')
        if (effectiveRequest.capability === 'workflow.dispatch') {
          setKindId('run-flow'); setValues({ flowName: String(input.flow || ''), revision: String(input.revision || '') })
        } else {
          // 原始参数完整回填，未在模板中列出的字段不能在保存时被静默丢弃。
          setUseAdvancedCapability(true); setAdvancedCapability(effectiveRequest.capability)
          setAdvancedParams(Object.fromEntries(Object.entries(input).map(([key, value]) => [key, typeof value === 'string' ? value : JSON.stringify(value)])))
        }
      }
      setDetailId(''); setCreateOpen(true)
    } catch (e) { if (requestId === editRequest.current) setError((e as Error).message) }
    finally { if (requestId === editRequest.current) setBusy(false) }
  }

  // 时间 → cron / everySeconds
  const timing = (): { cron: string; everySeconds: number; nextAt: number; timeZone: string } => {
    if (advancedCron.trim()) return { cron: advancedCron.trim(), everySeconds: 0, nextAt: 0, timeZone }
    // 立即执行由服务端时钟计算，避免本机时钟误差或网络延迟导致时间已过。
    if (repeat === 'now') return { cron: '', everySeconds: 0, nextAt: 0, timeZone: '' }
    if (repeat === 'once') return { cron: '', everySeconds: 0, nextAt: new Date(onceAt).getTime(), timeZone: '' }
    if (repeat === 'interval') {
      const n = Number(intervalValue) || 60
      const everySeconds = Math.max(60, Math.round(intervalUnit === 'hour' ? n * 3600 : n * 60))
      // 只改设备或内容时保留未来的下次时间；新间隔从保存时刻开始计时。
      const nextAt = editing?.everySeconds === everySeconds && editing.nextAt > Date.now()
        ? editing.nextAt : Date.now() + everySeconds * 1000
      return { cron: '', everySeconds, nextAt, timeZone: '' }
    }
    const [hh, mm] = (clock || '08:00').split(':').map((x) => parseInt(x, 10) || 0)
    if (repeat === 'daily') return { cron: `${mm} ${hh} * * *`, everySeconds: 0, nextAt: 0, timeZone }
    if (repeat === 'weekly') {
      const days = (weekdays.length ? weekdays : [1]).join(',')
      return { cron: `${mm} ${hh} * * ${days}`, everySeconds: 0, nextAt: 0, timeZone }
    }
    return { cron: `${mm} ${hh} ${monthDay} * *`, everySeconds: 0, nextAt: 0, timeZone }
  }

  const submit = async () => {
    if (busy) return
    if (!name.trim()) { setError('给任务起个名字'); return }
    // AI 模式：能力固定是 ai.task，参数就是那段话 + 模型
    const aiCap = capabilities.find((c) => c.name === 'ai.task')
    if (mode === 'ai' && !aiCap) { setError('服务端还没有 ai.task 能力，请先升级服务端'); return }
    if (mode === 'ai' && !prompt.trim()) { setError('先用一句话说清楚要做什么'); return }
    const targetCap = mode === 'template' ? capabilities.find(c => c.name === 'script.dispatch') : mode === 'ai' ? aiCap : useAdvancedCapability ? advancedCap : capability
    if (mode === 'template' && !selectedTemplate) { setError('请选择当前可用的内置模板版本'); return }
    // 模板参数先在前端校验：越界/类型不符要说清楚是哪个字段，不把裸 400 丢给用户。
    if (mode === 'template' && selectedTemplate) {
      const invalid = validateParams(selectedTemplate.inputSchema, templateParams)
      if (invalid) { setError(invalid); return }
    }
    if (!targetCap) { setError('这个操作暂时不可用，请换一个'); return }
    if ((mode === 'ai' || mode === 'template' || targetCap.dynamicTarget) && !deviceIds.length) { setError('至少选择一台执行设备'); return }
    if (isWorkflow && !deviceIds.length) { setError('至少选择一台工作流执行设备'); return }
    if (destination.enabled && !destination.categoryId) { setError('请选择成果归档分类'); return }
    if (!advancedCron.trim() && repeat === 'weekly' && !weekdays.length) { setError('至少选择一个星期'); return }
    if (!advancedCron.trim() && repeat === 'once' && (!Number.isFinite(new Date(onceAt).getTime()) || (formEnabled && new Date(onceAt).getTime() <= Date.now()))) { setError('请选择有效的单次执行时间；启用时必须晚于现在'); return }
    setBusy(true); setError('')
    try {
      let input: Record<string, unknown>
      if (mode === 'template' && selectedTemplate) {
        input = { templateId: selectedTemplate.id, version: selectedTemplate.version, digest: editing ? baseInput.digest : selectedTemplate.digest, deviceIds, params: templateParams }
      } else if (mode === 'ai') {
        // ai.task 是 function 目标（避免和设备指令抢目标锁），所以设备要放进 input，
        // 不能只放在 target.id 里 —— 否则后端校验会说"能力输入无效: device 必填"。
        input = { ...baseInput, prompt: prompt.trim(), device: deviceId }
        delete input.model
        if (modelId) input.model = modelId
        const steps = Number(maxSteps)
        if (Number.isFinite(steps) && steps > 0) input.maxSteps = Math.min(120, Math.floor(steps))
        input.timeoutSec = Number(timeoutSec)
      } else if (useAdvancedCapability) {
        input = { ...baseInput }
        for (const [key, raw] of Object.entries(advancedParams)) {
          if (raw === '') { input[key] = ''; continue }
          const type = advancedCap?.inputSchema.properties?.[key]?.type || (Array.isArray(baseInput[key]) ? 'array' : typeof baseInput[key])
          if (type === 'integer' || type === 'number') input[key] = Number(raw)
          else if (type === 'boolean') input[key] = raw === 'true'
          else if (type === 'object' || type === 'array') input[key] = JSON.parse(raw)
          else input[key] = raw
        }
      } else {
        const effectiveValues = Object.fromEntries(kind.fields.map(field => [field.key, values[field.key] ?? field.default ?? '']))
        input = { ...baseInput, ...kind.build(effectiveValues, { deviceId }) }
        if (isWorkflow) input.deviceIds = deviceIds
      }
      const t = timing()
      let request = {
        capability: targetCap.name,
        target: { kind: targetCap.targetKind, id: targetCap.dynamicTarget ? deviceId : targetCap.targetId },
        input,
      }
      if (mode === 'ai' || (targetCap.targetKind === 'device' && targetCap.dynamicTarget)) {
        const dispatcher = capabilities.find(cap => cap.name === 'automation.dispatch')
        if (!dispatcher) throw new Error('服务端尚未提供多设备批次能力，请更新服务端后再保存')
        request = { capability: dispatcher.name, target: { kind: dispatcher.targetKind, id: dispatcher.targetId }, input: { name: name.trim(), capability: targetCap.name, capabilityVersion: targetCap.version, deviceIds, input } }
      }
      // 归档配置属于本次执行信封，不能混入业务脚本参数或 AI 提示词。
      if (['automation.dispatch', 'script.dispatch', 'workflow.dispatch'].includes(request.capability)) {
        delete request.input.results
        if (destination.enabled) request.input.results = destination
      }
      const response = await fetch('/api/schedules', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', ...(!editing ? { 'Idempotency-Key': creationKey.current || (creationKey.current = 'schedule-' + crypto.randomUUID()) } : {}) },
        body: JSON.stringify({
          ...(editing ? { id: editing.id, version: editing.version } : { version: 0 }),
          name: name.trim(),
          enabled: formEnabled,
          nextAt: t.nextAt,
          triggerNow: repeat === 'now' && !advancedCron.trim(),
          everySeconds: t.everySeconds,
          cron: t.cron,
          timeZone: t.timeZone,
          calendar: t.cron ? calendar || {} : {},
          request,
        }),
      })
      if (!response.ok) {
        const message = await response.text()
        throw new Error(response.status === 409 ? '任务版本已变化，请关闭表单后重新点击编辑加载最新配置。当前填写内容仍保留。' : message)
      }
      setCreateOpen(false)
      setName(''); setValues({}); setAdvancedCron(''); setUseAdvancedCapability(false)
      setNotice(editing ? `已保存：${name.trim()}。修改只影响后续触发，当前执行保持原配置。` : '已创建：' + name.trim())
      load()
    } catch (e) {
      setError(String((e as Error).message || e))
    } finally { setBusy(false) }
  }

  const stop = async (item: Schedule) => {
    setBusy(true); setError('')
    try {
      const response = await fetch('/api/schedules', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ action: 'disable', id: item.id, version: item.version }),
      })
      if (!response.ok) throw new Error(await response.text())
      setNotice('已停用：' + item.name)
      setConfirmStop(false)
      load()
    } catch (e) {
      setError(String((e as Error).message || e))
    } finally { setBusy(false) }
  }

  // 重新启用：停用后想接着用，不必重建一条（重建会丢原来的触发记录）。
  const enable = async (item: Schedule) => {
    setBusy(true); setError('')
    try {
      const response = await fetch('/api/schedules', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ action: 'enable', id: item.id, version: item.version }),
      })
      if (!response.ok) throw new Error(await response.text())
      setNotice('已启用：' + item.name)
      load()
    } catch (e) { setError(String((e as Error).message || e)) } finally { setBusy(false) }
  }

  // 删除：测试任务建多了要能清掉，否则列表全是 "1"、"2"、"313"。
  const remove = async (item: Schedule) => {
    setBusy(true); setError('')
    try {
      const response = await fetch('/api/schedules', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ action: 'delete', id: item.id, version: item.version }),
      })
      if (!response.ok) throw new Error(await response.text())
      setNotice('已删除：' + item.name)
      setDeleteTarget(null)
      setDetailId('')
      load()
    } catch (e) { setError(String((e as Error).message || e)) } finally { setBusy(false) }
  }

  if (!allowed) return null
  const enabledCount = items.filter((i) => i.enabled).length
  const nextRun = items.filter((i) => i.enabled && i.nextAt).sort((a, b) => a.nextAt - b.nextAt)[0]
  const visibleItems = items.filter(item =>
    (statusFilter === 'all' || item.enabled === (statusFilter === 'enabled')) &&
    `${item.name} ${item.id} ${item.deviceIds?.map(id => `${deviceLabel(id)} ${id}`).join(' ') || ''}`.toLowerCase().includes(search.trim().toLowerCase()))

  return (
    <Card withBorder radius="lg" p={0} className="schedule-panel">
      <div className="schedule-heading">
      <Group justify="space-between" align="flex-start" gap="md">
        <div>
          <Text className="schedule-eyebrow">自动化 / 任务计划</Text>
          <Group gap="sm" mt={4}>
            <span className="schedule-title-icon"><ScheduleIcon /></span>
            <Text fw={650} size="md">定时任务</Text>
            <Badge variant="light" color="green" size="sm">{items.length} 个计划</Badge>
          </Group>
          <Text size="xs" c="dimmed" mt={4}>启用 {enabledCount} · 停用 {items.length - enabledCount}{nextRun ? ` · 下次 ${fmtTime(nextRun.nextAt)}` : ''}</Text>
        </div>
        <Group gap="xs">
          <Button variant="subtle" size="compact-xs" onClick={() => setCollapsed(value => !value)} aria-expanded={!collapsed}>{collapsed ? '展开计划' : '收起计划'}</Button>
          <Button variant="default" size="xs" radius="md" onClick={load} loading={loading}>刷新</Button>
          {canCreate && <Button size="xs" radius="md" disabled={busy} onClick={newTask}>＋ 新建任务</Button>}
        </Group>
      </Group>
      </div>

      <Collapse in={!collapsed}>
      <div className="schedule-body">
      <Group justify="space-between" gap="sm" mb="xs">
        <SegmentedControl value={statusFilter} onChange={setStatusFilter} radius="md" size="sm"
          data={[{ label: `全部 ${items.length}`, value: 'all' }, { label: `启用中 ${enabledCount}`, value: 'enabled' }, { label: '已停用', value: 'disabled' }]} />
        <TextInput aria-label="搜索任务" placeholder="搜索任务名称或 ID" value={search}
          onChange={event => setSearch(event.currentTarget.value)} radius="md" className="schedule-search" />
      </Group>

      {error && <Alert color="red" variant="light" mb="sm" withCloseButton onClose={() => setError('')}>{error}</Alert>}
      {notice && <Alert color="green" variant="light" mb="sm" withCloseButton onClose={() => setNotice('')}>{notice}</Alert>}

      {loading && !items.length && <Stack gap="xs">{[0, 1, 2].map((i) => <Skeleton key={i} height={44} radius="sm" />)}</Stack>}

      {!loading && !items.length && (
        <Paper radius="md" p="xl" className="schedule-empty">
          <Stack align="center" gap={10}>
            <span className="schedule-empty-icon"><ScheduleIcon /></span>
            <Text fw={600}>从第一个自动化计划开始</Text>
            <Text size="xs" c="dimmed" ta="center" maw={460}>
              选择设备，填写执行内容，再安排触发时间。任务的每次触发都可以在详情中查看。
            </Text>
            {canCreate && <Button mt="xs" onClick={newTask}>创建第一个任务</Button>}
          </Stack>
        </Paper>
      )}

      {!!items.length && (
        <ScrollArea.Autosize mah={240}>
          <Table highlightOnHover verticalSpacing="xs" horizontalSpacing="sm" miw={1100} className="schedule-table">
            <Table.Thead>
              <Table.Tr>
                <Table.Th w="23%">任务名称</Table.Th><Table.Th w={90}>计划状态</Table.Th><Table.Th w="23%">指定设备</Table.Th>
                <Table.Th>触发规则</Table.Th><Table.Th w={155}>下次触发</Table.Th><Table.Th w={210} ta="right">操作</Table.Th>
              </Table.Tr>
            </Table.Thead>
            <Table.Tbody>
              {visibleItems.map((item) => (
                <Table.Tr key={item.id} style={{ cursor: 'pointer' }} onClick={() => setDetailId(item.id)}>
                  <Table.Td><Group gap="sm" wrap="nowrap"><span className="schedule-row-icon"><ScheduleIcon /></span><div style={{ minWidth: 0 }}><Text size="sm" fw={600} truncate title={item.name}>{item.name}</Text><Text size="xs" c="dimmed" mt={3} truncate>{capabilityLabel(item.capability)} · {item.id.slice(0, 12)}</Text></div></Group></Table.Td>
                  <Table.Td>
                    <Badge size="sm" variant="light" color={item.enabled ? 'green' : 'gray'}>
                      {item.enabled ? '启用中' : '已停用'}
                    </Badge>
                  </Table.Td>
                  <Table.Td><Text size="sm" truncate title={item.deviceIds?.map(deviceLabel).join('、')}>{item.deviceIds?.length ? item.deviceIds.length === 1 ? deviceLabel(item.deviceIds[0]) : `${item.deviceIds.length} 台设备` : '—'}</Text><Text size="xs" c="dimmed" lineClamp={1}>{item.deviceIds?.length === 1 ? item.deviceIds[0] : item.deviceIds?.map(deviceLabel).join('、')}</Text></Table.Td>
                  <Table.Td><Text size="sm">{scheduleRule(item)}</Text><Text size="xs" c="dimmed" mt={3}>{item.cron ? item.timeZone || '服务端时区' : '按计划触发'}</Text></Table.Td>
                  <Table.Td>
                    <Text size="xs">{item.enabled ? fmtTime(item.nextAt) : '—'}</Text>
                    {item.enabled && <Text size="xs" c="dimmed">{relative(item.nextAt)}</Text>}
                  </Table.Td>
                  <Table.Td>
                    <Group gap={4} justify="flex-end" onClick={(e) => e.stopPropagation()}>
                      <Button size="compact-xs" variant="subtle" onClick={() => setDetailId(item.id)}>详情</Button>
                      <Tooltip disabled={item.canManage && canCreate} label="需要创建者或本租户管理员管理权限，以及工具调用权限" color="dark.5" c="gray.1" fz="xs" multiline w={220} withArrow openDelay={400}><span><Button size="compact-xs" variant="subtle" disabled={busy || !item.canManage || !canCreate} onClick={() => editTask(item)}>编辑</Button></span></Tooltip>
                      {item.enabled && item.canManage && (
                        <Button size="compact-xs" variant="subtle" color="red" loading={busy} onClick={() => stop(item)}>停用</Button>
                      )}
                      {!item.enabled && item.canManage && <Button size="compact-xs" variant="subtle" loading={busy} onClick={() => enable(item)}>启用</Button>}
                      <Tooltip disabled={item.canManage} label="仅创建者或本租户有设备权限的管理员可删除" color="dark.5" c="gray.1" fz="xs" multiline w={220} withArrow openDelay={400}><span><Button size="compact-xs" variant="subtle" color="red" disabled={busy || !item.canManage} onClick={() => { setError(''); setDeleteTarget(item) }}>删除</Button></span></Tooltip>
                    </Group>
                  </Table.Td>
                </Table.Tr>
              ))}
              {!visibleItems.length && <Table.Tr><Table.Td colSpan={6}><Text ta="center" c="dimmed" py="xl">没有符合筛选条件的任务</Text></Table.Td></Table.Tr>}
            </Table.Tbody>
          </Table>
        </ScrollArea.Autosize>
      )}
      <Text size="xs" c="dimmed" mt={6}>{loading ? '正在更新计划…' : `共 ${visibleItems.length} 个计划`} · 下方为执行记录，可收起计划扩大查看区域</Text>
      </div>
      </Collapse>

      <Modal opened={!!deleteTarget} onClose={() => { if (!busy) setDeleteTarget(null) }} title="删除定时任务" centered radius="md" closeOnEscape={!busy} closeOnClickOutside={!busy}>
        <Stack gap="md">
          <Text size="sm">确认删除「{deleteTarget?.name}」？定义和触发记录会被删除，此操作不可恢复。</Text>
          {error && <Alert color="red">{error}</Alert>}
          <Group justify="flex-end"><Button variant="default" disabled={busy} onClick={() => setDeleteTarget(null)}>取消</Button><Button color="red" loading={busy} onClick={() => deleteTarget && remove(deleteTarget)}>确认删除</Button></Group>
        </Stack>
      </Modal>

      {/* ---------------- 新建 ---------------- */}
      <Modal opened={createOpen} onClose={() => { if (!busy) setCreateOpen(false) }} closeOnClickOutside={false} closeOnEscape={!busy} withCloseButton={!busy} title={<div><Text fw={650} size="lg">{editing ? '编辑定时任务' : '新建定时任务'}</Text><Text size="xs" c="dimmed" mt={4}>{editing ? '保存只影响后续触发，已开始的执行保持原配置' : '配置执行内容、目标设备与触发规则'}</Text></div>} size="xl" centered radius="lg" classNames={{ content: 'schedule-modal', header: 'schedule-modal-header', body: 'schedule-modal-body' }}>
        <Stack gap="lg">
          {error && <Alert color="red" variant="light">{error}</Alert>}
          <Text className="schedule-section-label">01 / 基本信息</Text>
          <TextInput label="任务名称" placeholder="例如：每天早上打开抖音" required
            value={name} onChange={(e) => setName(e.currentTarget.value)} maxLength={128} />

          {/* 做什么 */}
          <div>
            <Group justify="space-between" mb={8}>
              <Text className="schedule-section-label">02 / 执行内容</Text>
              <SegmentedControl size="xs" value={mode} disabled={!!editing}
                onChange={(v) => { setMode(v as 'ai' | 'script' | 'template'); setUseAdvancedCapability(false); setBaseInput({}) }}
                data={[{ label: '🤖 交给模型（推荐）', value: 'ai' }, { label: '📜 内置脚本', value: 'template' }, { label: '⚙️ 固定动作', value: 'script' }]} />
            </Group>

            {mode === 'template' ? (
              <Stack gap="sm">
                <Select label="只读脚本模板" required disabled={!!editing} value={templateId || null}
                  data={[...templates.map(t => ({ value: templateKey(t), label: `${t.name} · ${t.version}` })), ...(templateId && !selectedTemplate ? [{ value: templateId, label: `${templateId}（当前不可用）` }] : [])]}
                  onChange={value => { const t = templates.find(item => templateKey(item) === value); setTemplateId(value || ''); setTemplateParams(t ? parameterDefaults(t.inputSchema) : {}) }} />
                {selectedTemplate ? <>
                  <Text size="sm" c="dimmed">{selectedTemplate.description}</Text>
                  <TemplateParameters schema={selectedTemplate.inputSchema} value={templateParams} onChange={setTemplateParams} />
                </> : <Alert color="yellow">请选择可用模板。若没有模板，请确认服务端已启用 JS 执行器且账号具备所需工具权限。</Alert>}
              </Stack>
            ) : mode === 'ai' ? (
              <Stack gap="sm">
                <Textarea label="用一句话说清楚" required minRows={3}
                  placeholder="例如：打开抖音，搜索番茄炒蛋，点开第一条视频"
                  description="模型会自己看屏幕、决定点哪里；App 改版也不用重配"
                  value={prompt} onChange={(e) => setPrompt(e.currentTarget.value)} />
                <SimpleGrid cols={{ base: 1, sm: 3 }}>
                  <Select label="用哪个模型" clearable
                    data={models.map((m) => ({ value: m.id, label: m.name + (m.isDefault ? '（默认）' : '') }))}
                    value={modelId} onChange={(v) => setModelId(v || '')}
                    placeholder="留空 = 账号默认模型" />
                  <NumberInput label="最多执行几步" min={1} max={120} value={maxSteps} onChange={setMaxSteps}
                    description="步数越多越慢越贵；一般 20~40 够用" />
                  <NumberInput label="超时（秒）" min={30} max={280} value={timeoutSec} onChange={setTimeoutSec} description="超过时限进入任务停止流程" />
                </SimpleGrid>
              </Stack>
            ) : useAdvancedCapability ? (
              <Alert color="gray" variant="light">正在编辑已登记工具：{advancedCapability}。参数位于下方高级设置中，原始字段会保留。</Alert>
            ) : (
              <SimpleGrid cols={{ base: 1, xs: 2, sm: 3 }} spacing="xs">
                {TASK_KINDS.map((k) => (
                  <UnstyledButton key={k.id} disabled={!!editing} onClick={() => { setKindId(k.id); setValues({}); setBaseInput({}); setUseAdvancedCapability(false) }}
                    className={'schedule-kind' + (kindId === k.id ? ' is-selected' : '')} aria-pressed={kindId === k.id}>
                    <Group gap={6} wrap="nowrap"><Text size="sm">{k.icon}</Text><Text size="sm" fw={500}>{k.label}</Text></Group>
                    <Text size="xs" c="dimmed" mt={2}>{k.hint}</Text>
                  </UnstyledButton>
                ))}
              </SimpleGrid>
            )}
          </div>

          {/* 固定动作的参数 */}
          {mode === 'script' && !useAdvancedCapability && !!kind.fields.length && (
            <SimpleGrid cols={2}>
              {kind.fields.map((f) => {
                const val = values[f.key] ?? (f.default || '')
                const set = (v: string) => setValues((prev) => ({ ...prev, [f.key]: v }))
                if (f.type === 'select') {
                  const data = f.key === 'flowName'
                    ? [...flows.map((x) => ({ value: x.名称, label: x.名称 })), ...(val && !flows.some(x => x.名称 === val) ? [{ value: val, label: `${val}（当前未列出，请核对）` }] : [])]
                    : (f.options || [])
                  return <Select key={f.key} label={f.label} description={f.hint} data={data} value={val} onChange={(v) => {
                    set(v || '')
                    if (f.key === 'flowName') {
                      const flow = flows.find((x) => x.名称 === (v || ''))
                      if (flow) setValues((prev) => ({ ...prev, revision: flow.revision }))
                    }
                  }} placeholder={f.placeholder || '请选择'} />
                }
                if (f.type === 'number') {
                  return <NumberInput key={f.key} label={f.label} description={f.hint} value={val === '' ? '' : Number(val)}
                    onChange={(v) => set(v === '' ? '' : String(v))} />
                }
                if (f.type === 'textarea') {
                  return <Textarea key={f.key} label={f.label} description={f.hint} placeholder={f.placeholder}
                    minRows={3} value={val} onChange={(e) => set(e.currentTarget.value)} />
                }
                return <TextInput key={f.key} label={f.label} description={f.hint} placeholder={f.placeholder}
                  value={val} onChange={(e) => set(e.currentTarget.value)} />
              })}
            </SimpleGrid>
          )}

          {/* 什么时候跑 */}
          <div>
            <Text className="schedule-section-label" mb={10}>03 / 触发时间</Text>
            <SegmentedControl fullWidth value={repeat}
              onChange={(v) => { setRepeat(v as typeof repeat); setAdvancedCron(''); if (v === 'now') setFormEnabled(true) }}
              data={[{ label: '立即执行', value: 'now' }, { label: '指定时间', value: 'once' }, { label: '每天', value: 'daily' },
                     { label: '每周', value: 'weekly' }, { label: '每月', value: 'monthly' },
                     { label: '固定间隔', value: 'interval' }]} />
            <SimpleGrid cols={2} mt="sm">
              {repeat === 'now' && <Alert color="green" variant="light" style={{ gridColumn: '1 / -1' }}>保存后尽快领取并执行一次；多台设备按队列额度并行，设备忙时排队。不会重复触发。</Alert>}
              {repeat === 'once' && (
                <TextInput type="datetime-local" step={1} label="执行日期和时间" required value={onceAt} onChange={e => setOnceAt(e.currentTarget.value)} description={`按本机时区 ${Intl.DateTimeFormat().resolvedOptions().timeZone} 输入，仅执行一次`} style={{ gridColumn: '1 / -1' }} />
              )}
              {(repeat === 'daily' || repeat === 'weekly' || repeat === 'monthly') && (
                <TextInput type="time" label="时间" value={clock} onChange={(e) => setClock(e.currentTarget.value)} />
              )}
              {repeat === 'weekly' && (
                <div>
                  <Text size="xs" c="dimmed" mb={4}>星期几</Text>
                  <Group gap={4}>
                    {WEEKDAYS.map((d) => {
                      const on = weekdays.includes(d.v)
                      return (
                        <UnstyledButton key={d.v} onClick={() => setWeekdays((prev) => on ? prev.filter((x) => x !== d.v) : [...prev, d.v])}
                          style={{
                            width: 32, height: 32, borderRadius: 6, display: 'grid', placeItems: 'center',
                            border: '1px solid var(--mantine-color-dark-4)',
                            background: on ? 'var(--mantine-color-green-9)' : 'transparent',
                            color: on ? '#fff' : 'var(--mantine-color-dimmed)',
                          }}>{d.label}</UnstyledButton>
                      )
                    })}
                  </Group>
                </div>
              )}
              {repeat === 'monthly' && (
                <Select label="每月几号" data={Array.from({ length: 31 }, (_, i) => ({ value: String(i + 1), label: `${i + 1} 号` }))}
                  value={monthDay} onChange={(v) => setMonthDay(v || '1')} />
              )}
              {repeat === 'interval' && (
                <>
                  <NumberInput label="每隔" min={1} value={intervalValue} onChange={setIntervalValue} />
                  <Select label="单位" data={[{ value: 'min', label: '分钟' }, { value: 'hour', label: '小时' }]}
                    value={intervalUnit} onChange={(v) => setIntervalUnit((v as 'min' | 'hour') || 'min')} />
                </>
              )}
            </SimpleGrid>
            {(advancedCron || ['daily', 'weekly', 'monthly'].includes(repeat)) && <Select mt="sm" searchable label="调度时区" value={timeZone} onChange={value => setTimeZone(value || 'Asia/Shanghai')} data={[...new Set(['Asia/Shanghai', 'UTC', 'Asia/Hong_Kong', 'Asia/Tokyo', 'America/New_York', 'Europe/London', timeZone])]} />}
            {repeat === 'monthly' && <Text size="xs" c="dimmed" mt={6}>选择 29～31 日时，不包含该日期的月份不会触发。</Text>}
          </div>

          {/* 在哪台设备 */}
          <div><Text className="schedule-section-label" mb={10}>04 / 执行设备</Text>
          {(isWorkflow || needsDevice) ? <MultiSelect label="执行设备（可多选）" required searchable clearable maxValues={100} data={deviceOptions} value={deviceIds} onChange={ids => { setDeviceIds(ids); setDeviceId(ids[0] || '') }} placeholder="可选择多台设备，最多 100 台" renderOption={renderDeviceOption} />
            : <Text size="sm" c="dimmed">此工具使用已登记的服务目标，无需另外选择手机。</Text>}
          <Text size="xs" c="dimmed" mt={6}>{isWorkflow || needsDevice ? `已选择 ${deviceIds.length} 台设备；不同设备按队列额度并行，每台结果独立记录。` : '目标和权限由服务端校验。'}</Text></div>

          {(isWorkflow || needsDevice) && <Text size="xs" c="dimmed">任务执行前会自动唤醒手机并尝试解锁屏幕，无需额外操作。</Text>}

          {/* 高级 */}
          <Accordion variant="contained" radius="md">
            <Accordion.Item value="adv">
              <Accordion.Control><Text size="sm">高级：手写 Cron / 直接用其它能力</Text></Accordion.Control>
              <Accordion.Panel>
                <Stack gap="sm">
                  <TextInput label="自定义 Cron（填了就忽略上面的时间设置）" placeholder="0 9 * * *"
                    description="五段：分 时 日 月 周。例：0 9 * * * = 每天 9 点；*/30 * * * * = 每 30 分钟"
                    value={advancedCron} onChange={(e) => setAdvancedCron(e.currentTarget.value)} />
                  <Divider label="其它能力" labelPosition="left" />
                  <Select searchable clearable disabled={!!editing || mode !== 'script'} label="直接选能力（面向开发者）"
                    data={capabilities.filter(c => !['automation.dispatch', 'script.dispatch'].includes(c.name)).map((c) => ({ value: c.name, label: c.name }))}
                    value={advancedCapability} onChange={(v) => {
                      setAdvancedCapability(v || ''); setAdvancedParams({}); setBaseInput({}); setUseAdvancedCapability(!!v)
                    }} />
                  {useAdvancedCapability && advancedCap && (
                    <SimpleGrid cols={2}>
                      {advancedFields.map(([key, field]) => (
                        <TextInput key={key} label={key} description={field.description}
                          value={advancedParams[key] || ''}
                          onChange={(e) => setAdvancedParams((p) => ({ ...p, [key]: e.currentTarget.value }))} />
                      ))}
                    </SimpleGrid>
                  )}
                </Stack>
              </Accordion.Panel>
            </Accordion.Item>
          </Accordion>

          {(mode === 'ai' || mode === 'template' || isWorkflow || needsDevice) && <OutputSettings value={destination} disabled={busy} onChange={value => { setDestination(value); if (!editing) creationKey.current = 'schedule-' + crypto.randomUUID() }} />}
          <Paper p="md" radius="md" className="schedule-summary"><Text size="xs" fw={600} c="green.3" mb={6}>计划摘要</Text><Text size="sm" style={{ whiteSpace: 'pre-wrap', lineHeight: 1.8 }}>
            {(() => {
              const when = advancedCron.trim()
                ? 'Cron：' + advancedCron.trim()
                : repeat === 'now'
                  ? '保存后尽快执行一次'
                : repeat === 'once'
                  ? `${onceAt.replace('T', ' ')}（本机时区，单次）`
                  : repeat === 'interval'
                    ? `每 ${intervalValue} ${intervalUnit === 'hour' ? '小时' : '分钟'}`
                    : `${repeat === 'daily' ? '每天' : repeat === 'weekly' ? '每周' + weekdays.map(day => '日一二三四五六'[day]).join('、') : '每月' + monthDay + '日'} ${clock}（${timeZone}）`
              const what = mode === 'ai'
                ? `模型执行「${(prompt || '（未填写）').slice(0, 24)}」`
                : useAdvancedCapability ? (advancedCapability || '（未选能力）') : `${kind.label}`
              return `${formEnabled ? '启用后按' : '保存为停用计划：'} ${when} 触发；执行：${what}；${isWorkflow || needsDevice ? `设备：${deviceIds.map(deviceLabel).join('、') || '（未选）'}` : '使用已登记的服务目标'}`
            })()}
          </Text></Paper>
          {!!editing && <Text size="xs" c="dimmed">任务类型保持不变。修改内容、设备和时间不影响已有执行记录；如需更换任务类型，请新建计划。</Text>}
          {(calendar?.weekdays?.length || calendar?.excludedDates?.length) ? <Text size="xs" c="dimmed">此任务已有工作日历限制，保存时保留原配置；改为单次或间隔时不使用工作日历。</Text> : null}
          <Switch label="启用计划" disabled={repeat === 'now' && !advancedCron.trim()} description={repeat === 'now' && !advancedCron.trim() ? '立即执行会启用一次任务，领取后不再重复触发' : '停用只影响后续触发，不停止已经开始的执行'} checked={formEnabled} onChange={event => setFormEnabled(event.currentTarget.checked)} />

          <Group justify="flex-end" className="schedule-form-footer">
            <Button variant="default" disabled={busy} onClick={() => setCreateOpen(false)}>取消</Button>
            <Button onClick={submit} loading={busy}>{formEnabled && repeat === 'now' && !advancedCron.trim() ? editing ? '保存并立即执行' : '创建并立即执行' : editing ? '保存修改' : formEnabled ? '创建并启用' : '保存计划'}</Button>
          </Group>
        </Stack>
      </Modal>

      {/* ---------------- 详情 ---------------- */}
      <Drawer opened={!!detailId} onClose={() => setDetailId('')} position="right" size="lg" classNames={{ content: 'schedule-detail', header: 'schedule-modal-header' }}
        title={<Group gap="xs"><Text fw={600}>{items.find((i) => i.id === detailId)?.name || '定时任务'}</Text>
          {(() => { const cur = items.find((i) => i.id === detailId); return cur ? (
            <Badge size="sm" variant="light" color={cur.enabled ? 'green' : 'gray'}>{cur.enabled ? '启用中' : '已停用'}</Badge>) : null })()}
        </Group>}>
        {(() => {
          const cur = items.find((i) => i.id === detailId)
          if (!cur) return null
          return (
            <Stack gap="md">
              <SimpleGrid cols={2} spacing="xs">
                <div><Text size="xs" c="dimmed">触发规则</Text><Text size="sm">{scheduleRule(cur)}</Text></div>
                <div><Text size="xs" c="dimmed">下次触发</Text><Text size="sm">{cur.enabled ? fmtTime(cur.nextAt) : '—'}</Text></div>
                <div><Text size="xs" c="dimmed">执行</Text><Text size="sm">{definition?.request?.capability || '—'}</Text></div>
                <div><Text size="xs" c="dimmed">设备</Text><Text size="sm">{cur.deviceIds?.map(deviceLabel).join('、') || (definition?.request?.target?.kind === 'device' ? deviceLabel(definition.request.target.id) : String(definition?.request?.input?.device || '无需设备或无权读取'))}</Text></div>
              </SimpleGrid>

              {!!definition?.request?.input && (
                <div>
                  <Text size="xs" c="dimmed" mb={4}>参数</Text>
                  <Code block style={{ whiteSpace: 'pre-wrap', wordBreak: 'break-all', maxHeight: 160, overflow: 'auto' }}>
                    {JSON.stringify(definition.request.input, null, 2)}
                  </Code>
                </div>
              )}

              <Divider label={`触发记录（${occurrences.length}）`} labelPosition="left" />
              {!occurrences.length && <Text size="xs" c="dimmed">还没有触发过。</Text>}
              {!!occurrences.length && (
                <Timeline active={occurrences.length} bulletSize={14} lineWidth={2}>
                  {occurrences.map((entry) => {
                    const meta = entry.batchId && entry.state === 'succeeded' ? { label: '已派发', color: 'blue' } : STATE_LABEL[entry.state] || { label: entry.state, color: 'gray' }
                    return (
                      <Timeline.Item key={entry.id} color={meta.color}
                        title={<Group gap="xs"><Text size="sm">{fmtTime(entry.dueAt)}</Text>
                          <Badge size="xs" color={meta.color} variant="light">{meta.label}</Badge></Group>}>
                        <Text size="xs" c="dimmed">
                          {entry.operationId ? '操作 ' + entry.operationId : '未生成操作记录'}
                          {entry.batchId ? ' · 批次 ' + entry.batchId : ''}
                        </Text>
                      </Timeline.Item>
                    )
                  })}
                </Timeline>
              )}

              <Divider />
              <Group justify="flex-end">
                {cur.canManage && canCreate && <Button variant="light" disabled={busy} onClick={() => editTask(cur)}>编辑任务</Button>}
                {cur.enabled && cur.canManage && !confirmStop && (
                  <Button color="red" variant="light" onClick={() => setConfirmStop(true)}>停用这个任务</Button>
                )}
                {confirmStop && (
                  <>
                    <Text size="xs" c="dimmed">停用后不再触发；已开始的执行继续使用原配置。</Text>
                    <Button variant="default" onClick={() => setConfirmStop(false)}>取消</Button>
                    <Button color="red" loading={busy} onClick={() => stop(cur)}>确认停用</Button>
                  </>
                )}
                {!cur.enabled && cur.canManage && (
                  <Button size="compact-sm" loading={busy} onClick={() => enable(cur)}>重新启用</Button>
                )}
                {cur.canManage && !confirmDelete && (
                  <Button size="compact-sm" variant="subtle" color="red" onClick={() => setConfirmDelete(true)}>删除</Button>
                )}
                {confirmDelete && (
                  <>
                    <Text size="xs" c="dimmed">删除后触发记录也会一起清掉，不可恢复。</Text>
                    <Button size="compact-sm" variant="default" onClick={() => setConfirmDelete(false)}>取消</Button>
                    <Button size="compact-sm" color="red" loading={busy} onClick={() => remove(cur)}>确认删除</Button>
                  </>
                )}
              </Group>
            </Stack>
          )
        })()}
      </Drawer>
    </Card>
  )
}
