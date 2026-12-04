<script setup lang="ts">
import { ref, watch, onBeforeUnmount } from 'vue'
import { RouterView, RouterLink, useRoute } from 'vue-router'
import { AppButton } from '@/shared/ui/button'
import { ReadingIcon } from '@/shared/ui/reading'
import ReadingHelpDialog from './ReadingHelpDialog.vue'
const route = useRoute(),
  menu = ref(false),
  helpOpen = ref(false),
  personal = ref<HTMLElement | null>(null),
  menuTrigger = ref<InstanceType<typeof AppButton> | null>(null)
const links = [
  { path: '/library', name: '漫画库', icon: 'library' },
  { path: '/online', name: '在线', icon: 'globe' },
  { path: '/history', name: '阅读历史', icon: 'history' },
  { path: '/favorites', name: '收藏', icon: 'bookmark' },
] as const
const selected = (path: string) => route.path.startsWith(path) || (path === '/library' && route.name === 'comic-detail')
function closeMenu(restoreFocus = true) {
  if (!menu.value) return
  menu.value = false
  if (restoreFocus) (menuTrigger.value?.$el as HTMLElement | undefined)?.focus()
}
function onPointerDown(event: PointerEvent) {
  if (menu.value && !personal.value?.contains(event.target as Node)) menu.value = false
}
watch(menu, (open) => {
  if (open) document.addEventListener('pointerdown', onPointerDown)
  else document.removeEventListener('pointerdown', onPointerDown)
})
onBeforeUnmount(() => document.removeEventListener('pointerdown', onPointerDown))
</script>
<template>
  <div
    class="ca-scope ca-shell"
    :class="{
      'is-detail': route.name === 'comic-detail' || (route.name === 'online-catalog' && Boolean(route.query.work)),
      'is-library': route.name === 'library',
    }"
  >
    <a class="ca-skip-link" href="#reading-content">跳到内容</a>
    <header class="ca-header">
      <div class="ca-identity">
        <RouterLink to="/library" class="ca-brand" aria-label="漫图馆 · 漫画库">
          <span class="ca-brand-word">漫图馆</span>
        </RouterLink>
        <div id="reading-header-context" class="ca-header-context"></div>
      </div>
      <nav class="ca-top-nav" aria-label="阅读主导航">
        <RouterLink
          v-for="link in links"
          :key="link.path"
          :to="link.path"
          :aria-current="selected(link.path) ? 'page' : undefined"
          >{{ link.name }}</RouterLink
        >
      </nav>
      <div id="reading-header-actions" class="ca-header-actions"></div>
      <div class="ca-header-right">
        <div class="ca-header-help">
          <AppButton variant="text" icon-only aria-label="阅读帮助" @click="helpOpen = true"
            ><ReadingIcon name="info"
          /></AppButton>
        </div>
        <div ref="personal" class="ca-personal" @keydown.esc="closeMenu()">
          <AppButton
            ref="menuTrigger"
            variant="text"
            icon-only
            aria-label="个人菜单"
            :aria-expanded="menu"
            @click="menu = !menu"
            ><ReadingIcon name="user"
          /></AppButton>
          <div v-if="menu" class="ca-personal-menu atlas-menu">
            <RouterLink to="/history" class="atlas-menu-item" @click="menu = false">我的阅读历史</RouterLink>
            <a href="/manage-entry" class="atlas-menu-item is-manage-item">漫画管理</a>
          </div>
        </div>
      </div>
      <div id="reading-header-tools" class="ca-header-tools"></div>
    </header>
    <main id="reading-content" class="ca-main" tabindex="-1"><RouterView /></main>
    <nav class="ca-bottom-nav" aria-label="阅读主导航">
      <RouterLink
        v-for="link in links"
        :key="link.path"
        :to="link.path"
        :aria-current="selected(link.path) ? 'page' : undefined"
        ><ReadingIcon :name="link.icon" /><span>{{ link.name }}</span></RouterLink
      >
    </nav>
    <ReadingHelpDialog :open="helpOpen" @close="helpOpen = false" />
  </div>
</template>

<style scoped>
.ca-shell {
  min-height: 100dvh;
  color: var(--atlas-text);
  background: var(--atlas-bg);
  /* 纸白世界里的原生复选框、日期与下拉使用浅色控件，不继承管理端的深色外观。 */
  color-scheme: light;
  font-family: var(--atlas-font);
  letter-spacing: 0;
}
.ca-shell ::selection {
  color: var(--atlas-on-accent);
  background: var(--atlas-text);
}
.ca-skip-link {
  position: fixed;
  top: 12px;
  left: var(--ca-gutter);
  z-index: 100;
  padding: 12px 18px;
  color: var(--atlas-on-accent);
  background: var(--atlas-text);
  transform: translateY(-160%);
}
.ca-skip-link:focus {
  transform: translateY(0);
}
.ca-header {
  position: relative;
  z-index: 20;
  display: flex;
  align-items: center;
  gap: 64px;
  width: min(100%, var(--ca-content-width));
  min-height: 88px;
  margin: auto;
  padding: 0 var(--ca-gutter);
  border-bottom: 1px solid var(--atlas-line);
}
.ca-brand {
  display: flex;
  align-items: center;
  min-height: 44px;
  flex: none;
  color: var(--atlas-text);
  /* 阅读端显示字面统一楷体；控件与元信息仍用无衬线。 */
  font-family: var(--reader-display-font);
  text-decoration: none;
}
.ca-identity {
  flex: none;
}
.ca-header-context,
.ca-header-actions {
  display: none;
}
.ca-brand-word {
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 24px;
  font-weight: 500;
  letter-spacing: 0.1em;
}
.ca-brand-word::before {
  display: grid;
  place-items: center;
  width: 26px;
  height: 30px;
  content: '漫';
  color: var(--atlas-on-accent);
  background: var(--atlas-text);
  font-size: 13px;
  letter-spacing: 0;
}
.ca-top-nav {
  display: flex;
  align-self: stretch;
  gap: 32px;
}
.ca-top-nav a {
  position: relative;
  display: flex;
  align-items: center;
  min-height: 44px;
  color: var(--atlas-muted);
  font-size: 14px;
  text-decoration: none;
  transition: color 120ms ease;
}
.ca-top-nav a:hover,
.ca-top-nav a[aria-current='page'] {
  color: var(--atlas-text);
}
.ca-top-nav a[aria-current='page'] {
  font-weight: 500;
}
.ca-top-nav a[aria-current='page']::after {
  position: absolute;
  right: 0;
  bottom: -1px;
  left: 0;
  height: 2px;
  background: var(--atlas-text);
  content: '';
}
.ca-header-right {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-left: auto;
}
.ca-header-help .app-button {
  min-width: 44px;
  min-height: 44px;
  color: var(--atlas-muted);
}
.ca-personal {
  position: relative;
}
.ca-personal .app-button {
  min-width: 44px;
  min-height: 44px;
  color: var(--atlas-muted);
}
.ca-personal-menu {
  position: absolute;
  top: 52px;
  right: 0;
  min-width: 190px;
}
.ca-main {
  width: min(100%, var(--ca-content-width));
  margin: auto;
  padding: 0 var(--ca-gutter) 48px;
}
.ca-main:focus {
  outline: none;
}
.ca-shell.is-library .ca-main {
  padding: 0;
}
.ca-bottom-nav {
  display: none;
}
.ca-header-tools:empty {
  display: none;
}
.ca-shell :is(a, button, select):focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 3px;
}
.ca-shell .app-button--primary {
  color: var(--atlas-on-accent);
  background: var(--atlas-text);
  border-color: var(--atlas-text);
}
.ca-shell .app-button--primary:hover:not(:disabled) {
  background: var(--atlas-accent-hover);
  border-color: var(--atlas-accent-hover);
}
@media (max-width: 899px) {
  .ca-shell {
    --ca-gutter: 20px;
    padding-bottom: calc(76px + env(safe-area-inset-bottom));
  }
  .ca-header {
    min-height: calc(68px + env(safe-area-inset-top));
    padding-top: env(safe-area-inset-top);
    column-gap: 8px;
    row-gap: 0;
    flex-wrap: wrap;
  }
  .ca-header > .ca-identity,
  .ca-header > .ca-header-right {
    margin-block: 6px;
  }
  .ca-identity {
    display: flex;
    flex: 1;
    min-width: 0;
    flex-direction: column;
    gap: 2px;
  }
  .ca-header-context:not(:empty) {
    display: block;
    padding-left: 33px;
  }
  .ca-header .ca-header-context :deep(p),
  .ca-header .ca-header-context :deep(strong) {
    margin: 0;
    font-size: 11px;
    font-weight: 400;
    line-height: 16px;
    color: var(--atlas-muted);
    font-variant-numeric: tabular-nums;
  }
  .ca-header-actions:not(:empty) {
    display: flex;
    min-width: 0;
    max-width: 45%;
  }
  .ca-personal {
    margin-left: 0;
  }
  .ca-header-tools {
    flex: 0 0 100%;
    min-width: 0;
  }
  .ca-header-tools :deep(.reading-tools) {
    margin-bottom: 0;
    padding-bottom: 12px;
  }
  .ca-header-tools:not(:has(input, button, select, a)) {
    display: none;
  }
  .ca-brand-word {
    font-size: 21px;
    gap: 10px;
  }
  .ca-brand-word::before {
    width: 23px;
    height: 27px;
    font-size: 12px;
  }
  .ca-top-nav,
  .ca-shell.is-detail .ca-header,
  .ca-personal,
  .ca-personal-menu .is-manage-item {
    display: none;
  }
  /* 详情隐藏页头后，返回按钮不能贴到状态栏/刘海。 */
  .ca-shell.is-detail .ca-main {
    padding-top: env(safe-area-inset-top);
  }
  .ca-bottom-nav {
    position: fixed;
    right: 0;
    bottom: 0;
    left: 0;
    z-index: 20;
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    padding: 6px 10px calc(6px + env(safe-area-inset-bottom));
    background: var(--atlas-bg);
    border-top: 1px solid var(--atlas-line);
  }
  .ca-bottom-nav a {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 4px;
    min-height: 52px;
    color: var(--atlas-muted);
    font-size: 12px;
    text-decoration: none;
  }
  .ca-bottom-nav a svg {
    width: 20px;
    height: 20px;
  }
  .ca-bottom-nav a[aria-current='page'] {
    color: var(--atlas-text);
    font-weight: 600;
  }
  .ca-bottom-nav a[aria-current='page'] svg {
    stroke-width: 2.2;
  }
}
</style>
