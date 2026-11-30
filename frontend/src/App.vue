<template>
  <div class="min-h-dvh w-full max-w-md mx-auto bg-slate-50 shadow-sm flex flex-col relative">
    <ToastBanner :message="toast.message" :type="toast.type" />

    <main class="flex-1 pb-24">
      <router-view @toast="showToast" />
    </main>

    <InstallPwaBanner />
    <BottomNav />
  </div>
</template>

<script setup>
import { reactive } from 'vue'
import BottomNav from './components/BottomNav.vue'
import ToastBanner from './components/ToastBanner.vue'
import InstallPwaBanner from './components/InstallPwaBanner.vue'

const toast = reactive({
  message: '',
  type: 'success'
})

let timer = null

function showToast(payload) {
  if (typeof payload === 'string') {
    toast.message = payload
    toast.type = 'success'
  } else {
    toast.message = payload.message || ''
    toast.type = payload.type || 'success'
  }
  clearTimeout(timer)
  timer = setTimeout(() => {
    toast.message = ''
  }, 2800)
}
</script>
