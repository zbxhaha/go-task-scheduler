import { createRouter, createWebHistory } from 'vue-router'
import TaskList from './views/TaskList.vue'

const routes = [
  {
    path: '/tasks',
    name: 'TaskList',
    component: TaskList
  },
  {
    path: '/',
    redirect: '/tasks'
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router