<script setup>
import { BookOpen, Dumbbell, Library, Keyboard, NotebookPen } from 'lucide-vue-next'

defineOptions({name: 'Card'})

const props = defineProps({
  title: String,
  description: String,
  icon: { type: String, required: true },
  buttonText: { type: Object },
  buttonColor: { type: Object }
})

const icons = {
  BookOpen: {
    name: BookOpen,
    color: 'text-blue-600 group-hover:text-blue-700 dark:text-blue-400 dark:group-hover:text-blue-300',
  },
  Dumbbell: {
    name: Dumbbell,
    color: 'text-green-600 group-hover:text-green-700 dark:text-emerald-400 dark:group-hover:text-emerald-300',
  },
  Library: {
    name: Library,
    color: 'text-purple-600 group-hover:text-purple-700 dark:text-purple-400 dark:group-hover:text-purple-300',
  },
  Keyboard: {
    name: Keyboard,
    color: 'text-sky-600 group-hover:text-sky-700 dark:text-sky-400 dark:group-hover:text-sky-300',
  },
  NotebookPen: {
    name: NotebookPen,
    color: 'text-violet-600 group-hover:text-violet-700 dark:text-violet-400 dark:group-hover:text-violet-300',
  },
}
</script>

<template>
  <div
    class="group flex w-full max-w-none flex-col rounded-lg border border-gray-200 bg-white p-4 shadow-[0_1px_12px_rgba(0,0,0,0.08)] transition duration-300 hover:shadow-[0_0_0_1px_rgba(99,102,241,0.35),0_12px_28px_rgba(99,102,241,0.18)] dark:border-slate-700 dark:bg-slate-900/90 dark:shadow-[0_1px_12px_rgba(0,0,0,0.45)] dark:hover:shadow-[0_0_0_1px_rgba(129,140,248,0.45),0_12px_28px_rgba(0,0,0,0.35)]"
  >
    <div class="w-fit rounded-md bg-indigo-50 p-4 dark:bg-indigo-950/60">
      <component
        :is="icons[props.icon]?.name"
        :class="['size-6 transition duration-300 ',
          icons[props.icon]?.color]"
      />
    </div>

    <p class="mt-4 ml-2 text-xl font-semibold text-gray-900 dark:text-slate-100">
      {{ title }}
    </p>

    <p class="mt-2 mb-4 ml-2 text-sm leading-6 text-zinc-400 dark:text-slate-400">
      {{ description }}
    </p>

    <router-link :to="props.buttonText?.to" custom v-slot="{ navigate }">
      <button 
        @click="navigate" 
        :class="['mt-auto w-full rounded-md px-6 py-2 text-sm font-medium text-white transition cursor-pointer', props.buttonColor?.color, props.buttonColor?.hover]"
        type="button">
          {{ props.buttonText?.text }}
      </button>
    </router-link>
  </div>
</template>
