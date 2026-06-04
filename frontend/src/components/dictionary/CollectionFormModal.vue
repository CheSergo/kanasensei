<script setup>
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

defineOptions({
  name: 'CollectionFormModal'
})

const { t } = useI18n()

const props = defineProps({
  open: { type: Boolean, default: false },
  mode: {
    type: String,
    default: 'create',
    validator: (v) => v === 'create' || v === 'edit'
  },
  initialName: { type: String, default: '' },
  initialDescription: { type: String, default: '' }
})

const emit = defineEmits(['close', 'submit'])

const name = ref('')
const description = ref('')
const submitting = ref(false)
const localError = ref('')

watch(
  () => [props.open, props.initialName, props.initialDescription],
  ([open]) => {
    if (open) {
      name.value = props.initialName || ''
      description.value = props.initialDescription || ''
      submitting.value = false
      localError.value = ''
    } else {
      name.value = ''
      description.value = ''
      submitting.value = false
      localError.value = ''
    }
  }
)

function close() {
  emit('close')
}

function submit() {
  localError.value = ''
  if (!name.value.trim()) {
    localError.value = t('collectionModal.nameRequired')
    return
  }
  submitting.value = true
  emit(
    'submit',
    { name: name.value.trim(), description: description.value.trim() },
    () => {
      submitting.value = false
    }
  )
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-[100] flex items-center justify-center bg-black/40 p-4 backdrop-blur-[2px] dark:bg-black/55"
      @click.self="close"
    >
      <div class="w-full max-w-lg rounded-2xl bg-white p-6 shadow-2xl ring-1 ring-black/5 dark:bg-slate-900 dark:ring-white/10">
        <div class="flex items-start justify-between gap-4">
          <div>
            <h2 class="text-xl font-bold text-slate-900 dark:text-white">
              {{ mode === 'edit' ? t('collectionModal.editTitle') : t('collectionModal.createTitle') }}
            </h2>
            <p class="mt-1 text-sm text-slate-600 dark:text-slate-400">
              {{ mode === 'edit' ? t('collectionModal.editSubtitle') : t('collectionModal.createSubtitle') }}
            </p>
          </div>
          <button
            type="button"
            class="rounded-lg p-1 text-slate-500 hover:bg-slate-100 hover:text-slate-800 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100"
            :aria-label="t('auth.close')"
            @click="close"
          >
            ×
          </button>
        </div>

        <form class="mt-4 space-y-4" @submit.prevent="submit">
          <label class="block">
            <div class="text-sm font-semibold text-slate-700 dark:text-slate-300">{{ t('collectionModal.name') }}</div>
            <input
              v-model="name"
              type="text"
              class="mt-1 w-full rounded-xl bg-slate-100 px-4 py-2.5 text-slate-900 ring-1 ring-slate-200 dark:bg-slate-800 dark:text-slate-100 dark:ring-slate-600"
              :placeholder="t('collectionModal.namePlaceholder')"
            />
          </label>

          <label class="block">
            <div class="text-sm font-semibold text-slate-700 dark:text-slate-300">{{ t('collectionModal.description') }}</div>
            <input
              v-model="description"
              type="text"
              class="mt-1 w-full rounded-xl bg-slate-100 px-4 py-2.5 text-slate-900 ring-1 ring-slate-200 dark:bg-slate-800 dark:text-slate-100 dark:ring-slate-600"
              :placeholder="t('collectionModal.descriptionPlaceholder')"
            />
          </label>

          <p v-if="localError" class="text-sm font-semibold text-rose-600 dark:text-rose-400">
            {{ localError }}
          </p>
        </form>

        <div class="mt-6 flex items-center justify-end gap-3">
          <button
            type="button"
            class="rounded-xl border border-slate-200 bg-white px-5 py-2.5 text-sm font-semibold text-slate-900 hover:bg-slate-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-100 dark:hover:bg-slate-700"
            @click="close"
          >
            {{ t('collectionModal.cancel') }}
          </button>
          <button
            type="button"
            class="rounded-xl bg-slate-900 px-6 py-2.5 text-sm font-semibold text-white shadow hover:bg-slate-800 disabled:opacity-60 dark:bg-indigo-600 dark:hover:bg-indigo-500"
            :disabled="submitting"
            @click="submit"
          >
            {{ mode === 'edit' ? t('collectionModal.save') : t('collectionModal.create') }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
