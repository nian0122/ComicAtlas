<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { AppButton } from '@/shared/ui/button'
import { AppSearch } from '@/shared/ui/search'
import { ReadingIcon } from '@/shared/ui/reading'

const props = withDefaults(
  defineProps<{
    count: number
    query: string
    reverse: boolean
    searchOpen: boolean
    countUnit?: string
    searchPlaceholder?: string
    searchTestId?: string
    showFilter?: boolean
    filterOpen?: boolean
    filterCount?: number
    filterPanelId?: string
    searchPanelId?: string
  }>(),
  {
    countUnit: '章',
    searchPlaceholder: '搜索章节名称或序号',
    searchTestId: '',
    showFilter: false,
    filterOpen: false,
    filterCount: 0,
    filterPanelId: 'chapter-filter-panel',
    searchPanelId: 'chapter-search-panel',
  },
)
const emit = defineEmits<{
  'update:query': [value: string]
  'update:reverse': [value: boolean]
  'update:searchOpen': [value: boolean]
  'update:filterOpen': [value: boolean]
}>()
const searchInput = ref<{ focus: () => void }>()
const activeStyle = { color: 'var(--atlas-text)' }
const sortLabel = computed(() => (props.reverse ? '当前倒序，点击切换为正序' : '当前正序，点击切换为倒序'))
const filterLabel = computed(() => (props.filterCount ? `筛选章节，已应用 ${props.filterCount} 项` : '筛选章节'))

async function toggleSearch() {
  if (props.searchOpen) {
    emit('update:searchOpen', false)
    emit('update:query', '')
    return
  }
  emit('update:searchOpen', true)
  await nextTick()
  searchInput.value?.focus()
}
</script>
<template>
  <div class="chapter-toolbar-root">
    <header class="chapter-toolbar">
      <h2>
        章节目录 <small>共 {{ count }} {{ countUnit }}</small>
      </h2>
      <div class="chapter-toolbar-tools">
        <AppButton
          class="chapter-toolbar-tool"
          variant="text"
          icon-only
          :aria-label="searchOpen ? '收起章节搜索' : '展开章节搜索'"
          :title="searchOpen ? '收起章节搜索' : '展开章节搜索'"
          :aria-expanded="searchOpen"
          :aria-controls="searchOpen ? searchPanelId : undefined"
          :style="searchOpen ? activeStyle : undefined"
          @click="toggleSearch"
          ><ReadingIcon name="search" :size="18"
        /></AppButton>
        <AppButton
          class="chapter-toolbar-tool"
          variant="text"
          icon-only
          :aria-label="sortLabel"
          :title="sortLabel"
          @click="emit('update:reverse', !reverse)"
          ><ReadingIcon :name="reverse ? 'arrow-down' : 'arrow-up'" :size="18"
        /></AppButton>
        <AppButton
          v-if="showFilter"
          class="chapter-toolbar-tool"
          variant="text"
          icon-only
          :aria-label="filterLabel"
          title="筛选章节"
          :aria-expanded="filterOpen"
          :aria-controls="filterOpen ? filterPanelId : undefined"
          :style="filterOpen ? activeStyle : undefined"
          @click="emit('update:filterOpen', !filterOpen)"
          ><ReadingIcon name="filter" :size="18" /><span v-if="filterCount" class="chapter-toolbar-count">{{
            filterCount
          }}</span></AppButton
        >
      </div>
    </header>
    <div v-if="searchOpen" :id="searchPanelId" class="chapter-toolbar-search">
      <AppSearch
        ref="searchInput"
        :model-value="query"
        label="搜索章节"
        :placeholder="searchPlaceholder"
        :test-id="searchTestId"
        @update:model-value="emit('update:query', $event)"
      />
    </div>
  </div>
</template>
<style scoped>
.chapter-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.chapter-toolbar h2 {
  margin: 0;
  font-family: var(--reader-display-font);
  font-size: 20px;
  font-weight: 400;
  letter-spacing: 0.06em;
}
.chapter-toolbar h2 small {
  margin-left: 6px;
  color: var(--atlas-faint);
  font-size: 12px;
}
.chapter-toolbar-tools {
  display: flex;
  align-items: center;
  gap: 2px;
  margin-right: -10px;
}
.chapter-toolbar-tool {
  position: relative;
}
.chapter-toolbar-count {
  position: absolute;
  top: 3px;
  right: 3px;
  min-width: 14px;
  height: 14px;
  padding: 0 3px;
  border-radius: 2px;
  background: var(--atlas-text);
  color: var(--atlas-bg);
  font-size: 9px;
  line-height: 14px;
  text-align: center;
  font-variant-numeric: tabular-nums;
}
.chapter-toolbar-search {
  margin: 8px 0 4px;
}
.chapter-toolbar-search :deep(.atlas-search) {
  width: 100%;
}
</style>
