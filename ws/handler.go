package ws

import (
	"deliver-api/models"
	"deliver-api/repository"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Handler struct {
	hub       *Hub
	orderRepo repository.OrderRepository
}

func NewHandler(hub *Hub, orderRepo repository.OrderRepository) *Handler {
	return &Handler{hub: hub, orderRepo: orderRepo}
}

// RiderLocation handles rider WebSocket connections for sending GPS updates
func (h *Handler) RiderLocation(w http.ResponseWriter, r *http.Request) {
	riderID, ok := r.Context().Value("rider_id").(uuid.UUID)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	h.hub.RegisterRider(riderID, conn)
	defer h.hub.UnregisterRider(riderID)
	defer conn.Close()

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var loc LocationInput
		if err := json.Unmarshal(msg, &loc); err != nil {
			continue
		}

		// Update rider location in DB
		now := time.Now()
		h.orderRepo.UpdateRiderLocation(riderID, loc.Lat, loc.Lng, now)

		update := &models.LocationUpdate{
			RiderID:   riderID,
			Latitude:  loc.Lat,
			Longitude: loc.Lng,
			Timestamp: now,
		}

		// Find active order for this rider
		order, err := h.orderRepo.FindActiveOrderByRiderID(riderID)
		if err != nil || order == nil {
			continue
		}

		h.hub.BroadcastLocation(order.ID, update)
	}
}

// TrackOrder handles client WebSocket connections for tracking rider location
func (h *Handler) TrackOrder(w http.ResponseWriter, r *http.Request) {
	orderIDStr := strings.TrimPrefix(r.URL.Path, "/ws/track/")
	orderIDStr = strings.TrimSuffix(orderIDStr, "/")
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		http.Error(w, "invalid order id", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	h.hub.SubscribeClient(orderID, conn)
	defer h.hub.UnsubscribeClient(orderID, conn)
	defer conn.Close()

	// Send last known location immediately if available
	order, err := h.orderRepo.FindByID(orderID)
	if err == nil && order != nil && order.RiderID != nil {
		if loc := h.hub.LastLocation(*order.RiderID); loc != nil {
			conn.WriteJSON(loc)
		}
	}

	// Keep connection alive
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

type LocationInput struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

