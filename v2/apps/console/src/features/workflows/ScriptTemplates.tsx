import { useEffect, useRef, useState } from 'react'
import { Alert, Badge, Button, Card, Group, Modal, MultiSelect, SimpleGrid, Stack, Text } from '@mantine/core'
import { usePerm, useStore } from '../../app/store'
import { parameterDefaults, TemplateParameters, templateKey, validateParams, type ScriptTemplate, type TemplateCatalog } from './TemplateParameters'
import { OutputSettings } from '../results/OutputSettings'
import { defaultDestination } from '../results/api'

export function ScriptTemplates() {
  const devices = useStore(s => s.devices)
  const selected = useStore(s => s.selected)
  const setView = useStore(s => s.setView)
  const canInvoke = usePerm('tool:invoke')
  const canControl = usePerm('device:control')
  const [profiles, setProfiles] = useState<{ id: string; name?: string }[]>([])
  const [catalog, setCatalog] = useState<TemplateCatalog | null>(null)
  const [template, setTemplate] = useState<ScriptTemplate | null>(null)
  const [params, setParams] = useState<Record<string, unknown>>({})
  const [deviceIds, setDeviceIds] = useState<string[]>([])
  const [error, setError] = useState('')
  const [accepted, setAccepted] = useState('')
  const [busy, setBusy] = useState(false)
  const [devicePickerOpen, setDevicePickerOpen] = useState(false)
  const [destination, setDestination] = useState(defaultDestination)
  const submissionKey = useRef('')
  const load = () => {
    setError('')
    fetch('/api/script-templates').then(async r => { if (!r.ok) throw new Error(await r.text()); return r.json() })
      .then(setCatalog).catch(e => setError(String(e.message || e)))
  }
  useEffect(load, [])
  useEffect(() => { fetch('/api/devices').then(r => r.ok ? r.json() : []).then(v => setProfiles(Array.isArray(v) ? v : [])).catch(() => {}) }, [])
  const options = new Map(profiles.map(d => [d.id, { value: d.id, label: `${d.name || d.id} · 离线` }]))
  // store 同时包含在线设备与离线档案，不能把“有档案”当成“在线”。
  for (const d of devices) options.set(d.id, { value: d.id, label: `${d.name || d.id} · ${d.online ? '在线' : '离线'}` })
  for (const id of deviceIds) if (!options.has(id)) options.set(id, { value: id, label: `${id} · 当前不可见，请核对` })
  const offlineCount = deviceIds.filter(id => !devices.some(d => d.id === id && d.online)).length
  const open = (item: ScriptTemplate) => {
    setTemplate(item); setParams(parameterDefaults(item.inputSchema)); setDeviceIds([...selected])
    setDevicePickerOpen(false)
    setDestination(defaultDestination())
    submissionKey.current = 'template-' + crypto.randomUUID(); setError(''); setAccepted('')
  }
  const submit = async () => {
    if (busy || !template || !deviceIds.length) return
    if (destination.enabled && !destination.categoryId) { setError('请选择成果归档分类'); return }
    // 参数先在前端校验：越界/类型不符直接说清楚是哪个字段，不把裸 400 丢给用户。
    const invalid = validateParams(template.inputSchema, params)
    if (invalid) { setError(invalid); return }
    setBusy(true); setError('')
    try {
      const response = await fetch('/api/operations', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ capability: 'script.dispatch', target: { kind: 'function', id: 'script.dispatch' },
          idempotencyKey: submissionKey.current,
          input: { templateId: template.id, version: template.version, digest: template.digest, deviceIds, params, ...(destination.enabled ? { results: destination } : {}) } }),
      })
      if (!response.ok) throw new Error(await response.text())
      const result = await response.json()
      if (result.operation?.state === 'failed') submissionKey.current = 'template-' + crypto.randomUUID()
      if (result.operation?.state !== 'succeeded' || !result.output?.batchId) throw new Error(`预约未成功：${result.operation?.errorCode || '请查看操作记录'}`)
      setAccepted(result.output.batchId); setTemplate(null)
    } catch (e) { setError((e as Error).message) }
    finally { setBusy(false) }
  }
  return <Stack gap="md" mt="md">
    <Group justify="space-between"><Text size="sm" c="dimmed">选择平台维护的固定模板，只需填写参数和执行设备。</Text><Button size="xs" variant="default" onClick={load}>刷新模板</Button></Group>
    {error && <Alert color="red">{error}</Alert>}
    {accepted && <Alert color="green"><Stack gap="xs">
      <Text size="sm">已预约批次 {accepted}。设备忙时排队，离线时等待上线；预约成功不代表手机任务已完成。</Text>
      <Button size="xs" variant="light" onClick={() => setView('tasks')}>查看任务执行进度</Button>
    </Stack></Alert>}
    {catalog && !catalog.available && <Alert color="yellow">当前服务未启用 JS 执行器，请在服务端安装 Node.js 22 或以上并启用内置模板。</Alert>}
    {catalog?.available && !catalog.items.length && <Text c="dimmed">暂无当前账号可执行的模板。</Text>}
    <SimpleGrid cols={{ base: 1, sm: 2, lg: 3 }}>
      {catalog?.items.map(item => <Card key={templateKey(item)} withBorder radius="md" padding="md">
        <Stack gap="sm">
          <Group justify="space-between"><Text fw={600}>{item.name}</Text><Badge variant="light">只读模板</Badge></Group>
          <Text size="sm" c="dimmed">{item.description}</Text>
          <Text size="xs" c="dimmed">版本 {item.version} · 最长 {item.timeoutSec} 秒</Text>
          <Button size="xs" disabled={!canInvoke || !canControl} onClick={() => open(item)}>选择设备并运行</Button>
        </Stack>
      </Card>)}
    </SimpleGrid>
    <Modal opened={!!template} onClose={() => { if (!busy) setTemplate(null) }} title={template?.name} centered closeOnClickOutside={!busy} closeOnEscape={!busy} withCloseButton={!busy}>
      {template && <Stack gap="md">
        <Text size="sm" c="dimmed">{template.description}</Text>
        {error && <Alert color="red">{error}</Alert>}
        <fieldset disabled={busy} style={{ border: 0, padding: 0, margin: 0 }}><TemplateParameters schema={template.inputSchema} value={params} onChange={value => { setParams(value); submissionKey.current = 'template-' + crypto.randomUUID() }} /></fieldset>
        <MultiSelect label="执行设备" disabled={busy} required searchable maxValues={100} data={[...options.values()]}
          maxDropdownHeight={220} dropdownOpened={devicePickerOpen}
          onDropdownOpen={() => setDevicePickerOpen(true)} onDropdownClose={() => setDevicePickerOpen(false)}
          // 多选列表默认保持展开，会遮挡下方执行按钮；选完一台收起，可再次展开继续多选。
          onOptionSubmit={() => setDevicePickerOpen(false)}
          value={deviceIds} onChange={ids => { setDeviceIds(ids); submissionKey.current = 'template-' + crypto.randomUUID() }} />
        {offlineCount > 0 && <Alert color="yellow">已选 {offlineCount} 台离线或当前不可见的设备。离线设备会排队等待上线，不会立即操作；不可见设备由服务端重新核对权限。</Alert>}
        {!deviceIds.length && <Text size="xs" c="dimmed">请先选择至少一台执行设备。</Text>}
        <Text size="xs" c="dimmed">任务执行前自动尝试唤醒与解锁。同设备排队，不同设备按额度并行。</Text>
        <OutputSettings value={destination} disabled={busy} onChange={value => { setDestination(value); submissionKey.current = 'template-' + crypto.randomUUID() }} />
        <Button loading={busy} disabled={!deviceIds.length} onClick={submit}>预约执行 {deviceIds.length} 台设备</Button>
      </Stack>}
    </Modal>
  </Stack>
}
