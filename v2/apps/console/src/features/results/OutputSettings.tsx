import { useEffect, useState } from 'react'
import { Alert, Button, Group, Paper, Select, Stack, Switch, TagsInput, Text, TextInput } from '@mantine/core'
import { usePerm, useStore } from '../../app/store'
import { resultRequest, type Destination, type ResultCategory } from './api'

// 所有工作流复用同一份归档设置，不按业务脚本或来源平台增加页面。
export function OutputSettings({ value, onChange, disabled = false }: { value: Destination; onChange: (next: Destination) => void; disabled?: boolean }) {
  const allowed = usePerm('result:edit')
  const identity = useStore(s => `${s.me?.tenant || ''}:${s.me?.username || s.me?.name || ''}`)
  const [categories, setCategories] = useState<ResultCategory[]>([])
  const [newName, setNewName] = useState('')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)
  useEffect(() => {
    setCategories([])
    if (!allowed) return
    let active = true
    resultRequest<ResultCategory[]>('/api/result-categories').then(v => { if (active) setCategories(v) }).catch(e => { if (active) setError(String(e.message || e)) })
    return () => { active = false }
  }, [allowed, identity])
  const create = async () => {
    if (!newName.trim() || saving) return
    setSaving(true); setError('')
    try {
      const c = await resultRequest<ResultCategory>('/api/result-categories', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name: newName.trim(), version: 0 }) })
      setCategories(v => [...v, c]); setNewName(''); onChange({ ...value, categoryId: c.id })
    } catch (e) { setError((e as Error).message) } finally { setSaving(false) }
  }
  if (!allowed) return null
  const options = categories.filter(c => !c.archived || c.id === value.categoryId).map(c => ({ value: c.id, label: c.name + (c.archived ? '（已停用，请更换）' : '') }))
  if (value.categoryId && !options.some(o => o.value === value.categoryId)) options.push({ value: value.categoryId, label: '原分类不可用，请重新选择' })
  return <Paper withBorder p="sm" radius="md"><Stack gap="xs">
    <Switch disabled={disabled} checked={value.enabled} label="自动归档到成果中心" description="正文和结构化数据保存到服务器数据库；任务中断也保留已有资料。" onChange={e => onChange({ ...value, enabled: e.currentTarget.checked })} />
    {value.enabled && <>
      {error && <Alert color="red">{error}</Alert>}
      <Select label="归档分类" required searchable disabled={disabled} data={options} value={value.categoryId || null} onChange={v => onChange({ ...value, categoryId: v || '' })} placeholder="选择自己创建的通用分类" />
      <Group gap="xs" align="end"><TextInput label="新建分类" placeholder="例如每日工作汇报、内容研究" value={newName} maxLength={128} disabled={disabled || saving} onChange={e => setNewName(e.currentTarget.value)} style={{ flex: 1 }} /><Button size="sm" variant="light" loading={saving} disabled={disabled || !newName.trim()} onClick={() => void create()}>新建</Button></Group>
      <TextInput label="成果名称规则" value={value.titleTemplate} maxLength={512} disabled={disabled} onChange={e => onChange({ ...value, titleTemplate: e.currentTarget.value })} />
      <Text size="xs" c="dimmed">支持 {'{日期}'}、{'{业务对象}'}、{'{工作流名称}'}、{'{设备}'}；日期按北京时间。</Text>
      <TextInput label="业务对象" placeholder="账号、客户、项目；留空以设备标识代替" value={value.subject} maxLength={128} disabled={disabled} onChange={e => onChange({ ...value, subject: e.currentTarget.value })} />
      <TagsInput label="标签" placeholder="输入后回车" value={value.tags} maxTags={20} disabled={disabled} onChange={tags => onChange({ ...value, tags })} />
      <Text size="xs" c="dimmed">分类只由你管理，Agent 按配置归档；每台设备独立记录。成果默认仅当前身份可见。</Text>
    </>}
  </Stack></Paper>
}
