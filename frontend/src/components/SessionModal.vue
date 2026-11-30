<template>
  <dialog ref="dialogRef" aria-labelledby="session-modal-title" @close="onNativeClose">
    <div class="bg-white rounded-3xl p-5 shadow-2xl border border-slate-100 max-h-[88dvh] overflow-y-auto">
      <div class="flex items-center justify-between gap-2 mb-4">
        <h1 id="session-modal-title" class="text-lg font-bold text-slate-900">
          {{ isEdit ? 'Edit Sesi Latihan' : 'Buat Sesi Latihan' }}
        </h1>
        <button
          type="button"
          aria-label="Tutup modal"
          class="w-10 h-10 rounded-full flex items-center justify-center text-slate-500 active:bg-slate-100"
          @click="close"
        >
          ✕
        </button>
      </div>

      <form class="space-y-4" @submit.prevent="handleSubmit">
        <div>
          <label for="session-title" class="block text-sm font-semibold text-slate-700 mb-1">
            Nama Sesi <span class="text-rose-600" aria-hidden="true">*</span>
          </label>
          <input
            id="session-title"
            v-model.trim="form.title"
            name="title"
            type="text"
            required
            autofocus
            placeholder="Contoh: Latihan Rutin Selasa"
            class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-slate-900"
          />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="session-date" class="block text-sm font-semibold text-slate-700 mb-1">
              Tanggal <span class="text-rose-600" aria-hidden="true">*</span>
            </label>
            <input
              id="session-date"
              v-model="form.session_date"
              name="session_date"
              type="date"
              required
              class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-slate-900"
            />
          </div>
          <div>
            <label for="session-location" class="block text-sm font-semibold text-slate-700 mb-1">
              GOR / Lapangan
            </label>
            <input
              id="session-location"
              v-model.trim="form.location"
              name="location"
              type="text"
              placeholder="GOR Smash Lap 2"
              class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-slate-900"
            />
          </div>
        </div>

        <div class="rounded-2xl bg-emerald-50/70 p-3.5 border border-emerald-100">
          <label for="cock-price" class="block text-sm font-semibold text-emerald-950 mb-1">
            Tarif per 1 Bola / Kok (Rp) <span class="text-rose-600" aria-hidden="true">*</span>
          </label>
          <input
            id="cock-price"
            v-model.number="form.shuttlecock_price"
            name="shuttlecock_price"
            type="number"
            inputmode="numeric"
            min="0"
            step="500"
            required
            class="w-full rounded-xl border border-emerald-200 bg-white px-3.5 py-2.5 text-slate-900"
          />
          <p class="text-xs text-emerald-800 mt-1.5">
            Iuran tiap pemain dihitung otomatis: <strong>jumlah bola dipakai × {{ formatRupiah(form.shuttlecock_price) }}</strong>.
          </p>
        </div>

        <div>
          <label for="session-notes" class="block text-sm font-semibold text-slate-700 mb-1">
            Catatan (opsional)
          </label>
          <textarea
            id="session-notes"
            v-model.trim="form.notes"
            name="notes"
            rows="2"
            placeholder="Merk kok, jam main, dll."
            class="w-full rounded-xl border border-slate-300 px-3.5 py-2 text-slate-900"
          ></textarea>
        </div>

        <div v-if="isEdit" class="flex items-center justify-between rounded-xl bg-slate-50 px-3.5 py-2.5">
          <label for="recalc-fees" class="text-xs font-semibold text-slate-700">
            Hitung ulang iuran pemain sesuai tarif bola baru
          </label>
          <input id="recalc-fees" v-model="form.recalculate_fees" type="checkbox" class="w-5 h-5 accent-emerald-600" />
        </div>

        <div class="grid grid-cols-2 gap-2.5 pt-1">
          <button
            type="button"
            class="rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-sm font-semibold text-slate-700 active:bg-slate-50"
            @click="close"
          >
            Batal
          </button>
          <button
            type="submit"
            :disabled="submitting"
            class="rounded-xl bg-emerald-600 px-4 py-2.5 text-sm font-semibold text-white active:bg-emerald-700 disabled:opacity-60"
          >
            {{ submitting ? 'Menyimpan...' : isEdit ? 'Simpan' : 'Buat Sesi' }}
          </button>
        </div>
      </form>
    </div>
  </dialog>
</template>

<script setup>
import { computed, reactive, ref, watch } from 'vue'
import { formatRupiah, todayISO } from '../utils/format'

const props = defineProps({
  open: { type: Boolean, default: false },
  session: { type: Object, default: null },
  submitting: { type: Boolean, default: false }
})

const emit = defineEmits(['close', 'submit'])
const dialogRef = ref(null)

const form = reactive({
  title: '',
  session_date: todayISO(),
  location: '',
  shuttlecock_price: 5000,
  notes: '',
  recalculate_fees: true
})

const isEdit = computed(() => Boolean(props.session?.id))

watch(
  () => props.open,
  (isOpen) => {
    const el = dialogRef.value
    if (!el) return
    if (isOpen) {
      form.title = props.session?.title || ''
      form.session_date = props.session?.session_date || todayISO()
      form.location = props.session?.location || ''
      form.shuttlecock_price = props.session?.shuttlecock_price ?? 5000
      form.notes = props.session?.notes || ''
      form.recalculate_fees = true
      if (!el.open) el.showModal()
    } else if (el.open) {
      el.close()
    }
  }
)

function close() {
  dialogRef.value?.close()
}

function onNativeClose() {
  emit('close')
}

function handleSubmit() {
  if (!form.title.trim()) return
  emit('submit', {
    title: form.title.trim(),
    session_date: form.session_date,
    location: form.location.trim(),
    shuttlecock_price: Number(form.shuttlecock_price || 0),
    notes: form.notes.trim(),
    ...(isEdit.value ? { recalculate_fees: form.recalculate_fees } : {})
  })
}
</script>
