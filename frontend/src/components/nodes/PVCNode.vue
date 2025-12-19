<script setup>
import { Handle, Position } from '@vue-flow/core'

defineProps(['data'])
</script>

<template>
  <div class="pvc-node" :class="{ 'bound': data.status === 'Bound', 'pending': data.status === 'Pending' }">
    <Handle type="target" :position="Position.Top" />
    <div class="header">
      <svg class="icon" fill="currentColor" viewBox="0 0 20 20">
        <path d="M3 12v3c0 1.657 3.134 3 7 3s7-1.343 7-3v-3c0 1.657-3.134 3-7 3s-7-1.343-7-3z"/>
        <path d="M3 7v3c0 1.657 3.134 3 7 3s7-1.343 7-3V7c0 1.657-3.134 3-7 3S3 8.657 3 7z"/>
        <path d="M17 5c0 1.657-3.134 3-7 3S3 6.657 3 5s3.134-3 7-3 7 1.343 7 3z"/>
      </svg>
      <span class="name">{{ data.label }}</span>
    </div>
    <div class="details">
      <div class="row">
        <span class="status" :class="data.status?.toLowerCase()">{{ data.status }}</span>
        <span class="capacity">{{ data.capacity }}</span>
      </div>
      <div v-if="data.storageClass" class="storage-class">{{ data.storageClass }}</div>
    </div>
    <Handle type="source" :position="Position.Bottom" />
  </div>
</template>

<style scoped>
.pvc-node {
  background: #ecfdf5;
  border: 1px solid #6ee7b7;
  padding: 6px 10px;
  border-radius: 6px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
  width: 130px;
  max-width: 130px;
}
.pvc-node.bound { border-color: #10b981; }
.pvc-node.pending { border-color: #fbbf24; background: #fffbeb; }
.header { display: flex; align-items: center; gap: 6px; }
.icon { width: 14px; height: 14px; color: #059669; flex-shrink: 0; }
.name { font-weight: 500; font-size: 11px; color: #065f46; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.details { font-size: 10px; color: #047857; margin-top: 4px; }
.row { display: flex; justify-content: space-between; gap: 8px; }
.status { font-weight: 600; }
.status.bound { color: #059669; }
.status.pending { color: #d97706; }
.storage-class { color: #6b7280; font-style: italic; margin-top: 2px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
</style>

