<script setup>
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { addUserWordLink, fetchGlobalWordsCatalog } from '@/utils/userWordsApi'

defineOptions({
  name: 'DictionaryBrowseWordsDrawer'
})

const props = defineProps({
  open: {
    type: Boolean,
    default: false
  },
  /** Word ids already in the user's dictionary (disable or show "Saved") */
  existingWordIds: {
    type: Object,
    default: () => new Set()
  }
})

const emit = defineEmits(['close', 'added'])

const { t } = useI18n()

const searchQuery = ref('')
const catalogWords = ref([])
const loading = ref(false)
const loadError = ref('')
const rowStatus = ref({})

let debounceTimer = null

function wordRowId(w) {
  return w?.id ?? w?.word_id ?? null
}

function isAlreadyMine(id) {
  if (id == null) return false
  const set = props.existingWordIds
  if (set instanceof Set) return set.has(Number(id))
  if (Array.isArray(set)) return set.includes(Number(id))
  return false
}

async function loadCatalog() {
  loading.value = true
  loadError.value = ''
  try {
    const { words } = await fetchGlobalWordsCatalog({
      search: searchQuery.value.trim() || undefined,
      page_size: 80,
      page: 1,
      sort: 'japan'
    })
    catalogWords.value = Array.isArray(words) ? words : []
  } catch (e) {
    loadError.value = e?.message || String(e)
    catalogWords.value = []
  } finally {
    loading.value = false
  }
}

function scheduleSearch() {
  clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    loadCatalog()
  }, 350)
}

watch(
  () => props.open,
  (v) => {
    if (v) {
      searchQuery.value = ''
      rowStatus.value = {}
      loadCatalog()
    } else {
      catalogWords.value = []
      loadError.value = ''
    }
  }
)

watch(searchQuery, () => {
  if (!props.open) return
  scheduleSearch()
})

function close() {
  emit('close')
}

async function addFromCatalog(w) {
  const id = wordRowId(w)
  if (id == null || isAlreadyMine(id)) return
  rowStatus.value = { ...rowStatus.value, [id]: 'saving' }
  try {
    await addUserWordLink(id)
    rowStatus.value = { ...rowStatus.value, [id]: 'saved' }
    emit('added')
  } catch {
    rowStatus.value = { ...rowStatus.value, [id]: 'error' }
  }
}

function addButtonLabel(id) {
  if (isAlreadyMine(id)) return t('browse.inMyWords')
  const s = rowStatus.value[id]
  if (s === 'saving') return t('dictionary.globalDrawerAdding')
  if (s === 'saved') return t('dictionary.globalDrawerAdded')
  if (s === 'error') return t('browse.retry')
  return t('dictionary.globalDrawerAdd')
}

function addButtonDisabled(id) {
  if (isAlreadyMine(id)) return true
  const s = rowStatus.value[id]
  return s === 'saving' || s === 'saved'
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-[101] flex items-end justify-center bg-black/20 p-0 backdrop-blur-[1px] dark:bg-black/55 sm:items-stretch sm:justify-end"
      @click.self="close"
    >
      <div
        role="dialog"
        aria-modal="true"
        :aria-label="t('dictionary.globalDrawerAria')"
        class="flex h-full max-h-[90vh] w-full flex-col rounded-t-2xl bg-white shadow-2xl ring-1 ring-black/5 dark:bg-slate-900 dark:ring-white/10 sm:max-h-none sm:w-[min(100%,28rem)] sm:rounded-none sm:rounded-l-2xl"
      >
        <div class="flex shrink-0 items-start justify-between border-b border-slate-100 px-5 py-4 dark:border-slate-700">
          <div>
            <h2 class="text-lg font-bold text-slate-900 dark:text-white">
              {{ t('dictionary.globalDrawerTitle') }}
            </h2>
            <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
              {{ t('dictionary.globalDrawerSubtitle') }}
            </p>
          </div>
          <button
            type="button"
            class="rounded-lg px-2 py-1 text-slate-500 hover:bg-slate-100 hover:text-slate-800 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100"
            :aria-label="t('auth.close')"
            @click="close"
          >
            ×
          </button>
        </div>

        <div class="shrink-0 border-b border-slate-100 px-5 py-3 dark:border-slate-700">
          <label class="block text-xs font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">
            {{ t('dictionary.globalDrawerSearch') }}
          </label>
          <input
            v-model="searchQuery"
            type="search"
            class="mt-1 w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-sm text-slate-900 outline-none ring-0 placeholder:text-slate-400 focus:border-slate-400 focus:bg-white dark:border-slate-600 dark:bg-slate-800 dark:text-slate-100 dark:placeholder:text-slate-500 dark:focus:border-slate-500 dark:focus:bg-slate-900"
            :placeholder="t('dictionary.globalDrawerSearchPlaceholder')"
            autocomplete="off"
          />
        </div>

        <div class="min-h-0 flex-1 overflow-y-auto px-5 py-4">
          <p v-if="loadError" class="text-sm text-rose-600 dark:text-rose-400">
            {{ loadError }}
          </p>
          <p v-else-if="loading" class="py-8 text-center text-sm text-slate-500 dark:text-slate-400">
            {{ t('nav.loading') }}
          </p>
          <p
            v-else-if="catalogWords.length === 0"
            class="py-8 text-center text-sm text-slate-500 dark:text-slate-400"
          >
            {{ t('dictionary.globalDrawerEmpty') }}
          </p>
          <ul v-else class="space-y-3">
            <li
              v-for="(w, idx) in catalogWords"
              :key="wordRowId(w) ?? idx"
              class="rounded-xl border border-slate-100 bg-slate-50/80 p-3 dark:border-slate-700 dark:bg-slate-800/80"
            >
              <div class="flex flex-wrap items-start justify-between gap-2">
                <div class="min-w-0 flex-1">
                  <p class="text-base font-semibold text-slate-900 dark:text-white">
                    {{ w.kana || w.japan }}
                  </p>
                  <p class="text-sm text-slate-600 dark:text-slate-300">
                    <span v-if="w.reading">{{ w.reading }}</span>
                    <span v-if="w.japan && w.kana && w.japan !== w.kana" class="text-slate-400 dark:text-slate-500">
                      · {{ w.japan }}
                    </span>
                  </p>
                  <p v-if="w.english" class="mt-1 text-xs text-slate-700 dark:text-slate-300">
                    {{ w.english }}
                  </p>
                  <p v-if="w.russian" class="mt-1 text-xs text-slate-600 dark:text-slate-400">
                    {{ w.russian }}
                  </p>
                </div>
                <button
                  v-if="wordRowId(w) != null"
                  type="button"
                  class="shrink-0 rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white hover:bg-slate-800 disabled:cursor-not-allowed disabled:bg-slate-200 disabled:text-slate-600 disabled:hover:bg-slate-200 dark:bg-indigo-600 dark:text-white dark:hover:bg-indigo-500 dark:disabled:bg-slate-700 dark:disabled:text-slate-300 dark:disabled:hover:bg-slate-700"
                  :disabled="addButtonDisabled(wordRowId(w))"
                  @click="addFromCatalog(w)"
                >
                  {{ addButtonLabel(wordRowId(w)) }}
                </button>
              </div>
            </li>
          </ul>
        </div>
      </div>
    </div>
  </Teleport>
</template>
