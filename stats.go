package main

import (
	"bytes"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func handleServerStats(c *gin.Context) {
	id := c.Param("id")
	s, found := findSession(id)
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "Session not found"})
		return
	}

	client, err := getSSHClient(s)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer session.Close()

	// Simple command to gather stats
	// 1. Hostname, 2. OS, 3. Uptime, 4. MemTotal, 5. MemAvailable, 6. DiskUsage /
	cmd := `hostname && 
	grep PRETTY_NAME /etc/os-release | cut -d'"' -f2 && 
	uptime -p && 
	grep MemTotal /proc/meminfo | awk '{print $2}' && 
	grep MemAvailable /proc/meminfo | awk '{print $2}' && 
	df -h / | awk 'NR==2{print $5}'`

	var b bytes.Buffer
	session.Stdout = &b
	if err := session.Run(cmd); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	lines := strings.Split(strings.TrimSpace(b.String()), "\n")
	stats := gin.H{}
	if len(lines) >= 6 {
		stats["hostname"] = lines[0]
		stats["os"] = lines[1]
		stats["uptime"] = lines[2]
		stats["mem_total"] = lines[3]
		stats["mem_avail"] = lines[4]
		stats["disk_usage"] = lines[5]
	}
	c.JSON(http.StatusOK, stats)
}
