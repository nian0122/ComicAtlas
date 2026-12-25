<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import {
  filterBySourceGroup,
  sourceGroupOptions,
  type OnlineMangaSummary,
  type OnlineSource,
  type SourceIdentity,
} from '@/entities/online-source'
import { IdentityTile } from '@/shared/ui/identity-tile'
import { ManagementIcon } from '@/shared/ui/management'
import { ReadingToolbar } from '@/shared/ui/reading'
import { AppSearch } from '@/shared/ui/search'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import { AppButton } from '@/shared/ui/button'
import { onlineSurfaceConfig, type OnlineSurface } from '../model/surface'
import OnlineIcon from './OnlineIcon.vue'
import type { MultiSourceGroup } from '../model/use-multi-source-search'
import GlobalSearchResults from './GlobalSearchResults.vue'
import SourceGrid from './SourceGrid.vue'

const props = defineProps<{
  sources: OnlineSource[]
  identities: Record<string, SourceIdentity>
  loading: boolean
  error: string
  lastSource: OnlineSource | null
  keyword: string
  group: string
  searching: boolean
  groups: MultiSourceGroup[]
  surface?: OnlineSurface
}>()
const emit = defineEmits<{
  submit: [keyword: string]
  groupChange: [group: string]
  clearSearch: []
  openSource: [source: OnlineSource]
  openWork: [sourceId: string, item: OnlineMangaSummary]
  openSourceById: [sourceId: string]
  retryGroup: [sourceId: string]
  retrySources: []
}>()

const groupChoices = computed(() => sourceGroupOptions(props.sources))
const groupOptions = computed<AppSelectOption[]>(() => [
  { value: '', label: '全部书源' },
  ...groupChoices.value.map((choice) => ({ value: choice.name, label: `${choice.name} · ${choice.count}` })),
])
const reader = () => props.surface === 'reader'
const managementLinks = computed(() => onlineSurfaceConfig(props.surface ?? 'management').managementLinks)
const activeGroup = computed(() =>
  props.group && groupChoices.value.some((group) => group.name === props.group) ? props.group : '',
)
const visibleSources = computed(() => filterBySourceGroup(props.sources, activeGroup.value))
const searchPlaceholder = computed(() => (activeGroup.value ? `在「${activeGroup.value}」中搜索` : '搜索全部书源'))

const input = ref(props.keyword)
watch(
  () => props.keyword,
  (value) => {
    input.value = value
  },
)

function submit() {
  const value = input.value.trim()
  if (!value || !visibleSources.value.length) return
  emit('submit', value)
}

function selectGroup(group: string) {
  if (group === activeGroup.value) return
  emit('groupChange', group)
}

function onInput() {
  if (!input.value.trim() && props.keyword) emit('clearSearch')
}
</script>

<template>
  <section class="online-browse" :class="{ 'online-browse--reader': reader() }" aria-label="浏览书源">
    <ReadingToolbar :in-header="false" :class="{ 'online-scope--reader': reader() }">
      <div v-if="!reader() && groupChoices.length" class="online-scope" role="group" aria-label="搜索范围">
        <span class="online-scope-label">搜索范围</span>
        <button
          type="button"
          class="online-scope-chip"
          :aria-pressed="!activeGroup"
          data-testid="online-scope-all"
          @click="selectGroup('')"
        >
          全部书源<span>{{ sources.length }}</span>
        </button>
        <button
          v-for="choice in groupChoices"
          :key="choice.name"
          type="button"
          class="online-scope-chip"
          :aria-pressed="activeGroup === choice.name"
          :data-testid="`online-scope-${choice.name}`"
          @click="selectGroup(choice.name)"
        >
          {{ choice.name }}<span>{{ choice.count }}</span>
        </button>
      </div>
      <template #search>
        <div class="online-search">
          <AppSelect
            v-if="reader() && groupChoices.length"
            :model-value="activeGroup"
            :options="groupOptions"
            class="online-scope-inline"
            label="搜索范围"
            variant="inline"
            @update:model-value="selectGroup(String($event ?? ''))"
          />
          <AppSearch
            v-model="input"
            :label="searchPlaceholder"
            :placeholder="searchPlaceholder"
            data-testid="online-global-search"
            @search="onInput()"
            @submit="submit()"
          />
          <AppButton
            :variant="reader() ? 'secondary' : 'primary'"
            :disabled="searching || !input.trim() || !visibleSources.length"
            data-testid="online-global-submit"
            @click="submit()"
          >
            {{ searching ? '正在搜索…' : '搜索' }}
          </AppButton>
        </div>
      </template>
    </ReadingToolbar>

    <div v-if="lastSource && !keyword" class="online-continue">
      <span>上次使用</span>
      <button type="button" data-testid="online-continue" @click="emit('openSource', lastSource)">
        <IdentityTile :name="lastSource.name" :url="identities[lastSource.id]?.iconUrl" :size="22" />
        <span>{{ lastSource.name }}</span>
        <OnlineIcon v-if="reader()" name="right" :size="14" />
        <ManagementIcon v-else name="right" :size="14" />
      </button>
    </div>

    <GlobalSearchResults
      v-if="keyword"
      :surface="surface"
      :keyword="keyword"
      :scope-label="activeGroup"
      :groups="groups"
      :searching="searching"
      :sources="sources"
      :identities="identities"
      @back="emit('clearSearch')"
      @open-work="(sourceId, item) => emit('openWork', sourceId, item)"
      @open-source="emit('openSourceById', $event)"
      @retry="emit('retryGroup', $event)"
    />

    <template v-else>
      <div v-if="!reader()" class="online-sources-head">
        <h2>{{ activeGroup || '书源' }}</h2>
        <span>{{ visibleSources.length }} 个已启用</span>
      </div>
      <SourceGrid
        :surface="surface"
        :sources="visibleSources"
        :identities="identities"
        :loading="loading"
        :error="error"
        @open="emit('openSource', $event)"
        @retry="emit('retrySources')"
      />
      <p v-if="managementLinks" class="online-manage">
        需要安装扩展或调整来源？<RouterLink to="/manage/sources">去书源管理</RouterLink>
      </p>
    </template>
  </section>
</template>

<style scoped>
.online-scope {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-bottom: 12px;
}
.online-scope-label {
  margin-right: 2px;
  color: var(--atlas-faint);
  font-size: 11px;
}
.online-scope-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 28px;
  padding: 0 9px;
  border: 1px solid var(--atlas-line);
  border-radius: 6px;
  background: transparent;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 11px;
  cursor: pointer;
}
.online-scope-chip:hover {
  border-color: var(--atlas-control-border-hover);
  color: var(--atlas-text);
}
.online-scope-chip[aria-pressed='true'] {
  border-color: var(--atlas-accent);
  background: var(--atlas-selected);
  color: var(--atlas-text);
}
.online-scope-chip span {
  color: var(--atlas-faint);
  font-variant-numeric: tabular-nums;
}
.online-scope-chip[aria-pressed='true'] span {
  color: var(--atlas-muted);
}
.online-scope-chip:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.online-search {
  display: flex;
  align-items: center;
  gap: 10px;
  max-width: 640px;
}
.online-browse--reader .online-search {
  max-width: 780px;
}
.online-browse--reader :deep(.reading-tools) {
  margin-bottom: 16px;
}
.online-scope-inline {
  flex: none;
  max-width: 120px;
}
@media (min-width: 900px) {
  .online-scope-inline {
    max-width: 240px;
  }
}
@media (max-width: 899px) {
  .online-browse--reader :deep(.reading-tools) {
    margin-bottom: 0;
  }
}
.online-scope--reader .app-select-trigger {
  min-height: 44px;
  max-width: min(240px, 55vw);
  letter-spacing: 0;
}
.online-browse--reader .online-continue {
  margin-top: 14px;
  color: var(--atlas-faint);
}
.online-browse--reader .online-continue button {
  min-height: 44px;
  padding: 0 10px 0 4px;
  border: 1px solid var(--atlas-line);
  border-radius: 0;
  background: transparent;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 11.5px;
}
.online-search :deep(.atlas-search) {
  flex: 1;
}
.online-continue {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: 12px;
  color: var(--atlas-faint);
  font-size: 11px;
}
.online-continue button {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 30px;
  padding: 0 10px 0 4px;
  border: 1px solid var(--atlas-line);
  border-radius: 6px;
  background: transparent;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.online-continue button:hover {
  border-color: var(--atlas-control-border-hover);
  color: var(--atlas-text);
}
.online-continue button:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.online-sources-head {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin-top: 26px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--atlas-line);
}
.online-sources-head h2 {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}
.online-sources-head span {
  color: var(--atlas-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.online-manage {
  margin: 22px 0 0;
  color: var(--atlas-faint);
  font-size: 11px;
}
.online-manage a {
  display: inline-flex;
  align-items: center;
  min-height: 44px;
  margin-left: 3px;
  color: var(--atlas-muted);
}
.online-manage a:hover {
  color: var(--atlas-accent);
}
</style>
