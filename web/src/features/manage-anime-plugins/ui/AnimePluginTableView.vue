<script setup lang="ts">
import { languageLabel } from '@/entities/online-source'
import { ManagementBadge, ManagementIcon, taskStageLabel, taskStatusLabels } from '@/shared/ui/management'
import { AppButton } from '@/shared/ui/button'
import { IdentityTile } from '@/shared/ui/identity-tile'
import { animePluginTypeSummary } from '../model/plugin-filter'
import type { AnimePluginTask, AnimePluginView } from '../model/use-anime-plugins'

const props = defineProps<{
  views: AnimePluginView[]
  pending: Record<string, AnimePluginTask>
  errors: Record<string, string>
  starting: Record<string, string>
  removing: string
  hostReady: boolean
}>()
const emit = defineEmits<{ install: [view: AnimePluginView]; remove: [view: AnimePluginView] }>()

function pendingLabel(task: AnimePluginTask) {
  const status = taskStatusLabels[task.status] ?? task.status
  return task.stage ? `${status} · ${taskStageLabel(task.stage)}` : status
}

function installLabel(view: AnimePluginView) {
  return view.hasUpdate ? '更新' : '安装'
}

function installBusyLabel(view: AnimePluginView) {
  return view.installed ? '更新中…' : '安装中…'
}

function startingLabel(view: AnimePluginView) {
  return view.installed ? '正在受理更新…' : '正在受理安装…'
}

function installTitle(view: AnimePluginView) {
  if (!props.hostReady) return '动漫宿主不可用，暂不能安装或更新插件'
  if (props.removing === view.id) return '插件正在卸载，暂不能安装或更新'
  return undefined
}

function uninstallTitle(view: AnimePluginView) {
  if (!props.hostReady) return '动漫宿主不可用，暂不能卸载插件'
  if (props.removing && props.removing !== view.id) return '正在卸载其他插件，请稍候'
  return undefined
}
</script>

<template>
  <div class="mw-ledger-table-wrap anime-table-wrap">
    <table class="mw-ledger-table anime-table" aria-label="动漫插件列表">
      <thead>
        <tr>
          <th scope="col" class="anime-col-plugin">插件</th>
          <th scope="col">版本</th>
          <th scope="col">语言</th>
          <th scope="col">类型</th>
          <th scope="col">仓库</th>
          <th scope="col">状态与进度</th>
          <th scope="col" class="mw-ledger-action-col">操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="view in props.views" :key="view.id" :data-testid="`anime-plugin-row-${view.id}`">
          <td class="anime-col-plugin">
            <div class="mw-ledger-identity anime-plugin-cell">
              <IdentityTile :name="view.name" :url="view.iconUrl" :size="38" />
              <span class="mw-ledger-copy anime-plugin-copy">
                <span class="mw-ledger-nameline">
                  <span class="mw-ledger-name anime-plugin-title">{{ view.name }}</span>
                  <ManagementBadge v-if="view.hasUpdate" tone="warning">可更新</ManagementBadge>
                  <ManagementBadge v-else-if="view.installed" tone="success">已安装</ManagementBadge>
                  <ManagementBadge v-else>未安装</ManagementBadge>
                </span>
                <span class="mw-ledger-code anime-plugin-id">{{ view.id }}</span>
              </span>
            </div>
          </td>
          <td>
            <div class="mw-ledger-stack anime-version-cell">
              <span class="anime-version">v{{ view.version }}</span>
              <span v-if="view.hasUpdate && view.latestVersion !== view.version" class="anime-version-latest">
                可更新至 v{{ view.latestVersion }}
              </span>
            </div>
          </td>
          <td class="anime-nowrap">
            <span class="mw-ledger-data">{{ languageLabel(view.language) }}</span>
          </td>
          <td class="anime-nowrap">
            <span class="mw-ledger-data">{{ animePluginTypeSummary(view.types) }}</span>
          </td>
          <td class="anime-repository-cell">
            <span class="mw-ledger-muted anime-repository-name" :title="view.repositoryName">{{
              view.repositoryName
            }}</span>
          </td>
          <td class="anime-state-cell">
            <span
              v-if="pending[view.id] || starting[view.id]"
              class="mw-ledger-pending"
              role="status"
              :data-testid="`anime-plugin-pending-${view.id}`"
            >
              <ManagementIcon name="loading" :size="13" class="mw-ledger-spin" />
              {{ pending[view.id] ? pendingLabel(pending[view.id]!) : startingLabel(view) }}
            </span>
            <span v-else-if="!errors[view.id]" class="anime-idle" aria-hidden="true">—</span>
            <p
              v-if="errors[view.id]"
              class="mw-ledger-error anime-plugin-error"
              role="alert"
              :data-testid="`anime-plugin-error-${view.id}`"
            >
              {{ errors[view.id] }}
            </p>
          </td>
          <td class="mw-ledger-action-col">
            <div class="mw-ledger-actions anime-plugin-actions">
              <template v-if="pending[view.id]">
                <AppButton
                  size="sm"
                  loading
                  disabled
                  :data-testid="`anime-install-${view.id}`"
                  :aria-label="`${installBusyLabel(view)} ${view.name}`"
                >
                  {{ installBusyLabel(view) }}
                </AppButton>
                <AppButton
                  v-if="view.installed"
                  size="sm"
                  variant="danger"
                  disabled
                  title="插件正在安装或更新，暂不能卸载"
                  :aria-label="`卸载 ${view.name}`"
                  :data-testid="`anime-uninstall-${view.id}`"
                >
                  卸载
                </AppButton>
              </template>
              <template v-else-if="starting[view.id]">
                <AppButton
                  size="sm"
                  loading
                  disabled
                  :data-testid="`anime-install-${view.id}`"
                  :aria-label="`${installBusyLabel(view)} ${view.name}`"
                >
                  {{ installBusyLabel(view) }}
                </AppButton>
                <AppButton
                  v-if="view.installed"
                  size="sm"
                  variant="danger"
                  disabled
                  title="插件安装受理中，暂不能卸载"
                  :aria-label="`卸载 ${view.name}`"
                  :data-testid="`anime-uninstall-${view.id}`"
                >
                  卸载
                </AppButton>
              </template>
              <template v-else>
                <AppButton
                  v-if="!view.installed || view.hasUpdate"
                  size="sm"
                  :disabled="!props.hostReady || props.removing === view.id"
                  :title="installTitle(view)"
                  :aria-label="`${installLabel(view)} ${view.name}`"
                  :data-testid="`anime-install-${view.id}`"
                  @click="emit('install', view)"
                >
                  {{ installLabel(view) }}
                </AppButton>
                <AppButton
                  v-if="view.installed"
                  size="sm"
                  variant="danger"
                  :loading="props.removing === view.id"
                  :disabled="!props.hostReady || Boolean(props.removing && props.removing !== view.id)"
                  :title="uninstallTitle(view)"
                  :aria-label="`卸载 ${view.name}`"
                  :data-testid="`anime-uninstall-${view.id}`"
                  @click="emit('remove', view)"
                >
                  {{ props.removing === view.id ? '卸载中…' : '卸载' }}
                </AppButton>
              </template>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.anime-table {
  min-width: 880px;
}
.anime-col-plugin {
  min-width: 238px;
}
.anime-plugin-cell {
  min-width: 210px;
}
.anime-plugin-title {
  overflow-wrap: anywhere;
}
.anime-plugin-id {
  overflow-wrap: anywhere;
}
.anime-version-cell {
  white-space: nowrap;
}
.anime-version {
  font-family: var(--atlas-mono);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  line-height: 1.5;
}
.anime-version-latest {
  color: var(--atlas-warning);
  font-size: 10.5px;
  white-space: nowrap;
}
.anime-repository-cell {
  max-width: 190px;
}
.anime-nowrap {
  white-space: nowrap;
}
.anime-plugin-actions {
  flex-wrap: nowrap;
}
.anime-repository-name {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.anime-state-cell {
  min-width: 142px;
}
.anime-idle {
  color: var(--atlas-faint);
}
</style>
