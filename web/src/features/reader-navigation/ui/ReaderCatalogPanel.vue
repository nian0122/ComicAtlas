<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { RecycleScroller } from 'vue-virtual-scroller'
import type { ReaderCatalogChapter } from '@/features/reader-navigation'
import { chapterDisplayTitle } from '@/entities/chapter'
import { AppDialog } from '@/shared/ui/dialog'
import { AppSearch } from '@/shared/ui/search'

const props = defineProps<{
  open: boolean
  chapters: ReaderCatalogChapter[]
  currentId: string
  unavailable?: boolean
}>()
const emit = defineEmits<{ close: []; select: [id: string] }>()
const keyword = ref('')
const scroller = ref<{
  scrollToItem: (index: number, options?: { align?: 'start' | 'center' | 'end' | 'nearest' }) => void
}>()

const filtered = computed(() => {
  const query = keyword.value.trim()
  if (!query) return props.chapters
  return props.chapters.filter(
    (chapter) => chapter.title.includes(query) || `第 ${chapter.globalOrder} 话`.includes(query),
  )
})
const currentOrder = computed(() => props.chapters.find((chapter) => chapter.id === props.currentId)?.globalOrder ?? 0)

async function locate() {
  await nextTick()
  requestAnimationFrame(() =>
    requestAnimationFrame(() => {
      const index = filtered.value.findIndex((chapter) => chapter.id === props.currentId)
      if (index >= 0) scroller.value?.scrollToItem(index, { align: 'center' })
    }),
  )
}

watch(
  () => props.open,
  (open) => {
    if (open) {
      keyword.value = ''
      void locate()
    }
  },
)
</script>
<template>
  <AppDialog scope="reading" layout="sheet" :open="open" title="目录" @close="emit('close')">
    <template v-if="!unavailable && chapters.length" #meta>第 {{ currentOrder }} / {{ chapters.length }} 话</template>
    <div class="reader-catalog">
      <AppSearch v-model="keyword" class="reader-catalog-search" label="搜索章节" placeholder="搜索章节" />
      <RecycleScroller
        v-if="filtered.length"
        ref="scroller"
        class="reader-catalog-list"
        :items="filtered"
        :data-total="chapters.length"
        key-field="id"
        :item-size="56"
        :buffer="160"
      >
        <template #default="{ item }">
          <button
            type="button"
            class="reader-chapter-row"
            :class="{ 'is-current': item.id === currentId }"
            :aria-current="item.id === currentId ? 'page' : undefined"
            @click="emit('select', item.id)"
          >
            <span class="reader-chapter-no">第 {{ String(item.globalOrder).padStart(3, '0') }} 话</span>
            <span class="reader-chapter-name">{{ chapterDisplayTitle(item.title) }}</span>
            <span v-if="item.id === currentId" class="reader-chapter-state">在读</span>
          </button>
        </template>
      </RecycleScroller>
      <p v-else class="reader-catalog-empty">
        {{ unavailable || !chapters.length ? '章节目录暂不可用，请返回作品详情重试。' : '没有匹配的章节' }}
      </p>
    </div>
  </AppDialog>
</template>
<style scoped>
.reader-catalog {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
}
.reader-catalog-search {
  width: auto;
  margin: 16px 20px;
}
.reader-catalog-list {
  flex: 1;
  min-height: 0;
  overscroll-behavior: contain;
}
.reader-chapter-row {
  display: grid;
  grid-template-columns: 76px 1fr auto;
  align-items: center;
  gap: 12px;
  width: 100%;
  height: 56px;
  padding: 0 20px;
  color: #cfcbc4;
  background: none;
  border: 0;
  border-bottom: 1px solid rgba(255, 255, 255, 0.04);
  border-left: 2px solid transparent;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.reader-chapter-row:hover {
  background: rgba(255, 255, 255, 0.03);
}
.reader-chapter-row.is-current {
  background: rgba(255, 255, 255, 0.06);
  border-left-color: #f2f0ec;
}
.reader-chapter-no {
  color: #8e8b86;
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.04em;
}
.reader-chapter-name {
  overflow: hidden;
  font-size: 13px;
  letter-spacing: 0.06em;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.reader-chapter-row.is-current .reader-chapter-name {
  color: #f2f0ec;
}
.reader-chapter-state {
  color: #f2f0ec;
  font-size: 11px;
  letter-spacing: 0.14em;
}
.reader-catalog-empty {
  margin: 24px 20px;
  color: #8e8b86;
  font-size: 12px;
  line-height: 1.8;
}
.reader-chapter-row:focus-visible {
  outline: 2px solid #f2f0ec;
  outline-offset: -2px;
}
</style>
