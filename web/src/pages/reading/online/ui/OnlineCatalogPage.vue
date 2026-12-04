<script setup lang="ts">
import { OnlineWorkspace } from '@/widgets/online-workspace'
</script>

<template>
  <section class="ca-collection online-catalog" aria-label="在线">
    <h1 class="ca-sr-only">在线</h1>
    <OnlineWorkspace surface="reader" />
  </section>
</template>

<style scoped>
.online-catalog {
  min-width: 0;
}
</style>
