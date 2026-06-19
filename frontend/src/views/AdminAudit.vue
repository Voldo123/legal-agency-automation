<template>
  <div>
    <div class="page-head">
      <h1 class="page-title">Журнал действий</h1>
      <p class="page-lead">Кто и когда выполнял операции в системе (без технических идентификаторов).</p>
    </div>
    <div class="toolbar">
      <el-date-picker v-model="filters.from" value-format="YYYY-MM-DD" placeholder="С даты" />
      <el-date-picker v-model="filters.to" value-format="YYYY-MM-DD" placeholder="По дату" />
      <el-input v-model="filters.action" placeholder="Действие" class="w" clearable />
      <el-select v-model="filters.user_id" placeholder="Сотрудник" clearable filterable style="width: 200px">
        <el-option v-for="u in users" :key="u.id" :label="u.full_name" :value="u.id" />
      </el-select>
      <el-select v-model="filters.sort" style="width: 170px">
        <el-option v-for="s in auditSortOptions" :key="s.value" :label="'Сортировка: ' + s.label" :value="s.value" />
      </el-select>
      <el-select v-model="filters.order" style="width: 200px">
        <el-option v-for="o in sortOrderOptions" :key="o.value" :label="o.label" :value="o.value" />
      </el-select>
      <el-button type="primary" @click="applyFilters">Показать</el-button>
      <el-button :loading="exporting" @click="exportXlsx">Экспорт в Excel</el-button>
    </div>
    <el-table v-loading="loading" :data="logs" stripe>
      <el-table-column label="Дата и время" width="180">
        <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
      </el-table-column>
      <el-table-column prop="user_name" label="Сотрудник" min-width="160" />
      <el-table-column label="Действие" min-width="200">
        <template #default="{ row }">{{ row.action_label || row.action }}</template>
      </el-table-column>
      <el-table-column label="Тип объекта" width="180">
        <template #default="{ row }">{{ row.object_type_label || row.object_type }}</template>
      </el-table-column>
    </el-table>
    <el-pagination
      v-model:current-page="page"
      :total="total"
      :page-size="limit"
      class="pager"
      @current-change="load"
    />
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import http from '@/api/http'
import { downloadAuthenticated } from '@/api/download'
import { AUDIT_SORT_OPTIONS, SORT_ORDER_OPTIONS } from '@/i18n/ru'
import { ElMessage } from 'element-plus'

const loading = ref(false)
const exporting = ref(false)
const logs = ref([])
const total = ref(0)
const page = ref(1)
const limit = ref(50)
const users = ref([])
const auditSortOptions = AUDIT_SORT_OPTIONS
const sortOrderOptions = SORT_ORDER_OPTIONS
const filters = reactive({
  from: '',
  to: '',
  action: '',
  user_id: '',
  sort: 'created_at',
  order: 'desc',
})

function formatDate(iso) {
  if (!iso) return '—'
  try {
    return new Date(iso).toLocaleString('ru-RU')
  } catch {
    return iso
  }
}

function applyFilters() {
  page.value = 1
  load()
}

async function loadUsers() {
  const { data } = await http.get('/api/users', { params: { limit: 200, sort: 'full_name', order: 'asc' } })
  users.value = data.users || []
}

async function load() {
  loading.value = true
  try {
    const { data } = await http.get('/api/audit', {
      params: {
        from_date: filters.from || undefined,
        to_date: filters.to || undefined,
        action: filters.action || undefined,
        user_id: filters.user_id || undefined,
        sort: filters.sort,
        order: filters.order,
        limit: limit.value,
        offset: (page.value - 1) * limit.value,
      },
    })
    logs.value = data.logs
    total.value = data.total
  } finally {
    loading.value = false
  }
}

async function exportXlsx() {
  exporting.value = true
  try {
    const params = new URLSearchParams()
    if (filters.from) params.set('from_date', filters.from)
    if (filters.to) params.set('to_date', filters.to)
    if (filters.action) params.set('action', filters.action)
    if (filters.user_id) params.set('user_id', String(filters.user_id))
    const q = params.toString()
    await downloadAuthenticated(`/api/audit/export/xlsx${q ? `?${q}` : ''}`, 'audit_journal.xlsx')
  } catch {
    ElMessage.error('Не удалось выгрузить журнал')
  } finally {
    exporting.value = false
  }
}

onMounted(async () => {
  await loadUsers()
  await load()
})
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
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 16px;
  align-items: center;
}
.w {
  width: 180px;
}
.pager {
  margin-top: 16px;
  justify-content: flex-end;
}
</style>
