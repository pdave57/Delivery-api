package ws

import (
	"deliver-api/models"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// Hub manages:
//   - Rider WebSocket connections (rider pushes location)
//   - Client tracking subscriptions per order_id (client watches live location)

type Hub struct {
	mu sync.RWMutex

	// riderConns: rider_id → websocket connection
	riderConns map[uuid.UUID]*websocket.Conn

	// orderSubs: order_id → set of client websocket connections watching it
	orderSubs map[uuid.UUID]map[*websocket.Conn]struct{}

	// lastLocation: rider_id → latest LocationUpdate (for new subscribers to get immediately)
	lastLocation map[uuid.UUID]*models.LocationUpdate
}

func NewHub() *Hub {
	return &Hub{
		riderConns:   make(map[uuid.UUID]*websocket.Conn),
		orderSubs:    make(map[uuid.UUID]map[*websocket.Conn]struct{}),
		lastLocation: make(map[uuid.UUID]*models.LocationUpdate),
	}
}

// RegisterRider stores the rider's WS connection
func (h *Hub) RegisterRider(riderID uuid.UUID, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.riderConns[riderID] = conn
}

// UnregisterRider removes the rider's WS connection
func (h *Hub) UnregisterRider(riderID uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.riderConns, riderID)
}

// SubscribeClient adds a client WS connection to watch an order's rider location
func (h *Hub) SubscribeClient(orderID uuid.UUID, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.orderSubs[orderID] == nil {
		h.orderSubs[orderID] = make(map[*websocket.Conn]struct{})
	}
	h.orderSubs[orderID][conn] = struct{}{}
}

// UnsubscribeClient removes a client WS connection from an order
func (h *Hub) UnsubscribeClient(orderID uuid.UUID, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.orderSubs[orderID], conn)
	if len(h.orderSubs[orderID]) == 0 {
		delete(h.orderSubs, orderID)
	}
}

// BroadcastLocation fans out a rider's location to all clients watching related orders
func (h *Hub) BroadcastLocation(orderID uuid.UUID, update *models.LocationUpdate) {
	h.mu.Lock()
	h.lastLocation[update.RiderID] = update
	subs := h.orderSubs[orderID]
	// Copy to avoid holding lock during writes
	conns := make([]*websocket.Conn, 0, len(subs))
	for conn := range subs {
		conns = append(conns, conn)
	}
	h.mu.Unlock()

	for _, conn := range conns {
		if err := conn.WriteJSON(update); err != nil {
			// Clean up dead connections
			h.UnsubscribeClient(orderID, conn)
			conn.Close()
		}
	}
}

// LastLocation returns the most recent location for a rider (sent to new subscribers immediately)
func (h *Hub) LastLocation(riderID uuid.UUID) *models.LocationUpdate {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.lastLocation[riderID]
}