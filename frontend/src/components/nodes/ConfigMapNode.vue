<script setup>
import { Handle, Position } from '@vue-flow/core'

defineProps(['data'])
</script>

<template>
  <div class="configmap-node">
    <Handle type="target" :position="Position.Top" />
    <div class="header">
      <svg class="icon" fill="currentColor" viewBox="0 0 20 20">
        <path fill-rule="evenodd" d="M2 5a2 2 0 012-2h12a2 2 0 012 2v10a2 2 0 01-2 2H4a2 2 0 01-2-2V5zm3.293 1.293a1 1 0 011.414 0l3 3a1 1 0 010 1.414l-3 3a1 1 0 01-1.414-1.414L7.586 10 5.293 7.707a1 1 0 010-1.414z" clip-rule="evenodd"/>
      </svg>
      <span class="name">{{ data.label }}</span>
    </div>
    <div class="details">
      <span class="count">{{ data.dataCount }} keys</span>
    </div>
    <Handle type="source" :position="Position.Bottom" />
  </div>
</template>

<style scoped>
.configmap-node {
  background: #fef3c7;
  border: 1px solid #fbbf24;
  padding: 6px 10px;
  border-radius: 6px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
  width: 130px;
  max-width: 130px;
}
.header { display: flex; align-items: center; gap: 6px; }
.icon { width: 14px; height: 14px; color: #d97706; flex-shrink: 0; }
.name { font-weight: 500; font-size: 11px; color: #92400e; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.details { font-size: 10px; color: #b45309; margin-top: 2px; }
</style>

