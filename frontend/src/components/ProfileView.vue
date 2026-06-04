<template>
  <div class="mx-auto max-w-3xl px-4 py-10">
    <div
      class="rounded-2xl border border-slate-200/50 bg-white/70 p-6 shadow-xl backdrop-blur-sm dark:border-slate-700/50 dark:bg-slate-800/70"
    >
      <h1 class="text-2xl font-bold text-slate-900 dark:text-white">{{ t('profile.title') }}</h1>

      <section
        class="mt-8 rounded-xl border border-slate-200/60 bg-white/50 p-4 dark:border-slate-600/50 dark:bg-slate-900/35"
        aria-labelledby="profile-theme-heading"
      >
        <h2 id="profile-theme-heading" class="text-xs font-bold uppercase tracking-widest text-slate-500 dark:text-slate-400">
          {{ t('profile.appearance') }}
        </h2>
        <p class="mt-1 text-sm text-slate-600 dark:text-slate-400">
          {{ t('profile.appearanceHint') }}
        </p>
        <div class="mt-4 flex flex-wrap gap-2" role="group" :aria-label="t('profile.themeChoiceAria')">
          <button
            v-for="opt in themeOptions"
            :key="opt.value"
            type="button"
            class="rounded-xl px-4 py-2 text-sm font-semibold transition focus:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 focus-visible:ring-offset-2 dark:focus-visible:ring-offset-slate-900"
            :class="
              theme.preference === opt.value
                ? 'bg-slate-900 text-white shadow-sm dark:bg-indigo-600 dark:text-white'
                : 'bg-white text-slate-700 ring-1 ring-slate-200 hover:bg-slate-50 dark:bg-slate-800 dark:text-slate-200 dark:ring-slate-600 dark:hover:bg-slate-700/80'
            "
            @click="theme.setPreference(opt.value)"
          >
            {{ opt.label }}
          </button>
        </div>
      </section>

      <section
        class="mt-6 rounded-xl border border-slate-200/60 bg-white/50 p-4 dark:border-slate-600/50 dark:bg-slate-900/35"
        aria-labelledby="profile-lang-heading"
      >
        <h2 id="profile-lang-heading" class="text-xs font-bold uppercase tracking-widest text-slate-500 dark:text-slate-400">
          {{ t('profile.language') }}
        </h2>
        <p class="mt-1 text-sm text-slate-600 dark:text-slate-400">
          {{ t('profile.languageHint') }}
        </p>
        <div class="mt-4 flex flex-wrap gap-2" role="group" :aria-label="t('profile.languageChoiceAria')">
          <button
            v-for="opt in languageOptions"
            :key="opt.value"
            type="button"
            class="rounded-xl px-4 py-2 text-sm font-semibold transition focus:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 focus-visible:ring-offset-2 dark:focus-visible:ring-offset-slate-900"
            :class="
              locale === opt.value
                ? 'bg-slate-900 text-white shadow-sm dark:bg-indigo-600 dark:text-white'
                : 'bg-white text-slate-700 ring-1 ring-slate-200 hover:bg-slate-50 dark:bg-slate-800 dark:text-slate-200 dark:ring-slate-600 dark:hover:bg-slate-700/80'
            "
            @click="locale = opt.value"
          >
            {{ opt.label }}
          </button>
        </div>
      </section>

      <div
        v-if="!token"
        class="mt-6 rounded-xl border border-amber-200/60 bg-amber-50/70 p-4 dark:border-amber-900/50 dark:bg-amber-950/20"
      >
        <p class="font-medium text-amber-900 dark:text-amber-200">{{ t('profile.notSignedIn') }}</p>
        <p class="mt-1 text-sm text-slate-600 dark:text-slate-300">{{ t('profile.signInHint') }}</p>
      </div>

      <div v-else-if="loading" class="mt-6 text-slate-600 dark:text-slate-300">
        {{ t('profile.loadingProfile') }}
      </div>

      <div
        v-else-if="errorText"
        class="mt-6 rounded-xl border border-rose-200/60 bg-rose-50/70 p-4 dark:border-rose-900/50 dark:bg-rose-950/20"
      >
        <p class="font-semibold text-rose-800 dark:text-rose-200">{{ t('profile.error') }}</p>
        <p class="mt-1 text-sm text-rose-700 dark:text-rose-200">{{ errorText }}</p>
      </div>

      <div v-else-if="user" class="mt-6 grid grid-cols-1 gap-4 text-sm md:grid-cols-2">
        <div class="rounded-xl border border-slate-200/40 bg-white/50 p-4 dark:border-slate-700/40 dark:bg-slate-900/30">
          <div class="text-slate-500 dark:text-slate-400">{{ t('profile.fieldId') }}</div>
          <div class="mt-1 font-semibold text-slate-900 dark:text-white">{{ user.id }}</div>
        </div>

        <div class="rounded-xl border border-slate-200/40 bg-white/50 p-4 dark:border-slate-700/40 dark:bg-slate-900/30">
          <div class="text-slate-500 dark:text-slate-400">{{ t('profile.fieldUsername') }}</div>
          <div class="mt-1 font-semibold text-slate-900 dark:text-white">{{ user.username }}</div>
        </div>

        <div class="rounded-xl border border-slate-200/40 bg-white/50 p-4 dark:border-slate-700/40 dark:bg-slate-900/30">
          <div class="text-slate-500 dark:text-slate-400">{{ t('profile.fieldEmail') }}</div>
          <div class="mt-1 font-semibold text-slate-900 dark:text-white">{{ user.email }}</div>
        </div>

        <div class="rounded-xl border border-slate-200/40 bg-white/50 p-4 dark:border-slate-700/40 dark:bg-slate-900/30">
          <div class="text-slate-500 dark:text-slate-400">{{ t('profile.fieldActivated') }}</div>
          <div
            class="mt-1 font-semibold"
            :class="user.activated ? 'text-emerald-700 dark:text-emerald-300' : 'text-amber-700 dark:text-amber-300'"
          >
            {{ user.activated ? t('profile.yes') : t('profile.no') }}
          </div>
        </div>

        <div class="rounded-xl border border-slate-200/40 bg-white/50 p-4 md:col-span-2 dark:border-slate-700/40 dark:bg-slate-900/30">
          <div class="text-slate-500 dark:text-slate-400">{{ t('profile.fieldCreated') }}</div>
          <div class="mt-1 font-semibold text-slate-900 dark:text-white">{{ user.created_at }}</div>
        </div>

        <div
          v-if="!user.activated"
          class="rounded-xl border border-amber-200/60 bg-amber-50/70 p-4 md:col-span-2 dark:border-amber-900/45 dark:bg-amber-950/20"
        >
          <p class="font-semibold text-amber-950 dark:text-amber-100">
            {{ t('profile.activationPendingTitle') }}
          </p>
          <p class="mt-1 text-sm text-amber-900/90 dark:text-amber-200/90">
            {{ t('profile.activationPendingBody') }}
          </p>
          <p
            v-if="resendSuccess"
            class="mt-3 text-sm font-medium text-emerald-800 dark:text-emerald-300"
          >
            {{ t('profile.activationResent') }}
          </p>
          <p
            v-else-if="resendError"
            class="mt-3 text-sm text-rose-800 dark:text-rose-300"
          >
            {{ resendError }}
          </p>
          <button
            type="button"
            class="mt-4 rounded-lg bg-slate-900 px-4 py-2 text-sm font-semibold text-white hover:bg-slate-800 disabled:cursor-not-allowed disabled:opacity-60 dark:bg-indigo-600 dark:hover:bg-indigo-500"
            :disabled="resendLoading"
            @click="resendActivation"
          >
            {{ resendLoading ? t('profile.activationResending') : t('profile.activationResend') }}
          </button>
        </div>
      </div>

      <div v-else class="mt-6 text-slate-600 dark:text-slate-300">
        {{ t('profile.notFound') }}
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useThemeStore } from '@/stores/theme'

defineOptions({ name: 'AppProfileView' })

const { locale, t } = useI18n()

const themeOptions = computed(() => [
  { value: 'system', label: t('profile.themeSystem') },
  { value: 'light', label: t('profile.themeLight') },
  { value: 'dark', label: t('profile.themeDark') },
])

const languageOptions = computed(() => [
  { value: 'en', label: t('profile.langEn') },
  { value: 'ru', label: t('profile.langRu') },
])

const theme = useThemeStore()
const auth = useAuthStore()
const { token, user } = storeToRefs(auth)

const loading = ref(false)
const errorText = ref('')
const resendLoading = ref(false)
const resendSuccess = ref(false)
const resendError = ref('')

async function resendActivation() {
  const email = user.value?.email
  if (!email || resendLoading.value) return

  resendLoading.value = true
  resendSuccess.value = false
  resendError.value = ''
  try {
    await auth.resendActivationEmail(email)
    resendSuccess.value = true
  } catch (e) {
    resendError.value = e?.message || String(e)
  } finally {
    resendLoading.value = false
  }
}

async function loadMe() {
  if (!token.value) return
  if (user.value) return

  loading.value = true
  errorText.value = ''
  try {
    await auth.fetchMe()
  } catch (e) {
    errorText.value = e?.message || String(e)
  } finally {
    loading.value = false
  }
}

watch(token, () => loadMe(), { immediate: true })
</script>
