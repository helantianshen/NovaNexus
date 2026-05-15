<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { api } from '@/api'
import { useAuth } from '@/composables/useAuth'

defineEmits<{ close: []; done: [] }>()
const { user } = useAuth()
const requests = ref<any[]>([])
const loading = ref(false)

async function load() {
  try {
    const d = await api.getRequests()
    // 只展示待处理的申请（status=1），已处理的不显示
    requests.value = (d.requests || []).filter((r: any) => r.status === 1)
  } catch {}
}

async function handle(reqId: number, action: number) {
  loading.value = true
  try {
    await api.handleRequest(user.value.user_id, reqId, action)
    await load()
  } catch (e: any) { alert(e.message) }
  finally { loading.value = false }
}

onMounted(load)
</script>

<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal">
      <h3>好友申请</h3>
      <div v-if="requests.length === 0" class="empty">暂无待处理申请</div>
      <div v-for="r in requests" :key="r.request_id" class="req-item">
        <div class="req-info">
          <div class="req-avatar">{{ r.from_nickname?.[0] || '?' }}</div>
          <div>
            <div class="req-name">{{ r.from_nickname || `User ${r.from_id}` }}</div>
            <div class="req-msg">{{ r.message || '请求添加好友' }}</div>
          </div>
        </div>
        <div class="req-actions">
          <button class="accept" :disabled="loading" @click="handle(r.request_id, 2)">同意</button>
          <button class="reject" :disabled="loading" @click="handle(r.request_id, 3)">拒绝</button>
        </div>
      </div>
      <button class="close-btn" @click="$emit('close')">关闭</button>
    </div>
  </div>
</template>

<style scoped>
.modal-overlay { position: fixed; inset: 0; background: rgba(0,0,0,.4); z-index: 100; display: flex; align-items: center; justify-content: center; }
.modal { background: #fff; border-radius: 14px; padding: 28px; width: 400px; max-height: 70vh; overflow-y: auto; box-shadow: 0 12px 40px rgba(0,0,0,.15); }
h3 { margin-bottom: 16px; font-size: 18px; }
.empty { color: #999; text-align: center; padding: 30px 0; font-size: 14px; }
.req-item { display: flex; align-items: center; justify-content: space-between; padding: 12px 0; border-bottom: 1px solid #f0f0f0; }
.req-info { display: flex; align-items: center; gap: 10px; }
.req-avatar { width: 36px; height: 36px; border-radius: 50%; background: linear-gradient(135deg,#667eea,#764ba2); color: #fff; display: flex; align-items: center; justify-content: center; font-size: 15px; font-weight: 700; }
.req-name { font-weight: 600; font-size: 14px; }
.req-msg { font-size: 12px; color: #888; margin-top: 2px; }
.req-actions { display: flex; gap: 8px; flex-shrink: 0; }
.accept { padding: 5px 14px; border: none; border-radius: 6px; background: #2ecc71; color: #fff; cursor: pointer; font-size: 13px; }
.reject { padding: 5px 14px; border: none; border-radius: 6px; background: #e74c3c; color: #fff; cursor: pointer; font-size: 13px; }
.accept:disabled, .reject:disabled { opacity: .5; cursor: not-allowed; }
.close-btn { margin-top: 16px; width: 100%; padding: 10px; border: 1px solid #ddd; border-radius: 8px; background: #fff; cursor: pointer; font-size: 14px; }
</style>
