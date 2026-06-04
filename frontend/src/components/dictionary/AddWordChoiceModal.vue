<script setup>
defineOptions({
  name: 'AddWordChoiceModal'
})

defineProps({
  open: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['close', 'choose-manual', 'choose-catalog'])

function close() {
  emit('close')
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-[100] flex items-center justify-center bg-black/40 p-4 backdrop-blur-[2px] dark:bg-black/55"
      @click.self="close"
    >
      <div
        class="w-full max-w-lg rounded-2xl bg-white p-6 shadow-2xl ring-1 ring-black/5 dark:bg-slate-900 dark:ring-white/10"
      >
        <div class="flex items-start justify-between gap-4">
          <div>
            <h2 class="text-xl font-bold text-slate-900 dark:text-white">Add words</h2>
            <p class="mt-1 text-sm text-slate-600 dark:text-slate-400">
              Admins: create a global catalog entry, or pick existing words for your list
            </p>
          </div>
          <button
            type="button"
            class="rounded-lg p-1 text-slate-500 hover:bg-slate-100 hover:text-slate-800 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100"
            aria-label="Close"
            @click="close"
          >
            ×
          </button>
        </div>

        <div class="mt-6 grid gap-3 sm:grid-cols-2">
          <button
            type="button"
            class="flex flex-col items-start rounded-xl border border-slate-200 bg-slate-50/80 p-4 text-left ring-1 ring-transparent transition hover:border-slate-300 hover:bg-white hover:ring-slate-200 dark:border-slate-600 dark:bg-slate-800/80 dark:hover:border-slate-500 dark:hover:bg-slate-800 dark:hover:ring-slate-600"
            @click="emit('choose-manual')"
          >
            <span class="text-sm font-bold text-slate-900 dark:text-white">New global word</span>
            <span class="mt-1 text-xs text-slate-600 dark:text-slate-400">
              Add a row to the shared words table (POST /v1/words), then link it to your dictionary.
            </span>
          </button>
          <button
            type="button"
            class="flex flex-col items-start rounded-xl border border-slate-200 bg-slate-50/80 p-4 text-left ring-1 ring-transparent transition hover:border-slate-300 hover:bg-white hover:ring-slate-200 dark:border-slate-600 dark:bg-slate-800/80 dark:hover:border-slate-500 dark:hover:bg-slate-800 dark:hover:ring-slate-600"
            @click="emit('choose-catalog')"
          >
            <span class="text-sm font-bold text-slate-900 dark:text-white">From global dictionary</span>
            <span class="mt-1 text-xs text-slate-600 dark:text-slate-400">
              Search the catalog and link existing entries to your dictionary only (same idea as Learn).
            </span>
          </button>
        </div>

        <p class="mt-4 text-center text-xs text-slate-500 dark:text-slate-400">
          Tip: if global search is empty, your API may need a
          <code class="rounded bg-slate-100 px-1 dark:bg-slate-800 dark:text-slate-200">search</code>
          query parameter on
          <code class="rounded bg-slate-100 px-1 dark:bg-slate-800 dark:text-slate-200">GET /v1/words</code>.
        </p>
      </div>
    </div>
  </Teleport>
</template>
