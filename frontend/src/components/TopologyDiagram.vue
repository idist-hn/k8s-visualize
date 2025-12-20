<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { VueFlow, useVueFlow } from '@vue-flow/core'
import { Background } from '@vue-flow/background'
import { Controls } from '@vue-flow/controls'
import { MiniMap } from '@vue-flow/minimap'

import ClusterNode from './nodes/ClusterNode.vue'
import K8sNodeNode from './nodes/K8sNodeNode.vue'
import NamespaceNode from './nodes/NamespaceNode.vue'
import DeploymentNode from './nodes/DeploymentNode.vue'
import ServiceNode from './nodes/ServiceNode.vue'
import IngressNode from './nodes/IngressNode.vue'
import ConfigMapNode from './nodes/ConfigMapNode.vue'
import SecretNode from './nodes/SecretNode.vue'
import PVCNode from './nodes/PVCNode.vue'
import PVNode from './nodes/PVNode.vue'

import { useK8sTopology } from '../composables/useK8sTopology'
import { convertToFlowData, NODE_DIMENSIONS } from '../utils/topologyConverter'

const { topology, loading, error, connected } = useK8sTopology()
const { fitView, getNodes } = useVueFlow()

const nodes = ref([])
const edges = ref([])

// Events panel
const events = ref([])
const eventsLoading = ref(false)
const showEventsPanel = ref(true)

// Fetch events
const fetchEvents = async () => {
  eventsLoading.value = true
  try {
    const response = await fetch('http://localhost:8080/api/events')
    if (response.ok) {
      events.value = await response.json()
    }
  } catch (err) {
    console.error('Failed to fetch events:', err)
  } finally {
    eventsLoading.value = false
  }
}

// Format time ago
const formatTimeAgo = (timestamp) => {
  if (!timestamp) return '-'
  const now = new Date()
  const time = new Date(timestamp)
  const diff = Math.floor((now - time) / 1000)

  if (diff < 60) return `${diff}s ago`
  if (diff < 3600) return `${Math.floor(diff / 60)}m ago`
  if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`
  return `${Math.floor(diff / 86400)}d ago`
}

// Get event type class
const getEventTypeClass = (type) => {
  if (type === 'Warning') return 'event-warning'
  if (type === 'Normal') return 'event-normal'
  return 'event-unknown'
}

// Fetch events on mount and periodically
onMounted(() => {
  fetchEvents()
  setInterval(fetchEvents, 30000) // Refresh every 30s
})

// Selected node for detail panel
const selectedNode = ref(null)
const resourceDetail = ref(null)
const detailLoading = ref(false)
const detailError = ref(null)

// Handle node click - fetch detail from API
const onNodeClick = async ({ node }) => {
  // Don't fetch for cluster type
  if (node.type === 'cluster') {
    selectedNode.value = node
    resourceDetail.value = { kind: 'Cluster', name: node.data?.label || 'Kubernetes Cluster' }
    return
  }

  selectedNode.value = node
  detailLoading.value = true
  detailError.value = null
  resourceDetail.value = null

  try {
    const params = new URLSearchParams({ name: node.data?.label || node.id })
    if (node.data?.namespace) {
      params.append('namespace', node.data.namespace)
    }

    const response = await fetch(`http://localhost:8080/api/resource/${node.type}?${params}`)
    if (!response.ok) {
      throw new Error(`Failed to fetch: ${response.statusText}`)
    }
    resourceDetail.value = await response.json()
  } catch (err) {
    detailError.value = err.message
  } finally {
    detailLoading.value = false
  }
}

// Close detail panel
const closeDetail = () => {
  selectedNode.value = null
  resourceDetail.value = null
  detailError.value = null
}

// Get type label for display
const getTypeLabel = (type) => {
  const labels = {
    cluster: 'Cluster',
    k8sNode: 'Node',
    namespace: 'Namespace',
    deployment: 'Deployment',
    service: 'Service',
    ingress: 'Ingress',
    configmap: 'ConfigMap',
    secret: 'Secret',
    pvc: 'PersistentVolumeClaim',
    pv: 'PersistentVolume',
  }
  return labels[type] || type
}

// Get type color
const getTypeColor = (type) => {
  const colors = {
    cluster: '#3b82f6',
    k8sNode: '#6b7280',
    namespace: '#8b5cf6',
    deployment: '#2563eb',
    service: '#16a34a',
    ingress: '#7c3aed',
    configmap: '#d97706',
    secret: '#db2777',
    pvc: '#059669',
    pv: '#0284c7',
  }
  return colors[type] || '#6b7280'
}

// Format value for display
const formatValue = (value) => {
  if (value === null || value === undefined) return '-'
  if (typeof value === 'object') {
    return JSON.stringify(value, null, 2)
  }
  return String(value)
}

// Check if value is object
const isObject = (value) => {
  return value !== null && typeof value === 'object'
}

// Custom node types
const nodeTypes = {
  cluster: ClusterNode,
  k8sNode: K8sNodeNode,
  namespace: NamespaceNode,
  deployment: DeploymentNode,
  service: ServiceNode,
  ingress: IngressNode,
  configmap: ConfigMapNode,
  secret: SecretNode,
  pvc: PVCNode,
  pv: PVNode,
}

// Filter options
const filterOptions = [
  { key: 'cluster', label: 'Cluster', color: '#3b82f6' },
  { key: 'k8sNode', label: 'Nodes', color: '#6b7280' },
  { key: 'namespace', label: 'Namespaces', color: '#8b5cf6' },
  { key: 'service', label: 'Services', color: '#16a34a' },
  { key: 'ingress', label: 'Ingresses', color: '#7c3aed' },
  { key: 'deployment', label: 'Deployments', color: '#2563eb' },
  { key: 'configmap', label: 'ConfigMaps', color: '#d97706' },
  { key: 'secret', label: 'Secrets', color: '#db2777' },
  { key: 'pvc', label: 'PVCs', color: '#059669' },
  { key: 'pv', label: 'PVs', color: '#0284c7' },
]

// Active filters (all enabled by default)
const activeFilters = ref(filterOptions.map(f => f.key))

// Toggle filter
const toggleFilter = (key) => {
  const idx = activeFilters.value.indexOf(key)
  if (idx > -1) {
    activeFilters.value.splice(idx, 1)
  } else {
    activeFilters.value.push(key)
  }
}

// Select/Deselect all
const selectAllFilters = () => {
  activeFilters.value = filterOptions.map(f => f.key)
}
const clearAllFilters = () => {
  activeFilters.value = []
}

// Show filter panel
const showFilterPanel = ref(false)

// Track if initial load done
const initialLoadDone = ref(false)

// ============ Node Overlap Prevention ============
// Get node dimensions based on type
const getNodeDimensions = (type) => {
  return NODE_DIMENSIONS[type] || { width: 140, height: 60 }
}

// Check if two rectangles overlap
const rectsOverlap = (rect1, rect2, padding = 10) => {
  return !(
    rect1.x + rect1.width + padding < rect2.x ||
    rect2.x + rect2.width + padding < rect1.x ||
    rect1.y + rect1.height + padding < rect2.y ||
    rect2.y + rect2.height + padding < rect1.y
  )
}

// Handle node drag end - prevent overlap
const onNodeDragStop = ({ node }) => {
  const allNodes = getNodes.value
  const dims = getNodeDimensions(node.type)
  const nodeRect = {
    x: node.position.x,
    y: node.position.y,
    width: dims.width,
    height: dims.height
  }

  // Find overlapping nodes (excluding the dragged node and parent nodes)
  const overlappingNodes = allNodes.filter(n => {
    if (n.id === node.id) return false
    if (n.id === node.parentNode) return false // Skip parent
    if (n.type === 'namespace' && node.parentNode === n.id) return false // Skip if inside this namespace

    const nDims = getNodeDimensions(n.type)
    const nRect = {
      x: n.position.x,
      y: n.position.y,
      width: nDims.width,
      height: nDims.height
    }
    return rectsOverlap(nodeRect, nRect)
  })

  // If overlapping, push the node away
  if (overlappingNodes.length > 0) {
    let newX = node.position.x
    let newY = node.position.y

    // Find a non-overlapping position
    let attempts = 0
    const maxAttempts = 20
    const step = 20

    while (attempts < maxAttempts) {
      const testRect = { x: newX, y: newY, width: dims.width, height: dims.height }
      const stillOverlapping = allNodes.some(n => {
        if (n.id === node.id) return false
        if (n.id === node.parentNode) return false
        if (n.type === 'namespace' && node.parentNode === n.id) return false

        const nDims = getNodeDimensions(n.type)
        const nRect = { x: n.position.x, y: n.position.y, width: nDims.width, height: nDims.height }
        return rectsOverlap(testRect, nRect)
      })

      if (!stillOverlapping) break

      // Try moving in different directions
      if (attempts % 4 === 0) newX += step
      else if (attempts % 4 === 1) newX -= step
      else if (attempts % 4 === 2) newY += step
      else newY -= step

      attempts++
    }

    // Update node position
    const nodeIdx = nodes.value.findIndex(n => n.id === node.id)
    if (nodeIdx !== -1) {
      nodes.value[nodeIdx].position = { x: newX, y: newY }
    }
  }
}

// Store all nodes/edges from topology
const allNodes = ref([])
const allEdges = ref([])

// Watch for topology changes and update diagram
watch(topology, (newTopology) => {
  if (newTopology) {
    const flowData = convertToFlowData(newTopology)
    allNodes.value = flowData.nodes
    allEdges.value = flowData.edges

    // Only fitView on first load
    if (!initialLoadDone.value) {
      setTimeout(() => {
        fitView({ padding: 0.2 })
        initialLoadDone.value = true
      }, 100)
    }
  }
}, { immediate: true })

// Filtered nodes based on active filters
watch([allNodes, activeFilters], () => {
  // Filter nodes by type
  const filteredNodes = allNodes.value.filter(node => {
    // Always show namespace if any of its children are visible
    if (node.type === 'namespace') {
      // Check if namespace has any visible children
      const childTypes = ['service', 'ingress', 'deployment', 'configmap', 'secret', 'pvc']
      const hasVisibleChildren = childTypes.some(t => activeFilters.value.includes(t))
      return activeFilters.value.includes('namespace') || hasVisibleChildren
    }
    return activeFilters.value.includes(node.type)
  })

  // Get visible node IDs
  const visibleNodeIds = new Set(filteredNodes.map(n => n.id))

  // Filter edges - only show if both source and target are visible
  const filteredEdges = allEdges.value.filter(edge => {
    return visibleNodeIds.has(edge.source) && visibleNodeIds.has(edge.target)
  })

  nodes.value = filteredNodes
  edges.value = filteredEdges
}, { immediate: true, deep: true })

// Stats computed from topology
const stats = computed(() => {
  if (!topology.value) return null
  return {
    nodes: topology.value.nodes?.length || 0,
    namespaces: topology.value.namespaces?.length || 0,
    pods: topology.value.pods?.length || 0,
    deployments: topology.value.deployments?.length || 0,
    services: topology.value.services?.length || 0,
    ingresses: topology.value.ingresses?.length || 0,
    statefulSets: topology.value.statefulSets?.length || 0,
    daemonSets: topology.value.daemonSets?.length || 0,
    configMaps: topology.value.configMaps?.length || 0,
    secrets: topology.value.secrets?.length || 0,
    pvs: topology.value.pvs?.length || 0,
    pvcs: topology.value.pvcs?.length || 0,
  }
})
</script>

<template>
  <div class="container">
    <!-- Header -->
    <header class="header">
      <div class="header-left">
        <svg class="logo" viewBox="0 0 24 24" fill="currentColor">
          <path d="M12 2L2 7l10 5 10-5-10-5zM2 17l10 5 10-5M2 12l10 5 10-5"/>
        </svg>
        <h1 class="title">K8s Cluster Visualizer</h1>
      </div>
      <div class="header-right">
        <span class="status" :class="connected ? 'connected' : 'disconnected'">
          <span class="status-dot" :class="connected ? 'dot-connected' : 'dot-disconnected'"></span>
          {{ connected ? 'Connected' : 'Disconnected' }}
        </span>
      </div>
    </header>

    <!-- Stats Bar with Filter -->
    <div class="stats-filter-bar">
      <div v-if="stats" class="stats-section">
        <div class="stat-item"><span class="stat-label">Nodes:</span> {{ stats.nodes }}</div>
        <div class="stat-item"><span class="stat-label">Namespaces:</span> {{ stats.namespaces }}</div>
        <div class="stat-item"><span class="stat-label">Pods:</span> {{ stats.pods }}</div>
        <div class="stat-item"><span class="stat-label">Deployments:</span> {{ stats.deployments }}</div>
        <div class="stat-item"><span class="stat-label">Services:</span> {{ stats.services }}</div>
        <div class="stat-item"><span class="stat-label">Ingresses:</span> {{ stats.ingresses }}</div>
        <div class="stat-item"><span class="stat-label">ConfigMaps:</span> {{ stats.configMaps }}</div>
        <div class="stat-item"><span class="stat-label">Secrets:</span> {{ stats.secrets }}</div>
        <div class="stat-item"><span class="stat-label">PVCs:</span> {{ stats.pvcs }}</div>
        <div class="stat-item"><span class="stat-label">PVs:</span> {{ stats.pvs }}</div>
      </div>

      <div class="filter-section">
        <button class="filter-toggle-btn" @click="showFilterPanel = !showFilterPanel">
          <svg class="filter-icon" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 4a1 1 0 011-1h16a1 1 0 011 1v2.586a1 1 0 01-.293.707l-6.414 6.414a1 1 0 00-.293.707V17l-4 4v-6.586a1 1 0 00-.293-.707L3.293 7.293A1 1 0 013 6.586V4z"/>
          </svg>
          Filter
          <span class="filter-count">{{ activeFilters.length }}/{{ filterOptions.length }}</span>
        </button>

        <!-- Filter Dropdown -->
        <div v-if="showFilterPanel" class="filter-dropdown">
          <div class="filter-header">
            <span class="filter-title">Show/Hide Resources</span>
            <div class="filter-actions">
              <button class="filter-action-btn" @click="selectAllFilters">All</button>
              <button class="filter-action-btn" @click="clearAllFilters">None</button>
            </div>
          </div>
          <div class="filter-options">
            <label
              v-for="opt in filterOptions"
              :key="opt.key"
              class="filter-option"
              :class="{ active: activeFilters.includes(opt.key) }"
            >
              <input
                type="checkbox"
                :checked="activeFilters.includes(opt.key)"
                @change="toggleFilter(opt.key)"
              />
              <span class="filter-color" :style="{ background: opt.color }"></span>
              <span class="filter-label">{{ opt.label }}</span>
            </label>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="main-wrapper">
      <!-- Events Toggle Button (when collapsed) -->
      <button
        v-if="!showEventsPanel"
        class="events-toggle-floating"
        @click="showEventsPanel = true"
        title="Show Events"
      >
        <span class="events-toggle-icon">📋</span>
        <span class="events-toggle-badge">{{ events.length }}</span>
      </button>

      <!-- Events Panel - Left Side -->
      <div v-if="showEventsPanel" class="events-panel">
        <div class="events-header">
          <h3 class="events-title">
            <span class="events-icon">📋</span>
            <span>Events</span>
            <span class="events-count">{{ events.length }}</span>
          </h3>
          <button class="toggle-btn" @click="showEventsPanel = false" title="Hide Events">
            ✕
          </button>
        </div>
        <div class="events-content">
          <div v-if="eventsLoading && events.length === 0" class="events-loading">
            <div class="spinner-small"></div>
            <span>Loading events...</span>
          </div>
          <div v-else-if="events.length === 0" class="events-empty">
            No events found
          </div>
          <div v-else class="events-list">
            <div
              v-for="event in events"
              :key="event.name"
              class="event-item"
              :class="getEventTypeClass(event.type)"
            >
              <div class="event-header">
                <span class="event-type-badge" :class="getEventTypeClass(event.type)">
                  {{ event.type }}
                </span>
                <span class="event-time">{{ formatTimeAgo(event.lastTime) }}</span>
              </div>
              <div class="event-reason">{{ event.reason }}</div>
              <div class="event-object">
                <span class="event-object-kind">{{ event.object?.kind }}</span>
                <span class="event-object-name">{{ event.object?.name }}</span>
              </div>
              <div class="event-message">{{ event.message }}</div>
              <div v-if="event.count > 1" class="event-count">
                × {{ event.count }} times
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Diagram Area -->
      <div class="diagram-area" :class="{ 'with-detail': selectedNode, 'with-events': showEventsPanel }">
        <!-- Loading State -->
        <div v-if="loading" class="overlay">
          <div class="loading-container">
            <div class="spinner"></div>
            <span class="loading-text">Loading cluster topology...</span>
          </div>
        </div>

        <!-- Error State -->
        <div v-else-if="error" class="overlay">
          <div class="error-container">
            <div class="error-title">⚠️ Connection Error</div>
            <p class="error-message">{{ error }}</p>
            <p class="error-hint">Make sure the backend server is running on port 8080</p>
          </div>
        </div>

        <!-- Flow Diagram -->
        <VueFlow
          v-model:nodes="nodes"
          v-model:edges="edges"
          :node-types="nodeTypes"
          :default-viewport="{ zoom: 0.8, x: 0, y: 0 }"
          :min-zoom="0.2"
          :max-zoom="2"
          fit-view-on-init
          class="flow-diagram"
          @node-click="onNodeClick"
          @node-drag-stop="onNodeDragStop"
        >
          <Background />
          <Controls />
          <MiniMap />
        </VueFlow>
      </div>

      <!-- Detail Panel - Side Panel -->
      <div v-if="selectedNode" class="detail-panel">
        <div class="detail-header">
          <div class="detail-type" :style="{ background: getTypeColor(selectedNode.type) }">
            {{ getTypeLabel(selectedNode.type) }}
          </div>
          <button class="close-btn" @click="closeDetail">✕</button>
        </div>
        <div class="detail-name">{{ selectedNode.data?.label || selectedNode.id }}</div>

        <div class="detail-content">
          <!-- Loading state -->
          <div v-if="detailLoading" class="detail-loading">
            <div class="spinner-small"></div>
            <span>Loading details...</span>
          </div>

          <!-- Error state -->
          <div v-else-if="detailError" class="detail-error">
            <span>⚠️ {{ detailError }}</span>
          </div>

          <!-- Detail data from API -->
          <template v-else-if="resourceDetail">
            <!-- Metadata Section -->
            <div class="detail-section">
              <div class="section-title">Metadata</div>
              <div v-if="resourceDetail.namespace" class="detail-row">
                <span class="detail-label">Namespace</span>
                <span class="detail-value">{{ resourceDetail.namespace }}</span>
              </div>
              <div v-if="resourceDetail.creationTimestamp" class="detail-row">
                <span class="detail-label">Created</span>
                <span class="detail-value">{{ new Date(resourceDetail.creationTimestamp).toLocaleString() }}</span>
              </div>
            </div>

            <!-- Labels Section -->
            <div v-if="resourceDetail.labels && Object.keys(resourceDetail.labels).length" class="detail-section">
              <div class="section-title">Labels</div>
              <div v-for="(v, k) in resourceDetail.labels" :key="k" class="label-item">
                <span class="label-key">{{ k }}</span>
                <span class="label-val">{{ v }}</span>
              </div>
            </div>

            <!-- Annotations Section -->
            <div v-if="resourceDetail.annotations && Object.keys(resourceDetail.annotations).length" class="detail-section">
              <div class="section-title">Annotations</div>
              <div v-for="(v, k) in resourceDetail.annotations" :key="k" class="annotation-item">
                <div class="annotation-key">{{ k }}</div>
                <div class="annotation-val">{{ v }}</div>
              </div>
            </div>

            <!-- Spec Section -->
            <div v-if="resourceDetail.spec" class="detail-section">
              <div class="section-title">Spec</div>
              <pre class="spec-data">{{ JSON.stringify(resourceDetail.spec, null, 2) }}</pre>
            </div>

            <!-- Status Section -->
            <div v-if="resourceDetail.status" class="detail-section">
              <div class="section-title">Status</div>
              <pre class="status-data">{{ JSON.stringify(resourceDetail.status, null, 2) }}</pre>
            </div>

            <!-- Data Section (for ConfigMap) -->
            <div v-if="resourceDetail.data && Object.keys(resourceDetail.data).length" class="detail-section">
              <div class="section-title">Data</div>
              <div v-for="(v, k) in resourceDetail.data" :key="k" class="data-item">
                <div class="data-key">{{ k }}</div>
                <pre class="data-val">{{ v }}</pre>
              </div>
            </div>

            <!-- Data Keys Section (for Secret) -->
            <div v-if="resourceDetail.dataKeys && resourceDetail.dataKeys.length" class="detail-section">
              <div class="section-title">Data Keys</div>
              <div v-for="key in resourceDetail.dataKeys" :key="key" class="secret-key">{{ key }}</div>
            </div>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>

<style>
@import '@vue-flow/core/dist/style.css';
@import '@vue-flow/core/dist/theme-default.css';
@import '@vue-flow/controls/dist/style.css';
@import '@vue-flow/minimap/dist/style.css';
</style>

<style scoped>
.container {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  background: #f3f4f6;
}
.header {
  background: white;
  box-shadow: 0 1px 2px rgba(0,0,0,0.05);
  padding: 16px 24px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.header-left { display: flex; align-items: center; gap: 12px; }
.logo { width: 32px; height: 32px; color: #2563eb; }
.title { font-size: 20px; font-weight: bold; color: #1f2937; }
.header-right { display: flex; align-items: center; gap: 16px; }
.status { display: flex; align-items: center; gap: 4px; font-size: 14px; }
.connected { color: #16a34a; }
.disconnected { color: #dc2626; }
.status-dot { width: 8px; height: 8px; border-radius: 50%; }
.dot-connected { background: #22c55e; }
.dot-disconnected { background: #ef4444; }
/* Stats and Filter Bar */
.stats-filter-bar {
  background: white;
  border-bottom: 1px solid #e5e7eb;
  padding: 8px 24px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
}
.stats-section {
  display: flex;
  gap: 24px;
  font-size: 14px;
  overflow-x: auto;
  flex: 1;
}
.stat-item { white-space: nowrap; color: #4b5563; }
.stat-label { font-weight: 600; }

/* Filter Section */
.filter-section {
  position: relative;
  flex-shrink: 0;
}
.filter-toggle-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  background: #f3f4f6;
  border: 1px solid #d1d5db;
  border-radius: 6px;
  font-size: 13px;
  color: #4b5563;
  cursor: pointer;
  transition: all 0.15s;
}
.filter-toggle-btn:hover {
  background: #e5e7eb;
  border-color: #9ca3af;
}
.filter-icon {
  width: 16px;
  height: 16px;
}
.filter-count {
  background: #2563eb;
  color: white;
  font-size: 11px;
  padding: 1px 6px;
  border-radius: 10px;
  font-weight: 600;
}
.filter-dropdown {
  position: absolute;
  top: calc(100% + 8px);
  right: 0;
  width: 280px;
  background: white;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.15);
  z-index: 200;
  overflow: hidden;
}
.filter-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  border-bottom: 1px solid #e5e7eb;
  background: #f9fafb;
}
.filter-title {
  font-size: 13px;
  font-weight: 600;
  color: #374151;
}
.filter-actions {
  display: flex;
  gap: 8px;
}
.filter-action-btn {
  padding: 4px 10px;
  font-size: 11px;
  background: white;
  border: 1px solid #d1d5db;
  border-radius: 4px;
  cursor: pointer;
  color: #4b5563;
  transition: all 0.15s;
}
.filter-action-btn:hover {
  background: #2563eb;
  border-color: #2563eb;
  color: white;
}
.filter-options {
  padding: 8px;
  max-height: 300px;
  overflow-y: auto;
}
.filter-option {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
  border-radius: 6px;
  cursor: pointer;
  transition: background 0.15s;
}
.filter-option:hover {
  background: #f3f4f6;
}
.filter-option.active {
  background: #eff6ff;
}
.filter-option input {
  width: 16px;
  height: 16px;
  cursor: pointer;
}
.filter-color {
  width: 12px;
  height: 12px;
  border-radius: 3px;
  flex-shrink: 0;
}
.filter-label {
  font-size: 13px;
  color: #374151;
}

/* Main Wrapper - Flexbox layout for diagram and detail panel */
.main-wrapper {
  flex: 1;
  display: flex;
  overflow: hidden;
}

/* Events Toggle Floating Button */
.events-toggle-floating {
  position: absolute;
  left: 12px;
  top: 70px;
  z-index: 100;
  display: flex;
  align-items: center;
  gap: 6px;
  background: white;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  padding: 8px 12px;
  cursor: pointer;
  box-shadow: 0 2px 8px rgba(0,0,0,0.1);
  transition: all 0.2s ease;
}
.events-toggle-floating:hover {
  background: #f3f4f6;
  box-shadow: 0 4px 12px rgba(0,0,0,0.15);
}
.events-toggle-icon {
  font-size: 18px;
}
.events-toggle-badge {
  background: #3b82f6;
  color: white;
  font-size: 11px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 10px;
}

/* Events Panel - Left Side */
.events-panel {
  width: 320px;
  min-width: 320px;
  background: white;
  border-right: 1px solid #e5e7eb;
  display: flex;
  flex-direction: column;
}
.events-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  border-bottom: 1px solid #e5e7eb;
  background: #f9fafb;
}
.events-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  font-weight: 600;
  color: #374151;
  margin: 0;
}
.events-icon {
  font-size: 16px;
}
.events-count {
  background: #3b82f6;
  color: white;
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 10px;
}
.toggle-btn {
  background: none;
  border: none;
  font-size: 16px;
  color: #9ca3af;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 4px;
}
.toggle-btn:hover {
  background: #fee2e2;
  color: #ef4444;
}
.events-content {
  flex: 1;
  overflow-y: auto;
}
.events-loading, .events-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 24px;
  color: #6b7280;
  font-size: 13px;
}
.events-list {
  padding: 8px;
}
.event-item {
  padding: 12px;
  margin-bottom: 8px;
  border-radius: 8px;
  background: #f9fafb;
  border-left: 3px solid #9ca3af;
}
.event-item.event-warning {
  border-left-color: #f59e0b;
  background: #fffbeb;
}
.event-item.event-normal {
  border-left-color: #22c55e;
  background: #f0fdf4;
}
.event-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 6px;
}
.event-type-badge {
  font-size: 10px;
  font-weight: 600;
  padding: 2px 6px;
  border-radius: 4px;
  text-transform: uppercase;
}
.event-type-badge.event-warning {
  background: #fef3c7;
  color: #b45309;
}
.event-type-badge.event-normal {
  background: #dcfce7;
  color: #15803d;
}
.event-time {
  font-size: 11px;
  color: #9ca3af;
}
.event-reason {
  font-size: 12px;
  font-weight: 600;
  color: #374151;
  margin-bottom: 4px;
}
.event-object {
  font-size: 11px;
  color: #6b7280;
  margin-bottom: 6px;
}
.event-object-kind {
  background: #e5e7eb;
  padding: 1px 6px;
  border-radius: 3px;
  margin-right: 6px;
}
.event-object-name {
  font-family: monospace;
}
.event-message {
  font-size: 11px;
  color: #4b5563;
  line-height: 1.4;
  word-break: break-word;
}
.event-count {
  font-size: 10px;
  color: #9ca3af;
  margin-top: 6px;
  font-style: italic;
}

/* Diagram Area */
.diagram-area {
  flex: 1;
  position: relative;
  transition: flex 0.3s ease;
}
.diagram-area.with-detail {
  flex: 1;
}
.diagram-area.with-events {
  /* Diagram shrinks when events panel is shown */
}

.overlay {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(255,255,255,0.8);
  z-index: 10;
}
.loading-container { display: flex; flex-direction: column; align-items: center; gap: 12px; }
.spinner {
  width: 40px;
  height: 40px;
  border: 4px solid #2563eb;
  border-top-color: transparent;
  border-radius: 50%;
  animation: spin 1s linear infinite;
}
.spinner-small {
  width: 20px;
  height: 20px;
  border: 3px solid #2563eb;
  border-top-color: transparent;
  border-radius: 50%;
  animation: spin 1s linear infinite;
}
@keyframes spin { to { transform: rotate(360deg); } }
.loading-text { color: #4b5563; }
.error-container { text-align: center; }
.error-title { color: #ef4444; font-size: 18px; margin-bottom: 8px; }
.error-message { color: #4b5563; }
.error-hint { font-size: 14px; color: #6b7280; margin-top: 8px; }
.flow-diagram {
  width: 100%;
  height: 100%;
  background: #f9fafb;
}

/* Detail Panel - Side Panel */
.detail-panel {
  width: 420px;
  min-width: 420px;
  background: white;
  border-left: 1px solid #e5e7eb;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.detail-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px;
  border-bottom: 1px solid #e5e7eb;
  background: #f9fafb;
  flex-shrink: 0;
}
.detail-type {
  color: white;
  font-size: 11px;
  font-weight: 600;
  padding: 4px 12px;
  border-radius: 12px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}
.close-btn {
  background: none;
  border: none;
  font-size: 20px;
  color: #9ca3af;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 4px;
  transition: all 0.15s;
}
.close-btn:hover {
  background: #f3f4f6;
  color: #4b5563;
}
.detail-name {
  font-size: 16px;
  font-weight: 600;
  color: #1f2937;
  padding: 16px 20px;
  border-bottom: 1px solid #e5e7eb;
  word-break: break-all;
  flex-shrink: 0;
}
.detail-content {
  flex: 1;
  overflow-y: auto;
  padding: 16px 20px;
}
.detail-loading {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 20px;
  color: #6b7280;
}
.detail-error {
  padding: 16px;
  background: #fef2f2;
  color: #dc2626;
  border-radius: 8px;
  font-size: 13px;
}
.detail-row {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  padding: 8px 0;
  border-bottom: 1px solid #f3f4f6;
}
.detail-label {
  font-size: 13px;
  color: #6b7280;
  flex-shrink: 0;
}
.detail-value {
  font-size: 13px;
  color: #1f2937;
  font-weight: 500;
  text-align: right;
  word-break: break-all;
}
.detail-value.mono {
  font-family: monospace;
  font-size: 12px;
}
.detail-value.ready, .detail-value.bound { color: #16a34a; }
.detail-value.pending { color: #d97706; }
.detail-value.available { color: #22c55e; }
.detail-value.released { color: #f59e0b; }
.detail-section {
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid #e5e7eb;
}
.detail-section:first-child {
  margin-top: 0;
  padding-top: 0;
  border-top: none;
}
.section-title {
  font-size: 11px;
  font-weight: 600;
  color: #9ca3af;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  margin-bottom: 12px;
}
.label-item {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 11px;
  margin-bottom: 6px;
  align-items: center;
}
.label-key {
  background: #dbeafe;
  padding: 3px 8px;
  border-radius: 4px;
  color: #1e40af;
  font-family: monospace;
  word-break: break-all;
}
.label-val {
  color: #374151;
  word-break: break-all;
}
.annotation-item {
  margin-bottom: 12px;
  font-size: 11px;
}
.annotation-key {
  color: #6b7280;
  font-family: monospace;
  margin-bottom: 4px;
  word-break: break-all;
}
.annotation-val {
  color: #374151;
  background: #f9fafb;
  padding: 6px 10px;
  border-radius: 4px;
  font-family: monospace;
  word-break: break-all;
  white-space: pre-wrap;
}
.spec-data, .status-data {
  background: #1e293b;
  color: #e2e8f0;
  padding: 12px;
  border-radius: 8px;
  font-size: 11px;
  font-family: monospace;
  overflow-x: auto;
  max-height: 300px;
  margin: 0;
  white-space: pre-wrap;
  word-break: break-all;
}
.data-item {
  margin-bottom: 12px;
}
.data-key {
  font-size: 12px;
  font-weight: 600;
  color: #374151;
  margin-bottom: 4px;
}
.data-val {
  background: #f9fafb;
  border: 1px solid #e5e7eb;
  padding: 8px 12px;
  border-radius: 6px;
  font-size: 11px;
  font-family: monospace;
  overflow-x: auto;
  max-height: 200px;
  margin: 0;
  white-space: pre-wrap;
  word-break: break-all;
}
.secret-key {
  display: inline-block;
  background: #fce7f3;
  color: #9d174d;
  padding: 4px 10px;
  border-radius: 4px;
  font-size: 12px;
  font-family: monospace;
  margin: 0 8px 8px 0;
}
.host-item {
  background: #e9d5ff;
  padding: 4px 8px;
  border-radius: 4px;
  font-family: monospace;
  font-size: 12px;
  color: #6b21a8;
  margin-bottom: 4px;
}
</style>

