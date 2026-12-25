<script setup lang="ts">
import { computed } from 'vue'
import { useOnlineMedium } from '@/features/online-medium'
import { AnimeWorkspace } from '@/widgets/anime-workspace'
import { OnlineWorkspace } from '@/widgets/online-workspace'

const { medium } = useOnlineMedium()
const animeMode = computed(() => medium.value === 'anime')
</script>

<template>
  <section class="ca-collection online-catalog" :class="{ 'online-catalog--anime': animeMode }" aria-label="在线">
    <h1 class="ca-sr-only">在线</h1>
    <OnlineWorkspace v-show="!animeMode" surface="reader" :active="!animeMode" />
    <AnimeWorkspace v-if="animeMode" surface="reader" />
  </section>
</template>

<style scoped>
.online-catalog {
  min-width: 0;
}
</style>
