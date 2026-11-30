<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { READER_DOUBLE_MIN_WIDTH, canUseDouble } from '@/features/reader-navigation'
import type {
  ReaderPreferences,
  ReaderDirection,
  ReaderFit,
  ReaderMode,
  ReaderQuality,
} from '@/features/reader-navigation'
import { AppDialog } from '@/shared/ui/dialog'
import { AppSegmented } from '@/shared/ui/segmented'
import { AppSwitch } from '@/shared/ui/switch'
import { AppButton } from '@/shared/ui/button'
import { toggleFullscreen } from '@/shared/lib/fullscreen'

const props = withDefaults(
  defineProps<{
    open: boolean
    preferences: ReaderPreferences
    pageNumber?: number
    canUpgradePage?: boolean
    qualityAvailable?: boolean
  }>(),
  { qualityAvailable: true },
)
const emit = defineEmits<{ close: []; update: [value: ReaderPreferences]; upgradePage: [] }>()
const draft = reactive({ ...props.preferences })
const doubleAllowed = ref(typeof window === 'undefined' || canUseDouble(window.innerWidth))
const fullscreenAvailable = ref(typeof document === 'undefined' || document.fullscreenEnabled)
const displayMode = computed<ReaderMode>(() =>
  draft.mode === 'double' && !doubleAllowed.value ? 'single' : draft.mode,
)
const fullscreenError = ref('')

watch(
  () => props.preferences,
  (value) => Object.assign(draft, value),
  { deep: true },
)

function set<K extends keyof ReaderPreferences>(key: K, value: ReaderPreferences[K]) {
  draft[key] = value
  emit('update', { ...draft })
}
/** 窄屏把双页回退成单页时，点已高亮的“单页”不应把存储的双页偏好改写掉。 */
function setMode(value: ReaderMode) {
  if (value === displayMode.value && draft.mode === 'double' && !doubleAllowed.value) return
  set('mode', value)
}
function measure() {
  doubleAllowed.value = canUseDouble(window.innerWidth)
}
async function fullscreen() {
  fullscreenError.value = ''
  if (!(await toggleFullscreen())) fullscreenError.value = '当前浏览器不支持全屏'
}
onMounted(() => {
  doubleAllowed.value = canUseDouble(window.innerWidth)
  fullscreenAvailable.value = document.fullscreenEnabled
  window.addEventListener('resize', measure)
})
onBeforeUnmount(() => window.removeEventListener('resize', measure))

const modes: { value: ReaderMode; label: string; disabled?: boolean }[] = [
  { value: 'strip', label: '连续滚动' },
  { value: 'single', label: '单页' },
  { value: 'double', label: '双页' },
]
const directions: { value: ReaderDirection; label: string }[] = [
  { value: 'ltr', label: '左 → 右' },
  { value: 'rtl', label: '右 → 左' },
]
const fits: { value: ReaderFit; label: string }[] = [
  { value: 'screen', label: '适应屏幕' },
  { value: 'width', label: '适应宽度' },
  { value: 'height', label: '适应高度' },
]
const qualities: { value: ReaderQuality; label: string }[] = [
  { value: 'lq', label: '省流' },
  { value: 'hq', label: '高清' },
]
</script>
<template>
  <AppDialog scope="reading" layout="sheet" :open="open" title="阅读设置" @close="emit('close')">
    <div class="reader-settings">
      <div class="reader-field">
        <span class="reader-field-label">阅读模式</span>
        <AppSegmented
          :model-value="displayMode"
          label="阅读模式"
          :options="modes.map((item) => ({ ...item, disabled: item.value === 'double' && !doubleAllowed }))"
          @update:model-value="setMode($event as ReaderMode)"
        />
        <p v-if="!doubleAllowed" class="reader-field-help">
          屏幕宽度不足 {{ READER_DOUBLE_MIN_WIDTH }}px，双页不可用。<template v-if="draft.mode === 'double'"
            >当前以单页显示，窗口变宽后恢复双页。</template
          >
        </p>
      </div>
      <div class="reader-field">
        <span class="reader-field-label">阅读方向</span>
        <AppSegmented
          :model-value="draft.direction"
          label="阅读方向"
          :options="directions.map((item) => ({ ...item, disabled: draft.mode === 'strip' }))"
          @update:model-value="set('direction', $event as ReaderDirection)"
        />
        <p v-if="draft.mode === 'strip'" class="reader-field-help">仅在单页或双页模式可调。</p>
      </div>
      <div class="reader-field">
        <span class="reader-field-label">适配模式</span>
        <AppSegmented
          :model-value="draft.fit"
          label="适配模式"
          :options="fits.map((item) => ({ ...item, disabled: draft.mode === 'strip' }))"
          @update:model-value="set('fit', $event as ReaderFit)"
        />
        <p v-if="draft.mode === 'strip'" class="reader-field-help">连续滚动固定按宽度铺排。</p>
        <p v-else-if="draft.fit === 'height'" class="reader-field-help">
          高度铺满；页面比屏幕宽时可左右拖动，翻页用两侧点按或方向键。
        </p>
        <p v-else-if="draft.fit === 'width'" class="reader-field-help">宽度铺满；页面高于屏幕时在页内上下滚动。</p>
      </div>
      <div class="reader-field">
        <div class="reader-field-row">
          <span class="reader-field-label">页面留白</span>
          <AppSwitch
            variant="reader"
            label="页面留白"
            :model-value="draft.gap"
            :disabled="draft.mode !== 'strip'"
            @update:model-value="set('gap', $event)"
          />
        </div>
        <p v-if="draft.mode !== 'strip'" class="reader-field-help">仅连续滚动可调。</p>
      </div>
      <div class="reader-field">
        <span class="reader-field-label">图片画质</span>
        <AppSegmented
          :model-value="draft.quality"
          label="图片画质"
          :options="qualities.map((item) => ({ ...item, disabled: !qualityAvailable }))"
          @update:model-value="set('quality', $event as ReaderQuality)"
        />
        <p class="reader-field-help">
          {{
            !qualityAvailable
              ? '在线源直接使用源站原图，省流图需要先把作品下载到书库。'
              : draft.quality === 'lq'
                ? '先加载轻量图；长按页面可看高清。没有轻量图时使用高清原件。'
                : '直接加载高清原件，流量明显增加；没有高清原件时回落到轻量图。'
          }}
        </p>
      </div>
      <div class="reader-field">
        <div class="reader-field-row">
          <span class="reader-field-label">当前页高清</span>
          <AppButton
            variant="ghost"
            size="sm"
            class="reader-page-upgrade"
            :disabled="!canUpgradePage || draft.quality !== 'lq' || !qualityAvailable"
            @click="emit('upgradePage')"
            >第 {{ pageNumber ?? '—' }} 页</AppButton
          >
        </div>
        <p class="reader-field-help">仅升级当前页；长按页面也可升级。高清优先模式下不需要。</p>
      </div>
      <div v-if="fullscreenAvailable" class="reader-field">
        <AppButton variant="ghost" class="reader-fullscreen" @click="fullscreen">进入全屏</AppButton>
        <p class="reader-field-help">{{ fullscreenError || '快捷键 F；退出用浏览器原生方式。' }}</p>
      </div>
      <p class="reader-settings-foot">偏好保存在本机，切换章节后仍生效。</p>
    </div>
  </AppDialog>
</template>
<style scoped>
.reader-settings {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
}
.reader-field {
  padding: 16px 20px 18px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
}
.reader-field-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
}
/* 视觉尺寸保持契约里的 38 / 30×16，命中区补到 44。 */
.reader-settings :deep(.app-segmented button) {
  height: 44px;
}
.reader-field-row :deep(.app-switch) {
  min-width: 44px;
  min-height: 44px;
  padding: 0 7px;
}
.reader-field-label {
  display: block;
  margin-bottom: 10px;
  color: #8e8b86;
  font-size: 12.5px;
  letter-spacing: 0.08em;
}
.reader-field-row .reader-field-label {
  margin-bottom: 0;
}
.reader-field-help {
  margin: 8px 0 0;
  color: #8e8b86;
  font-size: 11.5px;
  line-height: 1.7;
  letter-spacing: 0.03em;
}
.reader-page-upgrade {
  min-height: 44px;
  padding: 0 14px;
  border-radius: 0;
  border-color: var(--reader-line);
  color: var(--reader-bone);
  font-size: 12px;
}
.reader-fullscreen {
  width: 100%;
  height: 46px;
  border-radius: 0;
  border-color: var(--reader-line);
  color: var(--reader-bone);
  background: transparent;
  font-size: 12px;
  letter-spacing: 0.1em;
}
.reader-settings .reader-fullscreen:hover:not(:disabled) {
  color: var(--reader-bone);
  background: #ffffff0f;
  border-color: #ffffff1f;
}
.reader-settings-foot {
  margin: 14px 20px 20px;
  color: #8e8b86;
  font-size: 11px;
  letter-spacing: 0.04em;
}
</style>
