package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	ws2 "github.com/pyramid-backstage/backend/internal/ws"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func RegisterWSRoutes(r *gin.RouterGroup) {
	r.GET("/ws", HandleWebSocket)
}

func HandleWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	client := &ws2.Client{
		Conn: conn,
		Send: make(chan []byte, 256),
	}

	ws2.DefaultHub.Register <- client

	go writePump(client)
	readPump(client)
}

func readPump(client *ws2.Client) {
	defer func() {
		ws2.DefaultHub.Unregister <- client
		client.Conn.Close()
	}()
	for {
		_, _, err := client.Conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func writePump(client *ws2.Client) {
	defer client.Conn.Close()
	for msg := range client.Send {
		if err := client.Conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			break
		}
	}
}
