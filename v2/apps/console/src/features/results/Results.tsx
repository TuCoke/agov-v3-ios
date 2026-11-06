import { useCallback, useEffect, useRef, useState } from 'react'
import { Alert, Badge, Button, Card, Group, Loader, Modal, ScrollArea, Select, SimpleGrid, Stack, Table, Tabs, Text, TextInput } from '@mantine/core'
import { usePerm, useStore } from '../../app/store'
import { downloadText, resultRequest, STATE, type ResultCategory, type ResultPage, type ResultReport } from './api'
import { ResultDetail } from './ResultDetail'

export function Results() {
  const allowed = usePerm('result:view'), canEdit = usePerm('result:edit')
  const runId = useStore(s => s.resultRunId), setResultRunId = useStore(s => s.setResultRunId)
  const [categories, setCategories] = useState<ResultCategory[]>([])
  const [items, setItems] = useState<ResultReport[]>([])
  const [categoryId, setCategoryId] = useState(''), [query, setQuery] = useState(''), [tag, setTag] = useState('')
  const [state, setState] = useState(''), [error, setError] = useState(''), [loading, setLoading] = useState(false)
  const [cursor, setCursor] = useState<{ before?: number; id?: string; more: boolean }>({ more: false })
  const [selected, setSelected] = useState('')
  const [editing, setEditing] = useState<Partial<ResultCategory> | null>(null), [name, setName] = useState(''), [saving, setSaving] = useState(false)
  const requestSeq = useRef(0)
  const loadCategories = useCallback(async () => { setCategories(await resultRequest<ResultCategory[]>('/api/result-categories')) }, [])
  const load = useCallback(async (next?: { before?: number; id?: string }) => {
    const seq = ++requestSeq.current; setLoading(true); setError('')
    const params = new URLSearchParams({ limit: '30' }); if (categoryId) params.set('categoryId', categoryId); if (query) params.set('q', query); if (tag) params.set('tag', tag); if (state) params.set('state', state); if (runId) params.set('runId', runId)
    if (next?.before) { params.set('before', String(next.before)); params.set('beforeId', next.id || '') }
    try { const page = await resultRequest<ResultPage>('/api/results?' + params); if (seq === requestSeq.current) { setItems(previous => next ? [...previous, ...page.items] : page.items); setCursor({ before: page.nextBefore, id: page.nextId, more: page.hasMore }) } }
    catch (e) { if (seq === requestSeq.current) setError((e as Error).message) } finally { if (seq === requestSeq.current) setLoading(false) }
  }, [categoryId, query, tag, state, runId])
  useEffect(() => { if (allowed) void loadCategories().catch(e => setError(e.message)) }, [allowed, loadCategories])
  useEffect(() => { if (!allowed) return; const timer = setTimeout(() => void load(), 250); return () => { clearTimeout(timer); requestSeq.current++ } }, [allowed, load])
  const saveCategory = async (c: Partial<ResultCategory>, archived = c.archived || false) => {
    setSaving(true); setError('')
    try { await resultRequest('/api/result-categories', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ id: c.id || '', name: c.name || name.trim(), version: c.version || 0, archived }) }); setEditing(null); await loadCategories() }
    catch (e) { setError((e as Error).message) } finally { setSaving(false) }
  }
  const categoryName = (id: string) => categories.find(c => c.id === id)?.name || '原分类'
  if (!allowed) return <Alert color="yellow" m="md">当前身份无权查看成果。</Alert>
  const counts = Object.entries(STATE).map(([key, meta]) => ({ key, ...meta, count: items.filter(r => r.state === key).length }))
  return <ScrollArea style={{ flex: 1, minHeight: 0 }}><Stack p="md" gap="md">
    <Group justify="space-between"><div><Text size="xl" fw={700}>成果中心</Text><Text size="sm" c="dimmed">统一整理任务成果、资料与结构化数据，分类不绑定平台。</Text></div><Group><Button size="xs" variant="default" loading={loading} onClick={() => { void load(); void loadCategories().catch(e => setError(e.message)) }}>刷新</Button>{canEdit && <Button size="xs" onClick={() => { setEditing({}); setName('') }}>新建分类</Button>}</Group></Group>
    {error && <Alert color="red">{error}</Alert>}
    {runId && <Alert color="blue"><Group justify="space-between"><Text size="sm">当前仅查看任务 {runId} 的成果。</Text><Button size="xs" variant="subtle" onClick={() => setResultRunId('')}>查看全部任务</Button></Group></Alert>}
    <Tabs defaultValue="reports"><Tabs.List><Tabs.Tab value="reports">全部成果</Tabs.Tab><Tabs.Tab value="categories">自定义分类</Tabs.Tab><Tabs.Tab value="summary">汇总分析</Tabs.Tab></Tabs.List>
      <Tabs.Panel value="reports" pt="md"><Stack>
        <SimpleGrid cols={{ base: 1, sm: 2, lg: 4 }}><TextInput label="搜索" placeholder="标题或业务对象" value={query} onChange={e => setQuery(e.currentTarget.value)} /><Select label="归档分类" clearable searchable data={categories.map(c => ({ value: c.id, label: c.name + (c.archived ? '（已停用）' : '') }))} value={categoryId || null} onChange={v => setCategoryId(v || '')} /><TextInput label="标签" placeholder="精确匹配标签" value={tag} onChange={e => setTag(e.currentTarget.value)} /><Select label="状态" clearable value={state || null} onChange={v => setState(v || '')} data={Object.entries(STATE).map(([value, v]) => ({ value, label: v.label }))} /></SimpleGrid>
        <Card withBorder padding="xs"><Table.ScrollContainer minWidth={780}><Table highlightOnHover verticalSpacing="sm"><Table.Thead><Table.Tr><Table.Th>成果名称</Table.Th><Table.Th>分类 / 业务对象</Table.Th><Table.Th>状态</Table.Th><Table.Th>创建时间</Table.Th><Table.Th>操作</Table.Th></Table.Tr></Table.Thead><Table.Tbody>{items.map(r => <Table.Tr key={r.id}><Table.Td><Text size="sm" fw={600} lineClamp={2}>{r.title}</Text><Group gap={4} mt={4}>{r.tags?.map(t => <Badge size="xs" key={t} variant="light">{t}</Badge>)}</Group></Table.Td><Table.Td><Text size="sm">{categoryName(r.categoryId)}</Text><Text size="xs" c="dimmed">{r.subject || r.deviceId || '—'}</Text></Table.Td><Table.Td><Badge size="sm" color={STATE[r.state]?.color}>{STATE[r.state]?.label || r.state}</Badge>{r.executionState === 'completed' && <Text size="xs" c="dimmed">业务效果待验证</Text>}</Table.Td><Table.Td><Text size="xs">{new Date(r.createdAt).toLocaleString('zh-CN')}</Text></Table.Td><Table.Td><Button size="compact-xs" variant="subtle" onClick={() => setSelected(r.id)}>查看成果</Button></Table.Td></Table.Tr>)}</Table.Tbody></Table></Table.ScrollContainer>{!items.length && !loading && <Text ta="center" c="dimmed" py="xl">暂无成果。先创建分类，再在工作流或定时任务中启用自动归档。</Text>}</Card>
        {loading && <Loader size="sm" />}{cursor.more && <Button variant="light" disabled={loading} onClick={() => void load(cursor)}>加载更多</Button>}
      </Stack></Tabs.Panel>
      <Tabs.Panel value="categories" pt="md"><Stack>{categories.map(c => <Card key={c.id} withBorder padding="sm"><Group justify="space-between"><div><Text fw={600}>{c.name}</Text><Text size="xs" c="dimmed">{c.archived ? '已停用；已有成果仍保留，新任务需选择其他分类。' : '当前身份私有分类，可用于任意平台和脚本。'}</Text></div>{canEdit && <Group><Button size="xs" variant="default" onClick={() => { setEditing(c); setName(c.name) }}>重命名</Button><Button size="xs" variant="light" color={c.archived ? 'green' : 'orange'} loading={saving} onClick={() => void saveCategory(c, !c.archived)}>{c.archived ? '恢复' : '停用'}</Button></Group>}</Group></Card>)}{!categories.length && <Text c="dimmed">还没有自定义分类。</Text>}</Stack></Tabs.Panel>
      <Tabs.Panel value="summary" pt="md"><Stack><Alert color="blue">以下统计仅针对当前筛选已加载的 {items.length} 份成果{cursor.more ? '，还有更多记录未加载' : ''}。这是任务状态汇总，不代表账号运营效果或 AI 判断。</Alert><SimpleGrid cols={{ base: 2, md: 5 }}>{counts.map(c => <Card withBorder key={c.key}><Text size="xs" c="dimmed">{c.label}</Text><Text size="xl" fw={700}>{c.count}</Text></Card>)}</SimpleGrid><Button variant="light" onClick={() => downloadText('成果汇总.md', '# 成果汇总\n\n统计范围：当前筛选已加载的 ' + items.length + ' 份成果。\n\n' + items.map(r => `- ${r.title}｜${categoryName(r.categoryId)}｜${STATE[r.state]?.label || r.state}｜${r.id}`).join('\n'))}>导出当前成果索引</Button><Text size="sm" c="dimmed">事实、动作与分析按资料类型独立保存；后续可基于这些数据增加 AI 周报和趋势分析。</Text></Stack></Tabs.Panel>
    </Tabs>
    {selected && <ResultDetail id={selected} onClose={() => setSelected('')} onChanged={() => void load()} />}
    <Modal opened={editing !== null} onClose={() => { if (!saving) setEditing(null) }} title={editing?.id ? '重命名分类' : '新建分类'} centered><Stack><TextInput label="分类名称" description="例如每日工作汇报、市场调研、知识笔记" maxLength={128} value={name} disabled={saving} onChange={e => setName(e.currentTarget.value)} /><Button loading={saving} disabled={!name.trim()} onClick={() => editing && void saveCategory({ ...editing, name: name.trim() })}>保存</Button></Stack></Modal>
  </Stack></ScrollArea>
}
