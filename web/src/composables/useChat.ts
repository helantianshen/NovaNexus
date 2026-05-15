import { ref, computed } from 'vue'
import { api } from '@/api'

interface Message {
  msg_id: number; from_id: number; to_id: number
  chat_type: number; content_type: number; content: string
  status: number; created_at: string
}

const messages = ref<Message[]>([])
const currentPeer = ref<{ id: number; type: number }>({ id: 0, type: 1 })

export function useChat() {
  const currentMessages = computed(() =>
    messages.value.filter(m =>
      (m.chat_type === currentPeer.value.type) &&
      (m.to_id === currentPeer.value.id || m.from_id === currentPeer.value.id ||
       (currentPeer.value.type === 2 && m.to_id === currentPeer.value.id))
    )
  )

  async function loadHistory(userId: number, peerId: number, chatType: number) {
    currentPeer.value = { id: peerId, type: chatType }
    try {
      const data = await api.getHistory(userId, peerId, chatType)
      // 服务端返回倒序（最新在前），反转后最早的消息在最上面
      messages.value = (data.messages || []).reverse()
    } catch {}
  }

  async function sendMessage(
    fromId: number, toId: number, chatType: number,
    contentType: number, content: string,
  ) {
    const data = await api.sendMessage(fromId, toId, chatType, contentType, content)
    messages.value.push({
      msg_id: data.msg_id, from_id: fromId, to_id: toId,
      chat_type: chatType, content_type: contentType, content,
      status: 1, created_at: new Date().toISOString(),
    })
    return data
  }

  return { messages, currentMessages, currentPeer, loadHistory, sendMessage }
}
