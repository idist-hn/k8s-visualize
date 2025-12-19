package handlers

import (
	"log"
	"net/http"
	"sync"
	"time"

	"k8s-visualize/services"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

type APIHandler struct {
	k8sClient *services.K8sClient
	clients   map[*websocket.Conn]bool
	mutex     sync.Mutex
}

func NewAPIHandler(k8sClient *services.K8sClient) *APIHandler {
	return &APIHandler{
		k8sClient: k8sClient,
		clients:   make(map[*websocket.Conn]bool),
	}
}

// GetTopology returns the current cluster topology
func (h *APIHandler) GetTopology(c *gin.Context) {
	topology, err := h.k8sClient.GetClusterTopology(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, topology)
}

// WebSocketHandler handles WebSocket connections for real-time updates
func (h *APIHandler) WebSocketHandler(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("Failed to upgrade connection: %v", err)
		return
	}
	defer conn.Close()

	h.mutex.Lock()
	h.clients[conn] = true
	h.mutex.Unlock()

	defer func() {
		h.mutex.Lock()
		delete(h.clients, conn)
		h.mutex.Unlock()
	}()

	// Send initial topology
	topology, err := h.k8sClient.GetClusterTopology(c.Request.Context())
	if err != nil {
		log.Printf("Failed to get topology: %v", err)
		return
	}

	if err := conn.WriteJSON(topology); err != nil {
		log.Printf("Failed to write initial topology: %v", err)
		return
	}

	// Keep connection alive and send updates periodically
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	done := make(chan struct{})

	// Read messages from client (to detect disconnection)
	go func() {
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				close(done)
				return
			}
		}
	}()

	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			topology, err := h.k8sClient.GetClusterTopology(c.Request.Context())
			if err != nil {
				log.Printf("Failed to get topology: %v", err)
				continue
			}

			if err := conn.WriteJSON(topology); err != nil {
				log.Printf("Failed to write topology: %v", err)
				return
			}
		}
	}
}

// HealthCheck returns the health status of the API
func (h *APIHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// GetResourceDetail returns detailed info for a specific resource
func (h *APIHandler) GetResourceDetail(c *gin.Context) {
	resourceType := c.Param("type")
	namespace := c.Query("namespace")
	name := c.Query("name")

	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	detail, err := h.k8sClient.GetResourceDetail(c.Request.Context(), resourceType, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, detail)
}

// GetEvents returns cluster events
func (h *APIHandler) GetEvents(c *gin.Context) {
	limit := 100 // Default limit
	events, err := h.k8sClient.GetEvents(c.Request.Context(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, events)
}
