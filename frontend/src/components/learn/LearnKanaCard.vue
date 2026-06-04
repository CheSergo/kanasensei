<script setup>
import { ChevronDown } from 'lucide-vue-next'

defineOptions({
  name: 'LearnKanaCard'
})

defineProps({
  item: {
    type: Object,
    required: true
  },
  badge: {
    type: String,
    required: true
  }
})

const emit = defineEmits(['pick'])
</script>

<template>
  <button
    type="button"
    class="group relative flex w-full flex-col rounded-xl bg-white p-4 text-left shadow-sm ring-1 ring-slate-200/80 transition hover:shadow-md hover:ring-slate-300/90 dark:bg-slate-800/90 dark:ring-slate-600/90 dark:hover:ring-slate-500 sm:p-5 lg:min-h-[7.5rem] lg:p-5"
    @click="emit('pick', item)"
  >
    <span
      class="absolute right-3 top-3 rounded-full bg-slate-900 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-white"
    >
      {{ badge }}
    </span>

    <span class="text-3xl font-semibold tracking-tight text-slate-900 tabular-nums dark:text-white sm:text-4xl">
      {{ item.symbol }}
    </span>
    <span class="mt-1 text-sm text-slate-500 dark:text-slate-400">
      {{ item.romaji }}
    </span>

    <ChevronDown
      class="absolute bottom-3 right-3 h-4 w-4 text-slate-400 transition group-hover:text-slate-600 dark:text-slate-500 dark:group-hover:text-slate-300"
      aria-hidden="true"
    />
  </button>
</template>
