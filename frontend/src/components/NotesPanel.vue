<template>
  <el-dialog
    v-model="visible"
    title="Заметки"
    width="min(820px, 92vw)"
    class="notes-dialog"
    :close-on-click-modal="false"
    destroy-on-close
    @open="onOpen"
  >
    <div class="notes-layout">
      <aside class="notes-list">
        <el-button type="primary" plain class="new-btn" :icon="Plus" @click="createNote">
          Новая заметка
        </el-button>
        <div v-if="!notesStore.notes.length" class="empty">Нет заметок</div>
        <button
          v-for="note in notesStore.notes"
          :key="note.id"
          type="button"
          class="note-item"
          :class="{ active: note.id === activeId }"
          @click="selectNote(note.id)"
        >
          <span class="note-item-title">{{ note.title || 'Без названия' }}</span>
          <span class="note-item-date">{{ formatDate(note.updatedAt) }}</span>
        </button>
      </aside>

      <section v-if="activeNote" class="notes-editor">
        <el-input
          v-model="draftTitle"
          class="title-input"
          placeholder="Заголовок"
          maxlength="120"
          show-word-limit
          @blur="saveDraft"
        />
        <el-input
          v-model="draftContent"
          type="textarea"
          class="content-input"
          placeholder="Текст заметки…"
          :autosize="{ minRows: 14, maxRows: 22 }"
          @blur="saveDraft"
        />
        <div class="editor-actions">
          <span class="hint">Сохраняется в браузере на этом компьютере</span>
          <el-popconfirm
            title="Удалить эту заметку?"
            confirm-button-text="Удалить"
            cancel-button-text="Отмена"
            @confirm="removeActive"
          >
            <template #reference>
              <el-button type="danger" plain :icon="Delete">Удалить</el-button>
            </template>
          </el-popconfirm>
        </div>
      </section>

      <section v-else class="notes-empty-editor">
        <p>Выберите заметку слева или создайте новую.</p>
      </section>
    </div>
  </el-dialog>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { Plus, Delete } from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import { useNotesStore } from '@/stores/notes'

const auth = useAuthStore()
const notesStore = useNotesStore()

const visible = ref(false)
const activeId = ref(null)
const draftTitle = ref('')
const draftContent = ref('')

const userKey = computed(() => auth.user?.id ?? auth.user?.email ?? 'guest')

const activeNote = computed(() => notesStore.notes.find((n) => n.id === activeId.value) ?? null)

function formatDate(ts) {
  if (!ts) return ''
  return new Date(ts).toLocaleString('ru-RU', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function syncDraftFromActive() {
  const n = activeNote.value
  draftTitle.value = n?.title ?? ''
  draftContent.value = n?.content ?? ''
}

function saveDraft() {
  if (!activeId.value) return
  notesStore.updateNote(userKey.value, activeId.value, {
    title: draftTitle.value.trim() || 'Без названия',
    content: draftContent.value,
  })
}

function selectNote(id) {
  saveDraft()
  activeId.value = id
  syncDraftFromActive()
}

function createNote() {
  saveDraft()
  const note = notesStore.addNote(userKey.value)
  activeId.value = note.id
  syncDraftFromActive()
}

function removeActive() {
  if (!activeId.value) return
  const idx = notesStore.notes.findIndex((n) => n.id === activeId.value)
  notesStore.deleteNote(userKey.value, activeId.value)
  const next = notesStore.notes[idx] ?? notesStore.notes[idx - 1] ?? null
  activeId.value = next?.id ?? null
  syncDraftFromActive()
}

function onOpen() {
  notesStore.load(userKey.value)
  if (!activeId.value && notesStore.notes.length) {
    activeId.value = notesStore.notes[0].id
  }
  syncDraftFromActive()
}

function open() {
  visible.value = true
}

watch(userKey, (id) => {
  notesStore.load(id)
  activeId.value = notesStore.notes[0]?.id ?? null
  syncDraftFromActive()
})

watch(visible, (v) => {
  if (!v) saveDraft()
})

defineExpose({ open })
</script>

<style scoped>
.notes-layout {
  display: grid;
  grid-template-columns: 220px 1fr;
  gap: 16px;
  min-height: 420px;
}
.notes-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  border-right: 1px solid var(--app-header-border, rgba(22, 36, 52, 0.08));
  padding-right: 12px;
  max-height: 480px;
  overflow: auto;
}
.new-btn {
  width: 100%;
  margin-bottom: 4px;
}
.note-item {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  width: 100%;
  padding: 10px 12px;
  border: 1px solid transparent;
  border-radius: 8px;
  background: transparent;
  cursor: pointer;
  text-align: left;
  color: inherit;
  font: inherit;
}
.note-item:hover {
  background: var(--el-fill-color-light);
}
.note-item.active {
  background: var(--el-color-primary-light-9);
  border-color: var(--el-color-primary-light-5);
}
.note-item-title {
  font-size: 13px;
  font-weight: 600;
  line-height: 1.3;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 100%;
}
.note-item-date {
  font-size: 11px;
  color: var(--app-text-muted, #5c6b7a);
}
.empty {
  padding: 12px 4px;
  color: var(--app-text-muted, #5c6b7a);
  font-size: 13px;
}
.notes-editor {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
}
.title-input :deep(.el-input__inner) {
  font-weight: 600;
}
.content-input :deep(textarea) {
  font-family: inherit;
  line-height: 1.5;
}
.editor-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.hint {
  font-size: 12px;
  color: var(--app-text-muted, #5c6b7a);
}
.notes-empty-editor {
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--app-text-muted, #5c6b7a);
  font-size: 14px;
}
@media (max-width: 640px) {
  .notes-layout {
    grid-template-columns: 1fr;
  }
  .notes-list {
    border-right: none;
    border-bottom: 1px solid var(--app-header-border, rgba(22, 36, 52, 0.08));
    padding-right: 0;
    padding-bottom: 12px;
    max-height: 180px;
  }
}
</style>
