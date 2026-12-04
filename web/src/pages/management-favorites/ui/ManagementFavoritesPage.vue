<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useOnlineFavorites, type OnlineFavorite, type OnlineUpdate } from '@/entities/online-favorite'
import { useTaskBadge } from '@/entities/task'
import { ManagementShell } from '@/widgets/management-shell'
import { ManagementReactions, type ReactionBoardCounts } from '@/widgets/management-reactions'
import { OnlineFavoritesView, OnlineUpdatesView } from '@/widgets/online-workspace'
import { ManagementTabs } from '@/shared/ui/management'
import {
  managementFavoritesQuery,
  readManagementFavoritesScope,
  type ManagementFavoritesScope,
} from '../model/favorites-scope'

const route = useRoute()
const router = useRouter()
const online = useOnlineFavorites()
const activeTasks = useTaskBadge('online_download')
const scope = computed(() => readManagementFavoritesScope(route.query))
const onlineCount = computed(() => (online.loaded && !online.error ? online.count : null))
const reactionRevision = ref(0)
const localCounts = ref<ReactionBoardCounts | null>(null)
const localCount = ref<number | null>(null)
const localLoading = computed(() => localCounts.value?.loading ?? false)
const localMeta = computed(() => {
  const counts = localCounts.value
  if (!counts) return '读取中…'
  if (counts.total === null) return counts.loading ? '读取中…' : '数量暂不可用'
  return counts.failed ? `共 ${counts.total} 项（上次结果）` : `共 ${counts.total} 项`
})
const updatesCount = ref<number | null>(null)
const updatesLoading = ref(false)
const updatesView = ref<InstanceType<typeof OnlineUpdatesView> | null>(null)
const updatesMeta = computed(() => {
  if (updatesLoading.value && updatesCount.value === null) return '读取中…'
  return updatesCount.value === null ? '' : `共 ${updatesCount.value} 章新章节`
})
const tabs = computed(() => [
  { id: 'local', label: '本地标记', count: localCount.value },
  { id: 'online', label: '在线收藏', count: onlineCount.value },
  { id: 'updates', label: '更新动态', count: updatesCount.value },
])
const meta = computed(() => {
  if (scope.value === 'local') return localMeta.value
  if (scope.value === 'updates') return updatesMeta.value
  return ''
})
const refreshing = computed(() => {
  if (scope.value === 'updates') return updatesLoading.value
  return scope.value === 'online' ? online.loading : localLoading.value
})

watch(
  scope,
  (next) => {
    if (next === 'online' && !online.loaded && !online.loading) void online.load()
  },
  { immediate: true },
)
// 默认落本地范围时也读取在线收藏，只为了让“在线收藏”页签显示数量。
onMounted(() => {
  if (!online.loaded && !online.loading) void online.load()
})

function onCounts(counts: ReactionBoardCounts) {
  localCounts.value = counts
  if (counts.defaultScope && counts.total !== null && localCount.value === null) localCount.value = counts.total
}

function setScope(value: string) {
  const next = value as ManagementFavoritesScope
  if (next === scope.value) return
  void router.replace({ query: managementFavoritesQuery(next) })
}

function navigate(section: string) {
  if (section === 'favorites') return
  void router.push(section === 'library' ? '/manage' : `/manage/${section}`)
}

function open(favorite: OnlineFavorite) {
  void router.push({ name: 'online', query: { source: favorite.sourceId, work: favorite.workKey } })
}

function openUpdate(update: OnlineUpdate) {
  void router.push({ name: 'online', query: { source: update.sourceId, work: update.workKey } })
}

function browse() {
  void router.push({ name: 'online' })
}

function refresh() {
  if (scope.value === 'updates') {
    void updatesView.value?.refresh()
    return
  }
  if (scope.value === 'online') void online.load()
  else reactionRevision.value++
}

function onUpdatesChanged() {
  if (online.loaded) void online.load()
}
</script>
<template>
  <ManagementShell
    section="favorites"
    title="收藏"
    :meta="meta"
    :active-tasks="activeTasks"
    :busy="false"
    :inspector="false"
    :outline="false"
    :refreshing="refreshing"
    @section="navigate"
    @refresh="refresh"
  >
    <div class="mw-content">
      <ManagementTabs
        :tabs="tabs"
        :model-value="scope"
        label="收藏范围"
        id-prefix="favorites"
        test-id-prefix="favorites-tab"
        @update:model-value="setScope"
      />
      <div v-if="scope === 'local'" id="favorites-panel-local" role="tabpanel" aria-labelledby="favorites-tab-local">
        <ManagementReactions :revision="reactionRevision" :writable="true" @counts="onCounts" />
      </div>
      <div
        v-else-if="scope === 'online'"
        id="favorites-panel-online"
        role="tabpanel"
        aria-labelledby="favorites-tab-online"
      >
        <p
          v-if="online.message"
          class="favorites-online-message"
          :class="{ 'is-error': online.messageError }"
          :role="online.messageError ? 'alert' : 'status'"
          data-testid="favorites-online-message"
        >
          {{ online.message }}
        </p>
        <OnlineFavoritesView
          surface="management"
          :heading="false"
          :items="online.items"
          :loading="online.loading"
          :loaded="online.loaded"
          :error="online.error"
          @open="open"
          @remove="online.remove($event.sourceId, $event.workKey)"
          @retry="online.load()"
          @browse="browse"
          @reload-favorites="online.load()"
        />
      </div>
      <div v-else id="favorites-panel-updates" role="tabpanel" aria-labelledby="favorites-tab-updates">
        <OnlineUpdatesView
          ref="updatesView"
          @open="openUpdate"
          @changed="onUpdatesChanged"
          @count="updatesCount = $event"
          @loading="updatesLoading = $event"
        />
      </div>
    </div>
  </ManagementShell>
</template>

<style scoped>
.favorites-online-message {
  margin: 0 0 12px;
  color: var(--atlas-success);
  font-size: 12px;
}
.favorites-online-message.is-error {
  color: var(--atlas-error);
}
</style>
