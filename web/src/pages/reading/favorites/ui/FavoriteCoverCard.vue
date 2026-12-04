<script setup lang="ts">
import type { FavoriteItem } from '@/entities/favorite'
import { WorkCoverCard } from '@/shared/ui/work-cover-card'

withDefaults(defineProps<{ item: FavoriteItem; pending?: boolean }>(), { pending: false })
defineEmits<{ toggleFavorite: [item: FavoriteItem] }>()
</script>
<template>
  <WorkCoverCard
    surface="reader"
    :favorite="true"
    :pending="pending"
    :open-label="`${item.lastReadChapterId ? '继续阅读' : '查看'}《${item.comicTitle}》${item.lastReadPageNumber ? `，上次读到第 ${item.lastReadPageNumber} 页` : ''}`"
    :item="{ title: item.comicTitle, cover: item.previewUrl || '' }"
    :metadata="item.lastReadPageNumber ? [`上次读到第 ${item.lastReadPageNumber} 页`] : []"
    :to="
      item.lastReadChapterId
        ? `/reader/${encodeURIComponent(item.lastReadChapterId)}?origin=favorites`
        : `/comic/${item.comicId}`
    "
    @toggle-favorite="$emit('toggleFavorite', item)"
  />
</template>
