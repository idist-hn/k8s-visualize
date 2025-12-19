<script setup>
defineProps(['data'])
</script>

<template>
  <div class="namespace-container" :style="{ width: data.width + 'px', height: data.height + 'px' }">
    <div class="header drag-handle">
      <svg class="icon" fill="currentColor" viewBox="0 0 20 20">
        <path d="M3 4a1 1 0 011-1h12a1 1 0 011 1v2a1 1 0 01-1 1H4a1 1 0 01-1-1V4z"/>
        <path d="M3 10a1 1 0 011-1h6a1 1 0 011 1v6a1 1 0 01-1 1H4a1 1 0 01-1-1v-6z"/>
      </svg>
      <span class="label">{{ data.label }}</span>
      <span class="status" :class="data.status?.toLowerCase()">{{ data.status }}</span>
    </div>
  </div>
</template>

<style scoped>
.namespace-container {
  background: rgba(250, 245, 255, 0.5);
  border: 2px dashed #c4b5fd;
  border-radius: 12px;
  min-width: 350px;
  min-height: 200px;
}
.header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  background: linear-gradient(135deg, #7c3aed 0%, #a78bfa 100%);
  border-radius: 10px 10px 0 0;
  cursor: grab;
}
.header:active {
  cursor: grabbing;
}
.icon { width: 16px; height: 16px; color: white; }
.label { font-weight: 600; color: white; font-size: 14px; }
.status {
  margin-left: auto;
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 10px;
  background: rgba(255,255,255,0.2);
  color: white;
}
.status.active { background: rgba(34, 197, 94, 0.3); }
</style>

