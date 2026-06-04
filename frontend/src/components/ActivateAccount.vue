<script setup>
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { storeToRefs } from 'pinia'
import { useAuthStore } from '@/stores/auth'

defineOptions({
  name: 'ActivateAccount'
})

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const { token } = storeToRefs(auth)

/** @type {import('vue').Ref<'loading' | 'success' | 'error' | 'missing'>} */
const status = ref('loading')
const errorText = ref('')

function activationTokenFromRoute() {
  const raw = route.query.token
  if (typeof raw === 'string') return raw.trim()
  if (Array.isArray(raw) && raw[0]) return String(raw[0]).trim()
  return ''
}

onMounted(async () => {
  const activationToken = activationTokenFromRoute()
  if (!activationToken) {
    status.value = 'missing'
    return
  }

  try {
    await auth.activateAccount(activationToken)
    status.value = 'success'
    await router.replace({ path: '/activate' })
  } catch (e) {
    status.value = 'error'
    errorText.value = e?.message || String(e)
  }
})
</script>

<template>
  <div class="mx-auto max-w-lg px-4 py-14 md:py-20">
    <div
      class="rounded-2xl border border-slate-200/60 bg-white/80 p-8 shadow-xl backdrop-blur-sm dark:border-slate-700/50 dark:bg-slate-900/70"
    >
      <p class="text-sm font-semibold uppercase tracking-wide text-indigo-600 dark:text-indigo-400">
        {{ t('activate.badge') }}
      </p>
      <h1 class="mt-2 text-2xl font-bold text-slate-900 dark:text-white">
        {{ t('activate.title') }}
      </h1>

      <div v-if="status === 'loading'" class="mt-6 text-sm text-slate-600 dark:text-slate-300">
        {{ t('activate.loading') }}
      </div>

      <div
        v-else-if="status === 'success'"
        class="mt-6 rounded-xl border border-emerald-200/70 bg-emerald-50/80 p-4 dark:border-emerald-900/45 dark:bg-emerald-950/25"
      >
        <p class="font-semibold text-emerald-900 dark:text-emerald-100">
          {{ t('activate.successTitle') }}
        </p>
        <p class="mt-2 text-sm text-emerald-800/90 dark:text-emerald-200/90">
          {{ t('activate.successBody') }}
        </p>
        <div class="mt-5 flex flex-wrap gap-3">
          <router-link
            to="/"
            class="inline-flex rounded-lg bg-slate-900 px-4 py-2 text-sm font-semibold text-white hover:bg-slate-800 dark:bg-indigo-600 dark:hover:bg-indigo-500"
          >
            {{ t('activate.goHome') }}
          </router-link>
          <router-link
            v-if="token"
            to="/profile"
            class="inline-flex rounded-lg border border-slate-200 bg-white px-4 py-2 text-sm font-semibold text-slate-800 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-100 dark:hover:bg-slate-700"
          >
            {{ t('activate.openProfile') }}
          </router-link>
        </div>
      </div>

      <div
        v-else-if="status === 'missing'"
        class="mt-6 rounded-xl border border-amber-200/70 bg-amber-50/80 p-4 dark:border-amber-900/45 dark:bg-amber-950/25"
      >
        <p class="font-semibold text-amber-950 dark:text-amber-100">
          {{ t('activate.missingTitle') }}
        </p>
        <p class="mt-2 text-sm text-amber-900/90 dark:text-amber-200/90">
          {{ t('activate.missingBody') }}
        </p>
        <router-link
          to="/"
          class="mt-4 inline-flex rounded-lg bg-slate-900 px-4 py-2 text-sm font-semibold text-white hover:bg-slate-800 dark:bg-indigo-600 dark:hover:bg-indigo-500"
        >
          {{ t('activate.goHome') }}
        </router-link>
      </div>

      <div
        v-else
        class="mt-6 rounded-xl border border-rose-200/70 bg-rose-50/80 p-4 dark:border-rose-900/45 dark:bg-rose-950/25"
      >
        <p class="font-semibold text-rose-900 dark:text-rose-100">
          {{ t('activate.errorTitle') }}
        </p>
        <p v-if="errorText" class="mt-2 text-sm text-rose-800/90 dark:text-rose-200/90">
          {{ errorText }}
        </p>
        <p class="mt-2 text-sm text-rose-800/90 dark:text-rose-200/90">
          {{ t('activate.errorHint') }}
        </p>
      </div>
    </div>
  </div>
</template>
