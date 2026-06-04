<script setup>
import LearnKanaGrid from '@/components/learn/LearnKanaGrid.vue'
import { useI18n } from 'vue-i18n'

defineOptions({
  name: 'LearnKanaSections'
})

const { t } = useI18n()

defineProps({
  scriptLabel: {
    type: String,
    required: true
  },
  basic: {
    type: Array,
    default: () => []
  },
  dakuten: {
    type: Array,
    default: () => []
  },
  combination: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['pick'])
</script>

<template>
  <div class="space-y-14">
    <section
      v-if="basic.length"
      class="rounded-2xl border border-slate-200/80 bg-white/50 p-6 shadow-sm md:p-8 dark:border-slate-700/80 dark:bg-slate-900/40"
    >
      <div class="mb-6 border-b border-slate-100 pb-4 dark:border-slate-700/80">
        <h2 class="text-xl font-bold text-slate-900 md:text-2xl dark:text-white">{{ t('learn.sectionBasicTitle') }}</h2>
        <p class="mt-1 text-sm text-slate-600 dark:text-slate-400">
          {{ t('learn.sectionBasicDesc', { script: scriptLabel === 'hiragana' ? 'ひらがな' : 'カタカナ' }) }}
        </p>
      </div>
      <LearnKanaGrid layout="basic-chart" :script-label="scriptLabel" :items="basic" @pick="emit('pick', $event)" />
    </section>

    <section
      v-if="dakuten.length"
      class="rounded-2xl border border-amber-200/60 bg-amber-50/30 p-6 shadow-sm md:p-8 dark:border-amber-900/40 dark:bg-amber-950/25"
    >
      <div class="mb-6 border-b border-amber-200/50 pb-4 dark:border-amber-900/35">
        <h2 class="text-xl font-bold text-slate-900 md:text-2xl dark:text-white">{{ t('learn.sectionDakutenTitle') }}</h2>
        <p class="mt-1 text-sm text-slate-600 dark:text-slate-400">
          {{ t('learn.sectionDakutenDesc') }}
        </p>
      </div>
      <LearnKanaGrid layout="five" :script-label="scriptLabel" :items="dakuten" @pick="emit('pick', $event)" />
    </section>

    <section
      v-if="combination.length"
      class="rounded-2xl border border-indigo-200/60 bg-indigo-50/25 p-6 shadow-sm md:p-8 dark:border-indigo-900/45 dark:bg-indigo-950/30"
    >
      <div class="mb-6 border-b border-indigo-100 pb-4 dark:border-indigo-900/40">
        <h2 class="text-xl font-bold text-slate-900 md:text-2xl dark:text-white">{{ t('learn.sectionComboTitle') }}</h2>
        <p class="mt-1 text-sm text-slate-600 dark:text-slate-400">
          {{ t('learn.sectionComboDesc') }}
        </p>
      </div>
      <LearnKanaGrid layout="three" :script-label="scriptLabel" :items="combination" @pick="emit('pick', $event)" />
    </section>
  </div>
</template>
