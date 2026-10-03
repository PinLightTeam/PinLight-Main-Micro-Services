<script setup lang="ts">
import type { ServiceIndex } from '@/types'
import { useHealthStore } from '@/stores/health'
import ProtocolBadge from './ProtocolBadge.vue'
import HealthIndicator from './HealthIndicator.vue'

const props = defineProps<{ service: ServiceIndex }>()
const healthStore = useHealthStore()
</script>

<template>
  <router-link :to="{ name: 'service', params: { serviceId: props.service.id } }" class="card">
    <div class="card-header">
      <h3 class="card-title">{{ props.service.name }}</h3>
      <HealthIndicator :status="healthStore.statuses[props.service.id]" />
    </div>
    <p class="card-desc line-clamp-2">{{ props.service.description }}</p>
    <div class="card-footer">
      <div class="card-protocols">
        <ProtocolBadge v-for="protocol in props.service.protocols" :key="protocol" :protocol="protocol" />
      </div>
      <svg class="card-arrow" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
        <path d="M5 12h14M13 6l6 6-6 6" />
      </svg>
    </div>
  </router-link>
</template>

<style scoped>
.card {
  display: block;
  border-radius: var(--radius-lg);
  border: 1px solid var(--color-border);
  background: var(--color-bg-secondary);
  padding: 20px;
  text-decoration: none;
  color: inherit;
  transition: border-color 0.16s, box-shadow 0.16s, transform 0.12s, background 0.16s;
  -webkit-tap-highlight-color: transparent;
}
@media (hover: hover) {
  .card:hover {
    border-color: var(--accent-border);
    box-shadow: var(--shadow-md);
    transform: translateY(-2px);
    text-decoration: none;
  }
  .card:hover .card-arrow {
    opacity: 1;
    transform: translateX(0);
    color: var(--color-accent);
  }
}
.card:active {
  transform: translateY(0) scale(0.995);
}
.card:focus-visible {
  outline: 2px solid var(--color-accent);
  outline-offset: 2px;
}
.card-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 8px;
}
.card-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text);
  margin: 0;
}
.card-desc {
  font-size: 13px;
  color: var(--color-text-secondary);
  margin-bottom: 16px;
  min-height: 2.6em;
}
.card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.card-protocols {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.card-arrow {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
  color: var(--color-text-muted);
  opacity: 0;
  transform: translateX(-4px);
  transition: opacity 0.16s, transform 0.16s, color 0.16s;
}
</style>
