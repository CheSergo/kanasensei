<script setup>
import { getWordsList } from '@/utils/getList'
import { addUserWordLink, fetchUserWords } from '@/utils/userWordsApi'
import { normalizeWordRow, wordNumericId } from '@/utils/wordDisplay'
import { storeToRefs } from 'pinia'
import { useAuthStore } from '@/stores/auth'
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

defineOptions({
  name: 'LearnKanaDetailModal'
})

const { t } = useI18n()

const auth = useAuthStore()
const { token } = storeToRefs(auth)

const props = defineProps({
  open: {
    type: Boolean,
    default: false
  },
  item: {
    type: Object,
    default: null
  }
})

const emit = defineEmits(['close'])

const words = ref([])
const wordsLoading = ref(false)
const wordsFailed = ref(false)
const saveStatus = ref({})
const myWordIds = ref(new Set())

function close() {
  emit('close')
}

function formatStrokeLabel(key) {
  if (typeof key !== 'string') return String(key)
  return key.replace(/_/g, ' ')
}

function wordRowId(w) {
  return wordNumericId(w)
}

function isMine(id) {
  if (id == null) return false
  return myWordIds.value.has(Number(id))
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

async function saveWordToDictionary(w) {
  const id = wordRowId(w)
  if (id == null || !token.value || isMine(id)) return
  saveStatus.value = { ...saveStatus.value, [id]: 'saving' }
  try {
    await addUserWordLink(id)
    myWordIds.value = new Set([...myWordIds.value, id])
    saveStatus.value = { ...saveStatus.value, [id]: 'saved' }
  } catch {
    saveStatus.value = { ...saveStatus.value, [id]: 'error' }
  }
}

function saveLabel(id) {
  const s = saveStatus.value[id]
  if (s === 'saving') return t('browse.saving')
  if (s === 'saved') return t('browse.saved')
  if (s === 'error') return t('browse.retry')
  return t('learn.detailModal.addToDictionary')
}

async function loadWordsForItem(item) {
  if (!item) {
    words.value = []
    return
  }
  wordsLoading.value = true
  wordsFailed.value = false
  words.value = []

  try {
    let list = await getWordsList({ kana: item.symbol })
    if ((!list || list.length === 0) && item.romaji) {
      list = await getWordsList({ reading: item.romaji })
    }
    if ((!list || list.length === 0) && item.example) {
      list = await getWordsList({ japan: item.example })
    }
    words.value = Array.isArray(list) ? list : []
  } catch {
    wordsFailed.value = true
  } finally {
    wordsLoading.value = false
  }
}

watch(
  () => [props.open, props.item, token.value],
  ([open, item]) => {
    if (open && item) {
      refreshMyWordIds()
      loadWordsForItem(item)
    }
    if (!open) {
      words.value = []
      wordsFailed.value = false
      saveStatus.value = {}
      myWordIds.value = new Set()
    }
  },
  { immediate: true }
)
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open && item"
      class="fixed inset-0 z-[90] flex items-end justify-center bg-black/20 p-0 backdrop-blur-[1px] sm:items-stretch sm:justify-end"
      @click.self="close"
    >
      <div
        role="dialog"
        aria-modal="true"
        class="w-full overflow-y-auto bg-white shadow-2xl ring-1 ring-black/5 max-h-[90vh] rounded-t-2xl sm:max-h-none sm:h-full sm:w-[26rem] sm:rounded-none sm:rounded-l-2xl dark:bg-slate-900 dark:ring-white/10"
      >
        <div
          class="sticky top-0 flex items-start justify-between border-b border-slate-100 bg-white/95 px-5 py-4 backdrop-blur dark:border-slate-700 dark:bg-slate-900/95"
        >
          <div>
            <p class="text-4xl font-semibold text-slate-900 dark:text-white">
              {{ item.symbol }}
            </p>
            <p class="text-sm text-slate-500 dark:text-slate-400">
              {{ item.romaji }}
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

        <div class="space-y-5 px-5 py-4">
          <section v-if="item.example" class="rounded-xl bg-slate-50 p-4 ring-1 ring-slate-100 dark:bg-slate-800/80 dark:ring-slate-700">
            <h3 class="text-xs font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">
              {{ t('learn.detailModal.exampleWord') }}
            </h3>
            <p class="mt-1 text-lg font-medium text-slate-900 dark:text-white">
              {{ item.example }}
            </p>
            <p v-if="item.example_translate" class="mt-1 text-sm text-slate-600 dark:text-slate-400">
              {{ item.example_translate }}
            </p>
          </section>

          <section v-if="item.stroke_order?.length" class="space-y-2">
            <h3 class="text-xs font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">
              {{ t('learn.detailModal.strokeOrder') }}
            </h3>
            <ul class="flex flex-wrap gap-2">
              <li
                v-for="(s, i) in item.stroke_order"
                :key="i"
                class="rounded-lg bg-slate-100 px-2.5 py-1 text-xs text-slate-700 dark:bg-slate-800 dark:text-slate-300"
              >
                {{ formatStrokeLabel(s) }}
              </li>
            </ul>
          </section>

          <section v-if="item.audio" class="space-y-2">
            <h3 class="text-xs font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">
              {{ t('learn.detailModal.audio') }}
            </h3>
            <audio :src="item.audio" controls class="w-full" />
          </section>

          <section v-if="item.image" class="space-y-2">
            <h3 class="text-xs font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">
              {{ t('learn.detailModal.image') }}
            </h3>
            <img
              :src="item.image"
              :alt="item.symbol"
              class="max-h-48 w-auto rounded-lg border border-slate-200 object-contain dark:border-slate-600"
              loading="lazy"
            />
          </section>

          <section class="space-y-3 border-t border-slate-100 pt-4 dark:border-slate-700">
            <div class="flex items-center justify-between gap-2">
              <h3 class="text-xs font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">
                {{ t('learn.detailModal.dictionaryApi') }}
              </h3>
              <span v-if="wordsLoading" class="text-xs text-slate-400">{{ t('nav.loading') }}</span>
            </div>
            <p v-if="wordsFailed" class="text-sm text-rose-600 dark:text-rose-400">
              {{ t('learn.detailModal.wordsLoadError') }}
            </p>
            <p v-else-if="!wordsLoading && words.length === 0" class="text-sm text-slate-500 dark:text-slate-400">
              {{ t('learn.detailModal.wordsEmptyBefore') }}
              <code class="rounded bg-slate-100 px-1 dark:bg-slate-800 dark:text-slate-300">GET /v1/words</code>
              {{ t('learn.detailModal.wordsEmptyAfter') }}
              <code class="rounded bg-slate-100 px-1 dark:bg-slate-800 dark:text-slate-300">kana</code>,
              <code class="rounded bg-slate-100 px-1 dark:bg-slate-800 dark:text-slate-300">reading</code>{{ t('learn.detailModal.wordsEmptyEnd') }}
            </p>
            <div v-else-if="!wordsLoading && words.length > 0" class="space-y-3">
              <p v-if="!token" class="text-xs text-slate-500 dark:text-slate-400">
                {{ t('learn.detailModal.signInToSave') }}
              </p>
              <ul class="space-y-3">
              <li
                v-for="(w, idx) in words"
                :key="wordRowId(w) ?? idx"
                class="rounded-xl border border-slate-100 bg-slate-50/80 p-3 dark:border-slate-700 dark:bg-slate-800/60"
              >
                <div class="flex flex-wrap items-start justify-between gap-2">
                  <div class="min-w-0 flex-1">
                    <p class="text-base font-semibold text-slate-900 dark:text-white">
                      {{ w.kana || w.japan }}
                    </p>
                    <p class="text-sm text-slate-600 dark:text-slate-400">
                      <span v-if="w.reading">{{ w.reading }}</span>
                      <span v-if="w.japan && w.kana && w.japan !== w.kana" class="text-slate-400 dark:text-slate-500">
                        · {{ w.japan }}
                      </span>
                    </p>
                    <p v-if="w.english" class="mt-1 text-sm text-slate-700 dark:text-slate-300">
                      {{ w.english }}
                    </p>
                    <p v-if="w.russian" class="text-sm text-slate-600 dark:text-slate-400">
                      {{ w.russian }}
                    </p>
                  </div>
                  <button
                    v-if="token && wordRowId(w) != null && !isMine(wordRowId(w))"
                    type="button"
                    class="shrink-0 rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white hover:bg-slate-800 disabled:opacity-60 dark:bg-indigo-600 dark:hover:bg-indigo-500"
                    :disabled="saveStatus[wordRowId(w)] === 'saving'"
                    @click="saveWordToDictionary(w)"
                  >
                    {{ saveLabel(wordRowId(w)) }}
                  </button>
                  <span
                    v-else-if="token && wordRowId(w) != null"
                    class="shrink-0 rounded-lg bg-slate-100 px-3 py-1.5 text-xs font-semibold text-slate-600 dark:bg-slate-800 dark:text-slate-300"
                  >
                    {{ t('browse.inMyWords') }}
                  </span>
                </div>
                <div class="mt-2 flex flex-wrap gap-1.5 text-[11px] text-slate-500 dark:text-slate-400">
                  <span v-if="w.level" class="rounded bg-white px-2 py-0.5 ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-600">
                    {{ w.level }}
                  </span>
                  <span
                    v-if="w.part_of_speech || w.part_of_speach"
                    class="rounded bg-white px-2 py-0.5 ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-600"
                  >
                    {{ w.part_of_speech || w.part_of_speach }}
                  </span>
                  <span
                    v-for="tag in w.tags || []"
                    :key="tag"
                    class="rounded bg-white px-2 py-0.5 ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-600"
                  >
                    {{ tag }}
                  </span>
                </div>
              </li>
              </ul>
            </div>
          </section>
        </div>
      </div>
    </div>
  </Teleport>
</template>

