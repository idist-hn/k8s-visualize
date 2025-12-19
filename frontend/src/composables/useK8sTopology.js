import { ref, onMounted, onUnmounted } from 'vue'

const API_URL = 'http://localhost:8080'
const WS_URL = 'ws://localhost:8080/api/ws'

export function useK8sTopology() {
  const topology = ref(null)
  const loading = ref(true)
  const error = ref(null)
  const connected = ref(false)
  let ws = null

  const fetchTopology = async () => {
    try {
      const response = await fetch(`${API_URL}/api/topology`)
      if (!response.ok) throw new Error('Failed to fetch topology')
      topology.value = await response.json()
      error.value = null
    } catch (err) {
      error.value = err.message
    } finally {
      loading.value = false
    }
  }

  const connectWebSocket = () => {
    ws = new WebSocket(WS_URL)

    ws.onopen = () => {
      connected.value = true
      console.log('WebSocket connected')
    }

    ws.onmessage = (event) => {
      try {
        topology.value = JSON.parse(event.data)
        loading.value = false
        error.value = null
      } catch (err) {
        console.error('Failed to parse message:', err)
      }
    }

    ws.onerror = (err) => {
      console.error('WebSocket error:', err)
      error.value = 'WebSocket connection error'
    }

    ws.onclose = () => {
      connected.value = false
      console.log('WebSocket disconnected, reconnecting...')
      setTimeout(connectWebSocket, 3000)
    }
  }

  onMounted(() => {
    connectWebSocket()
  })

  onUnmounted(() => {
    if (ws) {
      ws.close()
    }
  })

  return {
    topology,
    loading,
    error,
    connected,
    fetchTopology
  }
}

