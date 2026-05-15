<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuth } from '@/composables/useAuth'

const router = useRouter()
const { login, register, loading } = useAuth()
const isRegister = ref(false)
const form = ref({ username: '', password: '', nickname: '' })
const error = ref('')

async function submit() {
  error.value = ''
  try {
    if (isRegister.value) {
      await register(form.value.username, form.value.password, form.value.nickname)
      isRegister.value = false
      error.value = '注册成功，请登录'
    } else {
      await login(form.value.username, form.value.password)
      router.replace('/chat')
    }
  } catch (e: any) { error.value = e.message }
}
</script>

<template>
  <div class="login-page">
    <div class="login-card">
      <div class="logo">💬 NovaNexus</div>
      <h2>{{ isRegister ? '创建账号' : '欢迎回来' }}</h2>
      <p class="subtitle">{{ isRegister ? '注册新账号开始聊天' : '登录你的账号' }}</p>
      <form @submit.prevent="submit">
        <input v-model="form.username" placeholder="用户名" required minlength="4" />
        <input v-if="isRegister" v-model="form.nickname" placeholder="昵称" required />
        <input v-model="form.password" type="password" placeholder="密码" required minlength="6" />
        <p v-if="error" class="error">{{ error }}</p>
        <button type="submit" :disabled="loading">
          {{ loading ? '处理中...' : isRegister ? '注册' : '登录' }}
        </button>
      </form>
      <p class="toggle" @click="isRegister = !isRegister; error = ''">
        {{ isRegister ? '已有账号？去登录' : '没有账号？去注册' }}
      </p>
    </div>
  </div>
</template>

<style scoped>
.login-page {
  height: 100vh; display: flex; align-items: center; justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}
.login-card {
  background: #fff; border-radius: 16px; padding: 40px; width: 380px;
  box-shadow: 0 20px 60px rgba(0,0,0,.15); text-align: center;
}
.logo { font-size: 28px; font-weight: 700; margin-bottom: 8px; }
h2 { font-size: 22px; margin-bottom: 4px; }
.subtitle { color: #888; font-size: 14px; margin-bottom: 24px; }
input {
  width: 100%; padding: 12px 16px; margin-bottom: 12px;
  border: 1px solid #ddd; border-radius: 10px; font-size: 15px; outline: none;
  transition: border .2s;
}
input:focus { border-color: #667eea; }
.error { color: #e74c3c; font-size: 13px; margin-bottom: 8px; }
button {
  width: 100%; padding: 12px; background: linear-gradient(135deg, #667eea, #764ba2);
  color: #fff; border: none; border-radius: 10px; font-size: 16px; font-weight: 600;
  cursor: pointer; transition: opacity .2s;
}
button:disabled { opacity: .6; cursor: not-allowed; }
.toggle { margin-top: 16px; color: #667eea; font-size: 14px; cursor: pointer; }
.toggle:hover { text-decoration: underline; }
</style>
