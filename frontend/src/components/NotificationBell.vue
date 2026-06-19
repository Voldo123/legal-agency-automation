<template>
  <el-dropdown trigger="click" @visible-change="onOpen">
    <el-badge :value="unreadCount" :hidden="unreadCount === 0" class="bell">
      <el-button :icon="Bell" circle />
    </el-badge>
    <template #dropdown>
      <el-dropdown-menu class="notif-menu">
        <div v-if="!items.length" class="empty">Нет уведомлений</div>
        <el-dropdown-item v-for="n in items" :key="n.id" @click="openNotif(n)">
          <div class="notif-row">
            <span>{{ notifText(n) }}</span>
            <el-tag v-if="!n.is_read" size="small" type="warning">новое</el-tag>
          </div>
        </el-dropdown-item>
        <el-dropdown-item divided @click="goCenter">Все уведомления…</el-dropdown-item>
        <el-dropdown-item @click="markAll">Отметить все прочитанными</el-dropdown-item>
      </el-dropdown-menu>
    </template>
  </el-dropdown>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { Bell } from '@element-plus/icons-vue'
import http from '@/api/http'
import { ElMessage } from 'element-plus'
import { useRouter } from 'vue-router'

const items = ref([])
const unreadCount = ref(0)
const router = useRouter()
let ws
let refreshTimer

async function load() {
  try {
    const { data } = await http.get('/api/notifications', { params: { is_read: false, limit: 20 } })
    items.value = data.notifications || []
    unreadCount.value = items.value.filter((x) => !x.is_read).length
  } catch {
    /* ignore */
  }
}

function notifText(n) {
  const p = n.payload || {}
  if (n.type === 'pdf_ready') return `Документ по делу №${p.case_number || ''} готов`
  if (n.type === 'new_event') return `Новое событие в деле №${p.case_number || ''}`
  if (n.type === 'deadline_reminder') return `Завтра заседание по делу №${p.case_number || ''}`
  return n.type
}

function connectWs() {
  const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const url = `${proto}//${window.location.host}/ws`
  try {
    ws = new WebSocket(url)
    ws.onmessage = (e) => {
      try {
        const msg = JSON.parse(e.data)
        if (['pdf_ready', 'new_event', 'deadline_reminder'].includes(msg.type)) {
          load()
          ElMessage.info(notifText({ type: msg.type, payload: msg.payload }))
        }
      } catch {
        /* ignore */
      }
    }
    ws.onclose = () => {
      setTimeout(connectWs, 4000)
    }
  } catch {
    /* ignore */
  }
}

function onOpen(v) {
  if (v) load()
}

async function openNotif(n) {
  try {
    await http.put(`/api/notifications/${n.id}/read`)
    const p = n.payload || {}
    if (p.case_id) router.push(`/cases/${p.case_id}`)
    load()
  } catch {
    /* ignore */
  }
}

function goCenter() {
  router.push('/notifications')
}

async function markAll() {
  await http.put('/api/notifications/read-all')
  load()
}

onMounted(() => {
  load()
  connectWs()
  refreshTimer = setInterval(load, 60000)
})

onUnmounted(() => {
  if (ws) ws.close()
  if (refreshTimer) clearInterval(refreshTimer)
})
</script>

<style scoped>
.bell {
  margin-right: 4px;
}
.notif-menu {
  min-width: 280px;
  max-height: 360px;
  overflow: auto;
}
.notif-row {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  align-items: center;
  white-space: normal;
}
.empty {
  padding: 12px 16px;
  color: var(--app-text-muted);
}
</style>
