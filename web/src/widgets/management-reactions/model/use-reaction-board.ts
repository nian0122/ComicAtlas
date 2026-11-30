import { computed, reactive, ref, watch } from 'vue'
import { reactionKey, type ManagedReaction, type ReactionTarget } from '@/entities/managed-reaction'
import { allLoadedSelected as allLoadedRows, refreshSelectedRows, selectLoaded, toggleSelection } from './selection'
import { recyclableDislikes } from './recycle'
import { useManagedReactionFeed, type ReactionFilters } from './use-managed-reactions'

export interface ReactionBoardCounts {
  total: number | null
  loading: boolean
  failed: boolean
  /** 当前是否仍是本地收藏的默认口径：喜欢 + 漫画、未包含回收内容。 */
  defaultScope: boolean
}

export interface FilterRecycle {
  available: boolean
  unit: string
}

/** 本地收藏账本：默认喜欢 + 漫画，一份筛选、一列表、一个跨页选集与统一的批量口径。 */
export function useReactionBoard(props: { revision: number }) {
  const query = reactive<ReactionFilters>({
    targetType: 'comic',
    mediaType: '',
    value: 'like',
    includeTrashed: false,
    oldest: false,
  })
  const selected = ref<ReactionTarget[]>([]),
    error = ref(''),
    notice = ref(''),
    confirmOpen = ref(false),
    confirmMode = ref<'edit' | 'clear'>('edit'),
    confirmItems = ref<ReactionTarget[]>([])
  const feed = useManagedReactionFeed({
    filters: query,
    onLoaded: (rows) => {
      selected.value = refreshSelectedRows(selected.value, rows)
    },
  })
  const selectedKeys = computed(() => new Set(selected.value.map(reactionKey)))
  const selectedDislikes = computed(() => recyclableDislikes(selected.value))
  const commandOpen = computed(() => selected.value.length > 0)
  const hasFilters = computed(
    () =>
      query.targetType !== 'comic' ||
      query.value !== 'like' ||
      Boolean(query.mediaType) ||
      query.includeTrashed ||
      query.oldest,
  )
  const counts = computed<ReactionBoardCounts>(() => ({
    total: feed.hasLoaded.value ? feed.total.value : null,
    loading: feed.loading.value,
    failed: feed.listFailed.value,
    defaultScope: query.targetType === 'comic' && query.value === 'like' && !query.mediaType && !query.includeTrashed,
  }))
  const allLoadedSelected = computed(() => allLoadedRows(selected.value, feed.rows.value))
  const canEdit = computed(
    () =>
      !feed.listFailed.value &&
      !feed.loading.value &&
      selected.value.length > 0 &&
      selected.value.every((item) => item.canChange),
  )
  /**
   * 整批回收只在“当前列表就是不喜欢范围”时出现：
   * 标记值等于不喜欢，且对象类型是章节或媒体，不混入回收内容。
   */
  const filterRecycle = computed<FilterRecycle>(() => {
    const unit = query.targetType === 'chapter' ? '章节' : query.targetType === 'media' ? '媒体' : ''
    return {
      available:
        query.value === 'dislike' &&
        Boolean(unit) &&
        !query.includeTrashed &&
        feed.hasLoaded.value &&
        feed.total.value > 0,
      unit,
    }
  })
  function toggle(row: ManagedReaction) {
    const result = toggleSelection(selected.value, row)
    selected.value = result.selected
    error.value = result.error
  }
  function selectAllLoaded() {
    const result = selectLoaded(selected.value, feed.rows.value)
    selected.value = result.selected
    error.value = result.error
  }
  function applyFilters() {
    if (query.targetType !== 'media') query.mediaType = ''
    selected.value = []
    error.value = ''
    notice.value = ''
    feed.reset()
    void feed.load()
  }
  function clearFilters() {
    query.targetType = 'comic'
    query.mediaType = ''
    query.value = 'like'
    query.includeTrashed = false
    query.oldest = false
    applyFilters()
  }
  function openConfirm(mode: 'edit' | 'clear') {
    if (!canEdit.value || feed.loading.value) return
    confirmMode.value = mode
    confirmItems.value = selected.value.map((item) => ({ ...item }))
    confirmOpen.value = true
  }
  function edit() {
    openConfirm('edit')
  }
  function clear() {
    openConfirm('clear')
  }
  function saved(count: number) {
    confirmOpen.value = false
    notice.value =
      confirmMode.value === 'clear'
        ? `已清除 ${count} 项标记，未修改媒体文件。`
        : `已保存 ${count} 项标记，未修改媒体文件。`
    void feed.load()
  }
  watch(
    () => props.revision,
    () => void feed.load(),
    { immediate: true },
  )
  return {
    query,
    feed,
    selected,
    selectedKeys,
    selectedDislikes,
    commandOpen,
    hasFilters,
    counts,
    allLoadedSelected,
    canEdit,
    filterRecycle,
    error,
    notice,
    confirmOpen,
    confirmMode,
    confirmItems,
    toggle,
    selectAllLoaded,
    applyFilters,
    clearFilters,
    edit,
    clear,
    saved,
  }
}
