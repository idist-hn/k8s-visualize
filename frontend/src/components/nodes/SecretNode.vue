<script setup>
import { Handle, Position } from '@vue-flow/core'

defineProps(['data'])
</script>

<template>
  <div class="secret-node">
    <Handle type="target" :position="Position.Top" />
    <div class="header">
      <svg class="icon" fill="currentColor" viewBox="0 0 20 20">
        <path fill-rule="evenodd" d="M5 9V7a5 5 0 0110 0v2a2 2 0 012 2v5a2 2 0 01-2 2H5a2 2 0 01-2-2v-5a2 2 0 012-2zm8-2v2H7V7a3 3 0 016 0z" clip-rule="evenodd"/>
      </svg>
      <span class="name">{{ data.label }}</span>
    </div>
    <div class="details">
      <span class="type">{{ data.secretType }}</span>
      <span class="count">{{ data.dataCount }} keys</span>
    </div>
    <Handle type="source" :position="Position.Bottom" />
  </div>
</template>

<style scoped>
.secret-node {
  background: #fce7f3;
  border: 1px solid #f472b6;
  padding: 6px 10px;
  border-radius: 6px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
  width: 130px;
  max-width: 130px;
}
.header { display: flex; align-items: center; gap: 6px; }
.icon { width: 14px; height: 14px; color: #db2777; flex-shrink: 0; }
.name { font-weight: 500; font-size: 11px; color: #9d174d; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.details { font-size: 10px; color: #be185d; margin-top: 2px; display: flex; gap: 8px; overflow: hidden; }
</style>

