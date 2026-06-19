import { defineStore } from 'pinia'
import { ref } from 'vue'
import { projectNotesSeed } from '@/data/project-notes-seed'

function storageKey(userId) {
  return `legal-agency-notes:${userId || 'guest'}`
}

function cloneNotes(list) {
  return list.map((n) => ({ ...n }))
}

export const useNotesStore = defineStore('notes', () => {
  const notes = ref([])
  const loadedFor = ref(null)

  function persist(userId) {
    try {
      localStorage.setItem(storageKey(userId), JSON.stringify(notes.value))
    } catch {
      /* ignore quota / private mode */
    }
  }

  function load(userId) {
    const id = userId ?? 'guest'
    if (loadedFor.value === id) return

    try {
      const raw = localStorage.getItem(storageKey(id))
      if (raw) {
        const parsed = JSON.parse(raw)
        notes.value = Array.isArray(parsed) ? parsed : cloneNotes(projectNotesSeed)
      } else {
        notes.value = cloneNotes(projectNotesSeed)
        persist(id)
      }
    } catch {
      notes.value = cloneNotes(projectNotesSeed)
    }
    loadedFor.value = id
  }

  function addNote(userId) {
    const note = {
      id: crypto.randomUUID(),
      title: 'Новая заметка',
      content: '',
      updatedAt: Date.now(),
    }
    notes.value.unshift(note)
    persist(userId)
    return note
  }

  function updateNote(userId, id, patch) {
    const note = notes.value.find((n) => n.id === id)
    if (!note) return null
    Object.assign(note, patch, { updatedAt: Date.now() })
    persist(userId)
    return note
  }

  function deleteNote(userId, id) {
    notes.value = notes.value.filter((n) => n.id !== id)
    persist(userId)
  }

  return { notes, loadedFor, load, addNote, updateNote, deleteNote }
})
