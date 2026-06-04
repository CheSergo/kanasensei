import { defineStore } from 'pinia'
import { ref } from 'vue'

const STORAGE_KEY = 'hiragana-theme-preference'

/** @returns {'system' | 'light' | 'dark'} */
function readStored() {
  try {
    const v = localStorage.getItem(STORAGE_KEY)
    if (v === 'light' || v === 'dark' || v === 'system') return v
  } catch {
    /* ignore */
  }
  return 'system'
}

function computeDark(pref) {
  if (pref === 'dark') return true
  if (pref === 'light') return false
  return window.matchMedia('(prefers-color-scheme: dark)').matches
}

export const useThemeStore = defineStore('theme', () => {
  const preference = ref(readStored())

  let mediaQuery
  /** @type {((e: MediaQueryListEvent) => void) | null} */
  let onSystemThemeChange

  function syncDocument() {
    const root = document.documentElement
    const dark = computeDark(preference.value)
    root.classList.toggle('dark', dark)
    root.style.colorScheme = dark ? 'dark' : 'light'
  }

  function setPreference(/** @type {'system' | 'light' | 'dark'} */ p) {
    if (p !== 'light' && p !== 'dark' && p !== 'system') return
    preference.value = p
    try {
      localStorage.setItem(STORAGE_KEY, p)
    } catch {
      /* ignore */
    }
    syncDocument()
  }

  function init() {
    preference.value = readStored()
    syncDocument()

    if (!mediaQuery) {
      mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
      onSystemThemeChange = () => {
        if (preference.value === 'system') syncDocument()
      }
      mediaQuery.addEventListener('change', onSystemThemeChange)
    }
  }

  return {
    preference,
    setPreference,
    init,
  }
})
