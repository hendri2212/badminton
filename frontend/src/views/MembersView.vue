<template>
  <div>
    <header class="safe-top-header sticky top-0 z-20 bg-white/95 backdrop-blur border-b border-slate-200 px-4 py-3.5 space-y-3">
      <div class="flex items-center justify-between gap-2">
        <div>
          <h1 class="text-lg font-extrabold text-slate-900">Anggota Pemain</h1>
          <p class="text-xs text-slate-500">{{ members.length }} pemain terdaftar</p>
        </div>
        <button
          type="button"
          class="rounded-xl bg-emerald-600 px-3.5 py-2 text-xs font-bold text-white active:bg-emerald-700"
          @click="openAdd"
        >
          + Anggota
        </button>
      </div>

      <search>
        <form @submit.prevent="loadMembers">
          <label for="search-member" class="sr-only">Cari nama atau nomor WhatsApp anggota</label>
          <input
            id="search-member"
            v-model="searchQuery"
            type="search"
            placeholder="Cari nama atau no. WA..."
            autocorrect="off"
            autocapitalize="none"
            spellcheck="false"
            class="w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2 text-sm text-slate-900 placeholder:text-slate-400"
            @input="debouncedSearch"
          />
        </form>
      </search>
    </header>

    <div class="p-4">
      <div v-if="loading" class="space-y-2.5">
        <div v-for="n in 4" :key="n" class="h-20 rounded-2xl bg-slate-200/70 animate-pulse"></div>
      </div>

      <div
        v-else-if="!members.length"
        class="rounded-2xl bg-white border border-dashed border-slate-300 p-8 text-center"
      >
        <p class="text-sm font-semibold text-slate-700">Tidak ada anggota ditemukan</p>
        <button
          type="button"
          class="mt-3 rounded-xl bg-emerald-600 px-4 py-2 text-xs font-bold text-white"
          @click="openAdd"
        >
          + Tambah Anggota
        </button>
      </div>

      <ul v-else class="space-y-2.5">
        <li
          v-for="m in members"
          :key="m.id"
          class="rounded-2xl bg-white border border-slate-200/80 p-3.5 shadow-xs"
          :class="{ 'opacity-65': !m.is_active }"
        >
          <div class="flex items-start justify-between gap-3">
            <div class="flex items-center gap-3 min-w-0">
              <div
                class="w-11 h-11 rounded-full flex items-center justify-center text-xs font-extrabold shrink-0"
                :class="m.is_active ? 'bg-emerald-100 text-emerald-800' : 'bg-slate-200 text-slate-600'"
              >
                {{ getInitials(m.name) }}
              </div>
              <div class="min-w-0">
                <div class="flex items-center gap-1.5">
                  <h2 class="font-bold text-slate-900 truncate">{{ m.name }}</h2>
                  <span
                    v-if="!m.is_active"
                    class="rounded-full bg-slate-200 text-slate-600 px-2 py-0.5 text-[10px] font-bold"
                  >
                    Nonaktif
                  </span>
                </div>
                <p class="text-xs text-slate-500 mt-0.5">
                  {{ m.skill_level }}
                  <span v-if="m.phone"> • {{ m.phone }}</span>
                </p>
              </div>
            </div>

            <div class="flex items-center gap-1 shrink-0">
              <button
                type="button"
                class="rounded-xl border border-slate-200 px-2.5 py-1.5 text-xs font-bold text-slate-700 active:bg-slate-100"
                @click="openEdit(m)"
              >
                Edit
              </button>
              <button
                type="button"
                aria-label="Hapus anggota"
                class="rounded-xl border border-rose-200 px-2.5 py-1.5 text-xs font-bold text-rose-600 active:bg-rose-50"
                @click="deleteTarget = m"
              >
                Hapus
              </button>
            </div>
          </div>

          <div class="mt-3 pt-2.5 border-t border-slate-100 flex items-center justify-between text-xs">
            <span class="text-slate-500">Hadir: <strong class="text-slate-800">{{ m.total_attendance }}x</strong></span>
            <span v-if="m.unpaid_total > 0" class="font-bold text-amber-600">
              Belum bayar: {{ formatRupiah(m.unpaid_total) }} ({{ m.unpaid_count }} sesi)
            </span>
            <span v-else class="font-semibold text-emerald-700">Lunas</span>
          </div>
        </li>
      </ul>
    </div>

    <MemberModal
      :open="modalOpen"
      :member="selectedMember"
      :submitting="saving"
      @close="modalOpen = false"
      @submit="handleSave"
    />

    <ConfirmDialog
      :open="Boolean(deleteTarget)"
      title="Hapus Anggota?"
      :message="deleteTarget ? `Hapus ${deleteTarget.name} beserta riwayat kehadirannya?` : ''"
      confirm-text="Hapus"
      :danger="true"
      @close="deleteTarget = null"
      @confirm="handleDelete"
    />
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../services/api'
import { formatRupiah, getInitials } from '../utils/format'
import MemberModal from '../components/MemberModal.vue'
import ConfirmDialog from '../components/ConfirmDialog.vue'

const emit = defineEmits(['toast'])

const loading = ref(true)
const members = ref([])
const searchQuery = ref('')

const modalOpen = ref(false)
const selectedMember = ref(null)
const saving = ref(false)
const deleteTarget = ref(null)

let searchTimer = null

async function loadMembers() {
  loading.value = true
  try {
    const res = await api.getMembers({ q: searchQuery.value })
    members.value = res.data || []
  } catch (err) {
    emit('toast', { message: err.message, type: 'error' })
  } finally {
    loading.value = false
  }
}

function debouncedSearch() {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(loadMembers, 250)
}

function openAdd() {
  selectedMember.value = null
  modalOpen.value = true
}

function openEdit(member) {
  selectedMember.value = member
  modalOpen.value = true
}

async function handleSave(payload) {
  saving.value = true
  try {
    if (selectedMember.value?.id) {
      await api.updateMember(selectedMember.value.id, payload)
      emit('toast', 'Data anggota diperbarui')
    } else {
      await api.createMember(payload)
      emit('toast', 'Anggota baru ditambahkan')
    }
    modalOpen.value = false
    await loadMembers()
  } catch (err) {
    emit('toast', { message: err.message, type: 'error' })
  } finally {
    saving.value = false
  }
}

async function handleDelete() {
  if (!deleteTarget.value) return
  try {
    await api.deleteMember(deleteTarget.value.id)
    emit('toast', `${deleteTarget.value.name} dihapus`)
    deleteTarget.value = null
    await loadMembers()
  } catch (err) {
    emit('toast', { message: err.message, type: 'error' })
  }
}

onMounted(loadMembers)
</script>
