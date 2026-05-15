import { createApp } from 'vue'
import { createRouter, createWebHashHistory, type NavigationGuardNext, type RouteLocationNormalized } from 'vue-router'
import App from './App.vue'
import LoginView from './views/LoginView.vue'
import ChatView from './views/ChatView.vue'
import { getToken } from './api'

const routes = [
  { path: '/', redirect: '/chat' },
  { path: '/login', component: LoginView, meta: { guest: true } },
  { path: '/chat', component: ChatView, meta: { auth: true } },
]

const router = createRouter({ history: createWebHashHistory(), routes })

// 路由守卫：未登录 → /login，已登录 → /chat
router.beforeEach((to: RouteLocationNormalized, _from: RouteLocationNormalized, next: NavigationGuardNext) => {
  const token = getToken()
  if (to.meta.auth && !token) return next('/login')
  if (to.meta.guest && token) return next('/chat')
  next()
})

createApp(App).use(router).mount('#app')
