<script setup>
import { computed, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { storeToRefs } from 'pinia'
import { useAuthStore } from '@/stores/auth'
import { addUserWordLink, fetchGlobalWordsCatalog, fetchUserWords } from '@/utils/userWordsApi'
import { fetchCollections } from '@/utils/collectionsApi'
import { getWordsList } from '@/utils/getList'
import {
  getEnglish,
  getJapanese,
  getReading,
  getRussian,
  normalizeWordRow,
  wordNumericId,
  collectionNumericId,
  getCollectionName,
  getCollectionDescription
} from '@/utils/wordDisplay'

defineOptions({
  name: 'BrowseWords'
})

const { t } = useI18n()

const { token } = storeToRefs(useAuthStore())
const router = useRouter()

const browseTab = ref('words')
const collectionsList = ref([])
const collectionsLoading = ref(false)
const collectionsSearchQuery = ref('')
const searchQuery = ref('')

const filteredCollections = computed(() => {
  const q = collectionsSearchQuery.value.trim().toLowerCase()
  if (!q) return collectionsList.value
  return collectionsList.value.filter((c) => {
    const name = (getCollectionName(c) || '').toLowerCase()
    const desc = (getCollectionDescription(c) || '').toLowerCase()
    return name.includes(q) || desc.includes(q)
  })
})

async function loadBrowseCollections() {
  if (!token.value) {
    collectionsList.value = []
    return
  }
  collectionsLoading.value = true
  try {
    const list = await fetchCollections()
    collectionsList.value = Array.isArray(list) ? list : []
  } catch {
    collectionsList.value = []
  } finally {
    collectionsLoading.value = false
  }
}

const wordsList = ref([])
const loading = ref(false)
const loadError = ref('')
const myWordIds = ref(new Set())
const rowStatus = ref({})

const CATALOG_PAGE_SIZE = 25
const catalogPage = ref(1)
const catalogSortField = ref('japan')
const catalogSortOrder = ref('asc')
const catalogMetadata = ref(null)

const catalogSortParam = computed(() => {
  const f = catalogSortField.value
  return catalogSortOrder.value === 'desc' ? `-${f}` : f
})

const SEARCH_DEBOUNCE_MS = 500
let debounceTimer = null
let catalogLoadSeq = 0

const canSave = computed(() => Boolean(token.value))

function clearSearchDebounce() {
  clearTimeout(debounceTimer)
  debounceTimer = null
}

async function refreshMyWordIds() {
  if (!token.value) {
    myWordIds.value = new Set()
    return
  }
  try {
    const list = await fetchUserWords()
    const s = new Set()
    for (const w of Array.isArray(list) ? list : []) {
      const id = wordNumericId(normalizeWordRow(w))
      if (id != null) s.add(id)
    }
    myWordIds.value = s
  } catch {
    myWordIds.value = new Set()
  }
}

async function loadCatalog() {
  const seq = ++catalogLoadSeq
  loading.value = true
  loadError.value = ''
  try {
    const q = searchQuery.value.trim()
    if (token.value) {
      const { words, metadata } = await fetchGlobalWordsCatalog({
        search: q || undefined,
        page: catalogPage.value,
        page_size: CATALOG_PAGE_SIZE,
        sort: catalogSortParam.value
      })
      if (seq !== catalogLoadSeq) return
      wordsList.value = Array.isArray(words) ? words : []
      catalogMetadata.value = metadata
      if (metadata?.current_page != null) {
        catalogPage.value = metadata.current_page
      }
    } else {
      catalogMetadata.value = null
      const list = await getWordsList(q ? { japan: q } : {})
      const alt = !list?.length && q ? await getWordsList({ reading: q }) : null
      if (seq !== catalogLoadSeq) return
      const primary = Array.isArray(list) ? list : []
      const fallback = Array.isArray(alt) ? alt : []
      wordsList.value = primary.length ? primary : fallback
    }
  } catch (e) {
    if (seq !== catalogLoadSeq) return
    loadError.value = e?.message || String(e)
    wordsList.value = []
    catalogMetadata.value = null
  } finally {
    if (seq === catalogLoadSeq) loading.value = false
  }
}

function runCatalogSearch() {
  clearSearchDebounce()
  catalogPage.value = 1
  loadCatalog()
}

function scheduleSearch() {
  clearSearchDebounce()
  debounceTimer = setTimeout(() => {
    debounceTimer = null
    catalogPage.value = 1
    loadCatalog()
  }, SEARCH_DEBOUNCE_MS)
}

function onCatalogControlsChange() {
  catalogPage.value = 1
  loadCatalog()
}

function goCatalogPage(delta) {
  const m = catalogMetadata.value
  if (!m || !token.value) return
  const next = catalogPage.value + delta
  const clamped = Math.min(Math.max(next, m.first_page), m.last_page)
  if (clamped === catalogPage.value) return
  catalogPage.value = clamped
  loadCatalog()
}

watch(searchQuery, scheduleSearch)

watch(
  token,
  () => {
    clearSearchDebounce()
    catalogPage.value = 1
    refreshMyWordIds()
    loadCatalog()
    loadBrowseCollections()
  },
  { immediate: true }
)

onUnmounted(clearSearchDebounce)

function isMine(id) {
  if (id == null) return false
  return myWordIds.value.has(Number(id))
}

async function saveWord(w) {
  const id = wordNumericId(w)
  if (id == null || !token.value || isMine(id)) return
  rowStatus.value = { ...rowStatus.value, [id]: 'saving' }
  try {
    await addUserWordLink(id)
    myWordIds.value = new Set([...myWordIds.value, id])
    rowStatus.value = { ...rowStatus.value, [id]: 'saved' }
  } catch {
    rowStatus.value = { ...rowStatus.value, [id]: 'error' }
  }
}

function openCollection(c) {
  const id = collectionNumericId(c)
  if (id != null) router.push({ name: 'dictionary-collection', params: { id: String(id) } })
}

function saveLabel(id) {
  const s = rowStatus.value[id]
  if (s === 'saving') return t('browse.saving')
  if (s === 'saved') return t('browse.saved')
  if (s === 'error') return t('browse.retry')
  return t('browse.addToMyWords')
}
</script>

<template>
  <div class="mx-auto w-full max-w-screen-xl px-4 py-10 md:py-14">
    <header class="max-w-2xl">
      <p class="text-sm font-semibold uppercase tracking-wide text-indigo-600 dark:text-indigo-400">{{ t('browse.badge') }}</p>
      <h1 class="mt-2 text-3xl font-bold tracking-tight text-slate-900 md:text-4xl dark:text-white">
        {{ t('browse.title') }}
      </h1>
      <p class="mt-2 text-slate-600 dark:text-slate-400">
        {{ t('browse.intro') }}
        <router-link class="font-semibold text-indigo-700 underline hover:no-underline dark:text-indigo-400" to="/dictionary">
          {{ t('browse.introLink') }}
        </router-link>
        {{ t('browse.introSuffix') }}
      </p>
    </header>

    <div
      role="tablist"
      :aria-label="t('browse.tablistAria')"
      class="mt-8 inline-flex rounded-full bg-slate-200/70 p-1 ring-1 ring-slate-200/90 dark:bg-slate-800/80 dark:ring-slate-700/90"
    >
      <button
        type="button"
        role="tab"
        :aria-selected="browseTab === 'words'"
        class="rounded-full px-6 py-2.5 text-sm font-semibold transition-colors"
        :class="
          browseTab === 'words'
            ? 'bg-white text-slate-900 shadow-sm ring-1 ring-slate-200 dark:bg-slate-800 dark:text-white dark:ring-slate-600'
            : 'text-slate-600 hover:bg-slate-100/80 dark:text-slate-400 dark:hover:bg-slate-700/60'
        "
        @click="browseTab = 'words'"
      >
        {{ t('browse.tabWords') }}
      </button>
      <button
        type="button"
        role="tab"
        :aria-selected="browseTab === 'collections'"
        class="rounded-full px-6 py-2.5 text-sm font-semibold transition-colors"
        :class="
          browseTab === 'collections'
            ? 'bg-white text-slate-900 shadow-sm ring-1 ring-slate-200 dark:bg-slate-800 dark:text-white dark:ring-slate-600'
            : 'text-slate-600 hover:bg-slate-100/80 dark:text-slate-400 dark:hover:bg-slate-700/60'
        "
        @click="browseTab = 'collections'"
      >
        {{ t('browse.tabCollections') }}
      </button>
    </div>

    <!-- Words tab -->
    <div v-if="browseTab === 'words'" class="mt-8">
      <div class="flex flex-col gap-4 sm:flex-row sm:items-end">
        <label class="block flex-1">
          <span class="text-sm font-semibold text-slate-700 dark:text-slate-300">{{ t('browse.searchWords') }}</span>
          <input
            v-model="searchQuery"
            type="search"
            :placeholder="t('browse.searchWordsPlaceholder')"
            class="mt-1 w-full rounded-xl border border-slate-200 bg-white px-4 py-3 text-slate-900 shadow-sm focus:border-indigo-400 focus:outline-none focus:ring-2 focus:ring-indigo-500/20 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100 dark:placeholder:text-slate-500"
            @keyup.enter="runCatalogSearch"
          />
        </label>
        <button
          type="button"
          class="rounded-xl bg-slate-900 px-6 py-3 text-sm font-semibold text-white shadow hover:bg-slate-800 dark:bg-indigo-600 dark:hover:bg-indigo-500"
          @click="runCatalogSearch"
        >
          {{ t('browse.search') }}
        </button>
      </div>

      <div v-if="token" class="mt-4 grid max-w-2xl gap-4 sm:grid-cols-2">
        <label class="block">
          <span class="text-sm font-semibold text-slate-700 dark:text-slate-300">{{ t('browse.sortLabel') }}</span>
          <select
            v-model="catalogSortField"
            class="mt-1 w-full rounded-xl border border-slate-200 bg-white px-4 py-3 text-slate-900 shadow-sm focus:border-indigo-400 focus:outline-none focus:ring-2 focus:ring-indigo-500/20 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100"
            @change="onCatalogControlsChange"
          >
            <option value="japan">{{ t('browse.sortFieldJapan') }}</option>
            <option value="kana">{{ t('browse.sortFieldKana') }}</option>
            <option value="english">{{ t('browse.sortFieldEnglish') }}</option>
            <option value="russian">{{ t('browse.sortFieldRussian') }}</option>
          </select>
        </label>
        <label class="block">
          <span class="text-sm font-semibold text-slate-700 dark:text-slate-300">{{ t('browse.sortOrderLabel') }}</span>
          <select
            v-model="catalogSortOrder"
            class="mt-1 w-full rounded-xl border border-slate-200 bg-white px-4 py-3 text-slate-900 shadow-sm focus:border-indigo-400 focus:outline-none focus:ring-2 focus:ring-indigo-500/20 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100"
            @change="onCatalogControlsChange"
          >
            <option value="asc">{{ t('browse.sortOrderAsc') }}</option>
            <option value="desc">{{ t('browse.sortOrderDesc') }}</option>
          </select>
        </label>
      </div>

      <p class="mt-3 text-xs text-slate-500 dark:text-slate-400">
        {{ t('browse.guestHint') }}
      </p>

      <div
        v-if="loadError"
        class="mt-6 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-800 dark:border-rose-900/50 dark:bg-rose-950/30 dark:text-rose-200"
      >
        {{ loadError }}
      </div>

      <div v-else-if="loading" class="mt-10 text-center text-sm text-slate-600 dark:text-slate-400">
        {{ t('browse.loading') }}
      </div>

      <div
        v-else-if="wordsList.length === 0"
        class="mt-10 rounded-2xl border border-slate-200 bg-slate-50/80 p-10 text-center text-slate-600 dark:border-slate-700 dark:bg-slate-900/40 dark:text-slate-400"
      >
        {{ t('browse.emptyWords') }}
      </div>

      <ul v-else class="mt-8 flex flex-col gap-2">
        <li
          v-for="(w, idx) in wordsList"
          :key="wordNumericId(w) ?? idx"
          class="flex flex-row flex-wrap items-center gap-x-4 gap-y-2 rounded-xl border border-slate-200 bg-white/90 px-4 py-3 shadow-sm dark:border-slate-700 dark:bg-slate-900/70"
        >
          <div class="flex min-w-0 flex-1 flex-row flex-wrap items-center gap-x-5 gap-y-1">
            <span class="text-xl font-semibold text-slate-900 dark:text-white">{{ getJapanese(w) }}</span>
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
          <div class="flex shrink-0 flex-row items-center gap-2">
            <template v-if="canSave">
              <button
                v-if="wordNumericId(w) != null && !isMine(wordNumericId(w))"
                type="button"
                class="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-semibold text-white hover:bg-indigo-700 disabled:opacity-50 dark:bg-indigo-500 dark:hover:bg-indigo-400"
                :disabled="rowStatus[wordNumericId(w)] === 'saving'"
                @click="saveWord(w)"
              >
                {{ saveLabel(wordNumericId(w)) }}
              </button>
              <span
                v-else-if="wordNumericId(w) != null"
                class="rounded-lg bg-slate-100 px-4 py-2 text-sm font-medium text-slate-600 dark:bg-slate-800 dark:text-slate-300"
              >
                {{ t('browse.inMyWords') }}
              </span>
            </template>
            <p v-else class="text-sm font-medium text-slate-600 dark:text-slate-400">
              {{ t('browse.signInToSave') }}
            </p>
          </div>
        </li>
      </ul>

      <div
        v-if="token && catalogMetadata"
        class="mt-8 flex flex-col gap-3 border-t border-slate-200 pt-8 sm:flex-row sm:items-center sm:justify-between dark:border-slate-700"
      >
        <p class="text-sm text-slate-600 dark:text-slate-400">
          {{
            t('browse.paginationSummary', {
              current: catalogMetadata.current_page,
              last: catalogMetadata.last_page,
              total: catalogMetadata.total_records
            })
          }}
        </p>
        <div class="flex flex-wrap gap-2">
          <button
            type="button"
            class="rounded-xl border border-slate-200 bg-white px-4 py-2 text-sm font-semibold text-slate-800 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-100 dark:hover:bg-slate-700"
            :disabled="loading || catalogMetadata.current_page <= catalogMetadata.first_page"
            @click="goCatalogPage(-1)"
          >
            {{ t('browse.paginationPrev') }}
          </button>
          <button
            type="button"
            class="rounded-xl border border-slate-200 bg-white px-4 py-2 text-sm font-semibold text-slate-800 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-100 dark:hover:bg-slate-700"
            :disabled="loading || catalogMetadata.current_page >= catalogMetadata.last_page"
            @click="goCatalogPage(1)"
          >
            {{ t('browse.paginationNext') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Collections tab -->
    <div v-else class="mt-8">
      <div
        v-if="!token"
        class="rounded-2xl border border-amber-200/60 bg-amber-50/80 p-8 text-amber-950 dark:border-amber-900/40 dark:bg-amber-950/25 dark:text-amber-100"
      >
        <p class="font-semibold">{{ t('browse.collectionsSignInTitle') }}</p>
        <p class="mt-2 text-sm text-amber-900/90 dark:text-amber-200/90">
          {{ t('browse.collectionsSignInDesc') }}
        </p>
      </div>

      <template v-else>
        <label class="block max-w-xl">
          <span class="text-sm font-semibold text-slate-700 dark:text-slate-300">{{ t('browse.searchCollections') }}</span>
          <input
            v-model="collectionsSearchQuery"
            type="search"
            :placeholder="t('browse.searchCollectionsPlaceholder')"
            class="mt-1 w-full rounded-xl border border-slate-200 bg-white px-4 py-3 text-slate-900 shadow-sm focus:border-indigo-400 focus:outline-none focus:ring-2 focus:ring-indigo-500/20 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100 dark:placeholder:text-slate-500"
          />
        </label>
        <p
          v-if="collectionsList.length && filteredCollections.length !== collectionsList.length"
          class="mt-2 text-xs text-slate-500 dark:text-slate-400"
        >
          {{ t('browse.showing', { filtered: filteredCollections.length, total: collectionsList.length }) }}
        </p>

        <div v-if="collectionsLoading" class="mt-10 text-center text-sm text-slate-600 dark:text-slate-400">
          {{ t('browse.loadingCollections') }}
        </div>
        <div
          v-else-if="!collectionsList.length"
          class="mt-10 rounded-2xl border border-slate-200 bg-slate-50/80 p-10 text-center text-slate-600 dark:border-slate-700 dark:bg-slate-900/40 dark:text-slate-400"
        >
          <p>{{ t('browse.emptyCollections') }}</p>
          <router-link
            to="/dictionary?tab=collections"
            class="mt-4 inline-block font-semibold text-indigo-700 underline dark:text-indigo-400"
          >
            {{ t('browse.createCollectionsLink') }}
          </router-link>
        </div>
        <div
          v-else-if="!filteredCollections.length"
          class="mt-10 text-center text-sm text-slate-600 dark:text-slate-400"
        >
          {{ t('browse.noMatchCollections') }}
        </div>
        <ul v-else class="mt-8 flex flex-col gap-2">
          <li
            v-for="(c, idx) in filteredCollections"
            :key="collectionNumericId(c) ?? idx"
            class="flex flex-row flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200 bg-white/90 px-4 py-3 shadow-sm dark:border-slate-700 dark:bg-slate-900/70"
          >
            <button
              type="button"
              class="flex min-w-0 flex-1 flex-row flex-wrap items-baseline gap-x-4 gap-y-1 text-left"
              @click="openCollection(c)"
            >
              <span class="text-lg font-semibold text-slate-900 dark:text-white">{{ getCollectionName(c) }}</span>
              <span v-if="getCollectionDescription(c)" class="text-sm text-slate-600 dark:text-slate-400">
                {{ getCollectionDescription(c) }}
              </span>
            </button>
            <router-link
              :to="{ path: '/practice/vocabulary', query: { collection: String(collectionNumericId(c)) } }"
              class="shrink-0 rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs font-semibold text-slate-800 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-100 dark:hover:bg-slate-700"
              @click.stop
            >
              {{ t('browse.practice') }}
            </router-link>
          </li>
        </ul>
      </template>
    </div>
  </div>
</template>
