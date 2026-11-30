<script setup lang="ts">
import { onMounted, watch } from 'vue'
import type { OnlineUpdate } from '@/entities/online-favorite'
import { onlineCoverUrl } from '@/entities/online-source'
import { ManagementIcon, ManagementImage } from '@/shared/ui/management'
import { ManagementPagedFeed } from '@/shared/ui/pagination'
import { formatUpdateTime, groupUpdates, type OnlineUpdateGroup } from '../model/updates'
import { ONLINE_UPDATES_PAGE_SIZE, useOnlineUpdates } from '../model/use-online-updates'

const emit = defineEmits<{
  open: [update: OnlineUpdate]
  changed: []
  count: [total: number | null]
  loading: [loading: boolean]
}>()

const { items, page, total, loading, loaded, error, isPending, load, refresh, setPage, markSeen } = useOnlineUpdates()

defineExpose({ refresh, loading })

onMounted(() => {
  void load()
})

watch(
  [total, loading, loaded],
  () => {
    emit('count', loaded.value ? total.value : null)
    emit('loading', loading.value)
  },
  { immediate: true },
)

function open(update: OnlineUpdate) {
  if (!update.sourceAvailable) return
  emit('open', update)
}

async function seen(group: OnlineUpdateGroup) {
  if (await markSeen(group)) emit('changed')
}
</script>

<template>
  <section class="updates-view" aria-label="更新动态">
    <header class="updates-head">
      <div class="updates-title">
        <h2>更新动态</h2>
        <span>{{ total }} 章</span>
      </div>
      <button class="mw-button updates-refresh" type="button" :disabled="loading" @click="refresh()">
        <ManagementIcon name="refresh" :size="14" />
        {{ loading ? '读取中…' : '刷新' }}
      </button>
    </header>

    <p v-if="error" class="updates-error" role="alert">
      {{ error }}
      <button class="mw-button" type="button" @click="refresh()">重试</button>
    </p>

    <div v-if="loading && !loaded" class="mw-loading" role="status">正在读取更新动态…</div>

    <div v-else-if="loaded && !items.length" class="mw-empty updates-empty" data-testid="online-updates-empty">
      <ManagementIcon name="clock" :size="22" />
      <h2>还没有新章节</h2>
      <p>收藏作品完成首次检查后，发现的新章节会出现在这里。</p>
    </div>

    <template v-else-if="items.length">
      <ManagementPagedFeed
        :items="items"
        :page="page"
        :total="total"
        :page-size="ONLINE_UPDATES_PAGE_SIZE"
        :infinite="false"
        :loading="loading"
        :disabled="loading"
        label="更新动态分页"
        @page-change="setPage"
      >
        <template #default="{ items: pageItems }">
          <div class="updates-list">
            <article
              v-for="group in groupUpdates(pageItems)"
              :key="group.key"
              class="update-group"
              :data-testid="`online-update-${group.workKey}`"
            >
              <button
                class="update-cover"
                type="button"
                :disabled="!group.sourceAvailable"
                :aria-label="`打开 ${group.workTitle}`"
                @click="open(group.chapters[0])"
              >
                <ManagementImage :src="onlineCoverUrl(group.sourceId, group.cover)" :alt="group.workTitle" />
              </button>
              <div class="update-body">
                <header class="update-head">
                  <div class="update-heading">
                    <button
                      class="update-work"
                      type="button"
                      :disabled="!group.sourceAvailable"
                      @click="open(group.chapters[0])"
                    >
                      {{ group.workTitle }}
                    </button>
                    <p class="update-meta">
                      {{ group.sourceAvailable ? group.sourceName || group.sourceId : '来源不可用' }}
                      <template v-if="group.author"> · {{ group.author }}</template>
                      · {{ group.chapters.length }} 章新章节
                    </p>
                  </div>
                  <div class="update-actions">
                    <button
                      class="mw-button updates-seen"
                      type="button"
                      data-testid="online-updates-seen"
                      :disabled="isPending(group.key)"
                      @click="seen(group)"
                    >
                      {{ isPending(group.key) ? '确认中…' : '全部已看' }}
                    </button>
                    <button
                      class="mw-button"
                      type="button"
                      :disabled="!group.sourceAvailable"
                      @click="open(group.chapters[0])"
                    >
                      打开作品
                    </button>
                  </div>
                </header>
                <ul class="update-chapters">
                  <li v-for="chapter in group.chapters" :key="chapter.chapterKey">
                    <button
                      class="update-chapter"
                      type="button"
                      :disabled="!group.sourceAvailable"
                      @click="open(chapter)"
                    >
                      <span class="update-chapter-title" :class="{ 'is-read': chapter.read }">
                        {{ chapter.chapterTitle || '未命名章节' }}
                      </span>
                      <span v-if="chapter.read" class="update-read">已读</span>
                      <span class="update-time">{{ formatUpdateTime(chapter.firstSeenAt) }}</span>
                    </button>
                  </li>
                </ul>
              </div>
            </article>
          </div>
        </template>
      </ManagementPagedFeed>
    </template>
  </section>
</template>

<style scoped>
.updates-view {
  margin-top: 16px;
}
.updates-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding-bottom: 12px;
}
.updates-title {
  display: flex;
  align-items: baseline;
  gap: 9px;
}
.updates-title h2 {
  margin: 0;
  font-size: 17px;
  font-weight: 600;
}
.updates-title span {
  color: var(--atlas-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.updates-refresh {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.updates-error {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 0 0 12px;
  color: var(--atlas-error);
  font-size: 12px;
}
.updates-empty {
  margin-top: 28px;
}
.updates-list {
  display: grid;
  gap: 12px;
}
.update-group {
  display: grid;
  grid-template-columns: 64px minmax(0, 1fr);
  gap: 14px;
  padding: 14px;
  border: 1px solid var(--atlas-line);
  background: var(--atlas-surface);
}
.update-cover {
  width: 64px;
  aspect-ratio: 2 / 3;
  padding: 0;
  overflow: hidden;
  border: 1px solid var(--atlas-line);
  background: var(--atlas-raised);
  cursor: pointer;
}
.update-cover:disabled {
  cursor: default;
}
.update-cover :deep(img),
.update-cover :deep(.mw-image-empty) {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.update-body {
  min-width: 0;
}
.update-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}
.update-heading {
  min-width: 0;
}
.update-work {
  max-width: 100%;
  padding: 0;
  overflow: hidden;
  border: 0;
  background: transparent;
  color: var(--atlas-text);
  font: inherit;
  font-size: 14px;
  font-weight: 600;
  text-align: left;
  text-overflow: ellipsis;
  white-space: nowrap;
  cursor: pointer;
}
.update-work:disabled {
  color: var(--atlas-muted);
  cursor: default;
}
.update-meta {
  margin: 4px 0 0;
  color: var(--atlas-muted);
  font-size: 11px;
}
.update-actions {
  display: flex;
  flex-shrink: 0;
  gap: 8px;
}
.updates-seen {
  color: var(--atlas-muted);
}
.update-chapters {
  display: grid;
  gap: 2px;
  margin: 10px 0 0;
  padding: 0;
  list-style: none;
}
.update-chapter {
  display: flex;
  align-items: center;
  width: 100%;
  gap: 10px;
  padding: 7px 0;
  border: 0;
  border-top: 1px solid var(--atlas-line);
  background: transparent;
  color: var(--atlas-text);
  font: inherit;
  font-size: 12px;
  text-align: left;
  cursor: pointer;
}
.update-chapter:disabled {
  cursor: default;
}
.update-chapter-title {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.update-chapter-title.is-read {
  color: var(--atlas-faint);
}
.update-read {
  flex-shrink: 0;
  padding: 1px 5px;
  border: 1px solid var(--atlas-line);
  color: var(--atlas-faint);
  font-size: 10px;
}
.update-time {
  margin-left: auto;
  flex-shrink: 0;
  color: var(--atlas-faint);
  font-size: 10px;
  font-variant-numeric: tabular-nums;
}
@media (max-width: 760px) {
  .update-head {
    flex-direction: column;
  }
  .update-actions {
    flex-wrap: wrap;
  }
}
</style>
