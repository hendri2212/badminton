<template>
  <transition
    enter-active-class="transition duration-200 ease-out"
    enter-from-class="opacity-0 translate-y-3"
    enter-to-class="opacity-100 translate-y-0"
    leave-active-class="transition duration-150 ease-in"
    leave-from-class="opacity-100 translate-y-0"
    leave-to-class="opacity-0 translate-y-3"
  >
    <aside
      v-if="visible"
      aria-label="Pasang aplikasi ke layar utama"
      class="fixed bottom-20 left-1/2 -translate-x-1/2 z-30 w-[calc(100%-1.5rem)] max-w-[26rem]"
    >
      <div class="rounded-2xl bg-slate-900 text-white p-3.5 shadow-xl border border-white/10 flex items-center gap-3">
        <img
          src="/icons/icon-192.png"
          alt="Ikon ShuttleKas"
          width="40"
          height="40"
          class="w-10 h-10 rounded-xl shrink-0"
        />

        <div class="min-w-0 flex-1">
          <p class="text-xs font-bold text-white">Pasang ShuttleKas</p>
          <p v-if="deferredPrompt" class="text-[11px] text-slate-300 mt-0.5 leading-snug">
            Akses lebih cepat langsung dari layar utama HP Anda.
          </p>
          <p v-else-if="isIOS" class="text-[11px] text-slate-300 mt-0.5 leading-snug">
            Tap ikon <strong>Share</strong> lalu pilih <strong>Tambah ke Layar Utama</strong>.
          </p>
        </div>

        <div class="flex items-center gap-1 shrink-0">
          <button
            v-if="deferredPrompt"
            type="button"
            class="rounded-xl bg-emerald-500 px-3 py-2 text-xs font-extrabold text-slate-950 active:bg-emerald-400"
            @click="installApp"
          >
            Pasang
          </button>
          <button
            type="button"
            aria-label="Tutup ajakan pasang aplikasi"
            class="w-9 h-9 rounded-xl flex items-center justify-center text-slate-400 active:bg-white/10"
            @click="dismiss"
          >
            ✕
          </button>
        </div>
      </div>
    </aside>
  </transition>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

const DISMISS_KEY = 'shuttlekas_pwa_install_dismissed'

const deferredPrompt = ref(null)
const isIOS = ref(false)
const isStandalone = ref(false)
const dismissed = ref(false)

const visible = computed(() => {
  if (isStandalone.value || dismissed.value) return false
  return Boolean(deferredPrompt.value) || isIOS.value
})

function handleBeforeInstallPrompt(e) {
  e.preventDefault()
  deferredPrompt.value = e
}

function handleAppInstalled() {
  deferredPrompt.value = null
  isStandalone.value = true
}

async function installApp() {
  if (!deferredPrompt.value) return
  deferredPrompt.value.prompt()
  const { outcome } = await deferredPrompt.value.userChoice
  if (outcome === 'accepted') {
    isStandalone.value = true
  }
  deferredPrompt.value = null
}

function dismiss() {
  dismissed.value = true
  try {
    localStorage.setItem(DISMISS_KEY, '1')
  } catch {
    // ignore storage errors
  }
}

onMounted(() => {
  try {
    dismissed.value = localStorage.getItem(DISMISS_KEY) === '1'
  } catch {
    dismissed.value = false
  }

  isStandalone.value =
    window.matchMedia('(display-mode: standalone)').matches ||
    window.navigator.standalone === true

  const ua = window.navigator.userAgent || ''
  isIOS.value = /iPhone|iPad|iPod/i.test(ua) && !window.MSStream

  window.addEventListener('beforeinstallprompt', handleBeforeInstallPrompt)
  window.addEventListener('appinstalled', handleAppInstalled)
})

onBeforeUnmount(() => {
  window.removeEventListener('beforeinstallprompt', handleBeforeInstallPrompt)
  window.removeEventListener('appinstalled', handleAppInstalled)
})
</script>
