<script setup lang="ts">
import type { OnlineBrowseCategory, OnlineFilterChange, OnlineSourceFilter } from '@/entities/online-source'
import { AppDialog } from '@/shared/ui/dialog'
import type { OnlineSurface } from '../model/surface'
import SourceFilterPanel from './SourceFilterPanel.vue'

interface CategoryGroup {
  name: string
  items: OnlineBrowseCategory[]
}

const props = defineProps<{
  open: boolean
  groups: CategoryGroup[]
  selected: string
  filters: OnlineSourceFilter[]
  applied: OnlineFilterChange[]
  loading: boolean
  error: string
  surface?: OnlineSurface
}>()
const emit = defineEmits<{ close: []; apply: [categoryId: string, changes: OnlineFilterChange[]] }>()
const reader = () => props.surface === 'reader'
</script>

<template>
  <AppDialog
    :open="props.open"
    title="筛选"
    :scope="reader() ? 'reading' : 'management'"
    :size="reader() ? undefined : 'wide'"
    @close="emit('close')"
  >
    <SourceFilterPanel
      :active="props.open"
      :groups="props.groups"
      :selected="props.selected"
      :filters="props.filters"
      :applied="props.applied"
      :loading="props.loading"
      :error="props.error"
      :surface="props.surface"
      @close="emit('close')"
      @apply="(categoryId, changes) => emit('apply', categoryId, changes)"
    />
  </AppDialog>
</template>
