<template>
  <div>
    <div class="page-head">
      <h1 class="page-title">Документы и очереди</h1>
      <p class="page-lead">Мониторинг формирования документов и очередей сообщений.</p>
    </div>
    <div class="toolbar">
      <el-button type="primary" @click="refreshAll" :loading="loading">Обновить</el-button>
    </div>

    <el-row :gutter="16" class="mb">
      <el-col :span="8">
        <el-card shadow="hover">
          <template #header>Очередь задач</template>
          <div v-if="qTasks">{{ qTasks.messages }} сообщ. / {{ qTasks.consumers }} обработчиков</div>
          <el-alert v-else-if="qTasksErr" :title="qTasksErr" type="error" :closable="false" />
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card shadow="hover">
          <template #header>Очередь результатов</template>
          <div v-if="qRes">{{ qRes.messages }} сообщ. / {{ qRes.consumers }} получателей</div>
          <el-alert v-else-if="qResErr" :title="qResErr" type="error" :closable="false" />
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card shadow="hover">
          <template #header>Очередь отбраковки</template>
          <div v-if="qDlq">{{ qDlq.messages }} сообщ. / {{ qDlq.consumers }} получателей</div>
          <el-alert v-else-if="qDlqErr" :title="qDlqErr" type="error" :closable="false" />
        </el-card>
      </el-col>
    </el-row>

    <el-card>
      <template #header>
        <span>Задачи формирования документов</span>
        <el-select v-model="filterStale" style="width: 240px; margin-left: 16px" @change="onStaleChange">
          <el-option label="Все (последние 50)" :value="0" />
          <el-option label="Зависшие в очереди &gt; 10 мин" :value="10" />
          <el-option label="Зависшие в очереди &gt; 30 мин" :value="30" />
          <el-option label="Зависшие в очереди &gt; 60 мин" :value="60" />
        </el-select>
        <el-select v-model="filterStatus" style="width: 200px; margin-left: 12px" clearable placeholder="Статус" @change="onFilterChange">
          <el-option v-for="s in taskStatusOptions" :key="s.value" :label="s.label" :value="s.value" />
        </el-select>
        <el-select v-model="sort" style="width: 190px; margin-left: 12px" @change="onFilterChange">
          <el-option v-for="s in docTaskSortOptions" :key="s.value" :label="'Сортировка: ' + s.label" :value="s.value" />
        </el-select>
        <el-select v-model="order" style="width: 200px; margin-left: 12px" @change="onFilterChange">
          <el-option v-for="o in sortOrderOptions" :key="o.value" :label="o.label" :value="o.value" />
        </el-select>
      </template>

      <el-table v-loading="tasksLoading" :data="tasks" stripe size="small">
        <el-table-column prop="task_id" label="Идентификатор задачи" width="280" show-overflow-tooltip />
        <el-table-column label="Тип" width="200">
          <template #default="{ row }">{{ documentTypeLabel(row.document_type) }}</template>
        </el-table-column>
        <el-table-column label="Статус" width="120">
          <template #default="{ row }">{{ taskStatusLabel(row.status) }}</template>
        </el-table-column>
        <el-table-column prop="retry_count" label="Повторы" width="80" />
        <el-table-column prop="age_minutes" label="Возраст (мин)" width="120">
          <template #default="{ row }">{{ Number(row.age_minutes || 0).toFixed(1) }}</template>
        </el-table-column>
        <el-table-column prop="error_message" label="Ошибка" min-width="160" show-overflow-tooltip />
        <el-table-column label="" width="120" fixed="right">
          <template #default="{ row }">
            <el-button
              v-if="row.status !== 'completed'"
              type="warning"
              link
              :loading="retrying === row.task_id"
              @click="retry(row.task_id)"
            >
              В очередь
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import http from '@/api/http'
import { ElMessage } from 'element-plus'
import {
  documentTypeLabel,
  taskStatusLabel,
  TASK_STATUS_OPTIONS,
  DOC_TASK_SORT_OPTIONS,
  SORT_ORDER_OPTIONS,
  apiErrorLabel,
} from '@/i18n/ru'

const loading = ref(false)
const tasksLoading = ref(false)
const queues = ref({})
const tasks = ref([])
const filterStale = ref(0)
const filterStatus = ref('')
const sort = ref('created_at')
const order = ref('desc')
const retrying = ref('')
const taskStatusOptions = TASK_STATUS_OPTIONS
const docTaskSortOptions = DOC_TASK_SORT_OPTIONS
const sortOrderOptions = SORT_ORDER_OPTIONS

const qTasks = computed(() => normQ(queues.value.pdf_tasks))
const qRes = computed(() => normQ(queues.value.pdf_results))
const qDlq = computed(() => normQ(queues.value.pdf_tasks_dlq))

const qTasksErr = computed(() => errQ(queues.value.pdf_tasks))
const qResErr = computed(() => errQ(queues.value.pdf_results))
const qDlqErr = computed(() => errQ(queues.value.pdf_tasks_dlq))

function normQ(v) {
  if (!v || !v.ok) return null
  return { messages: v.messages, consumers: v.consumers }
}
function errQ(v) {
  if (!v) return ''
  return v.ok ? '' : v.error || 'ошибка'
}

async function loadQueues() {
  const { data } = await http.get('/api/admin/pdf-queue')
  queues.value = data.queues || {}
}

async function loadTasks() {
  tasksLoading.value = true
  try {
    const params = { limit: 50, sort: sort.value, order: order.value }
    if (filterStale.value > 0) params.stale_minutes = filterStale.value
    else if (filterStatus.value) params.status = filterStatus.value
    const { data } = await http.get('/api/admin/document-tasks', { params })
    tasks.value = data.tasks || []
  } finally {
    tasksLoading.value = false
  }
}

function onStaleChange() {
  if (filterStale.value > 0) filterStatus.value = ''
  loadTasks()
}

function onFilterChange() {
  loadTasks()
}

async function refreshAll() {
  loading.value = true
  try {
    await Promise.all([loadQueues(), loadTasks()])
  } catch {
    ElMessage.error('Не удалось загрузить данные')
  } finally {
    loading.value = false
  }
}

async function retry(taskId) {
  retrying.value = taskId
  try {
    await http.post(`/api/admin/document-tasks/${taskId}/retry`)
    ElMessage.success('Задача снова в очереди')
    await refreshAll()
  } catch (e) {
    ElMessage.error(apiErrorLabel(e.response?.data?.error, 'Ошибка'))
  } finally {
    retrying.value = ''
  }
}

onMounted(refreshAll)
</script>

<style scoped>
.page-head {
  margin-bottom: 16px;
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
  margin-bottom: 16px;
}
.mb {
  margin-bottom: 16px;
}
</style>
