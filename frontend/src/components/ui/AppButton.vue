<script setup>
import { computed } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { BookOpen, House, Dumbbell, Keyboard, Library, NotebookPen } from 'lucide-vue-next'

defineOptions({
  name: 'AppButton',
})

const route = useRoute()

const props = defineProps({
  label: {
    type: String,
    required: true,
  },
  to: {
    type: [String, Object],
    default: null,        // если есть, рендерим RouterLink
  },
  href: {
    type: String,
    default: null,        // если есть, рендерим <a>
  },
  type: {
    type: String,
    default: 'button',
  },
  // variant отвечает за набор классов
  variant: {
    type: String,
    default: 'primary',   // primary | secondary | danger и т.д.
  },
  // можно переопределить/добавить классы снаружи
  class: {
    type: [String, Array, Object],
    default: '',
  },
  icon: {
    type: String,
    default: null,
  },
  isActive: Boolean,
  activeClass: {
    type: String,
    default: null,
  }
})

const emit = defineEmits(['click'])

// базовые классы
const baseClasses =
  'px-4 py-2 mr-4 cursor-pointer font-semibold rounded-md ' +
  'transform hover:scale-105 transition-all duration-200 ' +
  'focus:ring-4 focus:ring-blue-300/50 dark:focus:ring-blue-800/50 ' +
  'flex items-center justify-center gap-2'

// Active
const isActive = computed(() => {
  if (!props.to) return false
  const targetPath = typeof props.to === 'string' ? props.to : props.to.path
  const path = route.path
  if (targetPath === '/') return path === '/'
  if (targetPath === '/practice') return path === '/practice'
  return path === targetPath || path.startsWith(targetPath + '/')
})

// варианты по темам
const variantClasses = computed(() => {
  let variant = props.variant
  if (isActive.value) {
    variant = props.activeClass
  }
  switch (variant) {
    case 'primary':
      return 'text-white bg-gradient-to-r bg-zinc-700 hover:bg-zinc-900 ' +
             'dark:from-blue-600 dark:to-blue-700 ' +
             'dark:hover:from-blue-700 dark:hover:to-blue-800'
    case 'nav-active':
      return (
        'bg-slate-900 text-white shadow-sm hover:bg-slate-800 ' +
        // Dark: active pill slightly brighter than ghost hover (slate-700/75) so the current route reads clearly
        'dark:bg-slate-600 dark:hover:bg-slate-500 dark:text-white dark:shadow-sm dark:shadow-black/20'
      )
    case 'secondary':
      return 'text-white bg-zinc-500 hover:bg-zinc-600 dark:bg-zinc-700 dark:hover:bg-zinc-800'
    case 'outline':
      return 'text-white border border-zinc-500 text-zinc-200 bg-transparent hover:bg-zinc-800/30'
    case 'ghost':
      return (
        'text-slate-700 hover:bg-slate-100/90 ' +
        'dark:text-slate-200 dark:hover:bg-slate-700/75 dark:hover:text-slate-50'
      )
    default:
      return 'text-white bg-zinc-700 hover:bg-zinc-900'
  }
})

const icons = {
  'home': House,
  'book': BookOpen,
  'dumbbel': Dumbbell,
  keyboard: Keyboard,
  library: Library,
  notebook: NotebookPen,
}

const classes = computed(() => [baseClasses, variantClasses.value, props.class])

const IconComponent = computed(() => {
  return props.icon && icons[props.icon] ? icons[props.icon] : null
})

const handleClick = (e) => {
  emit('click', e)
}
</script>

<template>
  <RouterLink
    v-if="to"
    :to="to"
    :class="classes"
    @click="handleClick"
  >
    <component :is="IconComponent" v-if="IconComponent" class="w-4 h-4" />
    <slot>{{ label }}</slot>
  </RouterLink>
  <a
    v-else-if="href"
    :href="href"
    :class="classes"
    @click="handleClick"
  >
    <component :is="IconComponent" v-if="IconComponent" class="w-4 h-4" />
    <slot>{{ label }}</slot>
  </a>
  <button
    v-else
    :type="type"
    :class="classes"
    @click="handleClick"
  >
    <component :is="IconComponent" v-if="IconComponent" class="w-4 h-4" />
    <slot>{{ label }}</slot>
  </button>
</template>


<!-- Кнопка Learn с RouterLink -->
<!-- <BaseButton
  label="Learn"
  :to="{ path: '/learn' }"
  variant="primary"
/> -->

<!-- Вариант secondary с href -->
<!-- <BaseButton
  label="Docs"
  href="https://example.com/docs"
  variant="secondary"
/> -->

<!-- Кнопка как обычный <button> -->
<!-- <BaseButton
  label="Submit"
  type="submit"
  variant="outline"
/> -->
