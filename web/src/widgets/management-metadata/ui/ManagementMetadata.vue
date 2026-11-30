<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Task } from '@/entities/task'
import { AppDialog } from '@/shared/ui/dialog'
import type { MetadataTarget } from '../model/types'
import AtomicEditor from './AtomicEditor.vue'
import MetadataBatch from './MetadataBatch.vue'
const props = defineProps<{ targets: MetadataTarget[]; previewId: string; writable: boolean }>()
const emit = defineEmits<{ close: []; saved: []; accepted: [task: Task]; task: [id: string] }>()
const mode = ref<'patch' | 'atomic'>('patch'),
  state = ref({ busy: false, dirty: false }),
  pending = ref<'close' | 'patch' | 'atomic' | ''>('')
const canEditIndividually = computed(() => props.targets.length > 0 && props.targets.length <= 100 && !props.previewId)
const reviewing = ref(false)
function leave(action: 'close' | 'patch' | 'atomic') {
  if (state.value.busy) return
  if (state.value.dirty) {
    pending.value = action
    return
  }
  apply(action)
}
function apply(action: 'close' | 'patch' | 'atomic') {
  pending.value = ''
  state.value = { busy: false, dirty: false }
  reviewing.value = false
  if (action === 'close') emit('close')
  else mode.value = action
}
</script>
<template>
  <AppDialog
    :open="true"
    title="批量编辑漫画资料"
    :busy="state.busy"
    :placement="mode === 'atomic' ? 'center' : 'right'"
    :size="mode === 'atomic' && (reviewing || targets.length === 1) ? 'form' : 'wide'"
    class="metadata-dialog"
    @close="leave('close')"
  >
    <div v-if="canEditIndividually && !reviewing" class="metadata-mode">
      <span class="metadata-mode-label">编辑方式</span>
      <div class="metadata-mode-options" role="group" aria-label="批量资料编辑方式">
        <button
          type="button"
          class="mw-button"
          :aria-pressed="mode === 'patch'"
          :disabled="state.busy"
          @click="mode !== 'patch' && leave('patch')"
        >
          统一修改</button
        ><button
          type="button"
          class="mw-button"
          :aria-pressed="mode === 'atomic'"
          :disabled="state.busy"
          @click="mode !== 'atomic' && leave('atomic')"
        >
          逐本编辑
        </button>
      </div>
      <p class="metadata-mode-note">
        {{
          mode === 'patch'
            ? '同一组字段应用到范围内全部作品，先预览再执行。'
            : '为每部作品分别填写资料，核对后整批保存。'
        }}
      </p>
    </div>
    <div v-if="pending" class="metadata-pending" role="alert">
      <p>仍有未保存的编辑或未确认的预览，继续会放弃本面板草稿。</p>
      <div class="mw-inline-actions">
        <button class="mw-button" @click="apply(pending as 'close' | 'patch' | 'atomic')">确认放弃并继续</button
        ><button class="mw-button" @click="pending = ''">继续编辑</button>
      </div>
    </div>
    <AtomicEditor
      v-if="mode === 'atomic'"
      :targets="props.targets"
      :writable="writable"
      @state="state = $event"
      @review="reviewing = $event"
      @saved="emit('saved')"
    />
    <MetadataBatch
      v-else
      :targets="props.targets"
      :preview-id="previewId"
      :writable="writable"
      @state="state = $event"
      @accepted="emit('accepted', $event)"
      @task="emit('task', $event)"
    />
  </AppDialog>
</template>
<style src="./management-metadata.css"></style>
