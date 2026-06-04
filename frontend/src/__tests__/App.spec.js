import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import App from '../App.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  fallbackLocale: 'en',
  messages: { en: { app: { documentTitle: 'Test' }, nav: { brand: 'Kana Sensei' } } },
})

describe('App', () => {
  it('mounts', () => {
    const wrapper = mount(App, {
      global: {
        plugins: [createPinia(), i18n],
        stubs: {
          AppNav: true,
          RouterView: true,
        },
      },
    })
    expect(wrapper.exists()).toBe(true)
  })
})
