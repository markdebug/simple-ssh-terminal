package main

import (
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.Use(cors.Default())

	// API Routes
	r.GET("/api/sessions", getSessions)
	r.POST("/api/sessions", createSession)
	r.DELETE("/api/sessions/:id", deleteSession)

	// Stats
	r.GET("/api/sessions/:id/stats", handleServerStats)

	// File Management
	r.GET("/api/sessions/:id/files", handleListFiles)
	r.GET("/api/sessions/:id/download", handleDownloadFile)
	r.POST("/api/sessions/:id/upload", handleUploadFile)
	r.POST("/api/sessions/:id/mkdir", handleMkdir)
	r.POST("/api/sessions/:id/create", handleCreateEmptyFile)
	r.DELETE("/api/sessions/:id/delete", handleDelete)
	r.GET("/api/sessions/:id/content", handleGetContent)
	r.POST("/api/sessions/:id/content", handleSaveContent)

	// SSH WebSocket
	r.GET("/ws/ssh/:id", handleSSHWebSocket)

	log.Println("Server starting on :8080")
	r.Run(":8080")
}
