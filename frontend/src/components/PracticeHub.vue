<script setup>
import { useI18n } from 'vue-i18n'

defineOptions({
  name: 'PracticeHub'
})

const { t } = useI18n()
</script>

<template>
  <div class="relative mx-auto max-w-4xl px-4 py-12 md:py-16">
    <header class="text-center">
      <p class="text-sm font-semibold uppercase tracking-wide text-indigo-600 dark:text-indigo-400">{{ t('practiceHub.badge') }}</p>
      <h1 class="mt-2 text-3xl font-bold tracking-tight text-slate-900 md:text-4xl dark:text-white">
        {{ t('practiceHub.title') }}
      </h1>
      <p class="mx-auto mt-3 max-w-xl text-slate-600 dark:text-slate-400">
        {{ t('practiceHub.subtitle') }}
      </p>
    </header>

    <div class="mt-12 grid gap-6 md:grid-cols-2">
      <router-link
        to="/practice/kana"
        class="group flex flex-col rounded-2xl border border-slate-200 bg-white p-8 shadow-sm ring-1 ring-slate-100 transition hover:border-emerald-300 hover:shadow-md dark:border-slate-700 dark:bg-slate-900/70 dark:ring-slate-800 dark:hover:border-emerald-600"
      >
        <span class="text-3xl" aria-hidden="true">あ</span>
        <h2 class="mt-4 text-xl font-bold text-slate-900 dark:text-white">{{ t('practiceHub.kanaDrillTitle') }}</h2>
        <p class="mt-2 flex-1 text-sm text-slate-600 dark:text-slate-400">
          {{ t('practiceHub.kanaDrillDesc') }}
        </p>
        <span class="mt-6 text-sm font-semibold text-emerald-700 group-hover:underline dark:text-emerald-400">
          {{ t('practiceHub.kanaDrillCta') }}
        </span>
      </router-link>

      <router-link
        to="/practice/vocabulary"
        class="group flex flex-col rounded-2xl border border-slate-200 bg-white p-8 shadow-sm ring-1 ring-slate-100 transition hover:border-indigo-300 hover:shadow-md dark:border-slate-700 dark:bg-slate-900/70 dark:ring-slate-800 dark:hover:border-indigo-600"
      >
        <span class="text-3xl" aria-hidden="true">語</span>
        <h2 class="mt-4 text-xl font-bold text-slate-900 dark:text-white">{{ t('practiceHub.vocabTitle') }}</h2>
        <p class="mt-2 flex-1 text-sm text-slate-600 dark:text-slate-400">
          {{ t('practiceHub.vocabDesc') }}
        </p>
        <span class="mt-6 text-sm font-semibold text-indigo-700 group-hover:underline dark:text-indigo-400">
          {{ t('practiceHub.vocabCta') }}
        </span>
      </router-link>
    </div>

    <p class="mt-10 text-center text-sm text-slate-500 dark:text-slate-400">
      {{ t('practiceHub.footerNew') }}
      <router-link class="font-semibold text-slate-800 underline hover:no-underline dark:text-slate-200" to="/learn">
        {{ t('practiceHub.footerLearn') }}
      </router-link>
      · {{ t('practiceHub.footerLists') }}
      <router-link class="font-semibold text-slate-800 underline hover:no-underline dark:text-slate-200" to="/words/browse">
        {{ t('practiceHub.footerBrowse') }}
      </router-link>
    </p>
  </div>
</template>
