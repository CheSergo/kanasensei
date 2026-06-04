<script setup>
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { storeToRefs } from 'pinia'
import { useAuthStore } from '@/stores/auth'
import CollectionFormModal from '@/components/dictionary/CollectionFormModal.vue'
import {
  fetchCollection,
  fetchCollectionWords,
  updateCollection,
  deleteCollection,
  addWordToCollection,
  removeWordFromCollection
} from '@/utils/collectionsApi'
import { fetchUserWords } from '@/utils/userWordsApi'
import {
  getCollectionName,
  getCollectionDescription,
  getEnglish,
  getJapanese,
  getReading,
  getRussian,
  normalizeWordRow,
  wordNumericId
} from '@/utils/wordDisplay'

defineOptions({
  name: 'DictionaryCollectionDetail'
})

const { t, locale } = useI18n()

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const { token } = storeToRefs(auth)

const collectionId = computed(() => {
  const raw = route.params.id
  const n = Number(raw)
  return Number.isFinite(n) ? n : null
})

const collection = ref(null)
const words = ref([])
const myWords = ref([])
const loading = ref(false)
const errorText = ref('')

const editOpen = ref(false)
const addWordOpen = ref(false)
const deleteConfirmOpen = ref(false)
const actionBusy = ref(false)

const canView = computed(() => Boolean(token.value))

const practiceHref = computed(() => {
  if (collectionId.value == null) return '/practice/vocabulary'
  return { path: '/practice/vocabulary', query: { collection: String(collectionId.value) } }
})

const wordsCountLine = computed(() => {
  void locale.value
  return t('collectionDetail.wordsCount', { n: words.value.length })
})

const wordIdsInCollection = computed(() => {
  const s = new Set()
  for (const w of words.value) {
    const id = wordNumericId(w)
    if (id != null) s.add(id)
  }
  return s
})

const availableToAdd = computed(() =>
  myWords.value.filter((w) => {
    const id = wordNumericId(w)
    return id != null && !wordIdsInCollection.value.has(id)
  })
)

async function loadMyWords() {
  const list = await fetchUserWords()
  myWords.value = (Array.isArray(list) ? list : []).map(normalizeWordRow)
}

async function loadCollectionData() {
  if (!canView.value || collectionId.value == null) return
  loading.value = true
  errorText.value = ''
  try {
    const [colRes, wordList] = await Promise.all([
      fetchCollection(collectionId.value),
      fetchCollectionWords(collectionId.value),
      loadMyWords()
    ])
    collection.value = colRes?.collection ?? colRes
    words.value = (Array.isArray(wordList) ? wordList : []).map(normalizeWordRow)
  } catch (e) {
    errorText.value = e?.message || String(e)
    collection.value = null
    words.value = []
  } finally {
    loading.value = false
  }
}

async function saveEdit(payload, done) {
  if (collectionId.value == null) return
  actionBusy.value = true
  try {
    const updated = await updateCollection(collectionId.value, payload)
    collection.value = updated?.collection ?? updated ?? { ...collection.value, ...payload }
    editOpen.value = false
  } catch (e) {
    errorText.value = e?.message || String(e)
  } finally {
    actionBusy.value = false
    if (typeof done === 'function') done()
  }
}

async function confirmDelete() {
  if (collectionId.value == null) return
  actionBusy.value = true
  try {
    await deleteCollection(collectionId.value)
    router.push({ path: '/dictionary', query: { tab: 'collections' } })
  } catch (e) {
    errorText.value = e?.message || String(e)
    deleteConfirmOpen.value = false
  } finally {
    actionBusy.value = false
  }
}

async function removeWord(wordId) {
  if (collectionId.value == null) return
  try {
    await removeWordFromCollection(collectionId.value, wordId)
    words.value = words.value.filter((w) => wordNumericId(w) !== wordId)
  } catch (e) {
    errorText.value = e?.message || String(e)
  }
}

async function addWord(wordId) {
  if (collectionId.value == null) return
  try {
    await addWordToCollection(collectionId.value, wordId)
    const found = myWords.value.find((w) => wordNumericId(w) === wordId)
    if (found && !words.value.some((w) => wordNumericId(w) === wordId)) {
      words.value = [...words.value, found]
    }
  } catch (e) {
    errorText.value = e?.message || String(e)
  }
}

watch(
  [token, collectionId],
  () => {
    if (canView.value && collectionId.value != null) loadCollectionData()
    else {
      collection.value = null
      words.value = []
    }
  },
  { immediate: true }
)
</script>

<template>
  <div class="relative mx-auto w-full max-w-screen-2xl px-4 py-10 md:py-14">
    <div v-if="!canView" class="mx-auto max-w-3xl">
      <div
        class="rounded-2xl border border-slate-200/50 bg-white/70 p-6 shadow-xl backdrop-blur-sm dark:border-slate-700/50 dark:bg-slate-900/70"
      >
        <h2 class="text-2xl font-bold text-slate-900 dark:text-white">{{ t('collectionDetail.guestTitle') }}</h2>
        <p class="mt-3 text-sm text-slate-600 dark:text-slate-400">{{ t('collectionDetail.guestBody') }}</p>
      </div>
    </div>

    <div v-else>
      <router-link
        to="/dictionary?tab=collections"
        class="inline-flex text-sm font-semibold text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100"
      >
        {{ t('collectionDetail.back') }}
      </router-link>

      <div v-if="loading" class="mt-10 text-center text-sm text-slate-600 dark:text-slate-400">
        {{ t('collectionDetail.loading') }}
      </div>

      <div
        v-else-if="errorText && !collection"
        class="mt-6 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-800 dark:border-rose-900/50 dark:bg-rose-950/35 dark:text-rose-200"
      >
        {{ errorText }}
      </div>

      <template v-else>
        <header class="mt-4 flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
          <div>
            <h1 class="text-3xl font-bold tracking-tight text-slate-900 dark:text-white">
              {{ getCollectionName(collection) || t('collectionDetail.guestTitle') }}
            </h1>
            <p v-if="getCollectionDescription(collection)" class="mt-1 text-slate-500 dark:text-slate-400">
              {{ getCollectionDescription(collection) }}
            </p>
            <p class="mt-2 text-sm text-slate-500 dark:text-slate-400">{{ wordsCountLine }}</p>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <router-link
              v-if="words.length > 0"
              :to="practiceHref"
              class="inline-flex items-center rounded-lg bg-slate-900 px-4 py-2.5 text-sm font-semibold text-white shadow hover:bg-slate-800 dark:bg-indigo-600 dark:hover:bg-indigo-500"
            >
              {{ t('collectionDetail.practiceCollection') }}
            </router-link>
            <button
              type="button"
              class="inline-flex items-center rounded-lg border border-slate-200 bg-white px-4 py-2.5 text-sm font-semibold text-slate-800 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-100 dark:hover:bg-slate-700"
              @click="editOpen = true"
            >
              {{ t('collectionDetail.edit') }}
            </button>
            <button
              type="button"
              class="inline-flex items-center rounded-lg border border-rose-200 bg-white px-4 py-2.5 text-sm font-semibold text-rose-700 hover:bg-rose-50 dark:border-rose-900/50 dark:bg-rose-950/30 dark:text-rose-300 dark:hover:bg-rose-950/50"
              @click="deleteConfirmOpen = true"
            >
              {{ t('collectionDetail.delete') }}
            </button>
            <button
              type="button"
              class="inline-flex items-center rounded-lg border border-slate-200 bg-white px-4 py-2.5 text-sm font-semibold text-slate-800 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-100 dark:hover:bg-slate-700"
              @click="addWordOpen = true"
            >
              {{ t('collectionDetail.addWord') }}
            </button>
          </div>
        </header>

        <p v-if="errorText" class="mt-4 text-sm text-rose-600 dark:text-rose-400">{{ errorText }}</p>

        <section
          class="mt-8 rounded-2xl border border-slate-200/50 bg-white/70 p-5 shadow-xl backdrop-blur-sm dark:border-slate-700/50 dark:bg-slate-900/55"
        >
          <div v-if="words.length === 0" class="py-10 text-center">
            <p class="text-sm font-medium text-slate-700 dark:text-slate-300">
              {{ t('collectionDetail.emptyTitle') }}
            </p>
            <button
              type="button"
              class="mt-4 inline-flex rounded-lg bg-slate-900 px-4 py-2.5 text-sm font-semibold text-white hover:bg-slate-800 dark:bg-indigo-600 dark:hover:bg-indigo-500"
              @click="addWordOpen = true"
            >
              {{ t('collectionDetail.emptyCta') }}
            </button>
          </div>

          <ul v-else class="flex flex-col gap-2">
            <li
              v-for="(w, idx) in words"
              :key="wordNumericId(w) ?? idx"
              class="flex flex-row flex-wrap items-center gap-x-4 gap-y-3 rounded-xl border border-slate-200/80 bg-white/80 px-4 py-3 shadow-sm transition-colors hover:border-slate-300 hover:bg-white dark:border-slate-600/80 dark:bg-slate-800/60 dark:hover:border-slate-500 dark:hover:bg-slate-800/85"
            >
              <div class="flex min-w-0 flex-1 flex-row flex-wrap items-baseline gap-x-4 gap-y-1">
                <span class="text-xl font-semibold tracking-tight text-slate-900 dark:text-white tabular-nums">
                  {{ getJapanese(w) }}
                </span>
                <span class="text-sm text-slate-500 dark:text-slate-400">{{ getReading(w) }}</span>
                <span
                  v-if="getEnglish(w)"
                  class="inline-flex items-center gap-1.5 text-sm text-slate-700 dark:text-slate-300"
                >
                  <span
                    class="rounded-md bg-slate-100 px-1.5 py-0.5 text-[10px] font-bold uppercase tracking-wide text-slate-500 dark:bg-slate-900 dark:text-slate-400"
                  >
                    {{ t('collectionDetail.labelEn') }}
                  </span>
                  {{ getEnglish(w) }}
                </span>
                <span
                  v-if="getRussian(w)"
                  class="inline-flex items-center gap-1.5 text-sm text-slate-600 dark:text-slate-400"
                >
                  <span
                    class="rounded-md bg-slate-100 px-1.5 py-0.5 text-[10px] font-bold uppercase tracking-wide text-slate-500 dark:bg-slate-900 dark:text-slate-400"
                  >
                    {{ t('collectionDetail.labelRu') }}
                  </span>
                  {{ getRussian(w) }}
                </span>
              </div>
              <button
                v-if="wordNumericId(w) != null"
                type="button"
                class="shrink-0 rounded-lg border border-rose-200 bg-white px-3 py-2 text-xs font-semibold text-rose-700 hover:bg-rose-50 dark:border-rose-900/45 dark:bg-slate-900 dark:text-rose-300 dark:hover:bg-rose-950/40"
                @click="removeWord(wordNumericId(w))"
              >
                {{ t('collectionDetail.remove') }}
              </button>
            </li>
          </ul>
        </section>
      </template>
    </div>

    <CollectionFormModal
      :open="editOpen"
      mode="edit"
      :initial-name="getCollectionName(collection)"
      :initial-description="getCollectionDescription(collection)"
      @close="editOpen = false"
      @submit="saveEdit"
    />

    <Teleport to="body">
      <div
        v-if="deleteConfirmOpen"
        class="fixed inset-0 z-[100] flex items-center justify-center bg-black/40 p-4 backdrop-blur-[2px] dark:bg-black/55"
        @click.self="deleteConfirmOpen = false"
      >
        <div
          class="w-full max-w-md rounded-2xl bg-white p-6 shadow-2xl dark:bg-slate-900 dark:ring-1 dark:ring-white/10"
        >
          <h2 class="text-lg font-bold text-slate-900 dark:text-white">{{ t('collectionDetail.deleteModalTitle') }}</h2>
          <p class="mt-2 text-sm text-slate-600 dark:text-slate-400">
            {{ t('collectionDetail.deleteModalBody', { name: getCollectionName(collection) || '' }) }}
          </p>
          <div class="mt-6 flex justify-end gap-3">
            <button
              type="button"
              class="rounded-xl border border-slate-200 px-4 py-2 text-sm font-semibold text-slate-800 hover:bg-slate-50 dark:border-slate-600 dark:text-slate-200 dark:hover:bg-slate-800"
              @click="deleteConfirmOpen = false"
            >
              {{ t('collectionDetail.cancel') }}
            </button>
            <button
              type="button"
              class="rounded-xl bg-rose-600 px-4 py-2 text-sm font-semibold text-white hover:bg-rose-700 disabled:opacity-60 dark:bg-rose-700 dark:hover:bg-rose-600"
              :disabled="actionBusy"
              @click="confirmDelete"
            >
              {{ t('collectionDetail.delete') }}
            </button>
          </div>
        </div>
      </div>

      <div
        v-if="addWordOpen"
        class="fixed inset-0 z-[100] flex items-center justify-center bg-black/40 p-4 backdrop-blur-[2px] dark:bg-black/55"
        @click.self="addWordOpen = false"
      >
        <div
          class="flex max-h-[85vh] w-full max-w-lg flex-col overflow-hidden rounded-2xl bg-white shadow-2xl dark:bg-slate-900 dark:ring-1 dark:ring-white/10"
        >
          <div class="border-b border-slate-100 px-5 py-4 dark:border-slate-700">
            <h2 class="text-lg font-bold text-slate-900 dark:text-white">{{ t('collectionDetail.addWordModalTitle') }}</h2>
            <p class="text-xs text-slate-500 dark:text-slate-400">
              {{ t('collectionDetail.addWordModalHint') }}
            </p>
          </div>
          <div class="space-y-2 overflow-y-auto p-4">
            <p v-if="availableToAdd.length === 0" class="py-6 text-center text-sm text-slate-500 dark:text-slate-400">
              {{ t('collectionDetail.addWordModalEmpty') }}
            </p>
            <button
              v-for="(w, idx) in availableToAdd"
              :key="wordNumericId(w) ?? idx"
              type="button"
              class="flex w-full flex-row flex-wrap items-baseline gap-x-3 gap-y-1 rounded-xl border border-slate-200 px-4 py-3 text-left transition-colors hover:bg-slate-50 dark:border-slate-600 dark:hover:bg-slate-800"
              @click="addWord(wordNumericId(w))"
            >
              <span class="text-lg font-semibold text-slate-900 dark:text-white">{{ getJapanese(w) }}</span>
              <span class="text-sm text-slate-500 dark:text-slate-400">{{ getReading(w) }}</span>
            </button>
          </div>
          <div class="border-t border-slate-100 px-5 py-3 dark:border-slate-700">
            <button
              type="button"
              class="w-full rounded-lg border border-slate-200 py-2 text-sm font-semibold text-slate-800 hover:bg-slate-50 dark:border-slate-600 dark:text-slate-200 dark:hover:bg-slate-800"
              @click="addWordOpen = false"
            >
              {{ t('collectionDetail.close') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
