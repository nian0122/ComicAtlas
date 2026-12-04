<script setup lang="ts">
import { ref, watch } from 'vue'
import { onlineSourceApi } from '@/entities/online-source'
import { getApiErrorMessage } from '@/shared/api/http'
import { AppDialog } from '@/shared/ui/dialog'

const props = defineProps<{
  open: boolean
  sourceId: string
  sourceName: string
}>()
const emit = defineEmits<{ close: [] }>()

const cookie = ref('')
const saving = ref(false)
const clearing = ref(false)
const confirmingClear = ref(false)
const error = ref('')
const notice = ref('')
const stored = ref<{ domain: string; count: number } | null>(null)

function reset() {
  cookie.value = ''
  error.value = ''
  notice.value = ''
  stored.value = null
  confirmingClear.value = false
}

watch(
  () => props.open,
  (open) => {
    if (!open) reset()
  },
)

async function save() {
  if (saving.value) return
  const header = cookie.value.trim()
  if (!header) {
    error.value = '请粘贴登录后的 Cookie 请求头'
    return
  }
  saving.value = true
  error.value = ''
  notice.value = ''
  try {
    stored.value = await onlineSourceApi.loginCookies(props.sourceId, header)
    cookie.value = ''
    notice.value = `已保存 ${stored.value.count} 个 Cookie（${stored.value.domain}）`
  } catch (cause) {
    error.value = getApiErrorMessage(cause, '登录 Cookie 保存失败')
  } finally {
    saving.value = false
  }
}

async function clear() {
  if (clearing.value) return
  if (!confirmingClear.value) {
    confirmingClear.value = true
    return
  }
  clearing.value = true
  error.value = ''
  notice.value = ''
  try {
    await onlineSourceApi.clearLoginCookies(props.sourceId)
    stored.value = null
    notice.value = '已清除该来源的登录 Cookie'
  } catch (cause) {
    error.value = getApiErrorMessage(cause, '清除登录 Cookie 失败')
  } finally {
    clearing.value = false
    confirmingClear.value = false
  }
}
</script>

<template>
  <AppDialog
    :open="open"
    :title="`登录 Cookie${sourceName ? ` · ${sourceName}` : ''}`"
    size="compact"
    @close="emit('close')"
  >
    <div class="login-cookie-body" data-testid="source-login-cookie-dialog">
      <p class="login-cookie-hint">
        该方法用于必须登录才能取图的来源。请在自己的浏览器打开该来源站点并完成登录（含人机校验），然后复制
        <code>Cookie</code> 请求头粘贴到下方。
      </p>
      <ol class="login-cookie-steps">
        <li>开发者工具 → 网络（Network），刷新页面后选择任意站点请求。</li>
        <li>在请求头中找到 <code>Cookie</code>，复制它的值（不包含 <code>Cookie:</code>）。</li>
        <li>格式为 <code>name=value; name=value</code>，同一站点一次提交全部 Cookie。</li>
      </ol>
      <label class="login-cookie-label" for="login-cookie-input">Cookie 请求头</label>
      <textarea
        id="login-cookie-input"
        v-model="cookie"
        class="login-cookie-input"
        rows="4"
        spellcheck="false"
        autocomplete="off"
        placeholder="frontend=...; frontend-rmu=...; frontend-rmt=..."
        data-testid="source-login-cookie-input"
      />
      <p class="login-cookie-foot">值只写入本机扩展宿主的 Cookie 存储，不回显、不写日志；Cookie 过期后需要重新导入。</p>
      <p v-if="error" class="login-cookie-error" role="alert">{{ error }}</p>
      <p v-if="notice" class="login-cookie-notice" role="status">{{ notice }}</p>
      <button
        type="button"
        class="login-cookie-clear"
        :disabled="clearing"
        data-testid="source-login-cookie-clear"
        @click="clear()"
      >
        {{ clearing ? '正在清除…' : confirmingClear ? '确认清除登录 Cookie' : '清除已保存的登录 Cookie' }}
      </button>
    </div>
    <footer class="mw-dialog-footer">
      <button class="mw-button" type="button" @click="emit('close')">关闭</button>
      <button
        class="mw-button mw-button-primary"
        type="button"
        :disabled="saving || !cookie.trim()"
        data-testid="source-login-cookie-save"
        @click="save()"
      >
        {{ saving ? '保存中…' : '保存 Cookie' }}
      </button>
    </footer>
  </AppDialog>
</template>

<style scoped>
.login-cookie-body {
  display: grid;
  gap: 12px;
}
.login-cookie-hint,
.login-cookie-foot {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.7;
}
.login-cookie-foot {
  color: var(--atlas-faint);
  font-size: 12px;
}
.login-cookie-steps {
  display: grid;
  gap: 4px;
  margin: 0;
  padding-left: 18px;
  color: var(--atlas-faint);
  font-size: 12px;
  line-height: 1.7;
}
.login-cookie-body code {
  padding: 0 3px;
  border-radius: 3px;
  background: var(--atlas-control-fill);
  font-family: 'Cascadia Code', 'Consolas', monospace;
  font-size: 11px;
}
.login-cookie-label {
  color: var(--atlas-text);
  font-size: 12px;
  font-weight: 600;
}
.login-cookie-input {
  width: 100%;
  min-height: 88px;
  padding: 8px 9px;
  border: 1px solid var(--atlas-control-border);
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-control-fill);
  color: var(--atlas-text);
  font-family: 'Cascadia Code', 'Consolas', monospace;
  font-size: 12px;
  line-height: 1.6;
  resize: vertical;
}
.login-cookie-input:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 1px;
}
.login-cookie-error {
  margin: 0;
  color: var(--atlas-error);
  font-size: 12px;
}
.login-cookie-notice {
  margin: 0;
  color: var(--atlas-success);
  font-size: 12px;
}
.login-cookie-clear {
  justify-self: start;
  min-height: 24px;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--atlas-faint);
  font: inherit;
  font-size: 12px;
  text-decoration: underline;
  text-underline-offset: 3px;
  cursor: pointer;
}
.login-cookie-clear:disabled {
  cursor: not-allowed;
  opacity: 0.6;
}
.login-cookie-clear:hover:not(:disabled) {
  color: var(--atlas-error);
}
</style>
