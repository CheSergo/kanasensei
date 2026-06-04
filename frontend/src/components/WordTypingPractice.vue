<script setup>
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { storeToRefs } from 'pinia'
import { useAuthStore } from '@/stores/auth'
import { fetchUserWords } from '@/utils/userWordsApi'
import { fetchCollection, fetchCollectionWords } from '@/utils/collectionsApi'
import { getCollectionName, normalizeWordRow, wordNumericId } from '@/utils/wordDisplay'
import { answersMatch } from '@/utils/japaneseCompare'
import { shuffle } from '@/utils/arrays'

defineOptions({
  name: 'WordTypingPractice'
})

const { t, locale } = useI18n()

const auth = useAuthStore()
const { token } = storeToRefs(auth)
const route = useRoute()

const canUse = computed(() => Boolean(token.value))

const collectionQueryId = computed(() => {
  const raw = route.query.collection
  const s = Array.isArray(raw) ? raw[0] : raw
  if (s == null || s === '') return null
  const n = Number(s)
  return Number.isFinite(n) ? n : null
})

const collectionLabel = ref('')

const words = ref([])
const loading = ref(false)
const loadError = ref('')

const promptLang = ref(locale.value === 'ru' ? 'ru' : 'en')
const answerField = ref('kana')

const userInputs = ref({})
const answers = ref({})
const orderedIds = ref([])

const wordMap = computed(() => {
  const m = {}
  for (const w of words.value) {
    const id = wordNumericId(w)
    if (id != null) m[id] = w
  }
  return m
})

function expectedAnswer(w) {
  if (answerField.value === 'japan') return w.japan ?? ''
  if (answerField.value === 'reading') return w.reading ?? ''
  return w.kana ?? ''
}

function inputMatchesExpected(userInput, w) {
  const scriptAgnostic = answerField.value === 'kana' || answerField.value === 'reading'
  return answersMatch(userInput, expectedAnswer(w), { scriptAgnostic })
}

function promptText(w) {
  if (promptLang.value === 'ru') {
    return w.russian || w.english || '—'
  }
  return w.english || w.russian || '—'
}

function answerHintLabel() {
  if (answerField.value === 'japan') return t('typing.hintJapan')
  if (answerField.value === 'reading') return t('typing.hintReading')
  return t('typing.hintKana')
}

function rebuildDeck() {
  const ids = words.value.map(wordNumericId).filter((id) => id != null)
  orderedIds.value = shuffle([...ids])
  userInputs.value = {}
  answers.value = {}
}

async function loadWords() {
  if (!canUse.value) return
  loading.value = true
  loadError.value = ''
  collectionLabel.value = ''
  try {
    if (collectionQueryId.value != null) {
      const [colRes, list] = await Promise.all([
        fetchCollection(collectionQueryId.value).catch(() => null),
        fetchCollectionWords(collectionQueryId.value)
      ])
      const col = colRes?.collection ?? colRes
      if (col) collectionLabel.value = getCollectionName(col)
      words.value = (Array.isArray(list) ? list : []).map(normalizeWordRow)
    } else {
      const list = await fetchUserWords()
      words.value = (Array.isArray(list) ? list : []).map(normalizeWordRow)
    }
    rebuildDeck()
  } catch (e) {
    loadError.value = e?.message || String(e)
    words.value = []
    orderedIds.value = []
  } finally {
    loading.value = false
  }
}

watch(
  token,
  () => {
    if (canUse.value) loadWords()
    else {
      words.value = []
      orderedIds.value = []
      userInputs.value = {}
      answers.value = {}
      collectionLabel.value = ''
    }
  },
  { immediate: true }
)

watch(collectionQueryId, () => {
  if (canUse.value) loadWords()
})

watch(
  () => userInputs.value,
  () => {
    const m = wordMap.value
    for (const id of orderedIds.value) {
      const w = m[id]
      if (!w) continue
      const val = userInputs.value[id]
      if (val == null || String(val).trim() === '') {
        delete answers.value[id]
        continue
      }
      answers.value[id] = inputMatchesExpected(val, w)
    }
  },
  { deep: true }
)

watch(answerField, () => {
  const m = wordMap.value
  answers.value = {}
  for (const id of orderedIds.value) {
    const w = m[id]
    if (!w) continue
    const val = userInputs.value[id]
    if (val != null && String(val).trim() !== '') {
      answers.value[id] = inputMatchesExpected(val, w)
    }
  }
})

function cardClass(id) {
  const a = answers.value[id]
  if (a === undefined) {
    return 'border-slate-200 bg-white hover:border-blue-400/50 dark:border-slate-600 dark:bg-slate-800/95 dark:hover:border-blue-500/40'
  }
  return a
    ? 'border-emerald-400 bg-emerald-100 shadow-md dark:border-emerald-600 dark:bg-emerald-950/45 dark:shadow-emerald-900/20'
    : 'border-rose-400 bg-rose-100 shadow-md dark:border-rose-600 dark:bg-rose-950/40 dark:shadow-rose-900/20'
}
</script>

<template>
  <div class="mx-auto w-full max-w-screen-2xl px-4 py-10 sm:px-6 lg:px-10 md:py-14">
    <header class="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
      <div>
        <p class="text-sm font-semibold uppercase tracking-wide text-indigo-600 dark:text-indigo-400">
          {{ t('typing.badge') }}
        </p>
        <h1 class="mt-1 text-3xl font-bold tracking-tight text-slate-900 md:text-4xl dark:text-white">
          {{ t('typing.title') }}
        </h1>
        <p class="mt-1 max-w-2xl text-slate-500 dark:text-slate-400">
          <template v-if="collectionQueryId != null">
            {{ t('typing.collectionLine') }}
            <span v-if="collectionLabel" class="font-semibold text-slate-800 dark:text-slate-200">
              “{{ collectionLabel }}”
            </span>
            <span v-else>{{ t('typing.placeholderShort') }}</span>
            —
            <router-link
              class="font-semibold text-slate-800 underline hover:no-underline dark:text-indigo-400"
              to="/dictionary?tab=collections"
            >
              {{ t('typing.collectionBack') }}
            </router-link>
          </template>
          <template v-else>
            {{ t('typing.defaultLine') }}
            <router-link
              class="font-semibold text-slate-800 underline hover:no-underline dark:text-indigo-400"
              to="/dictionary"
            >
              {{ t('typing.defaultLink') }}
            </router-link>.
          </template>
        </p>
      </div>
      <router-link
        to="/practice"
        class="inline-flex w-fit items-center rounded-lg border border-slate-200 bg-white px-4 py-2 text-sm font-semibold text-slate-800 shadow-sm hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-100 dark:hover:bg-slate-700"
      >
        {{ t('typing.practiceMenu') }}
      </router-link>
    </header>

    <div
      v-if="!canUse"
      class="mt-10 rounded-2xl border border-amber-200/60 bg-amber-50/80 p-6 text-amber-950 dark:border-amber-900/45 dark:bg-amber-950/25 dark:text-amber-100"
    >
      <p class="font-semibold">{{ t('typing.signInTitle') }}</p>
      <p class="mt-1 text-sm text-amber-900/90 dark:text-amber-200/90">
        {{ t('typing.signInBody') }}
      </p>
    </div>

    <template v-else>
      <div
        v-if="loadError"
        class="mt-6 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-800 dark:border-rose-900/50 dark:bg-rose-950/40 dark:text-rose-200"
      >
        {{ loadError }}
      </div>

      <div v-else-if="loading" class="mt-10 text-center text-sm text-slate-600 dark:text-slate-400">
        {{ t('typing.loading') }}
      </div>

      <div
        v-else-if="words.length === 0"
        class="mt-10 rounded-2xl border border-slate-200 bg-white/80 p-8 text-center shadow-sm dark:border-slate-700 dark:bg-slate-900/60"
      >
        <p class="font-medium text-slate-700 dark:text-slate-200">
          {{ collectionQueryId != null ? t('typing.emptyCollection') : t('typing.emptyLibrary') }}
        </p>
        <p class="mt-2 text-sm text-slate-500 dark:text-slate-400">
          {{
            collectionQueryId != null ? t('typing.emptyCollectionHint') : t('typing.emptyLibraryHint')
          }}
        </p>
        <router-link
          :to="collectionQueryId != null ? `/dictionary/collections/${collectionQueryId}` : '/dictionary'"
          class="mt-4 inline-flex rounded-lg bg-slate-900 px-5 py-2.5 text-sm font-semibold text-white hover:bg-slate-800 dark:bg-indigo-600 dark:hover:bg-indigo-500"
        >
          {{ collectionQueryId != null ? t('typing.openCollection') : t('typing.openMyWords') }}
        </router-link>
      </div>

      <template v-else>
        <div class="mt-8 flex flex-wrap items-center gap-3">
          <div
            class="inline-flex rounded-full bg-slate-200/70 p-1 ring-1 ring-slate-200/80 dark:bg-slate-800/90 dark:ring-slate-700"
          >
            <button
              type="button"
              class="rounded-full px-4 py-2 text-sm font-semibold transition-colors"
              :class="
                promptLang === 'en'
                  ? 'bg-white text-slate-900 shadow-sm dark:bg-slate-700 dark:text-white'
                  : 'text-slate-600 dark:text-slate-400 dark:hover:text-slate-200'
              "
              @click="promptLang = 'en'"
            >
              {{ t('typing.promptEn') }}
            </button>
            <button
              type="button"
              class="rounded-full px-4 py-2 text-sm font-semibold transition-colors"
              :class="
                promptLang === 'ru'
                  ? 'bg-white text-slate-900 shadow-sm dark:bg-slate-700 dark:text-white'
                  : 'text-slate-600 dark:text-slate-400 dark:hover:text-slate-200'
              "
              @click="promptLang = 'ru'"
            >
              {{ t('typing.promptRu') }}
            </button>
          </div>

          <label class="flex items-center gap-2 text-sm text-slate-700 dark:text-slate-300">
            <span class="font-medium">{{ t('typing.answerField') }}</span>
            <select
              v-model="answerField"
              class="rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm font-medium text-slate-900 shadow-sm dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100"
            >
              <option value="kana">{{ t('typing.answerKana') }}</option>
              <option value="reading">{{ t('typing.answerReading') }}</option>
              <option value="japan">{{ t('typing.answerJapan') }}</option>
            </select>
          </label>

          <button
            type="button"
            class="rounded-lg border border-slate-200 bg-white px-4 py-2 text-sm font-semibold text-slate-800 shadow-sm hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-100 dark:hover:bg-slate-700"
            @click="rebuildDeck"
          >
            {{ t('typing.shuffle') }}
          </button>
        </div>

        <p class="mt-3 text-xs text-slate-500 dark:text-slate-400">
          {{ answerHintLabel() }}{{ t('typing.hintSuffix') }}
        </p>

        <div class="flex flex-wrap justify-center gap-4">
          <div
            v-for="id in orderedIds"
            :key="id"
            class="flex min-h-[9rem] min-w-[112px] flex-1 basis-[calc(50%-0.5rem)] flex-col items-center justify-center gap-3 rounded-xl border-2 p-4 shadow-sm ring-1 ring-black/5 transition-all hover:shadow-md sm:max-w-[280px] sm:basis-[240px] md:min-h-[10rem] md:p-5 dark:ring-white/10"
            :class="cardClass(id)"
          >
            <p class="text-[10px] font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">
              {{ promptLang === 'ru' ? t('typing.cardPromptRu') : t('typing.cardPromptEn') }}
            </p>
            <p
              class="max-h-24 w-full overflow-y-auto px-1 text-center text-lg font-bold leading-snug text-slate-900 text-balance md:text-xl dark:text-white"
            >
              {{ promptText(wordMap[id]) }}
            </p>
            <label class="flex w-full max-w-[11rem] flex-col items-center text-xs font-medium text-slate-600 dark:text-slate-400">
              <span class="mb-1">{{ t('typing.yourAnswer') }}</span>
              <input
                v-model="userInputs[id]"
                type="text"
                autocomplete="off"
                class="mt-0.5 w-full rounded-lg border-2 border-slate-400 bg-white px-2 py-2 text-center text-sm font-medium text-slate-900 md:text-base dark:border-slate-500 dark:bg-slate-900 dark:text-slate-100 dark:placeholder:text-slate-500"
                :placeholder="answerField === 'japan' ? t('typing.placeholderJapan') : t('typing.placeholderShort')"
              />
            </label>
          </div>
        </div>
      </template>
    </template>
  </div>
</template>
