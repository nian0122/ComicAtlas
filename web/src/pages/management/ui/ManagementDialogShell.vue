<script setup lang="ts">
import { AppDialog } from '@/shared/ui/dialog'
import { ManagementIcon } from '@/shared/ui/management'

withDefaults(
  defineProps<{
    open: boolean
    title: string
    placement?: 'center' | 'right'
    busy: boolean
    error: string
    submitLabel: string
    busyLabel?: string
    disabled?: boolean
    danger?: boolean
  }>(),
  { placement: 'center', busyLabel: '正在提交…', disabled: false, danger: false },
)
const emit = defineEmits<{ close: []; submit: [] }>()
</script>

<template>
  <AppDialog :placement="placement" :open="open" :title="title" :busy="busy" @close="emit('close')">
    <form @submit.prevent="emit('submit')">
      <p v-if="error" class="mw-error" role="alert">{{ error }}</p>
      <slot />
      <footer class="mw-dialog-footer">
        <button type="button" class="mw-button" :disabled="busy" @click="emit('close')">取消</button>
        <button
          type="submit"
          :class="['mw-button', danger ? 'mw-button-danger' : 'mw-button-primary']"
          :disabled="busy || disabled"
        >
          <ManagementIcon v-if="busy" name="loading" class="mw-spin" :size="14" />{{ busy ? busyLabel : submitLabel }}
        </button>
      </footer>
    </form>
  </AppDialog>
</template>
