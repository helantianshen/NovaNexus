import { ref, computed } from 'vue'
import { api, setToken, clearToken, getToken } from '@/api'

const user = ref<any>(null)
const loading = ref(false)

export function useAuth() {
  const isLoggedIn = computed(() => !!getToken() && !!user.value)

  async function login(username: string, password: string) {
    loading.value = true
    try {
      const data = await api.login(username, password)
      setToken(data.token)
      user.value = data.user
      return data
    } finally {
      loading.value = false
    }
  }

  async function register(username: string, password: string, nickname: string) {
    loading.value = true
    try {
      return await api.register(username, password, nickname)
    } finally {
      loading.value = false
    }
  }

  // 从 JWT Token 中解码 user_id（刷新页面后恢复用户信息）
  function decodeTokenUserId(): number | null {
    const t = getToken()
    if (!t) return null
    try {
      const payload = JSON.parse(atob(t.split('.')[1]))
      return payload.user_id || null
    } catch { return null }
  }

  async function restoreSession() {
    const uid = decodeTokenUserId()
    if (!uid) return
    try {
      const data = await api.getUser(uid)
      user.value = data.user
    } catch {}
  }

  function logout() {
    clearToken()
    user.value = null
  }

  return { user, isLoggedIn, loading, login, register, restoreSession, logout }
}
