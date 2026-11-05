import { useEffect, useMemo, useState } from 'react'
import {
  Accordion, Alert, Badge, Button, Card, Code, Divider, Drawer, Group, Indicator,
  Modal, NumberInput, Paper, ScrollArea, SegmentedControl, Select, SimpleGrid,
  Skeleton, Stack, Table, Text, Textarea, TextInput, Timeline, Tooltip, UnstyledButton,
} from '@mantine/core'
import { usePerm, useStore } from '../../app/store'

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
}

type Occurrence = { id: string; dueAt: number; state: string; operationId?: string; batchId?: string }

type SchemaField = { type?: string; enum?: unknown[]; description?: string }
type Capability = {
  name: string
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
  // 在线状态/电量来自 WS 推送（store.devices）；/api/devices 只有设备档案，没有 online
  const storeDevices = useStore((s) => s.devices)
  const [models, setModels] = useState<ModelItem[]>([])
  const [loading, setLoading] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')

  const [createOpen, setCreateOpen] = useState(false)
  const [detailId, setDetailId] = useState('')
  const [occurrences, setOccurrences] = useState<Occurrence[]>([])
  const [definition, setDefinition] = useState<{ request?: { capability?: string; target?: { id?: string }; input?: unknown } } | null>(null)
  const [confirmStop, setConfirmStop] = useState(false)
  const [confirmDelete, setConfirmDelete] = useState(false)

  // ---- 表单
  const [name, setName] = useState('')
  const [deviceId, setDeviceId] = useState('')
  const [mode, setMode] = useState<'ai' | 'script'>('ai')
  const [prompt, setPrompt] = useState('')
  const [modelId, setModelId] = useState('')
  const [maxSteps, setMaxSteps] = useState<number | string>(40)
  const [kindId, setKindId] = useState('open-app')
  const [values, setValues] = useState<Record<string, string>>({})
  // 时间
  const [repeat, setRepeat] = useState<'once' | 'daily' | 'weekly' | 'monthly' | 'interval'>('daily')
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

  // 【设备列表必须来自 WS 推送，不是 /api/devices】
  //
  // /api/devices 回的是"设备档案"（id/name/model，库里存的那份），**没有 online 字段**；
  // 在线状态、电量、前台应用都是连接态信息，由服务端通过 WS 的 devices 消息推过来。
  // 之前这里拉 /api/devices 当候选，于是下拉里永远没有"在线设备"，只能用档案名去猜 —— 
  // 真机上表现为"在线设备怎么没有呢"。
  useEffect(() => {
    if (!allowed) return
    const arr = (storeDevices || []) as Device[]
    if (!arr.length) return
    setDevices(arr)
    // 默认选中第一台在线的；没有在线就选第一台
    if (!deviceId || !arr.some((d) => d.id === deviceId)) {
      const online = arr.find((d) => d.online) || arr[0]
      if (online) setDeviceId(online.id)
    }
  }, [allowed, storeDevices])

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
    fetch('/api/flows').then((r) => (r.ok ? r.json() : []))
      .then((v: Flow[]) => setFlows(Array.isArray(v) ? v : [])).catch(() => {})
  }, [allowed, canCreate])

  useEffect(() => {
    if (!detailId) { setOccurrences([]); setDefinition(null); setConfirmStop(false); return }
    const q = (extra: string) => fetch('/api/schedules?id=' + encodeURIComponent(detailId) + extra)
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error(String(r.status)))))
    q('&occurrences=1').then(setOccurrences).catch(() => setOccurrences([]))
    q('&definition=1').then(setDefinition).catch(() => setDefinition(null))
  }, [detailId])

  // 时间 → cron / everySeconds
  const timing = (): { cron: string; everySeconds: number; nextAt: number; timeZone: string } => {
    if (advancedCron.trim()) return { cron: advancedCron.trim(), everySeconds: 0, nextAt: 0, timeZone: 'Asia/Shanghai' }
    // 立刻执行：不排期，直接把 nextAt 设成 5 秒后跑一次；跑完自动变"单次已领取"。
    // 留 5 秒是给"保存 → 列表刷新"的时间，不是等调度轮询（worker 每 5 秒扫一次）。
    if (repeat === 'once') return { cron: '', everySeconds: 0, nextAt: Date.now() + 5000, timeZone: '' }
    if (repeat === 'interval') {
      const n = Number(intervalValue) || 60
      return { cron: '', everySeconds: Math.max(60, intervalUnit === 'hour' ? n * 3600 : n * 60), nextAt: 0, timeZone: '' }
    }
    const [hh, mm] = (clock || '08:00').split(':').map((x) => parseInt(x, 10) || 0)
    if (repeat === 'daily') return { cron: `${mm} ${hh} * * *`, everySeconds: 0, nextAt: 0, timeZone: 'Asia/Shanghai' }
    if (repeat === 'weekly') {
      const days = (weekdays.length ? weekdays : [1]).join(',')
      return { cron: `${mm} ${hh} * * ${days}`, everySeconds: 0, nextAt: 0, timeZone: 'Asia/Shanghai' }
    }
    return { cron: `${mm} ${hh} ${monthDay} * *`, everySeconds: 0, nextAt: 0, timeZone: 'Asia/Shanghai' }
  }

  const submit = async () => {
    if (!name.trim()) { setError('给任务起个名字'); return }
    // AI 模式：能力固定是 ai.task，参数就是那段话 + 模型
    const aiCap = capabilities.find((c) => c.name === 'ai.task')
    if (mode === 'ai' && !aiCap) { setError('服务端还没有 ai.task 能力，请先升级服务端'); return }
    if (mode === 'ai' && !prompt.trim()) { setError('先用一句话说清楚要做什么'); return }
    const targetCap = mode === 'ai' ? aiCap : useAdvancedCapability ? advancedCap : capability
    if (!targetCap) { setError('这个操作暂时不可用，请换一个'); return }
    if (targetCap.dynamicTarget && !deviceId) { setError('先选一台设备'); return }
    setBusy(true); setError('')
    try {
      let input: Record<string, unknown>
      if (mode === 'ai') {
        // ai.task 是 function 目标（避免和设备指令抢目标锁），所以设备要放进 input，
        // 不能只放在 target.id 里 —— 否则后端校验会说"能力输入无效: device 必填"。
        input = { prompt: prompt.trim(), device: deviceId }
        if (modelId) input.model = modelId
        const steps = Number(maxSteps)
        if (Number.isFinite(steps) && steps > 0) input.maxSteps = Math.min(120, Math.floor(steps))
      } else if (useAdvancedCapability) {
        input = {}
        for (const [key, raw] of Object.entries(advancedParams)) {
          if (raw === '') continue
          const f = advancedCap?.inputSchema.properties?.[key]
          if (f?.type === 'integer' || f?.type === 'number') input[key] = Number(raw)
          else if (f?.type === 'boolean') input[key] = raw === 'true'
          else if (f?.type === 'object' || f?.type === 'array') input[key] = JSON.parse(raw)
          else input[key] = raw
        }
      } else {
        input = kind.build(values, { deviceId })
      }
      const t = timing()
      const response = await fetch('/api/schedules', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'Idempotency-Key': 'schedule-' + crypto.randomUUID() },
        body: JSON.stringify({
          name: name.trim(),
          enabled: true,
          nextAt: t.nextAt,
          everySeconds: t.everySeconds,
          cron: t.cron,
          timeZone: t.timeZone,
          calendar: { excludedDates: [] },
          request: {
            capability: targetCap.name,
            target: { kind: targetCap.targetKind, id: targetCap.dynamicTarget ? deviceId : targetCap.targetId },
            input,
          },
        }),
      })
      if (!response.ok) throw new Error(await response.text())
      setCreateOpen(false)
      setName(''); setValues({}); setAdvancedCron(''); setUseAdvancedCapability(false)
      setNotice('已创建：' + name.trim())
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
      setDetailId('')
      load()
    } catch (e) { setError(String((e as Error).message || e)) } finally { setBusy(false) }
  }

  if (!allowed) return null
  const enabledCount = items.filter((i) => i.enabled).length
  const nextRun = items.filter((i) => i.enabled && i.nextAt).sort((a, b) => a.nextAt - b.nextAt)[0]

  return (
    <Card withBorder radius="md" p="lg" bg="dark.7">
      <Group justify="space-between" align="flex-start" mb="xs">
        <div>
          <Group gap="xs">
            <Text fw={600} size="lg">定时任务</Text>
            <Badge variant="light" color={enabledCount ? 'green' : 'gray'}>{enabledCount} / {items.length} 启用</Badge>
            {nextRun && <Tooltip label={fmtTime(nextRun.nextAt)}><Badge variant="dot" color="blue">下次 {relative(nextRun.nextAt)}</Badge></Tooltip>}
          </Group>
          <Text size="xs" c="dimmed" mt={4}>到点自动执行一条操作。连续 5 次失败自动停用。</Text>
        </div>
        <Group gap="xs">
          <Button variant="default" size="xs" onClick={load} loading={loading}>刷新</Button>
          {canCreate && <Button size="xs" onClick={() => { setError(''); setCreateOpen(true) }}>+ 新建任务</Button>}
        </Group>
      </Group>

      {error && <Alert color="red" variant="light" mb="sm" withCloseButton onClose={() => setError('')}>{error}</Alert>}
      {notice && <Alert color="green" variant="light" mb="sm" withCloseButton onClose={() => setNotice('')}>{notice}</Alert>}

      {loading && !items.length && <Stack gap="xs">{[0, 1, 2].map((i) => <Skeleton key={i} height={44} radius="sm" />)}</Stack>}

      {!loading && !items.length && (
        <Paper withBorder radius="md" p="xl" bg="dark.6">
          <Stack align="center" gap={6}>
            <Text size="xl">🕒</Text>
            <Text fw={500}>还没有定时任务</Text>
            <Text size="xs" c="dimmed" ta="center" maw={460}>
              到点自动做一件事：打开 App、点屏幕上的字、输入文字、跑一个流程……
              建好之后你就不用管了。
            </Text>
            {canCreate && <Button mt="xs" onClick={() => setCreateOpen(true)}>创建第一个任务</Button>}
          </Stack>
        </Paper>
      )}

      {!!items.length && (
        <ScrollArea.Autosize mah={420}>
          <Table highlightOnHover verticalSpacing="xs" horizontalSpacing="sm">
            <Table.Thead>
              <Table.Tr>
                <Table.Th w={90}>状态</Table.Th><Table.Th>名称</Table.Th>
                <Table.Th w={120}>频率</Table.Th><Table.Th w={170}>下次触发</Table.Th><Table.Th w={120} />
              </Table.Tr>
            </Table.Thead>
            <Table.Tbody>
              {items.map((item) => (
                <Table.Tr key={item.id} style={{ cursor: 'pointer' }} onClick={() => setDetailId(item.id)}>
                  <Table.Td>
                    <Badge size="sm" variant="light" color={item.enabled ? 'green' : 'gray'}
                      leftSection={<Indicator size={6} color={item.enabled ? 'green' : 'gray'} processing={item.enabled} />}>
                      {item.enabled ? '启用中' : '已停用'}
                    </Badge>
                  </Table.Td>
                  <Table.Td><Text size="sm" fw={500}>{item.name}</Text></Table.Td>
                  <Table.Td><Text size="xs" c="dimmed">{humanInterval(item.everySeconds)}</Text></Table.Td>
                  <Table.Td>
                    <Text size="xs">{item.enabled ? fmtTime(item.nextAt) : '—'}</Text>
                    {item.enabled && <Text size="xs" c="dimmed">{relative(item.nextAt)}</Text>}
                  </Table.Td>
                  <Table.Td>
                    <Group gap={4} justify="flex-end" onClick={(e) => e.stopPropagation()}>
                      <Button size="compact-xs" variant="subtle" onClick={() => setDetailId(item.id)}>详情</Button>
                      {item.enabled && item.canManage && (
                        <Button size="compact-xs" variant="subtle" color="red" loading={busy} onClick={() => stop(item)}>停用</Button>
                      )}
                    </Group>
                  </Table.Td>
                </Table.Tr>
              ))}
            </Table.Tbody>
          </Table>
        </ScrollArea.Autosize>
      )}

      {/* ---------------- 新建 ---------------- */}
      <Modal opened={createOpen} onClose={() => setCreateOpen(false)} title="新建定时任务" size="xl" centered>
        <Stack gap="lg">
          <TextInput label="任务名称" placeholder="例如：每天早上打开抖音" required
            value={name} onChange={(e) => setName(e.currentTarget.value)} maxLength={128} />

          {/* 做什么 */}
          <div>
            <Group justify="space-between" mb={8}>
              <Text size="sm" fw={500}>要做什么</Text>
              <SegmentedControl size="xs" value={mode}
                onChange={(v) => { setMode(v as 'ai' | 'script'); setUseAdvancedCapability(false) }}
                data={[{ label: '🤖 交给模型（推荐）', value: 'ai' }, { label: '⚙️ 固定动作', value: 'script' }]} />
            </Group>

            {mode === 'ai' ? (
              <Stack gap="sm">
                <Textarea label="用一句话说清楚" required minRows={3}
                  placeholder="例如：打开抖音，搜索番茄炒蛋，点开第一条视频"
                  description="模型会自己看屏幕、决定点哪里；App 改版也不用重配"
                  value={prompt} onChange={(e) => setPrompt(e.currentTarget.value)} />
                <SimpleGrid cols={2}>
                  <Select label="用哪个模型" clearable
                    data={models.map((m) => ({ value: m.id, label: m.name + (m.isDefault ? '（默认）' : '') }))}
                    value={modelId} onChange={(v) => setModelId(v || '')}
                    placeholder="留空 = 账号默认模型" />
                  <NumberInput label="最多执行几步" min={1} max={120} value={maxSteps} onChange={setMaxSteps}
                    description="步数越多越慢越贵；一般 20~40 够用" />
                </SimpleGrid>
              </Stack>
            ) : (
              <SimpleGrid cols={3} spacing="xs">
                {TASK_KINDS.map((k) => (
                  <UnstyledButton key={k.id} onClick={() => { setKindId(k.id); setValues({}) }}
                    style={{
                      padding: '10px 12px', borderRadius: 8, textAlign: 'left',
                      border: '1px solid var(--mantine-color-dark-4)',
                      background: kindId === k.id ? 'var(--mantine-color-dark-5)' : 'transparent',
                    }}>
                    <Group gap={6} wrap="nowrap"><Text size="sm">{k.icon}</Text><Text size="sm" fw={500}>{k.label}</Text></Group>
                    <Text size="xs" c="dimmed" mt={2}>{k.hint}</Text>
                  </UnstyledButton>
                ))}
              </SimpleGrid>
            )}
          </div>

          {/* 固定动作的参数 */}
          {mode === 'script' && !!kind.fields.length && (
            <SimpleGrid cols={2}>
              {kind.fields.map((f) => {
                const val = values[f.key] ?? (f.default || '')
                const set = (v: string) => setValues((prev) => ({ ...prev, [f.key]: v }))
                if (f.type === 'select') {
                  const data = f.key === 'flowName'
                    ? flows.map((x) => ({ value: x.名称, label: x.名称 }))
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
            <Text size="sm" fw={500} mb={8}>什么时候跑</Text>
            <SegmentedControl fullWidth value={repeat}
              onChange={(v) => { setRepeat(v as typeof repeat); setAdvancedCron('') }}
              data={[{ label: '立刻执行', value: 'once' }, { label: '每天', value: 'daily' },
                     { label: '每周', value: 'weekly' }, { label: '每月', value: 'monthly' },
                     { label: '固定间隔', value: 'interval' }]} />
            <SimpleGrid cols={2} mt="sm">
              {repeat === 'once' && (
                <Text size="sm" c="dimmed" style={{ gridColumn: '1 / -1' }}>
                  保存后约 5 秒内执行一次，跑完不会重复（任务会显示为"已停用"）。
                  适合先验证一遍再改成每天/每周。
                </Text>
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
          </div>

          {/* 在哪台设备 */}
          <Select label="在哪台设备上跑" required searchable
            data={(devices || []).map((d) => ({ value: d.id, label: `${d.name || d.id}${d.online ? '' : '（离线）'}` }))}
            value={deviceId} onChange={(v) => setDeviceId(v || '')} placeholder="选择设备" />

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
                  <Select searchable clearable label="直接选能力（面向开发者）"
                    data={capabilities.map((c) => ({ value: c.name, label: c.name }))}
                    value={advancedCapability} onChange={(v) => {
                      setAdvancedCapability(v || ''); setAdvancedParams({}); setUseAdvancedCapability(!!v)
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

          <Code block style={{ whiteSpace: 'pre-wrap' }}>
            {(() => {
              const t = timing()
              const when = advancedCron.trim()
                ? 'Cron：' + advancedCron.trim()
                : repeat === 'once'
                  ? '立刻（约 5 秒后跑一次）'
                  : repeat === 'interval'
                    ? `每 ${intervalValue} ${intervalUnit === 'hour' ? '小时' : '分钟'}`
                    : `${repeat === 'daily' ? '每天' : repeat === 'weekly' ? '每周' : '每月'} ${clock}`
              const what = mode === 'ai'
                ? `模型执行「${(prompt || '（未填写）').slice(0, 24)}」`
                : useAdvancedCapability ? (advancedCapability || '（未选能力）') : `${kind.label}`
              return `下次由 ${when} 触发；执行：${what}；设备：${deviceId || '（未选）'}`
            })()}
          </Code>

          <Group justify="flex-end">
            <Button variant="default" onClick={() => setCreateOpen(false)}>取消</Button>
            <Button onClick={submit} loading={busy}>创建并启用</Button>
          </Group>
        </Stack>
      </Modal>

      {/* ---------------- 详情 ---------------- */}
      <Drawer opened={!!detailId} onClose={() => setDetailId('')} position="right" size="md"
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
                <div><Text size="xs" c="dimmed">频率</Text><Text size="sm">{humanInterval(cur.everySeconds)}</Text></div>
                <div><Text size="xs" c="dimmed">下次触发</Text><Text size="sm">{cur.enabled ? fmtTime(cur.nextAt) : '—'}</Text></div>
                <div><Text size="xs" c="dimmed">执行</Text><Text size="sm">{definition?.request?.capability || '—'}</Text></div>
                <div><Text size="xs" c="dimmed">设备</Text><Text size="sm">{definition?.request?.target?.id || '—'}</Text></div>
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
                    const meta = STATE_LABEL[entry.state] || { label: entry.state, color: 'gray' }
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
                {cur.enabled && cur.canManage && !confirmStop && (
                  <Button color="red" variant="light" onClick={() => setConfirmStop(true)}>停用这个任务</Button>
                )}
                {confirmStop && (
                  <>
                    <Text size="xs" c="dimmed">停用后不再触发，已排队的调用会取消。</Text>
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
