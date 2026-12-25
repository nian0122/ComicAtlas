<script setup lang="ts">
import { computed, defineAsyncComponent, nextTick, ref, watch } from 'vue'
import ManagementIcon from './ManagementIcon.vue'
import ManagementImage from './ManagementImage.vue'
import type { ManagementPreviewItem } from './preview'

const ManagementVideoPreview = defineAsyncComponent(() => import('./ManagementVideoPreview.vue'))
const props = defineProps<{ items: ManagementPreviewItem[]; active: string; title: string }>()
const emit = defineEmits<{ close: []; change: [id: string] }>()
const dialog = ref<HTMLDialogElement>(),
  failed = ref(false),
  zoomed = ref(false)
const index = computed(() => props.items.findIndex((item) => item.id === props.active))
const filmstrip = computed(() => props.items.slice(Math.max(0, index.value - 10), index.value + 11))
const current = computed(() => props.items[index.value])
watch(
  () => props.active,
  async (value) => {
    failed.value = false
    zoomed.value = false
    await nextTick()
    if (value && current.value && !dialog.value?.open) dialog.value?.showModal()
    if (!value) dialog.value?.close()
  },
  { immediate: true },
)
function step(direction: number) {
  const item = props.items[index.value + direction]
  if (item) emit('change', item.id)
}
function keyboard(event: KeyboardEvent) {
  if (event.target instanceof Element && event.target.closest('video, .mw-video-preview')) return
  if (event.key === 'ArrowLeft' || event.key === 'ArrowRight') {
    event.preventDefault()
    step(event.key === 'ArrowLeft' ? -1 : 1)
  }
}
</script>
<template>
  <dialog
    ref="dialog"
    class="mw-scope mw-media-dialog"
    aria-label="媒体预览"
    @cancel.prevent="emit('close')"
    @keydown="keyboard"
  >
    <template v-if="current">
      <header>
        <div>
          <strong>{{ current.title }}</strong
          ><small>{{ title }} · {{ index + 1 }} / {{ items.length }}</small>
        </div>
        <div class="mw-preview-actions">
          <button
            v-if="current.mediaType !== 'video'"
            class="mw-button"
            type="button"
            :aria-pressed="zoomed"
            :aria-label="zoomed ? '适应窗口' : '原始大小'"
            @click="zoomed = !zoomed"
          >
            {{ zoomed ? '适应窗口' : '原始大小' }}
          </button>
          <button class="mw-button" aria-label="关闭媒体预览" @click="emit('close')">
            <ManagementIcon name="close" />
          </button>
        </div>
      </header>
      <div class="mw-media-stage">
        <button class="mw-icon-button" aria-label="上一项媒体" :disabled="index <= 0" @click="step(-1)">
          <ManagementIcon name="back" />
        </button>
        <div v-if="failed" class="mw-empty" role="status">
          <ManagementIcon name="warning" :size="32" />
          <p>当前媒体无法加载</p>
          <button class="mw-button" @click="failed = false">重试</button>
        </div>
        <ManagementVideoPreview
          v-else-if="current.mediaType === 'video'"
          :key="current.id"
          :src="current.src"
          :label="current.title"
          @failed="failed = true"
        />
        <img
          v-else
          :key="current.id"
          :class="{ 'is-actual': zoomed }"
          :src="current.src"
          :alt="current.title"
          @error="failed = true"
        />
        <button class="mw-icon-button" aria-label="下一项媒体" :disabled="index >= items.length - 1" @click="step(1)">
          <ManagementIcon name="right" />
        </button>
      </div>
      <nav class="mw-filmstrip" aria-label="预览缩略片带">
        <button
          v-for="item in filmstrip"
          :key="item.id"
          :aria-label="`预览${item.title}`"
          :aria-current="item.id === active ? 'true' : undefined"
          @click="emit('change', item.id)"
        >
          <ManagementImage :src="item.thumb || item.src" :alt="item.title" /><ManagementIcon
            v-if="item.mediaType === 'video'"
            name="video"
          />
        </button>
      </nav>
    </template>
  </dialog>
</template>

<style scoped>
.mw-media-dialog {
  padding: 20px;
  inset: 0;
  width: 100vw;
  height: 100dvh;
  max-width: 100vw;
  max-height: 100dvh;
  border: 0;
  margin: 0;
  background: var(--atlas-bg);
}
.mw-media-dialog[open] {
  display: flex;
  flex-direction: column;
}
.mw-media-dialog::backdrop {
  background: var(--atlas-shadow);
}
.mw-media-dialog > header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 14px;
}
.mw-media-dialog > header small {
  display: block;
  margin-top: 6px;
  color: var(--atlas-muted);
}
.mw-preview-actions {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 8px;
}
.mw-media-stage {
  flex: 1;
  min-height: 0;
  display: flex;
  gap: 12px;
  align-items: center;
  justify-content: center;
  padding: 20px 0;
  overflow: auto;
}
.mw-media-stage > img {
  min-width: 0;
  max-width: calc(100% - 90px);
  max-height: calc(100dvh - 210px);
  object-fit: contain;
}
.mw-media-stage > .mw-video-preview {
  --mw-video-preview-max-height: calc(100dvh - 210px);
  min-width: 0;
  max-width: calc(100% - 90px);
}
.mw-media-stage > img.is-actual {
  max-width: none;
  max-height: none;
}
.mw-filmstrip {
  display: flex;
  gap: var(--atlas-space-2);
  overflow-x: auto;
  padding: 5px;
  justify-content: flex-start;
}
.mw-filmstrip button {
  flex-shrink: 0;
  width: 48px;
  height: 64px;
  border: 1px solid var(--atlas-line);
  background: var(--atlas-surface);
  padding: 2px;
  border-radius: 5px;
  position: relative;
}
.mw-filmstrip button[aria-current='true'] {
  outline: 2px solid var(--atlas-accent);
}
.mw-filmstrip img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}
.mw-filmstrip svg {
  position: absolute;
  left: 14px;
  top: 22px;
}
</style>
