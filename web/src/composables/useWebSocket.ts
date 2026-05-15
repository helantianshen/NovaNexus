import { ref, onUnmounted } from 'vue'
import { getToken } from '@/api'

const connected = ref(false)
const lastMessage = ref<any>(null)
let ws: WebSocket | null = null
let pingTimer: number | null = null
let listeners: Array<(msg: any) => void> = []

export function useWebSocket() {
  function connect() {
    const token = getToken()
    if (!token) return
    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:'
    ws = new WebSocket(`${proto}//${location.host}/ws?token=${token}`)

    ws.onopen = () => {
      connected.value = true
      pingTimer = window.setInterval(() => {
        ws?.send(JSON.stringify({ type: 'ping' }))
      }, 30000)
    }

    ws.onmessage = (e) => {
      try {
        const msg = JSON.parse(e.data)
        lastMessage.value = msg
        listeners.forEach(fn => fn(msg))
      } catch {}
    }

    ws.onclose = () => {
      connected.value = false
      if (pingTimer) clearInterval(pingTimer)
      ws = null
    }
  }

  function disconnect() {
    if (pingTimer) clearInterval(pingTimer)
    ws?.close()
    ws = null
    connected.value = false
  }

  function onMessage(fn: (msg: any) => void) {
    listeners.push(fn)
    return () => { listeners = listeners.filter(f => f !== fn) }
  }

  function sendAck(msgIds: number[]) {
    ws?.send(JSON.stringify({ type: 'ack', msg_ids: msgIds }))
  }

  onUnmounted(() => disconnect())

  return { connected, lastMessage, connect, disconnect, onMessage, sendAck }
}
