import type { OnlineRuleImport } from '@/entities/online-source'

/** 每份文件独立解析。多行原文仅接受每行一个完整 JSON。 */
function documents(text: string): unknown[] {
  if (!text.trim()) return []
  try {
    return [JSON.parse(text)]
  } catch {
    return text
      .split('\n')
      .filter((line) => line.trim())
      .map((line) => JSON.parse(line))
  }
}

export function combineRuleFiles(texts: string[]): string {
  return JSON.stringify(texts.flatMap(documents), null, 2)
}

export function parseRuleDrafts(text: string): OnlineRuleImport {
  const batch: OnlineRuleImport = { rules: [], meta: [] }
  function append(value: unknown) {
    if (Array.isArray(value)) {
      value.forEach(append)
    } else if (typeof value === 'object' && value !== null && 'rules' in value && 'meta' in value) {
      if (!Array.isArray(value.rules) || !Array.isArray(value.meta)) throw new Error('书源备份格式无效')
      for (const rule of value.rules) {
        if (
          typeof rule?.payload !== 'string' ||
          typeof rule.enabled !== 'boolean' ||
          typeof rule.id !== 'string' ||
          typeof rule.version !== 'string'
        )
          throw new Error('备份中的规则无效')
        batch.rules.push(rule)
      }
      for (const meta of value.meta) {
        if (
          typeof meta?.id !== 'string' ||
          typeof meta.group !== 'string' ||
          !Number.isInteger(meta.sortOrder) ||
          typeof meta.hidden !== 'boolean'
        )
          throw new Error('备份中的书源设置无效')
        batch.meta.push(meta)
      }
    } else {
      batch.rules.push({ payload: typeof value === 'string' ? value : JSON.stringify(value) })
    }
  }
  documents(text).forEach(append)
  return batch
}
