<script setup lang="ts">
import type { MihonHostStatus, MihonRepositoryStatus } from '@/entities/online-source'
import { ManagementIcon } from '@/shared/ui/management'

defineProps<{
  host: MihonHostStatus | null
  repository: MihonRepositoryStatus | null
  needsConfirm: boolean
  confirming: boolean
  statusLoading: boolean
  statusError: string
}>()
defineEmits<{ retry: []; confirm: [] }>()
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
    <p v-else-if="needsConfirm" class="ext-alert" role="alert" data-testid="mihon-repository">
      <ManagementIcon name="warning" :size="16" />
      <span>
        扩展仓库签名指纹待确认：<code>{{ repository?.fingerprint }}</code
        >。确认前不会安装或更新扩展。
      </span>
      <button class="mw-button mw-button-primary" :disabled="confirming" @click="$emit('confirm')">
        {{ confirming ? '确认中…' : '确认指纹' }}
      </button>
    </p>
    <p v-else-if="statusLoading && !host" class="mw-muted ext-pending" role="status">正在读取扩展宿主状态…</p>
    <p v-else-if="host" class="ext-ok" data-testid="mihon-host">
      <span class="ext-dot" aria-hidden="true" />
      <span>宿主就绪</span>
      <span v-if="host.protocol" class="mw-muted">协议 {{ host.protocol }}</span>
      <span v-if="repository?.fingerprint" class="mw-muted">仓库指纹已确认</span>
    </p>
  </div>
</template>

<style scoped>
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
