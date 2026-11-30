<script setup lang="ts">
import { ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { ManagementIcon } from '@/shared/ui/management'
withDefaults(
  defineProps<{
    section: string
    title: string
    meta?: string
    activeTasks: number
    inspector: boolean
    outline: boolean
    busy: boolean
    works?: boolean
    refreshing?: boolean
    refreshable?: boolean
  }>(),
  { meta: '', works: false, refreshing: false, refreshable: true },
)
const emit = defineEmits<{ section: [value: string]; refresh: [] }>()
const collapsed = ref(localStorage.getItem('comicatlas.management.sidebar') === 'closed')
watch(collapsed, (value) => localStorage.setItem('comicatlas.management.sidebar', value ? 'closed' : 'open'))
const navigation = [
  [
    { id: 'library', title: '漫画管理', icon: 'library' },
    { id: 'favorites', title: '收藏', icon: 'bookmark' },
    { id: 'online', title: '在线', icon: 'globe' },
    { id: 'sources', title: '书源管理', icon: 'upload' },
  ],
  [
    { id: 'tasks', title: '任务中心', icon: 'task' },
    { id: 'storage', title: '存储统计', icon: 'storage' },
    { id: 'timers', title: '定时器', icon: 'clock' },
    { id: 'trash', title: '回收站', icon: 'trash' },
  ],
  [{ id: 'system', title: '设置', icon: 'filter' }],
] as const
</script>
<template>
  <div
    class="mw-scope mw-app"
    :class="{
      'mw-with-inspector': inspector,
      'mw-sidebar-collapsed': collapsed,
      'mw-app-has-works': works,
    }"
  >
    <aside class="mw-sidebar">
      <div class="mw-sidebar-head">
        <RouterLink to="/manage" class="mw-brand" aria-label="ComicAtlas 漫画管理"
          ><span class="mw-brand-name">ComicAtlas<small>漫画管理</small></span
          ><span class="mw-brand-compact" aria-hidden="true">CA</span></RouterLink
        >
        <button
          class="mw-icon-button mw-sidebar-toggle"
          :aria-label="collapsed ? '展开位置导航' : '收起位置导航'"
          :aria-expanded="!collapsed"
          @click="collapsed = !collapsed"
        >
          <ManagementIcon :name="collapsed ? 'right' : 'back'" />
        </button>
      </div>
      <nav class="mw-navigation" aria-label="管理主导航">
        <template v-for="(group, groupIndex) in navigation" :key="groupIndex">
          <div v-if="groupIndex" class="mw-nav-divider" aria-hidden="true"></div>
          <button
            v-for="item in group"
            :key="item.id"
            :aria-label="item.title"
            :disabled="busy"
            :class="{ active: section === item.id }"
            :aria-current="section === item.id ? 'page' : undefined"
            @click="$emit('section', item.id)"
          >
            <ManagementIcon :name="item.icon" /><span>{{ item.title }}</span
            ><span v-if="item.id === 'tasks' && activeTasks" class="mw-nav-count">{{ activeTasks }}</span>
          </button>
        </template>
      </nav>
      <template v-if="outline">
        <div class="mw-tree-head"><span>当前作品目录</span><ManagementIcon name="folder" :size="14" /></div>
        <div class="mw-outline"><slot name="tree" /></div>
      </template>
      <div class="mw-sidebar-bottom">
        <RouterLink class="mw-reader-link" to="/library" aria-label="进入阅读端"
          ><ManagementIcon name="book" :size="16" /><span>进入阅读端</span><ManagementIcon name="external" :size="14"
        /></RouterLink>
      </div>
    </aside>
    <section class="mw-workspace">
      <header class="mw-appbar" :role="works ? 'region' : undefined" :aria-label="works ? '当前漫画' : undefined">
        <button
          v-if="collapsed"
          class="mw-icon-button mw-appbar-expand"
          aria-label="展开位置导航"
          @click="collapsed = false"
        >
          <ManagementIcon name="menu" />
        </button>
        <slot name="heading">
          <div class="mw-appbar-copy">
            <div class="mw-title-line">
              <h1 :title="title">{{ title }}</h1>
              <span v-if="meta" class="mw-muted" aria-live="polite">{{ meta }}</span>
            </div>
          </div>
        </slot>
        <div class="mw-appbar-actions">
          <slot name="actions" />
          <button
            v-if="refreshable"
            class="mw-icon-button"
            type="button"
            aria-label="刷新当前页面"
            title="刷新当前页面"
            :disabled="busy || refreshing"
            @click="emit('refresh')"
          >
            <ManagementIcon name="refresh" :class="{ 'mw-spin': refreshing }" />
          </button>
        </div>
      </header>
      <main class="mw-workspace-main"><slot /></main>
    </section>
    <aside v-if="inspector" class="mw-inspector" aria-label="详细信息"><slot name="inspector" /></aside>
    <slot name="overlay" />
  </div>
</template>

<style src="./management.css"></style>
<style src="../../../shared/ui/management/management-grid.css"></style>
