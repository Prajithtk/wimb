package websocket

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"github.com/yourusername/bus-tracking-platform/internal/models"
)

type Client struct {
	ID       uuid.UUID
	UserID   uuid.UUID
	Role     models.UserRole
	TripID   *uuid.UUID
	RouteIDs []uuid.UUID
	Conn     *Connection
	Send     chan []byte
	Hub      *Hub
}

type Hub struct {
	clients          map[uuid.UUID]*Client
	routeClients     map[uuid.UUID]map[uuid.UUID]*Client
	tripClients      map[uuid.UUID]map[uuid.UUID]*Client
	register         chan *Client
	unregister       chan *Client
	broadcastToRoute chan *RouteMessage
	broadcastToTrip  chan *TripMessage
	mu               sync.RWMutex
}

type RouteMessage struct {
	RouteID uuid.UUID
	Message []byte
}

type TripMessage struct {
	TripID  uuid.UUID
	Message []byte
}

func NewHub() *Hub {
	return &Hub{
		clients:          make(map[uuid.UUID]*Client),
		routeClients:     make(map[uuid.UUID]map[uuid.UUID]*Client),
		tripClients:      make(map[uuid.UUID]map[uuid.UUID]*Client),
		register:         make(chan *Client),
		unregister:       make(chan *Client),
		broadcastToRoute: make(chan *RouteMessage, 256),
		broadcastToTrip:  make(chan *TripMessage, 256),
	}
}

func (h *Hub) Run(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("WebSocket hub shutting down")
			return

		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case msg := <-h.broadcastToRoute:
			h.sendToRoute(msg.RouteID, msg.Message)

		case msg := <-h.broadcastToTrip:
			h.sendToTrip(msg.TripID, msg.Message)

		case <-ticker.C:
			h.pingClients()
		}
	}
}

func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[client.ID] = client

	for _, routeID := range client.RouteIDs {
		if h.routeClients[routeID] == nil {
			h.routeClients[routeID] = make(map[uuid.UUID]*Client)
		}
		h.routeClients[routeID][client.ID] = client
	}

	if client.TripID != nil {
		if h.tripClients[*client.TripID] == nil {
			h.tripClients[*client.TripID] = make(map[uuid.UUID]*Client)
		}
		h.tripClients[*client.TripID][client.ID] = client
	}

	log.Info().
		Str("client_id", client.ID.String()).
		Str("user_id", client.UserID.String()).
		Str("role", string(client.Role)).
		Msg("Client registered")
}

func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.clients[client.ID]; ok {
		delete(h.clients, client.ID)

		for _, routeID := range client.RouteIDs {
			if clients, ok := h.routeClients[routeID]; ok {
				delete(clients, client.ID)
				if len(clients) == 0 {
					delete(h.routeClients, routeID)
				}
			}
		}

		if client.TripID != nil {
			if clients, ok := h.tripClients[*client.TripID]; ok {
				delete(clients, client.ID)
				if len(clients) == 0 {
					delete(h.tripClients, *client.TripID)
				}
			}
		}

		close(client.Send)

		log.Info().
			Str("client_id", client.ID.String()).
			Str("user_id", client.UserID.String()).
			Msg("Client unregistered")
	}
}

func (h *Hub) sendToRoute(routeID uuid.UUID, message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	clients, ok := h.routeClients[routeID]
	if !ok {
		return
	}

	for _, client := range clients {
		select {
		case client.Send <- message:
		default:
			go func(c *Client) {
				h.unregister <- c
			}(client)
		}
	}
}

func (h *Hub) sendToTrip(tripID uuid.UUID, message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	clients, ok := h.tripClients[tripID]
	if !ok {
		return
	}

	for _, client := range clients {
		select {
		case client.Send <- message:
		default:
			go func(c *Client) {
				h.unregister <- c
			}(client)
		}
	}
}

func (h *Hub) pingClients() {
	h.mu.RLock()
	defer h.mu.RUnlock()

	pingMsg := models.WSMessage{
		Type:      models.WSTypePing,
		Timestamp: time.Now(),
	}

	msgBytes, _ := json.Marshal(pingMsg)

	for _, client := range h.clients {
		select {
		case client.Send <- msgBytes:
		default:
		}
	}
}

func (h *Hub) BroadcastLocationUpdate(routeID uuid.UUID, update *models.BusLocationUpdate) error {
	msg := models.WSMessage{
		Type:      models.WSTypeTripUpdate,
		Data:      update,
		Timestamp: time.Now(),
	}

	msgBytes, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	h.broadcastToRoute <- &RouteMessage{
		RouteID: routeID,
		Message: msgBytes,
	}

	return nil
}

func (h *Hub) BroadcastStopUpdate(routeID uuid.UUID, stopUpdate interface{}) error {
	msg := models.WSMessage{
		Type:      models.WSTypeStopUpdate,
		Data:      stopUpdate,
		Timestamp: time.Now(),
	}

	msgBytes, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	h.broadcastToRoute <- &RouteMessage{
		RouteID: routeID,
		Message: msgBytes,
	}

	return nil
}

func (h *Hub) GetStats() map[string]interface{} {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return map[string]interface{}{
		"total_clients":     len(h.clients),
		"routes_subscribed": len(h.routeClients),
		"active_trips":      len(h.tripClients),
	}
}

func (h *Hub) RegisterClient(client *Client) {
	h.register <- client
}

func (h *Hub) UnregisterClient(client *Client) {
	h.unregister <- client
}