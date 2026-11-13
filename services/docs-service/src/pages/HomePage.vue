<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useIntervalFn } from '@vueuse/core'
import { useServicesStore } from '@/stores/services'
import { useHealthStore } from '@/stores/health'
import { HEALTH_CHECK_INTERVAL, PROTOCOL_LABELS } from '@/constants'
import type { Protocol, HealthState } from '@/types'
import ServiceCard from '@/components/common/ServiceCard.vue'

const servicesStore = useServicesStore()
const healthStore = useHealthStore()

const search = ref('')
const protocolFilter = ref<Protocol | null>(null)
const statusFilter = ref<HealthState | 'all'>('all')

const protocols: Protocol[] = ['http', 'kafka', 'grpc', 'socketio']

const filteredServices = computed(() => {
  let result = servicesStore.services
  if (search.value) {
    const q = search.value.toLowerCase()
    result = result.filter(s => s.name.toLowerCase().includes(q) || s.description.toLowerCase().includes(q))
  }
  if (protocolFilter.value) {
    result = result.filter(s => s.protocols.includes(protocolFilter.value!))
  }
  if (statusFilter.value !== 'all') {
    result = result.filter(s => {
      const state = healthStore.statuses[s.id]?.state ?? 'unknown'
      return state === statusFilter.value
    })
  }
  return result
})

onMounted(async () => {
  await servicesStore.load()
  healthStore.checkAll()
})

useIntervalFn(() => healthStore.checkAll(), HEALTH_CHECK_INTERVAL)
</script>

<template>
  <div class="page">
    <div class="filters">
      <div class="search-wrap">
        <svg class="search-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="11" cy="11" r="7" />
          <path d="m21 21-4.3-4.3" />
        </svg>
        <input
          v-model="search"
          type="text"
          placeholder="Поиск по сервисам..."
          class="search-input"
          aria-label="Поиск по сервисам"
        />
        <button v-if="search" class="search-clear" title="Очистить" aria-label="Очистить поиск" @click="search = ''">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 6 6 18M6 6l12 12" /></svg>
        </button>
      </div>
      <div class="filter-row">
        <button
          v-for="proto in protocols"
          :key="proto"
          class="filter-chip"
          :class="{ active: protocolFilter === proto }"
          :style="protocolFilter === proto ? { '--chip': `var(--color-${proto})` } : undefined"
          @click="protocolFilter = protocolFilter === proto ? null : proto"
        >
          <span class="chip-dot" :style="{ background: `var(--color-${proto})` }" />
          {{ PROTOCOL_LABELS[proto] }}
        </button>
        <span class="filter-divider" />
        <button
          v-for="opt in [
            { value: 'all' as const, label: 'Все' },
            { value: 'healthy' as const, label: 'Работающие' },
            { value: 'unhealthy' as const, label: 'Упавшие' },
          ]"
          :key="opt.value"
          class="filter-chip"
          :class="{ active: statusFilter === opt.value }"
          @click="statusFilter = opt.value"
        >
          {{ opt.label }}
        </button>
      </div>
    </div>

    <div v-if="servicesStore.loading" class="center-state">
      <div class="spinner" />
    </div>

    <div v-else-if="servicesStore.error" class="error-box">
      <p>{{ servicesStore.error }}</p>
    </div>

    <div v-else-if="filteredServices.length === 0" class="center-state empty">
      <svg class="empty-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
        <circle cx="11" cy="11" r="7" />
        <path d="m21 21-4.3-4.3" />
      </svg>
      <p class="empty-text">Ничего не найдено</p>
      <button v-if="search || protocolFilter || statusFilter !== 'all'" class="reset-btn" @click="search = ''; protocolFilter = null; statusFilter = 'all'">
        Сбросить фильтры
      </button>
    </div>

    <template v-else>
      <p class="result-count">{{ filteredServices.length }} {{ filteredServices.length === 1 ? 'сервис' : 'сервисов' }}</p>
      <div class="services-grid tk-fade">
        <ServiceCard v-for="service in filteredServices" :key="service.id" :service="service" />
      </div>
    </template>
  </div>
</template>

<style scoped>
.page {
  max-width: 1280px;
  margin: 0 auto;
  padding: 24px 16px;
}
.filters {
  position: sticky;
  top: var(--header-h, 56px);
  z-index: 20;
  margin: -24px -16px 24px;
  padding: 20px 16px 16px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  background: color-mix(in srgb, var(--color-bg) 85%, transparent);
  backdrop-filter: blur(10px);
  border-bottom: 1px solid var(--color-border);
}
.search-wrap {
  position: relative;
  display: flex;
  align-items: center;
}
.search-icon {
  position: absolute;
  left: 14px;
  width: 16px;
  height: 16px;
  color: var(--color-text-muted);
  pointer-events: none;
}
.search-input {
  width: 100%;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
  background: var(--color-bg-secondary);
  padding: 11px 40px 11px 40px;
  font-size: 14px;
  color: var(--color-text);
  outline: none;
  transition: border-color 0.15s, box-shadow 0.15s;
}
.search-input::placeholder {
  color: var(--color-text-muted);
}
.search-input:focus {
  border-color: var(--accent-border);
  box-shadow: 0 0 0 3px var(--accent-bg);
}
.search-clear {
  position: absolute;
  right: 8px;
  display: flex;
  padding: 6px;
  border-radius: var(--radius-sm);
  color: var(--color-text-muted);
  background: none;
  border: 0;
  cursor: pointer;
  transition: color 0.15s, background 0.15s;
}
.search-clear:hover {
  color: var(--color-text);
  background: var(--fill-hover);
}
.search-clear svg {
  width: 15px;
  height: 15px;
}
.filter-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.filter-chip {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  border-radius: var(--radius-full);
  border: 1px solid var(--color-border);
  padding: 5px 13px;
  font-size: 12px;
  font-weight: 500;
  color: var(--color-text-secondary);
  background: var(--fill-soft);
  cursor: pointer;
  transition: border-color 0.15s, background 0.15s, color 0.15s, transform 0.1s;
  -webkit-tap-highlight-color: transparent;
}
.filter-chip:hover {
  border-color: var(--color-border-hover);
  color: var(--color-text);
}
.filter-chip:active {
  transform: scale(0.97);
}
.filter-chip.active {
  --chip: var(--color-accent);
  border-color: color-mix(in srgb, var(--chip) 55%, transparent);
  background: color-mix(in srgb, var(--chip) 14%, transparent);
  color: var(--chip);
}
.chip-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
}
.filter-divider {
  width: 1px;
  align-self: stretch;
  background: var(--color-border);
  margin: 2px 6px;
}
.result-count {
  margin-bottom: 12px;
  font-size: 12px;
  color: var(--color-text-muted);
}
.center-state {
  display: flex;
  justify-content: center;
  padding: 80px 0;
}
.center-state.empty {
  flex-direction: column;
  align-items: center;
  gap: 12px;
}
.empty-icon {
  width: 40px;
  height: 40px;
  color: var(--color-text-muted);
  opacity: 0.5;
}
.reset-btn {
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
  background: var(--fill-soft);
  padding: 7px 14px;
  font-size: 12px;
  font-weight: 500;
  color: var(--color-text-secondary);
  cursor: pointer;
  transition: border-color 0.15s, color 0.15s;
}
.reset-btn:hover {
  border-color: var(--color-border-hover);
  color: var(--color-text);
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
.empty-text {
  color: var(--color-text-muted);
  font-size: 13px;
}
.services-grid {
  display: grid;
  grid-template-columns: repeat(1, 1fr);
  gap: 16px;
}
@media (min-width: 640px) {
  .services-grid { grid-template-columns: repeat(2, 1fr); }
}
@media (min-width: 1024px) {
  .services-grid { grid-template-columns: repeat(3, 1fr); }
}
@media (min-width: 1280px) {
  .services-grid { grid-template-columns: repeat(4, 1fr); }
}
</style>
