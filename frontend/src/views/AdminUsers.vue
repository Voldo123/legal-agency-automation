<template>
  <div>
    <div class="page-head">
      <h1 class="page-title">Сотрудники</h1>
      <p class="page-lead">
        Учётные записи создаются через самостоятельную регистрацию. После подтверждения почты одобрите заявку — сотрудник
        получит роль «Наблюдатель», затем можно назначить «Юрист».
      </p>
    </div>

    <el-card v-if="pending.length" class="pending-card" shadow="never">
      <template #header>Заявки на регистрацию (ожидают одобрения)</template>
      <el-table :data="pending" size="small" stripe>
        <el-table-column prop="full_name" label="ФИО" min-width="140" />
        <el-table-column prop="email" label="Почта" min-width="180" />
        <el-table-column prop="phone" label="Телефон" width="130" />
        <el-table-column label="Почта подтверждена" width="150">
          <template #default="{ row }">
            <el-tag :type="row.email_verified ? 'success' : 'warning'" size="small">
              {{ row.email_verified ? 'Да' : 'Нет' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column width="220" fixed="right">
          <template #default="{ row }">
            <el-button
              type="primary"
              size="small"
              :disabled="!row.email_verified"
              @click="approve(row)"
            >
              Принять на работу
            </el-button>
            <el-button type="danger" size="small" link @click="reject(row)">Отклонить</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <div class="toolbar">
      <el-input v-model="filters.search" placeholder="Поиск ФИО / почта" clearable class="w-search" @keyup.enter="applyFilters" @clear="applyFilters" />
      <el-select v-model="filters.role" placeholder="Роль" clearable style="width: 160px" @change="applyFilters">
        <el-option v-for="r in roleOpts" :key="r.id" :label="r.label" :value="r.name" />
      </el-select>
      <el-select v-model="filters.active" placeholder="Статус" clearable style="width: 160px" @change="applyFilters">
        <el-option label="Активные" value="active" />
        <el-option label="Заблокированные" value="blocked" />
      </el-select>
      <el-select v-model="filters.sort" style="width: 170px" @change="applyFilters">
        <el-option v-for="s in userSortOptions" :key="s.value" :label="'Сортировка: ' + s.label" :value="s.value" />
      </el-select>
      <el-select v-model="filters.order" style="width: 200px" @change="applyFilters">
        <el-option v-for="o in sortOrderOptions" :key="o.value" :label="o.label" :value="o.value" />
      </el-select>
      <el-button @click="load">Обновить</el-button>
    </div>
    <el-table v-loading="loading" :data="rows" stripe>
      <el-table-column prop="full_name" label="ФИО" min-width="160" />
      <el-table-column prop="email" label="Почта" min-width="180" />
      <el-table-column label="Роль" width="140">
        <template #default="{ row }">{{ roleLabel(row.role) }}</template>
      </el-table-column>
      <el-table-column label="Статус" width="130">
        <template #default="{ row }">
          <el-tag :type="row.is_active ? 'success' : 'danger'" size="small">
            {{ row.is_active ? 'Активен' : 'Заблокирован' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="Причина блокировки" min-width="200" show-overflow-tooltip>
        <template #default="{ row }">{{ row.deactivation_reason || '—' }}</template>
      </el-table-column>
      <el-table-column label="Доступ" width="120">
        <template #default="{ row }">
          <el-switch
            :model-value="row.is_active"
            :before-change="() => beforeToggle(row)"
            inline-prompt
            active-text="Вкл"
            inactive-text="Выкл"
          />
        </template>
      </el-table-column>
      <el-table-column width="200" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="editRow(row)">Редактировать</el-button>
          <el-button link type="warning" @click="resetPw(row)">Сброс пароля</el-button>
        </template>
      </el-table-column>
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

    <Modal v-model="dlg" title="Редактирование сотрудника" width="480px">
      <el-form label-width="120px">
        <el-form-item label="Почта"><el-input :model-value="form.email" disabled /></el-form-item>
        <el-form-item label="ФИО"><el-input v-model="form.full_name" /></el-form-item>
        <el-form-item label="Телефон"><el-input v-model="form.phone" /></el-form-item>
        <el-form-item label="Роль">
          <el-select v-model="form.role_id" style="width: 100%">
            <el-option v-for="r in roleOpts" :key="r.id" :label="r.label" :value="r.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dlg = false">Отмена</el-button>
        <el-button type="primary" @click="save">Сохранить</el-button>
      </template>
    </Modal>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import http from '@/api/http'
import Modal from '@/components/Modal.vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { roleLabel, USER_SORT_OPTIONS, SORT_ORDER_OPTIONS, apiErrorLabel } from '@/i18n/ru'

const loading = ref(false)
const rows = ref([])
const pending = ref([])
const total = ref(0)
const page = ref(1)
const limit = ref(30)
const dlg = ref(false)
const form = reactive({ id: null, email: '', full_name: '', phone: '', role_id: null })
const filters = reactive({
  search: '',
  role: '',
  active: '',
  sort: 'full_name',
  order: 'asc',
})

const userSortOptions = USER_SORT_OPTIONS
const sortOrderOptions = SORT_ORDER_OPTIONS

const roles = ref([])
const roleOpts = computed(() =>
  roles.value.map((r) => ({
    id: r.id,
    name: r.name,
    label: roleLabel(r.name),
  }))
)

function applyFilters() {
  page.value = 1
  load()
}

async function loadPending() {
  const { data } = await http.get('/api/admin/staff-registrations')
  pending.value = data.registrations || []
}

async function load() {
  loading.value = true
  try {
    if (!roles.value.length) {
      const rr = await http.get('/api/roles')
      roles.value = rr.data.roles || []
    }
    await loadPending()
    const params = {
      limit: limit.value,
      offset: (page.value - 1) * limit.value,
      sort: filters.sort,
      order: filters.order,
      search: filters.search || undefined,
      role: filters.role || undefined,
    }
    if (filters.active === 'active') params.is_active = true
    if (filters.active === 'blocked') params.is_active = false
    const { data } = await http.get('/api/users', { params })
    rows.value = data.users || []
    total.value = data.total ?? rows.value.length
  } finally {
    loading.value = false
  }
}

function editRow(row) {
  Object.assign(form, { id: row.id, email: row.email, full_name: row.full_name, phone: row.phone, role_id: row.role_id })
  dlg.value = true
}

async function save() {
  await http.put(`/api/users/${form.id}`, {
    full_name: form.full_name,
    phone: form.phone,
    role_id: form.role_id,
  })
  ElMessage.success('Сохранено')
  dlg.value = false
  load()
}

async function approve(row) {
  await ElMessageBox.confirm(
    `Принять ${row.full_name} на работу? Будет создана учётная запись с ролью «Наблюдатель».`,
    'Одобрение',
    { type: 'info' }
  )
  await http.post(`/api/admin/staff-registrations/${row.id}/approve`)
  ElMessage.success('Сотрудник принят, роль «Наблюдатель»')
  load()
}

async function reject(row) {
  await ElMessageBox.confirm('Отклонить заявку?', 'Отклонение', { type: 'warning' })
  await http.delete(`/api/admin/staff-registrations/${row.id}`)
  ElMessage.success('Заявка отклонена')
  loadPending()
}

async function beforeToggle(row) {
  try {
    if (row.is_active) {
      const { value } = await ElMessageBox.prompt('Укажите причину блокировки сотрудника', 'Блокировка', {
        confirmButtonText: 'Заблокировать',
        cancelButtonText: 'Отмена',
        inputType: 'textarea',
        inputValidator: (v) => (v && v.trim().length > 0 ? true : 'Причина обязательна'),
      })
      await http.put(`/api/users/${row.id}/toggle`, { reason: value.trim() })
      ElMessage.success('Сотрудник заблокирован')
    } else {
      await http.put(`/api/users/${row.id}/toggle`, {})
      ElMessage.success('Доступ восстановлен')
    }
    await load()
    return true
  } catch {
    return false
  }
}

async function resetPw(row) {
  await ElMessageBox.confirm(
    `Сотруднику ${row.email} будет сгенерирован новый временный пароль и отправлен на почту.`,
    'Сброс пароля',
    { type: 'warning' }
  )
  try {
    const { data } = await http.post(`/api/users/${row.id}/reset-password`)
    if (data.temp_password) {
      await ElMessageBox.alert(
        `Временный пароль (SMTP не настроен): ${data.temp_password}`,
        'Пароль сброшен',
        { type: 'warning' }
      )
    } else {
      ElMessage.success(data.message || 'Новый пароль отправлен на почту')
    }
  } catch (e) {
    ElMessage.error(apiErrorLabel(e?.response?.data?.error, 'Не удалось сбросить пароль'))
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
.pending-card {
  margin-bottom: 20px;
}
.toolbar {
  margin-bottom: 16px;
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
  align-items: center;
}
.w-search {
  width: 220px;
}
.pager {
  margin-top: 16px;
  justify-content: flex-end;
}
</style>
