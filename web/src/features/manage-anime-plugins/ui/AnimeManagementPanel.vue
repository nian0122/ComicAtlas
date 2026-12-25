<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { AppButton } from '@/shared/ui/button'
import { ManagementCallout, ManagementRegistryStatus } from '@/shared/ui/management'
import AnimePluginPanel from './AnimePluginPanel.vue'
import AnimeRepositoryDialog from './AnimeRepositoryDialog.vue'
import AnimeRepositoryPanel from './AnimeRepositoryPanel.vue'
import { useAnimePlugins, type AnimePluginView, type AnimeRepositoryTarget } from '../model/use-anime-plugins'

const props = defineProps<{ tab: 'plugins' | 'repositories' | 'sources' }>()
const emit = defineEmits<{ repositories: [] }>()

const {
  status,
  catalog,
  catalogLoaded,
  statusLoading,
  catalogLoading,
  statusError,
  catalogError,
  actionError,
  notice,
  pending,
  errors,
  starting,
  removing,
  repositoryBusy,
  repositoryError,
  host,
  installed,
  repositories,
  repositoryErrors,
  repositoryViews,
  views,
  clearRepositoryError,
  loadStatus,
  loadCatalog,
  refresh,
  install,
  removePlugin,
  addRepository,
  removeRepository,
  dispose,
} = useAnimePlugins()

const repositoryDialogOpen = ref(false)
const hostReady = computed(() => host.value?.state === 'ready')
const refreshing = computed(() => statusLoading.value || catalogLoading.value)
const installedCount = computed(() => installed.value.length)
const pluginCount = computed(() => (catalogLoaded.value || installedCount.value ? views.value.length : null))
const repositoryCount = computed(() => (status.value ? repositories.value.length : null))
const meta = computed(() => {
  if (props.tab === 'repositories') return status.value ? `${repositories.value.length} 个仓库` : ''
  if (props.tab === 'sources') return ''
  if (!views.value.length) return installedCount.value ? `${installedCount.value} 个插件已安装` : ''
  return catalogLoaded.value
    ? `${views.value.length} 个插件 · ${installedCount.value} 个已安装`
    : `${installedCount.value} 个插件已安装`
})
const readySummary = computed(() => `${repositories.value.length} 个仓库 · ${installed.value.length} 个已安装插件`)
const hostMessage = computed(() => {
  if (!host.value || host.value.state === 'ready') return ''
  const reason = host.value.error?.trim()
  if (host.value.state === 'not_configured')
    return `动漫宿主尚未配置${reason ? `：${reason}` : ''}。安装、更新和卸载暂不可用，仍可管理仓库与查看已安装插件。`
  return `动漫宿主不可用${reason ? `：${reason}` : ''}。安装、更新和卸载暂不可用，可稍后重试。`
})
const repositoryErrorSummary = computed(() => {
  const names = new Map(repositories.value.map((repository) => [repository.id, repository.name || repository.url]))
  return (catalog.value?.repositories ?? [])
    .filter((repository) => repositoryErrors.value[repository.id])
    .map(
      (repository) =>
        `${names.get(repository.id) || repository.name || repository.id}：${repositoryErrors.value[repository.id]}`,
    )
    .join('；')
})

function openRepositoryDialog() {
  clearRepositoryError()
  repositoryDialogOpen.value = true
}

function closeRepositoryDialog() {
  repositoryDialogOpen.value = false
  clearRepositoryError()
}

async function handleAddRepository(url: string) {
  await addRepository(url)
  if (!repositoryError.value) repositoryDialogOpen.value = false
}

function handleRemoveRepository(repository: AnimeRepositoryTarget) {
  void removeRepository(repository)
}

function handleInstall(view: AnimePluginView) {
  void install(view)
}

function handleRemovePlugin(view: AnimePluginView) {
  void removePlugin(view)
}

function retryStatus() {
  void loadStatus()
}

function retryCatalog() {
  void loadCatalog()
}

function openRepositories() {
  emit('repositories')
}

onMounted(() => {
  void refresh()
})

onBeforeUnmount(dispose)

defineExpose({ refresh, meta, refreshing, pluginCount, repositoryCount })
</script>

<template>
  <section class="anime-management" data-testid="anime-management-panel">
    <div class="anime-status">
      <ManagementCallout v-if="statusError" tone="error" role="alert" data-testid="anime-status-error">
        <span>{{ statusError }}。暂时无法读取动漫宿主状态。</span>
        <template #actions>
          <AppButton size="sm" :loading="statusLoading" data-testid="anime-status-retry" @click="retryStatus">
            重新读取状态
          </AppButton>
        </template>
      </ManagementCallout>
      <ManagementCallout
        v-else-if="host && host.state !== 'ready'"
        tone="warning"
        role="alert"
        data-testid="anime-host"
      >
        <span>{{ hostMessage }}</span>
        <template #actions>
          <AppButton size="sm" :loading="statusLoading" data-testid="anime-host-retry" @click="retryStatus">
            重试
          </AppButton>
        </template>
      </ManagementCallout>
      <ManagementRegistryStatus
        v-else-if="statusLoading && !host"
        label="正在读取动漫宿主状态…"
        loading
        role="status"
        data-testid="anime-status-loading"
      />
      <ManagementRegistryStatus
        v-else-if="host"
        label="动漫宿主就绪"
        :summary="readySummary"
        data-testid="anime-host"
      />
    </div>

    <div v-if="$slots.tabs" class="anime-tabs">
      <slot name="tabs" />
    </div>

    <ManagementCallout
      v-if="actionError && props.tab !== 'sources'"
      class="anime-notice-block"
      tone="error"
      role="alert"
      data-testid="anime-action-error"
    >
      {{ actionError }}
    </ManagementCallout>
    <ManagementCallout
      v-if="notice && props.tab !== 'sources'"
      class="anime-notice-block"
      tone="success"
      role="status"
      data-testid="anime-notice"
    >
      {{ notice }}
    </ManagementCallout>
    <ManagementCallout
      v-if="catalogError && props.tab !== 'sources'"
      class="anime-notice-block"
      tone="error"
      role="alert"
      data-testid="anime-catalog-error"
    >
      <span>{{ catalogError }}</span>
      <template #actions>
        <AppButton size="sm" :loading="catalogLoading" data-testid="anime-catalog-retry" @click="retryCatalog">
          重新读取目录
        </AppButton>
      </template>
    </ManagementCallout>
    <ManagementCallout
      v-if="repositoryError && !repositoryDialogOpen && props.tab !== 'sources'"
      class="anime-notice-block"
      tone="error"
      role="alert"
      data-testid="anime-repository-error"
    >
      {{ repositoryError }}
    </ManagementCallout>

    <AnimePluginPanel
      v-if="tab === 'plugins'"
      :views="views"
      :repository-count="repositories.length"
      :catalog-loaded="catalogLoaded"
      :catalog-loading="catalogLoading"
      :catalog-error="catalogError"
      :repository-error-summary="repositoryErrorSummary"
      :host-ready="hostReady"
      :pending="pending"
      :errors="errors"
      :starting="starting"
      :removing="removing"
      @install="handleInstall"
      @remove="handleRemovePlugin"
      @retry-catalog="retryCatalog"
      @repositories="openRepositories"
    />
    <AnimeRepositoryPanel
      v-else-if="tab === 'repositories'"
      :repositories="repositoryViews"
      :busy="repositoryBusy"
      :loading="statusLoading"
      :loaded="status !== null"
      :catalog-loaded="catalogLoaded"
      :catalog-loading="catalogLoading"
      :catalog-error="catalogError"
      @add="openRepositoryDialog"
      @remove="handleRemoveRepository"
    />
    <div v-if="tab === 'sources'" class="anime-sources-slot">
      <slot name="sources" />
    </div>

    <AnimeRepositoryDialog
      :open="repositoryDialogOpen"
      :busy="Boolean(repositoryBusy)"
      :error="repositoryError"
      @close="closeRepositoryDialog"
      @add="handleAddRepository"
    />
  </section>
</template>

<style scoped>
.anime-management {
  min-width: 0;
}
.anime-status {
  display: grid;
  gap: 10px;
  min-width: 0;
}
.anime-tabs {
  margin-top: 16px;
}
.anime-notice-block {
  margin-top: 12px;
}
</style>
