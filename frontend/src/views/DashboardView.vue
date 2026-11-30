<template>
  <div>
    <!-- Mobile Top Header -->
    <header class="safe-top-header bg-emerald-600 text-white px-5 pt-5 pb-7 rounded-b-[2rem] shadow-sm">
      <div class="flex items-center justify-between gap-3">
        <div>
          <p class="text-xs font-medium text-emerald-100 uppercase tracking-wider">ShuttleKas</p>
          <h1 class="text-xl font-extrabold tracking-tight mt-0.5">Kas & Absensi Badminton</h1>
        </div>
        <button
          type="button"
          class="rounded-2xl bg-white/15 px-3.5 py-2 text-xs font-bold text-white backdrop-blur active:bg-white/25"
          @click="openCreateSession = true"
        >
          + Sesi Baru
        </button>
      </div>

      <!-- Summary Cards -->
      <div class="grid grid-cols-2 gap-3 mt-5">
        <div class="rounded-2xl bg-white/15 backdrop-blur p-3.5 border border-white/15">
          <p class="text-xs text-emerald-100 font-medium">Iuran Terkumpul</p>
          <p class="text-lg font-extrabold mt-1">{{ formatRupiah(summary.total_collected) }}</p>
        </div>
        <div class="rounded-2xl bg-white text-slate-900 p-3.5 shadow-sm">
          <p class="text-xs text-slate-500 font-medium">Belum Lunas</p>
          <p class="text-lg font-extrabold text-amber-600 mt-1">{{ formatRupiah(summary.total_unpaid) }}</p>
        </div>
      </div>

      <div class="grid grid-cols-2 gap-3 mt-3">
        <div class="rounded-xl bg-emerald-700/50 px-3.5 py-2 flex items-center justify-between text-xs">
          <span class="text-emerald-100">Pemain Aktif</span>
          <span class="font-bold text-white">{{ summary.active_members }} orang</span>
        </div>
        <div class="rounded-xl bg-emerald-700/50 px-3.5 py-2 flex items-center justify-between text-xs">
          <span class="text-emerald-100">Total Sesi</span>
          <span class="font-bold text-white">{{ summary.total_sessions }} kali</span>
        </div>
      </div>
    </header>

    <div class="px-4 mt-5 space-y-6">
      <div v-if="loading" class="space-y-3">
        <div class="h-24 rounded-2xl bg-slate-200/70 animate-pulse"></div>
        <div class="h-24 rounded-2xl bg-slate-200/70 animate-pulse"></div>
      </div>

      <template v-else>
        <!-- Visual Grafik Kehadiran -->
        <AttendanceChartCard
          :sessions="summary.recent_sessions"
          :member-stats="summary.member_attendance"
          :total-sessions="summary.total_sessions"
        />

        <!-- Tunggakan Belum Bayar -->
        <section aria-labelledby="arrears-heading">
          <div class="flex items-center justify-between mb-2.5">
            <h2 id="arrears-heading" class="text-base font-bold text-slate-900">
              Belum Bayar Iuran
            </h2>
            <span
              v-if="summary.member_arrears.length"
              class="rounded-full bg-amber-100 text-amber-800 px-2.5 py-0.5 text-xs font-bold"
            >
              {{ summary.member_arrears.length }} orang
            </span>
          </div>

          <div
            v-if="!summary.member_arrears.length"
            class="rounded-2xl bg-white border border-slate-200/80 p-4 text-center text-sm text-slate-500"
          >
            Semua iuran bola anggota sudah lunas!
          </div>

          <ul v-else class="space-y-2.5">
            <li
              v-for="item in summary.member_arrears"
              :key="item.member_id"
              class="rounded-2xl bg-white border border-slate-200/80 p-3.5 flex items-center justify-between gap-3 shadow-xs"
            >
              <div class="min-w-0">
                <p class="font-bold text-slate-900 truncate">{{ item.member_name }}</p>
                <p class="text-xs text-slate-500 mt-0.5">
                  {{ item.unpaid_count }} sesi •
                  <span class="font-bold text-amber-600">{{ formatRupiah(item.unpaid_total) }}</span>
                </p>
              </div>
              <div class="flex items-center gap-1.5 shrink-0">
                <a
                  v-if="item.member_phone"
                  :href="buildWhatsAppLink(item)"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="rounded-xl bg-emerald-50 text-emerald-700 px-3 py-2 text-xs font-bold active:bg-emerald-100"
                >
                  WA
                </a>
                <button
                  type="button"
                  class="rounded-xl bg-slate-900 text-white px-3 py-2 text-xs font-bold active:bg-slate-800"
                  @click="askSettle(item)"
                >
                  Lunasi
                </button>
              </div>
            </li>
          </ul>
        </section>

        <!-- Sesi Latihan Terbaru -->
        <section aria-labelledby="recent-sessions-heading">
          <div class="flex items-center justify-between mb-2.5">
            <h2 id="recent-sessions-heading" class="text-base font-bold text-slate-900">
              Latihan Terbaru
            </h2>
            <router-link to="/sessions" class="text-xs font-bold text-emerald-700 py-1">
              Lihat semua →
            </router-link>
          </div>

          <div
            v-if="!summary.recent_sessions.length"
            class="rounded-2xl bg-white border border-dashed border-slate-300 p-5 text-center"
          >
            <p class="text-sm text-slate-500">Belum ada sesi latihan tercatat.</p>
            <button
              type="button"
              class="mt-3 rounded-xl bg-emerald-600 px-4 py-2 text-xs font-bold text-white"
              @click="openCreateSession = true"
            >
              Buat Sesi Pertama
            </button>
          </div>

          <ul v-else class="space-y-2.5">
            <li v-for="s in summary.recent_sessions" :key="s.id">
              <router-link
                :to="`/sessions/${s.id}`"
                class="block rounded-2xl bg-white border border-slate-200/80 p-4 active:bg-slate-50 transition-colors"
              >
                <div class="flex items-start justify-between gap-2">
                  <div class="min-w-0">
                    <p class="text-xs font-semibold text-emerald-700">{{ formatDateID(s.session_date) }}</p>
                    <h3 class="font-bold text-slate-900 mt-0.5">{{ s.title }}</h3>
                    <p v-if="s.location" class="text-xs text-slate-500 mt-0.5">{{ s.location }}</p>
                  </div>
                  <span
                    class="shrink-0 rounded-full px-2.5 py-1 text-[11px] font-bold"
                    :class="
                      s.total_unpaid === 0 && s.present_count > 0
                        ? 'bg-emerald-100 text-emerald-800'
                        : 'bg-slate-100 text-slate-700'
                    "
                  >
                    {{ s.paid_count }}/{{ s.present_count }} lunas
                  </span>
                </div>
                <div class="mt-3 pt-2.5 border-t border-slate-100 flex items-center justify-between text-xs">
                  <span class="text-slate-500">
                    {{ s.total_balls_used }} bola • {{ formatRupiah(s.shuttlecock_price) }}/bola
                  </span>
                  <span class="font-bold text-slate-800">
                    Total {{ formatRupiah(s.total_fee) }}
                  </span>
                </div>
              </router-link>
            </li>
          </ul>
        </section>
      </template>
    </div>

    <SessionModal
      :open="openCreateSession"
      :submitting="savingSession"
      @close="openCreateSession = false"
      @submit="handleCreateSession"
    />

    <ConfirmDialog
      :open="Boolean(settleTarget)"
      title="Tandai Semua Lunas?"
      :message="
        settleTarget
          ? `Lunasi seluruh tunggakan ${settleTarget.member_name} sebesar ${formatRupiah(settleTarget.unpaid_total)} (${settleTarget.unpaid_count} sesi)?`
          : ''
      "
      confirm-text="Ya, Lunas"
      @close="settleTarget = null"
      @confirm="confirmSettle"
    />
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../services/api'
import { formatDateID, formatRupiah, normalizeWhatsAppPhone } from '../utils/format'
import SessionModal from '../components/SessionModal.vue'
import ConfirmDialog from '../components/ConfirmDialog.vue'
import AttendanceChartCard from '../components/AttendanceChartCard.vue'

const emit = defineEmits(['toast'])
const router = useRouter()

const loading = ref(true)
const summary = ref({
  active_members: 0,
  total_sessions: 0,
  total_collected: 0,
  total_unpaid: 0,
  recent_sessions: [],
  member_arrears: [],
  member_attendance: []
})

const openCreateSession = ref(false)
const savingSession = ref(false)
const settleTarget = ref(null)

async function loadDashboard() {
  loading.value = true
  try {
    const res = await api.getDashboard()
    summary.value = res.data
  } catch (err) {
    emit('toast', { message: err.message, type: 'error' })
  } finally {
    loading.value = false
  }
}

async function handleCreateSession(payload) {
  savingSession.value = true
  try {
    const res = await api.createSession(payload)
    openCreateSession.value = false
    emit('toast', 'Sesi latihan berhasil dibuat')
    router.push(`/sessions/${res.data.id}`)
  } catch (err) {
    emit('toast', { message: err.message, type: 'error' })
  } finally {
    savingSession.value = false
  }
}

function askSettle(item) {
  settleTarget.value = item
}

async function confirmSettle() {
  if (!settleTarget.value) return
  try {
    await api.settleMemberArrears(settleTarget.value.member_id)
    emit('toast', `Tunggakan ${settleTarget.value.member_name} ditandai lunas`)
    settleTarget.value = null
    await loadDashboard()
  } catch (err) {
    emit('toast', { message: err.message, type: 'error' })
  }
}

function buildWhatsAppLink(item) {
  const phone = normalizeWhatsAppPhone(item.member_phone)
  const text = encodeURIComponent(
    `Halo ${item.member_name}, pengingat iuran bola badminton untuk ${item.unpaid_count} sesi latihan sebesar ${formatRupiah(item.unpaid_total)}. Terima kasih!`
  )
  return `https://wa.me/${phone}?text=${text}`
}

onMounted(loadDashboard)
</script>
