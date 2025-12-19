<script setup>
import { Handle, Position } from '@vue-flow/core'

defineProps(['data'])
</script>

<template>
  <div class="ingress-node">
    <div class="header">
      <svg class="icon" fill="currentColor" viewBox="0 0 20 20">
        <path d="M10.707 2.293a1 1 0 00-1.414 0l-7 7a1 1 0 001.414 1.414L4 10.414V17a1 1 0 001 1h2a1 1 0 001-1v-2a1 1 0 011-1h2a1 1 0 011 1v2a1 1 0 001 1h2a1 1 0 001-1v-6.586l.293.293a1 1 0 001.414-1.414l-7-7z"/>
      </svg>
      <span class="name">{{ data.label }}</span>
    </div>
    <div class="details">
      <div v-if="data.hosts?.length" class="hosts">
        <div v-for="host in data.hosts" :key="host" class="host">{{ host }}</div>
      </div>
    </div>
    <Handle type="source" :position="Position.Bottom" />
  </div>
</template>

<style scoped>
.ingress-node {
  background: #faf5ff;
  border: 2px solid #a855f7;
  padding: 8px 12px;
  border-radius: 6px;
  box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1);
  width: 140px;
  max-width: 140px;
}
.header { display: flex; align-items: center; gap: 8px; margin-bottom: 4px; }
.icon { width: 16px; height: 16px; color: #7c3aed; flex-shrink: 0; }
.name { font-weight: 600; font-size: 13px; color: #6b21a8; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.details { font-size: 10px; color: #7c3aed; overflow: hidden; }
.host {
  background: #e9d5ff;
  padding: 2px 6px;
  border-radius: 4px;
  margin-top: 4px;
  font-family: monospace;
  font-size: 9px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>

