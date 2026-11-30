<script setup lang="ts" generic="T extends { title: string; cover?: string | null }">
import { computed, ref, watch } from 'vue'
import { RouterLink, type RouteLocationRaw } from 'vue-router'
import { Heart, Image, Info } from '@lucide/vue'

const props = withDefaults(
  defineProps<{
    item: T
    /** 覆盖展示封面；在线封面需要改写成同源取图地址。 */
    cover?: string | null
    label?: string
    stamp?: string
    favorite?: boolean
    openLabel?: string
    to?: string
    detailsTo?: RouteLocationRaw
    pending?: boolean
    testId?: string
    metadata?: string[]
    /** 阅读端第二行说明（历史的时间 · 来源）；不参与标题与元信息拼接。 */
    subline?: string
    badges?: { text: string; tone: 'accent' | 'muted' }[]
    surface?: 'reader' | 'management'
    /** 在线收藏在手机上把来源名与状态拆成两行，避免状态被省略号截断。 */
    sourceWrap?: boolean
  }>(),
  {
    cover: undefined,
    label: '',
    stamp: '',
    favorite: undefined,
    openLabel: '',
    to: '',
    detailsTo: '',
    pending: false,
    testId: '',
    metadata: () => [],
    subline: '',
    badges: () => [],
    surface: 'management',
    sourceWrap: false,
  },
)
defineEmits<{ open: [item: T]; toggleFavorite: [item: T] }>()

const cover = computed(() => (props.cover === undefined ? (props.item.cover ?? null) : props.cover))
const coverFailed = ref(false)
watch(cover, () => {
  coverFailed.value = false
})

const reader = () => props.surface === 'reader'
</script>

<template>
  <article
    class="work-cover-card"
    :class="{
      'work-cover-card--reader': reader(),
      'work-cover-card--source-wrap': sourceWrap,
    }"
  >
    <div class="work-cover-frame">
      <component
        :is="to ? RouterLink : 'button'"
        :to="to || undefined"
        :type="to ? undefined : 'button'"
        class="work-cover-open"
        :data-testid="testId || undefined"
        :aria-label="openLabel || `打开 ${item.title}`"
        @click="!to && $emit('open', item)"
      >
        <span class="work-cover-image">
          <img
            v-if="cover && !coverFailed"
            :src="cover"
            :alt="item.title"
            loading="lazy"
            decoding="async"
            @error="coverFailed = true"
          />
          <Image v-else :size="28" aria-hidden="true" />
        </span>
      </component>
      <span class="work-cover-copy" :aria-hidden="reader() ? 'true' : undefined">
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
      <RouterLink
        v-if="detailsTo"
        class="work-cover-details"
        :to="detailsTo"
        :title="`《${item.title}》作品详情`"
        :aria-label="`《${item.title}》作品详情`"
      >
        <Info :size="13" aria-hidden="true" />详情
      </RouterLink>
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
        <Heart :size="15" aria-hidden="true" />
      </button>
    </div>
  </article>
</template>

<style scoped>
.work-cover-card {
  display: flex;
  flex-direction: column;
  gap: 7px;
  min-width: 0;
}
.work-cover-frame {
  position: relative;
}
.work-cover-open {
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
.work-cover-image {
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
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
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
  flex-direction: column;
  gap: 2px;
  width: 100%;
  padding: 7px 0 0;
  color: var(--atlas-text);
  font: inherit;
  text-align: left;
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
  font-family: 'Noto Serif SC', 'Songti SC', serif;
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
.work-cover-reader-source > span:not(.work-cover-stamp):not(.work-cover-reader-dot) {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.work-cover-reader-meta {
  flex: 1;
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
/* 手机三列卡只有约 110px；时间与来源允许折两行，390 不再把来源吃掉。 */
@media (max-width: 899px) {
  .work-cover-subline {
    display: -webkit-box;
    white-space: normal;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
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
/* 文字块底部是唯一的详情入口：44px 高，始终可见，不靠图标猜。 */
.work-cover-details {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  width: fit-content;
  min-height: 44px;
  margin-top: 2px;
  color: var(--atlas-muted);
  font-size: 11px;
  text-decoration: none;
}
.work-cover-details:hover {
  color: var(--atlas-text);
}
.work-cover-details:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.work-cover-stamp {
  display: inline-grid;
  place-items: center;
  flex: none;
  width: 16px;
  height: 16px;
  border: 1px solid var(--atlas-text);
  color: var(--atlas-text);
  font-family: 'Noto Serif SC', 'Songti SC', serif;
  font-size: 9px;
  line-height: 1;
}
/*
 * 阅读端封面是画面本身，收藏不再盖一枚纸白方块。
 * 墨色心形直接落在画面上，纸白描边负责在暗色封面上留下边界；选中时实心。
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
  filter: drop-shadow(0 0 0.6px var(--atlas-bg)) drop-shadow(0 0 1.2px var(--atlas-bg));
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
