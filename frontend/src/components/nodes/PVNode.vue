<script setup>
import { Handle, Position } from '@vue-flow/core'

defineProps(['data'])
</script>

<template>
  <div class="pv-node" :class="data.status?.toLowerCase()">
    <Handle type="target" :position="Position.Top" />
    <div class="header">
      <svg class="icon" fill="currentColor" viewBox="0 0 20 20">
        <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM4.332 8.027a6.012 6.012 0 011.912-2.706C6.512 5.73 6.974 6 7.5 6A1.5 1.5 0 019 7.5V8a2 2 0 004 0 2 2 0 011.523-1.943A5.977 5.977 0 0116 10c0 .34-.028.675-.083 1H15a2 2 0 00-2 2v2.197A5.973 5.973 0 0110 16v-2a2 2 0 00-2-2 2 2 0 01-2-2 2 2 0 00-1.668-1.973z" clip-rule="evenodd"/>
      </svg>
      <span class="name">{{ data.label }}</span>
    </div>
    <div class="details">
      <div class="row">
        <span class="status">{{ data.status }}</span>
        <span class="capacity">{{ data.capacity }}</span>
      </div>
      <div v-if="data.storageClass" class="storage-class">{{ data.storageClass }}</div>
      <div v-if="data.accessModes?.length" class="access-modes">
        {{ data.accessModes.join(', ') }}
      </div>
    </div>
    <Handle type="source" :position="Position.Bottom" />
  </div>
</template>

<style scoped>
.pv-node {
  background: #f0f9ff;
  border: 1px solid #7dd3fc;
  padding: 6px 10px;
  border-radius: 6px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
  width: 130px;
  max-width: 130px;
}
.pv-node.available { border-color: #22c55e; }
.pv-node.bound { border-color: #3b82f6; }
.pv-node.released { border-color: #f59e0b; }
.header { display: flex; align-items: center; gap: 6px; }
.icon { width: 14px; height: 14px; color: #0284c7; flex-shrink: 0; }
.name { font-weight: 500; font-size: 11px; color: #0c4a6e; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.details { font-size: 10px; color: #0369a1; margin-top: 4px; }
.row { display: flex; justify-content: space-between; gap: 8px; }
.status { font-weight: 600; }
.storage-class { color: #6b7280; font-style: italic; margin-top: 2px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.access-modes { color: #64748b; font-size: 9px; margin-top: 2px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
</style>

