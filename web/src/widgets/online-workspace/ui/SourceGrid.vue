<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { groupByLanguage, languageLabel, type OnlineSource, type SourceIdentity } from '@/entities/online-source'
import { IdentityTile } from '@/shared/ui/identity-tile'
import { ManagementIcon } from '@/shared/ui/management'
import type { OnlineSurface } from '../model/surface'
import OnlineIcon from './OnlineIcon.vue'
import OnlineState from './OnlineState.vue'

const props = defineProps<{
  sources: OnlineSource[]
  identities: Record<string, SourceIdentity>
  loading: boolean
  error: string
  surface?: OnlineSurface
}>()
defineEmits<{ open: [source: OnlineSource]; retry: [] }>()

const collator = new Intl.Collator('zh-Hans-CN', { numeric: true, sensitivity: 'base' })
const reader = () => props.surface === 'reader'
const sortedSources = computed(() => [...props.sources].sort((left, right) => collator.compare(left.name, right.name)))
const groups = computed(() => groupByLanguage(sortedSources.value))

function tileMeta(source: OnlineSource) {
  const extension = props.identities[source.id]?.extensionName
  return [extension && extension !== source.name ? extension : '', `v${source.version}`].filter(Boolean).join(' · ')
}

function readerMeta(source: OnlineSource) {
  const extension = props.identities[source.id]?.extensionName
  return [languageLabel(source.language), extension && extension !== source.name ? extension : '', `v${source.version}`]
    .filter(Boolean)
    .join(' · ')
}
</script>

<template>
  <div class="source-grid-wrap" :class="{ 'source-grid-wrap--reader': reader() }">
    <template v-if="reader()">
      <OnlineState v-if="loading && !sources.length" :surface="surface" loading>正在读取书源…</OnlineState>
      <OnlineState
        v-else-if="error"
        :surface="surface"
        error
        :title="error"
        action="重新读取"
        @action="$emit('retry')"
      />
      <OnlineState
        v-else-if="!sources.length"
        :surface="surface"
        title="还没有可用书源"
        message="安装扩展或导入书源规则后，已启用的来源会出现在这里。"
        test-id="online-empty-sources"
      >
        <RouterLink class="source-manage-link" to="/manage/sources">去书源管理</RouterLink>
      </OnlineState>
      <div v-else class="source-directory">
        <header class="source-directory-head">
          <h2>书源</h2>
          <span>{{ sources.length }} 个已启用</span>
        </header>
        <div class="source-directory-list">
          <button
            v-for="source in sortedSources"
            :key="source.id"
            type="button"
            class="source-row"
            :data-testid="`source-tile-${source.id}`"
            @click="$emit('open', source)"
          >
            <IdentityTile :name="source.name" :url="identities[source.id]?.iconUrl" :size="36" />
            <span class="source-copy">
              <b>{{ source.name }}</b>
              <small>{{ readerMeta(source) }}</small>
            </span>
            <OnlineIcon name="right" :size="15" class="source-arrow" />
          </button>
        </div>
      </div>
    </template>

    <template v-else>
      <div v-if="loading && !sources.length" class="source-grid-loading" role="status">
        <span class="source-grid-loading-text">正在读取书源…</span>
        <span v-for="index in 6" :key="index" class="source-grid-skeleton" aria-hidden="true" />
      </div>

      <div v-else-if="error" class="mw-error" role="alert">
        {{ error }}<button class="mw-button" @click="$emit('retry')">重新读取</button>
      </div>

      <div v-else-if="!sources.length" class="mw-empty" data-testid="online-empty-sources">
        <ManagementIcon name="globe" :size="22" />
        <h2>没有可用书源</h2>
        <p>安装扩展或导入书源规则后，已启用的来源会出现在这里。</p>
        <RouterLink class="mw-button mw-button-primary" to="/manage/sources">去书源管理</RouterLink>
      </div>

      <div v-else class="source-grid-groups">
        <section v-for="group in groups" :key="group.label" class="source-grid-group">
          <header class="source-grid-head">
            <h2>{{ group.label }}</h2>
            <span>{{ group.items.length }}</span>
          </header>
          <div class="source-grid">
            <button
              v-for="source in group.items"
              :key="source.id"
              type="button"
              class="source-tile"
              :data-testid="`source-tile-${source.id}`"
              @click="$emit('open', source)"
            >
              <IdentityTile :name="source.name" :url="identities[source.id]?.iconUrl" :size="38" />
              <span class="source-tile-copy">
                <span class="source-tile-name">{{ source.name }}</span>
                <span class="source-tile-meta">{{ tileMeta(source) }}</span>
              </span>
              <ManagementIcon name="right" :size="15" class="source-tile-arrow" />
            </button>
          </div>
        </section>
      </div>
    </template>
  </div>
</template>

<style scoped>
.source-grid-wrap {
  margin-top: 24px;
}
.source-grid-loading {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 10px;
}
.source-grid-loading-text {
  grid-column: 1 / -1;
  color: var(--atlas-muted);
  font-size: 12px;
}
.source-grid-skeleton {
  height: 66px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  background: linear-gradient(90deg, var(--atlas-surface), var(--atlas-raised), var(--atlas-surface));
  background-size: 200% 100%;
  animation: source-grid-shimmer 1.6s ease-in-out infinite;
}
@keyframes source-grid-shimmer {
  from {
    background-position: 200% 0;
  }
  to {
    background-position: -200% 0;
  }
}
.source-grid-groups {
  display: grid;
  gap: 26px;
}
.source-grid-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
  padding-bottom: 7px;
  border-bottom: 1px solid var(--atlas-line);
}
.source-grid-head h2 {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
}
.source-grid-head span {
  color: var(--atlas-faint);
  font-size: 10px;
  font-variant-numeric: tabular-nums;
}
.source-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(230px, 1fr));
  gap: 10px;
}
.source-tile {
  display: flex;
  align-items: center;
  gap: 11px;
  min-width: 0;
  padding: 12px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-surface);
  color: var(--atlas-text);
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition:
    background-color var(--atlas-control-transition),
    border-color var(--atlas-control-transition);
}
.source-tile:hover {
  border-color: var(--atlas-control-border-hover);
  background: var(--atlas-raised);
}
.source-tile:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 1px;
}
.source-tile-copy {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}
.source-tile-name {
  overflow: hidden;
  font-size: 13px;
  font-weight: 600;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.source-tile-meta {
  overflow: hidden;
  color: var(--atlas-faint);
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.source-tile-arrow {
  flex: 0 0 auto;
  color: var(--atlas-faint);
}

.source-directory {
  margin-top: 0;
}
.source-directory-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--atlas-line);
}
.source-directory-head h2 {
  margin: 0;
  color: var(--atlas-text);
  font-family: 'Noto Serif SC', 'Songti SC', serif;
  font-size: 15px;
  font-weight: 400;
  letter-spacing: 0.1em;
}
.source-directory-head span {
  color: var(--atlas-faint);
  font-size: 10.5px;
  font-variant-numeric: tabular-nums;
}
.source-directory-list {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  column-gap: 40px;
}
.source-row {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  height: 64px;
  padding: 0;
  border: 0;
  border-bottom: 1px solid var(--atlas-line);
  background: none;
  color: var(--atlas-text);
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.source-row:hover {
  background: var(--atlas-surface);
}
.source-row:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.source-copy {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}
.source-copy b {
  overflow: hidden;
  font-family: 'Noto Serif SC', 'Songti SC', serif;
  font-size: 15px;
  font-weight: 400;
  letter-spacing: 0.08em;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.source-copy small {
  overflow: hidden;
  color: var(--atlas-faint);
  font-size: 10.5px;
  letter-spacing: 0.08em;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.source-arrow {
  flex: 0 0 auto;
  color: var(--atlas-faint);
}
.source-manage-link {
  color: var(--atlas-muted);
  font-size: 11px;
  text-underline-offset: 3px;
}
@media (max-width: 899px) {
  .source-directory-list {
    grid-template-columns: 1fr;
  }
}
@media (prefers-reduced-motion: reduce) {
  .source-grid-skeleton {
    animation: none;
  }
}
</style>
