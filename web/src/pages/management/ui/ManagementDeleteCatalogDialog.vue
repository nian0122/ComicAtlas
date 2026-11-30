<script setup lang="ts">
import { computed } from 'vue'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import ManagementDialogShell from './ManagementDialogShell.vue'

interface CatalogTarget {
  id: string
  title: string
  depth: number
}
interface NodeOption {
  id: string
  label: string
}

const props = defineProps<{
  open: boolean
  title: string
  busy: boolean
  error: string
  targets: CatalogTarget[]
  reparentTo: string
  options: NodeOption[]
}>()
const emit = defineEmits<{
  close: []
  submit: []
  'update:reparentTo': [value: string]
}>()

const submitLabel = computed(() =>
  props.targets.length > 1 ? `删除 ${props.targets.length} 个目录` : '删除目录并保留内容',
)
const reparentOptions = computed<AppSelectOption[]>(() => [
  { value: '', label: '漫画根目录' },
  ...props.options.map((entry) => ({ value: entry.id, label: entry.label })),
])
</script>

<template>
  <ManagementDialogShell
    :open="open"
    :title="title"
    :busy="busy"
    :error="error"
    :submit-label="submitLabel"
    @close="emit('close')"
    @submit="emit('submit')"
  >
    <p v-if="targets.length === 1">删除目录「{{ targets[0]!.title }}」</p>
    <p v-else>删除选中的 {{ targets.length }} 个目录：{{ targets.map((entry) => entry.title).join('、') }}</p>
    <p class="mw-muted">
      仅移除目录层级；其中的直接子目录和章节会追加到接收位置，内部层级、媒体文件与阅读记录保留。<template
        v-if="targets.length > 1"
        >多个目录会依次删除。</template
      >此操作不进入回收站。
    </p>
    <label class="mw-field"
      >子内容接收位置<AppSelect
        :model-value="reparentTo"
        :options="reparentOptions"
        label="子内容接收位置"
        :disabled="busy"
        @update:model-value="emit('update:reparentTo', String($event ?? ''))"
    /></label>
  </ManagementDialogShell>
</template>
