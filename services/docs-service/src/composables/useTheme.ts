import { useStorage } from '@vueuse/core'
import { watchEffect } from 'vue'

export function useTheme() {
  // Тёмная тема — вид по умолчанию (стиль rtm-task-ui). Светлая включается
  // классом `light` на <html>. Храним явный флаг темноты, по умолчанию true.
  const isDark = useStorage('docs-theme-dark', true)

  watchEffect(() => {
    document.documentElement.classList.toggle('light', !isDark.value)
  })

  function toggle() {
    isDark.value = !isDark.value
  }

  return { isDark, toggle }
}
