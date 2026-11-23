<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import type { InfraDocs } from '@/types'
import { fetchInfrastructure } from '@/api/docs'
import InfraGraphView from '@/components/infra/InfraGraphView.vue'

const props = defineProps<{ view?: string }>()

const docs = ref<InfraDocs | null>(null)
const error = ref<string | null>(null)

const current = computed(() => {
  if (!docs.value) return null
  return docs.value.graphs.find(g => g.id === props.view) ?? docs.value.graphs[0]
})

onMounted(async () => {
  try {
    docs.value = await fetchInfrastructure()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Ошибка загрузки'
  }
})
</script>

<template>
  <div class="page">
    <header class="page-head">
      <h1 class="title">Инфраструктура</h1>
      <p class="lead">Из чего состоит платформа и как части связаны между собой.</p>
    </header>

    <div v-if="error" class="error-box">
      <p>{{ error }}</p>
    </div>

    <div v-else-if="!docs || !current" class="center-state">
      <div class="spinner" />
    </div>

    <template v-else>
      <nav class="tabs" aria-label="Схемы инфраструктуры">
        <router-link
          v-for="graph in docs.graphs"
          :key="graph.id"
          :to="{ name: 'infrastructure', params: { view: graph.id } }"
          class="tab"
          :class="{ active: graph.id === current.id }"
          :aria-current="graph.id === current.id ? 'page' : undefined"
        >
          {{ graph.title }}
        </router-link>
      </nav>

      <InfraGraphView :graph="current" :nodes="docs.nodes" />
    </template>
  </div>
</template>

<style scoped>
.page {
  padding: 16px 24px 24px;
}
.page-head {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 2px 14px;
}
.title {
  font-size: 22px;
  font-weight: 700;
}
.lead {
  color: var(--color-text-secondary);
}
/* Вкладки остаются под шапкой при прокрутке; на узком экране листаются вбок */
.tabs {
  position: sticky;
  top: var(--header-h, 56px);
  z-index: 20;
  display: flex;
  gap: 8px;
  margin: 0 -24px 12px;
  padding: 12px 24px;
  overflow-x: auto;
  scrollbar-width: none;
  background: color-mix(in srgb, var(--color-bg) 88%, transparent);
  backdrop-filter: blur(10px);
}
.tabs::-webkit-scrollbar {
  display: none;
}
@media (max-width: 640px) {
  .page {
    padding: 12px 12px 16px;
  }
  .tabs {
    margin: 0 -12px 8px;
    padding: 10px 12px;
  }
  .lead {
    font-size: 13px;
  }
}
.tab {
  flex-shrink: 0;
  white-space: nowrap;
  border-radius: var(--radius-full);
  border: 1px solid var(--color-border);
  padding: 6px 14px;
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-secondary);
  background: var(--fill-soft);
  text-decoration: none;
  transition: border-color 0.15s, background 0.15s, color 0.15s;
}
.tab:hover {
  border-color: var(--color-border-hover);
  color: var(--color-text);
}
.tab.active {
  border-color: var(--accent-border);
  background: var(--accent-bg);
  color: var(--color-accent);
}
.center-state {
  display: flex;
  justify-content: center;
  padding: 80px 0;
}
.error-box {
  border-radius: var(--radius-md);
  border: 1px solid color-mix(in srgb, var(--color-error) 20%, transparent);
  background: color-mix(in srgb, var(--color-error) 5%, transparent);
  padding: 24px;
  text-align: center;
  color: var(--color-error);
  font-size: 13px;
}
</style>
