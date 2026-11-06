import { useEffect, useState } from 'react'
import {
  ActionIcon, Alert, Badge, Button, Card, Collapse, Divider, Group, Loader,
  Progress, ScrollArea, SimpleGrid, Skeleton, Stack, Table, Text, Timeline, Tooltip,
} from '@mantine/core'
import { useStore, usePerm } from '../../app/store'
import { DeviceSafety } from './DeviceSafety'
import { RunEvidence } from './RunEvidence'
import { Schedules } from '../schedules/Schedules'
import './tasks.css'

// 任务页 —— 每次派发的进度与结果。
//
// 这一页只回答四个问题：哪份在跑、跑到第几步、哪份失败了、为什么失败。
// 之前用原生 div/span 拼，字号、间距、状态色全靠手写 class，和旁边用 Mantine 的
// 页面完全不是一个观感。这次统一到 Mantine：卡片分组、状态徽章、进度条、时间线。

type ItemState = 'waiting' | 'working' | 'suspended' | 'done' | 'completed' | 'failed' | 'canceled' | 'canceling' | 'interrupted'
type Item = {
  outcome?: { stopReason: string; success?: boolean; successBy: string; output?: unknown }
  id: string
  deviceId: string
  title: string
  flow: string
  state: ItemState
  step: number
  steps: number
  error?: string
  queuedAt: number
  startedAt?: number
  endedAt?: number
}
type Batch = { id: string; flow: string; createdAt: number; jobs: Item[]; live?: boolean }
type SavedRun = Omit<Item, 'state' | 'queuedAt'> & {
  batchId: string; createdAt: number
  state: 'queued' | 'running' | 'waiting' | 'succeeded' | 'completed' | 'failed' | 'canceled' | 'canceling' | 'interrupted'
}
type RunEvent = { runId: string; sequence: number; state: SavedRun['state']; step: number; at: number }
type EventPage = { items: RunEvent[]; nextSequence: number; throughSequence: number; hasMore: boolean }

const EVENT_LABEL: Record<SavedRun['state'], string> = {
  queued: '已入队', running: '执行进度', succeeded: '已完成', failed: '执行失败',
  waiting: '等待人工确认或回调，进度已保存',
  completed: '执行结束，结果待验证',
  canceled: '已取消', canceling: '请求取消', interrupted: '执行中断，需核对',
}

// 只把专门核对过的内核运行身份展示为升级已核对，不提升普通业务流程的成功状态。
const verifiedUpgrade = (item: Item) => item.state === 'completed' && item.outcome?.success === true
  && item.outcome.stopReason === 'kernel_runtime_verified' && item.outcome.successBy === 'new_session_runtime_sha256'

const LABEL: Record<ItemState, string> = {
  waiting: '排队中', working: '执行中', done: '完成', failed: '失败', canceled: '已取消',
  suspended: '等待确认或回调',
  canceling: '正在取消', interrupted: '已中断，需核对',
  completed: '待验证',
}

// 状态 → 颜色。一个地方定义，徽章/进度条/时间线都用它，避免同一种状态三种颜色。
const TONE: Record<ItemState, string> = {
  waiting: 'gray', working: 'blue', suspended: 'yellow', done: 'green',
  completed: 'teal', failed: 'red', canceled: 'gray', canceling: 'orange', interrupted: 'orange',
}

const STOP_REASON: Record<string, string> = {
  script_unavailable: '当前服务未启用脚本执行器',
  script_returned: '脚本执行结束，业务效果待验证', script_failed: '脚本执行失败',
  finished: '执行结束', canceled: '已停止', takeover: '需要人工接管',
  stuck: '连续无进展', max_steps: '达到步数上限', model_failed: '模型调用失败',
  perceive_failed: '设备观察失败', no_action: '模型未给出动作', crashed: '执行器异常',
  setup_failed: '初始化失败', loop: '重复循环',
  prepared: '已准备发布页面',
  flow_returned: '流程执行结束，业务效果待验证',
  dispatch_lease_expired: '执行者失联，已中断并隔离设备',
  queued_dispatch_expired: '排队超过有效期，未执行',
  waiting_dispatch_expired: '等待及恢复宽限期已过，任务已取消',
  execution_failed: '执行未正常结束',
  update_acknowledged: '设备返回更新回执，重连及实际版本待验证',
  kernel_runtime_verified: '新版内核已稳定重连，运行版本与 SHA256 已核对',
  update_unconfirmed: '尚未取得更新回执',
}

export function Tasks() {
  const devices = useStore((s) => s.devices)
  const [batches, setBatches] = useState<Batch[]>([])
  const [err, setErr] = useState('')
  const [expanded, setExpanded] = useState<string | null>(null)
  const [events, setEvents] = useState<RunEvent[]>([])
  const [eventError, setEventError] = useState('')
  const [loadingEvents, setLoadingEvents] = useState(false)
  const [eventAfter, setEventAfter] = useState(0)
  const [eventThrough, setEventThrough] = useState(0)
  const [moreEvents, setMoreEvents] = useState(false)
  const canControl = usePerm('device:control')
  const canFlow = usePerm('flow:run')
  const canTool = usePerm('tool:invoke')
  const canResults = usePerm('result:view')
  const showResults = useStore(s => s.setResultRunId)
  const [stopping, setStopping] = useState<Record<string, boolean>>({})
  const [loaded, setLoaded] = useState(false)
  // 列表分页：一次全渲染几十个批次，页面会长到看不见底（真机上截图都截不全）。
  // 先显示最近 8 个，想往回看再点"加载更多"。
  const [visible, setVisible] = useState(8)

  // 每次打开重新读取，避免把旧事件当作运行中的最新结果。
  const showEvents = async (id: string) => {
    if (expanded === id) { setExpanded(null); return }
    setEventAfter(0); setEventThrough(0); setMoreEvents(false)
    setExpanded(id)
  }

  useEffect(() => {
    if (!expanded) return
    const controller = new AbortController()
    if (eventAfter === 0) setEvents([])
    setEventError('')
    setLoadingEvents(true)
    fetch('/api/runs?id=' + encodeURIComponent(expanded) + '&events=1&page=1&limit=100&afterSequence=' + eventAfter + '&throughSequence=' + eventThrough, { signal: controller.signal })
      .then(async (response) => {
        if (!response.ok) throw new Error(await response.text())
        return response.json() as Promise<EventPage>
      })
      .then((page) => {
        if (controller.signal.aborted) return
        setEvents((previous) => (eventAfter === 0 ? page.items : [...previous, ...page.items]).slice(-5000))
        setEventThrough(page.throughSequence); setMoreEvents(page.hasMore)
      })
      .catch((error) => { if (!controller.signal.aborted) setEventError(String(error)) })
      .finally(() => { if (!controller.signal.aborted) setLoadingEvents(false) })
    return () => controller.abort()
  }, [expanded, eventAfter])

  const stopBatch = async (id: string) => {
    setStopping((state) => ({ ...state, [id]: true }))
    try {
      const response = await fetch('/api/dispatch/stop', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ batchId: id }),
      })
      if (!response.ok) throw new Error(await response.text())
      await load()
    } catch (error) {
      setErr(error instanceof Error ? error.message : String(error))
      setStopping((state) => ({ ...state, [id]: false }))
    }
  }

  const stopRun = async (id: string) => {
    setStopping((state) => ({ ...state, [id]: true }))
    try {
      const response = await fetch('/api/runs/cancel?runId=' + encodeURIComponent(id), { method: 'POST' })
      if (!response.ok) throw new Error(await response.text())
      await load()
    } catch (error) { setErr(error instanceof Error ? error.message : String(error)) }
    finally { setStopping((state) => ({ ...state, [id]: false })) }
  }

  const load = async () => {
    try {
      const responses = await Promise.all([fetch('/api/dispatch/status'), fetch('/api/runs')])
      for (const response of responses) if (!response.ok) throw new Error('HTTP ' + response.status)
      const [current, saved] = await Promise.all(responses.map((response) => response.json())) as [Batch[], SavedRun[]]
      const merged = new Map<string, Batch>((current || []).map((batch) => [batch.id, { ...batch, live: true }]))
      const states: Record<SavedRun['state'], ItemState> = {
        queued: 'waiting', running: 'working', succeeded: 'done', failed: 'failed',
        waiting: 'suspended',
        completed: 'completed',
        canceled: 'canceled', canceling: 'canceling', interrupted: 'interrupted',
      }
      // 数据库是跨实例状态的来源；本地批次只补充进程内错误和计时信息。
      for (const run of saved || []) {
        let batch = merged.get(run.batchId)
        if (!batch) {
          batch = { id: run.batchId, flow: run.flow, createdAt: run.createdAt, jobs: [], live: false }
          merged.set(run.batchId, batch)
        }
        const index = batch.jobs.findIndex((item) => item.id === run.id)
        const local = index >= 0 ? batch.jobs[index] : undefined
        const item = { ...local, ...run, state: states[run.state], queuedAt: run.createdAt,
          error: local?.state === states[run.state] ? local.error : undefined }
        if (index >= 0) batch.jobs[index] = item
        else batch.jobs.push(item)
      }
      setBatches([...merged.values()].sort((a, b) => b.createdAt - a.createdAt))
      setErr('')
    } catch (error) { setErr(error instanceof Error ? error.message : String(error)) }
    finally { setLoaded(true) }
  }

  // 轮询而不是只靠 WS 推送：推送会在页面没打开时错过，进来看到的就是空的。
  useEffect(() => {
    load()
    const t = setInterval(load, 3000)
    return () => clearInterval(t)
  }, [])

  const nameOf = (id: string) => devices.find((d) => d.id === id)?.name || id
  const fmt = (ms?: number) => (ms ? new Date(ms).toLocaleTimeString('zh-CN', { hour12: false }) : '')
  const fmtDay = (ms?: number) => (ms ? new Date(ms).toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }) : '')
  const dur = (it: Item) =>
    it.startedAt && it.endedAt ? `${Math.round((it.endedAt - it.startedAt) / 1000)}s` : ''

  return (
    <Stack gap="sm" p="sm" className="tasks-page">
      <Card withBorder radius="md" p="sm" bg="dark.7">
        <Group justify="space-between" align="flex-start">
          <div>
            <Group gap="xs">
              <Text fw={600} size="lg">任务</Text>
              <Badge variant="light" color="blue">{batches.length} 批</Badge>
            </Group>
            <Text size="xs" c="dimmed" mt={4}>
              同一台设备上的任务排队依次执行，不同设备并行。历史区最多展示最近 100 条。
            </Text>
          </div>
          <Button size="xs" variant="default" onClick={load}>刷新</Button>
        </Group>
        {err && <Alert color="red" variant="light" mt="md" withCloseButton onClose={() => setErr('')}>{err}</Alert>}
      </Card>

      <DeviceSafety />
      <Schedules />

      {!loaded && (
        <Stack gap="xs">{[0, 1].map((i) => <Skeleton key={i} height={90} radius="md" />)}</Stack>
      )}

      {loaded && !batches.length && !err && (
        <Card withBorder radius="md" p="xl" bg="dark.7">
          <Stack align="center" gap={6}>
            <Text size="xl">📤</Text>
            <Text fw={500}>还没有派发过任务</Text>
            <Text size="xs" c="dimmed" ta="center" maw={420}>
              去「素材库」选素材 → 派发到设备。也可以在上面建一个定时任务，到点自动跑。
            </Text>
          </Stack>
        </Card>
      )}

      {batches.slice(0, visible).map((b) => {
        const done = b.jobs.filter((t) => t.state === 'done' || verifiedUpgrade(t)).length
        const failed = b.jobs.filter((t) => t.state === 'failed').length
        const canceled = b.jobs.filter((t) => t.state === 'canceled').length
        const interrupted = b.jobs.filter((t) => t.state === 'interrupted').length
        const completed = b.jobs.filter((t) => t.state === 'completed' && !verifiedUpgrade(t)).length
        const active = b.jobs.length - done - failed - canceled - interrupted - completed
        return (
          <Card key={b.id} withBorder radius="md" p="md" bg="dark.7">
            <Group justify="space-between" align="flex-start" mb="xs">
              <div>
                <Group gap="xs">
                  <Text fw={600}>{b.flow}</Text>
                  {b.live
                    ? <Badge size="sm" variant="dot" color="blue">实时</Badge>
                    : <Badge size="sm" variant="light" color="gray">持久记录</Badge>}
                </Group>
                <Text size="xs" c="dimmed" mt={2}>{fmtDay(b.createdAt)} · 共 {b.jobs.length} 份</Text>
              </div>
              <Group gap={6}>
                {done > 0 && <Badge color="green" variant="light">完成 {done}</Badge>}
                {failed > 0 && <Badge color="red" variant="light">失败 {failed}</Badge>}
                {interrupted > 0 && <Badge color="orange" variant="light">已中断 {interrupted}</Badge>}
                {completed > 0 && <Badge color="teal" variant="light">待验证 {completed}</Badge>}
                {canceled > 0 && <Badge color="gray" variant="light">已取消 {canceled}</Badge>}
                {active > 0 && <Badge color="blue" variant="light">{b.live ? '进行中' : '待核对'} {active}</Badge>}
                {canControl && b.live && active > 0 && (
                  <Button size="compact-xs" color="red" variant="light" loading={stopping[b.id]} onClick={() => stopBatch(b.id)}>
                    停止批次
                  </Button>
                )}
              </Group>
            </Group>

            {!b.live && (
              <Text size="xs" c="dimmed" mb="xs">
                此批次来自持久记录，可能由其他实例执行；未开始任务和已保存的等待节点可被重新领取，在途动作不会自动重放。
              </Text>
            )}

            <Table verticalSpacing="xs" horizontalSpacing="sm" highlightOnHover>
              <Table.Thead>
                <Table.Tr>
                  <Table.Th w={130}>设备</Table.Th>
                  <Table.Th>任务</Table.Th>
                  <Table.Th w={110}>状态</Table.Th>
                  <Table.Th w={170}>进度</Table.Th>
                  <Table.Th w={150} />
                </Table.Tr>
              </Table.Thead>
              <Table.Tbody>
                {b.jobs.map((it) => {
                  const pct = it.steps > 0 ? Math.round((it.step / it.steps) * 100) : 0
                  const tone = TONE[it.state]
                  const canStop = canControl && (canFlow || canTool) && ['waiting', 'working', 'suspended'].includes(it.state)
                  return (
                    <>
                      <Table.Tr key={it.id}>
                        <Table.Td><Text size="sm">{nameOf(it.deviceId)}</Text></Table.Td>
                        <Table.Td>
                          <Text size="sm">{it.title}</Text>
                          {it.error && <Text size="xs" c="red.4" lineClamp={1} title={it.error}>{it.error}</Text>}
                          {it.outcome && <Text size="xs" c="dimmed">{STOP_REASON[it.outcome.stopReason] || it.outcome.stopReason}</Text>}
                          {it.outcome?.output !== undefined && <details><summary style={{ cursor: 'pointer', fontSize: 12 }}>查看脚本结果</summary><pre style={{ whiteSpace: 'pre-wrap', overflowWrap: 'anywhere', maxHeight: 180, overflow: 'auto', fontSize: 12 }}>{JSON.stringify(it.outcome.output, null, 2)}</pre></details>}
                        </Table.Td>
                        <Table.Td>
                          <Badge size="sm" variant="light" color={tone}>
                            {verifiedUpgrade(it) ? '内核已核对' : LABEL[it.state]}
                          </Badge>
                        </Table.Td>
                        <Table.Td>
                          {it.state === 'working' ? (
                            <Group gap={6} wrap="nowrap">
                              <Progress value={pct} size="sm" radius="xl" style={{ width: 90 }} color={tone} animated striped />
                              <Text size="xs" c="dimmed">{it.step}/{it.steps}</Text>
                            </Group>
                          ) : (it.state === 'done' || it.state === 'completed') ? (
                            <Text size="xs" c="dimmed">{it.step}/{it.steps} 步 · {dur(it)}</Text>
                          ) : b.live && it.state === 'waiting' ? (
                            <Text size="xs" c="dimmed">等前面的跑完</Text>
                          ) : (
                            <Text size="xs" c="dimmed">—</Text>
                          )}
                        </Table.Td>
                        <Table.Td>
                          <Group gap={4} justify="flex-end" wrap="nowrap">
                            {canResults && <Button size="compact-xs" variant="subtle" onClick={() => showResults(it.id)}>成果</Button>}
                            {canStop && (
                              <Button size="compact-xs" variant="subtle" color="orange"
                                loading={stopping[it.id]} onClick={() => void stopRun(it.id)}>取消</Button>
                            )}
                            <Button size="compact-xs" variant="subtle"
                              onClick={() => showEvents(it.id)}>{expanded === it.id ? '收起' : '记录'}</Button>
                          </Group>
                        </Table.Td>
                      </Table.Tr>
                      <Table.Tr key={it.id + '-events'}>
                        <Table.Td colSpan={5} p={0}>
                          <Collapse in={expanded === it.id}>
                            <Stack gap="xs" p="md" bg="dark.6">
                              {it.state === 'suspended' && (
                                <Text size="xs" c="dimmed">
                                  进度已保存，等待返回后会重新检查权限并接续。此设备保留给当前流程；如需人工操作，请先停止任务。
                                </Text>
                              )}
                              {loadingEvents && <Group gap="xs"><Loader size="xs" /><Text size="xs" c="dimmed">正在读取记录…</Text></Group>}
                              {eventError && <Alert color="red" variant="light">{eventError}</Alert>}
                              {!loadingEvents && !eventError && !events.length && <Text size="xs" c="dimmed">暂无持久事件记录。</Text>}
                              {!!events.length && (
                                <ScrollArea.Autosize mah={240}>
                                  <Timeline bulletSize={12} lineWidth={1} active={events.length}>
                                    {events.map((event) => (
                                      <Timeline.Item key={event.sequence}
                                        color={event.state === 'failed' ? 'red' : event.state === 'succeeded' ? 'green' : 'gray'}
                                        title={<Text size="xs">{fmtDay(event.at)} · {EVENT_LABEL[event.state]}</Text>}>
                                        <Text size="xs" c="dimmed">进度 {event.step}/{it.steps}</Text>
                                      </Timeline.Item>
                                    ))}
                                  </Timeline>
                                </ScrollArea.Autosize>
                              )}
                              {moreEvents && (
                                <Button size="compact-xs" variant="default" loading={loadingEvents}
                                  onClick={() => setEventAfter(events[events.length - 1]?.sequence || 0)}>加载后续记录</Button>
                              )}
                              <Divider />
                              <RunEvidence runId={it.id} runState={it.state} />
                            </Stack>
                          </Collapse>
                        </Table.Td>
                      </Table.Tr>
                    </>
                  )
                })}
              </Table.Tbody>
            </Table>
          </Card>
        )
      })}
      {batches.length > visible && (
        <Group justify="center">
          <Button variant="default" size="xs" onClick={() => setVisible((v) => v + 8)}>
            加载更多（已显示 {Math.min(visible, batches.length)} / {batches.length}）
          </Button>
        </Group>
      )}
    </Stack>
  )
}
