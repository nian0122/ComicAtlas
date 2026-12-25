<script setup lang="ts">
import { computed } from 'vue'
import type { MihonHostStatus, MihonRepository } from '@/entities/online-source'
import { AppButton } from '@/shared/ui/button'
import { ManagementCallout, ManagementRegistryStatus } from '@/shared/ui/management'

const props = defineProps<{
  host: MihonHostStatus | null
  repositories: MihonRepository[]
  installed: number
  busy: string
  statusLoading: boolean
  statusError: string
}>()
defineEmits<{ retry: []; confirm: [id: string, fingerprint: string] }>()

const unconfirmed = computed(() =>
  props.repositories.filter((repository) => repository.fingerprint && !repository.confirmed),
)
const readySummary = computed(() => `${props.repositories.length} 个仓库 · ${props.installed} 个已安装扩展`)
</script>

<template>
  <div class="extension-status">
    <ManagementCallout v-if="statusError" tone="error" role="alert">
      <span>{{ statusError }}</span>
      <template #actions>
        <AppButton size="sm" :loading="statusLoading" @click="$emit('retry')">重新读取状态</AppButton>
      </template>
    </ManagementCallout>
    <ManagementCallout v-else-if="host && host.state !== 'ready'" tone="warning" role="alert" data-testid="mihon-host">
      <span>扩展宿主不可用{{ host.error ? `：${host.error}` : '' }}。安装、更新和卸载暂不可用。</span>
      <template #actions>
        <AppButton size="sm" :loading="statusLoading" @click="$emit('retry')">重试</AppButton>
      </template>
    </ManagementCallout>
    <template v-else-if="unconfirmed.length">
      <ManagementCallout
        v-for="repository in unconfirmed"
        :key="repository.id"
        tone="warning"
        role="alert"
        :data-testid="`mihon-repository-${repository.id}`"
      >
        <span data-testid="mihon-repository">
          扩展仓库{{ repository.name ? `「${repository.name}」` : '' }}签名指纹待确认：<code>{{
            repository.fingerprint
          }}</code
          >。确认前不会安装或更新该仓库中的扩展。
        </span>
        <template #actions>
          <AppButton
            size="sm"
            variant="primary"
            :loading="busy === repository.id"
            :disabled="Boolean(busy)"
            @click="$emit('confirm', repository.id, repository.fingerprint)"
          >
            {{ busy === repository.id ? '确认中…' : '确认指纹' }}
          </AppButton>
        </template>
      </ManagementCallout>
    </template>
    <ManagementRegistryStatus v-else-if="statusLoading && !host" label="正在读取扩展宿主状态…" loading role="status" />
    <ManagementRegistryStatus v-else-if="host" data-testid="mihon-host" label="扩展宿主就绪" :summary="readySummary" />
  </div>
</template>

<style scoped>
.extension-status {
  display: grid;
  gap: 10px;
  min-width: 0;
}
.extension-status code {
  padding: 1px 5px;
  border-radius: var(--atlas-radius-inner);
  background: var(--atlas-control-fill);
  color: var(--atlas-warning);
  font-family: var(--atlas-mono);
  font-size: 11px;
  overflow-wrap: anywhere;
}
</style>
