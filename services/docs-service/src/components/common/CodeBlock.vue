<script setup lang="ts">
import { ref } from 'vue'

defineProps<{ code: string; language?: string }>()

const copied = ref(false)

async function copy(code: string) {
  await navigator.clipboard.writeText(code)
  copied.value = true
  setTimeout(() => { copied.value = false }, 1500)
}
</script>

<template>
  <div class="code-block">
    <button class="copy-btn" :class="{ copied }" @click="copy(code)">
      {{ copied ? '✓ Скопировано' : 'Копировать' }}
    </button>
    <pre class="code-pre"><code>{{ code }}</code></pre>
  </div>
</template>

<style scoped>
.code-block {
  position: relative;
  border-radius: var(--radius-md);
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border);
}
.copy-btn {
  position: absolute;
  top: 8px;
  right: 8px;
  border-radius: var(--radius-sm);
  padding: 5px 10px;
  font-size: 11px;
  font-weight: 500;
  background: var(--color-bg-secondary);
  border: 1px solid var(--color-border);
  color: var(--color-text-secondary);
  cursor: pointer;
  /* Всегда видима (в т.ч. на тач), но деликатна; ярче при наведении. */
  opacity: 0.6;
  transition: opacity 0.15s, background 0.15s, color 0.15s, border-color 0.15s;
}
.code-block:hover .copy-btn {
  opacity: 1;
}
.copy-btn:hover {
  background: var(--color-bg-tertiary);
  border-color: var(--color-border-hover);
  color: var(--color-text);
}
.copy-btn:focus-visible {
  opacity: 1;
  outline: 2px solid var(--color-accent);
  outline-offset: 2px;
}
.copy-btn.copied {
  opacity: 1;
  color: var(--color-success);
  border-color: color-mix(in srgb, var(--color-success) 40%, transparent);
  background: color-mix(in srgb, var(--color-success) 12%, transparent);
}
.code-pre {
  padding: 16px;
  overflow-x: auto;
  font-size: 12px;
  line-height: 1.6;
  margin: 0;
  font-family: 'JetBrains Mono', ui-monospace, Consolas, monospace;
}
</style>
