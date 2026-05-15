<script setup lang="ts">
import { ref } from 'vue'
import { api } from '@/api'

const emit = defineEmits<{ send: [text: string]; sendImage: [file: File, meta: string] }>()
const text = ref('')
const uploading = ref(false)

function send() {
  const t = text.value.trim()
  if (!t) return
  emit('send', t)
  text.value = ''
}

async function handleImage(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  uploading.value = true
  try {
    const data = await api.uploadFile(file)
    const meta = `${data.thumb_url}|${data.original_url}|${data.blur_hash}|${data.width}x${data.height}`
    emit('sendImage', file, meta)
  } catch (err: any) {
    alert('上传失败: ' + err.message)
  } finally {
    uploading.value = false
    input.value = ''
  }
}
</script>

<template>
  <div class="input-bar">
    <label class="upload-btn" :class="{ disabled: uploading }">
      📎
      <input type="file" accept="image/*" hidden @change="handleImage" :disabled="uploading" />
    </label>
    <input
      v-model="text" class="text-input" placeholder="输入消息..."
      @keydown.enter="send"
    />
    <button class="send-btn" @click="send" :disabled="!text.trim()">发送</button>
  </div>
</template>

<style scoped>
.input-bar { padding: 12px 16px; background: #fff; border-top: 1px solid #e8e8e8; display: flex; align-items: center; gap: 10px; }
.upload-btn { font-size: 22px; cursor: pointer; opacity: .7; transition: opacity .15s; }
.upload-btn:hover { opacity: 1; }
.upload-btn.disabled { opacity: .3; cursor: not-allowed; }
.text-input { flex: 1; padding: 10px 14px; border: 1px solid #e0e0e0; border-radius: 20px; font-size: 14px; outline: none; transition: border .2s; }
.text-input:focus { border-color: #667eea; }
.send-btn { padding: 8px 20px; background: linear-gradient(135deg, #667eea, #764ba2); color: #fff; border: none; border-radius: 20px; font-size: 14px; font-weight: 600; cursor: pointer; transition: opacity .15s; }
.send-btn:disabled { opacity: .4; cursor: not-allowed; }
</style>
