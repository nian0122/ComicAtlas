<script setup lang="ts">
import { computed } from 'vue'
import type { OnlineFilterState, OnlineSourceFilter } from '@/entities/online-source'
import { AppSelect, type AppSelectOption, type AppSelectValue } from '@/shared/ui/select'
import { filterKey, type FilterDraft } from '../model/filters'

const props = defineProps<{
  filter: OnlineSourceFilter
  positions: number[]
  draft: FilterDraft
  nested?: boolean
}>()
const emit = defineEmits<{ update: [positions: number[], value: OnlineFilterState | null] }>()

const key = () => filterKey(props.positions)
const selectOptions = computed<AppSelectOption[]>(() =>
  (props.filter.values ?? []).map((value, index) => ({ value: index, label: value })),
)
const sortOptions = computed<AppSelectOption[]>(() => [
  { value: -1, label: '默认顺序' },
  ...(props.filter.values ?? []).map((value, index) => ({ value: index, label: value })),
])

function current(): OnlineFilterState {
  return props.draft[key()] ?? props.filter.state ?? {}
}

function selectValue(): number {
  return current().select ?? 0
}

function textValue(): string {
  return current().text ?? ''
}

function checkBoxValue(): boolean {
  return current().checkBox ?? false
}

function triStateValue(): number {
  return current().triState ?? 0
}

function sortIndex(): number {
  return current().sort?.index ?? -1
}

function sortAscending(): boolean {
  return current().sort?.ascending ?? false
}

function update(value: OnlineFilterState) {
  emit('update', props.positions, value)
}

function onSelect(value: AppSelectValue) {
  const index = Number(value)
  update({ select: Number.isFinite(index) ? index : 0 })
}

function onText(event: Event) {
  update({ text: (event.target as HTMLInputElement).value })
}

function onCheckBox(event: Event) {
  update({ checkBox: (event.target as HTMLInputElement).checked })
}

function onTriState(value: number) {
  update({ triState: value })
}

function onSortIndex(value: AppSelectValue) {
  const index = Number(value)
  if (index < 0) {
    // 扩展的排序默认可能为空，选择“默认顺序”表示不改写排序状态。
    emit('update', props.positions, null)
    return
  }
  update({ sort: { index, ascending: sortAscending() } })
}

function onSortAscending(ascending: boolean) {
  update({ sort: { index: Math.max(sortIndex(), 0), ascending } })
}
</script>

<template>
  <h3 v-if="filter.type === 'header'" class="filter-heading" :class="{ nested }">{{ filter.name }}</h3>
  <hr v-else-if="filter.type === 'separator'" class="filter-separator" />
  <fieldset v-else-if="filter.type === 'group'" class="filter-group">
    <legend v-if="filter.name">{{ filter.name }}</legend>
    <div class="filter-group-items">
      <SourceFilterField
        v-for="(child, index) in filter.items ?? []"
        :key="index"
        :filter="child"
        :positions="[...positions, index]"
        :draft="draft"
        nested
        @update="(positions, value) => emit('update', positions, value)"
      />
    </div>
  </fieldset>
  <div v-else-if="filter.type === 'select'" class="filter-field" :class="{ nested }">
    <span>{{ filter.name }}</span>
    <AppSelect
      :model-value="selectValue()"
      :options="selectOptions"
      :label="filter.name ?? '筛选'"
      @update:model-value="onSelect"
    />
  </div>
  <label v-else-if="filter.type === 'text'" class="filter-field" :class="{ nested }">
    <span>{{ filter.name }}</span>
    <input type="text" :value="textValue()" :aria-label="filter.name" maxlength="200" @input="onText" />
  </label>
  <label v-else-if="filter.type === 'checkbox'" class="filter-check">
    <input type="checkbox" :checked="checkBoxValue()" @change="onCheckBox" />
    <span>{{ filter.name }}</span>
  </label>
  <div v-else-if="filter.type === 'tristate'" class="filter-field" :class="{ nested }">
    <span>{{ filter.name }}</span>
    <div class="filter-tristate" role="group" :aria-label="filter.name">
      <button
        v-for="option in [
          { value: 0, label: '忽略' },
          { value: 1, label: '包含' },
          { value: 2, label: '排除' },
        ]"
        :key="option.value"
        type="button"
        :class="{ 'is-on': triStateValue() === option.value }"
        :aria-pressed="triStateValue() === option.value"
        @click="onTriState(option.value)"
      >
        {{ option.label }}
      </button>
    </div>
  </div>
  <div v-else-if="filter.type === 'sort'" class="filter-field" :class="{ nested }">
    <span>{{ filter.name }}</span>
    <div class="filter-sort">
      <AppSelect
        :model-value="sortIndex()"
        :options="sortOptions"
        :label="filter.name ?? '排序'"
        @update:model-value="onSortIndex"
      />
      <div v-if="sortIndex() >= 0" class="filter-direction" role="group" aria-label="排序方向">
        <button
          type="button"
          :class="{ 'is-on': sortAscending() }"
          :aria-pressed="sortAscending()"
          @click="onSortAscending(true)"
        >
          升序
        </button>
        <button
          type="button"
          :class="{ 'is-on': !sortAscending() }"
          :aria-pressed="!sortAscending()"
          @click="onSortAscending(false)"
        >
          降序
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.filter-heading {
  margin: 12px 0 8px;
  color: var(--atlas-muted);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
}
.filter-heading.nested {
  grid-column: 1 / -1;
  margin: 4px 0;
}
.filter-separator {
  grid-column: 1 / -1;
  margin: 14px 0;
  border: 0;
  border-top: 1px solid var(--atlas-line);
}
.filter-group {
  grid-column: 1 / -1;
  min-width: 0;
  margin: 0 0 14px;
  padding: 0;
  border: 0;
}
.filter-group legend {
  margin-bottom: 8px;
  padding: 0;
  color: var(--atlas-muted);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
}
.filter-group-items {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(170px, 1fr));
  gap: 4px 14px;
}
.filter-field {
  display: grid;
  gap: 6px;
  margin-bottom: 12px;
  color: var(--atlas-muted);
  font-size: 12px;
}
.filter-field.nested {
  margin-bottom: 0;
  grid-column: 1 / -1;
}
.filter-field .app-select-trigger,
.filter-field input {
  width: 100%;
}
.filter-sort {
  display: flex;
  gap: 8px;
}
.filter-sort .app-select-trigger {
  flex: 1;
}
.filter-tristate,
.filter-direction {
  display: inline-flex;
  padding: 2px;
  border: 1px solid var(--atlas-control-border);
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-control-fill);
}
.filter-tristate button,
.filter-direction button {
  position: relative;
  min-height: var(--filter-touch-target, 28px);
  padding: 0 10px;
  border: 1px solid transparent;
  border-radius: max(0px, calc(var(--atlas-radius-control) - 2px));
  background: transparent;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
  transition:
    background-color var(--atlas-control-transition),
    color var(--atlas-control-transition);
}
.filter-tristate button:hover,
.filter-direction button:hover {
  color: var(--atlas-text);
  background: var(--atlas-control-fill-hover);
}
.filter-tristate button.is-on,
.filter-direction button.is-on {
  border-color: transparent;
  background: var(--atlas-raised);
  color: var(--atlas-text);
}
.filter-tristate button.is-on::after,
.filter-direction button.is-on::after {
  position: absolute;
  right: 8px;
  bottom: 0;
  left: 8px;
  height: 2px;
  background: var(--atlas-accent);
  content: '';
}
.filter-tristate button:focus-visible,
.filter-direction button:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.filter-check {
  display: flex;
  align-items: center;
  gap: 7px;
  min-height: var(--filter-touch-target, 28px);
  color: var(--atlas-muted);
  font-size: 12px;
  cursor: pointer;
}
.filter-check:hover {
  color: var(--atlas-text);
}
</style>
