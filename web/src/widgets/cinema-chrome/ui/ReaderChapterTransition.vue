<script setup lang="ts">
import { computed } from 'vue'
import { ReadingIcon } from '@/shared/ui/reading'

const props = defineProps<{
  chapterOrder: number
  chapterTotal: number
  nextTitle: string
  previewUrl?: string
  hasNext: boolean
  completed: boolean
  inline?: boolean
  loading?: boolean
  failed?: boolean
  empty?: boolean
}>()
const kicker = computed(() => {
  if (props.loading || props.failed || props.empty) return '下一章'
  return props.chapterTotal > 0 ? `第 ${props.chapterOrder} / ${props.chapterTotal} 话 · 完` : '本章完'
})
const title = computed(() => {
  if (props.loading) return '正在载入下一章'
  if (props.failed) return '下一章载入失败'
  if (props.empty) return '下一章暂无可阅读内容'
  if (props.hasNext) return props.nextTitle ? `下一章 · ${props.nextTitle}` : '下一章'
  return props.completed ? '全书读完' : '已到全书末尾'
})
const emit = defineEmits<{ next: []; back: []; retry: [] }>()
</script>
<template>
  <section class="reader-transition" :class="{ 'is-inline': inline }" aria-label="章末续读">
    <div class="reader-transition-bar">
      <div
        v-if="hasNext && !loading && !failed && !empty"
        class="reader-transition-thumb"
        :class="{ 'is-placeholder': !previewUrl }"
      >
        <img v-if="previewUrl" :src="previewUrl" alt="" />
      </div>
      <div class="reader-transition-copy">
        <span class="reader-transition-kicker">{{ kicker }}</span>
        <span class="reader-transition-title"
          >{{ title
          }}<em v-if="!loading && !failed && !empty && !hasNext && completed" class="reader-transition-tag"
            >已读完</em
          ></span
        >
      </div>
      <button v-if="failed || empty" type="button" class="reader-transition-back" @click="emit('retry')">重试</button>
      <button v-else-if="hasNext" type="button" class="reader-transition-action" @click="emit('next')">
        下一章<ReadingIcon name="following" :size="16" />
      </button>
      <button v-else-if="!loading" type="button" class="reader-transition-back" @click="emit('back')">返回</button>
    </div>
  </section>
</template>
<style scoped>
.reader-transition {
  position: fixed;
  right: 0;
  bottom: calc(16px + env(safe-area-inset-bottom));
  left: 0;
  z-index: 30;
  display: flex;
  justify-content: center;
  padding: 0 max(12px, env(safe-area-inset-right)) 0 max(12px, env(safe-area-inset-left));
  color: #f2f0ec;
  pointer-events: none;
  user-select: none;
  -webkit-user-select: none;
}
.reader-transition.is-inline {
  position: static;
  max-width: 880px;
  margin: 24px auto 0;
  padding: 0;
}
.reader-transition-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  width: min(560px, 100%);
  min-height: 64px;
  padding: 8px 12px;
  background: #0e0e0de6;
  border: 1px solid #ffffff1f;
  backdrop-filter: blur(14px);
  -webkit-backdrop-filter: blur(14px);
  pointer-events: auto;
  animation: reader-hint-in 160ms ease-out;
}
.reader-transition.is-inline .reader-transition-bar {
  width: 100%;
  background: #0e0e0d;
}
.reader-transition-thumb {
  width: 40px;
  height: 56px;
  flex: none;
  overflow: hidden;
  background: #f4f1e9;
  border: 1px solid #ffffff1f;
}
.reader-transition-thumb.is-placeholder {
  background: #141412;
}
.reader-transition-thumb img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.reader-transition-copy {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 5px;
  min-width: 0;
}
.reader-transition-kicker {
  color: #8e8b86;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.14em;
  white-space: nowrap;
}
.reader-transition-title {
  overflow: hidden;
  font-size: 13.5px;
  letter-spacing: 0.06em;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.reader-transition-tag {
  margin-left: 8px;
  padding: 1px 5px;
  color: #f2f0ec;
  border: 1px solid #ffffff33;
  font-size: 10.5px;
  font-style: normal;
  letter-spacing: 0.1em;
}
.reader-transition-action {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 44px;
  flex: none;
  padding: 0 14px;
  color: #141311;
  background: #f2f0ec;
  border: 0;
  font: inherit;
  font-size: 11px;
  letter-spacing: 0.1em;
  cursor: pointer;
}
.reader-transition-action:hover {
  background: #fff;
}
.reader-transition-back {
  height: 44px;
  padding: 0 8px;
  flex: none;
  color: #8e8b86;
  background: none;
  border: 0;
  font: inherit;
  font-size: 12px;
  letter-spacing: 0.08em;
  cursor: pointer;
}
.reader-transition-back:hover {
  color: #f2f0ec;
}
.reader-transition-action:focus-visible,
.reader-transition-back:focus-visible {
  outline: 2px solid #f2f0ec;
  outline-offset: 3px;
}
@keyframes reader-hint-in {
  from {
    opacity: 0.6;
    transform: translateY(8px);
  }
}
@media (max-width: 899px) {
  .reader-transition {
    bottom: calc(12px + env(safe-area-inset-bottom));
    padding: 0 max(12px, env(safe-area-inset-right)) 0 max(12px, env(safe-area-inset-left));
  }
  .reader-transition.is-inline {
    padding: 0 max(12px, env(safe-area-inset-right)) 0 max(12px, env(safe-area-inset-left));
  }
  .reader-transition-bar {
    width: 100%;
    min-height: 60px;
    gap: 10px;
    padding: 6px 8px 6px 10px;
  }
  .reader-transition.is-inline .reader-transition-bar {
    width: 100%;
  }
  .reader-transition-thumb {
    width: 36px;
    height: 50px;
  }
  .reader-transition-action {
    height: 44px;
    padding: 0 12px;
    font-size: 10.5px;
  }
}
@media (hover: none) {
  .reader-transition-action:active {
    background: #fff;
  }
  .reader-transition-back:active {
    color: #f2f0ec;
  }
}
@media (prefers-reduced-motion: reduce) {
  .reader-transition-bar {
    animation: none;
  }
}
</style>
