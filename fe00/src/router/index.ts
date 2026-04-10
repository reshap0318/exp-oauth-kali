import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import DefaultLayout from '@/layouts/DefaultLayout.vue'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/pages/LoginPage.vue'),
    meta: { guest: true },
  },
  {
    path: '/',
    component: DefaultLayout,
    meta: { requiresAuth: true },
    children: [
      {
        path: '',
        name: 'Home',
        component: () => import('@/pages/HomePage.vue'),
      },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

// Navigation guard
router.beforeEach(async (to, _from) => {
  const authStore = useAuthStore()

  if (to.meta.requiresAuth) {
    const isAuth = await authStore.verifyAuth()
    if (!isAuth) return { name: 'Login' }
  }

  if (to.meta.guest) {
    const isAuth = await authStore.verifyAuth()
    if (isAuth) return { name: 'Home' }
  }

  return true
})

export default router
