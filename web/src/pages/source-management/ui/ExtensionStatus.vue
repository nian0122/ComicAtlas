<script setup lang="ts">
import { computed } from 'vue'
import type { MihonHostStatus, MihonRepository } from '@/entities/online-source'
import { ManagementIcon } from '@/shared/ui/management'

const props = defineProps<{
  host: MihonHostStatus | null
  repositories: MihonRepository[]
  busy: string
  statusLoading: boolean
  statusError: string
}>()
defineEmits<{ retry: []; confirm: [id: string, fingerprint: string] }>()

const unconfirmed = computed(() =>
  props.repositories.filter((repository) => repository.fingerprint && !repository.confirmed),
)
</script>

<template>
  <div class="extension-status">
    <p v-if="statusError" class="ext-alert" role="alert">
      <ManagementIcon name="warning" :size="16" />
      <span>{{ statusError }}</span>
      <button class="mw-button" @click="$emit('retry')">重新读取状态</button>
    </p>
    <p v-else-if="host && host.state !== 'ready'" class="ext-alert" role="alert" data-testid="mihon-host">
      <ManagementIcon name="warning" :size="16" />
      <span>扩展宿主不可用{{ host.error ? `：${host.error}` : '' }}。安装、更新和卸载暂不可用。</span>
      <button class="mw-button" @click="$emit('retry')">重试</button>
    </p>
    <template v-else-if="unconfirmed.length">
      <div class="ext-alerts" data-testid="mihon-repository">
        <p
          v-for="repository in unconfirmed"
          :key="repository.id"
          class="ext-alert"
          role="alert"
          :data-testid="`mihon-repository-${repository.id}`"
        >
          <ManagementIcon name="warning" :size="16" />
          <span>
            扩展仓库{{ repository.name ? `「${repository.name}」` : '' }}签名指纹待确认：<code>{{
              repository.fingerprint
            }}</code
            >。确认前不会安装或更新该仓库中的扩展。
          </span>
          <button
            class="mw-button mw-button-primary"
            :disabled="Boolean(busy)"
            @click="$emit('confirm', repository.id, repository.fingerprint)"
          >
            {{ busy === repository.id ? '确认中…' : '确认指纹' }}
          </button>
        </p>
      </div>
    </template>
    <p v-else-if="statusLoading && !host" class="mw-muted ext-pending" role="status">正在读取扩展宿主状态…</p>
    <p v-else-if="host" class="ext-ok" data-testid="mihon-host">
      <span class="ext-dot" aria-hidden="true" />
      <span>宿主就绪 · {{ repositories.length }} 个仓库</span>
      <span v-if="host.protocol" class="mw-muted">协议 {{ host.protocol }}</span>
    </p>
  </div>
</template>

<style scoped>
.ext-alerts {
  display: grid;
  gap: 10px;
  margin: 0 0 14px;
}
.ext-alerts .ext-alert {
  margin-bottom: 0;
}
.ext-ok {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin: 0 0 14px;
  color: var(--atlas-muted);
  font-size: 12px;
}
.ext-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--atlas-success);
}
.ext-pending {
  margin: 0 0 14px;
  font-size: 12px;
}
.ext-alert {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin: 0 0 14px;
  padding: 10px 12px;
  border: 1px solid color-mix(in srgb, var(--atlas-warning) 40%, var(--atlas-line));
  border-radius: var(--atlas-radius-control);
  background: color-mix(in srgb, var(--atlas-warning) 8%, transparent);
  color: var(--atlas-text);
  font-size: 12px;
  line-height: 1.6;
}
.ext-alert > svg {
  flex: 0 0 auto;
  color: var(--atlas-warning);
}
.ext-alert > span {
  flex: 1;
  min-width: 200px;
}
.ext-alert code {
  padding: 1px 5px;
  border-radius: 4px;
  background: var(--atlas-control-fill);
  color: var(--atlas-warning);
  font-family: 'Cascadia Code', 'Consolas', monospace;
  font-size: 11px;
}
</style>
