<template>
  <dialog ref="dialogRef" aria-labelledby="confirm-dialog-title" @close="handleClose">
    <div class="bg-white rounded-3xl p-5 shadow-2xl border border-slate-100">
      <h1 id="confirm-dialog-title" class="text-lg font-bold text-slate-900">
        {{ title }}
      </h1>
      <p class="mt-2 text-sm text-slate-600 leading-relaxed">
        {{ message }}
      </p>
      <form method="dialog" class="mt-5 grid grid-cols-2 gap-2.5">
        <button
          type="submit"
          value="cancel"
          autofocus
          class="rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-sm font-semibold text-slate-700 active:bg-slate-50"
        >
          Batal
        </button>
        <button
          type="submit"
          value="confirm"
          class="rounded-xl px-4 py-2.5 text-sm font-semibold text-white active:opacity-90"
          :class="danger ? 'bg-rose-600' : 'bg-emerald-600'"
        >
          {{ confirmText }}
        </button>
      </form>
    </div>
  </dialog>
</template>

<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  title: { type: String, default: 'Konfirmasi' },
  message: { type: String, default: '' },
  confirmText: { type: String, default: 'Ya, Lanjutkan' },
  danger: { type: Boolean, default: false }
})

const emit = defineEmits(['close', 'confirm'])
const dialogRef = ref(null)

watch(
  () => props.open,
  (isOpen) => {
    const el = dialogRef.value
    if (!el) return
    if (isOpen && !el.open) {
      el.showModal()
    } else if (!isOpen && el.open) {
      el.close()
    }
  }
)

function handleClose() {
  const el = dialogRef.value
  const val = el?.returnValue || ''
  if (el) el.returnValue = ''
  if (val === 'confirm') {
    emit('confirm')
  }
  emit('close')
}
</script>
