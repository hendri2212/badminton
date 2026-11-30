<template>
  <dialog ref="dialogRef" aria-labelledby="member-modal-title" @close="onNativeClose">
    <div class="bg-white rounded-3xl p-5 shadow-2xl border border-slate-100">
      <div class="flex items-center justify-between gap-2 mb-4">
        <h1 id="member-modal-title" class="text-lg font-bold text-slate-900">
          {{ isEdit ? 'Edit Anggota' : 'Tambah Anggota Baru' }}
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
          <label for="member-name" class="block text-sm font-semibold text-slate-700 mb-1">
            Nama Pemain <span class="text-rose-600" aria-hidden="true">*</span>
          </label>
          <input
            id="member-name"
            v-model.trim="form.name"
            name="name"
            type="text"
            required
            autofocus
            autocomplete="name"
            enterkeyhint="next"
            placeholder="Contoh: Raka Pratama"
            class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-slate-900 placeholder:text-slate-400"
          />
        </div>

        <div>
          <label for="member-phone" class="block text-sm font-semibold text-slate-700 mb-1">
            No. WhatsApp (opsional)
          </label>
          <input
            id="member-phone"
            v-model.trim="form.phone"
            name="phone"
            type="tel"
            inputmode="tel"
            autocomplete="tel"
            enterkeyhint="done"
            placeholder="0812xxxxxxxx"
            class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-slate-900 placeholder:text-slate-400"
          />
        </div>

        <fieldset>
          <legend class="block text-sm font-semibold text-slate-700 mb-1.5">Level Permainan</legend>
          <div class="grid grid-cols-3 gap-2">
            <label
              v-for="lvl in ['Pemula', 'Menengah', 'Mahir']"
              :key="lvl"
              class="flex items-center justify-center gap-1.5 rounded-xl border px-2 py-2.5 text-sm font-semibold cursor-pointer transition-colors"
              :class="
                form.skill_level === lvl
                  ? 'border-emerald-600 bg-emerald-50 text-emerald-800'
                  : 'border-slate-200 bg-white text-slate-600'
              "
            >
              <input
                v-model="form.skill_level"
                type="radio"
                name="skill_level"
                :value="lvl"
                class="sr-only"
              />
              <span>{{ lvl }}</span>
            </label>
          </div>
        </fieldset>

        <div v-if="isEdit" class="flex items-center justify-between rounded-xl bg-slate-50 px-3.5 py-3">
          <label for="member-active" class="text-sm font-semibold text-slate-700">Status Anggota Aktif</label>
          <input
            id="member-active"
            v-model="form.is_active"
            type="checkbox"
            class="w-5 h-5 accent-emerald-600"
          />
        </div>

        <div class="grid grid-cols-2 gap-2.5 pt-2">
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
            {{ submitting ? 'Menyimpan...' : isEdit ? 'Simpan' : 'Tambah' }}
          </button>
        </div>
      </form>
    </div>
  </dialog>
</template>

<script setup>
import { computed, reactive, ref, watch } from 'vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  member: { type: Object, default: null },
  submitting: { type: Boolean, default: false }
})

const emit = defineEmits(['close', 'submit'])
const dialogRef = ref(null)

const form = reactive({
  name: '',
  phone: '',
  skill_level: 'Menengah',
  is_active: true
})

const isEdit = computed(() => Boolean(props.member?.id))

watch(
  () => props.open,
  (isOpen) => {
    const el = dialogRef.value
    if (!el) return
    if (isOpen) {
      form.name = props.member?.name || ''
      form.phone = props.member?.phone || ''
      form.skill_level = props.member?.skill_level || 'Menengah'
      form.is_active = props.member ? Boolean(props.member.is_active) : true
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
  if (!form.name.trim()) return
  emit('submit', {
    name: form.name.trim(),
    phone: form.phone.trim(),
    skill_level: form.skill_level,
    ...(isEdit.value ? { is_active: form.is_active } : {})
  })
}
</script>
