<template>
  <div>
    <template v-if="auth.isObserver">
      <div class="page-head">
        <h2 class="page-title">Главная панель</h2>
        <p class="page-lead">Режим наблюдателя: все дела и клиенты — только просмотр.</p>
      </div>
      <el-row :gutter="12" class="row quick">
        <el-col :xs="24" :sm="8">
          <el-card shadow="never" class="app-page-card quick-card" @click="$router.push('/search')">
            <div class="qc-title">Поиск</div>
            <div class="qc-desc">Клиенты и дела по строке</div>
          </el-card>
        </el-col>
        <el-col :xs="24" :sm="8">
          <el-card shadow="never" class="app-page-card quick-card" @click="$router.push('/clients')">
            <div class="qc-title">Клиенты</div>
            <div class="qc-desc">Список и карточки</div>
          </el-card>
        </el-col>
        <el-col :xs="24" :sm="8">
          <el-card shadow="never" class="app-page-card quick-card" @click="$router.push('/cases')">
            <div class="qc-title">Дела</div>
            <div class="qc-desc">Реестр дел</div>
          </el-card>
        </el-col>
      </el-row>
      <el-row :gutter="16" class="row">
        <el-col :span="24">
          <el-card class="app-page-card" shadow="never">
            <template #header>Заседания (7 дней) — все дела</template>
            <el-timeline v-if="hearings.length">
              <el-timeline-item
                v-for="(h, i) in hearings"
                :key="`${h.case_id}-${h.hearing_date}-${i}`"
                :timestamp="formatHearing(h.hearing_date)"
              >
                <el-link type="primary" @click="$router.push(`/cases/${h.case_id}`)">
                  {{ h.case_number }} — {{ h.court || 'суд' }}
                </el-link>
              </el-timeline-item>
            </el-timeline>
            <el-empty v-else description="Нет заседаний на ближайшую неделю" />
          </el-card>
        </el-col>
      </el-row>
    </template>
    <div v-else v-loading="loading">
      <div class="page-head">
        <h2 class="page-title">Главная панель</h2>
        <p class="page-lead">Сводка по вашим делам и ближайшим заседаниям</p>
      </div>
      <el-row :gutter="12" class="row quick">
        <el-col :xs="24" :sm="6">
          <el-card shadow="never" class="app-page-card quick-card" @click="$router.push('/search')">
            <div class="qc-title">Поиск</div>
            <div class="qc-desc">Быстрый поиск по доступным данным</div>
          </el-card>
        </el-col>
        <el-col :xs="24" :sm="6">
          <el-card shadow="never" class="app-page-card quick-card" @click="$router.push('/cases/new')">
            <div class="qc-title">Новое дело</div>
            <div class="qc-desc">Мастер создания</div>
          </el-card>
        </el-col>
        <el-col :xs="24" :sm="6">
          <el-card shadow="never" class="app-page-card quick-card" @click="$router.push('/notifications')">
            <div class="qc-title">Уведомления</div>
            <div class="qc-desc">Центр сообщений</div>
          </el-card>
        </el-col>
        <el-col :xs="24" :sm="6">
          <el-card shadow="never" class="app-page-card quick-card" @click="$router.push('/profile')">
            <div class="qc-title">Профиль</div>
            <div class="qc-desc">Пароль и данные</div>
          </el-card>
        </el-col>
      </el-row>
      <el-row :gutter="16" class="row">
        <el-col :span="8">
          <el-card shadow="never" class="app-page-card stat-card stat-card--a">
            <div class="stat-label">Активных дел</div>
            <div class="stat-val">{{ stats.active_cases }}</div>
          </el-card>
        </el-col>
        <el-col :span="8">
          <el-card shadow="never" class="app-page-card stat-card stat-card--b">
            <div class="stat-label">В суде</div>
            <div class="stat-val">{{ stats.court_cases }}</div>
          </el-card>
        </el-col>
        <el-col :span="8">
          <el-card shadow="never" class="app-page-card stat-card stat-card--warn">
            <div class="stat-label">Срок ≤ 3 дн. (заседания)</div>
            <div class="stat-val danger">{{ stats.upcoming_deadlines }}</div>
          </el-card>
        </el-col>
      </el-row>

      <el-row :gutter="16" class="row">
        <el-col :span="14">
          <el-card class="app-page-card" shadow="never">
            <template #header>Мои дела</template>
            <el-table :data="cases" size="small" @row-click="goCase">
            <el-table-column prop="number" label="№" width="110" />
            <el-table-column prop="client" label="Клиент" />
            <el-table-column prop="status" label="Статус" width="130">
              <template #default="{ row }">
                <el-tag :type="statusType(row.status)" size="small">{{ caseStatusLabel(row.status) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="Последнее событие" min-width="160">
              <template #default="{ row }">
                {{ row.last_event }}{{ row.last_event_type ? ` · ${row.last_event_type}` : '' }}
              </template>
            </el-table-column>
            <el-table-column label="" width="100">
              <template #default="{ row }">
                <el-button type="primary" link @click.stop="goCase(row)">Перейти</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
      <el-col :span="10">
        <el-card class="app-page-card" shadow="never">
          <template #header>Заседания (7 дней)</template>
          <el-timeline v-if="hearings.length">
            <el-timeline-item
              v-for="(h, i) in hearings"
              :key="`${h.case_id}-${h.hearing_date}-${i}`"
              :timestamp="formatHearing(h.hearing_date)"
            >
              <el-link type="primary" @click="$router.push(`/cases/${h.case_id}`)">
                {{ h.case_number }} — {{ h.court || 'суд' }}
              </el-link>
            </el-timeline-item>
          </el-timeline>
          <el-empty v-else description="Нет заседаний" />
        </el-card>
      </el-col>
    </el-row>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import http from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import { caseStatusLabel } from '@/i18n/ru'

const router = useRouter()
const auth = useAuthStore()
const loading = ref(true)
const stats = reactive({ active_cases: 0, court_cases: 0, upcoming_deadlines: 0 })
const cases = ref([])
const hearings = ref([])

function statusType(s) {
  const m = { new: 'info', in_progress: '', court: 'warning', enforcement: 'warning', closed: 'success', archived: 'info' }
  return m[s] || 'info'
}

function goCase(row) {
  router.push(`/cases/${row.id}`)
}

function formatHearing(iso) {
  try {
    return new Date(iso).toLocaleString('ru-RU')
  } catch {
    return iso
  }
}

onMounted(async () => {
  if (auth.isObserver) {
    try {
      const { data } = await http.get('/api/dashboard/hearings')
      hearings.value = data.hearings || []
    } finally {
      loading.value = false
    }
    return
  }
  try {
    const [a, b, c] = await Promise.all([
      http.get('/api/dashboard/stats'),
      http.get('/api/dashboard/my-cases', { params: { limit: 15, offset: 0 } }),
      http.get('/api/dashboard/hearings'),
    ])
    Object.assign(stats, a.data)
    cases.value = b.data.cases || []
    hearings.value = c.data.hearings || []
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.page-head {
  margin-bottom: 20px;
}
.page-title {
  margin: 0 0 6px;
  font-size: 22px;
  font-weight: 700;
  letter-spacing: -0.02em;
  color: var(--app-text-strong);
}
.page-lead {
  margin: 0;
  font-size: 14px;
  color: var(--app-text-muted, #5c6b7a);
  max-width: 52rem;
  line-height: 1.45;
}
.row {
  margin-bottom: 16px;
}
.stat-card {
  border-top: 3px solid transparent;
}
.stat-card--a {
  border-top-color: var(--app-accent, #2c5282);
}
.stat-card--b {
  border-top-color: #5a6d7e;
}
.stat-card--warn {
  border-top-color: #b45309;
}
.empty-card {
  min-height: 240px;
}
.empty-inner {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 200px;
}
.stat-label {
  color: var(--app-text-muted, #5c6b7a);
  font-size: 13px;
  font-weight: 500;
}
.stat-val {
  font-size: 28px;
  font-weight: 700;
  margin-top: 8px;
  letter-spacing: -0.02em;
  color: var(--app-text-strong);
}
.stat-val.danger {
  color: var(--app-warning-text);
}
.quick {
  margin-bottom: 20px;
}
.quick-card {
  cursor: pointer;
  transition: transform 0.12s ease, box-shadow 0.12s ease;
}
.quick-card:hover {
  transform: translateY(-1px);
  box-shadow: var(--app-card-hover-shadow);
}
.qc-title {
  font-weight: 600;
  font-size: 15px;
  margin-bottom: 4px;
  color: var(--app-text-strong);
}
.qc-desc {
  font-size: 12px;
  color: var(--app-text-muted, #5c6b7a);
}
</style>
