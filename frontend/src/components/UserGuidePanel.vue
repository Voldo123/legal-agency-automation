<template>
  <el-dialog
    v-model="visible"
    :title="guide?.title || 'Руководство пользователя'"
    width="min(880px, 94vw)"
    class="guide-dialog"
    append-to-body
    destroy-on-close
  >
    <div v-if="guide" class="guide-shell">
      <header class="guide-header">
        <el-tag type="primary" effect="plain">{{ roleTitle }}</el-tag>
        <p class="guide-intro">{{ guide.intro }}</p>
        <el-tabs v-if="showRoleTabs" v-model="viewRole" class="role-tabs" @tab-change="scrollTop">
          <el-tab-pane label="Администратор" name="admin" />
          <el-tab-pane label="Юрист" name="lawyer" />
          <el-tab-pane label="Наблюдатель" name="observer" />
        </el-tabs>
      </header>

      <div class="guide-body">
        <nav class="guide-nav">
          <button
            v-for="sec in activeGuide.sections"
            :key="sec.id"
            type="button"
            class="nav-item"
            :class="{ active: activeSection === sec.id }"
            @click="scrollTo(sec.id)"
          >
            {{ sec.title }}
          </button>
        </nav>

        <div ref="contentRef" class="guide-content">
          <section
            v-for="sec in activeGuide.sections"
            :key="sec.id"
            :id="sectionDomId(sec.id)"
            class="guide-section"
          >
            <h3 class="section-title">{{ sec.title }}</h3>
            <template v-for="(block, i) in sec.blocks" :key="`${sec.id}-${i}`">
              <p v-if="block.type === 'p'" class="block-p">{{ block.text }}</p>
              <ul v-else-if="block.type === 'ul'" class="block-ul">
                <li v-for="(item, j) in block.items" :key="j">{{ item }}</li>
              </ul>
              <el-alert
                v-else-if="block.type === 'tip'"
                :title="block.text"
                type="info"
                :closable="false"
                show-icon
                class="block-tip"
              />
            </template>
          </section>
        </div>
      </div>
    </div>
  </el-dialog>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { userGuides, guideForRole, guideRoleTitle } from '@/data/user-guides'

const auth = useAuthStore()

const visible = ref(false)
const viewRole = ref('lawyer')
const activeSection = ref('')
const contentRef = ref(null)

const showRoleTabs = computed(() => auth.user?.role === 'admin')

const guide = computed(() => guideForRole(auth.user?.role ?? 'lawyer'))

const activeGuide = computed(() => {
  if (showRoleTabs.value && viewRole.value) {
    return userGuides[viewRole.value] ?? guide.value
  }
  return guide.value
})

const roleTitle = computed(() => guideRoleTitle(activeGuide.value.role))

function sectionDomId(id) {
  return `guide-sec-${id}`
}

function scrollTo(id) {
  activeSection.value = id
  const el = contentRef.value?.querySelector(`#${sectionDomId(id)}`)
  el?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function scrollTop() {
  activeSection.value = activeGuide.value.sections[0]?.id ?? ''
  contentRef.value?.scrollTo({ top: 0 })
}

function open() {
  const role = auth.user?.role ?? 'lawyer'
  viewRole.value = role
  activeSection.value = guideForRole(role).sections[0]?.id ?? ''
  visible.value = true
}

watch(visible, (v) => {
  if (v && !activeSection.value) {
    activeSection.value = activeGuide.value.sections[0]?.id ?? ''
  }
})

defineExpose({ open })
</script>

<style scoped>
.guide-shell {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-height: 420px;
}
.guide-header {
  padding-bottom: 4px;
  border-bottom: 1px solid var(--app-header-border, rgba(22, 36, 52, 0.08));
}
.guide-intro {
  margin: 10px 0 0;
  font-size: 14px;
  line-height: 1.55;
  color: var(--app-text-muted, #5c6b7a);
}
.role-tabs {
  margin-top: 8px;
}
.role-tabs :deep(.el-tabs__header) {
  margin-bottom: 0;
}
.guide-body {
  display: grid;
  grid-template-columns: 200px 1fr;
  gap: 16px;
  min-height: 360px;
}
.guide-nav {
  display: flex;
  flex-direction: column;
  gap: 4px;
  border-right: 1px solid var(--app-header-border, rgba(22, 36, 52, 0.08));
  padding-right: 10px;
  max-height: 480px;
  overflow: auto;
}
.nav-item {
  width: 100%;
  padding: 8px 10px;
  border: none;
  border-radius: 8px;
  background: transparent;
  text-align: left;
  font: inherit;
  font-size: 13px;
  color: inherit;
  cursor: pointer;
  line-height: 1.35;
}
.nav-item:hover {
  background: var(--el-fill-color-light);
}
.nav-item.active {
  background: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
  font-weight: 600;
}
.guide-content {
  max-height: 480px;
  overflow: auto;
  padding-right: 4px;
}
.guide-section {
  margin-bottom: 28px;
  scroll-margin-top: 8px;
}
.section-title {
  margin: 0 0 10px;
  font-size: 16px;
  font-weight: 700;
  color: var(--app-text-strong);
}
.block-p {
  margin: 0 0 10px;
  font-size: 14px;
  line-height: 1.55;
}
.block-ul {
  margin: 0 0 12px;
  padding-left: 1.25rem;
  font-size: 14px;
  line-height: 1.55;
}
.block-ul li {
  margin-bottom: 6px;
}
.block-tip {
  margin-bottom: 12px;
}
@media (max-width: 640px) {
  .guide-body {
    grid-template-columns: 1fr;
  }
  .guide-nav {
    flex-direction: row;
    flex-wrap: wrap;
    border-right: none;
    border-bottom: 1px solid var(--app-header-border, rgba(22, 36, 52, 0.08));
    padding-right: 0;
    padding-bottom: 10px;
    max-height: none;
  }
  .nav-item {
    width: auto;
    flex: 1 1 auto;
  }
}
</style>
