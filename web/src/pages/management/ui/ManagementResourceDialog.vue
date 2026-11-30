<script setup lang="ts">
import { computed } from 'vue'
import ManagementDialogShell from './ManagementDialogShell.vue'

interface PendingResource {
  kind: 'comics' | 'chapters' | 'media'
  id: string
  title: string
  operation: 'refresh' | 'transcode'
  images: number | null
  videos: number | null
}

const props = defineProps<{
  open: boolean
  title: string
  busy: boolean
  error: string
  target: PendingResource | null
  transcodeAcknowledged: boolean
}>()
const emit = defineEmits<{
  close: []
  submit: []
  'update:transcodeAcknowledged': [value: boolean]
}>()

const submitLabel = computed(() => (props.target?.operation === 'transcode' ? '开始视频转码' : '开始核对媒体'))
const disabled = computed(() => props.target?.operation === 'transcode' && !props.transcodeAcknowledged)
</script>

<template>
  <ManagementDialogShell
    :open="open"
    :title="title"
    :busy="busy"
    :error="error"
    :submit-label="submitLabel"
    :disabled="disabled"
    @close="emit('close')"
    @submit="emit('submit')"
  >
    <template v-if="target">
      <p>
        处理对象：{{ target.title }}
        <span class="mw-muted"
          >· {{ target.kind === 'media' ? '单个视频' : target.kind === 'chapters' ? '指定章节' : '整部漫画' }}</span
        >
      </p>
      <template v-if="target.operation === 'transcode'">
        <p class="mw-muted">
          转码为浏览器可播放的
          H.264/AAC；已兼容的视频会跳过。成功后会替换旧视频文件，媒体标识和阅读位置保持不变。该任务受理后不能手动取消。
        </p>
        <p v-if="target.videos !== null" class="mw-muted">
          登记视频 {{ target.videos }} 个<template v-if="target.images"> · 登记图片 {{ target.images }} 张</template>。
        </p>
        <label class="mw-select-page"
          ><input
            :checked="transcodeAcknowledged"
            type="checkbox"
            :disabled="busy"
            @change="emit('update:transcodeAcknowledged', ($event.target as HTMLInputElement).checked)"
          />我理解视频转码会更新旧文件，已受理的任务不可取消</label
        >
      </template>
      <template v-else>
        <p class="mw-muted">
          核对该漫画的已登记媒体，记录缺失或变更，并处理可归属的新媒体。此操作不是磁盘占用扫描，具体结果在任务中心查看。
        </p>
        <p v-if="target.images !== null" class="mw-muted">
          登记图片 {{ target.images }} 张 · 视频 {{ target.videos ?? 0 }} 个。
        </p>
      </template>
    </template>
  </ManagementDialogShell>
</template>
