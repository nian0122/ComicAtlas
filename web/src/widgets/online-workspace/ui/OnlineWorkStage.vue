<script setup lang="ts">
import type { OnlineMangaSummary, OnlineSource, SourceIdentity } from '@/entities/online-source'
import type { OnlineSurface } from '../model/surface'
import OnlineManagementWorkStage from './OnlineManagementWorkStage.vue'
import OnlineReaderWorkStage from './OnlineReaderWorkStage.vue'

const props = withDefaults(
  defineProps<{
    sourceId: string
    source: OnlineSource | null
    sourceName: string
    identity?: SourceIdentity
    work: OnlineMangaSummary
    surface?: OnlineSurface
  }>(),
  { surface: 'management', identity: undefined },
)
defineEmits<{ close: [] }>()
</script>

<template>
  <OnlineReaderWorkStage v-if="surface === 'reader'" v-bind="props" @close="$emit('close')" />
  <OnlineManagementWorkStage v-else v-bind="props" @close="$emit('close')" />
</template>
