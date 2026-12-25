<script setup lang="ts">
import { computed, reactive } from 'vue'
import { languageLabel } from '@/entities/online-source'
import { countedSelectOptions } from '@/shared/lib/filter-facets'
import { AppButton } from '@/shared/ui/button'
import {
  ManagementAppliedFilters,
  ManagementCallout,
  ManagementEmpty,
  ManagementIcon,
  ManagementLedgerLoading,
} from '@/shared/ui/management'
import { AppSearch } from '@/shared/ui/search'
import { AppSegmented } from '@/shared/ui/segmented'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import AnimePluginTableView from './AnimePluginTableView.vue'
import {
  animePluginLanguageOptions,
  animePluginRepositoryOptions,
  animePluginStatusCounts,
  animePluginTypeOptions,
  emptyAnimePluginFilters,
  filterAnimePlugins,
  type AnimePluginFilters,
  type AnimePluginStatusFilter,
} from '../model/plugin-filter'
import type { AnimePluginTask, AnimePluginView } from '../model/use-anime-plugins'

const props = defineProps<{
  views: AnimePluginView[]
  repositoryCount: number
  catalogLoaded: boolean
  catalogLoading: boolean
  catalogError: string
  repositoryErrorSummary: string
  hostReady: boolean
  pending: Record<string, AnimePluginTask>
  errors: Record<string, string>
  starting: Record<string, string>
  removing: string
}>()
const emit = defineEmits<{
  install: [view: AnimePluginView]
  remove: [view: AnimePluginView]
  'retry-catalog': []
  repositories: []
}>()

const statusLabels: Record<AnimePluginStatusFilter, string> = {
  all: '全部状态',
  uninstalled: '未安装',
  installed: '已安装',
  updatable: '可更新',
}
const filters = reactive<AnimePluginFilters>(emptyAnimePluginFilters())

const repositoryScope = computed(() => filterAnimePlugins(props.views, { ...filters, repository: '' }))
const repositoryOptions = computed(() => animePluginRepositoryOptions(repositoryScope.value))
const repositorySelectOptions = computed<AppSelectOption[]>(() =>
  countedSelectOptions(repositoryOptions.value, {
    allLabel: '全部仓库',
    allCount: repositoryOptions.value.length,
    selected: filters.repository,
    selectedLabel: repositoryLabel(filters.repository),
  }),
)

const languageScope = computed(() => filterAnimePlugins(props.views, { ...filters, language: '' }))
const languageOptions = computed(() => animePluginLanguageOptions(languageScope.value))
const languageSelectOptions = computed<AppSelectOption[]>(() =>
  countedSelectOptions(languageOptions.value, {
    allLabel: '全部语言',
    allCount: languageScope.value.length,
    selected: filters.language,
    selectedLabel: languageLabel(filters.language),
  }),
)

const allTypeOptions = computed(() => animePluginTypeOptions(props.views))
const typeScope = computed(() => filterAnimePlugins(props.views, { ...filters, type: '' }))
const typeOptions = computed(() => animePluginTypeOptions(typeScope.value))
const typeSelectOptions = computed<AppSelectOption[]>(() => {
  const selected = allTypeOptions.value.find((option) => option.value === filters.type)
  return countedSelectOptions(typeOptions.value, {
    allLabel: '全部类型',
    allCount: typeOptions.value.length,
    selected: filters.type,
    selectedLabel: selected?.label || filters.type,
  })
})

const statusScope = computed(() => filterAnimePlugins(props.views, { ...filters, status: 'all' }))
const statusCounts = computed(() => animePluginStatusCounts(statusScope.value))
const statusOptions = computed(() => [
  { value: 'all', label: '全部', count: statusCounts.value.all, testId: 'anime-plugin-status-all' },
  {
    value: 'uninstalled',
    label: '未安装',
    count: statusCounts.value.uninstalled,
    testId: 'anime-plugin-status-uninstalled',
  },
  { value: 'installed', label: '已安装', count: statusCounts.value.installed, testId: 'anime-plugin-status-installed' },
  { value: 'updatable', label: '可更新', count: statusCounts.value.updatable, testId: 'anime-plugin-status-updatable' },
])

const filteredViews = computed(() => filterAnimePlugins(props.views, filters))
const hasFilters = computed(() =>
  Boolean(filters.query.trim() || filters.repository || filters.language || filters.type || filters.status !== 'all'),
)
const appliedFilters = computed(() => {
  const applied: { key: string; label: string }[] = []
  if (filters.repository) applied.push({ key: 'repository', label: `仓库：${repositoryLabel(filters.repository)}` })
  if (filters.language) applied.push({ key: 'language', label: `语言：${languageLabel(filters.language)}` })
  if (filters.type) {
    const label = allTypeOptions.value.find((option) => option.value === filters.type)?.label || filters.type
    applied.push({ key: 'type', label: `类型：${label}` })
  }
  if (filters.status !== 'all') applied.push({ key: 'status', label: `状态：${statusLabels[filters.status]}` })
  return applied
})

const emptyState = computed(() => {
  if (!props.repositoryCount)
    return {
      title: '还没有动漫插件仓库',
      description: '添加一个 CloudStream 插件仓库后即可浏览和安装动漫插件。',
    }
  if (props.catalogLoaded)
    return {
      title: '仓库没有收录动漫插件',
      description: '检查动漫插件仓库地址，或稍后重新读取目录。',
    }
  return {
    title: '还没有读取动漫插件目录',
    description: '读取仓库目录后即可安装动漫插件。',
  }
})

function repositoryLabel(id: string) {
  const view = props.views.find((item) => item.repositoryId === id)
  return view?.repositoryName || id
}

function setStatus(value: string) {
  if (value in statusLabels) filters.status = value as AnimePluginStatusFilter
}

function removeFilter(key: string) {
  if (key === 'repository') filters.repository = ''
  else if (key === 'language') filters.language = ''
  else if (key === 'type') filters.type = ''
  else if (key === 'status') filters.status = 'all'
}

function clearFilters() {
  Object.assign(filters, emptyAnimePluginFilters())
}
</script>

<template>
  <div class="anime-plugin-view" data-testid="anime-panel">
    <ManagementCallout
      v-if="repositoryErrorSummary"
      class="anime-repo-alert"
      tone="warning"
      role="alert"
      data-testid="anime-repository-errors"
    >
      部分动漫插件仓库目录读取失败：{{ repositoryErrorSummary }}。已安装插件仍可管理。
    </ManagementCallout>

    <ManagementLedgerLoading
      v-if="catalogLoading && !views.length"
      label="正在读取动漫插件目录…"
      :rows="4"
      data-testid="anime-loading"
    />

    <template v-else-if="views.length">
      <ManagementCallout
        v-if="!repositoryCount"
        class="anime-repository-inline"
        tone="warning"
        data-testid="anime-repository-empty-inline"
      >
        尚未添加动漫插件仓库，已安装插件仍可卸载，但无法检查更新。
      </ManagementCallout>
      <div class="mw-ledger-toolbar anime-toolbar" role="toolbar" aria-label="动漫插件筛选与列表工具">
        <AppSearch
          v-model="filters.query"
          class="mw-ledger-search anime-plugin-search"
          label="搜索动漫插件"
          placeholder="搜索插件名称或 ID"
          test-id="anime-plugin-search"
        />
        <AppSelect
          :model-value="filters.repository"
          :options="repositorySelectOptions"
          label="按仓库筛选"
          test-id="anime-plugin-repository"
          @update:model-value="filters.repository = String($event ?? '')"
        />
        <AppSelect
          :model-value="filters.language"
          :options="languageSelectOptions"
          label="按语言筛选"
          test-id="anime-plugin-language"
          @update:model-value="filters.language = String($event ?? '')"
        />
        <AppSelect
          :model-value="filters.type"
          :options="typeSelectOptions"
          label="按类型筛选"
          test-id="anime-plugin-type"
          @update:model-value="filters.type = String($event ?? '')"
        />
        <div class="mw-ledger-tail anime-toolbar-tail">
          <AppSegmented
            class="mw-ledger-status"
            :model-value="filters.status"
            :options="statusOptions"
            label="动漫插件安装状态"
            data-testid="anime-plugin-status"
            :data-value="filters.status"
            @update:model-value="setStatus"
          />
          <span class="mw-ledger-total anime-total"
            ><b>{{ filteredViews.length }}</b> / {{ views.length }} 个插件</span
          >
          <AppButton
            v-if="hasFilters"
            variant="text"
            class="mw-ledger-clear"
            data-testid="anime-plugin-filter-reset"
            @click="clearFilters"
          >
            清除筛选
          </AppButton>
          <AppButton data-testid="anime-manage-repositories" @click="emit('repositories')">
            <ManagementIcon name="settings" :size="15" />
            管理仓库
            <span class="mw-ledger-count">{{ repositoryCount }}</span>
          </AppButton>
        </div>
      </div>

      <ManagementAppliedFilters
        :filters="appliedFilters"
        test-id-prefix="anime-plugin-filter"
        focus-fallback="[data-testid='anime-plugin-search'] input"
        @remove="removeFilter"
      />

      <AnimePluginTableView
        v-if="filteredViews.length"
        :views="filteredViews"
        :pending="pending"
        :errors="errors"
        :starting="starting"
        :removing="removing"
        :host-ready="hostReady"
        @install="emit('install', $event)"
        @remove="emit('remove', $event)"
      />
      <ManagementEmpty
        v-else
        title="没有符合筛选条件的插件"
        description="调整关键词、状态、仓库、语言或类型后重试。"
        icon="search"
        data-testid="anime-plugin-filter-empty"
      >
        <AppButton data-testid="anime-plugin-filter-clear" @click="clearFilters">清除筛选</AppButton>
      </ManagementEmpty>
    </template>

    <ManagementEmpty
      v-else-if="!catalogError"
      :title="emptyState.title"
      :description="emptyState.description"
      icon="puzzle"
      data-testid="anime-empty"
    >
      <AppButton
        v-if="!repositoryCount"
        variant="primary"
        data-testid="anime-empty-add-repository"
        @click="emit('repositories')"
      >
        添加动漫仓库
      </AppButton>
      <AppButton
        v-else-if="!catalogLoaded"
        variant="primary"
        :loading="catalogLoading"
        data-testid="anime-retry-catalog-empty"
        @click="emit('retry-catalog')"
      >
        {{ catalogLoading ? '正在读取…' : '读取动漫插件目录' }}
      </AppButton>
    </ManagementEmpty>
  </div>
</template>

<style scoped>
.anime-plugin-view {
  margin-top: 16px;
  min-width: 0;
}
.anime-repo-alert,
.anime-repository-inline {
  margin-bottom: 12px;
}
.anime-plugin-search {
  flex: 1 1 200px;
  max-width: 250px;
}
</style>
