<template>
  <div v-loading="loading" class="wrap">
    <el-page-header @back="$router.push('/cases')" content="Новое дело" />
    <el-form label-width="180px" class="form">
      <el-form-item label="Название" required>
        <el-input v-model="form.title" />
      </el-form-item>
      <el-form-item label="Клиенты" required>
        <el-select v-model="form.client_ids" multiple filterable placeholder="Выберите клиентов" style="width: 100%">
          <el-option v-for="c in clients" :key="c.id" :label="clientLabel(c)" :value="c.id" />
        </el-select>
      </el-form-item>
      <el-form-item v-if="auth.isAdmin" label="Ведущий юрист" required>
        <el-select v-model="form.lawyer_id" filterable style="width: 100%">
          <el-option v-for="u in lawyers" :key="u.id" :label="u.full_name + ' (' + u.email + ')'" :value="u.id" />
        </el-select>
      </el-form-item>
      <el-form-item label="Категория">
        <el-select v-model="form.category" clearable placeholder="—" style="width: 100%">
          <el-option v-for="c in categoryOptions" :key="c.value" :label="c.label" :value="c.value" />
        </el-select>
      </el-form-item>
      <el-form-item label="Сумма иска">
        <el-input-number v-model="form.amount" :min="0" :step="1000" style="width: 100%" />
      </el-form-item>
      <el-form-item label="Ответчик / третьи лица">
        <el-input v-model="form.defendant" type="textarea" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="submit">Создать</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import http from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import { ElMessage } from 'element-plus'
import { CASE_CATEGORY_OPTIONS } from '@/i18n/ru'

const categoryOptions = CASE_CATEGORY_OPTIONS
const router = useRouter()
const auth = useAuthStore()
const loading = ref(false)
const clients = ref([])
const lawyers = ref([])
const form = reactive({
  title: '',
  client_ids: [],
  lawyer_id: null,
  category: '',
  amount: 0,
  defendant: '',
})

function clientLabel(c) {
  if (c.client_type === 'legal') return c.full_name_legal || '—'
  return `${c.last_name || ''} ${c.first_name || ''}`.trim()
}

async function load() {
  loading.value = true
  try {
    const clientParams = { limit: 500, offset: 0 }
    const [cl, lw] = await Promise.all([
      http.get('/api/clients', { params: clientParams }),
      auth.isAdmin ? http.get('/api/users', { params: { role: 'lawyer', active_only: '1' } }) : Promise.resolve({ data: { users: [] } }),
    ])
    clients.value = cl.data.clients || []
    lawyers.value = lw.data.users || []
    if (!auth.isAdmin && auth.user) {
      form.lawyer_id = auth.user.id
    }
  } catch (e) {
    const d = e?.response?.data
    ElMessage.error(d?.message || d?.error || 'Не удалось загрузить данные для формы')
  } finally {
    loading.value = false
  }
}

async function submit() {
  if (!form.title || !form.client_ids.length) {
    ElMessage.warning('Заполните название и клиентов')
    return
  }
  if (auth.isAdmin && !form.lawyer_id) {
    ElMessage.warning('Выберите юриста')
    return
  }
  loading.value = true
  try {
    const body = {
      title: form.title,
      client_ids: form.client_ids,
      status: 'new',
      category: form.category || undefined,
      amount: form.amount,
      defendant: form.defendant,
      lawyer_id: form.lawyer_id,
    }
    const { data } = await http.post('/api/cases', body)
    const id = data?.id
    if (!id) {
      ElMessage.error('Дело создано, но сервер не вернул id')
      return
    }
    ElMessage.success('Дело создано')
    router.push(`/cases/${id}`)
  } catch (e) {
    const d = e?.response?.data
    ElMessage.error(d?.message || d?.error || 'Ошибка создания дела')
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.form {
  max-width: 720px;
  margin-top: 20px;
}
</style>
