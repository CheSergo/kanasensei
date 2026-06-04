<template>
  <p class="mx-auto max-w-2xl px-4 py-10 text-slate-700 dark:text-slate-300">{{ t('about.body') }}</p>
</template>

<script setup>
import { useI18n } from 'vue-i18n'

defineOptions({
  name: 'AppAbout',
})

const { t } = useI18n()
</script>
