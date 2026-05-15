const BASE = '/api/v1'

let token = localStorage.getItem('token') || ''

export function setToken(t: string) { token = t; localStorage.setItem('token', t) }
export function getToken() { return token }
export function clearToken() { token = ''; localStorage.removeItem('token') }

function authHeaders(): Record<string, string> {
  const h: Record<string, string> = { 'Content-Type': 'application/json' }
  if (token) h['Authorization'] = `Bearer ${token}`
  return h
}

async function request(method: string, path: string, body?: any): Promise<any> {
  const opts: RequestInit = { method, headers: authHeaders() }
  if (body) opts.body = JSON.stringify(body)
  const r = await fetch(`${BASE}${path}`, opts)
  const json = await r.json()
  if (json.code !== 0) throw new Error(json.msg || 'request failed')
  return json.data
}

// Auth
export const api = {
  register: (username: string, password: string, nickname: string) =>
    request('POST', '/users/register', { username, password, nickname }),
  login: (username: string, password: string) =>
    request('POST', '/users/login', { username, password }),
  getUser: (id: number) => request('GET', `/users/${id}`),
  updateProfile: (data: any) => request('PUT', '/users/profile', data),

  // Messages
  sendMessage: (from_id: number, to_id: number, chat_type: number, content_type: number, content: string) =>
    request('POST', '/messages/send', { from_id, to_id, chat_type, content_type, content }),
  getHistory: (user_id: number, peer_id: number, chat_type: number, limit = 20) =>
    request('GET', `/messages/history?user_id=${user_id}&peer_id=${peer_id}&chat_type=${chat_type}&limit=${limit}`),
  markRead: (user_id: number, msg_ids: number[]) =>
    request('POST', '/messages/mark_read', { user_id, msg_ids }),
  getUnread: (user_id: number, peer_id: number, chat_type: number) =>
    request('GET', `/messages/unread?user_id=${user_id}&peer_id=${peer_id}&chat_type=${chat_type}`),

  // Friends
  getFriends: () => request('GET', '/friends'),
  getRequests: () => request('GET', '/friends/requests'),
  sendRequest: (from_id: number, to_id: number, message: string) =>
    request('POST', '/friends/request', { from_id, to_id, message }),
  handleRequest: (user_id: number, request_id: number, action: number) =>
    request('PUT', '/friends/request', { user_id, request_id, action }),
  deleteFriend: (user_id: number, friend_id: number) =>
    request('DELETE', `/friends/${friend_id}`),

  // Groups
  getGroups: () => request('GET', '/groups/mine'),
  createGroup: (owner_id: number, name: string, type = 1) =>
    request('POST', '/groups', { owner_id, name, type }),
  getGroupInfo: (id: number) => request('GET', `/groups/${id}`),
  getGroupMembers: (id: number) => request('GET', `/groups/${id}/members`),
  joinGroup: (user_id: number, group_id: number) =>
    request('POST', `/groups/${group_id}/join`, { user_id, group_id }),
  leaveGroup: (user_id: number, group_id: number) =>
    request('POST', `/groups/${group_id}/leave`, { user_id, group_id }),

  // File upload
  uploadFile: async (file: File) => {
    const form = new FormData()
    form.append('file', file)
    const r = await fetch(`${BASE}/files/upload`, {
      method: 'POST',
      headers: { 'Authorization': `Bearer ${token}` },
      body: form,
    })
    const json = await r.json()
    if (json.code !== 0) throw new Error(json.msg || 'upload failed')
    return json.data
  },
}
