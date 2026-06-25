package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// Create a Gin router with default middleware (logger and recovery)
	server := gin.Default()

	server.GET("/events", getEvent)
	server.Run(":4040")
	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	// if err := server.Run(); err != nil {
	// 	log.Fatalf("failed to run server: %v", err)
	// }
}

func getEvent(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{
		"message": "Hi",
	})
}
