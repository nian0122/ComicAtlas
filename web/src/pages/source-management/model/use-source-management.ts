import { computed, onMounted, onScopeDispose, ref } from 'vue'
import {
  groupStorageName,
  onlineSourceApi,
  sourceGroupName,
  sourceGroupOptions,
  UNGROUPED,
  type OnlineRule,
} from '@/entities/online-source'
import { getApiErrorMessage } from '@/shared/api/http'
import { combineRuleFiles, parseRuleDrafts } from './parse-rule-drafts'
import { checkRuleDraft, formatRulePayload } from './rule-draft'

function normalize(rule: OnlineRule): OnlineRule {
  return { ...rule, group: rule.group ?? '', sortOrder: rule.sortOrder ?? 0, hidden: rule.hidden ?? false }
}

const NOTICE_DURATION = 4000

/** 书源管理页状态：来源清单、启停/隐藏/分组、规则导入与导出。 */
export function useSourceManagement() {
  const sources = ref<OnlineRule[]>([])
  const loading = ref(false)
  const loadError = ref('')
  const notice = ref('')
  const actionError = ref('')
  const pending = ref<Record<string, boolean>>({})
  let noticeTimer: ReturnType<typeof setTimeout> | undefined

  let mutationVersion = 0

  const selected = ref<string[]>([])
  const groupOpen = ref(false)
  const groupDraft = ref('')
  const groupTargets = ref<string[]>([])
  const groupOptions = computed(() => sourceGroupOptions(sources.value))

  const importOpen = ref(false)
  const batchDraft = ref('')
  const importing = ref(false)
  const importErrors = ref<string[]>([])
  const exporting = ref(false)

  const ruleOpen = ref(false)
  const ruleSource = ref<OnlineRule | null>(null)
  const ruleDraft = ref('')
  const ruleLoading = ref(false)
  const ruleSaving = ref(false)
  const ruleDeleting = ref(false)
  const ruleError = ref('')

  async function load(quiet = false) {
    if (!quiet) loading.value = true
    loadError.value = ''
    try {
      sources.value = (await onlineSourceApi.rules()).map(normalize)
    } catch (cause) {
      loadError.value = getApiErrorMessage(cause, '书源列表读取失败')
    } finally {
      if (!quiet) loading.value = false
    }
  }

  function beginAction() {
    mutationVersion++
    actionError.value = ''
  }

  /**
   * 写操作成功后重新读取来源列表，用服务端的排序、分组和状态覆盖乐观结果。
   * 期间又有新操作时不应用旧响应，避免把新的乐观状态改回去。
   */
  async function refreshAfterMutation(version: number) {
    if (version !== mutationVersion || Object.keys(pending.value).length) return
    try {
      const next = (await onlineSourceApi.rules()).map(normalize)
      if (version === mutationVersion) sources.value = next
    } catch {
      // 写操作已成功；保留当前列表，显式刷新会显示读取失败。
    }
  }

  /**
   * 成功反馈只短暂停留。开始下一次操作时不清空旧提示，
   * 避免每次点击都先消失再出现，列表也跟着上下跳动。
   */
  function showNotice(message: string) {
    notice.value = message
    if (noticeTimer) clearTimeout(noticeTimer)
    noticeTimer = setTimeout(() => {
      notice.value = ''
      noticeTimer = undefined
    }, NOTICE_DURATION)
  }

  /** 失败优先：收起成功提示，避免同一行同时出现两种结论。 */
  function showActionError(cause: unknown, fallback: string) {
    if (noticeTimer) {
      clearTimeout(noticeTimer)
      noticeTimer = undefined
    }
    notice.value = ''
    actionError.value = getApiErrorMessage(cause, fallback)
  }

  onScopeDispose(() => {
    if (noticeTimer) clearTimeout(noticeTimer)
  })

  function patch(id: string, update: Partial<OnlineRule>) {
    sources.value = sources.value.map((source) => (source.id === id ? { ...source, ...update } : source))
  }

  async function runPending(source: OnlineRule, update: Partial<OnlineRule>, action: () => Promise<void>) {
    if (pending.value[source.id]) return
    beginAction()
    const version = mutationVersion
    const previous = { ...source }
    patch(source.id, update)
    pending.value = { ...pending.value, [source.id]: true }
    let succeeded = false
    try {
      await action()
      succeeded = true
      return true
    } catch (cause) {
      patch(source.id, previous)
      showActionError(cause, '更新书源失败')
      return false
    } finally {
      const next = { ...pending.value }
      delete next[source.id]
      pending.value = next
      if (succeeded) await refreshAfterMutation(version)
    }
  }

  function setEnabled(source: OnlineRule, enabled: boolean) {
    if (source.enabled === enabled) return
    return runPending(source, { enabled }, async () => {
      await onlineSourceApi.setRuleEnabled(source.id, enabled)
      showNotice(enabled ? `已启用 ${source.name}` : `已停用 ${source.name}`)
    })
  }

  /** 批量启停只提交真正变化的来源；成功才统一提示，失败项回滚并保留其他结果。 */
  async function setEnabledMany(sourceIds: string[], enabled: boolean) {
    const targets = sources.value.filter((source) => sourceIds.includes(source.id) && source.enabled !== enabled)
    if (!targets.length) {
      showNotice(enabled ? '所选书源已全部启用' : '所选书源已全部停用')
      return
    }
    beginAction()
    const version = mutationVersion
    const changedIds = targets.map((source) => source.id)
    for (const source of targets) patch(source.id, { enabled })
    pending.value = { ...pending.value, ...Object.fromEntries(changedIds.map((id) => [id, true])) }
    const results = await Promise.allSettled(
      targets.map((source) => onlineSourceApi.setRuleEnabled(source.id, enabled)),
    )
    const failed = targets.filter((_, index) => results[index]!.status === 'rejected')
    const next = { ...pending.value }
    for (const id of changedIds) delete next[id]
    pending.value = next
    if (failed.length) {
      for (const source of failed) patch(source.id, { enabled: !enabled })
      const reason = results.find((result) => result.status === 'rejected') as PromiseRejectedResult | undefined
      showActionError(reason?.reason, enabled ? '批量启用书源失败' : '批量停用书源失败')
    } else {
      showNotice(enabled ? `已启用 ${targets.length} 个书源` : `已停用 ${targets.length} 个书源`)
    }
    await refreshAfterMutation(version)
  }

  function setHidden(source: OnlineRule, hidden: boolean) {
    if (source.hidden === hidden) return
    return runPending(source, { hidden }, async () => {
      await onlineSourceApi.setRuleMeta(source.id, { hidden })
      showNotice(hidden ? `已隐藏 ${source.name}` : `已恢复显示 ${source.name}`)
    })
  }

  function toggleSelect(sourceId: string) {
    selected.value = selected.value.includes(sourceId)
      ? selected.value.filter((id) => id !== sourceId)
      : [...selected.value, sourceId]
  }

  function selectAll(sourceIds: string[]) {
    selected.value = [...new Set([...selected.value, ...sourceIds])]
  }

  function deselectAll(sourceIds: string[]) {
    const removed = new Set(sourceIds)
    selected.value = selected.value.filter((id) => !removed.has(id))
  }

  function clearSelection() {
    selected.value = []
  }

  function openGroupDialog(sourceIds: string[]) {
    const unique = [...new Set(sourceIds)]
    const targets = sources.value.filter((source) => unique.includes(source.id))
    if (!targets.length) return
    beginAction()
    groupTargets.value = targets.map((source) => source.id)
    const first = sourceGroupName(targets[0]!)
    groupDraft.value = targets.every((source) => sourceGroupName(source) === first) ? first : ''
    groupOpen.value = true
  }

  function closeGroupDialog() {
    groupOpen.value = false
  }

  function submitGroup() {
    if (!groupDraft.value.trim()) return
    void assignGroup(groupTargets.value, groupDraft.value)
  }

  /** 「未分组」就是默认分组，批量入口只负责把它作为目标分组提交。 */
  function moveToUngrouped(sourceIds: string[]) {
    void assignGroup(sourceIds, UNGROUPED)
  }

  /** 批量分组只提交真正变化的来源；成功后才清除选择，失败整批回滚。 */
  async function assignGroup(sourceIds: string[], value: string) {
    const group = value.trim() || UNGROUPED
    const targets = sources.value.filter((source) => sourceIds.includes(source.id))
    const changed = targets.filter((source) => sourceGroupName(source) !== group)
    if (!changed.length) {
      groupOpen.value = false
      showNotice(group === UNGROUPED ? '所选书源已在未分组' : `所选书源已在分组 ${group}`)
      return
    }
    groupOpen.value = false
    beginAction()
    const version = mutationVersion
    const stored = groupStorageName(group)
    const previous = new Map(changed.map((source) => [source.id, source.group ?? '']))
    for (const source of changed) patch(source.id, { group: stored })
    pending.value = {
      ...pending.value,
      ...Object.fromEntries(changed.map((source) => [source.id, true])),
    }
    let succeeded = false
    try {
      await onlineSourceApi.setRuleGroup(
        changed.map((source) => source.id),
        stored,
      )
      succeeded = true
      clearSelection()
      if (group === UNGROUPED) {
        showNotice(
          changed.length === 1 ? `已将 ${changed[0]!.name} 移到未分组` : `已将 ${changed.length} 个书源移到未分组`,
        )
      } else if (changed.length === 1) {
        showNotice(`已将 ${changed[0]!.name} 分组到 ${group}`)
      } else {
        showNotice(`已将 ${changed.length} 个书源分组到 ${group}`)
      }
    } catch (cause) {
      for (const [sourceId, previousGroup] of previous) patch(sourceId, { group: previousGroup })
      showActionError(cause, '更新书源分组失败')
    } finally {
      const next = { ...pending.value }
      for (const source of changed) delete next[source.id]
      pending.value = next
      if (succeeded) await refreshAfterMutation(version)
    }
  }

  function openImport() {
    importOpen.value = true
    importErrors.value = []
  }

  function closeImport() {
    if (importing.value) return
    importOpen.value = false
    importErrors.value = []
  }

  async function changeBatchFiles(event: Event) {
    const input = event.target as HTMLInputElement
    const files = [...(input.files ?? [])]
    try {
      const contents = await Promise.all(files.map((file) => file.text()))
      batchDraft.value = combineRuleFiles([batchDraft.value, ...contents])
      importErrors.value = []
    } catch {
      importErrors.value = ['文件或已有草稿包含无效 JSON']
    }
    input.value = ''
  }

  async function importRules() {
    if (importing.value) return false
    importErrors.value = []
    importing.value = true
    beginAction()
    try {
      const batch = parseRuleDrafts(batchDraft.value)
      if (!batch.rules.length) throw new Error('请粘贴至少一条规则，或选择 JSON 文件')
      await onlineSourceApi.importRules(batch)
      showNotice(`已导入 ${batch.rules.length} 条规则`)
      batchDraft.value = ''
      importOpen.value = false
      await load(true)
      return true
    } catch (cause) {
      importErrors.value = [getApiErrorMessage(cause, '导入书源规则失败')]
      return false
    } finally {
      importing.value = false
    }
  }

  async function exportRules() {
    if (exporting.value) return
    exporting.value = true
    beginAction()
    try {
      const data = await onlineSourceApi.exportRules()
      const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' })
      const url = URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = 'online-sources.json'
      link.click()
      URL.revokeObjectURL(url)
      showNotice(`已导出 ${data.rules.length} 条规则`)
    } catch (cause) {
      showActionError(cause, '导出书源规则失败')
    } finally {
      exporting.value = false
    }
  }

  async function openRuleEditor(source: OnlineRule) {
    if (ruleSaving.value || ruleDeleting.value) return
    ruleSource.value = source
    ruleOpen.value = true
    ruleDraft.value = ''
    ruleError.value = ''
    ruleLoading.value = true
    try {
      const detail = await onlineSourceApi.rule(source.id)
      const formatted = formatRulePayload(detail.payload)
      ruleDraft.value = formatted.text
      ruleError.value = formatted.error
    } catch (cause) {
      ruleError.value = getApiErrorMessage(cause, '读取书源规则失败')
    } finally {
      ruleLoading.value = false
    }
  }

  function closeRuleEditor() {
    if (ruleSaving.value || ruleDeleting.value) return
    ruleOpen.value = false
    ruleSource.value = null
    ruleDraft.value = ''
    ruleError.value = ''
  }

  async function saveRuleDraft() {
    const source = ruleSource.value
    if (!source || ruleSaving.value || ruleDeleting.value) return
    const draft = checkRuleDraft(ruleDraft.value, source.id)
    if (draft.error) {
      ruleError.value = draft.error
      return
    }
    ruleSaving.value = true
    ruleError.value = ''
    beginAction()
    try {
      await onlineSourceApi.saveRule(draft.payload)
      showNotice(`已保存 ${source.name} 的规则`)
      ruleOpen.value = false
      ruleSource.value = null
      await load(true)
    } catch (cause) {
      ruleError.value = getApiErrorMessage(cause, '保存书源规则失败')
    } finally {
      ruleSaving.value = false
    }
  }

  async function deleteRuleSource() {
    const source = ruleSource.value
    if (!source || ruleSaving.value || ruleDeleting.value) return
    ruleDeleting.value = true
    ruleError.value = ''
    beginAction()
    try {
      await onlineSourceApi.deleteRule(source.id)
      selected.value = selected.value.filter((id) => id !== source.id)
      showNotice(`已删除 ${source.name}`)
      ruleOpen.value = false
      ruleSource.value = null
      await load(true)
    } catch (cause) {
      ruleError.value = getApiErrorMessage(cause, '删除书源失败')
    } finally {
      ruleDeleting.value = false
    }
  }

  onMounted(() => void load())

  return {
    sources,
    loading,
    loadError,
    notice,
    actionError,
    pending,
    selected,
    groupOpen,
    groupDraft,
    groupTargets,
    groupOptions,
    importOpen,
    batchDraft,
    importing,
    importErrors,
    exporting,
    load,
    openImport,
    closeImport,
    changeBatchFiles,
    importRules,
    exportRules,
    setEnabled,
    setEnabledMany,
    setHidden,
    toggleSelect,
    selectAll,
    deselectAll,
    clearSelection,
    openGroupDialog,
    closeGroupDialog,
    submitGroup,
    moveToUngrouped,
    ruleOpen,
    ruleSource,
    ruleDraft,
    ruleLoading,
    ruleSaving,
    ruleDeleting,
    ruleError,
    openRuleEditor,
    closeRuleEditor,
    saveRuleDraft,
    deleteRuleSource,
  }
}
