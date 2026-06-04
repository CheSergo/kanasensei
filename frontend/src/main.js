import { createApp } from 'vue'
import { createPinia } from 'pinia'

import App from './App.vue'
import router from './router'
import VeeValidatePlugin from './includes/validation'

import { createAppI18n } from '@/i18n'

import './assets/css/base.css'

import { useThemeStore } from '@/stores/theme'

const app = createApp(App)
const pinia = createPinia()
const i18n = createAppI18n()

app.use(pinia)
app.use(i18n)
app.use(router)
app.use(VeeValidatePlugin)

useThemeStore().init()
app.mount('#app')
