<script setup lang="ts">
import { WorkCoverCard } from '@/shared/ui/work-cover-card'
import type { AnimeSurface } from '../model/surface'
import type { AnimeDisplayWork } from '../model/display'

const props = withDefaults(
  defineProps<{
    work: AnimeDisplayWork
    surface?: AnimeSurface
    testId: string
    ratio?: '2:3' | '3:4'
    favorite?: boolean
    favoritePending?: boolean
  }>(),
  { surface: 'reader', ratio: '2:3', favorite: false, favoritePending: false },
)
const emit = defineEmits<{ open: [work: AnimeDisplayWork]; toggleFavorite: [work: AnimeDisplayWork] }>()
</script>

<template>
  <div class="anime-poster" :class="`anime-poster--${props.surface}`">
    <WorkCoverCard
      :item="props.work"
      :cover="props.work.cover"
      :metadata="props.work.type ? [props.work.type] : []"
      :test-id="props.testId"
      :open-label="`打开《${props.work.title}》`"
      :surface="props.surface"
      :cover-ratio="props.ratio"
      cover-fit="contain"
      :favorite="props.favorite"
      :pending="props.favoritePending"
      favorite-icon="heart"
      @open="emit('open', $event)"
      @toggle-favorite="emit('toggleFavorite', $event)"
    />
  </div>
</template>

<style scoped>
.anime-poster {
  height: 100%;
  min-width: 0;
}
/* 灯箱只改封面承载面：点击、焦点、标题、元信息与阅读端书架共用 WorkCoverCard。 */
.anime-poster :deep(.work-cover-image) {
  padding: 8px;
  background: var(--atlas-bg);
  box-sizing: border-box;
}
.anime-poster--reader :deep(.work-cover-image) {
  padding: 10px;
  border-color: var(--atlas-text);
  border-radius: 0;
}
/* 动漫卡片收藏心形常驻低对比可见：已收藏实心高亮，触控设备始终可点。 */
.anime-poster :deep(.work-cover-card .work-cover-favorite:not(.is-active)) {
  opacity: 0.55;
}
.anime-poster :deep(.work-cover-card .work-cover-favorite:not(.is-active):hover),
.anime-poster :deep(.work-cover-card .work-cover-favorite:not(.is-active):focus-visible) {
  opacity: 1;
}
.anime-poster :deep(.work-cover-card .work-cover-favorite.is-active) {
  opacity: 1;
}
.anime-poster--management :deep(.work-cover-image) {
  padding: 8px;
}
@media (max-width: 899px) {
  .anime-poster--reader :deep(.work-cover-image) {
    padding: 7px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .anime-poster :deep(.work-cover-image) {
    transition: none;
  }
}
</style>
