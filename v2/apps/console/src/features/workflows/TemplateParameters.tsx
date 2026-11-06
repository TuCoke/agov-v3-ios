import { NumberInput, Select, Stack, Switch, Text, Textarea, TextInput } from '@mantine/core'

export type ParameterSchema = {
  type?: string; title?: string; description?: string; default?: unknown; enum?: unknown[]
  minLength?: number; maxLength?: number; minimum?: number; maximum?: number
  properties?: Record<string, ParameterSchema>; required?: string[]; items?: ParameterSchema
}
export type ScriptTemplate = {
  id: string; version: string; digest: string; name: string; description: string; timeoutSec: number
  inputSchema: ParameterSchema
}
export type TemplateCatalog = { available: boolean; items: ScriptTemplate[] }
export const templateKey = (t: ScriptTemplate) => `${t.id}@${t.version}`

export function parameterDefaults(schema: ParameterSchema): Record<string, unknown> {
  return Object.fromEntries(Object.entries(schema.properties || {}).flatMap(([key, field]) => {
    if (field.default !== undefined) return [[key, field.default]]
    if (field.type === 'boolean') return [[key, false]]
    if (field.type === 'object') return [[key, parameterDefaults(field)]]
    return []
  }))
}

// 只生成参数表单，不接收脚本路径、源码或执行令牌。最终校验始终由服务端完成。
export function TemplateParameters({ schema, value, onChange }: {
  schema: ParameterSchema; value: Record<string, unknown>; onChange: (v: Record<string, unknown>) => void
}) {
  return <Stack gap="sm">
    {Object.entries(schema.properties || {}).map(([key, field]) => {
      const label = field.title || key
      const required = schema.required?.includes(key)
      const current = value[key]
      const set = (next: unknown) => onChange({ ...value, [key]: next })
      const common = { label, description: field.description, required }
      if (field.enum) return <Select key={key} {...common} clearable={!required}
        data={field.enum.map((item, index) => ({ value: String(index), label: String(item) }))}
        value={current === undefined ? null : String(field.enum.findIndex(item => item === current))}
        onChange={index => set(index === null ? undefined : field.enum?.[Number(index)])} />
      if (field.type === 'boolean') return <Switch key={key} {...common} checked={current === true} onChange={e => set(e.currentTarget.checked)} />
      if (field.type === 'integer' || field.type === 'number') return <NumberInput key={key} {...common}
        min={field.minimum} max={field.maximum} allowDecimal={field.type !== 'integer'}
        value={typeof current === 'number' ? current : ''} onChange={set} />
      if (field.type === 'object') return <Stack key={key} gap="xs" pl="sm" style={{ borderLeft: '2px solid var(--mantine-color-dark-4)' }}>
        <Text size="sm" fw={500}>{label}</Text>
        <TemplateParameters schema={field} value={current && typeof current === 'object' && !Array.isArray(current) ? current as Record<string, unknown> : {}} onChange={set} />
      </Stack>
      if (field.type === 'array') return <Textarea key={key} {...common} minRows={2}
        placeholder='例如 ["杭州", "上海"]' value={typeof current === 'string' ? current : current === undefined ? '' : JSON.stringify(current)}
        onChange={e => { const raw = e.currentTarget.value; try { set(JSON.parse(raw)) } catch { set(raw) } }} />
      return <TextInput key={key} {...common} minLength={field.minLength} maxLength={field.maxLength}
        value={typeof current === 'string' ? current : ''} onChange={e => set(e.currentTarget.value)} />
    })}
    {!Object.keys(schema.properties || {}).length && <Text size="sm" c="dimmed">此模板无需填写参数。</Text>}
  </Stack>
}
