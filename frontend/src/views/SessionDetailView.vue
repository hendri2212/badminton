<template>
  <div>
    <!-- Sticky Header -->
    <header class="safe-top-header sticky top-0 z-20 bg-white/95 backdrop-blur border-b border-slate-200 px-3 py-3 flex items-center justify-between gap-2">
      <div class="flex items-center gap-2 min-w-0">
        <router-link
          to="/sessions"
          aria-label="Kembali ke daftar sesi"
          class="w-10 h-10 rounded-xl flex items-center justify-center text-slate-700 active:bg-slate-100 shrink-0"
        >
          ←
        </router-link>
        <div class="min-w-0">
          <h1 class="text-base font-extrabold text-slate-900 truncate">
            {{ session?.title || 'Detail Sesi' }}
          </h1>
          <p v-if="session" class="text-xs text-slate-500 truncate">
            {{ formatDateID(session.session_date) }}
            <span v-if="session.location"> • {{ session.location }}</span>
          </p>
        </div>
      </div>

      <div v-if="session" class="flex items-center gap-1 shrink-0">
        <button
          type="button"
          class="rounded-xl border border-slate-200 px-3 py-2 text-xs font-bold text-slate-700 active:bg-slate-100"
          @click="openEditModal = true"
        >
          Edit
        </button>
        <button
          type="button"
          aria-label="Hapus sesi"
          class="rounded-xl border border-rose-200 px-2.5 py-2 text-xs font-bold text-rose-600 active:bg-rose-50"
          @click="confirmDeleteOpen = true"
        >
          Hapus
        </button>
      </div>
    </header>

    <div v-if="loading" class="p-4 space-y-3">
      <div class="h-36 rounded-2xl bg-slate-200/70 animate-pulse"></div>
      <div class="h-44 rounded-2xl bg-slate-200/70 animate-pulse"></div>
    </div>

    <div v-else-if="session" class="p-4 space-y-5">
      <!-- Financial & Shuttlecock Summary Card -->
      <section class="rounded-3xl bg-slate-900 text-white p-4 shadow-sm space-y-3.5">
        <div class="flex items-center justify-between gap-2">
          <span class="rounded-full bg-emerald-500/20 text-emerald-300 px-2.5 py-1 text-xs font-bold">
            {{ formatRupiah(session.shuttlecock_price) }} / bola
          </span>
          <span class="text-xs text-slate-300">
            {{ session.present_count }} hadir • {{ session.paid_count }}/{{ session.present_count }} lunas
          </span>
        </div>

        <div class="grid grid-cols-3 gap-2 text-center">
          <div class="rounded-2xl bg-white/10 p-2.5">
            <p class="text-[11px] text-slate-300">Total Bola</p>
            <p class="text-sm font-extrabold text-emerald-300 mt-0.5">{{ session.total_balls_used }} bola</p>
          </div>
          <div class="rounded-2xl bg-white/5 p-2.5">
            <p class="text-[11px] text-slate-400">Terkumpul</p>
            <p class="text-sm font-extrabold text-white mt-0.5">{{ formatRupiah(session.total_collected) }}</p>
          </div>
          <div class="rounded-2xl bg-white/5 p-2.5">
            <p class="text-[11px] text-slate-400">Belum Bayar</p>
            <p class="text-sm font-extrabold text-amber-300 mt-0.5">{{ formatRupiah(session.total_unpaid) }}</p>
          </div>
        </div>

        <p v-if="session.notes" class="text-xs text-slate-300 bg-white/5 rounded-xl px-3 py-2">
          Catatan: {{ session.notes }}
        </p>
      </section>

      <!-- Tab Switcher: Iuran per Pemain vs Checklist Absensi -->
      <div class="grid grid-cols-2 gap-1.5 rounded-2xl bg-slate-200/80 p-1">
        <button
          type="button"
          class="rounded-xl py-2 text-sm font-bold transition-colors"
          :class="activeTab === 'payment' ? 'bg-white text-slate-900 shadow-xs' : 'text-slate-600'"
          @click="activeTab = 'payment'"
        >
          Bola & Iuran ({{ attendances.length }})
        </button>
        <button
          type="button"
          class="rounded-xl py-2 text-sm font-bold transition-colors"
          :class="activeTab === 'checkin' ? 'bg-white text-slate-900 shadow-xs' : 'text-slate-600'"
          @click="activeTab = 'checkin'"
        >
          Absen Pemain
        </button>
      </div>

      <!-- Tab 1: Daftar Pemakaian Bola & Status Bayar per Pemain -->
      <section v-if="activeTab === 'payment'" aria-label="Daftar Pemakaian Bola dan Iuran">
        <div
          v-if="!attendances.length"
          class="rounded-2xl bg-white border border-dashed border-slate-300 p-6 text-center"
        >
          <p class="text-sm font-semibold text-slate-700">Belum ada pemain yang diabsen</p>
          <p class="text-xs text-slate-500 mt-1">Pindah ke tab "Absen Pemain" untuk menandai siapa saja yang hadir.</p>
          <button
            type="button"
            class="mt-3 rounded-xl bg-emerald-600 px-4 py-2 text-xs font-bold text-white"
            @click="activeTab = 'checkin'"
          >
            Buka Absensi
          </button>
        </div>

        <ul v-else class="space-y-3">
          <li
            v-for="item in attendances"
            :key="item.id"
            class="rounded-2xl bg-white border p-3.5 space-y-3 transition-colors"
            :class="item.payment_status === 'paid' ? 'border-emerald-200 bg-emerald-50/30' : 'border-slate-200'"
          >
            <!-- Top Row: Avatar, Name, Payment Toggle -->
            <div class="flex items-center justify-between gap-2.5">
              <div class="flex items-center gap-3 min-w-0">
                <div
                  class="w-10 h-10 rounded-full flex items-center justify-center text-xs font-extrabold shrink-0"
                  :class="
                    item.payment_status === 'paid'
                      ? 'bg-emerald-100 text-emerald-800'
                      : 'bg-amber-100 text-amber-800'
                  "
                >
                  {{ getInitials(item.member_name) }}
                </div>
                <div class="min-w-0">
                  <p class="font-bold text-slate-900 truncate">{{ item.member_name }}</p>
                  <button
                    type="button"
                    class="text-xs font-bold text-emerald-700 underline decoration-dotted underline-offset-2 min-h-0 py-0.5"
                    @click="openFeeEditor(item)"
                  >
                    {{ formatRupiah(item.fee_amount) }}
                  </button>
                </div>
              </div>

              <button
                type="button"
                class="shrink-0 rounded-xl px-3.5 py-2 text-xs font-bold transition-colors"
                :class="
                  item.payment_status === 'paid'
                    ? 'bg-emerald-600 text-white active:bg-emerald-700'
                    : 'bg-amber-100 text-amber-900 active:bg-amber-200'
                "
                @click="togglePayment(item)"
              >
                {{ item.payment_status === 'paid' ? '✓ Lunas' : 'Belum Bayar' }}
              </button>
            </div>

            <!-- Bottom Row: Per-Player Shuttlecock Stepper -->
            <div class="flex items-center justify-between rounded-xl bg-slate-50 px-3 py-2 border border-slate-100">
              <div class="text-xs text-slate-600">
                <span class="font-semibold text-slate-800">Bola dipakai</span>
                <span class="block text-[11px] text-slate-500">
                  {{ item.balls_used }} × {{ formatRupiah(session.shuttlecock_price) }}
                </span>
              </div>

              <div class="flex items-center gap-2">
                <button
                  type="button"
                  :aria-label="`Kurangi bola untuk ${item.member_name}`"
                  :disabled="item.balls_used <= 0 || updatingAttendanceId === item.id"
                  class="w-10 h-10 rounded-xl bg-white border border-slate-200 text-lg font-bold text-slate-700 active:bg-slate-100 disabled:opacity-40"
                  @click="adjustMemberBalls(item, -1)"
                >
                  −
                </button>
                <span class="min-w-[2.5rem] text-center text-sm font-extrabold text-slate-900">
                  {{ item.balls_used }}
                </span>
                <button
                  type="button"
                  :aria-label="`Tambah bola untuk ${item.member_name}`"
                  :disabled="updatingAttendanceId === item.id"
                  class="w-10 h-10 rounded-xl bg-emerald-600 text-lg font-bold text-white active:bg-emerald-700 disabled:opacity-40"
                  @click="adjustMemberBalls(item, 1)"
                >
                  +
                </button>
              </div>
            </div>
          </li>
        </ul>
      </section>

      <!-- Tab 2: Checklist Kehadiran Anggota -->
      <section v-else aria-label="Checklist Kehadiran Pemain">
        <p class="text-xs text-slate-500 mb-3">
          Tap nama pemain untuk menandai hadir/tidak hadir. Pemain yang baru hadir otomatis tercatat 1 bola (bisa diubah di tab Bola & Iuran).
        </p>

        <ul class="space-y-2">
          <li v-for="m in activeMembers" :key="m.id">
            <button
              type="button"
              :disabled="togglingMemberId === m.id"
              class="w-full rounded-2xl border p-3.5 flex items-center justify-between gap-3 text-left transition-colors active:scale-[0.99]"
              :class="
                isMemberPresent(m.id)
                  ? 'bg-emerald-50 border-emerald-500'
                  : 'bg-white border-slate-200'
              "
              @click="toggleMemberPresence(m)"
            >
              <div class="flex items-center gap-3 min-w-0">
                <div
                  class="w-10 h-10 rounded-full flex items-center justify-center text-xs font-extrabold shrink-0"
                  :class="
                    isMemberPresent(m.id)
                      ? 'bg-emerald-600 text-white'
                      : 'bg-slate-100 text-slate-600'
                  "
                >
                  {{ isMemberPresent(m.id) ? '✓' : getInitials(m.name) }}
                </div>
                <div class="min-w-0">
                  <p class="font-bold text-slate-900 truncate">{{ m.name }}</p>
                  <p class="text-xs text-slate-500">{{ m.skill_level }}</p>
                </div>
              </div>

              <span
                class="rounded-full px-2.5 py-1 text-xs font-bold shrink-0"
                :class="
                  isMemberPresent(m.id)
                    ? 'bg-emerald-600 text-white'
                    : 'bg-slate-100 text-slate-500'
                "
              >
                {{ isMemberPresent(m.id) ? 'Hadir' : 'Absen' }}
              </span>
            </button>
          </li>
        </ul>
      </section>
    </div>

    <!-- Edit Session Modal -->
    <SessionModal
      :open="openEditModal"
      :session="session"
      :submitting="savingSession"
      @close="openEditModal = false"
      @submit="handleUpdateSession"
    />

    <!-- Custom Fee / Balls Dialog -->
    <dialog ref="feeDialogRef" aria-labelledby="fee-dialog-title" @close="editingFeeItem = null">
      <div class="bg-white rounded-3xl p-5 shadow-2xl border border-slate-100">
        <h1 id="fee-dialog-title" class="text-base font-bold text-slate-900">
          Ubah Nominal Iuran Manual
        </h1>
        <p v-if="editingFeeItem" class="text-xs text-slate-500 mt-0.5">
          Pemain: {{ editingFeeItem.member_name }} ({{ editingFeeItem.balls_used }} bola)
        </p>
        <form class="mt-4 space-y-4" @submit.prevent="saveCustomFee">
          <div>
            <label for="custom-fee-input" class="block text-sm font-semibold text-slate-700 mb-1">
              Nominal (Rp)
            </label>
            <input
              id="custom-fee-input"
              v-model.number="customFeeValue"
              type="number"
              inputmode="numeric"
              min="0"
              step="500"
              required
              autofocus
              class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-slate-900"
            />
          </div>
          <div class="grid grid-cols-2 gap-2.5">
            <button
              type="button"
              class="rounded-xl border border-slate-200 px-4 py-2.5 text-sm font-semibold text-slate-700"
              @click="feeDialogRef?.close()"
            >
              Batal
            </button>
            <button
              type="submit"
              class="rounded-xl bg-emerald-600 px-4 py-2.5 text-sm font-semibold text-white"
            >
              Simpan
            </button>
          </div>
        </form>
      </div>
    </dialog>

    <!-- Confirm Delete Session -->
    <ConfirmDialog
      :open="confirmDeleteOpen"
      title="Hapus Sesi Latihan?"
      message="Seluruh data kehadiran, jumlah bola, dan catatan iuran pada sesi ini akan ikut terhapus."
      confirm-text="Hapus Sesi"
      :danger="true"
      @close="confirmDeleteOpen = false"
      @confirm="handleDeleteSession"
    />
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../services/api'
import { formatDateID, formatRupiah, getInitials } from '../utils/format'
import SessionModal from '../components/SessionModal.vue'
import ConfirmDialog from '../components/ConfirmDialog.vue'

const emit = defineEmits(['toast'])
const route = useRoute()
const router = useRouter()

const sessionId = computed(() => Number(route.params.id))
const loading = ref(true)
const session = ref(null)
const attendances = ref([])
const activeMembers = ref([])
const activeTab = ref('payment')

const openEditModal = ref(false)
const savingSession = ref(false)
const updatingAttendanceId = ref(null)
const togglingMemberId = ref(null)
const confirmDeleteOpen = ref(false)

const feeDialogRef = ref(null)
const editingFeeItem = ref(null)
const customFeeValue = ref(0)

const presentMemberIds = computed(() => new Set(attendances.value.map((a) => a.member_id)))

function isMemberPresent(memberId) {
  return presentMemberIds.value.has(memberId)
}

async function refreshSessionDetail() {
  const detailRes = await api.getSessionDetail(sessionId.value)
  session.value = detailRes.data.session
  attendances.value = detailRes.data.attendances || []
}

async function loadAll() {
  loading.value = true
  try {
    const [detailRes, membersRes] = await Promise.all([
      api.getSessionDetail(sessionId.value),
      api.getMembers({ activeOnly: true })
    ])
    session.value = detailRes.data.session
    attendances.value = detailRes.data.attendances || []
    activeMembers.value = membersRes.data || []
  } catch (err) {
    emit('toast', { message: err.message, type: 'error' })
  } finally {
    loading.value = false
  }
}

async function toggleMemberPresence(member) {
  togglingMemberId.value = member.id
  const nextState = !isMemberPresent(member.id)
  try {
    const res = await api.toggleAttendance(sessionId.value, member.id, nextState)
    session.value = res.data.session
    attendances.value = res.data.attendances || []
  } catch (err) {
    emit('toast', { message: err.message, type: 'error' })
  } finally {
    togglingMemberId.value = null
  }
}

async function adjustMemberBalls(item, delta) {
  const nextBalls = Math.max(0, item.balls_used + delta)
  updatingAttendanceId.value = item.id
  try {
    await api.updateAttendance(item.id, { balls_used: nextBalls })
    await refreshSessionDetail()
  } catch (err) {
    emit('toast', { message: err.message, type: 'error' })
  } finally {
    updatingAttendanceId.value = null
  }
}

async function togglePayment(item) {
  const nextStatus = item.payment_status === 'paid' ? 'unpaid' : 'paid'
  try {
    await api.updateAttendance(item.id, { payment_status: nextStatus })
    await refreshSessionDetail()
    emit('toast', nextStatus === 'paid' ? `${item.member_name} ditandai Lunas` : `Status ${item.member_name} diubah ke Belum Bayar`)
  } catch (err) {
    emit('toast', { message: err.message, type: 'error' })
  }
}

async function handleUpdateSession(payload) {
  savingSession.value = true
  try {
    const res = await api.updateSession(sessionId.value, payload)
    session.value = res.data.session
    attendances.value = res.data.attendances || []
    openEditModal.value = false
    emit('toast', 'Sesi latihan diperbarui')
  } catch (err) {
    emit('toast', { message: err.message, type: 'error' })
  } finally {
    savingSession.value = false
  }
}

function openFeeEditor(item) {
  editingFeeItem.value = item
  customFeeValue.value = item.fee_amount
  feeDialogRef.value?.showModal()
}

async function saveCustomFee() {
  if (!editingFeeItem.value) return
  try {
    await api.updateAttendance(editingFeeItem.value.id, { fee_amount: Number(customFeeValue.value || 0) })
    feeDialogRef.value?.close()
    await refreshSessionDetail()
    emit('toast', 'Nominal iuran diperbarui')
  } catch (err) {
    emit('toast', { message: err.message, type: 'error' })
  }
}

async function handleDeleteSession() {
  try {
    await api.deleteSession(sessionId.value)
    emit('toast', 'Sesi latihan dihapus')
    router.replace('/sessions')
  } catch (err) {
    emit('toast', { message: err.message, type: 'error' })
  }
}

onMounted(loadAll)
</script>
