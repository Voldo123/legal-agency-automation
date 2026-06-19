<template>
  <div>
    <div class="page-head">
      <h1 class="page-title">Поиск</h1>
      <p class="page-lead">Клиенты и дела по одной строке. Юрист видит только связанных клиентов и свои дела.</p>
    </div>
    <el-card class="app-page-card" shadow="never">
      <el-input
        v-model="q"
        size="large"
        clearable
        placeholder="Номер дела, название, ФИО, организация, почта, телефон, ИНН…"
        @keyup.enter="run"
        @clear="clear"
      >
        <template #append>
          <el-button type="primary" :loading="loading" @click="run">Найти</el-button>
        </template>
      </el-input>

      <div v-loading="loading" class="body">
        <template v-if="searched && q.trim().length >= 2">
          <el-row :gutter="20">
            <el-col :span="12">
              <h3 class="block-title">Клиенты <span class="cnt">({{ clients.length }})</span></h3>
              <el-table v-if="clients.length" :data="clients" size="small" @row-click="(row) => $router.push(`/clients/${row.id}`)">
                <el-table-column prop="label" label="Наименование" />
                <el-table-column prop="client_type" label="Тип" width="70">
                  <template #default="{ row }">{{ row.client_type === 'legal' ? 'ЮЛ' : 'ФЛ' }}</template>
                </el-table-column>
                <el-table-column width="100">
                  <template #default="{ row }">
                    <el-button type="primary" link @click.stop="$router.push(`/clients/${row.id}`)">Открыть</el-button>
                  </template>
                </el-table-column>
              </el-table>
              <el-empty v-else description="Нет совпадений" />
            </el-col>
            <el-col :span="12">
              <h3 class="block-title">Дела <span class="cnt">({{ cases.length }})</span></h3>
              <el-table v-if="cases.length" :data="cases" size="small" @row-click="(row) => $router.push(`/cases/${row.id}`)">
                <el-table-column prop="number" label="№" width="110" />
                <el-table-column prop="title" label="Название" />
                <el-table-column label="Статус" width="140">
                  <template #default="{ row }">{{ caseStatusLabel(row.status) }}</template>
                </el-table-column>
                <el-table-column width="100">
                  <template #default="{ row }">
                    <el-button type="primary" link @click.stop="$router.push(`/cases/${row.id}`)">Открыть</el-button>
                  </template>
                </el-table-column>
              </el-table>
              <el-empty v-else description="Нет совпадений" />
            </el-col>
          </el-row>
        </template>
        <el-empty v-else-if="searched" description="Введите не менее 2 символов" />
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import http from '@/api/http'
import { caseStatusLabel } from '@/i18n/ru'

const route = useRoute()
const router = useRouter()
const q = ref(String(route.query.q || ''))
const loading = ref(false)
const clients = ref([])
const cases = ref([])
const searched = ref(false)

async function run() {
  const s = q.value.trim()
  if (s.length < 2) {
    clients.value = []
    cases.value = []
    searched.value = true
    return
  }
  loading.value = true
  searched.value = true
  try {
    router.replace({ query: { q: s } })
    const { data } = await http.get('/api/search', { params: { q: s, limit: 30 } })
    clients.value = data.clients || []
    cases.value = data.cases || []
  } finally {
    loading.value = false
  }
}

function clear() {
  clients.value = []
  cases.value = []
  searched.value = false
  router.replace({ query: {} })
}

watch(
  () => route.query.q,
  (v) => {
    q.value = String(v || '')
    if (q.value.trim().length >= 2) run()
  }
)

onMounted(() => {
  if (q.value.trim().length >= 2) run()
})
</script>

<style scoped>
.page-head {
  margin-bottom: 18px;
}
.page-title {
  margin: 0 0 6px;
  font-size: 22px;
  font-weight: 700;
  letter-spacing: -0.02em;
}
.page-lead {
  margin: 0;
  font-size: 14px;
  color: var(--app-text-muted, #5c6b7a);
  max-width: 48rem;
  line-height: 1.45;
}
.body {
  margin-top: 20px;
  min-height: 200px;
}
.block-title {
  margin: 0 0 12px;
  font-size: 15px;
  font-weight: 600;
}
.cnt {
  font-weight: 400;
  color: var(--app-text-muted, #5c6b7a);
  font-size: 13px;
}
</style>
