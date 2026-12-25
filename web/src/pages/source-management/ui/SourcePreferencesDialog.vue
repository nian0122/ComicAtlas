<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import {
  onlineSourceApi,
  type OnlineSourcePreference,
  type OnlineSourcePreferenceValue,
} from '@/entities/online-source'
import { getApiErrorMessage, ApiError } from '@/shared/api/http'
import { AppButton } from '@/shared/ui/button'
import { AppDialog } from '@/shared/ui/dialog'
import { ManagementCallout } from '@/shared/ui/management'
import { AppSelect, type AppSelectOption, type AppSelectValue } from '@/shared/ui/select'
import { AppSwitch } from '@/shared/ui/switch'

const props = defineProps<{
  open: boolean
  sourceId: string
  sourceName: string
}>()
const emit = defineEmits<{ close: [] }>()

const items = ref<OnlineSourcePreference[]>([])
const values = reactive<Record<string, OnlineSourcePreferenceValue>>({})
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const notice = ref('')
const confirmingDiscard = ref(false)
const savedSnapshot = ref('')
const editable = computed(() => items.value.some((item) => item.type !== 'info' && Boolean(item.key)))
const dirty = computed(
  () => props.open && !loading.value && items.value.length > 0 && snapshot() !== savedSnapshot.value,
)

function snapshot() {
  const keys = Object.keys(values).sort()
  return JSON.stringify(keys.map((key) => [key, values[key]]))
}

function reset() {
  items.value = []
  for (const key of Object.keys(values)) delete values[key]
  error.value = ''
  notice.value = ''
  confirmingDiscard.value = false
  savedSnapshot.value = ''
}

/** 关闭前先确认未保存修改；保存中由 AppDialog 的 busy 挡住 Esc、遮罩与关闭按钮。 */
function requestClose() {
  if (saving.value) return
  if (dirty.value) {
    confirmingDiscard.value = true
    return
  }
  emit('close')
}

function discard() {
  confirmingDiscard.value = false
  emit('close')
}

function defaultValue(item: OnlineSourcePreference): OnlineSourcePreferenceValue {
  const value = item.value ?? item.default
  if (item.type === 'switch' || item.type === 'checkbox') return value === true
  if (item.type === 'multiSelect') return Array.isArray(value) ? value.map(String) : []
  return value === undefined || value === null ? '' : String(value)
}

async function load() {
  reset()
  if (!props.sourceId) return
  loading.value = true
  try {
    const data = await onlineSourceApi.preferences(props.sourceId)
    items.value = data.items
    for (const item of data.items) {
      if (item.type === 'info') continue
      values[item.key] = defaultValue(item)
    }
    savedSnapshot.value = snapshot()
  } catch (cause) {
    if (cause instanceof ApiError && cause.status === 501) {
      items.value = []
      return
    }
    error.value = getApiErrorMessage(cause, '来源设置读取失败')
  } finally {
    loading.value = false
  }
}

watch(
  () => props.open,
  (open) => {
    if (open) void load()
    else reset()
  },
  { immediate: true },
)

function setBoolean(key: string, event: Event) {
  values[key] = (event.target as HTMLInputElement).checked
}

function setSwitch(key: string, value: boolean) {
  values[key] = value
}

function setText(key: string, event: Event) {
  values[key] = (event.target as HTMLInputElement).value
}

function setSelect(key: string, value: AppSelectValue) {
  values[key] = String(value ?? '')
}
function preferenceOptions(item: OnlineSourcePreference): AppSelectOption[] {
  return (item.entries ?? []).map((entry, index) => ({
    value: (item.entryValues ?? item.entries ?? [])[index] ?? entry,
    label: entry,
  }))
}

function toggleMulti(key: string, entry: string, event: Event) {
  const current = Array.isArray(values[key]) ? [...(values[key] as string[])] : []
  const checked = (event.target as HTMLInputElement).checked
  const next = checked ? [...new Set([...current, entry])] : current.filter((item) => item !== entry)
  values[key] = next
}

function hasMulti(key: string, entry: string) {
  return Array.isArray(values[key]) && (values[key] as string[]).includes(entry)
}

function visible(item: OnlineSourcePreference) {
  if (item.visible === false) return false
  return item.type !== 'info' || Boolean(item.title || item.summary)
}

async function save() {
  if (saving.value) return
  const payload: Record<string, OnlineSourcePreferenceValue> = {}
  for (const item of items.value) {
    if (item.type === 'info' || !item.key) continue
    payload[item.key] = values[item.key] ?? defaultValue(item)
  }
  saving.value = true
  notice.value = ''
  error.value = ''
  try {
    const data = await onlineSourceApi.savePreferences(props.sourceId, payload)
    items.value = data.items
    for (const item of data.items) {
      if (item.type === 'info') continue
      values[item.key] = defaultValue(item)
    }
    savedSnapshot.value = snapshot()
    notice.value = '设置已保存'
  } catch (cause) {
    error.value = getApiErrorMessage(cause, '来源设置保存失败')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <AppDialog
    :open="open"
    :title="`来源设置${sourceName ? ` · ${sourceName}` : ''}`"
    size="compact"
    :busy="saving"
    @close="requestClose()"
  >
    <div class="preferences-body" data-testid="source-preferences-dialog">
      <div v-if="loading" class="mw-loading" role="status">正在读取来源设置…</div>
      <ManagementCallout v-else-if="error" tone="error" role="alert">
        <span>{{ error }}</span>
        <template #actions>
          <AppButton size="sm" type="button" data-testid="source-preferences-retry" @click="load()">重试</AppButton>
        </template>
      </ManagementCallout>
      <p v-else-if="!items.length" class="preferences-empty">该来源没有可配置项。</p>
      <template v-else>
        <ManagementCallout v-if="notice" class="preferences-notice" tone="success" role="status">
          {{ notice }}
        </ManagementCallout>
        <div
          v-for="item in items"
          v-show="visible(item)"
          :key="item.key || `${item.type}:${item.title}`"
          class="preference-row"
        >
          <template v-if="item.type === 'info'">
            <p class="preference-info-title">{{ item.title }}</p>
            <p v-if="item.summary" class="preference-info-summary">{{ item.summary }}</p>
          </template>
          <template v-else>
            <div class="preference-copy">
              <label
                v-if="item.type !== 'multiSelect' && item.type !== 'switch'"
                :for="`preference-${item.key}`"
                class="preference-title"
                >{{ item.title || item.key }}</label
              >
              <span v-else :id="`preference-title-${item.key}`" class="preference-title">{{
                item.title || item.key
              }}</span>
              <p v-if="item.summary" class="preference-summary">{{ item.summary }}</p>
            </div>
            <div class="preference-control">
              <AppSwitch
                v-if="item.type === 'switch'"
                :id="`preference-${item.key}`"
                :model-value="values[item.key] === true"
                :label="item.title || item.key"
                :aria-labelledby="`preference-title-${item.key}`"
                :disabled="!item.enabled"
                :data-testid="`source-preference-${item.key}`"
                @update:model-value="setSwitch(item.key, $event)"
              />
              <input
                v-else-if="item.type === 'checkbox'"
                :id="`preference-${item.key}`"
                type="checkbox"
                :checked="values[item.key] === true"
                :disabled="!item.enabled"
                :data-testid="`source-preference-${item.key}`"
                @change="setBoolean(item.key, $event)"
              />
              <AppSelect
                v-else-if="item.type === 'list'"
                :id="`preference-${item.key}`"
                :model-value="String(values[item.key] ?? '')"
                :options="preferenceOptions(item)"
                :label="item.title || item.key"
                :disabled="!item.enabled"
                :test-id="`source-preference-${item.key}`"
                @update:model-value="setSelect(item.key, $event)"
              />
              <input
                v-else-if="item.type === 'text'"
                :id="`preference-${item.key}`"
                type="text"
                :value="String(values[item.key] ?? '')"
                :disabled="!item.enabled"
                :data-testid="`source-preference-${item.key}`"
                @input="setText(item.key, $event)"
              />
              <fieldset
                v-else-if="item.type === 'multiSelect'"
                class="preference-multi"
                :aria-labelledby="`preference-title-${item.key}`"
              >
                <label v-for="(entry, index) in item.entries ?? []" :key="`${entry}:${index}`" class="preference-check">
                  <input
                    type="checkbox"
                    :checked="hasMulti(item.key, (item.entryValues ?? item.entries ?? [])[index] ?? entry)"
                    :disabled="!item.enabled"
                    :data-testid="`source-preference-${item.key}-${index}`"
                    @change="toggleMulti(item.key, (item.entryValues ?? item.entries ?? [])[index] ?? entry, $event)"
                  />
                  <span>{{ entry }}</span>
                </label>
              </fieldset>
              <span v-else class="mw-muted">不支持的设置类型：{{ item.type }}</span>
            </div>
          </template>
        </div>
      </template>
    </div>
    <footer class="mw-dialog-footer">
      <template v-if="!confirmingDiscard">
        <AppButton type="button" @click="requestClose()">关闭</AppButton>
        <AppButton
          variant="primary"
          type="button"
          :loading="saving"
          :disabled="loading || saving || !editable"
          data-testid="source-preferences-save"
          @click="save()"
        >
          {{ saving ? '保存中…' : '保存' }}
        </AppButton>
      </template>
      <div v-else class="preferences-discard" role="alert" data-testid="source-preferences-discard-prompt">
        <p>有未保存的设置修改，关闭后会丢失。</p>
        <div class="preferences-discard-actions">
          <AppButton variant="primary" @click="confirmingDiscard = false">继续编辑</AppButton>
          <AppButton variant="danger" data-testid="source-preferences-discard" @click="discard()"> 放弃修改 </AppButton>
        </div>
      </div>
    </footer>
  </AppDialog>
</template>

<style scoped>
.preferences-body {
  display: grid;
  gap: 14px;
  max-height: min(60vh, 520px);
  overflow: auto;
}
.preferences-empty {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.7;
}
.preferences-notice {
  margin: 0;
}
.preference-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  gap: 14px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--atlas-line);
}
.preference-row:last-child {
  padding-bottom: 0;
  border-bottom: 0;
}
.preference-info-title {
  margin: 0;
  color: var(--atlas-text);
  font-size: 12px;
  font-weight: 600;
}
.preference-info-summary {
  grid-column: 1 / -1;
  margin: 4px 0 0;
  color: var(--atlas-faint);
  font-size: 12px;
  line-height: 1.6;
}
.preference-copy {
  min-width: 0;
}
.preference-title {
  display: block;
  color: var(--atlas-text);
  font-size: 12px;
  font-weight: 600;
}
.preference-summary {
  margin: 4px 0 0;
  color: var(--atlas-faint);
  font-size: 12px;
  line-height: 1.6;
}
.preference-control {
  display: flex;
  justify-content: flex-end;
  min-width: 180px;
}
.preference-control input[type='text'],
.preference-control .app-select-trigger {
  width: 220px;
  height: 42px;
  min-height: 42px;
  border: 1px solid var(--atlas-control-border);
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-control-fill);
  color: var(--atlas-text);
  font: inherit;
  font-size: 13px;
}
.preference-control input[type='text'] {
  padding: 0 12px;
}
.preference-control .app-select-trigger {
  padding-left: 12px;
}
.preference-control input[type='checkbox'] {
  width: 18px;
  height: 18px;
  accent-color: var(--atlas-accent);
}
.preference-multi {
  display: grid;
  gap: 6px;
  margin: 0;
  padding: 0;
  border: 0;
}
.preference-check {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--atlas-muted);
  font-size: 12px;
}
.preferences-discard {
  width: 100%;
  padding: 12px;
  border: 1px solid color-mix(in srgb, var(--atlas-error) 40%, var(--atlas-line));
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-error-surface);
}
.preferences-discard p {
  margin: 0 0 10px;
  color: var(--atlas-text);
  font-size: 12px;
  line-height: 1.6;
}
.preferences-discard-actions {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}
@media (pointer: coarse) {
  .preference-control input[type='text'],
  .preference-control .app-select-trigger {
    min-height: 44px;
  }
}
@media (max-width: 640px) {
  .preference-row {
    grid-template-columns: 1fr;
    align-items: start;
  }
  .preference-control {
    justify-content: flex-start;
    min-width: 0;
  }
  .preference-control input[type='text'],
  .preference-control .app-select-trigger {
    width: 100%;
  }
}
</style>
