package websocket

import (
	"net/http"
	"sociomile/middleware"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type wsTicket struct {
	UserID    uint
	TenantID  uint
	Role      string
	ExpiresAt time.Time
}

var ticketStore = struct {
	mu   sync.Mutex
	data map[string]wsTicket
}{
	data: make(map[string]wsTicket),
}

func saveTicket(ticket string, t wsTicket) {
	ticketStore.mu.Lock()
	ticketStore.data[ticket] = t
	ticketStore.mu.Unlock()

	time.AfterFunc(time.Until(t.ExpiresAt)+time.Second, func() {
		ticketStore.mu.Lock()
		delete(ticketStore.data, ticket)
		ticketStore.mu.Unlock()
	})
}

func consumeTicket(ticket string) (wsTicket, bool) {
	ticketStore.mu.Lock()
	defer ticketStore.mu.Unlock()

	t, ok := ticketStore.data[ticket]
	if !ok {
		return wsTicket{}, false
	}

	delete(ticketStore.data, ticket)

	if time.Now().After(t.ExpiresAt) {
		return wsTicket{}, false
	}

	return t, true
}

type WSHandler struct {
	hub *Hub
}

func NewWSHandler(hub *Hub) *WSHandler {
	return &WSHandler{hub: hub}
}

func (h *WSHandler) IssueTicket(c *gin.Context) {
	tenantID := middleware.GetTenantIDFromContext(c.Request.Context())
	userID := middleware.GetUserIDFromContext(c.Request.Context())
	role := middleware.GetRoleFromContext(c.Request.Context())

	if tenantID == 0 || userID == 0 || role == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	ticket := uuid.New().String()
	saveTicket(ticket, wsTicket{
		UserID:    userID,
		TenantID:  tenantID,
		Role:      role,
		ExpiresAt: time.Now().Add(30 * time.Second),
	})

	c.JSON(http.StatusOK, gin.H{"ticket": ticket})
}

func (h *WSHandler) WebSocket(c *gin.Context) {
	rawTicket := c.Query("ticket")
	if rawTicket == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing ticket"})
		return
	}

	t, ok := consumeTicket(rawTicket)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired ticket"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	client := &Client{
		hub:      h.hub,
		conn:     conn,
		send:     make(chan []byte, 256),
		TenantID: t.TenantID,
		UserID:   t.UserID,
		Role:     t.Role,
	}

	client.hub.register <- client

	defer func() {
		client.hub.unregister <- client
	}()

	go client.writePump()
	client.readPump()
}

func (h *WSHandler) SubscribeToConversation(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c.Request.Context())

	conversationID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid conversation ID"})
		return
	}

	h.hub.mu.RLock()
	clients, ok := h.hub.userConnections[uint(userID)]
	h.hub.mu.RUnlock()

	if !ok || len(clients) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Client not connected via WebSocket"})
		return
	}

	for client := range clients {
		h.hub.SubscribeToRoom(client, uint(conversationID))
	}

	c.JSON(http.StatusOK, gin.H{
		"success":         true,
		"conversation_id": conversationID,
		"message":         "Subscribed to conversation",
	})
}
