<script setup lang="ts">
import { computed, type UnwrapNestedRefs } from 'vue'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import type { useMetadataBatch } from '../model/use-metadata-batch'
import MetadataTagPicker from './MetadataTagPicker.vue'

type MetadataBatchModel = UnwrapNestedRefs<ReturnType<typeof useMetadataBatch>>

const props = defineProps<{
  model: MetadataBatchModel
  fieldIssues: { title?: string; category?: string }
  tagsOpen: boolean
  writable: boolean
}>()
const field = defineModel<MetadataBatchModel['field']>('field', { required: true })
const emit = defineEmits<{ 'toggle-tags': [event: Event] }>()
const categoryOptions = computed<AppSelectOption[]>(() => [
  { value: '', label: '请选择分类' },
  ...props.model.categories.map((term) => ({ value: term.id, label: term.name })),
])
</script>

<template>
  <fieldset data-step="fields" tabindex="-1" :disabled="model.busy || model.loading || model.locked || !writable">
    <legend>选择修改字段</legend>
    <p class="metadata-stage-note">只修改启用的字段，原题及其他资料保持不变。</p>
    <div class="metadata-field-list">
      <div class="metadata-field-row" :class="{ 'is-on': field.titleOn }">
        <div class="metadata-field-head">
          <label class="metadata-field-toggle"
            ><input v-model="field.titleOn" type="checkbox" aria-label="统一替换标题" /><span>标题</span></label
          >
          <small>统一替换所有作品标题</small>
        </div>
        <div class="metadata-field-control">
          <input
            v-if="field.titleOn"
            v-model="field.title"
            aria-label="统一标题"
            placeholder="输入新的标题"
            :aria-invalid="fieldIssues.title ? true : undefined"
            :aria-describedby="fieldIssues.title ? 'metadata-title-error' : undefined"
          />
          <small v-if="fieldIssues.title" id="metadata-title-error" class="metadata-field-hint is-error">{{
            fieldIssues.title
          }}</small>
        </div>
      </div>
      <div class="metadata-field-row" :class="{ 'is-on': field.authorOn }">
        <div class="metadata-field-head">
          <label class="metadata-field-toggle"
            ><input v-model="field.authorOn" type="checkbox" aria-label="统一替换作者" /><span>作者</span></label
          >
          <small>统一替换所有作品作者</small>
        </div>
        <div class="metadata-field-control">
          <input v-if="field.authorOn" v-model="field.author" aria-label="统一作者" placeholder="输入新的作者" />
          <small v-if="field.authorOn" class="metadata-field-hint">启用后留空表示清空作者。</small>
        </div>
      </div>
      <div class="metadata-field-row" :class="{ 'is-on': field.descriptionOn }">
        <div class="metadata-field-head">
          <label class="metadata-field-toggle"
            ><input v-model="field.descriptionOn" type="checkbox" aria-label="统一替换简介" /><span>简介</span></label
          >
          <small>统一替换所有作品简介</small>
        </div>
        <div class="metadata-field-control">
          <textarea
            v-if="field.descriptionOn"
            v-model="field.description"
            aria-label="统一简介"
            rows="3"
            placeholder="输入新的简介"
          />
          <small v-if="field.descriptionOn" class="metadata-field-hint">启用后留空表示清空简介。</small>
        </div>
      </div>
      <div class="metadata-field-row">
        <div class="metadata-field-head">
          <span class="metadata-field-toggle">分类</span>
          <small>不修改则保留原分类</small>
        </div>
        <div class="metadata-field-control">
          <div class="metadata-choice" role="radiogroup" aria-label="分类操作">
            <label :class="{ 'is-on': field.categoryMode === 'keep' }"
              ><input v-model="field.categoryMode" type="radio" name="metadata-category-mode" value="keep" /><span
                >不修改</span
              ></label
            >
            <label :class="{ 'is-on': field.categoryMode === 'set' }"
              ><input v-model="field.categoryMode" type="radio" name="metadata-category-mode" value="set" /><span
                >设置</span
              ></label
            >
            <label :class="{ 'is-on': field.categoryMode === 'clear' }"
              ><input v-model="field.categoryMode" type="radio" name="metadata-category-mode" value="clear" /><span
                >清空</span
              ></label
            >
          </div>
          <AppSelect
            v-if="field.categoryMode === 'set'"
            :model-value="field.category"
            :options="categoryOptions"
            label="设置为分类"
            :invalid="Boolean(fieldIssues.category)"
            :described-by="fieldIssues.category ? 'metadata-category-error' : undefined"
            @update:model-value="field.category = String($event ?? '')"
          />
          <small v-if="fieldIssues.category" id="metadata-category-error" class="metadata-field-hint is-error">{{
            fieldIssues.category
          }}</small>
          <small v-if="field.categoryMode === 'clear'" class="metadata-field-hint">本次会清空范围内作品的分类。</small>
        </div>
      </div>
      <details class="metadata-tag-fields" :open="tagsOpen" @toggle="emit('toggle-tags', $event)">
        <summary>
          标签<span v-if="field.addTags.length || field.removeTags.length">
            · 新增 {{ field.addTags.length }}、移除 {{ field.removeTags.length }}</span
          >
        </summary>
        <div class="metadata-filter metadata-tag-grid">
          <div class="mw-field">
            <span>新增标签</span
            ><MetadataTagPicker
              v-model="field.addTags"
              :tags="model.tags"
              label="新增标签"
              search-label="搜索新增标签"
              clear-label="清空新增标签选择"
            />
          </div>
          <div class="mw-field">
            <span>移除标签</span
            ><MetadataTagPicker
              v-model="field.removeTags"
              :tags="model.tags"
              label="移除标签"
              search-label="搜索移除标签"
              clear-label="清空移除标签选择"
            />
          </div>
        </div>
      </details>
    </div>
  </fieldset>
</template>
