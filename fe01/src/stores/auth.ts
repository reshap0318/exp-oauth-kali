import { defineStore } from 'pinia'
import { reactive, ref } from 'vue'
import { post, get } from '@/plugins/axios'
import cookie from '@/helpers/cookie'
import type { IApiResponse } from '@/plugins/axios'
import { required, email } from '@vuelidate/validators'

export interface ILoginPayload {
  email: string
  password: string
}

export interface ILoginResponse {
  user: {
    id: number
    name: string
    email: string
  }
}

export interface IApplication {
  id: number
  name: string
  url: string
}

export interface IMeResponse {
  id: number
  email: string
  name: string
  created_at: string
  applications: IApplication[]
}

export const useAuthStore = defineStore('auth', () => {
  const user = ref<ILoginResponse['user'] | null>(cookie.getCookie<ILoginResponse['user']>('user_data'))
  const applications = ref<IApplication[]>([])
  const isLoading = ref(false)

  const form = reactive<ILoginPayload>({
    email: '',
    password: '',
  })

  const formRules = {
    email: {
      required,
      email,
    },
    password: {
      required,
    },
  }

  async function login(): Promise<void> {
    isLoading.value = true
    try {
      await post<IApiResponse<ILoginResponse>>('/auth/login', {
        email: form.email,
        password: form.password,
      })
      const userData = cookie.getCookie<ILoginResponse['user']>('user_data')
      user.value = userData
    } finally {
      isLoading.value = false
    }
  }

  function logout() {
    user.value = null
  }

  async function verifyAuth(): Promise<boolean> {
    try {
      const response = await post<IApiResponse<{ valid: boolean }>>('/auth/verify')
      return response.data.data.valid
    } catch {
      return false
    }
  }

  async function apiLogout(): Promise<void> {
    try {
      await post('/auth/logout')
    } catch {
      // ignore error
    } finally {
      logout()
      // Redirect ke URL dari environment variable atau ke login
      const authRedirectUrl = import.meta.env.VITE_AUTH_REDIRECT_URL || '/login'
      if (authRedirectUrl.startsWith('http')) {
        window.location.href = authRedirectUrl
      } else {
        window.location.href = authRedirectUrl
      }
    }
  }

  async function fetchMe(): Promise<void> {
    try {
      const response = await get<IApiResponse<IMeResponse>>('/auth/me')
      const { name, email, applications: apps } = response.data.data
      user.value = { id: response.data.data.id, name, email }
      applications.value = apps
    } catch {
      // ignore error
    }
  }

  return {
    user,
    applications,
    isLoading,
    form,
    formRules,
    login,
    logout,
    verifyAuth,
    apiLogout,
    fetchMe,
  }
})
