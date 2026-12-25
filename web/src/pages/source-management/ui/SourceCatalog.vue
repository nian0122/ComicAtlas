<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import {
  contentWarningLabel,
  contentWarningOptions,
  languageLabel,
  type ContentWarning,
  type MihonHostStatus,
  type MihonRepository,
} from '@/entities/online-source'
import { AppButton } from '@/shared/ui/button'
import {
  ManagementBadge,
  ManagementAppliedFilters,
  ManagementCallout,
  ManagementEmpty,
  ManagementIcon,
  ManagementLedgerLoading,
  taskStageLabel,
} from '@/shared/ui/management'
import { AppPagination } from '@/shared/ui/pagination'
import { AppSearch } from '@/shared/ui/search'
import { AppSegmented } from '@/shared/ui/segmented'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import { IdentityTile } from '@/shared/ui/identity-tile'
import {
  EXTENSION_PAGE_SIZE,
  extensionDisplayName,
  extensionLanguageOptions,
  extensionPage,
  extensionRepositoryOptions,
  extensionStatusCounts,
  filterExtensions,
  type ExtensionFilter,
  type ExtensionStatusFilter,
  type ExtensionView,
} from '../model/extension-catalog'
import type { ExtensionTask } from '../model/use-mihon-extensions'

const props = defineProps<{
  views: ExtensionView[]
  host: MihonHostStatus | null
  repositories: MihonRepository[]
  repositoryError: string
  catalogLoading: boolean
  catalogLoaded: boolean
  catalogError: string
  pending: Record<string, ExtensionTask>
  errors: Record<string, string>
  selectedPackage: string
}>()
const emit = defineEmits<{
  load: []
  install: [view: ExtensionView]
  inspect: [packageName: string]
  'manage-repositories': []
}>()

const query = ref('')
const language = ref('')
const warning = ref<ContentWarning | ''>('')
const status = ref<ExtensionStatusFilter>('all')
const repository = ref('')
const page = ref(1)

function extensionFilter(overrides: Partial<ExtensionFilter> = {}) {
  return filterExtensions(props.views, {
    query: query.value,
    language: language.value,
    status: status.value,
    warning: warning.value,
    repository: repository.value,
    ...overrides,
  })
}

/** 每个维度只在其余条件生效、自身清空的范围里统计，计数会随其他筛选收敛。 */
const repositoryScope = computed(() => extensionFilter({ repository: '' }))
const repositoryOptions = computed(() => extensionRepositoryOptions(repositoryScope.value))
const repositorySelectOptions = computed<AppSelectOption[]>(() => {
  const options = repositoryOptions.value.map((option) => ({
    value: option.id,
    label: `${option.label}（${option.count}）`,
  }))
  if (repository.value && !repositoryOptions.value.some((option) => option.id === repository.value)) {
    const selected = props.repositories.find((item) => item.id === repository.value)
    options.push({ value: repository.value, label: `${selected?.name || selected?.url || repository.value}（0）` })
  }
  return [{ value: '', label: `全部仓库（${props.repositories.length}）` }, ...options]
})

const languageScope = computed(() => extensionFilter({ language: '' }))
const languageOptions = computed(() => extensionLanguageOptions(languageScope.value))
const languageSelectOptions = computed<AppSelectOption[]>(() => {
  const options = languageOptions.value.map((option) => ({
    value: option.label,
    label: `${option.label}（${option.count}）`,
  }))
  // 查询把已选语言收窄到 0 时仍保留该选项，避免触发器退回「请选择」却继续筛选。
  if (language.value && !languageOptions.value.some((option) => option.label === language.value))
    options.push({ value: language.value, label: `${language.value}（0）` })
  return [{ value: '', label: `全部语言（${languageScope.value.length}）` }, ...options]
})

const warningScope = computed(() => extensionFilter({ warning: '' }))
const warnings = computed(() => contentWarningOptions(warningScope.value))
const hasWarnings = computed(() => props.views.some((view) => Boolean(view.contentWarning)))
const warningSelectOptions = computed<AppSelectOption[]>(() => {
  const options = warnings.value.map((option) => ({
    value: option.value,
    label: `${option.label}（${option.count}）`,
  }))
  if (warning.value && !warnings.value.some((option) => option.value === warning.value))
    options.push({ value: warning.value, label: `${contentWarningLabel(warning.value)}（0）` })
  return [{ value: '', label: `全部分级（${warningScope.value.length}）` }, ...options]
})

const statusScope = computed(() => extensionFilter({ status: 'all' }))
const counts = computed(() => extensionStatusCounts(statusScope.value))
const filtered = computed(() => extensionFilter())
const paged = computed(() => extensionPage(filtered.value, page.value))
const statusOptions = computed(() => [
  { value: 'all' as const, label: '全部', count: counts.value.all, testId: 'extension-status-all' },
  { value: 'installed' as const, label: '已安装', count: counts.value.installed, testId: 'extension-status-installed' },
  { value: 'updates' as const, label: '可更新', count: counts.value.updates, testId: 'extension-status-updates' },
])
const hasFilters = computed(() =>
  Boolean(query.value.trim() || language.value || warning.value || status.value !== 'all' || repository.value),
)
const appliedFilters = computed(() => {
  const applied: { key: string; label: string }[] = []
  if (repository.value) {
    const selected = props.repositories.find((item) => item.id === repository.value)
    applied.push({ key: 'repository', label: `仓库：${selected?.name || selected?.url || repository.value}` })
  }
  if (language.value) applied.push({ key: 'language', label: `语言：${language.value}` })
  if (warning.value) applied.push({ key: 'warning', label: `分级：${contentWarningLabel(warning.value)}` })
  if (status.value !== 'all') {
    const label = statusOptions.value.find((option) => option.value === status.value)?.label || status.value
    applied.push({ key: 'status', label: `状态：${label}` })
  }
  return applied
})

function installLabel(view: ExtensionView) {
  return view.installed ? '更新' : '安装'
}

function inspectLabel(view: ExtensionView) {
  const state = view.installed ? (view.hasUpdate ? '，可更新' : '，已安装') : '，未安装'
  return `查看 ${extensionDisplayName(view)}${state}`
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

function setStatus(value: string) {
  status.value = value as ExtensionStatusFilter
}

function setWarning(value: unknown) {
  warning.value = (value ?? '') as ContentWarning | ''
}

/** 安全是默认分级，不额外占一个徽标；只提示混合与成人。 */
function warningBadge(view: ExtensionView) {
  return view.contentWarning === 'SAFE' ? '' : contentWarningLabel(view.contentWarning)
}

function warningTone(view: ExtensionView) {
  return view.contentWarning === 'NSFW' ? 'danger' : 'warning'
}

function languageSummary(view: ExtensionView) {
  const labels = [...new Set(view.sources.map((source) => languageLabel(source.language)))]
  return labels.length ? labels.join(' / ') : '—'
}

function resetFilters() {
  query.value = ''
  language.value = ''
  warning.value = ''
  status.value = 'all'
  repository.value = ''
}

function removeFilter(key: string) {
  if (key === 'repository') repository.value = ''
  else if (key === 'language') language.value = ''
  else if (key === 'warning') warning.value = ''
  else if (key === 'status') status.value = 'all'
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
  <div class="catalog" data-testid="extension-catalog">
    <ManagementCallout v-if="catalogError" class="catalog-error" tone="error" role="alert" data-testid="mihon-error">
      <span>{{ catalogError }}</span>
      <template #actions>
        <AppButton size="sm" :loading="catalogLoading" @click="emit('load')">重新读取目录</AppButton>
      </template>
    </ManagementCallout>
    <ManagementCallout
      v-if="repositoryError"
      class="catalog-error"
      tone="error"
      role="alert"
      data-testid="repository-action-error"
    >
      {{ repositoryError }}
    </ManagementCallout>

    <div
      v-if="views.length || repositories.length"
      class="mw-ledger-toolbar catalog-toolbar"
      role="toolbar"
      aria-label="扩展筛选"
    >
      <template v-if="views.length">
        <AppSearch
          v-model="query"
          class="mw-ledger-search catalog-search"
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
      </template>
      <div class="mw-ledger-tail catalog-toolbar-tail">
        <AppSegmented
          v-if="views.length"
          class="mw-ledger-status"
          :model-value="status"
          :options="statusOptions"
          label="扩展状态筛选"
          @update:model-value="setStatus"
        />
        <div class="catalog-toolbar-end">
          <span v-if="views.length" class="mw-ledger-total catalog-total"
            ><b>{{ filtered.length }}</b> / {{ views.length }} 个扩展</span
          >
          <AppButton
            v-if="hasFilters"
            variant="text"
            class="mw-ledger-clear"
            data-testid="extension-clear-filters"
            @click="resetFilters()"
          >
            清除筛选
          </AppButton>
          <AppButton data-testid="repository-manage" @click="emit('manage-repositories')">
            <ManagementIcon name="settings" :size="15" />
            管理仓库
            <span class="mw-ledger-count">{{ repositories.length }}</span>
          </AppButton>
        </div>
      </div>
    </div>

    <ManagementAppliedFilters
      :filters="appliedFilters"
      test-id-prefix="extension-filter"
      focus-fallback="[data-testid='extension-search'] input"
      @remove="removeFilter"
    />

    <ManagementCallout
      v-if="!repositories.length && views.length"
      class="repository-inline"
      tone="warning"
      data-testid="repository-empty-inline"
    >
      <span>尚未添加扩展仓库，已安装扩展可继续使用，但无法检查更新。</span>
      <template #actions>
        <AppButton size="sm" data-testid="repository-empty-inline-add" @click="emit('manage-repositories')">
          添加扩展仓库
        </AppButton>
      </template>
    </ManagementCallout>

    <ManagementLedgerLoading v-if="catalogLoading && !views.length" label="正在读取扩展仓库目录…" :rows="4" />

    <ManagementEmpty
      v-else-if="!repositories.length && !views.length"
      title="还没有扩展仓库"
      description="添加一个扩展仓库后即可浏览和安装扩展。"
      icon="puzzle"
      data-testid="repository-empty"
    >
      <AppButton variant="primary" data-testid="repository-empty-add" @click="emit('manage-repositories')">
        添加扩展仓库
      </AppButton>
    </ManagementEmpty>

    <ManagementEmpty
      v-else-if="!catalogLoaded && !views.length"
      title="还没有读取扩展目录"
      description="目录来自扩展仓库，读取后可按名称、语言、分级、仓库和安装状态筛选。"
      icon="puzzle"
    >
      <AppButton variant="primary" :loading="catalogLoading" @click="emit('load')">
        {{ catalogLoading ? '正在读取…' : '读取扩展目录' }}
      </AppButton>
    </ManagementEmpty>

    <ManagementEmpty
      v-else-if="!views.length"
      title="仓库没有收录扩展"
      description="检查扩展仓库地址，或稍后重新读取目录。"
      icon="puzzle"
      data-testid="mihon-catalog-empty"
    />

    <ManagementEmpty
      v-else-if="!filtered.length"
      title="没有匹配的扩展"
      description="换个关键词、仓库、语言、分级或状态，或者清除筛选。"
      icon="search"
      data-testid="extension-no-match"
    >
      <AppButton @click="resetFilters()">清除筛选</AppButton>
    </ManagementEmpty>

    <template v-else>
      <div class="mw-ledger-table-wrap catalog-table-wrap">
        <table class="mw-ledger-table catalog-table" aria-label="扩展目录列表">
          <thead>
            <tr>
              <th scope="col" class="catalog-col-extension">扩展</th>
              <th scope="col">版本</th>
              <th scope="col">语言</th>
              <th scope="col">来源</th>
              <th scope="col">仓库</th>
              <th scope="col" class="mw-ledger-action-col">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="view in paged.items"
              :key="view.packageName"
              class="extension-row"
              :class="{ 'is-selected': selectedPackage === view.packageName }"
              :data-testid="`extension-row-${view.packageName}`"
            >
              <td class="catalog-col-extension">
                <div class="mw-ledger-identity catalog-extension">
                  <IdentityTile :name="extensionDisplayName(view)" :url="view.iconUrl" :size="38" />
                  <div class="mw-ledger-copy">
                    <div class="mw-ledger-nameline">
                      <span class="mw-ledger-name">{{ extensionDisplayName(view) }}</span>
                      <ManagementBadge v-if="view.hasUpdate" tone="warning">可更新</ManagementBadge>
                      <ManagementBadge v-else-if="view.installed" tone="success">已安装</ManagementBadge>
                      <ManagementBadge v-else>未安装</ManagementBadge>
                      <ManagementBadge
                        v-if="warningBadge(view)"
                        :tone="warningTone(view)"
                        :data-testid="`extension-warning-${view.packageName}`"
                      >
                        {{ warningBadge(view) }}
                      </ManagementBadge>
                    </div>
                    <span class="mw-ledger-code">{{ view.packageName }}</span>
                    <span v-if="pending[view.packageName]?.stage" class="catalog-stage">
                      {{ taskStageLabel(pending[view.packageName]!.stage) }}
                    </span>
                    <span v-if="errors[view.packageName]" class="mw-ledger-error" role="alert">
                      {{ errors[view.packageName] }}
                    </span>
                  </div>
                </div>
              </td>
              <td>
                <div class="catalog-version-cell">
                  <span class="catalog-version">v{{ view.versionName }}</span>
                  <span v-if="view.extensionApi" class="mw-ledger-code">API {{ view.extensionApi }}</span>
                </div>
              </td>
              <td>
                <span class="mw-ledger-data">{{ languageSummary(view) }}</span>
              </td>
              <td>
                <span class="mw-ledger-data">{{ view.sources.length ? `${view.sources.length} 个来源` : '—' }}</span>
              </td>
              <td class="catalog-repository-cell">
                <ManagementBadge v-if="view.repositoryMissing" tone="danger">仓库已移除</ManagementBadge>
                <span v-else class="mw-ledger-muted catalog-repository" :title="view.repositoryName">
                  {{ view.repositoryName || '—' }}
                </span>
              </td>
              <td class="mw-ledger-action-col">
                <div class="mw-ledger-actions">
                  <AppButton
                    size="sm"
                    variant="text"
                    class="extension-open"
                    :aria-label="inspectLabel(view)"
                    :aria-expanded="selectedPackage === view.packageName"
                    aria-controls="mw-inspector"
                    @click="emit('inspect', view.packageName)"
                  >
                    查看
                  </AppButton>
                  <AppButton
                    v-if="pending[view.packageName]"
                    size="sm"
                    loading
                    disabled
                    :data-testid="`extension-install-${view.packageName}`"
                  >
                    {{ pending[view.packageName]!.update ? '更新中…' : '安装中…' }}
                  </AppButton>
                  <AppButton
                    v-else-if="!view.installed || view.hasUpdate"
                    size="sm"
                    :disabled="Boolean(installBlocked(view))"
                    :title="installBlocked(view) || installLabel(view)"
                    :aria-label="`${installLabel(view)} ${extensionDisplayName(view)}`"
                    :data-testid="`extension-install-${view.packageName}`"
                    @click="emit('install', view)"
                  >
                    {{ installLabel(view) }}
                  </AppButton>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="paged.pages > 1" class="catalog-pagination">
        <span>第 {{ paged.page }} / {{ paged.pages }} 页</span>
        <AppPagination :page="paged.page" :pages="paged.pages" label="扩展目录分页" @change="page = $event" />
      </div>
    </template>
  </div>
</template>

<style scoped>
.catalog {
  margin-top: 16px;
  min-width: 0;
}
.catalog-error {
  margin-top: 12px;
}
.catalog-error:first-child {
  margin-top: 0;
}
.catalog-toolbar {
  margin-top: 0;
}
.catalog-search {
  flex: 1 1 200px;
  max-width: 250px;
}
.catalog-toolbar-end {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 12px;
}
.repository-inline {
  margin-top: 12px;
}
.catalog-table-wrap {
  margin-top: 16px;
}
.catalog-table {
  min-width: 820px;
}
.catalog-col-extension {
  min-width: 272px;
}
.catalog-extension {
  min-width: 240px;
}
.catalog-version-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  white-space: nowrap;
}
.catalog-version {
  font-family: var(--atlas-mono);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  line-height: 1.5;
}
.catalog-stage {
  color: var(--atlas-warning);
  font-size: 11px;
  line-height: 1.5;
}
.catalog-repository-cell {
  max-width: 190px;
}
.catalog-repository {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.extension-row.is-selected {
  background: var(--atlas-selected);
  box-shadow: inset 2px 0 0 var(--atlas-accent);
}
.extension-open {
  color: var(--atlas-muted);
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
  .catalog-status :deep(button) {
    min-height: 44px;
  }
}
</style>
