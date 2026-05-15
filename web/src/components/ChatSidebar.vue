<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '@/api'
import { useAuth } from '@/composables/useAuth'

defineProps<{ user: any; connected: boolean }>()
const emit = defineEmits<{
  select: [p: { id: number; name: string; type: number }]
  addFriend: []
  showRequests: []
  createGroup: []
}>()

const router = useRouter()
const { logout } = useAuth()
const friends = ref<any[]>([])
const groups = ref<any[]>([])
const requestCount = ref(0)

async function refresh() {
  try { const d = await api.getFriends(); friends.value = d.friends || [] } catch {}
  try { const d = await api.getGroups(); groups.value = d.groups || [] } catch {}
  try { const d = await api.getRequests(); requestCount.value = (d.requests || []).filter((r: any) => r.status === 1).length } catch {}
}
defineExpose({ refresh })

onMounted(refresh)

function selectFriend(f: any) {
  emit('select', { id: f.user_id, name: f.nickname || f.remark || `User ${f.user_id}`, type: 1 })
}
function selectGroup(g: any) {
  emit('select', { id: g.group_id, name: g.name, type: 2 })
}

function onLogout() {
  logout()
  router.replace('/login')
}
</script>

<template>
  <aside class="sidebar">
    <div class="sidebar-header">
      <div class="user-info">
        <div class="avatar">{{ user?.nickname?.[0] || '?' }}</div>
        <div>
          <div class="nickname">{{ user?.nickname }}</div>
          <div class="status">
            <span class="dot" :style="{ background: connected ? '#2ecc71' : '#e74c3c' }" />
            {{ connected ? '在线' : '离线' }}
          </div>
        </div>
      </div>
      <button class="logout-btn" @click="onLogout" title="退出">↪</button>
    </div>

    <div class="user-id-row">ID: {{ user?.user_id }}</div>

    <div class="actions-row">
      <button class="action-btn" @click="emit('addFriend')">+ 好友</button>
      <button class="action-btn req-btn" @click="emit('showRequests')">
        申请
        <span v-if="requestCount" class="badge-num">{{ requestCount }}</span>
      </button>
      <button class="action-btn" @click="emit('createGroup')">+ 群组</button>
    </div>

    <div class="section">
      <div class="section-title">好友 ({{ friends.length }})</div>
      <div
        v-for="f in friends" :key="f.user_id"
        class="contact-item" @click="selectFriend(f)"
      >
        <div class="avatar sm">{{ f.nickname?.[0] || '?' }}</div>
        <div class="contact-name">{{ f.nickname || f.remark || `User ${f.user_id}` }}</div>
        <span class="online-dot" :style="{ background: f.is_online ? '#2ecc71' : '#ccc' }" />
      </div>
    </div>

    <div class="section">
      <div class="section-title">📁 群组 ({{ groups.length }})</div>
      <div
        v-for="g in groups" :key="g.group_id"
        class="contact-item" @click="selectGroup(g)"
      >
        <div class="avatar sm group">👥</div>
        <div class="contact-name">{{ g.name }}</div>
        <span class="member-count">{{ g.member_count }}</span>
      </div>
    </div>
  </aside>
</template>

<style scoped>
.sidebar { width: 280px; background: #fff; border-right: 1px solid #e8e8e8; display: flex; flex-direction: column; }
.sidebar-header { padding: 16px; display: flex; align-items: center; justify-content: space-between; border-bottom: 1px solid #f0f0f0; }
.user-info { display: flex; align-items: center; gap: 10px; }
.avatar { width: 40px; height: 40px; border-radius: 50%; background: linear-gradient(135deg, #667eea, #764ba2); color: #fff; display: flex; align-items: center; justify-content: center; font-weight: 700; font-size: 18px; }
.avatar.sm { width: 36px; height: 36px; font-size: 15px; flex-shrink: 0; }
.avatar.group { background: linear-gradient(135deg, #2ecc71, #27ae60); }
.nickname { font-weight: 600; font-size: 15px; }
.status { font-size: 12px; color: #888; display: flex; align-items: center; gap: 4px; }
.dot { width: 7px; height: 7px; border-radius: 50%; display: inline-block; }
.logout-btn { background: none; border: none; font-size: 20px; cursor: pointer; color: #888; padding: 4px 8px; border-radius: 6px; }
.logout-btn:hover { background: #f5f5f5; color: #e74c3c; }
.section { padding: 8px 0; overflow-y: auto; }
.section-title { padding: 8px 16px; font-size: 13px; color: #888; font-weight: 600; text-transform: uppercase; letter-spacing: .5px; }
.contact-item { padding: 10px 16px; display: flex; align-items: center; gap: 10px; cursor: pointer; transition: background .15s; }
.contact-item:hover { background: #f5f7ff; }
.contact-name { flex: 1; font-size: 14px; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.online-dot { width: 8px; height: 8px; border-radius: 50%; flex-shrink: 0; }
.member-count { font-size: 11px; color: #aaa; background: #f0f0f0; padding: 2px 6px; border-radius: 8px; }
.user-id-row { padding: 4px 16px; font-size: 11px; color: #bbb; }
.actions-row { display: flex; gap: 8px; padding: 10px 14px; border-bottom: 1px solid #f0f0f0; }
.action-btn { flex: 1; min-width: 0; padding: 8px 4px; border: 1px solid #e0e0e0; border-radius: 8px; background: #fff; font-size: 13px; cursor: pointer; text-align: center; position: relative; transition: all .15s; white-space: nowrap; }
.action-btn:hover { background: #f5f7ff; border-color: #667eea; }
.badge-num { position: absolute; top: -7px; right: -4px; background: #e74c3c; color: #fff; font-size: 10px; min-width: 16px; height: 16px; border-radius: 8px; display: flex; align-items: center; justify-content: center; padding: 0 4px; }
</style>
