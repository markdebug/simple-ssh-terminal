package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"golang.org/x/crypto/ssh"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Helper to establish SSH connection
func getSSHClient(s Session) (*ssh.Client, error) {
	config := &ssh.ClientConfig{
		User: s.Username,
		Auth: []ssh.AuthMethod{
			ssh.Password(s.Password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	}
	addr := fmt.Sprintf("%s:%d", s.Host, s.Port)
	return ssh.Dial("tcp", addr, config)
}

func handleSSHWebSocket(c *gin.Context) {
	id := c.Param("id")
	targetSession, found := findSession(id)
	if !found {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("Upgrade failed:", err)
		return
	}
	defer ws.Close()

	// Use the helper
	client, err := getSSHClient(targetSession)
	if err != nil {
		ws.WriteMessage(websocket.TextMessage, []byte("Error connecting to SSH: "+err.Error()))
		return
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		ws.WriteMessage(websocket.TextMessage, []byte("Error creating session: "+err.Error()))
		return
	}
	defer session.Close()

	// Set up terminal modes
	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}

	// Request pseudo terminal
	if err := session.RequestPty("xterm-256color", 40, 80, modes); err != nil {
		ws.WriteMessage(websocket.TextMessage, []byte("request for pty failed: "+err.Error()))
		return
	}

	stdin, _ := session.StdinPipe()
	stdout, _ := session.StdoutPipe()
	stderr, _ := session.StderrPipe()

	// Create a wrapper that handles buffering
	rw := &wsWrapper{Conn: ws}

	go func() {
		io.Copy(stdin, rw)
	}()

	go func() {
		io.Copy(rw, stdout)
	}()

	go func() {
		io.Copy(rw, stderr)
	}()

	if err := session.Shell(); err != nil {
		ws.WriteMessage(websocket.TextMessage, []byte("failed to start shell: "+err.Error()))
		return
	}

	if err := session.Wait(); err != nil {
		// Process exited
	}
}

// wsWrapper makes websocket conn implement io.ReadWriter
type wsWrapper struct {
	*websocket.Conn
	buf bytes.Buffer
}

func (w *wsWrapper) Write(p []byte) (n int, err error) {
	err = w.WriteMessage(websocket.BinaryMessage, p)
	return len(p), err
}

func (w *wsWrapper) Read(p []byte) (n int, err error) {
	if w.buf.Len() == 0 {
		var msg []byte
		_, msg, err = w.ReadMessage()
		if err != nil {
			return 0, err
		}
		w.buf.Write(msg)
	}
	return w.buf.Read(p)
}
