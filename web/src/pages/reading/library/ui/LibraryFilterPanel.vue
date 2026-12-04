<script setup lang="ts">
import { vHorizontalScroll } from '@/shared/lib/horizontal-scroll'
import type { Term } from '@/entities/comic'

const props = defineProps<{
  categories: Term[]
  tags: Term[]
  categoryId: string
  tagIds: readonly string[]
}>()
const emit = defineEmits<{ 'update:categoryId': [string]; 'update:tagIds': [readonly string[]] }>()

function toggleTag(id: string) {
  const ids = props.tagIds
  emit('update:tagIds', ids.includes(id) ? ids.filter((value) => value !== id) : [...ids, id])
}
</script>
<template>
  <div class="library-filters">
    <div v-if="categories.length" v-horizontal-scroll class="lib-rail-sec" role="group" aria-label="按分类筛选">
      <p class="lib-rail-h">分类</p>
      <button :aria-pressed="!categoryId" @click="emit('update:categoryId', '')">全部</button>
      <button
        v-for="category in categories"
        :key="category.id"
        :aria-pressed="categoryId === category.id"
        @click="emit('update:categoryId', category.id)"
      >
        {{ category.name }}
      </button>
    </div>
    <div v-if="tags.length" v-horizontal-scroll class="lib-rail-sec" role="group" aria-label="按标签筛选">
      <p class="lib-rail-h">标签</p>
      <button :aria-pressed="!tagIds.length" @click="emit('update:tagIds', [])">全部</button>
      <button
        v-for="tag in tags"
        :key="tag.id"
        :aria-pressed="tagIds.includes(tag.id)"
        :disabled="tagIds.length >= 100 && !tagIds.includes(tag.id)"
        @click="toggleTag(tag.id)"
      >
        {{ tag.name }}
      </button>
    </div>
  </div>
</template>
