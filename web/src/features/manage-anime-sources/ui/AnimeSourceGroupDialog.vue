<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { AppButton } from '@/shared/ui/button'
import { AppDialog } from '@/shared/ui/dialog'
import { ManagementCallout } from '@/shared/ui/management'
import { validateSourceGroup } from '../model/source-settings'

const props = withDefaults(
  defineProps<{
    open: boolean
    sourceName: string
    groups: string[]
    currentGroup: string
    busy: boolean
    error?: string
  }>(),
  { error: '' },
)
const emit = defineEmits<{ close: []; submit: [group: string] }>()

const draft = ref('')
const localError = ref('')
const input = ref<HTMLInputElement>()
const displayError = computed(() => localError.value || props.error)

watch(
  () => props.open,
  async (open) => {
    if (!open) return
    draft.value = props.currentGroup.trim()
    localError.value = ''
    await nextTick()
    input.value?.focus()
  },
)

function choose(group: string) {
  if (props.busy) return
  draft.value = group
  localError.value = ''
  input.value?.focus()
}

function submit() {
  if (props.busy) return
  const value = draft.value.trim()
  const invalid = validateSourceGroup(value)
  if (invalid) {
    localError.value = invalid
    input.value?.focus()
    return
  }
  localError.value = ''
  emit('submit', value)
}
</script>

<template>
  <AppDialog :open="open" title="设置来源分组" size="compact" :busy="busy" @close="emit('close')">
    <div class="anime-source-group-body" data-testid="anime-source-group-dialog">
      <p class="anime-source-group-target">
        来源：<b>{{ props.sourceName }}</b>
      </p>
      <form class="anime-source-group-form" novalidate @submit.prevent="submit">
        <label for="anime-source-group-input">分组名称</label>
        <input
          id="anime-source-group-input"
          ref="input"
          v-model="draft"
          class="anime-source-group-input"
          type="text"
          maxlength="40"
          autocomplete="off"
          placeholder="输入新分组名称，留空表示不分组"
          data-testid="anime-source-group-input"
          :disabled="busy"
          @input="localError = ''"
        />
        <p class="anime-source-group-hint">最多 40 个字符；留空表示移出分组并沿用语言分组。</p>
        <div class="anime-source-group-presets" role="group" aria-label="已有分组">
          <button
            type="button"
            class="anime-source-group-preset"
            :class="{ 'is-active': !draft.trim() }"
            :aria-pressed="!draft.trim()"
            :disabled="busy"
            data-testid="anime-source-group-none"
            @click="choose('')"
          >
            不分组
          </button>
          <button
            v-for="(group, index) in props.groups"
            :key="group"
            type="button"
            class="anime-source-group-preset"
            :class="{ 'is-active': draft.trim() === group }"
            :aria-pressed="draft.trim() === group"
            :disabled="busy"
            :data-testid="`anime-source-group-suggest-${index}`"
            @click="choose(group)"
          >
            {{ group }}
          </button>
        </div>
      </form>
      <ManagementCallout
        v-if="displayError"
        class="anime-source-group-error"
        tone="error"
        role="alert"
        data-testid="anime-source-group-error"
      >
        {{ displayError }}
      </ManagementCallout>
    </div>
    <footer class="mw-dialog-footer">
      <AppButton :disabled="busy" data-testid="anime-source-group-cancel" @click="emit('close')">取消</AppButton>
      <AppButton
        variant="primary"
        :loading="busy"
        :disabled="busy"
        data-testid="anime-source-group-submit"
        @click="submit"
      >
        {{ busy ? '正在保存…' : '保存分组' }}
      </AppButton>
    </footer>
  </AppDialog>
</template>

<style scoped>
.anime-source-group-body {
  display: grid;
  gap: 14px;
}
.anime-source-group-target {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.6;
}
.anime-source-group-target b {
  color: var(--atlas-text);
  font-weight: 600;
}
.anime-source-group-form {
  display: grid;
  gap: 9px;
  padding: 13px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-inner);
  background: var(--atlas-surface);
}
.anime-source-group-form label {
  color: var(--atlas-text);
  font-size: 12px;
  font-weight: 500;
}
.anime-source-group-input {
  width: 100%;
  height: 42px;
  padding: 0 12px;
  font-size: 13px;
}
.anime-source-group-input:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.anime-source-group-hint {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 11.5px;
  line-height: 1.7;
}
.anime-source-group-presets {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.anime-source-group-preset {
  min-height: 30px;
  padding: 0 10px;
  border: 1px solid var(--atlas-line);
  border-radius: 4px;
  background: transparent;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 11.5px;
  cursor: pointer;
}
.anime-source-group-preset:hover:not(:disabled) {
  border-color: var(--atlas-control-border-hover);
  color: var(--atlas-text);
}
.anime-source-group-preset.is-active {
  border-color: var(--atlas-accent);
  background: var(--atlas-accent-soft);
  color: var(--atlas-accent);
}
.anime-source-group-preset:disabled {
  cursor: wait;
  opacity: 0.55;
}
.anime-source-group-preset:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.anime-source-group-error {
  margin: 0;
}
@media (pointer: coarse) {
  .anime-source-group-input,
  .anime-source-group-preset,
  .anime-source-group-form .app-button {
    min-height: 44px;
  }
}
</style>
