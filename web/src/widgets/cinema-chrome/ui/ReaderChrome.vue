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
        class="reader-icon"
        :class="{ 'is-labeled': backLabel !== '返回' }"
        :aria-label="backLabel || '返回'"
        @click="emit('back')"
      >
        <ReadingIcon name="back" :size="19" />
        <span v-if="backLabel !== '返回'" class="reader-back-text">{{ backLabel }}</span>
      </button>
      <div class="reader-title">
        <b :title="workTitle">{{ workTitle || '漫画阅读' }}</b>
        <span :title="chapterTitle"
          ><template v-if="sourceName">{{ sourceName }} · </template>{{ chapterLine }}</span
        >
      </div>
      <button
        v-if="localVideo"
        type="button"
        class="reader-top-tool"
        aria-label="进入短视频模式"
        @click="emit('video')"
      >
        <ReadingIcon name="video" :size="18" /><span>短视频</span>
      </button>
      <button type="button" class="reader-top-tool" aria-label="设置" @click="emit('settings')">
        <ReadingIcon name="settings" :size="18" /><span>设置</span>
      </button>
    </header>

    <footer
      class="reader-chrome-bottom"
      @pointerenter="emit('pause')"
      @pointerleave="emit('resume')"
      @focusin="emit('pause')"
      @focusout="emit('resume')"
    >
      <div class="reader-rail-row" :class="{ 'has-status': !!status }">
        <button
          type="button"
          class="reader-page-indicator"
          :aria-label="`跳到页码，当前 ${shownPageLabel} / ${total} 页${mediaType === 'video' ? '，视频' : ''}`"
          @click="emit('jump')"
        >
          <span v-if="mediaType === 'video'" class="reader-page-media" aria-hidden="true">视频</span>
          <b>{{ shownPageLabel }}</b> <span>/ {{ total }}</span>
        </button>
        <button v-if="status" type="button" class="reader-status" @click="emit('retry')">
          {{ status.text }}<template v-if="status.action"> · {{ statusAction }}</template>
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
        <span v-if="chapterTotal > 0" class="reader-chapter-label">第 {{ chapterOrder }} / {{ chapterTotal }} 话</span>
      </div>
      <div class="reader-rail-actions">
        <button v-if="marks" type="button" class="reader-rail-btn reader-mark" @click="emit('mark')">
          <ReadingIcon name="heart" :size="19" /><span>喜好</span>
        </button>
        <button
          type="button"
          class="reader-rail-btn"
          :disabled="!canPrev"
          :title="canPrev ? '上一章' : '已是第一章'"
          @click="emit('previousChapter')"
        >
          <ReadingIcon name="previous" :size="19" /><span>上一章</span>
        </button>
        <button type="button" class="reader-rail-btn" @click="emit('catalog')">
          <ReadingIcon name="list" :size="19" /><span class="reader-catalog-label"
            >目录<template v-if="chapterTotal > 0"> · 第 {{ chapterOrder }} / {{ chapterTotal }} 话</template></span
          ><span class="reader-catalog-mobile">目录</span>
        </button>
        <button
          v-if="!hideNextChapter"
          type="button"
          class="reader-rail-btn"
          :disabled="!canNext"
          :title="canNext ? '下一章' : '已是最后一章'"
          @click="emit('nextChapter')"
        >
          <ReadingIcon name="following" :size="19" /><span>下一章</span>
        </button>
      </div>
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
.reader-chrome-top {
  position: absolute;
  top: 0;
  right: 0;
  left: 0;
  display: flex;
  align-items: center;
  gap: 16px;
  height: 56px;
  padding: 0 20px;
  background: rgba(11, 11, 10, 0.92);
  border-bottom: 1px solid #ffffff14;
  backdrop-filter: blur(14px);
  -webkit-backdrop-filter: blur(14px);
  pointer-events: auto;
}
.reader-chrome-bottom {
  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  display: flex;
  align-items: center;
  gap: 16px;
  height: 64px;
  padding: 0 20px;
  background: rgba(11, 11, 10, 0.94);
  border-top: 1px solid #ffffff14;
  backdrop-filter: blur(14px);
  -webkit-backdrop-filter: blur(14px);
  pointer-events: auto;
}
.reader-icon {
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  flex: none;
  padding: 0;
  color: #f2f0ec;
  background: none;
  border: 0;
  cursor: pointer;
}
.reader-icon:hover {
  background: #ffffff0f;
}
.reader-icon.is-labeled {
  display: inline-flex;
  width: auto;
  min-width: 44px;
  gap: 6px;
  padding: 0 10px;
}
.reader-back-text {
  font-size: 11px;
  letter-spacing: 0.04em;
  white-space: nowrap;
}
@media (max-width: 899px) {
  .reader-back-text {
    display: none;
  }
  .reader-icon.is-labeled {
    display: grid;
    width: 44px;
    padding: 0;
  }
}
.reader-title {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
  line-height: 1.4;
}
.reader-title b {
  overflow: hidden;
  font-family: var(--reader-display-font);
  font-size: 14px;
  font-weight: 400;
  letter-spacing: 0.1em;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.reader-title span {
  overflow: hidden;
  color: #8e8b86;
  font-size: 11.5px;
  letter-spacing: 0.08em;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.reader-top-tool {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 44px;
  padding: 0 10px;
  color: #8e8b86;
  background: none;
  border: 0;
  font: inherit;
  font-size: 12px;
  letter-spacing: 0.1em;
  cursor: pointer;
}
.reader-top-tool:hover {
  color: #f2f0ec;
  background: #ffffff0f;
}
.reader-rail-row {
  display: flex;
  flex: 1;
  align-items: center;
  gap: 16px;
  min-width: 0;
}
.reader-page-indicator {
  display: flex;
  flex: none;
  align-items: baseline;
  gap: 5px;
  min-width: 64px;
  height: 44px;
  padding: 0;
  color: #f2f0ec;
  background: none;
  border: 0;
  font: inherit;
  font-variant-numeric: tabular-nums;
  text-align: left;
  text-decoration: underline;
  text-decoration-color: #ffffff33;
  text-decoration-thickness: 1px;
  text-underline-offset: 4px;
  cursor: pointer;
}
.reader-page-indicator:hover {
  text-decoration-color: #f2f0ec;
}
.reader-page-indicator:hover span {
  color: #f2f0ec;
}
.reader-page-indicator b {
  font-size: 15px;
  font-weight: 500;
  letter-spacing: 0.04em;
}
.reader-page-indicator span {
  color: #8e8b86;
  font-size: 11.5px;
  letter-spacing: 0.04em;
}
.reader-page-media {
  flex: none;
  color: #8e8b86;
  font-size: 11px;
  letter-spacing: 0.12em;
}
.reader-status {
  flex: none;
  height: 44px;
  padding: 0 10px;
  color: #f2f0ec;
  background: none;
  border: 1px solid #ffffff1f;
  font: inherit;
  font-size: 11px;
  letter-spacing: 0.04em;
  cursor: pointer;
}
.reader-status:hover {
  background: #ffffff0f;
}
.reader-chapter-label {
  display: none;
  flex: none;
  color: #8e8b86;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.04em;
}
.reader-rail-actions {
  position: relative;
  display: flex;
  flex: none;
  align-items: center;
  gap: 2px;
}
@media (min-width: 900px) {
  .reader-rail-actions {
    padding-left: 16px;
  }
  .reader-rail-actions::before {
    content: '';
    position: absolute;
    top: 50%;
    left: 0;
    width: 1px;
    height: 24px;
    background: #ffffff14;
    transform: translateY(-50%);
  }
}
.reader-rail-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 44px;
  padding: 0 10px;
  color: var(--reader-tool);
  background: none;
  border: 0;
  font: inherit;
  font-size: 12px;
  letter-spacing: 0.08em;
  cursor: pointer;
}
.reader-rail-btn:hover:not(:disabled) {
  color: #f2f0ec;
  background: #ffffff0f;
}
.reader-rail-btn:disabled {
  color: var(--reader-disabled);
  cursor: default;
}
.reader-catalog-mobile {
  display: none;
}
.reader-chrome button:focus-visible {
  outline: 2px solid #f2f0ec;
  outline-offset: 3px;
}
@media (max-width: 899px) {
  .reader-chrome-top {
    gap: 6px;
    height: calc(56px + env(safe-area-inset-top));
    padding: env(safe-area-inset-top) max(12px, env(safe-area-inset-right)) 0 max(12px, env(safe-area-inset-left));
  }
  .reader-title b {
    font-size: 13px;
  }
  .reader-title span {
    font-size: 11.5px;
  }
  .reader-top-tool {
    width: 44px;
    flex: none;
    flex-direction: column;
    justify-content: center;
    gap: 2px;
    padding: 0;
  }
  .reader-top-tool span {
    display: block;
    font-size: 11px;
    line-height: 1.2;
    letter-spacing: 0.02em;
  }
  .reader-chrome-bottom {
    display: block;
    height: auto;
    padding: 0 env(safe-area-inset-right) calc(12px + env(safe-area-inset-bottom)) env(safe-area-inset-left);
  }
  .reader-rail-row {
    height: 44px;
    padding: 0 12px;
    gap: 12px;
  }
  .reader-page-indicator {
    min-width: 54px;
  }
  .reader-page-indicator b {
    font-size: 14px;
  }
  .reader-chapter-label {
    display: block;
    font-size: 11px;
  }
  .reader-rail-actions {
    border-top: 1px solid #ffffff14;
    gap: 0;
  }
  .reader-rail-btn,
  .reader-mark {
    flex: 1;
    flex-direction: column;
    justify-content: center;
    gap: 4px;
    height: 58px;
    padding: 0;
    border-right: 1px solid #ffffff14;
    font-size: 11px;
  }
  .reader-rail-btn:last-child {
    border-right: 0;
  }
  .reader-catalog-label {
    display: none;
  }
  .reader-catalog-mobile {
    display: inline;
  }
  .reader-status {
    font-size: 11px;
  }
  .reader-rail-row.has-status .reader-chapter-label {
    display: none;
  }
  .reader-rail-row.has-status .reader-ruler {
    min-width: 84px;
  }
}
/* 横屏手机：视口高度不足以叠放两行底栏，收为单行工具带。 */
@media (max-width: 899px) and (max-height: 520px) and (orientation: landscape) {
  .reader-chrome-top {
    gap: 4px;
    height: calc(48px + env(safe-area-inset-top));
    padding: env(safe-area-inset-top) max(10px, env(safe-area-inset-right)) 0 max(10px, env(safe-area-inset-left));
  }
  .reader-chrome-bottom {
    display: flex;
    align-items: center;
    gap: 8px;
    height: auto;
    padding: 0 max(10px, env(safe-area-inset-right)) env(safe-area-inset-bottom) max(10px, env(safe-area-inset-left));
  }
  .reader-rail-row {
    height: 46px;
    padding: 0;
    gap: 8px;
  }
  .reader-page-indicator {
    min-width: 48px;
  }
  .reader-chapter-label {
    display: none;
  }
  .reader-rail-actions {
    border-top: 0;
    gap: 0;
  }
  .reader-rail-btn,
  .reader-mark {
    flex: 0 0 auto;
    flex-direction: row;
    justify-content: center;
    gap: 4px;
    height: 44px;
    padding: 0 8px;
    border-right: 0;
  }
  .reader-catalog-label {
    display: none;
  }
  .reader-catalog-mobile {
    display: inline;
  }
}
@media (hover: none) {
  .reader-icon:active,
  .reader-top-tool:active,
  .reader-rail-btn:active:not(:disabled),
  .reader-status:active {
    color: #f2f0ec;
    background: #ffffff14;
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
