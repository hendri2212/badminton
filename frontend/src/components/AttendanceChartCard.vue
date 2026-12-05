<template>
  <section aria-labelledby="attendance-chart-heading" class="rounded-3xl bg-white border border-slate-200/80 p-4 shadow-xs">
    <div class="flex items-center justify-between gap-2 mb-3.5">
      <div>
        <h2 id="attendance-chart-heading" class="text-base font-bold text-slate-900">
          Grafik Kehadiran
        </h2>
        <p class="text-xs text-slate-500">
          {{ mode === 'sessions' ? 'Tren pemain hadir & lunas per sesi' : `Statistik ${memberStats.length} pemain aktif` }}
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
              <span
                class="text-xs font-extrabold mb-1 transition-colors"
                :class="activeSession?.id === s.id ? 'text-emerald-700' : 'text-slate-700'"
              >
                {{ s.present_count }}
              </span>

              <div class="w-full max-w-[2.5rem] h-32 flex items-end justify-center">
                <div
                  class="relative w-full rounded-t-xl bg-emerald-200 overflow-hidden transition-all duration-300"
                  :class="activeSession?.id === s.id ? 'ring-2 ring-emerald-500 ring-offset-1' : ''"
                  :style="{ height: `${barHeightPercent(s.present_count)}%` }"
                >
                  <div
                    class="absolute inset-x-0 bottom-0 bg-emerald-600 transition-all duration-300"
                    :style="{ height: `${paidRatioPercent(s)}%` }"
                  ></div>
                </div>
              </div>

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

    <!-- Mode 2: Enhanced Player Attendance Visual Chart -->
    <div v-else>
      <div v-if="!memberStats.length" class="py-8 text-center text-xs text-slate-400">
        Belum ada data kehadiran pemain.
      </div>

      <template v-else>
        <!-- Highlight Summary Strip -->
        <div class="grid grid-cols-3 gap-2 mb-3.5">
          <div class="rounded-2xl bg-emerald-50 border border-emerald-100 px-2.5 py-2">
            <p class="text-[10px] font-semibold text-emerald-700 uppercase tracking-wide">Rata-rata</p>
            <p class="text-base font-extrabold text-emerald-900 mt-0.5">{{ avgAttendanceRate }}%</p>
            <p class="text-[10px] text-emerald-700/80">kehadiran</p>
          </div>
          <div class="rounded-2xl bg-sky-50 border border-sky-100 px-2.5 py-2">
            <p class="text-[10px] font-semibold text-sky-700 uppercase tracking-wide">Pernah Hadir</p>
            <p class="text-base font-extrabold text-sky-900 mt-0.5">{{ attendedPlayersCount }}/{{ memberStats.length }}</p>
            <p class="text-[10px] text-sky-700/80">pemain</p>
          </div>
          <div class="rounded-2xl bg-amber-50 border border-amber-100 px-2.5 py-2">
            <p class="text-[10px] font-semibold text-amber-700 uppercase tracking-wide">Total Bola</p>
            <p class="text-base font-extrabold text-amber-900 mt-0.5">{{ totalBallsAllPlayers }}</p>
            <p class="text-[10px] text-amber-700/80">terpakai</p>
          </div>
        </div>

        <!-- Metric Switcher + Legend -->
        <div class="flex items-center justify-between gap-2 mb-3">
          <div class="flex items-center gap-2 text-[10px] font-semibold text-slate-500">
            <span v-if="memberMetric === 'attendance'" class="inline-flex items-center gap-1">
              <span class="w-2 h-2 rounded-full bg-emerald-500"></span>≥80%
            </span>
            <span v-if="memberMetric === 'attendance'" class="inline-flex items-center gap-1">
              <span class="w-2 h-2 rounded-full bg-sky-500"></span>40–79%
            </span>
            <span v-if="memberMetric === 'attendance'" class="inline-flex items-center gap-1">
              <span class="w-2 h-2 rounded-full bg-amber-400"></span>&lt;40%
            </span>
            <span v-if="memberMetric === 'balls'" class="inline-flex items-center gap-1">
              <span class="w-2 h-2 rounded-full bg-indigo-500"></span>Urut pemakaian bola terbanyak
            </span>
          </div>

          <div class="inline-flex rounded-lg bg-slate-100 p-0.5 shrink-0">
            <button
              type="button"
              class="rounded-md px-2 py-1 text-[11px] font-bold min-h-[28px] transition-colors"
              :class="memberMetric === 'attendance' ? 'bg-white text-slate-900 shadow-xs' : 'text-slate-500'"
              @click="memberMetric = 'attendance'"
            >
              Hadir
            </button>
            <button
              type="button"
              class="rounded-md px-2 py-1 text-[11px] font-bold min-h-[28px] transition-colors"
              :class="memberMetric === 'balls' ? 'bg-white text-indigo-700 shadow-xs' : 'text-slate-500'"
              @click="memberMetric = 'balls'"
            >
              Bola
            </button>
          </div>
        </div>

        <!-- Player Bars List -->
        <ul class="space-y-2">
          <li
            v-for="(m, idx) in sortedMemberStats"
            :key="m.member_id"
            class="rounded-2xl border px-3 py-2.5 transition-colors"
            :class="idx < 3 && primaryMetricValue(m) > 0 ? 'bg-slate-50/90 border-slate-200/80' : 'bg-white border-slate-100'"
          >
            <div class="flex items-center justify-between gap-2 mb-1.5">
              <div class="flex items-center gap-2 min-w-0">
                <span
                  class="w-6 h-6 rounded-full text-[11px] font-extrabold inline-flex items-center justify-center shrink-0"
                  :class="rankBadgeClass(idx, m)"
                >
                  {{ idx + 1 }}
                </span>
                <div class="min-w-0">
                  <p class="text-xs font-bold text-slate-900 truncate">{{ m.member_name }}</p>
                </div>
              </div>

              <div class="flex items-center gap-1.5 shrink-0">
                <span
                  class="rounded-full px-2 py-0.5 text-[10px] font-extrabold"
                  :class="memberMetric === 'attendance' ? ratePillClass(attendancePercent(m)) : 'bg-indigo-50 text-indigo-700'"
                >
                  {{ memberMetric === 'attendance' ? `${attendancePercent(m)}%` : `${m.total_balls_used} bola` }}
                </span>
              </div>
            </div>

            <!-- Visual Progress Bar -->
            <div class="flex items-center gap-2.5">
              <div class="h-3 flex-1 rounded-full bg-slate-100 overflow-hidden p-[1px]">
                <div
                  class="h-full rounded-full transition-all duration-500"
                  :class="memberMetric === 'attendance' ? rateBarClass(attendancePercent(m)) : 'bg-gradient-to-r from-indigo-500 to-violet-500'"
                  :style="{ width: `${memberBarPercent(m)}%` }"
                ></div>
              </div>
              <span class="text-[11px] font-bold text-slate-600 tabular-nums shrink-0 min-w-[4.5rem] text-right">
                <template v-if="memberMetric === 'attendance'">
                  {{ m.attendance_count }}/{{ effectiveTotalSessions }} sesi
                </template>
                <template v-else>
                  {{ m.attendance_count }}x hadir
                </template>
              </span>
            </div>

            <!-- Subtle Secondary Info -->
            <div class="mt-1 flex items-center justify-between text-[10px] text-slate-400">
              <span>
                {{
                  memberMetric === 'attendance'
                    ? (m.attendance_count > 0 ? `Pakai ${m.total_balls_used} bola` : 'Belum pernah hadir')
                    : `Kehadiran ${attendancePercent(m)}% (${m.attendance_count}/${effectiveTotalSessions} sesi)`
                }}
              </span>
              <span v-if="memberMetric === 'attendance' && m.attendance_count > 0" class="font-semibold text-slate-500">
                {{ attendanceLabel(attendancePercent(m)) }}
              </span>
            </div>
          </li>
        </ul>
      </template>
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
const memberMetric = ref('attendance')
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
  return (
    chronologicalSessions.value.find((s) => s.id === selectedSessionId.value) ||
    chronologicalSessions.value[chronologicalSessions.value.length - 1] ||
    null
  )
})

const maxPresent = computed(() => {
  return Math.max(...chronologicalSessions.value.map((s) => s.present_count || 0), 1)
})

const effectiveTotalSessions = computed(() => {
  const maxFromList = Math.max(...props.memberStats.map((m) => m.attendance_count || 0), 0)
  return Math.max(props.totalSessions || 0, maxFromList, 1)
})

const maxBalls = computed(() => {
  return Math.max(...props.memberStats.map((m) => m.total_balls_used || 0), 1)
})

const sortedMemberStats = computed(() => {
  const list = [...props.memberStats]
  if (memberMetric.value === 'balls') {
    return list.sort((a, b) => {
      if (b.total_balls_used !== a.total_balls_used) return b.total_balls_used - a.total_balls_used
      if (b.attendance_count !== a.attendance_count) return b.attendance_count - a.attendance_count
      return a.member_name.localeCompare(b.member_name)
    })
  }
  return list
})

const attendedPlayersCount = computed(() => {
  return props.memberStats.filter((m) => m.attendance_count > 0).length
})

const totalBallsAllPlayers = computed(() => {
  return props.memberStats.reduce((sum, m) => sum + (m.total_balls_used || 0), 0)
})

const avgAttendanceRate = computed(() => {
  if (!props.memberStats.length || !props.totalSessions) return 0
  const totalRate = props.memberStats.reduce((sum, m) => sum + attendancePercent(m), 0)
  return Math.round(totalRate / props.memberStats.length)
})

function attendancePercent(member) {
  if (!props.totalSessions) return 0
  return Math.min(100, Math.round(((member.attendance_count || 0) / effectiveTotalSessions.value) * 100))
}

function primaryMetricValue(member) {
  return memberMetric.value === 'balls' ? member.total_balls_used : member.attendance_count
}

function barHeightPercent(count) {
  if (!count) return 8
  return Math.max(16, Math.round((count / maxPresent.value) * 100))
}

function paidRatioPercent(session) {
  if (!session.present_count) return 0
  return Math.round((session.paid_count / session.present_count) * 100)
}

function memberBarPercent(member) {
  if (memberMetric.value === 'balls') {
    if (!member.total_balls_used) return 0
    return Math.max(8, Math.round((member.total_balls_used / maxBalls.value) * 100))
  }
  const pct = attendancePercent(member)
  if (!pct) return 0
  return Math.max(8, pct)
}

function rankBadgeClass(idx, member) {
  if (primaryMetricValue(member) <= 0) return 'bg-slate-100 text-slate-400'
  if (idx === 0) return 'bg-amber-400 text-amber-950'
  if (idx === 1) return 'bg-slate-300 text-slate-800'
  if (idx === 2) return 'bg-orange-300 text-orange-950'
  return 'bg-slate-100 text-slate-600'
}

function ratePillClass(pct) {
  if (pct >= 80) return 'bg-emerald-100 text-emerald-800'
  if (pct >= 40) return 'bg-sky-100 text-sky-800'
  if (pct > 0) return 'bg-amber-100 text-amber-800'
  return 'bg-slate-100 text-slate-500'
}

function rateBarClass(pct) {
  if (pct >= 80) return 'bg-gradient-to-r from-emerald-500 to-teal-500'
  if (pct >= 40) return 'bg-gradient-to-r from-sky-500 to-cyan-500'
  if (pct > 0) return 'bg-gradient-to-r from-amber-400 to-orange-400'
  return 'bg-slate-200'
}

function attendanceLabel(pct) {
  if (pct >= 80) return 'Sangat aktif'
  if (pct >= 40) return 'Cukup aktif'
  return 'Jarang hadir'
}
</script>
