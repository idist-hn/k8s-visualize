// Helper function to check if selector matches labels
function selectorMatchesLabels(selector, labels) {
  if (!selector || !labels) return false
  for (const [key, value] of Object.entries(selector)) {
    if (labels[key] !== value) return false
  }
  return true
}

// Layout constants
const LAYER_GAP = 95
const ITEM_WIDTH = 160  // Node width (140px) + minimum gap (20px)
const ITEM_GAP = 25     // Additional gap between items
const NS_PADDING = 25
const NS_HEADER_HEIGHT = 45
const MAX_ITEMS_PER_ROW = 6  // Maximum items per row before wrapping
const ROW_HEIGHT = 70       // Height of each row within a section

// Convert K8s topology data to Vue Flow nodes and edges
export function convertToFlowData(topology) {
  if (!topology) return { nodes: [], edges: [] }

  const nodes = []
  const edges = []
  const edgeSet = new Set()

  // Filter namespaces (skip system namespaces)
  const userNamespaces = (topology.namespaces || []).filter(
    ns => !['kube-system', 'kube-public', 'kube-node-lease'].includes(ns.name)
  )

  // Helper function to calculate rows needed
  const calcRows = (count) => Math.ceil(count / MAX_ITEMS_PER_ROW)
  const calcRowHeight = (count) => calcRows(count) * ROW_HEIGHT

  // Pre-calculate namespace dimensions
  const nsMetrics = userNamespaces.map(ns => {
    const nsServices = (topology.services || []).filter(s => s.namespace === ns.name)
    const nsIngresses = (topology.ingresses || []).filter(i => i.namespace === ns.name)
    const nsDeployments = (topology.deployments || []).filter(d => d.namespace === ns.name)
    const nsConfigMaps = (topology.configMaps || []).filter(c => c.namespace === ns.name)
    const nsSecrets = (topology.secrets || []).filter(s => s.namespace === ns.name)
    const nsPVCs = (topology.pvcs || []).filter(p => p.namespace === ns.name)

    // Calculate items per row (capped at MAX_ITEMS_PER_ROW)
    const svcIngressCount = nsServices.length + nsIngresses.length
    const maxItemsRow1 = Math.min(svcIngressCount, MAX_ITEMS_PER_ROW)
    const maxItemsRow2 = Math.min(nsDeployments.length, MAX_ITEMS_PER_ROW)
    const maxItemsRow3 = Math.min(Math.max(nsConfigMaps.length, nsSecrets.length), MAX_ITEMS_PER_ROW)
    const maxItemsRow4 = Math.min(nsPVCs.length, MAX_ITEMS_PER_ROW)

    const maxItems = Math.max(maxItemsRow1, maxItemsRow2, maxItemsRow3, maxItemsRow4, 1)
    const width = Math.max(maxItems * (ITEM_WIDTH + ITEM_GAP) + NS_PADDING * 2, 400)

    // Calculate height based on layers (with row wrapping)
    let height = NS_HEADER_HEIGHT + NS_PADDING + 10
    if (svcIngressCount > 0) height += calcRowHeight(svcIngressCount)
    if (nsDeployments.length > 0) height += calcRowHeight(nsDeployments.length)
    if (nsConfigMaps.length > 0) height += calcRowHeight(nsConfigMaps.length)
    if (nsSecrets.length > 0) height += calcRowHeight(nsSecrets.length)
    if (nsPVCs.length > 0) height += calcRowHeight(nsPVCs.length)
    height += NS_PADDING

    return { ns, width, height, nsServices, nsIngresses, nsDeployments, nsConfigMaps, nsSecrets, nsPVCs }
  })

  // Calculate total width and namespace positions
  const NS_GAP = 50
  let totalNsWidth = nsMetrics.reduce((sum, m) => sum + m.width, 0) + (nsMetrics.length - 1) * NS_GAP
  const centerX = Math.max(totalNsWidth / 2 + 50, 500)

  // ============ LAYER 1: Cluster (Top) ============
  let currentY = 20
  nodes.push({
    id: 'cluster',
    type: 'cluster',
    position: { x: centerX - 100, y: currentY },
    data: { label: 'Kubernetes Cluster' }
  })

  // ============ LAYER 2: K8s Worker Nodes ============
  currentY += LAYER_GAP + 20
  const k8sNodes = topology.nodes || []
  const nodeWidth = 180
  const nodeStartX = centerX - (k8sNodes.length * (nodeWidth + 15)) / 2

  k8sNodes.forEach((node, index) => {
    const nodeId = `node-${node.name}`
    nodes.push({
      id: nodeId,
      type: 'k8sNode',
      position: { x: nodeStartX + index * (nodeWidth + 15), y: currentY },
      data: {
        label: node.name,
        status: node.status,
        role: node.role,
        cpu: node.cpu,
        memory: node.memory,
        ip: node.internalIP
      }
    })
    edges.push({
      id: `cluster-${nodeId}`,
      source: 'cluster',
      target: nodeId,
      markerEnd: { type: 'arrowclosed', color: '#2563eb' },
      style: { stroke: '#2563eb', strokeWidth: 2 }
    })
  })

  // ============ LAYER 3: Namespaces (containers) ============
  currentY += LAYER_GAP + 60
  const namespaceStartY = currentY

  let nsX = centerX - totalNsWidth / 2
  const serviceMap = {}

  nsMetrics.forEach((metric, nsIndex) => {
    const { ns, width, height, nsServices, nsIngresses, nsDeployments, nsConfigMaps, nsSecrets, nsPVCs } = metric
    const nsId = `ns-${ns.name}`

    // Namespace container node
    nodes.push({
      id: nsId,
      type: 'namespace',
      position: { x: nsX, y: namespaceStartY },
      data: { label: ns.name, status: ns.status, width, height },
      zIndex: -1  // Behind other nodes
    })

    // Inner content positioning (relative to parent namespace)
    let innerY = NS_HEADER_HEIGHT + NS_PADDING
    const innerX = NS_PADDING

    // ============ Services & Ingresses (inside namespace) ============
    if (nsServices.length > 0 || nsIngresses.length > 0) {
      let itemX = innerX
      let itemCount = 0
      let rowY = innerY

      // Services
      nsServices.forEach((svc) => {
        if (itemCount > 0 && itemCount % MAX_ITEMS_PER_ROW === 0) {
          itemX = innerX
          rowY += ROW_HEIGHT
        }
        const svcId = `svc-${ns.name}-${svc.name}`
        nodes.push({
          id: svcId,
          type: 'service',
          position: { x: itemX, y: rowY },
          parentNode: nsId,
          expandParent: true,
          data: {
            label: svc.name,
            namespace: ns.name,
            type: svc.type,
            clusterIP: svc.clusterIP,
            ports: svc.ports,
            selector: svc.selector
          }
        })
        serviceMap[`${ns.name}/${svc.name}`] = { id: svcId, selector: svc.selector, namespace: ns.name }
        itemX += ITEM_WIDTH + ITEM_GAP
        itemCount++
      })

      // Ingresses (continue from services)
      nsIngresses.forEach((ing) => {
        if (itemCount > 0 && itemCount % MAX_ITEMS_PER_ROW === 0) {
          itemX = innerX
          rowY += ROW_HEIGHT
        }
        const ingId = `ing-${ns.name}-${ing.name}`
        nodes.push({
          id: ingId,
          type: 'ingress',
          position: { x: itemX, y: rowY },
          parentNode: nsId,
          expandParent: true,
          data: { label: ing.name, hosts: ing.hosts, namespace: ns.name }
        })

        // Ingress → Service edges
        if (ing.backends) {
          ing.backends.forEach(backend => {
            const svcId = `svc-${ns.name}-${backend.serviceName}`
            const edgeId = `${ingId}->${svcId}`
            if (!edgeSet.has(edgeId)) {
              edges.push({
                id: edgeId,
                source: ingId,
                target: svcId,
                animated: true,
                style: { stroke: '#8b5cf6', strokeWidth: 2 },
                markerEnd: { type: 'arrowclosed', color: '#8b5cf6' }
              })
              edgeSet.add(edgeId)
            }
          })
        }
        itemX += ITEM_WIDTH + ITEM_GAP
        itemCount++
      })
      innerY = rowY + ROW_HEIGHT
    }

    // ============ Deployments ============
    if (nsDeployments.length > 0) {
      let itemX = innerX
      let itemCount = 0
      let rowY = innerY
      nsDeployments.forEach((dep) => {
        if (itemCount > 0 && itemCount % MAX_ITEMS_PER_ROW === 0) {
          itemX = innerX
          rowY += ROW_HEIGHT
        }
        const depId = `dep-${ns.name}-${dep.name}`
        nodes.push({
          id: depId,
          type: 'deployment',
          position: { x: itemX, y: rowY },
          parentNode: nsId,
          expandParent: true,
          data: {
            label: dep.name,
            namespace: ns.name,
            replicas: dep.replicas,
            ready: dep.ready,
            matchLabels: dep.matchLabels
          }
        })
        itemX += ITEM_WIDTH + ITEM_GAP
        itemCount++
      })
      innerY = rowY + ROW_HEIGHT
    }

    // ============ ConfigMaps ============
    if (nsConfigMaps.length > 0) {
      let itemX = innerX
      let itemCount = 0
      let rowY = innerY
      nsConfigMaps.forEach((cm) => {
        if (itemCount > 0 && itemCount % MAX_ITEMS_PER_ROW === 0) {
          itemX = innerX
          rowY += ROW_HEIGHT
        }
        const cmId = `cm-${ns.name}-${cm.name}`
        nodes.push({
          id: cmId,
          type: 'configmap',
          position: { x: itemX, y: rowY },
          parentNode: nsId,
          expandParent: true,
          data: { label: cm.name, namespace: ns.name, dataCount: cm.dataCount }
        })
        itemX += ITEM_WIDTH + ITEM_GAP
        itemCount++
      })
      innerY = rowY + ROW_HEIGHT
    }

    // ============ Secrets ============
    if (nsSecrets.length > 0) {
      let itemX = innerX
      let itemCount = 0
      let rowY = innerY
      nsSecrets.forEach((secret) => {
        if (itemCount > 0 && itemCount % MAX_ITEMS_PER_ROW === 0) {
          itemX = innerX
          rowY += ROW_HEIGHT
        }
        const secId = `sec-${ns.name}-${secret.name}`
        nodes.push({
          id: secId,
          type: 'secret',
          position: { x: itemX, y: rowY },
          parentNode: nsId,
          expandParent: true,
          data: { label: secret.name, namespace: ns.name, secretType: secret.type, dataCount: secret.dataCount }
        })
        itemX += ITEM_WIDTH + ITEM_GAP
        itemCount++
      })
      innerY = rowY + ROW_HEIGHT
    }

    // ============ PVCs ============
    if (nsPVCs.length > 0) {
      let itemX = innerX
      let itemCount = 0
      let rowY = innerY
      nsPVCs.forEach((pvc) => {
        if (itemCount > 0 && itemCount % MAX_ITEMS_PER_ROW === 0) {
          itemX = innerX
          rowY += ROW_HEIGHT
        }
        const pvcId = `pvc-${ns.name}-${pvc.name}`
        nodes.push({
          id: pvcId,
          type: 'pvc',
          position: { x: itemX, y: rowY },
          parentNode: nsId,
          expandParent: true,
          data: {
            label: pvc.name,
            namespace: ns.name,
            status: pvc.status,
            capacity: pvc.capacity,
            storageClass: pvc.storageClass
          }
        })

        // PVC → PV edge
        if (pvc.volume) {
          const pvId = `pv-${pvc.volume}`
          const edgeId = `${pvcId}->${pvId}`
          if (!edgeSet.has(edgeId)) {
            edges.push({
              id: edgeId,
              source: pvcId,
              target: pvId,
              style: { stroke: '#0ea5e9', strokeWidth: 1.5 },
              markerEnd: { type: 'arrowclosed', color: '#0ea5e9' }
            })
            edgeSet.add(edgeId)
          }
        }
        itemX += ITEM_WIDTH + ITEM_GAP
        itemCount++
      })
    }

    nsX += width + NS_GAP
  })

  // ============ PVs (cluster-wide, at bottom) ============
  const maxNsHeight = Math.max(...nsMetrics.map(m => m.height), 300)
  const pvY = namespaceStartY + maxNsHeight + 40
  const pvs = topology.pvs || []

  if (pvs.length > 0) {
    const pvStartX = centerX - (pvs.length * (ITEM_WIDTH + ITEM_GAP)) / 2
    pvs.forEach((pv, pvIdx) => {
      const pvId = `pv-${pv.name}`
      nodes.push({
        id: pvId,
        type: 'pv',
        position: { x: pvStartX + pvIdx * (ITEM_WIDTH + ITEM_GAP), y: pvY },
        data: {
          label: pv.name,
          capacity: pv.capacity,
          status: pv.status,
          storageClass: pv.storageClass,
          accessModes: pv.accessModes
        }
      })
    })
  }

  // ============ Create Service → Deployment edges ============
  for (const [svcKey, svcInfo] of Object.entries(serviceMap)) {
    const { id: svcId, selector, namespace } = svcInfo
    if (!selector) continue

    // Match by deployment matchLabels
    const nsDeployments = (topology.deployments || []).filter(d => d.namespace === namespace)
    for (const dep of nsDeployments) {
      if (dep.matchLabels && selectorMatchesLabels(selector, dep.matchLabels)) {
        const depId = `dep-${namespace}-${dep.name}`
        const edgeId = `${svcId}->${depId}`
        if (!edgeSet.has(edgeId)) {
          edges.push({
            id: edgeId,
            source: svcId,
            target: depId,
            animated: true,
            style: { stroke: '#16a34a', strokeWidth: 2 },
            markerEnd: { type: 'arrowclosed', color: '#16a34a' }
          })
          edgeSet.add(edgeId)
        }
      }
    }

    // Match by pod labels (fallback)
    const nsPods = (topology.pods || []).filter(p => p.namespace === namespace)
    for (const pod of nsPods) {
      if (pod.labels && selectorMatchesLabels(selector, pod.labels)) {
        if (pod.ownerKind === 'ReplicaSet') {
          const rsName = pod.ownerName
          const depName = rsName.substring(0, rsName.lastIndexOf('-'))
          const depId = `dep-${namespace}-${depName}`
          const edgeId = `${svcId}->${depId}`
          if (!edgeSet.has(edgeId)) {
            edges.push({
              id: edgeId,
              source: svcId,
              target: depId,
              animated: true,
              style: { stroke: '#16a34a', strokeWidth: 2 },
              markerEnd: { type: 'arrowclosed', color: '#16a34a' }
            })
            edgeSet.add(edgeId)
          }
        }
      }
    }
  }

  return { nodes, edges }
}

