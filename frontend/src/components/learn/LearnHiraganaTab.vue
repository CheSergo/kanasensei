<script setup>
import LearnKanaSections from '@/components/learn/LearnKanaSections.vue'

defineOptions({
  name: 'LearnHiraganaTab'
})

defineProps({
  basic: { type: Array, default: () => [] },
  dakuten: { type: Array, default: () => [] },
  combination: { type: Array, default: () => [] }
})

const emit = defineEmits(['pick'])
</script>

<template>
  <LearnKanaSections
    script-label="hiragana"
    :basic="basic"
    :dakuten="dakuten"
    :combination="combination"
    @pick="emit('pick', $event)"
  />
</template>
