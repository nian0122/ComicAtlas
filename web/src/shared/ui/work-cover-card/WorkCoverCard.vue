<script setup lang="ts" generic="T extends { title: string; cover?: string | null }">
import { computed, ref, watch } from 'vue'
import { RouterLink, useRouter, type RouteLocationRaw } from 'vue-router'
import { Bookmark, Heart, Image } from '@lucide/vue'

const props = withDefaults(
  defineProps<{
    item: T
    /** 覆盖展示封面；在线封面需要改写成同源取图地址。 */
    cover?: string | null
    label?: string
    stamp?: string
    favorite?: boolean
    /** 本地喜欢用心，在线收藏用书签；两者是不同的数据。 */
    favoriteIcon?: 'heart' | 'bookmark'
    openLabel?: string
    to?: string
    pending?: boolean
    testId?: string
    metadata?: string[]
    /** 阅读端第二行说明（历史的时间 · 来源）；不参与标题与元信息拼接。 */
    subline?: string
    badges?: { text: string; tone: 'accent' | 'muted' }[]
    surface?: 'reader' | 'management'
    /** 在线收藏在手机上把来源名与状态拆成两行，避免状态被省略号截断。 */
    sourceWrap?: boolean
    /** 封面左上角书签：最近阅读页码或「完」，让阅读状态在条目上可见。 */
    slip?: string
    slipLabel?: string
    /** 阅读端文字动作：写明封面点击会继续阅读，而不是让读者猜图标。 */
    actionLabel?: string
    /** 动作目标与封面目标分开：封面可进详情，文字动作可直接续读。 */
    actionTo?: RouteLocationRaw
    /** 书架展示架空间有限：动作收进文字行，不再占一整行 44px。 */
    inlineActions?: boolean
    /** 来源不可用时封面不能再进入，只保留移除等本页动作。 */
    disabled?: boolean
    /** 在线来源封面比例不固定：管理端来源网格用 3:4 容纳 3:4 / 横版来源图。 */
    coverRatio?: '2:3' | '3:4'
    /** 来源图比例不固定时用 contain，避免把横版封面裁成竖条。 */
    coverFit?: 'cover' | 'contain'
  }>(),
  {
    cover: undefined,
    coverRatio: '2:3',
    coverFit: 'cover',
    label: '',
    stamp: '',
    favorite: undefined,
    favoriteIcon: 'heart',
    openLabel: '',
    to: '',
    pending: false,
    testId: '',
    metadata: () => [],
    subline: '',
    badges: () => [],
    surface: 'management',
    sourceWrap: false,
    slip: '',
    slipLabel: '',
    actionLabel: '',
    actionTo: undefined,
    inlineActions: false,
    disabled: false,
  },
)
const emit = defineEmits<{ open: [item: T]; toggleFavorite: [item: T] }>()

const cover = computed(() => (props.cover === undefined ? (props.item.cover ?? null) : props.cover))
const coverFailed = ref(false)
watch(cover, () => {
  coverFailed.value = false
})
const showCoverBackdrop = computed(() => props.coverFit === 'contain' && Boolean(cover.value) && !coverFailed.value)

const reader = () => props.surface === 'reader'
const router = useRouter()
function openCopy() {
  if (!reader() || props.disabled) return
  if (props.to) {
    void router.push(props.to)
    return
  }
  emit('open', props.item)
}
</script>

<template>
  <article
    class="work-cover-card"
    :class="{
      'work-cover-card--reader': reader(),
      'work-cover-card--source-wrap': sourceWrap,
      'work-cover-card--ratio-3-4': coverRatio === '3:4',
      'work-cover-card--fit-contain': coverFit === 'contain',
      'work-cover-card--backdrop': showCoverBackdrop,
    }"
  >
    <div class="work-cover-frame">
      <component
        :is="disabled ? 'span' : to ? RouterLink : 'button'"
        :to="disabled ? undefined : to || undefined"
        :type="disabled || to ? undefined : 'button'"
        class="work-cover-open"
        :class="{ 'is-disabled': disabled }"
        :data-testid="testId || undefined"
        :aria-label="openLabel || `打开 ${item.title}`"
        :aria-disabled="disabled || undefined"
        @click="!to && !disabled && $emit('open', item)"
      >
        <span class="work-cover-image">
          <img
            v-if="showCoverBackdrop"
            class="work-cover-backdrop"
            :src="cover ?? undefined"
            alt=""
            aria-hidden="true"
            loading="lazy"
            decoding="async"
            draggable="false"
            @error="coverFailed = true"
          />
          <img
            v-if="cover && !coverFailed"
            class="work-cover-foreground"
            :src="cover"
            :alt="item.title"
            loading="lazy"
            decoding="async"
            draggable="false"
            @error="coverFailed = true"
          />
          <Image v-else :size="28" aria-hidden="true" />
        </span>
        <span v-if="disabled" class="work-cover-disabled-stamp">来源不可用</span>
      </component>
      <span class="work-cover-copy" :aria-hidden="reader() ? 'true' : undefined" @click="openCopy">
        <span class="work-cover-title" :title="item.title">{{ item.title }}</span>
        <span v-if="reader() && (label || metadata.length)" class="work-cover-reader-source">
          <span v-if="stamp" class="work-cover-stamp">{{ stamp }}</span>
          <span v-if="label" :title="label">{{ label }}</span>
          <span v-if="label && metadata.length" class="work-cover-reader-dot">·</span>
          <span v-if="metadata.length" class="work-cover-reader-meta" :title="metadata.join(' · ')">{{
            metadata.join(' · ')
          }}</span>
        </span>
        <template v-else-if="!reader()">
          <span v-for="(text, index) in metadata" :key="index" class="work-cover-meta" :title="text">{{ text }}</span>
          <span
            v-for="badge in badges"
            :key="badge.text"
            class="work-cover-badge"
            :class="`work-cover-badge-${badge.tone}`"
            >{{ badge.text }}</span
          >
        </template>
        <span v-if="reader() && subline" class="work-cover-subline" :title="subline">{{ subline }}</span>
      </span>
      <span v-if="reader() && inlineActions && !disabled && actionLabel" class="work-cover-inline-actions">
        <RouterLink
          v-if="actionLabel && (actionTo || to)"
          :to="(actionTo || to) as RouteLocationRaw"
          :aria-label="`${actionLabel}《${item.title}》`"
          >{{ actionLabel }}</RouterLink
        >
      </span>
      <span v-if="reader() && slip" class="work-cover-slip" :title="slipLabel" aria-hidden="true">{{ slip }}</span>
      <div v-if="reader() && !inlineActions && !disabled && actionLabel" class="work-cover-actions">
        <RouterLink
          v-if="actionLabel && (actionTo || to)"
          class="work-cover-action is-primary"
          :to="(actionTo || to) as RouteLocationRaw"
          :aria-label="`${actionLabel}《${item.title}》`"
          >{{ actionLabel }}</RouterLink
        >
        <button
          v-else-if="actionLabel"
          type="button"
          class="work-cover-action is-primary"
          :aria-label="`${actionLabel}《${item.title}》`"
          @click="$emit('open', item)"
        >
          {{ actionLabel }}
        </button>
      </div>
      <button
        v-if="favorite !== undefined"
        type="button"
        class="work-cover-favorite"
        :class="{ 'is-active': favorite }"
        :aria-pressed="favorite"
        :aria-label="favorite ? `取消收藏《${item.title}》` : `收藏《${item.title}》`"
        :disabled="pending"
        @click.stop="$emit('toggleFavorite', item)"
      >
        <Bookmark v-if="favoriteIcon === 'bookmark'" :size="15" aria-hidden="true" />
        <Heart v-else :size="15" aria-hidden="true" />
      </button>
    </div>
  </article>
</template>

<style scoped>
.work-cover-card {
  display: flex;
  flex-direction: column;
  gap: 7px;
  height: 100%;
  min-width: 0;
}
.work-cover-frame {
  position: relative;
  display: flex;
  flex: 1;
  flex-direction: column;
}
.work-cover-open {
  position: relative;
  display: block;
  width: 100%;
  padding: 0;
  border: 0;
  background: none;
  color: inherit;
  font: inherit;
  text-align: left;
  text-decoration: none;
  cursor: pointer;
}
.work-cover-open:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
  border-radius: var(--atlas-radius-cover);
}
.work-cover-open.is-disabled {
  cursor: default;
}
.work-cover-open.is-disabled .work-cover-image {
  opacity: 0.68;
}
.work-cover-disabled-stamp {
  position: absolute;
  bottom: 8px;
  left: 8px;
  z-index: 2;
  padding: 2px 6px;
  border: 1px solid var(--atlas-line);
  background: var(--atlas-bg);
  color: var(--atlas-text);
  font-family: var(--atlas-font);
  font-size: 10.5px;
  line-height: 1.5;
  letter-spacing: 0.04em;
}
.work-cover-image {
  position: relative;
  isolation: isolate;
  display: flex;
  align-items: center;
  justify-content: center;
  aspect-ratio: 2 / 3;
  overflow: hidden;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-cover);
  background: var(--atlas-surface);
  color: var(--atlas-faint);
  transition: border-color var(--atlas-control-transition);
}
.work-cover-image img {
  position: relative;
  z-index: 1;
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.work-cover-image .work-cover-backdrop {
  position: absolute;
  inset: 0;
  z-index: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  filter: blur(20px) brightness(0.46) saturate(0.9);
  pointer-events: none;
  transform: scale(1.18);
}
.work-cover-card--ratio-3-4 .work-cover-image {
  aspect-ratio: 3 / 4;
}
.work-cover-card--fit-contain .work-cover-foreground {
  object-fit: contain;
}
.work-cover-card:hover .work-cover-image {
  border-color: var(--atlas-control-border-hover);
}
.work-cover-favorite {
  position: absolute;
  top: 7px;
  right: 7px;
  display: inline-grid;
  place-items: center;
  width: 30px;
  height: 30px;
  padding: 0;
  border: 1px solid #ffffff29;
  border-radius: 6px;
  background: #080808cc;
  color: var(--atlas-text);
  opacity: 0;
  transition:
    opacity var(--atlas-control-transition),
    border-color var(--atlas-control-transition),
    color var(--atlas-control-transition);
}
.work-cover-card:hover .work-cover-favorite,
.work-cover-card:focus-within .work-cover-favorite,
.work-cover-favorite.is-active {
  opacity: 1;
}
/* 管理端卡片保留常驻收藏入口，触屏也有可见落点；阅读端仍按原有 hover 行为。 */
.work-cover-card:not(.work-cover-card--reader) .work-cover-favorite {
  opacity: 0.55;
}
.work-cover-card:not(.work-cover-card--reader) .work-cover-favorite:hover,
.work-cover-card:not(.work-cover-card--reader) .work-cover-favorite:focus-visible,
.work-cover-card:not(.work-cover-card--reader) .work-cover-favorite.is-active {
  opacity: 1;
}
.work-cover-card:not(.work-cover-card--reader) .work-cover-favorite::before {
  content: '';
  position: absolute;
  inset: -7px;
  border-radius: inherit;
}
@media (hover: none) {
  .work-cover-card:not(.work-cover-card--reader) .work-cover-favorite {
    opacity: 0.85;
  }
}
.work-cover-favorite:hover {
  border-color: var(--atlas-accent);
  color: var(--atlas-accent);
}
.work-cover-favorite.is-active {
  border-color: var(--atlas-accent);
  color: var(--atlas-accent);
}
.work-cover-favorite.is-active :deep(svg) {
  fill: currentColor;
}
.work-cover-favorite:disabled {
  cursor: wait;
  opacity: 0.55;
}
.work-cover-favorite:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.work-cover-copy {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 2px;
  width: 100%;
  padding: 7px 0 0;
  color: var(--atlas-text);
  font: inherit;
  text-align: left;
}
.work-cover-card--reader .work-cover-copy {
  cursor: pointer;
}
.work-cover-card--reader .work-cover-open.is-disabled + .work-cover-copy {
  cursor: default;
}
.work-cover-title {
  display: -webkit-box;
  overflow: hidden;
  font-size: 13px;
  line-height: 1.4;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  text-wrap: balance;
}
.work-cover-meta {
  overflow: hidden;
  color: var(--atlas-faint);
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.work-cover-badge {
  align-self: flex-start;
  padding: 1px 6px;
  border-radius: 4px;
  font-size: 10px;
  line-height: 1.5;
}
.work-cover-badge-accent {
  background: var(--atlas-accent-soft);
  color: var(--atlas-accent);
}
.work-cover-badge-muted {
  background: var(--atlas-raised);
  color: var(--atlas-muted);
}
.work-cover-card--reader .work-cover-copy {
  min-height: 78px;
  padding-top: 9px;
}
.work-cover-card--reader .work-cover-title {
  margin: 0;
  font-family: var(--reader-display-font);
  font-size: 14px;
  line-height: 1.6;
  letter-spacing: 0;
}
.work-cover-reader-source {
  display: flex;
  align-items: center;
  gap: 3px 5px;
  margin-top: 4px;
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.5;
  letter-spacing: 0;
}
.work-cover-reader-source > span:not(.work-cover-stamp):not(.work-cover-reader-dot):not(.work-cover-reader-meta) {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.work-cover-reader-meta {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.work-cover-subline {
  display: block;
  margin-top: 2px;
  overflow: hidden;
  color: var(--atlas-faint);
  font-size: 11px;
  line-height: 1.5;
  text-overflow: ellipsis;
  white-space: nowrap;
}
/*
 * 手机两列卡约 170px，但来源名仍可能很长。页码行允许折两行，时间与来源保持单行；
 * 来源名宁可省略，也不能被拆成「漫画源 / 甲」这种读不出来的两段。
 */
@media (max-width: 899px) {
  .work-cover-reader-source {
    align-items: flex-start;
  }
  .work-cover-reader-source > .work-cover-reader-meta {
    display: -webkit-box;
    overflow: hidden;
    line-height: 1.45;
    white-space: normal;
    word-break: keep-all;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
  }
  .work-cover-subline {
    display: block;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
}
@media (max-width: 899px) {
  .work-cover-card--source-wrap .work-cover-reader-source {
    flex-wrap: wrap;
    row-gap: 1px;
    font-size: 11px;
    letter-spacing: 0.06em;
  }
  .work-cover-card--source-wrap .work-cover-reader-meta {
    flex: 0 0 100%;
  }
}
/* 动作写出来：封面点击与文字动作各自有明确去处，不靠 16px 图标猜。 */
.work-cover-inline-actions {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: 4px;
  min-height: 44px;
}
.work-cover-inline-actions a {
  display: inline-flex;
  align-items: center;
  min-width: 44px;
  min-height: 44px;
  color: var(--atlas-muted);
  font-size: 11px;
  letter-spacing: 0.04em;
  text-decoration: none;
}
.work-cover-inline-actions a:first-child {
  color: var(--atlas-text);
  font-weight: 500;
}
.work-cover-inline-actions a:hover {
  color: var(--atlas-text);
}
.work-cover-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  min-height: 44px;
  margin-top: auto;
}
.work-cover-action {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 44px;
  min-height: 44px;
  padding: 0;
  border: 0;
  border-radius: var(--atlas-radius-control);
  background: none;
  color: var(--atlas-muted);
  font-family: inherit;
  font-size: 11px;
  letter-spacing: 0.06em;
  text-decoration: none;
  cursor: pointer;
}
.work-cover-action.is-primary {
  flex: 0 0 auto;
  min-width: 0;
  padding: 0 10px;
  border: 1px solid var(--atlas-text);
  background: var(--atlas-text);
  color: var(--atlas-bg);
  font-weight: 500;
  white-space: nowrap;
}
.work-cover-action.is-primary:hover {
  border-color: var(--atlas-text);
  background: var(--atlas-text);
  color: var(--atlas-bg);
}
.work-cover-action:hover {
  color: var(--atlas-text);
}
.work-cover-action:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
/* 书签：最近阅读页码或「完」，让「我读到哪了」在书架上可见。 */
.work-cover-slip {
  position: absolute;
  top: 0;
  left: 0;
  z-index: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  min-width: 20px;
  height: 26px;
  padding: 0 3px;
  border: 1px solid var(--atlas-text);
  border-top: 0;
  background: var(--atlas-bg);
  color: var(--atlas-text);
  font-family: var(--reader-display-font);
  font-size: 10px;
  line-height: 1;
  font-variant-numeric: tabular-nums;
  pointer-events: none;
}
@media (max-width: 899px) {
  .work-cover-slip {
    min-width: 18px;
    height: 24px;
    font-size: 11px;
  }
}
.work-cover-stamp {
  display: inline-grid;
  place-items: center;
  flex: none;
  width: 16px;
  height: 16px;
  border: 1px solid var(--atlas-text);
  color: var(--atlas-text);
  font-family: var(--reader-display-font);
  font-size: 9px;
  line-height: 1;
}
/*
 * 阅读端封面是画面本身，收藏不盖纸白圆片。
 * 墨色心形直接落在画面上，纸白投影负责在暗色封面上留下边界；选中时实心。
 */
.work-cover-card--reader .work-cover-favorite {
  top: 0;
  right: 0;
  width: 44px;
  height: 44px;
  border: 0;
  border-radius: 0;
  background: transparent;
  color: var(--atlas-text);
  opacity: 1;
  filter: drop-shadow(0 0 3px var(--atlas-bg)) drop-shadow(0 0 1px var(--atlas-bg));
}
.work-cover-card--reader .work-cover-favorite::before {
  content: none;
}
.work-cover-card--reader .work-cover-favorite :deep(svg) {
  position: relative;
  z-index: 1;
  width: 18px;
  height: 18px;
  stroke-width: 1.7;
}
.work-cover-card--reader .work-cover-favorite:hover,
.work-cover-card--reader .work-cover-favorite.is-active {
  border: 0;
  color: var(--atlas-text);
}
@media (hover: hover) {
  .work-cover-card--reader .work-cover-favorite {
    opacity: 0;
  }
  .work-cover-card--reader:hover .work-cover-favorite,
  .work-cover-card--reader:focus-within .work-cover-favorite,
  .work-cover-card--reader .work-cover-favorite.is-active {
    opacity: 1;
  }
}
@media (max-width: 899px) {
  .work-cover-reader-dot {
    display: none;
  }
}
@media (prefers-reduced-motion: reduce) {
  .work-cover-image,
  .work-cover-favorite {
    transition: none;
  }
}
/* 阅读端心形常驻；请求中必须给出可见的禁用反馈，不能被 is-active 的 opacity:1 覆盖。 */
.work-cover-card--reader .work-cover-favorite:disabled {
  opacity: 0.55;
  cursor: wait;
}
</style>
