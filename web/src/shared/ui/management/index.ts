import { defineAsyncComponent } from 'vue'

export { default as ManagementIcon } from './ManagementIcon.vue'
export { default as ManagementTabs } from './ManagementTabs.vue'
export { default as ManagementActionMenu } from './ManagementActionMenu.vue'
export { default as ManagementAppliedFilters } from './ManagementAppliedFilters.vue'
export { default as ManagementBadge } from './ManagementBadge.vue'
export { default as ManagementCallout } from './ManagementCallout.vue'
export { default as ManagementEmpty } from './ManagementEmpty.vue'
export { default as ManagementLedgerLoading } from './ManagementLedgerLoading.vue'
export { default as ManagementRegistryStatus } from './ManagementRegistryStatus.vue'
export { formatBytes, formatDate, formatDateFull, taskStatusLabels, taskTypeLabel } from './format'

export { default as ManagementImage } from './ManagementImage.vue'
export { default as ManagementMediaPreview } from './ManagementMediaPreview.vue'
/** 只有弹窗真正打开视频时才加载 Video.js 与最小播放器。 */
export const ManagementVideoPreview = defineAsyncComponent(() => import('./ManagementVideoPreview.vue'))
export { default as ManagementCoverDensity } from './ManagementCoverDensity.vue'
export { default as ManagementViewSwitch } from './ManagementViewSwitch.vue'
export type { ManagementPreviewItem } from './preview'
export { default as BatchPreviewSummary } from './BatchPreviewSummary.vue'
export { default as BatchPreviewList } from './BatchPreviewList.vue'
export { taskStageLabel } from './format'
