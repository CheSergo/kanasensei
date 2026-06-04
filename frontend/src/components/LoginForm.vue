<template>
  <!-- Login form -->
  <div
    class="text-white text-center max-w-sm mx-auto font-medium p-4 rounded mb-4"
    v-if="login_show_alert"
    :class="login_alert_variant"
  >
    {{ login_alert_msg }}
  </div>
  <vee-form
    @submit="handleSubmit"
    class="modal-content max-w-sm mx-auto"
    :validation-schema="schema"
  >
    <div class="form-group mb-5">
      <label
        for="email"
        class="form-label mb-2 block text-sm font-medium text-gray-900 dark:text-white"
        >{{ $t('auth.email') }}</label
      >
      <vee-field
        type="email"
        id="email"
        name="email"
        v-model="formData.email"
        class="form-input block w-full rounded-lg border border-gray-300 bg-gray-50 p-2.5 text-sm text-gray-900 focus:border-blue-500 focus:ring-blue-500 dark:border-gray-600 dark:bg-gray-700 dark:text-white dark:placeholder-gray-400 dark:focus:border-blue-500 dark:focus:ring-blue-500"
        :placeholder="$t('auth.placeholderEmail')"
        :rules="'required'"
      />
      <ErrorMessage class="text-red-600" name="email" />
    </div>

    <div class="form-group mb-5">
      <label
        for="password"
        class="form-label mb-2 block text-sm font-medium text-gray-900 dark:text-white"
        >{{ $t('auth.password') }}</label
      >
      <vee-field
        type="password"
        id="password"
        name="password"
        v-model="formData.password"
        class="form-input bg-gray-50 border border-gray-300 text-gray-900 text-sm rounded-lg focus:ring-blue-500 focus:border-blue-500 block w-full p-2.5 dark:bg-gray-700 dark:border-gray-600 dark:placeholder-gray-400 dark:text-white dark:focus:ring-blue-500 dark:focus:border-blue-500"
        required
        min="8"
      />
      <ErrorMessage class="text-red-600" name="password" />
    </div>
    <div class="flex items-start mb-5">
      <div class="flex items-center h-5">
        <input
          id="remember"
          type="checkbox"
          value=""
          class="w-4 h-4 border border-gray-300 rounded-sm bg-gray-50 focus:ring-3 focus:ring-blue-300 dark:bg-gray-700 dark:border-gray-600 dark:focus:ring-blue-600 dark:ring-offset-gray-800 dark:focus:ring-offset-gray-800"
          required
        />
      </div>
      <label for="remember" class="ms-2 text-sm font-medium text-gray-900 dark:text-gray-300">{{
        $t('auth.rememberMe')
      }}</label>
    </div>
    <button
      type="submit"
      class="min-w-[40%] text-white bg-blue-700 hover:bg-blue-800 focus:ring-4 focus:outline-none focus:ring-blue-300 font-medium rounded-lg text-sm w-full sm:w-auto px-5 py-2.5 text-center dark:bg-blue-600 dark:hover:bg-blue-700 dark:focus:ring-blue-800"
      :disabled="login_in_submission"
    >
      {{ login_in_submission ? $t('auth.loginSubmitting') : $t('auth.login') }}
    </button>
  </vee-form>
</template>

<script>
import { useAuthStore } from '@/stores/auth'

export default {
  name: 'LoginForm',
  emits: ['toggle-modal'],
  methods: {
    async handleSubmit(values) {
      try {
        this.login_show_alert = true
        this.login_in_submission = true
        this.login_alert_variant = 'bg-blue-500'
        this.login_alert_msg = this.$t('auth.loginWaiting')

        const user = await this.auth.login(values.email, values.password);
        this.user = user
  
        // loginPost(this.formData.email, this.formData.password)
        this.login_alert_variant = 'bg-green-500'
        this.login_alert_msg = this.$t('auth.loginSuccess')
        this.login_in_submission = false
        this.$emit('toggle-modal')
      } catch (err) {
        this.formData.password = ""
        this.login_alert_variant = 'bg-red-500';
        let errorText = err?.message || String(err)
        this.login_alert_msg = errorText;
        this.login_in_submission = false
      }
    },
  },
  data() {
    return {
      hashed: null,
      formData: {
        email: '',
        password: '',
      },
      schema: {
        email: 'required|min:3|max:100|email',
        password: 'required|min:3|max:30',
      },
      login_in_submission: false,
      login_show_alert: false,
      login_alert_variant: 'bg-blue-500',
      login_alert_msg: '',

      auth: useAuthStore(),
    }
  },
}
</script>
