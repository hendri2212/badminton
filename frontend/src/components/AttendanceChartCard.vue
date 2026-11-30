<template>
  <section aria-labelledby="attendance-chart-heading" class="rounded-3xl bg-white border border-slate-200/80 p-4 shadow-xs">
    <div class="flex items-center justify-between gap-2 mb-3.5">
      <div>
        <h2 id="attendance-chart-heading" class="text-base font-bold text-slate-900">
          Grafik Kehadiran
        </h2>
        <p class="text-xs text-slate-500">
          {{ mode === 'sessions' ? 'Tren pemain hadir & lunas per sesi' : 'Keaktifan hadir pemain aktif' }}
        </p>
      </div>

      <div class="inline-flex rounded-xl bg-slate-100 p-1 shrink-0" role="tablist" aria-label="Mode grafik kehadiran">
        <button
          type="button"
          role="tab"
          :aria-selected="mode === 'sessions'"
          class="rounded-lg px-2.5 py-1.5 text-xs font-bold transition-colors min-h-[34px]"
          :class="mode === 'sessions' ? 'bg-white text-emerald-700 shadow-xs' : 'text-slate-500'"
          @click="mode = 'sessions'"
        >
          Per Sesi
        </button>
        <button
          type="button"
          role="tab"
          :aria-selected="mode === 'members'"
          class="rounded-lg px-2.5 py-1.5 text-xs font-bold transition-colors min-h-[34px]"
          :class="mode === 'members' ? 'bg-white text-emerald-700 shadow-xs' : 'text-slate-500'"
          @click="mode = 'members'"
        >
          Pemain
        </button>
      </div>
    </div>

    <!-- Mode 1: Vertical Bar Chart per Sesi -->
    <div v-if="mode === 'sessions'">
      <div v-if="!chronologicalSessions.length" class="py-8 text-center text-xs text-slate-400">
        Belum ada data sesi untuk ditampilkan pada grafik.
      </div>

      <template v-else>
        <!-- Legend -->
        <div class="flex items-center gap-4 text-[11px] font-medium text-slate-500 mb-3">
          <span class="inline-flex items-center gap-1.5">
            <span class="w-2.5 h-2.5 rounded-sm bg-emerald-200 inline-block"></span>
            Hadir
          </span>
          <span class="inline-flex items-center gap-1.5">
            <span class="w-2.5 h-2.5 rounded-sm bg-emerald-600 inline-block"></span>
            Sudah Lunas
          </span>
        </div>

        <!-- Bar Chart Area -->
        <div class="relative pt-5 pb-1">
          <!-- Subtle horizontal guide lines -->
          <div class="pointer-events-none absolute inset-x-0 top-5 bottom-7 flex flex-col justify-between">
            <div class="border-t border-dashed border-slate-100"></div>
            <div class="border-t border-dashed border-slate-100"></div>
            <div class="border-t border-slate-200"></div>
          </div>

          <div
            class="relative grid items-end gap-2"
            :style="{ gridTemplateColumns: `repeat(${chronologicalSessions.length}, minmax(0, 1fr))` }"
          >
            <button
              v-for="s in chronologicalSessions"
              :key="s.id"
              type="button"
              :aria-label="`${s.title}: ${s.present_count} hadir, ${s.paid_count} lunas`"
              class="group flex flex-col items-center focus:outline-none"
              @click="selectedSessionId = s.id"
            >
              <!-- Value label -->
              <span
                class="text-xs font-extrabold mb-1 transition-colors"
                :class="activeSession?.id === s.id ? 'text-emerald-700' : 'text-slate-700'"
              >
                {{ s.present_count }}
              </span>

              <!-- Bar Track -->
              <div class="w-full max-w-[2.5rem] h-32 flex items-end justify-center">
                <div
                  class="relative w-full rounded-t-xl bg-emerald-200 overflow-hidden transition-all duration-300"
                  :class="activeSession?.id === s.id ? 'ring-2 ring-emerald-500 ring-offset-1' : ''"
                  :style="{ height: `${barHeightPercent(s.present_count)}%` }"
                >
                  <!-- Paid Overlay -->
                  <div
                    class="absolute inset-x-0 bottom-0 bg-emerald-600 transition-all duration-300"
                    :style="{ height: `${paidRatioPercent(s)}%` }"
                  ></div>
                </div>
              </div>

              <!-- Date Label -->
              <span
                class="mt-2 text-[11px] font-semibold leading-tight text-center truncate w-full"
                :class="activeSession?.id === s.id ? 'text-emerald-700 font-bold' : 'text-slate-500'"
              >
                {{ formatShortDateID(s.session_date) }}
              </span>
            </button>
          </div>
        </div>

        <!-- Selected Session Info Pill -->
        <div
          v-if="activeSession"
          class="mt-3 rounded-2xl bg-slate-50 border border-slate-100 px-3.5 py-2.5 flex items-center justify-between gap-2"
        >
          <div class="min-w-0">
            <p class="text-xs font-bold text-slate-900 truncate">{{ activeSession.title }}</p>
            <p class="text-[11px] text-slate-500 mt-0.5">
              {{ activeSession.present_count }} hadir • {{ activeSession.paid_count }} lunas • {{ activeSession.total_balls_used }} bola
            </p>
          </div>
          <router-link
            :to="`/sessions/${activeSession.id}`"
            class="shrink-0 rounded-xl bg-emerald-600 px-3 py-1.5 text-[11px] font-bold text-white min-h-[34px] inline-flex items-center"
          >
            Buka
          </router-link>
        </div>
      </template>
    </div>

    <!-- Mode 2: Horizontal Bar Chart per Pemain -->
    <div v-else>
      <div v-if="!memberStats.length" class="py-8 text-center text-xs text-slate-400">
        Belum ada data kehadiran pemain.
      </div>

      <ul v-else class="space-y-3">
        <li v-for="(m, idx) in memberStats" :key="m.member_id" class="space-y-1">
          <div class="flex items-center justify-between gap-2 text-xs">
            <div class="flex items-center gap-2 min-w-0">
              <span
                class="w-5 h-5 rounded-full text-[10px] font-extrabold inline-flex items-center justify-center shrink-0"
                :class="idx === 0 ? 'bg-amber-100 text-amber-800' : 'bg-slate-100 text-slate-600'"
              >
                {{ idx + 1 }}
              </span>
              <span class="font-bold text-slate-800 truncate">{{ m.member_name }}</span>
            </div>
            <span class="shrink-0 text-[11px] font-semibold text-slate-600">
              <strong class="text-emerald-700">{{ m.attendance_count }}/{{ totalSessions || 1 }}</strong>
              <span class="text-slate-400"> • {{ m.total_balls_used }} bola</span>
            </span>
          </div>

          <div class="h-2.5 w-full rounded-full bg-slate-100 overflow-hidden">
            <div
              class="h-full rounded-full transition-all duration-300"
              :class="idx === 0 ? 'bg-emerald-600' : 'bg-emerald-400'"
              :style="{ width: `${memberBarPercent(m.attendance_count)}%` }"
            ></div>
          </div>
        </li>
      </ul>
    </div>
  </section>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { formatShortDateID } from '../utils/format'

const props = defineProps({
  sessions: { type: Array, default: () => [] },
  memberStats: { type: Array, default: () => [] },
  totalSessions: { type: Number, default: 0 }
})

const mode = ref('sessions')
const selectedSessionId = ref(null)

// Show oldest -> newest left-to-right for natural time trend
const chronologicalSessions = computed(() => [...props.sessions].reverse())

watch(
  chronologicalSessions,
  (list) => {
    if (list.length && !list.some((s) => s.id === selectedSessionId.value)) {
      selectedSessionId.value = list[list.length - 1].id
    }
  },
  { immediate: true }
)

const activeSession = computed(() => {
  return chronologicalSessions.value.find((s) => s.id === selectedSessionId.value) || chronologicalSessions.value[chronologicalSessions.value.length - 1] || null
})

const maxPresent = computed(() => {
  const maxVal = Math.max(...chronologicalSessions.value.map((s) => s.present_count || 0), 1)
  return maxVal
})

const maxMemberAttendance = computed(() => {
  const maxFromSessions = props.totalSessions || 0
  const maxFromList = Math.max(...props.memberStats.map((m) => m.attendance_count || 0), 1)
  return Math.max(maxFromSessions, maxFromList, 1)
})

function barHeightPercent(count) {
  if (!count) return 8
  return Math.max(16, Math.round((count / maxPresent.value) * 100))
}

function paidRatioPercent(session) {
  if (!session.present_count) return 0
  return Math.round((session.paid_count / session.present_count) * 100)
}

function memberBarPercent(count) {
  if (!count) return 4
  return Math.max(10, Math.round((count / maxMemberAttendance.value) * 100))
}
</script>
