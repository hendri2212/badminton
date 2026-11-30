<template>
  <div>
    <header class="safe-top-header sticky top-0 z-20 bg-white/95 backdrop-blur border-b border-slate-200 px-4 py-3.5 flex items-center justify-between gap-2">
      <div>
        <h1 class="text-lg font-extrabold text-slate-900">Sesi Latihan</h1>
        <p class="text-xs text-slate-500">Catat kehadiran & pemakaian bola per pemain</p>
      </div>
      <button
        type="button"
        class="rounded-xl bg-emerald-600 px-3.5 py-2 text-xs font-bold text-white active:bg-emerald-700"
        @click="openModal = true"
      >
        + Sesi
      </button>
    </header>

    <div class="p-4">
      <div v-if="loading" class="space-y-3">
        <div v-for="n in 3" :key="n" class="h-28 rounded-2xl bg-slate-200/70 animate-pulse"></div>
      </div>

      <div
        v-else-if="!sessions.length"
        class="rounded-2xl bg-white border border-dashed border-slate-300 p-8 text-center"
      >
        <p class="text-sm font-semibold text-slate-700">Belum ada sesi latihan</p>
        <p class="text-xs text-slate-500 mt-1">Buat sesi baru untuk mulai mencatat kehadiran & jumlah bola tiap pemain.</p>
        <button
          type="button"
          class="mt-4 rounded-xl bg-emerald-600 px-4 py-2.5 text-sm font-bold text-white"
          @click="openModal = true"
        >
          + Buat Sesi Latihan
        </button>
      </div>

      <ul v-else class="space-y-3">
        <li v-for="s in sessions" :key="s.id">
          <router-link
            :to="`/sessions/${s.id}`"
            class="block rounded-2xl bg-white border border-slate-200/80 p-4 shadow-xs active:bg-slate-50 transition-colors"
          >
            <div class="flex items-start justify-between gap-2">
              <div class="min-w-0">
                <span class="inline-block text-xs font-bold text-emerald-700">
                  {{ formatDateID(s.session_date) }}
                </span>
                <h2 class="text-base font-bold text-slate-900 mt-0.5">{{ s.title }}</h2>
                <p v-if="s.location" class="text-xs text-slate-500 mt-0.5">{{ s.location }}</p>
              </div>
              <span class="shrink-0 rounded-full bg-emerald-50 text-emerald-800 px-2.5 py-1 text-[11px] font-bold">
                {{ formatRupiah(s.shuttlecock_price) }}/bola
              </span>
            </div>

            <div class="mt-3.5 grid grid-cols-3 gap-2 rounded-xl bg-slate-50 p-2.5 text-center">
              <div>
                <p class="text-[11px] text-slate-500">Hadir</p>
                <p class="text-sm font-extrabold text-slate-900">{{ s.present_count }} org</p>
              </div>
              <div>
                <p class="text-[11px] text-slate-500">Total Bola</p>
                <p class="text-sm font-extrabold text-emerald-700">{{ s.total_balls_used }} bola</p>
              </div>
              <div>
                <p class="text-[11px] text-slate-500">Lunas</p>
                <p class="text-sm font-extrabold" :class="s.total_unpaid > 0 ? 'text-amber-600' : 'text-emerald-700'">
                  {{ s.paid_count }}/{{ s.present_count }}
                </p>
              </div>
            </div>
          </router-link>
        </li>
      </ul>
    </div>

    <SessionModal
      :open="openModal"
      :submitting="saving"
      @close="openModal = false"
      @submit="handleCreate"
    />
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../services/api'
import { formatDateID, formatRupiah } from '../utils/format'
import SessionModal from '../components/SessionModal.vue'

const emit = defineEmits(['toast'])
const router = useRouter()

const loading = ref(true)
const sessions = ref([])
const openModal = ref(false)
const saving = ref(false)

async function loadSessions() {
  loading.value = true
  try {
    const res = await api.getSessions()
    sessions.value = res.data || []
  } catch (err) {
    emit('toast', { message: err.message, type: 'error' })
  } finally {
    loading.value = false
  }
}

async function handleCreate(payload) {
  saving.value = true
  try {
    const res = await api.createSession(payload)
    openModal.value = false
    emit('toast', 'Sesi latihan berhasil dibuat')
    router.push(`/sessions/${res.data.id}`)
  } catch (err) {
    emit('toast', { message: err.message, type: 'error' })
  } finally {
    saving.value = false
  }
}

onMounted(loadSessions)
</script>
