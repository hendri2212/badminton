<template>
  <div
    role="status"
    aria-live="polite"
    class="fixed top-4 left-1/2 -translate-x-1/2 z-50 w-[calc(100%-2rem)] max-w-sm pointer-events-none"
  >
    <transition
      enter-active-class="transition duration-200 ease-out"
      enter-from-class="opacity-0 -translate-y-2"
      enter-to-class="opacity-100 translate-y-0"
      leave-active-class="transition duration-150 ease-in"
      leave-from-class="opacity-100 translate-y-0"
      leave-to-class="opacity-0 -translate-y-2"
    >
      <div
        v-if="message"
        class="pointer-events-auto rounded-2xl px-4 py-3 text-sm font-medium shadow-lg flex items-center gap-2.5"
        :class="type === 'error' ? 'bg-rose-600 text-white' : 'bg-slate-900 text-white'"
      >
        <span aria-hidden="true">{{ type === 'error' ? '!' : '✓' }}</span>
        <span class="flex-1">{{ message }}</span>
      </div>
    </transition>
  </div>
</template>

<script setup>
defineProps({
  message: { type: String, default: '' },
  type: { type: String, default: 'success' }
})
</script>
