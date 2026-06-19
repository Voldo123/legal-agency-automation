<template>
  <div>
    <div class="page-head">
      <h1 class="page-title">Уведомления</h1>
      <p class="page-lead">Документы, события по делам и напоминания о заседаниях.</p>
    </div>

    <el-card class="app-page-card" shadow="never">
      <div class="toolbar">
        <el-radio-group v-model="filterRead" @change="reload">
          <el-radio-button label="unread">Непрочитанные</el-radio-button>
          <el-radio-button label="all">Все</el-radio-button>
        </el-radio-group>
        <el-select v-model="filterType" placeholder="Тип" clearable style="width: 220px" @change="reload">
          <el-option v-for="t in typeOptions" :key="t.value || 'all'" :label="t.label" :value="t.value" />
        </el-select>
        <el-select v-model="sort" style="width: 170px" @change="reload">
          <el-option v-for="s in sortOptions" :key="s.value" :label="'Сортировка: ' + s.label" :value="s.value" />
        </el-select>
        <el-select v-model="order" style="width: 200px" @change="reload">
          <el-option v-for="o in orderOptions" :key="o.value" :label="o.label" :value="o.value" />
        </el-select>
        <el-button v-if="filterRead === 'unread'" type="primary" plain @click="markAll">Отметить все прочитанными</el-button>
      </div>

      <el-timeline v-loading="loading" class="tl">
        <el-timeline-item
          v-for="n in rows"
          :key="n.id"
          :timestamp="formatTs(n.created_at)"
          :type="n.is_read ? 'info' : 'primary'"
          placement="top"
        >
          <el-card shadow="hover" :class="{ unread: !n.is_read }" class="notif-card" @click="open(n)">
            <div class="row">
              <span>{{ notifText(n) }}</span>
              <el-tag v-if="!n.is_read" size="small" type="warning">новое</el-tag>
            </div>
            <div class="type-line">{{ notificationTypeLabel(n.type) }}</div>
          </el-card>
        </el-timeline-item>
      </el-timeline>
      <el-empty v-if="!loading && !rows.length" description="Пока пусто" />
      <div v-if="hasMore" class="more-wrap">
        <el-button :loading="loadingMore" @click="loadMore">Загрузить ещё</el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import http from '@/api/http'
import { ElMessage } from 'element-plus'
import {
  NOTIFICATION_TYPE_OPTIONS,
  NOTIFICATION_SORT_OPTIONS,
  SORT_ORDER_OPTIONS,
  notificationTypeLabel,
} from '@/i18n/ru'

const router = useRouter()
const filterRead = ref('unread')
const filterType = ref('')
const sort = ref('created_at')
const order = ref('desc')
const rows = ref([])
const loading = ref(false)
const loadingMore = ref(false)
const offset = ref(0)
const hasMore = ref(false)
const limit = 25

const typeOptions = NOTIFICATION_TYPE_OPTIONS
const sortOptions = NOTIFICATION_SORT_OPTIONS
const orderOptions = SORT_ORDER_OPTIONS

function formatTs(iso) {
  try {
    return new Date(iso).toLocaleString('ru-RU')
  } catch {
    return iso
  }
}

function notifText(n) {
  const p = n.payload || {}
  if (n.type === 'pdf_ready') return `Документ по делу №${p.case_number || ''} готов`
  if (n.type === 'new_event') return `Новое событие в деле №${p.case_number || ''}`
  if (n.type === 'deadline_reminder') return `Завтра заседание по делу №${p.case_number || ''}`
  return notificationTypeLabel(n.type)
}

function listParams() {
  const params = { limit, offset: offset.value, sort: sort.value, order: order.value }
  if (filterRead.value === 'unread') params.is_read = false
  if (filterType.value) params.type = filterType.value
  return params
}

async function fetchPage(append) {
  const { data } = await http.get('/api/notifications', { params: listParams() })
  const list = data.notifications || []
  hasMore.value = !!data.has_more
  if (append) rows.value = rows.value.concat(list)
  else rows.value = list
}

async function reload() {
  loading.value = true
  offset.value = 0
  try {
    await fetchPage(false)
  } finally {
    loading.value = false
  }
}

async function loadMore() {
  loadingMore.value = true
  offset.value += limit
  try {
    await fetchPage(true)
  } finally {
    loadingMore.value = false
  }
}

async function open(n) {
  try {
    if (!n.is_read) await http.put(`/api/notifications/${n.id}/read`)
    n.is_read = true
    const p = n.payload || {}
    if (p.case_id) router.push(`/cases/${p.case_id}`)
  } catch {
    /* ignore */
  }
}

async function markAll() {
  await http.put('/api/notifications/read-all')
  ElMessage.success('Готово')
  reload()
}

onMounted(reload)
</script>

<style scoped>
.page-head {
  margin-bottom: 18px;
}
.page-title {
  margin: 0 0 6px;
  font-size: 22px;
  font-weight: 700;
}
.page-lead {
  margin: 0;
  font-size: 14px;
  color: var(--app-text-muted, #5c6b7a);
}
.toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 20px;
}
.tl {
  padding-left: 4px;
}
.row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  font-size: 14px;
}
.type-line {
  margin-top: 6px;
  font-size: 12px;
  color: var(--app-text-muted, #5c6b7a);
}
.unread {
  border-left: 3px solid var(--app-accent, #2c5282);
}
.notif-card {
  cursor: pointer;
}
.more-wrap {
  margin-top: 20px;
  text-align: center;
}
</style>
