<script setup>
import { Handle, Position } from '@vue-flow/core'

defineProps(['data'])
</script>

<template>
  <div class="cluster-node">
    <div class="node-content">
      <svg class="icon" viewBox="0 0 24 24" fill="currentColor">
        <path d="M12 2L2 7l10 5 10-5-10-5zM2 17l10 5 10-5M2 12l10 5 10-5"/>
      </svg>
      <span class="label">{{ data.label }}</span>
    </div>
    <Handle type="source" :position="Position.Bottom" />
  </div>
</template>

<style scoped>
.cluster-node {
  background: linear-gradient(to right, #2563eb, #1e40af);
  color: white;
  padding: 16px 24px;
  border-radius: 12px;
  box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1);
  min-width: 200px;
}
.node-content {
  display: flex;
  align-items: center;
  gap: 8px;
}
.icon {
  width: 24px;
  height: 24px;
}
.label {
  font-weight: bold;
  font-size: 18px;
}
</style>

