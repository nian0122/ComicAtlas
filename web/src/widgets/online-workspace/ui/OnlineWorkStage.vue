<script setup lang="ts">
import type { OnlineMangaSummary, OnlineSource, SourceIdentity } from '@/entities/online-source'
import type { OnlineSurface } from '../model/surface'
import type { WorkDetailModel } from '../model/use-work-detail'
import OnlineManagementWorkStage from './OnlineManagementWorkStage.vue'
import OnlineReaderWorkStage from './OnlineReaderWorkStage.vue'

withDefaults(
  defineProps<{
    sourceId: string
    source: OnlineSource | null
    sourceName: string
    identity?: SourceIdentity
    work: OnlineMangaSummary
    surface?: OnlineSurface
    model?: WorkDetailModel
  }>(),
  { surface: 'management', identity: undefined, model: undefined },
)
defineEmits<{ close: []; openChapter: [chapterKey: string] }>()
</script>

<template>
  <OnlineReaderWorkStage
    v-if="surface === 'reader'"
    :source-id="sourceId"
    :source="source"
    :source-name="sourceName"
    :identity="identity"
    :work="work"
    :surface="surface"
    @close="$emit('close')"
  />
  <OnlineManagementWorkStage
    v-else-if="model"
    :source-id="sourceId"
    :work="work"
    :model="model"
    @open-chapter="$emit('openChapter', $event)"
  />
</template>
