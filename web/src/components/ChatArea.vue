<script setup lang="ts">
import { ref, watch, nextTick, onMounted } from 'vue'
import { useChat } from '@/composables/useChat'
import MessageBubble from './MessageBubble.vue'
import ChatInput from './ChatInput.vue'
import ImagePreview from './ImagePreview.vue'

const props = defineProps<{ user: any; peer: { id: number; name: string; type: number }; wsMessages: any[] }>()
const { currentMessages, loadHistory, sendMessage } = useChat()
const previewImage = ref<string | null>(null)
const msgContainer = ref<HTMLElement>()

onMounted(() => loadHistory(props.user.user_id, props.peer.id, props.peer.type))
watch(() => props.peer.id, (id) => { if (id) loadHistory(props.user.user_id, id, props.peer.type) })
watch(() => props.wsMessages.length, () => nextTick(() => scrollBottom()))

function scrollBottom() {
  if (msgContainer.value) {
    msgContainer.value.scrollTop = msgContainer.value.scrollHeight
  }
}

async function onSend(text: string) {
  await sendMessage(props.user.user_id, props.peer.id, props.peer.type, 1, text)
  nextTick(() => scrollBottom())
}

async function onSendImage(file: File, meta: string) {
  await sendMessage(props.user.user_id, props.peer.id, props.peer.type, 2, meta)
  nextTick(() => scrollBottom())
}

function openPreview(url: string) {
  previewImage.value = url
}
</script>

<template>
  <div class="chat-main">
    <div class="chat-header">
      <div class="peer-avatar">{{ peer.type === 2 ? '👥' : peer.name?.[0] }}</div>
      <div>
        <div class="peer-name">{{ peer.name }}</div>
        <div class="peer-type">{{ peer.type === 2 ? '群聊' : '私聊' }}</div>
      </div>
    </div>

    <div class="msg-list" ref="msgContainer">
      <MessageBubble
        v-for="m in currentMessages" :key="m.msg_id"
        :message="m" :is-mine="m.from_id === user?.user_id"
        @preview="openPreview"
      />
    </div>

    <ChatInput @send="onSend" @send-image="onSendImage" />
    <ImagePreview v-if="previewImage" :url="previewImage" @close="previewImage = null" />
  </div>
</template>

<style scoped>
.chat-main { flex: 1; display: flex; flex-direction: column; background: #fafafa; }
.chat-header {
  padding: 14px 20px; background: #fff; border-bottom: 1px solid #e8e8e8;
  display: flex; align-items: center; gap: 12px;
}
.peer-avatar { width: 40px; height: 40px; border-radius: 50%; background: linear-gradient(135deg,#667eea,#764ba2); color: #fff; display: flex; align-items: center; justify-content: center; font-size: 20px; }
.peer-name { font-weight: 600; font-size: 16px; }
.peer-type { font-size: 12px; color: #888; }
.msg-list { flex: 1; overflow-y: auto; padding: 16px 20px; display: flex; flex-direction: column; gap: 4px; }
</style>
