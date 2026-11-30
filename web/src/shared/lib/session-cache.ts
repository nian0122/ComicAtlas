export interface SessionCache<K, V> {
  get(key: K): V | undefined
  set(key: K, value: V): void
  delete(key: K): void
  clear(): void
}

/**
 * 内存会话缓存：用于路由返回时复用已加载的在线数据，避免重复请求书源。
 * 只保留最近使用的有限条目；超过 TTL 后视为过期，下一次访问重新请求。
 */
export function createSessionCache<K, V>(ttlMs: number, limit = 24): SessionCache<K, V> {
  const entries = new Map<K, { value: V; at: number }>()

  return {
    get(key) {
      const entry = entries.get(key)
      if (!entry) return undefined
      if (Date.now() - entry.at > ttlMs) {
        entries.delete(key)
        return undefined
      }
      // 重新插入把命中的键移到队尾，容量满时优先淘汰最久未使用的条目。
      entries.delete(key)
      entries.set(key, entry)
      return entry.value
    },
    set(key, value) {
      entries.delete(key)
      entries.set(key, { value, at: Date.now() })
      while (entries.size > limit) {
        const oldest = entries.keys().next().value
        if (oldest === undefined) break
        entries.delete(oldest)
      }
    },
    delete(key) {
      entries.delete(key)
    },
    clear() {
      entries.clear()
    },
  }
}
