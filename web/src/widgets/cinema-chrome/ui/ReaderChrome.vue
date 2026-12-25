<script setup lang="ts">
import { computed, ref } from 'vue'
import { ReaderRuler } from '@/features/reader-navigation'
import { chapterDisplayTitle } from '@/entities/chapter'
import { ReadingIcon } from '@/shared/ui/reading'

const props = defineProps<{
  workTitle: string
  chapterTitle: string
  sourceName?: string
  backLabel?: string
  page: number
  pageLabel: string
  pageLabelFor: (page: number) => string
  total: number
  position: number
  positionTotal: number
  pageForPosition: (position: number) => number
  mediaType?: 'image' | 'video'
  chapterOrder: number
  chapterTotal: number
  canPrev: boolean
  canNext: boolean
  marks: boolean
  localVideo: boolean
  direction: 'ltr' | 'rtl'
  stepNext: number
  stepPrevious: number
  hideNextChapter?: boolean
  status: { text: string; action?: string } | null
}>()
const statusAction = computed(() => (props.status?.action === 'settings' ? '设置' : '重试'))
/** 章节标题若已自带「第 N 话」，不再前置一次话序。 */
const chapterLine = computed(() => {
  const title = chapterDisplayTitle(props.chapterTitle)
  if (!title) return props.chapterOrder > 0 ? `第 ${props.chapterOrder} 话` : ''
  return props.chapterOrder > 0 ? `第 ${props.chapterOrder} 话 · ${title}` : title
})
const previewPage = ref<number | null>(null)
const shownPageLabel = computed(() =>
  previewPage.value === null ? props.pageLabel : props.pageLabelFor(previewPage.value),
)
/** 页码文本会在拖动中变化；预留足够宽度，避免页尺随文字宽度伸缩而偏移落点。 */
const pageNumberWidth = computed(() => `${Math.max(3, String(props.total).length * 2)}ch`)
const emit = defineEmits<{
  back: []
  video: []
  settings: []
  mark: []
  previousChapter: []
  nextChapter: []
  catalog: []
  seek: [page: number]
  jump: []
  retry: []
  pause: []
  resume: []
}>()
function seek(page: number) {
  previewPage.value = null
  emit('seek', page)
}
</script>
<template>
  <div class="reader-chrome">
    <header
      class="reader-chrome-top"
      @pointerenter="emit('pause')"
      @pointerleave="emit('resume')"
      @focusin="emit('pause')"
      @focusout="emit('resume')"
    >
      <button
        type="button"
        class="reader-icon reader-glass-btn"
        :aria-label="backLabel || '返回'"
        :title="backLabel || '返回'"
        @click="emit('back')"
      >
        <ReadingIcon name="back" :size="20" />
      </button>
      <div class="reader-chapter-dock reader-glass">
        <button
          type="button"
          class="reader-chapter-step"
          :disabled="!canPrev"
          aria-label="上一章"
          :title="canPrev ? '上一章' : '已是第一章'"
          @click="emit('previousChapter')"
        >
          <ReadingIcon name="previous" :size="18" />
        </button>
        <button
          type="button"
          class="reader-chapter-switch"
          :aria-label="chapterTotal > 0 ? `打开目录，当前第 ${chapterOrder} / ${chapterTotal} 话` : '打开目录'"
          :title="chapterTitle"
          @click="emit('catalog')"
        >
          <span class="reader-chapter-work">{{ workTitle || '漫画阅读' }}</span>
          <span class="reader-chapter-line">
            <span class="reader-chapter-line-text"
              ><template v-if="sourceName">{{ sourceName }} · </template>{{ chapterLine || '目录' }}</span
            ><ReadingIcon name="down" :size="14" />
          </span>
        </button>
        <button
          v-if="!hideNextChapter"
          type="button"
          class="reader-chapter-step"
          :disabled="!canNext"
          aria-label="下一章"
          :title="canNext ? '下一章' : '已是最后一章'"
          @click="emit('nextChapter')"
        >
          <ReadingIcon name="following" :size="18" />
        </button>
      </div>
      <div class="reader-top-actions">
        <button
          v-if="localVideo"
          type="button"
          class="reader-top-tool reader-glass-btn"
          aria-label="进入短视频模式"
          title="进入短视频模式"
          @click="emit('video')"
        >
          <ReadingIcon name="video" :size="19" />
        </button>
      </div>
    </header>

    <footer
      class="reader-chrome-bottom"
      @pointerenter="emit('pause')"
      @pointerleave="emit('resume')"
      @focusin="emit('pause')"
      @focusout="emit('resume')"
    >
      <button
        v-if="marks"
        type="button"
        class="reader-rail-btn reader-rail-icon reader-mark reader-glass-btn"
        aria-label="喜好"
        title="喜好"
        @click="emit('mark')"
      >
        <ReadingIcon name="heart" :size="19" />
      </button>
      <div class="reader-pager reader-glass">
        <div class="reader-rail-row">
          <button
            type="button"
            class="reader-page-indicator"
            :aria-label="`跳到页码，当前 ${shownPageLabel} / ${total} 页${mediaType === 'video' ? '，视频' : ''}`"
            @click="emit('jump')"
          >
            <span v-if="mediaType === 'video'" class="reader-page-media" aria-hidden="true">视频</span>
            <b :style="{ minWidth: pageNumberWidth }">{{ shownPageLabel }}</b> <span>/ {{ total }}</span>
          </button>
          <ReaderRuler
            :page="page"
            :page-label="pageLabel"
            :page-label-for="pageLabelFor"
            :total="total"
            :position="position"
            :position-total="positionTotal"
            :page-for-position="pageForPosition"
            :direction="direction"
            :step-next="stepNext"
            :step-previous="stepPrevious"
            @seek="seek"
            @preview="previewPage = $event"
          />
        </div>
      </div>
      <button
        type="button"
        class="reader-rail-btn reader-rail-icon reader-settings reader-glass-btn"
        aria-label="设置"
        title="设置"
        @click="emit('settings')"
      >
        <ReadingIcon name="settings" :size="19" />
      </button>
      <button v-if="status" type="button" class="reader-status reader-glass" @click="emit('retry')">
        {{ status.text }}<template v-if="status.action"> · {{ statusAction }}</template>
      </button>
    </footer>
  </div>
</template>
<style scoped>
.reader-chrome {
  position: fixed;
  inset: 0;
  z-index: 40;
  color: #f2f0ec;
  pointer-events: none;
  user-select: none;
  -webkit-user-select: none;
}
.reader-chrome button:focus-visible {
  outline: 2px solid #f2f0ec;
  outline-offset: 3px;
}
.reader-glass {
  background: var(--reader-glass);
  border: 1px solid var(--reader-glass-border);
  box-shadow: var(--reader-glass-shadow);
  -webkit-backdrop-filter: blur(18px) saturate(140%);
  backdrop-filter: blur(18px) saturate(140%);
}
.reader-glass-btn {
  display: inline-flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  padding: 0;
  color: #f2f0ec;
  background: var(--reader-glass);
  border: 1px solid var(--reader-glass-border);
  border-radius: 999px;
  box-shadow: var(--reader-glass-shadow);
  -webkit-backdrop-filter: blur(18px) saturate(140%);
  backdrop-filter: blur(18px) saturate(140%);
  cursor: pointer;
  pointer-events: auto;
  transition:
    background-color 160ms ease,
    border-color 160ms ease,
    color 160ms ease;
}
.reader-glass-btn:hover:not(:disabled) {
  color: #fff;
  background: var(--reader-glass-strong);
  border-color: rgba(255, 255, 255, 0.24);
}
.reader-chrome-top {
  position: absolute;
  top: 0;
  left: 50%;
  display: grid;
  grid-template-columns: 44px minmax(0, 1fr) 44px;
  align-items: center;
  gap: 10px;
  width: min(100%, 980px);
  padding: calc(10px + env(safe-area-inset-top)) max(12px, env(safe-area-inset-right)) 0
    max(12px, env(safe-area-inset-left));
  transform: translateX(-50%);
  pointer-events: none;
}
.reader-chapter-dock {
  display: flex;
  align-items: center;
  justify-self: center;
  width: min(100%, 380px);
  height: 48px;
  overflow: hidden;
  border-radius: 999px;
  pointer-events: auto;
}
.reader-chapter-step {
  display: grid;
  flex: none;
  place-items: center;
  width: 36px;
  height: 48px;
  padding: 0;
  color: var(--reader-tool);
  background: none;
  border: 0;
  cursor: pointer;
  transition:
    color 160ms ease,
    background-color 160ms ease;
}
.reader-chapter-step:hover:not(:disabled) {
  color: #fff;
  background: rgba(255, 255, 255, 0.08);
}
.reader-chapter-step:disabled {
  color: var(--reader-disabled);
  cursor: default;
}
.reader-chapter-switch {
  display: flex;
  flex: 1;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 1px;
  min-width: 0;
  height: 48px;
  padding: 0 4px;
  color: #f2f0ec;
  text-align: center;
  background: none;
  border: 0;
  cursor: pointer;
  transition: background-color 160ms ease;
}
.reader-chapter-switch:hover {
  background: rgba(255, 255, 255, 0.05);
}
.reader-chapter-work,
.reader-chapter-line-text {
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.reader-chapter-work {
  font-family: var(--reader-display-font);
  font-size: 12.5px;
  font-weight: 400;
  line-height: 1.25;
  letter-spacing: 0.08em;
}
.reader-chapter-line {
  display: flex;
  align-items: center;
  gap: 4px;
  max-width: 100%;
  color: var(--reader-tool);
  font-size: 11px;
  line-height: 1.25;
  letter-spacing: 0.04em;
}
.reader-chapter-line :deep(svg) {
  flex: none;
}
.reader-chapter-dock button:focus-visible {
  outline-offset: -4px;
}
.reader-top-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
}
.reader-chrome-bottom {
  position: absolute;
  bottom: 0;
  left: 50%;
  display: grid;
  grid-template-areas: 'mark pager settings';
  grid-template-columns: 44px minmax(0, 1fr) 44px;
  align-items: center;
  gap: 12px;
  width: min(calc(100% - 32px), 860px);
  padding: 0 0 calc(16px + env(safe-area-inset-bottom));
  transform: translateX(-50%);
  pointer-events: none;
}
.reader-mark {
  grid-area: mark;
}
.reader-settings {
  grid-area: settings;
}
.reader-pager {
  grid-area: pager;
  display: flex;
  align-items: center;
  min-width: 0;
  height: 44px;
  padding: 0 10px 0 6px;
  border-radius: 999px;
  pointer-events: auto;
}
.reader-rail-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  min-width: 0;
  height: 44px;
}
.reader-page-indicator {
  display: block;
  flex: none;
  min-width: 52px;
  height: 44px;
  padding: 0 4px;
  color: #f2f0ec;
  background: none;
  border: 0;
  font: inherit;
  font-variant-numeric: tabular-nums;
  line-height: 44px;
  text-align: left;
  white-space: nowrap;
  cursor: pointer;
}
.reader-page-indicator:hover {
  color: #fff;
}
.reader-page-indicator b {
  display: inline-block;
  font-size: 14px;
  font-weight: 600;
  letter-spacing: 0.02em;
}
.reader-page-indicator span {
  color: var(--reader-tool);
  font-size: 11px;
  letter-spacing: 0.02em;
}
.reader-page-media {
  flex: none;
  color: var(--reader-muted);
  font-size: 11px;
  letter-spacing: 0.08em;
}
.reader-status {
  position: absolute;
  bottom: calc(100% + 10px);
  left: 50%;
  height: 36px;
  padding: 0 14px;
  color: #f2f0ec;
  border-radius: 999px;
  font: inherit;
  font-size: 11px;
  letter-spacing: 0.04em;
  white-space: nowrap;
  transform: translateX(-50%);
  pointer-events: auto;
  cursor: pointer;
}
.reader-status:hover {
  background: var(--reader-glass-strong);
}
@media (max-width: 899px) {
  .reader-chrome-top {
    gap: 8px;
    padding: calc(10px + env(safe-area-inset-top)) max(12px, env(safe-area-inset-right)) 0
      max(12px, env(safe-area-inset-left));
  }
  .reader-chapter-dock {
    height: 48px;
  }
  .reader-chrome-bottom {
    grid-template-areas:
      'mark . settings'
      'pager pager pager';
    gap: 8px 12px;
    width: 100%;
    padding: 0 16px calc(12px + env(safe-area-inset-bottom));
  }
  .reader-pager {
    height: 44px;
  }
}
@media (max-width: 899px) and (max-height: 520px) and (orientation: landscape) {
  .reader-chrome-top {
    gap: 6px;
    padding: calc(6px + env(safe-area-inset-top)) max(12px, env(safe-area-inset-right)) 0
      max(12px, env(safe-area-inset-left));
  }
  .reader-chapter-dock,
  .reader-chapter-step,
  .reader-chapter-switch {
    height: 44px;
  }
  .reader-chrome-bottom {
    grid-template-areas: 'mark pager settings';
    grid-template-columns: 44px minmax(0, 1fr) 44px;
    gap: 8px;
    padding: 0 max(12px, env(safe-area-inset-right)) calc(6px + env(safe-area-inset-bottom))
      max(12px, env(safe-area-inset-left));
  }
}
@media (hover: none) {
  .reader-glass-btn:active:not(:disabled),
  .reader-chapter-step:active:not(:disabled),
  .reader-chapter-switch:active,
  .reader-page-indicator:active,
  .reader-status:active {
    color: #fff;
    background: rgba(255, 255, 255, 0.16);
  }
}
/* 唤出/收起只做透明度过渡；位移留给抽屉，避免覆盖层按钮在动画中难以命中。 */
.reader-chrome-enter-active,
.reader-chrome-leave-active {
  transition: opacity 160ms ease;
}
.reader-chrome-enter-from,
.reader-chrome-leave-to {
  opacity: 0;
}
@media (prefers-reduced-motion: reduce) {
  .reader-chrome-enter-active,
  .reader-chrome-leave-active {
    transition: none;
  }
}
</style>
