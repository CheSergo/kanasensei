<template>
  <div class="mx-auto w-full max-w-6xl rounded-lg p-2">
    <div class="flex flex-wrap justify-center gap-4">
      <div
        v-for="h in shuffled"
        :key="h"
        class="flex min-h-[9rem] min-w-[112px] flex-1 basis-[calc(50%-0.5rem)] flex-col items-center justify-center gap-3 rounded-xl border-2 p-4 shadow-sm ring-1 ring-black/5 transition-all hover:shadow-md sm:max-w-[150px] sm:basis-[140px] md:min-h-[10rem] md:p-5 dark:ring-white/10"
        :class="cardBgClass(h)"
        :style="`grid-area: a${h}`"
      >
        <div
          class="mb-1 flex w-full flex-row flex-nowrap items-end justify-center gap-0.5 text-center text-4xl font-bold text-slate-900 md:text-5xl lg:text-6xl dark:text-white"
        >
          <span
            v-for="(ch, i) in kanaSymbolDisplayParts(total[h].symbol)"
            :key="`${h}-${i}`"
            class="inline-block shrink-0 leading-none"
          >
            {{ ch }}
          </span>
        </div>
        <input
          v-model.lazy="userInputs[h]"
          type="text"
          autocomplete="off"
          class="max-w-28 min-w-24 rounded-lg border-2 border-slate-400 bg-white p-2 text-center text-sm font-medium text-slate-900 md:text-base dark:border-slate-500 dark:bg-slate-900 dark:text-slate-100 dark:placeholder:text-slate-500"
        />
      </div>
    </div>

    <div
      v-if="isComplete"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4 backdrop-blur-sm dark:bg-black/60"
      @click="closeModal"
    >
      <div
        class="relative mx-4 max-h-[90vh] w-full max-w-2xl overflow-y-auto rounded-xl bg-white p-6 shadow-2xl ring-1 ring-black/5 dark:bg-slate-900 dark:ring-white/10"
        @click.stop
      >
        <button
          type="button"
          class="absolute right-4 top-4 flex h-9 w-9 items-center justify-center rounded-full text-xl font-bold text-slate-500 transition-all hover:bg-slate-100 hover:text-slate-800 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100"
          :aria-label="t('auth.close')"
          @click="closeModal"
        >
          ×
        </button>
        <AppResult
          :errorsAnswers="errorsAnswers"
          :hiraganaList="props.selectedHiraganaMap"
          :list="total"
          @go-to-list="callGoToList"
          @train-again="trainAgain"
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import { shuffle } from '@/utils/arrays'
import { watch, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppResult from '@/components/Result.vue'
import { kanaSymbolDisplayParts } from '@/utils/kanaPracticeHelpers'

defineOptions({
  name: 'AppExercise2',
})

const { t } = useI18n()

const emit = defineEmits(['toggleIsTraining', 'trainingAgain'])

const props = defineProps(['selectedHiraganaMap', 'selectedDakutenMap', 'selectedCombinationMap'])
const isComplete = defineModel()

const userInputs = ref({})
const answers = ref({})
const errorsAnswers = ref([])
const total = ref({})

const addToTotal = (target, source) => {
  Object.assign(target.value, source)
}
addToTotal(total, props.selectedHiraganaMap)
addToTotal(total, props.selectedDakutenMap)
addToTotal(total, props.selectedCombinationMap)

const shuffled = shuffle(Object.keys(total.value))

watch(
  () => userInputs.value,
  (arr) => {
    for (const [key, value] of Object.entries(arr)) {
      if (value == total.value[key].romaji) {
        answers.value[key] = true
      } else {
        answers.value[key] = false
        if (!errorsAnswers.value.includes(key)) {
          errorsAnswers.value.push(key)
        }
      }
    }
  },
  { deep: true }
)

const cardBgClass = (orderNum) => {
  const isAnswered = answers.value[orderNum] !== undefined
  if (!isAnswered) {
    return 'border-slate-200 bg-white hover:border-blue-400/50 dark:border-slate-600 dark:bg-slate-800/95 dark:hover:border-blue-500/40'
  }

  return answers.value[orderNum]
    ? 'border-emerald-400 bg-emerald-100 shadow-md hover:bg-emerald-200/90 dark:border-emerald-600 dark:bg-emerald-950/45 dark:hover:bg-emerald-950/65'
    : 'border-rose-400 bg-rose-100 shadow-md hover:bg-rose-200/90 dark:border-rose-600 dark:bg-rose-950/40 dark:hover:bg-rose-950/60'
}

const callGoToList = () => {
  closeModal()
  emit('toggleIsTraining')
}

const closeModal = () => {
  isComplete.value = false
}

function hasRepeatSelection(reSelectedMap) {
  return reSelectedMap != null && Object.values(reSelectedMap).some(Boolean)
}

const trainAgain = (reSelectedMap) => {
  if (!hasRepeatSelection(reSelectedMap)) return
  closeModal()
  emit('trainingAgain', reSelectedMap)
}
</script>
