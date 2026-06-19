<template>
  <div v-loading="loading">
    <el-page-header @back="$router.push('/clients')" content="Карточка клиента" />
    <el-alert v-if="client && !canEdit" type="info" :closable="false" show-icon class="read-only-hint">
      Режим просмотра — изменение данных недоступно для вашей роли.
    </el-alert>
    <el-tabs v-if="client" v-model="tab" class="tabs">
      <el-tab-pane label="Данные" name="data">
        <el-form v-if="client.client_type === 'individual'" :disabled="!canEdit || !editing" label-width="200px">
          <el-form-item label="Фамилия"><el-input v-model="form.last_name" /></el-form-item>
          <el-form-item label="Имя"><el-input v-model="form.first_name" /></el-form-item>
          <el-form-item label="Отчество"><el-input v-model="form.middle_name" /></el-form-item>
          <el-form-item label="Телефон"><el-input v-model="form.phone" /></el-form-item>
          <el-form-item label="Почта">
            <el-input v-model="form.email" type="email" placeholder="имя@example.ru" />
            <div class="field-hint">На этот адрес приходят письма об обновлениях по делам, если настроена почта сервера.</div>
          </el-form-item>
          <el-form-item label="Серия паспорта"><el-input v-model="form.passport_series" /></el-form-item>
          <el-form-item label="Номер паспорта"><el-input v-model="form.passport_number" /></el-form-item>
          <el-form-item label="Кем выдан"><el-input v-model="form.passport_issued_by" /></el-form-item>
          <el-form-item label="Дата выдачи"><el-input v-model="form.passport_issue_date" /></el-form-item>
          <el-form-item label="Адрес"><el-input v-model="form.registration_address" type="textarea" /></el-form-item>
          <el-form-item label="ИНН"><el-input v-model="form.inn" /></el-form-item>
          <el-form-item label="СНИЛС"><el-input v-model="form.snils" /></el-form-item>
          <el-form-item label="Дата рождения"><el-input v-model="form.birth_date" /></el-form-item>
        </el-form>
        <el-form v-else :disabled="!canEdit || !editing" label-width="200px">
          <el-form-item label="Полное наименование"><el-input v-model="form.full_name_legal" /></el-form-item>
          <el-form-item label="Сокращённое"><el-input v-model="form.short_name_legal" /></el-form-item>
          <el-form-item label="ИНН"><el-input v-model="form.inn_legal" /></el-form-item>
          <el-form-item label="КПП"><el-input v-model="form.kpp" /></el-form-item>
          <el-form-item label="ОГРН"><el-input v-model="form.ogrn" /></el-form-item>
          <el-form-item label="Директор"><el-input v-model="form.director_name" /></el-form-item>
          <el-form-item label="Юр. адрес"><el-input v-model="form.legal_address" type="textarea" /></el-form-item>
          <el-form-item label="БИК"><el-input v-model="form.bik" /></el-form-item>
          <el-form-item label="Корр. счёт"><el-input v-model="form.correspondent_account" /></el-form-item>
          <el-form-item label="Расч. счёт"><el-input v-model="form.settlement_account" /></el-form-item>
          <el-form-item label="Телефон"><el-input v-model="form.phone" /></el-form-item>
          <el-form-item label="Почта">
            <el-input v-model="form.email" type="email" placeholder="имя@example.ru" />
            <div class="field-hint">На этот адрес приходят письма об обновлениях по делам, если настроена почта сервера.</div>
          </el-form-item>
        </el-form>
        <el-button v-if="canEdit && !editing" type="primary" @click="editing = true">Редактировать</el-button>
        <template v-if="canEdit && editing">
          <el-button type="success" @click="save">Сохранить</el-button>
          <el-button @click="editing = false; hydrate()">Отмена</el-button>
        </template>
      </el-tab-pane>
      <el-tab-pane label="Дела" name="cases">
        <el-table :data="cases" size="small">
          <el-table-column prop="number" label="№" width="120" />
          <el-table-column prop="title" label="Название" />
          <el-table-column label="Статус" width="140">
            <template #default="{ row }">{{ caseStatusLabel(row.status) }}</template>
          </el-table-column>
          <el-table-column width="100">
            <template #default="{ row }">
              <el-button type="primary" link @click="$router.push(`/cases/${row.id}`)">Открыть</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
      <el-tab-pane label="Документы" name="docs">
        <FileUploader v-if="canEdit" @file="uploadDoc" />
        <el-table :data="files" size="small" class="mt">
          <el-table-column prop="file_name" label="Файл" />
          <el-table-column width="120">
            <template #default="{ row }">
              <el-link type="primary" @click="downloadFile(row.download_url, row.file_name)">Скачать</el-link>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import http from '@/api/http'
import { downloadAuthenticated } from '@/api/download'
import { useAuthStore } from '@/stores/auth'
import { caseStatusLabel } from '@/i18n/ru'
import FileUploader from '@/components/FileUploader.vue'
import { ElMessage } from 'element-plus'

const route = useRoute()
const auth = useAuthStore()
const loading = ref(true)
const client = ref(null)
const form = reactive({})
const tab = ref('data')
const editing = ref(false)
const cases = ref([])
const files = ref([])

const canEdit = computed(() => {
  if (client.value?.can_write != null) return Boolean(client.value.can_write)
  if (auth.isObserver) return false
  return auth.isAdmin || auth.isLawyer
})

function hydrate() {
  if (!client.value) return
  Object.keys(form).forEach((k) => delete form[k])
  Object.assign(form, JSON.parse(JSON.stringify(client.value)))
}

async function load() {
  loading.value = true
  try {
    const id = route.params.id
    const { data } = await http.get(`/api/clients/${id}`)
    client.value = data
    hydrate()
    const c = await http.get('/api/cases', { params: { client_id: id, limit: 100, offset: 0 } })
    cases.value = c.data.cases || []
    const f = await http.get(`/api/clients/${id}/files`)
    files.value = f.data.files || []
  } finally {
    loading.value = false
  }
}

async function save() {
  await http.put(`/api/clients/${route.params.id}`, form)
  ElMessage.success('Сохранено')
  editing.value = false
  await load()
}

async function downloadFile(url, name) {
  try {
    await downloadAuthenticated(url, name || 'file')
  } catch {
    ElMessage.error('Не удалось скачать файл')
  }
}

async function uploadDoc(file) {
  const fd = new FormData()
  fd.append('file', file)
  fd.append('client_id', route.params.id)
  await http.post('/api/files/upload', fd, { headers: { 'Content-Type': 'multipart/form-data' } })
  ElMessage.success('Файл загружен')
  load()
}

watch(
  () => route.params.id,
  () => load()
)

onMounted(load)
</script>

<style scoped>
.tabs {
  margin-top: 16px;
}
.mt {
  margin-top: 12px;
}
.field-hint {
  margin-top: 6px;
  font-size: 12px;
  line-height: 1.4;
  color: var(--app-text-muted);
  max-width: 42rem;
}
</style>
