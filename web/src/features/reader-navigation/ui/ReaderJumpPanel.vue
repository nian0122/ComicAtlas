<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { AppDialog } from '@/shared/ui/dialog'
import { AppButton } from '@/shared/ui/button'

const props = defineProps<{ open: boolean; page: number; total: number }>()
const emit = defineEmits<{ close: []; seek: [page: number] }>()
const value = ref('')
const error = ref('')
const input = ref<HTMLInputElement>()

watch(
  () => props.open,
  async (open) => {
    if (!open) return
    value.value = String(props.page)
    error.value = ''
    await nextTick()
    // 原生 dialog 的 showModal 会先把焦点交给关闭按钮；等它完成后再落到页码。
    requestAnimationFrame(() => {
      if (!props.open) return
      input.value?.focus()
      input.value?.select()
    })
  },
)

function submit() {
  const page = Number(value.value)
  if (!Number.isInteger(page) || page < 1 || page > props.total) {
    error.value = `请输入 1–${props.total} 的页码`
    return
  }
  emit('seek', page)
  emit('close')
}
</script>
<template>
  <AppDialog scope="reading" layout="sheet" :open="open" title="跳转页码" @close="emit('close')">
    <form class="reader-jump" @submit.prevent="submit">
      <label class="reader-jump-label" for="reader-jump-input">页码</label>
      <div class="reader-jump-row">
        <input
          id="reader-jump-input"
          ref="input"
          v-model="value"
          class="reader-jump-input"
          type="number"
          inputmode="numeric"
          min="1"
          :max="total"
          autocomplete="off"
          autofocus
          :aria-invalid="error ? true : undefined"
          :aria-describedby="error ? 'reader-jump-error' : undefined"
          @input="error = ''"
        />
        <span class="reader-jump-total">/ {{ total }}</span>
      </div>
      <p v-if="error" id="reader-jump-error" class="reader-jump-error" role="alert">{{ error }}</p>
      <p class="reader-jump-hint">当前第 {{ page }} 页。也可以拖动页尺，松手才跳转。</p>
      <AppButton type="submit" variant="primary" class="reader-jump-submit">跳转</AppButton>
    </form>
  </AppDialog>
</template>
<style scoped>
.reader-jump {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 16px;
  padding: 20px;
}
.reader-jump-label {
  color: var(--reader-muted);
  font-size: 12.5px;
  letter-spacing: 0.08em;
}
.reader-jump-row {
  display: flex;
  align-items: baseline;
  gap: 10px;
}
.reader-jump-input {
  width: 100%;
  min-width: 0;
  height: 46px;
  padding: 0 14px;
  color: var(--reader-bone);
  background: transparent;
  border: 1px solid color-mix(in srgb, var(--reader-bone) 12%, transparent);
  border-radius: 0;
  font: inherit;
  font-size: 18px;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.04em;
}
.reader-jump-input:focus-visible {
  outline: 2px solid var(--reader-bone);
  outline-offset: 2px;
}
.reader-jump-total {
  flex: none;
  color: var(--reader-muted);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.reader-jump-error {
  margin: 0;
  color: var(--atlas-error);
  font-size: 12px;
  line-height: 1.7;
}
.reader-jump-hint {
  margin: 0;
  color: var(--reader-muted);
  font-size: 11.5px;
  line-height: 1.7;
}
.reader-jump-submit {
  min-height: 46px;
  margin-top: 4px;
  border-radius: 0;
  font-size: 12px;
  letter-spacing: 0.1em;
}
@media (max-width: 600px) {
  .reader-jump-input {
    font-size: 18px;
  }
}
</style>
