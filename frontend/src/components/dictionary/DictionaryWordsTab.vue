<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

defineOptions({
  name: 'DictionaryWordsTab'
})

const { t } = useI18n()

const props = defineProps({
  words: {
    type: Array,
    default: () => []
  },
  totalWords: {
    type: Number,
    default: 0
  },
  loading: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['open-add-word', 'remove'])

const hasWords = computed(() => props.words && props.words.length > 0)
const showFilterEmpty = computed(
  () =>
    !props.loading &&
    props.words.length === 0 &&
    props.totalWords > 0
)

function wordKey(w, idx) {
  return w?.id ?? w?.word_id ?? idx
}

function wordId(w) {
  const id = w?.id ?? w?.word_id
  if (id == null) return null
  const n = Number(id)
  return Number.isFinite(n) ? n : null
}

function getJapanese(w) {
  return w?.japan || w?.kana || w?.character || ''
}

function getReading(w) {
  return w?.reading || w?.kana || ''
}

function getEnglish(w) {
  return w?.english || ''
}

function getRussian(w) {
  return w?.russian || ''
}
</script>

<template>
  <div>
    <div
      v-if="!loading && !hasWords && !showFilterEmpty"
      class="rounded-2xl bg-white/70 backdrop-blur-sm p-8 shadow-xl border border-slate-200/50 dark:border-slate-700/50 dark:bg-slate-900/60"
    >
      <div class="mx-auto flex max-w-md flex-col items-center text-center">
        <div class="rounded-xl bg-slate-50 p-4 ring-1 ring-slate-100 dark:bg-slate-800 dark:ring-slate-700">
          <span class="text-3xl">📖</span>
        </div>
        <p class="mt-3 text-sm font-semibold text-slate-700 dark:text-slate-200">
          {{ t('dictionary.wordsEmptyTitle') }}
        </p>
        <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
          {{ t('dictionary.wordsEmptyHintBefore') }}
          <router-link class="font-semibold text-indigo-700 underline dark:text-indigo-400" to="/practice/vocabulary">
            {{ t('dictionary.wordsEmptyHintLink') }}
          </router-link>{{ t('dictionary.wordsEmptyHintAfter') }}
        </p>

        <button
          type="button"
          class="mt-5 inline-flex items-center gap-2 rounded-lg bg-slate-900 px-4 py-2.5 text-sm font-semibold text-white shadow hover:bg-slate-800 dark:bg-indigo-600 dark:hover:bg-indigo-500"
          @click="emit('open-add-word')"
        >
          <span class="text-lg leading-none">+</span>
          {{ t('dictionary.addWord') }}
        </button>
      </div>
    </div>

    <div
      v-else-if="showFilterEmpty"
      class="rounded-2xl border border-slate-200 bg-slate-50/80 p-10 text-center text-sm text-slate-600 dark:border-slate-700 dark:bg-slate-900/40 dark:text-slate-400"
    >
      {{ t('dictionary.wordsFilterEmpty') }}
    </div>

    <div v-else class="rounded-2xl bg-white/70 backdrop-blur-sm p-5 shadow-xl border border-slate-200/50 dark:border-slate-700/50 dark:bg-slate-900/60">
      <div v-if="loading" class="py-10 text-center text-sm text-slate-600 dark:text-slate-400">
        {{ t('dictionary.wordsLoading') }}
      </div>

      <div v-else class="flex flex-col gap-2">
        <div
          v-for="(w, idx) in words"
          :key="wordKey(w, idx)"
          class="flex flex-row flex-wrap items-center gap-x-4 gap-y-2 rounded-xl border border-slate-200/70 bg-white/60 px-4 py-3 transition-colors hover:bg-white/90 dark:border-slate-600/70 dark:bg-slate-800/50 dark:hover:bg-slate-800/80"
        >
          <div class="flex min-w-0 flex-1 flex-row flex-wrap items-center gap-x-5 gap-y-1">
            <span class="text-xl font-semibold text-slate-900 tabular-nums dark:text-white">{{ getJapanese(w) }}</span>
            <span class="text-sm text-slate-500 dark:text-slate-400">{{ getReading(w) }}</span>
            <span v-if="getEnglish(w)" class="text-sm text-slate-700 dark:text-slate-300">
              <span class="text-slate-400 dark:text-slate-500">{{ t('collectionDetail.labelEn') }}</span>
              {{ getEnglish(w) }}
            </span>
            <span v-if="getRussian(w)" class="text-sm text-slate-600 dark:text-slate-400">
              <span class="text-slate-400 dark:text-slate-500">{{ t('collectionDetail.labelRu') }}</span>
              {{ getRussian(w) }}
            </span>
          </div>
          <div class="flex shrink-0 flex-row flex-wrap items-center gap-2">
            <span
              v-if="w?.level || w?.part_of_speech || w?.part_of_speach"
              class="text-xs text-slate-400 dark:text-slate-500"
            >
              {{ w?.level ? w.level : '' }}
              <span v-if="w?.level && (w?.part_of_speech || w?.part_of_speach)"> · </span>
              {{ w?.part_of_speech || w?.part_of_speach || '' }}
            </span>
            <button
              v-if="wordId(w) != null"
              type="button"
              class="rounded-lg border border-rose-200 bg-white px-3 py-1.5 text-xs font-semibold text-rose-700 hover:bg-rose-50 dark:border-rose-900/50 dark:bg-slate-900 dark:text-rose-300 dark:hover:bg-rose-950/40"
              @click="emit('remove', wordId(w))"
            >
              {{ t('dictionary.wordsRemove') }}
            </button>
          </div>
        </div>

        <p v-if="words.length === 0 && !showFilterEmpty" class="py-8 text-center text-sm text-slate-500 dark:text-slate-400">
          {{ t('dictionary.wordsNoneRow') }}
        </p>
      </div>
    </div>
  </div>
</template>
