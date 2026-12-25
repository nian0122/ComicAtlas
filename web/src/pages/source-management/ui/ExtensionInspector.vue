<script setup lang="ts">
import { ref, watch } from 'vue'
import { languageLabel, type MihonSource } from '@/entities/online-source'
import { AppButton } from '@/shared/ui/button'
import { ManagementBadge, ManagementCallout, ManagementIcon, taskStageLabel } from '@/shared/ui/management'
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
      <AppButton
        variant="text"
        icon-only
        aria-label="关闭扩展详情"
        data-testid="extension-inspector-close"
        @click="emit('close')"
      >
        <ManagementIcon name="close" />
      </AppButton>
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
          <ManagementBadge v-if="!extension.installed">未安装</ManagementBadge>
          <ManagementBadge v-else-if="extension.hasUpdate" tone="warning">可更新</ManagementBadge>
          <ManagementBadge v-else tone="success">已安装，最新版本</ManagementBadge>
        </dd>
      </div>
    </dl>

    <div class="inspector-actions">
      <AppButton v-if="pending" variant="primary" loading disabled data-testid="extension-install-detail">
        {{ pending.update ? '正在更新…' : '正在安装…' }}
      </AppButton>
      <AppButton
        v-else-if="!extension.installed"
        variant="primary"
        :disabled="!canInstall"
        :title="installHint"
        data-testid="extension-install-detail"
        @click="emit('install')"
      >
        安装扩展
      </AppButton>
      <AppButton
        v-else-if="extension.hasUpdate"
        variant="primary"
        :disabled="!canInstall"
        :title="installHint"
        data-testid="extension-install-detail"
        @click="emit('install')"
      >
        更新到 v{{ extension.versionName }}
      </AppButton>
      <p v-if="pending?.stage" class="inspector-stage">{{ taskStageLabel(pending.stage) }}</p>
      <ManagementCallout v-if="error" class="inspector-error" tone="error" role="alert">
        {{ error }}
      </ManagementCallout>
      <AppButton
        v-if="extension.installed"
        size="sm"
        variant="text"
        class="inspector-source-link"
        @click="emit('sources')"
      >
        在书源中查看这些来源<ManagementIcon name="right" :size="14" />
      </AppButton>
    </div>

    <h3 class="inspector-section-title">
      来源 <span>{{ extension.sources.length }}</span>
    </h3>
    <p v-if="!extension.sources.length" class="mw-muted inspector-empty">扩展没有声明来源。</p>
    <ul v-else class="inspector-sources">
      <li v-for="source in extension.sources" :key="source.id">
        <div class="inspector-source-head">
          <span class="inspector-source-name">{{ source.name }}</span>
          <ManagementBadge :dot="false">{{ languageLabel(source.language) }}</ManagementBadge>
        </div>
        <div v-if="extension.installed" class="inspector-source-foot">
          <ManagementBadge :tone="source.enabled ? 'success' : 'neutral'">{{
            source.enabled ? '已启用' : '已停用'
          }}</ManagementBadge>
          <div class="inspector-source-actions">
            <AppButton
              size="sm"
              variant="text"
              :data-testid="`source-login-cookies-${source.id}`"
              title="导入登录 Cookie"
              @click="openLoginCookies(source)"
            >
              登录
            </AppButton>
            <AppButton size="sm" :data-testid="`source-settings-${source.id}`" @click="openPreferences(source)">
              设置
            </AppButton>
          </div>
        </div>
      </li>
    </ul>

    <div v-if="extension.installed" class="inspector-danger">
      <template v-if="!confirmingRemove">
        <AppButton
          variant="danger"
          :loading="removing"
          :disabled="removing"
          data-testid="extension-remove"
          @click="confirmingRemove = true"
        >
          <ManagementIcon v-if="!removing" name="trash" :size="15" />{{ removing ? '正在卸载…' : '卸载扩展' }}
        </AppButton>
      </template>
      <div v-else class="inspector-confirm" role="alert">
        <p>卸载后，该扩展与其来源会从书源中移除，已绑定的下载目标不会删除。</p>
        <div class="inspector-confirm-actions">
          <AppButton size="sm" @click="confirmingRemove = false">取消</AppButton>
          <AppButton
            size="sm"
            variant="danger"
            :loading="removing"
            data-testid="extension-confirm-remove"
            @click="submitRemove"
          >
            确认卸载
          </AppButton>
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
.inspector-head > .app-button {
  flex: 0 0 auto;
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
  font-family: var(--atlas-mono);
  font-size: 11px;
  line-height: 1.5;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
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
  align-items: center;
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
.inspector-actions {
  display: grid;
  gap: 8px;
  margin-top: 18px;
}
.inspector-actions > .app-button {
  width: 100%;
}
.inspector-source-link {
  justify-self: start;
  color: var(--atlas-muted);
}
.inspector-stage {
  margin: 0;
  color: var(--atlas-warning);
  font-size: 11px;
  text-align: center;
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
  display: grid;
  gap: 7px;
  padding: 10px 0;
  border-bottom: 1px solid var(--atlas-line);
}
.inspector-source-head,
.inspector-source-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  min-width: 0;
}
.inspector-source-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  color: var(--atlas-text);
  font-size: 12px;
  font-weight: 500;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.inspector-source-actions {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 4px;
}
.inspector-danger {
  margin-top: 22px;
  padding-top: 18px;
  border-top: 1px solid var(--atlas-line);
}
.inspector-danger > .app-button {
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
</style>
