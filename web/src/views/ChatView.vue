<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useAuth } from '@/composables/useAuth'
import { useWebSocket } from '@/composables/useWebSocket'
import ChatSidebar from '@/components/ChatSidebar.vue'
import ChatArea from '@/components/ChatArea.vue'
import AddFriendModal from '@/components/AddFriendModal.vue'
import FriendRequests from '@/components/FriendRequests.vue'
import CreateGroupModal from '@/components/CreateGroupModal.vue'

const { user, restoreSession } = useAuth()
const { connected, connect, onMessage } = useWebSocket()

onMounted(async () => {
  await restoreSession()
  connect()
})
const activePeer = ref<{ id: number; name: string; type: number }>({ id: 0, name: '', type: 1 })
const wsMessages = ref<any[]>([])
const sidebarRef = ref<InstanceType<typeof ChatSidebar>>()

const showAddFriend = ref(false)
const showRequests = ref(false)
const showCreateGroup = ref(false)

onMessage((msg) => {
  if (msg.type === 'new_message') {
    wsMessages.value.push(msg.data)
  }
})

function onSelectPeer(peer: { id: number; name: string; type: number }) {
  activePeer.value = peer
}

function refreshSidebar() {
  sidebarRef.value?.refresh()
  showAddFriend.value = false
  showRequests.value = false
  showCreateGroup.value = false
}
</script>

<template>
  <div class="chat-layout">
    <ChatSidebar
      ref="sidebarRef"
      :user="user"
      :connected="connected"
      @select="onSelectPeer"
      @add-friend="showAddFriend = true"
      @show-requests="showRequests = true"
      @create-group="showCreateGroup = true"
    />

    <ChatArea
      v-if="activePeer.id"
      :user="user"
      :peer="activePeer"
      :ws-messages="wsMessages"
    />
    <div v-else class="no-chat">
      <div class="no-chat-icon">💬</div>
      <h3>选择一个聊天</h3>
      <p>从左侧选择好友或群组开始对话</p>
    </div>

    <AddFriendModal v-if="showAddFriend" @close="showAddFriend = false" @done="refreshSidebar" />
    <FriendRequests v-if="showRequests" @close="showRequests = false" @done="refreshSidebar" />
    <CreateGroupModal v-if="showCreateGroup" @close="showCreateGroup = false" @done="refreshSidebar" />
  </div>
</template>

<style scoped>
.chat-layout { display: flex; height: 100vh; }
.no-chat {
  flex: 1; display: flex; flex-direction: column; align-items: center;
  justify-content: center; color: #999; background: #fafafa;
}
.no-chat-icon { font-size: 64px; margin-bottom: 16px; }
.no-chat h3 { color: #555; margin-bottom: 8px; }
</style>
