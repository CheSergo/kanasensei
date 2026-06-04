<template>
  <Teleport to="body">
    <div
      v-if="isOpen"
      class="fixed inset-0 z-[100] flex items-center justify-center bg-black/45 p-4 backdrop-blur-[2px]"
      @click.self="onClickIsOpen"
    >
      <div
        role="dialog"
        aria-modal="true"
        class="relative w-full max-w-md rounded-2xl bg-white p-6 shadow-2xl ring-1 ring-black/5 dark:bg-slate-900 dark:ring-white/10"
      >
        <button
          type="button"
          class="absolute right-4 top-4 flex h-9 w-9 items-center justify-center rounded-lg text-slate-500 transition hover:bg-slate-100 hover:text-slate-800 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100"
          :aria-label="$t('auth.close')"
          @click="onClickIsOpen"
        >
          <span class="text-2xl leading-none">×</span>
        </button>

        <div class="mt-2 flex rounded-full bg-[#f4f5f7] p-1 ring-1 ring-slate-200/80 dark:bg-slate-800 dark:ring-slate-600/80">
          <button
            type="button"
            class="flex-1 rounded-full py-2.5 text-sm font-semibold transition-colors"
            :class="
              tab === 'login'
                ? 'bg-slate-900 text-white shadow-sm dark:bg-indigo-600'
                : 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100'
            "
            @click="tab = 'login'"
          >
            {{ $t('auth.signInTab') }}
          </button>
          <button
            type="button"
            class="flex-1 rounded-full py-2.5 text-sm font-semibold transition-colors"
            :class="
              tab === 'register'
                ? 'bg-slate-900 text-white shadow-sm dark:bg-indigo-600'
                : 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100'
            "
            @click="tab = 'register'"
          >
            {{ $t('auth.registerTab') }}
          </button>
        </div>

        <div class="mt-6 space-y-1">
          <register-form v-if="tab === 'register'" @toggle-modal="onClickIsOpen" />
          <login-form v-else @toggle-modal="onClickIsOpen" />
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script>
import LoginForm from './LoginForm.vue'
import RegisterForm from './RegisterForm.vue'

export default {
  name: 'AppAuth',
  components: {
    RegisterForm,
    LoginForm
  },
  props: {
    isOpen: {
      type: Boolean,
      required: true
    }
  },
  emits: ['is-open-change'],
  data() {
    return {
      tab: 'login'
    }
  },
  methods: {
    onClickIsOpen() {
      this.$emit('is-open-change')
    }
  }
}
</script>
