<script setup lang="ts">
import { computed } from 'vue'
import { ManagementActionMenu, ManagementIcon, ManagementImage } from '@/shared/ui/management'
import type { ChapterCardView } from './types'

const props = withDefaults(
  defineProps<{
    item: ChapterCardView
    selected?: boolean
    active?: boolean
    current?: boolean
    inspected?: boolean
    disabled?: boolean
    busy?: boolean
    selectionMode?: boolean
    previewLoading?: boolean
    previewFailed?: boolean
    previewPending?: boolean
    previewVersion?: number
    layout?: 'grid' | 'list'
    testId?: string
    fileId?: string
    inspectTestId?: string
    menuTestId?: string
  }>(),
  {
    selected: false,
    active: false,
    current: false,
    inspected: false,
    disabled: false,
    busy: false,
    selectionMode: false,
    previewLoading: false,
    previewFailed: false,
    previewPending: false,
    previewVersion: 0,
    layout: 'grid',
    testId: '',
    fileId: '',
    inspectTestId: '',
    menuTestId: '',
  },
)
const emit = defineEmits<{
  open: []
  focus: []
  select: [shift: boolean]
  inspect: []
  previewFailed: []
  previewReady: []
  previewRetry: []
}>()
const slotMenu = defineSlots<{ menu?: () => unknown }>()
const showingMenu = computed(() => Boolean(slotMenu.menu))
const kind = computed(() => props.item.kind ?? 'chapter')
const checkboxDisabled = computed(() => props.busy || props.disabled)
</script>

<template>
  <article
    class="chapter-card"
    :class="{
      'is-list': layout === 'list',
      selected,
      active,
      'is-selected': selected,
      'is-current': current,
      'is-inspected': inspected,
      'is-selecting': selectionMode,
      'is-disabled': disabled,
    }"
    :data-testid="testId || undefined"
    :data-file-id="fileId || undefined"
  >
    <label class="mw-file-check">
      <input
        type="checkbox"
        :aria-label="`选择${item.title || item.index}`"
        :checked="selected"
        :disabled="checkboxDisabled"
        :tabindex="selectionMode ? 0 : -1"
        @click.stop="emit('select', $event.shiftKey)"
      />
    </label>

    <button
      type="button"
      class="mw-tile-cover chapter-cover"
      :class="`mw-kind-${kind}`"
      :aria-label="`打开${item.title}`"
      :aria-current="current ? 'true' : undefined"
      @click="emit('open')"
      @focus="emit('focus')"
    >
      <span v-if="item.preview" class="chapter-preview">
        <span class="chapter-preview-index" aria-hidden="true">{{ item.index }}</span>
        <ManagementImage
          :key="previewVersion"
          :src="item.preview"
          :alt="`${item.title}预览`"
          @failed="emit('previewFailed')"
          @ready="emit('previewReady')"
        />
      </span>
      <span v-else class="chapter-empty-preview">
        <ManagementIcon v-if="kind === 'catalog'" name="folder" :size="24" />
        <span v-else class="chapter-empty-index">{{ item.index || '—' }}</span>
        <small>{{ previewLoading ? '正在读取预览…' : '暂无预览' }}</small>
      </span>
      <span v-if="item.preview && item.index" class="chapter-index">{{ item.index }}</span>
      <span v-if="previewLoading" class="chapter-preview-loading" aria-hidden="true">
        <ManagementIcon name="loading" :size="12" class="mw-spin" />
      </span>
      <span v-if="current" class="mw-file-current" aria-hidden="true">当前查看</span>
    </button>

    <div v-if="showingMenu" class="chapter-menu">
      <ManagementActionMenu
        icon-only
        compact
        teleport
        scope="management"
        trigger-icon="more"
        :aria-label="`${item.title}章节菜单`"
        :trigger-test-id="menuTestId || undefined"
      >
        <slot name="menu" />
      </ManagementActionMenu>
    </div>

    <div class="mw-file-caption chapter-caption">
      <div class="mw-file-copy chapter-copy">
        <button
          type="button"
          class="mw-file-title chapter-title"
          :title="item.title"
          tabindex="-1"
          @click="emit('open')"
        >
          {{ item.title }}
        </button>
        <span class="chapter-meta">
          <template v-for="(token, index) in item.meta" :key="`${token.text}:${index}`">
            <span v-if="index" class="chapter-meta-sep" aria-hidden="true">·</span>
            <span :class="token.tone ? `is-${token.tone}` : undefined" :data-testid="token.testId || undefined">{{
              token.text
            }}</span>
          </template>
        </span>
        <button
          v-if="previewFailed"
          type="button"
          class="mw-button mw-image-retry chapter-image-retry"
          :aria-label="`重新加载${item.title}预览`"
          :aria-disabled="previewPending"
          @click.stop="emit('previewRetry')"
        >
          <ManagementIcon
            :name="previewPending ? 'loading' : 'refresh'"
            :class="{ 'mw-spin': previewPending }"
            :size="14"
          />{{ previewPending ? '正在重新加载' : '重试预览' }}
        </button>
      </div>
      <button
        type="button"
        class="mw-file-details chapter-inspect"
        :aria-label="`查看${item.title}详情`"
        :data-testid="inspectTestId || undefined"
        @click.stop="emit('inspect')"
      >
        <ManagementIcon name="info" :size="17" />
      </button>
    </div>
  </article>
</template>

<style scoped>
.chapter-card {
  position: relative;
  min-width: 0;
}
.chapter-preview {
  position: absolute;
  inset: 0;
  overflow: hidden;
  background: var(--atlas-surface);
  isolation: isolate;
}
.chapter-preview-index {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  color: var(--atlas-faint);
  font-family: var(--atlas-mono);
  font-size: 28px;
  line-height: 1;
  letter-spacing: -0.02em;
  font-variant-numeric: tabular-nums;
}
.chapter-preview :deep(img) {
  position: relative;
  z-index: 1;
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.chapter-empty-preview {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 7px;
  color: var(--atlas-faint);
  font-size: 11px;
}
.chapter-empty-preview small {
  font-size: 11px;
}
.chapter-empty-index {
  color: var(--atlas-faint);
  font-family: var(--atlas-mono);
  font-size: 28px;
  line-height: 1;
  letter-spacing: -0.02em;
  font-variant-numeric: tabular-nums;
}
.chapter-index {
  position: absolute;
  left: 8px;
  bottom: 6px;
  z-index: 2;
  padding: 1px 6px;
  border-radius: 4px;
  background: #080808cc;
  color: var(--atlas-text);
  font-family: var(--atlas-mono);
  font-size: 11px;
  line-height: 1.5;
  letter-spacing: -0.02em;
  font-variant-numeric: tabular-nums;
  pointer-events: none;
}
.chapter-preview-loading {
  position: absolute;
  right: 8px;
  bottom: 8px;
  z-index: 2;
  display: inline-grid;
  place-items: center;
  color: var(--atlas-faint);
}
.chapter-menu {
  position: absolute;
  top: 6px;
  right: 6px;
  z-index: 4;
  opacity: 0;
  transition: opacity 140ms ease;
}
.chapter-menu :deep(summary) {
  width: 28px;
  height: 28px;
  border: 1px solid #ffffff26;
  border-radius: 4px;
  background: #080808cc;
  color: var(--atlas-text);
}
.chapter-menu :deep(summary):hover {
  border-color: var(--atlas-control-border-hover);
}
.chapter-card:is(:hover, :focus-within, .is-selected, .is-inspected, .is-selecting) .chapter-menu {
  opacity: 1;
}
.chapter-card:is(:hover, :focus-within) .chapter-cover {
  border-color: var(--atlas-control-border-hover);
}
.chapter-card.is-selected .chapter-cover {
  outline: 2px solid var(--atlas-text);
  outline-offset: 3px;
}
.chapter-card.is-inspected:not(.is-selected) .chapter-cover {
  outline: 1px solid var(--atlas-control-border-hover);
  outline-offset: 2px;
}
.chapter-card.is-selecting .mw-file-check {
  opacity: 1;
}
.chapter-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  margin-top: 2px;
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.5;
}
.chapter-meta-sep {
  color: var(--atlas-faint);
}
.chapter-meta .is-success {
  color: var(--atlas-success);
}
.chapter-meta .is-warning {
  color: var(--atlas-warning);
}
.chapter-meta .is-faint {
  color: var(--atlas-faint);
}
.chapter-caption {
  align-items: flex-start;
}
.chapter-copy {
  min-width: 0;
}
.chapter-image-retry {
  min-height: var(--atlas-control-compact);
  margin-top: 8px;
  max-width: 100%;
  font-size: 12px;
}
.chapter-title {
  display: block;
  width: 100%;
  min-height: 24px;
  padding: 0;
  border: 0;
  background: none;
  color: var(--atlas-text);
  font: inherit;
  font-size: 13px;
  line-height: 1.4;
  text-align: left;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.chapter-title:hover {
  color: #fff;
}
.chapter-inspect {
  margin-top: -4px;
}
/* 列表模式：与本地媒体账本同一行高，在线也能用同一张卡。 */
.chapter-card.is-list {
  display: flex;
  align-items: center;
  gap: 15px;
  padding: 8px 0 8px 30px;
  border-bottom: 1px solid var(--atlas-line);
}
.chapter-card.is-list .chapter-cover {
  order: 1;
  flex: none;
  width: 48px;
  height: 62px;
  aspect-ratio: auto;
}
.chapter-card.is-list .chapter-caption {
  order: 2;
  flex: 1;
  min-width: 0;
  margin-top: 0;
  align-items: center;
}
.chapter-card.is-list .chapter-menu {
  position: static;
  order: 3;
  margin-left: auto;
  opacity: 1;
}
.chapter-card.is-list .chapter-empty-preview {
  display: none;
}
.chapter-card.is-list .chapter-index {
  left: 4px;
  bottom: 4px;
  padding: 0 4px;
  font-size: 9px;
}
.chapter-card.is-list .chapter-meta {
  margin-top: 1px;
}
@media (prefers-reduced-motion: reduce) {
  .chapter-menu {
    transition: none;
  }
}
</style>
