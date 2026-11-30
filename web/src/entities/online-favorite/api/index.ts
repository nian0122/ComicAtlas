import { request } from '@/shared/api/http'
import type { OnlineFavorite, OnlineFavoriteInput, OnlineUpdatePage } from '../model/types'

/** 在线收藏只保存在来源作品快照上；是否已下载到本地与收藏状态无关。 */
export const onlineFavoriteApi = {
  list: (signal?: AbortSignal) => request<{ items: OnlineFavorite[] }>('/online-sources/favorites', { signal }),
  updates: (page: number, pageSize: number, signal?: AbortSignal) =>
    request<OnlineUpdatePage>('/online-sources/updates', {
      query: { page, pageSize },
      signal,
    }),
  add: ({ sourceId, workKey, title, author, cover }: OnlineFavoriteInput) =>
    request<OnlineFavorite>('/online-sources/favorites', {
      method: 'PUT',
      body: { sourceId, workKey, title, author, cover },
    }),
  remove: (sourceId: string, workKey: string) =>
    request<void>(`/online-sources/favorites/${encodeURIComponent(sourceId)}/${encodeURIComponent(workKey)}`, {
      method: 'DELETE',
      response: 'empty',
    }),
  tracking: (sourceId: string, workKey: string, autoDownload: boolean) =>
    request<OnlineFavorite>(
      `/online-sources/favorites/${encodeURIComponent(sourceId)}/${encodeURIComponent(workKey)}/tracking`,
      { method: 'PUT', body: { autoDownload } },
    ),
  seen: (sourceId: string, workKey: string) =>
    request<void>(`/online-sources/favorites/${encodeURIComponent(sourceId)}/${encodeURIComponent(workKey)}/seen`, {
      method: 'POST',
      body: {},
      response: 'empty',
    }),
}
