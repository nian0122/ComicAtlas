<script setup lang="ts">
import { onMounted } from 'vue'
import { useAnimeFavoriteStore } from '@/entities/anime'
import { useAnimeWorkspace } from '../model/use-anime-workspace'
import type { AnimeSurface } from '../model/surface'
import AnimeBrowseView from './AnimeBrowseView.vue'
import AnimeDetailView from './AnimeDetailView.vue'
import AnimeSourceDirectory from './AnimeSourceDirectory.vue'
import AnimeState from './AnimeState.vue'

const props = withDefaults(defineProps<{ surface?: AnimeSurface }>(), { surface: 'management' })
const favorites = useAnimeFavoriteStore()

const {
  sources,
  sourcesLoading,
  sourcesError,
  lastSource,
  loadSources,
  openSource,
  backToSources,
  sourceId,
  selectedSource,
  sourceMissing,
  sourceMissingMessage,
  sourceMeta,
  stageCountLabel,
  refresh,
  refreshing,
  tabs,
  activeSection,
  selectSection,
  homeItems,
  homePageStarts,
  homeLoading,
  homeError,
  homeHasNext,
  homeLoadingMore,
  homeMoreError,
  loadMoreHome,
  retryHome,
  keyword,
  activeKeyword,
  searching,
  searchError,
  searchItems,
  searchPageStarts,
  searchHasNext,
  searchLoadingMore,
  searchMoreError,
  loadMoreSearch,
  submitSearch,
  retrySearch,
  onSearchSettled,
  clearSearch,
  selectedSummary,
  detail,
  detailLoading,
  detailError,
  detailOpen,
  workTitle,
  workCover,
  workMeta,
  openWork,
  retryDetail,
  backToList,
  episode,
  episodeData,
  streamsLoading,
  streamsError,
  candidates,
  activeCandidateId,
  session,
  playbackVersion,
  resumePositionMs,
  playbackLoading,
  playbackNotice,
  playbackError,
  failedIds,
  selectEpisode,
  selectCandidate,
  onPlayerError,
  retryPlayback,
} = useAnimeWorkspace()

onMounted(() => {
  void favorites.ensureFresh()
})

function updateKeyword(value: string) {
  keyword.value = value
}

defineExpose({
  refresh,
  refreshing,
  source: selectedSource,
  sourceMeta,
  stageCountLabel,
  sourceMissing,
  workOpen: detailOpen,
  workTitle,
  workCover,
  workMeta,
  backToSources,
  closeWork: backToList,
})
</script>

<template>
  <div class="anime-workspace" :class="`anime-workspace--${props.surface}`" data-testid="anime-workspace">
    <p
      v-if="favorites.message"
      class="anime-favorite-message"
      :class="{ 'is-error': favorites.messageError }"
      :role="favorites.messageError ? 'alert' : 'status'"
      data-testid="anime-favorite-message"
    >
      {{ favorites.message }}
    </p>
    <!-- 来源目录与来源舞台都用 v-show 保留：返回目录/返回列表时沿用已加载内容与滚动位置。 -->
    <AnimeSourceDirectory
      v-show="!sourceId"
      :surface="props.surface"
      :sources="sources"
      :last-source="lastSource"
      :loading="sourcesLoading"
      :error="sourcesError"
      @open="openSource"
      @retry="loadSources"
    />

    <template v-if="sourceId">
      <AnimeState
        v-if="sourcesError && !selectedSource"
        :surface="props.surface"
        error
        :title="sourcesError"
        action="重试"
        test-id="anime-source-error"
        @action="loadSources"
      />
      <AnimeState
        v-else-if="sourcesLoading && !selectedSource"
        :surface="props.surface"
        loading
        test-id="anime-source-loading"
      >
        正在读取动漫来源…
      </AnimeState>
      <AnimeState
        v-else-if="sourceMissing"
        :surface="props.surface"
        error
        title="这个动漫来源不可用"
        :message="sourceMissingMessage"
        action="返回动漫来源"
        test-id="anime-source-missing"
        @action="backToSources"
      />
      <template v-else-if="selectedSource">
        <AnimeBrowseView
          v-show="!detailOpen"
          :surface="props.surface"
          :source="selectedSource"
          :tabs="tabs"
          :active-section="activeSection"
          :home-items="homeItems"
          :home-page-starts="homePageStarts"
          :home-loading="homeLoading"
          :home-error="homeError"
          :home-has-next="homeHasNext"
          :home-loading-more="homeLoadingMore"
          :home-more-error="homeMoreError"
          :keyword="keyword"
          :active-keyword="activeKeyword"
          :searching="searching"
          :search-error="searchError"
          :search-items="searchItems"
          :search-page-starts="searchPageStarts"
          :search-has-next="searchHasNext"
          :search-loading-more="searchLoadingMore"
          :search-more-error="searchMoreError"
          @back="backToSources"
          @update:keyword="updateKeyword"
          @submit-search="submitSearch"
          @search-settled="onSearchSettled"
          @clear-search="clearSearch"
          @retry-search="retrySearch"
          @open-work="openWork"
          @retry-home="retryHome"
          @select-section="selectSection"
          @load-more-home="loadMoreHome"
          @load-more-search="loadMoreSearch"
        />
        <AnimeDetailView
          v-if="detailOpen"
          :surface="props.surface"
          :summary="selectedSummary"
          :detail="detail"
          :loading="detailLoading"
          :error="detailError"
          :source="selectedSource"
          :episode="episode"
          :episode-data="episodeData"
          :candidates="candidates"
          :active-candidate-id="activeCandidateId"
          :failed-ids="failedIds"
          :streams-loading="streamsLoading"
          :streams-error="streamsError"
          :playback-loading="playbackLoading"
          :playback-error="playbackError"
          :playback-notice="playbackNotice"
          :session="session"
          :playback-version="playbackVersion"
          :resume-position-ms="resumePositionMs"
          @back="backToList"
          @retry-detail="retryDetail"
          @select-episode="selectEpisode"
          @select-candidate="selectCandidate"
          @retry-playback="retryPlayback"
          @player-failed="onPlayerError"
        />
      </template>
    </template>
  </div>
</template>

<style scoped>
.anime-workspace {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.anime-workspace--reader {
  min-width: 0;
}
.anime-favorite-message {
  margin: 0 0 10px;
  color: var(--atlas-success);
  font-size: 12px;
  line-height: 1.6;
}
.anime-favorite-message.is-error {
  color: var(--atlas-error);
}
</style>
