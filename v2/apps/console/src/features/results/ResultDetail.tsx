import { useEffect, useState } from 'react'
import { Alert, Badge, Button, Card, Code, Drawer, Group, Loader, Stack, Tabs, Text, Textarea } from '@mantine/core'
import { usePerm } from '../../app/store'
import { downloadText, resultRequest, STATE, type ResultReport } from './api'
import { MarkdownView } from './MarkdownView'

export function ResultDetail({ id, onClose, onChanged }: { id: string; onClose: () => void; onChanged: () => void }) {
  const [report, setReport] = useState<ResultReport | null>(null)
  const [error, setError] = useState('')
  const [editing, setEditing] = useState(false)
  const [markdown, setMarkdown] = useState('')
  const [busy, setBusy] = useState(false)
  const canEdit = usePerm('result:edit')
  useEffect(() => {
    let active = true; setReport(null); setError(''); setEditing(false)
    resultRequest<ResultReport>('/api/results?id=' + encodeURIComponent(id)).then(r => { if (active) setReport(r) }).catch(e => { if (active) setError(e.message) })
    return () => { active = false }
  }, [id])
  const save = async () => {
    if (!report || busy) return
    setBusy(true); setError('')
    try {
      await resultRequest('/api/results?id=' + encodeURIComponent(id), { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ version: report.version, markdown, data: report.data ?? null }) })
      setReport(await resultRequest<ResultReport>('/api/results?id=' + encodeURIComponent(id))); setEditing(false); onChanged()
    } catch (e) { setError((e as Error).message) } finally { setBusy(false) }
  }
  const exportMarkdown = async () => {
    try { const response = await fetch('/api/results?id=' + encodeURIComponent(id) + '&format=markdown'); if (!response.ok) throw new Error(await response.text()); downloadText(id + '.md', await response.text()) } catch (e) { setError((e as Error).message) }
  }
  return <Drawer opened onClose={onClose} title="成果详情" size="xl" position="right" closeOnClickOutside={!busy} closeOnEscape={!busy} withCloseButton={!busy}>
    <Stack gap="md">
      {error && <Alert color="red">{error}</Alert>}
      {!report && !error && <Loader />}
      {report && <>
        <Group justify="space-between"><Text fw={700} size="lg">{report.title}</Text><Badge color={STATE[report.state]?.color}>{STATE[report.state]?.label || report.state}</Badge></Group>
        <Text size="xs" c="dimmed">{report.subject || '未指定业务对象'} · {new Date(report.createdAt).toLocaleString('zh-CN')} · 版本 {report.version}</Text>
        {report.runId && <Alert color="blue">关联任务 {report.runId}；执行状态：{report.executionState}；结果来源：{report.successBy || 'none'}。归档不代表业务效果已经核对。</Alert>}
        <Group>{canEdit && <Button size="xs" variant="light" disabled={editing} onClick={() => { setMarkdown(report.markdown); setEditing(true) }}>编辑正文</Button>}<Button size="xs" variant="default" onClick={() => void exportMarkdown()}>导出 Markdown</Button><Button size="xs" variant="default" onClick={() => downloadText(id + '.json', JSON.stringify(report, null, 2), 'application/json;charset=utf-8')}>导出 JSON</Button></Group>
        {editing ? <><Textarea label="Markdown 正文" minRows={14} autosize maxRows={30} value={markdown} maxLength={262144} disabled={busy} onChange={e => setMarkdown(e.currentTarget.value)} /><Group><Button size="xs" loading={busy} onClick={() => void save()}>保存</Button><Button size="xs" variant="default" disabled={busy} onClick={() => setEditing(false)}>取消</Button></Group></> : <Tabs defaultValue="body"><Tabs.List><Tabs.Tab value="body">报告正文</Tabs.Tab><Tabs.Tab value="items">资料明细（{report.items?.length || 0}）</Tabs.Tab><Tabs.Tab value="data">结构化数据</Tabs.Tab></Tabs.List>
          <Tabs.Panel value="body" pt="sm">{report.markdown ? <MarkdownView value={report.markdown} /> : <Text c="dimmed">暂无报告正文，已提交资料可在明细中查看。</Text>}</Tabs.Panel>
          <Tabs.Panel value="items" pt="sm"><Stack>{report.items?.map(item => <Card withBorder key={item.key} padding="sm"><Group justify="space-between"><Text fw={600}>{item.title || item.key}</Text><Badge variant="light">{item.kind}</Badge></Group><Text size="xs" c="dimmed">{item.author}{item.observedAt ? ' · ' + new Date(item.observedAt).toLocaleString('zh-CN') : ''}</Text>{item.source && <Text size="xs" style={{ overflowWrap: 'anywhere' }}>来源：{item.source}</Text>}<MarkdownView value={item.markdown} />{item.data !== undefined && <Code block style={{ whiteSpace: 'pre-wrap' }}>{JSON.stringify(item.data, null, 2)}</Code>}</Card>)}{!report.items?.length && <Text c="dimmed">暂无资料明细。</Text>}</Stack></Tabs.Panel>
          <Tabs.Panel value="data" pt="sm"><Text size="xs" c="dimmed" mb="sm">保留原始 JSON 类型，未采集字段不会补成 0；分析判断应与观察事实分开记录。</Text><Code block style={{ whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' }}>{JSON.stringify(report.data ?? {}, null, 2)}</Code></Tabs.Panel>
        </Tabs>}
      </>}
    </Stack>
  </Drawer>
}
