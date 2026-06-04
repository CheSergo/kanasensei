<script setup>
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { practiceKanaScripts } from '@/config/practiceKana'
import {
  extractRomaji,
  resolvedKanaPracticeFamily,
  rowMatchesKanaPracticeSelection,
  rowMatchesReselectMap
} from '@/utils/kanaPracticeHelpers'
import AppExercise2 from '@/components/Exercise.vue'

defineOptions({
  name: 'PracticeKanaTab'
})

const props = defineProps({
  script: {
    type: String,
    required: true,
    validator: (s) => s === 'hiragana' || s === 'katakana'
  }
})

const { t } = useI18n()

const cfg = computed(() => practiceKanaScripts[props.script])

/** Uniform family buttons; card width = columns × btn + gap(s) + horizontal padding (p-5) */
const kanaPickerVars = '[--kana-family-btn-w:10rem] [--kana-family-gap:0.5rem] [--kana-card-px:2.5rem]'
const kanaFamilyBtnClass =
  'w-[var(--kana-family-btn-w)] max-w-full shrink-0 rounded-xl px-3 py-3 text-center text-sm font-semibold whitespace-nowrap transition-colors'
const kanaPickerCardShell =
  'flex min-h-0 shrink-0 flex-col self-stretch rounded-2xl bg-white p-5 shadow-lg ring-1 ring-black/5 dark:bg-slate-800/90 dark:ring-white/10'
const kanaPickerCardTwoCol = `${kanaPickerCardShell} w-[calc(var(--kana-family-btn-w)*2+var(--kana-family-gap)+var(--kana-card-px))]`
const kanaPickerCardOneCol = `${kanaPickerCardShell} w-[calc(var(--kana-family-btn-w)+var(--kana-card-px))]`

const params = {
  romaji: '',
  page: 1,
  page_size: 110,
  sort: 'order_num'
}

const trainingKey = ref(0)
const basic = ref([])
const dakuten = ref([])
const combination = ref([])
const loading = ref(false)
const errApi = ref(false)
const isTraining = ref(false)
const isComplete = ref(false)

const ringMain = ref(false)
const ringDakuten = ref(false)
const ringCombination = ref(false)

const selectedFamiliesMain = ref(practiceKanaScripts[props.script].cloneMainSelections())
const selectedFamiliesDak = ref({ ga: false, za: false, da: false, ba: false, pa: false })
const selectedFamiliesComb = ref({
  kya: false,
  sha: false,
  cha: false,
  nya: false,
  hya: false,
  mya: false,
  rya: false,
  gya: false,
  ja: false,
  dya: false,
  bya: false,
  pya: false
})

const selectedMainMap = ref({})
const selectedDMap = ref({})
const selectedCMap = ref({})

const loadList = async () => {
  loading.value = true
  const c = cfg.value
  const payload = await c.fetchList(params)
  const rows = c.getRows(payload)
  basic.value = []
  dakuten.value = []
  combination.value = []
  errApi.value = false
  if (Array.isArray(rows)) {
    let counter = 0
    rows.forEach((item) => {
      if (counter < 46) {
        basic.value.push(item)
        counter++
      } else if (counter < 71) {
        dakuten.value.push(item)
        counter++
      } else {
        combination.value.push(item)
      }
    })
  } else {
    errApi.value = true
  }
  loading.value = false
}

function toggleFamilyMain(label) {
  const key = extractRomaji(label)
  selectedFamiliesMain.value[key] = !selectedFamiliesMain.value[key]
}

function toggleFamilyDak(label) {
  const key = extractRomaji(label)
  selectedFamiliesDak.value[key] = !selectedFamiliesDak.value[key]
}

function toggleFamilyComb(label) {
  const key = extractRomaji(label)
  selectedFamiliesComb.value[key] = !selectedFamiliesComb.value[key]
}

const allSelectedMain = computed(() => Object.values(selectedFamiliesMain.value).every((v) => v === true))
const allSelectedDak = computed(() => Object.values(selectedFamiliesDak.value).every((v) => v === true))
const allSelectedComb = computed(() => Object.values(selectedFamiliesComb.value).every((v) => v === true))

function toggleAll(kind) {
  const map = {
    main: { sel: selectedFamiliesMain, ring: ringMain, all: allSelectedMain },
    dakuten: { sel: selectedFamiliesDak, ring: ringDakuten, all: allSelectedDak },
    combination: { sel: selectedFamiliesComb, ring: ringCombination, all: allSelectedComb }
  }
  const { sel, ring, all } = map[kind]
  const on = !all.value
  Object.keys(sel.value).forEach((k) => {
    sel.value[k] = on
  })
  ring.value = on
}

function cardClasses(label, bucket) {
  let selectedFamilies
  if (bucket === 'main') selectedFamilies = selectedFamiliesMain.value
  else if (bucket === 'dakuten') selectedFamilies = selectedFamiliesDak.value
  else selectedFamilies = selectedFamiliesComb.value

  const on = !!selectedFamilies[extractRomaji(label)]
  return on
    ? 'bg-blue-600 text-white shadow-sm hover:bg-blue-700 dark:bg-blue-500 dark:hover:bg-blue-600'
    : 'bg-gray-100 text-gray-700 hover:bg-gray-200 dark:bg-slate-700 dark:text-slate-200 dark:hover:bg-slate-600'
}

function cardIndicatorClass(done) {
  return done
    ? 'border-green-500 bg-green-500 text-white dark:border-emerald-500 dark:bg-emerald-600'
    : 'border-gray-300 bg-white text-transparent dark:border-slate-500 dark:bg-slate-800'
}

function updateMap(kind, targetMap) {
  const buckets = {
    main: { list: basic, selected: selectedFamiliesMain },
    dakuten: { list: dakuten, selected: selectedFamiliesDak },
    combination: { list: combination, selected: selectedFamiliesComb }
  }
  const { list, selected } = buckets[kind]
  targetMap.value = {}
  list.value.forEach((h) => {
    if (rowMatchesKanaPracticeSelection(h, selected.value)) {
      targetMap.value[h.order_num] = {
        symbol: h.symbol,
        romaji: h.romaji,
        family: resolvedKanaPracticeFamily(h, selected.value)
      }
    }
  })
}

function updateAllMaps() {
  updateMap('main', selectedMainMap)
  updateMap('dakuten', selectedDMap)
  updateMap('combination', selectedCMap)
}

function countSelectedChars(selectedRef, listRef) {
  const fam = selectedRef.value
  return listRef.value.filter((row) => rowMatchesKanaPracticeSelection(row, fam)).length
}

function hasAnySelection() {
  return (
    countSelectedChars(selectedFamiliesMain, basic) > 0 ||
    countSelectedChars(selectedFamiliesDak, dakuten) > 0 ||
    countSelectedChars(selectedFamiliesComb, combination) > 0
  )
}

const canStart = computed(() => hasAnySelection())

function startExercise() {
  if (!canStart.value) return
  updateAllMaps()
  isTraining.value = true
  isComplete.value = false
}

function trainingAgain(reSelectedMap) {
  if (reSelectedMap == null || !Object.values(reSelectedMap).some(Boolean)) return

  selectedMainMap.value = {}
  selectedDMap.value = {}
  selectedCMap.value = {}

  basic.value.forEach((h) => {
    if (rowMatchesReselectMap(h, reSelectedMap)) {
      selectedMainMap.value[h.order_num] = {
        symbol: h.symbol,
        romaji: h.romaji,
        family: resolvedKanaPracticeFamily(h, reSelectedMap)
      }
    }
  })
  dakuten.value.forEach((h) => {
    if (rowMatchesReselectMap(h, reSelectedMap)) {
      selectedDMap.value[h.order_num] = {
        symbol: h.symbol,
        romaji: h.romaji,
        family: resolvedKanaPracticeFamily(h, reSelectedMap)
      }
    }
  })
  combination.value.forEach((h) => {
    if (rowMatchesReselectMap(h, reSelectedMap)) {
      selectedCMap.value[h.order_num] = {
        symbol: h.symbol,
        romaji: h.romaji,
        family: resolvedKanaPracticeFamily(h, reSelectedMap)
      }
    }
  })

  trainingKey.value += 1
}

function reloadAfterTraining() {
  isTraining.value = false
  selectedFamiliesMain.value = cfg.value.cloneMainSelections()
  selectedFamiliesDak.value = { ga: false, za: false, da: false, ba: false, pa: false }
  selectedFamiliesComb.value = Object.fromEntries(
    Object.keys(selectedFamiliesComb.value).map((k) => [k, false])
  )
  ringMain.value = ringDakuten.value = ringCombination.value = false
  selectedMainMap.value = {}
  selectedDMap.value = {}
  selectedCMap.value = {}
}

function toggleComplete() {
  isComplete.value = true
}

onMounted(() => {
  loadList()
})
</script>

<template>
  <div>
    <div v-if="!isTraining">
      <p v-if="errApi" class="text-center text-red-600 dark:text-red-400">
        {{ t('practiceKana.loadError') }}
      </p>

      <template v-else>
        <div
          :class="[
            kanaPickerVars,
            'mx-auto flex w-full max-w-full flex-col gap-6 lg:w-auto lg:flex-row lg:items-stretch lg:justify-center lg:gap-8'
          ]"
        >
          <article :class="kanaPickerCardTwoCol">
            <div class="mb-4 flex items-center justify-between gap-3">
              <h2 class="text-lg font-bold text-slate-900 dark:text-white">
                {{ t(cfg.columnMainTitleKey) }}
              </h2>
              <button
                type="button"
                class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full border-2 transition-colors"
                :class="cardIndicatorClass(allSelectedMain)"
                :aria-label="t(cfg.ariaMainToggleKey)"
                @click="toggleAll('main')"
              >
                <svg class="h-4 w-4" fill="none" stroke="currentColor" stroke-width="2.5" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
                </svg>
              </button>
            </div>
            <div
              class="grid flex-1 auto-rows-min grid-cols-[repeat(2,var(--kana-family-btn-w))] content-start gap-[var(--kana-family-gap)]"
            >
              <button
                v-for="fh in cfg.familiesMain"
                :key="fh"
                type="button"
                :class="[kanaFamilyBtnClass, cardClasses(fh, 'main')]"
                @click="toggleFamilyMain(fh)"
              >
                {{ fh }}
              </button>
            </div>
          </article>

          <article :class="[kanaPickerCardOneCol, 'mx-auto lg:mx-0']">
            <div class="mb-4 flex min-w-0 items-center justify-between gap-2">
              <h2 class="min-w-0 truncate text-lg font-bold text-slate-900 dark:text-white">
                {{ t('practiceKana.columnDakuten') }}
              </h2>
              <button
                type="button"
                class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full border-2 transition-colors"
                :class="cardIndicatorClass(allSelectedDak)"
                :aria-label="t('practiceKana.ariaToggleDakuten')"
                @click="toggleAll('dakuten')"
              >
                <svg class="h-4 w-4" fill="none" stroke="currentColor" stroke-width="2.5" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
                </svg>
              </button>
            </div>
            <div class="flex flex-1 flex-col items-center gap-[var(--kana-family-gap)]">
              <button
                v-for="fd in cfg.familiesDakuten"
                :key="fd"
                type="button"
                :class="[kanaFamilyBtnClass, cardClasses(fd, 'dakuten')]"
                @click="toggleFamilyDak(fd)"
              >
                {{ fd }}
              </button>
            </div>
          </article>

          <article :class="kanaPickerCardTwoCol">
            <div class="mb-4 flex items-center justify-between gap-3">
              <h2 class="text-lg font-bold text-slate-900 dark:text-white">
                {{ t('practiceKana.columnCombination') }}
              </h2>
              <button
                type="button"
                class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full border-2 transition-colors"
                :class="cardIndicatorClass(allSelectedComb)"
                :aria-label="t('practiceKana.ariaToggleCombination')"
                @click="toggleAll('combination')"
              >
                <svg class="h-4 w-4" fill="none" stroke="currentColor" stroke-width="2.5" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
                </svg>
              </button>
            </div>
            <div
              class="grid flex-1 auto-rows-min grid-cols-[repeat(2,var(--kana-family-btn-w))] content-start gap-[var(--kana-family-gap)]"
            >
              <button
                v-for="fc in cfg.familiesCombination"
                :key="fc"
                type="button"
                :class="[kanaFamilyBtnClass, cardClasses(fc, 'combination')]"
                @click="toggleFamilyComb(fc)"
              >
                {{ fc }}
              </button>
            </div>
          </article>
        </div>

        <div class="mt-10 flex justify-center">
          <button
            type="button"
            class="inline-flex items-center gap-2 rounded-xl bg-blue-600 px-8 py-3.5 text-sm font-semibold text-white shadow-md transition-colors hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-40 dark:bg-blue-500 dark:hover:bg-blue-600"
            :disabled="!canStart || loading"
            @click="startExercise"
          >
            <svg class="h-5 w-5" fill="none" stroke="currentColor" stroke-width="2.2" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
            </svg>
            {{ t('practiceKana.startExercise') }}
          </button>
        </div>
      </template>
    </div>

    <div v-else>
      <div class="mx-auto mb-6 flex max-w-3xl justify-center">
        <button
          type="button"
          class="inline-flex items-center gap-2 rounded-xl border border-gray-300 bg-white px-5 py-2.5 text-sm font-semibold text-gray-800 shadow-sm hover:bg-gray-50 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-100 dark:hover:bg-slate-700"
          @click="reloadAfterTraining()"
        >
          <svg class="h-5 w-5" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7" />
          </svg>
          {{ t('practiceKana.back') }}
        </button>
      </div>

      <div class="rounded-2xl bg-white p-6 shadow-lg ring-1 ring-black/5 dark:bg-slate-900/70 dark:ring-white/10">
        <AppExercise2
          :key="trainingKey"
          :selected-hiragana-map="selectedMainMap"
          :selected-dakuten-map="selectedDMap"
          :selected-combination-map="selectedCMap"
          v-model="isComplete"
          @toggle-is-training="reloadAfterTraining"
          @training-again="trainingAgain"
        />
      </div>

      <div class="mt-10 flex justify-center">
        <button
          type="button"
          class="inline-flex items-center gap-2 rounded-xl bg-blue-600 px-8 py-3.5 text-sm font-semibold text-white shadow-md transition-colors hover:bg-blue-700 dark:bg-blue-500 dark:hover:bg-blue-600"
          @click="toggleComplete()"
        >
          <svg class="h-5 w-5" fill="none" stroke="currentColor" stroke-width="2.2" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
          </svg>
          {{ t('practiceKana.finish') }}
        </button>
      </div>
    </div>
  </div>
</template>
