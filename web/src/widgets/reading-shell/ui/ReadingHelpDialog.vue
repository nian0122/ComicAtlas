<script setup lang="ts">
import { AppDialog } from '@/shared/ui/dialog'

defineProps<{ open: boolean }>()
defineEmits<{ close: [] }>()
</script>
<template>
  <AppDialog scope="reading" :open="open" title="阅读帮助" @close="$emit('close')">
    <div class="reading-help">
      <section>
        <h3>本地与在线</h3>
        <p>漫画库里的作品来自本地馆藏；在线里的作品来自书源。两边的阅读进度与标记各自保存。</p>
      </section>
      <section>
        <h3>封面书签</h3>
        <p>
          漫画库封面左上角的「7页」表示上次读到第 7
          页，「完」表示已读完。历史与本地喜欢点击封面回到上次页码；在线收藏打开作品页；阅读器的返回按钮回到作品详情。
        </p>
      </section>
      <section>
        <h3>阅读器</h3>
        <p>点画面中央唤出工具栏；设置里可改阅读方式、方向、适配与画质，并查看手势与快捷键。</p>
      </section>
      <section>
        <h3>短视频</h3>
        <p>从阅读器顶栏进入；上下滑动切换媒体，双击喜欢，单击暂停或继续。</p>
      </section>
      <section>
        <h3>收藏与历史</h3>
        <p>「本地喜欢」与「在线收藏」分开放置；取消后在 8 秒内可撤销。阅读历史按最近阅读时间排列。</p>
      </section>
    </div>
  </AppDialog>
</template>
<style scoped>
.reading-help {
  display: flex;
  flex-direction: column;
  gap: 18px;
  padding: 20px 22px 24px;
  color: var(--atlas-text);
}
.reading-help section {
  display: flex;
  flex-direction: column;
  gap: 5px;
}
.reading-help h3 {
  margin: 0;
  font-family: var(--reader-display-font);
  font-size: 14px;
  font-weight: 500;
  letter-spacing: 0.06em;
}
.reading-help p {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.8;
}
</style>
