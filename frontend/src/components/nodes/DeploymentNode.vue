<script setup>
import { Handle, Position } from '@vue-flow/core'

defineProps(['data'])
</script>

<template>
  <div class="deployment-node">
    <Handle type="target" :position="Position.Top" />
    <div class="header">
      <svg class="icon" fill="currentColor" viewBox="0 0 20 20">
        <path fill-rule="evenodd" d="M3 3a1 1 0 000 2v8a2 2 0 002 2h2.586l-1.293 1.293a1 1 0 101.414 1.414L10 15.414l2.293 2.293a1 1 0 001.414-1.414L12.414 15H15a2 2 0 002-2V5a1 1 0 100-2H3z" clip-rule="evenodd"/>
      </svg>
      <span class="name">{{ data.label }}</span>
    </div>
    <div class="status" :class="data.ready === data.replicas ? 'ready' : 'partial'">
      {{ data.ready }}/{{ data.replicas }} ready
    </div>
    <Handle type="source" :position="Position.Bottom" />
  </div>
</template>

<style scoped>
.deployment-node {
  background: #eff6ff;
  border: 1px solid #93c5fd;
  padding: 8px 12px;
  border-radius: 6px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
  width: 140px;
  max-width: 140px;
}
.header { display: flex; align-items: center; gap: 8px; margin-bottom: 4px; }
.icon { width: 16px; height: 16px; color: #2563eb; flex-shrink: 0; }
.name { font-weight: 500; font-size: 13px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.status { font-size: 11px; color: #6b7280; }
.ready { color: #16a34a; }
.partial { color: #ca8a04; }
</style>

