import { createRouter, createWebHistory } from 'vue-router'
import DashboardView from '../views/DashboardView.vue'
import SessionsView from '../views/SessionsView.vue'
import SessionDetailView from '../views/SessionDetailView.vue'
import MembersView from '../views/MembersView.vue'

const routes = [
  {
    path: '/',
    name: 'dashboard',
    component: DashboardView,
    meta: { title: 'Ringkasan' }
  },
  {
    path: '/sessions',
    name: 'sessions',
    component: SessionsView,
    meta: { title: 'Sesi Latihan' }
  },
  {
    path: '/sessions/:id',
    name: 'session-detail',
    component: SessionDetailView,
    meta: { title: 'Absensi & Iuran' }
  },
  {
    path: '/members',
    name: 'members',
    component: MembersView,
    meta: { title: 'Anggota' }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior() {
    return { top: 0 }
  }
})

export default router
