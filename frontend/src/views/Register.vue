<template>
  <div class="wrap">
    <div class="panel">
      <el-card class="card" shadow="never">
        <h1 class="title">Регистрация сотрудника</h1>
        <p class="subtitle">Самостоятельная регистрация юриста по корпоративной почте</p>

        <el-steps :active="step" finish-status="success" align-center class="steps">
          <el-step title="Данные" />
          <el-step title="Почта" />
          <el-step title="Ожидание" />
        </el-steps>

        <el-form v-if="step === 0" :model="form" label-position="top" @submit.prevent="submitRegister">
          <el-form-item label="ФИО" required>
            <el-input v-model="form.full_name" size="large" />
          </el-form-item>
          <el-form-item label="Электронная почта" required>
            <el-input v-model="form.email" type="email" autocomplete="username" size="large" />
          </el-form-item>
          <el-form-item label="Телефон">
            <el-input v-model="form.phone" size="large" />
          </el-form-item>
          <el-form-item label="Пароль (не короче 8 символов)" required>
            <el-input v-model="form.password" type="password" show-password size="large" />
          </el-form-item>
          <el-form-item label="Повтор пароля" required>
            <el-input v-model="form.password2" type="password" show-password size="large" />
          </el-form-item>
          <el-button type="primary" native-type="submit" :loading="loading" class="w" size="large">
            Отправить код на почту
          </el-button>
        </el-form>

        <el-form v-else-if="step === 1" label-position="top" @submit.prevent="submitVerify">
          <p class="hint">На адрес <strong>{{ form.email }}</strong> отправлен код из 6 цифр.</p>
          <el-form-item label="Код подтверждения">
            <el-input v-model="code" maxlength="6" size="large" placeholder="000000" />
          </el-form-item>
          <el-button type="primary" native-type="submit" :loading="loading" class="w" size="large">
            Подтвердить почту
          </el-button>
        </el-form>

        <el-result v-else icon="success" title="Почта подтверждена">
          <template #sub-title>
            Администратор проверит, что вы действительно работаете в организации. После одобрения вы получите роль
            «Наблюдатель», затем администратор может назначить роль «Юрист».
          </template>
          <template #extra>
            <el-button type="primary" @click="$router.push('/login')">Перейти ко входу</el-button>
          </template>
        </el-result>

        <el-alert v-if="err" :title="err" type="error" class="mt" :closable="false" show-icon />
        <p v-if="step < 2" class="foot-link">
          Уже есть учётная запись?
          <router-link to="/login">Войти</router-link>
        </p>
      </el-card>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import http from '@/api/http'
import { apiErrorLabel } from '@/i18n/ru'

const step = ref(0)
const loading = ref(false)
const err = ref('')
const code = ref('')
const form = reactive({
  email: '',
  password: '',
  password2: '',
  full_name: '',
  phone: '',
})

function apiErr(e, fallback) {
  const d = e?.response?.data
  if (typeof d?.message === 'string' && d.message.trim()) return d.message.trim()
  if (d?.error) return apiErrorLabel(d.error, fallback)
  return fallback
}

async function submitRegister() {
  err.value = ''
  if (!form.full_name.trim() || !form.email.trim()) {
    err.value = 'Укажите ФИО и почту'
    return
  }
  if (form.password.length < 8) {
    err.value = 'Пароль не короче 8 символов'
    return
  }
  if (form.password !== form.password2) {
    err.value = 'Пароли не совпадают'
    return
  }
  loading.value = true
  try {
    await http.post('/api/auth/register', {
      email: form.email.trim(),
      password: form.password,
      full_name: form.full_name.trim(),
      phone: form.phone.trim(),
    })
    step.value = 1
  } catch (e) {
    err.value = apiErr(e, 'Не удалось отправить заявку')
  } finally {
    loading.value = false
  }
}

async function submitVerify() {
  err.value = ''
  if (code.value.trim().length < 4) {
    err.value = 'Введите код из письма'
    return
  }
  loading.value = true
  try {
    await http.post('/api/auth/verify-email', {
      email: form.email.trim().toLowerCase(),
      code: code.value.trim(),
    })
    step.value = 2
  } catch (e) {
    err.value = apiErr(e, 'Неверный код')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.wrap {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  background: var(--app-bg-subtle, #e8ecf2);
}
.panel {
  width: 100%;
  max-width: 480px;
}
.card :deep(.el-card__body) {
  padding: 28px;
}
.title {
  margin: 0 0 6px;
  font-size: 22px;
  font-weight: 700;
}
.subtitle {
  margin: 0 0 20px;
  font-size: 13px;
  color: var(--app-text-muted);
}
.steps {
  margin-bottom: 24px;
}
.w {
  width: 100%;
}
.mt {
  margin-top: 16px;
}
.hint {
  margin: 0 0 16px;
  font-size: 14px;
  color: var(--app-text-muted);
}
.foot-link {
  margin-top: 20px;
  text-align: center;
  font-size: 13px;
  color: var(--app-text-muted);
}
</style>
