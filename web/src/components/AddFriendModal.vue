<script setup lang="ts">
import { ref } from 'vue'
import { api } from '@/api'
import { useAuth } from '@/composables/useAuth'

const emit = defineEmits<{ close: []; done: [] }>()
const { user } = useAuth()
const targetId = ref('')
const message = ref('')
const loading = ref(false)
const error = ref('')
const success = ref('')

async function submit() {
  const id = parseInt(targetId.value)
  if (!id || id === user.value?.user_id) {
    error.value = '请输入有效的用户ID（不能是自己）'
    return
  }
  loading.value = true
  error.value = ''
  try {
    await api.sendRequest(user.value.user_id, id, message.value || '请求添加好友')
    success.value = '好友申请已发送'
    setTimeout(() => emit('done'), 800)
  } catch (e: any) {
    error.value = e.message
  } finally { loading.value = false }
}
</script>

<template>
  <div class="modal-overlay" @click.self="emit('close')">
    <div class="modal">
      <h3>添加好友</h3>
      <input v-model="targetId" type="number" placeholder="输入对方用户ID" />
      <input v-model="message" placeholder="验证消息（选填）" />
      <p v-if="error" class="err">{{ error }}</p>
      <p v-if="success" class="ok">{{ success }}</p>
      <div class="btns">
        <button class="cancel" @click="emit('close')">取消</button>
        <button class="confirm" :disabled="loading" @click="submit">{{ loading ? '发送中...' : '发送申请' }}</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.modal-overlay { position: fixed; inset: 0; background: rgba(0,0,0,.4); z-index: 100; display: flex; align-items: center; justify-content: center; }
.modal { background: #fff; border-radius: 14px; padding: 28px; width: 360px; box-shadow: 0 12px 40px rgba(0,0,0,.15); }
h3 { margin-bottom: 20px; font-size: 18px; }
input { width: 100%; padding: 10px 14px; border: 1px solid #ddd; border-radius: 8px; font-size: 14px; margin-bottom: 10px; outline: none; }
input:focus { border-color: #667eea; }
.err { color: #e74c3c; font-size: 13px; margin-bottom: 8px; }
.ok { color: #27ae60; font-size: 13px; margin-bottom: 8px; }
.btns { display: flex; gap: 10px; justify-content: flex-end; margin-top: 12px; }
.cancel { padding: 8px 18px; border: 1px solid #ddd; border-radius: 8px; background: #fff; cursor: pointer; font-size: 14px; }
.confirm { padding: 8px 18px; border: none; border-radius: 8px; background: linear-gradient(135deg,#667eea,#764ba2); color: #fff; cursor: pointer; font-size: 14px; font-weight: 600; }
.confirm:disabled { opacity: .5; cursor: not-allowed; }
</style>
