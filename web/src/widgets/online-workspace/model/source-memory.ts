/**
 * 源页（某个书源内）的搜索与筛选记忆：按来源分别保存，供下次进入同一来源时恢复。
 * 只是本地偏好，不参与后端契约；读取失败或内容损坏时按“没有记忆”处理。
 */
export const SOURCE_STAGE_MEMORY_KEY = 'comicatlas.online.source-stage'
export const SOURCE_STAGE_MEMORY_LIMIT = 30

const MAX_SOURCE_ID = 200
const MAX_SECTION = 200
const MAX_CATEGORY = 200
const MAX_KEYWORD = 500
const MAX_FILTERS = 20_000

export interface SourceStageMemory {
  section: string
  category: string
  keyword: string
  filters: string
}

type MemoryStorage = Pick<Storage, 'getItem' | 'setItem'>

interface MemoryStore {
  order: string[]
  entries: Record<string, SourceStageMemory>
}

function emptyStore(): MemoryStore {
  return { order: [], entries: Object.create(null) as Record<string, SourceStageMemory> }
}

function resolveStorage(storage?: MemoryStorage): MemoryStorage | null {
  if (storage) return storage
  return typeof localStorage === 'undefined' ? null : localStorage
}

function text(value: unknown, limit: number): string {
  return typeof value === 'string' ? value.slice(0, limit) : ''
}

/** 只保留可恢复的字符串字段；全空表示这条记忆应当删除。 */
function sanitizeMemory(value: unknown): SourceStageMemory | null {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return null
  const record = value as Record<string, unknown>
  const memory: SourceStageMemory = {
    section: text(record.section, MAX_SECTION),
    category: text(record.category, MAX_CATEGORY),
    keyword: text(record.keyword, MAX_KEYWORD),
    filters: text(record.filters, MAX_FILTERS),
  }
  return memory.section || memory.category || memory.keyword || memory.filters ? memory : null
}

function validSourceId(value: unknown): value is string {
  return typeof value === 'string' && value !== '' && value.length <= MAX_SOURCE_ID
}

function parseStore(raw: string | null | undefined): MemoryStore {
  if (!raw) return emptyStore()
  let parsed: unknown
  try {
    parsed = JSON.parse(raw)
  } catch {
    return emptyStore()
  }
  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) return emptyStore()
  const record = parsed as Record<string, unknown>
  const rawEntries = record.entries
  if (!rawEntries || typeof rawEntries !== 'object' || Array.isArray(rawEntries)) return emptyStore()
  const rawOrder = Array.isArray(record.order) ? record.order : []
  const order = rawOrder.filter(validSourceId)
  for (const sourceId of Object.keys(rawEntries)) if (!order.includes(sourceId)) order.push(sourceId)

  const store = emptyStore()
  for (const sourceId of order.slice(-SOURCE_STAGE_MEMORY_LIMIT)) {
    if (!validSourceId(sourceId) || store.entries[sourceId]) continue
    const memory = sanitizeMemory((rawEntries as Record<string, unknown>)[sourceId])
    if (!memory) continue
    store.entries[sourceId] = memory
    store.order.push(sourceId)
  }
  return store
}

function readStore(storage: MemoryStorage): MemoryStore {
  try {
    return parseStore(storage.getItem(SOURCE_STAGE_MEMORY_KEY))
  } catch {
    return emptyStore()
  }
}

export function readSourceStageMemory(sourceId: string, storage?: MemoryStorage): SourceStageMemory | null {
  if (!sourceId) return null
  const target = resolveStorage(storage)
  if (!target) return null
  return readStore(target).entries[sourceId] ?? null
}

export function writeSourceStageMemory(sourceId: string, memory: SourceStageMemory, storage?: MemoryStorage): void {
  if (!sourceId) return
  const target = resolveStorage(storage)
  if (!target) return
  const store = readStore(target)
  const order = store.order.filter((id) => id !== sourceId)
  delete store.entries[sourceId]
  const normalized = sanitizeMemory(memory)
  if (normalized) {
    store.entries[sourceId] = normalized
    order.push(sourceId)
  }
  const kept = order.slice(-SOURCE_STAGE_MEMORY_LIMIT)
  const entries = Object.create(null) as Record<string, SourceStageMemory>
  for (const id of kept) {
    const entry = store.entries[id]
    if (entry) entries[id] = entry
  }
  try {
    target.setItem(SOURCE_STAGE_MEMORY_KEY, JSON.stringify({ order: kept, entries }))
  } catch {
    // 本地存储不可用时只影响下次恢复，不阻断当前搜索与筛选。
  }
}
