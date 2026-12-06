<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import {
  contentWarningLabel,
  contentWarningOptions,
  type ContentWarning,
  type MihonHostStatus,
  type MihonRepository,
} from '@/entities/online-source'
import { ManagementIcon, taskStageLabel } from '@/shared/ui/management'
import { AppPagination } from '@/shared/ui/pagination'
import { AppSearch } from '@/shared/ui/search'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import { IdentityTile } from '@/shared/ui/identity-tile'
import ExtensionStatus from './ExtensionStatus.vue'
import {
  EXTENSION_PAGE_SIZE,
  extensionDisplayName,
  extensionLanguageOptions,
  extensionPage,
  extensionRepositoryOptions,
  extensionStatusCounts,
  filterExtensions,
  sourceSummary,
  type ExtensionStatusFilter,
  type ExtensionView,
} from '../model/extension-catalog'
import type { ExtensionTask } from '../model/use-mihon-extensions'

const props = defineProps<{
  views: ExtensionView[]
  host: MihonHostStatus | null
  repositories: MihonRepository[]
  repositoryError: string
  repositoryBusy: string
  statusLoading: boolean
  catalogLoading: boolean
  catalogLoaded: boolean
  statusError: string
  catalogError: string
  pending: Record<string, ExtensionTask>
  errors: Record<string, string>
  selectedPackage: string
}>()
const emit = defineEmits<{
  load: []
  install: [view: ExtensionView]
  inspect: [packageName: string]
  confirm: [id: string, fingerprint: string]
  'retry-status': []
  'manage-repositories': []
}>()

const query = ref('')
const language = ref('')
const warning = ref<ContentWarning | ''>('')
const status = ref<ExtensionStatusFilter>('all')
const repository = ref('')
const page = ref(1)

const queryScope = computed(() =>
  filterExtensions(props.views, { query: query.value, language: '', status: 'all', warning: '', repository: '' }),
)
const languageOptions = computed(() => extensionLanguageOptions(queryScope.value))
const languageSelectOptions = computed<AppSelectOption[]>(() => {
  const options = languageOptions.value.map((option) => ({
    value: option.label,
    label: `${option.label}（${option.count}）`,
  }))
  // 查询把已选语言收窄到 0 时仍保留该选项，避免触发器退回「请选择」却继续筛选。
  if (language.value && !languageOptions.value.some((option) => option.label === language.value))
    options.push({ value: language.value, label: `${language.value}（0）` })
  return [{ value: '', label: `全部语言（${queryScope.value.length}）` }, ...options]
})
const repositoryOptions = computed(() =>
  extensionRepositoryOptions(
    filterExtensions(props.views, { query: query.value, language: '', status: 'all', warning: '', repository: '' }),
  ),
)
const repositorySelectOptions = computed<AppSelectOption[]>(() => {
  const options = repositoryOptions.value.map((option) => ({
    value: option.id,
    label: `${option.label}（${option.count}）`,
  }))
  // 查询把已选仓库收窄到 0 时仍保留该选项，避免触发器退回「请选择」却继续筛选。
  if (repository.value && !repositoryOptions.value.some((option) => option.id === repository.value)) {
    const selected = props.repositories.find((item) => item.id === repository.value)
    options.push({ value: repository.value, label: `${selected?.name || selected?.url || repository.value}（0）` })
  }
  return [{ value: '', label: `全部仓库（${props.repositories.length}）` }, ...options]
})
const filteredBase = computed(() =>
  filterExtensions(props.views, {
    query: query.value,
    language: language.value,
    status: 'all',
    warning: '',
    repository: '',
  }),
)
const warnings = computed(() => contentWarningOptions(filteredBase.value))
const hasWarnings = computed(() => props.views.some((view) => Boolean(view.contentWarning)))
const warningSelectOptions = computed<AppSelectOption[]>(() => {
  const options = warnings.value.map((option) => ({
    value: option.value,
    label: `${option.label}（${option.count}）`,
  }))
  if (warning.value && !warnings.value.some((option) => option.value === warning.value))
    options.push({ value: warning.value, label: `${contentWarningLabel(warning.value)}（0）` })
  return [{ value: '', label: `全部分级（${filteredBase.value.length}）` }, ...options]
})
const counts = computed(() => extensionStatusCounts(filteredBase.value))
const filtered = computed(() =>
  filterExtensions(props.views, {
    query: query.value,
    language: language.value,
    status: status.value,
    warning: warning.value,
    repository: repository.value,
  }),
)
const paged = computed(() => extensionPage(filtered.value, page.value))
const statusOptions = computed(() => [
  { value: 'all' as const, label: '全部', count: counts.value.all },
  { value: 'installed' as const, label: '已安装', count: counts.value.installed },
  { value: 'updates' as const, label: '可更新', count: counts.value.updates },
])

function installLabel(view: ExtensionView) {
  return view.installed ? '更新' : '安装'
}

function repositoryOf(view: ExtensionView) {
  return props.repositories.find((repository) => repository.id === view.repositoryId) ?? null
}

function installBlocked(view: ExtensionView) {
  if (props.host?.state !== 'ready') return '扩展宿主不可用'
  if (props.pending[view.packageName]) return '安装任务进行中'
  const repository = repositoryOf(view)
  if (!repository) return '扩展仓库已移除'
  if (!repository.confirmed) return '请先确认该仓库的签名指纹'
  return ''
}

function setStatus(value: ExtensionStatusFilter) {
  status.value = value
}

function setWarning(value: unknown) {
  warning.value = (value ?? '') as ContentWarning | ''
}

/** 安全是默认分级，不额外占一个徽标；只提示混合与成人。 */
function warningBadge(view: ExtensionView) {
  return view.contentWarning === 'SAFE' ? '' : contentWarningLabel(view.contentWarning)
}

function resetFilters() {
  query.value = ''
  language.value = ''
  warning.value = ''
  status.value = 'all'
  repository.value = ''
}

/** 从书源列表跳转过来时清空筛选并定位到目标扩展。 */
async function reveal(packageName: string) {
  query.value = ''
  language.value = ''
  warning.value = ''
  status.value = 'all'
  repository.value = ''
  // 筛选变化会先重置到第一页；等监听完成后再落到目标页。
  await nextTick()
  const index = props.views.findIndex((view) => view.packageName === packageName)
  page.value = index >= 0 ? Math.floor(index / EXTENSION_PAGE_SIZE) + 1 : 1
}

defineExpose({ reveal })

watch([query, language, warning, status, repository], () => {
  page.value = 1
})
watch(
  () => paged.value.page,
  (value) => {
    if (page.value !== value) page.value = value
  },
)
</script>

<template>
  <div class="catalog">
    <ExtensionStatus
      :host="host"
      :repositories="repositories"
      :busy="repositoryBusy"
      :status-loading="statusLoading"
      :status-error="statusError"
      @retry="emit('retry-status')"
      @confirm="(id, fingerprint) => emit('confirm', id, fingerprint)"
    />

    <p v-if="catalogError" class="mw-error catalog-error" role="alert" data-testid="mihon-error">
      {{ catalogError }}<button class="mw-button" @click="emit('load')">重新读取目录</button>
    </p>
    <p v-if="repositoryError" class="mw-error catalog-error" role="alert" data-testid="repository-action-error">
      {{ repositoryError }}
    </p>

    <div class="catalog-toolbar" role="toolbar" aria-label="扩展筛选">
      <button class="mw-button" data-testid="repository-manage" @click="emit('manage-repositories')">
        扩展仓库<span class="catalog-count">{{ repositories.length }}</span>
      </button>
      <AppSearch
        v-model="query"
        class="catalog-search"
        label="搜索扩展"
        placeholder="搜索扩展名、包名或来源"
        data-testid="extension-search"
      />
      <AppSelect
        :model-value="repository"
        :options="repositorySelectOptions"
        label="按仓库筛选"
        test-id="extension-repository"
        @update:model-value="repository = String($event ?? '')"
      />
      <AppSelect
        :model-value="language"
        :options="languageSelectOptions"
        label="按语言筛选"
        test-id="extension-language"
        @update:model-value="language = String($event ?? '')"
      />
      <AppSelect
        v-if="hasWarnings"
        :model-value="warning"
        :options="warningSelectOptions"
        label="按内容分级筛选"
        test-id="extension-warning"
        @update:model-value="setWarning"
      />
      <div class="catalog-status" role="group" aria-label="扩展状态筛选">
        <button
          v-for="option in statusOptions"
          :key="option.value"
          type="button"
          :class="{ active: status === option.value }"
          :aria-pressed="status === option.value"
          :data-testid="`extension-status-${option.value}`"
          @click="setStatus(option.value)"
        >
          {{ option.label }}<span>{{ option.count }}</span>
        </button>
      </div>
      <span class="catalog-count">共 {{ filtered.length }} 个扩展</span>
    </div>

    <div
      v-if="!repositories.length && views.length"
      class="repository-inline"
      data-testid="repository-empty-inline"
    >
      <span>尚未添加扩展仓库，已安装扩展可继续使用，但无法检查更新。</span>
      <button
        class="mw-button"
        data-testid="repository-empty-inline-add"
        @click="emit('manage-repositories')"
      >
        添加扩展仓库
      </button>
    </div>

    <div v-if="catalogLoading && !views.length" class="catalog-loading" role="status">
      <span class="catalog-loading-text">正在读取扩展仓库目录…</span>
      <span v-for="index in 4" :key="index" class="catalog-skeleton" aria-hidden="true" />
    </div>

    <div v-else-if="!repositories.length && !views.length" class="mw-empty" data-testid="repository-empty">
      <h2>还没有扩展仓库</h2>
      <p>添加一个扩展仓库后即可浏览和安装扩展。</p>
      <button
        class="mw-button mw-button-primary"
        data-testid="repository-empty-add"
        @click="emit('manage-repositories')"
      >
        添加扩展仓库
      </button>
    </div>

    <div v-else-if="!catalogLoaded && !views.length" class="mw-empty">
      <ManagementIcon name="puzzle" :size="22" />
      <h2>还没有读取扩展目录</h2>
      <p>目录来自扩展仓库，读取后可按名称、语言和安装状态筛选。</p>
      <button class="mw-button mw-button-primary" :disabled="catalogLoading" @click="emit('load')">
        {{ catalogLoading ? '正在读取…' : '读取扩展目录' }}
      </button>
    </div>

    <div v-else-if="!views.length" class="mw-empty" data-testid="mihon-catalog-empty">
      <ManagementIcon name="puzzle" :size="22" />
      <h2>仓库没有收录扩展</h2>
      <p>检查扩展仓库地址，或稍后重新读取目录。</p>
    </div>

    <div v-else-if="!filtered.length" class="mw-empty" data-testid="extension-no-match">
      <ManagementIcon name="search" :size="22" />
      <h2>没有匹配的扩展</h2>
      <p>换个关键词、语言、分级或状态，或者清除筛选。</p>
      <button class="mw-button" @click="resetFilters()">清除筛选</button>
    </div>

    <template v-else>
      <ul class="catalog-list">
        <li
          v-for="view in paged.items"
          :key="view.packageName"
          class="extension-row"
          :class="{ 'is-selected': selectedPackage === view.packageName }"
          :data-testid="`extension-row-${view.packageName}`"
        >
          <button
            type="button"
            class="extension-open"
            :aria-label="`查看 ${extensionDisplayName(view)}${
              view.installed ? (view.hasUpdate ? '，可更新' : '，已安装') : '，未安装'
            }`"
            :aria-expanded="selectedPackage === view.packageName"
            aria-controls="mw-inspector"
            @click="emit('inspect', view.packageName)"
          >
            <IdentityTile :name="extensionDisplayName(view)" :url="view.iconUrl" :size="40" />
            <span class="extension-copy">
              <span class="extension-name">
                {{ extensionDisplayName(view) }}
                <span v-if="view.hasUpdate" class="extension-badge is-update">可更新</span>
                <span v-else-if="view.installed" class="extension-badge">已安装</span>
                <span
                  v-if="warningBadge(view)"
                  class="extension-badge is-warning"
                  :class="{ 'is-nsfw': view.contentWarning === 'NSFW' }"
                  :data-testid="`extension-warning-${view.packageName}`"
                >
                  {{ warningBadge(view) }}
                </span>
              </span>
              <span class="extension-meta">
                v{{ view.versionName }}
                <template v-if="view.extensionApi"> · 扩展 API {{ view.extensionApi }}</template>
                · {{ sourceSummary(view) }}
                <span v-if="view.repositoryMissing" class="extension-badge is-warning">仓库已移除</span>
                <span v-else-if="view.repositoryName" class="extension-badge">{{ view.repositoryName }}</span>
              </span>
              <span v-if="pending[view.packageName]?.stage" class="extension-stage">
                {{ taskStageLabel(pending[view.packageName]!.stage) }}
              </span>
              <span v-if="errors[view.packageName]" class="extension-error" role="alert">
                {{ errors[view.packageName] }}
              </span>
            </span>
          </button>
          <div class="extension-actions">
            <button
              v-if="pending[view.packageName]"
              class="mw-button"
              disabled
              :data-testid="`extension-install-${view.packageName}`"
            >
              <ManagementIcon name="loading" :size="15" class="mw-spin" />
              {{ pending[view.packageName]!.update ? '更新中…' : '安装中…' }}
            </button>
            <button
              v-else-if="!view.installed || view.hasUpdate"
              class="mw-button"
              :disabled="Boolean(installBlocked(view))"
              :title="installBlocked(view) || installLabel(view)"
              :aria-label="`${installLabel(view)} ${extensionDisplayName(view)}`"
              :data-testid="`extension-install-${view.packageName}`"
              @click="emit('install', view)"
            >
              {{ installLabel(view) }}
            </button>
            <span v-else class="extension-open-hint" aria-hidden="true">
              查看<ManagementIcon name="right" :size="13" />
            </span>
          </div>
        </li>
      </ul>
      <div v-if="paged.pages > 1" class="catalog-pagination">
        <span>第 {{ paged.page }} / {{ paged.pages }} 页</span>
        <AppPagination :page="paged.page" :pages="paged.pages" label="扩展目录分页" @change="page = $event" />
      </div>
    </template>
  </div>
</template>

<style scoped>
.catalog {
  margin-top: 18px;
}
.catalog-error {
  margin-bottom: 12px;
}
.catalog-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--atlas-line);
}
.catalog-search {
  flex: 1 1 260px;
  max-width: 380px;
}
.catalog-status {
  display: inline-flex;
  padding: 0;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-surface);
}
.catalog-status button {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 38px;
  padding: 0 12px;
  border: 0;
  border-radius: 0;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.catalog-status button:hover {
  color: var(--atlas-text);
}
.catalog-status button.active {
  background: none;
  color: var(--atlas-text);
}
.catalog-status button.active::after {
  position: absolute;
  right: 8px;
  bottom: -1px;
  left: 8px;
  height: 2px;
  background: var(--atlas-accent);
  content: '';
}
.catalog-status button span {
  color: var(--atlas-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.catalog-count {
  margin-left: auto;
  color: var(--atlas-muted);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.repository-inline {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-top: 14px;
  padding: 10px 12px;
  border: 1px dashed var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  background: color-mix(in srgb, var(--atlas-raised) 45%, transparent);
  color: var(--atlas-muted);
  font-size: 12px;
}
.repository-inline .mw-button {
  flex: 0 0 auto;
}
.mw-empty .mw-button {
  margin-top: 14px;
}
.extension-meta .extension-badge {
  margin-left: 6px;
}
.catalog-loading {
  display: grid;
  gap: 10px;
  margin-top: 16px;
}
.catalog-loading-text {
  color: var(--atlas-muted);
  font-size: 12px;
}
.catalog-skeleton {
  display: block;
  height: 62px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  background: linear-gradient(90deg, var(--atlas-surface), var(--atlas-raised), var(--atlas-surface));
  background-size: 200% 100%;
  animation: catalog-shimmer 1.6s ease-in-out infinite;
}
@keyframes catalog-shimmer {
  from {
    background-position: 200% 0;
  }
  to {
    background-position: -200% 0;
  }
}
.catalog-list {
  margin: 6px 0 0;
  padding: 0;
  list-style: none;
}
.extension-row {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 12px 8px;
  border-bottom: 1px solid var(--atlas-line);
  border-radius: 6px;
}
.extension-row:hover {
  background: color-mix(in srgb, var(--atlas-raised) 55%, transparent);
}
.extension-row.is-selected {
  background: var(--atlas-selected);
  box-shadow: inset 1px 0 0 var(--atlas-accent);
}
.extension-open {
  display: flex;
  flex: 1;
  align-items: center;
  gap: 14px;
  min-width: 0;
  padding: 0;
  border: 0;
  background: none;
  color: var(--atlas-text);
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.extension-open:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
  border-radius: var(--atlas-radius-cover);
}
.extension-copy {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}
.extension-name {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  font-weight: 600;
  line-height: 1.4;
}
.extension-meta {
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.5;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.extension-stage {
  color: var(--atlas-warning);
  font-size: 11px;
}
.extension-error {
  color: var(--atlas-error);
  font-size: 11px;
}
.extension-badge {
  display: inline-flex;
  align-items: center;
  padding: 0 7px;
  border: 1px solid var(--atlas-line);
  border-radius: 999px;
  color: var(--atlas-muted);
  font-size: 11px;
  font-weight: 400;
  line-height: 20px;
}
.extension-badge.is-update {
  border-color: color-mix(in srgb, var(--atlas-warning) 45%, var(--atlas-line));
  color: var(--atlas-warning);
}
.extension-badge.is-warning {
  border-color: color-mix(in srgb, var(--atlas-warning) 45%, var(--atlas-line));
  color: var(--atlas-warning);
}
.extension-badge.is-warning.is-nsfw {
  border-color: color-mix(in srgb, var(--atlas-error) 45%, var(--atlas-line));
  color: var(--atlas-error);
}
.extension-actions {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: flex-end;
  min-width: 96px;
}
.extension-open-hint {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  color: var(--atlas-faint);
  font-size: 12px;
}
.catalog-pagination {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 16px;
  color: var(--atlas-muted);
  font-size: 11px;
}
@media (pointer: coarse) {
  .catalog-status button {
    min-height: 44px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .catalog-skeleton {
    animation: none;
  }
}
</style>
