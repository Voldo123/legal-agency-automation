<template>
  <el-menu
    :default-active="active"
    router
    background-color="transparent"
    text-color="var(--aside-text, #c5d0dc)"
    active-text-color="var(--aside-text, #e4e4e7)"
    class="menu"
  >
    <div class="logo">
      <span class="logo-title">ЮрАгент</span>
      <span class="logo-sub">учёт и документы</span>
    </div>
    <el-menu-item index="/dashboard">
      <el-icon><Odometer /></el-icon>
      <span>Главная панель</span>
    </el-menu-item>
    <el-menu-item index="/clients">
      <el-icon><User /></el-icon>
      <span>Клиенты</span>
    </el-menu-item>
    <el-menu-item index="/cases">
      <el-icon><Folder /></el-icon>
      <span>Дела</span>
    </el-menu-item>
    <el-menu-item index="/search">
      <el-icon><Search /></el-icon>
      <span>Поиск</span>
    </el-menu-item>
    <el-menu-item index="/notifications">
      <el-icon><Bell /></el-icon>
      <span>Уведомления</span>
    </el-menu-item>
    <el-menu-item index="/profile">
      <el-icon><Setting /></el-icon>
      <span>Профиль</span>
    </el-menu-item>

    <template v-if="auth.isAdmin">
      <div class="sub-title">Администрирование</div>
      <el-menu-item index="/admin/users">
        <el-icon><Avatar /></el-icon>
        <span>Сотрудники</span>
      </el-menu-item>
      <el-menu-item index="/admin/templates">
        <el-icon><Document /></el-icon>
        <span>Шаблоны</span>
      </el-menu-item>
      <el-menu-item index="/admin/audit">
        <el-icon><List /></el-icon>
        <span>Журнал действий</span>
      </el-menu-item>
      <el-menu-item index="/admin/pdf-pipeline">
        <el-icon><Printer /></el-icon>
        <span>Документы и очереди</span>
      </el-menu-item>
    </template>
  </el-menu>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { Odometer, User, Folder, Avatar, Document, List, Printer, Search, Bell, Setting } from '@element-plus/icons-vue'

const route = useRoute()
const auth = useAuthStore()

const active = computed(() => {
  const p = route.path
  if (p.startsWith('/admin')) return p
  if (p.startsWith('/clients/')) return '/clients'
  if (p.startsWith('/cases/')) return '/cases'
  if (p === '/search' || p === '/notifications' || p === '/profile') return p
  return p
})
</script>

<style scoped>
.menu {
  border-right: none;
  padding-top: 8px;
  --el-menu-hover-bg-color: var(--aside-menu-hover-bg, rgba(255, 255, 255, 0.06));
  --el-menu-active-color: var(--aside-text, #e4e4e7);
}
.menu :deep(.el-menu-item) {
  border-radius: 8px;
  margin: 2px 10px;
  height: 44px;
}
.menu :deep(.el-menu-item.is-active) {
  background: var(--aside-menu-active-bg);
  box-shadow: inset 3px 0 0 0 var(--aside-menu-active-bar, #60a5fa);
}
.logo {
  padding: 18px 16px 20px;
  border-bottom: 1px solid var(--aside-border, rgba(255, 255, 255, 0.06));
  margin-bottom: 8px;
}
.logo-title {
  display: block;
  font-weight: 700;
  font-size: 15px;
  letter-spacing: 0.04em;
  color: #fff;
}
.logo-sub {
  display: block;
  margin-top: 4px;
  font-size: 11px;
  color: var(--aside-muted, #7a8b9a);
  letter-spacing: 0.02em;
}
.sub-title {
  padding: 16px 16px 8px;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
  color: var(--aside-muted, #7a8b9a);
  text-transform: uppercase;
}
</style>
