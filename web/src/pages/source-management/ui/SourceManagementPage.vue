<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { useRouter } from 'vue-router'
import type { OnlineRule } from '@/entities/online-source'
import { ManagementShell } from '@/widgets/management-shell'
import { AppButton } from '@/shared/ui/button'
import { ManagementCallout, ManagementIcon, ManagementTabs } from '@/shared/ui/management'
import ExtensionInspector from './ExtensionInspector.vue'
import ExtensionRepositoryDialog from './ExtensionRepositoryDialog.vue'
import ExtensionStatus from './ExtensionStatus.vue'
import SourceCatalog from './SourceCatalog.vue'
import SourceGroupDialog from './SourceGroupDialog.vue'
import SourceHelpDialog from './SourceHelpDialog.vue'
import SourceImportDialog from './SourceImportDialog.vue'
import SourceList from './SourceList.vue'
import SourceRuleDialog from './SourceRuleDialog.vue'
import { useMihonExtensions } from '../model/use-mihon-extensions'
import { useSourceManagement } from '../model/use-source-management'

const router = useRouter()

const {
  sources,
  loading: sourcesLoading,
  loadError: sourcesError,
  notice: sourceNotice,
  actionError: sourceActionError,
  pending: sourcePending,
  selected: sourceSelected,
  groupOpen,
  groupDraft,
  groupTargets,
  groupOptions,
  importOpen,
  batchDraft,
  importing,
  importErrors,
  exporting,
  load: loadSources,
  openImport,
  closeImport,
  changeBatchFiles,
  importRules,
  exportRules,
  setEnabled,
  setEnabledMany,
  setHidden,
  toggleSelect,
  selectAll,
  deselectAll,
  clearSelection,
  openGroupDialog,
  closeGroupDialog,
  submitGroup,
  moveToUngrouped,
  ruleOpen,
  ruleSource,
  ruleDraft,
  ruleLoading,
  ruleSaving,
  ruleDeleting,
  ruleError,
  openRuleEditor,
  closeRuleEditor,
  saveRuleDraft,
  deleteRuleSource,
} = useSourceManagement()

const {
  status,
  views,
  pending,
  errors,
  removing,
  statusLoading,
  catalogLoading,
  catalogLoaded,
  statusError,
  catalogError,
  actionError: extensionActionError,
  notice: extensionNotice,
  host,
  repositories,
  repositoryBusy,
  repositoryError,
  clearRepositoryError,
  loadStatus,
  loadCatalog,
  refresh: refreshExtensions,
  install,
  remove,
  addRepository,
  removeRepository,
  confirmRepository,
} = useMihonExtensions({ onChange: () => void loadSources(true) })

type Tab = 'sources' | 'extensions'
const tab = ref<Tab>('sources')
const selectedPackage = ref('')
const packageFilter = ref('')
const helpOpen = ref(false)
const repositoryDialogOpen = ref(false)
const catalog = ref<InstanceType<typeof SourceCatalog>>()
let lastInspected = ''

const selectedExtension = computed(() => views.value.find((view) => view.packageName === selectedPackage.value) ?? null)
const selectedPending = computed(() => pending.value[selectedPackage.value] ?? null)
const selectedError = computed(() => errors.value[selectedPackage.value] ?? '')
const selectedRepository = computed(
  () => repositories.value.find((repository) => repository.id === selectedExtension.value?.repositoryId) ?? null,
)
const canInstall = computed(() => {
  if (host.value?.state !== 'ready' || !selectedExtension.value) return false
  return selectedRepository.value?.confirmed === true
})
const installHint = computed(() => {
  if (host.value?.state !== 'ready') return '扩展宿主不可用'
  if (!selectedExtension.value) return ''
  if (!selectedRepository.value) return selectedExtension.value.repositoryId ? '扩展仓库已移除' : '请先添加扩展仓库'
  if (!selectedRepository.value.confirmed) return '请先确认该仓库的签名指纹'
  return ''
})
const packageLabel = computed(
  () => sources.value.find((source) => source.packageName === packageFilter.value)?.extensionName ?? '',
)
const installedCount = computed(() => status.value?.installed.length ?? 0)
const enabledCount = computed(() => sources.value.filter((source) => source.enabled).length)
const hiddenCount = computed(() => sources.value.filter((source) => source.hidden).length)
const extensionIcons = computed(() => {
  const icons: Record<string, string> = {}
  for (const view of views.value) if (view.iconUrl) icons[view.packageName] = view.iconUrl
  return icons
})
const pageMeta = computed(() => {
  if (tab.value === 'sources')
    return sources.value.length ? `${enabledCount.value} 个启用 · ${hiddenCount.value} 个已隐藏` : ''
  if (!installedCount.value) return ''
  return catalogLoaded.value
    ? `${views.value.length} 个扩展 · ${installedCount.value} 个已安装`
    : `${installedCount.value} 个扩展已安装`
})
const refreshing = computed(() => {
  if (tab.value === 'sources') return sourcesLoading.value
  return catalogLoading.value || statusLoading.value
})

function clearSelectionAndFocus() {
  clearSelection()
  void nextTick(() => {
    const target =
      document.querySelector<HTMLElement>('[data-testid="source-select-all"]') ??
      document.querySelector<HTMLElement>('[data-testid="source-search"] input')
    target?.focus()
  })
}

async function focusInspector() {
  document.querySelector<HTMLElement>('[data-testid="extension-inspector-title"]')?.focus()
}

async function ensureCatalog() {
  if (catalogLoaded.value) return
  await loadCatalog()
}

const tabs = computed(() => [
  {
    id: 'sources',
    label: '书源',
    count: sourcesError.value && !sources.value.length ? null : sources.value.length,
  },
  {
    id: 'extensions',
    label: '扩展',
    count: catalogLoaded.value || installedCount.value ? views.value.length : null,
  },
])

function selectTab(next: string) {
  const value = next as Tab
  tab.value = value
  if (value === 'extensions') {
    void ensureCatalog()
  } else selectedPackage.value = ''
}

function refreshCurrent() {
  if (tab.value === 'sources') void loadSources()
  else void refreshExtensions()
}

function navigate(section: string) {
  if (section === 'sources') return
  void router.push(section === 'library' ? '/manage' : `/manage/${section}`)
}

async function openExtension(packageName: string) {
  lastInspected = packageName
  selectTab('extensions')
  selectedPackage.value = packageName
  await ensureCatalog()
  await nextTick()
  void catalog.value?.reveal(packageName)
  await focusInspector()
}

async function inspectExtension(packageName: string) {
  lastInspected = packageName
  selectedPackage.value = packageName
  await nextTick()
  await focusInspector()
}

function closeInspector() {
  selectedPackage.value = ''
  const packageName = lastInspected
  if (!packageName) return
  void nextTick(() =>
    document.querySelector<HTMLElement>(`[data-testid="extension-row-${packageName}"] .extension-open`)?.focus(),
  )
}

async function submitImport() {
  if (await importRules()) tab.value = 'sources'
}

function installExtension() {
  if (selectedExtension.value) void install(selectedExtension.value)
}

function removeExtension() {
  if (selectedExtension.value) void remove(selectedExtension.value)
}

function showPackageSources() {
  if (!selectedExtension.value) return
  tab.value = 'sources'
  packageFilter.value = selectedExtension.value.packageName
  selectedPackage.value = ''
  void nextTick(() => document.querySelector<HTMLElement>('[data-testid="source-search"] input')?.focus())
}

function openRepositoryDialog() {
  clearRepositoryError()
  repositoryDialogOpen.value = true
}

function clearPackageFilter() {
  packageFilter.value = ''
}

function openSource(source: OnlineRule) {
  void router.push({ name: 'online', query: { source: source.id } })
}
</script>

<template>
  <ManagementShell
    section="sources"
    title="书源管理"
    :meta="pageMeta"
    :active-tasks="0"
    :busy="false"
    :inspector="tab === 'extensions' && !!selectedExtension"
    :outline="false"
    :refreshing="refreshing"
    @section="navigate"
    @refresh="refreshCurrent()"
    @inspector-close="closeInspector()"
  >
    <template #actions>
      <AppButton
        variant="secondary"
        aria-label="书源与扩展帮助"
        title="书源与扩展帮助"
        data-testid="source-help"
        @click="helpOpen = true"
      >
        <ManagementIcon name="info" :size="16" />帮助
      </AppButton>
      <AppButton v-if="tab === 'sources'" variant="primary" data-testid="source-import" @click="openImport">
        <ManagementIcon name="upload" :size="15" />导入书源规则
      </AppButton>
      <AppButton
        v-if="tab === 'sources' && sources.length"
        variant="secondary"
        :loading="exporting"
        :disabled="exporting"
        data-testid="source-export"
        @click="exportRules()"
      >
        <ManagementIcon v-if="!exporting" name="download" :size="15" />{{ exporting ? '正在导出…' : '导出规则' }}
      </AppButton>
    </template>
    <div class="mw-content">
      <ExtensionStatus
        :host="host"
        :repositories="repositories"
        :installed="installedCount"
        :busy="repositoryBusy"
        :status-loading="statusLoading"
        :status-error="statusError"
        @retry="loadStatus()"
        @confirm="confirmRepository"
      />
      <div class="source-tabs">
        <ManagementTabs
          :tabs="tabs"
          :model-value="tab"
          label="书源管理视图"
          id-prefix="source"
          test-id-prefix="tab"
          @update:model-value="selectTab"
        />
      </div>

      <ManagementCallout
        v-if="extensionActionError"
        class="source-tab-notice"
        tone="error"
        role="alert"
        data-testid="extension-action-error"
      >
        {{ extensionActionError }}
      </ManagementCallout>
      <ManagementCallout
        v-if="extensionNotice"
        class="source-tab-notice"
        tone="success"
        role="status"
        data-testid="extension-notice"
      >
        {{ extensionNotice }}
      </ManagementCallout>

      <div v-if="tab === 'sources'" id="source-panel-sources" role="tabpanel" aria-labelledby="source-tab-sources">
        <SourceList
          :sources="sources"
          :loading="sourcesLoading"
          :load-error="sourcesError"
          :notice="sourceNotice"
          :action-error="sourceActionError"
          :pending="sourcePending"
          :package-name="packageFilter"
          :package-label="packageLabel"
          :extension-icons="extensionIcons"
          :selected="sourceSelected"
          @refresh="loadSources()"
          @enable="setEnabled"
          @enable-many="setEnabledMany"
          @hide="setHidden"
          @toggle-select="toggleSelect"
          @select-all="selectAll"
          @deselect-all="deselectAll"
          @clear-select="clearSelectionAndFocus"
          @request-group="openGroupDialog"
          @ungroup="moveToUngrouped"
          @open="openSource"
          @edit-rule="openRuleEditor"
          @extension="openExtension"
          @clear-package="clearPackageFilter()"
          @import="openImport()"
          @browse-extensions="selectTab('extensions')"
        />
      </div>

      <div v-else id="source-panel-extensions" role="tabpanel" aria-labelledby="source-tab-extensions">
        <SourceCatalog
          ref="catalog"
          :views="views"
          :host="host"
          :repositories="repositories"
          :repository-error="repositoryError"
          :catalog-loading="catalogLoading"
          :catalog-loaded="catalogLoaded"
          :catalog-error="catalogError"
          :pending="pending"
          :errors="errors"
          :selected-package="selectedPackage"
          @load="loadCatalog()"
          @install="install"
          @inspect="inspectExtension"
          @manage-repositories="openRepositoryDialog"
        />
      </div>

      <ExtensionRepositoryDialog
        :open="repositoryDialogOpen"
        :repositories="repositories"
        :busy="repositoryBusy"
        :error="repositoryError"
        @close="repositoryDialogOpen = false"
        @add="addRepository"
        @remove="removeRepository"
      />

      <SourceGroupDialog
        :open="groupOpen"
        :count="groupTargets.length"
        :draft="groupDraft"
        :groups="groupOptions"
        @update:draft="groupDraft = $event"
        @close="closeGroupDialog()"
        @submit="submitGroup()"
      />
      <SourceImportDialog
        :open="importOpen"
        :draft="batchDraft"
        :importing="importing"
        :errors="importErrors"
        @update:draft="batchDraft = $event"
        @close="closeImport()"
        @files="changeBatchFiles"
        @import="submitImport()"
      />
      <SourceHelpDialog :open="helpOpen" @close="helpOpen = false" />
      <SourceRuleDialog
        :open="ruleOpen"
        :name="ruleSource?.name ?? ''"
        :source-id="ruleSource?.id ?? ''"
        :version="ruleSource?.version ?? ''"
        :draft="ruleDraft"
        :loading="ruleLoading"
        :saving="ruleSaving"
        :deleting="ruleDeleting"
        :error="ruleError"
        @update:draft="ruleDraft = $event"
        @close="closeRuleEditor()"
        @save="saveRuleDraft()"
        @delete="deleteRuleSource()"
      />
    </div>

    <template #inspector>
      <ExtensionInspector
        v-if="selectedExtension"
        :extension="selectedExtension"
        :pending="selectedPending"
        :can-install="canInstall"
        :install-hint="installHint"
        :error="selectedError"
        :removing="removing === selectedExtension.packageName"
        @close="closeInspector()"
        @install="installExtension()"
        @remove="removeExtension()"
        @sources="showPackageSources()"
      />
    </template>
  </ManagementShell>
</template>

<style scoped>
.source-tabs {
  margin-top: 16px;
}
.source-tab-notice {
  margin-top: 12px;
}
</style>
