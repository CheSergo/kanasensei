<script setup>
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { storeToRefs } from 'pinia'
import { useAuthStore } from '@/stores/auth'

import DictionaryWordsTab from '@/components/dictionary/DictionaryWordsTab.vue'
import DictionaryCollectionsTab from '@/components/dictionary/DictionaryCollectionsTab.vue'
import AddWordChoiceModal from '@/components/dictionary/AddWordChoiceModal.vue'
import AddWordModal from '@/components/dictionary/AddWordModal.vue'
import DictionaryBrowseWordsDrawer from '@/components/dictionary/DictionaryBrowseWordsDrawer.vue'
import CollectionFormModal from '@/components/dictionary/CollectionFormModal.vue'

import {
  fetchUserWords,
  addUserWordLink,
  removeUserWordLink,
  createCatalogWord,
  extractCreatedWordId
} from '@/utils/userWordsApi'
import {
  fetchCollections,
  fetchCollectionWords,
  createCollection as postCollection
} from '@/utils/collectionsApi'
import { collectionNumericId, normalizeWordRow, getCollectionName, getCollectionDescription } from '@/utils/wordDisplay'

defineOptions({
  name: 'DictionaryPage'
})

const { t } = useI18n()

const auth = useAuthStore()
const { token } = storeToRefs(auth)
const route = useRoute()
const router = useRouter()

const activeTab = ref('words')

const words = ref([])
const collections = ref([])
/** @type {import('vue').Ref<Record<string, { words: object[], total: number, loading: boolean }>>} */
const collectionPreviews = ref({})
const wordsSearchQuery = ref('')
const collectionsSearchQuery = ref('')

function wordMatchesQuery(w, q) {
  const s = q.trim().toLowerCase()
  if (!s) return true
  const hay = [
    w?.japan,
    w?.kana,
    w?.reading,
    w?.english,
    w?.russian,
    w?.character
  ]
    .filter(Boolean)
    .map((x) => String(x).toLowerCase())
  return hay.some((p) => p.includes(s))
}

const filteredWords = computed(() =>
  words.value.filter((w) => wordMatchesQuery(w, wordsSearchQuery.value))
)

const filteredCollections = computed(() => {
  const q = collectionsSearchQuery.value.trim().toLowerCase()
  if (!q) return collections.value
  return collections.value.filter((c) => {
    const name = (getCollectionName(c) || '').toLowerCase()
    const desc = (getCollectionDescription(c) || '').toLowerCase()
    return name.includes(q) || desc.includes(q)
  })
})

const filteredCollectionPreviews = computed(() => {
  const src = collectionPreviews.value
  const out = {}
  for (const c of filteredCollections.value) {
    const id = collectionNumericId(c)
    if (id != null && src[String(id)]) out[String(id)] = src[String(id)]
  }
  return out
})

const collectionJumpId = ref('')

const loading = ref(false)
const errorText = ref('')

const addWordChoiceOpen = ref(false)
const addManualOpen = ref(false)
const browseWordsOpen = ref(false)
const createCollectionOpen = ref(false)

const tabsCountWords = computed(() => words.value.length)
const tabsCountCollections = computed(() => collections.value.length)

const canView = computed(() => Boolean(token.value))

/** Ids already linked in `user_words` — for disabling global picker rows */
const myWordIdSet = computed(() => {
  const s = new Set()
  for (const w of words.value) {
    const id = w?.id ?? w?.word_id
    if (id != null) s.add(Number(id))
  }
  return s
})

function openAddWordFlow() {
  if (auth.isAdmin) {
    addWordChoiceOpen.value = true
  } else {
    browseWordsOpen.value = true
  }
}

function onChooseManual() {
  addWordChoiceOpen.value = false
  addManualOpen.value = true
}

function onChooseCatalog() {
  addWordChoiceOpen.value = false
  browseWordsOpen.value = true
}

async function loadMyWords() {
  const list = await fetchUserWords()
  words.value = Array.isArray(list) ? list : []
}

async function loadCollectionPreviews(cols) {
  const next = {}
  await Promise.all(
    cols.map(async (c) => {
      const id = collectionNumericId(c)
      if (id == null) return
      const key = String(id)
      next[key] = { words: [], total: 0, loading: true }
      try {
        const all = await fetchCollectionWords(id)
        const normalized = (Array.isArray(all) ? all : []).map(normalizeWordRow)
        next[key] = {
          words: normalized.slice(0, 5),
          total: normalized.length,
          loading: false
        }
      } catch {
        next[key] = { words: [], total: 0, loading: false }
      }
    })
  )
  collectionPreviews.value = next
}

async function loadCollections() {
  const list = await fetchCollections()
  const cols = Array.isArray(list) ? list : []
  collections.value = cols
  if (cols.length) await loadCollectionPreviews(cols)
  else collectionPreviews.value = {}
}

function goToCollectionFromDropdown() {
  const id = collectionJumpId.value
  if (!id) return
  router.push({ name: 'dictionary-collection', params: { id } })
  collectionJumpId.value = ''
}

async function loadAll() {
  if (!canView.value) return
  loading.value = true
  errorText.value = ''
  try {
    await Promise.all([loadMyWords(), loadCollections()])
  } catch (e) {
    errorText.value = e?.message || String(e)
  } finally {
    loading.value = false
  }
}

async function addWord(payload, done) {
  if (!auth.isAdmin) {
    errorText.value = t('dictionary.adminOnlyNewWord')
    if (typeof done === 'function') done()
    return
  }
  try {
    const created = await createCatalogWord({
      japan: payload.japan,
      reading: payload.reading,
      kana: payload.kana || payload.reading,
      english: payload.meaning || '',
      russian: payload.russian || '',
      part_of_speach: '',
      level: '',
      tags: []
    })
    const newId = extractCreatedWordId(created)
    if (newId != null) {
      await addUserWordLink(newId)
    }
    addManualOpen.value = false
    await loadMyWords()
  } catch (e) {
    errorText.value = e?.message || String(e)
  } finally {
    if (typeof done === 'function') done()
  }
}

async function removeWord(wordId) {
  try {
    await removeUserWordLink(wordId)
    await loadMyWords()
  } catch (e) {
    errorText.value = e?.message || String(e)
  }
}

async function createCollection(payload, done) {
  try {
    await postCollection({
      name: payload.name,
      description: payload.description || ''
    })
    createCollectionOpen.value = false
    await loadCollections()
  } catch (e) {
    errorText.value = e?.message || String(e)
  } finally {
    if (typeof done === 'function') done()
  }
}

watch(
  () => route.query.tab,
  (tab) => {
    if (tab === 'collections') activeTab.value = 'collections'
    else if (tab === 'words') activeTab.value = 'words'
  },
  { immediate: true }
)

watch(
  token,
  () => {
    if (canView.value) loadAll()
    else {
      words.value = []
      collections.value = []
      collectionPreviews.value = {}
      errorText.value = ''
      addWordChoiceOpen.value = false
      addManualOpen.value = false
      browseWordsOpen.value = false
    }
  },
  { immediate: true }
)
</script>

<template>
  <div class="relative mx-auto w-full max-w-screen-2xl px-4 py-10 md:py-14">
    <div v-if="!canView" class="mx-auto max-w-3xl">
      <div
        class="rounded-2xl bg-white/70 backdrop-blur-sm p-6 shadow-xl border border-slate-200/50 dark:border-slate-700/50 dark:bg-slate-900/70"
      >
        <h2 class="text-2xl font-bold text-slate-900 dark:text-white">{{ t('dictionary.guestTitle') }}</h2>
        <p class="mt-3 text-sm text-slate-600 dark:text-slate-400">
          {{ t('dictionary.guestBody') }}
        </p>
      </div>
    </div>

    <div v-else>
      <header class="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h1 class="text-3xl font-bold tracking-tight text-slate-900 dark:text-white">{{ t('dictionary.title') }}</h1>
          <p class="mt-1 text-slate-500 dark:text-slate-400">
            {{ t('dictionary.subtitle') }}
          </p>
        </div>
        <router-link
          to="/practice/vocabulary"
          class="inline-flex w-fit items-center rounded-lg bg-slate-900 px-4 py-2.5 text-sm font-semibold text-white shadow hover:bg-slate-800 dark:bg-indigo-600 dark:hover:bg-indigo-500"
        >
          {{ t('dictionary.typingCta') }}
        </router-link>
      </header>

      <div class="mt-6 flex flex-col gap-4">
        <div class="flex flex-wrap items-center gap-3">
          <button
            type="button"
            class="inline-flex items-center gap-2 rounded-full bg-white px-4 py-2 text-sm font-semibold ring-1 ring-slate-200 hover:bg-slate-50 dark:bg-slate-800 dark:ring-slate-600 dark:hover:bg-slate-700"
            :class="
              activeTab === 'words'
                ? 'shadow-sm dark:text-white'
                : 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100'
            "
            @click="activeTab = 'words'"
          >
            {{ t('dictionary.tabWords', { n: tabsCountWords }) }}
          </button>
          <button
            type="button"
            class="inline-flex items-center gap-2 rounded-full bg-white px-4 py-2 text-sm font-semibold ring-1 ring-slate-200 hover:bg-slate-50 dark:bg-slate-800 dark:ring-slate-600 dark:hover:bg-slate-700"
            :class="
              activeTab === 'collections'
                ? 'shadow-sm dark:text-white'
                : 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100'
            "
            @click="activeTab = 'collections'"
          >
            {{ t('dictionary.tabCollections', { n: tabsCountCollections }) }}
          </button>
        </div>

        <div v-if="activeTab === 'words'" class="max-w-xl">
          <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300">{{ t('dictionary.searchWords') }}</label>
          <input
            v-model="wordsSearchQuery"
            type="search"
            :placeholder="t('dictionary.searchWordsPlaceholder')"
            class="mt-1 w-full rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-sm text-slate-900 shadow-sm focus:border-indigo-400 focus:outline-none focus:ring-2 focus:ring-indigo-400/20 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100 dark:placeholder:text-slate-500"
          />
          <p
            v-if="words.length && filteredWords.length !== words.length"
            class="mt-1 text-xs text-slate-500 dark:text-slate-400"
          >
            {{ t('dictionary.showingWords', { filtered: filteredWords.length, total: words.length }) }}
          </p>
        </div>

        <div v-if="activeTab === 'collections'" class="max-w-xl">
          <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300">{{ t('dictionary.searchCollections') }}</label>
          <input
            v-model="collectionsSearchQuery"
            type="search"
            :placeholder="t('dictionary.searchCollectionsPlaceholder')"
            class="mt-1 w-full rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-sm text-slate-900 shadow-sm focus:border-indigo-400 focus:outline-none focus:ring-2 focus:ring-indigo-400/20 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100 dark:placeholder:text-slate-500"
          />
          <p
            v-if="collections.length && filteredCollections.length !== collections.length"
            class="mt-1 text-xs text-slate-500 dark:text-slate-400"
          >
            {{ t('dictionary.showingCollections', { filtered: filteredCollections.length, total: collections.length }) }}
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-3">
          <button
            v-if="activeTab === 'words'"
            type="button"
            class="inline-flex items-center gap-2 rounded-lg bg-slate-900 px-4 py-2.5 text-sm font-semibold text-white shadow hover:bg-slate-800 dark:bg-indigo-600 dark:hover:bg-indigo-500"
            @click="openAddWordFlow"
          >
            <span class="text-lg leading-none">+</span>
            {{ t('dictionary.addWord') }}
          </button>

          <button
            v-if="activeTab === 'collections'"
            type="button"
            class="inline-flex items-center gap-2 rounded-lg bg-slate-900 px-4 py-2.5 text-sm font-semibold text-white shadow hover:bg-slate-800 dark:bg-indigo-600 dark:hover:bg-indigo-500"
            @click="createCollectionOpen = true"
          >
            <span class="text-lg leading-none">+</span>
            {{ t('dictionary.addCollection') }}
          </button>

          <label
            v-if="activeTab === 'collections' && filteredCollections.length > 0"
            class="inline-flex items-center gap-2 text-sm text-slate-700 dark:text-slate-300"
          >
            <span class="font-medium">{{ t('dictionary.openCollection') }}</span>
            <select
              v-model="collectionJumpId"
              class="rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm font-medium shadow-sm dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100"
              @change="goToCollectionFromDropdown"
            >
              <option value="">{{ t('dictionary.openCollectionChoose') }}</option>
              <option
                v-for="c in filteredCollections"
                :key="collectionNumericId(c)"
                :value="String(collectionNumericId(c))"
              >
                {{ c.name || c.collection_name }}
              </option>
            </select>
          </label>

          <p v-if="errorText" class="text-sm text-rose-600 dark:text-rose-400">
            {{ errorText }}
          </p>
        </div>
      </div>

      <section class="mt-6">
        <DictionaryWordsTab
          v-show="activeTab === 'words'"
          :words="filteredWords"
          :total-words="words.length"
          :loading="loading"
          @open-add-word="openAddWordFlow"
          @remove="removeWord"
        />

        <DictionaryCollectionsTab
          v-show="activeTab === 'collections'"
          :collections="filteredCollections"
          :collection-previews="filteredCollectionPreviews"
          :total-collections="collections.length"
          :loading="loading"
          @open-create-collection="createCollectionOpen = true"
        />
      </section>
    </div>

    <AddWordChoiceModal
      :open="addWordChoiceOpen"
      @close="addWordChoiceOpen = false"
      @choose-manual="onChooseManual"
      @choose-catalog="onChooseCatalog"
    />

    <AddWordModal :open="addManualOpen" @close="addManualOpen = false" @submit="addWord" />

    <DictionaryBrowseWordsDrawer
      :open="browseWordsOpen"
      :existing-word-ids="myWordIdSet"
      @close="browseWordsOpen = false"
      @added="loadMyWords"
    />

    <CollectionFormModal
      :open="createCollectionOpen"
      mode="create"
      @close="createCollectionOpen = false"
      @submit="createCollection"
    />
  </div>
</template>
