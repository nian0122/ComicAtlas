<script setup lang="ts">
import { computed } from 'vue'
import { AppButton } from '@/shared/ui/button'
import { ManagementIcon } from '@/shared/ui/management'
import { ReadingIcon } from '@/shared/ui/reading'
import type { AnimeSurface } from '../model/surface'

type StateIcon = 'library' | 'search' | 'globe' | 'video' | 'missing'
const props = withDefaults(
  defineProps<{
    surface?: AnimeSurface
    loading?: boolean
    error?: boolean
    title?: string
    message?: string
    action?: string
    testId?: string
    icon?: StateIcon
  }>(),
  {
    surface: 'management',
    loading: false,
    error: false,
    title: '',
    message: '',
    action: '',
    testId: '',
    icon: undefined,
  },
)
const emit = defineEmits<{ action: [] }>()

const stateIcon = computed<StateIcon>(() => props.icon ?? (props.error ? 'missing' : 'library'))
const readingIcon = computed(() => (stateIcon.value === 'missing' ? 'missing' : stateIcon.value))
const managementIcon = computed(() => {
  if (stateIcon.value === 'missing') return 'warning'
  return stateIcon.value
})
</script>

<template>
  <div
    v-if="props.loading"
    :class="props.surface === 'reader' ? 'anime-state anime-state--loading' : 'mw-loading'"
    :data-testid="props.testId || undefined"
    role="status"
  >
    <slot>正在加载…</slot>
  </div>
  <div
    v-else
    :class="props.surface === 'reader' ? 'anime-state anime-state--empty' : 'mw-empty'"
    :data-testid="props.testId || undefined"
    :role="props.error ? 'alert' : 'status'"
  >
    <ReadingIcon v-if="props.surface === 'reader'" :name="readingIcon" :size="28" />
    <ManagementIcon v-else :name="managementIcon" :size="22" />
    <h2 v-if="props.title">{{ props.title }}</h2>
    <p v-if="props.message">{{ props.message }}</p>
    <AppButton
      v-if="props.action"
      :variant="props.surface === 'reader' ? 'secondary' : 'primary'"
      @click="emit('action')"
    >
      {{ props.action }}
    </AppButton>
    <slot />
  </div>
</template>

<style scoped>
.anime-state--loading {
  padding: 24px 0;
  color: var(--atlas-muted);
  font-size: 12px;
}
.anime-state--empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 280px;
  padding: 40px 22px;
  text-align: center;
}
.anime-state--empty > svg {
  margin-bottom: 18px;
  color: var(--atlas-faint);
}
.anime-state--empty h2 {
  margin: 0 0 10px;
  font-family: var(--reader-display-font);
  font-size: 20px;
  font-weight: 400;
  letter-spacing: 0.06em;
}
.anime-state--empty p {
  max-width: 360px;
  margin: 0 0 20px;
  color: var(--atlas-muted);
  font-size: 11.5px;
  line-height: 1.9;
}
</style>
