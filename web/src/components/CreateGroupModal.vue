<script setup lang="ts">
import { ref } from 'vue'
import { api } from '@/api'
import { useAuth } from '@/composables/useAuth'

const emit = defineEmits<{ close: []; done: [] }>()
const { user } = useAuth()
const name = ref('')
const groupType = ref(1) // 1=公开 2=私有
const loading = ref(false)
const error = ref('')

async function submit() {
  if (!name.value.trim()) { error.value = '请输入群名称'; return }
  loading.value = true; error.value = ''
  try {
    await api.createGroup(user.value.user_id, name.value.trim(), groupType.value)
    emit('done')
  } catch (e: any) { error.value = e.message }
  finally { loading.value = false }
}
</script>

<template>
  <div class="modal-overlay" @click.self="emit('close')">
    <div class="modal">
      <h3>创建群组</h3>
      <input v-model="name" placeholder="群组名称" maxlength="32" />
      <div class="type-row">
        <label class="radio" :class="{ active: groupType === 1 }">
          <input type="radio" v-model="groupType" :value="1" />
          <span class="radio-text">公开群</span>
          <span class="radio-desc">自由加入</span>
        </label>
        <label class="radio" :class="{ active: groupType === 2 }">
          <input type="radio" v-model="groupType" :value="2" />
          <span class="radio-text">私有群</span>
          <span class="radio-desc">需邀请才能加入</span>
        </label>
      </div>
      <p v-if="error" class="err">{{ error }}</p>
      <div class="btns">
        <button class="cancel" @click="emit('close')">取消</button>
        <button class="confirm" :disabled="loading" @click="submit">{{ loading ? '创建中...' : '创建' }}</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.modal-overlay { position: fixed; inset: 0; background: rgba(0,0,0,.4); z-index: 100; display: flex; align-items: center; justify-content: center; }
.modal { background: #fff; border-radius: 14px; padding: 28px; width: 380px; box-shadow: 0 12px 40px rgba(0,0,0,.15); }
h3 { margin-bottom: 20px; font-size: 18px; }
input { width: 100%; padding: 10px 14px; border: 1px solid #ddd; border-radius: 8px; font-size: 14px; margin-bottom: 12px; outline: none; }
input:focus { border-color: #667eea; }
.type-row { display: flex; flex-direction: column; gap: 10px; margin-bottom: 12px; }
.radio { padding: 12px 14px; border: 2px solid #e8e8e8; border-radius: 10px; cursor: pointer; display: flex; align-items: center; gap: 10px; transition: border-color .2s; }
.radio.active { border-color: #667eea; background: #f8f9ff; }
.radio input[type="radio"] { accent-color: #667eea; width: 16px; height: 16px; margin: 0; flex-shrink: 0; }
.radio-text { font-size: 14px; font-weight: 600; white-space: nowrap; }
.radio-desc { font-size: 12px; color: #999; white-space: nowrap; }
.err { color: #e74c3c; font-size: 13px; margin-bottom: 8px; }
.btns { display: flex; gap: 10px; justify-content: flex-end; margin-top: 12px; }
.cancel { padding: 8px 18px; border: 1px solid #ddd; border-radius: 8px; background: #fff; cursor: pointer; font-size: 14px; }
.confirm { padding: 8px 18px; border: none; border-radius: 8px; background: linear-gradient(135deg,#667eea,#764ba2); color: #fff; cursor: pointer; font-size: 14px; font-weight: 600; }
.confirm:disabled { opacity: .5; cursor: not-allowed; }
</style>
