<template>
  <div>
    <div class="page-head">
      <h1 class="page-title">Дела</h1>
      <p class="page-lead">{{ pageLead }}</p>
    </div>
    <div class="toolbar">
      <el-select v-model="status" placeholder="Статус" clearable style="width: 200px" @change="applyFilters">
        <el-option v-for="s in statusOptions" :key="s.value" :label="s.label" :value="s.value" />
      </el-select>
      <el-select
        v-if="auth.isAdmin"
        v-model="lawyerId"
        placeholder="Юрист"
        clearable
        filterable
        style="width: 220px"
        @change="applyFilters"
      >
        <el-option v-for="u in lawyers" :key="u.id" :label="u.full_name" :value="u.id" />
      </el-select>
      <el-input v-model="search" placeholder="Поиск № дела" clearable style="width: 200px" @keyup.enter="applyFilters" @clear="applyFilters" />
      <el-select v-model="sort" style="width: 190px" @change="applyFilters">
        <el-option v-for="s in caseSortOptions" :key="s.value" :label="'Сортировка: ' + s.label" :value="s.value" />
      </el-select>
      <el-select v-model="order" style="width: 200px" @change="applyFilters">
        <el-option v-for="o in sortOrderOptions" :key="o.value" :label="o.label" :value="o.value" />
      </el-select>
      <el-button v-if="auth.canWrite" type="primary" @click="$router.push('/cases/new')">+ Создать</el-button>
      <el-button @click="load">Обновить</el-button>
    </div>
    <el-table v-loading="loading" :data="rows" stripe @row-click="go">
      <el-table-column prop="number" label="№" width="120" />
      <el-table-column prop="title" label="Название" min-width="160" />
      <el-table-column prop="client_label" label="Клиент" />
      <el-table-column prop="status" label="Статус" width="130">
        <template #default="{ row }">
          <el-tag :type="tagType(row.status)" size="small">{{ caseStatusLabel(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="lawyer_name" label="Юрист" width="160" />
      <el-table-column prop="amount" label="Сумма" width="120" />
    </el-table>
    <el-pagination
      v-if="total > limit"
      v-model:current-page="page"
      :total="total"
      :page-size="limit"
      layout="prev, pager, next, total"
      class="pager"
      @current-change="load"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import http from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import { caseStatusLabel, CASE_STATUS_FILTER_OPTIONS, CASE_SORT_OPTIONS, SORT_ORDER_OPTIONS } from '@/i18n/ru'
import { ElMessage } from 'element-plus'

const router = useRouter()
const auth = useAuthStore()
const pageLead = computed(() => {
  if (auth.isObserver) return 'Просмотр всех дел агентства. Создание и изменение недоступны.'
  if (auth.isLawyer) return 'Картотека всех дел агентства. Редактирование доступно по каждому делу.'
  return 'Реестр всех дел. Фильтр по статусу и юристу.'
})
const loading = ref(false)
const rows = ref([])
const total = ref(0)
const page = ref(1)
const limit = ref(20)
const status = ref('')
const lawyerId = ref('')
const search = ref('')
const lawyers = ref([])
const statusOptions = CASE_STATUS_FILTER_OPTIONS
const caseSortOptions = CASE_SORT_OPTIONS
const sortOrderOptions = SORT_ORDER_OPTIONS
const sort = ref('number')
const order = ref('desc')

function applyFilters() {
  page.value = 1
  load()
}

function tagType(s) {
  const m = { new: 'info', in_progress: '', court: 'warning', enforcement: 'warning', closed: 'success', archived: 'info' }
  return m[s] || 'info'
}

function go(row) {
  router.push(`/cases/${row.id}`)
}

async function loadLawyers() {
  if (!auth.isAdmin) return
  const { data } = await http.get('/api/users', { params: { role: 'lawyer', active_only: '1' } })
  lawyers.value = data.users || []
}

async function load() {
  loading.value = true
  try {
    const params = {
      limit: limit.value,
      offset: (page.value - 1) * limit.value,
      status: status.value || undefined,
      lawyer_id: lawyerId.value || undefined,
      search: search.value || undefined,
      sort: sort.value,
      order: order.value,
    }
    const { data } = await http.get('/api/cases', { params })
    rows.value = data.cases || []
    total.value = data.total ?? 0
  } catch (e) {
    rows.value = []
    total.value = 0
    const msg = e?.response?.data?.message || e?.response?.data?.error || 'Не удалось загрузить дела'
    ElMessage.error(msg)
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  await loadLawyers()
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
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 16px;
}
.pager {
  margin-top: 16px;
  justify-content: flex-end;
}
</style>
