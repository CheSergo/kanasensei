<script setup>
import { ref, watch } from 'vue'

defineOptions({
  name: 'AddWordModal'
})

const props = defineProps({
  open: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['close', 'submit'])

const japanese = ref('')
const reading = ref('')
const meaning = ref('')
const russian = ref('')
const submitting = ref(false)
const localError = ref('')

watch(
  () => props.open,
  (v) => {
    if (!v) {
      japanese.value = ''
      reading.value = ''
      meaning.value = ''
      russian.value = ''
      submitting.value = false
      localError.value = ''
    }
  }
)

function close() {
  emit('close')
}

function submit() {
  localError.value = ''
  if (!japanese.value.trim()) return (localError.value = 'Japanese is required')
  if (!reading.value.trim()) return (localError.value = 'Reading is required')
  if (!meaning.value.trim()) return (localError.value = 'Meaning is required')

  submitting.value = true
  emit(
    'submit',
    {
      japan: japanese.value.trim(),
      reading: reading.value.trim(),
      meaning: meaning.value.trim(),
      russian: russian.value.trim(),
    },
    () => {
      submitting.value = false
    }
  )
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
            <h2 class="text-xl font-bold text-slate-900 dark:text-white">Add New Word</h2>
            <p class="mt-1 text-sm text-slate-600 dark:text-slate-400">
              Add a new word to your personal dictionary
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

        <form class="mt-4 space-y-4" @submit.prevent="submit">
          <label class="block">
            <div class="text-sm font-semibold text-slate-700 dark:text-slate-300">Japanese</div>
            <input
              v-model="japanese"
              type="text"
              class="mt-1 w-full rounded-xl bg-slate-100 px-4 py-2.5 text-slate-900 ring-1 ring-slate-200 placeholder:text-slate-400 dark:bg-slate-800 dark:text-slate-100 dark:ring-slate-600 dark:placeholder:text-slate-500"
              placeholder="e.g., 食べる"
            />
          </label>

          <label class="block">
            <div class="text-sm font-semibold text-slate-700 dark:text-slate-300">Reading (Romaji/Hiragana)</div>
            <input
              v-model="reading"
              type="text"
              class="mt-1 w-full rounded-xl bg-slate-100 px-4 py-2.5 text-slate-900 ring-1 ring-slate-200 placeholder:text-slate-400 dark:bg-slate-800 dark:text-slate-100 dark:ring-slate-600 dark:placeholder:text-slate-500"
              placeholder="e.g., taberu"
            />
          </label>

          <label class="block">
            <div class="text-sm font-semibold text-slate-700 dark:text-slate-300">Meaning</div>
            <input
              v-model="meaning"
              type="text"
              class="mt-1 w-full rounded-xl bg-slate-100 px-4 py-2.5 text-slate-900 ring-1 ring-slate-200 placeholder:text-slate-400 dark:bg-slate-800 dark:text-slate-100 dark:ring-slate-600 dark:placeholder:text-slate-500"
              placeholder="e.g., to eat"
            />
          </label>

          <label class="block">
            <div class="text-sm font-semibold text-slate-700 dark:text-slate-300">Russian (optional)</div>
            <input
              v-model="russian"
              type="text"
              class="mt-1 w-full rounded-xl bg-slate-100 px-4 py-2.5 text-slate-900 ring-1 ring-slate-200 placeholder:text-slate-400 dark:bg-slate-800 dark:text-slate-100 dark:ring-slate-600 dark:placeholder:text-slate-500"
              placeholder="e.g., есть, кушать"
            />
          </label>

          <p v-if="localError" class="text-sm font-semibold text-rose-600 dark:text-rose-400">
            {{ localError }}
          </p>
        </form>

        <div class="mt-6 flex items-center justify-end gap-3">
          <button
            type="button"
            class="rounded-xl border border-slate-200 bg-white px-5 py-2.5 text-sm font-semibold text-slate-900 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-100 dark:hover:bg-slate-700"
            @click="close"
          >
            Cancel
          </button>
          <button
            type="button"
            class="rounded-xl bg-slate-900 px-6 py-2.5 text-sm font-semibold text-white shadow hover:bg-slate-800 disabled:opacity-60 dark:bg-indigo-600 dark:hover:bg-indigo-500"
            :disabled="submitting"
            @click="submit"
          >
            Add Word
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

