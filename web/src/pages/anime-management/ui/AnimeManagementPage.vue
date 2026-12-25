<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { AnimeManagementPanel } from '@/features/manage-anime-plugins'
import { AnimeSourcesPanel } from '@/features/manage-anime-sources'
import { ManagementTabs } from '@/shared/ui/management'
import { ManagementShell } from '@/widgets/management-shell'
import { animeManagementTabLocation, readAnimeManagementTab, type AnimeManagementTab } from '../model/tab'

const route = useRoute()
const router = useRouter()
const panel = ref<InstanceType<typeof AnimeManagementPanel>>()
const sourcesPanel = ref<InstanceType<typeof AnimeSourcesPanel>>()

const activeTab = computed<AnimeManagementTab>(() => readAnimeManagementTab(route.query))
const tabs = computed(() => [
  { id: 'plugins', label: '插件', count: panel.value?.pluginCount ?? null },
  { id: 'repositories', label: '仓库', count: panel.value?.repositoryCount ?? null },
  { id: 'sources', label: '来源', count: sourcesPanel.value?.sourceCount ?? null },
])
const pageMeta = computed(() => {
  if (activeTab.value === 'sources') {
    return sourcesPanel.value?.loaded ? `${sourcesPanel.value.sourceCount ?? 0} 个来源` : ''
  }
  return panel.value?.meta ?? ''
})
const refreshing = computed(() =>
  activeTab.value === 'sources' ? (sourcesPanel.value?.refreshing ?? false) : (panel.value?.refreshing ?? false),
)

// 只把非默认值或非法值归一掉；仓库/来源页签的规范地址保留各自查询参数。
watch(
  () => route.query.tab,
  (tab) => {
    if (tab !== undefined && tab !== 'repositories' && tab !== 'sources')
      void router.replace(animeManagementTabLocation('plugins'))
  },
  { immediate: true },
)

function selectTab(next: string) {
  const value: AnimeManagementTab = next === 'repositories' || next === 'sources' ? next : 'plugins'
  if (value === activeTab.value) return
  void router.replace(animeManagementTabLocation(value))
}

function refreshCurrent() {
  if (activeTab.value === 'sources') void sourcesPanel.value?.refresh()
  else void panel.value?.refresh()
}

function navigate(section: string) {
  if (section === 'anime') return
  void router.push(section === 'library' ? '/manage' : `/manage/${section}`)
}
</script>

<template>
  <ManagementShell
    section="anime"
    title="动漫管理"
    :meta="pageMeta"
    :active-tasks="0"
    :busy="false"
    :inspector="false"
    :outline="false"
    :refreshing="refreshing"
    @section="navigate"
    @refresh="refreshCurrent()"
  >
    <div class="mw-content">
      <AnimeManagementPanel ref="panel" :tab="activeTab" @repositories="selectTab('repositories')">
        <template #tabs>
          <ManagementTabs
            :tabs="tabs"
            :model-value="activeTab"
            label="动漫管理视图"
            id-prefix="anime"
            test-id-prefix="tab"
            @update:model-value="selectTab"
          />
        </template>
        <template #sources>
          <AnimeSourcesPanel ref="sourcesPanel" @plugins="selectTab('plugins')" />
        </template>
      </AnimeManagementPanel>
    </div>
  </ManagementShell>
</template>
