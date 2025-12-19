<script setup>
import { Handle, Position } from '@vue-flow/core'

defineProps(['data'])
</script>

<template>
  <div class="service-node">
    <Handle type="target" :position="Position.Top" />
    <div class="header">
      <svg class="icon" fill="currentColor" viewBox="0 0 20 20">
        <path fill-rule="evenodd" d="M12.316 3.051a1 1 0 01.633 1.265l-4 12a1 1 0 11-1.898-.632l4-12a1 1 0 011.265-.633zM5.707 6.293a1 1 0 010 1.414L3.414 10l2.293 2.293a1 1 0 11-1.414 1.414l-3-3a1 1 0 010-1.414l3-3a1 1 0 011.414 0zm8.586 0a1 1 0 011.414 0l3 3a1 1 0 010 1.414l-3 3a1 1 0 11-1.414-1.414L16.586 10l-2.293-2.293a1 1 0 010-1.414z" clip-rule="evenodd"/>
      </svg>
      <span class="name">{{ data.label }}</span>
    </div>
    <div class="details">
      <div>{{ data.type }}</div>
      <div v-if="data.clusterIP">{{ data.clusterIP }}</div>
      <div v-if="data.ports?.length">{{ data.ports.join(', ') }}</div>
    </div>
    <Handle type="source" :position="Position.Bottom" />
  </div>
</template>

<style scoped>
.service-node {
  background: #f0fdf4;
  border: 1px solid #86efac;
  padding: 8px 12px;
  border-radius: 6px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
  width: 140px;
  max-width: 140px;
}
.header { display: flex; align-items: center; gap: 8px; margin-bottom: 4px; }
.icon { width: 16px; height: 16px; color: #16a34a; flex-shrink: 0; }
.name { font-weight: 500; font-size: 13px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.details { font-size: 11px; color: #6b7280; overflow: hidden; text-overflow: ellipsis; }
.details div { margin-bottom: 2px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
</style>

