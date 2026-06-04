<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppAuth from '@/components/Auth.vue'
import AppButton from '@/components/ui/AppButton.vue'
import { useAuthStore } from '@/stores/auth'
import { storeToRefs } from 'pinia'

defineOptions({
  name: 'AppNav',
})

const { t } = useI18n()

const isOpen = ref(false)
const isMenuOpen = ref(false)
const userMenuRef = ref(null)

const auth = useAuthStore()
const { token, user } = storeToRefs(auth)

const isLoggedIn = computed(() => Boolean(token.value))
const displayName = computed(() => {
  if (!user.value) return t('nav.loading')
  return user.value.username || user.value.email || ''
})

const toggleIsOpen = () => {
  isOpen.value = !isOpen.value
}

const navItems = computed(() => [
  { label: t('nav.home'), to: '/', icon: 'home', variant: 'ghost' },
  { label: t('nav.learn'), to: '/learn', icon: 'book', variant: 'ghost' },
  { label: t('nav.practice'), to: '/practice', icon: 'dumbbel', variant: 'ghost' },
  { label: t('nav.browse'), to: '/words/browse', icon: 'library', variant: 'ghost' },
  { label: t('nav.myWords'), to: '/dictionary', icon: 'notebook', variant: 'ghost' },
  { label: t('nav.typing'), to: '/practice/vocabulary', icon: 'keyboard', variant: 'ghost' },
])

const onAuthButtonClick = () => {
  if (!isLoggedIn.value) {
    isOpen.value = true
    return
  }
  isMenuOpen.value = !isMenuOpen.value
}

const logout = () => {
  auth.logout()
  isMenuOpen.value = false
}

const onDocumentClick = (e) => {
  if (!isMenuOpen.value) return
  const el = userMenuRef.value
  if (!el) return
  if (el.contains(e.target)) return
  isMenuOpen.value = false
}

onMounted(() => {
  document.addEventListener('click', onDocumentClick)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', onDocumentClick)
})
</script>

<template>
  <nav class="relative z-50 bg-white shadow-sm dark:bg-gray-900">
    <div class="mx-auto max-w-screen-2xl px-4 py-4 sm:px-6 lg:px-10 xl:px-12">
      <div class="flex items-center justify-between">
        <div class="text-xl font-normal text-slate-900 dark:text-white dark:hover:text-amber-200">
          <router-link to="/" custom v-slot="{ navigate }">
            <button @click="navigate" class="cursor-pointer dark:text-inherit" type="button">
              {{ t('nav.brand') }}
            </button>
          </router-link>
        </div>

        <div ref="userMenuRef" class="flex flex-wrap items-end justify-end gap-x-0 gap-y-2">
          <AppButton
            v-for="item in navItems"
            :key="`${item.label}-${item.to}`"
            :label="item.label"
            :to="item.to"
            :icon="item.icon"
            :active-class="'nav-active'"
            :variant="item.variant"
          />

          <button
            v-if="!isLoggedIn"
            class="cursor-pointer rounded-md bg-gradient-to-r bg-zinc-700 px-4 py-2 font-semibold text-white transition-all duration-200 hover:bg-zinc-900 focus:ring-4 focus:ring-blue-300/50 dark:from-blue-600 dark:to-blue-700 dark:hover:from-blue-700 dark:hover:to-blue-800 dark:focus:ring-blue-800/50"
            type="button"
            @click="onAuthButtonClick"
          >
            {{ t('nav.signIn') }}
          </button>

          <div v-else class="flex items-center gap-3">
            <button
              class="cursor-pointer rounded-2xl bg-gradient-to-r from-slate-700 to-slate-800 px-4 py-2 font-semibold text-white transition-all duration-200 hover:from-slate-800 hover:to-slate-900 focus:ring-4 focus:ring-slate-300/30 dark:focus:ring-slate-800/50"
              type="button"
              @click="onAuthButtonClick"
            >
              {{ user ? displayName : t('nav.loading') }}
            </button>

            <button
              class="cursor-pointer rounded-2xl bg-gradient-to-r from-rose-600 to-rose-700 px-4 py-2 font-semibold text-white transition-all duration-200 hover:from-rose-700 hover:to-rose-800 focus:ring-4 focus:ring-rose-300/40 dark:focus:ring-rose-800/50"
              type="button"
              @click="logout"
            >
              {{ t('nav.signOut') }}
            </button>

            <div
              v-if="isMenuOpen"
              class="absolute right-0 top-14 w-56 rounded-2xl border border-slate-200/50 bg-white/90 p-2 shadow-xl backdrop-blur-sm dark:border-slate-700/50 dark:bg-slate-800/90"
            >
              <router-link
                to="/profile"
                class="block rounded-xl px-4 py-2 text-slate-700 hover:bg-slate-100 dark:text-slate-200 dark:hover:bg-slate-700"
                @click="isMenuOpen = false"
              >
                {{ t('nav.profile') }}
              </router-link>
              <button
                class="w-full rounded-xl px-4 py-2 text-left text-rose-700 hover:bg-slate-100 dark:text-rose-300 dark:hover:bg-slate-700"
                type="button"
                @click="logout"
              >
                {{ t('nav.signOut') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </nav>

  <app-auth :isOpen="isOpen" @is-open-change="toggleIsOpen" />
</template>
