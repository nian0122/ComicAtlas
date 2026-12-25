import { createRouter, createWebHistory } from 'vue-router'
import { installReadingNavigation } from '@/features/reading-navigation'
import { readScrollPosition, recordScrollPosition } from '@/shared/lib/scroll-restore'
const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/manage/timers',
      name: 'schedules',
      component: () => import('@/pages/schedules').then((m) => m.SchedulesPage),
    },
    {
      path: '/manage/sources',
      name: 'source-management',
      component: () => import('@/pages/source-management').then((m) => m.SourceManagementPage),
    },
    {
      path: '/manage/browse',
      // 旧浏览入口直接进入浏览；收藏已独立成页。
      redirect: (to) => ({ name: 'online', query: to.query }),
    },
    {
      path: '/manage/favorites',
      name: 'management-favorites',
      component: () => import('@/pages/management-favorites').then((m) => m.ManagementFavoritesPage),
    },
    {
      path: '/manage/online',
      name: 'online',
      component: () => import('@/pages/online').then((m) => m.OnlineWorkspacePage),
      // 旧收藏页签归一到收藏页；带作品参数的链接保留作品页，只去掉 tab。
      beforeEnter: (to) => {
        const tab = to.query.tab
        if (tab === undefined) return true
        const query = { ...to.query }
        delete query.tab
        if (tab === 'favorites' && !query.source && !query.work) return { name: 'management-favorites', replace: true }
        return { name: 'online', query, replace: true }
      },
    },
    {
      path: '/manage/anime',
      name: 'anime-management',
      component: () => import('@/pages/anime-management').then((m) => m.AnimeManagementPage),
    },
    {
      path: '/manage/reactions',
      // 标记整理已并入本地标记；旧链接回到收藏页。
      redirect: { name: 'management-favorites' },
    },
    {
      path: '/manage/:section(tasks|trash|storage|system)?',
      name: 'management',
      component: () => import('@/pages/management').then((m) => m.ManagementPage),
    },
    {
      path: '/',
      component: () => import('@/widgets/reading-shell').then((m) => m.ReadingShell),
      children: [
        { path: '', redirect: { name: 'library' } },
        {
          path: 'library',
          name: 'library',
          component: () => import('@/pages/reading/library').then((m) => m.LibraryPage),
        },
        {
          path: 'online',
          name: 'online-catalog',
          component: () => import('@/pages/reading/online').then((m) => m.OnlineCatalogPage),
        },
        {
          path: 'history',
          name: 'history',
          component: () => import('@/pages/reading/history').then((m) => m.HistoryPage),
        },
        {
          path: 'favorites',
          name: 'favorites',
          component: () => import('@/pages/reading/favorites').then((m) => m.FavoritesPage),
        },
        {
          path: 'comic/:id',
          name: 'comic-detail',
          component: () => import('@/pages/reading/detail').then((m) => m.DetailPage),
        },
      ],
    },
    {
      path: '/reader/online',
      name: 'reader-online',
      component: () => import('@/pages/reader').then((m) => m.ReaderPage),
    },
    { path: '/reader/:chapterId', name: 'reader', component: () => import('@/pages/reader').then((m) => m.ReaderPage) },
    {
      path: '/reader/:chapterId/video',
      name: 'reader-video',
      component: () => import('@/pages/reader-video').then((m) => m.VideoReaderPage),
    },
    { path: '/:pathMatch(.*)*', redirect: '/library' },
  ],
  scrollBehavior(to, from, saved) {
    if (to.name === 'reader' || to.name === 'reader-online' || to.name === 'reader-video') {
      if (from.name === to.name) return false
      return { top: 0 }
    }
    return saved || { top: readScrollPosition(to.fullPath) }
  },
})
router.beforeEach((_to, from) => {
  recordScrollPosition(from.fullPath, window.scrollY)
})
installReadingNavigation(router)
const readingTitles: Record<string, string> = {
  library: '漫画库',
  'online-catalog': '在线',
  history: '阅读历史',
  favorites: '收藏',
  'comic-detail': '作品详情',
  reader: '阅读',
  'reader-online': '在线阅读',
  'reader-video': '短视频',
}
router.afterEach((to) => {
  const name = typeof to.name === 'string' ? to.name : ''
  document.title = readingTitles[name] ? `${readingTitles[name]} · 漫图馆` : 'ComicAtlas · 私人漫画馆'
})
export default router
