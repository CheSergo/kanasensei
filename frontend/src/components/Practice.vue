<script setup>
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import PracticeHiragana from '@/components/PracticeHiragana.vue'
import PracticeKatakana from '@/components/PracticeKatakana.vue'

defineOptions({
  name: 'AppPractice'
})

const { t } = useI18n()
const route = useRoute()

const activeTab = ref('hiragana')

function tabFromQuery() {
  const s = route.query.script
  return s === 'katakana' ? 'katakana' : 'hiragana'
}

watch(
  () => route.query.script,
  () => {
    activeTab.value = tabFromQuery()
  },
  { immediate: true }
)

const tabButtonClass = (id) =>
  activeTab.value === id
    ? 'bg-slate-900 text-white shadow-sm dark:bg-emerald-600 dark:text-white dark:shadow-emerald-900/30'
    : 'border border-gray-200 bg-white text-slate-800 hover:bg-gray-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700'
</script>

<template>
  <div class="relative min-h-[calc(100vh-4rem)] overflow-x-hidden">
    <div class="relative z-[1] mx-auto max-w-6xl px-4 py-10 md:py-14">
      <header class="text-center">
        <p class="text-sm font-semibold uppercase tracking-wide text-emerald-700 dark:text-emerald-400">{{ t('practiceKana.badge') }}</p>
        <h1 class="mt-2 text-3xl font-bold tracking-tight text-slate-900 md:text-4xl dark:text-white">
          {{ t('practiceKana.title') }}
        </h1>
        <p class="mx-auto mt-2 max-w-xl text-gray-500 dark:text-slate-400">
          {{ t('practiceKana.subtitle') }}
        </p>
        <p class="mx-auto mt-4 flex flex-wrap items-center justify-center gap-x-3 gap-y-2 text-sm text-slate-600 dark:text-slate-400">
          <router-link class="font-semibold text-slate-900 underline hover:no-underline dark:text-slate-100" to="/practice">
            {{ t('practiceKana.menuLink') }}
          </router-link>
          <span class="text-slate-300 dark:text-slate-600" aria-hidden="true">|</span>
          <router-link class="font-semibold text-slate-900 underline hover:no-underline dark:text-slate-100" to="/practice/vocabulary">
            {{ t('practiceKana.vocabLink') }}
          </router-link>
        </p>

        <div
          role="tablist"
          :aria-label="t('practiceKana.tablistAria')"
          class="mt-8 inline-flex rounded-full bg-white p-1 shadow-md ring-1 ring-gray-200 dark:bg-slate-800/90 dark:shadow-lg dark:ring-slate-600"
        >
          <button
            type="button"
            role="tab"
            :aria-selected="activeTab === 'hiragana'"
            class="rounded-full px-7 py-2.5 text-sm font-semibold transition-colors"
            :class="tabButtonClass('hiragana')"
            @click="activeTab = 'hiragana'"
          >
            {{ t('practiceKana.tabHiragana') }}
          </button>
          <button
            type="button"
            role="tab"
            :aria-selected="activeTab === 'katakana'"
            class="rounded-full px-7 py-2.5 text-sm font-semibold transition-colors"
            :class="tabButtonClass('katakana')"
            @click="activeTab = 'katakana'"
          >
            {{ t('practiceKana.tabKatakana') }}
          </button>
        </div>
      </header>

      <PracticeHiragana v-show="activeTab === 'hiragana'" class="mt-10" />
      <PracticeKatakana v-show="activeTab === 'katakana'" class="mt-10" />
    </div>
  </div>
</template>
