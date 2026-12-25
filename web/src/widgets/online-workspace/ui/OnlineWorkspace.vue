<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useOnlineWorkspace } from '../model/use-online-workspace'
import type { OnlineSurface } from '../model/surface'
import type { WorkDetailModel } from '../model/use-work-detail'
import OnlineBrowseView from './OnlineBrowseView.vue'
import OnlineChapterStage from './OnlineChapterStage.vue'
import OnlineIcon from './OnlineIcon.vue'
import OnlineState from './OnlineState.vue'
import OnlineWorkDialogs from './OnlineWorkDialogs.vue'
import OnlineWorkStage from './OnlineWorkStage.vue'
import SourceStage from './SourceStage.vue'

const props = withDefaults(defineProps<{ surface?: OnlineSurface; workDetail?: WorkDetailModel; active?: boolean }>(), {
  surface: 'management',
  workDetail: undefined,
  active: true,
})
const {
  state,
  stageExplicit,
  sources,
  sourcesLoading,
  sourcesError,
  lastSource,
  identities,
  favorites,
  groups,
  searching,
  activeGroup,
  favoriteNotice,
  refreshing,
  refreshable,
  refresh,
  updateGroup,
  openSource,
  openSourceById,
  updateFilters,
  backToSources,
  submitGlobalSearch,
  clearGlobalSearch,
  retryGlobalSource,
  openWork,
  closeWork,
  openChapterScope,
  closeChapterScope,
  activeSource,
  activeIdentity,
  sourceMissing,
  workSourceMissing,
  workSource,
  workIdentity,
  inspectedWork,
  inspectedSourceName,
} = useOnlineWorkspace(props.surface, { active: () => props.active })

const workOpen = computed(() => Boolean(state.value.work))
const workSummary = computed(() => (state.value.work ? inspectedWork.value : null))
/** 管理端作品页内的章节范围；阅读端仍只展示作品页。 */
const chapterOpen = computed(() => props.surface === 'management' && Boolean(state.value.work && state.value.chapter))
const activeChapter = computed(() =>
  chapterOpen.value
    ? (props.workDetail?.chapters.value.find((chapter) => chapter.key === state.value.chapter) ?? null)
    : null,
)
const chapterLoading = computed(
  () => chapterOpen.value && !activeChapter.value && Boolean(props.workDetail?.detailLoading.value),
)
/** 单源结果数量与读取状态由舞台上报，供应用栏显示当前书源概况。 */
const stageSummary = ref({ count: 0, loading: false, error: '', scope: '' })

defineExpose({
  refresh,
  refreshing,
  refreshable,
  workOpen,
  workSummary,
  workSourceId: computed(() => state.value.source),
  workSourceName: inspectedSourceName,
  stageSource: activeSource,
  stageIdentity: activeIdentity,
  stageSummary,
  backToSources,
  closeWork,
  openSourceById,
  chapterOpen,
  activeChapter,
  openChapterScope,
  closeChapter: closeChapterScope,
})
</script>
<template>
  <div class="online-workspace" :class="`online-workspace--${surface}`">
    <!-- 打开作品时只隐藏列表而不卸载：返回后沿用已加载页、搜索与滚动位置。 -->
    <div v-show="!state.work" class="online-list-surface">
      <p
        v-if="favoriteNotice"
        class="online-favorite-status"
        :class="{ 'is-error': favorites.messageError }"
        :role="favorites.messageError ? 'alert' : 'status'"
      >
        {{ favoriteNotice }}
        <RouterLink
          v-if="surface === 'management' && favoriteNotice.includes('已收藏')"
          :to="{ path: '/manage/favorites', query: { scope: 'online' } }"
          class="online-favorite-status-link"
          data-testid="online-favorite-toast-link"
          >查看在线收藏</RouterLink
        >
      </p>

      <OnlineState v-if="surface === 'reader' && sourcesLoading && !sources.length" :surface="surface" loading>
        正在读取书源…
      </OnlineState>
      <div v-else-if="sourcesLoading && !sources.length" class="mw-loading" role="status">正在读取书源…</div>

      <OnlineState
        v-else-if="surface === 'reader' && sourceMissing"
        :surface="surface"
        error
        title="这个书源不可用"
        message="来源可能已停用、隐藏，或所属扩展已被卸载。"
        action="返回全部书源"
        test-id="online-source-missing"
        @action="backToSources()"
      />
      <div v-else-if="sourceMissing" class="mw-empty" data-testid="online-source-missing">
        <OnlineIcon name="warning" :size="22" />
        <h2>这个书源不可用</h2>
        <p>来源可能已停用、隐藏，或所属扩展已被卸载。</p>
        <button class="mw-button mw-button-primary" @click="backToSources()">返回全部书源</button>
      </div>

      <SourceStage
        v-else-if="activeSource"
        :key="activeSource.id"
        :surface="surface"
        :source="activeSource"
        :identity="activeIdentity"
        :initial-section="state.section"
        :initial-category="state.category"
        :initial-keyword="state.q"
        :initial-filters="state.filters"
        :stage-explicit="stageExplicit"
        @back="backToSources()"
        @open-work="openWork(activeSource.id, $event)"
        @filters-change="updateFilters"
        @summary="stageSummary = $event"
      />

      <OnlineBrowseView
        v-else
        :surface="surface"
        :sources="sources"
        :identities="identities"
        :loading="sourcesLoading"
        :error="sourcesError"
        :last-source="lastSource"
        :keyword="state.q"
        :group="activeGroup"
        :searching="searching"
        :groups="groups"
        @submit="submitGlobalSearch"
        @group-change="updateGroup"
        @clear-search="clearGlobalSearch"
        @open-source="openSource"
        @open-work="openWork"
        @open-source-by-id="openSourceById"
        @retry-group="retryGlobalSource"
        @retry-sources="refresh()"
      />
    </div>

    <OnlineState
      v-if="state.work && workSourceMissing"
      :surface="surface"
      error
      title="这个书源不可用"
      message="来源可能已停用、隐藏，或所属扩展已被卸载。"
      action="返回全部书源"
      test-id="online-source-missing"
      @action="backToSources()"
    />

    <template v-else-if="state.work">
      <OnlineWorkStage
        v-show="!chapterOpen"
        :key="`${state.source}:${state.work}`"
        :surface="surface"
        :source-id="state.source"
        :source="workSource"
        :source-name="inspectedSourceName"
        :identity="workIdentity"
        :work="inspectedWork ?? { workKey: state.work, title: '', author: '', cover: '' }"
        :model="workDetail"
        @close="closeWork()"
        @open-chapter="openChapterScope"
      />

      <OnlineChapterStage
        v-if="chapterOpen && activeChapter && workDetail"
        :key="`${state.source}:${state.work}:${state.chapter}`"
        :source-id="state.source"
        :work="inspectedWork ?? { workKey: state.work, title: '', author: '', cover: '' }"
        :chapter="activeChapter"
        :model="workDetail"
      />
      <div v-else-if="chapterLoading" class="mw-loading" role="status">正在读取章节…</div>
      <div v-else-if="chapterOpen" class="mw-empty" data-testid="online-chapter-missing">
        <OnlineIcon name="warning" :size="22" />
        <h2>这个章节不可用</h2>
        <p>章节可能已下架，或作品资料还没有读取完成。</p>
        <button class="mw-button" @click="closeChapterScope()">返回作品</button>
      </div>

      <OnlineWorkDialogs v-if="workDetail" :model="workDetail" />
    </template>
  </div>
</template>
<style scoped>
.online-favorite-status {
  margin: 10px 0 0;
  color: var(--atlas-success);
  font-size: 12px;
}
.online-workspace--reader .online-favorite-status {
  color: var(--atlas-muted);
}
.online-favorite-status.is-error {
  color: var(--atlas-error);
}
.online-favorite-status-link {
  margin-left: 8px;
  color: var(--atlas-text);
  font-weight: 600;
  text-decoration: underline;
  text-decoration-color: var(--atlas-accent);
  text-underline-offset: 2px;
}
.online-favorite-status-link:hover {
  text-decoration-thickness: 2px;
}
</style>
