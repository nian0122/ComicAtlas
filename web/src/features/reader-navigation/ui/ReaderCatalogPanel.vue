<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { RecycleScroller } from 'vue-virtual-scroller'
import type { ReaderCatalogChapter } from '@/features/reader-navigation'
import { chapterDisplayTitle } from '@/entities/chapter'
import { AppDialog } from '@/shared/ui/dialog'
import { AppSearch } from '@/shared/ui/search'
import { ReadingIcon } from '@/shared/ui/reading'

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
const panelHeight = computed(() => 126 + Math.max(1, Math.min(filtered.value.length, 8)) * 52)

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
  <AppDialog
    scope="reading"
    layout="panel"
    :open="open"
    title="目录"
    :style="{ height: `${panelHeight}px` }"
    @close="emit('close')"
  >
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
        :item-size="52"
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
            <span class="reader-chapter-mark" aria-hidden="true">
              <ReadingIcon v-if="item.id === currentId" name="check" :size="15" />
              <i v-else />
            </span>
            <span class="reader-chapter-no">第 {{ String(item.globalOrder).padStart(3, '0') }} 话</span>
            <span class="reader-chapter-name">{{ chapterDisplayTitle(item.title) }}</span>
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
  margin: 12px 16px;
}
.reader-catalog-list {
  flex: 1;
  min-height: 0;
  padding: 0 8px 8px;
  overscroll-behavior: contain;
}
.reader-chapter-row {
  display: flex;
  align-items: center;
  gap: 10px;
  width: calc(100% - 4px);
  height: 52px;
  margin: 0 2px;
  padding: 0 12px;
  color: #f2f0ec;
  background: none;
  border: 0;
  border-radius: 12px;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.reader-chapter-row:hover {
  background: rgba(255, 255, 255, 0.07);
}
.reader-chapter-row.is-current {
  background: rgba(255, 255, 255, 0.12);
}
.reader-chapter-mark {
  display: grid;
  flex: none;
  place-items: center;
  width: 18px;
  height: 18px;
  color: #f2f0ec;
}
.reader-chapter-mark i {
  width: 6px;
  height: 6px;
  border: 1px solid rgba(242, 240, 236, 0.4);
  border-radius: 999px;
}
.reader-chapter-no {
  flex: none;
  color: var(--reader-muted);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.04em;
}
.reader-chapter-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  font-size: 14px;
  font-weight: 500;
  letter-spacing: 0.02em;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.reader-catalog-empty {
  margin: 24px 20px;
  color: var(--reader-muted);
  font-size: 12px;
  line-height: 1.8;
}
.reader-chapter-row:focus-visible {
  outline: 2px solid #f2f0ec;
  outline-offset: -3px;
}
</style>
