<template>
  <div class="wrap">
    <div class="theme-corner">
      <el-tooltip :content="theme.isDark ? 'Светлая тема' : 'Тёмная тема'" placement="left">
        <el-button circle plain type="primary" :icon="theme.isDark ? Sunny : Moon" @click="theme.toggle()" />
      </el-tooltip>
    </div>
    <div class="panel">
      <div class="panel-accent" aria-hidden="true" />
      <el-card class="card" shadow="never">
        <h1 class="title">Вход в систему</h1>
        <p class="subtitle">Введите корпоративную почту и пароль</p>
        <el-form :model="form" label-position="top" @submit.prevent="submit">
          <el-form-item label="Электронная почта">
            <el-input v-model="form.email" type="email" autocomplete="username" size="large" />
          </el-form-item>
          <el-form-item label="Пароль">
            <el-input
              v-model="form.password"
              type="password"
              show-password
              autocomplete="current-password"
              size="large"
            />
          </el-form-item>
          <el-button type="primary" native-type="submit" :loading="loading" class="w" size="large">Войти</el-button>
          <el-alert v-if="err" :title="err" type="error" class="mt" :closable="false" show-icon />
        </el-form>
        <p class="register-link">
          Новый сотрудник?
          <router-link to="/register">Зарегистрироваться</router-link>
        </p>
      </el-card>
      <p class="foot">Доступ только для сотрудников организации</p>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useThemeStore } from '@/stores/theme'
import { Moon, Sunny } from '@element-plus/icons-vue'
import { apiErrorLabel } from '@/i18n/ru'

const router = useRouter()
const theme = useThemeStore()
const route = useRoute()
const auth = useAuthStore()

const form = reactive({ email: '', password: '' })
const loading = ref(false)
const err = ref('')

async function submit() {
  err.value = ''
  loading.value = true
  try {
    await auth.login(form.email, form.password)
    const r = route.query.redirect || '/dashboard'
    router.push(typeof r === 'string' ? r : '/dashboard')
  } catch (e) {
    const d = e.response?.data
    if (e.response?.status === 429 || d?.error === 'rate_limited') {
      err.value = 'Слишком много попыток входа. Подождите около минуты и попробуйте снова.'
    } else if (e.response?.status === 403) {
      err.value =
        'Сайт открыт с другого адреса. Попробуйте http://localhost:5173 или http://127.0.0.1:5173'
    } else {
      err.value =
        d?.message ||
        (d?.error ? apiErrorLabel(d.error, null) : null) ||
        'Неверная почта или пароль'
    }
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.wrap {
  position: relative;
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  background: var(--app-bg-subtle, #e8ecf2);
}
.theme-corner {
  position: absolute;
  top: 16px;
  right: 16px;
  z-index: 2;
}
.panel {
  position: relative;
  width: 100%;
  max-width: 420px;
}
.panel-accent {
  position: absolute;
  inset: -1px;
  border-radius: 14px;
  background: var(--login-panel-glow);
  z-index: 0;
  filter: blur(0.5px);
}
.card {
  position: relative;
  z-index: 1;
  border-radius: 12px;
  border: 1px solid var(--app-border, rgba(22, 36, 52, 0.08));
  box-shadow: 0 20px 48px rgba(15, 23, 42, 0.1), 0 4px 12px rgba(15, 23, 42, 0.04);
}
.card :deep(.el-card__body) {
  padding: 28px 28px 24px;
}
.title {
  margin: 0 0 6px;
  font-size: 22px;
  font-weight: 700;
  letter-spacing: -0.03em;
  color: var(--app-text-strong, #1c2834);
}
.subtitle {
  margin: 0 0 22px;
  font-size: 13px;
  color: var(--app-text-muted, #5c6b7a);
}
.w {
  width: 100%;
  margin-top: 4px;
}
.mt {
  margin-top: 16px;
}
.register-link {
  margin-top: 18px;
  text-align: center;
  font-size: 13px;
  color: var(--app-text-muted, #5c6b7a);
}
.foot {
  position: relative;
  z-index: 1;
  margin: 16px 0 0;
  text-align: center;
  font-size: 12px;
  color: var(--app-text-muted, #5c6b7a);
}
</style>
