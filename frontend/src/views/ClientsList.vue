<template>
  <div>
    <div class="page-head">
      <h1 class="page-title">Клиенты</h1>
      <p class="page-lead">{{ pageLead }}</p>
    </div>
    <div class="toolbar">
      <el-input v-model="search" placeholder="Поиск ФИО / название" clearable class="search" @clear="applyFilters" @keyup.enter="applyFilters" />
      <el-input v-model="inn" placeholder="ИНН" clearable class="inn" @clear="applyFilters" @keyup.enter="applyFilters" />
      <el-select v-model="ctype" placeholder="Тип" style="width: 160px" @change="applyFilters">
        <el-option label="Все" value="" />
        <el-option label="Физ. лица" value="individual" />
        <el-option label="Юр. лица" value="legal" />
      </el-select>
      <el-select v-model="sort" style="width: 190px" @change="applyFilters">
        <el-option v-for="s in clientSortOptions" :key="s.value" :label="'Сортировка: ' + s.label" :value="s.value" />
      </el-select>
      <el-select v-model="order" style="width: 200px" @change="applyFilters">
        <el-option v-for="o in sortOrderOptions" :key="o.value" :label="o.label" :value="o.value" />
      </el-select>
      <el-button v-if="auth.canWrite" type="primary" @click="openCreate">+ Добавить</el-button>
      <el-button @click="load">Обновить</el-button>
    </div>

    <el-table v-loading="loading" :data="rows" stripe @row-click="goRow">
      <el-table-column prop="client_type" label="Тип" width="100">
        <template #default="{ row }">{{ row.client_type === 'legal' ? 'Юр.' : 'Физ.' }}</template>
      </el-table-column>
      <el-table-column label="ФИО / Название" min-width="200">
        <template #default="{ row }">
          {{ row.client_type === 'legal' ? row.full_name_legal : `${row.last_name || ''} ${row.first_name || ''}` }}
        </template>
      </el-table-column>
      <el-table-column label="ИНН" width="130">
        <template #default="{ row }">{{ row.inn || row.inn_legal || '—' }}</template>
      </el-table-column>
      <el-table-column prop="phone" label="Телефон" width="140" />
      <el-table-column prop="email" label="Почта" min-width="180" />
    </el-table>
    <el-pagination
      v-if="total > limit"
      v-model:current-page="page"
      :page-size="limit"
      :total="total"
      layout="prev, pager, next, total"
      class="pager"
      @current-change="load"
    />

    <Modal v-model="dlg" title="Новый клиент" width="640px">
      <el-radio-group v-model="createType" class="mb">
        <el-radio-button value="individual">Физ. лицо</el-radio-button>
        <el-radio-button value="legal">Юр. лицо</el-radio-button>
      </el-radio-group>
      <el-form v-if="createType === 'individual'" label-width="180px">
        <el-form-item label="Фамилия"><el-input v-model="ind.last_name" /></el-form-item>
        <el-form-item label="Имя"><el-input v-model="ind.first_name" /></el-form-item>
        <el-form-item label="Отчество"><el-input v-model="ind.middle_name" /></el-form-item>
        <el-form-item label="Серия паспорта"><el-input v-model="ind.passport_series" maxlength="4" /></el-form-item>
        <el-form-item label="Номер паспорта"><el-input v-model="ind.passport_number" maxlength="6" /></el-form-item>
        <el-form-item label="Кем выдан"><el-input v-model="ind.passport_issued_by" /></el-form-item>
        <el-form-item label="Дата выдачи"><el-date-picker v-model="ind.passport_issue_date" value-format="YYYY-MM-DD" /></el-form-item>
        <el-form-item label="Адрес"><el-input v-model="ind.registration_address" type="textarea" /></el-form-item>
        <el-form-item label="Телефон"><el-input v-model="ind.phone" placeholder="+7XXXXXXXXXX" /></el-form-item>
        <el-form-item label="Почта"><el-input v-model="ind.email" /></el-form-item>
        <el-form-item label="ИНН (опц.)"><el-input v-model="ind.inn" /></el-form-item>
        <el-form-item label="СНИЛС (опц.)"><el-input v-model="ind.snils" /></el-form-item>
        <el-form-item label="Дата рожд. (опц.)"><el-date-picker v-model="ind.birth_date" value-format="YYYY-MM-DD" /></el-form-item>
      </el-form>
      <el-form v-else label-width="200px">
        <el-form-item label="Полное наименование"><el-input v-model="leg.full_name_legal" /></el-form-item>
        <el-form-item label="Сокращённое"><el-input v-model="leg.short_name_legal" /></el-form-item>
        <el-form-item label="ИНН"><el-input v-model="leg.inn_legal" /></el-form-item>
        <el-form-item label="КПП"><el-input v-model="leg.kpp" /></el-form-item>
        <el-form-item label="ОГРН"><el-input v-model="leg.ogrn" /></el-form-item>
        <el-form-item label="Директор"><el-input v-model="leg.director_name" /></el-form-item>
        <el-form-item label="Юр. адрес"><el-input v-model="leg.legal_address" type="textarea" /></el-form-item>
        <el-form-item label="БИК"><el-input v-model="leg.bik" /></el-form-item>
        <el-form-item label="Корр. счёт"><el-input v-model="leg.correspondent_account" /></el-form-item>
        <el-form-item label="Расч. счёт"><el-input v-model="leg.settlement_account" /></el-form-item>
        <el-form-item label="Телефон"><el-input v-model="leg.phone" /></el-form-item>
        <el-form-item label="Почта"><el-input v-model="leg.email" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dlg = false">Отмена</el-button>
        <el-button type="primary" @click="saveCreate">Создать</el-button>
      </template>
    </Modal>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import http from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import Modal from '@/components/Modal.vue'
import { ElMessage } from 'element-plus'
import { CLIENT_SORT_OPTIONS, SORT_ORDER_OPTIONS } from '@/i18n/ru'

const router = useRouter()
const auth = useAuthStore()
const pageLead = computed(() => {
  if (auth.isObserver) return 'Просмотр всех клиентов агентства. Создание и редактирование недоступны.'
  if (auth.isLawyer) return 'Клиенты, участвующие в ваших делах. Новых клиентов можно добавить вручную.'
  return 'Физические и юридические лица. Полный доступ администратора.'
})
const loading = ref(false)
const rows = ref([])
const total = ref(0)
const page = ref(1)
const limit = ref(20)
const search = ref('')
const inn = ref('')
const ctype = ref('')
const sort = ref('name')
const order = ref('asc')
const clientSortOptions = CLIENT_SORT_OPTIONS
const sortOrderOptions = SORT_ORDER_OPTIONS
const dlg = ref(false)
const createType = ref('individual')
const ind = reactive({})
const leg = reactive({})

function goRow(row) {
  router.push(`/clients/${row.id}`)
}

function applyFilters() {
  page.value = 1
  load()
}

async function load() {
  loading.value = true
  try {
    const { data } = await http.get('/api/clients', {
      params: {
        search: search.value || undefined,
        inn: inn.value || undefined,
        type: ctype.value || undefined,
        sort: sort.value,
        order: order.value,
        limit: limit.value,
        offset: (page.value - 1) * limit.value,
      },
    })
    rows.value = data.clients
    total.value = data.total
  } finally {
    loading.value = false
  }
}

function openCreate() {
  dlg.value = true
}

async function saveCreate() {
  try {
    const body =
      createType.value === 'individual'
        ? { client_type: 'individual', ...ind }
        : { client_type: 'legal', ...leg }
    const { data } = await http.post('/api/clients', body)
    ElMessage.success('Клиент создан')
    dlg.value = false
    router.push(`/clients/${data.id}`)
  } catch (e) {
    ElMessage.error(e.response?.data?.message || 'Ошибка валидации')
  }
}

onMounted(load)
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
  gap: 12px;
  margin-bottom: 16px;
  flex-wrap: wrap;
}
.inn {
  width: 140px;
}
.search {
  width: 280px;
}
.pager {
  margin-top: 16px;
  justify-content: flex-end;
}
.mb {
  margin-bottom: 12px;
}
</style>
