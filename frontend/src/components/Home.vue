<script setup>
import { useI18n } from 'vue-i18n'
import Card from './ui/Card.vue'

defineOptions({ name: 'AppHome' })

const { t } = useI18n()
</script>

<template>
  <div class="min-h-[calc(100vh-4rem)]">
    <div class="container mx-auto px-4 py-16">
      <div class="mb-12 text-center">
        <h1 class="mb-4 flex items-center justify-center gap-3 md:gap-4">
          <span class="sr-only">{{ t('app.name') }}</span>
          <span class="text-6xl leading-none" aria-hidden="true">あ</span>
          <span
            class="text-4xl font-bold tracking-tight text-slate-900 md:text-5xl dark:text-white"
            aria-hidden="true"
          >
            {{ t('app.name') }}
          </span>
        </h1>
        <p class="mx-auto max-w-2xl text-xl text-gray-600 dark:text-slate-400">
          {{ t('home.tagline') }}
        </p>
      </div>

      <div class="mb-6 text-center">
        <span class="text-xs font-bold uppercase tracking-widest text-emerald-700 dark:text-emerald-400">
          {{ t('home.sectionKana') }}
        </span>
      </div>
      <div
        class="mx-auto mb-16 flex max-w-4xl flex-col items-center justify-center gap-8 md:flex-row md:items-stretch"
      >
        <div class="flex w-full max-w-md flex-1 justify-center md:max-w-none">
          <Card
            class="!max-w-none w-full"
            :icon="'BookOpen'"
            :title="t('home.learnKanaTitle')"
            :description="t('home.learnKanaDesc')"
            :button-text="{ to: '/learn', text: t('home.learnKanaCta') }"
            :button-color="{ color: 'bg-indigo-600', hover: 'hover:bg-indigo-700' }"
          />
        </div>
        <div class="flex w-full max-w-md flex-1 justify-center md:max-w-none">
          <Card
            class="!max-w-none w-full"
            :icon="'Dumbbell'"
            :title="t('home.kanaDrillTitle')"
            :description="t('home.kanaDrillDesc')"
            :button-text="{ to: '/practice/kana', text: t('home.kanaDrillCta') }"
            :button-color="{ color: 'bg-emerald-600', hover: 'hover:bg-emerald-700' }"
          />
        </div>
      </div>

      <div class="mb-6 text-center">
        <span class="text-xs font-bold uppercase tracking-widest text-indigo-700 dark:text-indigo-400">
          {{ t('home.sectionVocab') }}
        </span>
      </div>
      <div class="mx-auto mb-12 grid max-w-5xl gap-8 md:grid-cols-3">
        <Card
          :icon="'Library'"
          :title="t('home.browseWordsTitle')"
          :description="t('home.browseWordsDesc')"
          :button-text="{ to: '/words/browse', text: t('home.browseWordsCta') }"
          :button-color="{ color: 'bg-violet-600', hover: 'hover:bg-violet-700' }"
        />
        <Card
          :icon="'NotebookPen'"
          :title="t('home.myWordsTitle')"
          :description="t('home.myWordsDesc')"
          :button-text="{ to: '/dictionary', text: t('home.myWordsCta') }"
          :button-color="{ color: 'bg-purple-600', hover: 'hover:bg-purple-700' }"
        />
        <Card
          :icon="'Keyboard'"
          :title="t('home.typingTitle')"
          :description="t('home.typingDesc')"
          :button-text="{ to: '/practice/vocabulary', text: t('home.typingCta') }"
          :button-color="{ color: 'bg-sky-600', hover: 'hover:bg-sky-700' }"
        />
      </div>

      <div class="mx-auto mb-16 flex max-w-2xl flex-wrap justify-center gap-4">
        <router-link
          to="/practice"
          class="inline-flex rounded-xl border border-slate-200 bg-white px-5 py-3 text-sm font-semibold text-slate-800 shadow-sm hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-100 dark:hover:bg-slate-700"
        >
          {{ t('home.practiceHubLink') }}
        </router-link>
      </div>
    </div>
  </div>
</template>
