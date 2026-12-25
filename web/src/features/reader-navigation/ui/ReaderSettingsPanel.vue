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
import { ReadingIcon } from '@/shared/ui/reading'
import { toggleFullscreen } from '@/shared/lib/fullscreen'

const props = withDefaults(
  defineProps<{
    open: boolean
    preferences: ReaderPreferences
    pageNumber?: number
    canUpgradePage?: boolean
    qualityAvailable?: boolean
    marksAvailable?: boolean
  }>(),
  { qualityAvailable: true, marksAvailable: true },
)
const emit = defineEmits<{ close: []; update: [value: ReaderPreferences]; upgradePage: [] }>()
const draft = reactive({ ...props.preferences })
const doubleAllowed = ref(typeof window === 'undefined' || canUseDouble(window.innerWidth))
const fullscreenAvailable = ref(typeof document === 'undefined' || document.fullscreenEnabled)
const displayMode = computed<ReaderMode>(() =>
  draft.mode === 'double' && !doubleAllowed.value ? 'single' : draft.mode,
)
const fullscreenError = ref('')
const openSection = ref<'mode' | 'direction' | 'fit' | 'quality' | null>(null)

watch(
  () => props.preferences,
  (value) => Object.assign(draft, value),
  { deep: true },
)
watch(
  () => props.open,
  (open) => {
    if (open) openSection.value = null
  },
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
function toggleSection(section: 'mode' | 'direction' | 'fit' | 'quality') {
  openSection.value = openSection.value === section ? null : section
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
const modeLabel = computed(() => modes.find((item) => item.value === displayMode.value)?.label ?? '')
const directionLabel = computed(() => directions.find((item) => item.value === draft.direction)?.label ?? '')
const fitLabel = computed(() => fits.find((item) => item.value === draft.fit)?.label ?? '')
const qualityLabel = computed(() => qualities.find((item) => item.value === draft.quality)?.label ?? '')
</script>
<template>
  <AppDialog scope="reading" layout="sheet" :open="open" title="阅读设置" @close="emit('close')">
    <div class="reader-settings">
      <section class="reader-setting-block">
        <button
          type="button"
          class="reader-setting-row"
          :aria-expanded="openSection === 'mode'"
          :aria-controls="openSection === 'mode' ? 'reader-setting-mode' : undefined"
          @click="toggleSection('mode')"
        >
          <span class="reader-setting-icon"><ReadingIcon name="book-open" :size="20" /></span>
          <span class="reader-setting-copy"
            ><strong>阅读模式</strong><small>{{ modeLabel }}</small></span
          >
          <ReadingIcon
            class="reader-setting-chevron"
            :class="{ 'is-open': openSection === 'mode' }"
            name="down"
            :size="16"
          />
        </button>
        <div v-if="openSection === 'mode'" id="reader-setting-mode" class="reader-setting-body">
          <AppSegmented
            :model-value="displayMode"
            label="阅读模式"
            :options="modes.map((item) => ({ ...item, disabled: item.value === 'double' && !doubleAllowed }))"
            @update:model-value="setMode($event as ReaderMode)"
          />
          <p v-if="!doubleAllowed" class="reader-setting-help">
            屏幕宽度不足 {{ READER_DOUBLE_MIN_WIDTH }}px，双页不可用。<template v-if="draft.mode === 'double'"
              >当前以单页显示，窗口变宽后恢复双页。</template
            >
          </p>
        </div>
      </section>
      <section class="reader-setting-block">
        <button
          type="button"
          class="reader-setting-row"
          :aria-expanded="openSection === 'direction'"
          :aria-controls="openSection === 'direction' ? 'reader-setting-direction' : undefined"
          @click="toggleSection('direction')"
        >
          <span class="reader-setting-icon"><ReadingIcon name="arrow-left-right" :size="20" /></span>
          <span class="reader-setting-copy"
            ><strong>阅读方向</strong><small>{{ directionLabel }}</small></span
          >
          <ReadingIcon
            class="reader-setting-chevron"
            :class="{ 'is-open': openSection === 'direction' }"
            name="down"
            :size="16"
          />
        </button>
        <div v-if="openSection === 'direction'" id="reader-setting-direction" class="reader-setting-body">
          <AppSegmented
            :model-value="draft.direction"
            label="阅读方向"
            :options="directions.map((item) => ({ ...item, disabled: draft.mode === 'strip' }))"
            @update:model-value="set('direction', $event as ReaderDirection)"
          />
          <p v-if="draft.mode === 'strip'" class="reader-setting-help">仅在单页或双页模式可调。</p>
        </div>
      </section>
      <section class="reader-setting-block">
        <button
          type="button"
          class="reader-setting-row"
          :aria-expanded="openSection === 'fit'"
          :aria-controls="openSection === 'fit' ? 'reader-setting-fit' : undefined"
          @click="toggleSection('fit')"
        >
          <span class="reader-setting-icon"><ReadingIcon name="scan" :size="20" /></span>
          <span class="reader-setting-copy"
            ><strong>适配模式</strong><small>{{ fitLabel }}</small></span
          >
          <ReadingIcon
            class="reader-setting-chevron"
            :class="{ 'is-open': openSection === 'fit' }"
            name="down"
            :size="16"
          />
        </button>
        <div v-if="openSection === 'fit'" id="reader-setting-fit" class="reader-setting-body">
          <AppSegmented
            :model-value="draft.fit"
            label="适配模式"
            :options="fits.map((item) => ({ ...item, disabled: draft.mode === 'strip' }))"
            @update:model-value="set('fit', $event as ReaderFit)"
          />
          <p v-if="draft.mode === 'strip'" class="reader-setting-help">连续滚动固定按宽度铺排。</p>
          <p v-else-if="draft.fit === 'height'" class="reader-setting-help">
            高度铺满；页面比屏幕宽时可左右拖动，翻页用两侧点按或方向键。
          </p>
          <p v-else-if="draft.fit === 'width'" class="reader-setting-help">宽度铺满；页面高于屏幕时在页内上下滚动。</p>
        </div>
      </section>
      <div class="reader-setting-row reader-setting-row--static">
        <span class="reader-setting-icon"><ReadingIcon name="rows" :size="20" /></span>
        <span class="reader-setting-copy"
          ><strong>页面留白</strong
          ><small>{{ draft.mode === 'strip' ? (draft.gap ? '已开启' : '已关闭') : '仅连续滚动可调' }}</small></span
        >
        <AppSwitch
          variant="reader"
          label="页面留白"
          :model-value="draft.gap"
          :disabled="draft.mode !== 'strip'"
          @update:model-value="set('gap', $event)"
        />
      </div>
      <section v-if="qualityAvailable" class="reader-setting-block">
        <button
          type="button"
          class="reader-setting-row"
          :aria-expanded="openSection === 'quality'"
          :aria-controls="openSection === 'quality' ? 'reader-setting-quality' : undefined"
          @click="toggleSection('quality')"
        >
          <span class="reader-setting-icon"><ReadingIcon name="image" :size="20" /></span>
          <span class="reader-setting-copy"
            ><strong>图片画质</strong><small>{{ qualityLabel }}</small></span
          >
          <ReadingIcon
            class="reader-setting-chevron"
            :class="{ 'is-open': openSection === 'quality' }"
            name="down"
            :size="16"
          />
        </button>
        <div v-if="openSection === 'quality'" id="reader-setting-quality" class="reader-setting-body">
          <AppSegmented
            :model-value="draft.quality"
            label="图片画质"
            :options="qualities"
            @update:model-value="set('quality', $event as ReaderQuality)"
          />
          <p class="reader-setting-help">
            {{
              draft.quality === 'lq'
                ? '先加载轻量图；长按页面可看高清。没有轻量图时使用高清原件。'
                : '直接加载高清原件，流量明显增加；没有高清原件时回落到轻量图。'
            }}
          </p>
        </div>
      </section>
      <div v-else class="reader-setting-row reader-setting-row--static">
        <span class="reader-setting-icon"><ReadingIcon name="image" :size="20" /></span>
        <span class="reader-setting-copy"
          ><strong>图片画质</strong><small>在线源直接使用源站原图；省流与高清在作品下载到书库后可用。</small></span
        >
      </div>
      <div v-if="qualityAvailable" class="reader-setting-row reader-setting-row--static">
        <span class="reader-setting-icon"><ReadingIcon name="zap" :size="20" /></span>
        <span class="reader-setting-copy"
          ><strong>当前页高清</strong><small>仅升级当前页；长按页面也可升级。</small></span
        >
        <AppButton
          variant="ghost"
          size="sm"
          class="reader-setting-action"
          :disabled="!canUpgradePage || draft.quality !== 'lq'"
          @click="emit('upgradePage')"
          >第 {{ pageNumber ?? '—' }} 页</AppButton
        >
      </div>
      <div v-if="fullscreenAvailable" class="reader-setting-row reader-setting-row--static">
        <span class="reader-setting-icon"><ReadingIcon name="maximize" :size="20" /></span>
        <span class="reader-setting-copy"
          ><strong>全屏</strong
          ><small
            ><span class="is-pointer">{{ fullscreenError || 'F 或点击进入全屏；Esc 退出全屏。' }}</span
            ><span class="is-touch">{{ fullscreenError || '点击进入全屏；退出用浏览器原生方式。' }}</span></small
          ></span
        >
        <AppButton variant="ghost" size="sm" class="reader-setting-action" @click="fullscreen">进入全屏</AppButton>
      </div>
      <details class="reader-help reader-setting-block">
        <summary class="reader-setting-row">
          <span class="reader-setting-icon"><ReadingIcon name="keyboard" :size="20" /></span>
          <span class="reader-setting-copy"><strong>手势与快捷键</strong><small>查看阅读操作</small></span>
          <ReadingIcon class="reader-setting-chevron" name="down" :size="16" />
        </summary>
        <dl>
          <div>
            <dt>唤出工具栏</dt>
            <dd>点画面中央<span class="is-keyboard-text">，或 Space</span></dd>
          </div>
          <div class="is-keyboard">
            <dt>上一页 / 下一页</dt>
            <dd>← / →（随阅读方向反转）</dd>
          </div>
          <div class="is-keyboard">
            <dt>上一章 / 下一章</dt>
            <dd>Shift + ← / →</dd>
          </div>
          <div>
            <dt>触屏翻页</dt>
            <dd>点左右两侧或滑动；首次点按只唤出工具栏</dd>
          </div>
          <div>
            <dt>跳到某页</dt>
            <dd>点底栏页码，或拖动页尺后松手</dd>
          </div>
          <div>
            <dt>视频暂停 / 继续</dt>
            <dd>分页中央点按，连续滚动点画面</dd>
          </div>
          <div class="is-keyboard">
            <dt>视频播放 / 暂停</dt>
            <dd>K（只作用于当前视频页）</dd>
          </div>
          <div>
            <dt>视频页工具栏</dt>
            <dd>暂停时点视频控制条右侧「⋯」，目录、设置与切章都在里面</dd>
          </div>
          <div>
            <dt>视频进度 / 静音</dt>
            <dd>暂停后使用视频页底部控制层；拖动松手提交，播放中自动收起</dd>
          </div>
          <div class="is-keyboard">
            <dt>全屏 / 目录</dt>
            <dd>F / C</dd>
          </div>
          <div v-if="marksAvailable" class="is-keyboard">
            <dt>喜好</dt>
            <dd>M（作品 / 本章 / 当前页）</dd>
          </div>
          <div v-if="qualityAvailable" class="is-keyboard">
            <dt>当前页高清</dt>
            <dd>H，或长按页面</dd>
          </div>
          <div>
            <dt>连续滚动</dt>
            <dd>上滑收起工具栏，下滑唤回</dd>
          </div>
          <div class="is-keyboard">
            <dt>退出面板</dt>
            <dd>Esc 逐层退出</dd>
          </div>
        </dl>
      </details>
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
  padding: 4px 0 8px;
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: none;
}
.reader-settings::-webkit-scrollbar {
  display: none;
}
.reader-setting-block {
  display: block;
}
.reader-setting-row {
  display: flex;
  align-items: center;
  gap: 14px;
  width: 100%;
  min-height: 72px;
  padding: 12px 20px;
  color: inherit;
  background: none;
  border: 0;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
button.reader-setting-row:hover,
summary.reader-setting-row:hover {
  background: rgba(255, 255, 255, 0.04);
}
.reader-setting-row--static {
  cursor: default;
}
.reader-setting-icon {
  display: grid;
  flex: none;
  place-items: center;
  width: 24px;
  height: 24px;
  color: #f2f0ec;
}
.reader-setting-copy {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}
.reader-setting-copy strong {
  color: #f2f0ec;
  font-size: 15px;
  font-weight: 500;
  line-height: 1.35;
  letter-spacing: 0.02em;
}
.reader-setting-copy small {
  color: var(--reader-muted);
  font-size: 12px;
  line-height: 1.5;
  letter-spacing: 0.02em;
}
.reader-setting-chevron {
  flex: none;
  color: var(--reader-muted);
  transition: transform 160ms ease;
}
.reader-setting-chevron.is-open,
.reader-help[open] .reader-setting-chevron {
  transform: rotate(180deg);
}
.reader-setting-body {
  padding: 0 20px 16px 58px;
}
.reader-setting-help {
  margin: 10px 0 0;
  color: var(--reader-muted);
  font-size: 11.5px;
  line-height: 1.7;
  letter-spacing: 0.02em;
}
.reader-setting-body :deep(.app-segmented) {
  gap: 3px;
  padding: 3px;
  border: 1px solid rgba(255, 255, 255, 0.14);
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.06);
}
.reader-setting-body :deep(.app-segmented button) {
  height: 40px;
  border: 0;
  border-radius: 999px;
  color: var(--reader-tool);
  font-size: 13px;
}
.reader-setting-body :deep(.app-segmented button.is-on:not(:disabled)) {
  color: #16161a;
  background: #f2f0ec;
}
.reader-setting-body :deep(.app-segmented button.is-on:not(:disabled)::after) {
  display: none;
}
.reader-setting-body :deep(.app-segmented button:disabled) {
  color: var(--reader-disabled);
  opacity: 1;
}
.reader-setting-action {
  flex: none;
  min-height: 36px;
  padding: 0 13px;
  color: #f2f0ec;
  background: rgba(255, 255, 255, 0.08);
  border: 1px solid rgba(255, 255, 255, 0.14);
  border-radius: 999px;
  font-size: 11.5px;
  white-space: nowrap;
}
.reader-setting-row :deep(.app-switch--reader .app-switch-track) {
  width: 48px;
  height: 28px;
  padding: 3px;
  border: 0;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.16);
}
.reader-setting-row :deep(.app-switch--reader .app-switch-dot) {
  width: 22px;
  height: 22px;
  border-radius: 999px;
  background: #f2f0ec;
}
.reader-setting-row :deep(.app-switch--reader.is-on .app-switch-track) {
  border: 0;
  background: #f2f0ec;
}
.reader-setting-row :deep(.app-switch--reader.is-on .app-switch-dot) {
  transform: translateX(20px);
  background: #16161a;
}
.reader-setting-row :deep(.app-switch) {
  min-width: 44px;
  min-height: 44px;
  padding: 0 7px;
  justify-content: center;
}
.reader-settings-foot {
  margin: 8px 20px 16px;
  color: var(--reader-muted);
  font-size: 11px;
  line-height: 1.6;
  letter-spacing: 0.02em;
}
.reader-help > summary {
  list-style: none;
}
.reader-help > summary::-webkit-details-marker {
  display: none;
}
.reader-help dl {
  display: grid;
  gap: 0;
  margin: 0;
  padding: 0 20px 12px 58px;
}
.reader-help dl > div {
  display: grid;
  grid-template-columns: 7.5em minmax(0, 1fr);
  gap: 12px;
  padding: 8px 0;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
}
.reader-help dt {
  color: var(--reader-muted);
  font-size: 11.5px;
  line-height: 1.7;
}
.reader-help dd {
  margin: 0;
  color: var(--reader-tool);
  font-size: 11.5px;
  line-height: 1.7;
}
/* 触屏上键盘行是噪音：只保留手势、跳页与滚动。 */
.is-touch {
  display: none;
}
@media (hover: none) {
  .reader-help .is-keyboard,
  .reader-help .is-keyboard-text {
    display: none;
  }
  .is-pointer {
    display: none;
  }
  .is-touch {
    display: inline;
  }
}
@media (max-width: 899px) {
  .reader-help .is-keyboard,
  .reader-help .is-keyboard-text {
    display: none;
  }
  .is-pointer {
    display: none;
  }
  .is-touch {
    display: inline;
  }
}
@media (prefers-reduced-motion: reduce) {
  .reader-setting-chevron {
    transition: none;
  }
}
</style>
