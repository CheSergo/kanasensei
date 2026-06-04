<script setup>
import LearnHiraganaTab from '@/components/learn/LearnHiraganaTab.vue'
import LearnKatakanaTab from '@/components/learn/LearnKatakanaTab.vue'
import LearnKanaDetailModal from '@/components/learn/LearnKanaDetailModal.vue'
import { getHiraganaList, getKatakanaList } from '@/utils/getList'
import { splitKanaForLearn } from '@/utils/kanaLearnGroups'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

defineOptions({
  name: 'LearnKanaPage'
})

const listParams = {
  romaji: '',
  page: 1,
  page_size: 110,
  sort: 'order_num'
}

const { t } = useI18n()

const activeTab = ref('hiragana')
const hiraganaRaw = ref([])
const katakanaRaw = ref([])
const loadError = ref(false)
const selected = ref(null)
const modalOpen = ref(false)

function tabBtnClass(key) {
  return activeTab.value === key
    ? 'bg-white font-semibold text-slate-900 shadow-sm ring-1 ring-slate-200 dark:bg-slate-800 dark:text-white dark:ring-slate-600'
    : 'text-slate-600 hover:bg-slate-100/80 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-700/60 dark:hover:text-slate-100'
}

function onPick(entry) {
  selected.value = entry
  modalOpen.value = true
}

function closeModal() {
  modalOpen.value = false
  selected.value = null
}

const hiraganaGroups = computed(() => splitKanaForLearn(hiraganaRaw.value))
const katakanaGroups = computed(() => splitKanaForLearn(katakanaRaw.value))

const hiraganaTotal = computed(() => hiraganaRaw.value.length)
const katakanaTotal = computed(() => katakanaRaw.value.length)

onMounted(async () => {
  loadError.value = false
  const [hRes, kRes] = await Promise.all([
    getHiraganaList(listParams),
    getKatakanaList(listParams)
  ])
  if (hRes?.hiragana?.length) {
    hiraganaRaw.value = hRes.hiragana
  }
  if (kRes?.katakana?.length) {
    katakanaRaw.value = kRes.katakana
  }
  loadError.value = hiraganaRaw.value.length === 0 && katakanaRaw.value.length === 0
})
</script>

<template>
  <div class="mx-auto w-full max-w-screen-2xl px-4 py-10 sm:px-6 lg:px-10 xl:px-12 md:py-14">
    <header class="text-center">
      <p class="text-sm font-semibold uppercase tracking-wide text-emerald-800 dark:text-emerald-400">{{ t('learn.badge') }}</p>
      <h1 class="mt-2 text-3xl font-bold tracking-tight text-slate-900 md:text-4xl dark:text-white">
        {{ t('learn.title') }}
      </h1>
      <p class="mx-auto mt-2 max-w-4xl text-base text-slate-500 md:text-lg dark:text-slate-400">
        {{ t('learn.subtitle') }}
      </p>
      <p class="mx-auto mt-3 max-w-4xl text-sm text-slate-600 dark:text-slate-400">
        {{ t('learn.drillLine') }}
        <router-link class="font-semibold text-emerald-700 underline hover:no-underline dark:text-emerald-400" to="/practice/kana">
          {{ t('learn.drillLink') }}
        </router-link>
        ·
        <router-link class="font-semibold text-slate-900 underline hover:no-underline dark:text-slate-100" to="/practice">
          {{ t('learn.hubLink') }}
        </router-link>
      </p>

      <div
        role="tablist"
        :aria-label="t('learn.title')"
        class="mt-8 inline-flex rounded-full bg-slate-200/70 p-1 ring-1 ring-slate-200/90 dark:bg-slate-800/80 dark:ring-slate-700/90"
      >
        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'hiragana'"
          class="rounded-full px-6 py-2.5 text-sm transition-colors"
          :class="tabBtnClass('hiragana')"
          @click="activeTab = 'hiragana'"
        >
          {{ t('learn.tabHiragana', { count: hiraganaTotal || '—' }) }}
        </button>
        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'katakana'"
          class="rounded-full px-6 py-2.5 text-sm transition-colors"
          :class="tabBtnClass('katakana')"
          @click="activeTab = 'katakana'"
        >
          {{ t('learn.tabKatakana', { count: katakanaTotal || '—' }) }}
        </button>
      </div>
    </header>

    <p v-if="loadError && !hiraganaRaw.length && !katakanaRaw.length" class="mt-10 text-center text-rose-600 dark:text-rose-400">
      {{ t('learn.loadError') }}
    </p>

    <div class="mt-10">
      <LearnHiraganaTab
        v-show="activeTab === 'hiragana'"
        :basic="hiraganaGroups.basic"
        :dakuten="hiraganaGroups.dakuten"
        :combination="hiraganaGroups.combination"
        @pick="onPick"
      />
      <LearnKatakanaTab
        v-show="activeTab === 'katakana'"
        :basic="katakanaGroups.basic"
        :dakuten="katakanaGroups.dakuten"
        :combination="katakanaGroups.combination"
        @pick="onPick"
      />
    </div>

    <LearnKanaDetailModal :open="modalOpen" :item="selected" @close="closeModal" />
  </div>
</template>
