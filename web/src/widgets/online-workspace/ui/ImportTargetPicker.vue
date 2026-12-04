<script setup lang="ts">
import type { ComicListVO } from '@/entities/comic'
import { AppSearch } from '@/shared/ui/search'

defineProps<{
  mode: 'new' | 'existing'
  keyword: string
  results: ComicListVO[]
  selected: ComicListVO | null
  searching: boolean
  error: string
}>()

const emit = defineEmits<{
  'update:mode': [value: 'new' | 'existing']
  'update:keyword': [value: string]
  search: []
  select: [comic: ComicListVO]
  confirm: []
  cancel: []
}>()
</script>

<template>
  <section class="target-picker" aria-label="选择导入目标" data-testid="import-target-picker">
    <h3 data-testid="import-target-title">保存到哪里</h3>
    <div class="target-modes" role="radiogroup" aria-label="导入目标类型">
      <label class="target-mode">
        <input
          type="radio"
          name="import-target-mode"
          value="new"
          :checked="mode === 'new'"
          data-testid="import-target-new"
          @change="emit('update:mode', 'new')"
        />
        <span>新建作品</span>
      </label>
      <label class="target-mode">
        <input
          type="radio"
          name="import-target-mode"
          value="existing"
          :checked="mode === 'existing'"
          data-testid="import-target-existing"
          @change="emit('update:mode', 'existing')"
        />
        <span>导入到已有作品</span>
      </label>
    </div>

    <template v-if="mode === 'existing'">
      <div class="target-search">
        <AppSearch
          :model-value="keyword"
          label="搜索本地作品"
          placeholder="输入本地作品名"
          test-id="import-target-keyword"
          @update:model-value="emit('update:keyword', $event)"
          @submit="emit('search')"
        />
        <button class="mw-button" :disabled="searching || !keyword.trim()" @click="emit('search')">
          {{ searching ? '搜索中…' : '搜索' }}
        </button>
      </div>
      <p v-if="error" class="mw-error" role="alert" data-testid="import-target-error">{{ error }}</p>
      <ul v-if="results.length" class="target-results">
        <li v-for="comic in results" :key="comic.id">
          <button
            type="button"
            class="target-result"
            :class="{ 'is-selected': selected?.id === comic.id }"
            :aria-pressed="selected?.id === comic.id"
            :aria-label="`选择 ${comic.title}`"
            @click="emit('select', comic)"
          >
            <span class="target-result-title">{{ comic.title }}</span>
            <span class="mw-muted">{{ comic.author || '未知作者' }}</span>
          </button>
        </li>
      </ul>
      <p v-else-if="!error" class="mw-muted">输入作品名后搜索，确认后本次保存会追加到该作品的末尾。</p>
    </template>
    <p v-else class="mw-muted">按来源作品标题新建一本本地作品，之后再次保存会沿用这个保存目标。</p>

    <div class="target-actions">
      <button class="mw-button" @click="emit('cancel')">取消</button>
      <button class="mw-button mw-button-primary" data-testid="import-target-confirm" @click="emit('confirm')">
        确认导入
      </button>
    </div>
  </section>
</template>

<style scoped>
.target-picker {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 12px;
  border: 1px solid var(--atlas-line);
  border-radius: 8px;
  background: var(--atlas-surface);
}
.target-picker h3 {
  margin: 0;
  font-size: 13px;
  font-weight: 600;
}
.target-modes {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  font-size: 12px;
}
.target-mode {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
}
.target-search {
  display: flex;
  align-items: center;
  gap: 8px;
}
.target-search > :first-child {
  flex: 1;
  min-width: 0;
}
.target-results {
  margin: 0;
  padding: 0;
  list-style: none;
  max-height: 180px;
  overflow-y: auto;
  border: 1px solid var(--atlas-line);
  border-radius: 6px;
}
.target-result {
  display: flex;
  flex-direction: column;
  gap: 2px;
  width: 100%;
  padding: 8px 10px;
  border: 0;
  border-bottom: 1px solid var(--atlas-line);
  background: none;
  color: var(--atlas-text);
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.target-result:last-child {
  border-bottom: 0;
}
.target-result.is-selected {
  background: var(--atlas-accent-soft);
}
.target-result-title {
  font-size: 12px;
}
.target-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
