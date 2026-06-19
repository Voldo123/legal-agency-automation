import { defineStore } from 'pinia'
import { ref } from 'vue'

const STORAGE_KEY = 'legal-agency-theme'

export const useThemeStore = defineStore('theme', () => {
  const isDark = ref(false)

  function apply() {
    document.documentElement.classList.toggle('dark', isDark.value)
    try {
      localStorage.setItem(STORAGE_KEY, isDark.value ? 'dark' : 'light')
    } catch {
      /* ignore */
    }
  }

  function setDark(value) {
    isDark.value = Boolean(value)
    apply()
  }

  function toggle() {
    isDark.value = !isDark.value
    apply()
  }

  /** Вызывать до mount, чтобы не было вспышки светлой темы */
  function hydrate() {
    try {
      const stored = localStorage.getItem(STORAGE_KEY)
      if (stored === 'dark') isDark.value = true
      else if (stored === 'light') isDark.value = false
      else isDark.value = window.matchMedia('(prefers-color-scheme: dark)').matches
    } catch {
      isDark.value = false
    }
    apply()
  }

  return { isDark, setDark, toggle, hydrate }
})
