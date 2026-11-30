<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { reactionKey, reactionTypes, type ManagedReaction } from '@/entities/managed-reaction'
import { ManagementIcon, ManagementImage, formatDate } from '@/shared/ui/management'
import { canRecycleDislike } from '../model/recycle'

/*
 * 一条标记的两种呈现：网格用于看图，紧凑行用于成批扫读。
 * 喜欢／不喜欢由所在栏决定，卡片不再重复一枚同值的标签；
 * 属性、状态与动作只保留一份，换布局不改语义。
 */
const props = withDefaults(
  defineProps<{
    item: ManagedReaction
    selected: boolean
    selectable: boolean
    writable: boolean
    mode: 'grid' | 'row'
    busy?: boolean
  }>(),
  { busy: false },
)
const emit = defineEmits<{ toggle: []; preview: []; recycle: []; clear: [] }>()
const titleId = computed(() => `reaction-${props.item.targetType}-${props.item.targetId}`)
const mark = computed(() => reactionKey(props.item))
const typeLabel = computed(() => reactionTypes[props.item.targetType])
const location = computed(() => ({
  path: '/manage',
  query: {
    comic: props.item.comicId,
    chapter:
      props.item.targetType === 'comic'
        ? undefined
        : props.item.targetType === 'chapter'
          ? props.item.targetId
          : (props.item.chapterId ?? undefined),
  },
}))
const readTarget = computed(() =>
  props.item.targetType === 'comic'
    ? props.item.lastReadChapterId
      ? `/reader/${encodeURIComponent(props.item.lastReadChapterId)}`
      : `/comic/${encodeURIComponent(props.item.comicId)}`
    : '',
)
const meta = computed(() => {
  const item = props.item
  if (item.targetType === 'comic')
    return item.lastReadPageNumber ? `${typeLabel.value} · 上次读到第 ${item.lastReadPageNumber} 页` : typeLabel.value
  if (item.targetType === 'chapter') return `${typeLabel.value} · ${item.comicTitle}`
  const kind = item.mediaType === 'video' ? '视频' : '图片'
  const page = item.pageNumber === null ? '' : ` · 第 ${item.pageNumber} 项`
  return `${kind}${page} · ${item.comicTitle}`
})
const status = computed(() => {
  if (!props.item.canChange) return { short: '状态变更中', long: '状态变更中，暂不可修改', tone: 'warn' as const }
  if (props.item.hidden) return { short: '已回收', long: '内容或所属层级已回收', tone: 'muted' as const }
  return null
})
const previewable = computed(
  () => props.item.targetType === 'media' && !props.item.hidden && Boolean(props.item.contentUrl),
)
const locate = computed(() => props.item.targetType === 'media' && !props.item.hidden)
const clearable = computed(
  () =>
    props.writable &&
    props.item.targetType === 'comic' &&
    props.item.value === 'like' &&
    !props.item.hidden &&
    props.item.canChange,
)
const recyclable = computed(() => props.writable && canRecycleDislike(props.item))
/** 原生勾选在达到上限时会保持原状，这里先恢复为当前选集再交给父级修改。 */
function onToggle(event: Event) {
  ;(event.target as HTMLInputElement).checked = props.selected
  emit('toggle')
}
</script>
<template>
  <article
    v-if="mode === 'grid'"
    class="rating-card"
    :class="{ 'is-selected': selected, 'is-hidden': item.hidden, selected }"
    :aria-labelledby="titleId"
    :data-reaction-target="item.targetId"
    :data-reaction-type="item.targetType"
  >
    <div class="rating-visual mw-tile-cover mw-tile-cover-line mw-tile-cover-surface">
      <span v-if="item.hidden" class="rating-placeholder" role="img" aria-label="回收内容不可预览"
        ><ManagementIcon name="trash" :size="20" /><small>已回收</small></span
      >
      <button
        v-else-if="item.targetType === 'media'"
        class="rating-open"
        :data-reaction-preview="mark"
        :aria-label="'预览标记媒体' + item.title"
        :disabled="!item.contentUrl"
        @click="previewable ? emit('preview') : undefined"
      >
        <ManagementImage :src="item.previewUrl ?? null" :alt="item.title" />
        <ManagementIcon v-if="item.mediaType === 'video'" class="rating-video-mark" name="video" :size="18" />
      </button>
      <RouterLink v-else class="rating-open" :to="location" :aria-label="'打开标记' + typeLabel + item.title"
        ><ManagementImage :src="item.previewUrl ?? null" :alt="item.title"
      /></RouterLink>
      <label class="mw-file-check rating-pick"
        ><input
          type="checkbox"
          :checked="selected"
          :disabled="!selectable"
          :aria-label="'选择标记' + typeLabel + '：' + item.title"
          @change="onToggle"
      /></label>
    </div>
    <div class="mw-file-caption">
      <div class="mw-file-copy">
        <strong :id="titleId" class="mw-file-title" :title="item.title">{{ item.title }}</strong>
        <small class="rating-meta" :title="meta">{{ meta }}</small>
      </div>
    </div>
    <footer class="rating-foot">
      <span class="rating-date">{{ formatDate(item.updatedAt) }}</span>
      <span v-if="status" class="rating-status" :class="`is-${status.tone}`" :title="status.long">{{
        status.short
      }}</span>
      <div v-else class="rating-tools">
        <RouterLink
          v-if="item.targetType === 'comic'"
          class="rating-tool"
          :to="readTarget"
          :aria-label="`去读《${item.title}》`"
          title="去读"
          ><ManagementIcon name="book" :size="14"
        /></RouterLink>
        <RouterLink
          v-if="locate"
          class="rating-tool"
          :to="location"
          :aria-label="'打开标记媒体所在章节：' + item.title"
          title="打开所在章节"
          ><ManagementIcon name="external" :size="14"
        /></RouterLink>
        <button
          v-if="clearable"
          class="rating-tool"
          type="button"
          :disabled="busy"
          :aria-label="`取消收藏《${item.title}》`"
          title="取消收藏"
          @click="emit('clear')"
        >
          <ManagementIcon name="heartOff" :size="14" />
        </button>
        <button
          v-if="recyclable"
          class="rating-tool rating-tool-danger"
          type="button"
          :disabled="busy"
          :aria-label="'移入回收站：' + item.title"
          title="移入回收站"
          @click="emit('recycle')"
        >
          <ManagementIcon name="trash" :size="14" />
        </button>
      </div>
    </footer>
  </article>
  <article
    v-else
    class="rating-row"
    :class="{ 'is-selected': selected, 'is-hidden': item.hidden, selected }"
    :aria-labelledby="titleId"
    :data-reaction-target="item.targetId"
    :data-reaction-type="item.targetType"
  >
    <label class="mw-file-check rating-pick rating-pick-inline"
      ><input
        type="checkbox"
        :checked="selected"
        :disabled="!selectable"
        :aria-label="'选择标记' + typeLabel + '：' + item.title"
        @change="onToggle"
    /></label>
    <div class="rating-thumb">
      <span v-if="item.hidden" class="rating-placeholder" role="img" aria-label="回收内容不可预览"
        ><ManagementIcon name="trash" :size="16"
      /></span>
      <button
        v-else-if="item.targetType === 'media'"
        class="rating-open"
        :data-reaction-preview="mark"
        :aria-label="'预览标记媒体' + item.title"
        :disabled="!item.contentUrl"
        @click="previewable ? emit('preview') : undefined"
      >
        <ManagementImage :src="item.previewUrl ?? null" :alt="item.title" />
        <ManagementIcon v-if="item.mediaType === 'video'" class="rating-video-mark" name="video" :size="13" />
      </button>
      <RouterLink v-else class="rating-open" :to="location" :aria-label="'打开标记' + typeLabel + item.title"
        ><ManagementImage :src="item.previewUrl ?? null" :alt="item.title"
      /></RouterLink>
    </div>
    <div class="rating-copy">
      <strong :id="titleId" :title="item.title">{{ item.title }}</strong>
      <small :title="meta">{{ meta }}</small>
    </div>
    <span v-if="status" class="rating-status" :class="`is-${status.tone}`" :title="status.long">{{
      status.short
    }}</span>
    <span v-else class="rating-date">{{ formatDate(item.updatedAt) }}</span>
    <div class="rating-tools">
      <RouterLink
        v-if="item.targetType === 'comic' && !status"
        class="rating-tool"
        :to="readTarget"
        :aria-label="`去读《${item.title}》`"
        title="去读"
        ><ManagementIcon name="book" :size="14"
      /></RouterLink>
      <RouterLink
        v-if="locate && !status"
        class="rating-tool"
        :to="location"
        :aria-label="'打开标记媒体所在章节：' + item.title"
        title="打开所在章节"
        ><ManagementIcon name="external" :size="14"
      /></RouterLink>
      <button
        v-if="clearable && !status"
        class="rating-tool"
        type="button"
        :disabled="busy"
        :aria-label="`取消收藏《${item.title}》`"
        title="取消收藏"
        @click="emit('clear')"
      >
        <ManagementIcon name="heartOff" :size="14" />
      </button>
      <button
        v-if="recyclable && !status"
        class="rating-tool rating-tool-danger"
        type="button"
        :disabled="busy"
        :aria-label="'移入回收站：' + item.title"
        title="移入回收站"
        @click="emit('recycle')"
      >
        <ManagementIcon name="trash" :size="14" />
      </button>
    </div>
  </article>
</template>

<style scoped>
.rating-card {
  position: relative;
  display: flex;
  flex-direction: column;
  min-width: 0;
}
/* 反馈交给容器：画面本身不做悬停位移或缩放。 */
.rating-visual {
  position: relative;
  overflow: hidden;
  transition: border-color var(--atlas-control-transition);
}
.rating-card:hover .rating-visual {
  border-color: var(--atlas-control-border-hover);
}
.rating-open {
  position: relative;
  display: block;
  width: 100%;
  height: 100%;
  padding: 0;
  border: 0;
  background: transparent;
  color: inherit;
  cursor: pointer;
}
.rating-open :deep(img) {
  width: 100%;
  height: 100%;
  object-fit: contain;
}
.rating-video-mark {
  position: absolute;
  top: 8px;
  right: 8px;
  color: #f5f5f5;
  filter: drop-shadow(0 1px 3px #000000cc);
  pointer-events: none;
}
.rating-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  width: 100%;
  height: 100%;
  min-height: 48px;
  color: var(--atlas-faint);
  font-size: 11px;
}
.rating-meta {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rating-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  min-height: 32px;
  margin-top: auto;
}
.rating-date {
  color: var(--atlas-faint);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.rating-status {
  font-size: 12px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.rating-status.is-warn {
  color: var(--atlas-warning);
}
.rating-status.is-muted {
  color: var(--atlas-faint);
}
.rating-tools {
  display: flex;
  align-items: center;
  gap: 2px;
  margin-left: auto;
}
.rating-tool {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  padding: 0;
  border: 0;
  border-radius: var(--atlas-radius-cover);
  background: transparent;
  color: var(--atlas-muted);
  cursor: pointer;
  transition:
    background-color var(--atlas-control-transition),
    color var(--atlas-control-transition);
}
.rating-tool:hover {
  background: var(--atlas-control-fill-hover);
  color: var(--atlas-text);
}
.rating-tool-danger:hover {
  background: var(--atlas-error-surface);
  color: var(--atlas-error);
}
/* 紧凑行：勾选常驻，适合成批扫读；与网格共用同一份属性与动作。 */
.rating-row {
  display: grid;
  grid-template-columns: 32px 52px minmax(0, 1fr) auto auto;
  align-items: center;
  gap: 12px;
  padding: 8px 6px;
  border-bottom: 1px solid var(--atlas-line);
}
.rating-row .rating-pick {
  position: static;
  width: 32px;
  height: 32px;
}
.rating-row.is-selected {
  border-radius: var(--atlas-radius-control);
  outline: 1px solid var(--atlas-accent);
  outline-offset: -1px;
  background: var(--atlas-selected);
}
.rating-thumb {
  width: 52px;
  height: 68px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-cover);
  background: var(--atlas-surface);
  overflow: hidden;
}
.rating-copy {
  display: grid;
  gap: 3px;
  min-width: 0;
}
.rating-copy strong {
  overflow: hidden;
  font-size: 13px;
  font-weight: 500;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rating-copy small {
  overflow: hidden;
  color: var(--atlas-muted);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rating-row .rating-tools {
  justify-content: flex-end;
  min-width: 0;
}
@media (hover: hover) and (pointer: fine) {
  .rating-row:hover {
    background: var(--atlas-selected);
  }
}
@media (pointer: coarse) {
  .rating-tool {
    width: 36px;
    height: 36px;
  }
}
@media (max-width: 600px) {
  .rating-row {
    grid-template-columns: 32px 44px minmax(0, 1fr) auto;
    gap: 10px;
  }
  .rating-thumb {
    width: 44px;
    height: 58px;
  }
  .rating-row .rating-date {
    display: none;
  }
}
</style>
