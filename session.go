package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Session defines a saved SSH connection
type Session struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"` // In production, encrypt this!
}

// Simple in-memory storage for demo purposes
var sessions = []Session{}
var sessionsMu sync.Mutex

func getSessions(c *gin.Context) {
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	c.JSON(http.StatusOK, sessions)
}

func createSession(c *gin.Context) {
	var s Session
	if err := c.ShouldBindJSON(&s); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.ID = fmt.Sprintf("%d", time.Now().UnixNano())
	sessionsMu.Lock()
	sessions = append(sessions, s)
	sessionsMu.Unlock()
	c.JSON(http.StatusOK, s)
}

func deleteSession(c *gin.Context) {
	id := c.Param("id")
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	newSessions := []Session{}
	for _, s := range sessions {
		if s.ID != id {
			newSessions = append(newSessions, s)
		}
	}
	sessions = newSessions
	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

// Helper to get session by ID
func findSession(id string) (Session, bool) {
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	for _, s := range sessions {
		if s.ID == id {
			return s, true
		}
	}
	return Session{}, false
}
