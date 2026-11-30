<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ManagementShell } from '@/widgets/management-shell'
import { OnlineWorkspace } from '@/widgets/online-workspace'
import { useTaskBadge } from '@/entities/task'

const router = useRouter()
type WorkspaceExpose = { refresh: () => Promise<void>; refreshing: boolean; refreshable: boolean }
const workspace = ref<WorkspaceExpose>()
const activeTasks = useTaskBadge('online_download')

function navigate(section: string) {
  if (section === 'online') {
    void router.push({ name: 'online' })
    return
  }
  void router.push(section === 'library' ? '/manage' : `/manage/${section}`)
}
</script>

<template>
  <ManagementShell
    section="online"
    title="在线"
    :active-tasks="activeTasks"
    :busy="false"
    :inspector="false"
    :outline="false"
    :refreshing="workspace?.refreshing ?? false"
    :refreshable="workspace?.refreshable ?? false"
    @section="navigate"
    @refresh="workspace?.refresh()"
  >
    <div class="mw-content"><OnlineWorkspace ref="workspace" surface="management" /></div>
  </ManagementShell>
</template>
