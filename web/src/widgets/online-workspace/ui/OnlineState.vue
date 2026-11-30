<script setup lang="ts">
import { AppButton } from '@/shared/ui/button'
import type { OnlineSurface } from '../model/surface'
import OnlineIcon from './OnlineIcon.vue'

withDefaults(
  defineProps<{
    surface?: OnlineSurface
    loading?: boolean
    error?: boolean
    title?: string
    message?: string
    action?: string
    actionTestId?: string
    testId?: string
    icon?: 'warning' | 'library' | 'heart' | 'search'
  }>(),
  {
    surface: 'management',
    loading: false,
    error: false,
    title: '',
    message: '',
    action: '',
    actionTestId: '',
    testId: '',
    icon: undefined,
  },
)
defineEmits<{ action: [] }>()
</script>

<template>
  <div
    v-if="loading"
    :class="surface === 'reader' ? 'online-state online-state--loading' : 'mw-loading'"
    :data-testid="testId || undefined"
    role="status"
  >
    <slot>正在加载…</slot>
  </div>
  <div
    v-else
    :class="surface === 'reader' ? 'online-state online-state--empty' : 'mw-empty'"
    :data-testid="testId || undefined"
    :role="error ? 'alert' : 'status'"
  >
    <OnlineIcon :name="icon || (error ? 'warning' : 'library')" :size="surface === 'reader' ? 28 : 22" />
    <h2>{{ title }}</h2>
    <p v-if="message">{{ message }}</p>
    <AppButton
      v-if="action"
      :variant="surface === 'reader' ? 'secondary' : 'primary'"
      :data-testid="actionTestId || undefined"
      @click="$emit('action')"
    >
      {{ action }}
    </AppButton>
    <slot />
  </div>
</template>

<style scoped>
.online-state--loading {
  padding: 24px 0;
  color: var(--atlas-muted);
  font-size: 12px;
}
.online-state--empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 280px;
  padding: 40px 22px;
  text-align: center;
}
.online-state--empty > svg {
  margin-bottom: 18px;
  color: var(--atlas-faint);
}
.online-state--empty h2 {
  margin: 0 0 10px;
  font-family: 'Noto Serif SC', 'Songti SC', serif;
  font-size: 20px;
  font-weight: 400;
  letter-spacing: 0.06em;
}
.online-state--empty p {
  max-width: 360px;
  margin: 0 0 20px;
  color: var(--atlas-muted);
  font-size: 11.5px;
  line-height: 1.9;
}
</style>
