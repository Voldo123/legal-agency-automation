<template>
  <el-container class="layout">
    <el-aside width="230px" class="aside">
      <Sidebar />
    </el-aside>
    <el-container>
      <el-header class="header" height="56px">
        <div class="brand-wrap">
          <span class="brand-mark" aria-hidden="true" />
          <span class="brand">Юридическое агентство</span>
        </div>
        <div class="header-actions">
          <el-tooltip :content="theme.isDark ? 'Светлая тема' : 'Тёмная тема'" placement="bottom">
            <el-button circle plain type="primary" :icon="theme.isDark ? Sunny : Moon" @click="theme.toggle()" />
          </el-tooltip>
          <el-tooltip content="Быстрый поиск (Ctrl+K)" placement="bottom">
            <el-button circle plain type="primary" :icon="Search" @click="openPalette" />
          </el-tooltip>
          <el-tooltip content="Заметки" placement="bottom">
            <el-button circle plain type="primary" :icon="Notebook" @click="openNotes" />
          </el-tooltip>
          <el-tooltip content="Руководство пользователя" placement="bottom">
            <el-button circle plain type="primary" :icon="QuestionFilled" @click="openGuide" />
          </el-tooltip>
          <span v-if="auth.user" class="user-name">
            {{ auth.user.full_name }}
            <el-tag size="small" type="info" effect="plain" class="role-tag">{{ auth.roleLabel }}</el-tag>
          </span>
          <NotificationBell />
          <el-button type="primary" link @click="logout">Выход</el-button>
        </div>
      </el-header>
      <el-main class="main">
        <div class="main-inner">
          <GlobalShortcuts ref="gsRef" />
          <NotesPanel ref="notesRef" />
          <UserGuidePanel ref="guideRef" />
          <router-view v-slot="{ Component }">
            <transition name="fade" mode="out-in">
              <component :is="Component" />
            </transition>
          </router-view>
        </div>
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { ref } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useThemeStore } from '@/stores/theme'
import Sidebar from '@/components/Sidebar.vue'
import NotificationBell from '@/components/NotificationBell.vue'
import GlobalShortcuts from '@/components/GlobalShortcuts.vue'
import NotesPanel from '@/components/NotesPanel.vue'
import UserGuidePanel from '@/components/UserGuidePanel.vue'
import { useRouter } from 'vue-router'
import { Search, Moon, Sunny, Notebook, QuestionFilled } from '@element-plus/icons-vue'

const auth = useAuthStore()
const theme = useThemeStore()
const router = useRouter()
const gsRef = ref(null)
const notesRef = ref(null)
const guideRef = ref(null)

function openPalette() {
  gsRef.value?.openPalette?.()
}

function openNotes() {
  notesRef.value?.open?.()
}

function openGuide() {
  guideRef.value?.open?.()
}

async function logout() {
  await auth.logout()
  router.push('/login')
}
</script>

<style scoped>
.layout {
  min-height: 100vh;
}
.aside {
  background: linear-gradient(180deg, var(--aside-bg-top, #1a2736) 0%, var(--aside-bg-bottom, #121c28) 100%);
  color: #fff;
  border-right: 1px solid var(--aside-border, rgba(255, 255, 255, 0.06));
}
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: var(--layout-header-bg, rgba(255, 255, 255, 0.92));
  backdrop-filter: blur(var(--layout-header-blur, 12px));
  -webkit-backdrop-filter: blur(var(--layout-header-blur, 12px));
  border-bottom: 1px solid var(--app-header-border, rgba(22, 36, 52, 0.06));
  box-shadow: var(--layout-header-shadow-inset, inset 0 -1px 0 rgba(15, 23, 42, 0.06));
}
.brand-wrap {
  display: flex;
  align-items: center;
  gap: 12px;
}
.brand-mark {
  width: 4px;
  height: 22px;
  border-radius: 2px;
  background: linear-gradient(180deg, var(--app-accent-soft, #3d6a9e), var(--app-accent, #2c5282));
}
.brand {
  font-weight: 600;
  font-size: 16px;
  letter-spacing: -0.02em;
  color: var(--layout-brand-color, #1c2834);
}
.header-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}
.user-name {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: var(--layout-user-name-color, var(--app-text-muted, #5c6b7a));
  font-size: 13px;
  max-width: 280px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.role-tag {
  flex-shrink: 0;
}
.main {
  min-width: 0;
  min-height: calc(100vh - 56px);
  background: transparent;
}
.main-inner {
  max-width: 1280px;
  margin: 0 auto;
  padding: 20px 22px 28px;
}
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.15s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
