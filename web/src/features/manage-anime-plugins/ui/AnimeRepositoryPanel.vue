<script setup lang="ts">
import { ref } from 'vue'
import { AppButton } from '@/shared/ui/button'
import { IdentityTile } from '@/shared/ui/identity-tile'
import { ManagementEmpty, ManagementIcon, ManagementLedgerLoading } from '@/shared/ui/management'
import type { AnimeRepositoryTarget, AnimeRepositoryView } from '../model/use-anime-plugins'

const props = defineProps<{
  repositories: AnimeRepositoryView[]
  busy: string
  loading: boolean
  loaded: boolean
  catalogLoaded: boolean
  catalogLoading: boolean
  catalogError: string
}>()
const emit = defineEmits<{ add: []; remove: [repository: AnimeRepositoryTarget] }>()

const confirming = ref('')

function stateLabel(repository: AnimeRepositoryView) {
  if (repository.error) return `目录读取失败：${repository.error}`
  if (props.catalogError) return '目录读取状态未知'
  if (props.catalogLoading && !props.catalogLoaded) return '正在读取目录…'
  return '目录读取正常'
}
</script>

<template>
  <div class="anime-repositories" data-testid="anime-repositories">
    <ManagementLedgerLoading
      v-if="loading && !loaded"
      label="正在读取动漫仓库…"
      :rows="2"
      data-testid="anime-repositories-loading"
    />

    <ManagementEmpty
      v-else-if="!repositories.length"
      title="还没有动漫插件仓库"
      description="添加一个 CloudStream 插件仓库后即可浏览和安装动漫插件。"
      icon="puzzle"
      data-testid="anime-repositories-empty"
    >
      <AppButton variant="primary" data-testid="anime-add-repository" @click="emit('add')">添加动漫仓库</AppButton>
    </ManagementEmpty>

    <template v-else>
      <div class="mw-ledger-toolbar anime-repo-toolbar">
        <span class="anime-repo-hint">管理 CloudStream 动漫插件仓库；移除仓库不会卸载已安装插件。</span>
        <span class="mw-ledger-total"
          ><b>{{ repositories.length }}</b> 个仓库</span
        >
        <AppButton variant="primary" data-testid="anime-add-repository" :disabled="Boolean(busy)" @click="emit('add')">
          <ManagementIcon name="plus" :size="15" />添加仓库
        </AppButton>
      </div>

      <ul class="mw-repo-ledger anime-repo-ledger" aria-label="动漫插件仓库列表">
        <li
          v-for="repository in repositories"
          :key="repository.id"
          class="mw-repo-row anime-repo-row"
          :data-testid="`anime-repository-row-${repository.id}`"
        >
          <IdentityTile :name="repository.name || repository.url" :url="repository.iconUrl" :size="36" />
          <div class="mw-repo-copy">
            <strong>{{ repository.name || repository.url }}</strong>
            <span class="mw-repo-url anime-repository-url">{{ repository.url }}</span>
            <span
              class="mw-repo-state anime-repo-state"
              :class="{ 'is-error': Boolean(repository.error) }"
              :role="repository.error ? 'alert' : undefined"
            >
              {{ stateLabel(repository) }}
            </span>
          </div>
          <div class="mw-repo-actions">
            <template v-if="confirming !== repository.id">
              <AppButton
                size="sm"
                variant="danger"
                :disabled="Boolean(busy)"
                :data-testid="`anime-repository-remove-${repository.id}`"
                @click="confirming = repository.id"
              >
                移除
              </AppButton>
            </template>
            <template v-else>
              <AppButton size="sm" :disabled="Boolean(busy)" @click="confirming = ''">取消</AppButton>
              <AppButton
                size="sm"
                variant="danger"
                :loading="busy === repository.id"
                :disabled="Boolean(busy)"
                :data-testid="`anime-repository-confirm-remove-${repository.id}`"
                @click="emit('remove', repository)"
              >
                {{ busy === repository.id ? '正在移除…' : '确认移除' }}
              </AppButton>
            </template>
          </div>
        </li>
      </ul>
    </template>
  </div>
</template>

<style scoped>
.anime-repositories {
  margin-top: 16px;
  min-width: 0;
}
.anime-repo-hint {
  flex: 1;
  min-width: 200px;
  color: var(--atlas-muted);
  font-size: 11.5px;
  line-height: 1.6;
}
.anime-repo-ledger {
  margin-top: 12px;
}
</style>
