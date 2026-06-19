<template>
  <div>
    <div class="page-head">
      <h1 class="page-title">Профиль</h1>
      <p class="page-lead">Данные учётной записи и смена пароля.</p>
    </div>

    <el-row :gutter="20">
      <el-col :span="10">
        <el-card class="app-page-card" shadow="never">
          <template #header>Учётная запись</template>
          <div v-if="me" class="kv">
            <div class="k">ФИО</div>
            <div>{{ me.full_name }}</div>
            <div class="k">Электронная почта</div>
            <div>{{ me.email }}</div>
            <div class="k">Телефон</div>
            <div>{{ me.phone || '—' }}</div>
            <div class="k">Роль</div>
            <div>{{ roleLabel(me.role) }}</div>
          </div>
          <el-button class="mt" @click="refresh">Обновить</el-button>
        </el-card>
      </el-col>
      <el-col :span="14">
        <el-card class="app-page-card" shadow="never">
          <template #header>Смена пароля</template>
          <el-form label-position="top" @submit.prevent="savePw">
            <el-form-item label="Текущий пароль">
              <el-input v-model="pw.old" type="password" show-password autocomplete="current-password" />
            </el-form-item>
            <el-form-item label="Новый пароль (не менее 8 символов)">
              <el-input v-model="pw.new1" type="password" show-password autocomplete="new-password" />
            </el-form-item>
            <el-form-item label="Повтор нового пароля">
              <el-input v-model="pw.new2" type="password" show-password autocomplete="new-password" />
            </el-form-item>
            <el-button type="primary" native-type="submit" :loading="saving">Сохранить пароль</el-button>
            <el-alert v-if="pwErr" :title="pwErr" type="error" class="mt" :closable="false" />
            <el-alert v-if="pwOk" title="Пароль обновлён" type="success" class="mt" :closable="false" />
          </el-form>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import http from '@/api/http'
import { ElMessage } from 'element-plus'
import { roleLabel, apiErrorLabel } from '@/i18n/ru'

const me = ref(null)
const pw = reactive({ old: '', new1: '', new2: '' })
const saving = ref(false)
const pwErr = ref('')
const pwOk = ref(false)

async function refresh() {
  const { data } = await http.get('/api/me')
  me.value = data
}

async function savePw() {
  pwErr.value = ''
  pwOk.value = false
  if (pw.new1.length < 8) {
    pwErr.value = 'Новый пароль слишком короткий'
    return
  }
  if (pw.new1 !== pw.new2) {
    pwErr.value = 'Повтор пароля не совпадает'
    return
  }
  saving.value = true
  try {
    await http.put('/api/me/password', { old_password: pw.old, new_password: pw.new1 })
    pw.old = ''
    pw.new1 = ''
    pw.new2 = ''
    pwOk.value = true
    ElMessage.success('Пароль изменён')
  } catch (e) {
    const err = e.response?.data?.error
    pwErr.value = apiErrorLabel(err, 'Не удалось сменить пароль')
  } finally {
    saving.value = false
  }
}

onMounted(refresh)
</script>

<style scoped>
.page-head {
  margin-bottom: 18px;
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
.kv {
  display: grid;
  grid-template-columns: 100px 1fr;
  gap: 10px 16px;
  font-size: 14px;
}
.k {
  color: var(--app-text-muted, #5c6b7a);
  font-size: 13px;
}
.mt {
  margin-top: 16px;
}
</style>
