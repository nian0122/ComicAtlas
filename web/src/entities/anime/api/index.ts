import { request } from '@/shared/api/http'
import type {
  AnimeCatalog,
  AnimeFavoriteView,
  AnimeHomeResult,
  AnimeManageStatus,
  AnimeManagedSource,
  AnimeMediaDetail,
  AnimePlaybackSession,
  AnimeProgressInput,
  AnimeProgressItem,
  AnimeRepository,
  AnimeSearchResult,
  AnimeSource,
  AnimeSourcePatch,
  AnimeStreamCandidate,
  AnimeUpdatesPage,
} from '../model/types'

function sourcePath(sourceId: string, suffix = '') {
  return `/anime/sources/${encodeURIComponent(sourceId)}${suffix}`
}

function pluginPath(pluginId: string, suffix = '') {
  return `/anime/manage/plugins/${encodeURIComponent(pluginId)}${suffix}`
}

function favoritePath(sourceId: string, workKey: string, suffix = '') {
  return `/anime/favorites/${encodeURIComponent(sourceId)}/${encodeURIComponent(workKey)}${suffix}`
}

/** Go 动漫调用预算最长 75 秒并含候选探测，Web 端慢接口统一预留余量。 */
export const ANIME_SLOW_TIMEOUT_MS = 120_000
/** 目录需要拉取多个远程仓库，给更长的超时预算。 */
export const ANIME_CATALOG_TIMEOUT_MS = 180_000

export const animeApi = {
  status: (signal?: AbortSignal) => request<AnimeManageStatus>('/anime/manage/status', { signal }),
  catalog: (signal?: AbortSignal) =>
    request<AnimeCatalog>('/anime/manage/catalog', { signal, timeoutMs: ANIME_CATALOG_TIMEOUT_MS }),
  addRepository: (url: string) =>
    request<AnimeRepository>('/anime/manage/repositories', {
      method: 'POST',
      body: { url },
      timeoutMs: ANIME_SLOW_TIMEOUT_MS,
    }),
  removeRepository: (id: string) =>
    request<void>(`/anime/manage/repositories/${encodeURIComponent(id)}`, {
      method: 'DELETE',
      response: 'empty',
    }),
  installPlugin: (id: string) =>
    request<{ taskId: string }>(pluginPath(id, '/install'), {
      method: 'POST',
      timeoutMs: ANIME_SLOW_TIMEOUT_MS,
    }),
  removePlugin: (id: string) => request<void>(pluginPath(id), { method: 'DELETE', response: 'empty' }),
  sources: (signal?: AbortSignal) =>
    request<{ items: AnimeSource[] }>('/anime/sources', { signal, timeoutMs: ANIME_SLOW_TIMEOUT_MS }),
  manageSources: (signal?: AbortSignal) =>
    request<{ items: AnimeManagedSource[] }>('/anime/manage/sources', {
      signal,
      timeoutMs: ANIME_SLOW_TIMEOUT_MS,
    }),
  updateSource: (sourceId: string, patch: AnimeSourcePatch) =>
    request<AnimeManagedSource>(`/anime/manage/sources/${encodeURIComponent(sourceId)}`, {
      method: 'PATCH',
      body: patch,
    }),
  updateSourceGroups: (sourceIds: string[], group: string) =>
    request<void>('/anime/manage/source-groups', {
      method: 'PATCH',
      body: { sourceIds, group },
      response: 'empty',
    }),
  favorites: (signal?: AbortSignal) =>
    request<{ items: AnimeFavoriteView[] }>('/anime/favorites', { signal, timeoutMs: ANIME_SLOW_TIMEOUT_MS }),
  putFavorite: (sourceId: string, url: string) =>
    request<AnimeFavoriteView>('/anime/favorites', {
      method: 'PUT',
      body: { sourceId, url },
      timeoutMs: ANIME_SLOW_TIMEOUT_MS,
    }),
  removeFavorite: (sourceId: string, workKey: string) =>
    request<void>(favoritePath(sourceId, workKey), {
      method: 'DELETE',
      response: 'empty',
      timeoutMs: ANIME_SLOW_TIMEOUT_MS,
    }),
  seenFavorite: (sourceId: string, workKey: string) =>
    request<void>(favoritePath(sourceId, workKey, '/seen'), {
      method: 'POST',
      body: {},
      response: 'empty',
      timeoutMs: ANIME_SLOW_TIMEOUT_MS,
    }),
  updates: (page: number, pageSize: number, signal?: AbortSignal) =>
    request<AnimeUpdatesPage>('/anime/updates', {
      query: { page, pageSize },
      signal,
      timeoutMs: ANIME_SLOW_TIMEOUT_MS,
    }),
  queryProgress: (sourceId: string, url: string) =>
    request<{ items: AnimeProgressItem[] }>('/anime/progress/query', {
      method: 'POST',
      body: { sourceId, url },
      timeoutMs: ANIME_SLOW_TIMEOUT_MS,
    }),
  saveProgress: (input: AnimeProgressInput, keepalive = false) =>
    request<AnimeProgressItem>('/anime/progress', {
      method: 'PUT',
      body: input,
      keepalive,
      timeoutMs: ANIME_SLOW_TIMEOUT_MS,
    }),
  home: (sourceId: string, section = 0, page = 1, signal?: AbortSignal) =>
    request<AnimeHomeResult>(sourcePath(sourceId, '/home'), {
      query: { section, page },
      signal,
      timeoutMs: ANIME_SLOW_TIMEOUT_MS,
    }),
  search: (sourceId: string, keyword: string, page = 1, signal?: AbortSignal) =>
    request<AnimeSearchResult>(sourcePath(sourceId, '/search'), {
      query: { keyword, page },
      signal,
      timeoutMs: ANIME_SLOW_TIMEOUT_MS,
    }),
  detail: (sourceId: string, url: string) =>
    request<AnimeMediaDetail>('/anime/media/detail', {
      method: 'POST',
      body: { sourceId, url },
      timeoutMs: ANIME_SLOW_TIMEOUT_MS,
    }),
  streams: (sourceId: string, episodeData: string, isMovie?: boolean) =>
    request<{ candidates: AnimeStreamCandidate[] }>('/anime/media/streams', {
      method: 'POST',
      body: { sourceId, episodeData, ...(isMovie === undefined ? {} : { isMovie }) },
      timeoutMs: ANIME_SLOW_TIMEOUT_MS,
    }),
  playback: (candidateId: string) =>
    request<AnimePlaybackSession>('/anime/playback', {
      method: 'POST',
      body: { candidateId },
      timeoutMs: ANIME_SLOW_TIMEOUT_MS,
    }),
}
