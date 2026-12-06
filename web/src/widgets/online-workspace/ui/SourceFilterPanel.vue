<script setup lang="ts">
import { ref, watch } from 'vue'
import type {
  OnlineBrowseCategory,
  OnlineFilterChange,
  OnlineFilterState,
  OnlineSourceFilter,
} from '@/entities/online-source'
import { AppButton } from '@/shared/ui/button'
import type { OnlineSurface } from '../model/surface'
import { changesFromDraft, draftFromChanges, filterKey, type FilterDraft } from '../model/filters'
import SourceFilterField from './SourceFilterField.vue'

interface CategoryGroup {
  name: string
  items: OnlineBrowseCategory[]
}

const props = withDefaults(
  defineProps<{
    groups: CategoryGroup[]
    selected: string
    filters: OnlineSourceFilter[]
    applied: OnlineFilterChange[]
    loading: boolean
    error: string
    surface?: OnlineSurface
    /** 桌面弹窗在 open 时重置草稿；移动端内联面板挂载即打开。 */
    active?: boolean
    variant?: 'dialog' | 'inline'
  }>(),
  { surface: 'management', active: true, variant: 'dialog' },
)
const emit = defineEmits<{ close: []; apply: [categoryId: string, changes: OnlineFilterChange[]] }>()

const pending = ref(props.selected)
const draft = ref<FilterDraft>({})
const reader = () => props.surface === 'reader'

watch(
  () => [props.active, props.selected, props.applied] as const,
  ([active, selected]) => {
    if (!active) return
    pending.value = selected
    draft.value = draftFromChanges(props.applied)
  },
  { immediate: true, deep: true },
)

function apply() {
  emit('apply', pending.value, changesFromDraft(props.filters, draft.value))
  emit('close')
}

function reset() {
  pending.value = ''
  draft.value = {}
}

function updateField(positions: number[], value: OnlineFilterState | null) {
  const key = filterKey(positions)
  const next = { ...draft.value }
  if (value === null) delete next[key]
  else next[key] = value
  draft.value = next
}
</script>

<template>
  <div
    class="filter-panel"
    :class="[reader() ? 'filter-panel--reader' : '', variant === 'inline' ? 'filter-panel--inline' : '']"
    data-testid="source-filter-panel"
  >
    <p v-if="loading" class="filter-hint" role="status">正在读取来源筛选…</p>
    <p v-if="error" class="filter-error" role="alert">{{ error }}</p>

    <section v-if="groups.length" class="filter-section">
      <h3>分类</h3>
      <p class="filter-hint">选择分类会替换当前栏目；清除分类后回到栏目浏览。</p>
      <div v-for="group in groups" :key="group.name" class="filter-category-group">
        <h4 v-if="group.name">{{ group.name }}</h4>
        <div class="filter-options">
          <button
            v-for="category in group.items"
            :key="category.id"
            type="button"
            class="filter-option"
            :class="{ 'is-active': pending === category.id }"
            :aria-pressed="pending === category.id"
            :data-testid="`browse-category-${category.id}`"
            @click="pending = category.id"
          >
            <span>{{ category.title }}</span>
            <span class="filter-count">{{ category.count }}</span>
          </button>
        </div>
      </div>
    </section>

    <section v-if="filters.length" class="filter-section">
      <SourceFilterField
        v-for="(filter, index) in filters"
        :key="index"
        :filter="filter"
        :positions="[index]"
        :draft="draft"
        @update="updateField"
      />
    </section>

    <footer class="filter-actions">
      <AppButton variant="secondary" data-testid="browse-filter-clear" @click="reset">重置</AppButton>
      <AppButton variant="primary" data-testid="browse-filter-apply" @click="apply">应用</AppButton>
    </footer>
  </div>
</template>

<style scoped>
.filter-panel {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.filter-section {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.filter-section + .filter-section {
  padding-top: 14px;
  border-top: 1px solid var(--atlas-line);
}
.filter-section > h3 {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
}
.filter-hint {
  margin: 0;
  color: var(--atlas-faint);
  font-size: 12px;
  line-height: 1.6;
}
.filter-error {
  margin: 0;
  color: var(--atlas-error);
  font-size: 12px;
}
.filter-options {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px;
}
.filter-category-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.filter-category-group h4 {
  margin: 4px 0 0;
  color: var(--atlas-faint);
  font-size: 11px;
  font-weight: 400;
}
.filter-option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  min-height: 34px;
  padding: 6px 10px;
  border: 1px solid var(--atlas-control-border);
  border-radius: 6px;
  background: var(--atlas-control-fill);
  color: var(--atlas-text);
  font: inherit;
  font-size: 12px;
  text-align: left;
  cursor: pointer;
}
.filter-option:hover {
  border-color: var(--atlas-control-border-hover);
}
.filter-option.is-active {
  border-color: var(--atlas-accent);
  background: var(--atlas-selected);
}
.filter-option:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.filter-count {
  color: var(--atlas-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.filter-actions {
  position: sticky;
  bottom: calc(-1 * var(--atlas-space-6));
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin: 0 calc(-1 * var(--atlas-space-6)) calc(-1 * var(--atlas-space-6));
  padding: 14px var(--atlas-space-6);
  border-top: 1px solid var(--atlas-line);
  background: var(--atlas-raised);
}
.filter-panel--reader {
  /* 阅读端弹窗里的分段、排序与复选行同样按触屏命中区提升。 */
  --filter-touch-target: 44px;
}
.filter-panel--reader .filter-option {
  min-height: 44px;
  border-radius: 0;
}
/* 扩展筛选可能长达数百项，操作栏在任何宽度都贴在弹窗底部，避免滚到底才能提交。 */
.filter-panel--reader .filter-actions {
  position: sticky;
  bottom: -22px;
  z-index: 1;
  margin: 14px -22px -22px;
  padding: 12px 22px;
  border-top: 1px solid var(--atlas-line);
  background: var(--atlas-raised);
}
@media (max-width: 599px) {
  .filter-panel--reader .filter-actions {
    bottom: -18px;
    margin: 14px -18px -18px;
    padding: 12px 18px;
  }
}
@media (max-width: 560px) {
  .filter-options {
    grid-template-columns: 1fr;
  }
}
/* 内联面板是吸顶工具条的一部分：留在纸面上，不叠弹窗的抬升底色。 */
.filter-panel--inline {
  gap: 14px;
  padding: 14px 0 0;
}
.filter-panel--inline.filter-panel--reader .filter-option {
  border-radius: 4px;
}
.filter-panel--inline.filter-panel--reader .filter-actions {
  bottom: 0;
  margin: 0;
  padding: 12px 0 max(12px, env(safe-area-inset-bottom));
  background: var(--atlas-bg);
}
.filter-panel--inline .filter-actions .app-button {
  min-height: 44px;
}
.filter-panel--inline :deep(.filter-field .app-select-trigger),
.filter-panel--inline :deep(.filter-field input:not([type='checkbox']):not([type='radio'])) {
  min-height: 44px;
}
</style>
