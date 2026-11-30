<template>
  <nav
    aria-label="Navigasi Utama"
    class="safe-bottom-nav fixed bottom-0 left-1/2 -translate-x-1/2 z-30 w-full max-w-md bg-white/95 backdrop-blur border-t border-slate-200 px-2 pt-1.5"
  >
    <ul class="grid grid-cols-3 gap-1">
      <li v-for="item in items" :key="item.to">
        <router-link
          :to="item.to"
          class="flex flex-col items-center justify-center gap-0.5 rounded-xl py-1.5 text-xs font-semibold transition-colors"
          :class="isActive(item) ? 'text-emerald-700 bg-emerald-50' : 'text-slate-500 active:bg-slate-100'"
          :aria-current="isActive(item) ? 'page' : undefined"
        >
          <span class="w-6 h-6 flex items-center justify-center" aria-hidden="true" v-html="item.icon"></span>
          <span>{{ item.label }}</span>
        </router-link>
      </li>
    </ul>
  </nav>
</template>

<script setup>
import { useRoute } from 'vue-router'

const route = useRoute()

const items = [
  {
    label: 'Ringkasan',
    to: '/',
    match: (path) => path === '/',
    icon: `<svg xmlns="http://www.w3.org/2000/svg" class="w-5 h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 10.5 12 3l9 7.5"/><path d="M5 9.5V20a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1V9.5"/><path d="M9 21v-6h6v6"/></svg>`
  },
  {
    label: 'Latihan',
    to: '/sessions',
    match: (path) => path.startsWith('/sessions'),
    icon: `<svg xmlns="http://www.w3.org/2000/svg" class="w-5 h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="18" rx="2"/><path d="M16 2v4"/><path d="M8 2v4"/><path d="M3 10h18"/><path d="m9 16 2 2 4-4"/></svg>`
  },
  {
    label: 'Anggota',
    to: '/members',
    match: (path) => path.startsWith('/members'),
    icon: `<svg xmlns="http://www.w3.org/2000/svg" class="w-5 h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/></svg>`
  }
]

function isActive(item) {
  return item.match(route.path)
}
</script>
