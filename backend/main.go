package main

import (
	"flag"
	"log"
	"os"

	"k8s-visualize/handlers"
	"k8s-visualize/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Parse command line flags
	kubeconfigPath := flag.String("kubeconfig", "../kubeconfig.conf", "Path to kubeconfig file")
	port := flag.String("port", "8080", "Server port")
	flag.Parse()

	// Check if kubeconfig file exists
	if _, err := os.Stat(*kubeconfigPath); os.IsNotExist(err) {
		log.Fatalf("Kubeconfig file not found: %s", *kubeconfigPath)
	}

	// Initialize Kubernetes client
	k8sClient, err := services.NewK8sClient(*kubeconfigPath)
	if err != nil {
		log.Fatalf("Failed to create Kubernetes client: %v", err)
	}
	log.Printf("Successfully connected to Kubernetes cluster using: %s", *kubeconfigPath)

	// Initialize API handler
	apiHandler := handlers.NewAPIHandler(k8sClient)

	// Setup Gin router
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// CORS middleware
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// API routes
	api := router.Group("/api")
	{
		api.GET("/health", apiHandler.HealthCheck)
		api.GET("/topology", apiHandler.GetTopology)
		api.GET("/ws", apiHandler.WebSocketHandler)
		api.GET("/resource/:type", apiHandler.GetResourceDetail)
		api.GET("/events", apiHandler.GetEvents)
	}

	log.Printf("Starting server on port %s...", *port)
	if err := router.Run(":" + *port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
