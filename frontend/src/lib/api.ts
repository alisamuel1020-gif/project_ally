import axios, {
  InternalAxiosRequestConfig,
} from 'axios'

import { useAuthStore } from '@/store/auth'
import { ApiResponse } from '@/types'

const API_BASE_URL = `${process.env.NEXT_PUBLIC_API_URL}/api/v1`

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
})

// Separate Axios instance for refreshing tokens.
// This prevents the refresh request from triggering this interceptor.
const refreshApi = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
})

interface RetryConfig extends InternalAxiosRequestConfig {
  _retry?: boolean
}

interface RefreshResponse {
  access_token: string
}

// Shared promise prevents multiple simultaneous refresh requests.
let refreshPromise: Promise<string> | null = null

async function refreshAccessToken(): Promise<string> {
  const refreshToken = localStorage.getItem('refresh_token')

  if (!refreshToken) {
    throw new Error('Refresh token not found')
  }

  const response = await refreshApi.post<
    ApiResponse<RefreshResponse>
  >('/auth/refresh', {
    refresh_token: refreshToken,
  })

  const newAccessToken = response.data.data.access_token

  if (!newAccessToken) {
    throw new Error('Access token missing from refresh response')
  }

  useAuthStore.getState().setAccessToken(newAccessToken)

  return newAccessToken
}

// Attach the current access token to outgoing requests.
api.interceptors.request.use((config) => {
  if (typeof window !== 'undefined') {
    const token = localStorage.getItem('access_token')

    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
  }

  return config
})

// Handle expired access tokens.
api.interceptors.response.use(
  (response) => response,

  async (error) => {
    const originalRequest = error.config as RetryConfig | undefined

    if (
      error.response?.status !== 401 ||
      !originalRequest ||
      originalRequest._retry ||
      typeof window === 'undefined'
    ) {
      return Promise.reject(error)
    }

    // Do not attempt refreshing when login, registration,
    // or the refresh endpoint itself returns 401.
    const requestURL = originalRequest.url ?? ''

    if (
      requestURL.includes('/auth/login') ||
      requestURL.includes('/auth/register') ||
      requestURL.includes('/auth/refresh')
    ) {
      return Promise.reject(error)
    }

    originalRequest._retry = true

    try {
      // Reuse an existing refresh request if one is already running.
      if (!refreshPromise) {
        refreshPromise = refreshAccessToken().finally(() => {
          refreshPromise = null
        })
      }

      const newAccessToken = await refreshPromise

      originalRequest.headers.Authorization = `Bearer ${newAccessToken}`

      // Retry the original request with the new access token.
      return api(originalRequest)
    } catch (refreshError) {
      // Refresh failed: the user must authenticate again.
      useAuthStore.getState().clearAuth()

      localStorage.removeItem('user')

      window.location.replace('/login')

      return Promise.reject(refreshError)
    }
  }
)

export default api