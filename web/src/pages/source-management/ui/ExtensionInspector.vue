<script setup lang="ts">
import { ref, watch } from 'vue'
import { languageLabel, type MihonSource } from '@/entities/online-source'
import { ManagementIcon, taskStageLabel } from '@/shared/ui/management'
import { IdentityTile } from '@/shared/ui/identity-tile'
import { extensionDisplayName, type ExtensionView } from '../model/extension-catalog'
import type { ExtensionTask } from '../model/use-mihon-extensions'
import SourceLoginCookieDialog from './SourceLoginCookieDialog.vue'
import SourcePreferencesDialog from './SourcePreferencesDialog.vue'

const props = defineProps<{
  extension: ExtensionView
  pending: ExtensionTask | null
  canInstall: boolean
  installHint: string
  error: string
  removing: boolean
}>()
const emit = defineEmits<{ close: []; install: []; remove: []; sources: [] }>()

const confirmingRemove = ref(false)
const preferencesSource = ref<MihonSource | null>(null)
const loginCookiesSource = ref<MihonSource | null>(null)

watch(
  () => props.extension.packageName,
  () => {
    confirmingRemove.value = false
    preferencesSource.value = null
    loginCookiesSource.value = null
  },
)

function openPreferences(source: MihonSource) {
  preferencesSource.value = source
}

function openLoginCookies(source: MihonSource) {
  loginCookiesSource.value = source
}

function submitRemove() {
  confirmingRemove.value = false
  emit('remove')
}
</script>

<template>
  <section class="extension-inspector" aria-label="扩展详情" data-testid="extension-inspector">
    <header class="inspector-head">
      <IdentityTile :name="extensionDisplayName(extension)" :url="extension.iconUrl" :size="44" />
      <div class="inspector-title">
        <h2 tabindex="-1" data-testid="extension-inspector-title">{{ extensionDisplayName(extension) }}</h2>
        <p class="inspector-package" :title="extension.packageName">{{ extension.packageName }}</p>
      </div>
      <button
        class="mw-icon-button"
        aria-label="关闭扩展详情"
        data-testid="extension-inspector-close"
        @click="emit('close')"
      >
        <ManagementIcon name="close" />
      </button>
    </header>

    <dl class="inspector-meta">
      <div>
        <dt>版本</dt>
        <dd>
          v{{ extension.versionName }} <span class="inspector-faint">（{{ extension.versionCode }}）</span>
        </dd>
      </div>
      <div v-if="extension.extensionApi">
        <dt>扩展 API</dt>
        <dd>{{ extension.extensionApi }}</dd>
      </div>
      <div v-if="extension.repositoryName">
        <dt>仓库</dt>
        <dd>{{ extension.repositoryName }}</dd>
      </div>
      <div v-else-if="extension.installed && extension.repositoryId">
        <dt>仓库</dt>
        <dd class="mw-muted">仓库已移除</dd>
      </div>
      <div>
        <dt>状态</dt>
        <dd>
          <span v-if="!extension.installed" class="mw-muted">未安装</span>
          <span v-else-if="extension.hasUpdate" class="inspector-update">可更新</span>
          <span v-else class="inspector-ok">已安装，最新版本</span>
        </dd>
      </div>
    </dl>

    <div class="inspector-actions">
      <button v-if="pending" class="mw-button mw-button-primary" disabled data-testid="extension-install-detail">
        <ManagementIcon name="loading" :size="15" class="mw-spin" />
        {{ pending.update ? '正在更新…' : '正在安装…' }}
      </button>
      <button
        v-else-if="!extension.installed"
        class="mw-button mw-button-primary"
        :disabled="!canInstall"
        :title="installHint"
        data-testid="extension-install-detail"
        @click="emit('install')"
      >
        安装扩展
      </button>
      <button
        v-else-if="extension.hasUpdate"
        class="mw-button mw-button-primary"
        :disabled="!canInstall"
        :title="installHint"
        data-testid="extension-install-detail"
        @click="emit('install')"
      >
        更新到 v{{ extension.versionName }}
      </button>
      <p v-if="pending?.stage" class="inspector-stage">{{ taskStageLabel(pending.stage) }}</p>
      <p v-if="error" class="mw-error inspector-error" role="alert">{{ error }}</p>
      <button v-if="extension.installed" class="inspector-source-link" @click="emit('sources')">
        在书源中查看这些来源<ManagementIcon name="right" :size="14" />
      </button>
    </div>

    <h3 class="inspector-section-title">
      来源 <span>{{ extension.sources.length }}</span>
    </h3>
    <p v-if="!extension.sources.length" class="mw-muted inspector-empty">扩展没有声明来源。</p>
    <ul v-else class="inspector-sources">
      <li v-for="source in extension.sources" :key="source.id">
        <span class="inspector-source-name">{{ source.name }}</span>
        <span class="inspector-source-lang">{{ languageLabel(source.language) }}</span>
        <span
          v-if="extension.installed"
          class="inspector-source-state"
          :class="{ 'is-off': !source.enabled }"
          :title="source.enabled ? '已启用' : '已停用'"
        >
          {{ source.enabled ? '已启用' : '已停用' }}
        </span>
        <button
          v-if="extension.installed"
          class="inspector-source-settings"
          type="button"
          :data-testid="`source-login-cookies-${source.id}`"
          title="导入登录 Cookie"
          @click="openLoginCookies(source)"
        >
          登录
        </button>
        <button
          v-if="extension.installed"
          class="inspector-source-settings"
          type="button"
          :data-testid="`source-settings-${source.id}`"
          @click="openPreferences(source)"
        >
          设置
        </button>
      </li>
    </ul>

    <div v-if="extension.installed" class="inspector-danger">
      <template v-if="!confirmingRemove">
        <button
          class="mw-button mw-button-danger"
          :disabled="removing"
          data-testid="extension-remove"
          @click="confirmingRemove = true"
        >
          <ManagementIcon name="trash" :size="15" />{{ removing ? '正在卸载…' : '卸载扩展' }}
        </button>
      </template>
      <div v-else class="inspector-confirm" role="alert">
        <p>卸载后，该扩展与其来源会从书源中移除，已绑定的下载目标不会删除。</p>
        <div class="inspector-confirm-actions">
          <button class="mw-button" @click="confirmingRemove = false">取消</button>
          <button class="mw-button mw-button-danger" data-testid="extension-confirm-remove" @click="submitRemove">
            确认卸载
          </button>
        </div>
      </div>
    </div>

    <p class="inspector-foot">来源的启停、隐藏与分组在「书源」标签中管理。</p>

    <SourcePreferencesDialog
      :open="preferencesSource !== null"
      :source-id="preferencesSource?.id ?? ''"
      :source-name="preferencesSource?.name ?? ''"
      @close="preferencesSource = null"
    />

    <SourceLoginCookieDialog
      :open="loginCookiesSource !== null"
      :source-id="loginCookiesSource?.id ?? ''"
      :source-name="loginCookiesSource?.name ?? ''"
      @close="loginCookiesSource = null"
    />
  </section>
</template>

<style scoped>
.extension-inspector {
  position: sticky;
  top: 0;
  max-height: 100dvh;
  overflow-y: auto;
  padding: 24px 20px 36px;
}
.inspector-head {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}
.inspector-title {
  flex: 1;
  min-width: 0;
}
.inspector-title h2 {
  margin: 0 0 4px;
  font-size: 18px;
  font-weight: 500;
  line-height: 1.35;
  overflow-wrap: anywhere;
  border-radius: 4px;
}
.inspector-title h2:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 3px;
}
.inspector-package {
  margin: 0;
  color: var(--atlas-faint);
  font-family: 'Cascadia Code', 'Consolas', monospace;
  font-size: 11px;
  line-height: 1.5;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.inspector-head .mw-icon-button {
  flex: 0 0 auto;
}
.inspector-meta {
  display: grid;
  gap: 10px;
  margin: 20px 0 0;
  padding: 14px 0 0;
  border-top: 1px solid var(--atlas-line);
}
.inspector-meta > div {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
}
.inspector-meta dt {
  color: var(--atlas-muted);
  font-size: 11px;
}
.inspector-meta dd {
  margin: 0;
  font-size: 12px;
  text-align: right;
}
.inspector-faint {
  color: var(--atlas-faint);
  font-size: 11px;
}
.inspector-update {
  color: var(--atlas-warning);
}
.inspector-ok {
  color: var(--atlas-success);
}
.inspector-actions {
  display: grid;
  gap: 8px;
  margin-top: 18px;
}
.inspector-actions .mw-button {
  width: 100%;
}
.inspector-stage {
  margin: 0;
  color: var(--atlas-warning);
  font-size: 11px;
  text-align: center;
}
.inspector-source-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  align-self: flex-start;
  min-height: 34px;
  padding: 0;
  border: 0;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 12px;
  text-decoration: underline;
  text-underline-offset: 3px;
  cursor: pointer;
}
.inspector-source-link:hover {
  color: var(--atlas-text);
}
.inspector-source-link:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
  border-radius: 4px;
}
.inspector-error {
  margin: 0;
}
.inspector-section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin: 24px 0 8px;
  padding-top: 18px;
  border-top: 1px solid var(--atlas-line);
  color: var(--atlas-muted);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
}
.inspector-section-title span {
  color: var(--atlas-faint);
  font-variant-numeric: tabular-nums;
}
.inspector-empty {
  margin: 0;
  font-size: 12px;
}
.inspector-sources {
  margin: 0;
  padding: 0;
  list-style: none;
}
.inspector-sources li {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 0;
  border-bottom: 1px solid var(--atlas-line);
  font-size: 12px;
}
.inspector-source-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.inspector-source-lang {
  flex: 0 0 auto;
  padding: 0 6px;
  border: 1px solid var(--atlas-line);
  border-radius: 999px;
  color: var(--atlas-faint);
  font-size: 11px;
  line-height: 18px;
}
.inspector-source-state {
  flex: 0 0 auto;
  color: var(--atlas-success);
  font-size: 11px;
}
.inspector-source-state.is-off {
  color: var(--atlas-faint);
}
.inspector-source-settings {
  flex: 0 0 auto;
  height: 30px;
  padding: 0 9px;
  border: 1px solid var(--atlas-line);
  border-radius: 4px;
  background: transparent;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 11px;
  cursor: pointer;
}
.inspector-source-settings:hover {
  border-color: var(--atlas-control-border-hover);
  color: var(--atlas-text);
}
.inspector-source-settings:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.inspector-danger {
  margin-top: 22px;
  padding-top: 18px;
  border-top: 1px solid var(--atlas-line);
}
.inspector-danger .mw-button {
  width: 100%;
}
.inspector-confirm {
  padding: 12px;
  border: 1px solid color-mix(in srgb, var(--atlas-error) 40%, var(--atlas-line));
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-error-surface);
}
.inspector-confirm p {
  margin: 0 0 10px;
  color: var(--atlas-text);
  font-size: 12px;
  line-height: 1.6;
}
.inspector-confirm-actions {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}
.inspector-foot {
  margin: 22px 0 0;
  color: var(--atlas-faint);
  font-size: 12px;
  line-height: 1.6;
}
@media (pointer: coarse) {
  .inspector-source-settings {
    min-height: 44px;
  }
}
</style>
