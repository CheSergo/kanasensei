<template>
  <div class="fixed inset-0 -z-10">
    <div class="absolute inset-0" :class="APP_SURFACE_CLASS" />
    <div
      class="pointer-events-none absolute inset-0 opacity-30 dark:opacity-[0.12]"
      aria-hidden="true"
      :style="appBackdropPatternStyle"
    />
  </div>

  <div class="relative min-h-screen text-slate-900 dark:text-slate-100">
    <AppNav />
    <main class="relative z-10">
      <router-view />
    </main>
  </div>
</template>

<script setup>
import { watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppNav from './components/AppNav.vue'
import { APP_SURFACE_CLASS, appBackdropPatternStyle } from '@/constants/appBackdrop'
import { useAuthStore } from './stores/auth'
import { storeToRefs } from 'pinia'
import { LOCALE_STORAGE_KEY } from '@/i18n'

const auth = useAuthStore()
const { token } = storeToRefs(auth)

const { locale, t } = useI18n()

watch(
  locale,
  () => {
    document.documentElement.lang = locale.value === 'ru' ? 'ru' : 'en'
    document.title = t('app.documentTitle')
    try {
      localStorage.setItem(LOCALE_STORAGE_KEY, locale.value)
    } catch {
      /* ignore */
    }
  },
  { immediate: true }
)

// Expired access tokens are refreshed in `stores/api.js` (POST /v1/tokens/refresh)
// before each `api.*` call and once on HTTP 401, then the request is retried.
watch(
  token,
  async () => {
    auth.fetchMe()
  },
  { immediate: true }
)
</script>
