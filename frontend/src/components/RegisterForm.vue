<template>
  <!-- Registration form -->
  <div
    class="text-white text-center max-w-sm mx-auto font-medium p-4 rounded mb-4"
    v-if="reg_show_alert"
    :class="reg_alert_variant"
  >
    {{ reg_alert_msg }}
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
        v-model.trim="formData.email"
        class="form-input block w-full rounded-lg border border-gray-300 bg-gray-50 p-2.5 text-sm text-gray-900 focus:border-blue-500 focus:ring-blue-500 dark:border-gray-600 dark:bg-gray-700 dark:text-white dark:placeholder-gray-400 dark:focus:border-blue-500 dark:focus:ring-blue-500"
        :placeholder="$t('auth.placeholderEmail')"
        :rules="'required'"
      />
      <ErrorMessage class="text-red-600" name="email" />
    </div>

    <div class="form-group mb-5">
      <label
        for="username"
        class="form-label mb-2 block text-sm font-medium text-gray-900 dark:text-white"
        >{{ $t('auth.username') }}</label
      >
      <vee-field
        type="text"
        id="username"
        name="username"
        v-model.trim="formData.username"
        class="form-input bg-gray-50 border border-gray-300 text-gray-900 text-sm rounded-lg focus:ring-blue-500 focus:border-blue-500 block w-full p-2.5 dark:bg-gray-700 dark:border-gray-600 dark:placeholder-gray-400 dark:text-white dark:focus:ring-blue-500 dark:focus:border-blue-500"
        required
        minlength="3"
      />
      <ErrorMessage class="text-red-600" name="username" />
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
        v-model.trim="formData.password"
        class="form-input bg-gray-50 border border-gray-300 text-gray-900 text-sm rounded-lg focus:ring-blue-500 focus:border-blue-500 block w-full p-2.5 dark:bg-gray-700 dark:border-gray-600 dark:placeholder-gray-400 dark:text-white dark:focus:ring-blue-500 dark:focus:border-blue-500"
        required
        minlength="8"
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
      :disabled="reg_in_submission"
    >
      {{ reg_in_submission ? $t('auth.registerSubmitting') : $t('auth.register') }}
    </button>
  </vee-form>
</template>

<script>
// import { registerPost } from '@/services/authService'
import { useAuthStore } from '@/stores/auth';

export default {
  name: 'RegisterForm',
  emits: ['toggle-modal'],
  methods: {
    async handleSubmit(values) {
      try {
        this.reg_show_alert = true
        this.reg_in_submission = true
        this.reg_alert_variant = 'bg-blue-500'
        this.reg_alert_msg = this.$t('auth.registerWaiting')

        // registerPost(values)
        const user = await this.auth.register(values.username, values.email, values.password);
        this.user = user;

        this.reg_alert_variant = 'bg-green-500'
        this.reg_alert_msg = this.$t('auth.registerSuccess')
        this.reg_in_submission = false
        this.$emit('toggle-modal')
      } catch (err) {
        this.reg_in_submission = false
        this.reg_alert_variant = 'bg-red-500'
        const errorText = err?.message || String(err)
        this.reg_alert_msg = this.$t('auth.registerError', { msg: errorText })
      }
    },
  },
  data() {
    return {
      formData: {
        email: '',
        username: '',
        password: '',
      },
      schema: {
        email: 'required|min:3|max:100|email',
        username: 'required|min:3|max:30',
        password: 'required|min:3|max:30',
      },
      reg_in_submission: false,
      reg_show_alert: false,
      reg_alert_variant: 'bg-blue-500',
      reg_alert_msg: '',

      user: null,

      errRegister: false,
      errRegisterText: "",

      auth: useAuthStore(),
      api: useAuthStore(),
    }
  },
}
</script>
