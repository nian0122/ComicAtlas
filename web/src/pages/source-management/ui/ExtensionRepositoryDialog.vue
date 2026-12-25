<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import type { MihonRepository } from '@/entities/online-source'
import { AppButton } from '@/shared/ui/button'
import { AppDialog } from '@/shared/ui/dialog'
import { IdentityTile } from '@/shared/ui/identity-tile'
import { ManagementCallout } from '@/shared/ui/management'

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
          class="repository-input"
          type="url"
          inputmode="url"
          autocomplete="off"
          placeholder="https://example.com/repo/index.pb"
          data-testid="repository-url"
          :disabled="Boolean(busy)"
        />
        <p class="repository-hint">
          支持 repo.json、index.min.json、index.pb 或 index.json，只接受 HTTPS；仓库必须提供签名指纹。
        </p>
        <AppButton
          type="submit"
          variant="primary"
          :loading="busy === 'add'"
          :disabled="Boolean(busy) || !url.trim()"
          data-testid="repository-add"
        >
          {{ busy === 'add' ? '正在添加…' : '添加仓库' }}
        </AppButton>
      </form>

      <ManagementCallout v-if="error" tone="error" role="alert" data-testid="repository-error">
        {{ error }}
      </ManagementCallout>

      <p v-if="!repositories.length" class="repository-empty">还没有扩展仓库。添加后即可浏览和安装其中的扩展。</p>
      <ul v-else class="mw-repo-ledger repository-list" aria-label="扩展仓库列表">
        <li
          v-for="repository in repositories"
          :key="repository.id"
          class="mw-repo-row repository-row"
          :data-testid="`repository-row-${repository.id}`"
        >
          <IdentityTile :name="repository.name || repository.url" :size="36" />
          <div class="mw-repo-copy">
            <strong>{{ repository.name || repository.url }}</strong>
            <span class="mw-repo-url repository-url">{{ repository.url }}</span>
            <span v-if="repository.error" class="mw-repo-state is-error" role="alert">{{ repository.error }}</span>
            <span v-else-if="!repository.confirmed" class="mw-repo-state is-warning">签名指纹待确认</span>
            <span v-else class="mw-repo-state">签名已确认</span>
          </div>
          <div class="mw-repo-actions repository-actions">
            <template v-if="confirming !== repository.id">
              <AppButton size="sm" variant="danger" :disabled="Boolean(busy)" @click="confirming = repository.id">
                移除
              </AppButton>
            </template>
            <template v-else>
              <AppButton size="sm" :disabled="Boolean(busy)" @click="confirming = ''">取消</AppButton>
              <AppButton
                size="sm"
                variant="danger"
                :loading="busy === repository.id"
                :disabled="Boolean(busy)"
                :data-testid="`repository-remove-${repository.id}`"
                @click="emit('remove', repository)"
              >
                {{ busy === repository.id ? '正在移除…' : '确认移除' }}
              </AppButton>
            </template>
          </div>
        </li>
      </ul>
      <p class="repository-foot">移除仓库不会卸载已安装扩展；已安装扩展仍可继续使用。</p>
    </div>
    <footer class="mw-dialog-footer">
      <AppButton :disabled="Boolean(busy)" @click="emit('close')">关闭</AppButton>
    </footer>
  </AppDialog>
</template>

<style scoped>
.repository-body {
  display: grid;
  gap: 14px;
  min-width: 0;
}
.repository-add {
  display: grid;
  gap: 9px;
  padding: 13px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-inner);
  background: var(--atlas-surface);
}
.repository-add label {
  color: var(--atlas-text);
  font-size: 12px;
  font-weight: 500;
}
.repository-input {
  width: 100%;
  height: 42px;
  font-size: 13px;
}
.repository-add .app-button {
  justify-self: start;
}
.repository-hint,
.repository-foot {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 11.5px;
  line-height: 1.7;
}
.repository-foot {
  color: var(--atlas-faint);
}
.repository-empty {
  margin: 0;
  padding: 20px 12px;
  border: 1px dashed var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.7;
  text-align: center;
}
.repository-list {
  min-width: 0;
}
.repository-url {
  overflow-wrap: anywhere;
}
.mw-repo-state.is-warning {
  color: var(--atlas-warning);
}
@media (pointer: coarse) {
  .repository-input {
    min-height: 44px;
  }
}
</style>
