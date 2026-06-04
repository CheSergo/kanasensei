<template>
  <div class="mx-auto w-full max-w-7xl rounded-lg p-2 dark:text-slate-100">
    <p class="mb-1 text-base font-medium text-gray-700 dark:text-slate-200 md:text-lg">{{ t('result.yourErrors') }}</p>
    <p class="mb-3 text-sm font-medium text-gray-700 dark:text-slate-400 md:text-base">
      {{ t('result.countLabel', { n: errorsLen }) }}
    </p>

    <div class="flex flex-wrap gap-6">
      <div v-for="(h, k) in hiraganaToRepeat" :key="String(k)" class="flex flex-col gap-2">
        <div class="flex flex-wrap items-center justify-start gap-2">
          <div class="rounded-lg bg-slate-100 px-2 py-1 text-lg font-bold text-slate-800 dark:bg-slate-800 dark:text-slate-100">
            {{ familyNames[k] ?? k }}
          </div>
          <button
            type="button"
            class="rounded-lg px-3 py-1 text-white transition-colors"
            :class="cardBgClass(k)"
            @click="add(h, k)"
          >
            {{ t('result.add') }}
          </button>
        </div>
        <div class="flex flex-wrap gap-2">
          <div
            v-for="item in h"
            :key="item.order_num"
            class="rounded-xl border border-slate-200 bg-white p-4 shadow-sm ring-1 ring-black/5 dark:border-slate-600 dark:bg-slate-800/90 dark:ring-white/5"
          >
            <div
              class="flex flex-row flex-nowrap items-end justify-center gap-0.5 text-2xl font-semibold text-slate-900 dark:text-white"
            >
              <span
                v-for="(ch, i) in kanaSymbolDisplayParts(item.symbol)"
                :key="`${item.order_num}-${i}`"
                class="inline-block shrink-0 leading-none"
              >
                {{ ch }}
              </span>
            </div>
            <div class="text-sm text-slate-600 dark:text-slate-400">{{ item.romaji }}</div>
          </div>
        </div>
      </div>
    </div>
    <div class="mt-4 flex flex-wrap gap-3">
      <button
        type="button"
        class="min-w-[240px] rounded-lg bg-blue-600 px-4 py-2.5 text-white transition-colors hover:bg-blue-700 dark:bg-blue-600 dark:hover:bg-blue-500"
        @click="$emit('goToList')"
      >
        {{ t('result.menu') }}
      </button>
      <p v-if="!canRepeat" class="w-full text-sm text-amber-700 dark:text-amber-300">
        {{ t('result.repeatHint') }}
      </p>
      <button
        type="button"
        class="min-w-[240px] rounded-lg bg-blue-600 px-4 py-2.5 text-white transition-colors hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-50 dark:bg-blue-600 dark:hover:bg-blue-500"
        :disabled="!canRepeat"
        @click="onRepeat"
      >
        {{ t('result.repeat') }}
      </button>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { kanaSymbolDisplayParts } from '@/utils/kanaPracticeHelpers'

defineOptions({
  name: 'AppResult'
})

const { t } = useI18n()

const props = defineProps(['errorsAnswers', 'hiraganaList', 'list'])
const emit = defineEmits(['goToList', 'trainAgain'])

const familyNames = {
  a: 'あ / a',
  ka: 'か / ka',
  sa: 'さ / sa',
  ta: 'た / ta',
  na: 'な / na',
  ha: 'は / ha',
  ma: 'ま / ma',
  ya: 'や / ya',
  ra: 'ら / ra',
  wa: 'わ / wa',
  ga: 'が / ga',
  za: 'ざ / za',
  da: 'だ / da',
  ba: 'ば / ba',
  pa: 'ぱ / pa',
}

const errorsLen = computed(() =>
  Array.isArray(props.errorsAnswers) ? props.errorsAnswers.length : Object.keys(props.errorsAnswers || {}).length
)

const hiraganaToRepeat = computed(() => {
  const map = {}
  const errors = Array.isArray(props.errorsAnswers) ? props.errorsAnswers : []
  errors.forEach((i) => {
    if (props.list[i]) {
      const item = props.list[i]
      if (!map[item.family]) {
        map[item.family] = {}
      }
      map[item.family][i] = Object.assign({ order_num: i }, item)
    }
  })
  return map
})

const reSelectedMap = ref({})

const canRepeat = computed(() => Object.values(reSelectedMap.value).some(Boolean))

function selectAllErrorFamilies() {
  reSelectedMap.value = Object.fromEntries(
    Object.keys(hiraganaToRepeat.value).map((k) => [k, true])
  )
}

onMounted(() => {
  selectAllErrorFamilies()
})

function onRepeat() {
  if (!canRepeat.value) return
  emit('trainAgain', { ...reSelectedMap.value })
}

const add = (h, k) => {
  if (reSelectedMap.value[k]) {
    delete reSelectedMap.value[k]
  } else {
    reSelectedMap.value[k] = true
  }
}

const cardBgClass = (k) => {
  if (reSelectedMap.value[k]) {
    return 'bg-emerald-600 hover:bg-emerald-500 dark:bg-emerald-500 dark:hover:bg-emerald-400'
  }
  return 'bg-blue-600 hover:bg-blue-500 dark:bg-blue-500 dark:hover:bg-blue-400'
}
</script>
