<script setup lang="ts">
import { computed, ref, watch } from 'vue'

const props = withDefaults(defineProps<{ name: string; url?: string; size?: number }>(), { url: '', size: 40 })
const failed = ref(false)

watch(
  () => props.url,
  () => {
    failed.value = false
  },
)

const letter = computed(() => props.name.trim().charAt(0).toUpperCase() || '?')
const style = computed(() => ({ width: `${props.size}px`, height: `${props.size}px` }))
</script>

<template>
  <span class="identity-tile" :style="style" aria-hidden="true">
    <img v-if="url && !failed" :src="url" :alt="''" loading="lazy" decoding="async" @error="failed = true" />
    <span v-else class="identity-tile-letter">{{ letter }}</span>
  </span>
</template>

<style scoped>
.identity-tile {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-cover);
  background: var(--atlas-surface);
  color: var(--atlas-muted);
}
.identity-tile img {
  width: 100%;
  height: 100%;
  object-fit: contain;
  display: block;
}
.identity-tile-letter {
  font-size: 15px;
  font-weight: 700;
  line-height: 1;
  opacity: 0.72;
}
</style>
