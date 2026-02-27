package websocket

import (
	"encoding/json"
	"log/slog"
	"sync"
)

type Hub struct {
	clients           map[*Client]bool
	broadcast         chan []byte
	register          chan *Client
	unregister        chan *Client
	mu                sync.RWMutex
	rooms             map[uint]map[*Client]bool
	userConnections   map[uint]map[*Client]bool
	tenantConnections map[uint]map[*Client]bool
	roleConnections   map[string]map[*Client]bool
}

func NewHub() *Hub {
	return &Hub{
		clients:           make(map[*Client]bool),
		broadcast:         make(chan []byte),
		register:          make(chan *Client),
		unregister:        make(chan *Client),
		rooms:             make(map[uint]map[*Client]bool),
		userConnections:   make(map[uint]map[*Client]bool),
		tenantConnections: make(map[uint]map[*Client]bool),
		roleConnections:   make(map[string]map[*Client]bool),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)
		case client := <-h.unregister:
			h.unregisterClient(client)
		case message := <-h.broadcast:
			h.broadcastToAll(message)
		}
	}
}

func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[client] = true

	if h.userConnections[client.UserID] == nil {
		h.userConnections[client.UserID] = make(map[*Client]bool)
	}
	h.userConnections[client.UserID][client] = true

	if h.tenantConnections[client.TenantID] == nil {
		h.tenantConnections[client.TenantID] = make(map[*Client]bool)
	}
	h.tenantConnections[client.TenantID][client] = true

	if h.roleConnections[client.Role] == nil {
		h.roleConnections[client.Role] = make(map[*Client]bool)
	}
	h.roleConnections[client.Role][client] = true

	client.rooms = make(map[uint]bool)

	slog.Info("Client connected",
		"user_id", client.UserID,
		"tenant_id", client.TenantID,
		"role", client.Role,
		"total_clients", len(h.clients),
	)
}

func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.clients[client]; ok {
		delete(h.clients, client)
		close(client.send)

		if clients, ok := h.userConnections[client.UserID]; ok {
			delete(clients, client)
			if len(clients) == 0 {
				delete(h.userConnections, client.UserID)
			}
		}

		if clients, ok := h.tenantConnections[client.TenantID]; ok {
			delete(clients, client)
			if len(clients) == 0 {
				delete(h.tenantConnections, client.TenantID)
			}
		}

		if clients, ok := h.roleConnections[client.Role]; ok {
			delete(clients, client)
			if len(clients) == 0 {
				delete(h.roleConnections, client.Role)
			}
		}

		for roomID := range client.rooms {
			if rooms, ok := h.rooms[roomID]; ok {
				delete(rooms, client)
				if len(rooms) == 0 {
					delete(h.rooms, roomID)
				}
			}
		}

		slog.Info("Client disconnected",
			"user_id", client.UserID,
			"total_clients", len(h.clients),
		)
	}
}

func (h *Hub) broadcastToAll(message []byte) {
	// kirim pesan, kumpulkan client yang perlu dihapus
	h.mu.RLock()
	toRemove := make([]*Client, 0)
	for client := range h.clients {
		select {
		case client.send <- message:
		default:
			// Channel penuh, tandai untuk dihapus
			toRemove = append(toRemove, client)
		}
	}
	h.mu.RUnlock()

	// hapus client yang gagal (butuh write lock)
	if len(toRemove) > 0 {
		h.mu.Lock()
		for _, client := range toRemove {
			// Cek lagi apakah client masih terdaftar
			if _, ok := h.clients[client]; ok {
				h.removeClientLocked(client)
				slog.Warn("Client removed due to full buffer during broadcast",
					"user_id", client.UserID,
					"tenant_id", client.TenantID,
				)
			}
		}
		h.mu.Unlock()
	}
}

// menghapus client dari semua index map.
func (h *Hub) removeClientLocked(client *Client) {
	delete(h.clients, client)
	close(client.send)

	if clients, ok := h.userConnections[client.UserID]; ok {
		delete(clients, client)
		if len(clients) == 0 {
			delete(h.userConnections, client.UserID)
		}
	}

	if clients, ok := h.tenantConnections[client.TenantID]; ok {
		delete(clients, client)
		if len(clients) == 0 {
			delete(h.tenantConnections, client.TenantID)
		}
	}

	if clients, ok := h.roleConnections[client.Role]; ok {
		delete(clients, client)
		if len(clients) == 0 {
			delete(h.roleConnections, client.Role)
		}
	}

	for roomID := range client.rooms {
		if rooms, ok := h.rooms[roomID]; ok {
			delete(rooms, client)
			if len(rooms) == 0 {
				delete(h.rooms, roomID)
			}
		}
	}
}

func (h *Hub) SendToUser(userID uint, message interface{}) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.Marshal(message)
	if err != nil {
		slog.Error("Failed to marshal message", "error", err)
		return
	}

	if clients, ok := h.userConnections[userID]; ok {
		for client := range clients {
			select {
			case client.send <- data:
			default:
				slog.Warn("Client buffer full", "user_id", userID)
			}
		}
	}
}

func (h *Hub) SendToTenant(tenantID uint, message interface{}) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.Marshal(message)
	if err != nil {
		slog.Error("Failed to marshal message", "error", err)
		return
	}

	if clients, ok := h.tenantConnections[tenantID]; ok {
		for client := range clients {
			select {
			case client.send <- data:
			default:
				slog.Warn("Client buffer full", "tenant_id", tenantID)
			}
		}
	}
}

func (h *Hub) SendToRoleInTenant(tenantID uint, role string, message interface{}) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.Marshal(message)
	if err != nil {
		slog.Error("Failed to marshal message", "error", err)
		return
	}

	if clients, ok := h.roleConnections[role]; ok {
		for client := range clients {
			if client.TenantID != tenantID {
				continue
			}
			select {
			case client.send <- data:
			default:
				slog.Warn("Client buffer full", "role", role, "tenant_id", tenantID)
			}
		}
	}
}

func (h *Hub) SendToRoom(roomID uint, message interface{}) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.Marshal(message)
	if err != nil {
		slog.Error("Failed to marshal message", "error", err)
		return
	}

	if clients, ok := h.rooms[roomID]; ok {
		for client := range clients {
			select {
			case client.send <- data:
			default:
				slog.Warn("Client buffer full", "room_id", roomID)
			}
		}
	}
}

func (h *Hub) SubscribeToRoom(client *Client, roomID uint) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.rooms[roomID] == nil {
		h.rooms[roomID] = make(map[*Client]bool)
	}
	h.rooms[roomID][client] = true
	client.rooms[roomID] = true

	slog.Debug("Client subscribed to room",
		"user_id", client.UserID,
		"room_id", roomID,
	)
}

func (h *Hub) UnsubscribeFromRoom(client *Client, roomID uint) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if rooms, ok := h.rooms[roomID]; ok {
		delete(rooms, client)
		delete(client.rooms, roomID)
		if len(rooms) == 0 {
			delete(h.rooms, roomID)
		}
	}
}

func (h *Hub) GetOnlineUsersCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}
