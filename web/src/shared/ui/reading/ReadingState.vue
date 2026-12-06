<script setup lang="ts">
import { AppButton } from '@/shared/ui/button'
import ReadingIcon from './ReadingIcon.vue'
withDefaults(
  defineProps<{
    title?: string
    message?: string
    loading?: boolean
    error?: boolean
    action?: string
    actionVariant?: 'primary' | 'secondary'
    level?: 1 | 2
    /** 加载骨架的桌面列数；手机固定 2 列。 */
    columns?: number
  }>(),
  { title: '这里暂时还没有作品', message: '', action: '', actionVariant: 'secondary', level: 2, columns: 4 },
)
defineEmits<{ action: [] }>()
</script>
<template>
  <div
    v-if="loading"
    class="ca-skeleton-grid"
    :style="{ '--skeleton-columns': columns }"
    role="status"
    aria-busy="true"
    aria-label="正在加载作品"
  >
    <div v-for="n in 6" :key="n" />
  </div>
  <section v-else class="ca-empty" :role="error ? 'alert' : 'status'">
    <ReadingIcon :name="error ? 'missing' : 'library'" :size="34" />
    <component :is="`h${level}`">{{ title }}</component>
    <p v-if="message">{{ message }}</p>
    <AppButton v-if="action" :variant="actionVariant" @click="$emit('action')">{{ action }}</AppButton
    ><slot />
  </section>
</template>
<style scoped>
.ca-skeleton-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px 10px;
  min-height: 330px;
  padding: 24px 0;
}
@media (min-width: 900px) {
  .ca-skeleton-grid {
    grid-template-columns: repeat(var(--skeleton-columns, 4), minmax(0, 1fr));
    gap: 20px 14px;
  }
}
.ca-skeleton-grid > div {
  aspect-ratio: 2 / 3;
  background: var(--atlas-surface, #f6f6f4);
  border: 1px solid var(--atlas-line, #e7e7e2);
  animation: ca-skeleton-pulse 1400ms ease-in-out infinite;
}
.ca-skeleton-grid > div:nth-child(2n) {
  animation-delay: 120ms;
}
@media (min-width: 900px) {
  .ca-skeleton-grid > div:nth-child(2n) {
    animation-delay: 0ms;
  }
  .ca-skeleton-grid > div:nth-child(3n + 2) {
    animation-delay: 120ms;
  }
  .ca-skeleton-grid > div:nth-child(3n) {
    animation-delay: 240ms;
  }
}
@keyframes ca-skeleton-pulse {
  0%,
  100% {
    opacity: 0.55;
  }
  50% {
    opacity: 0.9;
  }
}
@media (prefers-reduced-motion: reduce) {
  .ca-skeleton-grid > div {
    animation: none;
    opacity: 0.9;
  }
}
</style>
