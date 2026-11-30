<script setup lang="ts">
import { computed, type UnwrapNestedRefs } from 'vue'
import { comicCoverUrl } from '@/entities/comic'
import { ManagementImage, formatDate, taskStatusLabels, taskStageLabel } from '@/shared/ui/management'
import { AppPagination } from '@/shared/ui/pagination'
import type { useMetadataBatch } from '../model/use-metadata-batch'

type MetadataBatchModel = UnwrapNestedRefs<ReturnType<typeof useMetadataBatch>>

const props = defineProps<{ model: MetadataBatchModel; writable: boolean }>()

const counts = computed(() => {
  if (!props.model.preview) return []
  const value = props.model.preview
  return [
    { label: '本次作品', value: value.selectedCount },
    { label: value.taskId ? '原可执行' : '可执行', value: value.eligibleCount },
    { label: '已阻止', value: value.blockedCount },
    { label: '待执行', value: value.pendingCount },
    { label: '已修改', value: value.succeededCount },
    { label: '失败', value: value.failedCount },
    { label: '已取消', value: value.cancelledCount },
  ].filter((item, index) => index < 2 || (item.value > 0 && (index !== 3 || !!value.taskId)))
})
const patchNames: Record<string, string> = {
  title: '统一标题',
  author: '作者',
  description: '简介',
  categoryId: '分类',
  clearCategory: '清空分类',
  addTagIds: '新增标签',
  removeTagIds: '移除标签',
}
const itemLabels: Record<string, string> = {
  pending: '待执行',
  eligible: '可执行',
  blocked: '已阻止',
  succeeded: '已修改',
  failed: '修改失败',
  cancelled: '已取消',
}
const errors: Record<string, string> = {
  METADATA_VERSION_CHANGED: '资料版本已变化，未覆盖',
  TARGET_NOT_FOUND: '目标不存在或已回收',
  METADATA_PATCH_REJECTED: '词条引用或资料规则已变化',
  BATCH_CANCELLED: '未执行项已取消',
}
function patchValue(key: string, value: unknown) {
  if (key === 'categoryId') return props.model.categories.find((term) => term.id === value)?.name ?? String(value)
  if (Array.isArray(value))
    return value.map((id) => props.model.tags.find((term) => term.id === id)?.name ?? id).join('、')
  if (key === 'clearCategory') return '是'
  return value === '' ? '清空此字段' : String(value)
}
</script>

<template>
  <section v-if="model.preview" class="metadata-review-stage" data-step="review" tabindex="-1">
    <div class="metadata-heading">
      <div>
        <h3>{{ model.preview.taskId ? '逐本修改结果' : '核对修改' }}</h3>
        <p class="metadata-stage-note">
          {{
            model.history
              ? '原筛选条件未在查询接口中返回；下面展示服务端已冻结的范围与补丁。'
              : '预览后新增的匹配漫画不属于这次冻结范围。'
          }}
        </p>
      </div>
      <button class="mw-button" :disabled="model.busy || model.loading" @click="model.refresh()">刷新资料批次</button>
    </div>
    <p v-if="model.stale" class="mw-error">范围或修改已变化，当前仅显示旧预览。重新预览后才能确认。</p>
    <p v-if="model.expired && !model.preview.taskId && !model.receipt" class="mw-error">预览已过期，请重新生成。</p>
    <dl class="metadata-stats">
      <div v-for="item in counts" :key="item.label">
        <dt>{{ item.label }}</dt>
        <dd>{{ item.value }}</dd>
      </div>
    </dl>
    <section class="metadata-patch" aria-label="修改内容">
      <h4>修改内容</h4>
      <dl class="mw-properties">
        <template v-for="(value, key) in model.preview.patch" :key="key"
          ><dt>{{ patchNames[key] }}</dt>
          <dd class="metadata-value">{{ patchValue(key, value) }}</dd></template
        >
      </dl>
    </section>
    <details class="metadata-batch-details">
      <summary>版本保护与预览详情</summary>
      <p class="mw-muted">预览编号</p>
      <code class="metadata-id">{{ model.preview.id }}</code>
      <p class="mw-muted">
        有效期至
        {{
          formatDate(model.preview.expiresAt)
        }}。预览冻结本次作品范围；执行时仍核对逐本版本和词条引用。未启用字段和原题保持不变，任务结束不代表每部作品都成功。
      </p>
    </details>
    <div v-if="model.task || model.receipt" class="metadata-task">
      <p v-if="model.task">
        任务 {{ taskStatusLabels[model.task.status] }} · 第 {{ model.task.attempt }} 次 ·
        {{ taskStageLabel(model.task.stage) }}
      </p>
      <p v-if="model.task?.failure" class="mw-error">
        {{ model.task.failure.message }} {{ model.task.failure.action }}
      </p>
      <div v-if="model.task?.canCancel || model.task?.canRetry" class="mw-inline-actions">
        <button
          v-if="model.task?.canCancel"
          class="mw-button"
          :disabled="model.busy || model.loading || !writable"
          @click="model.action('cancel')"
        >
          取消资料批量任务</button
        ><button
          v-if="model.task?.canRetry"
          class="mw-button"
          :disabled="model.busy || model.loading || !writable"
          @click="model.action('retry')"
        >
          保护重试资料任务
        </button>
      </div>
      <p v-if="model.receipt" class="mw-notice">
        未能确认上次是否受理。保留原预览和同一幂等键重试，即使原预览已过期也不开始另一批。
      </p>
    </div>
    <div class="metadata-results">
      <article v-for="item in model.rows" :key="item.position">
        <ManagementImage :src="item.status === 'blocked' ? null : comicCoverUrl(item.comicId)" :alt="item.title" />
        <div>
          <p class="metadata-result-title">
            <strong>{{ item.title }}</strong
            ><span class="metadata-status" :class="'is-' + item.status">{{
              itemLabels[item.status] ?? item.status
            }}</span>
          </p>
          <small
            >冻结 v{{ item.version
            }}<template v-if="item.updatedVersion !== null"> → v{{ item.updatedVersion }}</template></small
          >
          <p v-if="item.errorCode" class="mw-error">{{ errors[item.errorCode] ?? item.errorCode }}</p>
        </div>
        <button
          v-if="!model.locked"
          class="mw-button"
          :disabled="model.busy || model.loading"
          :aria-label="'排除' + item.title"
          @click="model.exclude(item.comicId)"
        >
          {{
            model.excluded.includes(item.comicId) ||
            (model.selectionMode === 'ids' && !model.chosen.includes(item.comicId))
              ? '已排除'
              : '排除此作品'
          }}
        </button>
      </article>
    </div>
    <p v-if="model.fresh && !model.rows.length" class="mw-muted metadata-results-empty">没有匹配的作品。</p>
    <footer v-if="model.total > 20" class="mw-pagination">
      <span>共 {{ model.total }} 部</span
      ><AppPagination
        :page="model.page"
        :pages="Math.ceil(model.total / 20)"
        :disabled="model.loading || model.busy"
        label="资料结果分页"
        @change="model.refresh"
      />
    </footer>
    <button
      v-if="model.preview.taskId"
      class="mw-button metadata-new"
      :disabled="model.busy || model.loading"
      @click="model.newDraft"
    >
      开始另一批（已有任务继续）
    </button>
  </section>
</template>
