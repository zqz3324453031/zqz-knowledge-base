import { createRouter, createWebHistory } from 'vue-router'
import Documents from '../views/Documents.vue'
import Chat from '../views/Chat.vue'

const routes = [
  {
    path: '/',
    name: 'chat',
    component: Chat,
    meta: { title: '对话' },
  },
  {
    path: '/documents',
    name: 'documents',
    component: Documents,
    meta: { title: '文档管理' },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

export default router
