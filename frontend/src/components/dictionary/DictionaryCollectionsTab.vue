<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  collectionNumericId,
  getCollectionDescription,
  getCollectionName,
  getEnglish,
  getJapanese,
  getReading
} from '@/utils/wordDisplay'

defineOptions({
  name: 'DictionaryCollectionsTab'
})

const { t, locale } = useI18n()

const props = defineProps({
  collections: {
    type: Array,
    default: () => []
  },
  totalCollections: {
    type: Number,
    default: 0
  },
  collectionPreviews: {
    type: Object,
    default: () => ({})
  },
  loading: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['open-create-collection'])

const router = useRouter()

const hasCollections = computed(() => props.collections && props.collections.length > 0)

const showFilterEmpty = computed(
  () =>
    !props.loading &&
    props.collections.length === 0 &&
    props.totalCollections > 0
)

function previewFor(c) {
  const id = collectionNumericId(c)
  if (id == null) return { words: [], total: 0, loading: false }
  return props.collectionPreviews[String(id)] ?? props.collectionPreviews[id] ?? { words: [], total: 0, loading: false }
}

function wordCountLabel(c) {
  void locale.value
  const p = previewFor(c)
  const n = p.total ?? c?.words_count ?? p.words?.length ?? 0
  return n === 1 ? t('dictionary.wordSingular') : t('dictionary.wordPlural', { n })
}

function openCollection(c) {
  const id = collectionNumericId(c)
  if (id != null) router.push({ name: 'dictionary-collection', params: { id: String(id) } })
}
</script>

<template>
  <div>
    <div
      v-if="!loading && !hasCollections && !showFilterEmpty"
      class="rounded-2xl bg-white/70 backdrop-blur-sm p-8 shadow-xl border border-slate-200/50 dark:border-slate-700/50 dark:bg-slate-900/60"
    >
      <div class="mx-auto flex max-w-md flex-col items-center text-center">
        <div class="rounded-xl bg-slate-50 p-4 ring-1 ring-slate-100 dark:bg-slate-800 dark:ring-slate-700">
          <span class="text-3xl">🗂️</span>
        </div>
        <p class="mt-3 text-sm font-semibold text-slate-700 dark:text-slate-200">{{ t('dictionary.collectionsEmptyTitle') }}</p>
        <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">{{ t('dictionary.collectionsEmptyHint') }}</p>

        <button
          type="button"
          class="mt-5 inline-flex items-center gap-2 rounded-lg bg-slate-900 px-4 py-2.5 text-sm font-semibold text-white shadow hover:bg-slate-800 dark:bg-indigo-600 dark:hover:bg-indigo-500"
          @click="emit('open-create-collection')"
        >
          <span class="text-lg leading-none">+</span>
          {{ t('dictionary.addCollection') }}
        </button>
      </div>
    </div>

    <div
      v-else-if="showFilterEmpty"
      class="rounded-2xl border border-slate-200 bg-slate-50/80 p-10 text-center text-sm text-slate-600 dark:border-slate-700 dark:bg-slate-900/40 dark:text-slate-400"
    >
      {{ t('dictionary.collectionsFilterEmpty') }}
    </div>

    <div
      v-else
      class="rounded-2xl bg-white/70 backdrop-blur-sm p-5 shadow-xl border border-slate-200/50 dark:border-slate-700/50 dark:bg-slate-900/60"
    >
      <div v-if="loading" class="py-10 text-center text-sm text-slate-600 dark:text-slate-400">
        {{ t('dictionary.collectionsLoading') }}
      </div>

      <div v-else class="flex flex-row flex-wrap gap-4">
        <article
          v-for="(c, idx) in collections"
          :key="collectionNumericId(c) ?? idx"
          class="box-border flex w-full min-w-0 flex-col rounded-xl border border-slate-200/70 bg-white/60 p-4 shadow-sm transition-colors hover:border-slate-300 hover:bg-white/90 dark:border-slate-600/70 dark:bg-slate-800/50 dark:hover:border-slate-500 dark:hover:bg-slate-800/85 sm:w-[calc(50%-0.5rem)] sm:max-w-[calc(50%-0.5rem)] lg:w-[calc(33.333%-0.67rem)] lg:max-w-[calc(33.333%-0.67rem)] xl:w-[calc(25%-0.75rem)] xl:max-w-[calc(25%-0.75rem)]"
        >
          <button type="button" class="w-full text-left" @click="openCollection(c)">
            <div class="flex min-h-[4.5rem] flex-col gap-1">
              <div class="text-base font-semibold text-slate-900 line-clamp-2 dark:text-white">
                {{ getCollectionName(c) }}
              </div>
              <div v-if="getCollectionDescription(c)" class="text-xs text-slate-600 line-clamp-2 dark:text-slate-400">
                {{ getCollectionDescription(c) }}
              </div>
              <div class="mt-auto text-xs font-medium text-slate-500 dark:text-slate-400">{{ wordCountLabel(c) }}</div>
            </div>
          </button>

          <div v-if="previewFor(c).loading" class="mt-3 text-xs text-slate-400">{{ t('dictionary.collectionsPreviewLoading') }}</div>

          <ul
            v-else-if="previewFor(c).words?.length"
            class="mt-3 space-y-2 border-t border-slate-100 pt-3 dark:border-slate-700"
          >
            <li
              v-for="(w, wi) in previewFor(c).words"
              :key="w?.id ?? w?.word_id ?? wi"
              class="flex flex-wrap items-baseline gap-x-2 text-sm"
            >
              <span class="font-semibold text-slate-900 dark:text-white">{{ getJapanese(w) }}</span>
              <span class="text-slate-500 dark:text-slate-400">{{ getReading(w) }}</span>
              <span v-if="getEnglish(w)" class="text-slate-600 dark:text-slate-400">· {{ getEnglish(w) }}</span>
            </li>
            <li
              v-if="(previewFor(c).total ?? 0) > previewFor(c).words.length"
              class="text-xs font-medium text-slate-500 dark:text-slate-400"
            >
              {{ t('dictionary.collectionsMoreBefore', { n: previewFor(c).total - previewFor(c).words.length }) }}
              <span class="underline">{{ t('dictionary.collectionsMoreOpen') }}</span>
            </li>
          </ul>

          <p v-else class="mt-3 border-t border-slate-100 pt-3 text-xs text-slate-400 dark:border-slate-700">
            {{ t('dictionary.collectionsNoWords') }}
          </p>

          <div class="mt-3 flex flex-wrap gap-2">
            <router-link
              v-if="(previewFor(c).total ?? 0) > 0"
              :to="{ path: '/practice/vocabulary', query: { collection: String(collectionNumericId(c)) } }"
              class="inline-flex rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-800 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100 dark:hover:bg-slate-800"
              @click.stop
            >
              {{ t('dictionary.collectionsPractice') }}
            </router-link>
            <button
              type="button"
              class="inline-flex rounded-lg px-3 py-1.5 text-xs font-semibold text-slate-600 hover:bg-slate-100 dark:text-slate-400 dark:hover:bg-slate-700/80"
              @click.stop="openCollection(c)"
            >
              {{ t('dictionary.collectionsViewAll') }}
            </button>
          </div>
        </article>
      </div>
    </div>
  </div>
</template>
