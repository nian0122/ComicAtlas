<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'

defineOptions({ inheritAttrs: false })
withDefaults(defineProps<{ inHeader?: boolean }>(), { inHeader: true })
const compact = ref(false)
const media = window.matchMedia('(max-width: 899px)')
function syncViewport() {
  compact.value = media.matches
}
onMounted(() => {
  syncViewport()
  media.addEventListener('change', syncViewport)
})
onBeforeUnmount(() => media.removeEventListener('change', syncViewport))
</script>

<template>
  <Teleport defer to="#reading-header-tools" :disabled="!inHeader || !compact">
    <div class="reading-tools" :class="{ 'reading-tools--inline': !inHeader }" v-bind="$attrs">
      <div v-if="$slots.default || $slots.summary || $slots.actions" class="reading-toolbar">
        <div v-if="$slots.default || $slots.summary" class="reading-toolbar-info">
          <slot />
          <Teleport defer to="#reading-header-context" :disabled="!inHeader || !compact">
            <slot name="summary" />
          </Teleport>
        </div>
        <Teleport defer to="#reading-header-actions" :disabled="!inHeader || !compact">
          <div v-if="$slots.actions" class="reading-toolbar-actions"><slot name="actions" /></div>
        </Teleport>
      </div>
      <div v-if="$slots.search" class="reading-toolbar-search"><slot name="search" :compact="compact" /></div>
    </div>
  </Teleport>
</template>

<style scoped>
.reading-tools {
  margin-bottom: 16px;
}
.reading-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 16px;
  min-height: 44px;
}
.reading-toolbar-info {
  min-width: 0;
}
.reading-toolbar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-left: auto;
}
.reading-toolbar-search:not(:empty) {
  margin-top: 12px;
}
.reading-tools--inline {
  margin-bottom: 0;
}
.reading-tools--inline .reading-toolbar {
  min-height: 0;
}
.reading-tools--inline .reading-toolbar-search:not(:empty) {
  margin-top: 0;
}
@media (max-width: 899px) {
  .reading-tools:not(.reading-tools--inline) .reading-toolbar:not(:has(.reading-toolbar-info > *)) {
    display: none;
  }
  .reading-tools:not(.reading-tools--inline) .reading-toolbar-search:not(:empty) {
    margin-top: 0;
  }
  .reading-tools:not(.reading-tools--inline) .reading-toolbar:has(.reading-toolbar-info > *) + .reading-toolbar-search {
    margin-top: 8px;
  }
}
</style>
