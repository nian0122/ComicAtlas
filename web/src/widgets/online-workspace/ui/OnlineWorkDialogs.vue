<script setup lang="ts">
import { AppDialog } from '@/shared/ui/dialog'
import type { WorkDetailModel } from '../model/use-work-detail'
import ImportTargetPicker from './ImportTargetPicker.vue'

const props = defineProps<{ model: WorkDetailModel }>()
const {
  batchConfirmOpen,
  batchConfirmCount,
  batchConfirmTarget,
  downloading,
  pendingMarkRead,
  targetPickerOpen,
  targetMode,
  targetKeyword,
  targetResults,
  targetSelected,
  targetSearching,
  targetError,
  confirmPendingBatch,
  cancelPendingBatch,
  confirmMarkPreviousRead,
  cancelMarkPreviousRead,
  chooseTargetMode,
  searchTargets,
  selectTarget,
  confirmTarget,
  closeTargetPicker,
} = props.model

function confirmBatch() {
  void confirmPendingBatch()
}
</script>

<template>
  <AppDialog :open="batchConfirmOpen" title="保存到本地作品" @close="cancelPendingBatch()">
    <div class="work-batch-confirm" data-testid="online-batch-confirm">
      <p>
        将 <strong>{{ batchConfirmCount }}</strong> 章保存到《{{ batchConfirmTarget }}》。
      </p>
      <p class="mw-muted">任务可以暂停或取消；完成后章节会出现在本地作品。</p>
      <div class="work-batch-actions">
        <button class="mw-button" data-testid="online-batch-cancel" @click="cancelPendingBatch()">取消</button>
        <button
          class="mw-button mw-button-primary"
          data-testid="online-batch-submit"
          :disabled="downloading"
          @click="confirmBatch()"
        >
          开始保存
        </button>
      </div>
    </div>
  </AppDialog>

  <AppDialog :open="Boolean(pendingMarkRead)" title="标记为已读" @close="cancelMarkPreviousRead()">
    <div class="work-batch-confirm" data-testid="mark-read-confirm">
      <p>
        将把之前的 <strong>{{ pendingMarkRead?.count }}</strong> 章标记为已读。
      </p>
      <p class="mw-muted">已读状态会同步到来源，操作后可以逐章取消。</p>
      <div class="work-batch-actions">
        <button class="mw-button" data-testid="mark-read-cancel" @click="cancelMarkPreviousRead()">取消</button>
        <button class="mw-button mw-button-primary" data-testid="mark-read-submit" @click="confirmMarkPreviousRead()">
          标记为已读
        </button>
      </div>
    </div>
  </AppDialog>

  <AppDialog :open="targetPickerOpen" title="保存到本地作品" @close="closeTargetPicker()">
    <ImportTargetPicker
      :mode="targetMode"
      :keyword="targetKeyword"
      :results="targetResults"
      :selected="targetSelected"
      :searching="targetSearching"
      :error="targetError"
      @update:mode="chooseTargetMode"
      @update:keyword="targetKeyword = $event"
      @search="searchTargets()"
      @select="selectTarget($event)"
      @confirm="confirmTarget()"
      @cancel="closeTargetPicker()"
    />
  </AppDialog>
</template>

<style scoped>
.work-batch-confirm {
  display: grid;
  gap: 10px;
}
.work-batch-confirm p {
  margin: 0;
  color: var(--atlas-text);
  font-size: 13px;
  line-height: 1.6;
}
.work-batch-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 8px;
}
</style>
