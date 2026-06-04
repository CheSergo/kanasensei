/** Shared page shell: used by App.vue (global) and can be imported anywhere for consistency */
export const APP_SURFACE_CLASS = 'bg-[#f4f5f7] dark:bg-[#0b101a]'

export const appBackdropPatternStyle = {
  backgroundImage: `url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='120' height='120' viewBox='0 0 120 120'%3E%3Cpath fill='none' stroke='%23fca5b5' stroke-width='0.6' d='M0 40 Q30 25 60 40 T120 40 M0 80 Q40 60 80 80 T120 80 M20 0 Q35 30 20 60 T20 120 M60 0 Q75 35 60 75 T60 120 M100 0 Q85 40 100 85 T100 120'/%3E%3C/svg%3E")`,
  backgroundSize: '280px 280px'
}
