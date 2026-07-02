package handlers

import (
	"log"
	"net/http"
	"sync"
	"time"

	"dashboard/models"

	"github.com/gorilla/websocket"
)

// WebSocketHub manages WebSocket connections and broadcasts
type WebSocketHub struct {
	clients        map[*WebSocketClient]bool
	broadcast      chan *models.DashboardData
	alarmBroadcast chan interface{} // For alarm notifications
	register       chan *WebSocketClient
	unregister     chan *WebSocketClient
	stop           chan struct{}
	mutex          sync.RWMutex
	running        bool
}

// WebSocketClient represents a connected WebSocket client
type WebSocketClient struct {
	hub  *WebSocketHub
	conn *websocket.Conn
	send chan *models.WebSocketMessage
}

// WebSocket upgrader with CORS settings
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// Allow all origins for now (customize for production)
		return true
	},
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

// NewWebSocketHub creates a new WebSocket hub
func NewWebSocketHub() *WebSocketHub {
	return &WebSocketHub{
		clients:        make(map[*WebSocketClient]bool),
		broadcast:      make(chan *models.DashboardData, 256),
		alarmBroadcast: make(chan interface{}, 256),
		register:       make(chan *WebSocketClient),
		unregister:     make(chan *WebSocketClient),
		stop:           make(chan struct{}),
		running:        false,
	}
}

// Run starts the WebSocket hub
func (h *WebSocketHub) Run() {
	h.running = true
	log.Printf("WebSocket hub started")

	// Ping ticker for keeping connections alive
	pingTicker := time.NewTicker(30 * time.Second)
	defer pingTicker.Stop()

	for {
		select {
		case client := <-h.register:
			h.mutex.Lock()
			h.clients[client] = true
			h.mutex.Unlock()
			log.Printf("WebSocket client connected (total: %d)", len(h.clients))

		case client := <-h.unregister:
			h.mutex.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mutex.Unlock()
			log.Printf("WebSocket client disconnected (total: %d)", len(h.clients))

		case data := <-h.broadcast:
			h.broadcastToClients(data)

		case alarmData := <-h.alarmBroadcast:
			h.broadcastAlarmToClients(alarmData)

		case <-pingTicker.C:
			h.pingClients()

		case <-h.stop:
			log.Printf("WebSocket hub stopping...")
			return
		}
	}
}

// Stop stops the WebSocket hub
func (h *WebSocketHub) Stop() {
	h.running = false

	// Signal the Run goroutine to stop
	close(h.stop)

	h.mutex.Lock()
	for client := range h.clients {
		close(client.send)
		client.conn.Close()
	}
	h.clients = make(map[*WebSocketClient]bool)
	h.mutex.Unlock()

	log.Printf("WebSocket hub stopped")
}

// BroadcastData sends data to all connected clients
func (h *WebSocketHub) BroadcastData(data *models.DashboardData) {
	log.Printf("Broadcasting data to %d WebSocket clients - VP1: %s, VP2: %s",
		h.GetClientCount(), data.Equipment.VP1.Status, data.Equipment.VP2.Status)

	select {
	case h.broadcast <- data:
		log.Printf("Data successfully queued for broadcast")
	default:
		log.Printf("WebSocket broadcast channel full, dropping message")
	}
}

// BroadcastAlarm sends alarm notifications to all connected clients
func (h *WebSocketHub) BroadcastAlarm(alarmData interface{}) {
	log.Printf("Broadcasting alarm notification to %d WebSocket clients", h.GetClientCount())

	select {
	case h.alarmBroadcast <- alarmData:
		log.Printf("Alarm notification successfully queued for broadcast")
	default:
		log.Printf("WebSocket alarm broadcast channel full, dropping message")
	}
}

// GetClientCount returns the number of connected clients
func (h *WebSocketHub) GetClientCount() int {
	h.mutex.RLock()
	defer h.mutex.RUnlock()
	return len(h.clients)
}

// broadcastToClients sends data to all connected clients
func (h *WebSocketHub) broadcastToClients(data *models.DashboardData) {
	message := &models.WebSocketMessage{
		Type:      "data_update",
		Timestamp: time.Now(),
		Data:      data,
	}

	h.mutex.RLock()
	clients := make([]*WebSocketClient, 0, len(h.clients))
	for client := range h.clients {
		clients = append(clients, client)
	}
	h.mutex.RUnlock()

	for _, client := range clients {
		select {
		case client.send <- message:
		default:
			// Client's send channel is full, disconnect
			h.unregister <- client
		}
	}
}

// broadcastAlarmToClients sends alarm notifications to all connected clients
func (h *WebSocketHub) broadcastAlarmToClients(alarmData interface{}) {
	message := &models.WebSocketMessage{
		Type:      "alarm_notification",
		Timestamp: time.Now(),
		Data:      alarmData,
	}

	h.mutex.RLock()
	clients := make([]*WebSocketClient, 0, len(h.clients))
	for client := range h.clients {
		clients = append(clients, client)
	}
	h.mutex.RUnlock()

	for _, client := range clients {
		select {
		case client.send <- message:
		default:
			// Client's send channel is full, disconnect
			h.unregister <- client
		}
	}
}

// pingClients sends ping messages to keep connections alive
func (h *WebSocketHub) pingClients() {
	pingMessage := &models.WebSocketMessage{
		Type:      "ping",
		Timestamp: time.Now(),
	}

	h.mutex.RLock()
	clients := make([]*WebSocketClient, 0, len(h.clients))
	for client := range h.clients {
		clients = append(clients, client)
	}
	h.mutex.RUnlock()

	for _, client := range clients {
		select {
		case client.send <- pingMessage:
		default:
			// Client's send channel is full, disconnect
			h.unregister <- client
		}
	}
}

// HandleWebSocket handles WebSocket upgrade and client management
func HandleWebSocket(hub *WebSocketHub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	client := &WebSocketClient{
		hub:  hub,
		conn: conn,
		send: make(chan *models.WebSocketMessage, 256),
	}

	client.hub.register <- client

	// Start client goroutines
	go client.writePump()
	go client.readPump()
}

// readPump handles reading from the WebSocket connection
func (c *WebSocketClient) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	// Set read deadline and pong handler
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		// Read message (we don't expect messages from client, but need to handle connection)
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket read error: %v", err)
			}
			break
		}
	}
}

// writePump handles writing to the WebSocket connection
func (c *WebSocketClient) writePump() {
	ticker := time.NewTicker(25 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if message.Type == "ping" {
				if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					return
				}
			} else {
				if err := c.conn.WriteJSON(message); err != nil {
					log.Printf("WebSocket write error: %v", err)
					return
				}
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
