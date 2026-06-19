<template>
  <!-- Палитра: Ctrl+K / ⌘K -->
  <el-dialog
    v-model="paletteOpen"
    title="Поиск"
    width="560px"
    class="palette-dlg"
    append-to-body
    destroy-on-close
    @opened="focusSearch"
    @closed="query = ''"
  >
    <el-input
      ref="inputRef"
      v-model="query"
      placeholder="Клиенты, дела, почта, ИНН, номер дела…"
      size="large"
      clearable
      @input="onQueryInput"
    >
      <template #prefix>
        <el-icon><Search /></el-icon>
      </template>
    </el-input>
    <div v-loading="loading" class="results">
      <template v-if="query.trim().length >= 2">
        <div v-if="clients.length" class="group">
          <div class="group-title">Клиенты</div>
          <div
            v-for="c in clients"
            :key="'c-' + c.id"
            class="hit"
            @click="goClient(c.id)"
          >
            <span class="hit-main">{{ c.label }}</span>
            <el-tag size="small" type="info">{{ c.client_type === 'legal' ? 'ЮЛ' : 'ФЛ' }}</el-tag>
          </div>
        </div>
        <div v-if="cases.length" class="group">
          <div class="group-title">Дела</div>
          <div
            v-for="k in cases"
            :key="'k-' + k.id"
            class="hit"
            @click="goCase(k.id)"
          >
            <span class="hit-num">{{ k.number }}</span>
            <span class="hit-main">{{ k.title }}</span>
            <el-tag size="small">{{ caseStatusLabel(k.status) }}</el-tag>
          </div>
        </div>
        <el-empty v-if="!loading && !clients.length && !cases.length" description="Ничего не найдено" />
      </template>
      <p v-else class="hint">Введите минимум 2 символа. Полный поиск — в разделе «Поиск» в меню.</p>
    </div>
    <template #footer>
      <span class="footer-hint"><kbd>Esc</kbd> закрыть · <kbd>Ctrl</kbd>+<kbd>K</kbd> снова</span>
    </template>
  </el-dialog>

  <el-dialog v-model="helpOpen" title="Горячие клавиши" width="420px" append-to-body>
    <ul class="keys">
      <li><kbd>Ctrl</kbd> + <kbd>K</kbd> или <kbd>⌘</kbd> + <kbd>K</kbd> — быстрый поиск по системе</li>
      <li><kbd>?</kbd> — эта подсказка</li>
      <li><kbd>Esc</kbd> — закрыть диалог</li>
    </ul>
    <p class="muted">Работает, когда фокус не в поле ввода (кроме палитры поиска).</p>
  </el-dialog>
</template>

<script setup>
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { Search } from '@element-plus/icons-vue'
import http from '@/api/http'
import { caseStatusLabel } from '@/i18n/ru'

const router = useRouter()
const paletteOpen = ref(false)
const helpOpen = ref(false)
const query = ref('')
const loading = ref(false)
const clients = ref([])
const cases = ref([])
const inputRef = ref(null)
let debounceTimer

function focusSearch() {
  nextTick(() => inputRef.value?.focus?.())
}

function onQueryInput() {
  clearTimeout(debounceTimer)
  const q = query.value.trim()
  if (q.length < 2) {
    clients.value = []
    cases.value = []
    return
  }
  debounceTimer = setTimeout(runSearch, 240)
}

async function runSearch() {
  const q = query.value.trim()
  if (q.length < 2) return
  loading.value = true
  try {
    const { data } = await http.get('/api/search', { params: { q, limit: 15 } })
    clients.value = data.clients || []
    cases.value = data.cases || []
  } catch {
    clients.value = []
    cases.value = []
  } finally {
    loading.value = false
  }
}

function goClient(id) {
  paletteOpen.value = false
  router.push(`/clients/${id}`)
}

function goCase(id) {
  paletteOpen.value = false
  router.push(`/cases/${id}`)
}

function openPalette() {
  paletteOpen.value = true
  nextTick(() => focusSearch())
}

function isTypingTarget(el) {
  if (!el || !el.tagName) return false
  const t = el.tagName
  if (t === 'INPUT' || t === 'TEXTAREA' || t === 'SELECT') return true
  return el.isContentEditable
}

function onGlobalKeydown(e) {
  const meta = e.ctrlKey || e.metaKey
  if (meta && (e.key === 'k' || e.key === 'K')) {
    e.preventDefault()
    if (paletteOpen.value) {
      paletteOpen.value = false
    } else {
      openPalette()
    }
    return
  }
  if (e.key === '?' && !isTypingTarget(e.target) && !paletteOpen.value) {
    e.preventDefault()
    helpOpen.value = true
  }
}

onMounted(() => window.addEventListener('keydown', onGlobalKeydown))
onUnmounted(() => window.removeEventListener('keydown', onGlobalKeydown))

defineExpose({ openPalette })
</script>

<style scoped>
.results {
  min-height: 120px;
  margin-top: 14px;
}
.group-title {
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--app-text-muted, #5c6b7a);
  margin: 12px 0 6px;
}
.hit {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 8px;
  cursor: pointer;
  border: 1px solid transparent;
}
.hit:hover {
  background: rgba(44, 82, 130, 0.08);
  border-color: rgba(44, 82, 130, 0.12);
}
.hit-main {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 14px;
}
.hit-num {
  font-weight: 600;
  color: var(--app-accent, #2c5282);
  font-size: 13px;
}
.hint {
  font-size: 13px;
  color: var(--app-text-muted, #5c6b7a);
  margin: 8px 0 0;
}
.footer-hint {
  font-size: 12px;
  color: var(--app-text-muted, #5c6b7a);
}
kbd {
  font-family: ui-monospace, monospace;
  font-size: 11px;
  padding: 2px 6px;
  border-radius: 4px;
  background: #eef1f6;
  border: 1px solid #d0d7e0;
}
.keys {
  margin: 0;
  padding-left: 18px;
  line-height: 1.8;
  font-size: 14px;
}
.muted {
  font-size: 12px;
  color: var(--app-text-muted, #5c6b7a);
  margin-top: 12px;
}
</style>

<style>
.palette-dlg .el-dialog__body {
  padding-top: 8px;
}
</style>
