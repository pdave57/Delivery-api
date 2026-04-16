package handler

import (
	"deliver-api/models"
	"deliver-api/repository"
	"deliver-api/ws"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)
 
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// In production, validate origin properly
	CheckOrigin: func(r *http.Request) bool { return true },
}
 
type WSHandler struct {
	hub       *ws.Hub
	orderRepo repository.OrderRepository
}

func NewWSHandler(hub *ws.Hub, orderRepo repository.OrderRepository) *WSHandler {
	return &WSHandler{hub: hub, orderRepo: orderRepo}
}
 
// ─── Rider: Push Location ──────────────────────────────────────────────────────
// WS /ws/rider?token=<jwt>
//
// Rider sends JSON frames:
//   {"latitude": 6.5244, "longitude": 3.3792}
//
// Server:
//   1. Persists location to DB
//   2. Broadcasts to all clients tracking this rider's active order
 
type riderLocationMsg struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
 
func (h *WSHandler) RiderLocation(w http.ResponseWriter, r *http.Request) {
	// user_id and rider_id injected by middleware via context
	riderID, ok := riderIDFromCtx(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
 
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WS upgrade error:", err)
		return
	}
	defer conn.Close()
 
	h.hub.RegisterRider(riderID, conn)
	defer h.hub.UnregisterRider(riderID)
 
	log.Printf("Rider %s connected to location WS", riderID)
 
	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("Rider %s WS error: %v", riderID, err)
			}
			break
		}
 
		var msg riderLocationMsg
		if err := json.Unmarshal(raw, &msg); err != nil {
			conn.WriteJSON(map[string]string{"error": "invalid location payload"})
			continue
		}
 
		if msg.Latitude == 0 && msg.Longitude == 0 {
			conn.WriteJSON(map[string]string{"error": "latitude and longitude required"})
			continue
		}
 
		now := time.Now()
		update := &models.LocationUpdate{
			RiderID:   riderID,
			Latitude:  msg.Latitude,
			Longitude: msg.Longitude,
			Timestamp: now,
		}
 
		// Persist to DB (non-blocking via goroutine so WS loop stays fast)
		go func() {
			if err := h.orderRepo.UpdateRiderLocation(riderID, msg.Latitude, msg.Longitude, now); err != nil {
				log.Printf("Failed to persist rider location: %v", err)
			}
		}()
 
		// Find this rider's active order to broadcast to the right clients
		activeOrder, err := h.orderRepo.FindActiveOrderByRiderID(riderID)
		if err != nil || activeOrder == nil {
			// No active order — still persist location, skip broadcast
			conn.WriteJSON(map[string]string{"status": "location updated, no active order"})
			continue
		}
 
		h.hub.BroadcastLocation(activeOrder.ID, update)
		conn.WriteJSON(map[string]string{"status": "ok"})
	}
}
 
// ─── Client: Track Order ───────────────────────────────────────────────────────
// WS /ws/track/{order_id}?token=<jwt>
//
// Client connects and receives live LocationUpdate frames whenever the rider
// assigned to their order sends a position update.
 
func (h *WSHandler) TrackOrder(w http.ResponseWriter, r *http.Request) {
	clientID, ok := clientIDFromCtx(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
 
	// Parse order ID from path /ws/track/{order_id}
	path := strings.TrimPrefix(r.URL.Path, "/ws/track/")
	path = strings.TrimSuffix(path, "/")
	orderID, err := uuid.Parse(path)
	if err != nil {
		http.Error(w, "invalid order id", http.StatusBadRequest)
		return
	}
 
	// Verify order belongs to this client and has a rider assigned
	order, err := h.orderRepo.FindByID(orderID)
	if err != nil || order == nil {
		http.Error(w, "order not found", http.StatusNotFound)
		return
	}
	if order.ClientID != clientID {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if order.RiderID == nil {
		http.Error(w, "no rider assigned yet", http.StatusConflict)
		return
	}
 
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WS upgrade error:", err)
		return
	}
	defer conn.Close()
 
	h.hub.SubscribeClient(orderID, conn)
	defer h.hub.UnsubscribeClient(orderID, conn)
 
	log.Printf("Client %s tracking order %s", clientID, orderID)
 
	// Send last known location immediately so client doesn't start blind
	if last := h.hub.LastLocation(*order.RiderID); last != nil {
		conn.WriteJSON(last)
	}
 
	// Keep connection alive — server pushes updates via hub.BroadcastLocation
	// We just need to handle client disconnect (ping/pong or read error)
	conn.SetReadLimit(512)
	conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})
 
	// Ping ticker to keep connection alive
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
 
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()
 
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
 
// ─── Context helpers ──────────────────────────────────────────────────────────
 
func riderIDFromCtx(r *http.Request) (uuid.UUID, bool) {
	val := r.Context().Value("rider_id")
	if val == nil {
		return uuid.Nil, false
	}
	id, ok := val.(uuid.UUID)
	return id, ok
}
 
func clientIDFromCtx(r *http.Request) (uuid.UUID, bool) {
	val := r.Context().Value("user_id")
	if val == nil {
		return uuid.Nil, false
	}
	id, ok := val.(uuid.UUID)
	return id, ok
}
 