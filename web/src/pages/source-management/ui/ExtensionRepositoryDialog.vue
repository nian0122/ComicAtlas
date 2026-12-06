<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import type { MihonRepository } from '@/entities/online-source'
import { AppDialog } from '@/shared/ui/dialog'

const props = defineProps<{
  open: boolean
  repositories: MihonRepository[]
  busy: string
  error: string
}>()
const emit = defineEmits<{ close: []; add: [url: string]; remove: [repository: MihonRepository] }>()

const url = ref('')
const input = ref<HTMLInputElement>()
const confirming = ref('')

watch(
  () => props.open,
  async (open) => {
    if (!open) return
    url.value = ''
    confirming.value = ''
    await nextTick()
    input.value?.focus()
  },
)

function submit() {
  const value = url.value.trim()
  if (!value || props.busy) return
  emit('add', value)
  url.value = ''
}
</script>

<template>
  <AppDialog :open="open" title="扩展仓库" size="compact" :busy="Boolean(busy)" @close="emit('close')">
    <div class="repository-body" data-testid="repository-dialog">
      <form class="repository-add" @submit.prevent="submit">
        <label for="repository-url">仓库地址</label>
        <input
          id="repository-url"
          ref="input"
          v-model="url"
          type="url"
          placeholder="https://example.com/repo/repo.json"
          data-testid="repository-url"
        />
        <p class="repository-hint">支持 repo.json 或 index.min.json，只接受 HTTPS；仓库必须提供签名指纹。</p>
        <button
          class="mw-button mw-button-primary"
          :disabled="Boolean(busy) || !url.trim()"
          data-testid="repository-add"
        >
          {{ busy === 'add' ? '正在添加…' : '添加仓库' }}
        </button>
      </form>
      <p v-if="error" class="mw-error" role="alert" data-testid="repository-error">{{ error }}</p>
      <p v-if="!repositories.length" class="mw-empty">还没有扩展仓库。添加后会读取其中的扩展目录。</p>
      <ul v-else class="repository-list">
        <li
          v-for="repository in repositories"
          :key="repository.id"
          class="repository-row"
          :data-testid="`repository-row-${repository.id}`"
        >
          <div class="repository-copy">
            <strong>{{ repository.name || repository.url }}</strong>
            <span class="mw-muted">{{ repository.url }}</span>
            <span v-if="repository.error" class="mw-error">{{ repository.error }}</span>
            <span v-else-if="!repository.confirmed" class="repository-warning">签名指纹待确认</span>
          </div>
          <div class="repository-actions">
            <template v-if="confirming !== repository.id">
              <button class="mw-button mw-button-danger" :disabled="Boolean(busy)" @click="confirming = repository.id">
                移除
              </button>
            </template>
            <template v-else>
              <button class="mw-button" :disabled="Boolean(busy)" @click="confirming = ''">取消</button>
              <button
                class="mw-button mw-button-danger"
                :disabled="Boolean(busy)"
                :data-testid="`repository-remove-${repository.id}`"
                @click="emit('remove', repository)"
              >
                {{ busy === repository.id ? '正在移除…' : '确认移除' }}
              </button>
            </template>
          </div>
        </li>
      </ul>
      <p class="repository-foot">移除仓库不会卸载已安装扩展；已安装扩展仍可继续使用。</p>
    </div>
    <footer class="mw-dialog-footer">
      <button class="mw-button" :disabled="Boolean(busy)" @click="emit('close')">关闭</button>
    </footer>
  </AppDialog>
</template>

<style scoped>
.repository-body {
  display: grid;
  gap: 14px;
}
.repository-add {
  display: grid;
  gap: 8px;
}
.repository-add label {
  color: var(--atlas-muted);
  font-size: 12px;
}
.repository-add input {
  width: 100%;
  height: 34px;
  padding: 0 10px;
  font-size: 12px;
}
.repository-add input:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.repository-add .mw-button {
  justify-self: start;
}
.repository-hint,
.repository-foot {
  margin: 0;
  color: var(--atlas-faint);
  font-size: 11.5px;
  line-height: 1.6;
}
.repository-body .mw-empty {
  padding: 22px 12px;
}
.repository-list {
  display: grid;
  gap: 8px;
  margin: 0;
  padding: 0;
  list-style: none;
}
.repository-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-control);
}
.repository-copy {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}
.repository-copy strong {
  font-size: 13px;
  font-weight: 500;
  overflow-wrap: anywhere;
}
.repository-copy .mw-muted,
.repository-copy .mw-error {
  margin: 0;
  padding: 0;
  border: 0;
  background: none;
  font-size: 11.5px;
  overflow-wrap: anywhere;
}
.repository-warning {
  color: var(--atlas-warning);
  font-size: 11.5px;
}
.repository-actions {
  display: flex;
  flex: 0 0 auto;
  gap: 6px;
}
@media (pointer: coarse) {
  .repository-add input,
  .repository-actions .mw-button {
    min-height: 44px;
  }
}
</style>
