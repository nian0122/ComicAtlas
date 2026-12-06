import { request } from '@/shared/api/http'
import type {
  MihonCatalog,
  MihonExtensionStatus,
  MihonRepository,
  OnlineBrowseCategory,
  OnlineBrowseSection,
  OnlineChapter,
  OnlineChapterImport,
  OnlineChapterState,
  OnlineImportStatus,
  OnlineMangaDetail,
  OnlinePageItem,
  OnlineProgress,
  OnlineProgressSnapshot,
  OnlineRule,
  OnlineRuleExport,
  OnlineRuleExportItem,
  OnlineRuleImport,
  OnlineSaveResult,
  OnlineSearchPage,
  OnlineSearchRequest,
  OnlineSource,
  OnlineSourceFilter,
  OnlineSourceLoginCookies,
  OnlineSourcePreferenceValue,
  OnlineSourcePreferences,
  OnlineWorkBinding,
} from '../model/types'

/** 在线书源只走私有管理入口；第三个路径段固定为来源标识。 */
function sourcePath(sourceId: string, suffix = '') {
  return `/online-sources/${encodeURIComponent(sourceId)}${suffix}`
}

function chapterPath(sourceId: string, workKey: string, chapterKey: string, suffix = '') {
  return sourcePath(
    sourceId,
    `/works/${encodeURIComponent(workKey)}/chapters/${encodeURIComponent(chapterKey)}${suffix}`,
  )
}

export const onlineSourceApi = {
  list: (signal?: AbortSignal) => request<OnlineSource[]>('/online-sources', { signal }),
  search: (sourceId: string, query: OnlineSearchRequest, signal?: AbortSignal) =>
    request<OnlineSearchPage>(sourcePath(sourceId, '/search'), { method: 'POST', body: query, signal }),
  filters: (sourceId: string, signal?: AbortSignal) =>
    request<OnlineSourceFilter[]>(sourcePath(sourceId, '/filters'), { signal }),
  preferences: (sourceId: string, signal?: AbortSignal) =>
    request<OnlineSourcePreferences>(sourcePath(sourceId, '/preferences'), { signal }),
  savePreferences: (sourceId: string, values: Record<string, OnlineSourcePreferenceValue>) =>
    request<OnlineSourcePreferences>(sourcePath(sourceId, '/preferences'), { method: 'PUT', body: { values } }),
  loginCookies: (sourceId: string, cookie: string) =>
    request<OnlineSourceLoginCookies>(sourcePath(sourceId, '/login-cookies'), { method: 'PUT', body: { cookie } }),
  clearLoginCookies: (sourceId: string) =>
    request<void>(sourcePath(sourceId, '/login-cookies'), { method: 'DELETE', response: 'empty' }),
  detail: (sourceId: string, workKey: string, signal?: AbortSignal) =>
    request<OnlineMangaDetail>(sourcePath(sourceId, `/works/${encodeURIComponent(workKey)}`), { signal }),
  chapters: (sourceId: string, workKey: string, signal?: AbortSignal) =>
    request<OnlineChapter[]>(sourcePath(sourceId, `/works/${encodeURIComponent(workKey)}/chapters`), { signal }),
  imports: (sourceId: string, workKey: string, signal?: AbortSignal) =>
    request<{ items: OnlineChapterImport[] }>(sourcePath(sourceId, `/works/${encodeURIComponent(workKey)}/imports`), {
      signal,
    }),
  states: (sourceId: string, workKey: string, signal?: AbortSignal) =>
    request<{ items: OnlineChapterState[] }>(sourcePath(sourceId, `/works/${encodeURIComponent(workKey)}/states`), {
      signal,
    }),
  setRead: (sourceId: string, workKey: string, chapterKey: string, value: boolean) =>
    request<OnlineChapterState>(
      sourcePath(sourceId, `/works/${encodeURIComponent(workKey)}/chapters/${encodeURIComponent(chapterKey)}/read`),
      { method: 'PUT', body: { value } },
    ),
  setBookmarked: (sourceId: string, workKey: string, chapterKey: string, value: boolean) =>
    request<OnlineChapterState>(
      sourcePath(sourceId, `/works/${encodeURIComponent(workKey)}/chapters/${encodeURIComponent(chapterKey)}/bookmark`),
      { method: 'PUT', body: { value } },
    ),
  markRead: (sourceId: string, workKey: string, chapterKeys: string[]) =>
    request<{ items: OnlineChapterState[] }>(sourcePath(sourceId, `/works/${encodeURIComponent(workKey)}/read`), {
      method: 'PUT',
      body: { chapterKeys },
    }),
  binding: (sourceId: string, workKey: string, signal?: AbortSignal) =>
    request<OnlineWorkBinding | null>(sourcePath(sourceId, `/works/${encodeURIComponent(workKey)}/binding`), {
      signal,
    }),
  pages: (sourceId: string, workKey: string, chapterKey: string, signal?: AbortSignal) =>
    request<{ items: OnlinePageItem[] }>(chapterPath(sourceId, workKey, chapterKey, '/pages'), { signal }),
  progress: (sourceId: string, workKey: string, chapterKey: string, signal?: AbortSignal) =>
    request<OnlineProgress | null>(chapterPath(sourceId, workKey, chapterKey, '/progress'), { signal }),
  importStatus: (sourceId: string, workKey: string, chapterKey: string, signal?: AbortSignal) =>
    request<OnlineImportStatus>(chapterPath(sourceId, workKey, chapterKey, '/download'), { signal }),
  download: (sourceId: string, workKey: string, chapterKey: string, idempotencyKey: string, targetComicId?: string) =>
    request<OnlineSaveResult>(chapterPath(sourceId, workKey, chapterKey, '/download'), {
      method: 'POST',
      idempotencyKey,
      ...(targetComicId ? { body: { targetComicId } } : {}),
    }),
  saveProgress: (
    sourceId: string,
    workKey: string,
    chapterKey: string,
    pageNumber: number,
    snapshot: OnlineProgressSnapshot = {},
    keepalive = false,
  ) =>
    request<OnlineProgress>(chapterPath(sourceId, workKey, chapterKey, '/progress'), {
      method: 'PUT',
      body: { pageNumber, ...snapshot },
      keepalive,
    }),
  rules: (signal?: AbortSignal) => request<OnlineRule[]>('/online-sources/manage', { signal }),
  rule: (sourceId: string) => request<OnlineRuleExportItem>(`/online-sources/manage/${encodeURIComponent(sourceId)}`),
  deleteRule: (sourceId: string) =>
    request<void>(`/online-sources/manage/${encodeURIComponent(sourceId)}`, {
      method: 'DELETE',
      response: 'empty',
    }),
  sections: (sourceId: string, signal?: AbortSignal) =>
    request<OnlineBrowseSection[]>(sourcePath(sourceId, '/sections'), { signal }),
  categories: (sourceId: string, signal?: AbortSignal) =>
    request<OnlineBrowseCategory[]>(sourcePath(sourceId, '/categories'), { signal }),
  browse: (
    sourceId: string,
    query: { section?: string; category?: string; page: number; pageSize: number },
    signal?: AbortSignal,
  ) => request<OnlineSearchPage>(sourcePath(sourceId, '/browse'), { query, signal }),
  importRules: (body: OnlineRuleImport) =>
    request<OnlineSource[]>('/online-sources/manage/import', { method: 'POST', body }),
  exportRules: (signal?: AbortSignal) => request<OnlineRuleExport>('/online-sources/manage/export', { signal }),
  setRuleMeta: (sourceId: string, meta: { sortOrder?: number; hidden?: boolean }) =>
    request<void>(`/online-sources/manage/${encodeURIComponent(sourceId)}/meta`, {
      method: 'PATCH',
      body: meta,
      response: 'empty',
    }),
  setRuleGroup: (sourceIds: string[], group: string) =>
    request<void>('/online-sources/manage/group', {
      method: 'PATCH',
      body: { sourceIds, group },
      response: 'empty',
    }),
  saveRule: (rule: string) => request<OnlineSource>('/online-sources/manage', { method: 'POST', body: { rule } }),
  setRuleEnabled: (sourceId: string, enabled: boolean) =>
    request<void>(`/online-sources/manage/${encodeURIComponent(sourceId)}`, {
      method: 'PATCH',
      body: { enabled },
      response: 'empty',
    }),
}

/** 扩展管理由 Go 提供目录与安装；Web 不再解析仓库字节。 */
export const mihonExtensionApi = {
  status: (signal?: AbortSignal) => request<MihonExtensionStatus>('/online-sources/manage/extensions', { signal }),
  catalog: (signal?: AbortSignal) => request<MihonCatalog>('/online-sources/manage/extensions/catalog', { signal }),
  install: (packageName: string) =>
    request<{ taskId: string }>(`/online-sources/manage/extensions/${encodeURIComponent(packageName)}/install`, {
      method: 'POST',
    }),
  remove: (packageName: string) =>
    request<void>(`/online-sources/manage/extensions/${encodeURIComponent(packageName)}`, {
      method: 'DELETE',
      response: 'empty',
    }),
  setSourceEnabled: (sourceId: string, enabled: boolean) =>
    request<void>(`/online-sources/manage/extensions/sources/${encodeURIComponent(sourceId)}`, {
      method: 'PATCH',
      body: { enabled },
      response: 'empty',
    }),
  addRepository: (url: string) =>
    request<MihonRepository>('/online-sources/manage/extensions/repositories', { method: 'POST', body: { url } }),
  removeRepository: (id: string) =>
    request<void>(`/online-sources/manage/extensions/repositories/${encodeURIComponent(id)}`, {
      method: 'DELETE',
      response: 'empty',
    }),
  confirmRepository: (id: string, fingerprint: string) =>
    request<void>(`/online-sources/manage/extensions/repositories/${encodeURIComponent(id)}/confirm`, {
      method: 'POST',
      body: { fingerprint },
      response: 'empty',
    }),
}
