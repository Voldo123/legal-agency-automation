import { defineStore } from 'pinia'
import http from '@/api/http'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null,
  }),
  getters: {
    role: (s) => s.user?.role,
    isAdmin: (s) => s.user?.role === 'admin',
    isLawyer: (s) => s.user?.role === 'lawyer',
    isObserver: (s) => s.user?.role === 'observer',
    canWrite: (s) => s.user?.role === 'admin' || s.user?.role === 'lawyer',
    roleLabel: (s) => {
      const m = { admin: 'Администратор', lawyer: 'Юрист', observer: 'Наблюдатель' }
      return m[s.user?.role] ?? s.user?.role ?? ''
    },
  },
  actions: {
    async fetchMe() {
      const { data } = await http.get('/api/me')
      this.user = data
      return data
    },
    async login(email, password) {
      await http.post('/api/auth/login', { email, password })
      await this.fetchMe()
    },
    async logout() {
      try {
        await http.post('/api/auth/logout')
      } finally {
        this.user = null
      }
    },
    async refreshAccess() {
      await http.post('/api/auth/refresh', {})
    },
  },
})
