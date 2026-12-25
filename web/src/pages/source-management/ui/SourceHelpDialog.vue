<script setup lang="ts">
import { AppDialog } from '@/shared/ui/dialog'
import { AppButton } from '@/shared/ui/button'

defineProps<{ open: boolean }>()
const emit = defineEmits<{ close: [] }>()
</script>

<template>
  <AppDialog :open="open" title="书源与扩展如何工作" size="compact" @close="emit('close')">
    <div class="help-body" data-testid="source-help-dialog">
      <section class="help-section">
        <h3>三种书源</h3>
        <dl>
          <div>
            <dt>JSON 规则</dt>
            <dd>自己导入的书源规则，可以编辑原文、导出备份。</dd>
          </div>
          <div>
            <dt>内置适配器</dt>
            <dd>随应用提供，只能启用或停用，不能删除或编辑。</dd>
          </div>
          <div>
            <dt>扩展来源</dt>
            <dd>
              安装扩展后出现；扩展和它声明的来源在「扩展」标签中更新。扩展宿主需就绪，仓库签名指纹首次确认后才会安装或更新。
            </dd>
          </div>
        </dl>
      </section>

      <section class="help-section">
        <h3>启停与隐藏</h3>
        <p>
          <strong>停用</strong
          >会让书源完全退出在线发现、浏览、搜索与打开；<strong>隐藏</strong>只把它从发现、浏览和多源搜索中移除，仍可从本页直接打开。
        </p>
      </section>

      <section class="help-section">
        <h3>分组</h3>
        <p>分组只决定在线浏览页「搜索范围」里的归类，不改变内容、下载或阅读进度。</p>
      </section>

      <section class="help-section">
        <h3>内容分级</h3>
        <p>
          扩展的内容分级（安全 / 混合 / 成人）来自 Keiyoushi
          扩展包声明，同一扩展下的来源共享该值；它只用于展示与筛选，不改变启停、下载或阅读。JSON
          规则与内置来源没有这个声明。
        </p>
      </section>

      <section class="help-section">
        <h3>导入与导出</h3>
        <p>导入会先校验全部规则，任一失败整批不生效；导出包含规则、启用状态与分组设置，用于备份或迁移。</p>
      </section>

      <p class="help-foot">
        状态筛选是三个查看角度：「已启用」「已停用」「已隐藏」可能同时命中同一个书源，因此计数之和可以大于总数。
      </p>
    </div>
    <footer class="mw-dialog-footer">
      <AppButton type="button" @click="emit('close')">知道了</AppButton>
    </footer>
  </AppDialog>
</template>

<style scoped>
.help-body {
  display: grid;
  gap: 18px;
}
.help-section h3 {
  margin: 0 0 6px;
  color: var(--atlas-text);
  font-size: 14px;
  font-weight: 600;
}
.help-section p {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.7;
}
.help-section dl {
  display: grid;
  gap: 8px;
  margin: 0;
}
.help-section dl > div {
  display: grid;
  grid-template-columns: 88px minmax(0, 1fr);
  gap: 10px;
}
.help-section dt {
  color: var(--atlas-text);
  font-size: 12px;
  font-weight: 500;
}
.help-section dd {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.6;
}
.help-foot {
  margin: 0;
  padding-top: 14px;
  border-top: 1px solid var(--atlas-line);
  color: var(--atlas-faint);
  font-size: 12px;
  line-height: 1.7;
}
</style>
