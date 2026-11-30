<script setup lang="ts">
import { computed } from 'vue'
import { ManagementIcon, formatBytes } from '@/shared/ui/management'
const props = defineProps<{ open: boolean; title: string; count: number; bytes: number }>()
const meta = computed(() => {
  if (!props.count) return '只接受图片与视频'
  return props.bytes ? `${props.count} 个文件 · ${formatBytes(props.bytes)}` : `${props.count} 个文件`
})
</script>
<template>
  <Transition name="upload-plane">
    <div v-if="open" class="upload-drop-plane" aria-hidden="true">
      <div class="upload-drop-frame"></div>
      <div class="upload-drop-copy">
        <span class="upload-drop-icon"><ManagementIcon name="upload" :size="26" /></span>
        <strong>松开以追加到「{{ title }}」</strong>
        <span class="upload-drop-meta">{{ meta }}</span>
        <small>文件先进入上传清单，核对后才会开始上传</small>
      </div>
    </div>
  </Transition>
</template>
<style scoped>
.upload-drop-plane {
  position: fixed;
  inset: 0;
  z-index: 40;
  display: grid;
  place-items: center;
  padding: 32px;
  background: color-mix(in srgb, var(--atlas-bg) 82%, transparent);
  pointer-events: none;
}
.upload-drop-frame {
  position: absolute;
  inset: 20px;
  border: 1px dashed color-mix(in srgb, var(--atlas-accent) 52%, transparent);
  border-radius: 20px;
}
.upload-drop-copy {
  display: flex;
  flex-direction: column;
  align-items: center;
  max-width: 460px;
  text-align: center;
}
.upload-drop-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 58px;
  height: 58px;
  margin-bottom: 18px;
  color: var(--atlas-accent);
  background: var(--atlas-accent-soft);
  border: 1px solid color-mix(in srgb, var(--atlas-accent) 42%, transparent);
  border-radius: 50%;
}
.upload-drop-copy strong {
  font-size: 21px;
  font-weight: 600;
  line-height: 1.35;
  overflow-wrap: anywhere;
  text-wrap: balance;
}
.upload-drop-meta {
  margin-top: 10px;
  color: var(--atlas-muted);
  font-size: 14px;
  font-variant-numeric: tabular-nums;
}
.upload-drop-copy small {
  margin-top: 6px;
  color: var(--atlas-faint);
  font-size: 12px;
  line-height: 1.6;
}
.upload-plane-enter-active,
.upload-plane-leave-active {
  transition: opacity 140ms ease-out;
}
.upload-plane-enter-active .upload-drop-copy {
  transition: transform 160ms cubic-bezier(0.2, 0.72, 0.2, 1);
}
.upload-plane-enter-from,
.upload-plane-leave-to {
  opacity: 0;
}
.upload-plane-enter-from .upload-drop-copy {
  transform: translateY(6px);
}
@media (prefers-reduced-motion: reduce) {
  .upload-plane-enter-active,
  .upload-plane-leave-active,
  .upload-plane-enter-active .upload-drop-copy {
    transition: none;
  }
  .upload-plane-enter-from .upload-drop-copy {
    transform: none;
  }
}
</style>
