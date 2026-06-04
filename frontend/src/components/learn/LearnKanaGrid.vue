<script setup>
import { computed } from 'vue'
import LearnKanaCard from '@/components/learn/LearnKanaCard.vue'
import { layoutBasicKanaChartRows } from '@/utils/kanaLearnGroups'

defineOptions({
  name: 'LearnKanaGrid'
})

const props = defineProps({
  items: {
    type: Array,
    default: () => []
  },
  scriptLabel: {
    type: String,
    required: true
  },
  /** basic-chart: gojūon table with blank cells; five | three: fixed columns */
  layout: {
    type: String,
    default: 'five',
    validator: (v) => ['basic-chart', 'five', 'three'].includes(v)
  }
})

const emit = defineEmits(['pick'])

/** Matches LearnKanaCard footprint; invisible but reserves grid space */
const emptySlotClass =
  'invisible pointer-events-none w-full rounded-xl p-4 sm:p-5 lg:min-h-[7.5rem] lg:p-5'

const GRID_COLS = 5

/**
 * @param {object[]} chunk
 * @returns {(object | null)[]}
 */
function padRowCentered(chunk) {
  const n = chunk.length
  const row = Array(GRID_COLS).fill(null)
  const start = Math.floor((GRID_COLS - n) / 2)
  for (let k = 0; k < n; k++) row[start + k] = chunk[k]
  return row
}

const sorted = computed(() =>
  [...props.items].sort((a, b) => (a.order_num ?? 0) - (b.order_num ?? 0))
)

const basicChartFlat = computed(() => {
  if (props.layout !== 'basic-chart') return null
  const rows = layoutBasicKanaChartRows(sorted.value)
  return rows ? rows.flat() : null
})

/** Up to three symbols per row, centered on a 5-column grid (same cell width as basic/dakuten). */
const combinationFlat = computed(() => {
  if (props.layout !== 'three') return null
  const items = sorted.value
  const flat = []
  for (let i = 0; i < items.length; i += 3) {
    const chunk = items.slice(i, i + 3)
    flat.push(...padRowCentered(chunk))
  }
  return flat
})

/** Dakuten: full rows of five; trailing row padded with invisible slots. */
const fiveColFlat = computed(() => {
  if (props.layout !== 'five') return null
  const items = sorted.value
  const flat = []
  for (let i = 0; i < items.length; i += GRID_COLS) {
    const chunk = items.slice(i, i + GRID_COLS)
    for (let j = 0; j < chunk.length; j++) flat.push(chunk[j])
    for (let j = chunk.length; j < GRID_COLS; j++) flat.push(null)
  }
  return flat
})

const gridClass = computed(() => {
  const gaps = 'gap-3 sm:gap-4 md:gap-4 lg:gap-5'
  return `grid grid-cols-5 ${gaps}`
})

const useBasicChart = computed(
  () => props.layout === 'basic-chart' && basicChartFlat.value != null
)

const useCombinationRows = computed(() => props.layout === 'three' && combinationFlat.value != null)

const useFiveColPadded = computed(() => props.layout === 'five' && fiveColFlat.value != null)
</script>

<template>
  <div :class="gridClass">
    <template v-if="useBasicChart">
      <template v-for="(cell, idx) in basicChartFlat" :key="idx">
        <LearnKanaCard
          v-if="cell"
          :item="cell"
          :badge="scriptLabel"
          @pick="emit('pick', $event)"
        />
        <div v-else :class="emptySlotClass" aria-hidden="true" />
      </template>
    </template>
    <template v-else-if="useCombinationRows">
      <template v-for="(cell, idx) in combinationFlat" :key="idx">
        <LearnKanaCard
          v-if="cell"
          :item="cell"
          :badge="scriptLabel"
          @pick="emit('pick', $event)"
        />
        <div v-else :class="emptySlotClass" aria-hidden="true" />
      </template>
    </template>
    <template v-else-if="useFiveColPadded">
      <template v-for="(cell, idx) in fiveColFlat" :key="idx">
        <LearnKanaCard
          v-if="cell"
          :item="cell"
          :badge="scriptLabel"
          @pick="emit('pick', $event)"
        />
        <div v-else :class="emptySlotClass" aria-hidden="true" />
      </template>
    </template>
    <template v-else>
      <LearnKanaCard
        v-for="row in sorted"
        :key="`${scriptLabel}-${row.order_num}-${row.symbol ?? ''}`"
        :item="row"
        :badge="scriptLabel"
        @pick="emit('pick', $event)"
      />
    </template>
  </div>
</template>
