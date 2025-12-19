<script setup>
import { Handle, Position } from '@vue-flow/core'

defineProps(['data'])
</script>

<template>
  <div class="k8s-node" :class="{ 'node-ready': data.status === 'Ready', 'node-not-ready': data.status !== 'Ready' }">
    <Handle type="target" :position="Position.Top" />
    <div class="header">
      <span class="name">{{ data.label }}</span>
      <span class="role-badge">{{ data.role }}</span>
    </div>
    <div class="details">
      <div class="row">
        <span>Status:</span>
        <span :class="data.status === 'Ready' ? 'status-ready' : 'status-not-ready'">{{ data.status }}</span>
      </div>
      <div class="row">
        <span>CPU:</span>
        <span>{{ data.cpu }}</span>
      </div>
      <div class="row">
        <span>Memory:</span>
        <span>{{ data.memory }}</span>
      </div>
      <div class="row">
        <span>IP:</span>
        <span>{{ data.ip }}</span>
      </div>
    </div>
    <Handle type="source" :position="Position.Bottom" />
  </div>
</template>

<style scoped>
.k8s-node {
  background: white;
  border: 2px solid #ccc;
  padding: 12px 16px;
  border-radius: 8px;
  box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1);
  min-width: 200px;
}
.node-ready { border-color: #4ade80; }
.node-not-ready { border-color: #f87171; }
.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}
.name { font-weight: 600; }
.role-badge {
  font-size: 12px;
  padding: 2px 8px;
  border-radius: 12px;
  background: #e5e7eb;
  color: #374151;
}
.details { font-size: 12px; color: #6b7280; }
.row { display: flex; justify-content: space-between; margin-bottom: 4px; }
.status-ready { color: #16a34a; }
.status-not-ready { color: #dc2626; }
</style>

