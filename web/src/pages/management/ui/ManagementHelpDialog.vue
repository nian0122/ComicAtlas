<script setup lang="ts">
import { computed, ref } from 'vue'
import { AppDialog } from '@/shared/ui/dialog'
import { AppSearch } from '@/shared/ui/search'
const props = defineProps<{ open: boolean; section: string }>()
const emit = defineEmits<{ close: [] }>()
const query = ref('')
const guides: Record<string, string> = {
  library: '漫画库：先搜索或筛选定位作品，单击封面进入目录；按 D 打开当前作品详情；选择后用整理行批量处理。',
  tasks: '任务中心：按状态分组；点击任务查看原因、重试与逐项结果。批次成功不代表每一项都成功。',
  trash:
    '回收站：只列已回收内容，可恢复或永久清理；可全选当前搜索范围内的全部条目，恢复或永久清理前仍会核对范围；有未收尾记录时先查看它们。',
  storage: '存储统计：实际占用、登记占用与差额分开显示；可优化项按登记指标筛选作品。',
  system: '设置：查看媒体工具可用性；不可用或未配置会阻止依赖它的转码、轻量副本或媒体核对任务。',
}
const currentGuide = computed(() => guides[props.section] ?? '')
const sections = [
  {
    title: '浏览与范围',
    body: '漫画库按页列出作品；打开作品后，左侧「当前作品目录」把范围固定到目录或章节，地址栏会保存当前位置，刷新和后退都能回到这里。窄窗没有左侧目录树时，用应用栏面包屑返回上级或切换目录。',
  },
  {
    title: '选择与整理',
    body: '漫画库的选择只作用于已加载的页，不会假装选中整个库。进入漫画库选择后搜索与筛选暂时锁住，避免选集在中途被改掉；按 A 全选已加载，按 Esc 或「退出选择」回到浏览态。回收站可显式全选当前搜索范围内的全部条目，改变搜索会退出全选。详情面板打开时，第一次 Esc 只关闭面板，不会动选集。',
  },
  {
    title: '详情与存储',
    body: '封面右上角的详情图标常驻可见，也可以按 D 打开当前作品详情，或使用应用栏的面板开关。详情与存储统计里的占用是资料登记值，不代表磁盘实测；磁盘占用与差额在「存储统计」里。检查器打开时，网格里会标出「当前查看」的封面。',
  },
  {
    title: '任务与回收',
    body: '批次结束不代表每一项都成功，逐项结果在任务详情中核对。失败任务会给出原因、修复建议和重试入口；回收站里的内容可以恢复或永久清理。',
  },
  {
    title: '入口与权限',
    body: '管理端只在本机回环地址开放。如果当前地址只开放阅读接口，请回到运行 ComicAtlas 的电脑上打开管理入口，而不是在公网阅读地址重试。',
  },
  {
    title: '术语',
    body: '侧车同步：把本地资料同步到作品目录旁的侧车文件。核对媒体：重新登记媒体文件信息，不删除内容。未收尾：回收、恢复或清理任务尚未完成确认。轻量副本：用于阅读的低质量图片；原件：原始图片。登记 vs 实测：详情与存储统计的占用是资料登记值，磁盘实际占用在存储统计。',
  },
  {
    title: '键盘与快捷键',
    body: '快捷键：按 / 聚焦搜索；按 D 打开或关闭当前作品详情；选择模式下按 A 全选已加载；按 ? 打开本说明；方向键在封面间移动，Enter 打开当前作品；Esc 关闭菜单、详情与选择模式。',
  },
]
const filtered = computed(() => {
  const value = query.value.trim().toLowerCase()
  if (!value) return sections
  return sections.filter((item) => (item.title + item.body).toLowerCase().includes(value))
})
</script>

<template>
  <AppDialog
    :open="props.open"
    title="管理台使用说明"
    :busy="false"
    @close="emit('close')"
    @keydown.esc.stop.prevent="emit('close')"
  >
    <div class="mw-help-tools">
      <AppSearch v-model="query" label="搜索帮助" placeholder="搜索操作或术语" clear-label="清空帮助搜索" />
      <span class="mw-muted" aria-live="polite">{{ filtered.length }} 条帮助</span>
    </div>
    <p v-if="currentGuide" class="mw-help-current"><strong>当前分区</strong>{{ currentGuide }}</p>
    <div v-if="filtered.length" class="mw-help">
      <section v-for="item in filtered" :key="item.title">
        <h3>{{ item.title }}</h3>
        <p>{{ item.body }}</p>
      </section>
    </div>
    <p v-else class="mw-empty">没有匹配的帮助，试试“选择”“回收”“快捷键”。</p>
    <footer class="mw-dialog-footer">
      <button type="button" class="mw-button" @click="emit('close')">关闭</button>
    </footer>
  </AppDialog>
</template>

<style scoped>
.mw-help-tools {
  display: flex;
  align-items: center;
  gap: 12px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--atlas-line);
}
.mw-help-tools .atlas-search {
  flex: 1;
}
.mw-help-tools > span {
  font-size: 12px;
  white-space: nowrap;
}
.mw-help-current {
  margin: 14px 0 0;
  padding: 10px 12px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-surface);
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.7;
}
.mw-help-current strong {
  display: block;
  margin-bottom: 2px;
  color: var(--atlas-text);
  font-weight: 600;
}
.mw-help {
  display: grid;
  gap: 14px;
  max-height: min(56dvh, 500px);
  overflow-y: auto;
  padding: 14px 4px 4px 0;
}
.mw-help h3 {
  margin: 0 0 4px;
  font-size: 14px;
  font-weight: 600;
  color: var(--atlas-text);
}
.mw-help p {
  margin: 0;
  font-size: 13px;
  line-height: 1.7;
  color: var(--atlas-muted);
}
</style>
