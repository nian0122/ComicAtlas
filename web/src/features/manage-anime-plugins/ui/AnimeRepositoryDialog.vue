<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { AppButton } from '@/shared/ui/button'
import { AppDialog } from '@/shared/ui/dialog'
import { ManagementCallout } from '@/shared/ui/management'
import { validateRepositoryUrl } from '../model/repository-url'

const props = defineProps<{
  open: boolean
  busy: boolean
  error: string
}>()
const emit = defineEmits<{ close: []; add: [url: string] }>()

const url = ref('')
const input = ref<HTMLInputElement>()
const localError = ref('')
const displayError = computed(() => localError.value || props.error)

watch(
  () => props.open,
  async (open) => {
    if (!open) return
    url.value = ''
    localError.value = ''
    await nextTick()
    input.value?.focus()
  },
)

function submit() {
  if (props.busy) return
  const value = url.value.trim()
  const invalid = validateRepositoryUrl(value)
  if (invalid) {
    localError.value = invalid
    input.value?.focus()
    return
  }
  localError.value = ''
  emit('add', value)
}
</script>

<template>
  <AppDialog :open="open" title="添加动漫仓库" size="compact" :busy="busy" @close="emit('close')">
    <div class="anime-repository-body" data-testid="anime-repository-dialog">
      <form class="anime-repository-add" novalidate @submit.prevent="submit">
        <label for="anime-repository-url">仓库地址</label>
        <input
          id="anime-repository-url"
          ref="input"
          v-model="url"
          class="anime-repository-input"
          type="url"
          inputmode="url"
          autocomplete="off"
          placeholder="https://example.com/repository.json"
          data-testid="anime-repository-url"
          :disabled="busy"
          @input="localError = ''"
        />
        <p class="anime-repository-hint">
          支持 CloudStream 插件仓库地址（HTTPS，最多 2048 个字符），且不能包含用户名、密码、查询参数或片段。
        </p>
        <AppButton
          type="submit"
          variant="primary"
          :loading="busy"
          :disabled="busy || !url.trim()"
          data-testid="anime-repository-submit"
        >
          {{ busy ? '正在添加…' : '添加仓库' }}
        </AppButton>
      </form>

      <ManagementCallout v-if="displayError" tone="error" role="alert" data-testid="anime-repository-error">
        {{ displayError }}
      </ManagementCallout>
    </div>
    <footer class="mw-dialog-footer">
      <AppButton :disabled="busy" data-testid="anime-repository-close" @click="emit('close')">关闭</AppButton>
    </footer>
  </AppDialog>
</template>

<style scoped>
.anime-repository-body {
  display: grid;
  gap: 16px;
}
.anime-repository-add {
  display: grid;
  gap: 9px;
  padding: 13px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-inner);
  background: var(--atlas-surface);
}
.anime-repository-add label {
  color: var(--atlas-text);
  font-size: 12px;
  font-weight: 500;
}
.anime-repository-input {
  width: 100%;
  height: 42px;
  padding: 0 12px;
  font-size: 13px;
}
.anime-repository-input:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.anime-repository-add .app-button {
  justify-self: start;
}
.anime-repository-hint {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 11.5px;
  line-height: 1.7;
}
@media (pointer: coarse) {
  .anime-repository-input,
  .anime-repository-add .app-button {
    min-height: 44px;
  }
}
</style>
