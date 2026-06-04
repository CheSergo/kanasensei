<script setup>
import { useI18n } from 'vue-i18n'
import PracticeKanaTab from '@/components/practice/PracticeKanaTab.vue'

defineOptions({
  name: 'AppTrainingHiragana',
})

const { t } = useI18n()
</script>

<template>
  <div class="relative min-h-[calc(100vh-4rem)]">
    <div class="mx-auto max-w-6xl px-4 py-8 md:py-10">
      <p class="text-center text-sm text-slate-600 dark:text-slate-400">
        <router-link class="font-semibold text-slate-900 underline hover:no-underline dark:text-slate-100" to="/practice/kana">
          {{ t('practiceKana.menuLink') }}
        </router-link>
      </p>
      <PracticeKanaTab script="hiragana" class="mt-8" />
    </div>
  </div>
</template>
