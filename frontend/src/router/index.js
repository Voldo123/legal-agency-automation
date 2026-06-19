import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/login',
      name: 'login',
      component: () => import('@/views/Login.vue'),
      meta: { public: true },
    },
    {
      path: '/register',
      name: 'register',
      component: () => import('@/views/Register.vue'),
      meta: { public: true },
    },
    {
      path: '/',
      component: () => import('@/layouts/MainLayout.vue'),
      meta: { requiresAuth: true },
      children: [
        { path: '', redirect: '/dashboard' },
        { path: 'dashboard', name: 'dashboard', component: () => import('@/views/Dashboard.vue') },
        { path: 'clients', name: 'clients', component: () => import('@/views/ClientsList.vue') },
        { path: 'clients/:id', name: 'client-detail', component: () => import('@/views/ClientDetail.vue') },
        { path: 'cases', name: 'cases', component: () => import('@/views/CasesList.vue') },
        {
          path: 'cases/new',
          name: 'case-new',
          component: () => import('@/views/CaseCreate.vue'),
          meta: { roles: ['admin', 'lawyer'] },
        },
        { path: 'cases/:id', name: 'case-detail', component: () => import('@/views/CaseDetail.vue') },
        { path: 'search', name: 'search', component: () => import('@/views/GlobalSearch.vue') },
        { path: 'notifications', name: 'notifications', component: () => import('@/views/NotificationsCenter.vue') },
        { path: 'profile', name: 'profile', component: () => import('@/views/ProfilePage.vue') },
        {
          path: 'admin/users',
          name: 'admin-users',
          component: () => import('@/views/AdminUsers.vue'),
          meta: { roles: ['admin'] },
        },
        {
          path: 'admin/templates',
          name: 'admin-templates',
          component: () => import('@/views/AdminTemplates.vue'),
          meta: { roles: ['admin'] },
        },
        {
          path: 'admin/audit',
          name: 'admin-audit',
          component: () => import('@/views/AdminAudit.vue'),
          meta: { roles: ['admin'] },
        },
        {
          path: 'admin/pdf-pipeline',
          name: 'admin-pdf-pipeline',
          component: () => import('@/views/AdminPdfPipeline.vue'),
          meta: { roles: ['admin'] },
        },
      ],
    },
  ],
})

router.beforeEach(async (to, _from, next) => {
  const { useAuthStore } = await import('@/stores/auth')
  const auth = useAuthStore()

  if (to.meta.public) {
    if (auth.user && (to.path === '/login' || to.path === '/register')) return next({ path: '/dashboard' })
    return next()
  }

  if (to.meta.requiresAuth) {
    if (!auth.user) {
      try {
        await auth.fetchMe()
      } catch {
        return next({ path: '/login', query: { redirect: to.fullPath } })
      }
    }
    const roles = to.meta.roles
    if (roles?.length && !roles.includes(auth.user?.role)) {
      return next({ path: '/dashboard' })
    }
    if (to.path.startsWith('/admin') && auth.user?.role !== 'admin') {
      return next({ path: '/dashboard' })
    }
  }
  next()
})

export default router
